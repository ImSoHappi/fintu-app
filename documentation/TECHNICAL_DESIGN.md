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
│   └── Dockerfile
├── web/                         # Frontend en React + TypeScript + Tremor
│   ├── src/
│   │   ├── api/                 # Cliente HTTP tipado
│   │   ├── components/          # KPIs, gráficos Tremor, tabla y paneles de acción
│   │   └── App.tsx
│   └── Dockerfile
├── documentation/
│   ├── PRD.md
│   └── TECHNICAL_DESIGN.md
├── .github/workflows/
│   ├── api-ci.yml               # CI independiente para Go
│   └── web-ci.yml               # CI independiente para React
├── docker-compose.yml           # Orquestación local (postgres + api + web)
└── README.md
```

---

## 2. Stack Tecnológico

- **Backend (`api/`):** Go, Gin (`gin-gonic/gin`), `shopspring/decimal`, `pgx` (driver PostgreSQL).
- **Frontend (`web/`):** Node.js, React, TypeScript, Vite, Tremor y Tailwind CSS.
- **Base de datos:** PostgreSQL.
- **Infraestructura local:** Docker y Docker Compose.
- **Calidad y CI:** `golangci-lint` (Go) y **Biome** (lint y formato rápido en Rust para TypeScript/React) + `tsc --noEmit` + `vitest`.

---

## 3. Arquitectura General del Sistema

```mermaid
flowchart LR
    UI["Frontend (React + Tremor)"] -->|HTTP REST / JSON| API["Backend Go (Hexagonal + DDD)"]
    API -->|SQL / NUMERIC| DB[("PostgreSQL")]
```

Todo el ambiente local se orquesta con **Docker Compose** (`web`, `api`, `postgres`).

---

## 4. Modelo de Datos (PostgreSQL)

Esquema normalizado usando tipos `NUMERIC` para preservar precisión decimal exacta:

- **`stocks`**: `id`, `symbol`, `name`, `current_price NUMERIC(18,6)`, `updated_at`.
- **`portfolios`**: `id`, `name`, `wallet_balance NUMERIC(18,2)`, `updated_at`.
- **`portfolio_allocations`**: `id`, `portfolio_id`, `stock_id`, `shares NUMERIC(18,6)`, `target_weight NUMERIC(5,4)`.
- **`smart_configs`**: `id`, `portfolio_id`, `frequency VARCHAR` (`weekly` | `biweekly` | `monthly`), `updated_at`.
- **`activity_logs`**: `id`, `portfolio_id`, `action_type VARCHAR` (`PRICE_UPDATE` | `FULL_REBALANCE` | `SMART_REBALANCE`), `summary TEXT`, `created_at`.

---

## 5. Contrato de API REST

| Método | Ruta | Propósito |
| :--- | :--- | :--- |
| `GET` | `/api/stocks` | Lista el catálogo de acciones disponibles. |
| `PATCH` | `/api/stocks/{symbol}` | Actualiza `CurrentPrice` de una acción (`price > 0`). |
| `GET` | `/api/portfolios/{id}` | Obtiene el portafolio, asignaciones, configuración Smart, métricas y vistas previas. |
| `PATCH` | `/api/portfolios/{id}` | Actualiza atributos del portafolio (ej. `wallet_balance`). |
| `PUT` | `/api/portfolios/{id}/allocations` | Configura las asignaciones objetivo (y títulos) del portafolio (suma de pesos = 100%). |
| `PUT` | `/api/portfolios/{id}/smart-config` | Actualiza la frecuencia de Rebalanceo Smart (`weekly` \| `biweekly` \| `monthly`). |
| `POST` | `/api/portfolios/{id}/rebalances` | Ejecuta un rebalanceo (`mode: "full"` o `mode: "smart"`). |
| `GET` | `/api/portfolios/{id}/activity-logs` | Lista el historial reciente de eventos. |

---

## 6. Testing y CI Separado por Proyecto

Cada proyecto tiene su propio workflow en `.github/workflows/` activado por cambios en su carpeta (`api/**` o `web/**`):

- **Backend (`api-ci.yml`):**
  - `golangci-lint`: complejidad ciclomática (`gocyclo`), código muerto (`unused`), punteros/nil (`govet`, `nilness`, `errcheck`) y estilo (`gofmt`, `revive`).
  - `go test -race ./...`: tests enfocados en invariantes del dominio (precisión decimal, suma de pesos al 100%, precios positivos, balance neto y cero ventas en Rebalanceo Smart).
- **Frontend (`web-ci.yml`):**
  - `biome check` (lint + formato en Rust) y chequeo estricto de tipos (`tsc --noEmit`).
  - `vitest`: tests enfocados en componentes críticos y flujos de ejecución con API mockeada.
