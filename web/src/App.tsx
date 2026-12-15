import { Layers, TrendingUp, Wallet } from "lucide-react";
import { useCallback, useEffect, useState } from "react";
import {
  Bar,
  BarChart,
  CartesianGrid,
  Legend,
  ResponsiveContainer,
  Tooltip,
  XAxis,
  YAxis,
} from "recharts";
import {
  type ActivityLog,
  type AllocationInput,
  type Frequency,
  type PortfolioSummary,
  type Stock,
  executeRebalance,
  getActivityLogs,
  getPortfolio,
  getStocks,
  setAllocations,
  updateSmartConfig,
  updateStockPrice,
  updateWallet,
} from "./api/client";
import { AllocationSetup } from "./components/AllocationSetup";
import { MarketPanel } from "./components/MarketPanel";
import { RebalancePanels } from "./components/RebalancePanels";
import { formatMoney, remainingCyclesInMonth } from "./lib/cycles";

const PORTFOLIO_ID = 1;

function seedSeries(price: number) {
  const factors = [0.94, 0.96, 0.95, 0.98, 0.99, 1.0];
  const labels = ["D-5", "D-4", "D-3", "D-2", "Ayer", "Hoy"];
  return labels.map((label, idx) => ({
    label,
    price: Number((price * factors[idx]).toFixed(2)),
  }));
}

