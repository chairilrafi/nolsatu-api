package content

import (
	"strings"

	"nolsatu-api/internal/platform/db"
)

func trackFromRow(t db.Track, chapterCount int) Track {
	return Track{
		Slug:           t.Slug,
		Title:          t.Title,
		Tagline:        t.Tagline,
		Description:    t.Description,
		IntroMD:        t.IntroMd,
		Language:       t.Language,
		Position:       t.Position,
		Status:         t.Status,
		Published:      t.Published,
		ChapterCount:   chapterCount,
		EstimatedHours: estimateHours(chapterCount),
	}
}

func chapterFromRow(c db.Chapter, trackSlug string) Chapter {
	return Chapter{
		TrackSlug:        trackSlug,
		Slug:             c.Slug,
		Title:            c.Title,
		Summary:          c.Summary,
		ContentMD:        c.ContentMd,
		Position:         c.Position,
		EstimatedMinutes: estimateMinutes(c.ContentMd),
		Published:        c.Published,
	}
}

// estimateMinutes is a reading-time estimate (~180 wpm) with a floor of 4.
func estimateMinutes(md string) int {
	words := len(strings.Fields(md))
	minutes := words / 180
	if minutes < 4 {
		return 4
	}
	return minutes
}

func estimateHours(chapters int) int {
	if chapters == 0 {
		return 0
	}
	return chapters
}
