# Desain: Sales Return (SR) — FASE 2.4a

> Status: **APPROVED** — disetujui berdasarkan keputusan di §12. Siap untuk implementasi.
> Referensi: `PRD.md` §6.3, §7.2, §7.3, §7.4, §8 (NFR), `AGENTS.md`.

> **Usulan revisi alur retur (belum disetujui):** §15 merangkum perubahan yang perlu diputuskan sebelum implementasi lanjutan. Ketentuan §15 adalah proposal, bukan aturan aktif.

## 1. Latar belakang & cakupan

Sales Return (SR) mencatat pengembalian barang dari customer terhadap Sales Order (SO) yang sudah terkirim (via Delivery Note). SR mengganti placeholder `GET /sales/returns` dan handler `SalesReturnPlaceholder`.

Cakupan FASE 2.4a (ini): pembuatan SR (parsial diizinkan), pencabutan SR, efek stok (baik/rusak), penurunan `delivered_qty` SO, credit note yang menurunkan piutang outstanding, dampak dashboard, penomoran `SR<YYYYMMDD><4 digit>`, audit log, ACL server-side, dan template UI.

Di luar cakupan: integrasi pembayaran bank/e-faktur, multi-gudang, batch/serial.

## 2. Aturan bisnis

### 2.1 Return parsial
- Satu SO boleh memiliki banyak SR (total qty dikembalikan ≤ qty terkirim per item).
- SR boleh mencakum satu atau lebih produk; **produk duplikat tidak diperbolehkan dalam satu SR** (pola sama SO).
- Qty dikembalikan per item tidak boleh melebihi `sisa dapat dikembalikan = delivered_qty − returned_qty` pada `sales_order_items`.
- Qty minimum per baris = 1.

### 2.2 Batas qty vs Qty Terkirim
- Referensi pengembalian adalah qty yang telah terkirim dan dikonfirmasi (`delivered_qty`) pada `sales_order_items`.
- Setiap `sales_order_items` butuh kolom pelacak `returned_qty` (DEFAULT 0).
- Tidak dapat membuat SR untuk SO `Status = Cancelled` atau `delivery_status = Open` (belum ada pengiriman).
- Tidak dapat mengembalikan lebih dari `delivered_qty` per produk.

### 2.3 Return setelah Cair Lunas (Invoice)
- Jika SO sudah memiliki Sales Invoice, credit note dibuat **hanya jika user memilih** saat membuat/mengelola SR.
- Invoice `Menunggu SP2D` atau `Cair Lunas`: SR tetap dapat dibuat. Jika user memilih membuat credit note, outstanding invoice berkurang. Status invoice tetap tidak berubah paksa.
- Satu SO hanya boleh satu invoice (tetap), tapi boleh banyak SR dan banyak credit note terkait invoice yang sama.
- Tarif pajak diambil dari invoice yang ada (snapshot); credit note mencerminkan nilai return proporsional tanpa mengubah invoice lama.

### 2.4 Efek stok (Stock Baik vs Stock Rusak)
- Setiap item SR mencatat `good_qty` (baik, dapat dijual kembali) dan `defective_qty` (rusak, tidak dihitung stok jual).
- Saat SR **Posted**: `warehouse_stocks.good_qty += good_qty`, `defective_qty += defective_qty`; `sales_order_items.delivered_qty -= qty`, `returned_qty += qty`.
- Saat SR **Cancelled**: stok dikurangi kembali (harus cukup, tidak negatif); `delivered_qty`/`returned_qty` dikembalikan.
- Semua mutasi stok dalam **satu transaksi** dengan `SELECT ... FOR UPDATE` pada `warehouse_stocks`, diurutkan `ORDER BY product_id`.
- Invarian: `good_qty ≥ 0`, `defective_qty ≥ 0`, `reserved_qty ≤ good_qty`.

### 2.5 Efek piutang / credit note
- Credit note dibuat **hanya jika user memilih** saat membuat/mengelola SR (tidak otomatis). UI menampilkan informasi fungsi credit note.
- Setiap credit note terkait satu SR dan satu invoice (tabel `credit_notes`).
- `credit_notes.amount` = total nilai return (`unit_price × qty`, half-up 2 desimal per baris).
- Outstanding invoice = `invoice.net_amount − SUM(credit_notes Posted terkait)`.
- Credit note tidak boleh melebihi sisa outstanding invoice.

## 3. State machine (status SR)

Tabel status baru di `document_state.go` dengan `DocumentStatus = "SR"`.

| Status | Arti | Transisi yang diizinkan |
|--------|------|-------------------------|
| `Posted` | SR telah diproses, stok & piutang terupdate | `Posted` → `Cancelled` |
| `Cancelled` | SR dibatalkan, efek stok & piutang dibalik | (terminal; no-op jika sudah `Cancelled`) |

