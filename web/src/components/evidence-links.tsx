import { useEffect, useId, useState } from "react";
import { Link } from "@astryxdesign/core/Link";
import { api, type RequestScope } from "@/lib/api";

interface EvidenceLink {
  name: string;
  url?: string;
  missing?: string[];
}

const placeholderText = (name: string) =>
  name.startsWith("label.")
    ? `the label ${name.slice("label.".length)}`
    : `a usable ${name}`;

// Links from an SLO to its logs, traces and dashboards in the team's own
// tools, for a time range. Shows nothing when the SLO's telemetry connection
// has no links.
export function EvidenceLinks({
  scope,
  slo,
  title,
  rangeLabel,
  from,
  to,
  refreshKey,
}: {
  scope: RequestScope;
  slo: string;
  title: string;
  rangeLabel: string;
  from?: string;
  to?: string;
  refreshKey?: unknown;
}) {
  const heading = useId();
  const [links, setLinks] = useState<EvidenceLink[]>([]);
  useEffect(() => setLinks([]), [scope, slo]);
  useEffect(() => {
    const controller = new AbortController();
    const query = new URLSearchParams({
      ...(from ? { from } : {}),
      ...(to ? { to } : {}),
    }).toString();
    api<{ links?: EvidenceLink[] }>(
      `/api/slos/${encodeURIComponent(slo)}/evidence-links${query ? `?${query}` : ""}`,
      scope,
      { signal: controller.signal },
    )
      .then((r) => setLinks(r.links ?? []))
      .catch(() => {
        if (!controller.signal.aborted) setLinks([]);
      });
    return () => controller.abort();
  }, [scope, slo, from, to, refreshKey]);
  if (!links.length) return null;
  const ready = links.filter((l) => l.url);
  const incomplete = links.filter((l) => !l.url);
  return (
    <section aria-labelledby={heading} className="rounded-md border p-3">
      <h3 id={heading} className="mb-2 text-sm font-medium">
        {title}
      </h3>
      {ready.length ? (
        <>
          <ul className="flex flex-wrap gap-x-4 gap-y-1 text-sm">
            {ready.map((l) => (
              <li key={l.name}>
                <Link href={l.url} isExternalLink>
                  {l.name}
                </Link>
              </li>
            ))}
          </ul>
          <p className="mt-1 text-xs text-muted-foreground">{rangeLabel}</p>
        </>
      ) : null}
      {incomplete.map((l) => (
        <p key={l.name} className="mt-1 text-xs text-muted-foreground">
          {l.name} needs {(l.missing ?? []).map(placeholderText).join(" and ")}{" "}
          on this SLO.
        </p>
      ))}
    </section>
  );
}
