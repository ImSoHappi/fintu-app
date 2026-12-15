import { fireEvent, render, screen, waitFor } from "@testing-library/react";
import { beforeEach, describe, expect, it, vi } from "vitest";
import App from "./App";
import * as client from "./api/client";

vi.mock("./api/client");

const mockSummary: client.PortfolioSummary = {
  portfolio: {
    id: 1,
    name: "Mi Portafolio",
    walletBalance: "1000.00",
    smartConfig: { enabled: true, frequency: "weekly" },
    allocations: [
      {
        stock: {
          id: 1,
          symbol: "META",
          name: "Meta Platforms",
          price: "250.000000",
        },
        shares: "20.000000",
        targetWeight: "0.4000",
      },
      {
        stock: {
          id: 2,
          symbol: "AAPL",
          name: "Apple Inc.",
          price: "200.000000",
        },
        shares: "25.000000",
        targetWeight: "0.6000",
      },
    ],
  },
  totalValue: "10000.00",
  currentWeights: { META: "0.5000", AAPL: "0.5000" },
  maxDrift: "0.1000",
  fullPreview: [
    { symbol: "META", action: "SELL", amount: "1000.00", shares: "4.000000" },
    { symbol: "AAPL", action: "BUY", amount: "1000.00", shares: "5.000000" },
  ],
  smartPreview: [
    { symbol: "META", action: "HOLD", amount: "0.00", shares: "0.000000" },
    { symbol: "AAPL", action: "BUY", amount: "250.00", shares: "1.250000" },
  ],
};

describe("App dashboard", () => {
  beforeEach(() => {
    vi.resetAllMocks();
    vi.mocked(client.getStocks).mockResolvedValue([
      { id: 1, symbol: "META", name: "Meta Platforms", price: "250.000000" },
      { id: 2, symbol: "AAPL", name: "Apple Inc.", price: "200.000000" },
    ]);
    vi.mocked(client.getPortfolio).mockResolvedValue(mockSummary);
    vi.mocked(client.getActivityLogs).mockResolvedValue([]);
    vi.mocked(client.updateStockPrice).mockResolvedValue({
      id: 1,
      symbol: "META",
      name: "Meta Platforms",
      price: "287.500000",
    });
    vi.mocked(client.updateSmartConfig).mockResolvedValue(mockSummary);
    vi.mocked(client.executeRebalance).mockResolvedValue({
      orders: [],
      portfolio: mockSummary,
    });
  });

  it("switches tabs, toggles Smart Rebalance, simulates market prices, and executes rebalances", async () => {
    render(<App />);

    const totals = await screen.findAllByText("$10,000.00");
    expect(totals.length).toBeGreaterThanOrEqual(1);

    fireEvent.click(
      screen.getByRole("switch", { name: "Activar Rebalanceo Smart" }),
    );
    await waitFor(() => {
      expect(client.updateSmartConfig).toHaveBeenCalledWith(1, false, "weekly");
    });

    fireEvent.click(
      screen.getByRole("button", { name: "Ejecutar Rebalanceo" }),
    );
    await waitFor(() => {
      expect(client.executeRebalance).toHaveBeenCalledWith(
        1,
        "full",
        expect.any(Number),
      );
    });

    fireEvent.click(screen.getByRole("button", { name: /Simular ciclo/i }));
    await waitFor(() => {
      expect(client.executeRebalance).toHaveBeenCalledWith(
        1,
        "smart",
        expect.any(Number),
      );
    });

    // Switch to Market tab and test both +15% and random market simulation
    fireEvent.click(screen.getByRole("tab", { name: "Mercado" }));
    const plus15Buttons = await screen.findAllByRole("button", {
      name: "+15%",
    });
    fireEvent.click(plus15Buttons[0]);
    await waitFor(() => {
      expect(client.updateStockPrice).toHaveBeenCalledWith("META", "287.50");
    });

    vi.mocked(client.updateStockPrice).mockClear();
    fireEvent.click(
      screen.getByRole("button", { name: "Simular jornada de mercado" }),
    );
    await waitFor(() => {
      expect(client.updateStockPrice).toHaveBeenCalledTimes(2);
    });
  });
});
