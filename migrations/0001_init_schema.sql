-- 0001_init_schema.sql
-- Initial schema for SISTEM INFORMASI PENGADAAN BARANG in schema cdt.

CREATE SCHEMA IF NOT EXISTS cdt;

CREATE TABLE IF NOT EXISTS cdt.document_sequences (
    prefix      VARCHAR(10) NOT NULL,
    period_key  VARCHAR(8)  NOT NULL,
    last_serial INTEGER     NOT NULL DEFAULT 0,
    updated_at  TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    PRIMARY KEY (prefix, period_key)
);

-- ============================================================================
-- Auth & ACL
-- ============================================================================

CREATE TABLE IF NOT EXISTS cdt.roles (
    id          BIGSERIAL PRIMARY KEY,
    code        VARCHAR(50)  NOT NULL UNIQUE,
    name        VARCHAR(100) NOT NULL,
    description TEXT         NOT NULL DEFAULT '',
    is_active   BOOLEAN      NOT NULL DEFAULT TRUE,
    created_at  TIMESTAMPTZ  NOT NULL DEFAULT NOW(),
    updated_at  TIMESTAMPTZ  NOT NULL DEFAULT NOW(),
    created_by  BIGINT,
    updated_by  BIGINT
);

CREATE TABLE IF NOT EXISTS cdt.users (
    id            BIGSERIAL PRIMARY KEY,
    username      VARCHAR(64)  NOT NULL UNIQUE,
    password_hash TEXT         NOT NULL,
    full_name     VARCHAR(150) NOT NULL DEFAULT '',
    email         VARCHAR(150) NOT NULL DEFAULT '',
    phone         VARCHAR(50)  NOT NULL DEFAULT '',
    bio_title     VARCHAR(150) NOT NULL DEFAULT '',
    role_id       BIGINT       NOT NULL REFERENCES cdt.roles(id),
    is_active     BOOLEAN      NOT NULL DEFAULT TRUE,
    created_at    TIMESTAMPTZ  NOT NULL DEFAULT NOW(),
    updated_at    TIMESTAMPTZ  NOT NULL DEFAULT NOW(),
    created_by    BIGINT,
    updated_by    BIGINT
);

CREATE TABLE IF NOT EXISTS cdt.sessions (
    id         BIGSERIAL PRIMARY KEY,
    token_hash VARCHAR(64) NOT NULL UNIQUE,
    user_id    BIGINT      NOT NULL REFERENCES cdt.users(id) ON DELETE CASCADE,
    expires_at TIMESTAMPTZ NOT NULL,
    created_at TIMESTAMPTZ NOT NULL DEFAULT NOW()
);

CREATE INDEX IF NOT EXISTS idx_sessions_user_id ON cdt.sessions(user_id);
CREATE INDEX IF NOT EXISTS idx_sessions_expires_at ON cdt.sessions(expires_at);

CREATE TABLE IF NOT EXISTS cdt.modules (
    code       VARCHAR(64) PRIMARY KEY,
    name       VARCHAR(100) NOT NULL,
    menu_group VARCHAR(64)  NOT NULL,
    sort_order INTEGER      NOT NULL DEFAULT 0
);

CREATE TABLE IF NOT EXISTS cdt.role_permissions (
    role_id     BIGINT      NOT NULL REFERENCES cdt.roles(id) ON DELETE CASCADE,
    module_code VARCHAR(64) NOT NULL REFERENCES cdt.modules(code) ON DELETE CASCADE,
    can_create  BOOLEAN     NOT NULL DEFAULT FALSE,
    can_read    BOOLEAN     NOT NULL DEFAULT FALSE,
    can_update  BOOLEAN     NOT NULL DEFAULT FALSE,
    can_cancel  BOOLEAN     NOT NULL DEFAULT FALSE,
    can_delete  BOOLEAN     NOT NULL DEFAULT FALSE,
    PRIMARY KEY (role_id, module_code)
);

CREATE TABLE IF NOT EXISTS cdt.user_permission_overrides (
    user_id     BIGINT      NOT NULL REFERENCES cdt.users(id) ON DELETE CASCADE,
    module_code VARCHAR(64) NOT NULL REFERENCES cdt.modules(code) ON DELETE CASCADE,
    can_create  BOOLEAN,
    can_read    BOOLEAN,
    can_update  BOOLEAN,
    can_cancel  BOOLEAN,
    can_delete  BOOLEAN,
    PRIMARY KEY (user_id, module_code)
);

