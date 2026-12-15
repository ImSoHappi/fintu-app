package service

import (
	"context"
	"strings"

	"github.com/ImSoHappi/fintu-app/api/internal/domain"
	"github.com/shopspring/decimal"
)

// StockService handles stock catalog operations.
type StockService struct {
	stocks domain.StockRepository
}

// NewStockService constructs a StockService.
func NewStockService(stocks domain.StockRepository) *StockService {
	return &StockService{stocks: stocks}
}

// List returns all stocks in the catalog.
func (s *StockService) List(ctx context.Context) ([]domain.Stock, error) {
	return s.stocks.List(ctx)
}

// UpdatePrice validates a new market price via Stock.CurrentPrice and persists it.
func (s *StockService) UpdatePrice(ctx context.Context, symbol string, price decimal.Decimal) (*domain.Stock, error) {
	normalized := strings.ToUpper(strings.TrimSpace(symbol))
	stock, err := s.stocks.GetBySymbol(ctx, normalized)
	if err != nil {
		return nil, err
	}
	if err := stock.CurrentPrice(price); err != nil {
		return nil, err
	}
	if err := s.stocks.UpdatePrice(ctx, normalized, stock.Price); err != nil {
		return nil, err
	}
	return stock, nil
}
