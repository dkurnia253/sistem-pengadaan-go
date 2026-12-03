-- 0012_sales_return.sql
-- Sales Return (SR) and Credit Note

ALTER TABLE cdt.sales_order_items
    ADD COLUMN IF NOT EXISTS returned_qty INTEGER NOT NULL DEFAULT 0 CHECK (returned_qty >= 0);

CREATE TABLE IF NOT EXISTS cdt.sales_returns (
    id            BIGSERIAL PRIMARY KEY,
    sr_number     VARCHAR(32) NOT NULL UNIQUE,
    sr_date       DATE        NOT NULL,
    so_id         BIGINT      NOT NULL REFERENCES cdt.sales_orders(id),
    dn_id         BIGINT      REFERENCES cdt.delivery_notes(id),
    status        VARCHAR(32) NOT NULL DEFAULT 'Posted' CHECK (status IN ('Posted', 'Cancelled')),
    cancel_reason TEXT        NOT NULL DEFAULT '',
    notes         TEXT        NOT NULL DEFAULT '',
    created_at    TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    updated_at    TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    created_by    BIGINT,
    updated_by    BIGINT
);

CREATE INDEX IF NOT EXISTS idx_sales_returns_so_id ON cdt.sales_returns(so_id);
CREATE INDEX IF NOT EXISTS idx_sales_returns_status ON cdt.sales_returns(status);
CREATE INDEX IF NOT EXISTS idx_sales_returns_sr_date ON cdt.sales_returns(sr_date DESC);

CREATE TABLE IF NOT EXISTS cdt.sales_return_items (
    id            BIGSERIAL PRIMARY KEY,
    sr_id         BIGINT        NOT NULL REFERENCES cdt.sales_returns(id) ON DELETE CASCADE,
    so_item_id    BIGINT        NOT NULL REFERENCES cdt.sales_order_items(id),
    product_id    BIGINT        NOT NULL REFERENCES cdt.products(id),
    qty           INTEGER       NOT NULL CHECK (qty > 0),
    good_qty      INTEGER       NOT NULL DEFAULT 0 CHECK (good_qty >= 0),
    defective_qty INTEGER       NOT NULL DEFAULT 0 CHECK (defective_qty >= 0),
    unit_price    NUMERIC(15,2) NOT NULL CHECK (unit_price >= 0),
    subtotal      NUMERIC(15,2) NOT NULL CHECK (subtotal >= 0),
    reason        TEXT          NOT NULL DEFAULT '',
    UNIQUE (sr_id, so_item_id)
);

CREATE INDEX IF NOT EXISTS idx_sales_return_items_sr_id ON cdt.sales_return_items(sr_id);
CREATE INDEX IF NOT EXISTS idx_sales_return_items_so_item_id ON cdt.sales_return_items(so_item_id);

CREATE TABLE IF NOT EXISTS cdt.credit_notes (
    id                 BIGSERIAL PRIMARY KEY,
    credit_note_number VARCHAR(32)   NOT NULL UNIQUE,
    credit_note_date   DATE          NOT NULL,
    invoice_id         BIGINT        NOT NULL REFERENCES cdt.sales_invoices(id),
    sr_id              BIGINT        REFERENCES cdt.sales_returns(id),
    amount             NUMERIC(15,2) NOT NULL CHECK (amount >= 0),
    status             VARCHAR(32)   NOT NULL DEFAULT 'Posted' CHECK (status IN ('Posted', 'Cancelled')),
    reason             TEXT          NOT NULL DEFAULT '',
    notes              TEXT          NOT NULL DEFAULT '',
    created_at         TIMESTAMPTZ   NOT NULL DEFAULT NOW(),
    updated_at         TIMESTAMPTZ   NOT NULL DEFAULT NOW(),
    created_by         BIGINT,
    updated_by         BIGINT
);

CREATE INDEX IF NOT EXISTS idx_credit_notes_invoice_id ON cdt.credit_notes(invoice_id);
CREATE INDEX IF NOT EXISTS idx_credit_notes_sr_id ON cdt.credit_notes(sr_id);
CREATE INDEX IF NOT EXISTS idx_credit_notes_status ON cdt.credit_notes(status);

INSERT INTO cdt.doc_counter (doc_type, period_key, last_value)
VALUES ('SR', '19700101', 0), ('CN', '19700101', 0)
ON CONFLICT (doc_type, period_key) DO NOTHING;
