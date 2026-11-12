package main

import (
	"context"
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"sort"
	"strings"

	"github.com/rs/zerolog"

	"nolsatu-api/internal/platform/db"
)

type quizFile struct {
	Title         string         `json:"title"`
	Kind          string         `json:"kind"`
	PassThreshold int            `json:"pass_threshold"`
	Items         []quizFileItem `json:"items"`
}

type quizFileItem struct {
	Kind        string          `json:"kind"`
	Key         string          `json:"key"`
	Prompt      json.RawMessage `json:"prompt"`
	Answer      json.RawMessage `json:"answer"`
	Explanation string          `json:"explanation"`
	Points      int             `json:"points"`
}

// importQuizzes loads content/<track>/quiz/*.json. Files named _final.json
// become the course final exam; anything else becomes a chapter quiz matched by
// file name to the chapter slug.
func importQuizzes(ctx context.Context, q *db.Queries, contentDir, trackSlug string, track db.Track, log zerolog.Logger) int {
	dir := filepath.Join(contentDir, trackSlug, "quiz")
	entries, err := os.ReadDir(dir)
	if err != nil {
		log.Warn().Str("track", trackSlug).Msgf("folder kuis tidak ada: %s", dir)
		return 0
	}

	names := make([]string, 0, len(entries))
	for _, e := range entries {
		if !e.IsDir() && strings.HasSuffix(e.Name(), ".json") {
			names = append(names, e.Name())
		}
	}
	sort.Strings(names)

	total := 0
	for _, name := range names {
		raw, err := os.ReadFile(filepath.Join(dir, name))
		if err != nil {
			log.Error().Err(err).Msgf("gagal membaca %s", name)
			continue
		}
		var file quizFile
		if err := json.Unmarshal(raw, &file); err != nil {
			log.Error().Err(err).Msgf("JSON kuis tidak valid: %s", name)
			continue
		}
		if file.PassThreshold == 0 {
			file.PassThreshold = 80
		}

		base := strings.TrimSuffix(name, ".json")
		var quizRow db.Quiz
		if base == "_final" || file.Kind == "final_exam" {
			quizRow, err = q.UpsertFinalExam(ctx, db.UpsertFinalExamParams{
				TrackID:       track.ID,
				Title:         file.Title,
				PassThreshold: int32(file.PassThreshold),
				Published:     true,
			})
			if err != nil {
				log.Fatal().Err(err).Msgf("gagal upsert ujian akhir %s", trackSlug)
			}
		} else {
			chapter, err := q.GetChapterBySlug(ctx, db.GetChapterBySlugParams{
				TrackSlug:   trackSlug,
				ChapterSlug: base,
			})
			if err != nil {
				log.Warn().Str("track", trackSlug).Msgf("bab %s tidak ada, kuis dilewati", base)
				continue
			}
			quizRow, err = q.UpsertChapterQuiz(ctx, db.UpsertChapterQuizParams{
				TrackID:       track.ID,
				ChapterID:     chapter.ID,
				Title:         file.Title,
				PassThreshold: int32(file.PassThreshold),
				Published:     true,
			})
			if err != nil {
				log.Fatal().Err(err).Msgf("gagal upsert kuis %s/%s", trackSlug, base)
			}
		}

		for i, item := range file.Items {
			if item.Key == "" {
				item.Key = fmt.Sprintf("%s-%d", base, i+1)
			}
			if item.Points <= 0 {
				item.Points = 1
			}
			if _, err := q.UpsertQuizItem(ctx, db.UpsertQuizItemParams{
				QuizID:      quizRow.ID,
				Kind:        item.Kind,
				PromptJson:  item.Prompt,
				AnswerJson:  item.Answer,
				Explanation: item.Explanation,
				Points:      int32(item.Points),
				Position:    int32(i + 1),
				Status:      "published",
				ContentKey:  item.Key,
			}); err != nil {
				log.Error().Err(err).Msgf("gagal upsert soal %s", item.Key)
				continue
			}
			total++
		}
	}
	return total
}
