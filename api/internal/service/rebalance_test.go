package service

import (
	"errors"
	"testing"

	"github.com/ImSoHappi/fintu-app/api/internal/domain"
	"github.com/shopspring/decimal"
)

func d(v string) decimal.Decimal {
	val, err := decimal.NewFromString(v)
	if err != nil {
		panic(err)
	}
	return val
}

func sampleDriftedPortfolio() *domain.Portfolio {
	// Total value: META (20 * 250 = 5000, 50%) + AAPL (25 * 200 = 5000, 50%) = 10000
	// Target: 40% META ($4000), 60% AAPL ($6000) -> SELL $1000 META, BUY $1000 AAPL
	return &domain.Portfolio{
		ID:            1,
		Name:          "Fintu Core",
		WalletBalance: d("1000.00"),
		SmartConfig:   domain.SmartConfig{Frequency: domain.FrequencyWeekly},
		Allocations: []domain.Allocation{
			{Stock: domain.Stock{ID: 1, Symbol: "META", Name: "Meta", Price: d("250.00")}, Shares: d("20"), TargetWeight: d("0.40")},
			{Stock: domain.Stock{ID: 2, Symbol: "AAPL", Name: "Apple", Price: d("200.00")}, Shares: d("25"), TargetWeight: d("0.60")},
		},
	}
}

func TestCalculateRebalance_BuyAndSell(t *testing.T) {
	p := sampleDriftedPortfolio()

	orders, err := CalculateRebalance(p)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	buySum := decimal.Zero
	sellSum := decimal.Zero
	for _, o := range orders {
		switch o.Action {
		case domain.ActionBuy:
			buySum = buySum.Add(o.Amount)
		case domain.ActionSell:
			sellSum = sellSum.Add(o.Amount)
		}
	}

	if !buySum.Equal(d("1000.00")) || !sellSum.Equal(d("1000.00")) {
		t.Fatalf("expected balanced buy/sell of 1000.00, got buy=%s sell=%s", buySum, sellSum)
	}

	if err := ApplyOrders(p, orders); err != nil {
		t.Fatalf("apply orders failed: %v", err)
	}
	if !p.MaxDrift().IsZero() {
		t.Fatalf("expected 0 drift after full rebalance, got %s", p.MaxDrift())
	}
}

func TestCalculateRebalance_AlreadyBalanced(t *testing.T) {
	p := &domain.Portfolio{
		ID:            1,
		Name:          "Balanced",
		WalletBalance: d("0"),
		SmartConfig:   domain.SmartConfig{Frequency: domain.FrequencyMonthly},
		Allocations: []domain.Allocation{
			{Stock: domain.Stock{Symbol: "META", Price: d("200")}, Shares: d("20"), TargetWeight: d("0.40")},
			{Stock: domain.Stock{Symbol: "AAPL", Price: d("150")}, Shares: d("40"), TargetWeight: d("0.60")},
		},
	}

	orders, err := CalculateRebalance(p)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	for _, o := range orders {
		if o.Action != domain.ActionHold {
			t.Fatalf("expected HOLD for %s, got %s", o.Symbol, o.Action)
		}
	}
}

func TestCalculateSmartRebalance_BuyOnlyUnderweightFirst(t *testing.T) {
	p := sampleDriftedPortfolio()
	// Remaining cycles = 4 -> cycleCash = 1000.00 / 4 = 250.00
	// Post total = 10250 -> META target = 4100 (already 5000, deficit 0), AAPL target = 6150 (deficit 1150)
	// 100% of 250.00 must go to AAPL; META must be HOLD (zero SELL).
	orders, newWallet, err := CalculateSmartRebalance(p, 4)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	if !newWallet.Equal(d("750.00")) {
		t.Fatalf("expected remaining wallet 750.00, got %s", newWallet)
	}

	for _, o := range orders {
		if o.Action == domain.ActionSell {
			t.Fatalf("smart rebalance must never emit SELL, got %+v", o)
		}
		if o.Symbol == "META" && o.Action != domain.ActionHold {
			t.Fatalf("expected META HOLD, got %+v", o)
		}
		if o.Symbol == "AAPL" && (!o.Amount.Equal(d("250.00")) || o.Action != domain.ActionBuy) {
			t.Fatalf("expected AAPL BUY 250.00, got %+v", o)
		}
	}
}

func TestCalculateSmartRebalance_RoundingResidualAndBalancedFallback(t *testing.T) {
	// Balanced portfolio with tricky division: 1000.00 / 3 = 333.33
	p := &domain.Portfolio{
		ID:            1,
		Name:          "Balanced",
		WalletBalance: d("1000.00"),
		SmartConfig:   domain.SmartConfig{Frequency: domain.FrequencyWeekly},
		Allocations: []domain.Allocation{
			{Stock: domain.Stock{Symbol: "META", Price: d("200")}, Shares: d("20"), TargetWeight: d("0.40")},
			{Stock: domain.Stock{Symbol: "AAPL", Price: d("150")}, Shares: d("40"), TargetWeight: d("0.60")},
		},
	}

	orders, newWallet, err := CalculateSmartRebalance(p, 3)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	deployed := decimal.Zero
	for _, o := range orders {
		if o.Action == domain.ActionSell {
			t.Fatalf("unexpected SELL order: %+v", o)
		}
		deployed = deployed.Add(o.Amount)
	}

	if !deployed.Equal(d("333.33")) {
		t.Fatalf("expected full cycleCash 333.33 deployed, got %s", deployed)
	}
	if !newWallet.Equal(d("666.67")) {
		t.Fatalf("expected remaining wallet 666.67, got %s", newWallet)
	}
}

func TestCalculateSmartRebalance_Errors(t *testing.T) {
	p := sampleDriftedPortfolio()

	if _, _, err := CalculateSmartRebalance(p, 0); !errors.Is(err, domain.ErrInvalidCycles) {
		t.Fatalf("expected ErrInvalidCycles, got %v", err)
	}

	p.WalletBalance = decimal.Zero
	if _, _, err := CalculateSmartRebalance(p, 2); !errors.Is(err, domain.ErrInsufficientWallet) {
		t.Fatalf("expected ErrInsufficientWallet, got %v", err)
	}
}
