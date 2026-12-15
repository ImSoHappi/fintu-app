package portfolio

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/ImSoHappi/fintu-app/api/internal/stock"
	"github.com/gin-gonic/gin"
	"github.com/shopspring/decimal"
)

func d(v string) decimal.Decimal {
	val, err := decimal.NewFromString(v)
	if err != nil {
		panic(err)
	}
	return val
}

type memStockRepo struct {
	items map[string]stock.Stock
}

func newMemStockRepo() *memStockRepo {
	return &memStockRepo{
		items: map[string]stock.Stock{
			"META": {ID: 1, Symbol: "META", Name: "Meta Platforms", Price: d("250.00")},
			"AAPL": {ID: 2, Symbol: "AAPL", Name: "Apple Inc.", Price: d("200.00")},
		},
	}
}

func (r *memStockRepo) List(_ context.Context) ([]stock.Stock, error) {
	out := make([]stock.Stock, 0, len(r.items))
	for _, s := range r.items {
		out = append(out, s)
	}
	return out, nil
}

func (r *memStockRepo) GetBySymbol(_ context.Context, symbol string) (*stock.Stock, error) {
	s, ok := r.items[symbol]
	if !ok {
		return nil, stock.ErrNotFound
	}
	cp := s
	return &cp, nil
}

func (r *memStockRepo) UpdatePrice(_ context.Context, symbol string, price decimal.Decimal) error {
	s, ok := r.items[symbol]
	if !ok {
		return stock.ErrNotFound
	}
	s.Price = price
	r.items[symbol] = s
	return nil
}

type memRepo struct {
	portfolio *Portfolio
	logs      []ActivityLog
}

func newMemRepo() *memRepo {
	return &memRepo{
		portfolio: &Portfolio{
			ID:            1,
			Name:          "Mi Portafolio",
			WalletBalance: decimal.Zero,
			SmartConfig:   SmartConfig{Frequency: FrequencyWeekly},
		},
	}
}

func (r *memRepo) GetByID(_ context.Context, id int64) (*Portfolio, error) {
	if r.portfolio.ID != id {
		return nil, ErrNotFound
	}
	cp := *r.portfolio
	cp.Allocations = append([]Allocation(nil), r.portfolio.Allocations...)
	return &cp, nil
}

func (r *memRepo) UpdateWalletBalance(_ context.Context, id int64, walletBalance decimal.Decimal) error {
	if r.portfolio.ID != id {
		return ErrNotFound
	}
	r.portfolio.WalletBalance = walletBalance
	return nil
}

func (r *memRepo) ReplaceAllocations(_ context.Context, id int64, allocations []Allocation) error {
	if r.portfolio.ID != id {
		return ErrNotFound
	}
	r.portfolio.Allocations = append([]Allocation(nil), allocations...)
	return nil
}

func (r *memRepo) UpdateSmartConfig(_ context.Context, id int64, frequency Frequency) error {
	if r.portfolio.ID != id {
		return ErrNotFound
	}
	r.portfolio.SmartConfig.Frequency = frequency
	return nil
}

func (r *memRepo) SaveRebalanceState(_ context.Context, p *Portfolio, logEntry ActivityLog) error {
	cp := *p
	cp.Allocations = append([]Allocation(nil), p.Allocations...)
	r.portfolio = &cp
	r.logs = append([]ActivityLog{logEntry}, r.logs...)
	return nil
}

func (r *memRepo) ListActivityLogs(_ context.Context, _ int64, _ int) ([]ActivityLog, error) {
	return r.logs, nil
}

func (r *memRepo) AddActivityLog(_ context.Context, logEntry ActivityLog) error {
	r.logs = append([]ActivityLog{logEntry}, r.logs...)
	return nil
}

func sampleDriftedPortfolio() *Portfolio {
	return &Portfolio{
		ID:            1,
		Name:          "Fintu Core",
		WalletBalance: d("1000.00"),
		SmartConfig:   SmartConfig{Frequency: FrequencyWeekly},
		Allocations: []Allocation{
			{Stock: stock.Stock{ID: 1, Symbol: "META", Name: "Meta", Price: d("250.00")}, Shares: d("20"), TargetWeight: d("0.40")},
			{Stock: stock.Stock{ID: 2, Symbol: "AAPL", Name: "Apple", Price: d("200.00")}, Shares: d("25"), TargetWeight: d("0.60")},
		},
	}
}

func TestPortfolioValidate(t *testing.T) {
	p := sampleDriftedPortfolio()
	if err := p.Validate(); err != nil {
		t.Fatalf("expected valid portfolio, got %v", err)
	}

	p.Allocations[1].TargetWeight = d("0.50")
	if err := p.Validate(); !errors.Is(err, ErrInvalidWeights) {
		t.Fatalf("expected ErrInvalidWeights, got %v", err)
	}
}

