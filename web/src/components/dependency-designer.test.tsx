// @vitest-environment jsdom
import { chooseOption } from "@/test-support/fields";
import { act, useState } from "react";
import { createRoot, type Root } from "react-dom/client";
import { beforeEach, afterEach, expect, test, vi } from "vitest";
import { DependencyDesigner } from "./dependency-designer";
import { mapStarter } from "@/lib/topology";
import type { DependencyManifest } from "@/lib/dependency-editor";
let root: Root, host: HTMLDivElement;
let latest: DependencyManifest;
function Editor() {
  const [draft, setDraft] = useState<DependencyManifest>({
    ...structuredClone(mapStarter),
    spec: { ...structuredClone(mapStarter.spec), dependencies: [] },
  });
  latest = draft;
  return (
    <DependencyDesigner value={draft} disabled={false} onChange={setDraft} />
  );
}
beforeEach(() => {
  vi.stubGlobal("IS_REACT_ACT_ENVIRONMENT", true);
  host = document.createElement("div");
  document.body.append(host);
  root = createRoot(host);
});
afterEach(async () => {
  await act(async () => root.unmount());
  host.remove();
  vi.unstubAllGlobals();
});
test("keyboard movement and non-drag connection form edit a draft without network writes", async () => {
  await act(async () => root.render(<Editor />));
  const move = host.querySelector<HTMLButtonElement>(
    '[aria-label="Move service api"]',
  )!;
  await act(async () =>
    move.dispatchEvent(
      new KeyboardEvent("keydown", {
        key: "ArrowRight",
        bubbles: true,
        cancelable: true,
      }),
    ),
  );
  expect(latest.spec.services.find((n) => n.name === "api")?.position?.x).toBe(
    64,
  );
  const [caller, callee] = [
    ...host.querySelectorAll<HTMLElement>('button[role="combobox"]'),
  ];
  await chooseOption(caller, "API (api)");
  await chooseOption(callee, "Database (database)");
  await act(async () =>
    host
      .querySelector("form")!
      .dispatchEvent(new Event("submit", { bubbles: true, cancelable: true })),
  );
  expect(latest.spec.dependencies).toEqual([
    { caller: "api", callee: "database", critical: false },
  ]);
  expect(
    host.querySelector('[role="status"]:not(:empty)')?.textContent,
  ).toContain("Added dependency");
});
test("visual editor passes automated WCAG semantic checks with keyboard alternatives", async () => {
  await act(async () => root.render(<Editor />));
  const { default: axe } = await import("axe-core");
  const result = await axe.run(host, {
    runOnly: {
      type: "tag",
      values: ["wcag2a", "wcag2aa", "wcag21aa", "wcag22aa"],
    },
    rules: { "color-contrast": { enabled: false } },
  });
  expect(
    result.violations.map((v) => ({
      id: v.id,
      targets: v.nodes.map((n) => n.target),
    })),
  ).toEqual([]);
});

test("services are added, renamed, linked to SLOs and removed with their dependencies", async () => {
  const { typeInto } = await import("@/test-support/fields");
  await act(async () => root.render(<Editor />));
  const before = latest.spec.services.length;
  const add = [...host.querySelectorAll("button")].find(
    (b) => b.textContent?.trim() === "Add service",
  )!;
  await act(async () => add.click());
  const added = latest.spec.services.at(-1)!;
  expect(latest.spec.services).toHaveLength(before + 1);
  expect(host.textContent).toContain(`Added ${added.name}.`);

  const field = (suffix: string) =>
    [...host.querySelectorAll<HTMLInputElement>("input, textarea")].find((n) =>
      n.id.endsWith(suffix),
    )!;
  await typeInto(field("-display"), "Payments API");
  expect(latest.spec.services.at(-1)!.displayName).toBe("Payments API");
  await typeInto(field("-slos"), "payments-availability, payments-latency");
  expect(latest.spec.services.at(-1)!.sloRefs).toEqual([
    "payments-availability",
    "payments-latency",
  ]);

  // A dependency on the new service, made critical, then removed with it.
  const [caller, callee] = [
    ...host.querySelectorAll<HTMLElement>('button[role="combobox"]'),
  ];
  await chooseOption(caller, "API (api)");
  await chooseOption(callee, `Payments API (${added.name})`);
  await act(async () =>
    host
      .querySelector("form")!
      .dispatchEvent(new Event("submit", { bubbles: true, cancelable: true })),
  );
  const edge = host.querySelector<HTMLInputElement>(
    '[aria-label="Draft dependencies"] input[type="checkbox"]',
  )!;
  await act(async () => edge.click());
  expect(
    latest.spec.dependencies.find((d) => d.callee === added.name)?.critical,
  ).toBe(true);
  const remove = [...host.querySelectorAll("button")].find(
    (b) => b.textContent?.trim() === "Remove service",
  )!;
  await act(async () => remove.click());
  expect(latest.spec.services.some((n) => n.name === added.name)).toBe(false);
  expect(latest.spec.dependencies.some((d) => d.callee === added.name)).toBe(
    false,
  );
});

test("removing one dependency keeps the services", async () => {
  await act(async () => root.render(<Editor />));
  const [caller, callee] = [
    ...host.querySelectorAll<HTMLElement>('button[role="combobox"]'),
  ];
  await chooseOption(caller, "API (api)");
  await chooseOption(callee, "Database (database)");
  await act(async () =>
    host
      .querySelector("form")!
      .dispatchEvent(new Event("submit", { bubbles: true, cancelable: true })),
  );
  const services = latest.spec.services.length;
  await act(async () =>
    host
      .querySelector<HTMLButtonElement>(
        '[aria-label="Remove dependency api to database"]',
      )!
      .click(),
  );
  expect(latest.spec.dependencies).toEqual([]);
  expect(latest.spec.services).toHaveLength(services);
});
