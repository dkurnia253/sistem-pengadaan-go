# Project Guidelines: Procurement Information System (Go + PostgreSQL/Supabase)

## Overview
We are migrating and refactoring **SISTEM INFORMASI PENGADAAN BARANG** from Google Apps Script / Google Sheets into a modular **Go (Golang)** backend and web frontend backed by **PostgreSQL on Supabase**.
Always read existing files (`go.mod`, `.env`, `.env.example`, directory layout, and existing source files) before writing or modifying code. Never expose secrets, passwords, connection strings, or `.env` values in logs, error responses, or chat output.

## Language & Communication
- Write code comments, identifiers, logs, and technical docs clearly and consistently.
- Respond to the user in clear Indonesian unless asked otherwise.
- Propose architecture, database schema, and milestone plans first; wait for user confirmation before executing large code generation or database migrations.

# Active Agent Skills
Skills provide specialized procedures. Load the corresponding `SKILL.md` only when working on a matching task:
- **Backend Go Standards** (`backend-go`): Production-grade Go patterns, HTTP standard library routing, context propagation, and error handling.
  Reference: `.agents/skills/backend-go/SKILL.md`
- **Clean Code Skill** (`clean-code`): Kode terstruktur rapi agar AI tidak bingung dan tidak merusak fitur lama saat fitur bertambah.
  Reference: `.agents/skills/clean-code/SKILL.md`
- **Database SQL & Postgres** (`database-sql`): PostgreSQL query patterns, index optimization, JSONB hygiene, and safe migrations.
  Reference: `.agents/skills/database-sql/SKILL.md`
- **Skill Responsive Desain** (`responsive-design`): Tampilan otomatis rapi di HP, tablet, dan laptop tanpa overflow atau tombol kekecilan.
  Reference: `.agents/skills/responsive-design/SKILL.md`
- **Ponytail Builder** (`ponytail`): Pengembangan aplikasi web dinamis dan interaktif ringan menggunakan Ponytail (reactivity, DOM binding, dan state lokal) tanpa kompleksitas framework berat.
  Reference: `.agents/skills/ponytail/SKILL.md`
- **Ponytail Audit** (`ponytail-audit`): Pemeriksaan kualitas, kepatuhan pola, potensi memory leak, dan performa kode Ponytail pada komponen antarmuka.
  Reference: `.agents/skills/ponytail-audit/SKILL.md`
- **Frontend Tailwind v4** (`frontend-tailwind`): Modern UI layout, theme switching, and responsive styling guidelines with Tailwind CSS v4.
  Reference: `.agents/skills/frontend-tailwind/SKILL.md`
- **Apple Design Review** (`apple-design`): Audit dan perbaikan antarmuka berdasarkan Apple HIG, meliputi aksesibilitas, konvensi platform, dark mode, dan Liquid Glass, dengan saran perbaikan sesuai framework yang dipakai.
  Reference: `.agents/skills/apple-design/SKILL.md`

## Timezone & Auto-Numbering Rules
- Always use `Asia/Jakarta` (`WIB`, `UTC+07:00`) for business dates and document numbering dates.
- Generate document and master numbers inside PostgreSQL transactions using row-level locking (`SELECT ... FOR UPDATE`) and sequence/max-value calculation (`max + 1`) to prevent race conditions and duplicates.

### Transaction Document Numbering (`<MODULE><YYYYMMDD><SERIAL>`)
- **Sales Order:** `SO<YYYYMMDD><4-digit serial>` (e.g., `SO202611220001`)
- **Sales Return:** `SR<YYYYMMDD><4-digit serial>` (e.g., `SR202611220022`)
- **Sales Invoice:** `INV<YYYYMMDD><3-digit serial>` (e.g., `INV20261122003`)
- **Purchase Order:** `PO<YYYYMMDD><4-digit serial>` (e.g., `PO202611210005`)
- **Purchase Return:** `PR<YYYYMMDD><4-digit serial>` (e.g., `PR202611220021`)
- **Receive Note (Warehouse Receiving):** `RN<YYYYMMDD><4-digit serial>` (e.g., `RN202611220002`)
- **Delivery Note (Warehouse Shipping):** `DN<YYYYMMDD><4-digit serial>` (e.g., `DN202611220001`)

### Master Data Numbering (`<PREFIX><YYYY><4-digit serial>`)
- **Master Product:** `PRD<YYYY><4-digit serial>` (e.g., `PRD20260001`)
- **Master Customer:** `CUS<YYYY><4-digit serial>` (e.g., `CUS20260001`)
- **Master Vendor:** `VND<YYYY><4-digit serial>` (e.g., `VND20260001`)

