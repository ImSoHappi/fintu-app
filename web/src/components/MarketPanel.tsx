import { Shuffle, TrendingDown, TrendingUp } from "lucide-react";
import { useState } from "react";
import {
  Area,
  AreaChart,
  CartesianGrid,
  ResponsiveContainer,
  Tooltip,
  XAxis,
  YAxis,
} from "recharts";
import type { Stock } from "../api/client";
import { formatMoney } from "../lib/cycles";

interface MarketPanelProps {
  stocks: Stock[];
  priceHistory: Record<string, { label: string; price: number }[]>;
  busy: boolean;
  onUpdatePrice: (symbol: string, price: string) => Promise<void>;
  onSimulateMarket: (
    updates: { symbol: string; price: string }[],
  ) => Promise<void>;
}

export function MarketPanel({
  stocks,
  priceHistory,
  busy,
  onUpdatePrice,
  onSimulateMarket,
}: MarketPanelProps) {
  const [selected, setSelected] = useState<string>(stocks[0]?.symbol ?? "META");
  const [drafts, setDrafts] = useState<Record<string, string>>({});

  const activeSymbol = stocks.some((s) => s.symbol === selected)
    ? selected
    : (stocks[0]?.symbol ?? "");
  const activeStock = stocks.find((s) => s.symbol === activeSymbol);
  const series = priceHistory[activeSymbol] ?? [];

  const getDraft = (s: Stock) => drafts[s.symbol] ?? Number(s.price).toFixed(2);

  const handleStep = (s: Stock, factor: number) => {
    const next = Math.max(0.01, Number(s.price) * factor).toFixed(2);
    setDrafts((prev) => ({ ...prev, [s.symbol]: next }));
    onUpdatePrice(s.symbol, next);
  };

  const handleRandomMarket = () => {
    const nextDrafts: Record<string, string> = {};
    const updates = stocks.map((s) => {
      // Random daily move between -12% and +12%
      const pctMove = Math.random() * 0.24 - 0.12;
      const nextPrice = Math.max(0.01, Number(s.price) * (1 + pctMove)).toFixed(
        2,
      );
      nextDrafts[s.symbol] = nextPrice;
      return { symbol: s.symbol, price: nextPrice };
    });
    setDrafts((prev) => ({ ...prev, ...nextDrafts }));
    onSimulateMarket(updates);
  };

  return (
    <section className="bg-white rounded-2xl border border-slate-200 shadow-xs p-6 space-y-5">
      <div className="flex flex-wrap items-center justify-between gap-3">
        <div>
          <h2 className="text-lg font-semibold text-slate-900">
            Mercado y Evolución de Precios
          </h2>
          <p className="text-sm text-slate-500">
            Edita precios manualmente o simula una jornada aleatoria para probar
            tus rebalanceos.
          </p>
        </div>
        <div className="flex items-center gap-2">
          {activeStock && (
            <div className="hidden sm:flex items-center gap-2 rounded-full bg-indigo-50 px-3 py-1.5 text-xs font-medium text-indigo-700">
              <span>{activeStock.symbol}</span>
              <span>·</span>
              <span>{formatMoney(activeStock.price)}</span>
            </div>
          )}
          <button
            type="button"
            disabled={busy || stocks.length === 0}
            onClick={handleRandomMarket}
            className="inline-flex items-center gap-1.5 rounded-xl bg-indigo-600 px-3.5 py-2 text-xs font-semibold text-white shadow-xs hover:bg-indigo-700 disabled:opacity-50 cursor-pointer"
          >
            <Shuffle className="w-3.5 h-3.5" />
            Simular jornada de mercado
          </button>
        </div>
      </div>

      <div className="grid grid-cols-1 lg:grid-cols-12 gap-6 items-start">
        <div className="lg:col-span-7 divide-y divide-slate-100 border border-slate-100 rounded-xl overflow-hidden">
          {stocks.map((s) => {
            const isSelected = s.symbol === activeSymbol;
            return (
              <div
                key={s.symbol}
                className={`p-3.5 flex flex-wrap items-center justify-between gap-3 transition-colors ${
                  isSelected
                    ? "bg-indigo-50/70 border-l-4 border-l-indigo-600"
                    : "bg-white hover:bg-slate-50"
                }`}
              >
                <button
                  type="button"
                  onClick={() => setSelected(s.symbol)}
                  className="min-w-32 text-left cursor-pointer"
                >
                  <div className="font-semibold text-slate-900 text-sm">
                    {s.symbol}
                  </div>
                  <div className="text-xs text-slate-500">{s.name}</div>
                </button>

                <div className="flex flex-wrap items-center gap-1.5">
                  <input
                    aria-label={`Precio ${s.symbol}`}
                    type="number"
                    step="0.01"
                    min="0.01"
                    value={getDraft(s)}
                    onChange={(e) =>
                      setDrafts((prev) => ({
                        ...prev,
                        [s.symbol]: e.target.value,
                      }))
                    }
                    className="w-24 rounded-lg border border-slate-200 px-2.5 py-1.5 text-sm font-medium text-slate-900 bg-white focus:outline-none focus:ring-2 focus:ring-indigo-500"
                  />
                  <button
                    type="button"
                    disabled={busy}
                    onClick={() => onUpdatePrice(s.symbol, getDraft(s))}
                    className="rounded-lg bg-slate-900 px-2.5 py-1.5 text-xs font-medium text-white hover:bg-slate-800 disabled:opacity-50"
                  >
                    Aplicar
                  </button>
                  <button
                    type="button"
                    disabled={busy}
                    onClick={() => handleStep(s, 0.95)}
                    className="inline-flex items-center gap-1 rounded-lg bg-rose-50 px-2 py-1.5 text-xs font-semibold text-rose-700 hover:bg-rose-100 disabled:opacity-50"
                  >
                    <TrendingDown className="w-3 h-3" />
                    -5%
                  </button>
                  <button
                    type="button"
                    disabled={busy}
                    onClick={() => handleStep(s, 1.05)}
                    className="inline-flex items-center gap-1 rounded-lg bg-emerald-50 px-2 py-1.5 text-xs font-semibold text-emerald-700 hover:bg-emerald-100 disabled:opacity-50"
                  >
                    <TrendingUp className="w-3 h-3" />
                    +5%
                  </button>
                  <button
                    type="button"
                    disabled={busy}
                    onClick={() => handleStep(s, 1.15)}
                    className="rounded-lg bg-indigo-50 px-2 py-1.5 text-xs font-semibold text-indigo-700 hover:bg-indigo-100 disabled:opacity-50"
                  >
                    +15%
                  </button>
                </div>
              </div>
            );
          })}
        </div>

        <div className="lg:col-span-5 rounded-xl border border-slate-100 bg-slate-50/70 p-4">
          <div className="flex items-center justify-between mb-3">
            <span className="text-xs font-semibold uppercase tracking-wider text-slate-500">
              Evolución de {activeSymbol}
            </span>
            <span className="text-xs text-slate-400">
              Tendencia simulada + en vivo
            </span>
          </div>
          <div className="h-56 w-full">
            <ResponsiveContainer width="100%" height="100%">
              <AreaChart data={series}>
                <defs>
                  <linearGradient id="fintuPrice" x1="0" y1="0" x2="0" y2="1">
                    <stop offset="5%" stopColor="#4f46e5" stopOpacity={0.28} />
                    <stop offset="95%" stopColor="#4f46e5" stopOpacity={0} />
                  </linearGradient>
                </defs>
                <CartesianGrid strokeDasharray="3 3" stroke="#e2e8f0" />
                <XAxis
                  dataKey="label"
                  tick={{ fontSize: 11, fill: "#64748b" }}
                />
                <YAxis
                  domain={["auto", "auto"]}
                  tick={{ fontSize: 11, fill: "#64748b" }}
                  tickFormatter={(v) => `$${v}`}
                  width={54}
                />
                <Tooltip
                  formatter={(v: number) => [formatMoney(v), "Precio"]}
                  contentStyle={{
                    borderRadius: "0.75rem",
                    border: "1px solid #e2e8f0",
                    fontSize: "12px",
                  }}
                />
                <Area
                  type="monotone"
                  dataKey="price"
                  stroke="#4f46e5"
                  strokeWidth={2.5}
                  fill="url(#fintuPrice)"
                />
              </AreaChart>
            </ResponsiveContainer>
          </div>
        </div>
      </div>
    </section>
  );
}
