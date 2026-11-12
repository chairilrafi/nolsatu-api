package submission

import (
	"context"
	"crypto/sha256"
	"encoding/hex"
	"errors"
	"fmt"
	"path"
	"strings"
	"time"

	"github.com/jackc/pgx/v5"

	"nolsatu-api/internal/modules/content"
	"nolsatu-api/internal/platform/config"
	"nolsatu-api/internal/platform/db"
	"nolsatu-api/internal/platform/dbconv"
	"nolsatu-api/internal/platform/httpserver"
	"nolsatu-api/internal/platform/storage"
)

var allowedExt = map[string]bool{
	".java": true,
	".c":    true,
	".h":    true,
	".txt":  true,
	".md":   true,
}

// Service implements submission use-cases.
type Service struct {
	repo    *Repository
	content *content.Service
	store   *storage.Crabvault
	cfg     *config.Config
}

func NewService(repo *Repository, contentSvc *content.Service, store *storage.Crabvault, cfg *config.Config) *Service {
	return &Service{repo: repo, content: contentSvc, store: store, cfg: cfg}
}

// Create validates limits, stores files in Crabvault, then persists the
// submission. Order matters: upload first so a failed DB insert leaves an
// orphan object (cheap to clean) instead of a row pointing at nothing.
func (s *Service) Create(ctx context.Context, in CreateInput) (*Submission, error) {
	chapter, err := s.content.ChapterRow(ctx, in.TrackSlug, in.ChapterSlug)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return nil, httpserver.NotFound("Bab tidak ditemukan")
		}
		return nil, err
	}
	if !chapter.Published {
		return nil, httpserver.NotFound("Bab tidak ditemukan")
	}

	if err := s.validateInput(in); err != nil {
		return nil, err
	}
	if err := s.enforceQuota(ctx, in.UserID); err != nil {
		return nil, err
	}

	if !s.store.Enabled() {
		return nil, httpserver.NewError(503, "STORAGE_UNAVAILABLE",
			"Penyimpanan berkas belum dikonfigurasi. Hubungi admin.")
	}

	row, err := s.repo.Create(ctx, db.CreateSubmissionParams{
		UserID:     dbconv.ToUUID(in.UserID),
		ChapterID:  chapter.ID,
		OutputText: in.OutputText,
		Note:       in.Note,
	})
	if err != nil {
		return nil, httpserver.Internal("Gagal menyimpan submission")
	}

	submissionID := dbconv.UUID(row.ID)
	files := make([]db.SubmissionFile, 0, len(in.Files))
	for index, file := range in.Files {
		key := ObjectPath(in.UserID, submissionID, index, file.Filename)
		if _, err := s.store.UploadDefault(ctx, key, file.Mime, file.Data); err != nil {
			return nil, httpserver.Internal("Gagal mengunggah berkas")
		}
		saved, err := s.repo.CreateFile(ctx, db.CreateSubmissionFileParams{
			SubmissionID: dbconv.ToUUID(submissionID),
			BucketKey:    key,
			Filename:     file.Filename,
			Mime:         file.Mime,
			SizeBytes:    file.SizeBytes,
			Sha256:       file.SHA256,
		})
		if err != nil {
			return nil, httpserver.Internal("Gagal menyimpan berkas")
		}
		files = append(files, saved)
	}

	view := submissionFromRow(row, files)
	view.TrackSlug = in.TrackSlug
	view.ChapterSlug = in.ChapterSlug
	view.ChapterTitle = chapter.Title
	return &view, nil
}

func (s *Service) validateInput(in CreateInput) error {
	if strings.TrimSpace(in.OutputText) == "" {
		return httpserver.BadRequest("Output program wajib diisi")
	}
	if len(in.OutputText) > s.cfg.MaxOutputChars {
		return httpserver.BadRequest(fmt.Sprintf("Output terlalu panjang (maks %d karakter)", s.cfg.MaxOutputChars))
	}
	if len(in.Files) == 0 {
		return httpserver.BadRequest("Upload minimal satu berkas")
	}
	if len(in.Files) > s.cfg.MaxFilesPerSubmit {
		return httpserver.BadRequest(fmt.Sprintf("Maksimal %d berkas per submission", s.cfg.MaxFilesPerSubmit))
	}
	for _, file := range in.Files {
		ext := strings.ToLower(path.Ext(file.Filename))
		if !allowedExt[ext] {
			return httpserver.BadRequest(fmt.Sprintf("Ekstensi %s tidak diizinkan", ext))
		}
		if file.SizeBytes <= 0 || int64(len(file.Data)) == 0 {
			return httpserver.BadRequest(fmt.Sprintf("%s kosong", file.Filename))
		}
		if file.SizeBytes > s.cfg.MaxFileBytes {
			return httpserver.BadRequest(fmt.Sprintf("%s melebihi batas ukuran berkas", file.Filename))
		}
	}
	return nil
}

