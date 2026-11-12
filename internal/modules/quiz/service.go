package quiz

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgtype"

	"nolsatu-api/internal/modules/content"
	"nolsatu-api/internal/platform/db"
	"nolsatu-api/internal/platform/dbconv"
	"nolsatu-api/internal/platform/httpserver"
)

// ChapterLocator resolves a chapter id to its track/chapter slugs. Implemented
// by the content module to avoid a package cycle.
type ChapterLocator interface {
	SlugsByChapterID(ctx context.Context, chapterID string) (trackSlug, chapterSlug string, err error)
	TrackSlugByID(ctx context.Context, trackID string) (string, error)
}

// Service implements quiz read/submit use-cases.
type Service struct {
	repo    *Repository
	locator ChapterLocator
}

func NewService(repo *Repository) *Service { return &Service{repo: repo} }

// WithLocator wires chapter lookup (called at app startup).
func (s *Service) WithLocator(locator ChapterLocator) *Service {
	s.locator = locator
	return s
}

// ChapterQuiz returns the chapter quiz with items (answers stripped).
func (s *Service) ChapterQuiz(ctx context.Context, userID, trackSlug, chapterSlug string) (*Quiz, error) {
	row, err := s.repo.ByChapter(ctx, trackSlug, chapterSlug)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return nil, httpserver.NotFound("Kuis untuk bab ini belum tersedia")
		}
		return nil, httpserver.Internal("Gagal membaca kuis")
	}
	return s.build(ctx, userID, row, trackSlug, chapterSlug)
}

// FinalExam returns the course final exam. Access is gated: the learner must
// have passed every chapter quiz first.
func (s *Service) FinalExam(ctx context.Context, userID, trackSlug string) (*Quiz, error) {
	row, err := s.repo.FinalExam(ctx, trackSlug)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return nil, httpserver.NotFound("Ujian akhir untuk course ini belum tersedia")
		}
		return nil, httpserver.Internal("Gagal membaca ujian")
	}
	if err := s.ensureExamUnlocked(ctx, userID, dbconv.UUID(row.TrackID)); err != nil {
		return nil, err
	}
	return s.build(ctx, userID, row, trackSlug, "")
}

// ensureExamUnlocked checks that the user passed all chapter quizzes of a track.
func (s *Service) ensureExamUnlocked(ctx context.Context, userID, trackID string) error {
	if userID == "" {
		return httpserver.Unauthorized("Autentikasi diperlukan")
	}
	total, err := s.repo.CountChapterQuizzes(ctx, trackID)
	if err != nil {
		return httpserver.Internal("Gagal memeriksa syarat ujian")
	}
	if total == 0 {
		return httpserver.NotFound("Ujian belum tersedia")
	}
	passed, err := s.repo.CountPassedForTrack(ctx, userID, trackID)
	if err != nil {
		return httpserver.Internal("Gagal memeriksa progres")
	}
	if passed < total {
		return httpserver.NewError(403, "EXAM_LOCKED",
			fmt.Sprintf("Lulus semua kuis bab dulu (%d/%d selesai)", passed, total))
	}
	return nil
}

func (s *Service) build(ctx context.Context, userID string, row db.Quiz, trackSlug, chapterSlug string) (*Quiz, error) {
	items, err := s.repo.Items(ctx, dbconv.UUID(row.ID))
	if err != nil {
		return nil, httpserver.Internal("Gagal membaca soal")
	}

	out := &Quiz{
		ID:            dbconv.UUID(row.ID),
		Kind:          row.Kind,
		Title:         row.Title,
		PassThreshold: int(row.PassThreshold),
		TrackSlug:     trackSlug,
		ChapterSlug:   chapterSlug,
		ItemCount:     len(items),
		Items:         make([]Item, 0, len(items)),
	}
	for _, item := range items {
		out.Items = append(out.Items, Item{
			ID:       dbconv.UUID(item.ID),
			Kind:     item.Kind,
			Position: item.Position,
			Points:   item.Points,
			Prompt:   json.RawMessage(item.PromptJson),
		})
	}

	if userID != "" {
		results, err := s.repo.LatestResults(ctx, userID)
		if err != nil {
			return nil, httpserver.Internal("Gagal membaca riwayat kuis")
		}
		quizID := dbconv.UUID(row.ID)
		var best *AttemptSummary
		for _, res := range results {
			if dbconv.UUID(res.QuizID) != quizID {
				continue
			}
			summary := AttemptSummary{
				Score:       int(res.Score),
				Passed:      res.Passed,
				SubmittedAt: dbconv.Timestamptz(res.SubmittedAt).Format(time.RFC3339),
			}
			if best == nil || summary.Score > best.Score {
				best = &summary
			}
			out.LatestAttempt = &summary
		}
		out.BestScore = best
	}
	return out, nil
}

