# Spec 04 — Dashboard Frontend en React + Tremor

## 1. Problema y Objetivos
Construir la interfaz de usuario de Fintu en `web/` usando React, TypeScript, Vite, Tailwind CSS y Tremor en una sola pantalla interactiva que permita visualizar desvíos, simular cambios de precio de forma determinista y ejecutar ambos modos de rebalanceo.

## 2. Fuera de Alcance y Restricciones
- Sin enrutamiento multipágina ni autenticación.
- Sin polling automático ni WebSockets; toda actualización responde a acciones del usuario.
- Formato y linting estrictos con **Biome** y tipado estricto de TypeScript (`strict: true`).

## 3. Arquitectura Técnica y Modelos de Datos
- **`web/src/api/portfolio.ts`:** cliente `fetch` tipado contra los 5 endpoints de la API y cálculo de `remainingCycles` en base a la fecha actual y la frecuencia (`weekly`, `biweekly`, `monthly`).
- **Estado:** hook o estado centralizado en `App.tsx` que sincroniza el portafolio tras cada mutación y maneja estados de carga y error de forma limpia.

## 4. Componentes de UI (Tremor)
- **KPIs:** Valor Total del Portafolio, Desvío Máximo (%) y Saldo Disponible en Billetera.
- **Gráfico Comparativo:** `BarChart` / `DonutChart` de Tremor comparando peso actual vs. peso objetivo por acción.
- **Tabla de Posiciones y Precios:** lista de acciones con edición manual de precio y botones rápidos `-5%`, `+5%`, `+15%`.
- **Paneles de Acción:**
  - *Rebalanceo Completo:* vista previa de órdenes `BUY`/`SELL`/`HOLD` y botón **Ejecutar Rebalanceo**.
  - *Rebalanceo Smart:* selector de frecuencia, saldo de billetera, vista previa *solo compra* del ciclo actual y botón **Ejecutar Ciclo Smart**.
- **Actividad Reciente:** listado cronológico de los últimos eventos persistidos.

## 5. Criterios de Aceptación y Estrategia de Pruebas
- `biome check` y `tsc --noEmit` pasan sin errores ni advertencias.
- Tests con `vitest` y `@testing-library/react` enfocados en:
  - Cálculo correcto de ciclos restantes del mes según frecuencia.
  - Renderizado de KPIs, vistas previas y ejecución de rebalanceo con API mockeada.
