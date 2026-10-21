# PRD: 003-submission

> Group: Bukti belajar · Status: implemented

## Ringkasan
Upload berkas + output program, review manual oleh admin.

## Scope
- `POST /submissions` multipart: `track_slug`, `chapter_slug`, `output_text`, `note`, `files[]`.
- Berkas disimpan di Crabvault: `submissions/{user_id}/{submission_id}/{nn}.{ext}`.
- List/detail/unduh milik sendiri; admin bisa melihat semua.
- Review: approve/reject + catatan; reject wajib catatan.
- Kuota: 10 submission/24 jam, 5 pending bersamaan (konfigurabel).

## Aturan
- Ekstensi allowlist: `.java .c .h .txt .md`.
- Maks 5 berkas, 5 MB/berkas, output 20.000 karakter.
- Submission yang sudah direview tidak bisa direview ulang → 409.
- Learner lain mendapat 404 (bukan 403) agar keberadaan data tidak bocor.

## Acceptance
- [x] Upload → pending, file tersimpan & bisa diunduh pemilik.
- [x] Approve → progres bab menjadi `approved`.
- [x] Reject tanpa catatan → 400.
- [x] Review kedua → 409.
- [x] Kuota ditegakkan sebelum upload.

## Changelog
- 2026-10-22 — dibuat.
