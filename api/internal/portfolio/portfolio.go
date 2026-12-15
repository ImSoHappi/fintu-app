// Package portfolio models portfolio holdings, target allocations, and rebalance rules.
package portfolio

import (
	"context"
	"errors"
	"time"

	"github.com/ImSoHappi/fintu-app/api/internal/stock"
	"github.com/shopspring/decimal"
)

// Precision scales for monetary amounts, fractional shares, and allocation weights.
const (
	MoneyScale  int32 = 2
	ShareScale  int32 = 6
	WeightScale int32 = 4
)

// Domain validation and state errors for portfolio operations.
var (
	ErrInvalidShares        = errors.New("stock shares cannot be negative")
	ErrInvalidWeights       = errors.New("target weights must be non-negative and sum to 1.0")
	ErrInvalidWallet        = errors.New("wallet balance cannot be negative")
	ErrInvalidFrequency     = errors.New("frequency must be weekly, biweekly, or monthly")
	ErrInvalidCycles        = errors.New("remaining cycles must be at least 1")
	ErrInsufficientWallet   = errors.New("wallet balance is insufficient for smart rebalance")
	ErrEmptyPortfolio       = errors.New("portfolio must have at least one allocation")
	ErrNotFound             = errors.New("portfolio not found")
	ErrInvalidRebalanceMode = errors.New("rebalance mode must be full or smart")
	ErrSmartDisabled        = errors.New("smart rebalance is disabled")
)

// Frequency defines how often Smart Rebalance deploys wallet cash within a month.
type Frequency string

// Supported Smart Rebalance execution frequencies.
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

// Supported rebalance order directions.
const (
	ActionBuy  OrderAction = "BUY"
	ActionSell OrderAction = "SELL"
	ActionHold OrderAction = "HOLD"
)

// Allocation links a Stock to its current share holding and target portfolio weight.
type Allocation struct {
	Stock        stock.Stock     `json:"stock"`
	Shares       decimal.Decimal `json:"shares"`
	TargetWeight decimal.Decimal `json:"targetWeight"`
}

// MarketValue returns the current monetary value of this position (Shares * Stock.Price).
func (a Allocation) MarketValue() decimal.Decimal {
	return a.Shares.Mul(a.Stock.Price)
}

// SmartConfig holds the user-configured schedule for buy-only Smart Rebalance.
type SmartConfig struct {
	Enabled   bool      `json:"enabled"`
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

// Summary aggregates portfolio state, metrics, and live rebalance previews.
type Summary struct {
	Portfolio      *Portfolio                 `json:"portfolio"`
	TotalValue     decimal.Decimal            `json:"totalValue"`
	CurrentWeights map[string]decimal.Decimal `json:"currentWeights"`
	MaxDrift       decimal.Decimal            `json:"maxDrift"`
	FullPreview    []Order                    `json:"fullPreview"`
	SmartPreview   []Order                    `json:"smartPreview"`
}

// AllocationInput defines a stock target allocation and current shares submitted by the user.
type AllocationInput struct {
	Symbol       string
	Shares       decimal.Decimal
	TargetWeight decimal.Decimal
}

// Repository defines persistence operations for portfolio resources.
type Repository interface {
	GetByID(ctx context.Context, id int64) (*Portfolio, error)
	UpdateWalletBalance(ctx context.Context, id int64, walletBalance decimal.Decimal) error
	ReplaceAllocations(ctx context.Context, portfolioID int64, allocations []Allocation) error
	UpdateSmartConfig(ctx context.Context, portfolioID int64, cfg SmartConfig) error
	SaveRebalanceState(ctx context.Context, portfolio *Portfolio, logEntry ActivityLog) error
	ListActivityLogs(ctx context.Context, portfolioID int64, limit int) ([]ActivityLog, error)
	AddActivityLog(ctx context.Context, logEntry ActivityLog) error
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
			return stock.ErrInvalidPrice
		}
		if alloc.Shares.IsNegative() {
			return ErrInvalidShares
		}
		if alloc.TargetWeight.IsNegative() {
			return ErrInvalidWeights
		}
		weightSum = weightSum.Add(alloc.TargetWeight)
	}

	if weightSum.Sub(decimal.NewFromInt(1)).Abs().GreaterThan(decimal.NewFromFloat(0.0001)) {
		return ErrInvalidWeights
	}
	return nil
}

// CurrentWeights returns each stock's actual weight in the portfolio.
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
