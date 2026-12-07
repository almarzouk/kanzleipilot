package service

import (
	"context"
	"encoding/json"
	"regexp"
	"strings"
	"time"

	"github.com/google/uuid"

	"github.com/almarzouk/kanzleipilot/api/internal/access"
	"github.com/almarzouk/kanzleipilot/api/internal/auth"
	"github.com/almarzouk/kanzleipilot/api/internal/db/sqlc"
)

type ClientFilter struct {
	Q         string
	Status    string
	LegalForm string
	Sort      string
}

func (s *Service) ListClients(ctx context.Context, p access.Principal, f ClientFilter, pr PageReq) (Page[sqlc.ListClientsRow], error) {
	var out Page[sqlc.ListClientsRow]
	if err := p.Require(access.CapClientsRead); err != nil {
		return out, err
	}
	rows, err := s.Store.ListClients(ctx, sqlc.ListClientsParams{FirmID: p.FirmID, RestrictUser: p.RestrictUser(), Q: strPtr(f.Q),
		Status: strPtr(f.Status), LegalForm: strPtr(f.LegalForm), Sort: f.Sort, Lim: pr.Limit(), Off: pr.Offset()})
	if err != nil {
		return out, err
	}
	total, err := s.Store.CountClients(ctx, sqlc.CountClientsParams{FirmID: p.FirmID, RestrictUser: p.RestrictUser(), Q: strPtr(f.Q),
		Status: strPtr(f.Status), LegalForm: strPtr(f.LegalForm)})
	return Page[sqlc.ListClientsRow]{Items: rows, Total: total, Page: pr.Page, PerPage: pr.PerPage}, err
}

type ClientDetail struct {
	Client      sqlc.GetClientRow                  `json:"client"`
	Stats       sqlc.ClientStatsRow                `json:"stats"`
	Contacts    []sqlc.ClientContact               `json:"contacts"`
	TaxYears    []sqlc.ListTaxYearsRow             `json:"tax_years"`
	Engagements []sqlc.Engagement                  `json:"engagements"`
	Assignments []sqlc.ListAssignmentsForClientRow `json:"assignments"`
	PortalUsers []sqlc.ListClientUsersRow          `json:"portal_users"`
}

func (s *Service) GetClient(ctx context.Context, p access.Principal, id uuid.UUID) (*ClientDetail, error) {
	if err := s.clientScope(ctx, p, id, access.CapClientsRead); err != nil {
		return nil, err
	}
	c, err := s.Store.GetClient(ctx, sqlc.GetClientParams{ID: id, FirmID: p.FirmID})
	if err != nil {
		return nil, notFound(err)
	}
	d := &ClientDetail{Client: c}
	if d.Stats, err = s.Store.ClientStats(ctx, id); err != nil {
		return nil, err
	}
	if d.Contacts, err = s.Store.ListContacts(ctx, id); err != nil {
		return nil, err
	}
	if d.TaxYears, err = s.Store.ListTaxYears(ctx, id); err != nil {
		return nil, err
	}
	if d.Engagements, err = s.Store.ListEngagements(ctx, id); err != nil {
		return nil, err
	}
	if d.Assignments, err = s.Store.ListAssignmentsForClient(ctx, id); err != nil {
		return nil, err
	}
	if d.PortalUsers, err = s.Store.ListClientUsers(ctx, id); err != nil {
		return nil, err
	}
	return d, nil
}

type ClientInput struct {
	Name               string     `json:"name" minLength:"2" maxLength:"160"`
	LegalForm          string     `json:"legal_form" enum:"Einzelunternehmen,Freiberufler,GbR,GmbH,UG (haftungsbeschränkt),GmbH & Co. KG,OHG,Privatperson,e.V."`
	Industry           string     `json:"industry" maxLength:"80"`
	Street             string     `json:"street" maxLength:"120"`
	Zip                string     `json:"zip" maxLength:"5"`
	City               string     `json:"city" maxLength:"80"`
	Email              string     `json:"email" maxLength:"120"`
	Phone              string     `json:"phone" maxLength:"40"`
	TaxNumber          string     `json:"tax_number" maxLength:"20"`
	VatID              string     `json:"vat_id" maxLength:"14"`
	Iban               string     `json:"iban" maxLength:"34"`
	Chart              string     `json:"chart" enum:"SKR03,SKR04"`
	VatPeriod          string     `json:"vat_period" enum:"monthly,quarterly,yearly"`
	PermanentExtension bool       `json:"permanent_extension"`
	Status             string     `json:"status" enum:"active,onboarding,paused,terminated"`
	ResponsibleID      *uuid.UUID `json:"responsible_id,omitempty"`
	Notes              string     `json:"notes" maxLength:"2000"`
}

