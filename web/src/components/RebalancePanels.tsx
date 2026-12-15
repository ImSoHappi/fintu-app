import { ArrowRightLeft, Zap } from "lucide-react";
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

const badgeStyle = (action: Order["action"]) => {
  if (action === "BUY")
    return "bg-emerald-50 text-emerald-700 border-emerald-200";
  if (action === "SELL") return "bg-rose-50 text-rose-700 border-rose-200";
  return "bg-slate-100 text-slate-600 border-slate-200";
};

function OrderList({
  orders,
  emptyText,
}: { orders: Order[]; emptyText: string }) {
  if (orders.length === 0) {
    return (
      <p className="py-5 text-sm text-slate-400 text-center bg-slate-50 rounded-xl border border-dashed border-slate-200 my-4">
        {emptyText}
      </p>
    );
  }
  return (
    <ul className="divide-y divide-slate-100 my-4">
      {orders.map((o) => (
        <li
          key={o.symbol}
          className="py-2.5 flex items-center justify-between text-sm"
        >
          <div className="flex items-center gap-2.5">
            <span
              className={`inline-flex items-center rounded-md border px-2 py-0.5 text-xs font-semibold ${badgeStyle(o.action)}`}
            >
              {o.action}
            </span>
            <span className="font-semibold text-slate-900">{o.symbol}</span>
          </div>
          <div className="text-right">
            <span className="font-semibold text-slate-900">
              {formatMoney(o.amount)}
            </span>
            <span className="text-xs text-slate-400 ml-2">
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
    <section className="grid grid-cols-1 lg:grid-cols-2 gap-6">
      <div className="bg-white rounded-2xl border border-slate-200 shadow-xs p-6 flex flex-col justify-between">
        <div>
          <div className="flex items-center gap-2.5 mb-1">
            <div className="p-2 rounded-lg bg-indigo-50 text-indigo-600">
              <ArrowRightLeft className="w-4 h-4" />
            </div>
            <h2 className="text-lg font-semibold text-slate-900">
              Rebalanceo Completo
            </h2>
          </div>
          <p className="text-sm text-slate-500">
            Compra y vende posiciones para volver exactamente a tu meta.
          </p>
          <OrderList
            orders={fullPreview}
            emptyText="Guarda tus asignaciones arriba para calcular las órdenes."
          />
        </div>
        <button
          type="button"
          onClick={() => onExecute("full")}
          disabled={busy || fullPreview.length === 0}
          className="w-full rounded-xl bg-indigo-600 px-4 py-2.5 text-sm font-semibold text-white shadow-xs hover:bg-indigo-700 disabled:opacity-40 transition-colors"
        >
          Ejecutar Rebalanceo
        </button>
      </div>

      <div className="bg-white rounded-2xl border border-emerald-200 shadow-xs p-6 flex flex-col justify-between">
        <div>
          <div className="flex flex-wrap items-start justify-between gap-2 mb-1">
            <div className="flex items-center gap-2.5">
              <div className="p-2 rounded-lg bg-emerald-50 text-emerald-600">
                <Zap className="w-4 h-4" />
              </div>
              <div>
                <h2 className="text-lg font-semibold text-slate-900">
                  Rebalanceo Smart
                </h2>
                <p className="text-xs text-emerald-700 font-medium">
                  Solo compra · {remainingCycles} ciclo
                  {remainingCycles > 1 ? "s" : ""} restante
                  {remainingCycles > 1 ? "s" : ""} en el mes
                </p>
              </div>
            </div>
            <select
              aria-label="Frecuencia Smart"
              value={frequency}
              onChange={(e) => onFrequencyChange(e.target.value as Frequency)}
              disabled={busy}
              className="rounded-lg border border-slate-200 px-2.5 py-1.5 text-xs font-medium text-slate-700 bg-slate-50"
            >
              <option value="weekly">Semanal (Lunes)</option>
              <option value="biweekly">Quincenal</option>
              <option value="monthly">Mensual</option>
            </select>
          </div>

          <p className="text-sm text-slate-500 mt-1">
            Invierte el saldo de tu billetera en acciones subponderadas sin
            vender.
          </p>

          <OrderList
            orders={smartPreview}
            emptyText={
              hasWallet
                ? "Configura tus asignaciones arriba para previsualizar el ciclo."
                : "Agrega saldo en tu billetera arriba para activar el Rebalanceo Smart."
            }
          />
        </div>
        <button
          type="button"
          onClick={() => onExecute("smart")}
          disabled={busy || !hasWallet || smartPreview.length === 0}
          className="w-full rounded-xl bg-emerald-600 px-4 py-2.5 text-sm font-semibold text-white shadow-xs hover:bg-emerald-700 disabled:opacity-40 transition-colors"
        >
          Ejecutar Ciclo Smart
        </button>
      </div>
    </section>
  );
}