-- ============================================================================
-- Master Data
-- ============================================================================

CREATE TABLE IF NOT EXISTS cdt.companies (
    id                BIGSERIAL PRIMARY KEY,
    name              VARCHAR(200) NOT NULL,
    address           TEXT         NOT NULL DEFAULT '',
    phone             VARCHAR(50)  NOT NULL DEFAULT '',
    email             VARCHAR(150) NOT NULL DEFAULT '',
    npwp              VARCHAR(50)  NOT NULL DEFAULT '',
    director_name     VARCHAR(150) NOT NULL DEFAULT '',
    director_title    VARCHAR(100) NOT NULL DEFAULT '',
    bank_name         VARCHAR(100) NOT NULL DEFAULT '',
    bank_account_no   VARCHAR(100) NOT NULL DEFAULT '',
    bank_account_name VARCHAR(150) NOT NULL DEFAULT '',
    legal_notes       TEXT         NOT NULL DEFAULT '',
    created_at        TIMESTAMPTZ  NOT NULL DEFAULT NOW(),
    updated_at        TIMESTAMPTZ  NOT NULL DEFAULT NOW(),
    created_by        BIGINT,
    updated_by        BIGINT
);

CREATE TABLE IF NOT EXISTS cdt.vendors (
    id          BIGSERIAL PRIMARY KEY,
    vendor_code VARCHAR(32)  NOT NULL UNIQUE,
    name        VARCHAR(200) NOT NULL,
    address     TEXT         NOT NULL DEFAULT '',
    pic         VARCHAR(150) NOT NULL DEFAULT '',
    phone       VARCHAR(50)  NOT NULL DEFAULT '',
    mobile      VARCHAR(50)  NOT NULL DEFAULT '',
    email       VARCHAR(150) NOT NULL DEFAULT '',
    notes       TEXT         NOT NULL DEFAULT '',
    is_active   BOOLEAN      NOT NULL DEFAULT TRUE,
    created_at  TIMESTAMPTZ  NOT NULL DEFAULT NOW(),
    updated_at  TIMESTAMPTZ  NOT NULL DEFAULT NOW(),
    created_by  BIGINT,
    updated_by  BIGINT
);

CREATE TABLE IF NOT EXISTS cdt.customers (
    id            BIGSERIAL PRIMARY KEY,
    customer_code VARCHAR(32)  NOT NULL UNIQUE,
    name          VARCHAR(200) NOT NULL,
    address       TEXT         NOT NULL DEFAULT '',
    pic           VARCHAR(150) NOT NULL DEFAULT '',
    phone         VARCHAR(50)  NOT NULL DEFAULT '',
    mobile        VARCHAR(50)  NOT NULL DEFAULT '',
    email         VARCHAR(150) NOT NULL DEFAULT '',
    notes         TEXT         NOT NULL DEFAULT '',
    is_active     BOOLEAN      NOT NULL DEFAULT TRUE,
    created_at    TIMESTAMPTZ  NOT NULL DEFAULT NOW(),
    updated_at    TIMESTAMPTZ  NOT NULL DEFAULT NOW(),
    created_by    BIGINT,
    updated_by    BIGINT
);

CREATE TABLE IF NOT EXISTS cdt.products (
    id           BIGSERIAL PRIMARY KEY,
    product_code VARCHAR(32)  NOT NULL UNIQUE,
    name         VARCHAR(200) NOT NULL,
    vendor_id    BIGINT       NOT NULL REFERENCES cdt.vendors(id),
    category     VARCHAR(100) NOT NULL DEFAULT '',
    unit         VARCHAR(50)  NOT NULL DEFAULT '',
    is_active    BOOLEAN      NOT NULL DEFAULT TRUE,
    created_at   TIMESTAMPTZ  NOT NULL DEFAULT NOW(),
    updated_at   TIMESTAMPTZ  NOT NULL DEFAULT NOW(),
    created_by   BIGINT,
    updated_by   BIGINT
);

CREATE TABLE IF NOT EXISTS cdt.product_prices (
    id             BIGSERIAL PRIMARY KEY,
    product_id     BIGINT        NOT NULL UNIQUE REFERENCES cdt.products(id) ON DELETE CASCADE,
    buy_price      NUMERIC(15,2) NOT NULL DEFAULT 0 CHECK (buy_price >= 0),
    margin_percent NUMERIC(6,2)  NOT NULL DEFAULT 0 CHECK (margin_percent >= 0),
    sell_price     NUMERIC(15,2) NOT NULL DEFAULT 0 CHECK (sell_price >= 0),
    created_at     TIMESTAMPTZ   NOT NULL DEFAULT NOW(),
    updated_at     TIMESTAMPTZ   NOT NULL DEFAULT NOW(),
    created_by     BIGINT,
    updated_by     BIGINT
);

