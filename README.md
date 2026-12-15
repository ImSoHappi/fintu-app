# Fintu — Gestión de Portafolio y Rebalanceo Smart

**Fintu** es un módulo de gestión de portafolio para inversiones personales que modela asignaciones objetivo, mide la composición actual frente a cada meta y calcula planes exactos de rebalanceo — combinando **Rebalanceo Completo (Compra/Venta)** y **Rebalanceo Smart (Solo Compra sobre saldo en billetera según frecuencia)**.

---

## Acceso Rápido al Núcleo de Dominio

Si deseas revisar directamente la lógica principal del challenge y sus pruebas unitarias:

- **Stock y `CurrentPrice`:** [api/internal/stock/stock.go](api/internal/stock/stock.go) · Tests: [api/internal/stock/stock_test.go](api/internal/stock/stock_test.go)
- **Portafolio e invariantes:** [api/internal/portfolio/portfolio.go](api/internal/portfolio/portfolio.go)
- **Reglas de Rebalanceo Completo y Smart:** [api/internal/portfolio/rebalance.go](api/internal/portfolio/rebalance.go) · Tests: [api/internal/portfolio/portfolio_test.go](api/internal/portfolio/portfolio_test.go)

---

## Inicio Rápido (Docker Compose)

Levanta PostgreSQL (con esquema y seed automático de 5 acciones: `META`, `AAPL`, `GOOGL`, `MSFT`, `NVDA`), la API en Go y el frontend en Nginx con un solo comando:

```bash
make up
# o directamente:
docker compose up --build
```

- **Frontend:** http://localhost:3000
- **API:** http://localhost:8080/health
- **Reiniciar BD desde cero:** `make reset` (o `docker compose down -v && docker compose up --build`)

---

## Decisiones de Arquitectura y Stack

- **Backend en Go (`api/`) por capas y recursos:** `internal/http/` (handlers Gin), `internal/stock/` y `internal/portfolio/` (modelos, reglas de negocio y puertos `Repository`) e `internal/repository/postgres/` (queries SQL con `pgx/v5`).
- **Precisión decimal exacta:** Todo cálculo monetario, de precios, acciones y pesos usa `shopspring/decimal` en Go y `NUMERIC` en PostgreSQL (nunca `float64`).
- **Base de datos inicializada por contenedor:** Al iniciar por primera vez, PostgreSQL ejecuta automáticamente [001_schema.sql](api/migrations/001_schema.sql) y [002_seed.sql](api/migrations/002_seed.sql) con 5 acciones de catálogo, billetera en `$0.00`, Rebalanceo Smart desactivado por defecto y sin asignaciones predefinidas para que el usuario configure su estrategia.
- **Frontend en React + TypeScript + Vite 6 + Tailwind CSS v4 (`web/`):** Interfaz organizada en **3 pestañas** (*Resumen y Rebalanceo*, *Mercado*, *Asignación Objetivo*) con gráfico Donut + barras de seguimiento en [PortfolioChart.tsx](web/src/components/PortfolioChart.tsx), simulación manual/aleatoria de precios con `AreaChart` en [MarketPanel.tsx](web/src/components/MarketPanel.tsx) y switch ON/OFF persistido para Rebalanceo Smart.
- **CI separado por proyecto:** Workflows independientes en [.github/workflows/api-ci.yml](.github/workflows/api-ci.yml) (`golangci-lint`: complejidad ciclomática, código muerto, nilness/punteros, estilo + `go test -race`) y [.github/workflows/web-ci.yml](.github/workflows/web-ci.yml) (`biome check`, `tsc --noEmit`, `vitest run` y `vite build`).

---

## Verificación Local

Puedes ejecutar todo desde la raíz con [Makefile](Makefile) (`make ci`, `make api`, `make web`), o por proyecto:

### Backend ([api/README.md](api/README.md))
```bash
cd api
go vet ./...
go test -race -v ./...
```

### Frontend ([web/README.md](web/README.md))
```bash
cd web
npm run lint
npm run typecheck
npm test
npm run build
```

---

## Documentación

- **Product Requirements Document (PRD):** [documentation/PRD.md](documentation/PRD.md)
- **Diseño Técnico:** [documentation/TECHNICAL_DESIGN.md](documentation/TECHNICAL_DESIGN.md)
- **Plan de Tareas (OpenSpec):** [documentation/tasks/README.md](documentation/tasks/README.md)
- **Historial de Versiones:** [CHANGELOG.md](CHANGELOG.md)
