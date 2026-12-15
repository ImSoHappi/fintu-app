# Spec 02 — Persistencia PostgreSQL y Servicios

## 1. Problema y Objetivos
Conectar los paquetes de negocio (`stock` y `portfolio`) con PostgreSQL mediante interfaces `Repository` y adaptadores `pgx/v5` en `api/internal/repository/postgres/`, garantizando transacciones atómicas al ejecutar rebalanceos y un seed limpio listo para configurar.

## 2. Fuera de Alcance y Restricciones
- Sin lógica de cálculo financiero en SQL ni en los handlers HTTP; toda regla vive en `stock/` y `portfolio/`.
- Sin ORM pesado; uso directo de `pgx/v5/pgxpool` con consultas explícitas y tipos `NUMERIC`.

## 3. Arquitectura Técnica y Modelos de Datos
- **Esquema SQL (`api/migrations/`):**
  - Scripts SQL idempotentes (`001_schema.sql` y `002_seed.sql`) montados en PostgreSQL vía `/docker-entrypoint-initdb.d/`.
  - `stocks`: `id`, `symbol`, `name`, `current_price NUMERIC(18,6)`, `updated_at`
  - `portfolios`: `id`, `name`, `wallet_balance NUMERIC(18,2)`, `updated_at`
  - `portfolio_allocations`: `id`, `portfolio_id`, `stock_id`, `shares NUMERIC(18,6)`, `target_weight NUMERIC(5,4)`
  - `smart_configs`: `id`, `portfolio_id`, `enabled BOOLEAN`, `frequency VARCHAR`, `updated_at`
  - `activity_logs`: `id`, `portfolio_id`, `action_type VARCHAR`, `summary TEXT`, `created_at`
- **Seed idempotente:** 5 acciones de catálogo (`META`, `AAPL`, `GOOGL`, `MSFT`, `NVDA`), portafolio base con `wallet_balance = 0.00`, `smart_configs` con `enabled = FALSE` y `frequency = 'weekly'`, sin asignaciones predefinidas.

## 4. Contratos de Servicios (`internal/stock/service.go` e `internal/portfolio/service.go`)
- **Puertos:** `stock.Repository` (`List`, `GetBySymbol`, `UpdatePrice`) y `portfolio.Repository` (`GetByID`, `UpdateWalletBalance`, `ReplaceAllocations`, `UpdateSmartConfig`, `SaveRebalanceState`, `ListActivityLogs`, `AddActivityLog`).
- **Servicios:**
  - `stock.Service`: `List`, `UpdatePrice` (vía `Stock.CurrentPrice`).
  - `portfolio.Service`: `GetSummary` (calcula `FullPreview` y `SmartPreview` si `SmartConfig.Enabled`), `UpdateWalletBalance` (registra `WALLET_UPDATE`), `SetAllocations` (valida duplicados y suma = `100%`, registra `ALLOCATION_UPDATE`), `UpdateSmartConfig` (registra `SMART_CONFIG_UPDATE`), `ExecuteRebalance` (`full` o `smart` rechazando con `ErrSmartDisabled` si está apagado) y `ListActivityLogs`.

## 5. Criterios de Aceptación y Estrategia de Pruebas
- Tests unitarios de todos los casos de uso utilizando repositorios en memoria (incluyendo rechazo de símbolos duplicados y `ErrSmartDisabled`).
- `go test -race ./...` pasa sin errores.
