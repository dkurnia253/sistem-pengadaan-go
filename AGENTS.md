# AGENTS.md: Aturan Kerja Agent (`sistem-pengadaan-go`)

> Kebutuhan produk, aturan bisnis, dan status modul ada di **`PRD.md`**. Baca keduanya sebelum bekerja.
> Bila dokumen berbeda dari perilaku kode, kode adalah acuan; laporkan selisihnya, jangan menebak.
> Tanda `TODO: konfirmasi` = belum diverifikasi.

## 1. Komunikasi
- Jawab dalam bahasa Indonesia yang jelas, kecuali diminta lain.
- Kode, identifier, komentar, dan log ditulis konsisten dan jelas.
- Untuk pekerjaan besar (arsitektur, skema, migrasi, modul baru): **ajukan rencana dulu dan tunggu persetujuan** sebelum menulis kode.
- Jika aturan bisnis ambigu, **tanyakan**, jangan berasumsi.
- Jangan mengklaim sesuatu sudah diuji/diperiksa bila tidak benar-benar dijalankan. Sebutkan bukti (output perintah).

## 2. Sebelum Mengedit
1. Baca `go.mod`, `.env.example`, struktur direktori, dan file yang terkait.
2. Tulis rencana singkat: file yang diubah, migrasi baru, risiko.
3. Kerjakan langkah kecil dan incremental. Jangan merusak atau meregresi fitur yang ada.
4. Satu perubahan fokus per commit; pesan commit memuat ID roadmap/temuan (mis. `1.1`, `T2-004`).

## 3. Larangan Mutlak
- **Dilarang** menambah Node.js, npm, `package.json`, `node_modules`, atau bundler/build tool JS apa pun.
- **Dilarang** mengekspos secret, password, connection string, token, atau isi `.env` di log, respons error, kode, atau chat. Gunakan `.env.example` tanpa nilai asli.
- **Dilarang** menjalankan perintah terhadap database produksi/Supabase tanpa persetujuan eksplisit. Hasilkan skrip dan instruksi saja.
- **Dilarang** menggabungkan input pengguna ke string SQL.
- **Dilarang** mengedit file migrasi lama; perubahan skema hanya lewat file migrasi baru.
- **Dilarang** memakai `alert()`, `confirm()`, `prompt()` native di UI.
- **Dilarang** menambah dependency Go baru tanpa bertanya dulu.

## 4. Standar Backend (Go)
- Stdlib HTTP routing/middleware. Layer: `config`, `db`/`migrations`, `domain`/`model`, `repository`, `service`, `handler`/`middleware`.
- Logika bisnis di **service**, bukan di handler. Handler hanya parsing, otorisasi, dan render.
- Propagasi `context.Context` ke semua operasi DB/IO. Error ditangani eksplisit dan dibungkus dengan konteks; jangan dibuang diam-diam.
- Logging terstruktur; jangan log password, token, cookie, atau data sensitif.
- Otorisasi ACL **wajib di server** pada setiap route (termasuk endpoint JSON combobox dan aksi POST). Menyembunyikan tombol di UI tidak cukup.
- Password di-hash dengan `bcrypt`; sesi lewat cookie `HttpOnly` + `SameSite` (target: `Secure`, CSRF token, rate limit login; lihat PRD NFR-S1..S3).

## 5. Standar Database (PostgreSQL / Supabase, schema `cdt`)
- Semua query menarget schema `cdt` dan memakai placeholder `$1..$n`.
- Penomoran dokumen dan **semua mutasi stok** berjalan di dalam transaksi.
- Mutasi stok: kunci baris stok per produk (`SELECT ... FOR UPDATE`), urutan kunci konsisten (`ORDER BY product_id`) untuk mencegah deadlock.
- Penomoran memakai `cdt.doc_counter` dan `INSERT ... ON CONFLICT ... DO UPDATE ... RETURNING` di dalam transaksi pemanggil. Jangan memakai pola `max + 1`.
- Kolom uang memakai `NUMERIC`; aturan pembulatan mengikuti keputusan KT-2 di PRD. Jangan memakai `float` untuk uang.
- Migrasi: berurutan, aman diulang bila memungkinkan (`IF NOT EXISTS`), cek data existing sebelum menambah constraint, dan laporkan pelanggaran.
- Zona waktu bisnis **`Asia/Jakarta` (WIB)** untuk tanggal bisnis, tanggal minimum, tanggal invoice, dan prefix nomor dokumen.
- Pencarian combobox: minimal 4 karakter; semua daftar memakai pagination server-side.

## 6. Standar Frontend
- Server-rendered `html/template` + Tailwind + Vanilla JS di `web/templates/` dan `web/static/`.
- **TODO: konfirmasi** versi Tailwind (v3 via CDN atau v4) dan library chart. Jangan mengubah cara pemuatan sebelum dikonfirmasi (roadmap 3.1).
- Angka di UI: format Indonesia, titik pemisah ribuan, tanpa desimal (`Rp 1.250.000`).
- Combobox terpadu (satu input pencarian+pilihan), dropdown tidak boleh terpotong `overflow`.
- Validasi **non-destruktif**: pertahankan input dan baris, tandai hanya yang bermasalah.
- Pembatalan/penolakan memakai modal in-app dengan **alasan wajib**.
- Glass/translucent **hanya** untuk overlay (header sticky, dropdown, modal). Tabel, form, dan angka keuangan harus opaque dan high-contrast.
- Responsif di 360px, 768px, 1280px+, tanpa horizontal overflow, target sentuh memadai.
- Aksesibilitas: focus ring, navigasi keyboard, ARIA pada combobox, modal dengan focus trap, status tidak hanya lewat warna.
- Tombol aksi mengikuti permission (`canCreate`, `canRead`, `canUpdate`, `canCancel`, `canDelete`) dan tetap divalidasi di server.
- Jangan tampilkan label teknis internal (mis. "Schema: cdt (WIB)") di UI.

