package domain

import "github.com/shopspring/decimal"

// Stock represents an individual equity asset tracked by Fintu.
type Stock struct {
	ID     int64           `json:"id"`
	Symbol string          `json:"symbol"`
	Name   string          `json:"name"`
	Price  decimal.Decimal `json:"price"`
}

// CurrentPrice updates the stock with the latest available market price.
// Every price must be strictly positive so valuations and share divisions remain valid.
func (s *Stock) CurrentPrice(price decimal.Decimal) error {
	if !price.GreaterThan(decimal.Zero) {
		return ErrInvalidPrice
	}
	s.Price = price.Round(PriceScale)
	return nil
}
