// Package jobs runs the periodic background work of the API process.
package jobs

import (
	"context"
	"fmt"
	"log/slog"
	"strings"
	"time"

	"github.com/almarzouk/kanzleipilot/api/internal/db"
	"github.com/almarzouk/kanzleipilot/api/internal/db/sqlc"
)

type Runner struct {
	Store     *db.Store
	Log       *slog.Logger
	Loc       *time.Location
	DemoMode  bool
	DemoAt    string // HH:MM
	DemoReset func(context.Context) error
	Now       func() time.Time
}

// Run blocks until ctx is cancelled.
func (r *Runner) Run(ctx context.Context) {
	if r.Now == nil {
		r.Now = time.Now
	}
	tick := time.NewTicker(time.Minute)
	defer tick.Stop()
	var lastDaily, lastDemo string
	// A restart after the reset time must not wipe the demo a second time today.
	if start := r.Now().In(r.Loc); start.Format("15:04") >= r.DemoAt {
		lastDemo = start.Format("2006-01-02")
	}
	r.queue(ctx)
	for {
		select {
		case <-ctx.Done():
			return
		case <-tick.C:
		}
		r.queue(ctx)
		now := r.Now().In(r.Loc)
		day := now.Format("2006-01-02")
		hm := now.Format("15:04")
		if hm >= "06:00" && lastDaily != day {
			lastDaily = day
			r.daily(ctx)
		}
		if r.DemoMode && r.DemoReset != nil && hm >= r.DemoAt && lastDemo != day {
			lastDemo = day
			start := time.Now()
			if err := r.DemoReset(ctx); err != nil {
				r.Log.Error("demo reset failed", "err", err)
			} else {
				r.Log.Info("demo reset done", "ms", time.Since(start).Milliseconds())
			}
		}
	}
}

// queue requeues jobs whose worker died and fails jobs that keep timing out.
func (r *Runner) queue(ctx context.Context) {
	if n, err := r.Store.RequeueStaleJobs(ctx); err != nil {
		r.Log.Error("requeue jobs", "err", err)
	} else if n > 0 {
		r.Log.Warn("requeued stale jobs", "n", n)
	}
	docs, err := r.Store.FailExhaustedJobs(ctx)
	if err != nil {
		r.Log.Error("fail exhausted jobs", "err", err)
		return
	}
	for _, id := range docs {
		_ = r.Store.SetDocumentStatus(ctx, sqlc.SetDocumentStatusParams{ID: id, Status: "failed"})
	}
}

func (r *Runner) daily(ctx context.Context) {
	if n, err := r.Store.MarkMissedDeadlines(ctx); err != nil {
		r.Log.Error("mark missed deadlines", "err", err)
	} else if n > 0 {
		r.Log.Info("deadlines missed", "n", n)
	}
	due, err := r.Store.DeadlinesDueForReminder(ctx)
	if err != nil {
		r.Log.Error("deadline reminders", "err", err)
	}
	for _, d := range due {
		if d.AssigneeID == nil {
			continue
		}
		body := fmt.Sprintf("%s – %s, fällig am %s", d.ClientName, strings.TrimSpace(d.Title+" "+d.PeriodLabel), d.DueOn.Format("02.01.2006"))
		_ = r.Store.InsertNotification(ctx, sqlc.InsertNotificationParams{UserID: *d.AssigneeID, Kind: "deadline", Title: "Frist rückt näher", Body: body, Link: "/kanzlei/fristen"})
	}
	if err := r.Store.DeleteExpiredRefreshTokens(ctx); err != nil {
		r.Log.Error("cleanup tokens", "err", err)
	}
}
