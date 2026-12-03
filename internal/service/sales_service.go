package service

import (
	"context"
	"errors"
	"fmt"
	"strings"
	"time"

	"github.com/shopspring/decimal"

	"sistem-pengadaan-go/internal/db"
	"sistem-pengadaan-go/internal/domain"
	"sistem-pengadaan-go/internal/financial"
	"sistem-pengadaan-go/internal/repository"
)

var (
	ErrCustomerRequired = errors.New("customer wajib dipilih")
	ErrSOItemRequired   = errors.New("minimal satu item SO wajib diisi")
	ErrDuplicateSOItem  = errors.New("produk duplikat tidak diperbolehkan dalam satu SO")
	ErrInvalidSOQty     = errors.New("qty SO harus lebih dari nol")
	ErrBackdatedSO      = errors.New("tanggal SO tidak boleh mundur dari hari ini (WIB)")
	ErrBackdatedDN      = errors.New("tanggal pengiriman tidak boleh mundur dari hari ini (WIB)")
	ErrCourierRequired  = errors.New("nama kurir wajib diisi")
	ErrCancelReasonDN   = errors.New("alasan pembatalan wajib diisi")
	ErrCancelReasonSO   = errors.New("alasan pembatalan SO wajib diisi")
)

type SalesService struct{ repo *repository.SalesRepository }

func NewSalesService(repo *repository.SalesRepository) *SalesService {
	return &SalesService{repo: repo}
}

func (s *SalesService) ListCustomers(ctx context.Context) ([]domain.SalesCustomerOption, error) {
	return s.repo.ListCustomers(ctx)
}
func (s *SalesService) SearchCustomers(ctx context.Context, query string) ([]domain.LookupOption, error) {
	return s.repo.SearchCustomers(ctx, query)
}
func (s *SalesService) ListProducts(ctx context.Context) ([]domain.SalesProductOption, error) {
	return s.repo.ListProducts(ctx)
}
func (s *SalesService) SearchProducts(ctx context.Context, query string) ([]domain.LookupOption, error) {
	return s.repo.SearchProducts(ctx, query)
}
func (s *SalesService) SearchDeliverySalesOrders(ctx context.Context, query string) ([]domain.LookupOption, error) {
	return s.repo.SearchDeliverySalesOrders(ctx, query)
}
func (s *SalesService) ListSalesOrders(ctx context.Context) ([]domain.SalesOrder, error) {
	return s.repo.ListSalesOrders(ctx)
}
func (s *SalesService) GetSalesOrder(ctx context.Context, id int64) (*domain.SalesOrder, error) {
	return s.repo.GetSalesOrder(ctx, id)
}
func (s *SalesService) ListActiveSalesOrdersForDelivery(ctx context.Context) ([]domain.SalesOrder, error) {
	return s.repo.ListActiveSalesOrdersForDelivery(ctx)
}
func (s *SalesService) GetSalesOrderForDelivery(ctx context.Context, id int64) (*domain.SalesOrder, error) {
	return s.repo.GetSalesOrderForDelivery(ctx, id)
}
func (s *SalesService) ListDeliveryNotes(ctx context.Context) ([]domain.DeliveryNote, error) {
	return s.repo.ListDeliveryNotes(ctx)
}
func (s *SalesService) GetDeliveryNote(ctx context.Context, id int64) (*domain.DeliveryNote, error) {
	return s.repo.GetDeliveryNote(ctx, id)
}

func ValidateSalesItems(items []domain.SalesOrderItem) error {
	if len(items) == 0 {
		return ErrSOItemRequired
	}
	seen := make(map[int64]bool, len(items))
	for _, item := range items {
		if item.ProductID <= 0 {
			return ErrProductRequired
		}
		if seen[item.ProductID] {
			return ErrDuplicateSOItem
		}
		seen[item.ProductID] = true
		if item.Qty <= 0 || item.Qty > 1<<31-1 {
			return ErrInvalidSOQty
		}
		if item.UnitPrice.IsNegative() || !financial.FitsNumeric18_2(item.UnitPrice) {
			return ErrInvalidPrice
		}
	}
	return nil
}

func CalculateDeliveryStatus(items []domain.SalesOrderItem) string {
	if len(items) == 0 {
		return "Open"
	}
	delivered := 0
	allComplete := true
	for _, item := range items {
		delivered += item.DeliveredQty
		if item.DeliveredQty < item.Qty {
			allComplete = false
		}
	}
	if delivered > 0 && allComplete {
		return "Delivered"
	}
	if delivered > 0 {
		return "Partial Delivered"
	}
	return "Open"
}

func ValidateSODate(date time.Time) error {
	today := db.NowWIB()
	dateWIB := date.In(db.WIB())
	if dateWIB.Format("2006-01-02") < today.Format("2006-01-02") {
		return ErrBackdatedSO
	}
	return nil
}

