package main

import (
	"context"
	"errors"
	"flag"
	"fmt"
	"log"
	"os"
	"strings"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"

	"sistem-pengadaan-go/internal/config"
	"sistem-pengadaan-go/internal/db"
)

const (
	fixtureMarker  = "E2E-DUMMY: sistem-pengadaan-go/v1"
	vendorMarker   = fixtureMarker + "/vendor"
	customerMarker = fixtureMarker + "/customer"
	companyMarker  = fixtureMarker + "/company"
	productMarker  = fixtureMarker + "/product"
)

func main() {
	apply := flag.Bool("apply", false, "write or remove demo fixtures in the development/test database")
	cleanup := flag.Bool("cleanup", false, "remove demo fixtures and their related test transactions")
	flag.Parse()

	if !*apply {
		fmt.Println("No database changes made. Pass -apply to seed or clean up the demo fixtures.")
		return
	}

	if err := run(*cleanup); err != nil {
		log.Fatal(err)
	}
}

func run(cleanup bool) error {
	cfg, err := config.Load(false)
	if err != nil {
		return fmt.Errorf("load application config: %w", err)
	}
	if strings.TrimSpace(os.Getenv("APP_ENV")) == "" || !isDevelopmentEnvironment(cfg.AppEnv) {
		return errors.New("demo seed requires APP_ENV to be explicitly set to development or test")
	}

	ctx, cancel := context.WithTimeout(context.Background(), 45*time.Second)
	defer cancel()

	pool, err := db.NewPool(ctx, cfg.DatabaseURL)
	if err != nil {
		return errors.New("could not connect to the configured database")
	}
	defer pool.Close()

	if cleanup {
		return cleanDemoData(ctx, pool)
	}
	return seedDemoData(ctx, pool)
}

func isDevelopmentEnvironment(environment string) bool {
	switch strings.ToLower(strings.TrimSpace(environment)) {
	case "development", "dev", "test", "testing":
		return true
	default:
		return false
	}
}

func seedDemoData(ctx context.Context, pool *pgxpool.Pool) error {
	var vendorCode, customerCode, productCode string
	err := db.WithTx(ctx, pool, func(tx pgx.Tx) error {
		if err := lockDemoSeed(ctx, tx); err != nil {
			return err
		}

		vendorID, code, err := ensureVendor(ctx, tx)
		if err != nil {
			return err
		}
		vendorCode = code

		_, code, err = ensureCustomer(ctx, tx)
		if err != nil {
			return err
		}
		customerCode = code

		productID, code, err := ensureProduct(ctx, tx, vendorID)
		if err != nil {
			return err
		}
		productCode = code

		if err := ensureCompany(ctx, tx); err != nil {
			return err
		}
		if err := ensurePriceAndStock(ctx, tx, productID); err != nil {
			return err
		}
		return nil
	})
	if err != nil {
		return fmt.Errorf("seed demo fixtures: %w", err)
	}

	fmt.Println("Demo fixtures are ready (safe to run again):")
	fmt.Printf("  Vendor:   %s — Vendor Demo E2E\n", vendorCode)
	fmt.Printf("  Customer: %s — Customer Demo E2E\n", customerCode)
	fmt.Printf("  Product:  %s — Produk Uji E2E (stock awal: 20 baik, 2 rusak)\n", productCode)
	fmt.Println("Gunakan item tersebut untuk membuat PO/RN dan SO/DN/Invoice melalui UI.")
	return nil
}

func lockDemoSeed(ctx context.Context, tx pgx.Tx) error {
	_, err := tx.Exec(ctx, `SELECT pg_advisory_xact_lock(hashtextextended($1, 0))`, fixtureMarker)
	return err
}

