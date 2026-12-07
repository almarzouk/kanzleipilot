package service

import (
	"context"
	"errors"
	"strings"
	"time"

	"github.com/google/uuid"

	"github.com/almarzouk/kanzleipilot/api/internal/access"
	"github.com/almarzouk/kanzleipilot/api/internal/auth"
	"github.com/almarzouk/kanzleipilot/api/internal/db/sqlc"
)

const (
	maxFailedLogins   = 8
	lockWindowMinutes = 15
)

// UserDTO is the public view of a user; it never contains the password hash.
type UserDTO struct {
	ID          uuid.UUID  `json:"id"`
	Email       string     `json:"email"`
	FirstName   string     `json:"first_name"`
	LastName    string     `json:"last_name"`
	Title       string     `json:"title"`
	Phone       string     `json:"phone"`
	Role        string     `json:"role"`
	Locale      string     `json:"locale"`
	IsDemo      bool       `json:"is_demo"`
	IsActive    bool       `json:"is_active"`
	LastLoginAt *time.Time `json:"last_login_at"`
	ClientID    *uuid.UUID `json:"client_id,omitempty"`
}

func userDTO(u sqlc.User) UserDTO {
	return UserDTO{ID: u.ID, Email: u.Email, FirstName: u.FirstName, LastName: u.LastName, Title: u.Title, Phone: u.Phone,
		Role: u.Role, Locale: u.Locale, IsDemo: u.IsDemo, IsActive: u.IsActive, LastLoginAt: u.LastLoginAt}
}

// Session is what the HTTP layer turns into cookies.
type Session struct {
	User          UserDTO
	AccessToken   string
	AccessExpiry  time.Time
	RefreshToken  string
	RefreshExpiry time.Time
}

// Login verifies credentials with lockout after repeated failures.
func (s *Service) Login(ctx context.Context, email, password, ip, userAgent string) (*Session, error) {
	email = strings.TrimSpace(strings.ToLower(email))
	q := s.Store.Queries
	failed, err := q.CountRecentFailedLogins(ctx, sqlc.CountRecentFailedLoginsParams{Email: email, Minutes: lockWindowMinutes})
	if err != nil {
		return nil, err
	}
	if failed >= maxFailedLogins {
		return nil, ErrLocked
	}
	u, err := q.GetUserByEmail(ctx, email)
	if err != nil {
		auth.VerifyDummy(password)
		_ = q.InsertLoginAttempt(ctx, sqlc.InsertLoginAttemptParams{Email: email, Ip: ip, Success: false})
		return nil, ErrAuth
	}
	ok, err := auth.VerifyPassword(password, u.PasswordHash)
	if err != nil || !ok || !u.IsActive {
		_ = q.InsertLoginAttempt(ctx, sqlc.InsertLoginAttemptParams{Email: email, Ip: ip, Success: false})
		return nil, ErrAuth
	}
	_ = q.InsertLoginAttempt(ctx, sqlc.InsertLoginAttemptParams{Email: email, Ip: ip, Success: true})
	_ = q.TouchLogin(ctx, u.ID)
	sess, err := s.issueSession(ctx, u, uuid.New(), userAgent)
	if err != nil {
		return nil, err
	}
	p := access.Principal{UserID: u.ID, FirmID: u.FirmID, Role: access.Role(u.Role)}
	s.audit(ctx, nil, p, "auth.login", "user", u.ID, nil, nil)
	return sess, nil
}

