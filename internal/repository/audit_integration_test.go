package repository

import (
	"context"
	"testing"
	"time"

	"sistem-pengadaan-go/internal/audit"
	"sistem-pengadaan-go/internal/domain"

	"github.com/shopspring/decimal"
)

func TestAuditRecordCommitAndRollback(t *testing.T) {
	pool := newStockIntegrationPool(t)
	fixture := createStockIntegrationFixture(t, pool)
	t.Cleanup(func() {
		if _, err := pool.Exec(context.Background(), `DELETE FROM cdt.product_prices WHERE product_id=$1`, fixture.productID); err != nil {
			t.Errorf("cleanup product price fixture: %v", err)
		}
		if _, err := pool.Exec(context.Background(), `DELETE FROM cdt.audit_log WHERE entity_type='product_price' AND entity_id=$1`, fixture.productID); err != nil {
			t.Errorf("cleanup product price audit entries: %v", err)
		}
	})
	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()
	entityID := time.Now().UnixNano()
	entry := audit.Entry{
		Action: "integration.test", EntityType: "integration_test", EntityID: entityID,
		After: map[string]bool{"recorded": true},
	}

	tx, err := pool.Begin(ctx)
	if err != nil {
		t.Fatalf("begin committed audit transaction: %v", err)
	}
	if err := audit.Record(audit.WithRemoteAddress(ctx, "192.0.2.10:4321"), tx, entry); err != nil {
		_ = tx.Rollback(ctx)
		t.Fatalf("record audit entry: %v", err)
	}
	if err := tx.Commit(ctx); err != nil {
		t.Fatalf("commit audit transaction: %v", err)
	}
	t.Cleanup(func() {
		if _, err := pool.Exec(context.Background(), `
			DELETE FROM cdt.audit_log WHERE entity_type=$1 AND entity_id=$2`,
			entry.EntityType, entityID); err != nil {
			t.Errorf("cleanup audit test entry: %v", err)
		}
	})

	var recorded bool
	if err := pool.QueryRow(ctx, `
		SELECT after_data->>'recorded'='true'
		FROM cdt.audit_log WHERE entity_type=$1 AND entity_id=$2`,
		entry.EntityType, entityID).Scan(&recorded); err != nil {
		t.Fatalf("read committed audit entry: %v", err)
	}
	if !recorded {
		t.Fatal("committed audit entry did not retain JSON data")
	}

	var count int
	priceRepo := NewMasterRepository(pool)
	price := &domain.ProductPrice{
		ProductID: fixture.productID, BuyPrice: decimal.NewFromInt(100),
		MarginPercent: decimal.NewFromInt(10), SellPrice: decimal.NewFromInt(110),
	}
	if err := priceRepo.UpsertProductPrice(ctx, price, 0); err != nil {
		t.Fatalf("create product price with audit event: %v", err)
	}
	var priceAction string
	if err := pool.QueryRow(ctx, `
		SELECT action FROM cdt.audit_log
		WHERE entity_type='product_price' AND entity_id=$1 AND action='master_price.created'`,
		fixture.productID).Scan(&priceAction); err != nil {
		t.Fatalf("read product price audit event: %v", err)
	}
	if priceAction != "master_price.created" {
		t.Fatalf("product price audit action = %q, want master_price.created", priceAction)
	}
	if err := priceRepo.DeleteProductPrice(ctx, fixture.productID, 0); err != nil {
		t.Fatalf("delete product price with audit event: %v", err)
	}
	if err := pool.QueryRow(ctx, `
		SELECT COUNT(*) FROM cdt.audit_log
		WHERE entity_type='product_price' AND entity_id=$1 AND action='master_price.deleted'`,
		fixture.productID).Scan(&count); err != nil {
		t.Fatalf("read product price deletion audit event: %v", err)
	}
	if count != 1 {
		t.Fatalf("product price deletion audit rows = %d, want 1", count)
	}

	rollbackID := entityID + 1
	rollbackTx, err := pool.Begin(ctx)
	if err != nil {
		t.Fatalf("begin rolled-back audit transaction: %v", err)
	}
	if err := audit.Record(ctx, rollbackTx, audit.Entry{
		Action: "integration.rollback", EntityType: "integration_test", EntityID: rollbackID,
	}); err != nil {
		_ = rollbackTx.Rollback(ctx)
		t.Fatalf("record audit entry before rollback: %v", err)
	}
	if err := rollbackTx.Rollback(ctx); err != nil {
		t.Fatalf("rollback audit transaction: %v", err)
	}
	count = 0
	if err := pool.QueryRow(ctx, `
		SELECT COUNT(*) FROM cdt.audit_log WHERE entity_type=$1 AND entity_id=$2`,
		"integration_test", rollbackID).Scan(&count); err != nil {
		t.Fatalf("check rolled-back audit entry: %v", err)
	}
	if count != 0 {
		t.Fatalf("rolled-back transaction left %d audit entries", count)
	}
}
