package httpapi

import (
	"context"
	"io"
	"strconv"

	"github.com/danielgtaylor/huma/v2"

	"github.com/almarzouk/kanzleipilot/api/internal/access"
	"github.com/almarzouk/kanzleipilot/api/internal/db/sqlc"
	"github.com/almarzouk/kanzleipilot/api/internal/service"
)

const maxFilesPerUpload = 10

type uploadForm struct {
	Files         []huma.FormFile `form:"files" required:"true" doc:"PDF, JPEG, PNG oder E-Rechnung (XRechnung/ZUGFeRD-XML)"`
	ClientID      string          `form:"client_id" required:"false" doc:"Pflicht für die Kanzlei, im Portal ignoriert"`
	TaxYear       string          `form:"tax_year" required:"false"`
	Channel       string          `form:"channel" required:"false" enum:"portal,camera,office" doc:"Herkunft im Portal: portal oder camera"`
	RequestItemID string          `form:"request_item_id" required:"false"`
}

func (s *Server) registerDocuments(api huma.API) {
	const tag = "Belege"

	up := created(op(POST, "/documents", "uploadDocuments", "Belege hochladen (bis 10 Dateien)", tag))
	up.MaxBodyBytes = s.cfg.MaxUploadBytes*maxFilesPerUpload + 1<<20
	huma.Register(api, up, func(ctx context.Context, in *struct {
		RawBody huma.MultipartFormFiles[uploadForm]
	}) (*Out[[]sqlc.Document], error) {
		p, err := auth(ctx)
		if err != nil {
			return nil, err
		}
		if err := s.uploadLimit.check("up:" + p.UserID.String()); err != nil {
			return nil, err
		}
		form := in.RawBody.Data()
		defer func() {
			for _, f := range form.Files {
				if f.File != nil {
					f.Close()
				}
			}
		}()
		if len(form.Files) > maxFilesPerUpload {
			return nil, newProblem(422, "too_many_files", "Bitte höchstens 10 Dateien auf einmal hochladen.")
		}
		upIn := service.UploadInput{Channel: form.Channel}
		if cid, err := optUUID("client_id", form.ClientID); err != nil {
			return nil, err
		} else if cid != nil {
			upIn.ClientID = *cid
		}
		if form.TaxYear != "" {
			y, err := strconv.Atoi(form.TaxYear)
			if err != nil || y < 2015 || y > 2100 {
				return nil, newProblem(422, "validation_failed", "Ungültiges Steuerjahr.")
			}
			y32 := int32(y)
			upIn.TaxYear = &y32
		}
		if upIn.RequestItemID, err = optUUID("request_item_id", form.RequestItemID); err != nil {
			return nil, err
		}
		for _, f := range form.Files {
			if f.Size > s.cfg.MaxUploadBytes {
				return nil, newProblem(413, "file_too_large", "Die Datei „"+f.Filename+"“ ist größer als erlaubt.")
			}
			upIn.Files = append(upIn.Files, service.UploadFile{Name: f.Filename, Data: io.LimitReader(f.File, s.cfg.MaxUploadBytes+1), Size: f.Size})
		}
		docs, err := s.svc.Upload(ctx, p, upIn)
		return wrap(ctx, docs, err)
	})

	type listQuery struct {
		PageQuery
		ClientID string `query:"client_id" format:"uuid"`
		Status   string `query:"status" enum:"uploaded,processing,needs_review,filed,booked,exported,rejected,failed,duplicate"`
		DocType  string `query:"doc_type" maxLength:"40"`
		TaxYear  int    `query:"tax_year" minimum:"0" maximum:"2100"`
		Q        string `query:"q" maxLength:"80"`
	}
	handle(api, op(GET, "/documents", "listDocuments", "Belege", tag), func(ctx context.Context, p access.Principal, in *listQuery) (service.Page[sqlc.ListDocumentsRow], error) {
		cid, err := optUUID("client_id", in.ClientID)
		if err != nil {
			return service.Page[sqlc.ListDocumentsRow]{}, err
		}
		f := service.DocumentFilter{ClientID: cid, Status: in.Status, DocType: in.DocType, Q: in.Q}
		if in.TaxYear > 0 {
			y := int32(in.TaxYear) //nolint:gosec // validated 0..2100
			f.TaxYear = &y
		}
		return s.svc.ListDocuments(ctx, p, f, in.req())
	})
	type countQuery struct {
		ClientID string `query:"client_id" format:"uuid"`
	}
	handle(api, op(GET, "/documents/status-counts", "documentStatusCounts", "Belege je Status", tag), func(ctx context.Context, p access.Principal, in *countQuery) (map[string]int32, error) {
		cid, err := optUUID("client_id", in.ClientID)
		if err != nil {
			return nil, err
		}
		return s.svc.DocumentStatusCounts(ctx, p, cid)
	})
	handle(api, op(GET, "/documents/{id}", "getDocument", "Beleg mit Feldern, Vorschlägen und Verlauf", tag), func(ctx context.Context, p access.Principal, in *IDPath) (*service.DocumentDetail, error) {
		return s.svc.GetDocument(ctx, p, in.ID)
	})
	handleFile(api, op(GET, "/documents/{id}/file", "getDocumentFile", "Originaldatei", tag), func(ctx context.Context, p access.Principal, in *struct {
		IDPath
		Download bool `query:"download"`
	}) (*FileOut, error) {
		rc, name, mimeType, err := s.svc.OpenDocumentFile(ctx, p, in.ID)
		if err != nil {
			return nil, err
		}
		defer rc.Close()
		b, err := io.ReadAll(io.LimitReader(rc, s.cfg.MaxUploadBytes+1))
		if err != nil {
			return nil, err
		}
		inline := !in.Download && (mimeType == "application/pdf" || mimeType == "image/jpeg" || mimeType == "image/png")
		return fileOut(b, name, mimeType, inline), nil
	})
	handle(api, op(PATCH, "/documents/{id}", "updateDocument", "Titel, Belegart, Steuerjahr ändern", tag), func(ctx context.Context, p access.Principal, in *struct {
		IDPath
		Body service.DocumentMetaInput
	}) (sqlc.Document, error) {
		return s.svc.UpdateDocumentMeta(ctx, p, in.ID, in.Body)
	})
	handle(api, op(PUT, "/documents/{id}/fields", "correctFields", "Erkannte Felder korrigieren", tag), func(ctx context.Context, p access.Principal, in *struct {
		IDPath
		Body []service.FieldCorrection `maxItems:"30"`
	}) (*service.DocumentDetail, error) {
		return s.svc.CorrectFields(ctx, p, in.ID, in.Body)
	})
	handleNC(api, op(POST, "/documents/{id}/reprocess", "reprocessDocument", "Erneut auslesen", tag), func(ctx context.Context, p access.Principal, in *IDPath) error {
		return s.svc.Reprocess(ctx, p, in.ID)
	})
	handleNC(api, op(POST, "/documents/{id}/reject", "rejectDocument", "Beleg zurückweisen", tag), func(ctx context.Context, p access.Principal, in *struct {
		IDPath
		Body struct {
			Reason string `json:"reason" minLength:"3" maxLength:"500"`
		}
	}) error {
		return s.svc.RejectDocument(ctx, p, in.ID, in.Body.Reason)
	})
	handleNC(api, op(POST, "/documents/{id}/duplicate", "resolveDuplicate", "Dublette auflösen", tag), func(ctx context.Context, p access.Principal, in *struct {
		IDPath
		Body struct {
			Keep bool `json:"keep" doc:"true: Beleg behalten, false: als Dublette verwerfen"`
		}
	}) error {
		return s.svc.ResolveDuplicate(ctx, p, in.ID, in.Body.Keep)
	})
}
