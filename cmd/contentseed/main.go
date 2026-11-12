// Command contentseed imports markdown chapters from content/<track>/bab/*.md
// into the database. Idempotent: upsert by (track, chapter slug).
package main

import (
	"context"
	"flag"
	"fmt"
	"os"
	"path/filepath"
	"regexp"
	"sort"
	"strconv"
	"strings"

	"nolsatu-api/internal/platform/db"
	"nolsatu-api/internal/platform/logger"

	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/joho/godotenv"
)

type trackSeed struct {
	Slug        string
	Title       string
	Tagline     string
	Description string
	Language    string
	Position    int32
	Status      string
	Published   bool
	Dir         string
}

var tracks = []trackSeed{
	{
		Slug:        "java",
		Title:       "Java",
		Tagline:     "Bahasa pertama yang paling aman untuk pemula",
		Description: "Mulai dari nol: apa itu program, variabel, input, percabangan, perulangan, sampai class & object. Setiap bab memakai analogi yang dekat dengan kehidupan sehari-hari, lalu ditutup latihan yang benar-benar harus kamu ketik sendiri.",
		Language:    "java",
		Position:    1,
		Status:      "live",
		Published:   true,
		Dir:         "java",
	},
	{
		Slug:        "c",
		Title:       "C",
		Tagline:     "Melihat langsung ke mesin, tanpa lapisan",
		Description: "Setelah Java, C membuat banyak hal terasa lebih jelas: memori, pointer, dan bagaimana komputer benar-benar bekerja. Ditulis bertahap, mulai dari yang paling dasar.",
		Language:    "c",
		Position:    2,
		Status:      "live",
		Published:   true,
		Dir:         "c",
	},
	{
		Slug:        "react",
		Title:       "React + Vite",
		Tagline:     "Merakit antarmuka dari komponen",
		Description: "Membangun dashboard CRUD mahasiswa bertahap: setup, komponen, state, form, dan localStorage.",
		Language:    "react",
		Position:    3,
		Status:      "archive",
		Published:   false,
		Dir:         "react",
	},
}

var (
	fileNumRe = regexp.MustCompile(`^(\d+)-(.+)\.md$`)
	h1Re      = regexp.MustCompile(`(?m)^#\s+(.+)$`)
	babPrefix = regexp.MustCompile(`(?i)^Bab\s+\d+\s+[—-]\s+`)
)

func main() {
	dir := flag.String("dir", "../nolsatu-web/content", "folder content")
	seedUsers := flag.Bool("seed-users", false, "juga buat akun demo")
	dryRun := flag.Bool("dry-run", false, "tampilkan tanpa menulis DB")
	flag.Parse()

	_ = godotenv.Load()
	log := logger.New("info", "development")

	dsn := os.Getenv("DATABASE_URL")
	if dsn == "" {
		log.Fatal().Msg("DATABASE_URL wajib diisi")
	}

	ctx := context.Background()
	pool, err := pgxpool.New(ctx, dsn)
	if err != nil {
		log.Fatal().Err(err).Msg("gagal konek database")
	}
	defer pool.Close()
	q := db.New(pool)

	total := 0
	for _, t := range tracks {
		chapterDir := filepath.Join(*dir, t.Dir, "bab")
		entries, err := os.ReadDir(chapterDir)
		if err != nil {
			log.Warn().Str("track", t.Slug).Msgf("folder tidak ada, dilewati: %s", chapterDir)
			continue
		}

		introPath := filepath.Join(*dir, t.Dir, "intro.md")
		introMD := ""
		if raw, err := os.ReadFile(introPath); err == nil {
			introMD = string(raw)
		} else {
			log.Warn().Str("track", t.Slug).Msgf("intro.md tidak ada: %s", introPath)
		}

		if !*dryRun {
			if _, err := q.UpsertTrack(ctx, db.UpsertTrackParams{
				Slug:        t.Slug,
				Title:       t.Title,
				Tagline:     t.Tagline,
				Description: t.Description,
				Language:    t.Language,
				Position:    t.Position,
				Status:      t.Status,
				Published:   t.Published,
				IntroMd:     introMD,
			}); err != nil {
				log.Fatal().Err(err).Msgf("gagal upsert track %s", t.Slug)
			}
		}

		trackRow, err := q.GetTrackBySlug(ctx, t.Slug)
		if err != nil && !*dryRun {
			log.Fatal().Err(err).Msgf("gagal membaca track %s", t.Slug)
		}

		names := make([]string, 0, len(entries))
		for _, e := range entries {
			if !e.IsDir() && strings.HasSuffix(e.Name(), ".md") {
				names = append(names, e.Name())
			}
		}
		sort.Strings(names)

		for _, name := range names {
			m := fileNumRe.FindStringSubmatch(name)
			if m == nil {
				log.Warn().Msgf("nama berkas tidak dikenali, dilewati: %s", name)
				continue
			}
			position, _ := strconv.Atoi(m[1])
			slug := m[2]

			raw, err := os.ReadFile(filepath.Join(chapterDir, name))
			if err != nil {
				log.Fatal().Err(err).Msgf("gagal membaca %s", name)
			}
			content := string(raw)

			title := slug
			if h := h1Re.FindStringSubmatch(content); h != nil {
				title = strings.TrimSpace(babPrefix.ReplaceAllString(h[1], ""))
			}
			summary := deriveSummary(content)

			if *dryRun {
				fmt.Printf("%-6s %-34s %2d  %s\n", t.Slug, slug, position, title)
				total++
				continue
			}

			_, err = q.UpsertChapter(ctx, db.UpsertChapterParams{
				TrackID:   trackRow.ID,
				Slug:      slug,
				Title:     title,
				Summary:   summary,
				ContentMd: content,
				Position:  int32(position),
				Published: t.Published,
			})
			if err != nil {
				log.Fatal().Err(err).Msgf("gagal upsert chapter %s/%s", t.Slug, slug)
			}
			total++
		}
		if !*dryRun {
			quizItems := importQuizzes(ctx, q, *dir, t.Slug, trackRow, log)
			log.Info().Str("track", t.Slug).Int("quiz_items", quizItems).Msg("kuis diproses")
		}
		log.Info().Str("track", t.Slug).Int("files", len(names)).Msg("track diproses")
	}

	if *seedUsers && !*dryRun {
		seedDemoUsers(ctx, q, log)
	}

	log.Info().Int("chapters", total).Bool("dry_run", *dryRun).Msg("selesai")
}

func deriveSummary(md string) string {
	parts := strings.SplitN(md, "\n## ", 2)
	head := parts[0]
	for _, line := range strings.Split(head, "\n") {
		line = strings.TrimSpace(line)
		if len(line) > 60 &&
			!strings.HasPrefix(line, "#") &&
			!strings.HasPrefix(line, ">") &&
			!strings.HasPrefix(line, "```") &&
			!strings.HasPrefix(line, "|") {
			r := strings.NewReplacer("*", "", "_", "", "`", "")
			s := r.Replace(line)
			if len(s) > 180 {
				s = s[:180]
			}
			return s
		}
	}
	return ""
}
