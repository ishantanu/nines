// @vitest-environment jsdom
import { afterEach, beforeEach, expect, it, vi } from "vitest";
import { mountDocumentation } from "./main";

let cleanup: () => void;
let fetcher: ReturnType<typeof vi.fn>;
const origin = location.origin;
const path = "/nines/docs/";
function html(slug = "", title = "Introduction") {
  const prefix = slug ? "../../../" : "../";
  return `<!doctype html><html><head><title>${title}</title><meta name="description" content="${title} guide"></head><body>
  <div id="root" data-doc="${slug}"><a class="skip-link" href="#main">Skip to content</a><header class="docs-header"><a class="brand" href="${prefix}">Nines</a>
  <input id="docs-search" disabled><div id="docs-search-results" hidden><p role="status"></p><ul></ul></div></header>
  <details class="docs-mobile-nav"><summary>Browse documentation</summary><nav aria-label="Documentation chapters"><a href="${prefix}docs/">Introduction</a><a href="${prefix}docs/deployment/operator/">Operator</a></nav></details>
  <aside class="docs-sidebar"><nav aria-label="Documentation chapters"><a href="${prefix}docs/" aria-current="page">Introduction</a><a href="${prefix}docs/deployment/operator/">Operator</a><a href="${prefix}docs/measurements/">Measurements</a></nav></aside>
  <main id="main" class="docs-main" tabindex="-1"><div><a data-markdown-link href="index.md">View Markdown</a><button data-copy-page hidden>Copy page</button></div><article id="doc-content"><h1>${title}</h1><svg class="docs-icon" aria-hidden="true"></svg><h2 id="example">Example</h2>
  <a id="anchor" href="#example">Example</a><a id="external" href="https://example.com/">External</a><a id="download" download href="${prefix}docs/deployment/operator/">Download</a>
  <div class="docs-code-block"><button data-copy-code>Copy</button><pre>nines validate</pre></div></article></main>
  <aside class="docs-outline"><a href="#example">Example</a></aside></div></body></html>`;
}
function mount() {
  const parsed = new DOMParser().parseFromString(html(), "text/html");
  document.head.innerHTML = parsed.head.innerHTML;
  document.body.innerHTML = parsed.body.innerHTML;
  cleanup = mountDocumentation(document.querySelector("#root")!);
}
function click(selector: string, init: MouseEventInit = {}) {
  const event = new MouseEvent("click", {
    bubbles: true,
    cancelable: true,
    ...init,
  });
  let consumed = false;
  const preventNativeNavigation = (event: Event) => {
    consumed = event.defaultPrevented;
    event.preventDefault();
  };
  document.addEventListener("click", preventNativeNavigation, { once: true });
  document.querySelector(selector)!.dispatchEvent(event);
  return { defaultPrevented: consumed };
}
async function settled() {
  for (let i = 0; i < 15; i++) await Promise.resolve();
}
function response(slug: string, title: string) {
  return new Response(html(slug, title), {
    headers: { "Content-Type": "text/html; charset=utf-8" },
  });
}
beforeEach(() => {
  history.replaceState({}, "", path);
  vi.stubGlobal(
    "ResizeObserver",
    class {
      observe() {}
      disconnect() {}
    },
  );
  vi.spyOn(window, "scrollTo").mockImplementation(() => {});
  Object.defineProperty(HTMLElement.prototype, "scrollIntoView", {
    configurable: true,
    value: vi.fn(),
  });
  fetcher = vi.fn();
  vi.stubGlobal("fetch", fetcher);
  mount();
});
afterEach(() => {
  cleanup();
  vi.restoreAllMocks();
  vi.unstubAllGlobals();
  document.body.replaceChildren();
});

it("navigates nested guides without replacing the sidebar or loading new scripts", async () => {
  const sidebar = document.querySelector(".docs-sidebar");
  fetcher.mockResolvedValue(response("deployment/operator", "Operator"));
  expect(
    click('.docs-sidebar a[href$="deployment/operator/"]').defaultPrevented,
  ).toBe(true);
  await settled();
  expect(location.pathname).toBe(path + "deployment/operator/");
  expect(document.title).toBe("Operator");
  expect(
    document.querySelector('meta[name="description"]')?.getAttribute("content"),
  ).toBe("Operator guide");
  expect(document.querySelector(".docs-sidebar")).toBe(sidebar);
  expect(
    document.querySelector(".docs-sidebar a[aria-current=page]")?.textContent,
  ).toBe("Operator");
  expect(document.activeElement?.id).toBe("main");
  expect(document.querySelector<HTMLAnchorElement>(".brand")?.href).toBe(
    origin + "/nines/",
  );
  expect(document.querySelector<HTMLAnchorElement>("#anchor")?.href).toBe(
    origin + path + "deployment/operator/#example",
  );
  expect(document.querySelector<HTMLAnchorElement>(".skip-link")?.href).toBe(
    origin + path + "deployment/operator/#main",
  );
  expect(document.querySelector("script")).toBeNull();
  expect(fetcher).toHaveBeenCalledTimes(1);
});

