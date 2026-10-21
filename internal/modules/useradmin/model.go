package useradmin

import "time"

// UserView is the admin-facing user shape.
type UserView struct {
	ID          string    `json:"id"`
	Email       string    `json:"email"`
	DisplayName string    `json:"display_name"`
	Role        string    `json:"role"`
	IsActive    bool      `json:"is_active"`
	JoinedAt    time.Time `json:"joined_at"`
}

// UpdateRequest is the PATCH payload for one user.
type UpdateRequest struct {
	DisplayName *string `json:"display_name" validate:"omitempty,min=2,max=60"`
	Role        *string `json:"role" validate:"omitempty,oneof=learner admin"`
	IsActive    *bool   `json:"is_active"`
}
