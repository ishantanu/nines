// @vitest-environment jsdom
import { act, useState } from "react";
import { afterEach, beforeEach, expect, test, vi } from "vitest";
import { JourneyFields } from "./journey-fields";
import { mount } from "@/test-support/api";
import { typeInto } from "@/test-support/fields";
import { newJourney } from "@/lib/journeys";
import type { Manifest, SLO } from "@/lib/api";

const objectives = [
  { id: "checkout-success", name: "Checkout success", target: 0.995 },
  { id: "search-latency", name: "Search latency", target: 0.99 },
] as SLO[];

let latest: Manifest;
function Editor({ disabled = false }: { disabled?: boolean }) {
  const [value, setValue] = useState<Manifest>(newJourney);
  latest = value;
  return (
    <JourneyFields
      value={value}
      objectives={objectives}
      loading={false}
      loadError=""
      fixedName={false}
      disabled={disabled}
      onChange={setValue}
    />
  );
}

let view: ReturnType<typeof mount>;
beforeEach(() => {
  view = mount();
});
afterEach(async () => {
  await view.unmount();
  vi.unstubAllGlobals();
});

const press = async (label: string) => {
  const b = [...view.host.querySelectorAll("button")].find(
    (n) =>
      n.textContent?.trim() === label || n.getAttribute("aria-label") === label,
  );
  if (!b) throw new Error(`no button ${label}`);
  await act(async () => b.click());
};
const fieldEnding = (suffix: string) =>
  [
    ...view.host.querySelectorAll<HTMLInputElement | HTMLTextAreaElement>(
      "input, textarea",
    ),
  ].find((n) => n.id.endsWith(suffix))!;
const check = async (label: string) => {
  const box = [...view.host.querySelectorAll("label")]
    .find((l) => l.textContent?.includes(label))!
    .querySelector("input")!;
  await act(async () => box.click());
};

test("a journey links SLOs, describes steps and sets an agent contract", async () => {
  await view.render(<Editor />);
  await typeInto(fieldEnding("-displayName"), "Complete checkout");
  expect(latest.spec.displayName).toBe("Complete checkout");
  await typeInto(fieldEnding("-description"), "People pay for their basket.");
  expect(latest.spec.description).toBe("People pay for their basket.");

  const slos = latest.spec.slos.length;
  await press("Link SLO");
  expect(latest.spec.slos).toHaveLength(slos + 1);
  expect(latest.spec.slos.at(-1)).toMatchObject({
    id: "checkout-success",
    required: true,
  });
  await press(`Remove SLO ${latest.spec.slos.at(-1)!.id}`);
  expect(latest.spec.slos).toHaveLength(slos);

  const steps = latest.spec.steps.length;
  await press("Add step");
  expect(latest.spec.steps).toHaveLength(steps + 1);
  await typeInto(fieldEnding(`-step-name-${steps}`), "Pay");
  expect(latest.spec.steps.at(-1)!.name).toBe("Pay");
  await press(`Remove step ${steps + 1}`);
  expect(latest.spec.steps).toHaveLength(steps);

  // The agent contract and its run objective are optional and linked.
  await check("Evaluate agent run evidence");
  expect(latest.spec.agentic).toEqual({
    successDefinition: "",
    approvalRequired: false,
  });
  await typeInto(fieldEnding("-success"), "The order is placed and paid.");
  expect(latest.spec.agentic?.successDefinition).toBe(
    "The order is placed and paid.",
  );
  await check("Require approval evidence");
  expect(latest.spec.agentic?.approvalRequired).toBe(true);
  const runObjective = [...view.host.querySelectorAll("label")].find(
    (l) =>
      l.querySelector("input[type=checkbox]") &&
      /run objective|runs/i.test(l.textContent ?? "") &&
      !l.textContent?.includes("approval"),
  );
  if (runObjective) {
    await act(async () => runObjective.querySelector("input")!.click());
    expect(latest.spec.runObjective).toEqual({
      target: 0.9,
      windowSeconds: 7 * 86400,
      minRuns: 20,
    });
  }
  // Turning the contract off drops the run objective with it.
  await check("Evaluate agent run evidence");
  expect(latest.spec.agentic).toBeUndefined();
  expect(latest.spec.runObjective).toBeUndefined();
});
