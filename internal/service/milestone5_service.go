package service

import (
	"context"
	"errors"
	"strings"
	"time"

	"github.com/shopspring/decimal"

	"sistem-pengadaan-go/internal/db"
	"sistem-pengadaan-go/internal/domain"
	"sistem-pengadaan-go/internal/financial"
	"sistem-pengadaan-go/internal/repository"
)

var (
	ErrInvoiceDateNotToday   = errors.New("tanggal invoice harus hari ini (WIB)")
	ErrInvalidDashboardRange = errors.New("tanggal awal tidak boleh melewati tanggal akhir")
)

func ValidateDashboardRange(filter domain.DashboardFilter) error {
	if filter.StartDate != nil && filter.EndDate != nil && filter.StartDate.After(*filter.EndDate) {
		return ErrInvalidDashboardRange
	}
	return nil
}

type Milestone5Service struct {
	repo *repository.Milestone5Repository
}

func NewMilestone5Service(repo *repository.Milestone5Repository) *Milestone5Service {
	return &Milestone5Service{repo: repo}
}

func (s *Milestone5Service) ListTaxSettings(ctx context.Context) ([]domain.TaxSetting, error) {
	return s.repo.ListTaxSettings(ctx)
}
func (s *Milestone5Service) GetActiveTax(ctx context.Context) (*domain.TaxSetting, error) {
	return s.repo.GetActiveTax(ctx)
}
func (s *Milestone5Service) ListEligibleInvoices(ctx context.Context) ([]domain.InvoiceOption, error) {
	return s.repo.ListEligibleInvoices(ctx)
}
func (s *Milestone5Service) SearchEligibleInvoices(ctx context.Context, query string) ([]domain.LookupOption, error) {
	return s.repo.SearchEligibleInvoices(ctx, query)
}
func (s *Milestone5Service) GetEligibleInvoiceItems(ctx context.Context, soID int64) ([]domain.SalesOrderItem, error) {
	return s.repo.GetEligibleInvoiceItems(ctx, soID)
}
func (s *Milestone5Service) ListInvoices(ctx context.Context) ([]domain.Invoice, error) {
	return s.repo.ListInvoices(ctx)
}
func (s *Milestone5Service) GetInvoice(ctx context.Context, id int64) (*domain.Invoice, error) {
	return s.repo.GetInvoice(ctx, id)
}
func (s *Milestone5Service) GetDashboard(ctx context.Context, filter domain.DashboardFilter) (*domain.DashboardData, error) {
	if err := ValidateDashboardRange(filter); err != nil {
		return nil, err
	}
	d, err := s.repo.GetDashboard(ctx, filter)
	if err != nil {
		return nil, err
	}
	ApplyDashboardProfit(d, d.NetInvoiceAmount)
	return d, nil
}

func CalculateInvoiceTax(items []domain.SalesOrderItem, ppnRate, pph22Rate decimal.Decimal, taxType string) (domain.InvoiceTaxAmounts, error) {
	if taxType != "WAPU" && taxType != "NON_WAPU" {
		return domain.InvoiceTaxAmounts{}, errors.New("jenis pajak tidak valid")
	}
	if ppnRate.IsNegative() || !financial.FitsNumeric6_2(ppnRate) ||
		pph22Rate.IsNegative() || !financial.FitsNumeric6_2(pph22Rate) {
		return domain.InvoiceTaxAmounts{}, errors.New("tarif pajak tidak valid")
	}
	if len(items) == 0 {
		return domain.InvoiceTaxAmounts{}, errors.New("invoice harus memiliki minimal satu item")
	}
	denominator := decimal.NewFromInt(100).Add(ppnRate)
	var amounts domain.InvoiceTaxAmounts
	for _, item := range items {
		if item.Qty <= 0 || item.Qty > 1<<31-1 || item.UnitPrice.IsNegative() ||
			!financial.FitsNumeric18_2(item.UnitPrice) {
			return domain.InvoiceTaxAmounts{}, errors.New("item invoice tidak valid")
		}
		gross := financial.LineSubtotal(item.Qty, item.UnitPrice)
		dpp := gross.Mul(decimal.NewFromInt(100)).DivRound(denominator, 2)
		ppn := gross.Sub(dpp)
		pph22 := dpp.Mul(pph22Rate).DivRound(decimal.NewFromInt(100), 2)
		net := dpp.Add(ppn).Sub(pph22)
		if taxType == "WAPU" {
			net = dpp.Sub(pph22)
		}
		if !financial.FitsNumeric18_2(gross) || !financial.FitsNumeric18_2(dpp) ||
			!financial.FitsNumeric18_2(ppn) || !financial.FitsNumeric18_2(pph22) ||
			!financial.FitsNumeric18_2(net) || net.IsNegative() {
			return domain.InvoiceTaxAmounts{}, errors.New("hasil pajak per item di luar batas database")
		}
		amounts.Gross = amounts.Gross.Add(gross)
		amounts.DPP = amounts.DPP.Add(dpp)
		amounts.PPNAmount = amounts.PPNAmount.Add(ppn)
		amounts.PPh22Amount = amounts.PPh22Amount.Add(pph22)
		amounts.NetAmount = amounts.NetAmount.Add(net)
	}
	if !financial.FitsNumeric18_2(amounts.Gross) || !financial.FitsNumeric18_2(amounts.DPP) ||
		!financial.FitsNumeric18_2(amounts.PPNAmount) || !financial.FitsNumeric18_2(amounts.PPh22Amount) ||
		!financial.FitsNumeric18_2(amounts.NetAmount) {
		return domain.InvoiceTaxAmounts{}, errors.New("total pajak invoice di luar batas database")
	}
	return amounts, nil
}

