package repository

import (
	"context"
	"crypto/rand"
	"encoding/hex"
	"fmt"
	"os"
	"strings"
	"sync"
	"testing"
	"time"

	"sistem-pengadaan-go/internal/db"
	"sistem-pengadaan-go/internal/domain"

	"github.com/jackc/pgx/v5/pgxpool"
)

func TestConcurrentDeliveryAndReceiveNoteCancellation(t *testing.T) {
	pool := newStockIntegrationPool(t)
	fixture := createStockIntegrationFixture(t, pool)
	purchasingRepo := NewPurchasingRepository(pool)
	salesRepo := NewSalesRepository(pool)
	ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
	defer cancel()

	rn, err := purchasingRepo.CreateReceiveNote(ctx, fixture.poID, "test", "", []domain.ReceiveNoteItem{
		{POItemID: fixture.poItemID, GoodQty: 1},
	}, 0, allowStockIntegrationTransition)
	if err != nil {
		t.Fatalf("create fixture Receive Note: %v", err)
	}
	fixture.rnID = rn.ID

	type result struct {
		dn  *domain.DeliveryNote
		err error
	}
	results := make(chan result, len(fixture.soIDs))
	start := make(chan struct{})
	var wg sync.WaitGroup
	for i := range fixture.soIDs {
		wg.Add(1)
		go func(i int) {
			defer wg.Done()
			<-start
			dn, err := salesRepo.CreateDeliveryNote(ctx, fixture.soIDs[i], db.NowWIB(), "test", []domain.DeliveryNoteItem{
				{SOItemID: fixture.soItemIDs[i], Qty: 1},
			}, "", 0)
			results <- result{dn: dn, err: err}
		}(i)
	}
	close(start)
	wg.Wait()
	close(results)

	var deliveredNote *domain.DeliveryNote
	successes, failures := 0, 0
	for result := range results {
		if result.err != nil {
			failures++
			if !strings.Contains(result.err.Error(), "stok tersedia tidak cukup") {
				t.Fatalf("unexpected competing delivery error: %v", result.err)
			}
			continue
		}
		successes++
		deliveredNote = result.dn
	}
	if successes != 1 || failures != 1 {
		t.Fatalf("concurrent DN results: successes=%d failures=%d, want 1 each", successes, failures)
	}

	var good, reserved int
	if err := pool.QueryRow(ctx, `
		SELECT good_qty,reserved_qty FROM cdt.warehouse_stocks WHERE product_id=$1`, fixture.productID).Scan(&good, &reserved); err != nil {
		t.Fatalf("read stock after concurrent DNs: %v", err)
	}
	if good != 1 || reserved != 1 {
		t.Fatalf("stock after concurrent DNs = good:%d reserved:%d, want good:1 reserved:1", good, reserved)
	}

	if err := salesRepo.ConfirmDelivered(ctx, deliveredNote.ID, 0,
		allowStockIntegrationTransition, allowStockIntegrationTransition); err != nil {
		t.Fatalf("confirm delivery: %v", err)
	}
	if err := purchasingRepo.CancelReceiveNote(ctx, fixture.rnID, "test cancellation", 0,
		allowStockIntegrationTransition, allowStockIntegrationTransition); err == nil ||
		!strings.Contains(err.Error(), "stok tidak cukup untuk membatalkan RN") {
		t.Fatalf("expected RN cancellation to be blocked while stock is delivered, got %v", err)
	}

	if err := salesRepo.CancelDelivered(ctx, deliveredNote.ID, "test cancellation", 0,
		allowStockIntegrationTransition, allowStockIntegrationTransition); err != nil {
		t.Fatalf("cancel delivered DN: %v", err)
	}
	if err := purchasingRepo.CancelReceiveNote(ctx, fixture.rnID, "test cancellation", 0,
		allowStockIntegrationTransition, allowStockIntegrationTransition); err != nil {
		t.Fatalf("cancel RN after stock restoration: %v", err)
	}
	if err := purchasingRepo.CancelReceiveNote(ctx, fixture.rnID, "duplicate cancellation", 0,
		allowStockIntegrationTransition, allowStockIntegrationTransition); err != nil {
		t.Fatalf("repeated RN cancellation should be a no-op: %v", err)
	}

	if err := pool.QueryRow(ctx, `
		SELECT good_qty,reserved_qty FROM cdt.warehouse_stocks WHERE product_id=$1`, fixture.productID).Scan(&good, &reserved); err != nil {
		t.Fatalf("read final stock: %v", err)
	}
	if good != 0 || reserved != 0 {
		t.Fatalf("final stock = good:%d reserved:%d, want both zero", good, reserved)
	}
}

func allowStockIntegrationTransition(_, _ string) error {
	return nil
}

type stockIntegrationFixture struct {
	vendorID   int64
	customerID int64
	productID  int64
	poID       int64
	poItemID   int64
	rnID       int64
	soIDs      [2]int64
	soItemIDs  [2]int64
}

func newStockIntegrationPool(t *testing.T) *pgxpool.Pool {
	t.Helper()
	url := os.Getenv("TEST_DATABASE_URL")
	if url == "" {
		t.Skip("set TEST_DATABASE_URL to an isolated database with migrations applied")
	}
	pool, err := pgxpool.New(context.Background(), url)
	if err != nil {
		t.Fatalf("open test database failed; details redacted (%T)", err)
	}
	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()
	if err := pool.Ping(ctx); err != nil {
		pool.Close()
		t.Fatalf("ping test database failed; details redacted (%T)", err)
	}
	t.Cleanup(pool.Close)
	return pool
}