var (
	reZip   = regexp.MustCompile(`^\d{5}$`)
	reVatID = regexp.MustCompile(`^DE\d{9}$`)
)

// ValidIBAN checks length, country and the ISO 13616 mod-97 checksum.
func ValidIBAN(iban string) bool {
	iban = strings.ToUpper(strings.ReplaceAll(iban, " ", ""))
	if len(iban) < 15 || len(iban) > 34 {
		return false
	}
	if strings.HasPrefix(iban, "DE") && len(iban) != 22 {
		return false
	}
	r := iban[4:] + iban[:4]
	rem := 0
	for _, ch := range r {
		switch {
		case ch >= '0' && ch <= '9':
			rem = (rem*10 + int(ch-'0')) % 97
		case ch >= 'A' && ch <= 'Z':
			v := int(ch-'A') + 10
			rem = (rem*100 + v) % 97
		default:
			return false
		}
	}
	return rem == 1
}

func (in *ClientInput) normalize() error {
	in.Name = strings.TrimSpace(in.Name)
	in.Iban = strings.ToUpper(strings.ReplaceAll(in.Iban, " ", ""))
	in.VatID = strings.ToUpper(strings.ReplaceAll(in.VatID, " ", ""))
	in.Email = strings.ToLower(strings.TrimSpace(in.Email))
	if in.Zip != "" && !reZip.MatchString(in.Zip) {
		return invalid("zip", "Die Postleitzahl muss fünfstellig sein.")
	}
	if in.VatID != "" && !reVatID.MatchString(in.VatID) {
		return invalid("vat_id", "Die USt-IdNr. hat das Format DE123456789.")
	}
	if in.Iban != "" && !ValidIBAN(in.Iban) {
		return invalid("iban", "Die IBAN ist ungültig (Prüfziffer).")
	}
	if in.Email != "" && !validEmail(in.Email) {
		return invalid("email", "Bitte eine gültige E-Mail-Adresse angeben.")
	}
	return nil
}

func (s *Service) checkResponsible(ctx context.Context, p access.Principal, id *uuid.UUID) error {
	if id == nil {
		return nil
	}
	u, err := s.Store.GetUserInFirm(ctx, sqlc.GetUserInFirmParams{ID: *id, FirmID: p.FirmID})
	if err != nil || !access.Role(u.Role).Internal() {
		return invalid("responsible_id", "Unbekannte verantwortliche Person.")
	}
	return nil
}

func (s *Service) CreateClient(ctx context.Context, p access.Principal, in ClientInput) (sqlc.Client, error) {
	if err := p.Require(access.CapClientsWrite); err != nil {
		return sqlc.Client{}, err
	}
	if err := in.normalize(); err != nil {
		return sqlc.Client{}, err
	}
	if err := s.checkResponsible(ctx, p, in.ResponsibleID); err != nil {
		return sqlc.Client{}, err
	}
	var c sqlc.Client
	err := s.Store.Tx(ctx, func(q *sqlc.Queries) error {
		no, err := q.NextClientNo(ctx, p.FirmID)
		if err != nil {
			return err
		}
		c, err = q.CreateClient(ctx, sqlc.CreateClientParams{FirmID: p.FirmID, ClientNo: no, Name: in.Name, LegalForm: in.LegalForm,
			Industry: in.Industry, Street: in.Street, Zip: in.Zip, City: in.City, Email: in.Email, Phone: in.Phone, TaxNumber: in.TaxNumber,
			VatID: in.VatID, Iban: in.Iban, Chart: in.Chart, VatPeriod: in.VatPeriod, PermanentExtension: in.PermanentExtension,
			Status: in.Status, ResponsibleID: in.ResponsibleID, Notes: in.Notes})
		if err != nil {
			return err
		}
		if in.ResponsibleID != nil {
			if err := q.UpsertAssignment(ctx, sqlc.UpsertAssignmentParams{ClientID: c.ID, UserID: *in.ResponsibleID, Role: "leitung"}); err != nil {
				return err
			}
		}
		year := s.today().Year()
		if _, err := q.UpsertTaxYear(ctx, sqlc.UpsertTaxYearParams{ClientID: c.ID, Year: int32(year), //nolint:gosec // calendar year
			Status: "open", Declared: json.RawMessage("{}")}); err != nil {
			return err
		}
		if _, err := s.generateDeadlines(ctx, q, p.FirmID, c.ID, year); err != nil {
			return err
		}
		s.audit(ctx, q, p, "client.created", "client", c.ID, &c.ID, map[string]any{"name": c.Name})
		return nil
	})
	return c, err
}

