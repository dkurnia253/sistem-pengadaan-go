DO $$
BEGIN
    IF EXISTS (
        SELECT 1
        FROM cdt.product_prices
        WHERE buy_price::text IN ('NaN', 'Infinity', '-Infinity')
           OR sell_price::text IN ('NaN', 'Infinity', '-Infinity')
    ) OR EXISTS (
        SELECT 1
        FROM cdt.sales_orders
        WHERE gross_total::text IN ('NaN', 'Infinity', '-Infinity')
    ) OR EXISTS (
        SELECT 1
        FROM cdt.sales_order_items
        WHERE unit_price::text IN ('NaN', 'Infinity', '-Infinity')
           OR subtotal::text IN ('NaN', 'Infinity', '-Infinity')
    ) OR EXISTS (
        SELECT 1
        FROM cdt.purchase_orders
        WHERE total_amount::text IN ('NaN', 'Infinity', '-Infinity')
    ) OR EXISTS (
        SELECT 1
        FROM cdt.purchase_order_items
        WHERE unit_buy_price::text IN ('NaN', 'Infinity', '-Infinity')
           OR subtotal::text IN ('NaN', 'Infinity', '-Infinity')
    ) OR EXISTS (
        SELECT 1
        FROM cdt.sales_invoices
        WHERE gross_amount::text IN ('NaN', 'Infinity', '-Infinity')
           OR dpp::text IN ('NaN', 'Infinity', '-Infinity')
           OR ppn_amount::text IN ('NaN', 'Infinity', '-Infinity')
           OR pph22_amount::text IN ('NaN', 'Infinity', '-Infinity')
           OR net_amount::text IN ('NaN', 'Infinity', '-Infinity')
    ) THEN
        RAISE EXCEPTION 'financial precision migration stopped: non-finite numeric values exist';
    END IF;
END
$$;

ALTER TABLE cdt.product_prices
    ALTER COLUMN buy_price TYPE NUMERIC(18,2) USING buy_price::NUMERIC(18,2),
    ALTER COLUMN sell_price TYPE NUMERIC(18,2) USING sell_price::NUMERIC(18,2);

ALTER TABLE cdt.sales_orders
    ALTER COLUMN gross_total TYPE NUMERIC(18,2) USING gross_total::NUMERIC(18,2);

ALTER TABLE cdt.sales_order_items
    ALTER COLUMN unit_price TYPE NUMERIC(18,2) USING unit_price::NUMERIC(18,2),
    ALTER COLUMN subtotal TYPE NUMERIC(18,2) USING subtotal::NUMERIC(18,2);

ALTER TABLE cdt.purchase_orders
    ALTER COLUMN total_amount TYPE NUMERIC(18,2) USING total_amount::NUMERIC(18,2);

ALTER TABLE cdt.purchase_order_items
    ALTER COLUMN unit_buy_price TYPE NUMERIC(18,2) USING unit_buy_price::NUMERIC(18,2),
    ALTER COLUMN subtotal TYPE NUMERIC(18,2) USING subtotal::NUMERIC(18,2);

ALTER TABLE cdt.sales_invoices
    ALTER COLUMN gross_amount TYPE NUMERIC(18,2) USING gross_amount::NUMERIC(18,2),
    ALTER COLUMN dpp TYPE NUMERIC(18,2) USING dpp::NUMERIC(18,2),
    ALTER COLUMN ppn_amount TYPE NUMERIC(18,2) USING ppn_amount::NUMERIC(18,2),
    ALTER COLUMN pph22_amount TYPE NUMERIC(18,2) USING pph22_amount::NUMERIC(18,2),
    ALTER COLUMN net_amount TYPE NUMERIC(18,2) USING net_amount::NUMERIC(18,2);
