# Spec 01 — Núcleo de Dominio en Go

## 1. Problema y Objetivos
Implementar el corazón de negocio de Fintu en Go puro (`api/internal/domain`), desacoplado de HTTP y base de datos, utilizando aritmética decimal exacta (`shopspring/decimal`) para evitar errores de redondeo en precios, acciones y porcentajes.

## 2. Fuera de Alcance y Restricciones
- Sin dependencias de Gin, SQL o variables de entorno dentro de `internal/domain`.
- Prohibido el uso de `float64` para cálculos monetarios, de títulos o de pesos objetivo.
- Precisión explícita: 6 decimales para títulos (`shares`) y 2 decimales para montos monetarios.

## 3. Arquitectura Técnica y Modelos de Datos
Paquete `api/internal/domain`:
- **`Stock`**: `ID`, `Symbol`, `Name`, `Price` (`decimal.Decimal`).
  - Método `CurrentPrice(price decimal.Decimal) error`: valida `price > 0` y actualiza el último precio disponible.
- **`Allocation`**: `Stock`, `Shares` (`decimal.Decimal`), `TargetWeight` (`decimal.Decimal`).
- **`SmartConfig`**: `Frequency` (`weekly` | `biweekly` | `monthly`).
- **`Order`**: `Symbol`, `Action` (`BUY` | `SELL` | `HOLD`), `Amount` (`decimal.Decimal`), `Shares` (`decimal.Decimal`).
- **`Portfolio`**: `ID`, `Name`, `WalletBalance`, `Allocations`, `SmartConfig`.
  - Validación de invariantes: pesos `>= 0`, suma de pesos igual a `1.0` (`100%`), `shares >= 0`, `wallet_balance >= 0`.

## 4. Contratos de Dominio
- `portfolio.Rebalance() ([]Order, error)`: calcula `valor_objetivo = valor_total * peso_objetivo` y genera órdenes `BUY` / `SELL` / `HOLD` para alinear el portafolio al 100%.
- `portfolio.SmartRebalance(remainingCycles int) ([]Order, decimal.Decimal, error)`: calcula `cycle_cash = wallet_balance / remaining_cycles`, asigna el presupuesto proporcionalmente a las acciones con déficit positivo (solo `BUY`, cero `SELL`) y retorna el nuevo saldo de billetera.
- `portfolio.ApplyOrders(orders []Order) error`: aplica las órdenes ejecutadas actualizando `Shares`.

## 5. Criterios de Aceptación y Estrategia de Pruebas
- `go test -race ./internal/domain/...` pasa al 100%.
- Tests críticos obligatorios:
  - Rechazo de `CurrentPrice <= 0` y de suma de pesos distinta a `100%`.
  - Balance neto en `Rebalance()` (`sum(BUY) == sum(SELL)` dentro de tolerancia de redondeo).
  - Garantía de cero ventas (`SELL`) y despliegue completo de `cycle_cash` en `SmartRebalance()`.
  - Caso borde: portafolio sin déficit en `SmartRebalance()` reparte según `TargetWeight`.
