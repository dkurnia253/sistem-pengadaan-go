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
	ErrEmptyName       = errors.New("nama tidak boleh kosong")
	ErrVendorRequired  = errors.New("vendor wajib dipilih")
	ErrProductRequired = errors.New("produk wajib dipilih")
	ErrInvalidPrice    = errors.New("nilai finansial harus non-negatif, maksimal dua desimal, dan dalam batas database")
)

// MasterService contains business logic for master data modules.
type MasterService struct {
	repo *repository.MasterRepository
}

// NewMasterService creates a MasterService.
func NewMasterService(repo *repository.MasterRepository) *MasterService {
	return &MasterService{repo: repo}
}

// ─── Master Perusahaan ───────────────────────────────────────────────────────

func (s *MasterService) GetCompany(ctx context.Context) (*domain.Company, error) {
	return s.repo.GetCompany(ctx)
}

func (s *MasterService) SaveCompany(ctx context.Context, c *domain.Company, actorID int64) error {
	c.Name = strings.TrimSpace(c.Name)
	if c.Name == "" {
		return ErrEmptyName
	}
	c.Address = strings.TrimSpace(c.Address)
	c.Phone = strings.TrimSpace(c.Phone)
	c.Email = strings.TrimSpace(c.Email)
	c.NPWP = strings.TrimSpace(c.NPWP)
	c.DirectorName = strings.TrimSpace(c.DirectorName)
	c.DirectorTitle = strings.TrimSpace(c.DirectorTitle)
	c.BankName = strings.TrimSpace(c.BankName)
	c.BankAccountNo = strings.TrimSpace(c.BankAccountNo)
	c.BankAccountName = strings.TrimSpace(c.BankAccountName)
	c.LegalNotes = strings.TrimSpace(c.LegalNotes)
	return s.repo.UpsertCompany(ctx, c, actorID)
}

// ─── Master Vendor ───────────────────────────────────────────────────────────

func (s *MasterService) ListVendors(ctx context.Context) ([]domain.Vendor, error) {
	return s.repo.ListVendors(ctx)
}

func (s *MasterService) GetVendor(ctx context.Context, id int64) (*domain.Vendor, error) {
	return s.repo.GetVendorByID(ctx, id)
}

func (s *MasterService) CreateVendor(ctx context.Context, v *domain.Vendor, actorID int64) error {
	v.Name = strings.TrimSpace(v.Name)
	if v.Name == "" {
		return ErrEmptyName
	}
	trimVendorFields(v)
	v.IsActive = true
	return s.repo.CreateVendor(ctx, v, actorID)
}

func (s *MasterService) UpdateVendor(ctx context.Context, v *domain.Vendor, actorID int64) error {
	v.Name = strings.TrimSpace(v.Name)
	if v.Name == "" {
		return ErrEmptyName
	}
	trimVendorFields(v)
	return s.repo.UpdateVendor(ctx, v, actorID)
}

func (s *MasterService) ToggleVendor(ctx context.Context, id int64, active bool, actorID int64) error {
	return s.repo.ToggleVendorActive(ctx, id, active, actorID)
}

func (s *MasterService) DeleteVendor(ctx context.Context, id int64) error {
	return s.repo.DeleteVendor(ctx, id)
}

func trimVendorFields(v *domain.Vendor) {
	v.Address = strings.TrimSpace(v.Address)
	v.PIC = strings.TrimSpace(v.PIC)
	v.Phone = strings.TrimSpace(v.Phone)
	v.Mobile = strings.TrimSpace(v.Mobile)
	v.Email = strings.TrimSpace(v.Email)
	v.Notes = strings.TrimSpace(v.Notes)
}

// ─── Master Customer ─────────────────────────────────────────────────────────

func (s *MasterService) ListCustomers(ctx context.Context) ([]domain.Customer, error) {
	return s.repo.ListCustomers(ctx)
}

func (s *MasterService) GetCustomer(ctx context.Context, id int64) (*domain.Customer, error) {
	return s.repo.GetCustomerByID(ctx, id)
}

func (s *MasterService) CreateCustomer(ctx context.Context, c *domain.Customer, actorID int64) error {
	c.Name = strings.TrimSpace(c.Name)
	if c.Name == "" {
		return ErrEmptyName
	}
	trimCustomerFields(c)
	c.IsActive = true
	return s.repo.CreateCustomer(ctx, c, actorID)
}

func (s *MasterService) UpdateCustomer(ctx context.Context, c *domain.Customer, actorID int64) error {
	c.Name = strings.TrimSpace(c.Name)
	if c.Name == "" {
		return ErrEmptyName
	}
	trimCustomerFields(c)
	return s.repo.UpdateCustomer(ctx, c, actorID)
}

