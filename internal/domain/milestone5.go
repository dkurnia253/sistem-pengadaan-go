package domain

import (
	"time"

	"github.com/shopspring/decimal"
)

type DashboardFilter struct {
	StartDate *time.Time
	EndDate   *time.Time
}

type TaxSetting struct {
	ID            int64
	PPNRate       decimal.Decimal
	PPh22Rate     decimal.Decimal
	EffectiveDate time.Time
	Description   string
	IsActive      bool
	CreatedAt     time.Time
	UpdatedAt     time.Time
}

type InvoiceOption struct {
	ID       int64
	SONumber string
	Date     time.Time
	Gross    decimal.Decimal
	Customer string
	Items    []SalesOrderItem
}

type Invoice struct {
	ID            int64
	InvoiceNumber string
	InvoiceDate   time.Time
	SOID          int64
	SONumber      string
	TaxType       string
	GrossAmount   decimal.Decimal
	DPP           decimal.Decimal
	PPNRate       decimal.Decimal
	PPNAmount     decimal.Decimal
	PPh22Rate     decimal.Decimal
	PPh22Amount   decimal.Decimal
	NetAmount     decimal.Decimal
	PaymentStatus string
	PaidAt        *time.Time
	Notes         string
	CustomerName  string
	CustomerCode  string
	PONumbers     string
	DNNumbers     string
	CreatedAt     time.Time
	Items         []SalesOrderItem
	Company       *Company
}

type InvoiceTaxAmounts struct {
	Gross       decimal.Decimal
	DPP         decimal.Decimal
	PPNAmount   decimal.Decimal
	PPh22Amount decimal.Decimal
	NetAmount   decimal.Decimal
}

type DashboardData struct {
	ContractAmount     decimal.Decimal
	IssuedAmount       decimal.Decimal
	SettledAmount      decimal.Decimal
	PendingCount       int
	PendingAmount      decimal.Decimal
	SettledCount       int
	OutstandingCount   int
	OutstandingAmount  decimal.Decimal
	TotalPOAmount      decimal.Decimal
	NetInvoiceAmount   decimal.Decimal
	ApprovedPOAmount   decimal.Decimal
	SettledPOCost      decimal.Decimal
	GrossProfit        decimal.Decimal
	NetProfit          decimal.Decimal
	GrossMargin        decimal.Decimal
	NetMargin          decimal.Decimal
	TotalProfit        decimal.Decimal
	TotalMarginPercent decimal.Decimal
	StockValuation     decimal.Decimal
	ProductSalesTotal  decimal.Decimal
	Monthly            []DashboardMonth
	Billing            []BillingStatus
	TopProducts        []DashboardProduct
	TopCustomers       []DashboardCustomer
}

type DashboardProduct struct {
	ProductCode string
	ProductName string
	Quantity    int64
	Revenue     decimal.Decimal
}

type DashboardCustomer struct {
	CustomerCode string
	CustomerName string
	OrderCount   int64
	Revenue      decimal.Decimal
}

type DashboardMonth struct {
	Month          string
	ContractAmount decimal.Decimal
	IssuedAmount   decimal.Decimal
	SettledAmount  decimal.Decimal
}

type BillingStatus struct {
	Status string
	Count  int
	Amount decimal.Decimal
}