func ValidateDeliveryDate(date time.Time) error {
	if date.IsZero() || date.In(db.WIB()).Format("2006-01-02") < db.NowWIB().Format("2006-01-02") {
		return ErrBackdatedDN
	}
	return nil
}

func ValidateDeliveryItems(items []domain.DeliveryNoteItem) error {
	var total int64
	for _, item := range items {
		if item.Qty < 0 || item.Qty > 1<<31-1 {
			return fmt.Errorf("qty pengiriman tidak valid")
		}
		if item.RemainingQty > 0 && item.Qty > item.RemainingQty {
			return fmt.Errorf("qty pengiriman melebihi sisa SO")
		}
		total += int64(item.Qty)
	}
	if total <= 0 {
		return fmt.Errorf("minimal satu item pengiriman harus lebih dari 0")
	}
	return nil
}

func CalculateAvailableSORemaining(qty, deliveredQty, activeQty int) int {
	remaining := qty - deliveredQty - activeQty
	if remaining < 0 {
		return 0
	}
	return remaining
}

func (s *SalesService) CreateSalesOrder(ctx context.Context, so *domain.SalesOrder, actorID int64) error {
	so.Notes = strings.TrimSpace(so.Notes)
	if so.CustomerID <= 0 {
		return ErrCustomerRequired
	}
	if err := ValidateSODate(so.SODate); err != nil {
		return err
	}
	if err := ValidateSalesItems(so.Items); err != nil {
		return err
	}
	if err := calculateSalesOrderAmounts(so); err != nil {
		return err
	}
	return s.repo.CreateSalesOrder(ctx, so, actorID)
}

func (s *SalesService) UpdateSalesOrder(ctx context.Context, so *domain.SalesOrder, actorID int64) error {
	so.Notes = strings.TrimSpace(so.Notes)
	if so.CustomerID <= 0 {
		return ErrCustomerRequired
	}
	if err := ValidateSODate(so.SODate); err != nil {
		return err
	}
	if err := ValidateSalesItems(so.Items); err != nil {
		return err
	}
	if err := calculateSalesOrderAmounts(so); err != nil {
		return err
	}
	return s.repo.UpdateSalesOrder(ctx, so, actorID, transitionValidator(SalesDeliveryStatus))
}

func calculateSalesOrderAmounts(so *domain.SalesOrder) error {
	so.GrossTotal = decimal.Zero
	for i := range so.Items {
		so.Items[i].Subtotal = financial.LineSubtotal(so.Items[i].Qty, so.Items[i].UnitPrice)
		if !financial.FitsNumeric18_2(so.Items[i].Subtotal) {
			return ErrInvalidPrice
		}
		so.GrossTotal = so.GrossTotal.Add(so.Items[i].Subtotal)
	}
	if !financial.FitsNumeric18_2(so.GrossTotal) {
		return ErrInvalidPrice
	}
	return nil
}

func (s *SalesService) CreateDeliveryNote(ctx context.Context, soID int64, deliveryDate time.Time, courierName string, items []domain.DeliveryNoteItem, notes string, actorID int64) (*domain.DeliveryNote, error) {
	if soID <= 0 {
		return nil, fmt.Errorf("Sales Order wajib dipilih")
	}
	if err := ValidateDeliveryDate(deliveryDate); err != nil {
		return nil, err
	}
	courierName = strings.TrimSpace(courierName)
	if courierName == "" {
		return nil, ErrCourierRequired
	}
	if err := ValidateDeliveryItems(items); err != nil {
		return nil, err
	}
	return s.repo.CreateDeliveryNote(ctx, soID, deliveryDate, courierName, items, strings.TrimSpace(notes), actorID)
}
func (s *SalesService) ConfirmDelivered(ctx context.Context, id int64, actorID int64) error {
	return s.repo.ConfirmDelivered(ctx, id, actorID,
		transitionValidator(DeliveryNoteStatus), transitionValidator(SalesDeliveryStatus))
}
func (s *SalesService) CancelDelivered(ctx context.Context, id int64, reason string, actorID int64) error {
	reason = strings.TrimSpace(reason)
	if reason == "" {
		return ErrCancelReasonDN
	}
	return s.repo.CancelDelivered(ctx, id, reason, actorID,
		transitionValidator(DeliveryNoteStatus), transitionValidator(SalesDeliveryStatus))
}

func (s *SalesService) CancelSalesOrder(ctx context.Context, id int64, reason string, actorID int64) error {
	reason = strings.TrimSpace(reason)
	if reason == "" {
		return ErrCancelReasonSO
	}
	return s.repo.CancelSalesOrder(ctx, id, reason, actorID, transitionValidator(SalesOrderStatus))
}