## 7. Skill
Muat `SKILL.md` terkait **hanya** saat tugas cocok, dan sebutkan bagian aturan yang dipakai.
Lokasi: `.agents/skills/<nama>/SKILL.md`

### 7.1 Arsitektur & Kualitas Kode
| Skill | Dipakai untuk |
|---|---|
| `ponytail` | Tulis kode minimal: pakai ulang dependency, fitur bawaan, dan utilitas yang ada sebelum membuat abstraksi/paket baru |
| `ponytail-audit` (`/ponytail-audit`, di folder `ponytail/`) | **Wajib** pada file yang ada atau perubahan yang diusulkan: deteksi kompleksitas berlebih, duplikasi, over-engineering, dan jalur berisiko yang butuh test |
| `clean-code` | Kode terbaca, modular, nama jelas, fungsi satu tanggung jawab, error dapat diprediksi |

### 7.2 Backend & Data
| Skill | Dipakai untuk |
|---|---|
| `backend-go` | Pola Go idiomatik, layout, error wrapping, context, keamanan konkurensi, stdlib-first |
| `database-sql` | Skema, indeks, query parameterized, batas transaksi, migrasi berversi |

### 7.3 UI/UX, Frontend & Desain
| Skill | Dipakai untuk |
|---|---|
| `impeccable` | UI yang kohesif dan disengaja, bukan boilerplate. Membaca `PRODUCT.md` dan `DESIGN.md`; perintah `craft`, `audit`, `polish` |
| `frontend-tailwind` | Styling utility-first, token, skala spacing/warna, komponen reusable |
| `responsive-design` | Layout mobile-first, breakpoint, touch target, tanpa overflow |
| `apple-design-skill` | Prinsip HIG: hierarki, depth, motion, interaksi, bila sesuai produk |
| `web-design-guidelines` | WCAG, HTML semantik, keyboard, kontras, keterbacaan tipografi, web vitals |

### 7.4 Prasyarat & Catatan
- `impeccable` membutuhkan **`PRODUCT.md`** dan **`DESIGN.md`** di root repo. Keduanya harus konsisten dengan `PRD.md` (khususnya §4 Standar UX). Bila belum ada, buat dulu sebelum menjalankan `craft`/`audit`/`polish`.
- `ponytail` jangan dipakai sebagai alasan menghapus kontrol keamanan atau validasi yang diwajibkan PRD (CSRF, ACL server-side, transaksi, audit log).
- `ponytail-audit` mengaudit **kode**, bukan tampilan. Untuk memory leak/listener JS tidak ada skill khusus; gunakan checklist manual (lihat roadmap 4.4).

### 7.5 Urutan Audit FE
`impeccable audit` → `responsive-design` → `web-design-guidelines` → `apple-design-skill` → `ponytail-audit` → perbaikan (`impeccable polish`, `frontend-tailwind`, `clean-code`, `ponytail`) → `impeccable audit` (re-audit).

### 7.6 Prioritas bila panduan skill bertentangan
1. Keterbacaan data keuangan dan aksesibilitas
2. Aturan di `AGENTS.md` dan `PRD.md`
3. Responsivitas
4. Keaslian domain
5. Estetika (depth, motion, glass)

Bila saran skill bertentangan dengan aturan proyek, ikuti aturan proyek dan catat konfliknya di laporan.
Contoh: `apple-design-skill` menyarankan depth/translucency, tetapi tabel, form, dan angka keuangan tetap opaque dan high-contrast.

## 8. Mode Kerja
- **AUDIT:** hanya membaca dan melaporkan; dilarang mengubah kode. Laporan berupa tabel temuan (ID, lokasi, dampak, severity, saran).
- **PERBAIKAN:** ubah seperlunya, satu temuan per commit, jangan menyentuh area lain.
- **DESAIN:** untuk fitur besar (mis. Sales/Purchase Return), hasilkan dokumen desain dan daftar pertanyaan terbuka; **jangan implementasi sebelum disetujui**.
- Bila browser/Playwright tidak tersedia, katakan bahwa audit UI hanya berbasis pembacaan kode.

## 9. Verifikasi (Definition of Done)
Jalankan dan tampilkan hasilnya sebelum menyatakan selesai:

```bash
go vet ./...
go test -race ./...
go build ./...
```

Tambahan:
- Ada test untuk setiap perubahan perilaku (table-driven bila cocok).
- Tidak ada `package.json`/`node_modules`, secret, atau label teknis di kode/UI.
- `PRD.md` diperbarui bila aturan bisnis atau status modul berubah.

## 10. Format Ringkasan Akhir Tugas
Akhiri setiap tugas dengan:
1. File yang berubah dan migrasi baru.
2. Output perintah verifikasi.
3. Cara verifikasi manual (termasuk viewport 360/768/1280 bila menyentuh UI).
4. Hal yang belum selesai, asumsi, dan pertanyaan terbuka.

## 11. Rujukan
- `PRD.md`: produk, aturan bisnis, NFR, keputusan terbuka (KT-1 s/d KT-6).
- Roadmap perbaikan dan audit FE: file Excel terkait (ID 1.1 dst.).
- `GEMINI.md`: bila masih dipakai Gemini CLI, isi cukup satu baris: *"Baca AGENTS.md dan PRD.md."*