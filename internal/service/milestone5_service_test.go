package service

import (
	"errors"
	"testing"
	"time"

	"sistem-pengadaan-go/internal/db"
	"sistem-pengadaan-go/internal/domain"
)

func TestCalculateInvoiceTaxWAPU(t *testing.T) {
	dpp, ppn, pph, net := CalculateInvoiceTax(1110000, 11, 1.5, "WAPU")
	if dpp != 1000000 || ppn != 110000 || pph != 15000 || net != 985000 {
		t.Fatalf("unexpected WAPU result: dpp=%v ppn=%v pph=%v net=%v", dpp, ppn, pph, net)
	}
}

func TestCalculateInvoiceTaxNonWAPUAndCustomRate(t *testing.T) {
	dpp, ppn, pph, net := CalculateInvoiceTax(1120000, 12, 1.5, "NON_WAPU")
	if dpp != 1000000 || ppn != 120000 || pph != 15000 || net != 1105000 {
		t.Fatalf("unexpected custom NON-WAPU result: dpp=%v ppn=%v pph=%v net=%v", dpp, ppn, pph, net)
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
	d := AggregateDashboard(1000, 800, 500, 2, 1, 300)
	if d.ContractAmount != 1000 || d.IssuedAmount != 800 || d.SettledAmount != 500 ||
		d.PendingCount != 2 || d.SettledCount != 1 || d.PendingAmount != 300 {
		t.Fatalf("unexpected dashboard metrics: %+v", d)
	}
}

func TestApplyDashboardProfit(t *testing.T) {
	d := &domain.DashboardData{
		IssuedAmount:     1000,
		ApprovedPOAmount: 400,
		SettledAmount:    900,
		SettledPOCost:    500,
	}
	ApplyDashboardProfit(d, 900)
	if d.GrossProfit != 600 || d.GrossMargin != 60 ||
		d.NetProfit != 500 || d.NetMargin != 500.0/900*100 ||
		d.TotalProfit != 400 || d.TotalMarginPercent != 400.0/900*100 {
		t.Fatalf("unexpected PO vs invoice profit metrics: %+v", d)
	}

	empty := &domain.DashboardData{ApprovedPOAmount: 100}
	ApplyDashboardProfit(empty, 0)
	if empty.GrossMargin != 0 || empty.NetMargin != 0 || empty.TotalMarginPercent != 0 ||
		empty.GrossProfit != -100 || empty.NetProfit != -100 {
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
