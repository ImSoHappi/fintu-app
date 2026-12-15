package domain

import (
	"context"

	"github.com/shopspring/decimal"
)

// StockRepository defines persistence operations for the stock catalog resource.
type StockRepository interface {
	List(ctx context.Context) ([]Stock, error)
	GetBySymbol(ctx context.Context, symbol string) (*Stock, error)
	UpdatePrice(ctx context.Context, symbol string, price decimal.Decimal) error
}

// PortfolioRepository defines persistence operations for portfolio resources.
type PortfolioRepository interface {
	GetByID(ctx context.Context, id int64) (*Portfolio, error)
	UpdateWalletBalance(ctx context.Context, id int64, walletBalance decimal.Decimal) error
	ReplaceAllocations(ctx context.Context, portfolioID int64, allocations []Allocation) error
	UpdateSmartConfig(ctx context.Context, portfolioID int64, frequency Frequency) error
	SaveRebalanceState(ctx context.Context, portfolio *Portfolio, logEntry ActivityLog) error
	ListActivityLogs(ctx context.Context, portfolioID int64, limit int) ([]ActivityLog, error)
	AddActivityLog(ctx context.Context, logEntry ActivityLog) error
}
