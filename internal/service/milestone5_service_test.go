package service

import "testing"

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
