package stock

import (
	"bytes"
	"context"
	"errors"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/gin-gonic/gin"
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

func TestStockHTTPHandler(t *testing.T) {
	gin.SetMode(gin.TestMode)
	r := gin.New()
	NewHandler(NewService(newMemRepo())).RegisterRoutes(r.Group("/api"))

	do := func(method, path, body string) *httptest.ResponseRecorder {
		req := httptest.NewRequest(method, path, bytes.NewBufferString(body))
		req.Header.Set("Content-Type", "application/json")
		w := httptest.NewRecorder()
		r.ServeHTTP(w, req)
		return w
	}

	if w := do(http.MethodGet, "/api/stocks", ""); w.Code != http.StatusOK {
		t.Fatalf("expected 200 on GET /api/stocks, got %d", w.Code)
	}
	if w := do(http.MethodPatch, "/api/stocks/META", `{"price":"260.00"}`); w.Code != http.StatusOK {
		t.Fatalf("expected 200 on PATCH /api/stocks/META, got %d", w.Code)
	}
	if w := do(http.MethodPatch, "/api/stocks/META", `{"price":"0"}`); w.Code != http.StatusBadRequest {
		t.Fatalf("expected 400 on zero price, got %d", w.Code)
	}
	if w := do(http.MethodPatch, "/api/stocks/UNKNOWN", `{"price":"10"}`); w.Code != http.StatusNotFound {
		t.Fatalf("expected 404 on unknown stock, got %d", w.Code)
	}
}
