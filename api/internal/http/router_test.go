package httpapi

import (
	"bytes"
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/ImSoHappi/fintu-app/api/internal/domain"
	"github.com/ImSoHappi/fintu-app/api/internal/service"
	"github.com/gin-gonic/gin"
	"github.com/shopspring/decimal"
)

type stubStockRepo struct {
	stocks map[string]domain.Stock
}

func newStubStockRepo() *stubStockRepo {
	return &stubStockRepo{
		stocks: map[string]domain.Stock{
			"META": {ID: 1, Symbol: "META", Name: "Meta Platforms", Price: decimal.RequireFromString("250.00")},
			"AAPL": {ID: 2, Symbol: "AAPL", Name: "Apple Inc.", Price: decimal.RequireFromString("200.00")},
		},
	}
}

func (r *stubStockRepo) List(_ context.Context) ([]domain.Stock, error) {
	out := make([]domain.Stock, 0, len(r.stocks))
	for _, s := range r.stocks {
		out = append(out, s)
	}
	return out, nil
}

func (r *stubStockRepo) GetBySymbol(_ context.Context, symbol string) (*domain.Stock, error) {
	s, ok := r.stocks[symbol]
	if !ok {
		return nil, domain.ErrStockNotFound
	}
	cp := s
	return &cp, nil
}

func (r *stubStockRepo) UpdatePrice(_ context.Context, symbol string, price decimal.Decimal) error {
	s, ok := r.stocks[symbol]
	if !ok {
		return domain.ErrStockNotFound
	}
	s.Price = price
	r.stocks[symbol] = s
	return nil
}

type stubPortfolioRepo struct {
	portfolio *domain.Portfolio
	logs      []domain.ActivityLog
}

func newStubPortfolioRepo() *stubPortfolioRepo {
	return &stubPortfolioRepo{
		portfolio: &domain.Portfolio{
			ID:            1,
			Name:          "Mi Portafolio",
			WalletBalance: decimal.Zero,
			SmartConfig:   domain.SmartConfig{Frequency: domain.FrequencyWeekly},
		},
	}
}

func (r *stubPortfolioRepo) GetByID(_ context.Context, id int64) (*domain.Portfolio, error) {
	if r.portfolio.ID != id {
		return nil, domain.ErrPortfolioNotFound
	}
	cp := *r.portfolio
	cp.Allocations = append([]domain.Allocation(nil), r.portfolio.Allocations...)
	return &cp, nil
}

func (r *stubPortfolioRepo) UpdateWalletBalance(_ context.Context, id int64, walletBalance decimal.Decimal) error {
	if r.portfolio.ID != id {
		return domain.ErrPortfolioNotFound
	}
	r.portfolio.WalletBalance = walletBalance
	return nil
}

func (r *stubPortfolioRepo) ReplaceAllocations(_ context.Context, id int64, allocations []domain.Allocation) error {
	if r.portfolio.ID != id {
		return domain.ErrPortfolioNotFound
	}
	r.portfolio.Allocations = append([]domain.Allocation(nil), allocations...)
	return nil
}

func (r *stubPortfolioRepo) UpdateSmartConfig(_ context.Context, id int64, frequency domain.Frequency) error {
	if r.portfolio.ID != id {
		return domain.ErrPortfolioNotFound
	}
	r.portfolio.SmartConfig.Frequency = frequency
	return nil
}

func (r *stubPortfolioRepo) SaveRebalanceState(_ context.Context, p *domain.Portfolio, logEntry domain.ActivityLog) error {
	cp := *p
	cp.Allocations = append([]domain.Allocation(nil), p.Allocations...)
	r.portfolio = &cp
	r.logs = append([]domain.ActivityLog{logEntry}, r.logs...)
	return nil
}

func (r *stubPortfolioRepo) ListActivityLogs(_ context.Context, _ int64, _ int) ([]domain.ActivityLog, error) {
	return r.logs, nil
}

func (r *stubPortfolioRepo) AddActivityLog(_ context.Context, logEntry domain.ActivityLog) error {
	r.logs = append([]domain.ActivityLog{logEntry}, r.logs...)
	return nil
}

func setupTestRouter() *gin.Engine {
	gin.SetMode(gin.TestMode)
	stocks := newStubStockRepo()
	portfolios := newStubPortfolioRepo()
	return NewRouter(
		service.NewStockService(stocks),
		service.NewPortfolioService(portfolios, stocks),
		"http://localhost:5173",
	)
}

func doReq(r *gin.Engine, method, path, body string) *httptest.ResponseRecorder {
	req := httptest.NewRequest(method, path, bytes.NewBufferString(body))
	req.Header.Set("Content-Type", "application/json")
	w := httptest.NewRecorder()
	r.ServeHTTP(w, req)
	return w
}

