package content

// Track is a language track (java, c).
type Track struct {
	Slug           string `json:"slug"`
	Title          string `json:"title"`
	Tagline        string `json:"tagline"`
	Description    string `json:"description"`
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

// ChapterProgress is a chapter plus the caller's derived status.
type ChapterProgress struct {
	Chapter
	Status          string  `json:"status"`
	SubmissionID    *string `json:"submission_id"`
	LastSubmittedAt *string `json:"last_submitted_at"`
}

// TrackProgress is a track plus the caller's aggregate progress.
type TrackProgress struct {
	Track
	ApprovedCount int `json:"approved_count"`
	PendingCount  int `json:"pending_count"`
	TotalCount    int `json:"total_count"`
}

// TrackDetail is a track with all its chapters.
type TrackDetail struct {
	TrackProgress
	Chapters []ChapterProgress `json:"chapters"`
}

// ChapterDetail is one chapter with per-user status (for the reader page).
type ChapterDetail struct {
	ChapterProgress
}
