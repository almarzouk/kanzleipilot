package service

import (
	"context"
	"net/mail"
	"strings"

	"github.com/google/uuid"

	"github.com/almarzouk/kanzleipilot/api/internal/access"
	"github.com/almarzouk/kanzleipilot/api/internal/auth"
	"github.com/almarzouk/kanzleipilot/api/internal/db/sqlc"
)

type StaffDTO struct {
	UserDTO
	ClientCount int32 `json:"client_count"`
}

func (s *Service) GetFirm(ctx context.Context, p access.Principal) (sqlc.Firm, error) {
	if !p.Role.Internal() {
		return sqlc.Firm{}, ErrForbidden
	}
	return s.Store.GetFirm(ctx, p.FirmID)
}

type FirmInput struct {
	Name              string `json:"name" minLength:"2" maxLength:"120"`
	Street            string `json:"street" maxLength:"120"`
	Zip               string `json:"zip" maxLength:"10"`
	City              string `json:"city" maxLength:"80"`
	Email             string `json:"email" maxLength:"120"`
	Phone             string `json:"phone" maxLength:"40"`
	Chamber           string `json:"chamber" maxLength:"120"`
	VatID             string `json:"vat_id" maxLength:"14"`
	DatevConsultantNo int32  `json:"datev_consultant_no" minimum:"1001" maximum:"9999999"`
	DefaultChart      string `json:"default_chart" enum:"SKR03,SKR04"`
}

func (s *Service) UpdateFirm(ctx context.Context, p access.Principal, in FirmInput) (sqlc.Firm, error) {
	if err := p.Require(access.CapFirmSettings); err != nil {
		return sqlc.Firm{}, err
	}
	f, err := s.Store.UpdateFirm(ctx, sqlc.UpdateFirmParams{ID: p.FirmID, Name: strings.TrimSpace(in.Name), Street: in.Street, Zip: in.Zip,
		City: in.City, Email: in.Email, Phone: in.Phone, Chamber: in.Chamber, VatID: in.VatID, DatevConsultantNo: in.DatevConsultantNo, DefaultChart: in.DefaultChart})
	if err == nil {
		s.audit(ctx, nil, p, "firm.updated", "firm", p.FirmID, nil, nil)
	}
	return f, err
}

func (s *Service) GetFirmSettings(ctx context.Context, p access.Principal) (sqlc.FirmSetting, error) {
	if !p.Role.Internal() {
		return sqlc.FirmSetting{}, ErrForbidden
	}
	return s.Store.GetFirmSettings(ctx, p.FirmID)
}

type FirmSettingsInput struct {
	LlmDailyBudgetCents   int32 `json:"llm_daily_budget_cents" minimum:"0" maximum:"100000"`
	AutoProcessingEnabled bool  `json:"auto_processing_enabled"`
	DailyUploadLimit      int32 `json:"daily_upload_limit" minimum:"1" maximum:"100000"`
	HourlyRateCents       int32 `json:"hourly_rate_cents" minimum:"0" maximum:"100000"`
}

func (s *Service) UpdateFirmSettings(ctx context.Context, p access.Principal, in FirmSettingsInput) (sqlc.FirmSetting, error) {
	if err := p.Require(access.CapFirmSettings); err != nil {
		return sqlc.FirmSetting{}, err
	}
	fs, err := s.Store.UpdateFirmSettings(ctx, sqlc.UpdateFirmSettingsParams{FirmID: p.FirmID, LlmDailyBudgetCents: in.LlmDailyBudgetCents,
		AutoProcessingEnabled: in.AutoProcessingEnabled, DailyUploadLimit: in.DailyUploadLimit, HourlyRateCents: in.HourlyRateCents})
	if err == nil {
		s.audit(ctx, nil, p, "firm.settings_updated", "firm", p.FirmID, nil, map[string]any{"budget": in.LlmDailyBudgetCents, "auto": in.AutoProcessingEnabled})
	}
	return fs, err
}

func (s *Service) ListStaff(ctx context.Context, p access.Principal, role, q string) ([]StaffDTO, error) {
	if !p.Role.Internal() {
		return nil, ErrForbidden
	}
	rows, err := s.Store.ListStaff(ctx, sqlc.ListStaffParams{FirmID: p.FirmID, Role: strPtr(role), Q: strPtr(q)})
	if err != nil {
		return nil, err
	}
	out := make([]StaffDTO, len(rows))
	for i, r := range rows {
		out[i] = StaffDTO{UserDTO: UserDTO{ID: r.ID, Email: r.Email, FirstName: r.FirstName, LastName: r.LastName, Title: r.Title,
			Phone: r.Phone, Role: r.Role, Locale: r.Locale, IsDemo: r.IsDemo, IsActive: r.IsActive, LastLoginAt: r.LastLoginAt}, ClientCount: r.ClientCount}
	}
	return out, nil
}

