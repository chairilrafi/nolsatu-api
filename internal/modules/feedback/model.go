package feedback

// Kind is the feedback category. Mirrors the web enum.
type Kind string

// Allowed kinds.
const (
	KindMasukan Kind = "masukan"
	KindBug     Kind = "bug"
	KindMateri  Kind = "materi"
	KindLainnya Kind = "lainnya"
)

// Status is the admin triage state.
type Status string

// Allowed statuses.
const (
	StatusNew      Status = "new"
	StatusRead     Status = "read"
	StatusArchived Status = "archived"
)

// ValidKind reports whether k is one of the accepted kinds.
func ValidKind(k Kind) bool {
	switch k {
	case KindMasukan, KindBug, KindMateri, KindLainnya:
		return true
	}
	return false
}

// ValidStatus reports whether s is one of the accepted statuses.
func ValidStatus(s Status) bool {
	switch s {
	case StatusNew, StatusRead, StatusArchived:
		return true
	}
	return false
}

// CreateInput is the public submission payload.
type CreateInput struct {
	Kind    Kind   `json:"kind" validate:"required,oneof=masukan bug materi lainnya"`
	Name    string `json:"name" validate:"required,min=2,max=60"`
	Email   string `json:"email" validate:"required,email,max=120"`
	Message string `json:"message" validate:"required,min=20,max=2000"`
	// Website is a honeypot. Real clients never fill it.
	Website string `json:"website"`
}

// Receipt is the response after a successful submission. It intentionally
// omits the message body: the sender already has it.
type Receipt struct {
	ID        string `json:"id"`
	Kind      Kind   `json:"kind"`
	Email     string `json:"email"`
	CreatedAt string `json:"created_at"`
}

// Item is the admin-facing record.
type Item struct {
	ID        string `json:"id"`
	Kind      Kind   `json:"kind"`
	Name      string `json:"name"`
	Email     string `json:"email"`
	Message   string `json:"message"`
	Status    Status `json:"status"`
	UserID    string `json:"user_id,omitempty"`
	CreatedAt string `json:"created_at"`
	UpdatedAt string `json:"updated_at"`
}

// UpdateStatusInput is the admin triage payload.
type UpdateStatusInput struct {
	Status Status `json:"status" validate:"required,oneof=new read archived"`
}

// Meta is the inbox summary shown above the admin list.
type Meta struct {
	New   int `json:"new"`
	Read  int `json:"read"`
	Total int `json:"total"`
}
