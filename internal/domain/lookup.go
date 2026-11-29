package domain

type LookupOption struct {
	ID        int64   `json:"id"`
	Label     string  `json:"label"`
	SellPrice float64 `json:"sell_price"`
	BuyPrice  float64 `json:"buy_price"`
}
