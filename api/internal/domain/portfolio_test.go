package domain

import (
	"errors"
	"testing"

	"github.com/shopspring/decimal"
)

func d(v string) decimal.Decimal {
	val, err := decimal.NewFromString(v)
	if err != nil {
		panic(err)
	}
	return val
}

func TestStockCurrentPrice(t *testing.T) {
	s := Stock{ID: 1, Symbol: "META", Name: "Meta Platforms", Price: d("200.00")}

	if err := s.CurrentPrice(d("237.50")); err != nil {
		t.Fatalf("expected valid price update, got %v", err)
	}
	if !s.Price.Equal(d("237.50")) {
		t.Fatalf("expected price 237.50, got %s", s.Price)
	}

	for _, bad := range []string{"0", "-10.50"} {
		if err := s.CurrentPrice(d(bad)); !errors.Is(err, ErrInvalidPrice) {
			t.Fatalf("price %s: expected ErrInvalidPrice, got %v", bad, err)
		}
	}
}

func TestPortfolioValidate(t *testing.T) {
	validPortfolio := func() *Portfolio {
		return &Portfolio{
			ID:            1,
			Name:          "Core",
			WalletBalance: d("1000.00"),
			SmartConfig:   SmartConfig{Frequency: FrequencyWeekly},
			Allocations: []Allocation{
				{Stock: Stock{Symbol: "META", Price: d("200")}, Shares: d("20"), TargetWeight: d("0.40")},
				{Stock: Stock{Symbol: "AAPL", Price: d("150")}, Shares: d("40"), TargetWeight: d("0.60")},
			},
		}
	}

	if err := validPortfolio().Validate(); err != nil {
		t.Fatalf("expected valid portfolio, got %v", err)
	}

	t.Run("empty portfolio", func(t *testing.T) {
		p := validPortfolio()
		p.Allocations = nil
		if err := p.Validate(); !errors.Is(err, ErrEmptyPortfolio) {
			t.Fatalf("expected ErrEmptyPortfolio, got %v", err)
		}
	})

	t.Run("weights do not sum to 100%", func(t *testing.T) {
		p := validPortfolio()
		p.Allocations[1].TargetWeight = d("0.50")
		if err := p.Validate(); !errors.Is(err, ErrInvalidWeights) {
			t.Fatalf("expected ErrInvalidWeights, got %v", err)
		}
	})

	t.Run("negative shares", func(t *testing.T) {
		p := validPortfolio()
		p.Allocations[0].Shares = d("-1")
		if err := p.Validate(); !errors.Is(err, ErrInvalidShares) {
			t.Fatalf("expected ErrInvalidShares, got %v", err)
		}
	})

	t.Run("negative wallet", func(t *testing.T) {
		p := validPortfolio()
		p.WalletBalance = d("-5.00")
		if err := p.Validate(); !errors.Is(err, ErrInvalidWallet) {
			t.Fatalf("expected ErrInvalidWallet, got %v", err)
		}
	})

	t.Run("invalid frequency", func(t *testing.T) {
		p := validPortfolio()
		p.SmartConfig.Frequency = Frequency("daily")
		if err := p.Validate(); !errors.Is(err, ErrInvalidFrequency) {
			t.Fatalf("expected ErrInvalidFrequency, got %v", err)
		}
	})
}

func TestPortfolioMetrics(t *testing.T) {
	p := &Portfolio{
		ID:            1,
		Name:          "Core",
		WalletBalance: d("500.00"),
		SmartConfig:   SmartConfig{Frequency: FrequencyWeekly},
		Allocations: []Allocation{
			// META: 20 * 250 = 5000 (50%, target 40% -> drift 0.10)
			{Stock: Stock{Symbol: "META", Price: d("250")}, Shares: d("20"), TargetWeight: d("0.40")},
			// AAPL: 25 * 200 = 5000 (50%, target 60% -> drift 0.10)
			{Stock: Stock{Symbol: "AAPL", Price: d("200")}, Shares: d("25"), TargetWeight: d("0.60")},
		},
	}

	if !p.TotalValue().Equal(d("10000")) {
		t.Fatalf("expected total 10000, got %s", p.TotalValue())
	}

	weights := p.CurrentWeights()
	if !weights["META"].Equal(d("0.5")) || !weights["AAPL"].Equal(d("0.5")) {
		t.Fatalf("unexpected weights: %+v", weights)
	}

	if !p.MaxDrift().Equal(d("0.1")) {
		t.Fatalf("expected max drift 0.1, got %s", p.MaxDrift())
	}
}
