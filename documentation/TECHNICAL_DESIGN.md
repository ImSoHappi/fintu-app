# Fintu — Diseño Técnico

**Producto:** Fintu — Gestión de Portafolio y Rebalanceo Smart  
**Documento base:** [PRD.md](PRD.md)

---

## 1. Estructura del Monorepo

```text
fintu-app/
├── api/                         # Backend en Go (Gin + PostgreSQL)
│   ├── cmd/server/              # Entrypoint HTTP
│   ├── migrations/              # Scripts SQL iniciales (schema + seed)
│   ├── internal/
│   │   ├── config/              # Configuración y conexión DB
│   │   ├── http/                # Handlers HTTP con Gin y router
│   │   ├── stock/               # Feature Stock: modelo, puerto Repository, servicio y tests
│   │   ├── portfolio/           # Feature Portfolio: modelo, rebalanceo, puerto Repository, servicio y tests
│   │   └── repository/postgres/ # Queries SQL y persistencia PostgreSQL
│   ├── .golangci.yml            # Reglas de estilo, complejidad, código muerto y nilness
│   ├── Dockerfile
│   └── README.md
├── web/                         # Frontend en React + TypeScript + Vite 6 + Tailwind v4
│   ├── public/favicon.svg       # Ícono SVG de Fintu
│   ├── src/
│   │   ├── api/client.ts        # Cliente HTTP tipado
│   │   ├── lib/cycles.ts        # Cálculo de ciclos del mes y formato
│   │   ├── components/          # MarketPanel, AllocationSetup, PortfolioChart, RebalancePanels
│   │   └── App.tsx
│   ├── biome.json               # Lint y formato en Rust
│   ├── nginx.conf               # Proxy /api hacia el backend en Docker
│   ├── Dockerfile
│   └── README.md
├── documentation/
│   ├── PRD.md
│   ├── TECHNICAL_DESIGN.md
│   └── tasks/                   # Plan de tareas OpenSpec (01..06)
├── .github/workflows/
│   ├── api-ci.yml               # CI independiente para Go
│   └── web-ci.yml               # CI independiente para React
├── .env.example
├── CHANGELOG.md
├── docker-compose.yml           # Orquestación local (postgres + api + web)
├── Makefile                     # Atajos de Docker, tests y CI
└── README.md
```

---

## 2. Stack Tecnológico

- **Backend (`api/`):** Go, Gin (`gin-gonic/gin`), `shopspring/decimal`, `pgx/v5` (driver PostgreSQL).
- **Frontend (`web/`):** Node.js, React, TypeScript, Vite 6, Tailwind CSS v4 (`@tailwindcss/vite`), Recharts y `lucide-react`.
- **Base de datos:** PostgreSQL.
- **Infraestructura local:** Docker, Docker Compose y Nginx.
- **Calidad y CI:** `golangci-lint` (Go) y **Biome** (lint y formato en Rust para TypeScript/React) + `tsc --noEmit` + `vitest`.

---

## 3. Arquitectura General del Sistema

```mermaid
flowchart LR
    UI["Frontend (React + Vite 6 + Tailwind v4 + Recharts)"] -->|HTTP REST / JSON| API["Backend Go (Gin + Servicios + Repositorios)"]
    API -->|SQL / NUMERIC| DB[("PostgreSQL")]
```

Todo el ambiente local se orquesta con **Docker Compose** (`web`, `api`, `postgres`).

---

## 4. Modelo de Datos (PostgreSQL)

Esquema normalizado usando tipos `NUMERIC` para preservar precisión decimal exacta:

- **`stocks`**: `id`, `symbol`, `name`, `current_price NUMERIC(18,6)`, `updated_at`.
- **`portfolios`**: `id`, `name`, `wallet_balance NUMERIC(18,2)`, `updated_at`.
- **`portfolio_allocations`**: `id`, `portfolio_id`, `stock_id`, `shares NUMERIC(18,6)`, `target_weight NUMERIC(5,4)`.
- **`smart_configs`**: `id`, `portfolio_id`, `enabled BOOLEAN`, `frequency VARCHAR` (`weekly` | `biweekly` | `monthly`), `updated_at`.
- **`activity_logs`**: `id`, `portfolio_id`, `action_type VARCHAR` (`WALLET_UPDATE` | `ALLOCATION_UPDATE` | `SMART_CONFIG_UPDATE` | `FULL_REBALANCE` | `SMART_REBALANCE`), `summary TEXT`, `created_at`.

---

## 5. Contrato de API REST

| Método | Ruta | Propósito |
| :--- | :--- | :--- |
| `GET` | `/health` | Healthcheck del servicio. |
| `GET` | `/api/stocks` | Lista el catálogo de acciones disponibles. |
| `PATCH` | `/api/stocks/{symbol}` | Actualiza `CurrentPrice` de una acción (`price > 0`). |
| `GET` | `/api/portfolios/{id}` | Obtiene portafolio, asignaciones, `smartConfig`, métricas y vistas previas (`?remainingCycles=`). |
| `PATCH` | `/api/portfolios/{id}` | Actualiza atributos del portafolio (`walletBalance`). |
| `PUT` | `/api/portfolios/{id}/allocations` | Configura las asignaciones objetivo del portafolio (suma de pesos = 100%). |
| `PUT` | `/api/portfolios/{id}/smart-config` | Actualiza estado `enabled` y frecuencia (`weekly` \| `biweekly` \| `monthly`). |
| `POST` | `/api/portfolios/{id}/rebalances` | Ejecuta un rebalanceo (`mode: "full"` o `mode: "smart"`). |
| `GET` | `/api/portfolios/{id}/activity-logs` | Lista el historial reciente de eventos (`?limit=`). |

---

## 6. Testing y CI Separado por Proyecto

Cada proyecto tiene su propio workflow en `.github/workflows/` activado por cambios en su carpeta (`api/**` o `web/**`):

- **Backend (`api-ci.yml`):**
  - `golangci-lint`: complejidad ciclomática (`gocyclo`), código muerto (`unused`), punteros/nil (`govet`, `nilness`, `errcheck`), análisis estático (`staticcheck`), estilo (`gofmt`, `revive`).
  - `go test -race -v ./...`: tests enfocados en invariantes del dominio y endpoints REST.
- **Frontend (`web-ci.yml`):**
  - `biome check .` (lint + formato en Rust) y chequeo estricto de tipos (`tsc --noEmit`).
  - `vitest run` y `vite build`: tests de lógica de ciclos y flujos principales de UI con API mockeada.
