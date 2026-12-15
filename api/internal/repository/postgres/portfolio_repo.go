// Package postgres implements PostgreSQL repositories for Fintu.
package postgres

import (
	"context"
	"errors"
	"fmt"

	"github.com/ImSoHappi/fintu-app/api/internal/portfolio"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/shopspring/decimal"
)

// PortfolioRepo implements portfolio.Repository backed by PostgreSQL.
type PortfolioRepo struct {
	pool *pgxpool.Pool
}

// NewPortfolioRepo constructs a PostgreSQL portfolio repository.
func NewPortfolioRepo(pool *pgxpool.Pool) *PortfolioRepo {
	return &PortfolioRepo{pool: pool}
}

// GetByID loads a portfolio, its smart config, and its stock allocations.
func (r *PortfolioRepo) GetByID(ctx context.Context, id int64) (*portfolio.Portfolio, error) {
	const portfolioQuery = `
		SELECT p.id, p.name, p.wallet_balance::text, COALESCE(sc.enabled, false), COALESCE(sc.frequency, 'weekly')
		FROM portfolios p
		LEFT JOIN smart_configs sc ON sc.portfolio_id = p.id
		WHERE p.id = $1`

	var p portfolio.Portfolio
	var walletStr, freqStr string
	var enabled bool
	err := r.pool.QueryRow(ctx, portfolioQuery, id).Scan(&p.ID, &p.Name, &walletStr, &enabled, &freqStr)
	if errors.Is(err, pgx.ErrNoRows) {
		return nil, portfolio.ErrNotFound
	}
	if err != nil {
		return nil, fmt.Errorf("get portfolio %d: %w", id, err)
	}

	wallet, err := decimal.NewFromString(walletStr)
	if err != nil {
		return nil, fmt.Errorf("parse wallet balance %q: %w", walletStr, err)
	}
	p.WalletBalance = wallet
	p.SmartConfig = portfolio.SmartConfig{Enabled: enabled, Frequency: portfolio.Frequency(freqStr)}

	const allocQuery = `
		SELECT s.id, s.symbol, s.name, s.current_price::text, pa.shares::text, pa.target_weight::text
		FROM portfolio_allocations pa
		JOIN stocks s ON s.id = pa.stock_id
		WHERE pa.portfolio_id = $1
		ORDER BY s.symbol ASC`

	rows, err := r.pool.Query(ctx, allocQuery, id)
	if err != nil {
		return nil, fmt.Errorf("list allocations for portfolio %d: %w", id, err)
	}
	defer rows.Close()

	for rows.Next() {
		var alloc portfolio.Allocation
		var priceStr, sharesStr, weightStr string
		if err := rows.Scan(
			&alloc.Stock.ID,
			&alloc.Stock.Symbol,
			&alloc.Stock.Name,
			&priceStr,
			&sharesStr,
			&weightStr,
		); err != nil {
			return nil, fmt.Errorf("scan allocation: %w", err)
		}
		if alloc.Stock.Price, err = decimal.NewFromString(priceStr); err != nil {
			return nil, fmt.Errorf("parse price %q: %w", priceStr, err)
		}
		if alloc.Shares, err = decimal.NewFromString(sharesStr); err != nil {
			return nil, fmt.Errorf("parse shares %q: %w", sharesStr, err)
		}
		if alloc.TargetWeight, err = decimal.NewFromString(weightStr); err != nil {
			return nil, fmt.Errorf("parse weight %q: %w", weightStr, err)
		}
		p.Allocations = append(p.Allocations, alloc)
	}
	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("iterate allocations: %w", err)
	}

	return &p, nil
}

// UpdateWalletBalance updates the available cash balance in the portfolio wallet.
func (r *PortfolioRepo) UpdateWalletBalance(ctx context.Context, id int64, walletBalance decimal.Decimal) error {
	const query = `
		UPDATE portfolios
		SET wallet_balance = $1, updated_at = NOW()
		WHERE id = $2`

	tag, err := r.pool.Exec(ctx, query, walletBalance.StringFixed(portfolio.MoneyScale), id)
	if err != nil {
		return fmt.Errorf("update wallet balance: %w", err)
	}
	if tag.RowsAffected() == 0 {
		return portfolio.ErrNotFound
	}
	return nil
}

// ReplaceAllocations atomically replaces target weights and share holdings for a portfolio.
func (r *PortfolioRepo) ReplaceAllocations(ctx context.Context, portfolioID int64, allocations []portfolio.Allocation) error {
	tx, err := r.pool.Begin(ctx)
	if err != nil {
		return fmt.Errorf("begin replace allocations tx: %w", err)
	}
	defer func() { _ = tx.Rollback(ctx) }()

	if _, err := tx.Exec(ctx, `DELETE FROM portfolio_allocations WHERE portfolio_id = $1`, portfolioID); err != nil {
		return fmt.Errorf("clear allocations: %w", err)
	}

	const insertQuery = `
		INSERT INTO portfolio_allocations (portfolio_id, stock_id, shares, target_weight)
		VALUES ($1, $2, $3, $4)`

	for _, alloc := range allocations {
		if _, err := tx.Exec(
			ctx,
			insertQuery,
			portfolioID,
			alloc.Stock.ID,
			alloc.Shares.StringFixed(portfolio.ShareScale),
			alloc.TargetWeight.StringFixed(portfolio.WeightScale),
		); err != nil {
			return fmt.Errorf("insert allocation %s: %w", alloc.Stock.Symbol, err)
		}
	}

	if err := tx.Commit(ctx); err != nil {
		return fmt.Errorf("commit replace allocations tx: %w", err)
	}
	return nil
}

