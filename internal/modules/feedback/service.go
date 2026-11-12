package feedback

import (
	"context"
	"crypto/rand"
	"crypto/sha256"
	"encoding/hex"
	"errors"
	"strings"
	"time"

	"github.com/jackc/pgx/v5"

	"nolsatu-api/internal/platform/db"
	"nolsatu-api/internal/platform/dbconv"
	"nolsatu-api/internal/platform/httpserver"
)

// Config holds the limits the service enforces.
type Config struct {
	// Cooldown is the minimum gap between two submissions from one IP.
	Cooldown time.Duration
	// MaxPerDay caps submissions from one IP in a rolling 24 hours.
	MaxPerDay int
}

// Service implements the public feedback flow and the admin inbox.
type Service struct {
	repo *Repository
	cfg  Config
}

// NewService builds the feedback service.
func NewService(repo *Repository, cfg Config) *Service {
	if cfg.Cooldown <= 0 {
		cfg.Cooldown = 30 * time.Second
	}
	if cfg.MaxPerDay <= 0 {
		cfg.MaxPerDay = 20
	}
	return &Service{repo: repo, cfg: cfg}
}

// Client identiﬁes the sender for rate limiting. IP is the raw remote address;
// it is hashed before storage so the database never holds an address.
type Client struct {
	IP        string
	UserAgent string
	UserID    string
}

// Submit validates and stores one feedback message.
func (s *Service) Submit(ctx context.Context, in CreateInput, client Client) (*Receipt, error) {
	if err := s.validate(in); err != nil {
		return nil, err
	}

	// Honeypot: pretend success so bots do not learn the rule.
	if strings.TrimSpace(in.Website) != "" {
		return &Receipt{
			ID:        fakeID(),
			Kind:      in.Kind,
			Email:     in.Email,
			CreatedAt: time.Now().UTC().Format(time.RFC3339),
		}, nil
	}

	ipHash := HashIP(client.IP)
	if ipHash != "" {
		if err := s.enforceRate(ctx, ipHash); err != nil {
			return nil, err
		}
	}

	row, err := s.repo.Create(ctx, db.CreateFeedbackParams{
		Kind:      string(in.Kind),
		Name:      strings.TrimSpace(in.Name),
		Email:     strings.TrimSpace(strings.ToLower(in.Email)),
		Message:   strings.TrimSpace(in.Message),
		UserID:    dbconv.NullableUUID(nilIfEmpty(client.UserID)),
		IpHash:    ipHash,
		UserAgent: truncate(client.UserAgent, 300),
	})
	if err != nil {
		return nil, httpserver.Internal("Gagal menyimpan catatan")
	}

	return &Receipt{
		ID:        dbconv.UUID(row.ID),
		Kind:      Kind(row.Kind),
		Email:     row.Email,
		CreatedAt: dbconv.Timestamptz(row.CreatedAt).UTC().Format(time.RFC3339),
	}, nil
}

// enforceRate applies the rolling daily cap and the per-device cooldown.
func (s *Service) enforceRate(ctx context.Context, ipHash string) error {
	dayStart := time.Now().Add(-24 * time.Hour)
	dayCount, err := s.repo.CountSince(ctx, ipHash, dayStart)
	if err != nil {
		return httpserver.Internal("Gagal memeriksa batas kiriman")
	}
	if int(dayCount) >= s.cfg.MaxPerDay {
		return httpserver.TooManyRequests(
			"Terlalu banyak kiriman dari perangkat ini. Coba lagi besok.")
	}

	// The cooldown only matters when something was sent recently, so the second
	// query runs only in that case.
	if dayCount == 0 {
		return nil
	}
	recent, err := s.repo.CountSince(ctx, ipHash, time.Now().Add(-s.cfg.Cooldown))
	if err != nil {
		return httpserver.Internal("Gagal memeriksa jeda kiriman")
	}
	if recent > 0 {
		return httpserver.TooManyRequests(
			"Tunggu sebentar sebelum mengirim catatan berikutnya.")
	}
	return nil
}

func fakeID() string {
	b := make([]byte, 12)
	_, _ = rand.Read(b)
	return "fb_" + hex.EncodeToString(b)
}

func (s *Service) validate(in CreateInput) error {
	if !ValidKind(in.Kind) {
		return httpserver.BadRequest("Jenis catatan tidak dikenal")
	}
	name := strings.TrimSpace(in.Name)
	if len([]rune(name)) < 2 || len([]rune(name)) > 60 {
		return httpserver.BadRequest("Nama harus 2 sampai 60 huruf")
	}
	if !validEmail(strings.TrimSpace(in.Email)) {
		return httpserver.BadRequest("Alamat email belum benar")
	}
	message := strings.TrimSpace(in.Message)
	runes := len([]rune(message))
	if runes < 20 || runes > 2000 {
		return httpserver.BadRequest("Pesan harus 20 sampai 2000 huruf")
	}
	return nil
}