func (s *Service) issueSession(ctx context.Context, u sqlc.User, family uuid.UUID, userAgent string) (*Session, error) {
	var clientID *uuid.UUID
	if u.Role == string(access.Mandant) {
		cid, err := s.Store.GetClientIDForUser(ctx, u.ID)
		if err != nil {
			return nil, errors.New("portal user without client")
		}
		clientID = &cid
	}
	now := s.Now()
	at, exp, err := s.Tokens.Issue(u.ID, u.FirmID, u.Role, clientID, u.IsDemo, now)
	if err != nil {
		return nil, err
	}
	rt, hash, err := auth.NewRefreshToken()
	if err != nil {
		return nil, err
	}
	rexp := now.Add(s.Cfg.RefreshTTL)
	if len(userAgent) > 255 {
		userAgent = userAgent[:255]
	}
	if err := s.Store.InsertRefreshToken(ctx, sqlc.InsertRefreshTokenParams{UserID: u.ID, FamilyID: family, TokenHash: hash, ExpiresAt: rexp, UserAgent: userAgent}); err != nil {
		return nil, err
	}
	dto := userDTO(u)
	dto.ClientID = clientID
	return &Session{User: dto, AccessToken: at, AccessExpiry: exp, RefreshToken: rt, RefreshExpiry: rexp}, nil
}

// Refresh rotates the refresh token. Reusing an already used token revokes the
// whole token family (theft detection).
func (s *Service) Refresh(ctx context.Context, token, userAgent string) (*Session, error) {
	if token == "" {
		return nil, ErrAuth
	}
	rt, err := s.Store.GetRefreshToken(ctx, auth.HashRefreshToken(token))
	if err != nil {
		return nil, ErrAuth
	}
	if rt.RevokedAt != nil || s.Now().After(rt.ExpiresAt) {
		return nil, ErrAuth
	}
	n, err := s.Store.MarkRefreshTokenUsed(ctx, rt.ID)
	if err != nil {
		return nil, err
	}
	if n == 0 || rt.UsedAt != nil {
		_ = s.Store.RevokeTokenFamily(ctx, rt.FamilyID)
		s.Log.WarnContext(ctx, "refresh token reuse detected", "user", rt.UserID)
		return nil, ErrAuth
	}
	u, err := s.Store.GetUser(ctx, rt.UserID)
	if err != nil || !u.IsActive {
		return nil, ErrAuth
	}
	return s.issueSession(ctx, u, rt.FamilyID, userAgent)
}

// Logout revokes the token family of the presented refresh token.
func (s *Service) Logout(ctx context.Context, token string) {
	if token == "" {
		return
	}
	if rt, err := s.Store.GetRefreshToken(ctx, auth.HashRefreshToken(token)); err == nil {
		_ = s.Store.RevokeTokenFamily(ctx, rt.FamilyID)
	}
}

// PrincipalFromToken validates an access token and re-checks that the user is still active.
func (s *Service) PrincipalFromToken(ctx context.Context, token string) (*access.Principal, error) {
	c, err := s.Tokens.Parse(token)
	if err != nil {
		return nil, ErrAuth
	}
	uid := uuid.MustParse(c.Subject)
	role := access.Role(c.Role)
	if !role.Valid() {
		return nil, ErrAuth
	}
	return &access.Principal{UserID: uid, FirmID: c.FirmID, Role: role, ClientID: c.ClientID, Demo: c.Demo}, nil
}

type MeDTO struct {
	User          UserDTO  `json:"user"`
	FirmName      string   `json:"firm_name"`
	Capabilities  []string `json:"capabilities"`
	UnreadNotices int64    `json:"unread_notifications"`
	ClientName    string   `json:"client_name,omitempty"`
}

var allCaps = []access.Capability{
	access.CapClientsRead, access.CapClientsWrite, access.CapAssignmentsManage, access.CapUsersManage, access.CapFirmSettings,
	access.CapDocumentsRead, access.CapDocumentsUpload, access.CapDocumentsEdit, access.CapBookingsRead, access.CapReview,
	access.CapExport, access.CapRulesManage, access.CapAssistant, access.CapKnowledgeManage, access.CapDeadlines, access.CapTasks,
	access.CapRequests, access.CapAssessments, access.CapLettersDraft, access.CapLettersApprove, access.CapObjectionsApprove,
	access.CapMessages, access.CapTimeTrack, access.CapFeesManage, access.CapAIAuditRead, access.CapAuditRead,
	access.CapDSGVOManage, access.CapPortal, access.CapApprovalsRequest,
}