Aturan transisi `Posted → Cancelled`:
- Hanya sebelum ada dependensi downstream yang mencegah pembalikan (definisi ditentukan di §12, pertanyaan terbuka).
- Stok harus mencukupi untuk pembalikan (`good_qty`, `defective_qty` tersedia).
- Credit note terkait SR harus dapat dibatalkan (belum direalisasikan pembayaran refund).

Pengulangan aksi ke status sama = no-op.

## 4. Relasi ke tabel lain

- `sales_returns.so_id` → `cdt.sales_orders.id` (wajib; SO harus `Active` dan sudah memiliki `delivered_qty > 0`).
- `sales_returns.dn_id` → `cdt.delivery_notes.id` (opsional; DN yang menjadi sumber pengiriman, jika diketahui).
- `sales_return_items.so_item_id` → `cdt.sales_order_items.id` (wajib).
- `sales_return_items.product_id` → `cdt.products.id` (wajib, denormalisasi untuk kemudahan query).
- `credit_notes.sr_id` → `cdt.sales_returns.id` (opsional).
- `credit_notes.invoice_id` → `cdt.sales_invoices.id` (wajib).
- `stock_movements.ref_type = 'SR'` / `'SR_CANCEL'`, `ref_id = sales_returns.id`.

## 5. Skema tabel & migrasi

File migrasi baru: `migrations/0012_sales_return.sql` (jangan edit migrasi lama).

```sql
-- 0012_sales_return.sql
-- Sales Return (SR) dan Credit Note

ALTER TABLE cdt.sales_order_items
    ADD COLUMN IF NOT EXISTS returned_qty INTEGER NOT NULL DEFAULT 0 CHECK (returned_qty >= 0);

CREATE TABLE IF NOT EXISTS cdt.sales_returns (
    id           BIGSERIAL PRIMARY KEY,
    sr_number    VARCHAR(32) NOT NULL UNIQUE,
    sr_date      DATE        NOT NULL,
    so_id        BIGINT      NOT NULL REFERENCES cdt.sales_orders(id),
    dn_id        BIGINT      REFERENCES cdt.delivery_notes(id),
    status       VARCHAR(32) NOT NULL DEFAULT 'Posted' CHECK (status IN ('Posted', 'Cancelled')),
    cancel_reason TEXT       NOT NULL DEFAULT '',
    notes        TEXT        NOT NULL DEFAULT '',
    created_at   TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    updated_at   TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    created_by   BIGINT,
    updated_by   BIGINT
);

CREATE INDEX IF NOT EXISTS idx_sales_returns_so_id ON cdt.sales_returns(so_id);
CREATE INDEX IF NOT EXISTS idx_sales_returns_status ON cdt.sales_returns(status);
CREATE INDEX IF NOT EXISTS idx_sales_returns_sr_date ON cdt.sales_returns(sr_date DESC);

CREATE TABLE IF NOT EXISTS cdt.sales_return_items (
    id             BIGSERIAL PRIMARY KEY,
    sr_id          BIGINT  NOT NULL REFERENCES cdt.sales_returns(id) ON DELETE CASCADE,
    so_item_id     BIGINT  NOT NULL REFERENCES cdt.sales_order_items(id),
    product_id     BIGINT  NOT NULL REFERENCES cdt.products(id),
    qty            INTEGER NOT NULL CHECK (qty > 0),
    good_qty       INTEGER NOT NULL DEFAULT 0 CHECK (good_qty >= 0),
    defective_qty  INTEGER NOT NULL DEFAULT 0 CHECK (defective_qty >= 0),
    unit_price     NUMERIC(15,2) NOT NULL CHECK (unit_price >= 0),
    subtotal       NUMERIC(15,2) NOT NULL CHECK (subtotal >= 0),
    reason         TEXT    NOT NULL DEFAULT '',
    UNIQUE (sr_id, so_item_id)
);

CREATE INDEX IF NOT EXISTS idx_sales_return_items_sr_id ON cdt.sales_return_items(sr_id);
CREATE INDEX IF NOT EXISTS idx_sales_return_items_so_item_id ON cdt.sales_return_items(so_item_id);

CREATE TABLE IF NOT EXISTS cdt.credit_notes (
    id                  BIGSERIAL PRIMARY KEY,
    credit_note_number  VARCHAR(32) NOT NULL UNIQUE,
    credit_note_date    DATE NOT NULL,
    invoice_id          BIGINT NOT NULL REFERENCES cdt.sales_invoices(id),
    sr_id               BIGINT REFERENCES cdt.sales_returns(id),
    amount              NUMERIC(15,2) NOT NULL CHECK (amount >= 0),
    status              VARCHAR(32) NOT NULL DEFAULT 'Posted' CHECK (status IN ('Posted', 'Cancelled')),
    reason              TEXT NOT NULL DEFAULT '',
    notes               TEXT NOT NULL DEFAULT '',
    created_at          TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    updated_at          TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    created_by          BIGINT,
    updated_by          BIGINT
);

CREATE INDEX IF NOT EXISTS idx_credit_notes_invoice_id ON cdt.credit_notes(invoice_id);
CREATE INDEX IF NOT EXISTS idx_credit_notes_sr_id ON cdt.credit_notes(sr_id);
CREATE INDEX IF NOT EXISTS idx_credit_notes_status ON cdt.credit_notes(status);

INSERT INTO cdt.doc_counter (doc_type, period_key, last_value)
VALUES ('SR', '19700101', 0), ('CN', '19700101', 0)
ON CONFLICT (doc_type, period_key) DO NOTHING;
```

