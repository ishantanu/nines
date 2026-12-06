import { describe, expect, it } from "vitest";
import { sortObjectives } from "./objectives";

const o = (
  name: string,
  service: string,
  budget: number | null,
  burn: number | null,
  reliability: number | null,
) => ({
  slo: { id: name, name, service },
  status: { budgetRemainingFraction: budget, burnRate: burn, reliability },
});

const items = [
  o("checkout", "shop", 0.6, 0.5, 0.9995),
  o("search", "find", null, null, null),
  o("api", "edge", -0.2, 4, 0.998),
  o("jobs", "batch", 0.9, 0.1, 0.9999),
];
const names = (xs: { slo: { name: string } }[]) => xs.map((x) => x.slo.name);

describe("sortObjectives", () => {
  it("puts the least budget remaining first and unknown data last", () => {
    expect(names(sortObjectives(items, "budget"))).toEqual([
      "api",
      "checkout",
      "jobs",
      "search",
    ]);
  });
  it("puts the fastest burn first", () => {
    expect(names(sortObjectives(items, "burn"))).toEqual([
      "api",
      "checkout",
      "jobs",
      "search",
    ]);
  });
  it("puts the lowest SLI first", () => {
    expect(names(sortObjectives(items, "attainment"))).toEqual([
      "api",
      "checkout",
      "jobs",
      "search",
    ]);
  });
  it("sorts by name and by service", () => {
    expect(names(sortObjectives(items, "name"))).toEqual([
      "api",
      "checkout",
      "jobs",
      "search",
    ]);
    expect(names(sortObjectives(items, "service"))).toEqual([
      "jobs",
      "api",
      "search",
      "checkout",
    ]);
  });
  it("does not reorder its input", () => {
    const copy = [...items];
    sortObjectives(items, "name");
    expect(items).toEqual(copy);
  });
});
