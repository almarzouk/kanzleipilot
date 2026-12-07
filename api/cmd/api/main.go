// Command api runs the KanzleiPilot REST API and its background jobs.
package main

import (
	"context"
	"errors"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"

	"github.com/almarzouk/kanzleipilot/api/internal/app"
	"github.com/almarzouk/kanzleipilot/api/internal/httpapi"
	"github.com/almarzouk/kanzleipilot/api/internal/jobs"
	"github.com/almarzouk/kanzleipilot/api/internal/seed"
)

func main() {
	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()
	a, err := app.Open(ctx)
	if err != nil {
		app.Logger("").Error("startup failed", "err", err)
		os.Exit(1)
	}
	defer a.Close()

	runner := &jobs.Runner{Store: a.Svc.Store, Log: a.Log, Loc: a.Cfg.Location, DemoMode: a.Cfg.DemoMode, DemoAt: a.Cfg.DemoResetAt,
		DemoReset: func(ctx context.Context) error {
			_, err := seed.Run(ctx, a.Svc, seed.Options{Password: a.Cfg.SeedPassword, Log: a.Log})
			return err
		}}
	go runner.Run(ctx)

	srv := &http.Server{
		Addr:              a.Cfg.HTTPAddr,
		Handler:           httpapi.New(a.Svc, a.Cfg, a.Log),
		ReadHeaderTimeout: 10 * time.Second,
		ReadTimeout:       2 * time.Minute, // uploads
		WriteTimeout:      2 * time.Minute,
		IdleTimeout:       90 * time.Second,
		MaxHeaderBytes:    64 << 10,
	}
	go func() {
		<-ctx.Done()
		shutdown, cancel := context.WithTimeout(context.Background(), 15*time.Second)
		defer cancel()
		_ = srv.Shutdown(shutdown)
	}()
	a.Log.Info("api listening", "addr", a.Cfg.HTTPAddr, "env", a.Cfg.Env, "demo", a.Cfg.DemoMode)
	if err := srv.ListenAndServe(); err != nil && !errors.Is(err, http.ErrServerClosed) {
		a.Log.Error("server failed", "err", err)
		os.Exit(1)
	}
}
