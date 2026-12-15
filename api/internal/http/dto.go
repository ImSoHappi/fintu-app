package httpapi

import (
	"time"

	"github.com/ImSoHappi/fintu-app/api/internal/domain"
	"github.com/ImSoHappi/fintu-app/api/internal/service"
)

// StockDTO represents a stock resource in JSON responses.
type StockDTO struct {
	ID     int64  `json:"id"`
	Symbol string `json:"symbol"`
	Name   string `json:"name"`
	Price  string `json:"price"`
}

// AllocationDTO represents a portfolio holding and target weight.
type AllocationDTO struct {
	Symbol        string `json:"symbol"`
	Name          string `json:"name"`
	Price         string `json:"price"`
	Shares        string `json:"shares"`
	MarketValue   string `json:"marketValue"`
	CurrentWeight string `json:"currentWeight"`
	TargetWeight  string `json:"targetWeight"`
}

// OrderDTO represents a calculated rebalance instruction.
type OrderDTO struct {
	Symbol string `json:"symbol"`
	Action string `json:"action"`
	Amount string `json:"amount"`
	Shares string `json:"shares"`
}

// ActivityLogDTO represents a persisted portfolio event.
type ActivityLogDTO struct {
	ID         int64     `json:"id"`
	ActionType string    `json:"actionType"`
	Summary    string    `json:"summary"`
	CreatedAt  time.Time `json:"createdAt"`
}

// PortfolioSummaryDTO is the main portfolio resource payload.
type PortfolioSummaryDTO struct {
	ID            int64           `json:"id"`
	Name          string          `json:"name"`
	WalletBalance string          `json:"walletBalance"`
	Frequency     string          `json:"frequency"`
	TotalValue    string          `json:"totalValue"`
	MaxDrift      string          `json:"maxDrift"`
	Allocations   []AllocationDTO `json:"allocations"`
	FullPreview   []OrderDTO      `json:"fullPreview"`
	SmartPreview  []OrderDTO      `json:"smartPreview"`
}

// RebalanceResponseDTO returns executed orders along with the updated portfolio state.
type RebalanceResponseDTO struct {
	Orders    []OrderDTO          `json:"orders"`
	Portfolio PortfolioSummaryDTO `json:"portfolio"`
}

// UpdatePriceRequest updates a stock's latest available price.
type UpdatePriceRequest struct {
	Price string `json:"price" binding:"required"`
}

// UpdatePortfolioRequest updates mutable portfolio attributes.
type UpdatePortfolioRequest struct {
	WalletBalance string `json:"walletBalance" binding:"required"`
}

// AllocationItemRequest represents a single stock target weight and holding.
type AllocationItemRequest struct {
	Symbol       string `json:"symbol" binding:"required"`
	Shares       string `json:"shares" binding:"required"`
	TargetWeight string `json:"targetWeight" binding:"required"`
}

// SetAllocationsRequest replaces target allocations for a portfolio.
type SetAllocationsRequest struct {
	Allocations []AllocationItemRequest `json:"allocations" binding:"required"`
}

// UpdateSmartConfigRequest updates the Smart Rebalance schedule frequency.
type UpdateSmartConfigRequest struct {
	Frequency string `json:"frequency" binding:"required"`
}

// ExecuteRebalanceRequest triggers either a full or smart rebalance.
type ExecuteRebalanceRequest struct {
	Mode            string `json:"mode" binding:"required"`
	RemainingCycles int    `json:"remainingCycles"`
}

func toStockDTO(s domain.Stock) StockDTO {
	return StockDTO{
		ID:     s.ID,
		Symbol: s.Symbol,
		Name:   s.Name,
		Price:  s.Price.StringFixed(domain.PriceScale),
	}
}

func toOrderDTOs(orders []domain.Order) []OrderDTO {
	out := make([]OrderDTO, 0, len(orders))
	for _, o := range orders {
		out = append(out, OrderDTO{
			Symbol: o.Symbol,
			Action: string(o.Action),
			Amount: o.Amount.StringFixed(domain.MoneyScale),
			Shares: o.Shares.StringFixed(domain.ShareScale),
		})
	}
	return out
}

func toPortfolioSummaryDTO(summary *service.PortfolioSummary) PortfolioSummaryDTO {
	p := summary.Portfolio
	allocDTOs := make([]AllocationDTO, 0, len(p.Allocations))
	for _, alloc := range p.Allocations {
		cw := summary.CurrentWeights[alloc.Stock.Symbol]
		allocDTOs = append(allocDTOs, AllocationDTO{
			Symbol:        alloc.Stock.Symbol,
			Name:          alloc.Stock.Name,
			Price:         alloc.Stock.Price.StringFixed(domain.PriceScale),
			Shares:        alloc.Shares.StringFixed(domain.ShareScale),
			MarketValue:   alloc.MarketValue().StringFixed(domain.MoneyScale),
			CurrentWeight: cw.StringFixed(domain.WeightScale),
			TargetWeight:  alloc.TargetWeight.StringFixed(domain.WeightScale),
		})
	}

	return PortfolioSummaryDTO{
		ID:            p.ID,
		Name:          p.Name,
		WalletBalance: p.WalletBalance.StringFixed(domain.MoneyScale),
		Frequency:     string(p.SmartConfig.Frequency),
		TotalValue:    summary.TotalValue.StringFixed(domain.MoneyScale),
		MaxDrift:      summary.MaxDrift.StringFixed(domain.WeightScale),
		Allocations:   allocDTOs,
		FullPreview:   toOrderDTOs(summary.FullPreview),
		SmartPreview:  toOrderDTOs(summary.SmartPreview),
	}
}

func toActivityLogDTOs(logs []domain.ActivityLog) []ActivityLogDTO {
	out := make([]ActivityLogDTO, 0, len(logs))
	for _, l := range logs {
		out = append(out, ActivityLogDTO{
			ID:         l.ID,
			ActionType: l.ActionType,
			Summary:    l.Summary,
			CreatedAt:  l.CreatedAt,
		})
	}
	return out
}
