# PRD: 006-feedback

> Group: Publik · Status: implemented

## Ringkasan
Masukan publik dari halaman `/contact` masuk ke inbox admin. Tanpa akun, tanpa AI.

## Alur
`POST /api/v1/feedback` → validasi + honeypot + rate limit → tabel `feedback`
→ admin menandai `read`/`archived` di `/admin/feedback`.

## Aturan
- Kind: `masukan | bug | materi | lainnya`.
- Nama 2-60, email maks 120, pesan 20-2000 karakter.
- Honeypot `website`: terisi → balas `201`, tidak disimpan.
- Rate limit: jeda 30 detik per IP, maks 20 per 24 jam. IP di-hash SHA-256
  (16 byte pertama) sebelum disimpan; alamat asli tidak pernah masuk database.
- Token opsional: bila ada, catatan ditautkan ke `user_id`.
- Admin: `GET` (filter status/kind, paginasi, `meta.counters`), `PATCH` status,
  `DELETE` soft delete.

## Acceptance
- [x] Submit valid → `201 { id, kind, email, created_at }`.
- [x] Pesan < 20 karakter / kind asing → `400`.
- [x] Kiriman kedua dalam 30 detik → `429` dengan pesan siap tampil.
- [x] Honeypot tidak menulis baris baru.
- [x] Learner tidak bisa membuka inbox (`403`).
- [x] Admin bisa list, ubah status, dan soft delete.
- [x] Web mode `api` mengirim lewat endpoint dan menampilkan receipt jujur.

## Changelog
- 2026-10-23 — dibuat.
