import type { Frequency } from "../api/client";

/**
 * Computes how many execution cycles remain in the current month
 * based on the user's Smart Rebalance schedule.
 */
export function remainingCyclesInMonth(
  frequency: Frequency,
  now = new Date(),
): number {
  if (frequency === "monthly") return 1;

  const year = now.getFullYear();
  const month = now.getMonth();
  const lastDay = new Date(year, month + 1, 0).getDate();

  if (frequency === "biweekly") {
    const remainingDays = lastDay - now.getDate() + 1;
    return Math.max(1, Math.ceil(remainingDays / 14));
  }

  // weekly: count Mondays from today through the end of the month
  let mondays = 0;
  for (let day = now.getDate(); day <= lastDay; day++) {
    if (new Date(year, month, day).getDay() === 1) {
      mondays++;
    }
  }
  return Math.max(1, mondays);
}

export function formatMoney(value: string | number): string {
  const num = Number(value);
  return Number.isFinite(num)
    ? num.toLocaleString("en-US", { style: "currency", currency: "USD" })
    : "$0.00";
}

export function formatPercent(weight: string | number): string {
  const num = Number(weight) * 100;
  return Number.isFinite(num) ? `${num.toFixed(2)}%` : "0.00%";
}
