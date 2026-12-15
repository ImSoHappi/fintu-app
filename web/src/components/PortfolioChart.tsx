import { Cell, Pie, PieChart, ResponsiveContainer, Tooltip } from "recharts";
import type { Allocation } from "../api/client";
import { formatMoney } from "../lib/cycles";

interface PortfolioChartProps {
  allocations: Allocation[];
  currentWeights: Record<string, string>;
  totalValue: string;
}

const PALETTE = ["#4f46e5", "#10b981", "#f59e0b", "#06b6d4", "#8b5cf6"];

export function PortfolioChart({
  allocations,
  currentWeights,
  totalValue,
}: PortfolioChartProps) {
  const totalNum = Number(totalValue);

  const items = allocations.map((a, idx) => {
    const actualPct = Number(
      (Number(currentWeights[a.stock.symbol] ?? 0) * 100).toFixed(1),
    );
    const targetPct = Number((Number(a.targetWeight) * 100).toFixed(1));
    const value = Number(a.shares) * Number(a.stock.price);
    const diff = Number((actualPct - targetPct).toFixed(1));
    return {
      symbol: a.stock.symbol,
      name: a.stock.name,
      color: PALETTE[idx % PALETTE.length],
      actualPct,
      targetPct,
      value,
      diff,
      chartValue: totalNum > 0 ? Number(value.toFixed(2)) : targetPct,
    };
  });

  return (
    <section className="bg-white rounded-2xl border border-slate-200 shadow-xs p-6">
      <div className="mb-4">
        <h2 className="text-base font-semibold text-slate-900">
          Seguimiento de Portafolio
        </h2>
        <p className="text-xs text-slate-500">
          Composición actual en dólares y distancia frente a tu meta por acción.
        </p>
      </div>

      <div className="grid grid-cols-1 md:grid-cols-12 gap-6 items-center">
        <div className="md:col-span-5 relative h-52 flex items-center justify-center">
          <ResponsiveContainer width="100%" height="100%">
            <PieChart>
              <Pie
                data={items}
                dataKey="chartValue"
                nameKey="symbol"
                innerRadius={58}
                outerRadius={84}
                paddingAngle={3}
                strokeWidth={0}
              >
                {items.map((item) => (
                  <Cell key={item.symbol} fill={item.color} />
                ))}
              </Pie>
              <Tooltip
                formatter={(v: number) =>
                  totalNum > 0 ? formatMoney(v) : `${v}% meta`
                }
                contentStyle={{
                  borderRadius: "0.75rem",
                  border: "1px solid #e2e8f0",
                  fontSize: "12px",
                }}
              />
            </PieChart>
          </ResponsiveContainer>
          <div className="absolute inset-0 flex flex-col items-center justify-center pointer-events-none">
            <span className="text-[11px] font-medium text-slate-400 uppercase">
              {totalNum > 0 ? "Invertido" : "Meta"}
            </span>
            <span className="text-sm font-bold text-slate-900">
              {totalNum > 0 ? formatMoney(totalValue) : "100%"}
            </span>
          </div>
        </div>

        <div className="md:col-span-7 space-y-4">
          {items.map((item) => {
            const onTarget = Math.abs(item.diff) < 0.5;
            const statusText =
              totalNum === 0
                ? "Sin saldo invertido"
                : onTarget
                  ? "En meta"
                  : item.diff > 0
                    ? `+${item.diff}% sobre meta`
                    : `${item.diff}% bajo meta`;
            const statusClass =
              totalNum === 0
                ? "bg-slate-100 text-slate-500"
                : onTarget
                  ? "bg-emerald-50 text-emerald-700"
                  : item.diff > 0
                    ? "bg-amber-50 text-amber-700"
                    : "bg-indigo-50 text-indigo-700";

            return (
              <div key={item.symbol} className="space-y-1.5">
                <div className="flex flex-wrap items-center justify-between gap-2 text-sm">
                  <div className="flex items-center gap-2">
                    <span
                      className="h-2.5 w-2.5 rounded-full shrink-0"
                      style={{ backgroundColor: item.color }}
                    />
                    <span className="font-semibold text-slate-900">
                      {item.symbol}
                    </span>
                    <span className="text-xs text-slate-500">
                      {formatMoney(item.value)}
                    </span>
                  </div>
                  <div className="flex items-center gap-2">
                    <span
                      className={`rounded-full px-2 py-0.5 text-[11px] font-semibold ${statusClass}`}
                    >
                      {statusText}
                    </span>
                    <span className="text-xs font-semibold text-slate-700">
                      {item.actualPct}% / {item.targetPct}%
                    </span>
                  </div>
                </div>
                <div className="relative h-2.5 w-full rounded-full bg-slate-100">
                  <div
                    className="h-full rounded-full transition-all"
                    style={{
                      width: `${Math.min(100, item.actualPct)}%`,
                      backgroundColor: item.color,
                    }}
                  />
                  <div
                    title={`Meta: ${item.targetPct}%`}
                    className="absolute top-0 bottom-0 w-0.5 bg-slate-900/70"
                    style={{ left: `${Math.min(100, item.targetPct)}%` }}
                  />
                </div>
              </div>
            );
          })}
        </div>
      </div>
    </section>
  );
}
