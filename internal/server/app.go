package server

import (
	"nolsatu-api/internal/modules/auth"
	"nolsatu-api/internal/modules/content"
	"nolsatu-api/internal/modules/submission"
	"nolsatu-api/internal/modules/useradmin"
	platformauth "nolsatu-api/internal/platform/auth"
	"nolsatu-api/internal/platform/config"
	"nolsatu-api/internal/platform/db"
	"nolsatu-api/internal/platform/storage"

	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/rs/zerolog"
)

// App holds the wire-up of all modules and shared infrastructure.
type App struct {
	Cfg     *config.Config
	Log     zerolog.Logger
	Pool    *pgxpool.Pool
	Q       *db.Queries
	AuthMgr *platformauth.Manager
	Storage *storage.Crabvault

	AuthModule       *auth.Module
	ContentModule    *content.Module
	SubmissionModule *submission.Module
	UserAdminModule  *useradmin.Module
}

// New wires every dependency together.
func New(cfg *config.Config, log zerolog.Logger, pool *pgxpool.Pool) (*App, error) {
	q := db.New(pool)
	authMgr := platformauth.NewManager(cfg.JWTSecret, cfg.JWTExpiresIn, cfg.JWTRefreshExpiresIn)
	store := storage.NewWithBucket(cfg.StorageURL, cfg.StorageKey, cfg.StorageBucket)

	contentModule := content.New(q)
	submissionModule := submission.New(q, contentModule.Service, store, cfg)

	// Content derives chapter progress from submissions; wire the index once
	// both modules exist so neither depends on the other's concrete type.
	contentModule.Service.WithSubmissionIndex(submissionModule.Service)

	return &App{
		Cfg:              cfg,
		Log:              log,
		Pool:             pool,
		Q:                q,
		AuthMgr:          authMgr,
		Storage:          store,
		AuthModule:       auth.New(q, authMgr, cfg),
		ContentModule:    contentModule,
		SubmissionModule: submissionModule,
		UserAdminModule:  useradmin.New(q),
	}, nil
}
