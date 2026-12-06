// @vitest-environment jsdom
import { renderToStaticMarkup } from "react-dom/server";
import { expect, test } from "vitest";
import { ProviderHub } from "./ProviderHub";

test("the provider graph marks only Prometheus and Mimir as primary and links every provider", () => {
  const host = document.createElement("div");
  host.innerHTML = renderToStaticMarkup(<ProviderHub />);
  const tiles = [...host.querySelectorAll(".provider-hub-list li")];
  expect(tiles).toHaveLength(7);
  const primary = tiles
    .filter((li) => li.classList.contains("is-primary"))
    .map((li) => li.querySelector("strong")?.textContent);
  expect(primary).toEqual(["Prometheus", "Grafana Mimir"]);
  for (const li of tiles) {
    // The level is written out, not carried by line style alone.
    expect(li.querySelector(".provider-hub-tag")?.textContent).toBe(
      li.classList.contains("is-primary") ? "Primary" : "Experimental",
    );
    expect(li.querySelector("a")?.getAttribute("href")).toMatch(/^\.\/docs\//);
  }
  // One connector per provider, decorative only.
  const wires = host.querySelector(".provider-hub-wires");
  expect(wires?.getAttribute("aria-hidden")).toBe("true");
  expect(wires?.querySelectorAll("g")).toHaveLength(7);
  expect(host.textContent).not.toMatch(/stable/i);
});
