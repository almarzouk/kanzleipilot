package httpapi

import (
	"context"

	"github.com/danielgtaylor/huma/v2"
	"github.com/google/uuid"

	"github.com/almarzouk/kanzleipilot/api/internal/access"
	"github.com/almarzouk/kanzleipilot/api/internal/db/sqlc"
	"github.com/almarzouk/kanzleipilot/api/internal/service"
)

type clientSub struct {
	ClientPath
	ID uuid.UUID `path:"id"`
}

func (s *Server) registerClients(api huma.API) {
	const tag = "Mandanten"
	type listQuery struct {
		PageQuery
		Q         string `query:"q" maxLength:"80"`
		Status    string `query:"status" enum:"active,onboarding,paused,terminated"`
		LegalForm string `query:"legal_form" maxLength:"20"`
		Sort      string `query:"sort" enum:"name,client_no,reviews" default:"name"`
	}
	handle(api, op(GET, "/clients", "listClients", "Mandanten (Sachbearbeitung: nur zugeordnete)", tag), func(ctx context.Context, p access.Principal, in *listQuery) (service.Page[sqlc.ListClientsRow], error) {
		return s.svc.ListClients(ctx, p, service.ClientFilter{Q: in.Q, Status: in.Status, LegalForm: in.LegalForm, Sort: in.Sort}, in.req())
	})
	handle(api, created(op(POST, "/clients", "createClient", "Mandant anlegen (inkl. Steuerjahr und Fristen)", tag)), func(ctx context.Context, p access.Principal, in *struct{ Body service.ClientInput }) (sqlc.Client, error) {
		return s.svc.CreateClient(ctx, p, in.Body)
	})
	handle(api, op(GET, "/clients/{client_id}", "getClient", "Mandantenakte", tag), func(ctx context.Context, p access.Principal, in *ClientPath) (*service.ClientDetail, error) {
		return s.svc.GetClient(ctx, p, in.ClientID)
	})
	handle(api, op(PUT, "/clients/{client_id}", "updateClient", "Mandant ändern", tag), func(ctx context.Context, p access.Principal, in *struct {
		ClientPath
		Body service.ClientInput
	}) (sqlc.Client, error) {
		return s.svc.UpdateClient(ctx, p, in.ClientID, in.Body)
	})
	handle(api, created(op(POST, "/clients/{client_id}/contacts", "createContact", "Ansprechpartner hinzufügen", tag)), func(ctx context.Context, p access.Principal, in *struct {
		ClientPath
		Body service.ContactInput
	}) (sqlc.ClientContact, error) {
		return s.svc.CreateContact(ctx, p, in.ClientID, in.Body)
	})
	handleNC(api, op(DELETE, "/clients/{client_id}/contacts/{id}", "deleteContact", "Ansprechpartner entfernen", tag), func(ctx context.Context, p access.Principal, in *clientSub) error {
		return s.svc.DeleteContact(ctx, p, in.ClientID, in.ID)
	})
	handle(api, op(PUT, "/clients/{client_id}/tax-years/{year}", "upsertTaxYear", "Steuerjahr und erklärte Werte", tag), func(ctx context.Context, p access.Principal, in *struct {
		ClientPath
		Year int `path:"year" minimum:"2015" maximum:"2100"`
		Body service.TaxYearInput
	}) (sqlc.TaxYear, error) {
		return s.svc.UpsertTaxYear(ctx, p, in.ClientID, in.Year, in.Body)
	})
	handle(api, created(op(POST, "/clients/{client_id}/engagements", "createEngagement", "Auftrag anlegen", tag)), func(ctx context.Context, p access.Principal, in *struct {
		ClientPath
		Body service.EngagementInput
	}) (sqlc.Engagement, error) {
		return s.svc.CreateEngagement(ctx, p, in.ClientID, in.Body)
	})
	handleNC(api, op(POST, "/clients/{client_id}/engagements/{id}/end", "endEngagement", "Auftrag beenden", tag), func(ctx context.Context, p access.Principal, in *struct {
		clientSub
		Body struct {
			EndsOn service.Date `json:"ends_on"`
		}
	}) error {
		return s.svc.EndEngagement(ctx, p, in.ClientID, in.ID, in.Body.EndsOn.Time)
	})
	handle(api, created(op(POST, "/clients/{client_id}/portal-users", "createPortalUser", "Portalzugang für Mandanten anlegen", tag)), func(ctx context.Context, p access.Principal, in *struct {
		ClientPath
		Body service.PortalUserInput
	}) (service.UserDTO, error) {
		return s.svc.CreatePortalUser(ctx, p, in.ClientID, in.Body)
	})
	handle(api, op(GET, "/clients/{client_id}/rules", "listBookingRules", "Gelernte Kontierungsregeln", tag), func(ctx context.Context, p access.Principal, in *ClientPath) ([]sqlc.ListBookingRulesRow, error) {
		return s.svc.ListBookingRules(ctx, p, in.ClientID)
	})
	handleNC(api, op(DELETE, "/clients/{client_id}/rules/{id}", "deactivateBookingRule", "Regel deaktivieren", tag), func(ctx context.Context, p access.Principal, in *clientSub) error {
		return s.svc.DeactivateBookingRule(ctx, p, in.ClientID, in.ID)
	})
	handle(api, op(GET, "/clients/{client_id}/assignments", "listClientAssignments", "Zuständigkeiten", tag), func(ctx context.Context, p access.Principal, in *ClientPath) ([]sqlc.ListAssignmentsForClientRow, error) {
		return s.svc.ListClientAssignments(ctx, p, in.ClientID)
	})
	handleNC(api, op(PUT, "/clients/{client_id}/assignments", "assignClient", "Mitarbeitende zuordnen", tag), func(ctx context.Context, p access.Principal, in *struct {
		ClientPath
		Body service.AssignmentInput
	}) error {
		return s.svc.Assign(ctx, p, in.ClientID, in.Body)
	})
	handleNC(api, op(DELETE, "/clients/{client_id}/assignments/{id}", "unassignClient", "Zuordnung entfernen (id = Benutzer)", tag), func(ctx context.Context, p access.Principal, in *clientSub) error {
		return s.svc.Unassign(ctx, p, in.ClientID, in.ID)
	})
	type genOut struct {
		Created int `json:"created"`
	}
	handle(api, op(POST, "/clients/{client_id}/deadlines/generate", "generateDeadlines", "Fristen eines Jahres erzeugen (idempotent)", tag), func(ctx context.Context, p access.Principal, in *struct {
		ClientPath
		Body struct {
			Year int `json:"year" minimum:"2015" maximum:"2100"`
		}
	}) (genOut, error) {
		n, err := s.svc.GenerateDeadlines(ctx, p, in.ClientID, in.Body.Year)
		return genOut{n}, err
	})
	handle(api, op(GET, "/clients/{client_id}/upload-batches", "listUploadBatches", "Upload-Vorgänge", tag), func(ctx context.Context, p access.Principal, in *ClientPath) ([]sqlc.ListUploadBatchesRow, error) {
		return s.svc.ListUploadBatches(ctx, p, in.ClientID)
	})

	const ptag = "Datenschutz"
	handleFile(api, op(GET, "/clients/{client_id}/dsgvo-export", "exportClientData", "Auskunft nach Art. 15 DSGVO (JSON)", ptag), func(ctx context.Context, p access.Principal, in *ClientPath) (*FileOut, error) {
		b, name, err := s.svc.ExportClientData(ctx, p, in.ClientID)
		if err != nil {
			return nil, err
		}
		return fileOut(b, name, "application/json", false), nil
	})
	handle(api, op(POST, "/clients/{client_id}/erase", "eraseClient", "Löschung nach Art. 17 DSGVO (Aufbewahrungspflichten bleiben)", ptag), func(ctx context.Context, p access.Principal, in *struct {
		ClientPath
		Body service.ErasureInput
	}) (*service.ErasureResult, error) {
		return s.svc.EraseClient(ctx, p, in.ClientID, in.Body)
	})
	handle(api, op(GET, "/dsgvo-requests", "listDSGVORequests", "Datenschutzanfragen", ptag), func(ctx context.Context, p access.Principal, _ *none) ([]sqlc.ListDSGVORequestsRow, error) {
		return s.svc.ListDSGVORequests(ctx, p)
	})
	handle(api, created(op(POST, "/dsgvo-requests", "createDSGVORequest", "Datenschutzanfrage stellen (Mandant)", ptag)), func(ctx context.Context, p access.Principal, in *struct{ Body service.DSGVORequestInput }) (sqlc.DsgvoRequest, error) {
		return s.svc.CreateDSGVORequest(ctx, p, in.Body)
	})
	handle(api, op(POST, "/dsgvo-requests/{id}/close", "closeDSGVORequest", "Anfrage abschließen oder ablehnen", ptag), func(ctx context.Context, p access.Principal, in *struct {
		IDPath
		Body service.DSGVOCloseInput
	}) (sqlc.DsgvoRequest, error) {
		return s.svc.CloseDSGVORequest(ctx, p, in.ID, in.Body)
	})
}
