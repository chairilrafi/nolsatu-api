package main

import (
	"context"
	"errors"

	"github.com/jackc/pgx/v5"
	"github.com/rs/zerolog"
	"golang.org/x/crypto/bcrypt"

	"nolsatu-api/internal/platform/db"
)

type demoUser struct {
	email       string
	displayName string
	role        string
}

var demoUsers = []demoUser{
	{"admin@nolsatu.local", "Chairil (Admin)", "admin"},
	{"kiki@nolsatu.local", "Kiki", "learner"},
}

// seedDemoUsers is idempotent: existing emails are left untouched.
func seedDemoUsers(ctx context.Context, q *db.Queries, log zerolog.Logger) {
	for _, u := range demoUsers {
		_, err := q.GetUserByEmail(ctx, u.email)
		if err == nil {
			log.Info().Str("email", u.email).Msg("user sudah ada, dilewati")
			continue
		}
		if !errors.Is(err, pgx.ErrNoRows) {
			log.Error().Err(err).Str("email", u.email).Msg("gagal cek user")
			continue
		}
		hash, err := bcrypt.GenerateFromPassword([]byte("password"), bcrypt.DefaultCost)
		if err != nil {
			log.Error().Err(err).Msg("gagal hash password")
			continue
		}
		if _, err := q.CreateUser(ctx, db.CreateUserParams{
			Email:        u.email,
			PasswordHash: string(hash),
			DisplayName:  u.displayName,
			Role:         u.role,
		}); err != nil {
			log.Error().Err(err).Str("email", u.email).Msg("gagal membuat user")
			continue
		}
		log.Info().Str("email", u.email).Str("role", u.role).Msg("user dibuat")
	}
}