type CreateUserInput struct {
	Email     string `json:"email" format:"email" maxLength:"120"`
	Password  string `json:"password" minLength:"12" maxLength:"256"`
	FirstName string `json:"first_name" minLength:"1" maxLength:"80"`
	LastName  string `json:"last_name" minLength:"1" maxLength:"80"`
	Title     string `json:"title" maxLength:"40"`
	Phone     string `json:"phone" maxLength:"40"`
	Role      string `json:"role" enum:"berater,sachbearbeiter,sekretariat"`
}

func validEmail(e string) bool {
	a, err := mail.ParseAddress(e)
	return err == nil && a.Address == e
}

func (s *Service) CreateStaff(ctx context.Context, p access.Principal, in CreateUserInput) (UserDTO, error) {
	if err := p.Require(access.CapUsersManage); err != nil {
		return UserDTO{}, err
	}
	in.Email = strings.ToLower(strings.TrimSpace(in.Email))
	if !validEmail(in.Email) {
		return UserDTO{}, invalid("email", "Bitte eine gültige E-Mail-Adresse angeben.")
	}
	if !access.Role(in.Role).Internal() {
		return UserDTO{}, invalid("role", "Unbekannte Rolle.")
	}
	if err := auth.ValidatePasswordPolicy(in.Password); err != nil {
		return UserDTO{}, invalid("password", err.Error())
	}
	h, err := auth.HashPassword(in.Password)
	if err != nil {
		return UserDTO{}, err
	}
	u, err := s.Store.CreateUser(ctx, sqlc.CreateUserParams{FirmID: p.FirmID, Role: in.Role, Email: in.Email, PasswordHash: h,
		FirstName: strings.TrimSpace(in.FirstName), LastName: strings.TrimSpace(in.LastName), Title: in.Title, Phone: in.Phone, Locale: "de"})
	if isUniqueViolation(err) {
		return UserDTO{}, conflict("Diese E-Mail-Adresse ist bereits vergeben.")
	}
	if err != nil {
		return UserDTO{}, err
	}
	s.audit(ctx, nil, p, "user.created", "user", u.ID, nil, map[string]any{"role": in.Role})
	return userDTO(u), nil
}

type UpdateUserInput struct {
	FirstName string `json:"first_name" minLength:"1" maxLength:"80"`
	LastName  string `json:"last_name" minLength:"1" maxLength:"80"`
	Title     string `json:"title" maxLength:"40"`
	Phone     string `json:"phone" maxLength:"40"`
	Role      string `json:"role" enum:"berater,sachbearbeiter,sekretariat"`
	IsActive  bool   `json:"is_active"`
}

func (s *Service) UpdateStaff(ctx context.Context, p access.Principal, id uuid.UUID, in UpdateUserInput) (UserDTO, error) {
	if err := p.Require(access.CapUsersManage); err != nil {
		return UserDTO{}, err
	}
	cur, err := s.Store.GetUserInFirm(ctx, sqlc.GetUserInFirmParams{ID: id, FirmID: p.FirmID})
	if err != nil {
		return UserDTO{}, notFound(err)
	}
	if !access.Role(cur.Role).Internal() || !access.Role(in.Role).Internal() {
		return UserDTO{}, invalid("role", "Mandantenzugänge werden im Mandantenprofil verwaltet.")
	}
	if id == p.UserID && (!in.IsActive || in.Role != cur.Role) {
		return UserDTO{}, invalid("role", "Sie können Ihre eigene Rolle nicht ändern oder sich selbst deaktivieren.")
	}
	u, err := s.Store.UpdateUser(ctx, sqlc.UpdateUserParams{ID: id, FirmID: p.FirmID, Role: in.Role, FirstName: in.FirstName,
		LastName: in.LastName, Title: in.Title, Phone: in.Phone, IsActive: in.IsActive})
	if err != nil {
		return UserDTO{}, err
	}
	if !in.IsActive {
		_ = s.Store.RevokeUserTokens(ctx, id)
	}
	s.audit(ctx, nil, p, "user.updated", "user", id, nil, map[string]any{"role": in.Role, "active": in.IsActive})
	return userDTO(u), nil
}

func (s *Service) ListRoles(ctx context.Context, p access.Principal) ([]sqlc.Role, error) {
	if !p.Role.Internal() {
		return nil, ErrForbidden
	}
	return s.Store.ListRoles(ctx)
}