// Submit grades all answers server-side and persists the attempt.
func (s *Service) Submit(ctx context.Context, userID, quizID string, in SubmitInput) (*Result, error) {
	quizRow, err := s.repo.ByID(ctx, quizID)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return nil, httpserver.NotFound("Kuis tidak ditemukan")
		}
		return nil, httpserver.Internal("Gagal membaca kuis")
	}
	if !quizRow.Published {
		return nil, httpserver.NotFound("Kuis tidak ditemukan")
	}
	if quizRow.Kind == "final_exam" {
		if err := s.ensureExamUnlocked(ctx, userID, dbconv.UUID(quizRow.TrackID)); err != nil {
			return nil, err
		}
	}

	items, err := s.repo.Items(ctx, quizID)
	if err != nil {
		return nil, httpserver.Internal("Gagal membaca soal")
	}
	if len(items) == 0 {
		return nil, httpserver.BadRequest("Kuis ini belum punya soal")
	}

	byID := make(map[string]db.QuizItem, len(items))
	totalPoints := 0.0
	for _, item := range items {
		byID[dbconv.UUID(item.ID)] = item
		totalPoints += float64(item.Points)
	}

	submitted := make(map[string]json.RawMessage, len(in.Answers))
	for _, answer := range in.Answers {
		submitted[answer.ItemID] = answer.Answer
	}

	results := make([]AnswerResult, 0, len(in.Answers))
	earned := 0.0
	correct := 0
	for _, answer := range in.Answers {
		item, ok := byID[answer.ItemID]
		if !ok {
			return nil, httpserver.BadRequest("Ada jawaban untuk soal yang bukan bagian kuis ini")
		}
		isCorrect, awarded := Evaluate(item.Kind, item.PromptJson, item.AnswerJson, answer.Answer, item.Points)
		if isCorrect {
			correct++
		}
		earned += awarded
		results = append(results, AnswerResult{
			ItemID:        answer.ItemID,
			Correct:       isCorrect,
			PointsAwarded: awarded,
			MaxPoints:     float64(item.Points),
			CorrectAnswer: json.RawMessage(item.AnswerJson),
			Explanation:   item.Explanation,
		})
	}

	// Score denominator is the whole quiz, not only answered items: skipping
	// questions must not inflate the percentage.
	score := 0
	if totalPoints > 0 {
		score = int((earned / totalPoints) * 100)
	}
	passed := score >= int(quizRow.PassThreshold)

	attempt, err := s.repo.CreateAttempt(ctx, db.CreateQuizAttemptParams{
		QuizID:       quizRow.ID,
		UserID:       dbconv.ToUUID(userID),
		Score:        int32(score),
		EarnedPoints: numeric(earned),
		TotalPoints:  numeric(totalPoints),
		Passed:       passed,
	})
	if err != nil {
		return nil, httpserver.Internal("Gagal menyimpan attempt")
	}

	for _, result := range results {
		if _, err := s.repo.CreateAnswer(ctx, db.CreateQuizAnswerParams{
			AttemptID:     attempt.ID,
			ItemID:        dbconv.ToUUID(result.ItemID),
			AnswerJson:    submitted[result.ItemID],
			Correct:       result.Correct,
			PointsAwarded: numeric(result.PointsAwarded),
		}); err != nil {
			return nil, httpserver.Internal("Gagal menyimpan jawaban")
		}
	}

	return &Result{
		AttemptID:     dbconv.UUID(attempt.ID),
		QuizID:        quizID,
		Score:         score,
		EarnedPoints:  round2(earned),
		TotalPoints:   round2(totalPoints),
		Correct:       correct,
		ItemCount:     len(items),
		Passed:        passed,
		PassThreshold: int(quizRow.PassThreshold),
		SubmittedAt:   dbconv.Timestamptz(attempt.SubmittedAt).Format(time.RFC3339),
		Answers:       results,
	}, nil
}

