package portfolio

import (
	"context"
	"fmt"
	"strings"

	"github.com/ImSoHappi/fintu-app/api/internal/stock"
	"github.com/shopspring/decimal"
)

// Supported rebalance execution modes.
const (
	RebalanceModeFull  = "full"
	RebalanceModeSmart = "smart"
)

// Service orchestrates portfolio use cases across business rules and persistence.
type Service struct {
	repo   Repository
	stocks stock.Repository
}

// NewService constructs a portfolio Service.
func NewService(repo Repository, stocks stock.Repository) *Service {
	return &Service{
		repo:   repo,
		stocks: stocks,
	}
}

// GetSummary returns portfolio details, drift metrics, and live previews for both rebalance modes.
func (s *Service) GetSummary(ctx context.Context, portfolioID int64, remainingCycles int) (*Summary, error) {
	p, err := s.repo.GetByID(ctx, portfolioID)
	if err != nil {
		return nil, err
	}

	summary := &Summary{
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

	if p.SmartConfig.Enabled && remainingCycles >= 1 && p.WalletBalance.GreaterThan(decimal.Zero) {
		smartPreview, _, err := CalculateSmartRebalance(p, remainingCycles)
		if err == nil {
			summary.SmartPreview = smartPreview
		}
	}

	return summary, nil
}

// UpdateWalletBalance sets the portfolio's available cash balance.
func (s *Service) UpdateWalletBalance(ctx context.Context, portfolioID int64, balance decimal.Decimal) (*Portfolio, error) {
	if balance.IsNegative() {
		return nil, ErrInvalidWallet
	}
	rounded := balance.Round(MoneyScale)
	if err := s.repo.UpdateWalletBalance(ctx, portfolioID, rounded); err != nil {
		return nil, err
	}
	_ = s.repo.AddActivityLog(ctx, ActivityLog{
		PortfolioID: portfolioID,
		ActionType:  "WALLET_UPDATE",
		Summary:     fmt.Sprintf("Saldo de billetera actualizado a $%s", rounded.StringFixed(MoneyScale)),
	})
	return s.repo.GetByID(ctx, portfolioID)
}

// SetAllocations resolves stock symbols, validates target weights (sum = 100%), and persists them.
func (s *Service) SetAllocations(ctx context.Context, portfolioID int64, inputs []AllocationInput) (*Portfolio, error) {
	p, err := s.repo.GetByID(ctx, portfolioID)
	if err != nil {
		return nil, err
	}

	allocations := make([]Allocation, 0, len(inputs))
	seen := make(map[string]struct{}, len(inputs))
	for _, in := range inputs {
		symbol := strings.ToUpper(strings.TrimSpace(in.Symbol))
		if _, exists := seen[symbol]; exists {
			return nil, ErrInvalidWeights
		}
		seen[symbol] = struct{}{}
		st, err := s.stocks.GetBySymbol(ctx, symbol)
		if err != nil {
			return nil, err
		}
		allocations = append(allocations, Allocation{
			Stock:        *st,
			Shares:       in.Shares.Round(ShareScale),
			TargetWeight: in.TargetWeight.Round(WeightScale),
		})
	}

	p.Allocations = allocations
	if err := p.Validate(); err != nil {
		return nil, err
	}

	if err := s.repo.ReplaceAllocations(ctx, portfolioID, allocations); err != nil {
		return nil, err
	}
	_ = s.repo.AddActivityLog(ctx, ActivityLog{
		PortfolioID: portfolioID,
		ActionType:  "ALLOCATION_UPDATE",
		Summary:     fmt.Sprintf("Asignaciones objetivo actualizadas (%d acciones)", len(allocations)),
	})
	return s.repo.GetByID(ctx, portfolioID)
}

// UpdateSmartConfig updates the Smart Rebalance enabled state and recurring frequency.
func (s *Service) UpdateSmartConfig(ctx context.Context, portfolioID int64, cfg SmartConfig) error {
	if !cfg.Frequency.IsValid() {
		return ErrInvalidFrequency
	}
	if _, err := s.repo.GetByID(ctx, portfolioID); err != nil {
		return err
	}
	if err := s.repo.UpdateSmartConfig(ctx, portfolioID, cfg); err != nil {
		return err
	}
	state := "desactivado"
	if cfg.Enabled {
		state = "activado"
	}
	_ = s.repo.AddActivityLog(ctx, ActivityLog{
		PortfolioID: portfolioID,
		ActionType:  "SMART_CONFIG_UPDATE",
		Summary:     fmt.Sprintf("Rebalanceo Smart %s (%s)", state, cfg.Frequency),
	})
	return nil
}

// ExecuteRebalance runs either "full" or "smart" rebalance and atomically persists the resulting state.
func (s *Service) ExecuteRebalance(ctx context.Context, portfolioID int64, mode string, remainingCycles int) (*Portfolio, []Order, error) {
	p, err := s.repo.GetByID(ctx, portfolioID)
	if err != nil {
		return nil, nil, err
	}

	var orders []Order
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
		if !p.SmartConfig.Enabled {
			return nil, nil, ErrSmartDisabled
		}
		var newWallet decimal.Decimal
		orders, newWallet, err = CalculateSmartRebalance(p, remainingCycles)
		if err != nil {
			return nil, nil, err
		}
		p.WalletBalance = newWallet
		actionType = "SMART_REBALANCE"
		summary = summarizeOrders("Rebalanceo Smart", orders)

	default:
		return nil, nil, ErrInvalidRebalanceMode
	}

	if err := ApplyOrders(p, orders); err != nil {
		return nil, nil, err
	}

	logEntry := ActivityLog{
		PortfolioID: portfolioID,
		ActionType:  actionType,
		Summary:     summary,
	}
	if err := s.repo.SaveRebalanceState(ctx, p, logEntry); err != nil {
		return nil, nil, err
	}

	return p, orders, nil
}

// ListActivityLogs returns recent activity events for a portfolio.
func (s *Service) ListActivityLogs(ctx context.Context, portfolioID int64, limit int) ([]ActivityLog, error) {
	return s.repo.ListActivityLogs(ctx, portfolioID, limit)
}

func summarizeOrders(prefix string, orders []Order) string {
	var parts []string
	for _, o := range orders {
		if o.Action == ActionHold {
			continue
		}
		parts = append(parts, fmt.Sprintf("%s %s ($%s)", o.Action, o.Symbol, o.Amount.StringFixed(MoneyScale)))
	}
	if len(parts) == 0 {
		return prefix + ": sin cambios"
	}
	return prefix + ": " + strings.Join(parts, ", ")
}
