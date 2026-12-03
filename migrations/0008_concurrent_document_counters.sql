CREATE TABLE IF NOT EXISTS cdt.doc_counter (
    doc_type   TEXT    NOT NULL,
    period_key TEXT    NOT NULL,
    last_value INTEGER NOT NULL,
    PRIMARY KEY (doc_type, period_key)
);

DO $$
DECLARE
    duplicate_numbers TEXT;
BEGIN
    SELECT string_agg(
        format('%s=%s (%s rows)', source, document_number, duplicate_count),
        '; '
    )
    INTO duplicate_numbers
    FROM (
        SELECT source, document_number, duplicate_count
        FROM (
            SELECT 'cdt.sales_orders.so_number' AS source, so_number::text AS document_number, count(*) AS duplicate_count
            FROM cdt.sales_orders GROUP BY so_number HAVING count(*) > 1
            UNION ALL
            SELECT 'cdt.sales_invoices.invoice_number', invoice_number::text, count(*)
            FROM cdt.sales_invoices GROUP BY invoice_number HAVING count(*) > 1
            UNION ALL
            SELECT 'cdt.purchase_orders.po_number', po_number::text, count(*)
            FROM cdt.purchase_orders GROUP BY po_number HAVING count(*) > 1
            UNION ALL
            SELECT 'cdt.receive_notes.rn_number', rn_number::text, count(*)
            FROM cdt.receive_notes GROUP BY rn_number HAVING count(*) > 1
            UNION ALL
            SELECT 'cdt.delivery_notes.dn_number', dn_number::text, count(*)
            FROM cdt.delivery_notes GROUP BY dn_number HAVING count(*) > 1
            UNION ALL
            SELECT 'cdt.products.product_code', product_code::text, count(*)
            FROM cdt.products GROUP BY product_code HAVING count(*) > 1
            UNION ALL
            SELECT 'cdt.customers.customer_code', customer_code::text, count(*)
            FROM cdt.customers GROUP BY customer_code HAVING count(*) > 1
            UNION ALL
            SELECT 'cdt.vendors.vendor_code', vendor_code::text, count(*)
            FROM cdt.vendors GROUP BY vendor_code HAVING count(*) > 1
        ) found_duplicates
        ORDER BY source, document_number
        LIMIT 20
    ) limited_duplicates;

    IF duplicate_numbers IS NOT NULL THEN
        RAISE EXCEPTION 'Duplicate document numbers/codes found; resolve before applying migration: %', duplicate_numbers;
    END IF;
END;
$$;

DO $$
BEGIN
    IF NOT EXISTS (SELECT 1 FROM pg_constraint WHERE conrelid = 'cdt.sales_orders'::regclass AND conname = 'sales_orders_so_number_key') THEN
        ALTER TABLE cdt.sales_orders ADD CONSTRAINT sales_orders_so_number_key UNIQUE (so_number);
    END IF;
    IF NOT EXISTS (SELECT 1 FROM pg_constraint WHERE conrelid = 'cdt.sales_invoices'::regclass AND conname = 'sales_invoices_invoice_number_key') THEN
        ALTER TABLE cdt.sales_invoices ADD CONSTRAINT sales_invoices_invoice_number_key UNIQUE (invoice_number);
    END IF;
    IF NOT EXISTS (SELECT 1 FROM pg_constraint WHERE conrelid = 'cdt.purchase_orders'::regclass AND conname = 'purchase_orders_po_number_key') THEN
        ALTER TABLE cdt.purchase_orders ADD CONSTRAINT purchase_orders_po_number_key UNIQUE (po_number);
    END IF;
    IF NOT EXISTS (SELECT 1 FROM pg_constraint WHERE conrelid = 'cdt.receive_notes'::regclass AND conname = 'receive_notes_rn_number_key') THEN
        ALTER TABLE cdt.receive_notes ADD CONSTRAINT receive_notes_rn_number_key UNIQUE (rn_number);
    END IF;
    IF NOT EXISTS (SELECT 1 FROM pg_constraint WHERE conrelid = 'cdt.delivery_notes'::regclass AND conname = 'delivery_notes_dn_number_key') THEN
        ALTER TABLE cdt.delivery_notes ADD CONSTRAINT delivery_notes_dn_number_key UNIQUE (dn_number);
    END IF;
    IF NOT EXISTS (SELECT 1 FROM pg_constraint WHERE conrelid = 'cdt.products'::regclass AND conname = 'products_product_code_key') THEN
        ALTER TABLE cdt.products ADD CONSTRAINT products_product_code_key UNIQUE (product_code);
    END IF;
    IF NOT EXISTS (SELECT 1 FROM pg_constraint WHERE conrelid = 'cdt.customers'::regclass AND conname = 'customers_customer_code_key') THEN
        ALTER TABLE cdt.customers ADD CONSTRAINT customers_customer_code_key UNIQUE (customer_code);
    END IF;
    IF NOT EXISTS (SELECT 1 FROM pg_constraint WHERE conrelid = 'cdt.vendors'::regclass AND conname = 'vendors_vendor_code_key') THEN
        ALTER TABLE cdt.vendors ADD CONSTRAINT vendors_vendor_code_key UNIQUE (vendor_code);
    END IF;