func (s *Service) UpdateClient(ctx context.Context, p access.Principal, id uuid.UUID, in ClientInput) (sqlc.Client, error) {
	if err := s.clientScope(ctx, p, id, access.CapClientsWrite); err != nil {
		return sqlc.Client{}, err
	}
	if err := in.normalize(); err != nil {
		return sqlc.Client{}, err
	}
	if err := s.checkResponsible(ctx, p, in.ResponsibleID); err != nil {
		return sqlc.Client{}, err
	}
	c, err := s.Store.UpdateClient(ctx, sqlc.UpdateClientParams{ID: id, FirmID: p.FirmID, Name: in.Name, LegalForm: in.LegalForm,
		Industry: in.Industry, Street: in.Street, Zip: in.Zip, City: in.City, Email: in.Email, Phone: in.Phone, TaxNumber: in.TaxNumber,
		VatID: in.VatID, Iban: in.Iban, Chart: in.Chart, VatPeriod: in.VatPeriod, PermanentExtension: in.PermanentExtension,
		Status: in.Status, ResponsibleID: in.ResponsibleID, Notes: in.Notes})
	if err != nil {
		return c, notFound(err)
	}
	s.audit(ctx, nil, p, "client.updated", "client", id, &id, nil)
	return c, nil
}

type ContactInput struct {
	Name     string `json:"name" minLength:"2" maxLength:"120"`
	Function string `json:"function" maxLength:"80"`
	Email    string `json:"email" maxLength:"120"`
	Phone    string `json:"phone" maxLength:"40"`
}

func (s *Service) CreateContact(ctx context.Context, p access.Principal, clientID uuid.UUID, in ContactInput) (sqlc.ClientContact, error) {
	if err := s.clientScope(ctx, p, clientID, access.CapClientsRead); err != nil {
		return sqlc.ClientContact{}, err
	}
	if !p.Role.Internal() {
		return sqlc.ClientContact{}, ErrForbidden
	}
	if in.Email != "" && !validEmail(strings.TrimSpace(in.Email)) {
		return sqlc.ClientContact{}, invalid("email", "Bitte eine gültige E-Mail-Adresse angeben.")
	}
	c, err := s.Store.CreateContact(ctx, sqlc.CreateContactParams{ClientID: clientID, Name: strings.TrimSpace(in.Name), Function: in.Function, Email: strings.TrimSpace(in.Email), Phone: in.Phone})
	if err == nil {
		s.audit(ctx, nil, p, "contact.created", "client_contact", c.ID, &clientID, nil)
	}
	return c, err
}

func (s *Service) DeleteContact(ctx context.Context, p access.Principal, clientID, id uuid.UUID) error {
	if err := s.clientScope(ctx, p, clientID, access.CapClientsRead); err != nil {
		return err
	}
	if !p.Role.Internal() {
		return ErrForbidden
	}
	n, err := s.Store.DeleteContact(ctx, sqlc.DeleteContactParams{ID: id, ClientID: clientID})
	if err != nil {
		return err
	}
	if n == 0 {
		return ErrNotFound
	}
	s.audit(ctx, nil, p, "contact.deleted", "client_contact", id, &clientID, nil)
	return nil
}

type TaxYearInput struct {
	Status   string           `json:"status" enum:"open,in_progress,filed,assessed,closed"`
	Declared map[string]int64 `json:"declared" doc:"Erklärte Werte in Cent, z. B. festgesetzte_est"`
	FiledAt  *Date            `json:"filed_at,omitempty"`
	Notes    string           `json:"notes" maxLength:"2000"`
}

func (s *Service) UpsertTaxYear(ctx context.Context, p access.Principal, clientID uuid.UUID, year int, in TaxYearInput) (sqlc.TaxYear, error) {
	if err := s.clientScope(ctx, p, clientID, access.CapAssessments); err != nil {
		return sqlc.TaxYear{}, err
	}
	if year < 2015 || year > s.today().Year()+1 {
		return sqlc.TaxYear{}, invalid("year", "Ungültiges Steuerjahr.")
	}
	if in.Declared == nil {
		in.Declared = map[string]int64{}
	}
	b, _ := json.Marshal(in.Declared)
	ty, err := s.Store.UpsertTaxYear(ctx, sqlc.UpsertTaxYearParams{ClientID: clientID, Year: int32(year), //nolint:gosec // calendar year
		Status: in.Status, Declared: b, FiledAt: in.FiledAt.ptr(), Notes: in.Notes})
	if err == nil {
		s.audit(ctx, nil, p, "tax_year.saved", "tax_year", ty.ID, &clientID, map[string]any{"year": year, "status": in.Status})
	}
	return ty, err
}

type EngagementInput struct {
	Kind            string `json:"kind" enum:"fibu,lohn,jahresabschluss,est,ust,beratung"`
	StartsOn        Date   `json:"starts_on"`
	EndsOn          *Date  `json:"ends_on,omitempty"`
	MonthlyFeeCents int32  `json:"monthly_fee_cents" minimum:"0"`
	Notes           string `json:"notes" maxLength:"1000"`
}

