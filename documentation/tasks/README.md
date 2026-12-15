# Plan de Tareas (OpenSpec) — Fintu

Orden secuencial de implementación, pruebas y validación del proyecto. Cada tarea cuenta con su especificación detallada bajo el formato OpenSpec.

## Checklist de Ejecución

- [x] **01 — Núcleo de Dominio en Go** → [01-go-domain-core.md](01-go-domain-core.md)
  *Entidades `Stock` (`CurrentPrice`), `Portfolio`, `SmartConfig` (`Enabled`, `Frequency`), `CalculateRebalance()`, `CalculateSmartRebalance()` con aritmética decimal exacta y tests unitarios.*
- [x] **02 — Persistencia PostgreSQL y Servicios** → [02-postgres-persistence-and-usecases.md](02-postgres-persistence-and-usecases.md)
  *Esquema SQL de las 5 tablas, seed de 5 acciones con billetera en `$0.00`, repositorios `pgx/v5` y servicios en `stock/` y `portfolio/`.*
- [x] **03 — API REST con Gin** → [03-gin-http-api.md](03-gin-http-api.md)
  *Servidor HTTP en `gin-gonic/gin` (`internal/http/`), 8 endpoints por recurso + `/health`, serialización decimal directa y tests con `httptest`.*
- [x] **04 — Dashboard Frontend en React + Vite 6 + Tailwind v4** → [04-react-dashboard.md](04-react-dashboard.md)
  *SPA en 3 pestañas, gráfico Donut + seguimiento Actual vs. Meta, simulación de mercado (`AreaChart` + variación aleatoria), switch ON/OFF Smart, favicon `F` y tests en `vitest`.*
- [x] **05 — Ambiente Local con Docker Compose** → [05-docker-compose-environment.md](05-docker-compose-environment.md)
  *Dockerfiles de `api` y `web` (Nginx proxy `/api`), `docker-compose.yml` con PostgreSQL + healthcheck y verificación end-to-end.*
- [x] **06 — Pipelines de CI y Documentación Final** → [06-ci-pipelines-and-docs.md](06-ci-pipelines-and-docs.md)
  *Configuración de `golangci-lint`, Biome, workflows separados (`api-ci.yml`, `web-ci.yml`), `Makefile` raíz y READMEs.*