Catatan: `doc_counter` untuk `SR` dan `CN` sudah ada di `db/numbering.go` (`serialDigitsByType["SR"] = 4`, `"CN" = 4`) tapi belum ada seed di database. Migrasi memastikan baris awal ada.

### 2.6 Dampak dashboard
| KPI | Definisi setelah SR |
|-----|---------------------|
| Total Penjualan (SO) | `SUM(gross_total)` SO `Active` (nilai kontrak tidak dikurangi SR) |
| Total Penjualan (Invoice) | `SUM(gross_amount)` invoice dikurangi total credit note |
| Total Outstanding Invoice | `SUM(gross_amount − credit_notes)` invoice belum `Cair Lunas` |
| Total Keuntungan | `Net Invoice (setelah credit note) − Approved PO Amount` |
| Total Margin | `Keuntungan / Net Invoice` |
| Stock Valuation | `good_qty − reserved_qty × buy_price` (stok kembali naik otomatis terpukau) |


## 6. Domain model baru

File: `internal/domain/sales_return.go`

```go
package domain

import (
	"time"

	"github.com/shopspring/decimal"
)

type SalesReturn struct {
	ID           int64
	SRNumber     string
	SRDate       time.Time
	SOID         int64
	SONumber     string
	DNID         int64
	DNNumber     string
	CustomerID   int64
	CustomerName string
	Status       string
	CancelReason string
	Notes        string
	CreatedAt    time.Time
	UpdatedAt    time.Time
	Items        []SalesReturnItem
}

type SalesReturnItem struct {
	ID           int64
	SRID         int64
	SOItemID     int64
	ProductID    int64
	ProductCode  string
	ProductName  string
	Qty          int
	GoodQty      int
	DefectiveQty int
	UnitPrice    decimal.Decimal
	Subtotal     decimal.Decimal
	Reason       string
}

type CreditNote struct {
	ID                int64
	CreditNoteNumber  string
	CreditNoteDate    time.Time
	InvoiceID         int64
	InvoiceNumber     string
	SRID              int64
	SRNumber          string
	Amount            decimal.Decimal
	Status            string
	Reason            string
	Notes             string
	CreatedAt         time.Time
	UpdatedAt         time.Time
}
```

Tambah kolom `ReturnedQty int` pada `SalesOrderItem` (`internal/domain/sales.go`).

## 7. Repository & service

### 7.1 `internal/repository/sales_return_repo.go` (baru)
- `CreateSalesReturn(ctx, sr, actorID)` dalam transaksi:
  1. Validasi SO `Active`, `delivery_status` ≠ `Open`, belum `Cancelled`.
  2. Lock SO (`FOR UPDATE`).
  3. Validasi setiap item: `so_item_id` milik SO, `qty = good_qty + defective_qty > 0`, `qty ≤ delivered_qty − returned_qty`.
  4. Lock `warehouse_stocks` per produk terurut (`ORDER BY product_id FOR UPDATE`).
  5. `db.NextDocumentNumber(ctx, tx, "SR", nowWIB)` → `sr_number`.
  6. Insert `sales_returns` (`status='Posted'`).
  7. Insert `sales_return_items`.
  8. Update `warehouse_stocks.good_qty += good_qty`, `defective_qty += defective_qty`.
  9. Update `sales_order_items.delivered_qty -= qty`, `returned_qty += qty`.
  10. Hitung ulang `delivery_status` SO (pola `recalculateSalesDelivery`).
  11. Jika SO punya invoice: buat `credit_notes` (`amount = Σ subtotal`), status `Posted`.
  12. Insert `stock_movements` ref_type `'SR'` per produk.
  13. `audit.Record(..., Action: "sr.posted", EntityType: "sales_return", ...)`.
