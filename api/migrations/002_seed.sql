INSERT INTO stocks (symbol, name, current_price) VALUES
    ('META', 'Meta Platforms', 520.000000),
    ('AAPL', 'Apple Inc.', 225.000000),
    ('GOOGL', 'Alphabet Inc.', 175.000000),
    ('MSFT', 'Microsoft Corp.', 430.000000),
    ('NVDA', 'NVIDIA Corp.', 135.000000)
ON CONFLICT (symbol) DO NOTHING;

INSERT INTO portfolios (id, name, wallet_balance) VALUES
    (1, 'Mi Portafolio', 0.00)
ON CONFLICT (id) DO NOTHING;

SELECT setval(pg_get_serial_sequence('portfolios', 'id'), COALESCE((SELECT MAX(id) FROM portfolios), 1), true);

INSERT INTO smart_configs (portfolio_id, enabled, frequency) VALUES
    (1, FALSE, 'weekly')
ON CONFLICT (portfolio_id) DO NOTHING;
