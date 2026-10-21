package useradmin

import "nolsatu-api/internal/platform/db"

// Module bundles the admin user handler and service.
type Module struct {
	Handler *Handler
	Service *Service
}

func New(q *db.Queries) *Module {
	svc := NewService(NewRepository(q))
	return &Module{Handler: NewHandler(svc), Service: svc}
}