- `CancelSalesReturn(ctx, id, reason, actorID)` dalam transaksi:
  1. Validasi transisi `Posted → Cancelled`; no-op jika sudah `Cancelled`.
  2. Lock SR, SO, stock, credit note.
  3. Validasi stok mencukupi untuk pembalikan.
  4. Kembalikan stok; kembalikan `delivered_qty`/`returned_qty` SO item.
  5. Batalkan credit note terkait (`status='Cancelled'`).
  6. Hitung ulang `delivery_status` SO.
  7. `stock_movements` ref_type `'SR_CANCEL'`.
  8. `audit.Record(..., Action: "sr.cancelled", Reason: reason, ...)`.
- `ListSalesReturns`, `GetSalesReturn`, `SearchSalesReturns` (combobox, min 4 karakter).

### 7.2 `internal/service/sales_return_service.go` (baru)
`SalesReturnService{ repo *repository.SalesReturnRepository }` dengan metode `CreateSalesReturn`, `CancelSalesReturn`, `ListSalesReturns`, `GetSalesReturn`, `SearchSalesReturns`; validasi input (reason wajib, qty valid, no duplicate product).

### 7.3 `internal/repository/milestone5_repo.go` (perubahan)
Ubah query dashboard agar mengurangi credit note:
- `IssuedAmount`: `SUM(gross_amount) − COALESCE(SUM(credit_notes.amount),0)` (credit note `Posted` saja).
- `OutstandingAmount`: `SUM(gross_amount − COALESCE(credit_note_amount,0))` untuk `payment_status <> 'Cair Lunas'`.
- Pending/Settled count/amount disesuaikan sama.
- `NetInvoiceAmount` dan `ApplyDashboardProfit` mengikuti `IssuedAmount` baru.

### 7.4 `internal/domain/document_state.go` (perubahan)
Tambah `SalesReturnStatus DocumentStatus = "SR"`, status `Posted`/`Cancelled`, dan transisi `{from: "Posted", to: "Cancelled"}`.

## 8. Handler & middleware (ACL)

File: `internal/handler/sales_return_handler.go` (atau tambahkan ke `sales_handler.go`).

Route di `cmd/server/main.go` (ganti placeholder yang ada):
- `GET /sales/returns` → `requirePerm("sales_return", "read", ...)` — daftar SR
- `GET /sales/returns/create` → `requirePerm("sales_return", "create", ...)` — form buat SR
- `POST /sales/returns` → `requirePerm("sales_return", "create", ...)` — simpan SR
- `GET /sales/returns/{id}` → `requirePerm("sales_return", "read", ...)` — detail SR
- `POST /sales/returns/{id}/cancel` → `requirePerm("sales_return", "cancel", ...)` — batal SR (alasan wajib)
- `GET /api/lookups/sales-returns/sales-orders` → combobox SO eligible untuk return
- `GET /api/lookups/sales-returns/so-items?so_id=...` → item SO yang bisa dikembalikan

ACL: module `sales_return` sudah terdaftar di `cdt.modules` dan role permissions sudah ada (SUPERADMIN full, DIREKTUR/MANAGER read-only). Handler enforce via middleware `requirePerm`.

Handler hanya parsing form, otorisasi lewat middleware, panggil service, render/redirect. Logika bisnis di service.

## 9. Template & UI

Halaman baru: `web/templates/pages/sales_return.html` (daftar), `sales_return_form.html` (buat), `sales_return_detail.html` (detail).

Pola UI yang diikuti (sama dengan sales_order / delivery_note):
- Unified combobox (`data-searchable`, `data-searchable-url`, min 4 karakter via JS debounce, dropdown tidak terpotong overflow).
- Form non-destruktif: input dan baris dipertahankan saat validasi gagal; hanya field bermasalah ditandai (`aria-invalid`, border merah).
- Modal in-app untuk pembatalan dengan **alasan wajib** (`data-reason-modal`, pola sama `CancelDelivered` / `CancelSalesOrder`).
- Format angka Indonesia: `Rp 1.250.000`, tanpa desimal, pakai `window.formatIDR` / `idr` template func yang sudah ada.
- Tombol aksi mengikuti permission `canCreate`, `canRead`, `canCancel`; tetap divalidasi di server.
- Tanggal SR default hari ini (WIB); batas minimal ditentukan di §12.1.
- Tidak ada label teknis internal (tidak ada "schema cdt (WIB)").

Tombol "Buat SR" hanya muncul pada SO yang sudah memiliki `delivered_qty > 0` dan belum `Cancelled`.

## 10. Audit log

Setiap mutasi SR ditulis dalam **transaksi yang sama** dengan data bisnis:
- `sr.posted`: After = `{status, so_id, item_count, sr_number}`.
- `sr.cancelled`: Before/After status + `Reason`.
- Credit note: `credit_note.posted` / `credit_note.cancelled`.

