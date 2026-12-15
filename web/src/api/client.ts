export type Frequency = "weekly" | "biweekly" | "monthly";
export type OrderAction = "BUY" | "SELL" | "HOLD";

export interface Stock {
  id: number;
  symbol: string;
  name: string;
  price: string;
}

export interface Allocation {
  stock: Stock;
  shares: string;
  targetWeight: string;
}

export interface Order {
  symbol: string;
  action: OrderAction;
  amount: string;
  shares: string;
}

export interface ActivityLog {
  id: number;
  portfolioId: number;
  actionType: string;
  summary: string;
  createdAt: string;
}

export interface PortfolioSummary {
  portfolio: {
    id: number;
    name: string;
    walletBalance: string;
    allocations: Allocation[] | null;
    smartConfig: { enabled: boolean; frequency: Frequency };
  };
  totalValue: string;
  currentWeights: Record<string, string>;
  maxDrift: string;
  fullPreview: Order[] | null;
  smartPreview: Order[] | null;
}

export interface AllocationInput {
  symbol: string;
  shares: string;
  targetWeight: string;
}

const API_BASE = import.meta.env.VITE_API_URL ?? "http://localhost:8080";

async function request<T>(path: string, init?: RequestInit): Promise<T> {
  const res = await fetch(`${API_BASE}${path}`, {
    headers: { "Content-Type": "application/json" },
    ...init,
  });
  const data = await res.json();
  if (!res.ok) {
    throw new Error(data?.error ?? `HTTP ${res.status}`);
  }
  return data as T;
}

export async function getStocks(): Promise<Stock[]> {
  const data = await request<{ stocks: Stock[] }>("/api/stocks");
  return data.stocks ?? [];
}

export function updateStockPrice(
  symbol: string,
  price: string,
): Promise<Stock> {
  return request<Stock>(`/api/stocks/${symbol}`, {
    method: "PATCH",
    body: JSON.stringify({ price }),
  });
}

export function getPortfolio(
  id: number,
  remainingCycles: number,
): Promise<PortfolioSummary> {
  return request<PortfolioSummary>(
    `/api/portfolios/${id}?remainingCycles=${remainingCycles}`,
  );
}

export function updateWallet(
  id: number,
  walletBalance: string,
): Promise<PortfolioSummary> {
  return request<PortfolioSummary>(`/api/portfolios/${id}`, {
    method: "PATCH",
    body: JSON.stringify({ walletBalance }),
  });
}

export function setAllocations(
  id: number,
  allocations: AllocationInput[],
): Promise<PortfolioSummary> {
  return request<PortfolioSummary>(`/api/portfolios/${id}/allocations`, {
    method: "PUT",
    body: JSON.stringify({ allocations }),
  });
}

export function updateSmartConfig(
  id: number,
  enabled: boolean,
  frequency: Frequency,
): Promise<PortfolioSummary> {
  return request<PortfolioSummary>(`/api/portfolios/${id}/smart-config`, {
    method: "PUT",
    body: JSON.stringify({ enabled, frequency }),
  });
}

export function executeRebalance(
  id: number,
  mode: "full" | "smart",
  remainingCycles: number,
): Promise<{ orders: Order[]; portfolio: PortfolioSummary }> {
  return request(`/api/portfolios/${id}/rebalances`, {
    method: "POST",
    body: JSON.stringify({ mode, remainingCycles }),
  });
}

export async function getActivityLogs(id: number): Promise<ActivityLog[]> {
  const data = await request<{ logs: ActivityLog[] }>(
    `/api/portfolios/${id}/activity-logs?limit=10`,
  );
  return data.logs ?? [];
}
