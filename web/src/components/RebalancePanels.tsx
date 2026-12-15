import { Badge, Button, Card, Text, Title } from "@tremor/react";
import type { Frequency, Order } from "../api/client";
import { formatMoney } from "../lib/cycles";

interface RebalancePanelsProps {
  frequency: Frequency;
  remainingCycles: number;
  walletBalance: string;
  fullPreview: Order[];
  smartPreview: Order[];
  busy: boolean;
  onFrequencyChange: (freq: Frequency) => Promise<void>;
  onExecute: (mode: "full" | "smart") => Promise<void>;
}

const badgeColor = (action: Order["action"]) => {
  if (action === "BUY") return "emerald";
  if (action === "SELL") return "rose";
  return "slate";
};

function OrderList({
  orders,
  emptyText,
}: { orders: Order[]; emptyText: string }) {
  if (orders.length === 0) {
    return <Text className="py-3 text-slate-500">{emptyText}</Text>;
  }
  return (
    <ul className="divide-y divide-slate-100 my-3">
      {orders.map((o) => (
        <li
          key={o.symbol}
          className="py-2 flex items-center justify-between text-sm"
        >
          <div className="flex items-center gap-2">
            <Badge color={badgeColor(o.action)}>{o.action}</Badge>
            <span className="font-medium">{o.symbol}</span>
          </div>
          <div className="text-right">
            <span className="font-semibold">{formatMoney(o.amount)}</span>
            <span className="text-xs text-slate-500 ml-2">
              ({Number(o.shares).toFixed(4)} acc.)
            </span>
          </div>
        </li>
      ))}
    </ul>
  );
}

export function RebalancePanels({
  frequency,
  remainingCycles,
  walletBalance,
  fullPreview,
  smartPreview,
  busy,
  onFrequencyChange,
  onExecute,
}: RebalancePanelsProps) {
  const hasWallet = Number(walletBalance) > 0;

  return (
    <div className="grid grid-cols-1 lg:grid-cols-2 gap-6">
      <Card>
        <Title>Rebalanceo Completo</Title>
        <Text>
          Compra y vende posiciones para volver exactamente al objetivo.
        </Text>
        <OrderList orders={fullPreview} emptyText="Sin órdenes pendientes." />
        <Button
          onClick={() => onExecute("full")}
          disabled={busy || fullPreview.length === 0}
        >
          Ejecutar Rebalanceo
        </Button>
      </Card>

      <Card>
        <div className="flex items-start justify-between gap-2">
          <div>
            <Title>Rebalanceo Smart (Solo Compra)</Title>
            <Text>
              Asigna saldo disponible a acciones subponderadas (
              {remainingCycles} ciclo{remainingCycles > 1 ? "s" : ""} restante
              {remainingCycles > 1 ? "s" : ""} en el mes).
            </Text>
          </div>
          <select
            aria-label="Frecuencia Smart"
            value={frequency}
            onChange={(e) => onFrequencyChange(e.target.value as Frequency)}
            disabled={busy}
            className="rounded border px-2 py-1 text-sm bg-white"
          >
            <option value="weekly">Semanal (Lunes)</option>
            <option value="biweekly">Quincenal</option>
            <option value="monthly">Mensual</option>
          </select>
        </div>

        <OrderList
          orders={smartPreview}
          emptyText={
            hasWallet
              ? "Sin órdenes calculadas."
              : "Agrega saldo en tu billetera para previsualizar el ciclo Smart."
          }
        />

        <Button
          color="emerald"
          onClick={() => onExecute("smart")}
          disabled={busy || !hasWallet || smartPreview.length === 0}
        >
          Ejecutar Ciclo Smart
        </Button>
      </Card>
    </div>
  );
}
