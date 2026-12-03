# Desain Aplikasi Web: Modul Sales Return & Credit Note

| | |
|---|---|
| **Versi** | 0.2 (rancangan bertahap, aturan pajak menunggu validasi) |
| **Tanggal** | 4 Desember 2026 |
| **Cakupan** | Tahap awal: retur barang, penerimaan RN Retur, Sales Return, dan penerbitan Credit Note terpisah. Reissue tagihan WAPU/B2G direncanakan sebagai tahap lanjutan. |
| **Status regulasi** | Mengacu PMK 81/2024 (Pasal 286–290), PER-11/PJ/2025 (Pasal 48), PMK 131/2024 (DPP Nilai Lain), PMK 59/PMK.03/2022. **Wajib divalidasi konsultan pajak sebelum go-live.** |

> Item bertanda ⚠️ adalah area yang belum ada kepastian aturan eksplisit atau perlu konfirmasi KPP/konsultan.

---

## 1. Tujuan & Ruang Lingkup

### 1.1 Tujuan
1. Mencatat retur barang dan proses komersialnya secara tertelusur.
2. Menyediakan pencatatan komponen pajak untuk rekonsiliasi, dengan formula awal mengikuti implementasi invoice existing sampai divalidasi Finance/pajak.
3. Mengurangi tagihan/piutang secara akurat, dengan jejak audit lengkap.

### 1.2 Dalam Lingkup Tahap Awal
- Penerimaan barang retur melalui RN Retur yang dibedakan dari RN pembelian.
- Sales Return (SR) sebagai dokumen persetujuan komersial yang merujuk RN Retur; SR dan Credit Note (CN) merupakan dokumen/modul terpisah.
- CN dapat diterbitkan secara opsional melalui modul CN terpisah setelah SR disetujui, tetapi hanya setelah invoice/faktur tersedia. Retur tanpa invoice/faktur tetap dicatat melalui RN Retur dan SR; penerbitan CN menunggu dokumen sumber.
- Pencatatan komponen CN secara terpisah: gross, DPP, PPN, dan PPh 22, untuk rekonsiliasi.
- Pencatatan manual referensi/status nota retur Coretax tanpa integrasi API.
- Saldo kredit customer dicatat terpisah dari outstanding invoice; penggunaan saldo/refund belum dilakukan otomatis.
- Perhitungan awal mengikuti formula invoice existing sebagai baseline teknis dan snapshot nilai pajaknya. Baseline ini belum merupakan validasi kepatuhan pajak.

### 1.3 Tahap Lanjutan / Di Luar Tahap Awal
- Reissue/tagihan bersih untuk WAPU/B2G, sebagai fitur opsional yang hanya dijalankan bila dibutuhkan dan setelah aturan Finance/pajak disetujui.
- Alokasi CN ke invoice/pembayaran, pemakaian saldo kredit dan pemrosesan refund secara otomatis.
- Pembatalan jasa/nota pembatalan dan koreksi harga tanpa retur fisik.
- Otomatisasi approval matrix, SLA/reminder, dashboard kepatuhan dan rekonsiliasi pajak menyeluruh.
- Mesin formula pajak configurable/berversi di Master Pajak; tahap awal tetap menggunakan formula existing.
- Integrasi API langsung ke Coretax.
---

## 2. Pengguna & Peran

| Peran | Tanggung jawab | Hak utama |
|---|---|---|
| **Sales Admin** | Membuat pengajuan retur dari permintaan customer | Create/Edit SR (Draft) |
| **Warehouse / QC** | Konfirmasi fisik barang kembali, kondisi barang | Konfirmasi penerimaan, upload bukti |
| **Tax Officer** | Mencatat referensi/status nota retur bila tersedia | Input/cek manual referensi dan bukti; integrasi/approval Coretax di tahap lanjutan |
| **Finance / AR** | Credit Note dan rekonsiliasi komponen nilai | Terbitkan CN terpisah; alokasi/refund dan reissue tagihan di tahap lanjutan |
| **Approver (Manager/Finance Head)** | Persetujuan sesuai nilai | Approve/Reject |
| **Auditor (read-only)** | Telusur audit | View + export |
| **Admin Sistem** | Master data, aturan, hak akses | Konfigurasi |

---

## 3. Aturan Bisnis & Pajak (ringkasan)

### 3.1 Prinsip Dokumen