func TestCalculateRebalance_BuyAndSell(t *testing.T) {
	p := sampleDriftedPortfolio()
	orders, err := CalculateRebalance(p)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	buySum, sellSum := decimal.Zero, decimal.Zero
	for _, o := range orders {
		if o.Action == ActionBuy {
			buySum = buySum.Add(o.Amount)
		} else if o.Action == ActionSell {
			sellSum = sellSum.Add(o.Amount)
		}
	}
	if !buySum.Equal(d("1000.00")) || !sellSum.Equal(d("1000.00")) {
		t.Fatalf("expected balanced 1000.00, got buy=%s sell=%s", buySum, sellSum)
	}
	if err := ApplyOrders(p, orders); err != nil {
		t.Fatalf("apply orders failed: %v", err)
	}
	if !p.MaxDrift().IsZero() {
		t.Fatalf("expected 0 drift after full rebalance, got %s", p.MaxDrift())
	}
}

func TestCalculateSmartRebalance_BuyOnlyAndRounding(t *testing.T) {
	p := sampleDriftedPortfolio()
	orders, newWallet, err := CalculateSmartRebalance(p, 4)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if !newWallet.Equal(d("750.00")) {
		t.Fatalf("expected remaining wallet 750.00, got %s", newWallet)
	}
	for _, o := range orders {
		if o.Action == ActionSell {
			t.Fatalf("smart rebalance must never emit SELL, got %+v", o)
		}
		if o.Symbol == "AAPL" && !o.Amount.Equal(d("250.00")) {
			t.Fatalf("expected AAPL BUY 250.00, got %+v", o)
		}
	}

	// Balanced portfolio with tricky division: 1000 / 3 = 333.33
	p.Allocations[0].Shares = d("16")
	p.Allocations[1].Shares = d("30")
	orders, newWallet, err = CalculateSmartRebalance(p, 3)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	deployed := decimal.Zero
	for _, o := range orders {
		deployed = deployed.Add(o.Amount)
	}
	if !deployed.Equal(d("333.33")) || !newWallet.Equal(d("666.67")) {
		t.Fatalf("unexpected deployed=%s wallet=%s", deployed, newWallet)
	}
}

func TestPortfolioHTTPHandler(t *testing.T) {
	gin.SetMode(gin.TestMode)
	r := gin.New()
	stocks := newMemStockRepo()
	svc := NewService(newMemRepo(), stocks)
	NewHandler(svc).RegisterRoutes(r.Group("/api"))

	do := func(method, path, body string) *httptest.ResponseRecorder {
		req := httptest.NewRequest(method, path, bytes.NewBufferString(body))
		req.Header.Set("Content-Type", "application/json")
		w := httptest.NewRecorder()
		r.ServeHTTP(w, req)
		return w
	}

	if w := do(http.MethodGet, "/api/portfolios/1", ""); w.Code != http.StatusOK {
		t.Fatalf("expected 200 on GET /api/portfolios/1, got %d", w.Code)
	}
	if w := do(http.MethodGet, "/api/portfolios/999", ""); w.Code != http.StatusNotFound {
		t.Fatalf("expected 404 on unknown portfolio, got %d", w.Code)
	}
	if w := do(http.MethodPut, "/api/portfolios/1/allocations", `{"allocations":[{"symbol":"META","shares":"10","targetWeight":"0.50"}]}`); w.Code != http.StatusBadRequest {
		t.Fatalf("expected 400 on invalid weights, got %d", w.Code)
	}
	if w := do(http.MethodPut, "/api/portfolios/1/allocations", `{"allocations":[{"symbol":"META","shares":"20","targetWeight":"0.40"},{"symbol":"AAPL","shares":"25","targetWeight":"0.60"}]}`); w.Code != http.StatusOK {
		t.Fatalf("expected 200 on PUT allocations, got %d: %s", w.Code, w.Body.String())
	}
	if w := do(http.MethodPatch, "/api/portfolios/1", `{"walletBalance":"1000.00"}`); w.Code != http.StatusOK {
		t.Fatalf("expected 200 on PATCH wallet, got %d", w.Code)
	}
	if w := do(http.MethodPut, "/api/portfolios/1/smart-config", `{"frequency":"biweekly"}`); w.Code != http.StatusOK {
		t.Fatalf("expected 200 on PUT smart-config, got %d", w.Code)
	}
	if w := do(http.MethodPost, "/api/portfolios/1/rebalances", `{"mode":"smart","remainingCycles":2}`); w.Code != http.StatusOK {
		t.Fatalf("expected 200 on smart rebalance, got %d: %s", w.Code, w.Body.String())
	}
	wFull := do(http.MethodPost, "/api/portfolios/1/rebalances", `{"mode":"full"}`)
	if wFull.Code != http.StatusOK {
		t.Fatalf("expected 200 on full rebalance, got %d", wFull.Code)
	}

	var resp struct {
		Orders    []Order `json:"orders"`
		Portfolio Summary `json:"portfolio"`
	}
	if err := json.Unmarshal(wFull.Body.Bytes(), &resp); err != nil {
		t.Fatalf("decode failed: %v", err)
	}
	if !resp.Portfolio.MaxDrift.IsZero() {
		t.Fatalf("expected 0 drift, got %s", resp.Portfolio.MaxDrift)
	}
	if w := do(http.MethodGet, "/api/portfolios/1/activity-logs", ""); w.Code != http.StatusOK {
		t.Fatalf("expected 200 on activity-logs, got %d", w.Code)
	}
}
