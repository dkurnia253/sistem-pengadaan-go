package service

import (
	"context"
	"errors"
	"fmt"
	"strings"

	"github.com/shopspring/decimal"

	"sistem-pengadaan-go/internal/domain"
	"sistem-pengadaan-go/internal/financial"
	"sistem-pengadaan-go/internal/repository"
)

var (
	ErrVendorRequiredPO = errors.New("vendor wajib dipilih")
	ErrPOItemRequired   = errors.New("minimal satu item PO wajib diisi")
	ErrDuplicatePOItem  = errors.New("produk duplikat tidak diperbolehkan dalam satu PO")
	ErrInvalidPOQty     = errors.New("qty PO harus lebih dari nol")
	ErrInvalidRNQty     = errors.New("qty Receive Note tidak valid")
	ErrCancelReason     = errors.New("alasan pembatalan wajib diisi")
	ErrRejectReason     = errors.New("alasan penolakan wajib diisi")
	ErrSORequired       = errors.New("Sales Order wajib dipilih untuk PO SO_LINKED")
)

type PurchasingService struct {
	repo *repository.PurchasingRepository
}

func NewPurchasingService(repo *repository.PurchasingRepository) *PurchasingService {
	return &PurchasingService{repo: repo}
}

func (s *PurchasingService) SearchVendors(ctx context.Context, query string) ([]domain.LookupOption, error) {
	return s.repo.SearchVendors(ctx, query)
}
func (s *PurchasingService) SearchProducts(ctx context.Context, query string, vendorID int64) ([]domain.LookupOption, error) {
	return s.repo.SearchProducts(ctx, query, vendorID)
}
func (s *PurchasingService) SearchActiveSalesOrders(ctx context.Context, query string) ([]domain.LookupOption, error) {
	return s.repo.SearchActiveSalesOrders(ctx, query)
}
func (s *PurchasingService) SearchEligiblePurchaseOrders(ctx context.Context, query string) ([]domain.LookupOption, error) {
	return s.repo.SearchEligiblePurchaseOrders(ctx, query)
}

func ValidatePurchaseItems(items []domain.PurchaseOrderItem) error {
	if len(items) == 0 {
		return ErrPOItemRequired
	}
	seen := make(map[int64]bool, len(items))
	for _, item := range items {
		if item.ProductID <= 0 {
			return ErrProductRequired
		}
		if seen[item.ProductID] {
			return ErrDuplicatePOItem
		}
		seen[item.ProductID] = true
		if item.Qty <= 0 || item.Qty > 1<<31-1 {
			return ErrInvalidPOQty
		}
		if item.UnitBuyPrice.IsNegative() || !financial.FitsNumeric18_2(item.UnitBuyPrice) {
			return ErrInvalidPrice
		}
	}
	return nil
}

func CalculateReceiptStatus(items []domain.PurchaseOrderItem) string {
	if len(items) == 0 {
		return "Open"
	}
	received := 0
	allComplete := true
	for _, item := range items {
		lineReceived := item.ReceivedGoodQty + item.ReceivedDefective
		received += lineReceived
		if lineReceived < item.Qty {
			allComplete = false
		}
	}
	if received > 0 && allComplete {
		return "Completed"
	}
	if received > 0 {
		return "Partial"
	}
	return "Open"
}

func ValidateReceiveItems(items []domain.ReceiveNoteItem) error {
	var total int64
	for _, item := range items {
		if item.POItemID <= 0 {
			return ErrInvalidRNQty
		}
		if item.GoodQty < 0 || item.DefectiveQty < 0 ||
			item.GoodQty > 1<<31-1 || item.DefectiveQty > 1<<31-1 {
			return ErrInvalidRNQty
		}
		if item.GoodQty > (1<<31-1)-item.DefectiveQty {
			return ErrInvalidRNQty
		}
		qty := item.GoodQty + item.DefectiveQty
		if qty > 1<<31-1 {
			return ErrInvalidRNQty
		}
		if item.RemainingQty > 0 && qty > item.RemainingQty {
			return fmt.Errorf("qty penerimaan melebihi sisa PO untuk produk ID %d", item.ProductID)
		}
		total += int64(qty)
	}
	if total <= 0 {
		return ErrInvalidRNQty
	}
	return nil
}

func ValidatePurchaseOrderRejectionReason(reason string) (string, error) {
	reason = strings.TrimSpace(reason)
	if reason == "" {
		return "", ErrRejectReason
	}
	return reason, nil
}

func CalculateAvailableStock(goodQty, reservedQty int) int {
	available := goodQty - reservedQty
	if available < 0 {
		return 0
	}
	return available
}

func (s *PurchasingService) ListVendors(ctx context.Context) ([]domain.Vendor, error) {
	return s.repo.ListVendors(ctx)
}
func (s *PurchasingService) ListPurchaseProducts(ctx context.Context) ([]domain.PurchaseProductOption, error) {
	return s.repo.ListPurchaseProducts(ctx)
}
func (s *PurchasingService) ListActiveSalesOrders(ctx context.Context) ([]domain.SalesOrderOption, error) {
	return s.repo.ListActiveSalesOrders(ctx)
}
func (s *PurchasingService) ListPurchaseOrderItemsFromSO(ctx context.Context, soID, vendorID int64) ([]domain.PurchaseOrderItemOption, error) {
	if soID <= 0 || vendorID <= 0 {
		return nil, fmt.Errorf("Sales Order dan vendor wajib dipilih")
	}
	return s.repo.ListPurchaseOrderItemsFromSO(ctx, soID, vendorID)
}
func (s *PurchasingService) ListPurchaseOrders(ctx context.Context) ([]domain.PurchaseOrder, error) {
	return s.repo.ListPurchaseOrders(ctx)
}
func (s *PurchasingService) GetPurchaseOrder(ctx context.Context, id int64) (*domain.PurchaseOrder, error) {
	return s.repo.GetPurchaseOrder(ctx, id)
}
func (s *PurchasingService) ListEligiblePurchaseOrders(ctx context.Context) ([]domain.PurchaseOrder, error) {
	return s.repo.ListEligiblePurchaseOrders(ctx)
}
func (s *PurchasingService) ListReceiveNotes(ctx context.Context) ([]domain.ReceiveNote, error) {
	return s.repo.ListReceiveNotes(ctx)
}
func (s *PurchasingService) GetReceiveNote(ctx context.Context, id int64) (*domain.ReceiveNote, error) {
	return s.repo.GetReceiveNote(ctx, id)
}
func (s *PurchasingService) ListWarehouseStocks(ctx context.Context) ([]domain.WarehouseStock, error) {
	return s.repo.ListWarehouseStocks(ctx)
}
func (s *PurchasingService) ListStockMovements(ctx context.Context, productID int64) ([]domain.StockMovement, error) {
	return s.repo.ListStockMovements(ctx, productID)
}

