// Package auth issues and verifies JWTs and carries the authenticated
// principal through the request context.
package auth

import (
	"context"
	"crypto/rand"
	"encoding/hex"
	"errors"
	"time"

	"github.com/golang-jwt/jwt/v5"
)

// Role codes.
const (
	RoleLearner = "learner"
	RoleAdmin   = "admin"
)

// Claims is the JWT payload.
type Claims struct {
	UserID   string `json:"user_id"`
	Role     string `json:"role"`
	TokenUse string `json:"token_use"` // "access" | "refresh"
	jwt.RegisteredClaims
}

// UserStatus is the current authorization state loaded from the user store.
type UserStatus struct {
	Role   string
	Active bool
}

// UserStatusResolver loads the current user status. It is called on every
// authenticated request so role changes and deactivation apply immediately.
type UserStatusResolver func(ctx context.Context, userID string) (UserStatus, error)

// Manager signs and parses tokens.
type Manager struct {
	secret         []byte
	expires        time.Duration
	refreshExp     time.Duration
	statusResolver UserStatusResolver
}

func NewManager(secret string, expires, refreshExp time.Duration) *Manager {
	return &Manager{secret: []byte(secret), expires: expires, refreshExp: refreshExp}
}

// SetUserStatusResolver wires a live user lookup into the auth middleware.
func (m *Manager) SetUserStatusResolver(resolver UserStatusResolver) {
	m.statusResolver = resolver
}

// newJTI returns a random unique token id. Without it, two tokens issued in
// the same second for the same user would be byte-identical (exp/iat have
// second granularity), colliding on the refresh_tokens hash unique index.
func newJTI() (string, error) {
	b := make([]byte, 16)
	if _, err := rand.Read(b); err != nil {
		return "", err
	}
	return hex.EncodeToString(b), nil
}

func (m *Manager) sign(c Claims, ttl time.Duration) (string, error) {
	jti, err := newJTI()
	if err != nil {
		return "", err
	}
	now := time.Now()
	c.RegisteredClaims = jwt.RegisteredClaims{
		ID:        jti,
		ExpiresAt: jwt.NewNumericDate(now.Add(ttl)),
		IssuedAt:  jwt.NewNumericDate(now),
	}
	return jwt.NewWithClaims(jwt.SigningMethodHS256, c).SignedString(m.secret)
}

// Sign builds an access token.
func (m *Manager) Sign(userID, role string) (string, error) {
	return m.sign(Claims{UserID: userID, Role: role, TokenUse: "access"}, m.expires)
}

// SignRefresh builds a refresh token.
func (m *Manager) SignRefresh(userID, role string) (string, error) {
	return m.sign(Claims{UserID: userID, Role: role, TokenUse: "refresh"}, m.refreshExp)
}

// Parse validates a token and returns its claims.
func (m *Manager) Parse(tokenString string) (*Claims, error) {
	claims := &Claims{}
	token, err := jwt.ParseWithClaims(tokenString, claims, func(t *jwt.Token) (any, error) {
		if _, ok := t.Method.(*jwt.SigningMethodHMAC); !ok {
			return nil, errors.New("unexpected signing method")
		}
		return m.secret, nil
	})
	if err != nil {
		return nil, err
	}
	if !token.Valid {
		return nil, errors.New("invalid token")
	}
	return claims, nil
}

// ParseRefresh validates a token and asserts it is a refresh token.
func (m *Manager) ParseRefresh(tokenString string) (*Claims, error) {
	c, err := m.Parse(tokenString)
	if err != nil {
		return nil, err
	}
	if c.TokenUse != "refresh" {
		return nil, errors.New("not a refresh token")
	}
	return c, nil
}

// Principal is the resolved authenticated identity in the request context.
type Principal struct {
	UserID string
	Role   string
}

// FromClaims converts JWT claims to a Principal.
func FromClaims(c *Claims) *Principal {
	return &Principal{UserID: c.UserID, Role: c.Role}
}

// IsAdmin reports whether the principal has the admin role.
func (p *Principal) IsAdmin() bool { return p.Role == RoleAdmin }

type ctxKey struct{}

// WithPrincipal stores the principal in a context.
func WithPrincipal(ctx context.Context, p *Principal) context.Context {
	return context.WithValue(ctx, ctxKey{}, p)
}

// PrincipalFrom extracts the principal from a context (nil if absent).
func PrincipalFrom(ctx context.Context) *Principal {
	p, _ := ctx.Value(ctxKey{}).(*Principal)
	return p
}