## 11. Alur transaksi (urutan kunci)

1. `BeginTx`
2. Lock SO (`FOR UPDATE`)
3. Validasi eligibility SO & items
4. Lock `warehouse_stocks` (`ORDER BY product_id FOR UPDATE`)
5. `NextDocumentNumber("SR")`
6. Insert `sales_returns`, `sales_return_items`
7. Update `warehouse_stocks`, `sales_order_items` (delivered_qty, returned_qty)
8. Recalculate SO `delivery_status`
9. Jika user memilih membuat credit note dan SO punya invoice: insert `credit_notes` (`NextDocumentNumber("CN")`, status `Posted`)
10. Insert `stock_movements` ('SR')
11. `audit.Record(...)`
12. `Commit`

### 12. Daftar keputusan (disetujui)

| # | Pertanyaan | Keputusan |
|---|------------|-----------|
| 1 | Tanggal SR | **Boleh dipilih**, minimal hari ini (WIB), seperti SO/DN. Tidak read-only hari ini. |
| 2 | Sumber pengembalian | `dn_id` **opsional**. Cukup merujuk ke `sales_orders` / `sales_order_items`. |
| 3 | Pembatalan setelah Invoice Cair Lunas | **Boleh dibatalkan** meski invoice sudah `Cair Lunas`. |
| 4 | Credit note otomatis vs manual | **Hanya jika user memilih**. Memberikan informasi fungsi credit note di UI. |
| 5 | SO yang sudah punya PO/RN | **RN perlu dibatalkan terlebih dahulu**, baru mundur ke semua modul sampai SO. |
| 6 | Dashboard `Total Penjualan (SO)` | **Tidak dikurangi** oleh SR. Nanti ada bagian khusus untuk total SR. |
| 7 | Status credit note | Cukup `Posted` / `Cancelled`. |
| 8 | Batas waktu return | **Tidak ada batas** maksimal hari setelah DN Delivered. |

## 15. Usulan revisi: penerimaan retur gudang dan Credit Note

### 15.1 Latar belakang dan status

Implementasi saat ini mem-posting Sales Return (SR) sekaligus menambah stok dan membuat Credit Note (CN) opsional. Rancangan ini tidak mencatat penerimaan fisik barang oleh gudang sebagai dokumen terpisah.

Usulan proses baru adalah gudang lebih dahulu mencatat dan memverifikasi barang yang benar-benar diterima lewat **Receive Note khusus retur penjualan (RN Retur)**. SR hanya dapat dibuat dengan merujuk RN Retur yang sudah diposting. Ini memisahkan bukti penerimaan barang dari persetujuan koreksi penjualan.

Perubahan ini belum disetujui sebagai aturan bisnis. Kode saat ini tetap menjadi acuan sampai revisi desain dan implementasinya disetujui.

### 15.2 Alur dokumen yang diusulkan

```text
Customer mengembalikan barang
  → Gudang membuat RN Retur, mencatat kuantitas dan kondisi fisik
  → RN Retur diposting dan penerimaan stok dicatat
  → Sales/Finance membuat SR berdasarkan RN Retur yang belum digunakan
  → CN dihitung dari rincian invoice dan diposting bila disetujui
```

RN Retur perlu dibedakan secara eksplisit dari RN pembelian biasa. Setiap RN Retur hanya boleh memuat barang dari satu SO, meskipun barang tersebut dapat terkait dengan DN yang relevan untuk SO itu. Satu RN Retur hanya dapat dipakai untuk membuat satu SR. Karena satu RN Retur dan satu SR masing-masing mengacu ke satu SO yang sama, model SR saat ini tidak perlu diperluas untuk mendukung beberapa SO.

### 15.3 Batas tanggung jawab dan invarian yang diusulkan

- RN Retur mencatat kuantitas diterima, kondisi baik/rusak, tanggal, petugas gudang, dan hasil pemeriksaan.
- **Hanya satu tahap yang boleh menambah stok.** Usulan awal: stok bertambah saat RN Retur diposting; SR tidak mengulang mutasi stok.
- SR memvalidasi satu-ke-satu dengan RN Retur Posted dan setiap kuantitas item terhadap baris RN yang bersangkutan.
- SR memperbarui kuantitas retur untuk setiap SO/item asal; perubahan status pengiriman dihitung per SO yang terlibat.
- Pembatalan dokumen harus membalik dampak turunannya secara transaksional dan dilarang bila dokumen turunan Posted masih bergantung padanya, kecuali proses pembatalan berantai disetujui.
- Semua mutasi stok, pembaruan dokumen terkait, dan penomoran berjalan dalam transaksi; baris stok dikunci dengan urutan konsisten sesuai `AGENTS.md`.

