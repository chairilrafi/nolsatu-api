# NolSatu API

Backend **Go** untuk NolSatu — platform course pemrograman. Materi (markdown), submission
berkas + output, review manual, dan progres.

```
Go 1.25 · chi v5 · pgx v5 · sqlc · goose · JWT · zerolog
PostgreSQL native (bukan container) · Crabvault (S3-compatible) untuk berkas
```

## Fitur

| Modul | Ringkasan |
|---|---|
| **Auth** | Register/login email+password, refresh rotasi, logout, `/me` |
| **Content** | Course (intro + chapter markdown), status per bab untuk user |
| **Quiz** | Kuis bab (MCQ/benar-salah/isian/jawaban singkat) + ujian akhir, penilaian server |
| **Submission** | "Tugas kode": upload berkas + output, list/detail/unduh, kuota harian |
| **Admin review** | Antrean pending, approve/reject + catatan |
| **Admin users** | List, ubah role, aktif/nonaktif |

Karakteristik:

- Envelope `{success, code, message, data, meta}`.
- Soft delete (`deleted_at`); tidak ada hard delete.
- Progress **diturunkan**: bab dari `quiz_attempt.passed`, tugas kode dari submission terbaru.
  Tidak ada tabel progres manual, dan tugas kode tidak menahan bab berikutnya.
- Importer konten idempotent (upsert per track+slug).

## Prasyarat

| Tool | Versi |
|---|---|
| Go | ≥ 1.25 |
| PostgreSQL | ≥ 16 (native) |
| sqlc | ≥ 1.27 |
| goose | ≥ 3.24 |

## Setup

```bash
createdb nolsatu
cp .env.example .env      # isi DATABASE_URL + JWT_SECRET
make migrate-up
make seed                 # impor materi + akun demo
make run                  # http://localhost:3170
```

Cek:

```bash
curl -s http://localhost:3170/healthz
# {"success":true,"code":200,"data":{"status":"up"}}
```

Akun demo (`make seed`):

| Email | Password | Role |
|---|---|---|
| `admin@nolsatu.local` | `password` | admin |
| `kiki@nolsatu.local` | `password` | learner |

## Perintah

```bash
make run               # jalankan API
make sqlc              # regenerate query
make migrate-up        # terapkan migrasi
make migrate-status
make seed              # impor konten + akun demo
make import-content    # impor ulang markdown saja
make verify            # sqlc + vet + test + build + fmt
```

`make import-content` membaca `../nolsatu-web/content` (atur lewat `CONTENT_DIR`).
Importer memproses `intro.md`, `bab/*.md`, dan `quiz/*.json` (file `_final.json` = ujian akhir).

## Endpoint

Publik:

| Method | Path |
|---|---|
| `GET` | `/healthz` |
| `POST` | `/api/v1/auth/register` |
| `POST` | `/api/v1/auth/login` |
| `POST` | `/api/v1/auth/refresh` |
| `POST` | `/api/v1/auth/logout` |
| `POST` | `/api/v1/feedback` (token opsional) |

Learner (Bearer JWT):

| Method | Path |
|---|---|
| `GET` `PATCH` | `/api/v1/me` |
| `GET` | `/api/v1/tracks` |
| `GET` | `/api/v1/tracks/{slug}` |
| `GET` | `/api/v1/tracks/{slug}/chapters/{chapterSlug}` |
| `GET` | `/api/v1/tracks/{slug}/chapters/{chapterSlug}/quiz` |
| `GET` | `/api/v1/tracks/{slug}/exam` |
| `POST` | `/api/v1/quizzes/{quizId}/attempts` |
| `POST` | `/api/v1/submissions` (multipart) |
| `GET` | `/api/v1/submissions` |
| `GET` | `/api/v1/submissions/{id}` |
| `GET` | `/api/v1/submissions/{id}/files/{fileId}` |

Admin:

| Method | Path |
|---|---|
| `GET` | `/api/v1/admin/submissions?status=pending` |
| `POST` | `/api/v1/admin/submissions/{id}/review` |
| `GET` | `/api/v1/admin/users` |
| `PATCH` | `/api/v1/admin/users/{id}` |
| `GET` | `/api/v1/admin/feedback?status=all` |
| `PATCH` | `/api/v1/admin/feedback/{id}` |
| `DELETE` | `/api/v1/admin/feedback/{id}` |

Contoh submit kuis:

```bash
curl -X POST http://localhost:3170/api/v1/quizzes/$QUIZ_ID/attempts \
  -H "Authorization: Bearer $TOKEN" -H 'Content-Type: application/json' \
  -d '{"answers":[{"item_id":"...","answer":{"option_id":"b"}}]}'
```

Contoh upload tugas kode:

```bash
curl -X POST http://localhost:3170/api/v1/submissions \
  -H "Authorization: Bearer $TOKEN" \
  -F track_slug=java \
  -F chapter_slug=pengenalan-java \
  -F output_text="Hello World" \
  -F files=@Main.java
```

## Konfigurasi

| Variabel | Default | Wajib | Keterangan |
|---|---|:--:|---|
| `APP_ENV` | `development` | — | `development` / `production` |
| `APP_PORT` | `3170` | — | Port HTTP |
| `DATABASE_URL` | — | ✅ | `postgres://user:pass@host:5432/nolsatu?sslmode=disable` |
| `JWT_SECRET` | — | ✅ | Kunci tanda tangan JWT |
| `JWT_EXPIRES_IN` | `24h` | — | Umur access token |
| `JWT_REFRESH_EXPIRES_IN` | `720h` | — | Umur refresh token |
| `CRABVAULT_URL` | kosong | — | Gateway storage; kosong = upload nonaktif (503) |
| `CRABVAULT_KEY` | kosong | — | API key gateway |
| `CRABVAULT_BUCKET` | `nolsatu` | — | Bucket berkas submission |
| `CONTENT_DIR` | `../nolsatu-web/content` | — | Sumber markdown importer |
| `MAX_FILE_BYTES` | `5242880` | — | 5 MB per berkas |
| `MAX_FILES_PER_SUBMIT` | `5` | — | Berkas per submission |
| `MAX_OUTPUT_CHARS` | `20000` | — | Batas output |
| `MAX_SUBMISSIONS_PER_DAY` | `10` | — | Kuota 24 jam |
| `MAX_PENDING_PER_USER` | `5` | — | Pending bersamaan |
| `CORS_ALLOWED_ORIGINS` | `http://localhost:3171` | — | Origin web |
| `FEEDBACK_COOLDOWN` | `30s` | — | Jeda antar kiriman feedback per IP |
| `FEEDBACK_MAX_PER_DAY` | `20` | — | Batas kiriman feedback per IP/24 jam |

## Struktur

```
nolsatu-api/
├── cmd/api/                 # entrypoint
├── cmd/contentseed/         # importer markdown + akun demo
├── internal/modules/        # auth, content, submission, useradmin
├── internal/platform/       # config, db, dbconv, httpserver, auth, storage, validate, logger
├── internal/server/         # app.go (wire-up) + router.go
├── db/{migrations,queries}/
├── prd/                     # spec per modul
└── docs/module/             # doc teknis per modul
```

Pola modul: `model → view → repo → service → handler → routes → module` → wire `server/app.go`.

## Database

- PostgreSQL native; database `nolsatu`.
- Migrasi goose: `db/migrations/0001_init.sql`.
- Query sqlc: `db/queries/*.sql` → `internal/platform/db`.
- Semua tabel punya `id uuid`, `created_at`, `updated_at`, `deleted_at`.

## Gate

```bash
make verify
```

## Deploy

- Image `ghcr.io/chairilrafi11/nolsatu-api:latest`, distroless/static (nonroot).
- Publish hanya `127.0.0.1:3170` (homelab), Watchtower label `homelab-apps`.
- CI: sqlc up-to-date → vet → test → build → gofmt.