func ensureVendor(ctx context.Context, tx pgx.Tx) (int64, string, error) {
	var id int64
	var code string
	err := tx.QueryRow(ctx, `
		SELECT id, vendor_code
		FROM cdt.vendors
		WHERE notes=$1
		ORDER BY id
		LIMIT 1
		FOR UPDATE`, vendorMarker).Scan(&id, &code)
	if err == nil {
		_, err = tx.Exec(ctx, `
			UPDATE cdt.vendors
			SET name='Vendor Demo E2E', address='Jl. Contoh No. 1, Jakarta',
			    pic='Tim Demo', phone='021-000000', mobile='080000000000',
			    email='vendor@example.invalid', is_active=TRUE, updated_at=NOW()
			WHERE id=$1`, id)
		return id, code, err
	}
	if !errors.Is(err, pgx.ErrNoRows) {
		return 0, "", fmt.Errorf("find demo vendor: %w", err)
	}

	code, err = db.NextMasterCode(ctx, tx, "VND", db.NowWIB().Year())
	if err != nil {
		return 0, "", err
	}
	err = tx.QueryRow(ctx, `
		INSERT INTO cdt.vendors
		  (vendor_code, name, address, pic, phone, mobile, email, notes, is_active)
		VALUES ($1, 'Vendor Demo E2E', 'Jl. Contoh No. 1, Jakarta',
		        'Tim Demo', '021-000000', '080000000000',
		        'vendor@example.invalid', $2, TRUE)
		RETURNING id`, code, vendorMarker).Scan(&id)
	return id, code, err
}

func ensureCustomer(ctx context.Context, tx pgx.Tx) (int64, string, error) {
	var id int64
	var code string
	err := tx.QueryRow(ctx, `
		SELECT id, customer_code
		FROM cdt.customers
		WHERE notes=$1
		ORDER BY id
		LIMIT 1
		FOR UPDATE`, customerMarker).Scan(&id, &code)
	if err == nil {
		_, err = tx.Exec(ctx, `
			UPDATE cdt.customers
			SET name='Customer Demo E2E', address='Jl. Contoh No. 2, Jakarta',
			    pic='Tim Demo', phone='021-000001', mobile='080000000001',
			    email='customer@example.invalid', is_active=TRUE, updated_at=NOW()
			WHERE id=$1`, id)
		return id, code, err
	}
	if !errors.Is(err, pgx.ErrNoRows) {
		return 0, "", fmt.Errorf("find demo customer: %w", err)
	}

	code, err = db.NextMasterCode(ctx, tx, "CUS", db.NowWIB().Year())
	if err != nil {
		return 0, "", err
	}
	err = tx.QueryRow(ctx, `
		INSERT INTO cdt.customers
		  (customer_code, name, address, pic, phone, mobile, email, notes, is_active)
		VALUES ($1, 'Customer Demo E2E', 'Jl. Contoh No. 2, Jakarta',
		        'Tim Demo', '021-000001', '080000000001',
		        'customer@example.invalid', $2, TRUE)
		RETURNING id`, code, customerMarker).Scan(&id)
	return id, code, err
}

func ensureProduct(ctx context.Context, tx pgx.Tx, vendorID int64) (int64, string, error) {
	var id int64
	var code string
	err := tx.QueryRow(ctx, `
		SELECT id, product_code
		FROM cdt.products
		WHERE category=$1
		ORDER BY id
		LIMIT 1
		FOR UPDATE`, productMarker).Scan(&id, &code)
	if err == nil {
		_, err = tx.Exec(ctx, `
			UPDATE cdt.products
			SET name='Produk Uji E2E', vendor_id=$1, unit='unit',
			    is_active=TRUE, updated_at=NOW()
			WHERE id=$2`, vendorID, id)
		return id, code, err
	}
	if !errors.Is(err, pgx.ErrNoRows) {
		return 0, "", fmt.Errorf("find demo product: %w", err)
	}

	code, err = db.NextMasterCode(ctx, tx, "PRD", db.NowWIB().Year())
	if err != nil {
		return 0, "", err
	}
	err = tx.QueryRow(ctx, `
		INSERT INTO cdt.products
		  (product_code, name, vendor_id, category, unit, is_active)
		VALUES ($1, 'Produk Uji E2E', $2, $3, 'unit', TRUE)
		RETURNING id`, code, vendorID, productMarker).Scan(&id)
	return id, code, err
}

