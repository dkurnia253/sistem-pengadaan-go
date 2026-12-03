package service

import (
	"errors"
	"testing"

	"sistem-pengadaan-go/internal/domain"
)

func TestValidatePurchaseItems(t *testing.T) {
	items := []domain.PurchaseOrderItem{
		{ProductID: 1, Qty: 10, UnitBuyPrice: mustDecimal(t, "100")},
		{ProductID: 1, Qty: 5, UnitBuyPrice: mustDecimal(t, "100")},
	}
	if err := ValidatePurchaseItems(items); err != ErrDuplicatePOItem {
		t.Fatalf("expected duplicate item error, got %v", err)
	}

	items[1].ProductID = 2
	items[1].Qty = 0
	if err := ValidatePurchaseItems(items); err != ErrInvalidPOQty {
		t.Fatalf("expected invalid qty error, got %v", err)
	}
}

func TestValidatePurchaseItemsRejectsScaleAndQuantityOverflow(t *testing.T) {
	tests := []struct {
		name string
		item domain.PurchaseOrderItem
		want error
	}{
		{"too many decimals", domain.PurchaseOrderItem{ProductID: 1, Qty: 1, UnitBuyPrice: mustDecimal(t, "1.001")}, ErrInvalidPrice},
		{"qty over PostgreSQL integer", domain.PurchaseOrderItem{ProductID: 1, Qty: 2147483648, UnitBuyPrice: mustDecimal(t, "1.00")}, ErrInvalidPOQty},
	}
	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			if err := ValidatePurchaseItems([]domain.PurchaseOrderItem{test.item}); err != test.want {
				t.Fatalf("ValidatePurchaseItems() error = %v, want %v", err, test.want)
			}
		})
	}
}

func TestValidatePurchaseOrderRejectionReason(t *testing.T) {
	reason, err := ValidatePurchaseOrderRejectionReason("  Harga tidak sesuai  ")
	if err != nil || reason != "Harga tidak sesuai" {
		t.Fatalf("expected trimmed reason, got %q and %v", reason, err)
	}
	if _, err := ValidatePurchaseOrderRejectionReason(" \t "); !errors.Is(err, ErrRejectReason) {
		t.Fatalf("expected mandatory rejection reason error, got %v", err)
	}
}

func TestCalculateReceiptStatus(t *testing.T) {
	items := []domain.PurchaseOrderItem{
		{Qty: 10, ReceivedGoodQty: 5},
		{Qty: 10, ReceivedGoodQty: 10},
	}
	if got := CalculateReceiptStatus(items); got != "Partial" {
		t.Fatalf("expected Partial, got %s", got)
	}

	items[0].ReceivedGoodQty = 10
	if got := CalculateReceiptStatus(items); got != "Completed" {
		t.Fatalf("expected Completed, got %s", got)
	}

	if got := CalculateReceiptStatus(nil); got != "Open" {
		t.Fatalf("expected Open, got %s", got)
	}
}

func TestValidateReceiveItems(t *testing.T) {
	items := []domain.ReceiveNoteItem{
		{POItemID: 1, ProductID: 1, GoodQty: 4, DefectiveQty: 1, RemainingQty: 5},
	}
	if err := ValidateReceiveItems(items); err != nil {
		t.Fatalf("expected valid receive items, got %v", err)
	}

	items[0].GoodQty = 6
	if err := ValidateReceiveItems(items); err == nil {
		t.Fatal("expected remaining qty validation error")
	}

	items[0].GoodQty = 4
	items[0].RemainingQty = 0
	if err := ValidateReceiveItems(items); err != nil {
		t.Fatalf("expected valid handler request without preloaded remaining qty, got %v", err)
	}

	items[0].GoodQty = 0
	items[0].DefectiveQty = 0
	if err := ValidateReceiveItems(items); err != ErrInvalidRNQty {
		t.Fatalf("expected invalid RN qty, got %v", err)
	}
}

func TestCalculateAvailableStock(t *testing.T) {
	if got := CalculateAvailableStock(100, 30); got != 70 {
		t.Fatalf("expected 70, got %d", got)
	}
	if got := CalculateAvailableStock(20, 30); got != 0 {
		t.Fatalf("expected clamped 0, got %d", got)
	}
}
