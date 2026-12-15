import { Sparkles } from "lucide-react";
import { useEffect, useState } from "react";
import type { Allocation, AllocationInput, Stock } from "../api/client";

interface AllocationSetupProps {
  stocks: Stock[];
  currentAllocations: Allocation[];
  busy: boolean;
  onSave: (items: AllocationInput[]) => Promise<void>;
}

interface DraftRow {
  symbol: string;
  name: string;
  shares: string;
  percent: string;
}

function buildRows(
  stocks: Stock[],
  currentAllocations: Allocation[],
): DraftRow[] {
  return stocks.map((s) => {
    const existing = currentAllocations.find(
      (a) => a.stock.symbol === s.symbol,
    );
    return {
      symbol: s.symbol,
      name: s.name,
      shares: existing ? existing.shares : "0",
      percent: existing
        ? (Number(existing.targetWeight) * 100).toFixed(0)
        : "0",
    };
  });
}

export function AllocationSetup({
  stocks,
  currentAllocations,
  busy,
  onSave,
}: AllocationSetupProps) {
  const [rows, setRows] = useState<DraftRow[]>(() =>
    buildRows(stocks, currentAllocations),
  );
  const [localError, setLocalError] = useState<string | null>(null);

  useEffect(() => {
    setRows(buildRows(stocks, currentAllocations));
  }, [stocks, currentAllocations]);

  const totalPercent = rows.reduce(
    (acc, r) => acc + (Number(r.percent) || 0),
    0,
  );
  const isValidTotal = Math.abs(totalPercent - 100) < 0.01;

  const updatePercent = (symbol: string, value: string) => {
    setRows((prev) =>
      prev.map((r) => (r.symbol === symbol ? { ...r, percent: value } : r)),
    );
  };

  const applyExample = () => {
    setLocalError(null);
    setRows((prev) =>
      prev.map((r) => {
        if (r.symbol === "META") return { ...r, percent: "40" };
        if (r.symbol === "AAPL") return { ...r, percent: "60" };
        return { ...r, percent: "0" };
      }),
    );
  };

  const handleSubmit = async (e: React.FormEvent) => {
    e.preventDefault();
    setLocalError(null);

    if (!isValidTotal) {
      setLocalError(
        `Los porcentajes objetivo deben sumar 100% (actual: ${totalPercent.toFixed(1)}%).`,
      );
      return;
    }

    const active = rows
      .filter((r) => Number(r.percent) > 0 || Number(r.shares) > 0)
      .map((r) => ({
        symbol: r.symbol,
        shares: r.shares || "0",
        targetWeight: ((Number(r.percent) || 0) / 100).toFixed(4),
      }));

    if (active.length === 0) {
      setLocalError("Asigna al menos una acción con porcentaje objetivo.");
      return;
    }

    await onSave(active);
  };

  return (
    <div className="space-y-4">
      <div className="flex flex-wrap items-center justify-between gap-2">
        <div>
          <h3 className="text-base font-semibold text-slate-900">
            Mi Asignación Objetivo
          </h3>
          <p className="text-xs text-slate-500">
            Elige qué porcentaje de tu portafolio quieres destinar a cada
            acción.
          </p>
        </div>
        <button
          type="button"
          onClick={applyExample}
          className="inline-flex items-center gap-1.5 rounded-lg bg-indigo-50 px-3 py-1.5 text-xs font-semibold text-indigo-700 hover:bg-indigo-100 cursor-pointer"
        >
          <Sparkles className="w-3.5 h-3.5" />
          Ejemplo 40% META / 60% AAPL
        </button>
      </div>

      <div className="space-y-1">
        <div className="flex justify-between text-xs font-medium">
          <span className="text-slate-500">Progreso de asignación</span>
          <span
            className={isValidTotal ? "text-emerald-600" : "text-amber-600"}
          >
            {totalPercent.toFixed(0)}% / 100%
          </span>
        </div>
        <div className="h-2 w-full rounded-full bg-slate-100 overflow-hidden">
          <div
            className={`h-full transition-all ${
              isValidTotal
                ? "bg-emerald-500"
                : totalPercent > 100
                  ? "bg-rose-500"
                  : "bg-indigo-500"
            }`}
            style={{ width: `${Math.min(100, Math.max(0, totalPercent))}%` }}
          />
        </div>
      </div>

      <form onSubmit={handleSubmit} className="space-y-2.5">
        <div className="space-y-2">
          {rows.map((r) => (
            <div
              key={r.symbol}
              className="flex items-center justify-between gap-4 rounded-xl border border-slate-100 bg-slate-50/80 px-4 py-2.5"
            >
              <div>
                <div className="font-semibold text-sm text-slate-900">
                  {r.symbol}
                </div>
                <div className="text-xs text-slate-500">{r.name}</div>
              </div>
              <label className="flex items-center gap-2 text-xs text-slate-500">
                <span>Meta</span>
                <div className="relative w-24">
                  <input
                    aria-label={`Meta ${r.symbol}`}
                    type="number"
                    step="any"
                    min="0"
                    max="100"
                    value={r.percent}
                    onChange={(e) => updatePercent(r.symbol, e.target.value)}
                    className="w-full rounded-lg border border-slate-200 pl-2.5 pr-6 py-1.5 text-sm font-semibold text-slate-900 bg-white text-right"
                  />
                  <span className="absolute right-2.5 top-1/2 -translate-y-1/2 text-xs text-slate-400">
                    %
                  </span>
                </div>
              </label>
            </div>
          ))}
        </div>

        {localError && (
          <p className="text-xs font-medium text-rose-600">{localError}</p>
        )}

        <button
          type="submit"
          disabled={busy}
          className="w-full rounded-xl bg-indigo-600 px-4 py-2.5 text-sm font-semibold text-white shadow-xs hover:bg-indigo-700 disabled:opacity-50 transition-colors cursor-pointer"
        >
          Guardar Asignaciones
        </button>
      </form>
    </div>
  );
}