it("deduplicates hover/focus prefetch and click, and closes the compact menu", async () => {
  let resolve!: (response: Response) => void;
  fetcher.mockReturnValue(
    new Promise<Response>((done) => {
      resolve = done;
    }),
  );
  const link = document.querySelector(
    '.docs-mobile-nav a[href$="deployment/operator/"]',
  )!;
  (document.querySelector(".docs-mobile-nav") as HTMLDetailsElement).open =
    true;
  link.dispatchEvent(new Event("pointerover", { bubbles: true }));
  link.dispatchEvent(new FocusEvent("focusin", { bubbles: true }));
  click('.docs-mobile-nav a[href$="deployment/operator/"]');
  expect(fetcher).toHaveBeenCalledTimes(1);
  resolve(response("deployment/operator", "Operator"));
  await settled();
  expect(
    (document.querySelector(".docs-mobile-nav") as HTMLDetailsElement).open,
  ).toBe(false);
  expect(document.querySelector("h1")?.textContent).toBe("Operator");
});

it("restores a cached chapter and saved scroll on browser back without refetching", async () => {
  fetcher.mockResolvedValue(response("deployment/operator", "Operator"));
  click('.docs-sidebar a[href$="deployment/operator/"]');
  await settled();
  history.replaceState({ docsScroll: [0, 240] }, "", path);
  window.dispatchEvent(new PopStateEvent("popstate", { state: history.state }));
  await settled();
  expect(document.title).toBe("Introduction");
  expect(window.scrollTo).toHaveBeenLastCalledWith(0, 240);
  expect(fetcher).toHaveBeenCalledTimes(1);
  click('.docs-sidebar a[href$="deployment/operator/"]');
  await settled();
  expect(fetcher).toHaveBeenCalledTimes(1);
});

it("keeps anchors in history without fetching the chapter again", () => {
  click("#anchor");
  expect(location.hash).toBe("#example");
  expect(HTMLElement.prototype.scrollIntoView).toHaveBeenCalled();
  expect(fetcher).not.toHaveBeenCalled();
});

it("preserves modified clicks, downloads and external links", () => {
  expect(
    click('.docs-sidebar a[href$="deployment/operator/"]', { metaKey: true })
      .defaultPrevented,
  ).toBe(false);
  expect(
    click('.docs-sidebar a[href$="deployment/operator/"]', { button: 1 })
      .defaultPrevented,
  ).toBe(false);
  expect(click("#external").defaultPrevented).toBe(false);
  expect(click("#download").defaultPrevented).toBe(false);
  expect(fetcher).not.toHaveBeenCalled();
});

it("does not let a slower earlier chapter replace the latest click", async () => {
  let resolve!: (response: Response) => void;
  fetcher.mockReturnValueOnce(
    new Promise<Response>((done) => {
      resolve = done;
    }),
  );
  fetcher.mockResolvedValueOnce(response("measurements", "Measurements"));
  click('.docs-sidebar a[href$="deployment/operator/"]');
  click('.docs-sidebar a[href$="measurements/"]');
  await settled();
  resolve(response("deployment/operator", "Operator"));
  await settled();
  expect(document.title).toBe("Measurements");
  expect(location.pathname).toBe(path + "measurements/");
});

it("loads search only on demand, reuses it and renders result text safely", async () => {
  expect(fetcher).not.toHaveBeenCalled();
  fetcher.mockResolvedValue(
    new Response(
      JSON.stringify([
        {
          slug: "deployment/operator",
          title: "Operator <img>",
          text: "Kubernetes operator",
        },
        {
          slug: "../../outside",
          title: "Operator unsafe route",
          text: "operator",
        },
      ]),
    ),
  );
  const input = document.querySelector<HTMLInputElement>("#docs-search")!;
  expect(input.disabled).toBe(false);
  input.value = "operator";
  input.dispatchEvent(new Event("input"));
  await settled();
  const result = document.querySelector("#docs-search-results li a");
  expect(result?.textContent).toBe("Operator <img>");
  expect(document.querySelectorAll("#docs-search-results li")).toHaveLength(1);
  expect(document.querySelector("#docs-search-results img")).toBeNull();
  input.value = "kubernetes";
  input.dispatchEvent(new Event("input"));
  await settled();
  expect(fetcher).toHaveBeenCalledTimes(1);
  input.dispatchEvent(new KeyboardEvent("keydown", { key: "Escape" }));
  expect(
    document.querySelector<HTMLElement>("#docs-search-results")!.hidden,
  ).toBe(true);
});

