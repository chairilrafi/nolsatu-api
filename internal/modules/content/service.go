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

// TaskIndex derives the code-task state per (track, chapter). Implemented by
// the submission module.
type TaskIndex interface {
	ChapterTaskStatuses(ctx context.Context, userID string) (map[[2]string]TaskStatus, error)
}

// TaskStatus is the latest code-task state for one chapter.
type TaskStatus struct {
	Status       string
	SubmissionID string
	UpdatedAt    string
	ReviewNote   string
}

// QuizIndex derives quiz state per chapter and per track exam. Implemented by
// the quiz module.
type QuizIndex interface {
	ChapterResults(ctx context.Context, userID string) (map[[2]string]QuizResult, error)
	FinalExamResults(ctx context.Context, userID string) (map[string]QuizResult, error)
	// HasFinalExam reports whether a track has a published final exam.
	HasFinalExam(ctx context.Context, trackID string) (bool, error)
	CountChapterQuizzes(ctx context.Context, trackID string) (int, error)
}

// QuizResult is the derived quiz outcome for one quiz.
type QuizResult struct {
	QuizID      string
	Score       int
	Passed      bool
	Attempts    int
	SubmittedAt string
	TrackSlug   string
	ChapterSlug string
}

// Service implements content read use-cases.
type Service struct {
	repo    *Repository
	tasks   TaskIndex
	quizzes QuizIndex
}

func NewService(repo *Repository) *Service { return &Service{repo: repo} }

// WithTaskIndex wires code-task derivation (called at app startup).
func (s *Service) WithTaskIndex(index TaskIndex) *Service {
	s.tasks = index
	return s
}

// WithQuizIndex wires quiz derivation (called at app startup).
func (s *Service) WithQuizIndex(index QuizIndex) *Service {
	s.quizzes = index
	return s
}

// ListTracks returns published tracks with the caller's aggregate progress.
func (s *Service) ListTracks(ctx context.Context, userID string) ([]TrackProgress, error) {
	rows, err := s.repo.ListTracks(ctx, false)
	if err != nil {
		return nil, httpserver.Internal("Gagal membaca daftar track")
	}

	quizByChapter, examByTrack, taskByChapter := s.indexes(ctx, userID)

	out := make([]TrackProgress, 0, len(rows))
	for _, row := range rows {
		chapters, err := s.repo.ListChaptersByTrack(ctx, dbconv.UUID(row.ID), false)
		if err != nil {
			return nil, httpserver.Internal("Gagal menghitung bab")
		}
		item := TrackProgress{Track: trackFromRow(row, len(chapters)), TotalCount: len(chapters)}
		for _, chapter := range chapters {
			key := [2]string{row.Slug, chapter.Slug}
			if result, ok := quizByChapter[key]; ok {
				if result.Passed {
					item.CompletedCount++
				}
			}
			if task, ok := taskByChapter[key]; ok && task.Status == "approved" {
				item.TaskDoneCount++
			}
		}
		if s.quizzes != nil {
			if has, err := s.quizzes.HasFinalExam(ctx, dbconv.UUID(row.ID)); err == nil && has {
				item.ExamAvailable = true
			}
		}
		if exam, ok := examByTrack[row.Slug]; ok {
			item.ExamAvailable = true
			item.ExamPassed = exam.Passed
			score := exam.Score
			item.ExamScore = &score
		}
		quizCount := len(chapters)
		if s.quizzes != nil {
			if count, err := s.quizzes.CountChapterQuizzes(ctx, dbconv.UUID(row.ID)); err == nil && count > 0 {
				quizCount = count
			}
		}
		item.ExamUnlocked = item.ExamAvailable && quizCount > 0 && item.CompletedCount >= quizCount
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

	quizByChapter, examByTrack, taskByChapter := s.indexes(ctx, userID)

	chapters := make([]ChapterProgress, 0, len(rows))
	completed, taskDone := 0, 0
	for _, row := range rows {
		chapter := ChapterProgress{Chapter: chapterFromRow(row, track.Slug)}
		key := [2]string{track.Slug, row.Slug}

		if result, ok := quizByChapter[key]; ok {
			chapter.HasQuiz = true
			chapter.Statuses.QuizID = &result.QuizID
			chapter.Statuses.QuizPassed = result.Passed
			chapter.Statuses.QuizAttempts = result.Attempts
			score := result.Score
			chapter.Statuses.QuizScore = &score
			if result.Passed {
				chapter.Completed = true
			}
		}

		if task, ok := taskByChapter[key]; ok {
			chapter.HasCodeTask = true
			chapter.Statuses.TaskStatus = task.Status
			if task.SubmissionID != "" {
				id := task.SubmissionID
				chapter.Statuses.TaskID = &id
			}
			if task.UpdatedAt != "" {
				at := task.UpdatedAt
				chapter.Statuses.TaskUpdatedAt = &at
			}
			if task.ReviewNote != "" {
				note := task.ReviewNote
				chapter.Statuses.TaskReviewNote = &note
			}
			if task.Status == "approved" {
				taskDone++
			}
		} else {
			chapter.Statuses.TaskStatus = "none"
		}

		if chapter.Completed {
			completed++
		}
		chapters = append(chapters, chapter)
	}

	sort.SliceStable(chapters, func(i, j int) bool {
		return chapters[i].Position < chapters[j].Position
	})

	detail := &TrackDetail{
		TrackProgress: TrackProgress{
			Track:          trackFromRow(track, len(chapters)),
			CompletedCount: completed,
			TaskDoneCount:  taskDone,
			TotalCount:     len(chapters),
		},
		Chapters: chapters,
	}
	if s.quizzes != nil {
		if has, err := s.quizzes.HasFinalExam(ctx, dbconv.UUID(track.ID)); err == nil && has {
			detail.ExamAvailable = true
		}
	}
	if exam, ok := examByTrack[track.Slug]; ok {
		detail.ExamAvailable = true
		detail.ExamPassed = exam.Passed
		score := exam.Score
		detail.ExamScore = &score
	}
	// Exam unlocks only when every chapter that has a quiz is passed.
	quizCount := detail.TotalCount
	if s.quizzes != nil {
		if count, err := s.quizzes.CountChapterQuizzes(ctx, dbconv.UUID(track.ID)); err == nil && count > 0 {
			quizCount = count
		}
	}
	detail.ExamUnlocked = detail.ExamAvailable && detail.CompletedCount >= quizCount
	return detail, nil
}

// Chapter returns one chapter (markdown + caller's statuses).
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

	quizByChapter, _, taskByChapter := s.indexes(ctx, userID)
	out := &ChapterProgress{Chapter: chapterFromRow(row, trackSlug)}
	key := [2]string{trackSlug, chapterSlug}

	if result, ok := quizByChapter[key]; ok {
		out.HasQuiz = true
		out.Statuses.QuizID = &result.QuizID
		out.Statuses.QuizPassed = result.Passed
		out.Statuses.QuizAttempts = result.Attempts
		score := result.Score
		out.Statuses.QuizScore = &score
		out.Completed = result.Passed
	}
	if task, ok := taskByChapter[key]; ok {
		out.HasCodeTask = true
		out.Statuses.TaskStatus = task.Status
		if task.SubmissionID != "" {
			id := task.SubmissionID
			out.Statuses.TaskID = &id
		}
		if task.UpdatedAt != "" {
			at := task.UpdatedAt
			out.Statuses.TaskUpdatedAt = &at
		}
		if task.ReviewNote != "" {
			note := task.ReviewNote
			out.Statuses.TaskReviewNote = &note
		}
	} else {
		out.Statuses.TaskStatus = "none"
	}
	return out, nil
}

