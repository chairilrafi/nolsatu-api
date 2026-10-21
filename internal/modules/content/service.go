package content

import (
	"context"
	"errors"
	"sort"

	"github.com/jackc/pgx/v5"

	"nolsatu-api/internal/platform/db"
	"nolsatu-api/internal/platform/dbconv"
	"nolsatu-api/internal/platform/httpserver"
)

// SubmissionIndex is the per-user submission status needed to derive chapter
// progress. It is implemented by the submission module and injected at wire-up
// so content does not depend on submission's schema.
type SubmissionIndex interface {
	// ChapterStatuses returns the latest status per (trackSlug, chapterSlug).
	ChapterStatuses(ctx context.Context, userID string) (map[[2]string]ChapterStatus, error)
}

// ChapterStatus is the derived per-chapter status for one user.
type ChapterStatus struct {
	Status          string
	SubmissionID    string
	LastSubmittedAt string
}

// Service implements content read/write use-cases.
type Service struct {
	repo  *Repository
	index SubmissionIndex
}

func NewService(repo *Repository) *Service { return &Service{repo: repo} }

// WithSubmissionIndex wires progress derivation (called at app startup).
func (s *Service) WithSubmissionIndex(index SubmissionIndex) *Service {
	s.index = index
	return s
}

// ListTracks returns published tracks with the caller's aggregate progress.
func (s *Service) ListTracks(ctx context.Context, userID string) ([]TrackProgress, error) {
	rows, err := s.repo.ListTracks(ctx, false)
	if err != nil {
		return nil, httpserver.Internal("Gagal membaca daftar track")
	}

	statuses := map[[2]string]ChapterStatus{}
	if s.index != nil && userID != "" {
		statuses, err = s.index.ChapterStatuses(ctx, userID)
		if err != nil {
			return nil, httpserver.Internal("Gagal membaca progres")
		}
	}

	out := make([]TrackProgress, 0, len(rows))
	for _, row := range rows {
		count, err := s.repo.CountChaptersByTrack(ctx, dbconv.UUID(row.ID))
		if err != nil {
			return nil, httpserver.Internal("Gagal menghitung bab")
		}
		item := TrackProgress{Track: trackFromRow(row, int(count))}
		for key, status := range statuses {
			if key[0] != row.Slug {
				continue
			}
			switch status.Status {
			case "approved":
				item.ApprovedCount++
			case "pending":
				item.PendingCount++
			}
		}
		item.TotalCount = int(count)
		out = append(out, item)
	}
	return out, nil
}

// TrackDetail returns one track with every published chapter and its status.
func (s *Service) TrackDetail(ctx context.Context, userID, slug string) (*TrackDetail, error) {
	track, err := s.repo.GetTrackBySlug(ctx, slug)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return nil, httpserver.NotFound("Track tidak ditemukan")
		}
		return nil, httpserver.Internal("Gagal membaca track")
	}
	if !track.Published {
		return nil, httpserver.NotFound("Track tidak ditemukan")
	}

	rows, err := s.repo.ListChaptersByTrack(ctx, dbconv.UUID(track.ID), false)
	if err != nil {
		return nil, httpserver.Internal("Gagal membaca daftar bab")
	}

	statuses := map[[2]string]ChapterStatus{}
	if s.index != nil && userID != "" {
		statuses, err = s.index.ChapterStatuses(ctx, userID)
		if err != nil {
			return nil, httpserver.Internal("Gagal membaca progres")
		}
	}

	chapters := make([]ChapterProgress, 0, len(rows))
	approved, pending := 0, 0
	for _, row := range rows {
		cp := ChapterProgress{Chapter: chapterFromRow(row, track.Slug), Status: "not_started"}
		if st, ok := statuses[[2]string{track.Slug, row.Slug}]; ok {
			cp.Status = st.Status
			if st.SubmissionID != "" {
				id := st.SubmissionID
				cp.SubmissionID = &id
			}
			if st.LastSubmittedAt != "" {
				at := st.LastSubmittedAt
				cp.LastSubmittedAt = &at
			}
		}
		switch cp.Status {
		case "approved":
			approved++
		case "pending":
			pending++
		}
		chapters = append(chapters, cp)
	}

	sort.SliceStable(chapters, func(i, j int) bool {
		return chapters[i].Position < chapters[j].Position
	})

	return &TrackDetail{
		TrackProgress: TrackProgress{
			Track:         trackFromRow(track, len(chapters)),
			ApprovedCount: approved,
			PendingCount:  pending,
			TotalCount:    len(chapters),
		},
		Chapters: chapters,
	}, nil
}

// Chapter returns one chapter (markdown + caller's status).
func (s *Service) Chapter(ctx context.Context, userID, trackSlug, chapterSlug string) (*ChapterProgress, error) {
	row, err := s.repo.GetChapterBySlug(ctx, trackSlug, chapterSlug)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return nil, httpserver.NotFound("Bab tidak ditemukan")
		}
		return nil, httpserver.Internal("Gagal membaca bab")
	}
	if !row.Published {
		return nil, httpserver.NotFound("Bab tidak ditemukan")
	}

	out := &ChapterProgress{Chapter: chapterFromRow(row, trackSlug), Status: "not_started"}
	if s.index != nil && userID != "" {
		statuses, err := s.index.ChapterStatuses(ctx, userID)
		if err != nil {
			return nil, httpserver.Internal("Gagal membaca progres")
		}
		if st, ok := statuses[[2]string{trackSlug, chapterSlug}]; ok {
			out.Status = st.Status
			if st.SubmissionID != "" {
				id := st.SubmissionID
				out.SubmissionID = &id
			}
			if st.LastSubmittedAt != "" {
				at := st.LastSubmittedAt
				out.LastSubmittedAt = &at
			}
		}
	}
	return out, nil
}

// ChapterMeta resolves a chapter id to its slugs/title for submission views.
func (s *Service) ChapterMeta(ctx context.Context, chapterID string) (db.GetChapterMetaByIDRow, error) {
	return s.repo.ChapterMeta(ctx, chapterID)
}

// ChapterRow is an internal helper used by the submission module to resolve a
// chapter id from slugs.
func (s *Service) ChapterRow(ctx context.Context, trackSlug, chapterSlug string) (db.Chapter, error) {
	return s.repo.GetChapterBySlug(ctx, trackSlug, chapterSlug)
}
