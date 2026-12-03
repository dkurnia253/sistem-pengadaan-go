# Ringkasan Sesi: Sales Return, RN Retur, dan Credit Note

Dokumen ini merangkum konteks untuk sesi berikutnya. Baca `/home/dankurn/projects/sistem-pengadaan-go/AGENTS.md` dan `/home/dankurn/projects/sistem-pengadaan-go/PRD.md` sebelum melanjutkan pekerjaan.

## Konteks proyek

- Repo `sistem-pengadaan-go`: Go + PostgreSQL/Supabase schema `cdt`.
- Backend: Go stdlib HTTP dengan layering config/db/domain/repository/service/handler/middleware.
- UI: `html/template` + Tailwind + Vanilla JS. Dilarang menambah Node.js/npm/package.json/bundler.
- SQL harus parameterized dan menarget schema `cdt`.
- Mutasi stok dan penomoran dokumen harus dalam transaksi; stok dikunci per produk dengan urutan konsisten.
- Tanggal bisnis memakai `Asia/Jakarta`.
- Jangan edit migrasi lama; perubahan skema hanya lewat migrasi baru.
- Untuk pekerjaan arsitektur/skema/modul besar: ajukan rencana dan tunggu persetujuan.
- Gunakan skill relevan, termasuk `ponytail` dan `ponytail-audit` untuk perubahan/audit kode.

## Masalah asal

Pengguna mereproduksi pesan saat membuat Sales Return (SR) beserta Credit Note (CN):

```text
Gagal membuat Sales Return: nilai Credit Note (1080000.00) melebihi sisa tagihan invoice (1063783.78)
```

Implementasi yang ditelusuri:

- Nilai retur/CN dihitung dari `qty retur × unit_price` item Sales Order.
- Nilai itu dibandingkan dengan `sales_invoices.net_amount − CN Posted sebelumnya`.
- Selisih pada contoh adalah Rp16.216,22.
- Potensi masalah: nilai barang retur dibandingkan dengan net invoice yang mengandung perlakuan pajak, sehingga basis dapat berbeda.

## Temuan struktur invoice

- `migrations/0001_init_schema.sql` membuat `cdt.sales_invoices` sebagai header agregat: SO, jenis pajak, gross, DPP, PPN, PPh 22, net, dan status pembayaran.
- Tidak ditemukan tabel `sales_invoice_items` atau `invoice_items` pada migrasi/alur yang ditelusuri.
- Pembuatan invoice menghitung pajak per item SO, tetapi hanya menyimpan jumlah agregat pada header invoice.
- Kesimpulan: snapshot harga/pajak per item invoice belum tersimpan. Rincian historis CN tidak dapat dihitung aman dari header saja.
- `CalculateInvoiceTax` membulatkan per item dua desimal. Perilaku kode saat ini: WAPU `net = DPP − PPh22`, Non-WAPU `net = DPP + PPN − PPh22`. Ini fakta implementasi, bukan konfirmasi bahwa perlakuan pajak tersebut tepat untuk semua transaksi.

## Alur baru yang disepakati secara prinsip

```text
Customer mengembalikan barang
  → Gudang membuat RN Retur dan memeriksa kondisi/kuantitas
  → RN Retur Posted menambah stok
  → SR dibuat berdasarkan RN Retur
  → CN dihitung berdasarkan invoice dan aturan pajak yang disetujui
```

Keputusan pengguna:

1. RN Retur adalah jenis transaksi khusus di modul Receive Note, dibedakan dari RN pembelian.
2. Satu RN Retur hanya dapat menjadi dasar satu SR.
3. Satu RN Retur hanya boleh berisi barang yang berasal dari satu SO; RN Retur tidak boleh mencampur beberapa SO.
4. Kondisi baik/rusak ditentukan Gudang. Barang rusak tetap memiliki nilai retur yang sama menurut invoice dan perlakuan pajak.
5. Stok bertambah saat RN Retur diposting. SR tidak memutasi stok.
6. Setelah SR disetujui, RN Retur tidak dapat diedit atau dibatalkan.
7. ACL modular mengatur hak akses; role dapat dibuat dan dikonfigurasi.
8. Dokumen sumber tidak dapat dibatalkan selama dokumen turunan Posted masih aktif; pembatalan dilakukan berurutan dan diaudit.
9. SR lama tetap historis tanpa RN Retur sintetis yang menambah stok lagi; rekonsiliasi harus mencegah stok ganda.
10. SR dan CN dipisah menjadi dokumen/modul dan lifecycle tersendiri; CN opsional dibuat setelah SR disetujui.
11. Retur tetap dapat dicatat tanpa invoice/faktur melalui RN Retur dan SR; CN ditunda sampai invoice/faktur tersedia.
12. CN menyimpan komponen gross, DPP, PPN, dan PPh 22 terpisah untuk rekonsiliasi.
13. CN setelah invoice lunas/lebih besar dari outstanding menjadi saldo kredit customer; status invoice tidak berubah dan outstanding tidak negatif.
14. Tahap awal menggunakan formula invoice existing sebagai baseline teknis, bukan formula pajak final yang telah disetujui.
15. Referensi/status/bukti Coretax dicatat manual pada tahap awal; CN tidak menunggu validasi Coretax.
16. Reissue tagihan WAPU/B2G direncanakan sebagai tahap lanjutan opsional.