// ChapterResults implements content.QuizIndex: latest result per chapter quiz.
func (s *Service) ChapterResults(ctx context.Context, userID string) (map[[2]string]content.QuizResult, error) {
	attempts, err := s.repo.RecentAttempts(ctx, userID, 200)
	if err != nil {
		return nil, err
	}
	if s.locator == nil {
		return map[[2]string]content.QuizResult{}, nil
	}

	// Count attempts per quiz, then keep the newest attempt per quiz.
	type agg struct {
		result content.QuizResult
		seen   bool
	}
	perQuiz := make(map[string]*agg)
	for _, attempt := range attempts {
		quizID := dbconv.UUID(attempt.QuizID)
		entry, ok := perQuiz[quizID]
		if !ok {
			entry = &agg{result: content.QuizResult{QuizID: quizID}}
			perQuiz[quizID] = entry
		}
		entry.result.Attempts++
		if !entry.seen {
			// Attempts are ordered newest first.
			entry.result.Score = int(attempt.Score)
			entry.result.Passed = attempt.Passed
			entry.result.SubmittedAt = dbconv.Timestamptz(attempt.SubmittedAt).Format(time.RFC3339)
			entry.seen = true
		}
	}

	out := make(map[[2]string]content.QuizResult, len(perQuiz))
	for quizID, entry := range perQuiz {
		quizRow, err := s.repo.ByID(ctx, quizID)
		if err != nil || !quizRow.ChapterID.Valid || quizRow.Kind != "chapter_quiz" {
			continue
		}
		trackSlug, chapterSlug, err := s.locator.SlugsByChapterID(ctx, dbconv.UUID(quizRow.ChapterID))
		if err != nil {
			continue
		}
		result := entry.result
		result.TrackSlug = trackSlug
		result.ChapterSlug = chapterSlug
		out[[2]string{trackSlug, chapterSlug}] = result
	}
	return out, nil
}

// FinalExamResults implements content.QuizIndex: latest final exam per track.
func (s *Service) FinalExamResults(ctx context.Context, userID string) (map[string]content.QuizResult, error) {
	attempts, err := s.repo.RecentAttempts(ctx, userID, 200)
	if err != nil {
		return nil, err
	}
	if s.locator == nil {
		return map[string]content.QuizResult{}, nil
	}

	out := make(map[string]content.QuizResult)
	for _, attempt := range attempts {
		quizID := dbconv.UUID(attempt.QuizID)
		quizRow, err := s.repo.ByID(ctx, quizID)
		if err != nil || quizRow.Kind != "final_exam" {
			continue
		}
		trackSlug, err := s.locator.TrackSlugByID(ctx, dbconv.UUID(quizRow.TrackID))
		if err != nil {
			continue
		}
		existing, ok := out[trackSlug]
		if !ok {
			out[trackSlug] = content.QuizResult{
				QuizID:    quizID,
				Score:     int(attempt.Score),
				Passed:    attempt.Passed,
				Attempts:  1,
				TrackSlug: trackSlug,
			}
			continue
		}
		existing.Attempts++
		if int(attempt.Score) > existing.Score {
			existing.Score = int(attempt.Score)
			existing.Passed = attempt.Passed
			out[trackSlug] = existing
		}
	}
	return out, nil
}

// HasFinalExam reports whether a track has a published final exam.
func (s *Service) HasFinalExam(ctx context.Context, trackID string) (bool, error) {
	return s.repo.HasFinalExam(ctx, trackID)
}

// CountChapterQuizzes reports how many published chapter quizzes a track has.
func (s *Service) CountChapterQuizzes(ctx context.Context, trackID string) (int, error) {
	count, err := s.repo.CountChapterQuizzes(ctx, trackID)
	return int(count), err
}

// PassedChapterCount returns how many chapter quizzes the user has passed.
func (s *Service) PassedChapterCount(ctx context.Context, userID, trackID string) (int, error) {
	count, err := s.repo.CountPassedForTrack(ctx, userID, trackID)
	if err != nil {
		return 0, err
	}
	return int(count), nil
}

func numeric(v float64) pgtype.Numeric {
	return dbconv.ToNumeric(v)
}
