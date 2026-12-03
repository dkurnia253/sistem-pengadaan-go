DO $$
DECLARE
    violating_rows BIGINT;
    violation_details TEXT;
BEGIN
    SELECT count(*)
    INTO violating_rows
    FROM cdt.warehouse_stocks
    WHERE good_qty < 0
       OR defective_qty < 0
       OR reserved_qty < 0
       OR reserved_qty > good_qty;

    IF violating_rows > 0 THEN
        SELECT string_agg(
            format('product_id=%s good=%s defective=%s reserved=%s', product_id, good_qty, defective_qty, reserved_qty),
            '; '
        )
        INTO violation_details
        FROM (
            SELECT product_id, good_qty, defective_qty, reserved_qty
            FROM cdt.warehouse_stocks
            WHERE good_qty < 0
               OR defective_qty < 0
               OR reserved_qty < 0
               OR reserved_qty > good_qty
            ORDER BY product_id
            LIMIT 20
        ) invalid_stock;

        RAISE EXCEPTION 'Warehouse stock invariant violations: % rows; first 20: %',
            violating_rows, violation_details;
    END IF;
END;
$$;

DO $$
BEGIN
    IF NOT EXISTS (
        SELECT 1 FROM pg_constraint
        WHERE conrelid = 'cdt.warehouse_stocks'::regclass
          AND conname = 'warehouse_stocks_good_qty_check'
    ) THEN
        ALTER TABLE cdt.warehouse_stocks
            ADD CONSTRAINT warehouse_stocks_good_qty_check CHECK (good_qty >= 0);
    ELSIF EXISTS (
        SELECT 1 FROM pg_constraint
        WHERE conrelid = 'cdt.warehouse_stocks'::regclass
          AND conname = 'warehouse_stocks_good_qty_check'
          AND NOT convalidated
    ) THEN
        ALTER TABLE cdt.warehouse_stocks VALIDATE CONSTRAINT warehouse_stocks_good_qty_check;
    END IF;

    IF NOT EXISTS (
        SELECT 1 FROM pg_constraint
        WHERE conrelid = 'cdt.warehouse_stocks'::regclass
          AND conname = 'warehouse_stocks_defective_qty_check'
    ) THEN
        ALTER TABLE cdt.warehouse_stocks
            ADD CONSTRAINT warehouse_stocks_defective_qty_check CHECK (defective_qty >= 0);
    ELSIF EXISTS (
        SELECT 1 FROM pg_constraint
        WHERE conrelid = 'cdt.warehouse_stocks'::regclass
          AND conname = 'warehouse_stocks_defective_qty_check'
          AND NOT convalidated
    ) THEN
        ALTER TABLE cdt.warehouse_stocks VALIDATE CONSTRAINT warehouse_stocks_defective_qty_check;
    END IF;

    IF NOT EXISTS (
        SELECT 1 FROM pg_constraint
        WHERE conrelid = 'cdt.warehouse_stocks'::regclass
          AND conname = 'warehouse_stocks_reserved_qty_check'
    ) THEN
        ALTER TABLE cdt.warehouse_stocks
            ADD CONSTRAINT warehouse_stocks_reserved_qty_check CHECK (reserved_qty >= 0);
    ELSIF EXISTS (
        SELECT 1 FROM pg_constraint
        WHERE conrelid = 'cdt.warehouse_stocks'::regclass
          AND conname = 'warehouse_stocks_reserved_qty_check'
          AND NOT convalidated
    ) THEN
        ALTER TABLE cdt.warehouse_stocks VALIDATE CONSTRAINT warehouse_stocks_reserved_qty_check;
    END IF;

    IF NOT EXISTS (
        SELECT 1 FROM pg_constraint
        WHERE conrelid = 'cdt.warehouse_stocks'::regclass
          AND conname = 'chk_reserved_lte_good'
    ) THEN
        ALTER TABLE cdt.warehouse_stocks
            ADD CONSTRAINT chk_reserved_lte_good CHECK (reserved_qty <= good_qty);
    ELSIF EXISTS (
        SELECT 1 FROM pg_constraint
        WHERE conrelid = 'cdt.warehouse_stocks'::regclass
          AND conname = 'chk_reserved_lte_good'
          AND NOT convalidated
    ) THEN
        ALTER TABLE cdt.warehouse_stocks VALIDATE CONSTRAINT chk_reserved_lte_good;
    END IF;
END;
$$;
