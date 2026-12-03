package domain

import (
	"time"

	"github.com/shopspring/decimal"
)

type SalesCustomerOption struct {
	ID   int64
	Code string
	Name string
}

type SalesProductOption struct {
	ID          int64
	ProductCode string
	Name        string
	SellPrice   decimal.Decimal
}

type SalesOrderItem struct {
	ID           int64
	SOID         int64
	ProductID    int64
	ProductCode  string
	ProductName  string
	Qty          int
	DeliveredQty int
	RemainingQty int
	UnitPrice    decimal.Decimal
	Subtotal     decimal.Decimal
}

type SalesOrder struct {
	ID              int64
	SONumber        string
	SODate          time.Time
	CustomerID      int64
	CustomerCode    string
	CustomerName    string
	CustomerAddress string
	DeliveryStatus  string
	GrossTotal      decimal.Decimal
	Status          string
	CancelReason    string
	Notes           string
	CreatedAt       time.Time
	UpdatedAt       time.Time
	Items           []SalesOrderItem
}

type DeliveryNoteItem struct {
	ID           int64
	DNID         int64
	SOItemID     int64
	ProductID    int64
	ProductCode  string
	ProductName  string
	Qty          int
	RemainingQty int
}

type DeliveryNote struct {
	ID              int64
	DNNumber        string
	DNDate          time.Time
	DeliveryDate    time.Time
	SOID            int64
	SONumber        string
	CustomerName    string
	CustomerAddress string
	CourierName     string
	Status          string
	DeliveredAt     *time.Time
	CancelReason    string
	Notes           string
	CreatedAt       time.Time
	UpdatedAt       time.Time
	Items           []DeliveryNoteItem
}
