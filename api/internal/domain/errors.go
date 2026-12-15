package domain

import "errors"

var (
	// ErrInvalidPrice indicates a stock price that is zero or negative.
	ErrInvalidPrice = errors.New("stock price must be greater than zero")
	// ErrInvalidShares indicates a negative share quantity.
	ErrInvalidShares = errors.New("stock shares cannot be negative")
	// ErrInvalidWeights indicates negative weights or a portfolio allocation sum different from 100%.
	ErrInvalidWeights = errors.New("target weights must be non-negative and sum to 1.0")
	// ErrInvalidWallet indicates a negative wallet balance.
	ErrInvalidWallet = errors.New("wallet balance cannot be negative")
	// ErrInvalidFrequency indicates an unsupported smart rebalance frequency.
	ErrInvalidFrequency = errors.New("frequency must be weekly, biweekly, or monthly")
	// ErrInvalidCycles indicates a remaining cycle count less than 1.
	ErrInvalidCycles = errors.New("remaining cycles must be at least 1")
	// ErrInsufficientWallet indicates there is no deployable cash in the wallet.
	ErrInsufficientWallet = errors.New("wallet balance is insufficient for smart rebalance")
	// ErrStockNotFound indicates the requested stock symbol is not in the portfolio.
	ErrStockNotFound = errors.New("stock not found in portfolio")
	// ErrEmptyPortfolio indicates a portfolio has no allocations.
	ErrEmptyPortfolio = errors.New("portfolio must have at least one allocation")
	// ErrPortfolioNotFound indicates the requested portfolio does not exist.
	ErrPortfolioNotFound = errors.New("portfolio not found")
	// ErrInvalidRebalanceMode indicates an unsupported rebalance mode.
	ErrInvalidRebalanceMode = errors.New("rebalance mode must be full or smart")
)
