# PRD: 004-admin-users

> Group: Admin · Status: implemented

## Ringkasan
Admin dapat melihat user, mengubah nama/role, dan mengaktifkan/menonaktifkan akun.

## Scope
- `GET /admin/users?search=&page=&limit=`
- `PATCH /admin/users/{id}` — `display_name`, `role`, `is_active`.
- Perubahan role / penonaktifan mencabut semua refresh token.
- Middleware auth memeriksa `is_active` pada setiap request.

## Out of scope v1
Invite/create user, reset password, hapus permanen, audit log terpisah.

## Acceptance
- [x] Learner mendapat 403 di semua route admin.
- [x] Nonaktifkan akun → request berikutnya 401.
- [x] Ubah role → perlu login ulang (token lama tidak membawa role baru).

## Changelog
- 2026-10-22 — dibuat.
