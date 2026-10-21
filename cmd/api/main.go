// @title NolSatu API
// @version 1.0.0
// @description Backend NolSatu — course pemrograman (materi, submission, review).
// @BasePath /api/v1
package main

import (
	"context"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"

	"github.com/joho/godotenv"

	"nolsatu-api/internal/platform/config"
	"nolsatu-api/internal/platform/db"
	"nolsatu-api/internal/platform/logger"
	"nolsatu-api/internal/server"
)

func main() {
	_ = godotenv.Load()

	cfg := config.Load()
	log := logger.New(cfg.LogLevel, cfg.Env)

	if cfg.DatabaseURL == "" {
		log.Fatal().Msg("DATABASE_URL wajib diisi")
	}
	if cfg.JWTSecret == "" {
		log.Fatal().Msg("JWT_SECRET wajib diisi")
	}

	ctx := context.Background()
	pool, err := db.NewPool(ctx, cfg.DatabaseURL, cfg.DBPoolMax)
	if err != nil {
		log.Fatal().Err(err).Msg("Gagal terhubung ke database")
	}
	defer pool.Close()

	app, err := server.New(cfg, log, pool)
	if err != nil {
		log.Fatal().Err(err).Msg("Gagal membangun app")
	}

	addr := ":" + cfg.Port
	srv := &http.Server{
		Addr:              addr,
		Handler:           app.Router(),
		ReadHeaderTimeout: 10 * time.Second,
	}

	go func() {
		log.Info().Msgf("nolsatu-api listening on %s", addr)
		if err := srv.ListenAndServe(); err != nil && err != http.ErrServerClosed {
			log.Fatal().Err(err).Msg("Server error")
		}
	}()

	quit := make(chan os.Signal, 1)
	signal.Notify(quit, syscall.SIGINT, syscall.SIGTERM)
	<-quit
	log.Info().Msg("shutting down...")

	shutdownCtx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()
	if err := srv.Shutdown(shutdownCtx); err != nil {
		log.Error().Err(err).Msg("forced shutdown")
	}
	log.Info().Msg("stopped")
}