| Kejadian | Dokumen pajak | Dokumen komersial |
|---|---|---|
| Faktur pajak belum terbit | Tidak ada | Revisi invoice/BAST |
| Barang dikembalikan | **Nota retur** (dibuat **pembeli** di Coretax, saat barang kembali) | Credit note (merujuk no. nota retur) |
| Barang diganti oleh penjual | Tidak ada nota retur | Catatan penukaran |
| Jasa dibatalkan | **Nota pembatalan** | Credit note |
| Diskon/potongan pasca-faktur tanpa retur fisik ⚠️ | Faktur pajak pengganti (praktik; konfirmasi konsultan) | Credit note |
| Kesalahan data faktur | Faktur pajak pengganti | Revisi invoice |

### 3.2 Aturan Wajib Sistem
- **BR-01 (tahap pajak lanjutan)** Nota retur harus diverifikasi sesuai proses pajak yang berlaku. Pada tahap awal status/referensinya dicatat manual dan CN komersial tidak menunggu verifikasi tersebut; pengakuan pengurang pajak tidak boleh disamakan dengan penerbitan CN.
- **BR-02** Pengurang Pajak Keluaran dicatat pada **masa pajak tanggal retur**, bukan masa faktur asal.
- **BR-03** Retur hanya atas faktur berstatus *credited/uncredited* di Coretax.
- **BR-04** Satu faktur bisa memiliki beberapa nota retur; qty kumulatif retur ≤ qty faktur.
- **BR-05 (keputusan proses komersial)** Setelah SR disetujui, penerbitan CN merupakan pilihan opsional di modul terpisah. CN wajib merujuk invoice/faktur yang tersedia. Jika retur belum memiliki invoice/faktur, SR tetap dapat dicatat tetapi CN ditunda sampai invoice/faktur tersedia.
- **BR-06** Bila faktur diganti setelah nota retur: faktur pengganti harus memperhitungkan retur; bila retur sudah dilaporkan di SPT, tandai **perlu pembetulan SPT Masa PPN**.
- **BR-07** Pembeli non-PKP tetap dapat membuat nota retur (tampilkan di panduan customer).
- **BR-08** Kode faktur asal menentukan jalur: `04` (non-WAPU, DPP nilai lain), `01` (BKP mewah), `02` (instansi pemerintah), `03` (pemungut lainnya, mis. BUMN), `05/07/08` (besaran tertentu/fasilitas) dan prioritasnya mengikuti lampiran PER-11/PJ/2025.
- **BR-09** Retur atas faktur uang muka diizinkan selama belum ada pemeriksaan masa pajak terkait → field flag "dalam pemeriksaan" di master faktur.

### 3.3 Formula Perhitungan

Notasi: `H` = harga jual bersih diskon-faktur; `R` = harga jual barang yang diretur.

**Non-mewah (kode 04/02/03 dengan DPP Nilai Lain):**
```
DPP_faktur  = 11/12 × H
PPN_faktur  = 12% × DPP_faktur  (= 11% × H)

DPP_retur   = 11/12 × R
PPN_retur   = 12% × DPP_retur   (= 11% × R)

Nilai bersih: H' = H − R ;  PPN' = PPN_faktur − PPN_retur
```

**BKP mewah (kode 01):** `DPP = H`, `PPN = 12% × H`, plus PPnBM sesuai tarif (modul mengambil dari master tarif).

**B2B Non-WAPU (proposal pajak; belum disetujui):**
```
Credit Note total = R + PPN_retur
Tagihan bersih    = (H + PPN_faktur) − Credit Note total
```

**B2B WAPU (03) & B2G (02) (proposal pajak; belum disetujui):** PPN disetor pemungut, bukan vendor.
```
PPN dipungut pemungut = 11% × H'
PPh 22 (B2G)          = 1,5% × H'   (rekanan ber-NPWP; non-final) ⚠️ tarif non-NPWP & pengecualian dari master
Kas diterima vendor   = H' − PPh22
```

**Status formula:** angka dan formula pada bagian ini merupakan proposal dokumen, bukan aturan implementasi yang telah disetujui. Untuk tahap awal, gunakan formula invoice existing sebagai baseline dan simpan gross/DPP/PPN/PPh 22 secara terpisah. Perubahan formula dan aturan pembulatan pajak hanya dilakukan setelah validasi Finance/pajak. KT-2 (half-up dua desimal per baris) tetap berlaku untuk perhitungan uang aplikasi kecuali ada keputusan resmi yang mengubahnya.

### 3.3.1 Contoh Uji (acceptance numbers)

Data: `H = 100.000.000`, `R = 10.000.000`

| | Non-WAPU | WAPU / B2G (sebelum bayar) |
|---|---|---|
| DPP faktur | 91.666.667 | 91.666.667 |
| PPN faktur | 11.000.000 | 11.000.000 |
| DPP retur | 9.166.667 | 9.166.667 |
| PPN retur | 1.100.000 | 1.100.000 |
| Credit note | 11.100.000 | — (tagihan diterbitkan ulang) |
| Tagihan bersih | 99.900.000 | H' = 90.000.000; PPN dipungut 9.900.000 |
| PPh 22 | — | 1.350.000 (awal: 1.500.000) |
| Kas diterima vendor | 99.900.000 | 88.650.000 (awal: 98.500.000) |

