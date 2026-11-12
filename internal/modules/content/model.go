package content

// Track is a language track (java, c).
type Track struct {
	Slug           string `json:"slug"`
	Title          string `json:"title"`
	Tagline        string `json:"tagline"`
	Description    string `json:"description"`
	IntroMD        string `json:"intro_md"`
	Language       string `json:"language"`
	Position       int32  `json:"position"`
	Status         string `json:"status"`
	Published      bool   `json:"published"`
	ChapterCount   int    `json:"chapter_count"`
	EstimatedHours int    `json:"estimated_hours"`
}

// Chapter is one markdown chapter inside a track.
type Chapter struct {
	TrackSlug        string `json:"track_slug"`
	Slug             string `json:"slug"`
	Title            string `json:"title"`
	Summary          string `json:"summary"`
	ContentMD        string `json:"content_md"`
	Position         int32  `json:"position"`
	EstimatedMinutes int    `json:"estimated_minutes"`
	Published        bool   `json:"published"`
}

// ChapterStatuses describes the two independent progress tracks per chapter.
type ChapterStatuses struct {
	// Quiz state (drives chapter completion).
	QuizID       *string `json:"quiz_id"`
	QuizPassed   bool    `json:"quiz_passed"`
	QuizScore    *int    `json:"quiz_score"`
	QuizAttempts int     `json:"quiz_attempts"`
	// Code task state (independent, never blocks the next chapter).
	TaskStatus     string  `json:"task_status"` // none | not_submitted | pending | approved | rejected
	TaskID         *string `json:"task_id"`
	TaskUpdatedAt  *string `json:"task_updated_at"`
	TaskReviewNote *string `json:"task_review_note"`
}

// ChapterProgress is a chapter plus the caller's derived status.
type ChapterProgress struct {
	Chapter
	Statuses    ChapterStatuses `json:"statuses"`
	Completed   bool            `json:"completed"`
	HasQuiz     bool            `json:"has_quiz"`
	HasCodeTask bool            `json:"has_code_task"`
}

// TrackProgress is a track plus the caller's aggregate progress.
type TrackProgress struct {
	Track
	CompletedCount int  `json:"completed_count"`
	TaskDoneCount  int  `json:"task_done_count"`
	TotalCount     int  `json:"total_count"`
	ExamAvailable  bool `json:"exam_available"`
	ExamUnlocked   bool `json:"exam_unlocked"`
	ExamPassed     bool `json:"exam_passed"`
	ExamScore      *int `json:"exam_score"`
}

// TrackDetail is a track with all its chapters.
type TrackDetail struct {
	TrackProgress
	Chapters []ChapterProgress `json:"chapters"`
}
