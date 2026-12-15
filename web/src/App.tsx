import { BarChart, Button, Card, Metric, Text, Title } from "@tremor/react";
import { useCallback, useEffect, useState } from "react";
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
import { RebalancePanels } from "./components/RebalancePanels";
import {
  formatMoney,
  formatPercent,
  remainingCyclesInMonth,
} from "./lib/cycles";

const PORTFOLIO_ID = 1;

export default function App() {
  const [stocks, setStocks] = useState<Stock[]>([]);
  const [summary, setSummary] = useState<PortfolioSummary | null>(null);
  const [logs, setLogs] = useState<ActivityLog[]>([]);
  const [walletInput, setWalletInput] = useState("0");
  const [priceEdits, setPriceEdits] = useState<Record<string, string>>({});
  const [showSetup, setShowSetup] = useState(false);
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

    const edits: Record<string, string> = {};
    for (const a of finalSummary.portfolio.allocations ?? []) {
      edits[a.stock.symbol] = Number(a.stock.price).toFixed(2);
    }
    setPriceEdits(edits);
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
      <main className="max-w-6xl mx-auto p-6">
        <Title>Fintu</Title>
        <Text>{error ? `Error: ${error}` : "Cargando portafolio..."}</Text>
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

  const handlePriceStep = (
    symbol: string,
    currentPrice: string,
    factor: number,
  ) =>
    runAction(async () => {
      const next = (Number(currentPrice) * factor).toFixed(2);
      await updateStockPrice(symbol, next);
      await loadAll(frequency);
    });

  const handlePriceSave = (symbol: string) =>
    runAction(async () => {
      await updateStockPrice(symbol, priceEdits[symbol] ?? "0");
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
      setShowSetup(false);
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
    <main className="max-w-6xl mx-auto p-6 space-y-6">
      <header className="flex flex-wrap items-center justify-between gap-4">
        <div>
          <h1 className="text-2xl font-bold tracking-tight text-slate-900">
            Fintu
          </h1>
          <Text>Gestión de Portafolio y Rebalanceo Smart</Text>
        </div>
        <Button
          variant="secondary"
          onClick={() => setShowSetup((v) => !v)}
          disabled={busy}
        >
          {showSetup ? "Ocultar Configuración" : "Configurar Asignaciones"}
        </Button>
      </header>

      {error && (
        <div className="rounded-lg border border-red-200 bg-red-50 p-3 text-sm text-red-700">
          {error}
        </div>
      )}

      <section className="grid grid-cols-1 md:grid-cols-3 gap-4">
        <Card>
          <Text>Valor Total del Portafolio</Text>
          <Metric>{formatMoney(summary.totalValue)}</Metric>
        </Card>
        <Card>
          <Text>Desvío Máximo</Text>
          <Metric>{formatPercent(summary.maxDrift)}</Metric>
        </Card>
        <Card>
          <Text>Billetera Disponible</Text>
          <form
            onSubmit={handleWalletSave}
            className="flex items-center gap-2 mt-2"
          >
            <input
              aria-label="Saldo Billetera"
              type="number"
              step="0.01"
              min="0"
              value={walletInput}
              onChange={(e) => setWalletInput(e.target.value)}
              className="w-full rounded border px-2 py-1 text-lg font-semibold bg-white"
            />
            <Button type="submit" size="xs" disabled={busy}>
              Guardar
            </Button>
          </form>
        </Card>
      </section>

      {(allocations.length === 0 || showSetup) && (
        <AllocationSetup
          stocks={stocks}
          currentAllocations={allocations}
          busy={busy}
          onSave={handleSaveAllocations}
          onCancel={
            allocations.length > 0 ? () => setShowSetup(false) : undefined
          }
        />
      )}

      {allocations.length > 0 && (
        <>
          <Card>
            <Title>Distribución Actual vs. Objetivo (%)</Title>
            <BarChart
              className="mt-4 h-64"
              data={chartData}
              index="Acción"
              categories={["Actual (%)", "Objetivo (%)"]}
              colors={["blue", "emerald"]}
              yAxisWidth={48}
            />
          </Card>

          <Card>
            <Title>Posiciones y Simulación de Precios</Title>
            <div className="overflow-x-auto mt-3">
              <table className="w-full text-sm text-left">
                <thead className="border-b text-slate-500">
                  <tr>
                    <th className="py-2 pr-4">Acción</th>
                    <th className="py-2 pr-4">Shares</th>
                    <th className="py-2 pr-4">Precio Actual (USD)</th>
                    <th className="py-2 pr-4">Actual %</th>
                    <th className="py-2">Objetivo %</th>
                  </tr>
                </thead>
                <tbody className="divide-y divide-slate-100">
                  {allocations.map((a) => {
                    const sym = a.stock.symbol;
                    return (
                      <tr key={sym}>
                        <td className="py-3 pr-4 font-semibold">{sym}</td>
                        <td className="py-3 pr-4">
                          {Number(a.shares).toFixed(4)}
                        </td>
                        <td className="py-3 pr-4">
                          <div className="flex flex-wrap items-center gap-1.5">
                            <input
                              aria-label={`Precio ${sym}`}
                              type="number"
                              step="0.01"
                              min="0.01"
                              value={priceEdits[sym] ?? ""}
                              onChange={(e) =>
                                setPriceEdits((prev) => ({
                                  ...prev,
                                  [sym]: e.target.value,
                                }))
                              }
                              className="w-24 rounded border px-2 py-1 text-sm bg-white"
                            />
                            <Button
                              size="xs"
                              variant="secondary"
                              onClick={() => handlePriceSave(sym)}
                              disabled={busy}
                            >
                              Aplicar
                            </Button>
                            <Button
                              size="xs"
                              variant="light"
                              onClick={() =>
                                handlePriceStep(sym, a.stock.price, 0.95)
                              }
                              disabled={busy}
                            >
                              -5%
                            </Button>
                            <Button
                              size="xs"
                              variant="light"
                              onClick={() =>
                                handlePriceStep(sym, a.stock.price, 1.05)
                              }
                              disabled={busy}
                            >
                              +5%
                            </Button>
                            <Button
                              size="xs"
                              variant="light"
                              onClick={() =>
                                handlePriceStep(sym, a.stock.price, 1.15)
                              }
                              disabled={busy}
                            >
                              +15%
                            </Button>
                          </div>
                        </td>
                        <td className="py-3 pr-4">
                          {formatPercent(summary.currentWeights[sym] ?? "0")}
                        </td>
                        <td className="py-3">
                          {formatPercent(a.targetWeight)}
                        </td>
                      </tr>
                    );
                  })}
                </tbody>
              </table>
            </div>
          </Card>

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
        </>
      )}

      <Card>
        <Title>Actividad Reciente</Title>
        {logs.length === 0 ? (
          <Text className="mt-2">Sin eventos registrados.</Text>
        ) : (
          <ul className="divide-y divide-slate-100 mt-2 text-sm">
            {logs.map((l) => (
              <li
                key={l.id}
                className="py-2 flex items-center justify-between gap-4"
              >
                <span>{l.summary}</span>
                <span className="text-xs text-slate-400 shrink-0">
                  {l.actionType}
                </span>
              </li>
            ))}
          </ul>
        )}
      </Card>
    </main>
  );
}