func TestHTTPResourceEndpoints(t *testing.T) {
	r := setupTestRouter()

	if w := doReq(r, http.MethodGet, "/health", ""); w.Code != http.StatusOK {
		t.Fatalf("expected 200 on /health, got %d", w.Code)
	}

	if w := doReq(r, http.MethodGet, "/api/stocks", ""); w.Code != http.StatusOK {
		t.Fatalf("expected 200 on GET /api/stocks, got %d", w.Code)
	}

	// Stock price update: valid, invalid, not found
	if w := doReq(r, http.MethodPatch, "/api/stocks/META", `{"price":"260.00"}`); w.Code != http.StatusOK {
		t.Fatalf("expected 200 on PATCH /api/stocks/META, got %d: %s", w.Code, w.Body.String())
	}
	if w := doReq(r, http.MethodPatch, "/api/stocks/META", `{"price":"0"}`); w.Code != http.StatusBadRequest {
		t.Fatalf("expected 400 on zero price, got %d", w.Code)
	}
	if w := doReq(r, http.MethodPatch, "/api/stocks/UNKNOWN", `{"price":"10"}`); w.Code != http.StatusNotFound {
		t.Fatalf("expected 404 on unknown stock, got %d", w.Code)
	}

	// Portfolio initial state & not found
	if w := doReq(r, http.MethodGet, "/api/portfolios/1", ""); w.Code != http.StatusOK {
		t.Fatalf("expected 200 on GET /api/portfolios/1, got %d", w.Code)
	}
	if w := doReq(r, http.MethodGet, "/api/portfolios/999", ""); w.Code != http.StatusNotFound {
		t.Fatalf("expected 404 on GET /api/portfolios/999, got %d", w.Code)
	}

	// Set allocations: invalid sum -> 400, valid 40/60 -> 200
	if w := doReq(r, http.MethodPut, "/api/portfolios/1/allocations", `{"allocations":[{"symbol":"META","shares":"10","targetWeight":"0.50"}]}`); w.Code != http.StatusBadRequest {
		t.Fatalf("expected 400 on invalid weight sum, got %d", w.Code)
	}
	allocPayload := `{"allocations":[{"symbol":"META","shares":"20","targetWeight":"0.40"},{"symbol":"AAPL","shares":"25","targetWeight":"0.60"}]}`
	if w := doReq(r, http.MethodPut, "/api/portfolios/1/allocations", allocPayload); w.Code != http.StatusOK {
		t.Fatalf("expected 200 on PUT allocations, got %d: %s", w.Code, w.Body.String())
	}

	// Wallet & smart config
	if w := doReq(r, http.MethodPatch, "/api/portfolios/1", `{"walletBalance":"-1"}`); w.Code != http.StatusBadRequest {
		t.Fatalf("expected 400 on negative wallet, got %d", w.Code)
	}
	if w := doReq(r, http.MethodPatch, "/api/portfolios/1", `{"walletBalance":"1000.00"}`); w.Code != http.StatusOK {
		t.Fatalf("expected 200 on PATCH wallet, got %d", w.Code)
	}
	if w := doReq(r, http.MethodPut, "/api/portfolios/1/smart-config", `{"frequency":"daily"}`); w.Code != http.StatusBadRequest {
		t.Fatalf("expected 400 on invalid frequency, got %d", w.Code)
	}
	if w := doReq(r, http.MethodPut, "/api/portfolios/1/smart-config", `{"frequency":"biweekly"}`); w.Code != http.StatusOK {
		t.Fatalf("expected 200 on PUT smart-config, got %d", w.Code)
	}

	// Rebalances: invalid mode, smart, full
	if w := doReq(r, http.MethodPost, "/api/portfolios/1/rebalances", `{"mode":"auto"}`); w.Code != http.StatusBadRequest {
		t.Fatalf("expected 400 on invalid rebalance mode, got %d", w.Code)
	}
	if w := doReq(r, http.MethodPost, "/api/portfolios/1/rebalances", `{"mode":"smart","remainingCycles":2}`); w.Code != http.StatusOK {
		t.Fatalf("expected 200 on smart rebalance, got %d: %s", w.Code, w.Body.String())
	}
	wFull := doReq(r, http.MethodPost, "/api/portfolios/1/rebalances", `{"mode":"full"}`)
	if wFull.Code != http.StatusOK {
		t.Fatalf("expected 200 on full rebalance, got %d: %s", wFull.Code, wFull.Body.String())
	}

	var resp struct {
		Orders    []domain.Order           `json:"orders"`
		Portfolio service.PortfolioSummary `json:"portfolio"`
	}
	if err := json.Unmarshal(wFull.Body.Bytes(), &resp); err != nil {
		t.Fatalf("failed to decode rebalance response: %v", err)
	}
	if !resp.Portfolio.MaxDrift.IsZero() {
		t.Fatalf("expected maxDrift 0 after full rebalance, got %s", resp.Portfolio.MaxDrift)
	}

	// Activity logs
	wLogs := doReq(r, http.MethodGet, "/api/portfolios/1/activity-logs", "")
	if wLogs.Code != http.StatusOK {
		t.Fatalf("expected 200 on activity-logs, got %d", wLogs.Code)
	}
}