---

## 4. Alur Proses

### 4.1 Alur Utama (end-to-end)

```
[Customer mengembalikan barang]
        │
        ▼
1. Warehouse/QC membuat dan memverifikasi RN Retur untuk satu SO
        ▼
2. RN Retur diposting → stok bertambah; RN Retur hanya boleh menjadi dasar satu SR
        ▼
3. Sales membuat SR terpisah berdasarkan RN Retur → pengajuan/persetujuan komersial
        ▼
4. Bila SR disetujui dan invoice/faktur tersedia, pengguna dapat memilih menerbitkan CN melalui modul CN terpisah
   └─ CN hanya dapat diterbitkan jika invoice/faktur tersedia; simpan gross, DPP, PPN,
      dan PPh 22 sebagai komponen terpisah menggunakan formula invoice existing
      sebagai baseline yang belum tervalidasi pajak
   (Jika invoice/faktur belum ada, SR tetap tercatat dan CN menunggu dokumen sumber)
        ▼
5. Tax Officer dapat mencatat referensi/status/bukti nota retur Coretax secara manual
   (tidak memblokir penerbitan CN pada tahap awal)
        ▼
6. CN menurunkan piutang bila masih outstanding; nilai berlebih atau CN atas invoice lunas
   dicatat sebagai saldo kredit customer, bukan outstanding negatif
        ▼
7. Reissue tagihan WAPU/B2G, alokasi/refund saldo kredit, dan otomatisasi pajak
   direncanakan sebagai tahap berikutnya
```

### 4.2 Siklus Status Sales Return

```
DRAFT → SUBMITTED → APPROVED → CLOSED
                         └── (opsional) CN dibuat dan dikelola pada lifecycle terpisah

Cabang: REJECTED (di approval) · CANCELLED sesuai aturan dependensi RN Retur
```

RN Retur memiliki lifecycle dan otorisasi posting stok tersendiri. Status Coretax/nota retur dan status CN tidak menjadi status SR pada tahap awal.

| Status | Pemilik | Syarat keluar |
|---|---|---|
| DRAFT / SUBMITTED | Sales | Data pengajuan lengkap dan diajukan untuk keputusan |
| APPROVED | Approver | Persetujuan komersial diberikan; SR dapat ditutup |
| REJECTED / CANCELLED | Approver / Sales | Penolakan atau pembatalan sesuai dependensi dan audit |

CN memiliki lifecycle terpisah. Penerbitan CN bersifat opsional dan tidak menunggu validasi Coretax pada tahap awal. Referensi nota retur dicatat sebagai informasi/referensi manual, bukan syarat yang memblokir CN.

### 4.3 SLA & Reminder
- Nota retur belum ada H+3 sejak barang diterima → reminder otomatis ke customer (email/WhatsApp template) dan ke Tax Officer.
- H+7 → status `ESCALATED`, notifikasi ke Finance Head.
- H−5 sebelum tutup buku/SPT Masa → daftar retur belum tuntas.

---

## 5. Model Data

### 5.1 Entitas Utama

```
customer ──< invoice ──< invoice_line
   │            │
   │            └── tax_invoice (faktur pajak) 1:1/1:n
   │
   └─ customer_tax_profile (tipe: NON_WAPU | WAPU_BUMN | B2G; is_pkp; npwp)

sales_return ──< sales_return_line ──> invoice_line
      │
      ├── tax_return_note (nota retur / nota pembatalan)  1:n
      ├── credit_note ──< credit_note_line
      │        └──< cn_allocation (ke invoice / payment)
      ├── withholding_adjustment (PPh 22)
      └── attachment, audit_log, approval_step
```

### 5.2 Tabel Kunci (kolom inti)

**customer_tax_profile**
`customer_id, category (B2B_NON_WAPU|B2B_WAPU|B2G), wapu_type (NONE|INSTANSI_PEMERINTAH|BUMN|KKKS|LAINNYA), is_pkp, npwp, pph22_applicable, pph22_rate_override`

**tax_invoice**
`id, invoice_id, tax_code (01..08), serial_no, tax_date, dpp, ppn, ppnbm, status (CREDITED|UNCREDITED|REPLACED|CANCELLED), under_audit (bool), coretax_ref`

**sales_return**
`id, sr_no, receive_note_id (unik; refer ke RN Retur), so_id (satu SO), event_type (tahap awal: GOODS_RETURN), reason_code, status, return_date, created_by, version`

