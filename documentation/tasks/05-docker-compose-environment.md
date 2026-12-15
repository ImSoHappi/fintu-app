# Spec 05 — Ambiente Local con Docker Compose

## 1. Problema y Objetivos
Empaquetar PostgreSQL, el backend en Go y el frontend en React dentro de `docker-compose.yml` para levantar toda la aplicación con un único comando (`docker compose up --build`), de forma reproducible en cualquier entorno.

## 2. Fuera de Alcance y Restricciones
- Sin configuración de despliegue en la nube ni Kubernetes/Terraform.
- Imágenes livianas usando builds multi-stage (binario Go estático sobre Alpine; build estático de Vite servido con Nginx haciendo proxy de `/api` y `/health` hacia el backend).

## 3. Arquitectura Técnica
- **`api/Dockerfile`:** etapa `builder` (`golang:1.25-alpine`) compilando `./cmd/server` y etapa final `alpine:3.21` exponiendo el puerto `8080`.
- **`web/Dockerfile` y `web/nginx.conf`:** etapa `builder` (`node:22-alpine`) ejecutando `npm run build` con `VITE_API_URL=""` y etapa final `nginx:1.27-alpine` sirviendo `dist/` y redirigiendo `/api/` y `/health` a `http://api:8080`.
- **`docker-compose.yml`:**
  - `postgres` (`postgres:16-alpine`) en puerto `5433:5432`, volumen persistente, `./api/migrations` montado en `/docker-entrypoint-initdb.d:ro` y `healthcheck` (`pg_isready`).
  - `api` con `depends_on: postgres (condition: service_healthy)` en puerto `8080`.
  - `web` exponiendo el puerto `3000:80`.

## 4. Contratos de Operación
- Comando único: `make up` o `docker compose up --build`.
- Archivo `.env.example` documentando las variables por defecto (`POSTGRES_PORT=5433`, `API_PORT=8080`, `WEB_PORT=3000`).

## 5. Criterios de Aceptación y Estrategia de Pruebas
- `docker compose up --build -d` levanta los 3 servicios sin errores manuales.
- `GET http://localhost:8080/health` responde `200 OK`, `GET /api/stocks` devuelve las 5 acciones y `GET /api/portfolios/1` inicia con `walletBalance: "0"`, `smartConfig.enabled: false` y `allocations: null`.
- La UI carga en `http://localhost:3000/` y persiste cambios entre reinicios de contenedores.
