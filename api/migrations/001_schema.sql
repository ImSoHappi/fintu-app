CREATE TABLE IF NOT EXISTS stocks (
    id BIGSERIAL PRIMARY KEY,
    symbol VARCHAR(16) UNIQUE NOT NULL,
    name VARCHAR(120) NOT NULL,
    current_price NUMERIC(18, 6) NOT NULL CHECK (current_price > 0),
    updated_at TIMESTAMPTZ NOT NULL DEFAULT NOW()
);

CREATE TABLE IF NOT EXISTS portfolios (
    id BIGSERIAL PRIMARY KEY,
    name VARCHAR(120) NOT NULL,
    wallet_balance NUMERIC(18, 2) NOT NULL DEFAULT 0 CHECK (wallet_balance >= 0),
    updated_at TIMESTAMPTZ NOT NULL DEFAULT NOW()
);

CREATE TABLE IF NOT EXISTS portfolio_allocations (
    id BIGSERIAL PRIMARY KEY,
    portfolio_id BIGINT NOT NULL REFERENCES portfolios(id) ON DELETE CASCADE,
    stock_id BIGINT NOT NULL REFERENCES stocks(id) ON DELETE RESTRICT,
    shares NUMERIC(18, 6) NOT NULL DEFAULT 0 CHECK (shares >= 0),
    target_weight NUMERIC(5, 4) NOT NULL CHECK (target_weight >= 0 AND target_weight <= 1),
    UNIQUE (portfolio_id, stock_id)
);

CREATE TABLE IF NOT EXISTS smart_configs (
    id BIGSERIAL PRIMARY KEY,
    portfolio_id BIGINT UNIQUE NOT NULL REFERENCES portfolios(id) ON DELETE CASCADE,
    enabled BOOLEAN NOT NULL DEFAULT FALSE,
    frequency VARCHAR(16) NOT NULL DEFAULT 'weekly',
    updated_at TIMESTAMPTZ NOT NULL DEFAULT NOW()
);

CREATE TABLE IF NOT EXISTS activity_logs (
    id BIGSERIAL PRIMARY KEY,
    portfolio_id BIGINT NOT NULL REFERENCES portfolios(id) ON DELETE CASCADE,
    action_type VARCHAR(32) NOT NULL,
    summary TEXT NOT NULL,
    created_at TIMESTAMPTZ NOT NULL DEFAULT NOW()
);
