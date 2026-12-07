package service

import (
	"context"

	"github.com/almarzouk/kanzleipilot/api/internal/access"
	"github.com/almarzouk/kanzleipilot/api/internal/db/sqlc"
)

type PortalHome struct {
	ClientName string                            `json:"client_name"`
	ClientNo   int32                             `json:"client_no"`
	Advisor    string                            `json:"advisor"`
	Counts     sqlc.PortalCountsRow              `json:"counts"`
	Deadlines  []sqlc.PortalUpcomingDeadlinesRow `json:"deadlines"`
	Requests   []sqlc.PortalOpenRequestsRow      `json:"requests"`
	Tasks      []sqlc.PortalOpenTasksRow         `json:"tasks"`
}

// GetPortalHome is the Mandant start page; the client always comes from the
// token, never from the request.
func (s *Service) GetPortalHome(ctx context.Context, p access.Principal) (*PortalHome, error) {
	if err := p.Require(access.CapPortal); err != nil || p.ClientID == nil {
		return nil, ErrForbidden
	}
	cid := *p.ClientID
	c, err := s.Store.GetClient(ctx, sqlc.GetClientParams{ID: cid, FirmID: p.FirmID})
	if err != nil {
		return nil, notFound(err)
	}
	h := &PortalHome{ClientName: c.Name, ClientNo: c.ClientNo, Advisor: c.ResponsibleName}
	if h.Counts, err = s.Store.PortalCounts(ctx, cid); err != nil {
		return nil, err
	}
	if h.Deadlines, err = s.Store.PortalUpcomingDeadlines(ctx, cid); err != nil {
		return nil, err
	}
	if h.Requests, err = s.Store.PortalOpenRequests(ctx, cid); err != nil {
		return nil, err
	}
	if h.Tasks, err = s.Store.PortalOpenTasks(ctx, &cid); err != nil {
		return nil, err
	}
	return h, nil
}