export default function App() {
  const [stocks, setStocks] = useState<Stock[]>([]);
  const [summary, setSummary] = useState<PortfolioSummary | null>(null);
  const [logs, setLogs] = useState<ActivityLog[]>([]);
  const [walletInput, setWalletInput] = useState("0");
  const [priceHistory, setPriceHistory] = useState<
    Record<string, { label: string; price: number }[]>
  >({});
  const [busy, setBusy] = useState(false);
  const [error, setError] = useState<string | null>(null);

  const loadAll = useCallback(async (freqOverride?: Frequency) => {
    setError(null);
    const catalog = await getStocks();
    const initialCycles = remainingCyclesInMonth(freqOverride ?? "weekly");
    const portfolioData = await getPortfolio(PORTFOLIO_ID, initialCycles);
    const freq = portfolioData.portfolio.smartConfig.frequency;
    const exactCycles = remainingCyclesInMonth(freq);

    const finalSummary =
      exactCycles === initialCycles
        ? portfolioData
        : await getPortfolio(PORTFOLIO_ID, exactCycles);

    const recentLogs = await getActivityLogs(PORTFOLIO_ID);

    setStocks(catalog);
    setSummary(finalSummary);
    setLogs(recentLogs);
    setWalletInput(finalSummary.portfolio.walletBalance);

    setPriceHistory((prev) => {
      const next = { ...prev };
      for (const s of catalog) {
        const current = Number(s.price);
        if (!next[s.symbol]) {
          next[s.symbol] = seedSeries(current);
        } else {
          const last = next[s.symbol][next[s.symbol].length - 1];
          if (last && last.price !== current) {
            next[s.symbol] = [
              ...next[s.symbol].slice(-9),
              { label: "Sim", price: current },
            ];
          }
        }
      }
      return next;
    });
  }, []);

  useEffect(() => {
    loadAll().catch((err: Error) => setError(err.message));
  }, [loadAll]);

  const runAction = async (fn: () => Promise<void>) => {
    setBusy(true);
    setError(null);
    try {
      await fn();
    } catch (err) {
      setError(err instanceof Error ? err.message : "Error inesperado");
    } finally {
      setBusy(false);
    }
  };

  if (!summary) {
    return (
      <main className="max-w-6xl mx-auto p-8">
        <div className="bg-white rounded-2xl border border-slate-200 p-6">
          <h1 className="text-xl font-bold text-slate-900">Fintu</h1>
          <p className="text-sm text-slate-500 mt-1">
            {error ? `Error: ${error}` : "Cargando portafolio..."}
          </p>
        </div>
      </main>
    );
  }

  const allocations = summary.portfolio.allocations ?? [];
  const frequency = summary.portfolio.smartConfig.frequency;
  const cycles = remainingCyclesInMonth(frequency);

  const chartData = allocations.map((a) => ({
    Acción: a.stock.symbol,
    "Actual (%)": Number(
      (Number(summary.currentWeights[a.stock.symbol] ?? 0) * 100).toFixed(2),
    ),
    "Objetivo (%)": Number((Number(a.targetWeight) * 100).toFixed(2)),
  }));

  const handlePriceUpdate = (symbol: string, price: string) =>
    runAction(async () => {
      await updateStockPrice(symbol, price);
      await loadAll(frequency);
    });

  const handleWalletSave = (e: React.FormEvent) => {
    e.preventDefault();
    runAction(async () => {
      await updateWallet(PORTFOLIO_ID, walletInput);
      await loadAll(frequency);
    });
  };

  const handleSaveAllocations = (items: AllocationInput[]) =>
    runAction(async () => {
      await setAllocations(PORTFOLIO_ID, items);
      await loadAll(frequency);
    });

  const handleFrequencyChange = (nextFreq: Frequency) =>
    runAction(async () => {
      await updateSmartConfig(PORTFOLIO_ID, nextFreq);
      await loadAll(nextFreq);
    });

  const handleExecute = (mode: "full" | "smart") =>
    runAction(async () => {
      await executeRebalance(PORTFOLIO_ID, mode, cycles);
      await loadAll(frequency);
    });

  return (
    <div className="min-h-screen bg-slate-50 text-slate-900">
      <nav className="bg-white border-b border-slate-200">
        <div className="max-w-6xl mx-auto px-6 py-4 flex items-center justify-between">
          <div className="flex items-center gap-3">
            <div className="h-9 w-9 rounded-xl bg-gradient-to-br from-indigo-600 to-emerald-500 flex items-center justify-center text-white shadow-xs">
              <Layers className="w-5 h-5" />
            </div>
            <div>
              <h1 className="text-xl font-bold tracking-tight text-slate-900">
                Fintu
              </h1>
              <p className="text-xs text-slate-500">
                Gestión de Portafolio y Rebalanceo Smart
              </p>
            </div>
          </div>
          <span className="hidden sm:inline-flex rounded-full bg-slate-100 px-3 py-1 text-xs font-medium text-slate-600">
            {summary.portfolio.name}
          </span>
        </div>
      </nav>

      <main className="max-w-6xl mx-auto px-6 py-6 space-y-6">
        {error && (
          <div className="rounded-xl border border-rose-200 bg-rose-50 px-4 py-3 text-sm font-medium text-rose-700">
            {error}
          </div>
        )}

        <section className="grid grid-cols-1 md:grid-cols-2 gap-4">
          <div className="bg-white rounded-2xl border border-slate-200 shadow-xs p-5 flex items-center justify-between">
            <div>
              <p className="text-xs font-semibold uppercase tracking-wider text-slate-500">
                Valor Total del Portafolio
              </p>
              <p className="text-3xl font-bold text-slate-900 mt-1">
                {formatMoney(summary.totalValue)}
              </p>
            </div>
            <div className="p-3 rounded-xl bg-indigo-50 text-indigo-600">
              <TrendingUp className="w-6 h-6" />
            </div>
          </div>

          <div className="bg-white rounded-2xl border border-slate-200 shadow-xs p-5">
            <div className="flex items-center justify-between mb-2">
              <p className="text-xs font-semibold uppercase tracking-wider text-slate-500">
                Billetera Disponible
              </p>
              <Wallet className="w-4 h-4 text-emerald-600" />
            </div>
            <form
              onSubmit={handleWalletSave}
              className="flex items-center gap-2"
            >
              <input
                aria-label="Saldo Billetera"
                type="number"
                step="0.01"
                min="0"
                value={walletInput}
                onChange={(e) => setWalletInput(e.target.value)}
                className="w-full rounded-xl border border-slate-200 px-3 py-2 text-xl font-bold text-slate-900 bg-slate-50 focus:bg-white focus:outline-none focus:ring-2 focus:ring-emerald-500"
              />
              <button
                type="submit"
                disabled={busy}
                className="rounded-xl bg-emerald-600 px-4 py-2.5 text-sm font-semibold text-white hover:bg-emerald-700 disabled:opacity-50 shrink-0"
              >
                Actualizar
              </button>
            </form>
          </div>
        </section>

        <MarketPanel
          stocks={stocks}
          priceHistory={priceHistory}
          busy={busy}
          onUpdatePrice={handlePriceUpdate}
        />

        <section className="grid grid-cols-1 lg:grid-cols-12 gap-6">
          <div className="lg:col-span-6 bg-white rounded-2xl border border-slate-200 shadow-xs p-6">
            <AllocationSetup
              stocks={stocks}
              currentAllocations={allocations}
              busy={busy}
              onSave={handleSaveAllocations}
            />
          </div>

          <div className="lg:col-span-6 bg-white rounded-2xl border border-slate-200 shadow-xs p-6 flex flex-col">
            <h3 className="text-base font-semibold text-slate-900">
              Distribución Actual vs. Objetivo (%)
            </h3>
            <p className="text-xs text-slate-500 mb-4">
              Compara el peso real de tus posiciones contra tu estrategia.
            </p>
            {allocations.length === 0 ? (
              <div className="flex-1 flex items-center justify-center rounded-xl border border-dashed border-slate-200 bg-slate-50 p-6 text-center text-sm text-slate-400">
                Configura y guarda tus asignaciones a la izquierda para ver el
                gráfico comparativo.
              </div>
            ) : (
              <div className="h-72 w-full">
                <ResponsiveContainer width="100%" height="100%">
                  <BarChart data={chartData}>
                    <CartesianGrid strokeDasharray="3 3" stroke="#e2e8f0" />
                    <XAxis
                      dataKey="Acción"
                      tick={{ fontSize: 12, fill: "#475569" }}
                    />
                    <YAxis tick={{ fontSize: 12, fill: "#475569" }} unit="%" />
                    <Tooltip
                      formatter={(v: number) => `${v}%`}
                      contentStyle={{
                        borderRadius: "0.75rem",
                        border: "1px solid #e2e8f0",
                        fontSize: "12px",
                      }}
                    />
                    <Legend />
                    <Bar
                      dataKey="Actual (%)"
                      fill="#4f46e5"
                      radius={[6, 6, 0, 0]}
                    />
                    <Bar
                      dataKey="Objetivo (%)"
                      fill="#10b981"
                      radius={[6, 6, 0, 0]}
                    />
                  </BarChart>
                </ResponsiveContainer>
              </div>
            )}
          </div>
        </section>

        <RebalancePanels
          frequency={frequency}
          remainingCycles={cycles}
          walletBalance={summary.portfolio.walletBalance}
          fullPreview={summary.fullPreview ?? []}
          smartPreview={summary.smartPreview ?? []}
          busy={busy}
          onFrequencyChange={handleFrequencyChange}
          onExecute={handleExecute}
        />

        <section className="bg-white rounded-2xl border border-slate-200 shadow-xs p-6">
          <h2 className="text-base font-semibold text-slate-900 mb-2">
            Actividad Reciente
          </h2>
          {logs.length === 0 ? (
            <p className="text-sm text-slate-400">Sin eventos registrados.</p>
          ) : (
            <ul className="divide-y divide-slate-100 text-sm">
              {logs.map((l) => (
                <li
                  key={l.id}
                  className="py-2.5 flex items-center justify-between gap-4"
                >
                  <span className="text-slate-700">{l.summary}</span>
                  <span className="rounded-md bg-slate-100 px-2 py-0.5 text-xs font-medium text-slate-600 shrink-0">
                    {l.actionType}
                  </span>
                </li>
              ))}
            </ul>
          )}
        </section>
      </main>
    </div>
  );
}
