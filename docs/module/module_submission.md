# Module: submission

## Ringkasan
Upload berkas + output, list/detail/unduh, review admin.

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

## Changelog
- 2026-10-22 — dibuat.
