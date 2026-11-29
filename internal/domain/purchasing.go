package domain

import "time"

type SalesOrderOption struct {
	ID       int64
	Number   string
	Date     time.Time
	Customer string
}

type PurchaseProductOption struct {
	ID          int64
	ProductCode string
	Name        string
	VendorID    int64
	VendorCode  string
	VendorName  string
	BuyPrice    float64
}

type PurchaseOrderItemOption struct {
	ProductID    int64   `json:"product_id"`
	ProductCode  string  `json:"product_code"`
	ProductName  string  `json:"product_name"`
	Qty          int     `json:"qty"`
	UnitBuyPrice float64 `json:"unit_buy_price"`
}

type PurchaseOrderItem struct {
	ID                int64
	POID              int64
	ProductID         int64
	ProductCode       string
	ProductName       string
	VendorCode        string
	VendorName        string
	Qty               int
	ReceivedGoodQty   int
	ReceivedDefective int
	UnitBuyPrice      float64
	Subtotal          float64
}

type PurchaseOrder struct {
	ID             int64
	PONumber       string
	PODate         time.Time
	POType         string
	SOID           int64
	SONumber       string
	VendorID       int64
	VendorCode     string
	VendorName     string
	ApprovalStatus string
	ReceiptStatus  string
	TotalAmount    float64
	CancelReason   string
	RejectionReason string
	Notes          string
	ApprovedBy     int64
	ApprovedAt     *time.Time
	CreatedAt      time.Time
	UpdatedAt      time.Time
	Items          []PurchaseOrderItem
}

type ReceiveNoteItem struct {
	ID           int64
	RNID         int64
	POItemID     int64
	ProductID    int64
	ProductCode  string
	ProductName  string
	GoodQty      int
	DefectiveQty int
	Notes        string
	RemainingQty int
}

type ReceiveNote struct {
	ID               int64
	RNNumber         string
	RNDate           time.Time
	POID             int64
	PONumber         string
	Status           string
	CancelReason     string
	Notes            string
	SuratJalanVendor string
	CreatedAt        time.Time
	UpdatedAt        time.Time
	Items            []ReceiveNoteItem
}

type WarehouseStock struct {
	ProductID    int64
	ProductCode  string
	ProductName  string
	VendorCode   string
	VendorName   string
	GoodQty      int
	DefectiveQty int
	ReservedQty  int
	AvailableQty int
	UpdatedAt    time.Time
}

type StockMovement struct {
	ID             int64
	ProductID      int64
	RefType        string
	RefID          int64
	GoodDelta      int
	DefectiveDelta int
	ReservedDelta  int
	Notes          string
	CreatedAt      time.Time
}