func ensureCompany(ctx context.Context, tx pgx.Tx) error {
	var id int64
	err := tx.QueryRow(ctx, `
		SELECT id FROM cdt.companies
		WHERE legal_notes=$1
		ORDER BY id
		LIMIT 1
		FOR UPDATE`, companyMarker).Scan(&id)
	if err == nil {
		_, err = tx.Exec(ctx, `
			UPDATE cdt.companies
			SET name='Perusahaan Demo E2E',
			    address='Jl. Contoh No. 3, Jakarta',
			    phone='021-000002',
			    email='company@example.invalid',
			    director_name='Direktur Demo',
			    director_title='Direktur',
			    updated_at=NOW()
			WHERE id=$1`, id)
		return err
	}
	if !errors.Is(err, pgx.ErrNoRows) {
		return fmt.Errorf("find demo company: %w", err)
	}

	var exists bool
	if err := tx.QueryRow(ctx, `SELECT EXISTS(SELECT 1 FROM cdt.companies)`).Scan(&exists); err != nil {
		return err
	}
	if exists {
		return nil
	}
	_, err = tx.Exec(ctx, `
		INSERT INTO cdt.companies
		  (name, address, phone, email, director_name, director_title, legal_notes)
		VALUES ('Perusahaan Demo E2E', 'Jl. Contoh No. 3, Jakarta',
		        '021-000002', 'company@example.invalid',
		        'Direktur Demo', 'Direktur', $1)`, companyMarker)
	return err
}

func ensurePriceAndStock(ctx context.Context, tx pgx.Tx, productID int64) error {
	if _, err := tx.Exec(ctx, `
		INSERT INTO cdt.product_prices
		  (product_id, buy_price, margin_percent, sell_price)
		VALUES ($1, 100000, 20, 120000)
		ON CONFLICT (product_id) DO NOTHING`, productID); err != nil {
		return fmt.Errorf("seed demo product price: %w", err)
	}

	tag, err := tx.Exec(ctx, `
		INSERT INTO cdt.warehouse_stocks
		  (product_id, good_qty, defective_qty, reserved_qty)
		VALUES ($1, 20, 2, 0)
		ON CONFLICT (product_id) DO NOTHING`, productID)
	if err != nil {
		return fmt.Errorf("seed demo stock: %w", err)
	}
	if tag.RowsAffected() == 0 {
		return nil
	}

	_, err = tx.Exec(ctx, `
		INSERT INTO cdt.stock_movements
		  (product_id, ref_type, ref_id, good_delta, defective_delta, notes)
		VALUES ($1, 'E2E_SEED', $1, 20, 2, $2)`, productID, fixtureMarker)
	if err != nil {
		return fmt.Errorf("record demo stock movement: %w", err)
	}
	return nil
}