**sales_return_line**
`id, sr_id, receive_note_line_id, so_item_id, qty_returned, condition (GOOD|DAMAGED), restock (ditentukan oleh RN Retur; SR tidak memutasi stok)`

**tax_return_note**
Tahap awal: referensi/bukti nota retur Coretax dicatat manual sebagai data opsional yang terpisah dari status SR dan CN. Workflow validasi, approval Coretax, nota pembatalan, faktur pengganti, dan status SPT merupakan tahap lanjutan.

**credit_note**
`id, cn_no, sr_id, invoice_id (wajib), issue_date, gross, dpp, ppn, pph22, total, status (DRAFT|ISSUED|CANCELLED), customer_category_snapshot, tax_formula_version/snapshot`

**cn_allocation**
Alokasi invoice/pembayaran/refund otomatis berada di tahap lanjutan. Tahap awal mencatat saldo kredit CN secara terpisah dari outstanding invoice dan belum memproses pemakaian/refund otomatis.

**withholding_adjustment** (B2G/WAPU)
Penyesuaian/reissue PPh 22 WAPU/B2G berada di tahap lanjutan setelah validasi Finance/pajak.

**audit_log**
`id, entity, entity_id, action, old_value, new_value, user_id, ts, ip`

### 5.3 Aturan Integritas
- Satu RN Retur hanya boleh memuat barang dari satu SO dan hanya dapat menjadi dasar satu SR; SR tetap mengacu ke satu SO.
- Kuantitas retur tervalidasi terhadap barang yang diterima dan kuantitas SO yang dapat diretur; jika invoice tersedia, rekonsiliasi invoice dilakukan tanpa mengubah snapshot invoice.
- CN hanya satu dokumen terpisah dan opsional per proses yang disetujui; invoice/faktur wajib tersedia sebelum CN diterbitkan.
- Simpan gross, DPP, PPN, PPh 22 dan snapshot tarif/formula yang dipakai agar dapat direkonsiliasi; formula existing adalah baseline sementara, bukan validasi pajak.
- Saldo kredit customer dicatat terpisah; outstanding invoice tidak boleh negatif dan status lunas tidak dibuka kembali oleh CN.
- Dokumen final immutable; koreksi dilakukan dengan pembatalan/void beralasan dan dokumen pengganti sesuai aturan yang disetujui.

---

## 6. Desain Layar (Web)

Wireframe pada §6.2–§6.3 adalah referensi aspiratif dari draft awal. Untuk tahap awal, implementasi mengikuti server-rendered UI existing. Bagian pajak/Coretax, approval bertingkat, dan reissue yang tidak tercakup dalam tahap awal tidak dianggap sebagai acceptance criteria.

### 6.1 Daftar Navigasi
1. **Daftar Sales Return** (retur barang, filter status/customer)
2. **Buat / Detail Sales Return** (referensi RN Retur)
3. **Credit Note** (modul terpisah: daftar, detail, komponen nilai, saldo kredit)
4. **Referensi Nota Retur** (pencatatan nomor/status/bukti secara manual)
5. **Laporan rekonsiliasi dasar** (SR, CN, gross/DPP/PPN/PPh 22)
6. Reissue tagihan WAPU/B2G: **menu tahap berikutnya**, belum bagian implementasi awal

### 6.2 Wireframe: Buat Sales Return (wizard 4 langkah)

```
┌────────────────────────────────────────────────────────────────────────┐
│ Sales Return Baru                         ① Faktur ② Item ③ Pajak ④ Review │
├────────────────────────────────────────────────────────────────────────┤
│ ① Pilih Invoice/Faktur                                                  │
│  [ cari no. invoice / faktur / customer ______________ ]                │
│  Invoice INV-2026-0451 · PT Contoh BUMN · FP 03-xxx · Kode: 03 (WAPU)   │
│  Status faktur: CREDITED   Dalam pemeriksaan: Tidak                     │
│  Jenis kejadian: (•) Barang kembali ( ) Barang diganti ( ) Jasa batal   │
│                  ( ) Potongan harga ⚠️                                  │
│                                              [Batal]  [Lanjut →]        │
└────────────────────────────────────────────────────────────────────────┘
```

