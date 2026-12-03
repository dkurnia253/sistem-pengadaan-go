package service

import (
	"testing"
	"time"

	"sistem-pengadaan-go/internal/db"
	"sistem-pengadaan-go/internal/domain"
)

func TestValidateSalesItems(t *testing.T) {
	items := []domain.SalesOrderItem{{ProductID: 1, Qty: 5, UnitPrice: mustDecimal(t, "100")}, {ProductID: 1, Qty: 3, UnitPrice: mustDecimal(t, "100")}}
	if err := ValidateSalesItems(items); err != ErrDuplicateSOItem {
		t.Fatalf("expected duplicate SO item, got %v", err)
	}
	items[1].ProductID = 2
	items[1].Qty = 0
	if err := ValidateSalesItems(items); err != ErrInvalidSOQty {
		t.Fatalf("expected invalid SO qty, got %v", err)
	}
}

func TestCalculateSalesOrderAmountsUsesPerLineCents(t *testing.T) {
	so := &domain.SalesOrder{Items: []domain.SalesOrderItem{
		{Qty: 1, UnitPrice: mustDecimal(t, "0.05")},
		{Qty: 1, UnitPrice: mustDecimal(t, "0.05")},
	}}
	if err := calculateSalesOrderAmounts(so); err != nil {
		t.Fatalf("calculateSalesOrderAmounts() error = %v", err)
	}
	if !so.Items[0].Subtotal.Equal(mustDecimal(t, "0.05")) ||
		!so.Items[1].Subtotal.Equal(mustDecimal(t, "0.05")) ||
		!so.GrossTotal.Equal(mustDecimal(t, "0.10")) {
		t.Fatalf("unexpected per-line SO totals: %+v", so)
	}

	large := &domain.SalesOrder{Items: []domain.SalesOrderItem{{
		Qty: 2147483647, UnitPrice: mustDecimal(t, "0.01"),
	}}}
	if err := calculateSalesOrderAmounts(large); err != nil || !large.GrossTotal.Equal(mustDecimal(t, "21474836.47")) {
		t.Fatalf("large quantity SO total = %s, error = %v", large.GrossTotal, err)
	}
}

func TestValidateSalesItemsRejectsInvalidFinancialInputAndQuantity(t *testing.T) {
	tests := []struct {
		name string
		item domain.SalesOrderItem
		want error
	}{
		{"too many decimals", domain.SalesOrderItem{ProductID: 1, Qty: 1, UnitPrice: mustDecimal(t, "1.001")}, ErrInvalidPrice},
		{"negative price", domain.SalesOrderItem{ProductID: 1, Qty: 1, UnitPrice: mustDecimal(t, "-0.01")}, ErrInvalidPrice},
		{"qty over PostgreSQL integer", domain.SalesOrderItem{ProductID: 1, Qty: 2147483648, UnitPrice: mustDecimal(t, "1.00")}, ErrInvalidSOQty},
	}
	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			if err := ValidateSalesItems([]domain.SalesOrderItem{test.item}); err != test.want {
				t.Fatalf("ValidateSalesItems() error = %v, want %v", err, test.want)
			}
		})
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

func TestValidateDeliveryDatePreventsBackdating(t *testing.T) {
	today := db.NowWIB()
	if err := ValidateDeliveryDate(today); err != nil {
		t.Fatalf("expected today's date to be valid, got %v", err)
	}
	if err := ValidateDeliveryDate(today.AddDate(0, 0, 1)); err != nil {
		t.Fatalf("expected future delivery date to be valid, got %v", err)
	}
	if err := ValidateDeliveryDate(today.AddDate(0, 0, -1)); err != ErrBackdatedDN {
		t.Fatalf("expected backdated delivery error, got %v", err)
	}
	if err := ValidateDeliveryDate(time.Time{}); err != ErrBackdatedDN {
		t.Fatalf("expected empty delivery date error, got %v", err)
	}
}
