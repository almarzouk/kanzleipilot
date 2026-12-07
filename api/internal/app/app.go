// Package app wires configuration, database, storage and services; it is shared
// by the API server and the kpctl admin tool.
package app

import (
	"context"
	"fmt"
	"log/slog"
	"os"

	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/almarzouk/kanzleipilot/api/internal/aiclient"
	"github.com/almarzouk/kanzleipilot/api/internal/config"
	"github.com/almarzouk/kanzleipilot/api/internal/db"
	"github.com/almarzouk/kanzleipilot/api/internal/service"
	"github.com/almarzouk/kanzleipilot/api/internal/storage"
)

type App struct {
	Cfg  *config.Config
	Log  *slog.Logger
	Pool *pgxpool.Pool
	Svc  *service.Service
}

func Logger(env string) *slog.Logger {
	if env == "production" {
		return slog.New(slog.NewJSONHandler(os.Stdout, &slog.HandlerOptions{Level: slog.LevelInfo}))
	}
	return slog.New(slog.NewTextHandler(os.Stdout, &slog.HandlerOptions{Level: slog.LevelInfo}))
}

// Open loads config, connects, migrates and builds the service.
func Open(ctx context.Context) (*App, error) {
	cfg, err := config.Load()
	if err != nil {
		return nil, err
	}
	log := Logger(cfg.Env)
	pool, err := db.Open(ctx, cfg.DatabaseURL)
	if err != nil {
		return nil, err
	}
	applied, err := db.Migrate(ctx, pool)
	if err != nil {
		pool.Close()
		return nil, fmt.Errorf("migrate: %w", err)
	}
	if len(applied) > 0 {
		log.Info("migrations applied", "versions", applied)
		// Connections opened before the vector extension existed lack its type.
		pool.Reset()
	}
	files, err := storage.NewLocal(cfg.StorageDir)
	if err != nil {
		pool.Close()
		return nil, err
	}
	var ai *aiclient.Client
	if cfg.AIServiceURL != "" {
		ai = aiclient.New(cfg.AIServiceURL, cfg.InternalToken)
	}
	svc := service.New(db.NewStore(pool), files, ai, cfg, log)
	return &App{Cfg: cfg, Log: log, Pool: pool, Svc: svc}, nil
}

func (a *App) Close() { a.Pool.Close() }