```
┌────────────────────────────────────────────────────────────────────────┐
│ ② Item yang Diretur                    Tanggal fisik kembali: [__/__/__]│
├──────────┬──────┬───────────┬──────────┬────────────┬─────────┬─────────┤
│ Item     │ Qty  │ Sisa bisa │ Qty retur│ Harga net  │ Nilai R │ Kondisi │
│          │ faktur│ diretur  │          │            │         │         │
├──────────┼──────┼───────────┼──────────┼────────────┼─────────┼─────────┤
│ Item A   │ 100  │ 100       │ [ 10 ]   │ 1.000.000  │10.000.000│ [Baik▾]│
├──────────┴──────┴───────────┴──────────┴────────────┴─────────┴─────────┤
│ Alasan: [Barang tidak sesuai spesifikasi ▾]   Lampiran: [+ Upload BA/foto]│
│                                              [← Kembali]  [Lanjut →]    │
└────────────────────────────────────────────────────────────────────────┘
```

```
┌────────────────────────────────────────────────────────────────────────┐
│ ③ Pratinjau komponen nilai (formula pajak belum disetujui)              │
├────────────────────────────────────────────────────────────────────────┤
│ Kategori dari snapshot invoice: B2B WAPU (BUMN)                         │
│                                                                          │
│              Faktur awal      Retur        Setelah retur                 │
│ Harga jual   100.000.000      10.000.000   90.000.000                    │
│ DPP          91.666.667       9.166.667    82.500.000                    │
│ PPN          11.000.000       1.100.000    9.900.000   (dipungut BUMN)   │
│ PPh 22 (B2G) —                —            —                             │
│                                                                          │
│ CN diterbitkan terpisah bila dipilih setelah SR disetujui                 │
│ Referensi Coretax dicatat manual; tidak memblokir CN tahap awal          │
│ Reissue WAPU/B2G: fitur opsional tahap berikutnya                        │
│                                              [← Kembali]  [Lanjut →]    │
└────────────────────────────────────────────────────────────────────────┘
```

```
┌────────────────────────────────────────────────────────────────────────┐
│ ④ Review & Ajukan   Ringkasan · Checklist dokumen · Rute approval       │
│ ☑ Faktur valid  ☑ Qty ≤ sisa  ☑ Lampiran bukti  ☑ Tanggal retur terisi │
│ Approval: Sales Mgr (< 50jt) → Finance Head (≥ 50jt)                     │
│                               [Simpan Draft]  [Ajukan Approval]          │
└────────────────────────────────────────────────────────────────────────┘
```

### 6.3 Wireframe: Detail SR (tab)

```
SR-2026-0123  [APPROVED]   Customer: PT Contoh BUMN   Nilai: 10.000.000
Tabs: [Ringkasan] [Item] [RN Retur] [Referensi Nota] [Riwayat]

Alur: RN Retur Posted ✔ → SR Approved ✔ · CN opsional dikelola di modul terpisah

Tab Referensi Nota (manual, opsional):
 ┌──────────────────────────────────────────────────────────────┐
 │ Panduan untuk customer (salin data):                         │
 │  Faktur: 03-xxx / 2026-11-05   DPP retur: 9.166.667           │
 │  PPN retur: 1.100.000          Tanggal retur: 2026-12-02      │
 │  [Salin] [Kirim ke customer (email/WA)]                       │
 │ ------------------------------------------------------------ │
 │ Referensi nota dari Coretax:                                  │
 │  No. nota [________] Tgl [__/__/__] DPP [____] PPN [____]     │
│  Status/referensi [________]  Bukti [+ Upload screenshot/PDF]│
│  Catatan internal; tidak mengubah status SR/CN               │
│                                                    [Simpan]  │
 └──────────────────────────────────────────────────────────────┘
```

### 6.4 Tahap Lanjutan: Monitor Nota Retur (Tax Officer)

```
Filter: Masa [2026-12 ▾] Status [Semua ▾] Kategori [Semua ▾]
┌────────┬──────────┬───────────┬──────────┬────────┬───────────┬────────┐
│ SR     │ Customer │ Tgl retur │ Umur(hari)│ Nilai  │ Status    │ Aksi   │
├────────┼──────────┼───────────┼──────────┼────────┼───────────┼────────┤
│ 0123   │ BUMN X   │ 02-12     │ 2 ●hijau │ 10jt   │ Menunggu  │ Ingatkan│
│ 0119   │ Dinas Y  │ 24-11     │ 10 ●merah│ 85jt   │ ESCALATED │ Eskalasi│
│ 0117   │ PT Z     │ 20-11     │ 14       │ 4jt    │ MISMATCH  │ Tinjau │
└────────┴──────────┴───────────┴──────────┴────────┴───────────┴────────┘
KPI: Retur menunggu nota: 12 · Nilai PPN berisiko tidak berkurang: Rp 14,2 jt
```

### 6.5 Wireframe: Credit Note & Alokasi