func (s *PurchasingService) CreatePurchaseOrder(ctx context.Context, po *domain.PurchaseOrder, actorID int64) error {
	po.POType = strings.TrimSpace(po.POType)
	po.Notes = strings.TrimSpace(po.Notes)
	if po.VendorID <= 0 {
		return ErrVendorRequiredPO
	}
	if po.POType != "SO_LINKED" && po.POType != "STOCK_INVENTORY" {
		return fmt.Errorf("mode PO tidak valid")
	}
	if po.POType == "SO_LINKED" && po.SOID <= 0 {
		return ErrSORequired
	}
	if po.POType == "STOCK_INVENTORY" {
		if err := ValidatePurchaseItems(po.Items); err != nil {
			return err
		}
	}
	po.TotalAmount = decimal.Zero
	if po.POType == "STOCK_INVENTORY" {
		for i := range po.Items {
			po.Items[i].Subtotal = financial.LineSubtotal(po.Items[i].Qty, po.Items[i].UnitBuyPrice)
			if !financial.FitsNumeric18_2(po.Items[i].Subtotal) {
				return ErrInvalidPrice
			}
			po.TotalAmount = po.TotalAmount.Add(po.Items[i].Subtotal)
		}
	}
	if !financial.FitsNumeric18_2(po.TotalAmount) {
		return ErrInvalidPrice
	}
	return s.repo.CreatePurchaseOrder(ctx, po, actorID)
}

func (s *PurchasingService) UpdatePurchaseOrder(ctx context.Context, po *domain.PurchaseOrder, actorID int64) error {
	po.POType = strings.TrimSpace(po.POType)
	po.Notes = strings.TrimSpace(po.Notes)
	if po.VendorID <= 0 {
		return ErrVendorRequiredPO
	}
	if po.POType != "SO_LINKED" && po.POType != "STOCK_INVENTORY" {
		return fmt.Errorf("mode PO tidak valid")
	}
	if po.POType == "SO_LINKED" && po.SOID <= 0 {
		return ErrSORequired
	}
	if po.POType == "STOCK_INVENTORY" {
		if err := ValidatePurchaseItems(po.Items); err != nil {
			return err
		}
	}
	po.TotalAmount = decimal.Zero
	if po.POType == "STOCK_INVENTORY" {
		for i := range po.Items {
			po.Items[i].Subtotal = financial.LineSubtotal(po.Items[i].Qty, po.Items[i].UnitBuyPrice)
			if !financial.FitsNumeric18_2(po.Items[i].Subtotal) {
				return ErrInvalidPrice
			}
			po.TotalAmount = po.TotalAmount.Add(po.Items[i].Subtotal)
		}
	}
	if !financial.FitsNumeric18_2(po.TotalAmount) {
		return ErrInvalidPrice
	}
	return s.repo.UpdatePurchaseOrder(ctx, po, actorID)
}

func (s *PurchasingService) ApprovePurchaseOrder(ctx context.Context, id int64, actorID int64) error {
	return s.repo.SetPurchaseOrderStatus(ctx, id, "Approved", "", actorID, transitionValidator(PurchaseApprovalStatus))
}
func (s *PurchasingService) RejectPurchaseOrder(ctx context.Context, id int64, reason string, actorID int64) error {
	reason, err := ValidatePurchaseOrderRejectionReason(reason)
	if err != nil {
		return err
	}
	return s.repo.SetPurchaseOrderStatus(ctx, id, "Rejected", reason, actorID, transitionValidator(PurchaseApprovalStatus))
}
func (s *PurchasingService) CreateReceiveNote(ctx context.Context, poID int64, suratJalan, notes string, items []domain.ReceiveNoteItem, actorID int64) (*domain.ReceiveNote, error) {
	suratJalan = strings.TrimSpace(suratJalan)
	notes = strings.TrimSpace(notes)
	if poID <= 0 {
		return nil, fmt.Errorf("Purchase Order wajib dipilih")
	}
	if err := ValidateReceiveItems(items); err != nil {
		return nil, err
	}
	for i := range items {
		items[i].Notes = strings.TrimSpace(items[i].Notes)
	}
	return s.repo.CreateReceiveNote(ctx, poID, suratJalan, notes, items, actorID,
		transitionValidator(PurchaseReceiptStatus))
}
func (s *PurchasingService) CancelReceiveNote(ctx context.Context, id int64, reason string, actorID int64) error {
	reason = strings.TrimSpace(reason)
	if reason == "" {
		return ErrCancelReason
	}
	return s.repo.CancelReceiveNote(ctx, id, reason, actorID,
		transitionValidator(ReceiveNoteStatus), transitionValidator(PurchaseReceiptStatus))
}