// List returns a page of the inbox plus the counters for the header.
func (s *Service) List(ctx context.Context, status, kind string, page, limit int) ([]Item, Meta, int64, error) {
	var statusPtr, kindPtr *string
	if trimmed := strings.TrimSpace(status); trimmed != "" && trimmed != "all" {
		if !ValidStatus(Status(trimmed)) {
			return nil, Meta{}, 0, httpserver.BadRequest("Status tidak dikenal")
		}
		statusPtr = &trimmed
	}
	if trimmed := strings.TrimSpace(kind); trimmed != "" && trimmed != "all" {
		if !ValidKind(Kind(trimmed)) {
			return nil, Meta{}, 0, httpserver.BadRequest("Jenis tidak dikenal")
		}
		kindPtr = &trimmed
	}

	total, err := s.repo.Count(ctx, statusPtr, kindPtr)
	if err != nil {
		return nil, Meta{}, 0, httpserver.Internal("Gagal menghitung catatan")
	}
	rows, err := s.repo.List(ctx, statusPtr, kindPtr, int32(limit), int32((page-1)*limit))
	if err != nil {
		return nil, Meta{}, 0, httpserver.Internal("Gagal membaca catatan")
	}

	out := make([]Item, 0, len(rows))
	for _, row := range rows {
		out = append(out, view(row))
	}

	meta, err := s.counters(ctx)
	if err != nil {
		return nil, Meta{}, 0, err
	}
	return out, meta, total, nil
}

func (s *Service) counters(ctx context.Context) (Meta, error) {
	newStatus := string(StatusNew)
	readStatus := string(StatusRead)
	newCount, err := s.repo.Count(ctx, &newStatus, nil)
	if err != nil {
		return Meta{}, httpserver.Internal("Gagal menghitung catatan baru")
	}
	readCount, err := s.repo.Count(ctx, &readStatus, nil)
	if err != nil {
		return Meta{}, httpserver.Internal("Gagal menghitung catatan dibaca")
	}
	total, err := s.repo.Count(ctx, nil, nil)
	if err != nil {
		return Meta{}, httpserver.Internal("Gagal menghitung catatan")
	}
	return Meta{New: int(newCount), Read: int(readCount), Total: int(total)}, nil
}

// UpdateStatus triages one message.
func (s *Service) UpdateStatus(ctx context.Context, id string, in UpdateStatusInput) (*Item, error) {
	if !ValidStatus(in.Status) {
		return nil, httpserver.BadRequest("Status tidak dikenal")
	}
	row, err := s.repo.UpdateStatus(ctx, id, string(in.Status))
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return nil, httpserver.NotFound("Catatan tidak ditemukan")
		}
		return nil, httpserver.Internal("Gagal memperbarui catatan")
	}
	item := view(row)
	return &item, nil
}

// Archive soft-deletes one message.
func (s *Service) Archive(ctx context.Context, id string) error {
	if err := s.repo.SoftDelete(ctx, id); err != nil {
		return httpserver.Internal("Gagal menghapus catatan")
	}
	return nil
}

// HashIP returns a stable, non-reversible identifier for rate limiting.
func HashIP(ip string) string {
	ip = strings.TrimSpace(ip)
	if ip == "" {
		return ""
	}
	sum := sha256.Sum256([]byte("nolsatu-feedback:" + ip))
	return hex.EncodeToString(sum[:16])
}

func view(row db.Feedback) Item {
	return Item{
		ID:        dbconv.UUID(row.ID),
		Kind:      Kind(row.Kind),
		Name:      row.Name,
		Email:     row.Email,
		Message:   row.Message,
		Status:    Status(row.Status),
		UserID:    dbconv.UUID(row.UserID),
		CreatedAt: dbconv.Timestamptz(row.CreatedAt).UTC().Format(time.RFC3339),
		UpdatedAt: dbconv.Timestamptz(row.UpdatedAt).UTC().Format(time.RFC3339),
	}
}

// validEmail checks the same shape the web form enforces: something before the
// at sign, a dot in the domain, and no whitespace.
func validEmail(value string) bool {
	if value == "" || len(value) > 120 {
		return false
	}
	if strings.ContainsAny(value, " \t\n\r") {
		return false
	}
	at := strings.LastIndex(value, "@")
	if at <= 0 || at == len(value)-1 {
		return false
	}
	domain := value[at+1:]
	dot := strings.Index(domain, ".")
	return dot > 0 && dot < len(domain)-1
}

func nilIfEmpty(s string) *string {
	if s == "" {
		return nil
	}
	return &s
}

func truncate(s string, max int) string {
	runes := []rune(s)
	if len(runes) <= max {
		return s
	}
	return string(runes[:max])
}
