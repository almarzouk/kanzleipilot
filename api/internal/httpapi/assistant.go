package httpapi

import (
	"context"
	"errors"
	"strings"

	"github.com/danielgtaylor/huma/v2"
	"github.com/danielgtaylor/huma/v2/sse"

	"github.com/almarzouk/kanzleipilot/api/internal/access"
	"github.com/almarzouk/kanzleipilot/api/internal/db/sqlc"
	"github.com/almarzouk/kanzleipilot/api/internal/service"
)

type StreamStatus struct {
	Stage string `json:"stage" enum:"retrieving,answering"`
}

type StreamDelta struct {
	Text string `json:"text"`
}

type StreamCitations struct {
	Citations []service.Citation `json:"citations"`
}

type StreamDone struct {
	Result *service.AskResult `json:"result"`
}

func (s *Server) registerAssistant(api huma.API) {
	const tag = "Assistent"
	handle(api, op(GET, "/assistant/sessions", "listChatSessions", "Eigene Verläufe", tag), func(ctx context.Context, p access.Principal, _ *none) ([]sqlc.ListChatSessionsRow, error) {
		return s.svc.ListChatSessions(ctx, p)
	})
	handle(api, created(op(POST, "/assistant/sessions", "createChatSession", "Neuer Verlauf (optional mit Mandantenbezug)", tag)), func(ctx context.Context, p access.Principal, in *struct{ Body service.ChatSessionInput }) (sqlc.ChatSession, error) {
		return s.svc.CreateChatSession(ctx, p, in.Body)
	})
	handle(api, op(GET, "/assistant/sessions/{id}", "getChatSession", "Verlauf mit Quellen", tag), func(ctx context.Context, p access.Principal, in *IDPath) (*service.ChatTranscript, error) {
		return s.svc.GetChatTranscript(ctx, p, in.ID)
	})
	handleNC(api, op(DELETE, "/assistant/sessions/{id}", "deleteChatSession", "Verlauf löschen", tag), func(ctx context.Context, p access.Principal, in *IDPath) error {
		return s.svc.DeleteChatSession(ctx, p, in.ID)
	})
	type askIn struct {
		IDPath
		Body service.AskInput
	}
	handle(api, op(POST, "/assistant/sessions/{id}/ask", "ask", "Frage stellen: Antwort nur aus Unterlagen, mit Quellen", tag), func(ctx context.Context, p access.Principal, in *askIn) (*service.AskResult, error) {
		if err := s.userLimit.check("ask:" + p.UserID.String()); err != nil {
			return nil, err
		}
		return s.svc.Ask(ctx, p, in.ID, in.Body)
	})

	streamOp := op(POST, "/assistant/sessions/{id}/ask/stream", "askStream", "Frage stellen (Server-Sent Events)", tag)
	sse.Register(api, streamOp, map[string]any{
		"status": StreamStatus{}, "citations": StreamCitations{}, "delta": StreamDelta{}, "done": StreamDone{}, "error": Problem{},
	}, func(ctx context.Context, in *askIn, send sse.Sender) {
		sendErr := func(err error) {
			var pr *Problem
			if !errors.As(fail(ctx, err), &pr) {
				pr = newProblem(500, "internal", "Fehler")
			}
			_ = send.Data(*pr)
		}
		p, err := auth(ctx)
		if err != nil {
			sendErr(err)
			return
		}
		if err := s.userLimit.check("ask:" + p.UserID.String()); err != nil {
			sendErr(err)
			return
		}
		_ = send.Data(StreamStatus{Stage: "retrieving"})
		res, err := s.svc.Ask(ctx, p, in.ID, in.Body)
		if err != nil {
			sendErr(err)
			return
		}
		_ = send.Data(StreamCitations{Citations: res.Citations})
		_ = send.Data(StreamStatus{Stage: "answering"})
		// The answer is complete before streaming; it is sent in word groups so
		// the interface can render progressively.
		words := strings.SplitAfter(res.Answer.Content, " ")
		for i := 0; i < len(words); i += 6 {
			end := min(i+6, len(words))
			if err := send.Data(StreamDelta{Text: strings.Join(words[i:end], "")}); err != nil {
				return
			}
		}
		_ = send.Data(StreamDone{Result: res})
	})

	handle(api, op(GET, "/assistant/citations/{id}", "getCitation", "Quelle einer Antwort", tag), func(ctx context.Context, p access.Principal, in *IDPath) (sqlc.GetCitationRow, error) {
		return s.svc.GetCitation(ctx, p, in.ID)
	})

	const ktag = "Wissensbasis"
	type kQuery struct {
		ClientID string `query:"client_id" format:"uuid"`
	}
	handle(api, op(GET, "/knowledge", "listKnowledgeSources", "Quellen (ohne Mandant: Kanzleiwissen)", ktag), func(ctx context.Context, p access.Principal, in *kQuery) ([]sqlc.ListKnowledgeSourcesRow, error) {
		cid, err := optUUID("client_id", in.ClientID)
		if err != nil {
			return nil, err
		}
		return s.svc.ListKnowledgeSources(ctx, p, cid)
	})
	handle(api, created(op(POST, "/knowledge", "addKnowledgeNote", "Kanzleiwissen hinzufügen", ktag)), func(ctx context.Context, p access.Principal, in *struct{ Body service.KnowledgeNoteInput }) (sqlc.KnowledgeSource, error) {
		return s.svc.AddKnowledgeNote(ctx, p, in.Body)
	})
	handleNC(api, op(DELETE, "/knowledge/{id}", "deleteKnowledgeSource", "Kanzleiwissen entfernen", ktag), func(ctx context.Context, p access.Principal, in *IDPath) error {
		return s.svc.DeleteKnowledgeSource(ctx, p, in.ID)
	})
}
