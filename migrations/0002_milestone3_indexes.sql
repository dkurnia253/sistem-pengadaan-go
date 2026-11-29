ALTER TABLE cdt.receive_notes
    ADD COLUMN IF NOT EXISTS surat_jalan_vendor VARCHAR(100) NOT NULL DEFAULT '';

CREATE INDEX IF NOT EXISTS idx_purchase_orders_status
    ON cdt.purchase_orders (approval_status, receipt_status);

CREATE INDEX IF NOT EXISTS idx_purchase_order_items_po_id
    ON cdt.purchase_order_items (po_id);

CREATE INDEX IF NOT EXISTS idx_receive_notes_po_id_status
    ON cdt.receive_notes (po_id, status);

CREATE INDEX IF NOT EXISTS idx_receive_note_items_rn_id
    ON cdt.receive_note_items (rn_id);

CREATE INDEX IF NOT EXISTS idx_stock_movements_product_created
    ON cdt.stock_movements (product_id, created_at DESC);
