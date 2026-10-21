# Module: content

## Ringkasan
Track → Chapter (markdown utuh) + status per bab untuk user.

## Endpoint
`GET /tracks`, `GET /tracks/{slug}`, `GET /tracks/{slug}/chapters/{chapterSlug}`.

## File
`internal/modules/content/{model,view,repo,service,handler,routes,module}.go`

## Catatan
- Progres tidak disimpan: `SubmissionIndex` (diimplementasi modul submission)
  menyuntikkan status terbaru per (track, chapter).
- Bab/track unpublished → 404, bukan 403.
- `estimated_minutes` dihitung dari jumlah kata (~180 wpm, minimum 4).

## Changelog
- 2026-10-22 — dibuat.
