package service

import (
	"context"
	"errors"
	"testing"

	"github.com/ImSoHappi/fintu-app/api/internal/domain"
	"github.com/shopspring/decimal"
)

type memStockRepo struct {
	stocks map[string]domain.Stock
}

func newMemStockRepo() *memStockRepo {
	return &memStockRepo{
		stocks: map[string]domain.Stock{
			"META": {ID: 1, Symbol: "META", Name: "Meta Platforms", Price: d("250.00")},
			"AAPL": {ID: 2, Symbol: "AAPL", Name: "Apple Inc.", Price: d("200.00")},
		},
	}
}

func (r *memStockRepo) List(_ context.Context) ([]domain.Stock, error) {
	out := make([]domain.Stock, 0, len(r.stocks))
	for _, s := range r.stocks {
		out = append(out, s)
	}
	return out, nil
}

func (r *memStockRepo) GetBySymbol(_ context.Context, symbol string) (*domain.Stock, error) {
	s, ok := r.stocks[symbol]
	if !ok {
		return nil, domain.ErrStockNotFound
	}
	copyS := s
	return &copyS, nil
}

func (r *memStockRepo) UpdatePrice(_ context.Context, symbol string, price decimal.Decimal) error {
	s, ok := r.stocks[symbol]
	if !ok {
		return domain.ErrStockNotFound
	}
	s.Price = price
	r.stocks[symbol] = s
	return nil
}

type memPortfolioRepo struct {
	portfolio *domain.Portfolio
	logs      []domain.ActivityLog
}

func newMemPortfolioRepo() *memPortfolioRepo {
	return &memPortfolioRepo{
		portfolio: &domain.Portfolio{
			ID:            1,
			Name:          "Mi Portafolio",
			WalletBalance: decimal.Zero,
			SmartConfig:   domain.SmartConfig{Frequency: domain.FrequencyWeekly},
		},
	}
}

func (r *memPortfolioRepo) GetByID(_ context.Context, id int64) (*domain.Portfolio, error) {
	if r.portfolio.ID != id {
		return nil, domain.ErrPortfolioNotFound
	}
	copyP := *r.portfolio
	copyP.Allocations = append([]domain.Allocation(nil), r.portfolio.Allocations...)
	return &copyP, nil
}

func (r *memPortfolioRepo) UpdateWalletBalance(_ context.Context, id int64, walletBalance decimal.Decimal) error {
	if r.portfolio.ID != id {
		return domain.ErrPortfolioNotFound
	}
	r.portfolio.WalletBalance = walletBalance
	return nil
}

func (r *memPortfolioRepo) ReplaceAllocations(_ context.Context, id int64, allocations []domain.Allocation) error {
	if r.portfolio.ID != id {
		return domain.ErrPortfolioNotFound
	}
	r.portfolio.Allocations = append([]domain.Allocation(nil), allocations...)
	return nil
}

func (r *memPortfolioRepo) UpdateSmartConfig(_ context.Context, id int64, frequency domain.Frequency) error {
	if r.portfolio.ID != id {
		return domain.ErrPortfolioNotFound
	}
	r.portfolio.SmartConfig.Frequency = frequency
	return nil
}

func (r *memPortfolioRepo) SaveRebalanceState(_ context.Context, p *domain.Portfolio, logEntry domain.ActivityLog) error {
	copyP := *p
	copyP.Allocations = append([]domain.Allocation(nil), p.Allocations...)
	r.portfolio = &copyP
	r.logs = append([]domain.ActivityLog{logEntry}, r.logs...)
	return nil
}

func (r *memPortfolioRepo) ListActivityLogs(_ context.Context, _ int64, _ int) ([]domain.ActivityLog, error) {
	return r.logs, nil
}

func (r *memPortfolioRepo) AddActivityLog(_ context.Context, logEntry domain.ActivityLog) error {
	r.logs = append([]domain.ActivityLog{logEntry}, r.logs...)
	return nil
}

func TestPortfolioService_FreshDefaultAndLifecycle(t *testing.T) {
	ctx := context.Background()
	stocks := newMemStockRepo()
	portfolios := newMemPortfolioRepo()
	stockSvc := NewStockService(stocks)
	portfolioSvc := NewPortfolioService(portfolios, stocks)

	// 1. Fresh default portfolio has wallet=0 and empty allocations without error.
	summary, err := portfolioSvc.GetSummary(ctx, 1, 4)
	if err != nil {
		t.Fatalf("unexpected error on fresh portfolio: %v", err)
	}
	if !summary.Portfolio.WalletBalance.IsZero() || len(summary.Portfolio.Allocations) != 0 {
		t.Fatalf("expected empty default portfolio, got %+v", summary.Portfolio)
	}

	// 2. Reject invalid allocation weights != 100%.
	_, err = portfolioSvc.SetAllocations(ctx, 1, []AllocationInput{
		{Symbol: "META", Shares: d("20"), TargetWeight: d("0.50")},
	})
	if !errors.Is(err, domain.ErrInvalidWeights) {
		t.Fatalf("expected ErrInvalidWeights, got %v", err)
	}

	// 3. Configure valid 40/60 allocations and wallet balance.
	_, err = portfolioSvc.SetAllocations(ctx, 1, []AllocationInput{
		{Symbol: "META", Shares: d("20"), TargetWeight: d("0.40")},
		{Symbol: "AAPL", Shares: d("25"), TargetWeight: d("0.60")},
	})
	if err != nil {
		t.Fatalf("failed to set allocations: %v", err)
	}

	if _, err := portfolioSvc.UpdateWalletBalance(ctx, 1, d("-10")); !errors.Is(err, domain.ErrInvalidWallet) {
		t.Fatalf("expected ErrInvalidWallet, got %v", err)
	}
	if _, err := portfolioSvc.UpdateWalletBalance(ctx, 1, d("1000")); err != nil {
		t.Fatalf("failed to update wallet: %v", err)
	}

	// 4. Update stock price via StockService.
	if _, err := stockSvc.UpdatePrice(ctx, "meta", d("0")); !errors.Is(err, domain.ErrInvalidPrice) {
		t.Fatalf("expected ErrInvalidPrice, got %v", err)
	}
	if _, err := stockSvc.UpdatePrice(ctx, "meta", d("250.00")); err != nil {
		t.Fatalf("failed to update price: %v", err)
	}

	// 5. Execute Smart Rebalance (4 cycles -> $250 to AAPL, $0 SELL).
	updated, orders, err := portfolioSvc.ExecuteRebalance(ctx, 1, RebalanceModeSmart, 4)
	if err != nil {
		t.Fatalf("smart rebalance failed: %v", err)
	}
	if !updated.WalletBalance.Equal(d("750.00")) {
		t.Fatalf("expected wallet 750.00, got %s", updated.WalletBalance)
	}
	for _, o := range orders {
		if o.Action == domain.ActionSell {
			t.Fatalf("unexpected SELL in smart rebalance: %+v", o)
		}
	}

	// 6. Execute Full Rebalance -> MaxDrift becomes 0 and logs are recorded.
	updated, _, err = portfolioSvc.ExecuteRebalance(ctx, 1, RebalanceModeFull, 4)
	if err != nil {
		t.Fatalf("full rebalance failed: %v", err)
	}
	if !updated.MaxDrift().IsZero() {
		t.Fatalf("expected zero drift after full rebalance, got %s", updated.MaxDrift())
	}

	logs, err := portfolioSvc.ListActivityLogs(ctx, 1, 10)
	if err != nil || len(logs) == 0 {
		t.Fatalf("expected persisted activity logs, got err=%v len=%d", err, len(logs))
	}
}
