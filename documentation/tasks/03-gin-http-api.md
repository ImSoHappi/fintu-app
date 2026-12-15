# Spec 03 — API REST con Gin

## 1. Problema y Objetivos
Exponer los casos de uso de `application/` a través de una API HTTP REST limpia construida con `gin-gonic/gin` en `api/internal/adapters/http` y conectada en `api/cmd/server/main.go`.

## 2. Fuera de Alcance y Restricciones
- Sin autenticación ni rate limiting.
- Los DTOs deben serializar valores monetarios, precios y porcentajes como strings decimales exactos (o números controlados sin pérdida de precisión) y validar entradas en el borde HTTP.

## 3. Arquitectura Técnica y Modelos de Datos
- **Router Gin:** middleware de recuperación, logging estructurado básico y CORS habilitado para el frontend local.
- **Mapeo de errores de dominio a HTTP:**
  - Errores de validación (`price <= 0`, frecuencia inválida, saldo insuficiente) → `400 Bad Request`.
  - Símbolo o portafolio inexistente → `404 Not Found`.
  - Errores internos → `500 Internal Server Error`.

## 4. Contratos de API
- `GET /health` → `200 OK` (`{"status":"ok"}`)
- `GET /api/portfolio` → estado actual del portafolio, posiciones, desvíos, `fullPreview`, `smartPreview` y últimos `activityLogs`.
- `PATCH /api/portfolio/stocks/:symbol/price` → body `{"price": "237.50"}`; actualiza precio vía `CurrentPrice`.
- `PUT /api/portfolio/smart-config` → body `{"frequency": "weekly", "walletBalance": "1000.00"}`.
- `POST /api/portfolio/rebalance` → ejecuta Rebalanceo Completo y retorna estado actualizado.
- `POST /api/portfolio/smart-rebalance` → body `{"remainingCycles": 4}`; ejecuta ciclo Smart y retorna estado actualizado.

## 5. Criterios de Aceptación y Estrategia de Pruebas
- Tests de handlers HTTP usando `net/http/httptest` y casos de uso/repositorio mockeados.
- Validar códigos de estado (`200`, `400`, `404`), formato JSON de respuesta y rechazo de payloads inválidos (ej. precio negativo o frecuencia desconocida).
- `go test -race ./...` pasa en todo `api/`.
