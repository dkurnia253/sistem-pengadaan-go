CREATE TABLE IF NOT EXISTS cdt.tax_settings (
    id               BIGSERIAL PRIMARY KEY,
    ppn_rate         NUMERIC(6,2) NOT NULL CHECK (ppn_rate >= 0),
    pph22_rate       NUMERIC(6,2) NOT NULL CHECK (pph22_rate >= 0),
    effective_date   DATE NOT NULL,
    description      TEXT NOT NULL DEFAULT '',
    is_active        BOOLEAN NOT NULL DEFAULT FALSE,
    created_at       TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    updated_at       TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    created_by       BIGINT,
    updated_by       BIGINT
);

CREATE UNIQUE INDEX IF NOT EXISTS uq_tax_settings_one_active
    ON cdt.tax_settings (is_active)
    WHERE is_active = TRUE;

INSERT INTO cdt.tax_settings
    (ppn_rate, pph22_rate, effective_date, description, is_active)
SELECT 11.00, 1.50, CURRENT_DATE,
       'Tarif PPN 11% & PPh 22 1.5%',
       TRUE
WHERE NOT EXISTS (SELECT 1 FROM cdt.tax_settings);

ALTER TABLE cdt.sales_invoices
    ADD COLUMN IF NOT EXISTS ppn_rate NUMERIC(6,2) NOT NULL DEFAULT 11.00,
    ADD COLUMN IF NOT EXISTS pph22_rate NUMERIC(6,2) NOT NULL DEFAULT 1.50;

INSERT INTO cdt.modules (code, name, menu_group, sort_order) VALUES
    ('master_tax', 'Master Pajak', 'Master Data', 55)
ON CONFLICT (code) DO UPDATE SET
    name = EXCLUDED.name,
    menu_group = EXCLUDED.menu_group,
    sort_order = EXCLUDED.sort_order;

CREATE INDEX IF NOT EXISTS idx_sales_invoices_payment_status
    ON cdt.sales_invoices (payment_status);

CREATE INDEX IF NOT EXISTS idx_sales_invoices_invoice_date
    ON cdt.sales_invoices (invoice_date);
