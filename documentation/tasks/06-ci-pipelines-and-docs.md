# Spec 06 — Pipelines de CI y Documentación Final

## 1. Problema y Objetivos
Configurar pipelines de integración continua independientes para `api/` y `web/` en `.github/workflows/`, garantizando calidad estática (complejidad ciclomática, código muerto, punteros/nil, estilo) y ejecución automática de tests, además de cerrar el `README.md` principal.

## 2. Fuera de Alcance y Restricciones
- Sin pasos de deploy automático (`CD`); el alcance cubre validación de calidad y pruebas (`CI`).
- Cada workflow debe ejecutarse únicamente cuando cambian archivos de su respectivo proyecto (`paths: ['api/**']` y `paths: ['web/**']`).

## 3. Arquitectura Técnica
- **Backend (`api/.golangci.yml` y `.github/workflows/api-ci.yml`):**
  - Linters habilitados: `gocyclo` (complejidad ciclomática), `unused` (código muerto), `govet`, `nilness` (checks de punteros/nil), `errcheck`, `gofmt`, `revive`.
  - Ejecución de `go test -race -v ./...`.
- **Frontend (`web/biome.json` y `.github/workflows/web-ci.yml`):**
  - `npx @biomejs/biome check .` (linting + formato en Rust).
  - `npx tsc --noEmit` (verificación de tipos).
  - `npm test` (`vitest run`).

## 4. Documentación Final (`README.md`)
- Explicación narrativa de las decisiones de arquitectura y stack.
- Acceso directo al núcleo de dominio (`api/internal/domain/`) y sus tests para revisión rápida.
- Instrucciones claras de levantamiento con Docker Compose y ejecución local de tests y linters.

## 5. Criterios de Aceptación y Estrategia de Pruebas
- `golangci-lint run` en `api/` pasa con cero issues.
- `biome check` y `tsc --noEmit` en `web/` pasan con cero errores.
- Todas las suites de test (`go test -race ./...` y `vitest run`) pasan en verde tras la última edición.
