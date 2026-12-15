# Fintu Web (React + TypeScript + Vite 6 + Tailwind v4)

Frontend de una sola pantalla de **Fintu**, construido con React, TypeScript estricto, Vite 6, Tailwind CSS v4 (CSS-first), Recharts y Biome.

## Estructura

- `src/api/client.ts` — Cliente HTTP tipado contra la API de Fintu.
- `src/lib/cycles.ts` — Cálculo de ciclos restantes del mes según frecuencia y helpers de formato.
- `src/components/MarketPanel.tsx` — Catálogo de acciones, evolución de precio y simulación diaria.
- `src/components/AllocationSetup.tsx` — Configuración de acciones y porcentajes objetivo (suma = 100%).
- `src/components/RebalancePanels.tsx` — Paneles de Rebalanceo Completo y Rebalanceo Smart.
- `src/App.tsx` — Dashboard principal (KPIs, gráfico comparativo y actividad reciente).

## Comandos Rápidos

```bash
npm run dev
npm run lint
npm run typecheck
npm test
npm run build
```