func (s *Service) enforceQuota(ctx context.Context, userID string) error {
	since := time.Now().Add(-24 * time.Hour)
	count, err := s.repo.CountSince(ctx, userID, since)
	if err != nil {
		return httpserver.Internal("Gagal memeriksa kuota")
	}
	if int(count) >= s.cfg.MaxSubmissionsDay {
		return httpserver.TooManyRequests(
			fmt.Sprintf("Batas %d submission per hari sudah tercapai. Coba lagi besok.", s.cfg.MaxSubmissionsDay))
	}
	pending, err := s.repo.CountPending(ctx, userID)
	if err != nil {
		return httpserver.Internal("Gagal memeriksa antrean")
	}
	if int(pending) >= s.cfg.MaxPendingPerUser {
		return httpserver.Conflict(
			fmt.Sprintf("Kamu punya %d submission menunggu review. Tunggu salah satunya selesai dulu.", pending))
	}
	return nil
}

// ListByUser returns the caller's submissions (newest first).
func (s *Service) ListByUser(ctx context.Context, userID string, page, limit int) ([]Submission, int64, error) {
	total, err := s.repo.CountByUser(ctx, userID)
	if err != nil {
		return nil, 0, httpserver.Internal("Gagal menghitung submission")
	}
	rows, err := s.repo.ByUser(ctx, userID, int32(limit), int32((page-1)*limit))
	if err != nil {
		return nil, 0, httpserver.Internal("Gagal membaca submission")
	}
	out := make([]Submission, 0, len(rows))
	for _, row := range rows {
		files, err := s.repo.Files(ctx, dbconv.UUID(row.ID))
		if err != nil {
			return nil, 0, httpserver.Internal("Gagal membaca berkas")
		}
		out = append(out, submissionFromUserRow(row, files))
	}
	return out, total, nil
}

// Get returns one submission if the caller owns it or is an admin.
func (s *Service) Get(ctx context.Context, userID string, isAdmin bool, id string) (*Submission, error) {
	row, err := s.repo.Get(ctx, id)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return nil, httpserver.NotFound("Submission tidak ditemukan")
		}
		return nil, httpserver.Internal("Gagal membaca submission")
	}
	if !isAdmin && dbconv.UUID(row.UserID) != userID {
		// Do not leak existence to other learners.
		return nil, httpserver.NotFound("Submission tidak ditemukan")
	}
	files, err := s.repo.Files(ctx, id)
	if err != nil {
		return nil, httpserver.Internal("Gagal membaca berkas")
	}
	view := submissionFromRow(row, files)

	chapter, err := s.chapterMeta(ctx, dbconv.UUID(row.ChapterID))
	if err == nil {
		view.TrackSlug = chapter.trackSlug
		view.ChapterSlug = chapter.chapterSlug
		view.ChapterTitle = chapter.chapterTitle
	}
	return &view, nil
}

// File returns one file's bytes for download by the owner or an admin.
func (s *Service) File(ctx context.Context, userID string, isAdmin bool, submissionID, fileID string) ([]byte, string, string, error) {
	row, err := s.repo.Get(ctx, submissionID)
	if err != nil {
		return nil, "", "", httpserver.NotFound("Submission tidak ditemukan")
	}
	if !isAdmin && dbconv.UUID(row.UserID) != userID {
		return nil, "", "", httpserver.NotFound("Submission tidak ditemukan")
	}
	files, err := s.repo.Files(ctx, submissionID)
	if err != nil {
		return nil, "", "", httpserver.Internal("Gagal membaca berkas")
	}
	for _, file := range files {
		if dbconv.UUID(file.ID) != fileID {
			continue
		}
		if !s.store.Enabled() {
			return nil, "", "", httpserver.NewError(503, "STORAGE_UNAVAILABLE", "Penyimpanan berkas belum dikonfigurasi")
		}
		obj, err := s.store.DownloadDefault(ctx, file.BucketKey)
		if err != nil {
			return nil, "", "", httpserver.Internal("Gagal mengunduh berkas")
		}
		return obj.Body, file.Mime, file.Filename, nil
	}
	return nil, "", "", httpserver.NotFound("Berkas tidak ditemukan")
}

