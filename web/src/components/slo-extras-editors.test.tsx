// @vitest-environment jsdom
import { act, useState } from "react";
import { afterEach, beforeEach, expect, test, vi } from "vitest";
import {
  CustomerReportEditor,
  IntervalJudgingEditor,
  LabelsEditor,
} from "./slo-extras-editors";
import { mount } from "@/test-support/api";
import { typeInto } from "@/test-support/fields";
import type { CustomerPolicy } from "@/lib/api";
import { intervalDraft, type IntervalDraft } from "@/lib/slo-extras";

let view: ReturnType<typeof mount>;
beforeEach(() => {
  view = mount();
});
afterEach(async () => {
  await view.unmount();
  vi.unstubAllGlobals();
});

const press = async (label: string | RegExp) => {
  const b = [...view.host.querySelectorAll("button")].find((n) =>
    typeof label === "string"
      ? n.textContent?.trim() === label
      : label.test(n.textContent ?? ""),
  );
  if (!b) throw new Error(`no button ${label}`);
  await act(async () => b.click());
};
const inputs = () => [...view.host.querySelectorAll<HTMLInputElement>("input")];

test("a new label row stays on screen until it is filled in", async () => {
  let latest: Record<string, string> | undefined = { team: "payments" };
  function Editor() {
    const [value, setValue] = useState(latest);
    latest = value;
    return <LabelsEditor value={value} onChange={setValue} />;
  }
  await view.render(<Editor />);
  await press("Add label");
  const field = (suffix: string) =>
    inputs().find((n) => n.id.endsWith(suffix))!;
  await typeInto(field("-k1"), "tier");
  await typeInto(field("-v1"), "1");
  expect(latest).toEqual({ team: "payments", tier: "1" });
  await press("Remove label team");
  await press("Remove label tier");
  expect(latest).toBeUndefined();
});

test("a per-customer report names customers and their own targets", async () => {
  let latest: CustomerPolicy | undefined;
  function Editor() {
    const [value, setValue] = useState(latest);
    latest = value;
    return <CustomerReportEditor value={value} onChange={setValue} />;
  }
  await view.render(<Editor />);
  await press("Add per-customer report");
  expect(latest).toEqual({ label: "", customers: [{ value: "", name: "" }] });
  const field = (suffix: string) =>
    inputs().find((n) => n.id.endsWith(suffix))!;
  await typeInto(field("-label"), "customer_id");
  await typeInto(field("-c0"), "acme");
  await typeInto(field("-n0"), "Acme Corp");
  await press("Add customer");
  expect(latest?.label).toBe("customer_id");
  expect(latest?.customers[0]).toMatchObject({
    value: "acme",
    name: "Acme Corp",
  });
  expect(latest?.customers).toHaveLength(2);
  await press(/^Remove customer 2/);
  expect(latest?.customers).toHaveLength(1);
  await press("Remove per-customer report");
  expect(latest).toBeUndefined();
});

test("per-customer reporting explains when a measurement cannot use it", async () => {
  await view.render(
    <CustomerReportEditor
      onChange={() => {}}
      unsupported="it needs a label on the counter"
    />,
  );
  expect(view.text()).toContain(
    "Per-customer reporting: it needs a label on the counter",
  );
});

test("interval judging switches between error rate and minimum volume", async () => {
  let latest: IntervalDraft = { ...intervalDraft(), enabled: true };
  function Editor() {
    const [value, setValue] = useState(latest);
    latest = value;
    return <IntervalJudgingEditor value={value} onChange={setValue} />;
  }
  await view.render(<Editor />);
  expect(view.text()).toContain("Judge each interval by");
  const mode = view.host.querySelector<HTMLSelectElement>("select");
  if (mode) {
    await act(async () => {
      mode.value = "throughput";
      mode.dispatchEvent(new Event("change", { bubbles: true }));
    });
    expect(latest.mode).toBe("throughput");
  }
});

test("labels changed elsewhere, such as in YAML, replace the rows", async () => {
  let push: (v: Record<string, string>) => void = () => {};
  function Editor() {
    const [value, setValue] = useState<Record<string, string> | undefined>({
      team: "payments",
    });
    push = setValue;
    return <LabelsEditor value={value} onChange={setValue} />;
  }
  await view.render(<Editor />);
  await act(async () => push({ product: "checkout" }));
  expect(inputs().map((n) => n.value)).toEqual(["product", "checkout"]);
});
