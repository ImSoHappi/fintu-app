# Spec 03 — API REST con Gin

## 1. Problema y Objetivos
Exponer los servicios de `stock` y `portfolio` a través de una API HTTP REST orientada a recursos construida con `gin-gonic/gin` en `api/internal/http/` y conectada en `api/cmd/server/main.go`.

## 2. Fuera de Alcance y Restricciones
- Sin autenticación ni rate limiting.
- Sin DTOs de respuesta redundantes: los handlers serializan directamente los modelos de `stock` y `portfolio` (con `shopspring/decimal` como strings exactos), manteniendo únicamente structs de *request* en `http/`.

## 3. Arquitectura Técnica y Modelos de Datos
- **Router Gin (`internal/http/router.go`):** middleware `Logger`, `Recovery` y CORS configurado vía `internal/config/config.go`.
- **Mapeo de errores a HTTP:**
  - Errores de validación (`ErrInvalidPrice`, `ErrInvalidWeights`, `ErrSmartDisabled`, etc.) → `400 Bad Request`.
  - Recurso inexistente (`stock.ErrNotFound`, `portfolio.ErrNotFound`) → `404 Not Found`.
  - Errores internos → `500 Internal Server Error`.

## 4. Contratos de API
- `GET /health` → `200 OK` (`{"status":"ok"}`)
- `GET /api/stocks` → catálogo de acciones.
- `PATCH /api/stocks/:symbol` → body `{"price": "260.00"}`; actualiza precio vía `CurrentPrice`.
- `GET /api/portfolios/:id` (`?remainingCycles=`) → estado del portafolio, `smartConfig`, métricas y vistas previas.
- `PATCH /api/portfolios/:id` → body `{"walletBalance": "1000.00"}`.
- `PUT /api/portfolios/:id/allocations` → reemplaza asignaciones objetivo (suma = `100%`).
- `PUT /api/portfolios/:id/smart-config` → body `{"enabled": true, "frequency": "weekly"}`.
- `POST /api/portfolios/:id/rebalances` → body `{"mode": "full" | "smart", "remainingCycles": 4}`.
- `GET /api/portfolios/:id/activity-logs` (`?limit=`) → listado de eventos recientes.

## 5. Criterios de Aceptación y Estrategia de Pruebas
- Tests de handlers HTTP en `api/internal/http/router_test.go` usando `net/http/httptest` y repositorios en memoria.
- Validación de códigos `200`, `400` y `404`, incluyendo rechazo de `mode: "smart"` cuando `enabled = false`.
- `go test -race ./...` pasa en todo `api/`.
