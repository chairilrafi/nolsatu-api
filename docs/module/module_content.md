# Module: content

## Ringkasan
Course → Intro → Chapter (markdown utuh). Dua jalur progres per bab:
kuis (menentukan selesai) dan tugas kode (terpisah).

## Endpoint
`GET /tracks`, `GET /tracks/{slug}`, `GET /tracks/{slug}/chapters/{chapterSlug}`.

## File
`internal/modules/content/{model,view,repo,service,handler,routes,module}.go`

## Catatan
- Progres tidak disimpan:
  - `QuizIndex` (modul quiz) → `completed`, `quiz_*`, `exam_*`.
  - `TaskIndex` (modul submission) → `task_status`, `task_id`, `task_review_note`.
- `ChapterStatuses` memisahkan dua jalur; `completed` hanya dari kuis lulus.
- `exam_unlocked` = ada ujian published DAN semua chapter quiz lulus.
- Bab/track unpublished → 404, bukan 403.
- `estimated_minutes` dihitung dari jumlah kata (~180 wpm, minimum 4).

## Changelog
- 2026-10-22 — dibuat.
