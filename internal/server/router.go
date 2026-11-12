package server

import (
	"net/http"

	"github.com/go-chi/chi/v5"
	"github.com/go-chi/chi/v5/middleware"

	"nolsatu-api/internal/platform/httpserver"
)

// Router builds the HTTP router with all module routes mounted.
func (a *App) Router() http.Handler {
	r := chi.NewRouter()

	r.Use(middleware.RequestID)
	r.Use(middleware.RealIP)
	r.Use(middleware.Recoverer)
	r.Use(a.cors)

	r.Get("/healthz", func(w http.ResponseWriter, _ *http.Request) {
		httpserver.WriteJSON(w, http.StatusOK, map[string]string{"status": "up"}, nil)
	})

	a.AuthModule.Handler.RegisterRoutes(r, a.AuthMgr)
	a.ContentModule.Handler.RegisterRoutes(r, a.AuthMgr)
	a.SubmissionModule.Handler.RegisterRoutes(r, a.AuthMgr)
	a.QuizModule.Handler.RegisterRoutes(r, a.AuthMgr)
	a.UserAdminModule.Handler.RegisterRoutes(r, a.AuthMgr)
	a.FeedbackModule.Handler.RegisterRoutes(r, a.AuthMgr)

	r.NotFound(func(w http.ResponseWriter, _ *http.Request) {
		httpserver.WriteError(w, httpserver.NotFound("Rute tidak ditemukan"))
	})
	r.MethodNotAllowed(func(w http.ResponseWriter, _ *http.Request) {
		httpserver.WriteError(w, httpserver.NewError(http.StatusMethodNotAllowed,
			"METHOD_NOT_ALLOWED", "Metode tidak diizinkan"))
	})

	return r
}

func (a *App) cors(next http.Handler) http.Handler {
	allowed := make(map[string]bool, len(a.Cfg.CORSAllowedOrigins))
	for _, origin := range a.Cfg.CORSAllowedOrigins {
		allowed[origin] = true
	}
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		origin := r.Header.Get("Origin")
		if origin != "" && allowed[origin] {
			w.Header().Set("Access-Control-Allow-Origin", origin)
			w.Header().Set("Vary", "Origin")
			w.Header().Set("Access-Control-Allow-Credentials", "true")
			w.Header().Set("Access-Control-Allow-Methods", "GET,POST,PATCH,DELETE,OPTIONS")
			w.Header().Set("Access-Control-Allow-Headers", "Authorization,Content-Type")
		}
		if r.Method == http.MethodOptions {
			w.WriteHeader(http.StatusNoContent)
			return
		}
		next.ServeHTTP(w, r)
	})
}
