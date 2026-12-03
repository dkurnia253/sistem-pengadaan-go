package repository

import (
	"strings"
	"testing"
)

func TestSortedUniqueIDs(t *testing.T) {
	input := []int64{9, 2, 9, 4, 2}
	got := sortedUniqueIDs(input)
	want := []int64{2, 4, 9}
	if len(got) != len(want) {
		t.Fatalf("sortedUniqueIDs() = %v, want %v", got, want)
	}
	for i := range want {
		if got[i] != want[i] {
			t.Fatalf("sortedUniqueIDs() = %v, want %v", got, want)
		}
	}
}

func TestValidateAvailableStock(t *testing.T) {
	stock := warehouseStockLevels{good: 8, reserved: 3}
	if err := validateAvailableStock(7, stock, 5); err != nil {
		t.Fatalf("expected available stock to pass, got %v", err)
	}

	err := validateAvailableStock(7, stock, 6)
	if err == nil || !strings.Contains(err.Error(), "tersedia 5, dibutuhkan 6") {
		t.Fatalf("expected clear insufficient-stock error, got %v", err)
	}
}

func TestValidateReceiveNoteCancellationStock(t *testing.T) {
	tests := []struct {
		name         string
		stock        warehouseStockLevels
		goodQty      int
		defectiveQty int
		wantErr      string
	}{
		{
			name:    "enough good and defective stock",
			stock:   warehouseStockLevels{good: 5, defective: 2, reserved: 1},
			goodQty: 4, defectiveQty: 2,
		},
		{
			name:    "good stock is reserved",
			stock:   warehouseStockLevels{good: 5, defective: 2, reserved: 2},
			goodQty: 4, defectiveQty: 1, wantErr: "baik tersedia 3",
		},
		{
			name:    "defective stock was consumed",
			stock:   warehouseStockLevels{good: 5, defective: 1, reserved: 0},
			goodQty: 4, defectiveQty: 2, wantErr: "rusak tersedia 1",
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			err := validateReceiveNoteCancellationStock(12, tt.stock, tt.goodQty, tt.defectiveQty)
			if tt.wantErr == "" {
				if err != nil {
					t.Fatalf("expected sufficient stock, got %v", err)
				}
				return
			}
			if err == nil || !strings.Contains(err.Error(), tt.wantErr) {
				t.Fatalf("expected %q in insufficient-stock error, got %v", tt.wantErr, err)
			}
		})
	}
}