-- ============================================================================
-- Warehouse Stock & Audit Trail
-- ============================================================================

CREATE TABLE IF NOT EXISTS cdt.warehouse_stocks (
    product_id    BIGINT      PRIMARY KEY REFERENCES cdt.products(id) ON DELETE CASCADE,
    good_qty      INTEGER     NOT NULL DEFAULT 0 CHECK (good_qty >= 0),
    defective_qty INTEGER     NOT NULL DEFAULT 0 CHECK (defective_qty >= 0),
    reserved_qty  INTEGER     NOT NULL DEFAULT 0 CHECK (reserved_qty >= 0),
    updated_at    TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    CONSTRAINT chk_reserved_lte_good CHECK (reserved_qty <= good_qty)
);

CREATE TABLE IF NOT EXISTS cdt.stock_movements (
    id              BIGSERIAL PRIMARY KEY,
    product_id      BIGINT      NOT NULL REFERENCES cdt.products(id),
    ref_type        VARCHAR(20) NOT NULL,
    ref_id          BIGINT      NOT NULL,
    good_delta      INTEGER     NOT NULL DEFAULT 0,
    defective_delta INTEGER     NOT NULL DEFAULT 0,
    reserved_delta  INTEGER     NOT NULL DEFAULT 0,
    notes           TEXT        NOT NULL DEFAULT '',
    created_at      TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    created_by      BIGINT
);

CREATE INDEX IF NOT EXISTS idx_stock_movements_product_id ON cdt.stock_movements(product_id);

-- ============================================================================
-- Sales Orders (created before purchase_orders due to SO_LINKED FK)
-- ============================================================================

CREATE TABLE IF NOT EXISTS cdt.sales_orders (
    id              BIGSERIAL PRIMARY KEY,
    so_number       VARCHAR(32)   NOT NULL UNIQUE,
    so_date         DATE          NOT NULL,
    customer_id     BIGINT        NOT NULL REFERENCES cdt.customers(id),
    delivery_status VARCHAR(32)   NOT NULL DEFAULT 'Open' CHECK (delivery_status IN ('Open', 'Partial Delivered', 'Delivered')),
    gross_total     NUMERIC(15,2) NOT NULL DEFAULT 0,
    status          VARCHAR(32)   NOT NULL DEFAULT 'Active' CHECK (status IN ('Active', 'Cancelled')),
    cancel_reason   TEXT          NOT NULL DEFAULT '',
    notes           TEXT          NOT NULL DEFAULT '',
    created_at      TIMESTAMPTZ   NOT NULL DEFAULT NOW(),
    updated_at      TIMESTAMPTZ   NOT NULL DEFAULT NOW(),
    created_by      BIGINT,
    updated_by      BIGINT
);

CREATE TABLE IF NOT EXISTS cdt.sales_order_items (
    id            BIGSERIAL PRIMARY KEY,
    so_id         BIGINT        NOT NULL REFERENCES cdt.sales_orders(id) ON DELETE CASCADE,
    product_id    BIGINT        NOT NULL REFERENCES cdt.products(id),
    qty           INTEGER       NOT NULL CHECK (qty > 0),
    delivered_qty INTEGER       NOT NULL DEFAULT 0 CHECK (delivered_qty >= 0 AND delivered_qty <= qty),
    unit_price    NUMERIC(15,2) NOT NULL CHECK (unit_price >= 0),
    subtotal      NUMERIC(15,2) NOT NULL CHECK (subtotal >= 0),
    UNIQUE (so_id, product_id)
);

-- ============================================================================
-- Purchasing (Purchase Orders & Receive Notes)
-- ============================================================================

