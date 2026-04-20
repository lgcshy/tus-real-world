package app

import (
	"context"
	"fmt"
	"net/http"
	"os"
	"path/filepath"
	"time"

	"tus-real-word/internal/server/cleanup"
	"tus-real-word/internal/server/config"
	"tus-real-word/internal/server/httpapi"
	"tus-real-word/internal/server/store"
	"tus-real-word/internal/server/upload"
)

type App struct {
	handler http.Handler
	db      *store.SQLite
	cleaner *cleanup.Cleaner
}

func New(cfg config.Config, now func() time.Time) (*App, error) {
	if now == nil {
		now = func() time.Time { return time.Now().UTC() }
	}

	if err := os.MkdirAll(cfg.DataDir, 0o755); err != nil {
		return nil, fmt.Errorf("create data dir: %w", err)
	}

	db, err := store.NewSQLite(filepath.Join(cfg.DataDir, "meta.db"))
	if err != nil {
		return nil, fmt.Errorf("init metadata db: %w", err)
	}

	tus, err := upload.NewTusServiceFromConfig(cfg, now)
	if err != nil {
		_ = db.Close()
		return nil, fmt.Errorf("init tus service: %w", err)
	}

	api := httpapi.NewAPI(cfg, db, tus, now)
	router := httpapi.NewRouter(cfg.BasePath, api, tus.Handler())

	return &App{
		handler: router,
		db:      db,
		cleaner: cleanup.New(db, tus, now),
	}, nil
}

func (a *App) Handler() http.Handler {
	return a.handler
}

func (a *App) StartCleanup(ctx context.Context, interval time.Duration) {
	go a.cleaner.Start(ctx, interval)
}

func (a *App) CleanupNow(ctx context.Context) (int, error) {
	return a.cleaner.RunOnce(ctx)
}

func (a *App) Close() error {
	return a.db.Close()
}