func (s *Service) ListUserAssignments(ctx context.Context, p access.Principal, userID uuid.UUID) ([]sqlc.ListAssignmentsForUserRow, error) {
	if p.UserID != userID {
		if err := p.Require(access.CapAssignmentsManage); err != nil {
			return nil, err
		}
	}
	if _, err := s.Store.GetUserInFirm(ctx, sqlc.GetUserInFirmParams{ID: userID, FirmID: p.FirmID}); err != nil {
		return nil, notFound(err)
	}
	return s.Store.ListAssignmentsForUser(ctx, userID)
}

func (s *Service) ListClientAssignments(ctx context.Context, p access.Principal, clientID uuid.UUID) ([]sqlc.ListAssignmentsForClientRow, error) {
	if err := s.clientScope(ctx, p, clientID, access.CapClientsRead); err != nil {
		return nil, err
	}
	return s.Store.ListAssignmentsForClient(ctx, clientID)
}

type AssignmentInput struct {
	UserID uuid.UUID `json:"user_id"`
	Role   string    `json:"role" enum:"bearbeitung,vertretung,leitung"`
}

func (s *Service) Assign(ctx context.Context, p access.Principal, clientID uuid.UUID, in AssignmentInput) error {
	if err := s.clientScope(ctx, p, clientID, access.CapAssignmentsManage); err != nil {
		return err
	}
	u, err := s.Store.GetUserInFirm(ctx, sqlc.GetUserInFirmParams{ID: in.UserID, FirmID: p.FirmID})
	if err != nil {
		return invalid("user_id", "Unbekannte Mitarbeiterin oder unbekannter Mitarbeiter.")
	}
	if !access.Role(u.Role).Internal() {
		return invalid("user_id", "Nur Mitarbeitende können zugewiesen werden.")
	}
	if err := s.Store.UpsertAssignment(ctx, sqlc.UpsertAssignmentParams{ClientID: clientID, UserID: in.UserID, Role: in.Role}); err != nil {
		return err
	}
	s.audit(ctx, nil, p, "assignment.set", "client", clientID, &clientID, map[string]any{"user": in.UserID, "role": in.Role})
	s.notify(ctx, nil, in.UserID, "assignment", "Neuer Mandant zugewiesen", "Ihnen wurde ein Mandant zugewiesen.", "/mandanten/"+clientID.String())
	return nil
}

func (s *Service) Unassign(ctx context.Context, p access.Principal, clientID, userID uuid.UUID) error {
	if err := s.clientScope(ctx, p, clientID, access.CapAssignmentsManage); err != nil {
		return err
	}
	n, err := s.Store.DeleteAssignment(ctx, sqlc.DeleteAssignmentParams{ClientID: clientID, UserID: userID})
	if err != nil {
		return err
	}
	if n == 0 {
		return ErrNotFound
	}
	s.audit(ctx, nil, p, "assignment.removed", "client", clientID, &clientID, map[string]any{"user": userID})
	return nil
}

// ───── Notifications ─────

func (s *Service) ListNotifications(ctx context.Context, p access.Principal) ([]sqlc.Notification, error) {
	return s.Store.ListNotifications(ctx, sqlc.ListNotificationsParams{UserID: p.UserID, Lim: 50})
}

func (s *Service) ReadNotification(ctx context.Context, p access.Principal, id uuid.UUID) error {
	_, err := s.Store.MarkNotificationRead(ctx, sqlc.MarkNotificationReadParams{ID: id, UserID: p.UserID})
	return err
}

func (s *Service) ReadAllNotifications(ctx context.Context, p access.Principal) error {
	return s.Store.MarkAllNotificationsRead(ctx, p.UserID)
}

// ───── Audit trail ─────

func (s *Service) ListAuditEvents(ctx context.Context, p access.Principal, clientID *uuid.UUID, entity string, pr PageReq) (Page[sqlc.ListAuditEventsRow], error) {
	var out Page[sqlc.ListAuditEventsRow]
	if err := p.Require(access.CapAuditRead); err != nil {
		return out, err
	}
	rows, err := s.Store.ListAuditEvents(ctx, sqlc.ListAuditEventsParams{FirmID: &p.FirmID, ClientID: clientID, EntityType: strPtr(entity), Lim: pr.Limit(), Off: pr.Offset()})
	if err != nil {
		return out, err
	}
	total, err := s.Store.CountAuditEvents(ctx, sqlc.CountAuditEventsParams{FirmID: &p.FirmID, ClientID: clientID, EntityType: strPtr(entity)})
	return Page[sqlc.ListAuditEventsRow]{Items: rows, Total: total, Page: pr.Page, PerPage: pr.PerPage}, err
}