// ChapterRow resolves a chapter by slugs (used by the submission module).
func (s *Service) ChapterRow(ctx context.Context, trackSlug, chapterSlug string) (db.Chapter, error) {
	return s.repo.GetChapterBySlug(ctx, trackSlug, chapterSlug)
}

// ChapterMetaByID returns slugs/title for a chapter id.
func (s *Service) ChapterMetaByID(ctx context.Context, chapterID string) (db.GetChapterMetaByIDRow, error) {
	return s.repo.ChapterByID(ctx, chapterID)
}

// SlugsByChapterID implements quiz.ChapterLocator.
func (s *Service) SlugsByChapterID(ctx context.Context, chapterID string) (string, string, error) {
	row, err := s.repo.ChapterByID(ctx, chapterID)
	if err != nil {
		return "", "", err
	}
	return row.TrackSlug, row.ChapterSlug, nil
}

// TrackSlugByID implements quiz.ChapterLocator.
func (s *Service) TrackSlugByID(ctx context.Context, trackID string) (string, error) {
	row, err := s.repo.TrackByID(ctx, trackID)
	if err != nil {
		return "", err
	}
	return row.Slug, nil
}

func (s *Service) indexes(ctx context.Context, userID string) (map[[2]string]QuizResult, map[string]QuizResult, map[[2]string]TaskStatus) {
	quizByChapter := map[[2]string]QuizResult{}
	examByTrack := map[string]QuizResult{}
	tasks := map[[2]string]TaskStatus{}

	if userID == "" {
		return quizByChapter, examByTrack, tasks
	}
	if s.quizzes != nil {
		if result, err := s.quizzes.ChapterResults(ctx, userID); err == nil {
			quizByChapter = result
		}
		if result, err := s.quizzes.FinalExamResults(ctx, userID); err == nil {
			examByTrack = result
		}
	}
	if s.tasks != nil {
		if result, err := s.tasks.ChapterTaskStatuses(ctx, userID); err == nil {
			tasks = result
		}
	}
	return quizByChapter, examByTrack, tasks
}
