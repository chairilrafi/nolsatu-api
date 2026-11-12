# Module: quiz

## Ringkasan
Kuis bab + ujian akhir. Evaluator di server, attempt append-only.

## Endpoint
`GET /tracks/{slug}/chapters/{chapterSlug}/quiz`, `GET /tracks/{slug}/exam`,
`POST /quizzes/{quizId}/attempts`.

## File
`internal/modules/quiz/{model,evaluator,repo,service,handler,routes,module}.go`

## Catatan
- `evaluator.go` murni (tanpa DB) → mudah diuji. Empat tipe: mcq, true_false, fill, short_answer.
- Kunci jawaban (`answer_json`) tidak pernah ada di response learner.
- Skor memakai penyebut poin seluruh kuis, bukan hanya yang dijawab.
- `ensureExamUnlocked` dipanggil saat GET ujian dan saat submit attempt ujian.
- `ChapterResults` dipakai content untuk derivasi `completed`; agregasi attempt per quiz
  dibatasi 200 attempt terakhir per user (cukup untuk v1).

## Changelog
- 2026-10-22 — dibuat.
