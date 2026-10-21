package submission

import (
	"nolsatu-api/internal/modules/content"
	"nolsatu-api/internal/platform/config"
	"nolsatu-api/internal/platform/db"
	"nolsatu-api/internal/platform/storage"
)

// Module bundles the submission handler and service.
type Module struct {
	Handler *Handler
	Service *Service
}

func New(q *db.Queries, contentSvc *content.Service, store *storage.Crabvault, cfg *config.Config) *Module {
	svc := NewService(NewRepository(q), contentSvc, store, cfg)
	return &Module{Handler: NewHandler(svc), Service: svc}
}