### 15.4 Usulan dasar perhitungan Credit Note

Implementasi saat ini menghitung nilai CN dari `qty retur × unit_price` Sales Order, lalu membandingkannya dengan sisa `sales_invoices.net_amount`. Untuk retur Rp1.080.000,00 dan sisa invoice Rp1.063.783,78, validasi menolak transaksi karena nilai CN lebih besar. Perbandingan ini berpotensi mencampur nilai barang dengan nilai bersih invoice yang mencakup perlakuan pajak.

Usulan revisi adalah menghitung CN dari kuantitas yang disetujui pada SR dan **snapshot nilai/pajak pada invoice terkait**, dengan rincian per item yang dapat ditelusuri. Invoice lama tidak diubah; CN menjadi dokumen koreksi yang merujuk invoice. Jumlah CN yang mengurangi piutang harus menggunakan basis yang konsisten dengan outstanding invoice.

Belum ditetapkan apakah CN harus mencakup DPP saja, DPP beserta PPN, pengurang PPh 22, atau kombinasi tertentu untuk jenis invoice WAPU/Non-WAPU. Formula dan dokumen pajak Indonesia harus disepakati oleh pemilik proses keuangan dan diverifikasi terhadap aturan pajak yang berlaku sebelum implementasi. Jangan membatasi CN otomatis ke sisa invoice tanpa menjelaskan selisih dan dasar koreksinya.

### 15.5 Keputusan dan proposal berdasarkan jawaban pengguna

| # | Topik | Keputusan/proposal | Status |
|---|---|---|---|
| 1 | Jenis RN | RN Retur menjadi jenis transaksi khusus dalam modul Receive Note yang sudah ada, berbeda dari RN pembelian. | Disetujui |
| 2 | Hubungan RN–SR | Satu RN Retur hanya dapat menjadi dasar satu SR dan hanya boleh memuat barang dari satu SO. SR tetap mengacu ke satu SO yang sama; dukungan multi-SO tidak diperlukan. | Disetujui |
| 3 | Barang rusak | Kondisi baik/rusak ditentukan Gudang. Barang rusak tetap memperoleh nilai retur yang sama berdasarkan invoice, termasuk komponen pajak yang berlaku. | Disetujui; formula pajak tetap perlu ditentukan |
| 4 | Waktu stok | Stok bertambah ketika RN Retur diposting. SR tidak melakukan mutasi stok. Setelah SR disetujui, RN Retur tidak dapat diedit atau dibatalkan. | Disetujui |
| 5 | Otorisasi | Hak akses dikelola melalui ACL modular; role dapat dibuat dan diatur pengguna. | Disetujui |
| 6 | Pembatalan/dependensi | Dokumen sumber tidak dapat dibatalkan ketika ada dokumen turunan Posted yang masih aktif; pembatalan dilakukan berurutan dengan audit. | Disetujui |
| 7 | CN setelah invoice lunas | CN boleh diterbitkan; saldo kredit dicatat terpisah dan invoice tetap lunas. | Disetujui |
| 8 | Perlakuan pajak CN | Formula existing dipakai sebagai baseline awal; formula final tetap menunggu validasi Finance/pajak. Komponen gross/DPP/PPN/PPh 22 disimpan terpisah. | Baseline disetujui; validasi pajak terbuka |
| 9 | Snapshot invoice per item | Implementasi saat ini tidak menyimpan item invoice terpisah. Lihat temuan §15.8 dan proposal §15.9. | Temuan terverifikasi; desain menunggu konfirmasi |
| 10 | Data lama | SR lama tetap historis tanpa RN Retur buatan; rekonsiliasi mencegah stok dihitung ulang. | Disetujui |

### 15.6 Keputusan: Credit Note ketika invoice sudah lunas

Credit Note adalah koreksi nilai penjualan yang mengurangi jumlah yang menjadi hak penjual; pelunasan invoice hanya berarti customer sudah membayar, bukan bahwa retur tidak lagi mengubah nilai penjualan. Karena itu proposalnya adalah **CN tetap dapat diterbitkan untuk invoice lunas**, dengan nilai mengikuti barang yang diterima dan rumus CN yang disepakati.

CN setelah invoice lunas tidak boleh mengurangi piutang terbuka di bawah nol. Sistem harus mencatatnya sebagai **saldo kredit customer**, bukan mengubah status invoice menjadi belum lunas atau memaksa saldo piutang negatif. Pengguna memilih saldo kredit; penggunaan saldo/refund otomatis berada di luar tahap awal.

