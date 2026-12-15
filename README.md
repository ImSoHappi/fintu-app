# Fintu — Gestión de Portafolio y Rebalanceo Smart

**Fintu** es un módulo de gestión de portafolio para inversiones personales que modela asignaciones objetivo, mide el desvío por cambios de precio y calcula planes exactos de rebalanceo — combinando **Rebalanceo Completo (Compra/Venta)** y **Rebalanceo Smart (Aporte Recurrente Solo Compra)**.

---

## Premisa del Módulo

- Construir un `Portfolio` con una colección de acciones (`Stock`), donde cada `Stock` exponga un método `CurrentPrice` que reciba el último precio disponible.
- Mantener una colección de asignaciones objetivo (por ejemplo, `40% META`, `60% AAPL`).
- Proveer un método de rebalanceo que indique qué acciones deben venderse y cuáles comprarse para mantener el portafolio balanceado.

---

## Documentación

- **Product Requirements Document (PRD):** [documentation/PRD.md](documentation/PRD.md)
- **Diseño Técnico:** [documentation/TECHNICAL_DESIGN.md](documentation/TECHNICAL_DESIGN.md)
- **Plan de Tareas (OpenSpec):** [documentation/tasks/README.md](documentation/tasks/README.md)

---

## Stack Técnico

- **Backend (`api/`):** Go con Arquitectura Hexagonal y DDD (núcleo de dominio puro y adaptadores para HTTP y PostgreSQL).
- **Frontend (`web/`):** React + TypeScript con Tremor en una sola pantalla interactiva.
- **Base de datos:** PostgreSQL para persistir estado del portafolio, asignaciones, configuración de aporte mensual y registro de actividad.
- **Ambiente local:** Docker Compose.
- **CI:** Pipelines separados por proyecto (`golangci-lint` en Go y Biome en React/TypeScript) con validación de estilo, complejidad ciclomática, código muerto, punteros/nil y tests de lógica crítica.
