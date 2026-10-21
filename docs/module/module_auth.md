# Module: auth

## Ringkasan
Register/login email+password, refresh rotasi, logout, profil.

## Endpoint
`POST /auth/register|login|refresh|logout`, `GET|PATCH /me`.

## File
`internal/modules/auth/{model,view,repo,service,handler,routes,module}.go`

## Catatan
- Password bcrypt (default cost); tidak pernah dikembalikan di response.
- Refresh token disimpan sebagai SHA-256 hash; rotasi mencabut token lama.
- `SetUserStatusResolver` membuat perubahan role/nonaktif langsung berlaku.

## Changelog
- 2026-10-22 — dibuat.
