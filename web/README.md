# Fintu Web (React + TypeScript + Vite 6 + Tailwind v4)

Frontend de **Fintu** organizado en 3 pestañas (*Resumen y Rebalanceo*, *Mercado*, *Asignación Objetivo*), construido con React, TypeScript estricto, Vite 6, Tailwind CSS v4 (CSS-first), Recharts y Biome.

## Estructura

- `public/favicon.svg` — Ícono SVG de Fintu para favicon y navbar.
- `src/api/client.ts` — Cliente HTTP tipado contra la API de Fintu.
- `src/lib/cycles.ts` — Cálculo de ciclos restantes del mes según frecuencia y helpers de formato.
- `src/components/PortfolioChart.tsx` — Gráfico Donut y barras de seguimiento Actual vs. Meta.
- `src/components/MarketPanel.tsx` — Catálogo de acciones, evolución de precio y simulación manual/aleatoria.
- `src/components/AllocationSetup.tsx` — Configuración de porcentajes objetivo por acción (suma = 100%).
- `src/components/RebalancePanels.tsx` — Paneles de Rebalanceo Completo y Rebalanceo Smart (con switch ON/OFF).
- `src/App.tsx` — Orquestación de pestañas, KPIs y actividad reciente con badges por tipo.

## Comandos Rápidos

```bash
npm run dev
npm run lint
npm run typecheck
npm test
npm run build
```
