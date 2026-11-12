# PRD: 005-quiz

> Group: Belajar · Status: implemented

## Ringkasan
Kuis per bab dan ujian akhir course. Progres bab berasal dari kuis, bukan submission.

## Struktur
`Course → Intro → Bab (materi + kuis + tugas kode) → Ujian akhir`.

| Objek | Kunci | Ambang |
|---|---|---|
| `chapter_quiz` | satu per bab | 80 |
| `final_exam` | satu per course | 70 |

## Tipe soal
- `mcq` — all-or-nothing berdasarkan `option_id`
- `true_false` — all-or-nothing
- `fill` — partial credit per blank
- `short_answer` — `accepted` (cocok penuh setelah normalisasi) atau `keywords` (semua harus muncul)

## Aturan
- Kunci jawaban & penjelasan **tidak** dikirim sebelum submit (`answer_json` tidak ada di response).
- Skor = poin diperoleh / poin seluruh kuis × 100 (soal yang dilewati tidak menaikkan skor).
- Attempt append-only; tidak ada batas percobaan.
- Ujian akhir terkunci sampai semua chapter quiz published lulus → `403 EXAM_LOCKED` + progres `x/y`.
- Jawaban dinilai di server; klien hanya mengirim `item_id` + `answer`.

## Acceptance
- [x] Kuis bab 4 tipe soal; feedback + penjelasan setelah cek.
- [x] Response learner tidak memuat `answer_json`/`explanation`.
- [x] Skor 100 → bab `completed=true`.
- [x] Ujian 403 sebelum semua bab lulus; 201 setelah 10/10.
- [x] Evaluator punya test kasus negatif (`ist`≠`isst`, substring tidak cocok kata utuh).
- [x] Importer konten idempotent untuk `content/<track>/quiz/*.json`.

## Changelog
- 2026-10-22 — dibuat.
