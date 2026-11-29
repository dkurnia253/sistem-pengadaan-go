package service

import (
	"testing"

	"sistem-pengadaan-go/internal/domain"
)

func TestValidateSalesItems(t *testing.T) {
	items := []domain.SalesOrderItem{{ProductID: 1, Qty: 5, UnitPrice: 100}, {ProductID: 1, Qty: 3, UnitPrice: 100}}
	if err := ValidateSalesItems(items); err != ErrDuplicateSOItem {
		t.Fatalf("expected duplicate SO item, got %v", err)
	}
	items[1].ProductID = 2
	items[1].Qty = 0
	if err := ValidateSalesItems(items); err != ErrInvalidSOQty {
		t.Fatalf("expected invalid SO qty, got %v", err)
	}
}

func TestCalculateDeliveryStatus(t *testing.T) {
	items := []domain.SalesOrderItem{{Qty: 10, DeliveredQty: 5}, {Qty: 10, DeliveredQty: 10}}
	if got := CalculateDeliveryStatus(items); got != "Partial Delivered" {
		t.Fatalf("expected Partial Delivered, got %s", got)
	}
	items[0].DeliveredQty = 10
	if got := CalculateDeliveryStatus(items); got != "Delivered" {
		t.Fatalf("expected Delivered, got %s", got)
	}
	if got := CalculateDeliveryStatus(nil); got != "Open" {
		t.Fatalf("expected Open, got %s", got)
	}
}

func TestValidateDeliveryItems(t *testing.T) {
	items := []domain.DeliveryNoteItem{{Qty: 5, RemainingQty: 5}}
	if err := ValidateDeliveryItems(items); err != nil {
		t.Fatalf("expected valid DN item, got %v", err)
	}
	items[0].Qty = 6
	if err := ValidateDeliveryItems(items); err == nil {
		t.Fatal("expected over-shipping error")
	}

	items[0].Qty = 5
	items[0].RemainingQty = 0
	if err := ValidateDeliveryItems(items); err != nil {
		t.Fatalf("expected valid handler request without preloaded remaining qty, got %v", err)
	}

	items[0].Qty = 0
	if err := ValidateDeliveryItems(items); err == nil {
		t.Fatal("expected at least one shipped item error")
	}
}

func TestCalculateAvailableSORemaining(t *testing.T) {
	if got := CalculateAvailableSORemaining(10, 3, 2); got != 5 {
		t.Fatalf("expected 5, got %d", got)
	}
	if got := CalculateAvailableSORemaining(10, 12, 0); got != 0 {
		t.Fatalf("expected 0, got %d", got)
	}
}
