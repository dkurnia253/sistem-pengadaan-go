CREATE INDEX IF NOT EXISTS idx_sales_orders_status_delivery
    ON cdt.sales_orders (status, delivery_status);

CREATE INDEX IF NOT EXISTS idx_sales_order_items_so_product
    ON cdt.sales_order_items (so_id, product_id);

CREATE INDEX IF NOT EXISTS idx_delivery_notes_status_so
    ON cdt.delivery_notes (so_id, status);

CREATE INDEX IF NOT EXISTS idx_delivery_note_items_dn
    ON cdt.delivery_note_items (dn_id);

CREATE INDEX IF NOT EXISTS idx_sales_invoices_so
    ON cdt.sales_invoices (so_id);
