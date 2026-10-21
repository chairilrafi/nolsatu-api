package submission

// FileInput is one uploaded file (already read into memory by the handler).
type FileInput struct {
	Filename  string
	Mime      string
	SizeBytes int64
	Data      []byte
	SHA256    string
}

// CreateInput is the service input for a new submission.
type CreateInput struct {
	UserID      string
	TrackSlug   string
	ChapterSlug string
	OutputText  string
	Note        string
	Files       []FileInput
}

// FileView is the public shape of a submission file.
type FileView struct {
	ID        string `json:"id"`
	Filename  string `json:"filename"`
	Mime      string `json:"mime"`
	SizeBytes int64  `json:"size_bytes"`
}

// Submission is the learner-facing view.
type Submission struct {
	ID              string     `json:"id"`
	UserID          string     `json:"user_id"`
	UserDisplayName string     `json:"user_display_name,omitempty"`
	UserEmail       string     `json:"user_email,omitempty"`
	TrackSlug       string     `json:"track_slug"`
	ChapterSlug     string     `json:"chapter_slug"`
	ChapterTitle    string     `json:"chapter_title"`
	OutputText      string     `json:"output_text"`
	Note            string     `json:"note"`
	Status          string     `json:"status"`
	CreatedAt       string     `json:"created_at"`
	ReviewedAt      *string    `json:"reviewed_at"`
	ReviewedBy      *string    `json:"reviewed_by"`
	ReviewNote      *string    `json:"review_note"`
	Files           []FileView `json:"files"`
}

// ReviewInput is the admin decision payload.
type ReviewInput struct {
	Status     string `json:"status" validate:"required,oneof=approved rejected"`
	ReviewNote string `json:"review_note" validate:"max=2000"`
}
