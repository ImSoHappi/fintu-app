# Fintu API (Go + Gin + PostgreSQL)

Backend REST de **Fintu** escrito en Go, organizado por **Package by Feature** y con aritmética decimal exacta (`shopspring/decimal` + `NUMERIC` en PostgreSQL).

## Estructura

- `cmd/server/` — Entrypoint HTTP y graceful shutdown.
- `migrations/` — Scripts SQL iniciales (`001_schema.sql`, `002_seed.sql`).
- `internal/config/` — Variables de entorno y pool de PostgreSQL (`pgx/v5`).
- `internal/stock/` — Recurso Stock (`CurrentPrice`, repositorio, servicio, handler HTTP y tests).
- `internal/portfolio/` — Recurso Portafolio (invariantes, `CalculateRebalance`, `CalculateSmartRebalance`, repositorio, servicio, handler HTTP y tests).
- `internal/server/` — Router Gin, CORS y `/health`.

## Endpoints

- `GET /health`
- `GET /api/stocks` · `PATCH /api/stocks/:symbol`
- `GET /api/portfolios/:id` · `PATCH /api/portfolios/:id`
- `PUT /api/portfolios/:id/allocations`
- `PUT /api/portfolios/:id/smart-config`
- `POST /api/portfolios/:id/rebalances`
- `GET /api/portfolios/:id/activity-logs`

## Comandos Rápidos

```bash
go test -race -v ./...
go vet ./...
golangci-lint run
```