Contoh: invoice sudah dibayar Rp10.000.000, lalu retur menghasilkan CN sah Rp1.000.000. Invoice tetap berstatus `Cair Lunas`; sistem menunjukkan CN Rp1.000.000 sebagai kredit/refund customer, bukan outstanding invoice negatif. Ini menjaga pemisahan antara status penagihan dan kewajiban akibat retur.

### 15.7 Baseline dan keputusan terbuka: pajak dan nilai Credit Note

Perhitungan invoice sekarang dilakukan per item dengan pembulatan dua desimal per baris: `CalculateInvoiceTax` menghitung gross, DPP, PPN, PPh 22, dan net per item lalu menjumlahkan hasilnya. Untuk WAPU, net yang tersimpan dihitung sebagai `DPP − PPh 22`; untuk Non-WAPU sebagai `DPP + PPN − PPh 22`. Ini adalah perilaku kode, bukan pernyataan bahwa formula pajak tersebut pasti benar untuk setiap jenis transaksi menurut regulasi.

Proposal konsep CN:

1. Dasar kuantitas adalah barang yang diterima RN Retur dan disahkan SR, terlepas dari kondisi baik/rusak; sesuai keputusan pengguna, kondisi tidak mengubah nilai retur.
2. Untuk tiap item retur, gunakan harga dan snapshot tarif/komponen invoice asal, bukan harga master produk terkini.
3. Hitung koreksi DPP dan PPN proporsional atas kuantitas yang diretur, dengan aturan pembulatan half-up dua desimal per baris mengikuti KT-2. Total CN yang mengurangi hak tagih harus memakai basis yang sama dengan model net invoice.
4. Perlakuan PPh 22 tidak disimpulkan otomatis dari aturan PPN. Finance/pajak harus menetapkan apakah PPh 22 atas transaksi asal juga dikoreksi melalui CN, dokumen pemotongan, atau proses lain, khususnya untuk WAPU.
5. Simpan komponen CN secara terpisah: gross, DPP, nominal PPN, dan nominal PPh 22, beserta snapshot tarif/formula yang digunakan; jangan hanya menyimpan satu total yang tidak dapat direkonsiliasi.

Untuk tahap awal gunakan formula invoice existing sebagai baseline teknis; keputusan ini bukan persetujuan bahwa formula tersebut benar secara pajak. Finance/pajak tetap harus memvalidasi formula final sebelum go-live. Penerbitan CN dilakukan secara opsional pada modul CN terpisah setelah SR disetujui dan invoice/faktur tersedia. Bila invoice/faktur belum tersedia, retur tetap dicatat melalui RN Retur dan SR, tetapi CN ditunda sampai invoice/faktur tersedia. Reissue tagihan WAPU/B2G disiapkan sebagai tahap lanjutan opsional. Referensi/status nota Coretax dicatat manual; penerbitan CN tahap awal tidak menunggu validasi Coretax.

**Batas riset:** IFRS 15 mendukung prinsip pengakuan retur/refund dan pemulihan barang, tetapi bukan dasar untuk menentukan prosedur pajak Indonesia. Sumber resmi pajak yang dicoba dalam penelusuran tidak dapat diakses/diambil dengan cukup untuk memverifikasi tata cara nota retur, faktur pajak, dan koreksi PPh 22. Proposal ini karena itu bukan nasihat pajak dan belum boleh diterapkan sebagai formula final.

### 15.8 Temuan kode: invoice tidak memiliki rincian item tersimpan

Skema `/home/dankurn/projects/sistem-pengadaan-go/migrations/0001_init_schema.sql` membuat `cdt.sales_invoices` dengan ringkasan header (SO, jenis pajak, gross, DPP, PPN, PPh 22, net, status). Tidak ditemukan tabel `sales_invoice_items` atau `invoice_items` di migrasi maupun alur aplikasi yang ditelusuri.

Saat invoice dibuat, kode mengambil item dari Sales Order dan menghitung pajak per item, tetapi hanya menyimpan jumlah total ke header invoice. Dengan demikian, data saat ini **tidak menyimpan snapshot harga dan pajak per item invoice**. Perubahan harga SO setelah penerbitan atau kebutuhan mengalokasikan CN per produk tidak dapat dijawab secara andal dari header saja.

### 15.9 Proposal: snapshot item invoice untuk CN

Sebelum CN berbasis invoice diterapkan, simpan rincian item invoice saat invoice diterbitkan: referensi `sales_order_item`, produk, qty yang ditagih, harga satuan, gross/subtotal, DPP, tarif dan nominal PPN, tarif dan nominal PPh 22, serta net per item. Nilai header invoice harus tetap konsisten dengan jumlah baris sesuai aturan pembulatan yang disepakati.

