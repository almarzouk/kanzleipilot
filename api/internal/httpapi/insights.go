package httpapi

import (
	"context"

	"github.com/danielgtaylor/huma/v2"

	"github.com/almarzouk/kanzleipilot/api/internal/access"
	"github.com/almarzouk/kanzleipilot/api/internal/db/sqlc"
	"github.com/almarzouk/kanzleipilot/api/internal/service"
)

func (s *Server) registerInsights(api huma.API) {
	handle(api, op(GET, "/dashboard", "getDashboard", "Startseite der Kanzlei", "Übersicht"), func(ctx context.Context, p access.Principal, _ *none) (*service.Dashboard, error) {
		return s.svc.GetDashboard(ctx, p)
	})
	const tag = "KI-Protokoll"
	type aQuery struct {
		PageQuery
		ClientID string `query:"client_id" format:"uuid"`
		Kind     string `query:"kind" enum:"extraction,booking_suggestion,chat_answer,assessment_check,letter_draft,classification"`
		Outcome  string `query:"outcome" enum:"pending,accepted,corrected,rejected,informational"`
	}
	handle(api, op(GET, "/ai/audit", "listAIAudit", "Jede KI-Ausgabe mit Entscheidung", tag), func(ctx context.Context, p access.Principal, in *aQuery) (service.Page[sqlc.ListAIAuditRow], error) {
		cid, err := optUUID("client_id", in.ClientID)
		if err != nil {
			return service.Page[sqlc.ListAIAuditRow]{}, err
		}
		return s.svc.ListAIAudit(ctx, p, service.AIAuditFilter{ClientID: cid, Kind: in.Kind, Outcome: in.Outcome}, in.req())
	})
	type iQuery struct {
		Days int `query:"days" minimum:"1" maximum:"365" default:"30"`
	}
	handle(api, op(GET, "/ai/insights", "getAIInsights", "Kosten, Budget und Trefferquote", tag), func(ctx context.Context, p access.Principal, in *iQuery) (*service.AIInsights, error) {
		return s.svc.GetAIInsights(ctx, p, in.Days)
	})
}

func (s *Server) registerPortal(api huma.API) {
	const tag = "Mandantenportal"
	handle(api, op(GET, "/portal/home", "getPortalHome", "Startseite im Portal", tag), func(ctx context.Context, p access.Principal, _ *none) (*service.PortalHome, error) {
		return s.svc.GetPortalHome(ctx, p)
	})
	handleFile(api, op(GET, "/portal/my-data", "exportMyData", "Eigene Daten herunterladen (Art. 15 DSGVO)", tag), func(ctx context.Context, p access.Principal, _ *none) (*FileOut, error) {
		if p.ClientID == nil {
			return nil, service.ErrForbidden
		}
		b, name, err := s.svc.ExportClientData(ctx, p, *p.ClientID)
		if err != nil {
			return nil, err
		}
		return fileOut(b, name, "application/json", false), nil
	})
}