func (s *MasterService) ToggleCustomer(ctx context.Context, id int64, active bool, actorID int64) error {
	return s.repo.ToggleCustomerActive(ctx, id, active, actorID)
}

func (s *MasterService) DeleteCustomer(ctx context.Context, id int64) error {
	return s.repo.DeleteCustomer(ctx, id)
}

func trimCustomerFields(c *domain.Customer) {
	c.Address = strings.TrimSpace(c.Address)
	c.PIC = strings.TrimSpace(c.PIC)
	c.Phone = strings.TrimSpace(c.Phone)
	c.Mobile = strings.TrimSpace(c.Mobile)
	c.Email = strings.TrimSpace(c.Email)
	c.Notes = strings.TrimSpace(c.Notes)
}

// ─── Master Produk ───────────────────────────────────────────────────────────

func (s *MasterService) ListProducts(ctx context.Context) ([]domain.Product, error) {
	return s.repo.ListProducts(ctx)
}

func (s *MasterService) GetProduct(ctx context.Context, id int64) (*domain.Product, error) {
	return s.repo.GetProductByID(ctx, id)
}

func (s *MasterService) CreateProduct(ctx context.Context, p *domain.Product, actorID int64) error {
	p.Name = strings.TrimSpace(p.Name)
	if p.Name == "" {
		return ErrEmptyName
	}
	if p.VendorID <= 0 {
		return ErrVendorRequired
	}
	p.Category = strings.TrimSpace(p.Category)
	p.Unit = strings.TrimSpace(p.Unit)
	p.IsActive = true
	return s.repo.CreateProduct(ctx, p, actorID)
}

func (s *MasterService) UpdateProduct(ctx context.Context, p *domain.Product, actorID int64) error {
	p.Name = strings.TrimSpace(p.Name)
	if p.Name == "" {
		return ErrEmptyName
	}
	if p.VendorID <= 0 {
		return ErrVendorRequired
	}
	p.Category = strings.TrimSpace(p.Category)
	p.Unit = strings.TrimSpace(p.Unit)
	return s.repo.UpdateProduct(ctx, p, actorID)
}

func (s *MasterService) ToggleProduct(ctx context.Context, id int64, active bool, actorID int64) error {
	return s.repo.ToggleProductActive(ctx, id, active, actorID)
}

func (s *MasterService) DeleteProduct(ctx context.Context, id int64) error {
	return s.repo.DeleteProduct(ctx, id)
}

// ─── Master Harga ─────────────────────────────────────────────────────────────

func (s *MasterService) ListProductPrices(ctx context.Context) ([]domain.ProductPrice, error) {
	return s.repo.ListProductPrices(ctx)
}

func (s *MasterService) GetProductPrice(ctx context.Context, productID int64) (*domain.ProductPrice, error) {
	pp, err := s.repo.GetProductPriceByProductID(ctx, productID)
	if err != nil {
		return nil, err
	}
	return pp, nil
}

func (s *MasterService) SaveProductPrice(ctx context.Context, productID int64, buyPrice, marginPercent decimal.Decimal, actorID int64) (*domain.ProductPrice, error) {
	if productID <= 0 {
		return nil, ErrProductRequired
	}
	if buyPrice.IsNegative() || !financial.FitsNumeric18_2(buyPrice) ||
		marginPercent.IsNegative() || !financial.FitsNumeric6_2(marginPercent) {
		return nil, ErrInvalidPrice
	}
	pp := &domain.ProductPrice{
		ProductID:     productID,
		BuyPrice:      buyPrice,
		MarginPercent: marginPercent,
	}
	pp.SellPrice = calculateSellPrice(buyPrice, marginPercent)
	if !financial.FitsNumeric18_2(pp.SellPrice) {
		return nil, ErrInvalidPrice
	}
	if err := s.repo.UpsertProductPrice(ctx, pp, actorID); err != nil {
		return nil, fmt.Errorf("save product price: %w", err)
	}
	return pp, nil
}

func calculateSellPrice(buyPrice, marginPercent decimal.Decimal) decimal.Decimal {
	margin := buyPrice.Mul(marginPercent).DivRound(decimal.NewFromInt(100), 2)
	return buyPrice.Add(margin).Round(2)
}

func (s *MasterService) DeleteProductPrice(ctx context.Context, productID, actorID int64) error {
	return s.repo.DeleteProductPrice(ctx, productID, actorID)
}
