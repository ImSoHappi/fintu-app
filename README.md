# Fintu

[![API CI](https://github.com/ImSoHappi/fintu-app/actions/workflows/api-ci.yml/badge.svg)](https://github.com/ImSoHappi/fintu-app/actions/workflows/api-ci.yml)
[![Web CI](https://github.com/ImSoHappi/fintu-app/actions/workflows/web-ci.yml/badge.svg)](https://github.com/ImSoHappi/fintu-app/actions/workflows/web-ci.yml)
![Go](https://img.shields.io/badge/Go-1.25-00ADD8?logo=go&logoColor=white)
![React](https://img.shields.io/badge/React-18-61DAFB?logo=react&logoColor=black)
![TypeScript](https://img.shields.io/badge/TypeScript-5-3178C6?logo=typescript&logoColor=white)
![PostgreSQL](https://img.shields.io/badge/PostgreSQL-16-4169E1?logo=postgresql&logoColor=white)
![Docker](https://img.shields.io/badge/Docker-Compose-2496ED?logo=docker&logoColor=white)

Proyecto desarrollado para postular como desarrollador en **Fintual**.

---

## Qué es Fintu

**Fintu** es una aplicación simple de gestión de portafolio pensada para inversionistas personales. Permite definir qué porcentaje quieres asignar a cada acción, seguir cómo cambia tu portafolio con los movimientos del mercado y calcular qué comprar o vender para mantener tu estrategia ordenada.

Si quieres revisar directamente el núcleo del challenge y sus tests:
- **Stock y `CurrentPrice`:** [api/internal/stock/stock.go](api/internal/stock/stock.go) · [stock_test.go](api/internal/stock/stock_test.go)
- **Portafolio y reglas de rebalanceo:** [api/internal/portfolio/portfolio.go](api/internal/portfolio/portfolio.go) · [rebalance.go](api/internal/portfolio/rebalance.go) · [portfolio_test.go](api/internal/portfolio/portfolio_test.go)

---

## Cómo trabajé con IA

En lugar de pedirle a la IA que generara código de golpe, estructuré el flujo para mantener siempre el control y la calidad:

1. **Primero producto, luego técnica (`documentation/`):** Partí definiendo las reglas de negocio en [PRD.md](documentation/PRD.md) y los bordes técnicos en [TECHNICAL_DESIGN.md](documentation/TECHNICAL_DESIGN.md) antes de escribir una línea de código.
2. **Specs cortas y controlables (`documentation/tasks/`):** Dividí el desarrollo en 6 tareas pequeñas con su propia especificación. Antes de cada tarea alineábamos qué se iba a construir.
3. **Peer review continuo:** Revisaba el código generado al terminar cada paso, simplificando lo que se volvía innecesario (por ejemplo, quitando mappers redundantes en la API o reorganizando el frontend en pestañas para bajar la carga visual) y validando con tests antes de avanzar.

Por otro lado en lugar de adjuntar conversaciones crudas, todo lo que le pedí construir, refinar y validar al agente quedó reflejado y versionado de forma estructurada en [documentation/tasks/](documentation/tasks/README.md).

---

## Stack y enfoque

Elegí **Go (Gin)**, **React + TypeScript (Vite 6 + Tailwind CSS v4 + Recharts)**, **PostgreSQL** y **Docker Compose** principalmente porque son tecnologías cercanas al día a día de **Fintual** y otras en las que tengo experiencia y me siento comodo utilizando, permitiendome mostrar cómo trabajo con ellas en un flujo real y mis conocimientos.

En el diseño me guié por principios de **arquitectura hexagonal, DDD y código limpio** (sin sobreingeniería: HTTP, reglas de negocio y persistencia bien separados), **componentes modulares** en el frontend con gráficos claros orientados a finanzas, y **pipelines de CI independientes** (`golangci-lint` en Go y Biome para React) para validar estilo, complejidad, código muerto y tests críticos.

---

## El extra: Rebalanceo Smart

Además del **Rebalanceo Completo** que pide el desafio, quise ir un paso más allá y darle un toque personal al proyecto con una funcionalidad pensada para personas que quieren invertir de forma constante pero sin complicarse ni estar vendiendo cada vez que una acción sube.

Así nació el **Rebalanceo Smart**:
- Es una regla que el usuario puede **activar o desactivar (`ON/OFF`)** cuando quiera.
- Cuando está activa, toma el **saldo disponible en su billetera** y la **frecuencia configurada** (semanal/lunes, quincenal o mensual) para hacer **solo compras** hacia las acciones que están por debajo de su meta.
- Ayuda a automatizar una lógica tipo **DCA** sin generar ventas innecesarias, arriesgadas o incluso posiblemente no legal, dejando cada movimiento registrado en el historial para mantener transparencia y control.

```mermaid
flowchart LR
    A["Portafolio + Billetera"] --> B["Cambio de precio (Stock.CurrentPrice)"]
    B --> C{"Modo de rebalanceo"}
    C -->|"Completo"| D["Calcula BUY / SELL al 100% meta"]
    C -->|"Smart (ON)"| E["Divide billetera por ciclos del mes"]
    E --> F["Compra solo acciones bajo meta"]
    D --> G["Guarda en BD y registra historial"]
    F --> G
```

---

## Arquitectura, Monorepo y Base de Datos

Elegí un **monorepo** para que quien revise el proyecto pueda levantar y evaluar todo junto desde un solo lugar (`api/`, `web/`, `documentation/` y `docker-compose.yml`), manteniendo igualmente **CI separado por carpeta** para que cada proyecto se valide de forma independiente.

```mermaid
flowchart LR
    WEB["Frontend (React + Vite 6 + Tailwind v4 + Recharts)"] -->|HTTP / JSON| API["API Go (Gin)"]
    API -->|SQL| DB[("PostgreSQL")]
```

La base de datos tiene **5 tablas normalizadas**:
- **`stocks`**: catálogo de acciones (`META`, `AAPL`, `GOOGL`, `MSFT`, `NVDA`) y su último precio.
- **`portfolios`**: nombre del portafolio y saldo en billetera.
- **`portfolio_allocations`**: relación portafolio-acción con títulos actuales (`shares`) y meta (`target_weight`).
- **`smart_configs`**: estado `enabled` (`ON/OFF`) y frecuencia del Rebalanceo Smart.
- **`activity_logs`**: historial de movimientos (`WALLET_UPDATE`, `ALLOCATION_UPDATE`, `SMART_CONFIG_UPDATE`, `FULL_REBALANCE`, `SMART_REBALANCE`).

Al iniciar Docker por primera vez, PostgreSQL crea las tablas y carga las 5 acciones de catálogo con la billetera en `$0.00` y el modo Smart apagado para que puedas configurar tu propia estrategia.

---

## Decisiones clave

- **Monorepo con CI separado:** una sola entrada con `Makefile` y `docker-compose.yml`, pero checks independientes para `api/**` y `web/**`.
- **Aritmética decimal exacta:** uso de decimales exactos en dinero, acciones y porcentajes para evitar errores de redondeo propios de `float64`.
- **Rebalanceo Smart *solo compra* `ON/OFF`:** el usuario controla cuándo activarlo, evitando ventas automáticas no deseadas.
- **UI en 3 pestañas y metas solo en `%`:** separa *Resumen y Rebalanceo*, *Mercado* y *Asignación Objetivo* para mantener la pantalla clara.

---

## Cómo escalaría Fintu a futuro

Si este MVP pasara a producción con usuarios reales, los siguientes pasos serían:

- **Ejecución asíncrona e idempotente de ciclos Smart:** mover la ejecución programada a un worker/cron desacoplado con llaves de idempotencia por ciclo para evitar compras duplicadas ante reintentos por ejemplo con Python.
- **Precios de mercado desacoplados:** ingestar precios desde un proveedor externo con caché (Redis) y actualización periódica en lugar de depender de entradas manuales.
- **Integración con broker y seguimiento de órdenes:** conectar con un broker real manejando estados de cada orden (`PENDING`, `FILLED`, `FAILED`) y guardando un registro histórico de cada movimiento de dinero y acciones en vez de solo sobrescribir saldos.
- **Multiusuario, migraciones y observabilidad:** sumar autenticación, migraciones versionadas en CI y métricas/trazas distribuidas para monitorear latencia y errores en rebalanceos.

---

## Cómo probarlo localmente

```bash
make up
```

- **App Web:** http://localhost:3000
- **API Health:** http://localhost:8080/health
- **Reiniciar BD desde cero:** `make reset`
- **Correr checks y tests locales:** `make ci` (o `make api` / `make web`)

### Documentación del proyecto
- [PRD (Definición de Producto)](documentation/PRD.md) · [Diseño Técnico](documentation/TECHNICAL_DESIGN.md) · [Plan de Tareas (OpenSpec)](documentation/tasks/README.md)
- [Documentación API](api/README.md) · [Documentación Web](web/README.md) · [CHANGELOG](CHANGELOG.md)
