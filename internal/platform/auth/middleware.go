package auth

import (
	"net/http"
	"strings"

	"nolsatu-api/internal/platform/httpserver"
)

// Middleware authenticates the request via a Bearer JWT and stores the
// principal in the request context. Unauthenticated requests get 401.
func (m *Manager) Middleware(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		header := r.Header.Get("Authorization")
		if header == "" {
			httpserver.WriteError(w, httpserver.Unauthorized("Missing Authorization header"))
			return
		}
		parts := strings.SplitN(header, " ", 2)
		if len(parts) != 2 || !strings.EqualFold(parts[0], "Bearer") {
			httpserver.WriteError(w, httpserver.Unauthorized("Invalid Authorization header"))
			return
		}
		claims, err := m.Parse(parts[1])
		if err != nil {
			httpserver.WriteError(w, httpserver.Unauthorized("Invalid or expired token"))
			return
		}
		if claims.TokenUse == "refresh" {
			httpserver.WriteError(w, httpserver.Unauthorized("Refresh token cannot access this resource"))
			return
		}
		principal := FromClaims(claims)
		if m.statusResolver != nil {
			status, err := m.statusResolver(r.Context(), claims.UserID)
			if err != nil {
				httpserver.WriteError(w, httpserver.Internal("Gagal memeriksa status pengguna"))
				return
			}
			if !status.Active {
				httpserver.WriteError(w, httpserver.Unauthorized("Akun tidak aktif"))
				return
			}
			principal.Role = status.Role
		}
		ctx := WithPrincipal(r.Context(), principal)
		next.ServeHTTP(w, r.WithContext(ctx))
	})
}

// RequireAdmin gates a handler behind the admin role.
func RequireAdmin(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		p := PrincipalFrom(r.Context())
		if p == nil || !p.IsAdmin() {
			httpserver.WriteError(w, httpserver.Forbidden("Admin access required"))
			return
		}
		next.ServeHTTP(w, r)
	})
}

// RequireUser returns 401 when no principal is present.
func RequireUser(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if PrincipalFrom(r.Context()) == nil {
			httpserver.WriteError(w, httpserver.Unauthorized("Authentication required"))
			return
		}
		next.ServeHTTP(w, r)
	})
}

// OptionalMiddleware authenticates when a Bearer token is present but never
// rejects the request. Used by public endpoints that enrich the payload for a
// signed-in caller (for example linking feedback to an account).
func (m *Manager) OptionalMiddleware(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		header := r.Header.Get("Authorization")
		if header == "" {
			next.ServeHTTP(w, r)
			return
		}
		parts := strings.SplitN(header, " ", 2)
		if len(parts) != 2 || !strings.EqualFold(parts[0], "Bearer") {
			next.ServeHTTP(w, r)
			return
		}
		claims, err := m.Parse(parts[1])
		if err != nil || claims.TokenUse == "refresh" {
			next.ServeHTTP(w, r)
			return
		}
		principal := FromClaims(claims)
		if m.statusResolver != nil {
			status, err := m.statusResolver(r.Context(), claims.UserID)
			if err != nil || !status.Active {
				next.ServeHTTP(w, r)
				return
			}
			principal.Role = status.Role
		}
		next.ServeHTTP(w, r.WithContext(WithPrincipal(r.Context(), principal)))
	})
}
