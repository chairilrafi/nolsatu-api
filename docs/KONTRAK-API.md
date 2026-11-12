# Kontrak API — NolSatu (v2, dengan kuis)

> Status: **implemented** di `nolsatu-api`. Menunggu review owner sebelum web disambung.
> Envelope: `{ success, code, message?, data, meta? }`.

## 1. Model belajar (mengikuti Wanderer)

```
Course → Intro course → Bab 1..N → Ujian akhir
                          ├── materi (markdown)
                          ├── kuis bab  → menentukan bab selesai (≥80, otomatis)
                          └── tugas kode → upload + output, review manual, OPSIONAL
```

Dua jalur progres yang **tidak saling menghalangi**:

| Jalur | Sumber | Menahan bab berikutnya? |
|---|---|---|
| Materi/kuis | `quiz_attempt.passed` | Ya (menentukan `completed`) |
| Tugas kode | submission terbaru (`pending/approved/rejected`) | **Tidak** |

Ujian akhir: terkunci sampai semua chapter quiz lulus (`403 EXAM_LOCKED`, pesan berisi `x/y`).

## 2. Tipe & pemetaan web

| Tipe web (`src/lib/api/types.ts`) | API | Catatan |
|---|---|---|
| `User` | `UserView` | `id, email, display_name, role, is_active, created_at` |
| `Track` | `Track` | + `intro_md` |
| `TrackProgress` | `Track` + `completed_count, task_done_count, total_count, exam_available, exam_unlocked, exam_passed, exam_score` | |
| `Chapter` | `Chapter` | `content_md` |
| `ChapterStatuses` | `statuses` | `quiz_*` dan `task_*` terpisah |
| `ChapterProgress` | `Chapter` + `statuses, completed, has_quiz, has_code_task` | |
| `Quiz` | `Quiz` | `latest_attempt`, `best_attempt`; tanpa kunci jawaban |
| `QuizItem` | `QuizItem` | `kind, position, points, prompt` |
| `QuizResult` | `QuizResult` | `score, passed, answers[]` (+ pembahasan setelah submit) |
| `Submission` | `Submission` | tugas kode; `files[]` tanpa isi berkas |
| `SubmissionFile` | `FileView` | isi diambil via endpoint unduh ber-JWT |

Web mock dan API sekarang sama-sama **snake_case**, jadi pindah sumber data tidak mengubah tipe.

## 3. Endpoint

Publik: `POST /auth/register|login|refresh|logout`, `GET /healthz`,
`POST /api/v1/feedback` (token opsional: bila dikirim, catatan ditautkan ke akun).

Learner (Bearer JWT):

| Method | Path | Keterangan |
|---|---|---|
| GET/PATCH | `/api/v1/me` | Profil |
| GET | `/api/v1/tracks` | Daftar course + progres |
| GET | `/api/v1/tracks/{slug}` | Course + intro + semua bab + status + info ujian |
| GET | `/api/v1/tracks/{slug}/chapters/{chapterSlug}` | Bab + statuses |
| GET | `/api/v1/tracks/{slug}/chapters/{chapterSlug}/quiz` | Kuis bab (items tanpa kunci) |
| GET | `/api/v1/tracks/{slug}/exam` | Ujian akhir; `403` bila terkunci |
| POST | `/api/v1/quizzes/{quizId}/attempts` | Kirim jawaban → skor + pembahasan |
| POST | `/api/v1/submissions` | Tugas kode (multipart) |
| GET | `/api/v1/submissions` | Riwayat tugas |
| GET | `/api/v1/submissions/{id}` | Detail tugas |
| GET | `/api/v1/submissions/{id}/files/{fileId}` | Unduh berkas (raw) |

Admin:

| Method | Path |
|---|---|
| GET | `/api/v1/admin/submissions?status=pending\|approved\|rejected\|all` |
| POST | `/api/v1/admin/submissions/{id}/review` |
| GET | `/api/v1/admin/users` |
| PATCH | `/api/v1/admin/users/{id}` |
| GET | `/api/v1/admin/feedback?status=new\|read\|archived\|all&kind=...` |
| PATCH | `/api/v1/admin/feedback/{id}` |
| DELETE | `/api/v1/admin/feedback/{id}` (soft delete) |

## 4. Feedback publik

| Method | Path | Auth | Keterangan |
|---|---|---|---|
| `POST` | `/api/v1/feedback` | opsional | Kirim masukan dari halaman `/contact` |

