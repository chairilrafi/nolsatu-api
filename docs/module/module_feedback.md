# Module: feedback

## Ringkasan
Kiriman publik dari halaman kontak + inbox admin. Tidak butuh akun.

## Endpoint
`POST /api/v1/feedback` (publik, token opsional), `GET/PATCH/DELETE
/api/v1/admin/feedback`.

## File
`internal/modules/feedback/{model,repo,service,handler,routes,module}.go`,
`db/migrations/0003_feedback.sql`, `db/queries/feedback.sql`.

## Catatan
- `OptionalMiddleware` mengisi principal bila token valid, tanpa menolak
  permintaan anonim.
- Rate limit memakai hash IP, bukan alamat asli.
- Honeypot `website` membalas `201` palsu supaya bot tidak belajar.
- Status admin: `new`, `read`, `archived`; hapus = soft delete.
- `meta.counters` dihitung ulang tiap list (new/read/total).

## Changelog
- 2026-10-23 — dibuat.