// UpdateSmartConfig upserts the Smart Rebalance enabled state and frequency for a portfolio.
func (r *PortfolioRepo) UpdateSmartConfig(ctx context.Context, portfolioID int64, cfg portfolio.SmartConfig) error {
	const query = `
		INSERT INTO smart_configs (portfolio_id, enabled, frequency, updated_at)
		VALUES ($1, $2, $3, NOW())
		ON CONFLICT (portfolio_id)
		DO UPDATE SET enabled = EXCLUDED.enabled, frequency = EXCLUDED.frequency, updated_at = NOW()`

	if _, err := r.pool.Exec(ctx, query, portfolioID, cfg.Enabled, string(cfg.Frequency)); err != nil {
		return fmt.Errorf("upsert smart config: %w", err)
	}
	return nil
}

// SaveRebalanceState atomically persists updated shares, wallet balance, and an activity log entry.
func (r *PortfolioRepo) SaveRebalanceState(ctx context.Context, p *portfolio.Portfolio, logEntry portfolio.ActivityLog) error {
	tx, err := r.pool.Begin(ctx)
	if err != nil {
		return fmt.Errorf("begin rebalance tx: %w", err)
	}
	defer func() { _ = tx.Rollback(ctx) }()

	const updateWallet = `
		UPDATE portfolios
		SET wallet_balance = $1, updated_at = NOW()
		WHERE id = $2`

	if _, err := tx.Exec(ctx, updateWallet, p.WalletBalance.StringFixed(portfolio.MoneyScale), p.ID); err != nil {
		return fmt.Errorf("update portfolio wallet: %w", err)
	}

	const updateShares = `
		UPDATE portfolio_allocations
		SET shares = $1
		WHERE portfolio_id = $2 AND stock_id = $3`

	for _, alloc := range p.Allocations {
		if _, err := tx.Exec(
			ctx,
			updateShares,
			alloc.Shares.StringFixed(portfolio.ShareScale),
			p.ID,
			alloc.Stock.ID,
		); err != nil {
			return fmt.Errorf("update shares for %s: %w", alloc.Stock.Symbol, err)
		}
	}

	const insertLog = `
		INSERT INTO activity_logs (portfolio_id, action_type, summary)
		VALUES ($1, $2, $3)`

	if _, err := tx.Exec(ctx, insertLog, logEntry.PortfolioID, logEntry.ActionType, logEntry.Summary); err != nil {
		return fmt.Errorf("insert activity log: %w", err)
	}

	if err := tx.Commit(ctx); err != nil {
		return fmt.Errorf("commit rebalance tx: %w", err)
	}
	return nil
}

// ListActivityLogs returns the most recent activity log entries for a portfolio.
func (r *PortfolioRepo) ListActivityLogs(ctx context.Context, portfolioID int64, limit int) ([]portfolio.ActivityLog, error) {
	if limit <= 0 {
		limit = 20
	}
	const query = `
		SELECT id, portfolio_id, action_type, summary, created_at
		FROM activity_logs
		WHERE portfolio_id = $1
		ORDER BY created_at DESC, id DESC
		LIMIT $2`

	rows, err := r.pool.Query(ctx, query, portfolioID, limit)
	if err != nil {
		return nil, fmt.Errorf("list activity logs: %w", err)
	}
	defer rows.Close()

	var logs []portfolio.ActivityLog
	for rows.Next() {
		var entry portfolio.ActivityLog
		if err := rows.Scan(&entry.ID, &entry.PortfolioID, &entry.ActionType, &entry.Summary, &entry.CreatedAt); err != nil {
			return nil, fmt.Errorf("scan activity log: %w", err)
		}
		logs = append(logs, entry)
	}
	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("iterate activity logs: %w", err)
	}
	return logs, nil
}

// AddActivityLog inserts a single activity log entry.
func (r *PortfolioRepo) AddActivityLog(ctx context.Context, logEntry portfolio.ActivityLog) error {
	const query = `
		INSERT INTO activity_logs (portfolio_id, action_type, summary)
		VALUES ($1, $2, $3)`

	if _, err := r.pool.Exec(ctx, query, logEntry.PortfolioID, logEntry.ActionType, logEntry.Summary); err != nil {
		return fmt.Errorf("add activity log: %w", err)
	}
	return nil
}
