package service

import (
	"testing"

	"github.com/shopspring/decimal"
)

func TestCalculateSellPriceRoundsHalfUp(t *testing.T) {
	tests := []struct {
		buyPrice string
		margin   string
		want     string
	}{
		{"0.05", "50", "0.08"},
		{"1.01", "10", "1.11"},
		{"0.01", "50", "0.02"},
		{"9999999999999999.99", "0", "9999999999999999.99"},
	}
	for _, test := range tests {
		t.Run(test.buyPrice+"_"+test.margin, func(t *testing.T) {
			got := calculateSellPrice(decimal.RequireFromString(test.buyPrice), decimal.RequireFromString(test.margin))
			if !got.Equal(decimal.RequireFromString(test.want)) {
				t.Fatalf("calculateSellPrice() = %s, want %s", got, test.want)
			}
		})
	}
}
