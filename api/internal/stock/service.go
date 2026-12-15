package stock

import (
	"context"
	"strings"

	"github.com/shopspring/decimal"
)

// Service handles stock catalog operations.
type Service struct {
	repo Repository
}

// NewService constructs a stock Service.
func NewService(repo Repository) *Service {
	return &Service{repo: repo}
}

// List returns all stocks in the catalog.
func (s *Service) List(ctx context.Context) ([]Stock, error) {
	return s.repo.List(ctx)
}

// GetBySymbol fetches a stock by its normalized ticker symbol.
func (s *Service) GetBySymbol(ctx context.Context, symbol string) (*Stock, error) {
	return s.repo.GetBySymbol(ctx, strings.ToUpper(strings.TrimSpace(symbol)))
}

// UpdatePrice validates a new market price via Stock.CurrentPrice and persists it.
func (s *Service) UpdatePrice(ctx context.Context, symbol string, price decimal.Decimal) (*Stock, error) {
	normalized := strings.ToUpper(strings.TrimSpace(symbol))
	item, err := s.repo.GetBySymbol(ctx, normalized)
	if err != nil {
		return nil, err
	}
	if err := item.CurrentPrice(price); err != nil {
		return nil, err
	}
	if err := s.repo.UpdatePrice(ctx, normalized, item.Price); err != nil {
		return nil, err
	}
	return item, nil
}
