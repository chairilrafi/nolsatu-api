# PRD: 001-auth

> Group: Identity · Status: implemented

## Ringkasan
Register, login, refresh (rotasi), logout, profil `/me`.

## Scope
- Email + password (bcrypt), JWT access + refresh.
- Refresh token disimpan sebagai hash SHA-256; rotasi pada setiap refresh.
- Role `learner` (default) dan `admin`.
- Nonaktifkan akun → token lama ditolak (middleware cek `is_active`).

## Out of scope v1
Google OAuth, verifikasi email, reset password.

## Acceptance
- [x] Register 201, email duplikat 409.
- [x] Login salah 401, akun nonaktif 403.
- [x] Refresh memutar token; token lama 401.
- [x] `GET /me` mengembalikan profil tanpa hash.

## Changelog
- 2026-10-22 — dibuat.