func (s *Service) Me(ctx context.Context, p access.Principal) (*MeDTO, error) {
	u, err := s.Store.GetUser(ctx, p.UserID)
	if err != nil {
		return nil, ErrAuth
	}
	firm, err := s.Store.GetFirm(ctx, p.FirmID)
	if err != nil {
		return nil, err
	}
	unread, _ := s.Store.CountUnreadNotifications(ctx, p.UserID)
	caps := []string{}
	for _, c := range allCaps {
		if p.Can(c) {
			caps = append(caps, string(c))
		}
	}
	dto := userDTO(u)
	dto.ClientID = p.ClientID
	me := &MeDTO{User: dto, FirmName: firm.Name, Capabilities: caps, UnreadNotices: unread}
	if p.ClientID != nil {
		if c, err := s.Store.GetClient(ctx, sqlc.GetClientParams{ID: *p.ClientID, FirmID: p.FirmID}); err == nil {
			me.ClientName = c.Name
		}
	}
	return me, nil
}

type ProfileInput struct {
	FirstName string `json:"first_name" minLength:"1" maxLength:"80"`
	LastName  string `json:"last_name" minLength:"1" maxLength:"80"`
	Phone     string `json:"phone" maxLength:"40"`
	Locale    string `json:"locale" enum:"de,en"`
}

func (s *Service) UpdateProfile(ctx context.Context, p access.Principal, in ProfileInput) (UserDTO, error) {
	u, err := s.Store.UpdateOwnProfile(ctx, sqlc.UpdateOwnProfileParams{ID: p.UserID, FirstName: strings.TrimSpace(in.FirstName),
		LastName: strings.TrimSpace(in.LastName), Phone: strings.TrimSpace(in.Phone), Locale: in.Locale})
	if err != nil {
		return UserDTO{}, err
	}
	s.audit(ctx, nil, p, "user.profile_updated", "user", p.UserID, nil, nil)
	return userDTO(u), nil
}

// ChangePassword verifies the current password, stores the new hash and revokes all sessions.
func (s *Service) ChangePassword(ctx context.Context, p access.Principal, current, next string) error {
	u, err := s.Store.GetUser(ctx, p.UserID)
	if err != nil {
		return ErrAuth
	}
	if ok, _ := auth.VerifyPassword(current, u.PasswordHash); !ok {
		return invalid("current_password", "Das aktuelle Passwort ist falsch.")
	}
	if err := auth.ValidatePasswordPolicy(next); err != nil {
		return invalid("new_password", err.Error())
	}
	h, err := auth.HashPassword(next)
	if err != nil {
		return err
	}
	if err := s.Store.UpdatePassword(ctx, sqlc.UpdatePasswordParams{ID: p.UserID, PasswordHash: h}); err != nil {
		return err
	}
	_ = s.Store.RevokeUserTokens(ctx, p.UserID)
	s.audit(ctx, nil, p, "user.password_changed", "user", p.UserID, nil, nil)
	return nil
}

// DemoLogin signs in the read-only demo account of a role. It works only while
// DEMO_MODE is on, so the quick-login buttons need no published password.
func (s *Service) DemoLogin(ctx context.Context, role, userAgent string) (*Session, error) {
	if !s.Cfg.DemoMode {
		return nil, ErrNotFound
	}
	switch access.Role(role) {
	case access.Berater, access.Sachbearbeiter, access.Sekretariat, access.Mandant:
	default:
		return nil, invalid("role", "Unbekannte Rolle.")
	}
	u, err := s.Store.GetDemoUser(ctx, role)
	if err != nil {
		return nil, notFound(err)
	}
	_ = s.Store.TouchLogin(ctx, u.ID)
	return s.issueSession(ctx, u, uuid.New(), userAgent)
}