CREATE TABLE IF NOT EXISTS cdt.purchase_orders (
    id              BIGSERIAL PRIMARY KEY,
    po_number       VARCHAR(32)   NOT NULL UNIQUE,
    po_date         DATE          NOT NULL,
    po_type         VARCHAR(32)   NOT NULL CHECK (po_type IN ('SO_LINKED', 'STOCK_INVENTORY')),
    so_id           BIGINT        REFERENCES cdt.sales_orders(id),
    vendor_id       BIGINT        NOT NULL REFERENCES cdt.vendors(id),
    approval_status VARCHAR(32)   NOT NULL DEFAULT 'Pending' CHECK (approval_status IN ('Pending', 'Approved', 'Rejected', 'Cancelled')),
    receipt_status  VARCHAR(32)   NOT NULL DEFAULT 'Open' CHECK (receipt_status IN ('Open', 'Partial', 'Completed')),
    total_amount    NUMERIC(15,2) NOT NULL DEFAULT 0,
    approved_by     BIGINT,
    approved_at     TIMESTAMPTZ,
    cancel_reason   TEXT          NOT NULL DEFAULT '',
    notes           TEXT          NOT NULL DEFAULT '',
    created_at      TIMESTAMPTZ   NOT NULL DEFAULT NOW(),
    updated_at      TIMESTAMPTZ   NOT NULL DEFAULT NOW(),
    created_by      BIGINT,
    updated_by      BIGINT
);

CREATE TABLE IF NOT EXISTS cdt.purchase_order_items (
    id                     BIGSERIAL PRIMARY KEY,
    po_id                  BIGINT        NOT NULL REFERENCES cdt.purchase_orders(id) ON DELETE CASCADE,
    product_id             BIGINT        NOT NULL REFERENCES cdt.products(id),
    qty                    INTEGER       NOT NULL CHECK (qty > 0),
    received_good_qty      INTEGER       NOT NULL DEFAULT 0 CHECK (received_good_qty >= 0),
    received_defective_qty INTEGER       NOT NULL DEFAULT 0 CHECK (received_defective_qty >= 0),
    unit_buy_price         NUMERIC(15,2) NOT NULL CHECK (unit_buy_price >= 0),
    subtotal               NUMERIC(15,2) NOT NULL CHECK (subtotal >= 0),
    UNIQUE (po_id, product_id)
);

CREATE TABLE IF NOT EXISTS cdt.receive_notes (
    id           BIGSERIAL PRIMARY KEY,
    rn_number    VARCHAR(32) NOT NULL UNIQUE,
    rn_date      DATE        NOT NULL,
    po_id        BIGINT      NOT NULL REFERENCES cdt.purchase_orders(id),
    status       VARCHAR(32) NOT NULL DEFAULT 'Posted' CHECK (status IN ('Posted', 'Cancelled')),
    cancel_reason TEXT       NOT NULL DEFAULT '',
    notes        TEXT        NOT NULL DEFAULT '',
    created_at   TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    updated_at   TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    created_by   BIGINT,
    updated_by   BIGINT
);

CREATE TABLE IF NOT EXISTS cdt.receive_note_items (
    id            BIGSERIAL PRIMARY KEY,
    rn_id         BIGINT  NOT NULL REFERENCES cdt.receive_notes(id) ON DELETE CASCADE,
    po_item_id    BIGINT  NOT NULL REFERENCES cdt.purchase_order_items(id),
    product_id    BIGINT  NOT NULL REFERENCES cdt.products(id),
    good_qty      INTEGER NOT NULL DEFAULT 0 CHECK (good_qty >= 0),
    defective_qty INTEGER NOT NULL DEFAULT 0 CHECK (defective_qty >= 0)
);

-- ============================================================================
-- Delivery Notes & Sales Invoices
-- ============================================================================

CREATE TABLE IF NOT EXISTS cdt.delivery_notes (
    id           BIGSERIAL PRIMARY KEY,
    dn_number    VARCHAR(32) NOT NULL UNIQUE,
    dn_date      DATE        NOT NULL,
    so_id        BIGINT      NOT NULL REFERENCES cdt.sales_orders(id),
    status       VARCHAR(32) NOT NULL DEFAULT 'On Delivery' CHECK (status IN ('On Delivery', 'Delivered', 'Cancelled')),
    delivered_at TIMESTAMPTZ,
    cancel_reason TEXT       NOT NULL DEFAULT '',
    notes        TEXT        NOT NULL DEFAULT '',
    created_at   TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    updated_at   TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    created_by   BIGINT,
    updated_by   BIGINT
);

CREATE TABLE IF NOT EXISTS cdt.delivery_note_items (
    id         BIGSERIAL PRIMARY KEY,
    dn_id      BIGINT  NOT NULL REFERENCES cdt.delivery_notes(id) ON DELETE CASCADE,
    so_item_id BIGINT  NOT NULL REFERENCES cdt.sales_order_items(id),
    product_id BIGINT  NOT NULL REFERENCES cdt.products(id),
    qty        INTEGER NOT NULL CHECK (qty > 0)
);

