package postgres

import (
	"context"
	"errors"
	"fmt"

	"github.com/ImSoHappi/fintu-app/api/internal/domain"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/shopspring/decimal"
)

// StockRepo implements domain.StockRepository backed by PostgreSQL.
type StockRepo struct {
	pool *pgxpool.Pool
}

// NewStockRepo constructs a PostgreSQL stock repository.
func NewStockRepo(pool *pgxpool.Pool) *StockRepo {
	return &StockRepo{pool: pool}
}

// List returns all stocks in the catalog ordered by symbol.
func (r *StockRepo) List(ctx context.Context) ([]domain.Stock, error) {
	const query = `
		SELECT id, symbol, name, current_price::text
		FROM stocks
		ORDER BY symbol ASC`

	rows, err := r.pool.Query(ctx, query)
	if err != nil {
		return nil, fmt.Errorf("list stocks: %w", err)
	}
	defer rows.Close()

	var stocks []domain.Stock
	for rows.Next() {
		var s domain.Stock
		var priceStr string
		if err := rows.Scan(&s.ID, &s.Symbol, &s.Name, &priceStr); err != nil {
			return nil, fmt.Errorf("scan stock: %w", err)
		}
		price, err := decimal.NewFromString(priceStr)
		if err != nil {
			return nil, fmt.Errorf("parse stock price %q: %w", priceStr, err)
		}
		s.Price = price
		stocks = append(stocks, s)
	}
	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("iterate stocks: %w", err)
	}
	return stocks, nil
}

// GetBySymbol fetches a single stock by its ticker symbol.
func (r *StockRepo) GetBySymbol(ctx context.Context, symbol string) (*domain.Stock, error) {
	const query = `
		SELECT id, symbol, name, current_price::text
		FROM stocks
		WHERE symbol = $1`

	var s domain.Stock
	var priceStr string
	err := r.pool.QueryRow(ctx, query, symbol).Scan(&s.ID, &s.Symbol, &s.Name, &priceStr)
	if errors.Is(err, pgx.ErrNoRows) {
		return nil, domain.ErrStockNotFound
	}
	if err != nil {
		return nil, fmt.Errorf("get stock %s: %w", symbol, err)
	}
	price, err := decimal.NewFromString(priceStr)
	if err != nil {
		return nil, fmt.Errorf("parse stock price %q: %w", priceStr, err)
	}
	s.Price = price
	return &s, nil
}

// UpdatePrice persists a validated price update for a stock symbol.
func (r *StockRepo) UpdatePrice(ctx context.Context, symbol string, price decimal.Decimal) error {
	const query = `
		UPDATE stocks
		SET current_price = $1, updated_at = NOW()
		WHERE symbol = $2`

	tag, err := r.pool.Exec(ctx, query, price.StringFixed(domain.PriceScale), symbol)
	if err != nil {
		return fmt.Errorf("update stock price %s: %w", symbol, err)
	}
	if tag.RowsAffected() == 0 {
		return domain.ErrStockNotFound
	}
	return nil
}
