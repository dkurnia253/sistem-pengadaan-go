# Runbook Backup dan Restore

Dokumen ini mencakup backup logis schema `cdt` dan pemulihan uji. Perintah restore di runbook ini **hanya untuk database uji terisolasi**, bukan database produksi.

## Cakupan dan batasan

- `scripts/backup.sh` membuat arsip custom-format PostgreSQL yang hanya berisi schema `cdt`.
- Dump database tidak mencakup objek di Supabase Storage API, konfigurasi proyek Supabase, schema di luar `cdt`, atau berkas logo lokal di `uploads/company/`. Cadangkan direktori logo secara terpisah ke storage terenkripsi yang sama-sama terpisah.
- Dump ini juga tidak menyimpan role PostgreSQL, password role, owner, atau grants; siapkan role dan hak akses lingkungan uji secara terpisah.
- Backup Supabase harian/PITR adalah pemulihan tingkat proyek/database, sedangkan dump ini adalah backup logis khusus aplikasi. Keduanya saling melengkapi, bukan pengganti satu sama lain.
- Backup harian Supabase tersedia otomatis pada plan Pro, Team, dan Enterprise; retensi yang ditampilkan dokumentasi saat runbook ini disusun adalah 7, 14, dan hingga 30 hari. Free plan perlu mengekspor dan menyimpan backup sendiri.

## Kebijakan dan jadwal

1. Aktifkan backup terkelola Supabase dan tetapkan pemilik yang memeriksa keberhasilan serta retensinya di Dashboard **Database → Backups**.
2. Jika kebutuhan RPO lebih kecil daripada backup harian, aktifkan add-on **Point-in-Time Recovery (PITR)** melalui pengaturan backup Supabase. Pilih retensi sesuai kebutuhan dan biaya. Dokumentasi Supabase menyebut WAL diarsipkan dengan interval bawaan dua menit; PITR menggantikan backup harian saat aktif.
3. Jadwalkan `scripts/backup.sh` setiap hari pukul **02.00 WIB** dari host operasional atau job terkelola. Jadwal harus menginjeksi variabel env yang tercantum di bawah melalui secret manager atau konfigurasi layanan yang aksesnya dibatasi; jangan menaruh password di crontab atau argumen perintah.
4. Arahkan `BACKUP_DIR` ke volume terenkripsi yang terpisah dari host/repository aplikasi, idealnya disalin ke lokasi off-site atau object storage dengan lifecycle policy. Skrip menolak direktori di dalam repository.
5. Pertahankan dump harian selama **30 hari** (`BACKUP_RETENTION_DAYS=30`). Skrip menghapus hanya file `cdt-*.dump` yang lebih tua dari retensi, satu tingkat di dalam `BACKUP_DIR`. Terapkan retensi setara pada storage eksternal dan monitor ruang kosong.
6. Untuk penggunaan Supabase, pilih endpoint database langsung atau session pooler yang sesuai untuk `pg_dump`; gunakan koneksi SSL. Pastikan versi `pg_dump` kompatibel dengan versi PostgreSQL server.

Contoh entri cron (gunakan dukungan `CRON_TZ` pada cron host; jika tidak tersedia, set timezone scheduler ke `Asia/Jakarta`):

```cron
CRON_TZ=Asia/Jakarta
0 2 * * * /srv/sistem-pengadaan-go/scripts/backup.sh
```

Jangan menyimpan nilai secret pada crontab atau log. Gunakan `PGPASSFILE` yang hanya dapat dibaca akun job (mode `0600`) dan batasi akses ke file env scheduler.

## Konfigurasi skrip

Skrip tidak membaca `.env` dan tidak memiliki nilai koneksi bawaan. Berikan variabel berikut dari environment job:

| Variabel | Kegunaan |
|---|---|
| `BACKUP_PGHOST`, `BACKUP_PGDATABASE`, `BACKUP_PGUSER` | Koneksi sumber backup |
| `BACKUP_PGPORT` | Port sumber; default `5432` |
| `BACKUP_PGPASSFILE` | Path file password libpq; tidak berisi password di repository |
| `BACKUP_PGSSLMODE` | Mode SSL; default `require` |
| `BACKUP_DIR` | Wajib: direktori pada storage backup eksternal |
| `BACKUP_RETENTION_DAYS` | Retensi file dump; default `30` |

`pg_dump` hanya membaca `cdt`. Akun sumber perlu hak baca atas objek dalam schema tersebut. Simpan file password dan kredensial job di secret manager atau file konfigurasi berizin ketat; jangan mencetak environment ke log.

