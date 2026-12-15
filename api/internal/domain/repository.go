package domain

import (
	"context"

	"github.com/shopspring/decimal"
)

// PortfolioRepository defines persistence operations required by the application services.
type PortfolioRepository interface {
	GetDefault(ctx context.Context) (*Portfolio, []ActivityLog, error)
	SavePortfolioState(ctx context.Context, portfolio *Portfolio, logEntry ActivityLog) error
	UpdateStockPrice(ctx context.Context, portfolioID int64, symbol string, price decimal.Decimal, logEntry ActivityLog) error
	UpdateSmartConfig(ctx context.Context, portfolioID int64, frequency Frequency, walletBalance *decimal.Decimal) error
}
