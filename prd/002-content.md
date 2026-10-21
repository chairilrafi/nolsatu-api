# PRD: 002-content

> Group: Kurikulum · Status: implemented

## Ringkasan
Track → Chapter (markdown utuh). Progres diturunkan dari submission.

## Scope
- `GET /tracks` — daftar track + agregat progres user.
- `GET /tracks/{slug}` — track + semua bab published + status per bab.
- `GET /tracks/{slug}/chapters/{chapterSlug}` — markdown utuh + status.
- Bab unpublished tidak tampil dan 404 bila diakses langsung.
- Progress dihitung dari submission terbaru per bab (`latest status per chapter`).

## Out of scope v1
CRUD konten lewat API (importer CLI dipakai sebagai gantinya), komentar, versioning.

## Acceptance
- [x] Importer idempotent (upsert per track+slug), 26 bab terimpor.
- [x] Track unpublished tidak muncul di learner.
- [x] Status bab: not_started / pending / approved / rejected.

## Changelog
- 2026-10-22 — dibuat.
