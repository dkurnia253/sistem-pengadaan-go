package domain

import (
	"time"

	"github.com/shopspring/decimal"
)

// SalesReturn merepresentasikan dokumen retur penjualan (SR).
type SalesReturn struct {
	ID               int64
	SRNumber         string
	SRDate           time.Time
	SOID             int64
	SONumber         string
	DNID             *int64
	DNNumber         string
	CustomerID       int64
	CustomerName     string
	Status           string
	CancelReason     string
	Notes            string
	CreateCreditNote bool
	CreditNote       *CreditNote
	TotalAmount      decimal.Decimal
	CreatedBy        int64
	UpdatedBy        int64
	CreatedAt        time.Time
	UpdatedAt        time.Time
	Items            []SalesReturnItem
}

// SalesReturnItem merepresentasikan satu baris item pada dokumen Sales Return.
type SalesReturnItem struct {
	ID           int64
	SRID         int64
	SOItemID     int64
	ProductID    int64
	ProductCode  string
	ProductName  string
	Qty          int
	GoodQty      int
	DefectiveQty int
	UnitPrice    decimal.Decimal
	Subtotal     decimal.Decimal
	Reason       string
}

// CreditNote merepresentasikan pengurangan piutang akibat retur penjualan.
type CreditNote struct {
	ID               int64
	CreditNoteNumber string
	CreditNoteDate   time.Time
	InvoiceID        int64
	InvoiceNumber    string
	SRID             *int64
	SRNumber         string
	Amount           decimal.Decimal
	Status           string
	Reason           string
	Notes            string
	CreatedBy        int64
	UpdatedBy        int64
	CreatedAt        time.Time
	UpdatedAt        time.Time
}

// SalesReturnInvoiceInfo merangkum informasi invoice terkait SO untuk opsi Credit Note.
type SalesReturnInvoiceInfo struct {
	InvoiceID       int64
	InvoiceNumber   string
	PaymentStatus   string
	NetAmount       decimal.Decimal
	CreditedAmount  decimal.Decimal
	RemainingAmount decimal.Decimal
}