```
CN-2026-0045  [ISSUED]   Ref SR-0123 · Invoice (bila tersedia)
 Gross      10.000.000 · DPP [komponen terpisah]
 PPN        [komponen terpisah] · PPh 22 [komponen terpisah]
 Total mengikuti formula existing sebagai baseline; pajak belum tervalidasi
 Saldo kredit customer terpisah; alokasi/refund otomatis tahap berikutnya
```

### 6.6 Dashboard (tahap lanjutan)
- Dashboard kepatuhan, SLA/aging nota dan pemantauan tutup SPT berada di tahap lanjutan.
- Laporan tahap awal dibatasi pada daftar SR/CN dan rekonsiliasi komponen gross/DPP/PPN/PPh 22.

---

## 7. Spesifikasi Fungsional Ringkas

| ID | Fitur | Prioritas |
|---|---|---|
| F-01 | RN Retur terhubung ke satu SO; posting RN menjadi satu-satunya mutasi stok | Must (tahap awal) |
| F-02 | SR terpisah dari CN dan merujuk satu RN Retur; persetujuan komersial | Must (tahap awal) |
| F-03 | Penerbitan CN opsional melalui modul terpisah setelah SR disetujui dan invoice/faktur tersedia; retur tanpa invoice menunggu | Must (tahap awal) |
| F-04 | Simpan gross/DPP/PPN/PPh 22 terpisah serta snapshot formula/tarif; gunakan formula existing sebagai baseline | Must (tahap awal; validasi pajak terbuka) |
| F-05 | Catat referensi/status/bukti nota Coretax manual tanpa memblokir CN | Should (tahap awal) |
| F-06 | Catat saldo kredit terpisah dari outstanding invoice; tanpa alokasi/refund otomatis | Must (tahap awal) |
| F-07 | Reissue tagihan bersih WAPU/B2G | Tahap berikutnya, opsional dan menunggu aturan Finance/pajak |
| F-08 | Alokasi CN ke invoice/pembayaran dan pemrosesan refund/saldo kredit | Tahap berikutnya |
| F-09 | Validasi/approval nota Coretax, pembetulan SPT, faktur pengganti | Tahap berikutnya setelah validasi pajak |
| F-10 | Pembatalan jasa, SLA/reminder dan eskalasi otomatis | Tahap berikutnya |
| F-11 | Mesin formula pajak configurable/berversi di Master Pajak | Tahap berikutnya setelah aturan disetujui; tidak ada formula bebas |
| F-12 | Import nota retur/Coretax dan integrasi API | Tahap lanjutan/opsional |

---

## 8. Spesifikasi Teknis

### 8.1 Arsitektur yang Disarankan
- Tahap awal mengikuti arsitektur existing: Go stdlib HTTP, server-rendered `html/template`, Vanilla JS, PostgreSQL, dan service/repository/domain yang sudah digunakan.
- Pisahkan boundary domain dan lifecycle SR, RN Retur, serta CN, tetapi tidak perlu memecah aplikasi menjadi service/deployment baru.
- Perubahan formula pajak tidak boleh berupa ekspresi bebas. Tahap awal menggunakan perhitungan invoice existing; konfigurasi formula bertipe dan berversi di Master Pajak dapat dipertimbangkan setelah aturan disetujui.
- Audit, transaksi stok, ACL server-side, dan snapshot dokumen mengikuti standar repository.

### 8.2 Formula Pajak (proposal; bukan formula aktif)

```ts
function calcReturnTax(input: {
  taxCode: '01'|'02'|'03'|'04'|'05'|'07'|'08',
  lines: { amountR: number }[],
  isLuxury: boolean,
  category: 'NON_WAPU'|'WAPU'|'B2G',
  pph22Rate?: number,
  rounding: 'HALF_UP'|'DOWN'
}) {
  const R = sum(lines.map(l => l.amountR));
  const dpp = input.isLuxury ? R : round(R * 11 / 12);
  const ppn = round(dpp * 0.12);
  const pph22 = input.category === 'B2G' ? round(R * (input.pph22Rate ?? 0.015)) : 0;
  return { R, dpp, ppn, pph22 };
}

function netBilling(inv, ret, category) {
  const H2 = inv.H - ret.R;
  const ppn2 = inv.ppn - ret.ppn;
  if (category === 'NON_WAPU') return { billable: H2 + ppn2, creditNote: ret.R + ret.ppn };
  return { billableBase: H2, ppnCollectedByPayer: ppn2, pph22: calcPph22(H2), cashIn: H2 - calcPph22(H2) };
}
```
Pseudocode di atas adalah ilustrasi proposal dan **tidak menjadi implementasi tahap awal**. Tahap awal memakai formula invoice existing (`CalculateInvoiceTax`) dan snapshot tarif/komponen pada dokumen. Setelah validasi Finance/pajak, aturan yang disetujui dapat dimodelkan sebagai pilihan formula bertipe dan berversi di Master Pajak dengan tanggal efektif; jangan mendukung rumus arbitrer yang dapat dimasukkan pengguna. Formula/tarif yang dipakai harus tersimpan pada CN untuk menjaga histori.

