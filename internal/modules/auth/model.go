package auth

// RegisterRequest payload for POST /api/v1/auth/register.
type RegisterRequest struct {
	Email       string `json:"email" validate:"required,email"`
	Password    string `json:"password" validate:"required,min=6,max=72"`
	DisplayName string `json:"display_name" validate:"required,min=2,max=60"`
}

// LoginRequest payload for POST /api/v1/auth/login.
type LoginRequest struct {
	Email    string `json:"email" validate:"required,email"`
	Password string `json:"password" validate:"required"`
}

// RefreshRequest payload for POST /api/v1/auth/refresh.
type RefreshRequest struct {
	RefreshToken string `json:"refresh_token" validate:"required"`
}

// UpdateMeRequest payload for PATCH /api/v1/me.
type UpdateMeRequest struct {
	DisplayName *string `json:"display_name" validate:"omitempty,min=2,max=60"`
}

// TokenPair is the auth response token bundle.
type TokenPair struct {
	AccessToken  string `json:"access_token"`
	RefreshToken string `json:"refresh_token"`
	TokenType    string `json:"token_type"`
	ExpiresIn    int64  `json:"expires_in"`
}

// AuthResponse bundles the token pair with the user profile.
type AuthResponse struct {
	User   UserView  `json:"user"`
	Tokens TokenPair `json:"tokens"`
}