func cleanDemoData(ctx context.Context, pool *pgxpool.Pool) error {
	var removedProducts int
	err := db.WithTx(ctx, pool, func(tx pgx.Tx) error {
		if err := lockDemoSeed(ctx, tx); err != nil {
			return err
		}

		vendorID, err := optionalID(ctx, tx, `SELECT id FROM cdt.vendors WHERE notes=$1 ORDER BY id LIMIT 1`, vendorMarker)
		if err != nil {
			return err
		}
		customerID, err := optionalID(ctx, tx, `SELECT id FROM cdt.customers WHERE notes=$1 ORDER BY id LIMIT 1`, customerMarker)
		if err != nil {
			return err
		}
		productIDs, err := demoProductIDs(ctx, tx, vendorID)
		if err != nil {
			return err
		}
		if err := rejectExternalProductReferences(ctx, tx, customerID, vendorID, productIDs); err != nil {
			return err
		}

		args := []any{customerID, productIDs, vendorID}
		deleteQueries := []string{
			`DELETE FROM cdt.sales_invoices WHERE so_id IN (
				SELECT s.id FROM cdt.sales_orders s
				WHERE ($1::BIGINT <> 0 AND s.customer_id=$1)
				   OR EXISTS (SELECT 1 FROM cdt.sales_order_items i WHERE i.so_id=s.id AND i.product_id=ANY($2::BIGINT[]))
			)`,
			`DELETE FROM cdt.delivery_note_items WHERE dn_id IN (
				SELECT dn.id FROM cdt.delivery_notes dn
				WHERE dn.so_id IN (
					SELECT s.id FROM cdt.sales_orders s
					WHERE ($1::BIGINT <> 0 AND s.customer_id=$1)
					   OR EXISTS (SELECT 1 FROM cdt.sales_order_items i WHERE i.so_id=s.id AND i.product_id=ANY($2::BIGINT[]))
				)
			)`,
			`DELETE FROM cdt.delivery_notes WHERE so_id IN (
				SELECT s.id FROM cdt.sales_orders s
				WHERE ($1::BIGINT <> 0 AND s.customer_id=$1)
				   OR EXISTS (SELECT 1 FROM cdt.sales_order_items i WHERE i.so_id=s.id AND i.product_id=ANY($2::BIGINT[]))
			)`,
			`DELETE FROM cdt.receive_note_items WHERE rn_id IN (
				SELECT rn.id FROM cdt.receive_notes rn
				WHERE rn.po_id IN (
					SELECT po.id FROM cdt.purchase_orders po
					WHERE ($3::BIGINT <> 0 AND po.vendor_id=$3)
					   OR po.so_id IN (
							SELECT s.id FROM cdt.sales_orders s
							WHERE ($1::BIGINT <> 0 AND s.customer_id=$1)
							   OR EXISTS (SELECT 1 FROM cdt.sales_order_items i WHERE i.so_id=s.id AND i.product_id=ANY($2::BIGINT[]))
					   )
					   OR EXISTS (SELECT 1 FROM cdt.purchase_order_items i WHERE i.po_id=po.id AND i.product_id=ANY($2::BIGINT[]))
				)
			)`,
			`DELETE FROM cdt.receive_notes WHERE po_id IN (
				SELECT po.id FROM cdt.purchase_orders po
				WHERE ($3::BIGINT <> 0 AND po.vendor_id=$3)
				   OR po.so_id IN (
						SELECT s.id FROM cdt.sales_orders s
						WHERE ($1::BIGINT <> 0 AND s.customer_id=$1)
						   OR EXISTS (SELECT 1 FROM cdt.sales_order_items i WHERE i.so_id=s.id AND i.product_id=ANY($2::BIGINT[]))
				   )
				   OR EXISTS (SELECT 1 FROM cdt.purchase_order_items i WHERE i.po_id=po.id AND i.product_id=ANY($2::BIGINT[]))
			)`,
			`DELETE FROM cdt.purchase_order_items WHERE po_id IN (
				SELECT po.id FROM cdt.purchase_orders po
				WHERE ($3::BIGINT <> 0 AND po.vendor_id=$3)
				   OR po.so_id IN (
						SELECT s.id FROM cdt.sales_orders s
						WHERE ($1::BIGINT <> 0 AND s.customer_id=$1)
						   OR EXISTS (SELECT 1 FROM cdt.sales_order_items i WHERE i.so_id=s.id AND i.product_id=ANY($2::BIGINT[]))
				   )
				   OR EXISTS (SELECT 1 FROM cdt.purchase_order_items i WHERE i.po_id=po.id AND i.product_id=ANY($2::BIGINT[]))
			)`,
			`DELETE FROM cdt.purchase_orders po
			 WHERE ($3::BIGINT <> 0 AND po.vendor_id=$3)
			    OR po.so_id IN (
					SELECT s.id FROM cdt.sales_orders s
					WHERE ($1::BIGINT <> 0 AND s.customer_id=$1)
					   OR EXISTS (SELECT 1 FROM cdt.sales_order_items i WHERE i.so_id=s.id AND i.product_id=ANY($2::BIGINT[]))
				)
			    OR EXISTS (SELECT 1 FROM cdt.purchase_order_items i WHERE i.po_id=po.id AND i.product_id=ANY($2::BIGINT[]))`,
			`DELETE FROM cdt.sales_order_items WHERE so_id IN (
				SELECT s.id FROM cdt.sales_orders s
				WHERE ($1::BIGINT <> 0 AND s.customer_id=$1)
				   OR EXISTS (SELECT 1 FROM cdt.sales_order_items i WHERE i.so_id=s.id AND i.product_id=ANY($2::BIGINT[]))
			)`,
			`DELETE FROM cdt.sales_orders s
			 WHERE ($1::BIGINT <> 0 AND s.customer_id=$1)
			    OR EXISTS (SELECT 1 FROM cdt.sales_order_items i WHERE i.so_id=s.id AND i.product_id=ANY($2::BIGINT[]))`,
		}
		for i, query := range deleteQueries {
			queryArgs := args
			if i < 3 || i >= 7 {
				queryArgs = args[:2]
			}
			if _, err := tx.Exec(ctx, query, queryArgs...); err != nil {
				return fmt.Errorf("remove demo transactions: %w", err)
			}
		}

		if _, err := tx.Exec(ctx, `
			DELETE FROM cdt.stock_movements WHERE product_id=ANY($1::BIGINT[])`, productIDs); err != nil {
			return err
		}
		if _, err := tx.Exec(ctx, `DELETE FROM cdt.warehouse_stocks WHERE product_id=ANY($1::BIGINT[])`, productIDs); err != nil {
			return err
		}
		if _, err := tx.Exec(ctx, `DELETE FROM cdt.product_prices WHERE product_id=ANY($1::BIGINT[])`, productIDs); err != nil {
			return err
		}
		tag, err := tx.Exec(ctx, `DELETE FROM cdt.products WHERE id=ANY($1::BIGINT[])`, productIDs)
		if err != nil {
			return err
		}
		removedProducts = int(tag.RowsAffected())

		if customerID != 0 {
			if _, err := tx.Exec(ctx, `DELETE FROM cdt.customers WHERE id=$1`, customerID); err != nil {
				return err
			}
		}
		if vendorID != 0 {
			if _, err := tx.Exec(ctx, `DELETE FROM cdt.vendors WHERE id=$1`, vendorID); err != nil {
				return err
			}
		}
		_, err = tx.Exec(ctx, `DELETE FROM cdt.companies WHERE legal_notes=$1`, companyMarker)
		return err
	})
	if err != nil {
		return fmt.Errorf("clean demo fixtures: %w", err)
	}
	fmt.Printf("Removed demo fixtures and linked test transactions (%d products).\n", removedProducts)
	return nil
}

