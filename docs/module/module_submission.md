# Module: submission

## Ringkasan
"Tugas kode": upload berkas + output, list/detail/unduh, review admin.
Tidak menentukan kelengkapan bab (itu milik modul quiz).

## Endpoint
`POST|GET /submissions`, `GET /submissions/{id}`, `GET /submissions/{id}/files/{fileId}`,
`GET /admin/submissions`, `POST /admin/submissions/{id}/review`.

## File
`internal/modules/submission/{model,view,repo,service,handler,routes,module}.go`

## Catatan
- Urutan: validasi → kuota → buat row → upload Crabvault → simpan file row.
- Path storage: `submissions/{user_id}/{submission_id}/{nn}.{ext}` (snake_case).
- Review memakai `WHERE status='pending'`; baris 0 → 409.
- Reject wajib catatan; approve boleh kosong.
- Learner lain mendapat 404 pada detail/unduh.
- `ChapterTaskStatuses` menyuntikkan status tugas terbaru ke content (jalur progres terpisah).

## Changelog
- 2026-10-22 — dibuat.