func ValidateInvoiceEligibility(active bool, deliveryStatus string, incompleteItems, onDeliveryDN, alreadyInvoiced bool) error {
	if !active {
		return errors.New("SO tidak aktif")
	}
	if deliveryStatus != "Delivered" {
		return errors.New("SO belum fully Delivered")
	}
	if incompleteItems {
		return errors.New("masih ada item SO yang belum terkirim")
	}
	if onDeliveryDN {
		return errors.New("masih ada Delivery Note aktif")
	}
	if alreadyInvoiced {
		return errors.New("invoice untuk SO ini sudah ada")
	}
	return nil
}

func ValidateInvoiceDate(date time.Time) error {
	today := db.NowWIB()
	dateWIB := date.In(db.WIB())
	if date.IsZero() || dateWIB.Format("2006-01-02") != today.Format("2006-01-02") {
		return ErrInvoiceDateNotToday
	}
	return nil
}

func (s *Milestone5Service) CreateTax(ctx context.Context, t *domain.TaxSetting, actorID int64) error {
	t.Description = strings.TrimSpace(t.Description)
	if !validTaxRate(t.PPNRate) || !validTaxRate(t.PPh22Rate) {
		return errors.New("tarif pajak harus non-negatif, maksimal dua desimal, dan dalam batas database")
	}
	return s.repo.CreateTax(ctx, t, actorID)
}
func (s *Milestone5Service) UpdateTax(ctx context.Context, t *domain.TaxSetting, actorID int64) error {
	t.Description = strings.TrimSpace(t.Description)
	if !validTaxRate(t.PPNRate) || !validTaxRate(t.PPh22Rate) {
		return errors.New("tarif pajak harus non-negatif, maksimal dua desimal, dan dalam batas database")
	}
	return s.repo.UpdateTax(ctx, t, actorID)
}

func validTaxRate(rate decimal.Decimal) bool {
	return !rate.IsNegative() && financial.FitsNumeric6_2(rate)
}
func (s *Milestone5Service) SetTaxActive(ctx context.Context, id int64, active bool, actorID int64) error {
	return s.repo.SetTaxActive(ctx, id, active, actorID)
}
func (s *Milestone5Service) DeleteTax(ctx context.Context, id, actorID int64) error {
	return s.repo.DeleteTax(ctx, id, actorID)
}

func (s *Milestone5Service) CreateInvoice(ctx context.Context, soID int64, date time.Time, taxType, notes string, actorID int64) (*domain.Invoice, error) {
	if err := ValidateInvoiceDate(date); err != nil {
		return nil, err
	}
	if taxType != "WAPU" && taxType != "NON_WAPU" {
		return nil, errors.New("jenis pajak tidak valid")
	}
	tax, err := s.repo.GetActiveTax(ctx)
	if err != nil {
		return nil, errors.New("konfigurasi pajak aktif tidak tersedia")
	}
	options, err := s.repo.ListEligibleInvoices(ctx)
	if err != nil {
		return nil, err
	}
	var gross decimal.Decimal
	found := false
	for _, option := range options {
		if option.ID == soID {
			gross = option.Gross
			found = true
			break
		}
	}
	if !found {
		return nil, errors.New("SO tidak eligible untuk invoice")
	}
	items, err := s.repo.GetEligibleInvoiceItems(ctx, soID)
	if err != nil {
		return nil, err
	}
	amounts, err := CalculateInvoiceTax(items, tax.PPNRate, tax.PPh22Rate, taxType)
	if err != nil {
		return nil, err
	}
	if !amounts.Gross.Equal(gross) {
		return nil, errors.New("total item SO tidak sesuai dengan total kontrak")
	}
	return s.repo.CreateInvoice(ctx, soID, date, taxType, strings.TrimSpace(notes), tax.PPNRate, tax.PPh22Rate, amounts, actorID)
}

func (s *Milestone5Service) UpdatePaymentStatus(ctx context.Context, id int64, status string, actorID int64) error {
	return s.repo.UpdatePaymentStatus(ctx, id, status, actorID, transitionValidator(InvoicePaymentStatus))
}

func AggregateDashboard(contractAmount, issuedAmount, settledAmount decimal.Decimal, pendingCount, settledCount int, pendingAmount decimal.Decimal) *domain.DashboardData {
	return &domain.DashboardData{
		ContractAmount: contractAmount,
		IssuedAmount:   issuedAmount,
		SettledAmount:  settledAmount,
		PendingCount:   pendingCount,
		SettledCount:   settledCount,
		PendingAmount:  pendingAmount,
	}
}

func ApplyDashboardProfit(d *domain.DashboardData, netInvoiceAmount decimal.Decimal) {
	if d == nil {
		return
	}
	d.GrossProfit = d.IssuedAmount.Sub(d.ApprovedPOAmount)
	d.NetInvoiceAmount = netInvoiceAmount
	d.NetProfit = netInvoiceAmount.Sub(d.ApprovedPOAmount)
	d.TotalProfit = d.SettledAmount.Sub(d.SettledPOCost)
	if d.IssuedAmount.IsPositive() {
		d.GrossMargin = d.GrossProfit.Mul(decimal.NewFromInt(100)).DivRound(d.IssuedAmount, 0)
	}
	if netInvoiceAmount.IsPositive() {
		d.NetMargin = d.NetProfit.Mul(decimal.NewFromInt(100)).DivRound(netInvoiceAmount, 0)
	}
	if d.SettledAmount.IsPositive() {
		d.TotalMarginPercent = d.TotalProfit.Mul(decimal.NewFromInt(100)).DivRound(d.SettledAmount, 0)
	}
}
