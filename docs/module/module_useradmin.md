# Module: useradmin

## Ringkasan
Admin melihat user dan mengubah nama, role, status aktif.

## Endpoint
`GET /admin/users`, `PATCH /admin/users/{id}`.

## File
`internal/modules/useradmin/{model,repo,service,handler,routes,module}.go`

## Catatan
- Perubahan role dan penonaktifan mencabut semua refresh token user.
- Middleware auth memeriksa `is_active` tiap request → token lama langsung mati.
- Tidak ada create/invite/reset password di v1.

## Changelog
- 2026-10-22 — dibuat.
