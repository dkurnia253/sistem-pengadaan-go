package domain

import (
	"time"

	"github.com/shopspring/decimal"
)

// Company holds the single-row company profile (Master Perusahaan).
type Company struct {
	ID              int64
	Name            string
	Address         string
	Phone           string
	Email           string
	NPWP            string
	DirectorName    string
	DirectorTitle   string
	BankName        string
	BankAccountNo   string
	BankAccountName string
	LegalNotes      string
	LogoPath        string
	CreatedAt       time.Time
	UpdatedAt       time.Time
}

// Vendor represents a master vendor record.
type Vendor struct {
	ID         int64
	VendorCode string
	Name       string
	Address    string
	PIC        string
	Phone      string
	Mobile     string
	Email      string
	Notes      string
	IsActive   bool
	CreatedAt  time.Time
	UpdatedAt  time.Time
}

// Customer represents a master customer record.
type Customer struct {
	ID           int64
	CustomerCode string
	Name         string
	Address      string
	PIC          string
	Phone        string
	Mobile       string
	Email        string
	Notes        string
	IsActive     bool
	CreatedAt    time.Time
	UpdatedAt    time.Time
}

// Product represents a master product record.
type Product struct {
	ID          int64
	ProductCode string
	Name        string
	VendorID    int64
	VendorCode  string
	VendorName  string
	Category    string
	Unit        string
	IsActive    bool
	CreatedAt   time.Time
	UpdatedAt   time.Time
}

// ProductPrice represents a master price entry for a product.
type ProductPrice struct {
	ID            int64
	ProductID     int64
	ProductCode   string
	ProductName   string
	VendorCode    string
	VendorName    string
	BuyPrice      decimal.Decimal
	MarginPercent decimal.Decimal
	SellPrice     decimal.Decimal
	CreatedAt     time.Time
	UpdatedAt     time.Time
}
