package stock

import (
	"context"
	"errors"
	"fmt"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/shopspring/decimal"
)

// PostgresRepo implements Repository backed by PostgreSQL.
type PostgresRepo struct {
	pool *pgxpool.Pool
}

// NewPostgresRepo constructs a PostgreSQL stock repository.
func NewPostgresRepo(pool *pgxpool.Pool) *PostgresRepo {
	return &PostgresRepo{pool: pool}
}

// List returns all stocks in the catalog ordered by symbol.
func (r *PostgresRepo) List(ctx context.Context) ([]Stock, error) {
	const query = `
		SELECT id, symbol, name, current_price::text
		FROM stocks
		ORDER BY symbol ASC`

	rows, err := r.pool.Query(ctx, query)
	if err != nil {
		return nil, fmt.Errorf("list stocks: %w", err)
	}
	defer rows.Close()

	var stocks []Stock
	for rows.Next() {
		var s Stock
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
func (r *PostgresRepo) GetBySymbol(ctx context.Context, symbol string) (*Stock, error) {
	const query = `
		SELECT id, symbol, name, current_price::text
		FROM stocks
		WHERE symbol = $1`

	var s Stock
	var priceStr string
	err := r.pool.QueryRow(ctx, query, symbol).Scan(&s.ID, &s.Symbol, &s.Name, &priceStr)
	if errors.Is(err, pgx.ErrNoRows) {
		return nil, ErrNotFound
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
func (r *PostgresRepo) UpdatePrice(ctx context.Context, symbol string, price decimal.Decimal) error {
	const query = `
		UPDATE stocks
		SET current_price = $1, updated_at = NOW()
		WHERE symbol = $2`

	tag, err := r.pool.Exec(ctx, query, price.StringFixed(PriceScale), symbol)
	if err != nil {
		return fmt.Errorf("update stock price %s: %w", symbol, err)
	}
	if tag.RowsAffected() == 0 {
		return ErrNotFound
	}
	return nil
}