func createStockIntegrationFixture(t *testing.T, pool *pgxpool.Pool) *stockIntegrationFixture {
	t.Helper()
	ctx, cancel := context.WithTimeout(context.Background(), 20*time.Second)
	defer cancel()
	tx, err := pool.Begin(ctx)
	if err != nil {
		t.Fatalf("begin stock fixture: %v", err)
	}
	defer tx.Rollback(context.Background())

	var suffixBytes [10]byte
	if _, err := rand.Read(suffixBytes[:]); err != nil {
		t.Fatalf("generate stock fixture key: %v", err)
	}
	suffix := hex.EncodeToString(suffixBytes[:])
	fixture := &stockIntegrationFixture{}

	if err := tx.QueryRow(ctx, `
		INSERT INTO cdt.vendors (vendor_code,name) VALUES ($1,'Stock integration test')
		RETURNING id`, "VTEST"+suffix).Scan(&fixture.vendorID); err != nil {
		t.Fatalf("create stock fixture vendor: %v", err)
	}
	if err := tx.QueryRow(ctx, `
		INSERT INTO cdt.customers (customer_code,name) VALUES ($1,'Stock integration test')
		RETURNING id`, "CTEST"+suffix).Scan(&fixture.customerID); err != nil {
		t.Fatalf("create stock fixture customer: %v", err)
	}
	if err := tx.QueryRow(ctx, `
		INSERT INTO cdt.products (product_code,name,vendor_id)
		VALUES ($1,'Stock integration test',$2) RETURNING id`,
		"PTEST"+suffix, fixture.vendorID).Scan(&fixture.productID); err != nil {
		t.Fatalf("create stock fixture product: %v", err)
	}
	if err := tx.QueryRow(ctx, `
		INSERT INTO cdt.purchase_orders (po_number,po_date,po_type,vendor_id,approval_status)
		VALUES ($1,$2,'STOCK_INVENTORY',$3,'Approved') RETURNING id`,
		"POTEST"+suffix, db.NowWIB(), fixture.vendorID).Scan(&fixture.poID); err != nil {
		t.Fatalf("create stock fixture PO: %v", err)
	}
	if err := tx.QueryRow(ctx, `
		INSERT INTO cdt.purchase_order_items (po_id,product_id,qty,unit_buy_price,subtotal)
		VALUES ($1,$2,1,1,1) RETURNING id`,
		fixture.poID, fixture.productID).Scan(&fixture.poItemID); err != nil {
		t.Fatalf("create stock fixture PO item: %v", err)
	}
	for i := range fixture.soIDs {
		if err := tx.QueryRow(ctx, `
			INSERT INTO cdt.sales_orders (so_number,so_date,customer_id)
			VALUES ($1,$2,$3) RETURNING id`,
			fmt.Sprintf("SOTEST%d%s", i, suffix), db.NowWIB(), fixture.customerID).Scan(&fixture.soIDs[i]); err != nil {
			t.Fatalf("create stock fixture SO: %v", err)
		}
		if err := tx.QueryRow(ctx, `
			INSERT INTO cdt.sales_order_items (so_id,product_id,qty,unit_price,subtotal)
			VALUES ($1,$2,1,1,1) RETURNING id`,
			fixture.soIDs[i], fixture.productID).Scan(&fixture.soItemIDs[i]); err != nil {
			t.Fatalf("create stock fixture SO item: %v", err)
		}
	}
	if err := tx.Commit(ctx); err != nil {
		t.Fatalf("commit stock fixture: %v", err)
	}
	t.Cleanup(func() {
		cleanupStockIntegrationFixture(t, pool, fixture)
	})
	return fixture
}

func cleanupStockIntegrationFixture(t *testing.T, pool *pgxpool.Pool, fixture *stockIntegrationFixture) {
	t.Helper()
	ctx, cancel := context.WithTimeout(context.Background(), 20*time.Second)
	defer cancel()
	tx, err := pool.Begin(ctx)
	if err != nil {
		t.Errorf("begin stock fixture cleanup: %v", err)
		return
	}
	defer tx.Rollback(context.Background())

	queries := []struct {
		query string
		args  []any
	}{
		{`DELETE FROM cdt.stock_movements WHERE product_id=$1`, []any{fixture.productID}},
		{`DELETE FROM cdt.delivery_notes WHERE so_id=ANY($1)`, []any{fixture.soIDs[:]}},
		{`DELETE FROM cdt.sales_orders WHERE id=ANY($1)`, []any{fixture.soIDs[:]}},
		{`DELETE FROM cdt.receive_notes WHERE po_id=$1`, []any{fixture.poID}},
		{`DELETE FROM cdt.purchase_orders WHERE id=$1`, []any{fixture.poID}},
		{`DELETE FROM cdt.warehouse_stocks WHERE product_id=$1`, []any{fixture.productID}},
		{`DELETE FROM cdt.products WHERE id=$1`, []any{fixture.productID}},
		{`DELETE FROM cdt.customers WHERE id=$1`, []any{fixture.customerID}},
		{`DELETE FROM cdt.vendors WHERE id=$1`, []any{fixture.vendorID}},
	}
	for _, query := range queries {
		if _, err := tx.Exec(ctx, query.query, query.args...); err != nil {
			t.Errorf("cleanup stock fixture: %v", err)
			return
		}
	}
	if err := tx.Commit(ctx); err != nil {
		t.Errorf("commit stock fixture cleanup: %v", err)
	}
}