it("retains useful chapter navigation when search fails", async () => {
  fetcher.mockRejectedValue(new Error("offline"));
  const input = document.querySelector<HTMLInputElement>("#docs-search")!;
  input.value = "operator";
  input.dispatchEvent(new Event("input"));
  await settled();
  expect(
    document.querySelector("#docs-search-results p")?.textContent,
  ).toContain("Browse the chapters");
  expect(document.querySelectorAll(".docs-sidebar a")).toHaveLength(3);
});

it("copies code through the same delegated handler after a chapter changes", async () => {
  const writeText = vi.fn().mockResolvedValue(undefined);
  Object.defineProperty(navigator, "clipboard", {
    configurable: true,
    value: { writeText },
  });
  fetcher.mockResolvedValue(response("deployment/operator", "Operator"));
  click('.docs-sidebar a[href$="deployment/operator/"]');
  await settled();
  click("button[data-copy-code]");
  await settled();
  expect(writeText).toHaveBeenCalledWith("nines validate");
  expect(document.querySelector("button[data-copy-code]")?.textContent).toBe(
    "Copied",
  );
});

it("aborts pending requests and removes listeners when disposed", () => {
  fetcher.mockReturnValue(new Promise(() => {}));
  click('.docs-sidebar a[href$="deployment/operator/"]');
  const signal = fetcher.mock.calls[0][1].signal as AbortSignal;
  cleanup();
  cleanup = () => {};
  expect(signal.aborted).toBe(true);
  expect(click('.docs-sidebar a[href$="measurements/"]').defaultPrevented).toBe(
    false,
  );
});

it("closes the compact chapter menu with Escape and returns keyboard focus", () => {
  const menu = document.querySelector<HTMLDetailsElement>(".docs-mobile-nav")!;
  menu.open = true;
  menu
    .querySelector("a")!
    .dispatchEvent(
      new KeyboardEvent("keydown", { key: "Escape", bubbles: true }),
    );
  expect(menu.open).toBe(false);
  expect(document.activeElement?.tagName).toBe("SUMMARY");
});

it("copies the current page as Markdown and exposes a fallback on failure", async () => {
  const writeText = vi.fn().mockResolvedValue(undefined);
  Object.defineProperty(navigator, "clipboard", {
    configurable: true,
    value: { writeText },
  });
  fetcher.mockResolvedValue(
    new Response("# Introduction\n\nExample.", { status: 200 }),
  );
  expect(
    document.querySelector<HTMLButtonElement>("button[data-copy-page]")?.hidden,
  ).toBe(false);
  click("button[data-copy-page]");
  await settled();
  expect(writeText).toHaveBeenCalledWith("# Introduction\n\nExample.");
  expect(document.querySelector("button[data-copy-page]")?.textContent).toBe(
    "Copied",
  );
  expect(fetcher.mock.calls[0][0]).toBe(origin + "/nines/docs/index.md");
});

it("offers the Markdown link if copying fails", async () => {
  const writeText = vi.fn().mockRejectedValue(new Error("denied"));
  Object.defineProperty(navigator, "clipboard", {
    configurable: true,
    value: { writeText },
  });
  fetcher.mockResolvedValue(new Response("# Introduction", { status: 200 }));
  click("button[data-copy-page]");
  await settled();
  expect(document.querySelector("button[data-copy-page]")?.textContent).toBe(
    "Open Markdown to copy",
  );
  expect(document.querySelector("a[data-markdown-link]")).not.toBeNull();
});

