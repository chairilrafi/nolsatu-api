package config

import (
	"os"
	"strconv"
	"strings"
	"time"
)

// Config holds all runtime configuration loaded from environment variables.
type Config struct {
	Env      string
	Port     string
	LogLevel string

	DatabaseURL string
	DBPoolMax   int

	JWTSecret           string
	JWTExpiresIn        time.Duration
	JWTRefreshExpiresIn time.Duration

	// Crabvault object storage (S3-compatible gateway).
	StorageURL    string
	StorageKey    string
	StorageBucket string

	// Submission limits (spec §11).
	MaxFileBytes       int64
	MaxFilesPerSubmit  int
	MaxOutputChars     int
	MaxSubmissionsDay  int
	MaxPendingPerUser  int
	ContentDir         string
	CORSAllowedOrigins []string

	// Feedback limits (public contact form).
	FeedbackCooldown time.Duration
	FeedbackMaxDay   int
}

func env(key, fallback string) string {
	if v := os.Getenv(key); v != "" {
		return v
	}
	return fallback
}

func envInt(key string, fallback int) int {
	if v := os.Getenv(key); v != "" {
		if n, err := strconv.Atoi(v); err == nil {
			return n
		}
	}
	return fallback
}

func envInt64(key string, fallback int64) int64 {
	if v := os.Getenv(key); v != "" {
		if n, err := strconv.ParseInt(v, 10, 64); err == nil {
			return n
		}
	}
	return fallback
}

func envList(key, fallback string) []string {
	v := env(key, fallback)
	if v == "" {
		return []string{}
	}
	out := make([]string, 0)
	for _, p := range strings.Split(v, ",") {
		if p = strings.TrimSpace(p); p != "" {
			out = append(out, p)
		}
	}
	return out
}

func envDuration(key string, fallback time.Duration) time.Duration {
	if v := os.Getenv(key); v != "" {
		if d, err := time.ParseDuration(v); err == nil {
			return d
		}
	}
	return fallback
}

// Load reads environment variables into a Config struct.
func Load() *Config {
	return &Config{
		Env:                 env("APP_ENV", "development"),
		Port:                env("APP_PORT", "3170"),
		LogLevel:            env("LOG_LEVEL", "info"),
		DatabaseURL:         env("DATABASE_URL", ""),
		DBPoolMax:           envInt("DB_POOL_MAX", 8),
		JWTSecret:           env("JWT_SECRET", ""),
		JWTExpiresIn:        envDuration("JWT_EXPIRES_IN", 24*time.Hour),
		JWTRefreshExpiresIn: envDuration("JWT_REFRESH_EXPIRES_IN", 30*24*time.Hour),
		StorageURL:          env("CRABVAULT_URL", ""),
		StorageKey:          env("CRABVAULT_KEY", ""),
		StorageBucket:       env("CRABVAULT_BUCKET", "nolsatu"),
		MaxFileBytes:        envInt64("MAX_FILE_BYTES", 5<<20),
		MaxFilesPerSubmit:   envInt("MAX_FILES_PER_SUBMIT", 5),
		MaxOutputChars:      envInt("MAX_OUTPUT_CHARS", 20000),
		MaxSubmissionsDay:   envInt("MAX_SUBMISSIONS_PER_DAY", 10),
		MaxPendingPerUser:   envInt("MAX_PENDING_PER_USER", 5),
		ContentDir:          env("CONTENT_DIR", "../nolsatu-web/content"),
		CORSAllowedOrigins: envList(
			"CORS_ALLOWED_ORIGINS",
			"http://localhost:3171,http://127.0.0.1:3171",
		),
		FeedbackCooldown: envDuration("FEEDBACK_COOLDOWN", 30*time.Second),
		FeedbackMaxDay:   envInt("FEEDBACK_MAX_PER_DAY", 20),
	}
}

// IsProduction reports whether the app runs with production settings.
func (c *Config) IsProduction() bool { return c.Env == "production" }
