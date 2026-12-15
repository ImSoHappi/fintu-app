# Changelog

Registro de cambios de **Fintu** siguiendo [Keep a Changelog](https://keepachangelog.com/es-ES/1.1.0/) y [Semantic Versioning](https://semver.org/).

---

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
