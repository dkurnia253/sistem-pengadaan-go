package service

import (
	"context"
	"errors"
	"fmt"
	"math"
	"strings"

	"sistem-pengadaan-go/internal/db"
	"sistem-pengadaan-go/internal/domain"
	"sistem-pengadaan-go/internal/repository"
)

var (
	ErrEmptySRItems     = errors.New("minimal satu item dengan qty retur > 0 wajib diisi")
	ErrDuplicateSRItem  = errors.New("item SO tidak boleh duplikat dalam satu Sales Return")
	ErrInvalidSRQty     = errors.New("qty retur tidak valid")
	ErrPastSRDate       = errors.New("tanggal Sales Return minimal hari ini")
	ErrSRReasonRequired = errors.New("alasan pembatalan wajib diisi")
)

type SalesReturnService struct {
	repo *repository.SalesReturnRepository
}

func NewSalesReturnService(repo *repository.SalesReturnRepository) *SalesReturnService {
	return &SalesReturnService{repo: repo}
}

func (s *SalesReturnService) SearchEligibleSalesOrders(ctx context.Context, query string) ([]domain.LookupOption, error) {
	return s.repo.SearchEligibleSalesOrders(ctx, query)
}

func (s *SalesReturnService) ListEligibleSalesOrders(ctx context.Context) ([]domain.SalesOrder, error) {
	return s.repo.ListEligibleSalesOrders(ctx)
}

func (s *SalesReturnService) GetSalesOrderForReturn(ctx context.Context, soID int64) (*domain.SalesOrder, *domain.SalesReturnInvoiceInfo, error) {
	return s.repo.GetSalesOrderForReturn(ctx, soID)
}

func (s *SalesReturnService) ListSalesReturns(ctx context.Context) ([]domain.SalesReturn, error) {
	return s.repo.ListSalesReturns(ctx)
}

func (s *SalesReturnService) GetSalesReturn(ctx context.Context, id int64) (*domain.SalesReturn, error) {
	return s.repo.GetSalesReturn(ctx, id)
}

func ValidateSalesReturn(sr *domain.SalesReturn) error {
	if sr == nil || sr.SOID <= 0 {
		return fmt.Errorf("Sales Order wajib dipilih")
	}
	if sr.SRDate.IsZero() || sr.SRDate.In(db.WIB()).Format("2006-01-02") < db.NowWIB().Format("2006-01-02") {
		return ErrPastSRDate
	}
	sr.Notes = strings.TrimSpace(sr.Notes)

	seen := make(map[int64]bool, len(sr.Items))
	active := make([]domain.SalesReturnItem, 0, len(sr.Items))
	for _, it := range sr.Items {
		if it.SOItemID <= 0 {
			return fmt.Errorf("item SO tidak valid")
		}
		if seen[it.SOItemID] {
			return ErrDuplicateSRItem
		}
		seen[it.SOItemID] = true

		if it.GoodQty < 0 || it.DefectiveQty < 0 {
			return ErrInvalidSRQty
		}
		total := it.GoodQty + it.DefectiveQty
		if it.Qty == 0 && total == 0 {
			continue
		}
		if total <= 0 || total > math.MaxInt32 || (it.Qty > 0 && it.Qty != total) {
			return ErrInvalidSRQty
		}
		it.Qty = total
		it.Reason = strings.TrimSpace(it.Reason)
		active = append(active, it)
	}
	if len(active) == 0 {
		return ErrEmptySRItems
	}
	sr.Items = active
	return nil
}

func (s *SalesReturnService) CreateSalesReturn(ctx context.Context, sr *domain.SalesReturn, actorID int64) (*domain.SalesReturn, error) {
	if err := ValidateSalesReturn(sr); err != nil {
		return nil, err
	}
	return s.repo.CreateSalesReturn(ctx, sr, actorID, transitionValidator(SalesDeliveryStatus))
}

func (s *SalesReturnService) CancelSalesReturn(ctx context.Context, id int64, reason string, actorID int64) error {
	reason = strings.TrimSpace(reason)
	if reason == "" {
		return ErrSRReasonRequired
	}
	return s.repo.CancelSalesReturn(ctx, id, reason, actorID, transitionValidator(SalesReturnStatus), transitionValidator(SalesDeliveryStatus))
}
