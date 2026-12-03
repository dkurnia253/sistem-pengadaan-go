package handler

import (
	"context"
	"crypto/rand"
	"encoding/hex"
	"os"
	"testing"
	"time"

	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/shopspring/decimal"

	"sistem-pengadaan-go/internal/db"
	"sistem-pengadaan-go/internal/domain"
	"sistem-pengadaan-go/internal/repository"
)

func TestFinancialTotalsMatchStorageDashboardAndUI(t *testing.T) {
	url := os.Getenv("TEST_DATABASE_URL")
	if url == "" {
		t.Skip("set TEST_DATABASE_URL to an isolated database with migrations applied")
	}
	pool, err := pgxpool.New(context.Background(), url)
	if err != nil {
		t.Fatalf("open financial test database failed; details redacted (%T)", err)
	}
	t.Cleanup(pool.Close)
	ctx, cancel := context.WithTimeout(context.Background(), 20*time.Second)
	defer cancel()
	if err := pool.Ping(ctx); err != nil {
		t.Fatalf("ping financial test database failed; details redacted (%T)", err)
	}

	repo := repository.NewMilestone5Repository(pool)
	before, err := repo.GetDashboard(ctx, domain.DashboardFilter{})
	if err != nil {
		t.Fatalf("load dashboard before fixture: %v", err)
	}

	var random [10]byte
	if _, err := rand.Read(random[:]); err != nil {
		t.Fatalf("generate financial fixture key: %v", err)
	}
	suffix := hex.EncodeToString(random[:])
	amount := decimal.RequireFromString("9007199254740993.50")
	tx, err := pool.Begin(ctx)
	if err != nil {
		t.Fatalf("begin financial fixture: %v", err)
	}
	defer tx.Rollback(context.Background())

	var vendorID, customerID, productID, soID int64
	if err := tx.QueryRow(ctx, `INSERT INTO cdt.vendors (vendor_code,name) VALUES ($1,'Financial precision test') RETURNING id`,
		"VFIN"+suffix).Scan(&vendorID); err != nil {
		t.Fatalf("create financial fixture vendor: %v", err)
	}
	if err := tx.QueryRow(ctx, `INSERT INTO cdt.customers (customer_code,name) VALUES ($1,'Financial precision test') RETURNING id`,
		"CFIN"+suffix).Scan(&customerID); err != nil {
		t.Fatalf("create financial fixture customer: %v", err)
	}
	if err := tx.QueryRow(ctx, `
		INSERT INTO cdt.products (product_code,name,vendor_id) VALUES ($1,'Financial precision test',$2) RETURNING id`,
		"PFIN"+suffix, vendorID).Scan(&productID); err != nil {
		t.Fatalf("create financial fixture product: %v", err)
	}
	if err := tx.QueryRow(ctx, `
		INSERT INTO cdt.sales_orders (so_number,so_date,customer_id,delivery_status,gross_total)
		VALUES ($1,$2,$3,'Delivered',$4) RETURNING id`,
		"SOFIN"+suffix, db.NowWIB(), customerID, amount).Scan(&soID); err != nil {
		t.Fatalf("create financial fixture SO: %v", err)
	}
	if _, err := tx.Exec(ctx, `
		INSERT INTO cdt.sales_order_items (so_id,product_id,qty,delivered_qty,unit_price,subtotal)
		VALUES ($1,$2,1,1,$3,$3)`, soID, productID, amount); err != nil {
		t.Fatalf("create financial fixture SO item: %v", err)
	}
	if _, err := tx.Exec(ctx, `
		INSERT INTO cdt.sales_invoices
		  (invoice_number,invoice_date,so_id,tax_type,gross_amount,dpp,ppn_rate,ppn_amount,pph22_rate,pph22_amount,net_amount)
		VALUES ($1,$2,$3,'NON_WAPU',$4,$4,0,0,0,0,$4)`,
		"INVFIN"+suffix, db.NowWIB(), soID, amount); err != nil {
		t.Fatalf("create financial fixture invoice: %v", err)
	}
	if err := tx.Commit(ctx); err != nil {
		t.Fatalf("commit financial fixture: %v", err)
	}
	t.Cleanup(func() {
		cleanupFinancialFixture(t, pool, soID, productID, customerID, vendorID)
	})

	var stored decimal.Decimal
	if err := pool.QueryRow(ctx, `SELECT gross_amount FROM cdt.sales_invoices WHERE so_id=$1`, soID).Scan(&stored); err != nil {
		t.Fatalf("read stored financial total: %v", err)
	}
	after, err := repo.GetDashboard(ctx, domain.DashboardFilter{})
	if err != nil {
		t.Fatalf("load dashboard after fixture: %v", err)
	}
	for name, got := range map[string]decimal.Decimal{
		"stored invoice":     stored,
		"dashboard invoice":  after.IssuedAmount.Sub(before.IssuedAmount),
		"dashboard contract": after.ContractAmount.Sub(before.ContractAmount),
	} {
		if !got.Equal(amount) {
			t.Errorf("%s total = %s, want %s", name, got, amount)
		}
	}
	if got, want := formatIDR(amount), "Rp 9.007.199.254.740.994"; got != want {
		t.Errorf("UI total = %q, want %q", got, want)
	}
}

func cleanupFinancialFixture(t *testing.T, pool *pgxpool.Pool, soID, productID, customerID, vendorID int64) {
	t.Helper()
	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()
	tx, err := pool.Begin(ctx)
	if err != nil {
		t.Errorf("begin financial fixture cleanup: %v", err)
		return
	}
	defer tx.Rollback(context.Background())
	for _, query := range []struct {
		statement string
		id        int64
	}{
		{`DELETE FROM cdt.sales_invoices WHERE so_id=$1`, soID},
		{`DELETE FROM cdt.sales_orders WHERE id=$1`, soID},
		{`DELETE FROM cdt.products WHERE id=$1`, productID},
		{`DELETE FROM cdt.customers WHERE id=$1`, customerID},
		{`DELETE FROM cdt.vendors WHERE id=$1`, vendorID},
	} {
		if _, err := tx.Exec(ctx, query.statement, query.id); err != nil {
			t.Errorf("cleanup financial fixture: %v", err)
			return
		}
	}
	if err := tx.Commit(ctx); err != nil {
		t.Errorf("commit financial fixture cleanup: %v", err)
	}
}