func optionalID(ctx context.Context, tx pgx.Tx, query string, marker string) (int64, error) {
	var id int64
	err := tx.QueryRow(ctx, query, marker).Scan(&id)
	if errors.Is(err, pgx.ErrNoRows) {
		return 0, nil
	}
	if err != nil {
		return 0, err
	}
	return id, nil
}

func demoProductIDs(ctx context.Context, tx pgx.Tx, vendorID int64) ([]int64, error) {
	rows, err := tx.Query(ctx, `
		SELECT id FROM cdt.products
		WHERE category=$1 OR ($2::BIGINT <> 0 AND vendor_id=$2)
		ORDER BY id`, productMarker, vendorID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var ids []int64
	for rows.Next() {
		var id int64
		if err := rows.Scan(&id); err != nil {
			return nil, err
		}
		ids = append(ids, id)
	}
	return ids, rows.Err()
}

func rejectExternalProductReferences(ctx context.Context, tx pgx.Tx, customerID, vendorID int64, productIDs []int64) error {
	var hasOtherProducts bool
	err := tx.QueryRow(ctx, `
		WITH demo_so AS (
			SELECT s.id
			FROM cdt.sales_orders s
			WHERE ($1::BIGINT <> 0 AND s.customer_id=$1)
			   OR EXISTS (
					SELECT 1 FROM cdt.sales_order_items i
					WHERE i.so_id=s.id AND i.product_id=ANY($2::BIGINT[])
			   )
		),
		demo_po AS (
			SELECT po.id
			FROM cdt.purchase_orders po
			WHERE ($3::BIGINT <> 0 AND po.vendor_id=$3)
			   OR po.so_id IN (SELECT id FROM demo_so)
			   OR EXISTS (
					SELECT 1 FROM cdt.purchase_order_items i
					WHERE i.po_id=po.id AND i.product_id=ANY($2::BIGINT[])
			   )
		)
		SELECT EXISTS (
			SELECT 1 FROM cdt.sales_order_items i
			JOIN demo_so s ON s.id=i.so_id
			WHERE NOT (i.product_id=ANY($2::BIGINT[]))
		) OR EXISTS (
			SELECT 1 FROM cdt.purchase_order_items i
			JOIN demo_po po ON po.id=i.po_id
			WHERE NOT (i.product_id=ANY($2::BIGINT[]))
		)`, customerID, productIDs, vendorID).Scan(&hasOtherProducts)
	if err != nil {
		return fmt.Errorf("check demo transaction references: %w", err)
	}
	if hasOtherProducts {
		return errors.New("cleanup stopped: a demo transaction also references non-demo products; remove or reconcile those test documents first")
	}
	return nil
}
