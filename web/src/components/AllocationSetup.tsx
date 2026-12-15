import { Button, Card, Text, Title } from "@tremor/react";
import { useState } from "react";
import type { Allocation, AllocationInput, Stock } from "../api/client";

interface AllocationSetupProps {
  stocks: Stock[];
  currentAllocations: Allocation[];
  busy: boolean;
  onSave: (items: AllocationInput[]) => Promise<void>;
  onCancel?: () => void;
}

interface DraftRow {
  symbol: string;
  name: string;
  shares: string;
  percent: string;
}

export function AllocationSetup({
  stocks,
  currentAllocations,
  busy,
  onSave,
  onCancel,
}: AllocationSetupProps) {
  const [rows, setRows] = useState<DraftRow[]>(() =>
    stocks.map((s) => {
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
    }),
  );
  const [localError, setLocalError] = useState<string | null>(null);

  const totalPercent = rows.reduce(
    (acc, r) => acc + (Number(r.percent) || 0),
    0,
  );

  const updateRow = (
    symbol: string,
    field: "shares" | "percent",
    value: string,
  ) => {
    setRows((prev) =>
      prev.map((r) => (r.symbol === symbol ? { ...r, [field]: value } : r)),
    );
  };

  const handleSubmit = async (e: React.FormEvent) => {
    e.preventDefault();
    setLocalError(null);

    if (Math.abs(totalPercent - 100) > 0.01) {
      setLocalError(
        `Los porcentajes objetivo deben sumar 100% (actual: ${totalPercent.toFixed(2)}%).`,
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
    <Card>
      <div className="flex items-center justify-between mb-4">
        <div>
          <Title>Configurar Asignaciones Objetivo</Title>
          <Text>
            Define tus títulos actuales y el porcentaje objetivo por acción
            (suma = 100%).
          </Text>
        </div>
        <Text
          className={
            Math.abs(totalPercent - 100) < 0.01
              ? "text-emerald-600 font-semibold"
              : "text-amber-600 font-semibold"
          }
        >
          Total: {totalPercent.toFixed(0)}%
        </Text>
      </div>

      <form onSubmit={handleSubmit} className="space-y-3">
        <div className="grid grid-cols-1 md:grid-cols-2 lg:grid-cols-3 gap-3">
          {rows.map((r) => (
            <div
              key={r.symbol}
              className="border rounded-lg p-3 bg-slate-50 space-y-2"
            >
              <div className="font-semibold text-sm">
                {r.symbol}{" "}
                <span className="text-slate-500 font-normal">— {r.name}</span>
              </div>
              <div className="grid grid-cols-2 gap-2">
                <label className="text-xs text-slate-600">
                  Acciones (Shares)
                  <input
                    type="number"
                    step="any"
                    min="0"
                    value={r.shares}
                    onChange={(e) =>
                      updateRow(r.symbol, "shares", e.target.value)
                    }
                    className="mt-1 w-full rounded border px-2 py-1 text-sm bg-white"
                  />
                </label>
                <label className="text-xs text-slate-600">
                  Objetivo (%)
                  <input
                    type="number"
                    step="any"
                    min="0"
                    max="100"
                    value={r.percent}
                    onChange={(e) =>
                      updateRow(r.symbol, "percent", e.target.value)
                    }
                    className="mt-1 w-full rounded border px-2 py-1 text-sm bg-white"
                  />
                </label>
              </div>
            </div>
          ))}
        </div>

        {localError && <p className="text-sm text-red-600">{localError}</p>}

        <div className="flex gap-2 pt-2">
          <Button type="submit" disabled={busy}>
            Guardar Asignaciones
          </Button>
          {onCancel && (
            <Button
              type="button"
              variant="secondary"
              onClick={onCancel}
              disabled={busy}
            >
              Cancelar
            </Button>
          )}
        </div>
      </form>
    </Card>
  );
}
