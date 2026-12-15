# Spec 05 — Ambiente Local con Docker Compose

## 1. Problema y Objetivos
Empaquetar PostgreSQL, el backend en Go y el frontend en React dentro de `docker-compose.yml` para levantar toda la aplicación con un único comando (`docker compose up --build`), de forma reproducible en cualquier entorno.

## 2. Fuera de Alcance y Restricciones
- Sin configuración de despliegue en la nube ni Kubernetes/Terraform.
- Imágenes livianas usando builds multi-stage (binario Go estático sobre Alpine/Distroless; build estático de Vite servido con Nginx haciendo proxy de `/api` hacia el backend).

## 3. Arquitectura Técnica
- **`api/Dockerfile`:** etapa `builder` (`golang:1.23-alpine`) compilando `cmd/server` y etapa final liviana exponiendo puerto `8080`.
- **`web/Dockerfile`:** etapa `builder` (`node:22-alpine`) ejecutando `npm run build` y etapa final `nginx:alpine` sirviendo el bundle estático y redirigiendo `/api/*` a `http://api:8080`.
- **`docker-compose.yml`:**
  - `postgres` (`postgres:16-alpine`) con volumen persistente, `api/internal/adapters/postgres/migrations/` montado en `/docker-entrypoint-initdb.d/` y `healthcheck` (`pg_isready`).
  - `api` con `depends_on: postgres (service_healthy)` y variables de entorno de conexión.
  - `web` exponiendo el puerto `3000` (o `80`) hacia el host.

## 4. Contratos de Operación
- Comando único: `docker compose up --build`.
- Archivo `.env.example` documentando las variables por defecto para desarrollo local.

## 5. Criterios de Aceptación y Estrategia de Pruebas
- `docker compose up --build` levanta los 3 servicios sin errores manuales.
- `GET http://localhost:8080/health` responde `200 OK` y la base de datos contiene el portafolio inicial (`40% META`, `60% AAPL`).
- La UI carga en el navegador y persiste cambios de precio y rebalanceos entre reinicios de contenedores.
