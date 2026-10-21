# Kontrak API — NolSatu (draft v1)

> Status: **implemented di `nolsatu-api`**, menunggu review owner sebelum web disambung.
> Sumber kebenaran bentuk data: `nolsatu-web/src/lib/api/types.ts` (mock) + kode API nyata.
> Envelope semua respons: `{ "success": bool, "code": int, "message"?: string, "data": any, "meta"?: object }`.

## 1. Pemetaan ke tipe web

| Tipe web (mock) | API | Catatan |
|---|---|---|
| `User` | `UserView` | field sama: `id, email, display_name, role, is_active, created_at`; web memakai `joinedAt` → ganti ke `created_at` |
| `Track` + `TrackProgress` | `Track` + `approved_count/pending_count/total_count` | `chapter_count` & `estimated_hours` dari server |
| `Chapter` | `Chapter` | `content_md` markdown utuh |
| `ChapterProgress` | `Chapter` + `status, submission_id, last_submitted_at` | status: `not_started|pending|approved|rejected` |
| `Submission` | `Submission` | + `user_display_name`, `user_email` (admin) |
| `SubmissionFile` | `FileView` | **tanpa** `preview_text`; isi diambil via endpoint unduh |

Perbedaan yang **wajib** disesuaikan web saat pindah ke `VITE_DATA_SOURCE=api`:

1. Nama field: mock memakai `camelCase` (`displayName`, `chapterCount`), API memakai
   `snake_case` (`display_name`, `chapter_count`). Pilih satu: paling murah adalah mengubah
   mock mengikuti API (snake_case) agar tipe tidak bercabang.
2. `SubmissionFile.previewText` tidak ada di API. Preview kode diambil lewat
   `GET /submissions/{id}/files/{fileId}` (butuh JWT, mengembalikan teks mentah).
3. `Track.language` di API bertipe string bebas (nilai: `java`, `c`, `react`).
4. Upload memakai `multipart/form-data`, bukan JSON:
   `track_slug`, `chapter_slug`, `output_text`, `note`, `files[]`.
5. Auth: response login/register = `{ user, tokens: { access_token, refresh_token, token_type, expires_in } }`.
   Simpan token, kirim `Authorization: Bearer <access_token>`; 401 → coba `POST /auth/refresh` sekali.

## 2. Endpoint

| Method | Path | Auth | Body / Query |
|---|---|---|---|
| POST | `/api/v1/auth/register` | — | `{email, password, display_name}` |
| POST | `/api/v1/auth/login` | — | `{email, password}` |
| POST | `/api/v1/auth/refresh` | — | `{refresh_token}` |
| POST | `/api/v1/auth/logout` | — | `{refresh_token}` |
| GET | `/api/v1/me` | JWT | — |
| PATCH | `/api/v1/me` | JWT | `{display_name?}` |
| GET | `/api/v1/tracks` | JWT | — |
| GET | `/api/v1/tracks/{slug}` | JWT | — |
| GET | `/api/v1/tracks/{slug}/chapters/{chapterSlug}` | JWT | — |
| POST | `/api/v1/submissions` | JWT | multipart |
| GET | `/api/v1/submissions` | JWT | `?page=&limit=` |
| GET | `/api/v1/submissions/{id}` | JWT | — |
| GET | `/api/v1/submissions/{id}/files/{fileId}` | JWT | — (raw bytes) |
| GET | `/api/v1/admin/submissions` | admin | `?status=pending\|approved\|rejected\|all&page=&limit=` |
| POST | `/api/v1/admin/submissions/{id}/review` | admin | `{status, review_note}` |
| GET | `/api/v1/admin/users` | admin | `?search=&page=&limit=` |
| PATCH | `/api/v1/admin/users/{id}` | admin | `{display_name?, role?, is_active?}` |
| GET | `/healthz` | — | — |

## 3. Kode error

| Kode | Status | Kapan |
|---|---|---|
| `BAD_REQUEST` | 400 | validasi gagal, ekstensi/ukuran tidak valid, reject tanpa catatan |
| `UNAUTHORIZED` | 401 | token tidak ada/invalid/kedaluwarsa, akun nonaktif |
| `FORBIDDEN` | 403 | bukan admin, akun dinonaktifkan saat login |
| `NOT_FOUND` | 404 | track/bab/submission/berkas tidak ada atau bukan milik user |
| `CONFLICT` | 409 | email duplikat, submission sudah direview, pending terlalu banyak |
| `TOO_MANY_REQUESTS` | 429 | kuota submission harian habis |
| `STORAGE_UNAVAILABLE` | 503 | Crabvault belum dikonfigurasi |
| `INTERNAL` | 500 | kegagalan server |

## 4. Batas (server-authoritative)

`MAX_FILES_PER_SUBMIT=5`, `MAX_FILE_BYTES=5242880`, `MAX_OUTPUT_CHARS=20000`,
`MAX_SUBMISSIONS_PER_DAY=10`, `MAX_PENDING_PER_USER=5`,
ekstensi `.java .c .h .txt .md`.

## 5. Catatan implementasi

- Progres **tidak disimpan**; `approved_count`/`pending_count` dihitung dari submission
  terbaru per bab. Approve → status bab jadi `approved` pada request berikutnya.
- Role/aktif berubah → refresh token dicabut; user perlu login ulang.
- Semua endpoint learner memakai `user_id` dari JWT, bukan parameter.