func (s *Service) CreateEngagement(ctx context.Context, p access.Principal, clientID uuid.UUID, in EngagementInput) (sqlc.Engagement, error) {
	if err := s.clientScope(ctx, p, clientID, access.CapClientsWrite); err != nil {
		return sqlc.Engagement{}, err
	}
	if in.EndsOn != nil && in.EndsOn.Before(in.StartsOn.Time) {
		return sqlc.Engagement{}, invalid("ends_on", "Das Ende liegt vor dem Beginn.")
	}
	e, err := s.Store.CreateEngagement(ctx, sqlc.CreateEngagementParams{ClientID: clientID, Kind: in.Kind, StartsOn: dateOnly(in.StartsOn.Time), EndsOn: in.EndsOn.ptr(), MonthlyFeeCents: in.MonthlyFeeCents, Notes: in.Notes})
	if err == nil {
		s.audit(ctx, nil, p, "engagement.created", "engagement", e.ID, &clientID, map[string]any{"kind": in.Kind})
	}
	return e, err
}

func (s *Service) EndEngagement(ctx context.Context, p access.Principal, clientID, id uuid.UUID, endsOn time.Time) error {
	if err := s.clientScope(ctx, p, clientID, access.CapClientsWrite); err != nil {
		return err
	}
	n, err := s.Store.EndEngagement(ctx, sqlc.EndEngagementParams{ID: id, ClientID: clientID, EndsOn: ptrTime(dateOnly(endsOn))})
	if err != nil {
		return err
	}
	if n == 0 {
		return ErrNotFound
	}
	s.audit(ctx, nil, p, "engagement.ended", "engagement", id, &clientID, nil)
	return nil
}

func ptrTime(t time.Time) *time.Time { return &t }

type PortalUserInput struct {
	Email     string `json:"email" maxLength:"120"`
	FirstName string `json:"first_name" minLength:"1" maxLength:"80"`
	LastName  string `json:"last_name" minLength:"1" maxLength:"80"`
	Password  string `json:"password" minLength:"12" maxLength:"256"`
}

// CreatePortalUser gives a client a Mandantenportal login.
func (s *Service) CreatePortalUser(ctx context.Context, p access.Principal, clientID uuid.UUID, in PortalUserInput) (UserDTO, error) {
	if err := s.clientScope(ctx, p, clientID, access.CapClientsWrite); err != nil {
		return UserDTO{}, err
	}
	in.Email = strings.ToLower(strings.TrimSpace(in.Email))
	if !validEmail(in.Email) {
		return UserDTO{}, invalid("email", "Bitte eine gültige E-Mail-Adresse angeben.")
	}
	if err := auth.ValidatePasswordPolicy(in.Password); err != nil {
		return UserDTO{}, invalid("password", err.Error())
	}
	h, err := auth.HashPassword(in.Password)
	if err != nil {
		return UserDTO{}, err
	}
	var u sqlc.User
	err = s.Store.Tx(ctx, func(q *sqlc.Queries) error {
		var err error
		u, err = q.CreateUser(ctx, sqlc.CreateUserParams{FirmID: p.FirmID, Role: string(access.Mandant), Email: in.Email, PasswordHash: h,
			FirstName: in.FirstName, LastName: in.LastName, Locale: "de"})
		if err != nil {
			return err
		}
		return q.LinkClientUser(ctx, sqlc.LinkClientUserParams{ClientID: clientID, UserID: u.ID, IsPrimary: true})
	})
	if isUniqueViolation(err) {
		return UserDTO{}, conflict("Diese E-Mail-Adresse ist bereits vergeben.")
	}
	if err != nil {
		return UserDTO{}, err
	}
	s.audit(ctx, nil, p, "portal_user.created", "user", u.ID, &clientID, nil)
	return userDTO(u), nil
}

func (s *Service) ListBookingRules(ctx context.Context, p access.Principal, clientID uuid.UUID) ([]sqlc.ListBookingRulesRow, error) {
	if err := s.clientScope(ctx, p, clientID, access.CapBookingsRead); err != nil {
		return nil, err
	}
	return s.Store.ListBookingRules(ctx, clientID)
}

func (s *Service) DeactivateBookingRule(ctx context.Context, p access.Principal, clientID, id uuid.UUID) error {
	if err := s.clientScope(ctx, p, clientID, access.CapRulesManage); err != nil {
		return err
	}
	n, err := s.Store.DeactivateBookingRule(ctx, sqlc.DeactivateBookingRuleParams{ID: id, ClientID: clientID})
	if err != nil {
		return err
	}
	if n == 0 {
		return ErrNotFound
	}
	s.audit(ctx, nil, p, "rule.deactivated", "booking_rule", id, &clientID, nil)
	return nil
}
