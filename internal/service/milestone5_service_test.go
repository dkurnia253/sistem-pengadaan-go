package service

import (
	"errors"
	"testing"
	"time"

	"github.com/shopspring/decimal"

	"sistem-pengadaan-go/internal/db"
	"sistem-pengadaan-go/internal/domain"
)

func mustDecimal(t *testing.T, value string) decimal.Decimal {
	t.Helper()
	result, err := decimal.NewFromString(value)
	if err != nil {
		t.Fatalf("parse decimal %q: %v", value, err)
	}
	return result
}

func assertDecimal(t *testing.T, field string, got decimal.Decimal, want string) {
	t.Helper()
	expected := mustDecimal(t, want)
	if !got.Equal(expected) {
		t.Errorf("%s = %s, want %s", field, got, expected)
	}
}

func TestCalculateInvoiceTaxRoundsPerLine(t *testing.T) {
	tests := []struct {
		name      string
		items     []domain.SalesOrderItem
		ppnRate   string
		pph22Rate string
		taxType   string
		wantGross string
		wantDPP   string
		wantPPN   string
		wantPPh22 string
		wantNet   string
	}{
		{
			name:      "WAPU",
			items:     []domain.SalesOrderItem{{Qty: 1, UnitPrice: mustDecimal(t, "1110000.00")}},
			ppnRate:   "11",
			pph22Rate: "1.5",
			taxType:   "WAPU",
			wantGross: "1110000.00",
			wantDPP:   "1000000.00",
			wantPPN:   "110000.00",
			wantPPh22: "15000.00",
			wantNet:   "985000.00",
		},
		{
			name:      "Non-WAPU with custom rate",
			items:     []domain.SalesOrderItem{{Qty: 1, UnitPrice: mustDecimal(t, "1120000.00")}},
			ppnRate:   "12",
			pph22Rate: "1.5",
			taxType:   "NON_WAPU",
			wantGross: "1120000.00",
			wantDPP:   "1000000.00",
			wantPPN:   "120000.00",
			wantPPh22: "15000.00",
			wantNet:   "1105000.00",
		},
		{
			name: "half-up ties are rounded per line",
			items: []domain.SalesOrderItem{
				{Qty: 1, UnitPrice: mustDecimal(t, "0.05")},
				{Qty: 1, UnitPrice: mustDecimal(t, "0.05")},
			},
			ppnRate:   "11",
			pph22Rate: "50",
			taxType:   "WAPU",
			wantGross: "0.10",
			wantDPP:   "0.10",
			wantPPN:   "0.00",
			wantPPh22: "0.06",
			wantNet:   "0.04",
		},
		{
			name:      "maximum PostgreSQL integer quantity",
			items:     []domain.SalesOrderItem{{Qty: 2147483647, UnitPrice: mustDecimal(t, "0.01")}},
			ppnRate:   "0",
			pph22Rate: "0",
			taxType:   "NON_WAPU",
			wantGross: "21474836.47",
			wantDPP:   "21474836.47",
			wantPPN:   "0.00",
			wantPPh22: "0.00",
			wantNet:   "21474836.47",
		},
	}
	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			amounts, err := CalculateInvoiceTax(test.items, mustDecimal(t, test.ppnRate), mustDecimal(t, test.pph22Rate), test.taxType)
			if err != nil {
				t.Fatalf("CalculateInvoiceTax() error = %v", err)
			}
			assertDecimal(t, "gross", amounts.Gross, test.wantGross)
			assertDecimal(t, "DPP", amounts.DPP, test.wantDPP)
			assertDecimal(t, "PPN", amounts.PPNAmount, test.wantPPN)
			assertDecimal(t, "PPh 22", amounts.PPh22Amount, test.wantPPh22)
			assertDecimal(t, "net", amounts.NetAmount, test.wantNet)
		})
	}
}

func TestCalculateInvoiceTaxRejectsInvalidInputs(t *testing.T) {
	items := []domain.SalesOrderItem{{Qty: 1, UnitPrice: mustDecimal(t, "1.00")}}
	tests := []struct {
		name      string
		items     []domain.SalesOrderItem
		ppnRate   decimal.Decimal
		pph22Rate decimal.Decimal
		taxType   string
	}{
		{"empty items", nil, decimal.Zero, decimal.Zero, "WAPU"},
		{"invalid tax type", items, decimal.Zero, decimal.Zero, "OTHER"},
		{"negative rate", items, mustDecimal(t, "-1"), decimal.Zero, "WAPU"},
		{"rate with excess precision", items, mustDecimal(t, "1.001"), decimal.Zero, "WAPU"},
		{"rate beyond database range", items, mustDecimal(t, "10000"), decimal.Zero, "WAPU"},
		{"negative WAPU net", items, decimal.Zero, mustDecimal(t, "101"), "WAPU"},
		{"qty over PostgreSQL integer", []domain.SalesOrderItem{{Qty: 2147483648, UnitPrice: mustDecimal(t, "1.00")}}, decimal.Zero, decimal.Zero, "WAPU"},
		{
			"invoice total beyond database range",
			[]domain.SalesOrderItem{
				{Qty: 1, UnitPrice: mustDecimal(t, "9999999999999999.99")},
				{Qty: 1, UnitPrice: mustDecimal(t, "0.01")},
			},
			decimal.Zero, decimal.Zero, "WAPU",
		},
	}
	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			if _, err := CalculateInvoiceTax(test.items, test.ppnRate, test.pph22Rate, test.taxType); err == nil {
				t.Fatal("expected invalid input error")
			}
		})
	}
}

