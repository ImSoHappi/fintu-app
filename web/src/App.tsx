import {
  Activity,
  BarChart3,
  Layers,
  PieChart,
  TrendingUp,
  Wallet,
} from "lucide-react";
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
type TabKey = "overview" | "market" | "allocations";

function seedSeries(price: number) {
  const factors = [0.94, 0.96, 0.95, 0.98, 0.99, 1.0];
  const labels = ["D-5", "D-4", "D-3", "D-2", "Ayer", "Hoy"];
  return labels.map((label, idx) => ({
    label,
    price: Number((price * factors[idx]).toFixed(2)),
  }));
}

export default function App() {
  const [tab, setTab] = useState<TabKey>("overview");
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
      <main className="max-w-5xl mx-auto p-8">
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
  const { enabled: smartEnabled, frequency } = summary.portfolio.smartConfig;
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
      setTab("overview");
    });

  const handleToggleSmart = (enabled: boolean) =>
    runAction(async () => {
      await updateSmartConfig(PORTFOLIO_ID, enabled, frequency);
      await loadAll(frequency);
    });

  const handleFrequencyChange = (nextFreq: Frequency) =>
    runAction(async () => {
      await updateSmartConfig(PORTFOLIO_ID, smartEnabled, nextFreq);
      await loadAll(nextFreq);
    });

  const handleExecute = (mode: "full" | "smart") =>
    runAction(async () => {
      await executeRebalance(PORTFOLIO_ID, mode, cycles);
      await loadAll(frequency);
    });

  const tabs: { key: TabKey; label: string; icon: typeof BarChart3 }[] = [
    { key: "overview", label: "Resumen y Rebalanceo", icon: BarChart3 },
    { key: "market", label: "Mercado", icon: Activity },
    { key: "allocations", label: "Asignación Objetivo", icon: PieChart },
  ];

  return (
    <div className="min-h-screen bg-slate-50 text-slate-900">
      <nav className="bg-white border-b border-slate-200">
        <div className="max-w-5xl mx-auto px-6 py-4 flex items-center justify-between">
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

      <main className="max-w-5xl mx-auto px-6 py-6 space-y-6">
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

        <div
          role="tablist"
          aria-label="Secciones de Fintu"
          className="inline-flex flex-wrap gap-1 rounded-xl bg-slate-200/70 p-1"
        >
          {tabs.map((t) => {
            const Icon = t.icon;
            const active = tab === t.key;
            return (
              <button
                key={t.key}
                type="button"
                role="tab"
                aria-selected={active}
                onClick={() => setTab(t.key)}
                className={`inline-flex items-center gap-2 rounded-lg px-4 py-2 text-sm font-medium transition-colors cursor-pointer ${
                  active
                    ? "bg-white text-indigo-700 shadow-xs"
                    : "text-slate-600 hover:text-slate-900"
                }`}
              >
                <Icon className="w-4 h-4" />
                {t.label}
              </button>
            );
          })}
        </div>

        {tab === "overview" && (
          <div className="space-y-6">
            {allocations.length === 0 ? (
              <div className="bg-white rounded-2xl border border-indigo-200 p-6 flex flex-wrap items-center justify-between gap-4">
                <div>
                  <h2 className="text-base font-semibold text-slate-900">
                    Tu portafolio aún no tiene asignaciones
                  </h2>
                  <p className="text-sm text-slate-500">
                    Configura tus acciones y porcentajes objetivo para comenzar
                    a rebalancear.
                  </p>
                </div>
                <button
                  type="button"
                  onClick={() => setTab("allocations")}
                  className="rounded-xl bg-indigo-600 px-4 py-2.5 text-sm font-semibold text-white hover:bg-indigo-700"
                >
                  Configurar Asignaciones
                </button>
              </div>
            ) : (
              <section className="bg-white rounded-2xl border border-slate-200 shadow-xs p-6">
                <h2 className="text-base font-semibold text-slate-900">
                  Distribución Actual vs. Objetivo (%)
                </h2>
                <p className="text-xs text-slate-500 mb-4">
                  Peso real de tus posiciones frente a la meta configurada.
                </p>
                <div className="h-64 w-full">
                  <ResponsiveContainer width="100%" height="100%">
                    <BarChart data={chartData}>
                      <CartesianGrid strokeDasharray="3 3" stroke="#e2e8f0" />
                      <XAxis
                        dataKey="Acción"
                        tick={{ fontSize: 12, fill: "#475569" }}
                      />
                      <YAxis
                        tick={{ fontSize: 12, fill: "#475569" }}
                        unit="%"
                      />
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
              </section>
            )}

            <RebalancePanels
              smartEnabled={smartEnabled}
              frequency={frequency}
              remainingCycles={cycles}
              walletBalance={summary.portfolio.walletBalance}
              fullPreview={summary.fullPreview ?? []}
              smartPreview={summary.smartPreview ?? []}
              busy={busy}
              onToggleSmart={handleToggleSmart}
              onFrequencyChange={handleFrequencyChange}
              onExecute={handleExecute}
            />

            <section className="bg-white rounded-2xl border border-slate-200 shadow-xs p-6">
              <h2 className="text-base font-semibold text-slate-900 mb-2">
                Actividad Reciente
              </h2>
              {logs.length === 0 ? (
                <p className="text-sm text-slate-400">
                  Sin eventos registrados.
                </p>
              ) : (
                <ul className="divide-y divide-slate-100 text-sm">
                  {logs.slice(0, 6).map((l) => (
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
          </div>
        )}

        {tab === "market" && (
          <MarketPanel
            stocks={stocks}
            priceHistory={priceHistory}
            busy={busy}
            onUpdatePrice={handlePriceUpdate}
          />
        )}

        {tab === "allocations" && (
          <div className="bg-white rounded-2xl border border-slate-200 shadow-xs p-6 max-w-2xl">
            <AllocationSetup
              stocks={stocks}
              currentAllocations={allocations}
              busy={busy}
              onSave={handleSaveAllocations}
            />
          </div>
        )}
      </main>
    </div>
  );
}
