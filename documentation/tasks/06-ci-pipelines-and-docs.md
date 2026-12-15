# Spec 06 — Pipelines de CI y Documentación Final

## 1. Problema y Objetivos
Configurar pipelines de integración continua independientes para `api/` y `web/` en `.github/workflows/`, garantizando calidad estática y ejecución automática de tests, junto a un `Makefile` raíz y documentación alineada por proyecto.

## 2. Fuera de Alcance y Restricciones
- Sin pasos de deploy automático (`CD`); el alcance cubre validación de calidad, build y pruebas (`CI`).
- Cada workflow debe ejecutarse únicamente cuando cambian archivos de su respectivo proyecto (`paths: ['api/**']` y `paths: ['web/**']`).

## 3. Arquitectura Técnica
- **Backend (`api/.golangci.yml` y `.github/workflows/api-ci.yml`):**
  - Linters habilitados: `gocyclo`, `unused`, `govet` (`nilness`), `errcheck`, `revive`, `staticcheck`, `gofmt`.
  - Ejecución de `go test -race -v ./...` y `go build -o /dev/null ./cmd/server`.
- **Frontend (`.github/workflows/web-ci.yml`):**
  - `npm run lint` (`biome check .`), `npm run typecheck` (`tsc --noEmit`), `npm test` (`vitest run`) y `npm run build` (`vite build`).
- **`Makefile` raíz:** targets mínimos `up`, `down`, `reset`, `api`, `web`, `ci`.

## 4. Documentación Final
- `README.md` raíz con acceso directo a `api/internal/stock/stock.go` y `api/internal/portfolio/rebalance.go`, instrucciones de Docker Compose, resumen de arquitectura y verificación local.
- READMEs dedicados en `api/README.md` y `web/README.md`.

## 5. Criterios de Aceptación y Estrategia de Pruebas
- `make api` y `make web` pasan en verde tras la última edición.
- Todos los enlaces en `README.md`, `documentation/PRD.md`, `documentation/TECHNICAL_DESIGN.md` y `documentation/tasks/` corresponden exactamente a los archivos reales del repositorio.
