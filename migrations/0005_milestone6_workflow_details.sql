ALTER TABLE cdt.purchase_orders
    ADD COLUMN IF NOT EXISTS rejection_reason TEXT NOT NULL DEFAULT '';

ALTER TABLE cdt.receive_note_items
    ADD COLUMN IF NOT EXISTS notes TEXT NOT NULL DEFAULT '';

ALTER TABLE cdt.delivery_notes
    ADD COLUMN IF NOT EXISTS delivery_date DATE;

UPDATE cdt.delivery_notes
SET delivery_date = dn_date
WHERE delivery_date IS NULL;

ALTER TABLE cdt.delivery_notes
    ALTER COLUMN delivery_date SET DEFAULT ((NOW() AT TIME ZONE 'Asia/Jakarta')::DATE),
    ALTER COLUMN delivery_date SET NOT NULL,
    ADD COLUMN IF NOT EXISTS courier_name TEXT NOT NULL DEFAULT '';
