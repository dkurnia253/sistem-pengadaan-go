package domain

import "time"

type DashboardFilter struct {
	StartDate *time.Time
	EndDate   *time.Time
}

type TaxSetting struct {
	ID            int64
	PPNRate       float64
	PPh22Rate     float64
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
	Gross    float64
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
	GrossAmount   float64
	DPP           float64
	PPNRate       float64
	PPNAmount     float64
	PPh22Rate     float64
	PPh22Amount   float64
	NetAmount     float64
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

type DashboardData struct {
	ContractAmount     float64
	IssuedAmount       float64
	SettledAmount      float64
	PendingCount       int
	PendingAmount      float64
	SettledCount       int
	OutstandingCount   int
	OutstandingAmount  float64
	TotalPOAmount      float64
	NetInvoiceAmount   float64
	ApprovedPOAmount   float64
	SettledPOCost      float64
	GrossProfit        float64
	NetProfit          float64
	GrossMargin        float64
	NetMargin          float64
	TotalProfit        float64
	TotalMarginPercent float64
	StockValuation     float64
	ProductSalesTotal  float64
	Monthly            []DashboardMonth
	Billing            []BillingStatus
	TopProducts        []DashboardProduct
	TopCustomers       []DashboardCustomer
}

type DashboardProduct struct {
	ProductCode string
	ProductName string
	Quantity    int64
	Revenue     float64
}

type DashboardCustomer struct {
	CustomerCode string
	CustomerName string
	OrderCount   int64
	Revenue      float64
}

type DashboardMonth struct {
	Month          string
	ContractAmount float64
	IssuedAmount   float64
	SettledAmount  float64
}

type BillingStatus struct {
	Status string
	Count  int
	Amount float64
}
