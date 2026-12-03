package repository

import (
	"context"
	"crypto/rand"
	"encoding/hex"
	"sync"
	"testing"
	"time"

	"sistem-pengadaan-go/internal/db"
	"sistem-pengadaan-go/internal/domain"

	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/shopspring/decimal"
)

type srIntegrationFixture struct {
	vendorID   int64
	customerID int64
	productID  int64
	soID       int64
	soItemID   int64
	invoiceID  int64
}

func createSRIntegrationFixture(t *testing.T, pool *pgxpool.Pool, deliveredQty int) srIntegrationFixture {
	t.Helper()
	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()

	var suffixBytes [6]byte
	if _, err := rand.Read(suffixBytes[:]); err != nil {
		t.Fatalf("generate SR fixture key: %v", err)
	}
	suffix := hex.EncodeToString(suffixBytes[:])
	var f srIntegrationFixture

	if err := pool.QueryRow(ctx, `
		INSERT INTO cdt.vendors (vendor_code,name,is_active)
		VALUES ($1,$2,TRUE) RETURNING id`,
		"VSR"+suffix, "Vendor SR "+suffix).Scan(&f.vendorID); err != nil {
		t.Fatalf("insert fixture vendor: %v", err)
	}
	t.Cleanup(func() {
		cleanCtx, cleanCancel := context.WithTimeout(context.Background(), 10*time.Second)
		defer cleanCancel()
		if f.invoiceID > 0 {
			_, _ = pool.Exec(cleanCtx, `DELETE FROM cdt.audit_logs WHERE entity_type='credit_note' AND entity_id IN (SELECT id FROM cdt.credit_notes WHERE invoice_id=$1)`, f.invoiceID)
			_, _ = pool.Exec(cleanCtx, `DELETE FROM cdt.credit_notes WHERE invoice_id=$1`, f.invoiceID)
			_, _ = pool.Exec(cleanCtx, `DELETE FROM cdt.sales_invoices WHERE id=$1`, f.invoiceID)
		}
		if f.soID > 0 {
			_, _ = pool.Exec(cleanCtx, `DELETE FROM cdt.audit_logs WHERE entity_type='sales_return' AND entity_id IN (SELECT id FROM cdt.sales_returns WHERE so_id=$1)`, f.soID)
			_, _ = pool.Exec(cleanCtx, `DELETE FROM cdt.audit_logs WHERE entity_type='sales_order' AND entity_id=$1`, f.soID)
			_, _ = pool.Exec(cleanCtx, `DELETE FROM cdt.sales_returns WHERE so_id=$1`, f.soID)
			_, _ = pool.Exec(cleanCtx, `DELETE FROM cdt.sales_orders WHERE id=$1`, f.soID)
		}
		if f.productID > 0 {
			_, _ = pool.Exec(cleanCtx, `DELETE FROM cdt.stock_movements WHERE product_id=$1`, f.productID)
			_, _ = pool.Exec(cleanCtx, `DELETE FROM cdt.warehouse_stocks WHERE product_id=$1`, f.productID)
			_, _ = pool.Exec(cleanCtx, `DELETE FROM cdt.products WHERE id=$1`, f.productID)
		}
		if f.customerID > 0 {
			_, _ = pool.Exec(cleanCtx, `DELETE FROM cdt.customers WHERE id=$1`, f.customerID)
		}
		if f.vendorID > 0 {
			_, _ = pool.Exec(cleanCtx, `DELETE FROM cdt.vendors WHERE id=$1`, f.vendorID)
		}
	})
	if err := pool.QueryRow(ctx, `
		INSERT INTO cdt.customers (customer_code,name,is_active)
		VALUES ($1,$2,TRUE) RETURNING id`,
		"CSR"+suffix, "Customer SR "+suffix).Scan(&f.customerID); err != nil {
		t.Fatalf("insert fixture customer: %v", err)
	}
	if err := pool.QueryRow(ctx, `
		INSERT INTO cdt.products (product_code,name,vendor_id,unit,is_active)
		VALUES ($1,$2,$3,'PCS',TRUE) RETURNING id`,
		"PSR"+suffix, "Produk SR "+suffix, f.vendorID).Scan(&f.productID); err != nil {
		t.Fatalf("insert fixture product: %v", err)
	}
	if _, err := pool.Exec(ctx, `
		INSERT INTO cdt.warehouse_stocks (product_id,good_qty,defective_qty,reserved_qty)
		VALUES ($1,0,0,0) ON CONFLICT (product_id) DO NOTHING`, f.productID); err != nil {
		t.Fatalf("insert fixture warehouse stock: %v", err)
	}

	unitPrice := decimal.NewFromInt(100000)
	grossTotal := unitPrice.Mul(decimal.NewFromInt(int64(deliveredQty)))
	if err := pool.QueryRow(ctx, `
		INSERT INTO cdt.sales_orders (so_number,so_date,customer_id,delivery_status,gross_total,status)
		VALUES ($1,$2,$3,'Delivered',$4,'Active') RETURNING id`,
		"SOSR"+suffix, db.NowWIB(), f.customerID, grossTotal).Scan(&f.soID); err != nil {
		t.Fatalf("insert fixture SO: %v", err)
	}
	if err := pool.QueryRow(ctx, `
		INSERT INTO cdt.sales_order_items (so_id,product_id,qty,delivered_qty,returned_qty,unit_price,subtotal)
		VALUES ($1,$2,$3,$3,0,$4,$5) RETURNING id`,
		f.soID, f.productID, deliveredQty, unitPrice, grossTotal).Scan(&f.soItemID); err != nil {
		t.Fatalf("insert fixture SO item: %v", err)
	}
	if err := pool.QueryRow(ctx, `
		INSERT INTO cdt.sales_invoices (invoice_number,invoice_date,so_id,tax_type,gross_amount,dpp,ppn_rate,ppn_amount,pph22_rate,pph22_amount,net_amount,payment_status)
		VALUES ($1,$2,$3,'NON_WAPU',$4,$4,0,0,0,0,$4,'Menunggu SP2D') RETURNING id`,
		"INVSR"+suffix, db.NowWIB(), f.soID, grossTotal).Scan(&f.invoiceID); err != nil {
		t.Fatalf("insert fixture invoice: %v", err)
	}

	return f
}