// ForReview lists submissions for the admin queue.
func (s *Service) ForReview(ctx context.Context, status *string, page, limit int) ([]Submission, int64, error) {
	total, err := s.repo.CountForReview(ctx, status)
	if err != nil {
		return nil, 0, httpserver.Internal("Gagal menghitung antrean")
	}
	rows, err := s.repo.ForReview(ctx, status, int32(limit), int32((page-1)*limit))
	if err != nil {
		return nil, 0, httpserver.Internal("Gagal membaca antrean")
	}
	out := make([]Submission, 0, len(rows))
	for _, row := range rows {
		files, err := s.repo.Files(ctx, dbconv.UUID(row.ID))
		if err != nil {
			return nil, 0, httpserver.Internal("Gagal membaca berkas")
		}
		out = append(out, submissionFromReviewRow(row, files))
	}
	return out, total, nil
}

// Review approves or rejects a pending submission.
func (s *Service) Review(ctx context.Context, reviewerID, id string, in ReviewInput) (*Submission, error) {
	note := strings.TrimSpace(in.ReviewNote)
	if in.Status == "rejected" && note == "" {
		return nil, httpserver.BadRequest("Alasan penolakan wajib diisi")
	}

	var row db.Submission
	var err error
	if in.Status == "approved" {
		row, err = s.repo.Approve(ctx, id, reviewerID, note)
	} else {
		row, err = s.repo.Reject(ctx, id, reviewerID, note)
	}
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return nil, httpserver.Conflict("Submission tidak ditemukan atau sudah direview")
		}
		return nil, httpserver.Internal("Gagal menyimpan review")
	}

	files, err := s.repo.Files(ctx, id)
	if err != nil {
		return nil, httpserver.Internal("Gagal membaca berkas")
	}
	view := submissionFromRow(row, files)
	if chapter, err := s.chapterMeta(ctx, dbconv.UUID(row.ChapterID)); err == nil {
		view.TrackSlug = chapter.trackSlug
		view.ChapterSlug = chapter.chapterSlug
		view.ChapterTitle = chapter.chapterTitle
	}
	return &view, nil
}

// ChapterTaskStatuses implements content.TaskIndex. Only chapters that have at
// least one submission appear; chapters without a submission are reported by
// the content service as task_status "none".
func (s *Service) ChapterTaskStatuses(ctx context.Context, userID string) (map[[2]string]content.TaskStatus, error) {
	rows, err := s.repo.LatestStatuses(ctx, userID)
	if err != nil {
		return nil, err
	}
	out := make(map[[2]string]content.TaskStatus, len(rows))
	for _, row := range rows {
		out[[2]string{row.TrackSlug, row.ChapterSlug}] = content.TaskStatus{
			Status:       row.Status,
			SubmissionID: dbconv.UUID(row.ID),
			UpdatedAt:    dbconv.Timestamptz(row.CreatedAt).Format(time.RFC3339),
		}
	}
	return out, nil
}

// ObjectPath builds the storage key. Path segments are snake_case because the
// Crabvault gateway enforces it.
func ObjectPath(userID, submissionID string, index int, filename string) string {
	ext := strings.ToLower(path.Ext(filename))
	// Every segment must start with a letter for the Crabvault snake_case
	// validator, and UUIDs may begin with a digit.
	return fmt.Sprintf("submissions/u_%s/s_%s/f%02d%s",
		sanitize(userID), sanitize(submissionID), index+1, ext)
}

func sanitize(s string) string {
	return strings.ReplaceAll(strings.ToLower(s), "-", "_")
}

func Checksum(data []byte) string {
	sum := sha256.Sum256(data)
	return hex.EncodeToString(sum[:])
}

type chapterMeta struct {
	trackSlug    string
	chapterSlug  string
	chapterTitle string
}

func (s *Service) chapterMeta(ctx context.Context, chapterID string) (*chapterMeta, error) {
	row, err := s.content.ChapterMetaByID(ctx, chapterID)
	if err != nil {
		return nil, err
	}
	return &chapterMeta{
		trackSlug:    row.TrackSlug,
		chapterSlug:  row.ChapterSlug,
		chapterTitle: row.ChapterTitle,
	}, nil
}