Snapshot tersebut menjadi sumber CN agar harga transaksi asal tidak berubah mengikuti SO atau Master Harga. Untuk invoice historis yang tidak punya rincian tersimpan, jangan merekonstruksi diam-diam dari harga saat ini; perlakukan sebagai data historis dan tetapkan proses koreksi manual/rekonsiliasi yang disetujui.

### 15.10 Riset dan rujukan

- IFRS 15, khususnya panduan hak retur (B20–B27) dan pertimbangan imbalan variabel/refund, adalah kerangka akuntansi umum; bukan regulasi pajak Indonesia.
- UU PPN Indonesia (UU 8/1983 beserta perubahan, termasuk UU 42/2009 dan UU 7/2021) perlu ditelaah versi konsolidasi yang berlaku untuk mekanisme retur BKP/nota retur dan pengurangan DPP/PPN.
- Perlakuan PPh 22 WAPU perlu diverifikasi terpisah berdasarkan jenis pemungut dan transaksi; jangan menganggap koreksi PPN otomatis menyelesaikan koreksi PPh 22.
- Sumber resmi BPK/DJP/JDIH yang dicoba saat riset ini tidak berhasil diakses melalui alat penelusuran. Konfirmasi aturan dan dokumen operasional kepada Finance/konsultan pajak sebelum formula CN ditetapkan.

### 15.11 Rencana perubahan setelah persetujuan

1. Finalisasi aturan CN, retur tanpa invoice, status/pembatalan dokumen, dan data historis; minta Finance/pajak memvalidasi formula sebelum go-live.
2. Rancang skema dan migrasi baru; inventarisasi data lama dan dampaknya sebelum menambah constraint.
3. Implementasikan RN Retur dengan audit, ACL server-side, transaksi stok, dan test pembatalan/konkurensi.
4. Pisahkan SR dan CN sebagai lifecycle/dokumen terpisah; CN opsional, komponen gross/DPP/PPN/PPh 22 tersimpan, saldo kredit tidak membuat outstanding negatif.
5. Gunakan formula invoice existing sebagai baseline awal dan snapshot formula/tarif; jangan menyebutnya formula pajak final.
6. Tahap berikutnya: reissue tagihan WAPU/B2G bila diperlukan, alokasi/pemakaian saldo kredit/refund, formula pajak bertipe di Master Pajak setelah disetujui, serta otomasi Coretax/SLA.
7. Rekonsiliasi data lama, dokumentasikan prosedur rilis, dan verifikasi alur end-to-end.

## 13. File yang akan berubah (setelah disetujui)

| File | Aksi |
|------|------|
| `docs/design-sales-return.md` | Existing design; perlu direvisi untuk pemisahan SR/CN dan alur RN Retur |
| `migrations/0012_sales_return.sql` | Sudah ada di worktree; status penerapan database belum diverifikasi. Jangan edit migrasi lama; desain baru perlu migrasi lanjutan |
| `internal/domain/sales_return.go` | Sudah ada di worktree; perlu gap analysis terhadap desain final |
| `internal/domain/sales.go` | Tambah `ReturnedQty` pada `SalesOrderItem` |
| `internal/repository/sales_return_repo.go` | Baru |
| `internal/service/sales_return_service.go` | Baru |
| `internal/repository/milestone5_repo.go` | Ubah query dashboard (kurangi credit note) |
| `internal/service/document_state.go` | Tambah `SalesReturnStatus`, status `Posted`/`Cancelled`, transisi |
| `internal/handler/sales_return_handler.go` | Baru (atau tambahkan ke sales_handler) |
| `cmd/server/main.go` | Daftarkan route SR, ganti placeholder |
| `web/templates/pages/sales_return.html` | Baru |
| `web/templates/pages/sales_return_form.html` | Baru |
| `web/templates/pages/sales_return_detail.html` | Baru |
| `web/static/js/app.js` | Tambah fungsi combobox SR (jika diperlukan) |
| `internal/service/sales_return_service_test.go` | Baru (test perilaku) |

## 14. Risiko & mitigasi

- **Race condition return melebihi sisa terkirim**: mitigasi dengan `FOR UPDATE` pada SO item + `warehouse_stocks` dalam satu transaksi, pola sama `CreateDeliveryNote`.
- **Deadlock**: urutan lock konsisten `ORDER BY product_id` (pola `stock_lock.go`).
- **Invoice diubah secara tidak sengaja**: credit note adalah tabel terpisah, invoice lama tidak disentuh.
- **Pengurangan delivered_qty berlebihan**: validasi `delivered_qty − returned_qty ≥ qty return` sebelum insert.

---
Setuju untuk melanjutkan ke implementasi? Harap konfirmasi dan jawab pertanyaan di §12 terlebih dahulu.