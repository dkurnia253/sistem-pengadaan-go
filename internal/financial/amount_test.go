package financial

import (
	"errors"
	"testing"

	"github.com/shopspring/decimal"
)

func TestParseAmount(t *testing.T) {
	tests := []struct {
		name    string
		input   string
		want    string
		wantErr error
	}{
		{"integer", "1250", "1250", nil},
		{"two decimals", "12.34", "12.34", nil},
		{"trailing decimal", "12.", "12", nil},
		{"too many decimals", "12.345", "", ErrAmountPrecision},
		{"non-finite", "NaN", "", ErrInvalidAmount},
		{"exponent notation", "1e3", "", ErrInvalidAmount},
		{"empty", " ", "", ErrInvalidAmount},
	}
	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			got, err := ParseAmount(test.input)
			if !errors.Is(err, test.wantErr) {
				t.Fatalf("ParseAmount() error = %v, want %v", err, test.wantErr)
			}
			if err == nil && !got.Equal(decimal.RequireFromString(test.want)) {
				t.Fatalf("ParseAmount() = %s, want %s", got, test.want)
			}
		})
	}
}

func TestFitsNumeric18_2(t *testing.T) {
	tests := []struct {
		value string
		want  bool
	}{
		{"9999999999999999.99", true},
		{"10000000000000000.00", false},
		{"1.001", false},
		{"-1.00", true},
	}
	for _, test := range tests {
		t.Run(test.value, func(t *testing.T) {
			if got := FitsNumeric18_2(decimal.RequireFromString(test.value)); got != test.want {
				t.Fatalf("FitsNumeric18_2(%s) = %t, want %t", test.value, got, test.want)
			}
		})
	}
}

func TestLineSubtotalLargeQuantity(t *testing.T) {
	got := LineSubtotal(2147483647, decimal.RequireFromString("0.01"))
	if !got.Equal(decimal.RequireFromString("21474836.47")) {
		t.Fatalf("LineSubtotal() = %s, want 21474836.47", got)
	}
}
