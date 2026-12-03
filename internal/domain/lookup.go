package domain

import "github.com/shopspring/decimal"

type LookupOption struct {
	ID        int64           `json:"id"`
	Label     string          `json:"label"`
	SellPrice decimal.Decimal `json:"sell_price"`
	BuyPrice  decimal.Decimal `json:"buy_price"`
}
