package service

import (
	"context"
	"fmt"
	"strings"

	"github.com/ImSoHappi/fintu-app/api/internal/domain"
	"github.com/shopspring/decimal"
)

const (
	RebalanceModeFull  = "full"
	RebalanceModeSmart = "smart"
)

// AllocationInput defines a stock target allocation and current shares submitted by the user.
type AllocationInput struct {
	Symbol       string
	Shares       decimal.Decimal
	TargetWeight decimal.Decimal
}

// PortfolioSummary aggregates portfolio state, metrics, and live rebalance previews.
type PortfolioSummary struct {
	Portfolio      *domain.Portfolio          `json:"portfolio"`
	TotalValue     decimal.Decimal            `json:"totalValue"`
	CurrentWeights map[string]decimal.Decimal `json:"currentWeights"`
	MaxDrift       decimal.Decimal            `json:"maxDrift"`
	FullPreview    []domain.Order             `json:"fullPreview"`
	SmartPreview   []domain.Order             `json:"smartPreview"`
}

// PortfolioService orchestrates portfolio use cases across domain rules and persistence.
type PortfolioService struct {
	portfolios domain.PortfolioRepository
	stocks     domain.StockRepository
}

// NewPortfolioService constructs a PortfolioService.
func NewPortfolioService(portfolios domain.PortfolioRepository, stocks domain.StockRepository) *PortfolioService {
	return &PortfolioService{
		portfolios: portfolios,
		stocks:     stocks,
	}
}

// GetSummary returns portfolio details, drift metrics, and live previews for both rebalance modes.
func (s *PortfolioService) GetSummary(ctx context.Context, portfolioID int64, remainingCycles int) (*PortfolioSummary, error) {
	p, err := s.portfolios.GetByID(ctx, portfolioID)
	if err != nil {
		return nil, err
	}

	summary := &PortfolioSummary{
		Portfolio:      p,
		TotalValue:     p.TotalValue(),
		CurrentWeights: p.CurrentWeights(),
		MaxDrift:       p.MaxDrift(),
	}

	if len(p.Allocations) == 0 {
		return summary, nil
	}

	fullPreview, err := CalculateRebalance(p)
	if err != nil {
		return nil, err
	}
	summary.FullPreview = fullPreview

	if remainingCycles >= 1 && p.WalletBalance.GreaterThan(decimal.Zero) {
		smartPreview, _, err := CalculateSmartRebalance(p, remainingCycles)
		if err == nil {
			summary.SmartPreview = smartPreview
		}
	}

	return summary, nil
}

// UpdateWalletBalance sets the portfolio's available cash balance.
func (s *PortfolioService) UpdateWalletBalance(ctx context.Context, portfolioID int64, balance decimal.Decimal) (*domain.Portfolio, error) {
	if balance.IsNegative() {
		return nil, domain.ErrInvalidWallet
	}
	rounded := balance.Round(domain.MoneyScale)
	if err := s.portfolios.UpdateWalletBalance(ctx, portfolioID, rounded); err != nil {
		return nil, err
	}
	_ = s.portfolios.AddActivityLog(ctx, domain.ActivityLog{
		PortfolioID: portfolioID,
		ActionType:  "WALLET_UPDATE",
		Summary:     fmt.Sprintf("Saldo de billetera actualizado a $%s", rounded.StringFixed(domain.MoneyScale)),
	})
	return s.portfolios.GetByID(ctx, portfolioID)
}

// SetAllocations resolves stock symbols, validates target weights (sum = 100%), and persists them.
func (s *PortfolioService) SetAllocations(ctx context.Context, portfolioID int64, inputs []AllocationInput) (*domain.Portfolio, error) {
	p, err := s.portfolios.GetByID(ctx, portfolioID)
	if err != nil {
		return nil, err
	}

	allocations := make([]domain.Allocation, 0, len(inputs))
	for _, in := range inputs {
		symbol := strings.ToUpper(strings.TrimSpace(in.Symbol))
		stock, err := s.stocks.GetBySymbol(ctx, symbol)
		if err != nil {
			return nil, err
		}
		allocations = append(allocations, domain.Allocation{
			Stock:        *stock,
			Shares:       in.Shares.Round(domain.ShareScale),
			TargetWeight: in.TargetWeight.Round(domain.WeightScale),
		})
	}

	p.Allocations = allocations
	if err := p.Validate(); err != nil {
		return nil, err
	}

	if err := s.portfolios.ReplaceAllocations(ctx, portfolioID, allocations); err != nil {
		return nil, err
	}
	_ = s.portfolios.AddActivityLog(ctx, domain.ActivityLog{
		PortfolioID: portfolioID,
		ActionType:  "ALLOCATION_UPDATE",
		Summary:     fmt.Sprintf("Asignaciones objetivo actualizadas (%d acciones)", len(allocations)),
	})
	return s.portfolios.GetByID(ctx, portfolioID)
}

// UpdateSmartConfig updates the recurring frequency for Smart Rebalance.
func (s *PortfolioService) UpdateSmartConfig(ctx context.Context, portfolioID int64, frequency domain.Frequency) error {
	if !frequency.IsValid() {
		return domain.ErrInvalidFrequency
	}
	if _, err := s.portfolios.GetByID(ctx, portfolioID); err != nil {
		return err
	}
	return s.portfolios.UpdateSmartConfig(ctx, portfolioID, frequency)
}

// ExecuteRebalance runs either "full" or "smart" rebalance and atomically persists the resulting state.
func (s *PortfolioService) ExecuteRebalance(ctx context.Context, portfolioID int64, mode string, remainingCycles int) (*domain.Portfolio, []domain.Order, error) {
	p, err := s.portfolios.GetByID(ctx, portfolioID)
	if err != nil {
		return nil, nil, err
	}

	var orders []domain.Order
	var actionType, summary string

	switch mode {
	case RebalanceModeFull:
		orders, err = CalculateRebalance(p)
		if err != nil {
			return nil, nil, err
		}
		actionType = "FULL_REBALANCE"
		summary = summarizeOrders("Rebalanceo completo", orders)

	case RebalanceModeSmart:
		var newWallet decimal.Decimal
		orders, newWallet, err = CalculateSmartRebalance(p, remainingCycles)
		if err != nil {
			return nil, nil, err
		}
		p.WalletBalance = newWallet
		actionType = "SMART_REBALANCE"
		summary = summarizeOrders("Rebalanceo Smart", orders)

	default:
		return nil, nil, domain.ErrInvalidRebalanceMode
	}

	if err := ApplyOrders(p, orders); err != nil {
		return nil, nil, err
	}

	logEntry := domain.ActivityLog{
		PortfolioID: portfolioID,
		ActionType:  actionType,
		Summary:     summary,
	}
	if err := s.portfolios.SaveRebalanceState(ctx, p, logEntry); err != nil {
		return nil, nil, err
	}

	return p, orders, nil
}

// ListActivityLogs returns recent activity events for a portfolio.
func (s *PortfolioService) ListActivityLogs(ctx context.Context, portfolioID int64, limit int) ([]domain.ActivityLog, error) {
	return s.portfolios.ListActivityLogs(ctx, portfolioID, limit)
}

func summarizeOrders(prefix string, orders []domain.Order) string {
	var parts []string
	for _, o := range orders {
		if o.Action == domain.ActionHold {
			continue
		}
		parts = append(parts, fmt.Sprintf("%s %s ($%s)", o.Action, o.Symbol, o.Amount.StringFixed(domain.MoneyScale)))
	}
	if len(parts) == 0 {
		return prefix + ": sin cambios"
	}
	return prefix + ": " + strings.Join(parts, ", ")
}
