package httpapi

import (
	"context"

	"github.com/danielgtaylor/huma/v2"
	"github.com/google/uuid"

	"github.com/almarzouk/kanzleipilot/api/internal/access"
	"github.com/almarzouk/kanzleipilot/api/internal/db/sqlc"
	"github.com/almarzouk/kanzleipilot/api/internal/service"
)

type none = struct{}

func (s *Server) registerFirm(api huma.API) {
	const tag = "Kanzlei"
	handle(api, op(GET, "/firm", "getFirm", "Kanzleidaten", tag), func(ctx context.Context, p access.Principal, _ *none) (sqlc.Firm, error) {
		return s.svc.GetFirm(ctx, p)
	})
	handle(api, op(PUT, "/firm", "updateFirm", "Kanzleidaten ändern", tag), func(ctx context.Context, p access.Principal, in *struct{ Body service.FirmInput }) (sqlc.Firm, error) {
		return s.svc.UpdateFirm(ctx, p, in.Body)
	})
	handle(api, op(GET, "/firm/settings", "getFirmSettings", "Einstellungen (KI-Budget, Stundensatz, Limits)", tag), func(ctx context.Context, p access.Principal, _ *none) (sqlc.FirmSetting, error) {
		return s.svc.GetFirmSettings(ctx, p)
	})
	handle(api, op(PUT, "/firm/settings", "updateFirmSettings", "Einstellungen ändern", tag), func(ctx context.Context, p access.Principal, in *struct{ Body service.FirmSettingsInput }) (sqlc.FirmSetting, error) {
		return s.svc.UpdateFirmSettings(ctx, p, in.Body)
	})
	handle(api, op(GET, "/roles", "listRoles", "Rollen", tag), func(ctx context.Context, p access.Principal, _ *none) ([]sqlc.Role, error) {
		return s.svc.ListRoles(ctx, p)
	})

	type staffQuery struct {
		Role string `query:"role" enum:"berater,sachbearbeiter,sekretariat"`
		Q    string `query:"q" maxLength:"80"`
	}
	handle(api, op(GET, "/staff", "listStaff", "Mitarbeitende", tag), func(ctx context.Context, p access.Principal, in *staffQuery) ([]service.StaffDTO, error) {
		return s.svc.ListStaff(ctx, p, in.Role, in.Q)
	})
	handle(api, created(op(POST, "/staff", "createStaff", "Mitarbeitende anlegen", tag)), func(ctx context.Context, p access.Principal, in *struct{ Body service.CreateUserInput }) (service.UserDTO, error) {
		return s.svc.CreateStaff(ctx, p, in.Body)
	})
	handle(api, op(PUT, "/staff/{id}", "updateStaff", "Mitarbeitende ändern", tag), func(ctx context.Context, p access.Principal, in *struct {
		IDPath
		Body service.UpdateUserInput
	}) (service.UserDTO, error) {
		return s.svc.UpdateStaff(ctx, p, in.ID, in.Body)
	})
	handle(api, op(GET, "/staff/{id}/assignments", "listStaffAssignments", "Zugeordnete Mandanten", tag), func(ctx context.Context, p access.Principal, in *IDPath) ([]sqlc.ListAssignmentsForUserRow, error) {
		return s.svc.ListUserAssignments(ctx, p, in.ID)
	})

	type auditQuery struct {
		PageQuery
		ClientID string `query:"client_id" format:"uuid"`
		Entity   string `query:"entity" maxLength:"40"`
	}
	handle(api, op(GET, "/audit-events", "listAuditEvents", "Änderungsprotokoll", tag), func(ctx context.Context, p access.Principal, in *auditQuery) (service.Page[sqlc.ListAuditEventsRow], error) {
		cid, err := optUUID("client_id", in.ClientID)
		if err != nil {
			return service.Page[sqlc.ListAuditEventsRow]{}, err
		}
		return s.svc.ListAuditEvents(ctx, p, cid, in.Entity, in.req())
	})

	const ntag = "Benachrichtigungen"
	handle(api, op(GET, "/notifications", "listNotifications", "Benachrichtigungen", ntag), func(ctx context.Context, p access.Principal, _ *none) ([]sqlc.Notification, error) {
		return s.svc.ListNotifications(ctx, p)
	})
	handleNC(api, op(POST, "/notifications/{id}/read", "readNotification", "Als gelesen markieren", ntag), func(ctx context.Context, p access.Principal, in *IDPath) error {
		return s.svc.ReadNotification(ctx, p, in.ID)
	})
	handleNC(api, op(POST, "/notifications/read-all", "readAllNotifications", "Alle als gelesen markieren", ntag), func(ctx context.Context, p access.Principal, _ *none) error {
		return s.svc.ReadAllNotifications(ctx, p)
	})
	_ = uuid.Nil
}
