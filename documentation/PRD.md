# Fintu — Product Requirements Document (PRD)

**Producto:** Fintu — Gestión de Portafolio y Rebalanceo Smart

---

## 1. Qué es Fintu

**Fintu** es un módulo de gestión de portafolio para inversionistas personales de largo plazo.

Modela un `Portfolio` compuesto por acciones (`Stock`, cada una con su método `CurrentPrice` para recibir el último precio disponible) y una distribución objetivo (`Allocation`, por ejemplo `40% META`, `60% AAPL`), permitiendo mantener el portafolio alineado con la estrategia definida por el usuario.

---

## 2. Problema y Propuesta de Valor

Cuando los precios del mercado cambian, los porcentajes reales del portafolio se desvían del objetivo. Vender automáticamente ante cada variación pequeña perjudica al inversionista por comisiones, spread e impuestos.

Fintu resuelve esto combinando **dos modos de rebalanceo**:

1. **Rebalanceo Completo (Compra y Venta):** Calcula exactamente qué acciones vender y cuáles comprar para volver al porcentaje objetivo de inmediato.
2. **Rebalanceo Smart (Solo Compra):** El usuario activa o desactiva la regla (`ON/OFF`) y define una **frecuencia de ejecución** (semanal/lunes, quincenal o mensual) para que Fintu gestione el **saldo disponible en su billetera**. En cada ciclo, el sistema pondera el saldo disponible según los ciclos restantes del mes y lo asigna primero a las **acciones subponderadas**, acercando el portafolio al objetivo sin vender posiciones.

---

## 3. Alcance del MVP y Qué Queda Fuera

### Qué incluye
- **Dashboard en 3 pestañas:** *Resumen y Rebalanceo* (KPIs de valor total y billetera, seguimiento Actual vs. Meta, paneles de ejecución e historial), *Mercado* y *Asignación Objetivo*.
- **Asignación Objetivo:** Configuración de porcentajes meta por acción (suma = `100%`) con carga rápida de ejemplo (`40% META / 60% AAPL`).
- **Controles de precio:** Edición manual del precio, botones de variación rápida (`-5%`, `+5%`, `+15%`) y botón de simulación de jornada aleatoria (`-12%` a `+12%`) sobre las acciones del catálogo.
- **Rebalanceo Completo:** Vista previa en vivo de órdenes (`BUY` / `SELL` / `HOLD`) y ejecución en un clic.
- **Rebalanceo Smart (Gestión de Billetera):** Switch `ON/OFF` persistido, selector de frecuencia (`weekly`, `biweekly`, `monthly`), gestión del saldo disponible en billetera, vista previa *solo compra* del ciclo actual y botón **Simular ciclo**.
- **Persistencia:** Almacenamiento del estado del portafolio, saldo de billetera, metas de asignación, configuración Smart e historial reciente de eventos (`WALLET_UPDATE`, `ALLOCATION_UPDATE`, `SMART_CONFIG_UPDATE`, `FULL_REBALANCE`, `SMART_REBALANCE`).

### Qué queda fuera
- Conexión con brokers reales u órdenes en vivo.
- APIs externas de precios de mercado.
- Autenticación, usuarios múltiples o gestión de cuentas.
- Cálculo de impuestos (FIFO/LIFO) o tablas de comisiones.
- Ventas en corto, apalancamiento o múltiples monedas.

---

## 4. Reglas de Negocio Clave

- **Precisión decimal exacta:** Todo cálculo de dinero, precios, acciones y porcentajes usa aritmética decimal exacta para evitar errores de redondeo.
- **Precios positivos:** Todo precio ingresado vía `CurrentPrice(price)` debe ser mayor que cero.
- **Asignaciones válidas:** Cada porcentaje objetivo es mayor o igual a cero, sin símbolos duplicados, y la suma total del portafolio debe ser exactamente `100%`.
- **Acciones fraccionarias:** Soportadas con precisión fija (6 decimales para títulos, 2 para montos monetarios).
- **Rebalanceo Completo:**
  - `valor_objetivo = valor_total * peso_objetivo`
  - `delta = valor_objetivo - valor_actual` → si `delta > 0` es `BUY`, si `delta < 0` es `SELL`, si es despreciable es `HOLD`.
- **Rebalanceo Smart (Solo Compra):**
  - Requiere estar activado (`enabled = true`), `wallet_balance > 0` y `remaining_cycles >= 1` en el mes según la frecuencia configurada. El presupuesto del ciclo es `cycle_cash = wallet_balance / remaining_cycles`.
  - Se calcula `valor_objetivo_post = (valor_actual_total + cycle_cash) * peso_objetivo` y el déficit positivo de cada acción `max(0, valor_objetivo_post - valor_actual)`.
  - El `cycle_cash` se reparte proporcionalmente entre las acciones con déficit: cero ventas y 100% del presupuesto del ciclo invertido (descontándolo de `wallet_balance`). Si no hay déficit, se reparte según el porcentaje objetivo.

---

## 5. Flujo General del Usuario

```mermaid
flowchart TD
    A["Portafolio + Billetera + Asignación Meta"] --> B["Cambio de precio (Stock.CurrentPrice)"]
    B --> C{"¿Cómo rebalancear?"}
    C -->|"Rebalanceo Completo"| D["Calcula BUY / SELL y ajusta al 100% objetivo"]
    C -->|"Rebalanceo Smart (ON)"| E["Calcula cycle_cash = wallet_balance / remaining_cycles"]
    E --> F["Compra solo acciones subponderadas y descuenta de billetera"]
    D --> G["Actualiza posiciones y registra evento"]
    F --> G
```

---

## 6. Criterio de Negocio y Nota Regulatoria

En inversión personal, automatizar ventas ante cada movimiento del mercado genera costos innecesarios y, además, ejecutar compras o ventas discrecionales sin autorización explícita puede constituir **administración discrecional de portafolios**, sujeta a requisitos regulatorios específicos según la jurisdicción. Por eso Fintu prioriza el **Rebalanceo Smart** como una regla recurrente y transparente activada y configurada por el propio usuario sobre su saldo, dejando el rebalanceo completo como una acción explícita bajo su control.