// Packs a chapter as the build does: each class string stored once in classes.
function packedChapter(slug: string, title: string, classes: string[]) {
  const doc = new DOMParser().parseFromString(html(slug, title), "text/html");
  const pack = (fragment: string) =>
    fragment.replace(/ class="([^"]*)"/g, (_, value: string) => {
      if (!classes.includes(value)) classes.push(value);
      return ` data-k="${classes.indexOf(value)}"`;
    });
  return {
    slug,
    title,
    description: title + " guide",
    main: pack(doc.querySelector("#main")!.outerHTML),
    outline: pack(doc.querySelector(".docs-outline")!.outerHTML),
  };
}
function enableChapterCache() {
  cleanup();
  document.querySelector<HTMLElement>("#root")!.dataset.docBundle =
    "/nines/docs/chapter-cache-012345abcdef.json";
  cleanup = mountDocumentation(document.querySelector("#root")!);
}
it("warms chapter fragments after initial paint and direct clicks need no additional request", async () => {
  vi.useFakeTimers();
  try {
    const classes: string[] = [];
    const pages = [
      packedChapter("deployment/operator", "Operator", classes),
      packedChapter("measurements", "Measurements", classes),
    ];
    expect(classes).toContain("docs-outline");
    fetcher.mockResolvedValue(
      new Response(JSON.stringify({ version: 2, classes, pages }), {
        headers: { "Content-Type": "application/json" },
      }),
    );
    enableChapterCache();
    expect(fetcher).not.toHaveBeenCalled();
    await vi.advanceTimersByTimeAsync(250);
    await settled();
    expect(fetcher).toHaveBeenCalledTimes(1);
    expect(fetcher.mock.calls[0][1].priority).toBe("low");
    click('.docs-sidebar a[href$="deployment/operator/"]');
    await settled();
    expect(document.querySelector("h1")?.textContent).toBe("Operator");
    // Classes are restored from the shared table.
    expect(document.querySelector(".docs-outline")).not.toBeNull();
    expect(document.querySelector("svg.docs-icon")).not.toBeNull();
    expect(document.querySelector("[data-k]")).toBeNull();
    click('.docs-sidebar a[href$="measurements/"]');
    await settled();
    expect(document.querySelector("h1")?.textContent).toBe("Measurements");
    expect(fetcher).toHaveBeenCalledTimes(1);
  } finally {
    vi.useRealTimers();
  }
});
it("a cached chapter naming an unknown class is fetched instead", async () => {
  vi.useFakeTimers();
  try {
    const page = packedChapter("deployment/operator", "Operator", []);
    fetcher
      .mockResolvedValueOnce(
        new Response(
          JSON.stringify({ version: 2, classes: [], pages: [page] }),
          { headers: { "Content-Type": "application/json" } },
        ),
      )
      .mockResolvedValueOnce(response("deployment/operator", "Operator"));
    enableChapterCache();
    await vi.advanceTimersByTimeAsync(250);
    await settled();
    click('.docs-sidebar a[href$="deployment/operator/"]');
    await settled();
    expect(document.querySelector("h1")?.textContent).toBe("Operator");
    expect(document.querySelector(".docs-outline")).not.toBeNull();
    expect(fetcher).toHaveBeenCalledTimes(2);
  } finally {
    vi.useRealTimers();
  }
});
it("background warming never blocks an uncached chapter click", async () => {
  vi.useFakeTimers();
  try {
    fetcher
      .mockReturnValueOnce(new Promise(() => {}))
      .mockResolvedValueOnce(response("deployment/operator", "Operator"));
    enableChapterCache();
    await vi.advanceTimersByTimeAsync(250);
    click('.docs-sidebar a[href$="deployment/operator/"]');
    await settled();
    expect(document.querySelector("h1")?.textContent).toBe("Operator");
    expect(fetcher.mock.calls[1][1].priority).toBe("high");
    cleanup();
    cleanup = () => {};
  } finally {
    vi.useRealTimers();
  }
});
it("does not preload the chapter cache on a data-saver connection", async () => {
  vi.useFakeTimers();
  vi.stubGlobal("navigator", { connection: { saveData: true } });
  try {
    enableChapterCache();
    await vi.advanceTimersByTimeAsync(1000);
    expect(fetcher).not.toHaveBeenCalled();
  } finally {
    vi.useRealTimers();
  }
});
it("ignores cross-origin chapter cache configuration", async () => {
  vi.useFakeTimers();
  try {
    cleanup();
    document.querySelector<HTMLElement>("#root")!.dataset.docBundle =
      "https://other.example/docs/chapter-cache-012345abcdef.json";
    cleanup = mountDocumentation(document.querySelector("#root")!);
    await vi.advanceTimersByTimeAsync(1000);
    expect(fetcher).not.toHaveBeenCalled();
  } finally {
    vi.useRealTimers();
  }
});
