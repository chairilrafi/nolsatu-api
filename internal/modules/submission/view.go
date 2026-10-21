package submission

import (
	"time"

	"nolsatu-api/internal/platform/db"
	"nolsatu-api/internal/platform/dbconv"
)

func fileView(f db.SubmissionFile) FileView {
	return FileView{
		ID:        dbconv.UUID(f.ID),
		Filename:  f.Filename,
		Mime:      f.Mime,
		SizeBytes: f.SizeBytes,
	}
}

func submissionFromRow(s db.Submission, files []db.SubmissionFile) Submission {
	return Submission{
		ID:         dbconv.UUID(s.ID),
		UserID:     dbconv.UUID(s.UserID),
		OutputText: s.OutputText,
		Note:       s.Note,
		Status:     s.Status,
		CreatedAt:  dbconv.Timestamptz(s.CreatedAt).Format(time.RFC3339),
		ReviewedAt: formatTimePtr(dbconv.TimePtr(s.ReviewedAt)),
		ReviewedBy: dbconv.UUIDPtr(s.ReviewedBy),
		ReviewNote: dbconv.Text(s.ReviewNote),
		Files:      fileViews(files),
	}
}

func submissionFromUserRow(row db.ListSubmissionsByUserRow, files []db.SubmissionFile) Submission {
	return Submission{
		ID:           dbconv.UUID(row.ID),
		UserID:       dbconv.UUID(row.UserID),
		TrackSlug:    row.TrackSlug,
		ChapterSlug:  row.ChapterSlug,
		ChapterTitle: row.ChapterTitle,
		OutputText:   row.OutputText,
		Note:         row.Note,
		Status:       row.Status,
		CreatedAt:    dbconv.Timestamptz(row.CreatedAt).Format(time.RFC3339),
		ReviewedAt:   formatTimePtr(dbconv.TimePtr(row.ReviewedAt)),
		ReviewedBy:   dbconv.UUIDPtr(row.ReviewedBy),
		ReviewNote:   dbconv.Text(row.ReviewNote),
		Files:        fileViews(files),
	}
}

func submissionFromReviewRow(row db.ListSubmissionsForReviewRow, files []db.SubmissionFile) Submission {
	return Submission{
		ID:              dbconv.UUID(row.ID),
		UserID:          dbconv.UUID(row.UserID),
		UserDisplayName: row.UserDisplayName,
		UserEmail:       row.UserEmail,
		TrackSlug:       row.TrackSlug,
		ChapterSlug:     row.ChapterSlug,
		ChapterTitle:    row.ChapterTitle,
		OutputText:      row.OutputText,
		Note:            row.Note,
		Status:          row.Status,
		CreatedAt:       dbconv.Timestamptz(row.CreatedAt).Format(time.RFC3339),
		ReviewedAt:      formatTimePtr(dbconv.TimePtr(row.ReviewedAt)),
		ReviewedBy:      dbconv.UUIDPtr(row.ReviewedBy),
		ReviewNote:      dbconv.Text(row.ReviewNote),
		Files:           fileViews(files),
	}
}

func fileViews(files []db.SubmissionFile) []FileView {
	out := make([]FileView, 0, len(files))
	for _, f := range files {
		out = append(out, fileView(f))
	}
	return out
}

func formatTimePtr(t *time.Time) *string {
	if t == nil {
		return nil
	}
	s := t.Format(time.RFC3339)
	return &s
}