### Konsekuensi model SR

SR saat ini mengacu ke satu SO dan tetap menggunakan model tersebut. Setiap RN Retur hanya boleh merujuk satu SO, sehingga SR yang dibuat dari RN Retur juga hanya menangani item dari SO tersebut. RN Retur tidak boleh mencampur item dari beberapa SO; perluasan SR untuk multi-SO tidak diperlukan.

### Hal yang masih menunggu keputusan

### CN pada invoice yang sudah lunas — diputuskan

Keputusan pengguna: CN boleh diterbitkan dan dicatat sebagai **saldo kredit customer**. Invoice tetap `Cair Lunas`; outstanding tidak boleh negatif. Pemakaian saldo kredit/refund otomatis belum masuk tahap awal.

### Formula pajak CN — baseline awal diputuskan; validasi pajak terbuka

Baseline dan ketentuan yang diputuskan:

- Kuantitas berdasarkan barang diterima RN Retur dan disahkan SR; kondisi baik/rusak tidak mengubah nilai retur sesuai keputusan pengguna.
- Gunakan harga dan snapshot pajak invoice asal, bukan Master Harga terkini.
- Koreksi DPP/PPN secara proporsional dengan half-up dua desimal per baris mengikuti KT-2.
- Perlakuan PPh 22 WAPU perlu keputusan Finance/pajak terpisah; jangan otomatis menyamakannya dengan PPN.
- Simpan komponen CN gross, DPP, PPN, dan PPh 22 terpisah agar dapat direkonsiliasi.

Belum ada formula final atau persetujuan Finance/pajak. Penelusuran web sebelumnya tidak berhasil mengakses sumber resmi BPK/DJP/JDIH secara memadai; jangan mengklaim proposal sebagai nasihat pajak. Verifikasi aturan Indonesia dan dokumen operasional sebelum coding.

### Snapshot item invoice

- Proposal desain: simpan snapshot item ketika invoice dibuat, minimal referensi SO item/produk, qty, harga satuan, subtotal, DPP, tarif/nilai PPN, tarif/nilai PPh 22, dan net per item. Header invoice harus sama dengan jumlah baris menurut aturan pembulatan.

Untuk invoice historis tanpa rincian item, jangan merekonstruksi diam-diam dari harga saat ini; tetapkan proses manual/rekonsiliasi yang disetujui.

## File desain yang diperbarui

`docs/design-sales-return.md` berisi keputusan pengguna dan proposal §15:

- §15.1–15.4: konteks, alur RN Retur → SR → CN, invarian stok, dan dasar CN.
- §15.5: keputusan disetujui dan topik menunggu konfirmasi.
- §15.6: keputusan saldo kredit untuk CN invoice lunas.
- §15.7: formula existing sebagai baseline awal, komponen CN terpisah, serta validasi pajak yang masih terbuka.
- §15.8–15.9: temuan tidak adanya rincian item invoice dan proposal snapshot.
- §15.10: catatan riset dan sumber yang masih harus diverifikasi.
- §15.11: rencana tahap lanjutan.

§15 memuat keputusan pengguna dan proposal yang belum disetujui; perhatikan status tiap butir sebelum implementasi.

## Worktree saat sesi ini

Status Git sudah menunjukkan banyak file lain yang dimodifikasi atau belum terlacak, termasuk `AGENTS.md`, `cmd/server/main.go`, repository/service/domain Sales Return, `migrations/0012_sales_return.sql`, templates, `fase 24a.md`, dan `.mwgrc`. Jangan menghapus, me-reset, atau menganggap file tersebut dibuat sesi rangkuman ini tanpa pemeriksaan.

Pemeriksaan global `git diff --check` sebelumnya menemukan trailing whitespace/CRLF pada `AGENTS.md`; file itu tidak diubah oleh pekerjaan desain.

## Langkah berikutnya

1. CN setelah invoice lunas sudah diputuskan: saldo kredit customer, tanpa outstanding negatif.
2. Minta Finance/pajak menetapkan formula DPP/PPN/PPh 22 final untuk WAPU dan Non-WAPU sebelum go-live; formula existing hanya baseline awal.
3. Batas satu RN Retur untuk satu SO telah diputuskan; SR tetap mengacu ke satu SO dan tidak memerlukan dukungan multi-SO.
4. Tahap awal: finalisasi dan implementasikan RN Retur → SR → CN opsional sebagai dokumen terpisah; komponen CN gross/DPP/PPN/PPh 22 disimpan terpisah; formula existing hanya baseline.
5. Reissue tagihan WAPU/B2G, alokasi/refund saldo kredit, konfigurasi formula pajak bertipe di Master Pajak, dan otomasi Coretax/SLA berada di tahap lanjutan.
6. Sebelum implementasi, selaraskan PRD yang saat ini menggambarkan CN tertanam di alur SR, lalu buat rencana desain/skema dan inventarisasi data lama.
7. Formula pajak masih menunggu validasi Finance/pajak; pencatatan referensi Coretax tahap awal manual.
8. Saat implementasi diizinkan, buat migrasi baru, gunakan SQL parameterized, transaksi/lock konsisten, dan test untuk setiap perubahan perilaku.
9. Definition of Done proyek: `go vet ./...`, `go test -race ./...`, dan `go build ./...`.

Belum ada kode atau migrasi yang diubah dalam pekerjaan rangkuman ini.