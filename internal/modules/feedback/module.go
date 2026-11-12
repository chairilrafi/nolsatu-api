package feedback

import "nolsatu-api/internal/platform/db"

// Module bundles the feedback handler and service.
type Module struct {
	Handler *Handler
	Service *Service
}

// New wires the module.
func New(q *db.Queries, cfg Config) *Module {
	svc := NewService(NewRepository(q), cfg)
	return &Module{Handler: NewHandler(svc), Service: svc}
}
