package quiz

import "encoding/json"

// Item is a learner-facing quiz question. answer_json and explanation are never
// included before submission.
type Item struct {
	ID       string          `json:"id"`
	Kind     string          `json:"kind"`
	Position int32           `json:"position"`
	Points   int32           `json:"points"`
	Prompt   json.RawMessage `json:"prompt"`
}

// Quiz is the learner-facing quiz shape (items have no answers).
type Quiz struct {
	ID            string `json:"id"`
	Kind          string `json:"kind"`
	Title         string `json:"title"`
	PassThreshold int    `json:"pass_threshold"`
	TrackSlug     string `json:"track_slug"`
	ChapterSlug   string `json:"chapter_slug,omitempty"`
	ItemCount     int    `json:"item_count"`
	Items         []Item `json:"items,omitempty"`
	// LatestAttempt is the newest attempt summary (nil when never attempted).
	LatestAttempt *AttemptSummary `json:"latest_attempt"`
	// BestScore is the highest score achieved (drives gating).
	BestScore *AttemptSummary `json:"best_attempt"`
}

// AttemptSummary is a lightweight attempt record for progress derivation.
type AttemptSummary struct {
	AttemptID   string `json:"attempt_id"`
	Score       int    `json:"score"`
	Passed      bool   `json:"passed"`
	SubmittedAt string `json:"submitted_at"`
}

// AnswerInput is one submitted answer.
type AnswerInput struct {
	ItemID string          `json:"item_id"`
	Answer json.RawMessage `json:"answer"`
}

// SubmitInput is the batch submission for one attempt.
type SubmitInput struct {
	Answers []AnswerInput `json:"answers" validate:"required,min=1,dive"`
}

// AnswerResult is the per-item evaluation returned after submission.
type AnswerResult struct {
	ItemID        string          `json:"item_id"`
	Correct       bool            `json:"correct"`
	PointsAwarded float64         `json:"points_awarded"`
	MaxPoints     float64         `json:"max_points"`
	CorrectAnswer json.RawMessage `json:"correct_answer"`
	Explanation   string          `json:"explanation"`
}

// Result is the full attempt result.
type Result struct {
	AttemptID     string         `json:"attempt_id"`
	QuizID        string         `json:"quiz_id"`
	Score         int            `json:"score"`
	EarnedPoints  float64        `json:"earned_points"`
	TotalPoints   float64        `json:"total_points"`
	Correct       int            `json:"correct"`
	ItemCount     int            `json:"item_count"`
	Passed        bool           `json:"passed"`
	PassThreshold int            `json:"pass_threshold"`
	SubmittedAt   string         `json:"submitted_at"`
	Answers       []AnswerResult `json:"answers"`
}

// ProgressEntry is the derived state of one quiz for the current user.
type ProgressEntry struct {
	QuizID      *string `json:"quiz_id"`
	Kind        string  `json:"kind"`
	TrackSlug   string  `json:"track_slug"`
	ChapterSlug string  `json:"chapter_slug,omitempty"`
	BestScore   *int    `json:"best_score"`
	Passed      bool    `json:"passed"`
	Attempts    int     `json:"attempts"`
}