### 8.3 API (REST)

| Method | Endpoint | Fungsi |
|---|---|---|
| GET | `/api/invoices/{id}/returnable` | Sisa qty yang masih bisa diretur + status faktur |
| POST | `/api/sales-returns` | Buat SR (Draft) |
| POST | `/api/sales-returns/{id}/tax-preview` | Hitung pratinjau pajak & dampak penagihan |
| POST | `/api/sales-returns/{id}/submit` | Ajukan approval |
| POST | `/api/sales-returns/{id}/approve` · `/reject` | Keputusan approver |
| POST | `/api/sales-returns/{id}/receive` | Konfirmasi barang diterima (tanggal fisik) |
| POST | `/api/sales-returns/{id}/tax-notes` | Catat referensi nota retur/pembatalan |
| POST | `/api/tax-notes/{id}/validate` | Cocokkan dengan pratinjau |
| POST | `/api/credit-notes` | Buat/terbitkan CN dari SR yang disetujui (modul terpisah; opsional) |
| GET | `/api/credit-notes/{id}` | Detail CN dan komponen gross/DPP/PPN/PPh 22 |
| POST | `/api/sales-returns/{id}/tax-notes` | Catat referensi/bukti nota retur secara manual (tidak memblokir CN tahap awal) |
| POST | `/api/credit-notes/{id}/allocations` | Tahap berikutnya: alokasi CN |
| POST | `/api/sales-returns/{id}/reissue-invoice` | Tahap berikutnya: reissue WAPU/B2G, setelah aturan disetujui |
| GET | `/api/reports/return-compliance?period=2026-12` | Laporan kepatuhan |
| GET | `/api/audit?entity=sales_return&id=...` | Jejak audit |

### 8.4 Validasi Kunci
- Qty retur > sisa → tolak.
- Faktur `REPLACED/CANCELLED` → tolak, arahkan ke faktur pengganti.
- Tanggal retur sebelum tanggal faktur → tolak; tanggal retur di masa pajak yang sudah ditutup → peringatan + persetujuan khusus (potensi pembetulan SPT).
- Selisih nilai nota vs pratinjau > toleransi pembulatan → `MISMATCH`.
- CN hanya dapat diterbitkan berdasarkan SR yang disetujui dan invoice/faktur yang tersedia; penerbitannya opsional dan tidak menunggu validasi Coretax pada tahap awal.
- Retur tanpa invoice/faktur tetap dapat dicatat pada RN Retur/SR, tetapi CN ditunda sampai invoice/faktur tersedia.
- CN yang melebihi outstanding invoice atau terkait invoice lunas dicatat sebagai saldo kredit; outstanding tidak boleh negatif dan status invoice tetap lunas.
- Reissue tagihan WAPU/B2G tidak tersedia pada tahap awal dan tidak boleh mengubah invoice lama secara diam-diam.

### 8.5 Keamanan & Audit
- RBAC per peran (bagian 2), segregation of duties: pembuat SR ≠ approver; pembuat CN ≠ approver CN.
- Semua perubahan status/nilai tercatat di `audit_log` (siapa, kapan, nilai lama/baru).
- Dokumen final immutable; koreksi via void + reissue.
- Retensi dokumen pajak mengikuti ketentuan (umumnya 10 tahun) ⚠️ konfirmasi kebijakan perusahaan.

### 8.6 Non-Functional
- Respons layar daftar < 2 dtk untuk 100 ribu SR; pratinjau pajak < 1 dtk.
- Ketersediaan 99,5% jam kerja; backup harian.
- Log terstruktur, monitoring job reminder.

---

## 9. Integrasi

### 9.1 Internal
- **ERP/Inventory:** penerimaan barang retur, restock/karantina.
- **AR/GL:** jurnal otomatis (lihat 10).
- **Tax module:** referensi faktur pajak, masa pajak, pelaporan SPT.

### 9.2 Coretax ⚠️
Nota retur **dibuat pembeli** di Coretax, sehingga vendor tidak menerbitkannya. Fase 1 dirancang **semi-manual**: Tax Officer menginput/mengunggah referensi & bukti, sistem memvalidasi kecocokan. Ketersediaan API/ekspor resmi Coretax untuk integrasi otomatis perlu dikonfirmasi ke DJP/penyedia PJAP sebelum merencanakan F-12/F-13.

### 9.3 Notifikasi
Email + WhatsApp template (opsional) ke customer dan internal; template memuat data siap-salin untuk nota retur.

