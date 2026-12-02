import { act, type ReactNode } from "react";
import { createRoot, type Root } from "react-dom/client";
import { vi } from "vitest";
import { createTenantSession, type Role } from "@/lib/api";

// A fake Nines API for page tests. Routes are "METHOD /path" (the path
// without its query) mapped to a response body, a function of the request,
// or a Response for errors. Unknown routes answer 404, so a page that calls
// something unexpected says so in its own error state.

export interface Call {
  method: string;
  path: string;
  query: URLSearchParams;
  body: unknown;
}
type Handler = unknown | ((call: Call) => unknown);

export function mockApi(routes: Record<string, Handler>) {
  const calls: Call[] = [];
  const fetch = vi.fn(async (input: RequestInfo | URL, init?: RequestInit) => {
    const url = new URL(String(input), "http://nines.test");
    const method = (init?.method ?? "GET").toUpperCase();
    let body: unknown = init?.body;
    if (typeof body === "string") {
      try {
        body = JSON.parse(body);
      } catch {
        /* YAML or text bodies stay strings. */
      }
    }
    const call = { method, path: url.pathname, query: url.searchParams, body };
    calls.push(call);
    const key = `${method} ${url.pathname}`;
    if (!(key in routes)) return json({ error: `not mocked: ${key}` }, 404);
    const handler = routes[key];
    const result =
      typeof handler === "function"
        ? await (handler as (c: Call) => unknown)(call)
        : handler;
    return result instanceof Response ? result : json(result);
  });
  vi.stubGlobal("fetch", fetch);
  return { calls, fetch };
}

export function json(body: unknown, status = 200) {
  return new Response(JSON.stringify(body), {
    status,
    headers: { "Content-Type": "application/json" },
  });
}

export function scopeFor(role: Role = "editor", tenant = "alpha") {
  return createTenantSession("", tenant, role, "csrf");
}

// Renders into a fresh root; call unmount() in afterEach.
export function mount() {
  vi.stubGlobal("IS_REACT_ACT_ENVIRONMENT", true);
  const host = document.createElement("div");
  document.body.append(host);
  let root: Root = createRoot(host);
  return {
    host,
    async render(node: ReactNode) {
      await act(async () => root.render(node));
      await settle();
    },
    text: () => host.textContent ?? "",
    async unmount() {
      await act(async () => root.unmount());
      host.remove();
      root = createRoot(document.createElement("div"));
    },
  };
}

// Lets pending fetches and the renders they cause finish.
export async function settle(rounds = 5) {
  for (let i = 0; i < rounds; i++)
    await act(async () => {
      await new Promise((r) => setTimeout(r, 0));
    });
}

export async function click(node: Element | null | undefined) {
  if (!node) throw new Error("nothing to click");
  await act(async () => {
    (node as HTMLElement).click();
  });
  await settle();
}

// A button, link or tab by its visible text or accessible name.
export function byText(
  root: ParentNode,
  text: string | RegExp,
  selector = "button, a, [role=tab], [role=option], [role=menuitem]",
) {
  const match = (s: string | null | undefined) =>
    s != null &&
    (typeof text === "string" ? s.trim() === text : text.test(s.trim()));
  return [...root.querySelectorAll<HTMLElement>(selector)].find(
    (n) => match(n.textContent) || match(n.getAttribute("aria-label")),
  );
}