Request:

```json
{
  "kind": "masukan",
  "name": "Kiki",
  "email": "kiki@contoh.id",
  "message": "Bab 3 bagian instalasi JDK bisa ditambah contoh output.",
  "website": ""
}
```

`kind`: `masukan | bug | materi | lainnya`. `website` adalah honeypot: bila
terisi, server membalas `201` tanpa menyimpan.

Aturan server:

- Nama 2-60 huruf, email maks 120 + harus berbentuk `x@y.z`, pesan 20-2000 huruf
  (dihitung per karakter, bukan byte).
- Jeda 30 detik per IP (`429`) dan maksimal 20 kiriman per 24 jam per IP.
  IP di-hash SHA-256 sebelum disimpan; alamat asli tidak pernah masuk database.
- Respons `201`: `{ id, kind, email, created_at }`. Body pesan tidak dikembalikan.
- Admin: `status` = `new | read | archived`; `DELETE` hanya soft delete.
  `GET` menyertakan `meta.counters` = `{ new, read, total }`.

## 5. Bentuk soal & jawaban

### Prompt (dikirim ke learner)

```json
// mcq
{"question":"...","options":[{"id":"a","text":"..."}]}
// true_false
{"statement":"..."}
// fill
{"segments":[{"type":"text","value":"HP: "},{"type":"blank","id":"b1","hint":"angka"}]}
// short_answer
{"question":"..."}
```

### Jawaban (dikirim learner)

```json
{"option_id":"a"}      // mcq
{"value":true}         // true_false (boolean)
{"blanks":{"b1":"2600"}}  // fill
{"value":"int dan double"} // short_answer (teks)
```

Submit:

```json
{ "answers": [ { "item_id": "uuid", "answer": { ... } } ] }
```

### Hasil

```json
{
  "score": 100, "passed": true, "pass_threshold": 80,
  "earned_points": 5, "total_points": 5,
  "correct": 5, "item_count": 5,
  "answers": [{
    "item_id": "uuid", "correct": true, "points_awarded": 1, "max_points": 1,
    "correct_answer": {"option_id":"a"}, "explanation": "..."
  }]
}
```

Aturan penilaian: MCQ/true_false all-or-nothing · fill partial per blank · short_answer cocok penuh
setelah normalisasi atau semua `keywords` muncul sebagai kata utuh · skor memakai penyebut **seluruh
kuis** (soal dilewati tidak menaikkan skor).

## 6. Kode error

| Kode | Status | Kapan |
|---|---|---|
| `BAD_REQUEST` | 400 | validasi, ekstensi/ukuran salah, reject tanpa catatan, jawaban untuk soal lain |
| `UNAUTHORIZED` | 401 | token invalid/kedaluwarsa, akun nonaktif |
| `FORBIDDEN` | 403 | bukan admin |
| `EXAM_LOCKED` | 403 | ujian belum terbuka (belum semua kuis lulus) |
| `NOT_FOUND` | 404 | course/bab/kuis/tugas/berkas tidak ada atau bukan milik user |
| `CONFLICT` | 409 | email duplikat, tugas sudah direview, pending terlalu banyak |
| `TOO_MANY_REQUESTS` | 429 | kuota tugas harian habis |
| `STORAGE_UNAVAILABLE` | 503 | Crabvault belum dikonfigurasi |

## 7. Batas

Kuis: 3–5 soal/bab (46 soal Java, 21 soal C saat ini). Ujian Java: 10 soal, ambang 70.
Tugas kode: `MAX_FILES_PER_SUBMIT=5`, `MAX_FILE_BYTES=5242880`, `MAX_OUTPUT_CHARS=20000`,
`MAX_SUBMISSIONS_PER_DAY=10`, `MAX_PENDING_PER_USER=5`, ekstensi `.java .c .h .txt .md`.

## 8. Catatan implementasi

- `ChapterResults`/`FinalExamResults` menyuntikkan status kuis ke content; submission menyuntikkan
  `task_status`. Content tidak menyimpan progres.
- Perubahan role/aktif mencabut refresh token; middleware memeriksa `is_active` tiap request.
- `latest_attempt` = percobaan terbaru; `best_attempt` = skor tertinggi. Gating memakai **lulus**
  (bukan skor tertinggi), jadi percobaan ulang tidak pernah menurunkan status.
