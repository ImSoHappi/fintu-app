# Fintu API (Go + Gin + PostgreSQL)

Backend REST de **Fintu** escrito en Go, organizado por **Package by Feature** y con aritmética decimal exacta (`shopspring/decimal` + `NUMERIC` en PostgreSQL).

## Estructura

- `cmd/server/` — Entrypoint HTTP y graceful shutdown.
- `migrations/` — Scripts SQL iniciales (`001_schema.sql`, `002_seed.sql`).
- `internal/config/` — Variables de entorno y pool de PostgreSQL (`pgx/v5`).
- `internal/http/` — Router Gin, CORS y handlers REST por recurso.
- `internal/stock/` — Modelo `Stock` (`CurrentPrice`), puerto `Repository`, servicio y tests.
- `internal/portfolio/` — Modelo `Portfolio`, reglas de rebalanceo, puerto `Repository`, servicio y tests.
- `internal/repository/postgres/` — Implementación PostgreSQL y queries SQL.

## Endpoints

- `GET /health`
- `GET /api/stocks` · `PATCH /api/stocks/:symbol`
- `GET /api/portfolios/:id` (`?remainingCycles=`) · `PATCH /api/portfolios/:id`
- `PUT /api/portfolios/:id/allocations`
- `PUT /api/portfolios/:id/smart-config` (`enabled`, `frequency`)
- `POST /api/portfolios/:id/rebalances`
- `GET /api/portfolios/:id/activity-logs` (`?limit=`)

## Comandos Rápidos

```bash
go test -race -v ./...
go vet ./...
golangci-lint run
```
