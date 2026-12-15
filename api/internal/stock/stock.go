package stock

import (
	"context"
	"errors"

	"github.com/shopspring/decimal"
)

// PriceScale defines decimal precision for stock prices.
const PriceScale int32 = 6

// Domain validation errors for stock operations.
var (
	ErrInvalidPrice = errors.New("stock price must be greater than zero")
	ErrNotFound     = errors.New("stock not found")
)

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

// Repository defines persistence operations for the stock catalog resource.
type Repository interface {
	List(ctx context.Context) ([]Stock, error)
	GetBySymbol(ctx context.Context, symbol string) (*Stock, error)
	UpdatePrice(ctx context.Context, symbol string, price decimal.Decimal) error
}
