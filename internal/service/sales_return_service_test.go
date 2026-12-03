package service

import (
	"context"
	"errors"
	"testing"
	"time"

	"sistem-pengadaan-go/internal/db"
	"sistem-pengadaan-go/internal/domain"
)

func TestValidateSalesReturn(t *testing.T) {
	today := db.NowWIB()
	yesterday := today.AddDate(0, 0, -1)

	tests := []struct {
		name      string
		sr        *domain.SalesReturn
		wantErr   error
		wantItems int
	}{
		{
			name: "valid single item with good and defective",
			sr: &domain.SalesReturn{
				SOID:   10,
				SRDate: today,
				Items: []domain.SalesReturnItem{
					{SOItemID: 1, GoodQty: 2, DefectiveQty: 1},
					{SOItemID: 2, GoodQty: 0, DefectiveQty: 0}, // skipped because qty 0
				},
			},
			wantErr:   nil,
			wantItems: 1,
		},
		{
			name: "past SR date rejected",
			sr: &domain.SalesReturn{
				SOID:   10,
				SRDate: yesterday,
				Items:  []domain.SalesReturnItem{{SOItemID: 1, GoodQty: 1}},
			},
			wantErr: ErrPastSRDate,
		},
		{
			name: "duplicate SO item rejected",
			sr: &domain.SalesReturn{
				SOID:   10,
				SRDate: today,
				Items: []domain.SalesReturnItem{
					{SOItemID: 1, GoodQty: 1},
					{SOItemID: 1, DefectiveQty: 1},
				},
			},
			wantErr: ErrDuplicateSRItem,
		},
		{
			name: "negative qty rejected",
			sr: &domain.SalesReturn{
				SOID:   10,
				SRDate: today,
				Items:  []domain.SalesReturnItem{{SOItemID: 1, GoodQty: -1, DefectiveQty: 2}},
			},
			wantErr: ErrInvalidSRQty,
		},
		{
			name: "mismatched explicit qty rejected",
			sr: &domain.SalesReturn{
				SOID:   10,
				SRDate: today,
				Items:  []domain.SalesReturnItem{{SOItemID: 1, Qty: 5, GoodQty: 2, DefectiveQty: 1}},
			},
			wantErr: ErrInvalidSRQty,
		},
		{
			name: "all zero qty rejected",
			sr: &domain.SalesReturn{
				SOID:   10,
				SRDate: today,
				Items:  []domain.SalesReturnItem{{SOItemID: 1, GoodQty: 0, DefectiveQty: 0}},
			},
			wantErr: ErrEmptySRItems,
		},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			err := ValidateSalesReturn(tc.sr)
			if !errors.Is(err, tc.wantErr) {
				t.Fatalf("ValidateSalesReturn() error = %v, want %v", err, tc.wantErr)
			}
			if tc.wantErr == nil && len(tc.sr.Items) != tc.wantItems {
				t.Fatalf("len(sr.Items) = %d, want %d", len(tc.sr.Items), tc.wantItems)
			}
		})
	}
}

func TestCancelSalesReturnRequiresReason(t *testing.T) {
	svc := NewSalesReturnService(nil)
	err := svc.CancelSalesReturn(context.Background(), 1, "   ", 1)
	if !errors.Is(err, ErrSRReasonRequired) {
		t.Fatalf("CancelSalesReturn() error = %v, want ErrSRReasonRequired", err)
	}
}

func TestValidateSalesReturnZeroDateRejected(t *testing.T) {
	err := ValidateSalesReturn(&domain.SalesReturn{
		SOID:   1,
		SRDate: time.Time{},
		Items:  []domain.SalesReturnItem{{SOItemID: 1, GoodQty: 1}},
	})
	if !errors.Is(err, ErrPastSRDate) {
		t.Fatalf("ValidateSalesReturn(zero date) error = %v, want ErrPastSRDate", err)
	}
}
