# Plan de Tareas (OpenSpec) — Fintu

Orden secuencial de implementación, pruebas y validación del proyecto. Cada tarea cuenta con su especificación detallada bajo el formato OpenSpec.

## Checklist de Ejecución

- [x] **01 — Núcleo de Dominio en Go** → [01-go-domain-core.md](01-go-domain-core.md)
  *Entidades `Stock` (`CurrentPrice`), `Portfolio`, `Rebalance()`, `SmartRebalance()` con aritmética decimal exacta y tests unitarios de invariantes.*
- [x] **02 — Persistencia PostgreSQL y Casos de Uso** → [02-postgres-persistence-and-usecases.md](02-postgres-persistence-and-usecases.md)
  *Esquema SQL de las 5 tablas, seed inicial (`40% META`, `60% AAPL`), repositorio `pgx` y casos de uso en `application/`.*
- [ ] **03 — API REST con Gin** → [03-gin-http-api.md](03-gin-http-api.md)
  *Servidor HTTP en `gin-gonic/gin`, 5 endpoints del contrato + `/health`, DTOs decimales, CORS y tests con `httptest`.*
- [ ] **04 — Dashboard Frontend en React + Tremor** → [04-react-tremor-dashboard.md](04-react-tremor-dashboard.md)
  *SPA en Vite + React + TypeScript + Tremor + Biome, pantalla única interactiva y tests críticos en `vitest`.*
- [ ] **05 — Ambiente Local con Docker Compose** → [05-docker-compose-environment.md](05-docker-compose-environment.md)
  *Dockerfiles de `api` y `web`, `docker-compose.yml` con PostgreSQL + healthcheck y verificación end-to-end.*
- [ ] **06 — Pipelines de CI y Documentación Final** → [06-ci-pipelines-and-docs.md](06-ci-pipelines-and-docs.md)
  *Configuración de `golangci-lint`, Biome, workflows separados (`api-ci.yml`, `web-ci.yml`) y cierre de `README.md`.*
