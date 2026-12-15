# Changelog

Registro de cambios de **Fintu** siguiendo [Keep a Changelog](https://keepachangelog.com/es-ES/1.1.0/) y [Semantic Versioning](https://semver.org/).

---

## [0.10.2] - 2026-12-15 — [DOCS]

### Changed
- Reescrito `README.md` con badges, flujo con IA, explicación de monorepo, Rebalanceo Smart, decisiones clave, visión de escalabilidad a futuro y guía local.

## [0.10.1] - 2026-12-15 — [CHORE]

### Changed
- Sincronizada toda la documentación (`README.md`, `api/README.md`, `web/README.md`, `PRD.md`, `TECHNICAL_DESIGN.md` y specs en `documentation/tasks/01..06`) con la implementación final del MVP.
- Alineado el puerto por defecto de `DATABASE_URL` (`5433`) y la versión de `web/package.json` (`0.10.1`).
- Validación de símbolos duplicados en `SetAllocations` (`400 Bad Request`).

### Removed
- Código sin uso eliminado: `stock.Service.GetBySymbol` en `api/` y `formatPercent` en `web/src/lib/cycles.ts`.

## [0.10.0] - 2026-12-15 — [UX]

### Added
- Componente `PortfolioChart.tsx` con gráfico Donut + barras de seguimiento **Actual vs. Meta** en dólares y porcentaje.
- Botón **Simular jornada de mercado** en `MarketPanel.tsx` para variar aleatoriamente los precios en BD.
- Badges e íconos con color por tipo de evento en **Actividad Reciente**.

### Changed
- Simplificado `AllocationSetup.tsx` para configurar únicamente el porcentaje objetivo por acción (sin pedir títulos).

## [0.9.1] - 2026-12-15 — [UI]

### Added
- Ícono SVG de **Fintu** (`F` con gradiente índigo/esmeralda) en `web/public/favicon.svg` para el favicon del navegador y el logo del navbar.

## [0.9.0] - 2026-12-15 — [UX]

### Added
- Estado `enabled` (ON/OFF) persistido en PostgreSQL (`smart_configs`) y validado en `api/` para Rebalanceo Smart.
- Switch ON/OFF y botón **Simular ciclo** en `RebalancePanels.tsx`.

### Changed
- Reorganizado el dashboard en **3 pestañas** (`Resumen y Rebalanceo`, `Mercado`, `Asignación Objetivo`) para reducir la carga visual.

## [0.8.0] - 2026-12-15 — [REDESIGN]

### Changed
- Actualizado `web/` a **Vite 6** + **Tailwind CSS v4** (configuración CSS-first sin `tailwind.config.js` ni `postcss.config.js`).
- Rediseño UX/UI de **Fintu**: identidad visual índigo/esmeralda, eliminación de Desvío Máximo, nueva sección **Mercado y Evolución de Precios** (`AreaChart` + controles diarios), editor de asignación objetivo con ejemplo 40/60 y centro de rebalanceo diferenciado.

## [0.7.1] - 2026-12-15 — [REFACTOR]

### Changed
- Separada la capa HTTP (`internal/http/`) y la persistencia SQL (`internal/repository/postgres/`) de los paquetes de negocio (`internal/stock/`, `internal/portfolio/`).

## [0.7.0] - 2026-12-15 — [TASK-06]

### Added
- Configuración de `golangci-lint` (`api/.golangci.yml`) con `gocyclo`, `unused`, `govet` (`nilness`), `errcheck`, `revive`, `staticcheck` y `gofmt`.
- Workflows de GitHub Actions separados por proyecto: `.github/workflows/api-ci.yml` y `.github/workflows/web-ci.yml`.
- `Makefile` en la raíz para ejecutar tests, linters, CI y Docker Compose rápidamente.
- Documentación por proyecto en `api/README.md` y `web/README.md`.

### Changed
- `README.md` actualizado con acceso directo al dominio/tests, instrucciones de Docker Compose, resumen de decisiones de arquitectura y comandos de verificación.

## [0.6.0] - 2026-12-15 — [TASK-05]

### Added
- `api/Dockerfile` (multi-stage Go) y `web/Dockerfile` + `web/nginx.conf` (multi-stage Vite + Nginx proxy `/api`).
- `docker-compose.yml` y `.env.example` orquestando `postgres` (con `/docker-entrypoint-initdb.d/` y `healthcheck`), `api` y `web`.

## [0.5.1] - 2026-12-15 — [REFACTOR]

### Changed
- Reorganizado `api/` por **Package by Feature** (`internal/stock/`, `internal/portfolio/`, `internal/server/`, `internal/config/`, `migrations/`) para simplificar navegación y lectura.

## [0.5.0] - 2026-12-15 — [TASK-04]

### Added
- Frontend en `web/` con React, TypeScript, Vite, Tailwind CSS y Tremor en una sola pantalla.
- Configuración inicial de asignaciones objetivo (`AllocationSetup`), KPIs, gráfico comparativo, simulación de precios (`-5%`, `+5%`, `+15%`), Rebalanceo Completo, Rebalanceo Smart y actividad reciente.
- Configuración de Biome (`web/biome.json`) y tests críticos con Vitest (`cycles.test.ts`, `App.test.tsx`).

## [0.4.1] - 2026-12-15 — [REFACTOR]

### Changed
- Eliminados los DTOs de respuesta y funciones mapper en `api/internal/http/dto.go`; la API serializa directamente los modelos de dominio y servicio.

## [0.4.0] - 2026-12-15 — [TASK-03]

### Added
- Capa HTTP con `gin-gonic/gin` en `api/internal/http/` orientada a recursos (`/api/stocks`, `/api/portfolios/:id`, `/health`).
- DTOs con serialización decimal exacta y mapeo centralizado de errores (`400`, `404`, `500`).
- Entrypoint del servidor en `api/cmd/server/main.go` con graceful shutdown.
- Tests HTTP con `httptest` en `api/internal/http/router_test.go`.

## [0.3.0] - 2026-12-15 — [TASK-02]

### Added
- Configuración de entorno en `api/internal/config/config.go`.
- Esquema SQL (`001_schema.sql`) y seed idempotente de 5 acciones (`META`, `AAPL`, `GOOGL`, `MSFT`, `NVDA`) con billetera inicial en `0.00` y sin asignaciones predefinidas (`002_seed.sql`).
- Repositorios PostgreSQL con `pgx/v5` (`StockRepo`, `PortfolioRepo`) y transacciones atómicas en `api/internal/repository/postgres/`.
- Servicios de casos de uso por recurso (`StockService`, `PortfolioService`) y tests unitarios en `api/internal/service/portfolio_service_test.go`.

### Changed
- Contrato REST en `documentation/TECHNICAL_DESIGN.md` e interfaces de repositorio en `domain/repository.go` orientados a recursos (`/api/stocks`, `/api/portfolios/{id}`).

## [0.2.0] - 2026-12-15 — [TASK-01]

### Added
- Módulo Go `api/` con `shopspring/decimal` para aritmética decimal exacta.
- Entidades y validaciones de dominio en `api/internal/domain/` (`Stock.CurrentPrice`, `Portfolio`, `Allocation`, `SmartConfig`, `Order`, `PortfolioRepository`).
- Reglas de negocio de rebalanceo completo y Rebalanceo Smart (solo compra) en `api/internal/service/rebalance.go`.
- Tests unitarios de invariantes en `domain/` y `service/`.

### Changed
- Renombrada la capa `handler/` a `http/` en `documentation/TECHNICAL_DESIGN.md`.

## [0.1.0] - 2026-12-15 — [INIT]

### Added
- `AGENTS.md` con lineamientos de desarrollo basados en Andrej Karpathy.
- Documentación base en español: `README.md`, `documentation/PRD.md` y `documentation/TECHNICAL_DESIGN.md`.
- Plan de tareas OpenSpec (`documentation/tasks/01` a `06`) y `CHANGELOG.md`.
