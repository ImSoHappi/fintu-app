import { describe, expect, it } from "vitest";
import { remainingCyclesInMonth } from "./cycles";

describe("remainingCyclesInMonth", () => {
  it("returns 1 for monthly frequency", () => {
    expect(
      remainingCyclesInMonth("monthly", new Date("2026-12-01T12:00:00Z")),
    ).toBe(1);
  });

  it("counts remaining Mondays in the month for weekly frequency", () => {
    // Dec 2026 Mondays: 7, 14, 21, 28
    expect(
      remainingCyclesInMonth("weekly", new Date("2026-12-07T12:00:00")),
    ).toBe(4);
    expect(
      remainingCyclesInMonth("weekly", new Date("2026-12-21T12:00:00")),
    ).toBe(2);
    // After last Monday (Dec 29), clamps to minimum 1 cycle
    expect(
      remainingCyclesInMonth("weekly", new Date("2026-12-29T12:00:00")),
    ).toBe(1);
  });

  it("estimates remaining biweekly cycles in the month", () => {
    expect(
      remainingCyclesInMonth("biweekly", new Date("2026-12-01T12:00:00")),
    ).toBe(3);
    expect(
      remainingCyclesInMonth("biweekly", new Date("2026-12-20T12:00:00")),
    ).toBe(1);
  });
});