END;
$$;

WITH existing_counters AS (
    SELECT 'SO'::text AS doc_type, substring(so_number FROM 3 FOR 8) AS period_key,
           max(substring(so_number FROM 11)::integer) AS last_value
    FROM cdt.sales_orders
    WHERE so_number ~ '^SO[0-9]{12,}$'
    GROUP BY substring(so_number FROM 3 FOR 8)
    UNION ALL
    SELECT 'INV', substring(invoice_number FROM 4 FOR 8),
           max(substring(invoice_number FROM 12)::integer)
    FROM cdt.sales_invoices
    WHERE invoice_number ~ '^INV[0-9]{11,}$'
    GROUP BY substring(invoice_number FROM 4 FOR 8)
    UNION ALL
    SELECT 'PO', substring(po_number FROM 3 FOR 8),
           max(substring(po_number FROM 11)::integer)
    FROM cdt.purchase_orders
    WHERE po_number ~ '^PO[0-9]{12,}$'
    GROUP BY substring(po_number FROM 3 FOR 8)
    UNION ALL
    SELECT 'RN', substring(rn_number FROM 3 FOR 8),
           max(substring(rn_number FROM 11)::integer)
    FROM cdt.receive_notes
    WHERE rn_number ~ '^RN[0-9]{12,}$'
    GROUP BY substring(rn_number FROM 3 FOR 8)
    UNION ALL
    SELECT 'DN', substring(dn_number FROM 3 FOR 8),
           max(substring(dn_number FROM 11)::integer)
    FROM cdt.delivery_notes
    WHERE dn_number ~ '^DN[0-9]{12,}$'
    GROUP BY substring(dn_number FROM 3 FOR 8)
    UNION ALL
    SELECT 'PRD', substring(product_code FROM 4 FOR 4),
           max(substring(product_code FROM 8)::integer)
    FROM cdt.products
    WHERE product_code ~ '^PRD[0-9]{8,}$'
    GROUP BY substring(product_code FROM 4 FOR 4)
    UNION ALL
    SELECT 'CUS', substring(customer_code FROM 4 FOR 4),
           max(substring(customer_code FROM 8)::integer)
    FROM cdt.customers
    WHERE customer_code ~ '^CUS[0-9]{8,}$'
    GROUP BY substring(customer_code FROM 4 FOR 4)
    UNION ALL
    SELECT 'VND', substring(vendor_code FROM 4 FOR 4),
           max(substring(vendor_code FROM 8)::integer)
    FROM cdt.vendors
    WHERE vendor_code ~ '^VND[0-9]{8,}$'
    GROUP BY substring(vendor_code FROM 4 FOR 4)
    UNION ALL
    SELECT prefix::text, period_key::text, last_serial
    FROM cdt.document_sequences
    WHERE prefix IN ('SO', 'SR', 'INV', 'PO', 'PR', 'RN', 'DN', 'PRD', 'CUS', 'VND')
)
INSERT INTO cdt.doc_counter (doc_type, period_key, last_value)
SELECT doc_type, period_key, max(last_value)
FROM existing_counters
GROUP BY doc_type, period_key
ON CONFLICT (doc_type, period_key)
DO UPDATE SET last_value = GREATEST(doc_counter.last_value, EXCLUDED.last_value);
