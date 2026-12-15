package stock

import (
	"context"
	"errors"
	"testing"

	"github.com/shopspring/decimal"
)

type memRepo struct {
	items map[string]Stock
}

func newMemRepo() *memRepo {
	return &memRepo{
		items: map[string]Stock{
			"META": {ID: 1, Symbol: "META", Name: "Meta Platforms", Price: decimal.RequireFromString("250.00")},
			"AAPL": {ID: 2, Symbol: "AAPL", Name: "Apple Inc.", Price: decimal.RequireFromString("200.00")},
		},
	}
}

func (r *memRepo) List(_ context.Context) ([]Stock, error) {
	out := make([]Stock, 0, len(r.items))
	for _, s := range r.items {
		out = append(out, s)
	}
	return out, nil
}

func (r *memRepo) GetBySymbol(_ context.Context, symbol string) (*Stock, error) {
	s, ok := r.items[symbol]
	if !ok {
		return nil, ErrNotFound
	}
	cp := s
	return &cp, nil
}

func (r *memRepo) UpdatePrice(_ context.Context, symbol string, price decimal.Decimal) error {
	s, ok := r.items[symbol]
	if !ok {
		return ErrNotFound
	}
	s.Price = price
	r.items[symbol] = s
	return nil
}

func TestStockCurrentPrice(t *testing.T) {
	s := Stock{ID: 1, Symbol: "META", Name: "Meta Platforms", Price: decimal.RequireFromString("200.00")}

	if err := s.CurrentPrice(decimal.RequireFromString("237.50")); err != nil {
		t.Fatalf("expected valid price update, got %v", err)
	}
	if !s.Price.Equal(decimal.RequireFromString("237.50")) {
		t.Fatalf("expected price 237.50, got %s", s.Price)
	}

	for _, bad := range []string{"0", "-10.50"} {
		if err := s.CurrentPrice(decimal.RequireFromString(bad)); !errors.Is(err, ErrInvalidPrice) {
			t.Fatalf("price %s: expected ErrInvalidPrice, got %v", bad, err)
		}
	}
}

func TestStockServiceUpdatePrice(t *testing.T) {
	svc := NewService(newMemRepo())
	updated, err := svc.UpdatePrice(context.Background(), "meta", decimal.RequireFromString("260.00"))
	if err != nil {
		t.Fatalf("expected valid update, got %v", err)
	}
	if !updated.Price.Equal(decimal.RequireFromString("260.00")) {
		t.Fatalf("expected 260.00, got %s", updated.Price)
	}
}
