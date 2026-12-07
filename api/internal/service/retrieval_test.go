package service

import (
	"testing"

	"github.com/google/uuid"

	"github.com/almarzouk/kanzleipilot/api/internal/db/sqlc"
)

func TestFTSQueryKeepsOnlyWords(t *testing.T) {
	got := ftsQuery("Wie hoch war das Kontoführungsentgelt? ' | & !() -- Kontoführungsentgelt 2026")
	want := "wie | hoch | war | das | kontoführungsentgelt | 2026"
	if got != want {
		t.Fatalf("ftsQuery = %q, want %q", got, want)
	}
	if ftsQuery("?! a b") != "" {
		t.Fatal("short tokens must be dropped")
	}
}

func TestFusePrefersChunksFoundByBothSearches(t *testing.T) {
	a, b, c := uuid.New(), uuid.New(), uuid.New()
	vec := []sqlc.SearchChunksRow{{ID: a, Title: "a"}, {ID: b, Title: "b"}}
	text := []sqlc.SearchChunksTextRow{{ID: b, Title: "b"}, {ID: c, Title: "c"}}
	got := fuse(vec, text, 2)
	if len(got) != 2 || got[0].ID != b {
		t.Fatalf("expected b first, got %+v", got)
	}
	if got[0].Score <= 0 || got[0].Score > 1 {
		t.Fatalf("score not scaled: %v", got[0].Score)
	}
}