CREATE TABLE IF NOT EXISTS cdt.sales_invoices (
    id             BIGSERIAL PRIMARY KEY,
    invoice_number VARCHAR(32)   NOT NULL UNIQUE,
    invoice_date   DATE          NOT NULL,
    so_id          BIGINT        NOT NULL UNIQUE REFERENCES cdt.sales_orders(id),
    tax_type       VARCHAR(20)   NOT NULL CHECK (tax_type IN ('WAPU', 'NON_WAPU')),
    gross_amount   NUMERIC(15,2) NOT NULL DEFAULT 0 CHECK (gross_amount >= 0),
    dpp            NUMERIC(15,2) NOT NULL DEFAULT 0 CHECK (dpp >= 0),
    ppn_amount     NUMERIC(15,2) NOT NULL DEFAULT 0 CHECK (ppn_amount >= 0),
    pph22_amount   NUMERIC(15,2) NOT NULL DEFAULT 0 CHECK (pph22_amount >= 0),
    net_amount     NUMERIC(15,2) NOT NULL DEFAULT 0 CHECK (net_amount >= 0),
    payment_status VARCHAR(32)   NOT NULL DEFAULT 'Menunggu SP2D' CHECK (payment_status IN ('Menunggu SP2D', 'Cair Lunas')),
    paid_at        TIMESTAMPTZ,
    notes          TEXT          NOT NULL DEFAULT '',
    created_at     TIMESTAMPTZ   NOT NULL DEFAULT NOW(),
    updated_at     TIMESTAMPTZ   NOT NULL DEFAULT NOW(),
    created_by     BIGINT,
    updated_by     BIGINT
);

-- ============================================================================
-- Seed Modules & Base Roles
-- ============================================================================

INSERT INTO cdt.modules (code, name, menu_group, sort_order) VALUES
    ('dashboard_penjualan', 'Dashboard Penjualan', 'Dashboard', 10),
    ('sales_order', 'Sales Order', 'Sales', 20),
    ('sales_return', 'Sales Return', 'Sales', 21),
    ('sales_invoice', 'Sales Invoice', 'Sales', 22),
    ('purchase_order', 'Purchase Order', 'Purchasing', 30),
    ('purchase_return', 'Purchase Return', 'Purchasing', 31),
    ('receive_note', 'Penerimaan (Receive Note)', 'Warehouse', 40),
    ('delivery_note', 'Pengiriman (Delivery Note)', 'Warehouse', 41),
    ('warehouse_stock', 'Stock Gudang', 'Warehouse', 42),
    ('master_product', 'Master Produk', 'Master Data', 50),
    ('master_price', 'Master Harga', 'Master Data', 51),
    ('master_customer', 'Master Customer', 'Master Data', 52),
    ('master_vendor', 'Master Vendor', 'Master Data', 53),
    ('master_company', 'Master Perusahaan', 'Master Data', 54),
    ('master_user', 'Master User (ACL)', 'Administration', 60)
ON CONFLICT (code) DO UPDATE SET
    name = EXCLUDED.name,
    menu_group = EXCLUDED.menu_group,
    sort_order = EXCLUDED.sort_order;

INSERT INTO cdt.roles (code, name, description) VALUES
    ('SUPERADMIN', 'Super Administrator', 'Full access to all modules including Master User (ACL)'),
    ('ADMIN', 'Administrator', 'Operational administration across modules'),
    ('SALES', 'Sales Staff', 'Manage Sales Orders, Sales Invoices, and Customer data'),
    ('PURCHASING', 'Purchasing Staff', 'Manage Purchase Orders and Vendor/Product data'),
    ('WAREHOUSE', 'Warehouse Staff', 'Manage Receive Notes, Delivery Notes, and Warehouse Stock')
ON CONFLICT (code) DO NOTHING;

-- Grant full permissions to SUPERADMIN role on all modules
INSERT INTO cdt.role_permissions (role_id, module_code, can_create, can_read, can_update, can_cancel, can_delete)
SELECT r.id, m.code, TRUE, TRUE, TRUE, TRUE, TRUE
FROM cdt.roles r
CROSS JOIN cdt.modules m
WHERE r.code = 'SUPERADMIN'
ON CONFLICT (role_id, module_code) DO UPDATE SET
    can_create = TRUE,
    can_read   = TRUE,
    can_update = TRUE,
    can_cancel = TRUE,
    can_delete = TRUE;