## Menu & Module Structure
1. **Dashboard Penjualan:** Sales contract KPIs, invoiced totals, settled (`Cair Lunas`) totals, pending (`Menunggu SP2D`) counts, monthly sales trend, billing status summary, and an executive comparison of approved PO costs against invoice gross/net amounts and margins. Dashboard metrics, charts, and tables honor an optional inclusive `start_date` / `end_date` filter interpreted in `Asia/Jakarta`.
2. **Sales** (sub-menus):
   - **Sales Order:** Create/edit SO, minimum date today (`WIB`), select Master Customer & Master Product, pull selling price from Master Harga, prevent duplicate items per SO, calculate subtotals & gross contract total, track delivery status (`Open`, `Partial Delivered`, `Delivered`).
   - **Sales Return:** Placeholder screen/route marked **Under Development**, registered in ACL permissions.
   - **Sales Invoice:** Issue invoice for fully delivered SOs, support **WAPU** and **Non-WAPU** tax calculations (`DPP`, `PPN 11%`, `PPh 22 1.5%`, `Net Cair`), block duplicate invoices per SO, and update payment status (`Menunggu SP2D` / `Cair Lunas`).
3. **Purchasing** (sub-menus):
   - **Purchase Order:** Create/edit PO (linked to SO or `STOCK-INVENTORY`), pull buy price from Master Harga, approval/rejection workflow, and cancellation with mandatory reason.
   - **Purchase Return:** Placeholder screen/route marked **Under Development**, registered in ACL permissions.
4. **Warehouse** (sub-menus):
   - **Penerimaan (Receive Note):** Reference `Approved` POs, record good stock (`+Stock Baik`) and defective stock (`+Stock Rusak`, excluded from sellable stock), update PO receipt status (`Open`, `Partial`, `Completed`), and allow cancellation with mandatory reason and available stock check.
   - **Pengiriman (Delivery Note):** Reference SO, validate `Stock Available` (`Stock Baik - Stock Reserve`) and remaining SO quantity, reserve stock (`Stock Reserve`) while `On Delivery`, deduct `Stock Baik` & release `Stock Reserve` & increment `Qty Terkirim` upon `Delivered`, and allow cancellation of `Delivered` DN (prior to invoicing) to restore stock and reopen SO.
   - **Stock Gudang:** Inventory list showing `Kode Produk`, `Nama Produk`, `Vendor`, `Stock Baik`, `Stock Rusak`, `Stock Reserve`, and `Stock Available` (`Stock Baik - Stock Reserve`).
5. **Master Data** (sub-menus):
   - **Master Produk:** Auto `Kode Produk` (`PRDyyyy0001`), `Nama Produk`, `Kode Vendor`, `Nama Vendor`, category, unit.
   - **Master Harga:** `Kode Produk` (from Master Produk), `Nama Produk` (from Master Produk), `Kode Vendor`, `Nama Vendor`, `Harga Beli`, `Margin Vendor (%)`, and auto-calculated `Harga Jual = Harga Beli + (Harga Beli * Margin Vendor / 100)`.
   - **Master Customer:** Auto `Kode Customer` (`CUSyyyy0001`), `Nama Customer`, `Alamat`, `PIC`, `No. Telp`, `No. HP`, `Email`, notes.
   - **Master Vendor:** Auto `Kode Vendor` (`VNDyyyy0001`), `Nama Vendor`, `Alamat`, `PIC`, `No. Telp`, `No. HP`, `Email`, notes.
   - **Master Perusahaan:** Company profile (`Nama Perusahaan`, `Alamat`, `No. Telp`, `Email`, `NPWP`, director/signatory info, legal/bank info), plus a locally stored JPG/PNG logo (maximum 2 MB) served from `/uploads/company/`.
   - **Master Pajak:** Configurable PPN/PPh 22 rates with effective date and one active tax configuration. Every sales invoice snapshots the active PPN and PPh 22 rates at issuance, so later tax regulation changes do not alter historical invoice calculations.
6. **Administration — Master User and Master Role (ACL):** Master User remains accessible **only** to `SUPERADMIN`. Master Role manages role names/descriptions and activation; role codes are immutable after creation, `SUPERADMIN` cannot be deactivated, and a role assigned to an active user cannot be deactivated. Role Permissions manages granular actions (`create`, `read`, `update`, `cancel`, `delete`) by role, while Master User retains per-user module overrides. `DIREKTUR` and `MANAGER` start with read-only access across registered business modules; only authorized users with `master_role` ACL permissions can manage roles and role permissions.
7. **User Profile:** Accessible to any authenticated user to view active role and update `Username` (login name), `Password` (verified against current password, hashed with `bcrypt`), and bio data (`Nama Lengkap`, email, phone, bio/title).

## Security & Engineering Standards
- Hash passwords with `bcrypt`; use secure session tokens/cookies (`HttpOnly`, `SameSite`). Seed an initial `SUPERADMIN` account safely from environment variables (or documented bootstrap config).
- Always use parameterized SQL queries (`$1`, `$2`, ...); never concatenate user input into SQL strings.
- Run migration `0007_dashboard_filters_company_logo_master_roles.sql` before using the logo column or Master Role menu. The server stores uploaded logo files under the local `uploads/company/` directory; deployers must provide write access and persistent storage for that directory.
- Keep layers clean and modular (`config`, `db`/`migrations`, `domain`/`model`, `repository`, `service`, `handler`/`middleware`, and frontend assets).
- Keep changes focused, well-structured, and easy to verify at each milestone.
