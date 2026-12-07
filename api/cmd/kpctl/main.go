// Command kpctl is the admin tool: migrate, seed (resets all data), openapi.
package main

import (
	"context"
	"encoding/json"
	"fmt"
	"os"

	"github.com/go-chi/chi/v5"

	"github.com/almarzouk/kanzleipilot/api/internal/app"
	"github.com/almarzouk/kanzleipilot/api/internal/httpapi"
	"github.com/almarzouk/kanzleipilot/api/internal/seed"
)

const usage = `kpctl <command>

  migrate   apply database migrations
  seed      DELETE ALL DATA and load the demo office (needs --yes)
  openapi   print the OpenAPI document (no database needed)
`

func main() {
	if len(os.Args) < 2 {
		fmt.Print(usage)
		os.Exit(2)
	}
	ctx := context.Background()
	switch os.Args[1] {
	case "openapi":
		api := httpapi.NewAPI(chi.NewRouter())
		httpapi.Register(api)
		b, _ := json.MarshalIndent(api.OpenAPI(), "", "  ")
		fmt.Println(string(b))
	case "migrate":
		a := mustOpen(ctx)
		defer a.Close()
		fmt.Println("migrations up to date")
	case "seed":
		if len(os.Args) < 3 || os.Args[2] != "--yes" {
			fmt.Fprintln(os.Stderr, "seed deletes every firm, user and document. Run: kpctl seed --yes")
			os.Exit(2)
		}
		a := mustOpen(ctx)
		defer a.Close()
		res, err := seed.Run(ctx, a.Svc, seed.Options{Password: a.Cfg.SeedPassword, Log: a.Log})
		if err != nil {
			fmt.Fprintln(os.Stderr, err)
			os.Exit(1)
		}
		fmt.Printf("seeded: %d users, %d clients, %d documents, %d bookings, %d exports in %s\n",
			res.Users, res.Clients, res.Documents, res.Bookings, res.Exports, res.Took.Round(1e9))
		if a.Cfg.SeedPassword == "" {
			fmt.Println("SEED_PASSWORD is not set: only the demo accounts can sign in.")
		}
	default:
		fmt.Print(usage)
		os.Exit(2)
	}
}

func mustOpen(ctx context.Context) *app.App {
	a, err := app.Open(ctx)
	if err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
	return a
}
