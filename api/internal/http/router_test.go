package httpapi

import (
	"bytes"
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/ImSoHappi/fintu-app/api/internal/portfolio"
	"github.com/ImSoHappi/fintu-app/api/internal/stock"
	"github.com/gin-gonic/gin"
	"github.com/shopspring/decimal"
)

type stubStockRepo struct {
	items map[string]stock.Stock
}

func newStubStockRepo() *stubStockRepo {
	return &stubStockRepo{
		items: map[string]stock.Stock{
			"META": {ID: 1, Symbol: "META", Name: "Meta Platforms", Price: decimal.RequireFromString("250.00")},
			"AAPL": {ID: 2, Symbol: "AAPL", Name: "Apple Inc.", Price: decimal.RequireFromString("200.00")},
		},
	}
}

func (r *stubStockRepo) List(_ context.Context) ([]stock.Stock, error) {
	out := make([]stock.Stock, 0, len(r.items))
	for _, s := range r.items {
		out = append(out, s)
	}
	return out, nil
}

func (r *stubStockRepo) GetBySymbol(_ context.Context, symbol string) (*stock.Stock, error) {
	s, ok := r.items[symbol]
	if !ok {
		return nil, stock.ErrNotFound
	}
	cp := s
	return &cp, nil
}

func (r *stubStockRepo) UpdatePrice(_ context.Context, symbol string, price decimal.Decimal) error {
	s, ok := r.items[symbol]
	if !ok {
		return stock.ErrNotFound
	}
	s.Price = price
	r.items[symbol] = s
	return nil
}

type stubPortfolioRepo struct {
	p    *portfolio.Portfolio
	logs []portfolio.ActivityLog
}

func newStubPortfolioRepo() *stubPortfolioRepo {
	return &stubPortfolioRepo{
		p: &portfolio.Portfolio{
			ID:            1,
			Name:          "Mi Portafolio",
			WalletBalance: decimal.Zero,
			SmartConfig:   portfolio.SmartConfig{Frequency: portfolio.FrequencyWeekly},
		},
	}
}

func (r *stubPortfolioRepo) GetByID(_ context.Context, id int64) (*portfolio.Portfolio, error) {
	if r.p.ID != id {
		return nil, portfolio.ErrNotFound
	}
	cp := *r.p
	cp.Allocations = append([]portfolio.Allocation(nil), r.p.Allocations...)
	return &cp, nil
}

func (r *stubPortfolioRepo) UpdateWalletBalance(_ context.Context, id int64, balance decimal.Decimal) error {
	if r.p.ID != id {
		return portfolio.ErrNotFound
	}
	r.p.WalletBalance = balance
	return nil
}

func (r *stubPortfolioRepo) ReplaceAllocations(_ context.Context, id int64, allocations []portfolio.Allocation) error {
	if r.p.ID != id {
		return portfolio.ErrNotFound
	}
	r.p.Allocations = append([]portfolio.Allocation(nil), allocations...)
	return nil
}

func (r *stubPortfolioRepo) UpdateSmartConfig(_ context.Context, id int64, cfg portfolio.SmartConfig) error {
	if r.p.ID != id {
		return portfolio.ErrNotFound
	}
	r.p.SmartConfig = cfg
	return nil
}

func (r *stubPortfolioRepo) SaveRebalanceState(_ context.Context, p *portfolio.Portfolio, logEntry portfolio.ActivityLog) error {
	cp := *p
	cp.Allocations = append([]portfolio.Allocation(nil), p.Allocations...)
	r.p = &cp
	r.logs = append([]portfolio.ActivityLog{logEntry}, r.logs...)
	return nil
}

func (r *stubPortfolioRepo) ListActivityLogs(_ context.Context, _ int64, _ int) ([]portfolio.ActivityLog, error) {
	return r.logs, nil
}

func (r *stubPortfolioRepo) AddActivityLog(_ context.Context, logEntry portfolio.ActivityLog) error {
	r.logs = append([]portfolio.ActivityLog{logEntry}, r.logs...)
	return nil
}

func TestHTTPResourceEndpoints(t *testing.T) {
	gin.SetMode(gin.TestMode)
	stocks := newStubStockRepo()
	r := NewRouter(stock.NewService(stocks), portfolio.NewService(newStubPortfolioRepo(), stocks), "http://localhost:3000")

	do := func(method, path, body string) *httptest.ResponseRecorder {
		req := httptest.NewRequest(method, path, bytes.NewBufferString(body))
		req.Header.Set("Content-Type", "application/json")
		w := httptest.NewRecorder()
		r.ServeHTTP(w, req)
		return w
	}

	if w := do(http.MethodGet, "/health", ""); w.Code != http.StatusOK {
		t.Fatalf("expected 200 on /health, got %d", w.Code)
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
	if w := do(http.MethodGet, "/api/portfolios/1", ""); w.Code != http.StatusOK {
		t.Fatalf("expected 200 on GET /api/portfolios/1, got %d", w.Code)
	}
	if w := do(http.MethodPut, "/api/portfolios/1/allocations", `{"allocations":[{"symbol":"META","shares":"20","targetWeight":"0.40"},{"symbol":"AAPL","shares":"25","targetWeight":"0.60"}]}`); w.Code != http.StatusOK {
		t.Fatalf("expected 200 on PUT allocations, got %d", w.Code)
	}
	if w := do(http.MethodPatch, "/api/portfolios/1", `{"walletBalance":"1000.00"}`); w.Code != http.StatusOK {
		t.Fatalf("expected 200 on PATCH wallet, got %d", w.Code)
	}
	if w := do(http.MethodPost, "/api/portfolios/1/rebalances", `{"mode":"smart","remainingCycles":2}`); w.Code != http.StatusBadRequest {
		t.Fatalf("expected 400 when smart is disabled, got %d", w.Code)
	}
	if w := do(http.MethodPut, "/api/portfolios/1/smart-config", `{"enabled":true,"frequency":"weekly"}`); w.Code != http.StatusOK {
		t.Fatalf("expected 200 on PUT smart-config, got %d", w.Code)
	}
	wFull := do(http.MethodPost, "/api/portfolios/1/rebalances", `{"mode":"full"}`)
	if wFull.Code != http.StatusOK {
		t.Fatalf("expected 200 on full rebalance, got %d", wFull.Code)
	}
	var resp struct {
		Portfolio portfolio.Summary `json:"portfolio"`
	}
	if err := json.Unmarshal(wFull.Body.Bytes(), &resp); err != nil {
		t.Fatalf("decode failed: %v", err)
	}
	if !resp.Portfolio.MaxDrift.IsZero() {
		t.Fatalf("expected 0 drift after full rebalance, got %s", resp.Portfolio.MaxDrift)
	}
}
