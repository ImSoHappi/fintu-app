import { ArrowRightLeft, Play, Zap } from "lucide-react";
import type { Frequency, Order } from "../api/client";
import { formatMoney } from "../lib/cycles";

interface RebalancePanelsProps {
  smartEnabled: boolean;
  frequency: Frequency;
  remainingCycles: number;
  walletBalance: string;
  fullPreview: Order[];
  smartPreview: Order[];
  busy: boolean;
  onToggleSmart: (enabled: boolean) => Promise<void>;
  onFrequencyChange: (freq: Frequency) => Promise<void>;
  onExecute: (mode: "full" | "smart") => Promise<void>;
}

const FREQ_LABEL: Record<Frequency, string> = {
  weekly: "Semanal",
  biweekly: "Quincenal",
  monthly: "Mensual",
};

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
      <p className="py-5 px-3 text-sm text-slate-400 text-center bg-slate-50 rounded-xl border border-dashed border-slate-200 my-4">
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
  smartEnabled,
  frequency,
  remainingCycles,
  walletBalance,
  fullPreview,
  smartPreview,
  busy,
  onToggleSmart,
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
            emptyText="Configura tus asignaciones en la pestaña correspondiente."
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

      <div
        className={`bg-white rounded-2xl border shadow-xs p-6 flex flex-col justify-between transition-colors ${
          smartEnabled ? "border-emerald-300" : "border-slate-200"
        }`}
      >
        <div>
          <div className="flex items-center justify-between gap-3 mb-2">
            <div className="flex items-center gap-2.5">
              <div
                className={`p-2 rounded-lg ${
                  smartEnabled
                    ? "bg-emerald-50 text-emerald-600"
                    : "bg-slate-100 text-slate-400"
                }`}
              >
                <Zap className="w-4 h-4" />
              </div>
              <div>
                <div className="flex items-center gap-2">
                  <h2 className="text-lg font-semibold text-slate-900">
                    Rebalanceo Smart
                  </h2>
                  <span
                    className={`rounded-full px-2 py-0.5 text-[11px] font-semibold ${
                      smartEnabled
                        ? "bg-emerald-100 text-emerald-700"
                        : "bg-slate-100 text-slate-500"
                    }`}
                  >
                    {smartEnabled ? "Activado" : "Desactivado"}
                  </span>
                </div>
                <p className="text-xs text-slate-500">
                  Solo compra · {remainingCycles} ciclo
                  {remainingCycles > 1 ? "s" : ""} restante
                  {remainingCycles > 1 ? "s" : ""} en el mes
                </p>
              </div>
            </div>

            <button
              type="button"
              role="switch"
              aria-checked={smartEnabled}
              aria-label="Activar Rebalanceo Smart"
              disabled={busy}
              onClick={() => onToggleSmart(!smartEnabled)}
              className={`relative inline-flex h-6 w-11 shrink-0 cursor-pointer rounded-full border-2 border-transparent transition-colors ${
                smartEnabled ? "bg-emerald-600" : "bg-slate-300"
              }`}
            >
              <span
                className={`pointer-events-none inline-block h-5 w-5 rounded-full bg-white shadow-xs transition-transform ${
                  smartEnabled ? "translate-x-5" : "translate-x-0"
                }`}
              />
            </button>
          </div>

          <div className="flex items-center justify-between gap-2 mt-3">
            <span className="text-xs font-medium text-slate-500">
              Frecuencia de ejecución
            </span>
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

          <OrderList
            orders={smartEnabled ? smartPreview : []}
            emptyText={
              !smartEnabled
                ? "Activa el switch para invertir tu billetera automáticamente según la frecuencia elegida."
                : hasWallet
                  ? "Configura tus asignaciones para previsualizar el ciclo."
                  : "Agrega saldo en tu billetera arriba para previsualizar la compra."
            }
          />
        </div>

        <button
          type="button"
          onClick={() => onExecute("smart")}
          disabled={
            busy || !smartEnabled || !hasWallet || smartPreview.length === 0
          }
          className="w-full inline-flex items-center justify-center gap-2 rounded-xl bg-emerald-600 px-4 py-2.5 text-sm font-semibold text-white shadow-xs hover:bg-emerald-700 disabled:opacity-40 transition-colors"
        >
          <Play className="w-4 h-4" />
          Simular ciclo ({FREQ_LABEL[frequency]})
        </button>
      </div>
    </section>
  );
}