---

## 10. Dampak Akuntansi (usulan jurnal, validasi tim akuntansi)

**Non-WAPU, saat CN terbit (contoh R=10.000.000):**
```
Dr  Retur Penjualan            10.000.000
Dr  PPN Keluaran                1.100.000
    Cr  Piutang Usaha                      11.100.000
Dr  Persediaan (bila restock)   xxx   / Cr HPP xxx
```

**WAPU/B2G (tagihan bersih):** koreksi pendapatan dan piutang sesuai nilai bersih, PPN dipungut pemungut dan PPh 22 dihitung ulang; selisih PPh 22 retur pasca-bayar ke akun uang muka pajak/PPh 22 dibayar di muka sesuai keputusan konsultan ⚠️.

---

## 11. Laporan

1. **Register Sales Return** (per periode, customer, alasan).
2. **Register Nota Retur & Status Coretax.**
3. **Aging Nota Retur** (hari sejak barang kembali).
4. **Rekonsiliasi:** SR ↔ Nota Retur ↔ Credit Note ↔ SPT (A.2) per masa pajak.
5. **Retur Berisiko:** nota belum valid/ MISMATCH/ lewat masa tutup.
6. **Analisis Retur:** alasan, produk, customer, tren.

---

## 12. Skenario Uji (UAT)

| # | Skenario | Ekspektasi |
|---|---|---|
| T1 | Non-WAPU, retur 10% (H=100jt) | DPP 9.166.667; PPN 1.100.000; CN 11.100.000; tagihan bersih 99.900.000 |
| T2 | BUMN (kode 03) sebelum bayar | Tagihan bersih H'=90jt; PPN dipungut 9.900.000; flag nota retur pembeli |
| T3 | B2G (kode 02) sebelum bayar | PPh 22 1.350.000; kas 88.650.000 |
| T4 | B2G retur setelah bayar | Flag review PPh 22; CN ke tagihan berikutnya |
| T5 | Retur ganda atas satu faktur | Qty kumulatif ≤ faktur; ditolak bila melebihi |
| T6 | Faktur sudah diganti | SR ditolak, arahkan ke faktur pengganti |
| T7 | Nota retur terlambat > SLA | Eskalasi + notifikasi Finance Head |
| T8 | Nota retur selisih PPN | Status MISMATCH; CN tertahan |
| T9 | Retur lintas masa pajak (sudah lapor SPT) | Flag pembetulan SPT |
| T10 | Barang diganti penjual | Tidak ada nota retur; hanya catatan penukaran |
| T11 | Jasa dibatalkan | Jalur nota pembatalan |
| T12 | Faktur dalam pemeriksaan | Retur diblokir/perlu persetujuan khusus |

---

## 13. Rencana Implementasi

| Fase | Isi | Estimasi |
|---|---|---|
| 1 | Master data, SR, tax engine, approval, CN, tagihan bersih non-WAPU | 6–8 minggu |
| 2 | WAPU/B2G, monitor nota retur, SLA/reminder, PPh 22 | 4–6 minggu |
| 3 | Dashboard, rekonsiliasi SPT, import Coretax (bila tersedia) | 4–6 minggu |

---

## 14. Pertanyaan Terbuka (perlu keputusan)

1. ⚠️ Perlakuan PPh 22 saat retur **setelah** pembayaran (koreksi bukti potong atau cukup kredit di SPT Tahunan).
2. ⚠️ Jalur dokumen untuk diskon/rebate pasca-faktur tanpa retur fisik.
3. ⚠️ Ketersediaan integrasi/ekspor data Coretax untuk nota retur.
4. Aturan pembulatan DPP/PPN yang dipakai perusahaan.
5. Batas nilai dan jenjang approval.
6. Apakah customer B2G memerlukan format dokumen/BAST khusus per satker.
7. Pengaturan multi-entitas/cabang (pemusatan PPN) dan pengaruhnya pada nomor faktur.

---

## 15. Lampiran: Daftar Rujukan Regulasi

- **PMK 81/2024** Pasal 286–290: nota retur & nota pembatalan.
- **PER-11/PJ/2025** (Pasal 48): faktur pajak pengganti dan hubungannya dengan nota retur; hierarki kode transaksi.
- **PMK 131/2024** (dan PMK 11/2025): DPP Nilai Lain 11/12.
- **PMK 59/PMK.03/2022**: pemungutan PPN dan PPh 22 oleh instansi pemerintah.
- PENG-13/PJ.09/2025: retur dan pembatalan tetap via Coretax meskipun faktur dibuat di e-Faktur Desktop.

*Dokumen ini adalah desain fungsional dan bukan nasihat pajak.*