func TestValidateInvoiceEligibility(t *testing.T) {
	if err := ValidateInvoiceEligibility(true, "Delivered", false, false, false); err != nil {
		t.Fatalf("expected eligible, got %v", err)
	}
	tests := []struct {
		name                             string
		active                           bool
		status                           string
		incomplete, onDelivery, invoiced bool
	}{
		{"inactive", false, "Delivered", false, false, false},
		{"not delivered", true, "Partial Delivered", false, false, false},
		{"incomplete", true, "Delivered", true, false, false},
		{"active dn", true, "Delivered", false, true, false},
		{"duplicate", true, "Delivered", false, false, true},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if err := ValidateInvoiceEligibility(tt.active, tt.status, tt.incomplete, tt.onDelivery, tt.invoiced); err == nil {
				t.Fatal("expected eligibility error")
			}
		})
	}
}

func TestAggregateDashboard(t *testing.T) {
	d := AggregateDashboard(mustDecimal(t, "1000.01"), mustDecimal(t, "800.02"), mustDecimal(t, "500.03"), 2, 1, mustDecimal(t, "300.04"))
	if !d.ContractAmount.Equal(mustDecimal(t, "1000.01")) ||
		!d.IssuedAmount.Equal(mustDecimal(t, "800.02")) ||
		!d.SettledAmount.Equal(mustDecimal(t, "500.03")) ||
		d.PendingCount != 2 || d.SettledCount != 1 || !d.PendingAmount.Equal(mustDecimal(t, "300.04")) {
		t.Fatalf("unexpected dashboard metrics: %+v", d)
	}
}

func TestApplyDashboardProfit(t *testing.T) {
	d := &domain.DashboardData{
		IssuedAmount:     mustDecimal(t, "1000.00"),
		ApprovedPOAmount: mustDecimal(t, "400.00"),
		SettledAmount:    mustDecimal(t, "900.00"),
		SettledPOCost:    mustDecimal(t, "500.00"),
	}
	ApplyDashboardProfit(d, mustDecimal(t, "900.00"))
	if !d.GrossProfit.Equal(mustDecimal(t, "600.00")) || !d.GrossMargin.Equal(mustDecimal(t, "60")) ||
		!d.NetProfit.Equal(mustDecimal(t, "500.00")) || !d.NetMargin.Equal(mustDecimal(t, "56")) ||
		!d.TotalProfit.Equal(mustDecimal(t, "400.00")) || !d.TotalMarginPercent.Equal(mustDecimal(t, "44")) {
		t.Fatalf("unexpected PO vs invoice profit metrics: %+v", d)
	}

	empty := &domain.DashboardData{ApprovedPOAmount: mustDecimal(t, "100.00")}
	ApplyDashboardProfit(empty, decimal.Zero)
	if !empty.GrossMargin.IsZero() || !empty.NetMargin.IsZero() || !empty.TotalMarginPercent.IsZero() ||
		!empty.GrossProfit.Equal(mustDecimal(t, "-100.00")) || !empty.NetProfit.Equal(mustDecimal(t, "-100.00")) {
		t.Fatalf("unexpected zero-revenue profit metrics: %+v", empty)
	}
}

func TestValidateDashboardRange(t *testing.T) {
	start := time.Date(2026, 11, 30, 0, 0, 0, 0, db.WIB())
	end := start.AddDate(0, 0, 1)
	if err := ValidateDashboardRange(domain.DashboardFilter{StartDate: &start, EndDate: &end}); err != nil {
		t.Fatalf("valid date range: %v", err)
	}
	if err := ValidateDashboardRange(domain.DashboardFilter{StartDate: &end, EndDate: &start}); !errors.Is(err, ErrInvalidDashboardRange) {
		t.Fatal("expected reversed date range to fail")
	}
	if err := ValidateDashboardRange(domain.DashboardFilter{}); err != nil {
		t.Fatalf("empty date range: %v", err)
	}
}

func TestValidateInvoiceDateRequiresTodayInWIB(t *testing.T) {
	today := db.NowWIB()
	if err := ValidateInvoiceDate(today); err != nil {
		t.Fatalf("expected today's date to be valid, got %v", err)
	}
	for _, date := range []time.Time{today.AddDate(0, 0, -1), today.AddDate(0, 0, 1), time.Time{}} {
		if err := ValidateInvoiceDate(date); err != ErrInvoiceDateNotToday {
			t.Fatalf("expected not-today error for %v, got %v", date, err)
		}
	}
}
