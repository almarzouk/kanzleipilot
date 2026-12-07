package service

import (
	"context"
	"time"

	"github.com/google/uuid"

	"github.com/almarzouk/kanzleipilot/api/internal/access"
	"github.com/almarzouk/kanzleipilot/api/internal/db/sqlc"
)

type Dashboard struct {
	Counts      sqlc.DashboardCountsRow   `json:"counts"`
	UploadsDays []sqlc.DocumentsPerDayRow `json:"uploads_per_day"`
	AI          AIBudgetStatus            `json:"ai"`
	Queue       []sqlc.JobQueueStatsRow   `json:"queue"`
}

type AIBudgetStatus struct {
	AutoProcessing bool   `json:"auto_processing"`
	BudgetCents    int32  `json:"budget_cents"`
	SpentCents     int64  `json:"spent_cents"`
	Allowed        bool   `json:"allowed"`
	Reason         string `json:"reason,omitempty"`
}

func (s *Service) aiBudget(ctx context.Context, firmID uuid.UUID) AIBudgetStatus {
	var b AIBudgetStatus
	if st, err := s.Store.GetFirmSettings(ctx, firmID); err == nil {
		b.AutoProcessing, b.BudgetCents = st.AutoProcessingEnabled, st.LlmDailyBudgetCents
	}
	if spent, err := s.Store.LLMCostToday(ctx, firmID); err == nil {
		b.SpentCents = spent / 1_000_000
	}
	b.Allowed, b.Reason = s.processingAllowed(ctx, firmID)
	return b
}

// GetDashboard returns the office start page. A Sachbearbeiter sees the
// numbers of their assigned clients only.
func (s *Service) GetDashboard(ctx context.Context, p access.Principal) (*Dashboard, error) {
	if err := p.Require(access.CapClientsRead); err != nil {
		return nil, err
	}
	d := &Dashboard{}
	var err error
	if d.Counts, err = s.Store.DashboardCounts(ctx, sqlc.DashboardCountsParams{FirmID: p.FirmID, RestrictUser: p.RestrictUser()}); err != nil {
		return nil, err
	}
	if d.UploadsDays, err = s.Store.DocumentsPerDay(ctx, p.FirmID); err != nil {
		return nil, err
	}
	d.AI = s.aiBudget(ctx, p.FirmID)
	if p.Can(access.CapFirmSettings) {
		if d.Queue, err = s.Store.JobQueueStats(ctx, p.FirmID); err != nil {
			return nil, err
		}
	}
	if d.Queue == nil {
		d.Queue = []sqlc.JobQueueStatsRow{}
	}
	return d, nil
}

type AIAuditFilter struct {
	ClientID *uuid.UUID
	Kind     string
	Outcome  string
}

func (s *Service) ListAIAudit(ctx context.Context, p access.Principal, f AIAuditFilter, pr PageReq) (Page[sqlc.ListAIAuditRow], error) {
	var out Page[sqlc.ListAIAuditRow]
	if err := p.Require(access.CapAIAuditRead); err != nil {
		return out, err
	}
	rows, err := s.Store.ListAIAudit(ctx, sqlc.ListAIAuditParams{FirmID: p.FirmID, ClientID: f.ClientID, Kind: strPtr(f.Kind), Outcome: strPtr(f.Outcome), Lim: pr.Limit(), Off: pr.Offset()})
	if err != nil {
		return out, err
	}
	n, err := s.Store.CountAIAudit(ctx, sqlc.CountAIAuditParams{FirmID: p.FirmID, ClientID: f.ClientID, Kind: strPtr(f.Kind), Outcome: strPtr(f.Outcome)})
	return Page[sqlc.ListAIAuditRow]{Items: rows, Total: n, Page: pr.Page, PerPage: pr.PerPage}, err
}

type AIInsights struct {
	Budget      AIBudgetStatus                `json:"budget"`
	Daily       []sqlc.LLMUsageDailyRow       `json:"daily"`
	ByOperation []sqlc.LLMUsageByOperationRow `json:"by_operation"`
	Quality     []sqlc.AIQualityStatsRow      `json:"quality"`
	// AcceptanceRate is accepted / (accepted + corrected + rejected) for booking suggestions.
	AcceptanceRate float64 `json:"acceptance_rate"`
}

func (s *Service) GetAIInsights(ctx context.Context, p access.Principal, days int) (*AIInsights, error) {
	if err := p.Require(access.CapAIAuditRead); err != nil {
		return nil, err
	}
	if days < 1 || days > 365 {
		days = 30
	}
	since := s.Now().AddDate(0, 0, -days)
	out := &AIInsights{Budget: s.aiBudget(ctx, p.FirmID)}
	var err error
	if out.Daily, err = s.Store.LLMUsageDaily(ctx, sqlc.LLMUsageDailyParams{FirmID: p.FirmID, Since: since}); err != nil {
		return nil, err
	}
	if out.ByOperation, err = s.Store.LLMUsageByOperation(ctx, sqlc.LLMUsageByOperationParams{FirmID: p.FirmID, Since: since}); err != nil {
		return nil, err
	}
	if out.Quality, err = s.Store.AIQualityStats(ctx, sqlc.AIQualityStatsParams{FirmID: p.FirmID, Since: since}); err != nil {
		return nil, err
	}
	var acc, decided int32
	for _, q := range out.Quality {
		if q.Kind != "booking_suggestion" {
			continue
		}
		switch q.Outcome {
		case "accepted":
			acc += q.N
			decided += q.N
		case "corrected", "rejected":
			decided += q.N
		}
	}
	if decided > 0 {
		out.AcceptanceRate = float64(acc) / float64(decided)
	}
	return out, nil
}

// startOfDay is used by background jobs and tests.
func startOfDay(t time.Time, loc *time.Location) time.Time {
	y, m, d := t.In(loc).Date()
	return time.Date(y, m, d, 0, 0, 0, 0, loc)
}
