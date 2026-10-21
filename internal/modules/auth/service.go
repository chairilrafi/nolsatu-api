package auth

import (
	"context"
	"crypto/sha256"
	"encoding/hex"
	"errors"
	"strings"
	"time"

	"github.com/jackc/pgx/v5/pgconn"
	"golang.org/x/crypto/bcrypt"

	"nolsatu-api/internal/platform/auth"
	"nolsatu-api/internal/platform/config"
	"nolsatu-api/internal/platform/db"
	"nolsatu-api/internal/platform/dbconv"
	"nolsatu-api/internal/platform/httpserver"
)

// Service implements auth use-cases: register, login, refresh, logout, profile.
type Service struct {
	repo *Repository
	mgr  *auth.Manager
	cfg  *config.Config
}

func NewService(repo *Repository, mgr *auth.Manager, cfg *config.Config) *Service {
	return &Service{repo: repo, mgr: mgr, cfg: cfg}
}

// Register creates a user with an email/password credential.
func (s *Service) Register(ctx context.Context, req RegisterRequest) (*AuthResponse, error) {
	hash, err := bcrypt.GenerateFromPassword([]byte(req.Password), bcrypt.DefaultCost)
	if err != nil {
		return nil, httpserver.Internal("Gagal mengenkripsi kata sandi")
	}
	display := strings.TrimSpace(req.DisplayName)
	if display == "" {
		display = strings.Split(req.Email, "@")[0]
	}

	u, err := s.repo.CreateUser(ctx, db.CreateUserParams{
		Email:        strings.TrimSpace(strings.ToLower(req.Email)),
		PasswordHash: string(hash),
		DisplayName:  display,
		Role:         auth.RoleLearner,
	})
	if err != nil {
		if isUniqueViolation(err) {
			return nil, httpserver.Conflict("Email sudah terdaftar")
		}
		return nil, httpserver.Internal("Gagal membuat pengguna")
	}
	return s.issue(ctx, u)
}

// Login validates credentials and issues a token pair.
func (s *Service) Login(ctx context.Context, req LoginRequest) (*AuthResponse, error) {
	u, err := s.repo.GetUserByEmail(ctx, strings.TrimSpace(req.Email))
	if err != nil {
		return nil, httpserver.Unauthorized("Email atau kata sandi salah")
	}
	if bcrypt.CompareHashAndPassword([]byte(u.PasswordHash), []byte(req.Password)) != nil {
		return nil, httpserver.Unauthorized("Email atau kata sandi salah")
	}
	if !u.IsActive {
		return nil, httpserver.Forbidden("Akun ini dinonaktifkan")
	}
	return s.issue(ctx, u)
}

// Refresh rotates a refresh token into a new pair.
func (s *Service) Refresh(ctx context.Context, refreshToken string) (*AuthResponse, error) {
	claims, err := s.mgr.ParseRefresh(refreshToken)
	if err != nil {
		return nil, httpserver.Unauthorized("Refresh token tidak valid")
	}
	hash := hashToken(refreshToken)
	stored, err := s.repo.GetRefreshToken(ctx, hash)
	if err != nil {
		return nil, httpserver.Unauthorized("Refresh token sudah tidak berlaku")
	}
	if dbconv.Timestamptz(stored.ExpiresAt).Before(time.Now()) {
		return nil, httpserver.Unauthorized("Refresh token kedaluwarsa")
	}
	if err := s.repo.RevokeRefreshToken(ctx, hash); err != nil {
		return nil, httpserver.Internal("Gagal merotasi token")
	}
	u, err := s.repo.GetUserByID(ctx, claims.UserID)
	if err != nil {
		return nil, httpserver.Unauthorized("Pengguna tidak ditemukan")
	}
	if !u.IsActive {
		return nil, httpserver.Unauthorized("Akun tidak aktif")
	}
	return s.issue(ctx, u)
}

// Logout revokes a refresh token (best-effort).
func (s *Service) Logout(ctx context.Context, refreshToken string) error {
	if refreshToken == "" {
		return nil
	}
	_ = s.repo.RevokeRefreshToken(ctx, hashToken(refreshToken))
	return nil
}

// Me returns the current user profile.
func (s *Service) Me(ctx context.Context, userID string) (*UserView, error) {
	u, err := s.repo.GetUserByID(ctx, userID)
	if err != nil {
		return nil, httpserver.NotFound("Pengguna tidak ditemukan")
	}
	v := viewFromUser(u)
	return &v, nil
}

// UpdateMe patches the current user's profile.
func (s *Service) UpdateMe(ctx context.Context, userID string, displayName *string) (*UserView, error) {
	u, err := s.repo.UpdateUserProfile(ctx, db.UpdateUserProfileParams{
		ID:          dbconv.ToUUID(userID),
		DisplayName: dbconv.ToText(displayName),
	})
	if err != nil {
		return nil, httpserver.Internal("Gagal memperbarui profil")
	}
	v := viewFromUser(u)
	return &v, nil
}

// issue signs a fresh token pair and persists the refresh token hash.
func (s *Service) issue(ctx context.Context, u db.User) (*AuthResponse, error) {
	userID := dbconv.UUID(u.ID)
	access, err := s.mgr.Sign(userID, u.Role)
	if err != nil {
		return nil, httpserver.Internal("Gagal membuat token")
	}
	refresh, err := s.mgr.SignRefresh(userID, u.Role)
	if err != nil {
		return nil, httpserver.Internal("Gagal membuat refresh token")
	}
	if _, err := s.repo.CreateRefreshToken(ctx, db.CreateRefreshTokenParams{
		UserID:    dbconv.ToUUID(userID),
		TokenHash: hashToken(refresh),
		ExpiresAt: dbconv.ToTimestamptz(time.Now().Add(s.cfg.JWTRefreshExpiresIn)),
	}); err != nil {
		return nil, httpserver.Internal("Gagal menyimpan refresh token")
	}
	return &AuthResponse{
		User: viewFromUser(u),
		Tokens: TokenPair{
			AccessToken:  access,
			RefreshToken: refresh,
			TokenType:    "Bearer",
			ExpiresIn:    int64(s.cfg.JWTExpiresIn.Seconds()),
		},
	}, nil
}

func hashToken(token string) string {
	sum := sha256.Sum256([]byte(token))
	return hex.EncodeToString(sum[:])
}

func isUniqueViolation(err error) bool {
	var pgErr *pgconn.PgError
	if errors.As(err, &pgErr) {
		return pgErr.Code == "23505"
	}
	return false
}
