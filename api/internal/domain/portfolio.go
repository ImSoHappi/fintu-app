package domain

import (
	"time"

	"github.com/shopspring/decimal"
)

const (
	// MoneyScale defines decimal precision for currency amounts.
	MoneyScale int32 = 2
	// ShareScale defines decimal precision for fractional share quantities.
	ShareScale int32 = 6
	// PriceScale defines decimal precision for stock prices.
	PriceScale int32 = 6
	// WeightScale defines decimal precision for target allocation weights.
	WeightScale int32 = 4
)

// Frequency defines how often Smart Rebalance deploys wallet cash within a month.
type Frequency string

const (
	FrequencyWeekly   Frequency = "weekly"
	FrequencyBiweekly Frequency = "biweekly"
	FrequencyMonthly  Frequency = "monthly"
)

// IsValid reports whether the frequency is one of the supported schedules.
func (f Frequency) IsValid() bool {
	return f == FrequencyWeekly || f == FrequencyBiweekly || f == FrequencyMonthly
}

// OrderAction represents the direction of a rebalance instruction.
type OrderAction string

const (
	ActionBuy  OrderAction = "BUY"
	ActionSell OrderAction = "SELL"
	ActionHold OrderAction = "HOLD"
)

// Allocation links a Stock to its current share holding and target portfolio weight.
type Allocation struct {
	Stock        Stock           `json:"stock"`
	Shares       decimal.Decimal `json:"shares"`
	TargetWeight decimal.Decimal `json:"targetWeight"`
}

// MarketValue returns the current monetary value of this position (Shares * Stock.Price).
func (a Allocation) MarketValue() decimal.Decimal {
	return a.Shares.Mul(a.Stock.Price)
}

// SmartConfig holds the user-configured schedule for buy-only Smart Rebalance.
type SmartConfig struct {
	Frequency Frequency `json:"frequency"`
}

// Order represents a calculated buy, sell, or hold instruction for a single stock.
type Order struct {
	Symbol string          `json:"symbol"`
	Action OrderAction     `json:"action"`
	Amount decimal.Decimal `json:"amount"`
	Shares decimal.Decimal `json:"shares"`
}

// ActivityLog records a persisted portfolio mutation event.
type ActivityLog struct {
	ID          int64     `json:"id"`
	PortfolioID int64     `json:"portfolioId"`
	ActionType  string    `json:"actionType"`
	Summary     string    `json:"summary"`
	CreatedAt   time.Time `json:"createdAt"`
}

// Portfolio aggregates holdings, target allocations, wallet cash, and smart configuration.
type Portfolio struct {
	ID            int64           `json:"id"`
	Name          string          `json:"name"`
	WalletBalance decimal.Decimal `json:"walletBalance"`
	Allocations   []Allocation    `json:"allocations"`
	SmartConfig   SmartConfig     `json:"smartConfig"`
}

// TotalValue returns the sum of market values across all stock positions.
func (p *Portfolio) TotalValue() decimal.Decimal {
	total := decimal.Zero
	for _, alloc := range p.Allocations {
		total = total.Add(alloc.MarketValue())
	}
	return total
}

// Validate enforces all domain invariants on the portfolio before calculations or persistence.
func (p *Portfolio) Validate() error {
	if len(p.Allocations) == 0 {
		return ErrEmptyPortfolio
	}
	if p.WalletBalance.IsNegative() {
		return ErrInvalidWallet
	}
	if !p.SmartConfig.Frequency.IsValid() {
		return ErrInvalidFrequency
	}

	weightSum := decimal.Zero
	for _, alloc := range p.Allocations {
		if !alloc.Stock.Price.GreaterThan(decimal.Zero) {
			return ErrInvalidPrice
		}
		if alloc.Shares.IsNegative() {
			return ErrInvalidShares
		}
		if alloc.TargetWeight.IsNegative() {
			return ErrInvalidWeights
		}
		weightSum = weightSum.Add(alloc.TargetWeight)
	}

	// Allow negligible rounding dust (0.0001) while requiring weights to sum to 1.0 (100%).
	if weightSum.Sub(decimal.NewFromInt(1)).Abs().GreaterThan(decimal.NewFromFloat(0.0001)) {
		return ErrInvalidWeights
	}
	return nil
}

// CurrentWeights returns each stock's actual weight in the portfolio.
// When TotalValue is zero, every stock has weight 0.
func (p *Portfolio) CurrentWeights() map[string]decimal.Decimal {
	weights := make(map[string]decimal.Decimal, len(p.Allocations))
	total := p.TotalValue()
	for _, alloc := range p.Allocations {
		if total.IsZero() {
			weights[alloc.Stock.Symbol] = decimal.Zero
			continue
		}
		weights[alloc.Stock.Symbol] = alloc.MarketValue().Div(total).Round(WeightScale)
	}
	return weights
}

// MaxDrift returns the largest absolute difference between actual and target weights.
func (p *Portfolio) MaxDrift() decimal.Decimal {
	weights := p.CurrentWeights()
	maxDrift := decimal.Zero
	for _, alloc := range p.Allocations {
		drift := weights[alloc.Stock.Symbol].Sub(alloc.TargetWeight).Abs()
		if drift.GreaterThan(maxDrift) {
			maxDrift = drift
		}
	}
	return maxDrift.Round(WeightScale)
}