func TestSalesReturnCreateAndCancelIntegration(t *testing.T) {
	pool := newStockIntegrationPool(t)
	f := createSRIntegrationFixture(t, pool, 5)
	srRepo := NewSalesReturnRepository(pool)
	ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
	defer cancel()

	created, err := srRepo.CreateSalesReturn(ctx, &domain.SalesReturn{
		SRDate:           db.NowWIB(),
		SOID:             f.soID,
		CreateCreditNote: true,
		Items: []domain.SalesReturnItem{
			{SOItemID: f.soItemID, Qty: 3, GoodQty: 2, DefectiveQty: 1, Reason: "rusak sebagian"},
		},
	}, 0, allowStockIntegrationTransition)
	if err != nil {
		t.Fatalf("CreateSalesReturn() error = %v", err)
	}
	if created.CreditNote == nil || created.CreditNote.Status != "Posted" {
		t.Fatalf("expected Posted credit note, got %+v", created.CreditNote)
	}

	var goodQty, defectiveQty int
	if err := pool.QueryRow(ctx, `SELECT good_qty, defective_qty FROM cdt.warehouse_stocks WHERE product_id=$1`, f.productID).
		Scan(&goodQty, &defectiveQty); err != nil {
		t.Fatalf("read warehouse_stocks: %v", err)
	}
	if goodQty != 2 || defectiveQty != 1 {
		t.Fatalf("warehouse_stocks = good:%d defective:%d, want 2/1", goodQty, defectiveQty)
	}

	var deliveredQty, returnedQty int
	if err := pool.QueryRow(ctx, `SELECT delivered_qty, returned_qty FROM cdt.sales_order_items WHERE id=$1`, f.soItemID).
		Scan(&deliveredQty, &returnedQty); err != nil {
		t.Fatalf("read sales_order_items: %v", err)
	}
	if deliveredQty != 2 || returnedQty != 3 {
		t.Fatalf("SO item = delivered:%d returned:%d, want 2/3", deliveredQty, returnedQty)
	}

	if err := srRepo.CancelSalesReturn(ctx, created.ID, "batal uji integrasi", 0,
		allowStockIntegrationTransition, allowStockIntegrationTransition); err != nil {
		t.Fatalf("CancelSalesReturn() error = %v", err)
	}

	if err := pool.QueryRow(ctx, `SELECT good_qty, defective_qty FROM cdt.warehouse_stocks WHERE product_id=$1`, f.productID).
		Scan(&goodQty, &defectiveQty); err != nil {
		t.Fatalf("read warehouse_stocks after cancel: %v", err)
	}
	if goodQty != 0 || defectiveQty != 0 {
		t.Fatalf("warehouse_stocks after cancel = good:%d defective:%d, want 0/0", goodQty, defectiveQty)
	}

	if err := pool.QueryRow(ctx, `SELECT delivered_qty, returned_qty FROM cdt.sales_order_items WHERE id=$1`, f.soItemID).
		Scan(&deliveredQty, &returnedQty); err != nil {
		t.Fatalf("read sales_order_items after cancel: %v", err)
	}
	if deliveredQty != 5 || returnedQty != 0 {
		t.Fatalf("SO item after cancel = delivered:%d returned:%d, want 5/0", deliveredQty, returnedQty)
	}

	var cnStatus string
	if err := pool.QueryRow(ctx, `SELECT status FROM cdt.credit_notes WHERE id=$1`, created.CreditNote.ID).Scan(&cnStatus); err != nil {
		t.Fatalf("read credit note status: %v", err)
	}
	if cnStatus != "Cancelled" {
		t.Fatalf("credit note status = %q, want Cancelled", cnStatus)
	}
}

func TestSalesReturnConcurrentOverReturn(t *testing.T) {
	pool := newStockIntegrationPool(t)
	f := createSRIntegrationFixture(t, pool, 1)
	srRepo := NewSalesReturnRepository(pool)
	ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
	defer cancel()

	errs := make(chan error, 2)
	start := make(chan struct{})
	var wg sync.WaitGroup
	for i := 0; i < 2; i++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			<-start
			_, err := srRepo.CreateSalesReturn(ctx, &domain.SalesReturn{
				SRDate: db.NowWIB(),
				SOID:   f.soID,
				Items:  []domain.SalesReturnItem{{SOItemID: f.soItemID, Qty: 1, GoodQty: 1}},
			}, 0, allowStockIntegrationTransition)
			errs <- err
		}()
	}
	close(start)
	wg.Wait()
	close(errs)

	successes, failures := 0, 0
	for err := range errs {
		if err == nil {
			successes++
		} else {
			failures++
		}
	}
	if successes != 1 || failures != 1 {
		t.Fatalf("concurrent SR results = %d successes, %d failures, want 1 and 1", successes, failures)
	}
}
