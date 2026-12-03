package financial

import (
	"errors"
	"fmt"
	"regexp"
	"strings"

	"github.com/shopspring/decimal"
)

var (
	ErrInvalidAmount   = errors.New("nilai harus berupa angka valid")
	ErrAmountPrecision = errors.New("nilai maksimal dua angka di belakang koma")
	amountPattern      = regexp.MustCompile(`^[+-]?\d+(?:\.\d*)?$`)
)

func ParseAmount(raw string) (decimal.Decimal, error) {
	raw = strings.TrimSpace(raw)
	if len(raw) > 32 || !amountPattern.MatchString(raw) {
		return decimal.Zero, ErrInvalidAmount
	}
	if _, fraction, hasDecimal := strings.Cut(raw, "."); hasDecimal && len(fraction) > 2 {
		return decimal.Zero, ErrAmountPrecision
	}
	if strings.HasSuffix(raw, ".") {
		raw = strings.TrimSuffix(raw, ".")
	}
	amount, err := decimal.NewFromString(raw)
	if err != nil {
		return decimal.Zero, fmt.Errorf("%w: %w", ErrInvalidAmount, err)
	}
	return amount, nil
}

func HasCentPrecision(amount decimal.Decimal) bool {
	return amount.Exponent() >= -2
}

func LineSubtotal(qty int, unitPrice decimal.Decimal) decimal.Decimal {
	return unitPrice.Mul(decimal.NewFromInt(int64(qty))).Round(2)
}

func FitsNumeric18_2(amount decimal.Decimal) bool {
	return HasCentPrecision(amount) && amount.Abs().LessThan(decimal.NewFromInt(10_000_000_000_000_000))
}

func FitsNumeric6_2(amount decimal.Decimal) bool {
	return HasCentPrecision(amount) && amount.Abs().LessThan(decimal.NewFromInt(10_000))
}
