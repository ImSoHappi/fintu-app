# Spec 04 — Dashboard Frontend en React + Vite 6 + Tailwind v4

## 1. Problema y Objetivos
Construir la interfaz de usuario de Fintu en `web/` usando React, TypeScript estricto, **Vite 6**, **Tailwind CSS v4** (configuración CSS-first vía `@tailwindcss/vite`), **Recharts**, `lucide-react` y **Biome**, organizada en **3 pestañas** claras para reducir la carga cognitiva.

## 2. Fuera de Alcance y Restricciones
- Sin enrutamiento multipágina ni autenticación.
- Sin polling automático ni WebSockets; toda actualización responde a acciones explícitas del usuario.
- Formato y linting estrictos con **Biome** (`biome.json`) y tipado estricto (`tsc --noEmit`).

## 3. Arquitectura Técnica y Modelos de Datos
- **`web/public/favicon.svg`:** ícono SVG `F` de Fintu usado como favicon del navegador y logo del navbar.
- **`web/src/api/client.ts`:** cliente `fetch` tipado contra los endpoints de `/api/stocks` y `/api/portfolios/:id`.
- **`web/src/lib/cycles.ts`:** cálculo de ciclos restantes del mes según frecuencia (`weekly`, `biweekly`, `monthly`) y `formatMoney`.

## 4. Componentes y Pestañas de UI
- **Cabecera fija:** logo Fintu, KPIs **Valor Total del Portafolio** y **Billetera Disponible** (con actualización directa de saldo).
- **Pestaña 1 — Resumen y Rebalanceo:**
  - `PortfolioChart.tsx`: gráfico **Donut** con el valor total al centro y barras horizontales de seguimiento **Actual vs. Meta** en dólares y porcentaje.
  - `RebalancePanels.tsx`: **Rebalanceo Completo** (vista previa `BUY`/`SELL`/`HOLD` + botón **Ejecutar Rebalanceo**) y **Rebalanceo Smart** (switch `ON/OFF` persistido, selector de frecuencia, vista previa *solo compra* y botón **Simular ciclo**).
  - **Actividad Reciente:** últimos 6 eventos con badges e íconos de color por tipo.
- **Pestaña 2 — Mercado (`MarketPanel.tsx`):** lista de las 5 acciones, edición manual, botones `-5%`/`+5%`/`+15%`, botón **Simular jornada de mercado** (variación aleatoria entre `-12%` y `+12%`) y gráfico `AreaChart` de evolución de precios.
- **Pestaña 3 — Asignación Objetivo (`AllocationSetup.tsx`):** configuración de porcentaje **Meta (%)** por acción con barra de progreso al `100%` y botón rápido **Ejemplo 40% META / 60% AAPL**.

## 5. Criterios de Aceptación y Estrategia de Pruebas
- `biome check .` y `tsc --noEmit` pasan sin errores.
- Tests con `vitest` y `@testing-library/react` (`cycles.test.ts` y `App.test.tsx`) validando cálculo de ciclos, cambio de pestañas, switch ON/OFF Smart, simulación de precios/mercado y ejecución de ambos rebalanceos.
