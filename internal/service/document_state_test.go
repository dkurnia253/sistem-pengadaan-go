package service

import (
	"errors"
	"testing"

	"sistem-pengadaan-go/internal/domain"
)

func TestDocumentStatusTransitions(t *testing.T) {
	tests := []struct {
		document DocumentStatus
		states   []string
		allowed  []statusPair
	}{
		{
			document: SalesOrderStatus,
			states:   []string{"Active", "Cancelled"},
			allowed:  []statusPair{{from: "Active", to: "Cancelled"}},
		},
		{
			document: SalesDeliveryStatus,
			states:   []string{"Open", "Partial Delivered", "Delivered"},
			allowed: []statusPair{
				{from: "Open", to: "Partial Delivered"},
				{from: "Open", to: "Delivered"},
				{from: "Partial Delivered", to: "Open"},
				{from: "Partial Delivered", to: "Delivered"},
				{from: "Delivered", to: "Open"},
				{from: "Delivered", to: "Partial Delivered"},
			},
		},
		{
			document: PurchaseApprovalStatus,
			states:   []string{"Pending", "Approved", "Rejected", "Cancelled"},
			allowed: []statusPair{
				{from: "Pending", to: "Approved"},
				{from: "Pending", to: "Rejected"},
				{from: "Rejected", to: "Approved"},
				{from: "Approved", to: "Rejected"},
			},
		},
		{
			document: PurchaseReceiptStatus,
			states:   []string{"Open", "Partial", "Completed"},
			allowed: []statusPair{
				{from: "Open", to: "Partial"},
				{from: "Open", to: "Completed"},
				{from: "Partial", to: "Open"},
				{from: "Partial", to: "Completed"},
				{from: "Completed", to: "Open"},
				{from: "Completed", to: "Partial"},
			},
		},
		{
			document: ReceiveNoteStatus,
			states:   []string{"Posted", "Cancelled"},
			allowed:  []statusPair{{from: "Posted", to: "Cancelled"}},
		},
		{
			document: DeliveryNoteStatus,
			states:   []string{"On Delivery", "Delivered", "Cancelled"},
			allowed: []statusPair{
				{from: "On Delivery", to: "Delivered"},
				{from: "Delivered", to: "Cancelled"},
			},
		},
		{
			document: InvoicePaymentStatus,
			states:   []string{"Menunggu SP2D", "Cair Lunas"},
			allowed: []statusPair{
				{from: "Menunggu SP2D", to: "Cair Lunas"},
				{from: "Cair Lunas", to: "Menunggu SP2D"},
			},
		},
	}

	for _, test := range tests {
		t.Run(string(test.document), func(t *testing.T) {
			allowed := make(map[statusPair]bool, len(test.allowed))
			for _, transition := range test.allowed {
				allowed[transition] = true
			}
			for _, from := range test.states {
				for _, to := range test.states {
					want := from == to || allowed[statusPair{from: from, to: to}]
					if got := CanTransition(test.document, from, to); got != want {
						t.Errorf("CanTransition(%q, %q, %q) = %t, want %t", test.document, from, to, got, want)
					}
					err := Transition(test.document, from, to)
					if want && err != nil {
						t.Errorf("Transition(%q, %q, %q) error = %v, want nil", test.document, from, to, err)
					}
					if !want && !errors.Is(err, domain.ErrIllegalStatusTransition) {
						t.Errorf("Transition(%q, %q, %q) error = %v, want ErrIllegalStatusTransition", test.document, from, to, err)
					}
				}
			}
		})
	}
}

func TestCanTransitionRejectsUnknownStatesAndDocuments(t *testing.T) {
	for _, test := range []struct {
		document DocumentStatus
		from     string
		to       string
	}{
		{SalesOrderStatus, "Unknown", "Unknown"},
		{SalesOrderStatus, "Active", "Unknown"},
		{"Unknown", "Open", "Open"},
	} {
		if CanTransition(test.document, test.from, test.to) {
			t.Errorf("CanTransition(%q, %q, %q) = true, want false", test.document, test.from, test.to)
		}
	}
}
