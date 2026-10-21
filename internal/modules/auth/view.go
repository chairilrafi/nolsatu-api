package auth

import (
	"time"

	"nolsatu-api/internal/platform/db"
	"nolsatu-api/internal/platform/dbconv"
)

// UserView is the clean JSON shape of a user row (no secrets).
type UserView struct {
	ID          string    `json:"id"`
	Email       string    `json:"email"`
	DisplayName string    `json:"display_name"`
	Role        string    `json:"role"`
	IsActive    bool      `json:"is_active"`
	CreatedAt   time.Time `json:"created_at"`
}

func viewFromUser(u db.User) UserView {
	return UserView{
		ID:          dbconv.UUID(u.ID),
		Email:       u.Email,
		DisplayName: u.DisplayName,
		Role:        u.Role,
		IsActive:    u.IsActive,
		CreatedAt:   dbconv.Timestamptz(u.CreatedAt),
	}
}

// ViewFromUser is the exported form used by other modules (submission, admin).
func ViewFromUser(u db.User) UserView { return viewFromUser(u) }
