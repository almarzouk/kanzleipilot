package httpapi

import (
	"encoding/json"
	"os"
	"testing"
	"time"

	"github.com/go-chi/chi/v5"

	"github.com/almarzouk/kanzleipilot/api/internal/config"
)

func testServer() *Server {
	return &Server{cfg: &config.Config{MaxUploadBytes: 15 << 20, DemoMode: true, DemoResetAt: "03:30"},
		loginLimit: newLimiter(10, time.Minute), userLimit: newLimiter(30, time.Minute), uploadLimit: newLimiter(60, time.Minute)}
}

// TestOpenAPI registers every operation (huma panics on invalid definitions)
// and writes the spec when UPDATE_OPENAPI is set, for the frontend types.
func TestOpenAPI(t *testing.T) {
	api := NewAPI(chi.NewRouter())
	testServer().registerAPI(api)
	n := 0
	for _, item := range api.OpenAPI().Paths {
		if item.Get != nil {
			n++
		}
		if item.Post != nil {
			n++
		}
		if item.Put != nil {
			n++
		}
		if item.Patch != nil {
			n++
		}
		if item.Delete != nil {
			n++
		}
	}
	if n < 110 {
		t.Fatalf("expected at least 110 operations, got %d", n)
	}
	t.Logf("%d operations", n)
	if path := os.Getenv("UPDATE_OPENAPI"); path != "" {
		b, err := json.MarshalIndent(api.OpenAPI(), "", "  ")
		if err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(path, b, 0o644); err != nil {
			t.Fatal(err)
		}
	}
}
