# Spec 02 — Persistencia PostgreSQL y Casos de Uso

## 1. Problema y Objetivos
Conectar el núcleo de dominio con PostgreSQL mediante puertos e interfaces en `api/internal/application` y un adaptador `pgx` en `api/internal/adapters/postgres`, garantizando transacciones atómicas al ejecutar rebalanceos y un estado inicial listo para probar.

## 2. Fuera de Alcance y Restricciones
- Sin lógica de cálculo financiero en SQL ni en los handlers HTTP; toda regla vive en `domain/`.
- Sin ORM pesado; uso directo de `pgx/v5` con consultas explícitas y tipos `NUMERIC`.

## 3. Arquitectura Técnica y Modelos de Datos
- **Esquema SQL (`api/internal/adapters/postgres/migrations/`):**
  - Scripts SQL idempotentes (`001_schema.sql` y `002_seed.sql`) montados en PostgreSQL vía `/docker-entrypoint-initdb.d/`.
  - `stocks`: `id`, `symbol`, `name`, `current_price NUMERIC(18,6)`
  - `portfolios`: `id`, `name`, `wallet_balance NUMERIC(18,2)`
  - `portfolio_allocations`: `id`, `portfolio_id`, `stock_id`, `shares NUMERIC(18,6)`, `target_weight NUMERIC(5,4)`
  - `smart_configs`: `id`, `portfolio_id`, `frequency VARCHAR`
  - `activity_logs`: `id`, `portfolio_id`, `action_type VARCHAR`, `summary TEXT`, `created_at`
- **Seed idempotente:** Portafolio base con `40% META`, `60% AAPL`, saldo inicial en billetera y frecuencia `weekly`.

## 4. Contratos de Aplicación (`internal/application`)
- **Puerto `PortfolioRepository`:** `GetDefault(ctx)`, `SaveState(ctx, portfolio, logEntry)`, `UpdateStockPrice(ctx, symbol, price, logEntry)`, `UpdateSmartConfig(ctx, portfolioID, frequency)`.
- **Casos de uso:**
  - `GetPortfolio`: retorna estado actual, desvío máximo y vistas previas (`FullPreview`, `SmartPreview`).
  - `UpdateStockPrice`: invoca `Stock.CurrentPrice`, persiste precio y registra `PRICE_UPDATE`.
  - `UpdateSmartConfig`: actualiza `frequency` (y `wallet_balance` si se envía).
  - `ExecuteRebalance` y `ExecuteSmartRebalance`: ejecutan dominio, persisten nuevas posiciones/saldo y registran `FULL_REBALANCE` / `SMART_REBALANCE`.

## 5. Criterios de Aceptación y Estrategia de Pruebas
- Tests unitarios de todos los casos de uso utilizando un repositorio en memoria (sin requerir PostgreSQL levantado en CI unitario).
- Verificación de que `ExecuteSmartRebalance` descuenta exactamente `cycle_cash` de `wallet_balance` y registra el evento en `activity_logs`.
- `go test -race ./internal/application/...` pasa sin errores.
