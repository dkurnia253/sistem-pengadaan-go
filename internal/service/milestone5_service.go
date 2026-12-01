package service

import (
	"context"
	"errors"
	"math"
	"strings"
	"time"

	"sistem-pengadaan-go/internal/db"
	"sistem-pengadaan-go/internal/domain"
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

func RoundMoney(amount float64) float64 {
	return math.Round(amount*100) / 100
}

func CalculateInvoiceTax(gross, ppnRate, pph22Rate float64, taxType string) (dpp, ppnAmount, pph22Amount, netAmount float64) {
	divisor := 1 + (ppnRate / 100)
	dpp = RoundMoney(gross / divisor)
	ppnAmount = RoundMoney(gross - dpp)
	pph22Amount = RoundMoney(dpp * (pph22Rate / 100))
	if taxType == "WAPU" {
		netAmount = RoundMoney(dpp - pph22Amount)
	} else {
		netAmount = RoundMoney(dpp + ppnAmount - pph22Amount)
	}
	return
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
	if t.PPNRate < 0 || t.PPh22Rate < 0 {
		return errors.New("tarif pajak tidak boleh negatif")
	}
	return s.repo.CreateTax(ctx, t, actorID)
}
func (s *Milestone5Service) UpdateTax(ctx context.Context, t *domain.TaxSetting, actorID int64) error {
	t.Description = strings.TrimSpace(t.Description)
	if t.PPNRate < 0 || t.PPh22Rate < 0 {
		return errors.New("tarif pajak tidak boleh negatif")
	}
	return s.repo.UpdateTax(ctx, t, actorID)
}
func (s *Milestone5Service) SetTaxActive(ctx context.Context, id int64, active bool, actorID int64) error {
	return s.repo.SetTaxActive(ctx, id, active, actorID)
}
func (s *Milestone5Service) DeleteTax(ctx context.Context, id int64) error {
	return s.repo.DeleteTax(ctx, id)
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
	var gross float64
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
	dpp, ppn, pph22, net := CalculateInvoiceTax(gross, tax.PPNRate, tax.PPh22Rate, taxType)
	return s.repo.CreateInvoice(ctx, soID, date, taxType, strings.TrimSpace(notes), tax.PPNRate, tax.PPh22Rate, gross, dpp, ppn, pph22, net, actorID)
}

func (s *Milestone5Service) UpdatePaymentStatus(ctx context.Context, id int64, status string, actorID int64) error {
	return s.repo.UpdatePaymentStatus(ctx, id, status, actorID)
}

func AggregateDashboard(contractAmount, issuedAmount, settledAmount float64, pendingCount, settledCount int, pendingAmount float64) *domain.DashboardData {
	return &domain.DashboardData{
		ContractAmount: contractAmount,
		IssuedAmount:   issuedAmount,
		SettledAmount:  settledAmount,
		PendingCount:   pendingCount,
		SettledCount:   settledCount,
		PendingAmount:  pendingAmount,
	}
}

func ApplyDashboardProfit(d *domain.DashboardData, netInvoiceAmount float64) {
	if d == nil {
		return
	}
	d.GrossProfit = d.IssuedAmount - d.ApprovedPOAmount
	d.NetInvoiceAmount = netInvoiceAmount
	d.NetProfit = netInvoiceAmount - d.ApprovedPOAmount
	d.TotalProfit = d.SettledAmount - d.SettledPOCost
	if d.IssuedAmount > 0 {
		d.GrossMargin = d.GrossProfit / d.IssuedAmount * 100
	}
	if netInvoiceAmount > 0 {
		d.NetMargin = d.NetProfit / netInvoiceAmount * 100
	}
	if d.SettledAmount > 0 {
		d.TotalMarginPercent = d.TotalProfit / d.SettledAmount * 100
	}
}