Untuk restore, gunakan variabel terpisah: `RESTORE_PGHOST`, `RESTORE_PGDATABASE`, `RESTORE_PGUSER`, `RESTORE_PGPASSFILE`, opsional `RESTORE_PGPORT`/`RESTORE_PGSSLMODE`, serta `RESTORE_TARGET_ENV=test` dan `RESTORE_TARGET_CONFIRM="RESTORE <nama-database-uji> AT <host-uji>"`.

## Restore ke database uji

Restore menghapus lalu membuat ulang objek yang dipilih dalam schema `cdt` pada database target. Gunakan proyek Supabase uji atau database lokal yang terisolasi, dan pastikan tidak ada aplikasi lain yang memakai schema target. Jangan arahkan variabel `RESTORE_*` ke produksi.

1. Buat database/proyek uji terpisah. Siapkan role restore yang dapat membuat dan mengganti objek schema `cdt`, serta file password mode `0600`.
2. Salin satu arsip dump yang sudah selesai ke host uji. Verifikasi pemilik file dan izin baca.
3. Injeksi `RESTORE_PGHOST`, `RESTORE_PGDATABASE`, `RESTORE_PGUSER`, `RESTORE_PGPASSFILE`; port dan SSL mode opsional mengikuti pola `BACKUP_*`.
4. Set `RESTORE_TARGET_ENV=test`.
5. Isi konfirmasi secara eksplisit dengan format `RESTORE <nama-database-uji> AT <host-uji>` pada `RESTORE_TARGET_CONFIRM`.
6. Jalankan skrip pada host uji:

```sh
scripts/restore.sh /path/ke/cdt-YYYYMMDDTHHMMSSZ.dump
```

Skrip memeriksa arsip, lalu memakai `pg_restore --single-transaction --clean --if-exists --schema=cdt`. Kegagalan restore akan membatalkan transaksi. Jangan menghapus konfirmasi atau mengganti target menjadi produksi.

## Checklist setelah restore

`restore.sh` mencetak jumlah baris tabel utama, nomor dokumen/master terakhir, serta isi `cdt.doc_counter`. Tinjau hasilnya dan bandingkan dengan backup yang dipilih atau data uji yang diketahui:

- [ ] Restore selesai tanpa error dan schema `cdt` dapat diakses.
- [ ] Jumlah baris `companies`, `roles`, `users`, `vendors`, `customers`, `products`, `product_prices`, `warehouse_stocks`, dan `stock_movements` masuk akal.
- [ ] Jumlah baris `sales_orders`/items, `purchase_orders`/items, `receive_notes`/items, `delivery_notes`/items, dan `sales_invoices` cocok dengan sumber.
- [ ] `SO`, `INV`, `PO`, `RN`, `DN`, `PRD`, `CUS`, dan `VND` terakhir sesuai dengan snapshot; periode dan nilai `doc_counter` tersedia.
- [ ] Login pada aplikasi uji berhasil dan halaman utama dapat dibuka.
- [ ] Periksa sampel transaksi dan relasi stok tanpa mengubah data produksi.
- [ ] Pulihkan berkas `uploads/company/` secara terpisah bila logo dibutuhkan pada lingkungan uji.
- [ ] Siapkan role PostgreSQL dan grants untuk aplikasi uji; jangan menyalin password ke log atau repository.
- [ ] Catat waktu restore, nama arsip, target uji, hasil pemeriksaan, dan durasi. Jangan mencatat password atau connection string.

`SR` dan `PR` belum memiliki tabel dokumen karena modul tersebut masih placeholder; keduanya belum muncul di checklist nomor.

Lakukan latihan restore berkala (misalnya per kuartal) ke target uji kosong. Backup yang belum pernah dipulihkan belum membuktikan prosedur pemulihan berhasil.

## PITR atau restore backup Supabase

Untuk pemulihan proyek penuh, gunakan Dashboard Supabase **Database → Backups → Point in Time** untuk memilih waktu pemulihan. Tinjau titik pemulihan paling awal/akhir yang tersedia. Restore ke titik waktu lama mengganti keadaan database saat ini dan membuat proyek tidak dapat diakses selama proses; untuk mempertahankan keadaan sekarang, pulihkan ke proyek baru terlebih dahulu. PITR juga tidak memulihkan berkas Storage API atau logo lokal yang tidak berada di database.

Rujukan resmi (diperiksa 2 Desember 2026):

- [Supabase Database Backups dan PITR](https://supabase.com/docs/guides/platform/backups)
- [Supabase CLI `db dump`](https://supabase.com/docs/reference/cli/supabase-db-dump)
