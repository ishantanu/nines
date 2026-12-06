import { useState } from "react";
import { ArrowUpRight } from "lucide-react";

// Prometheus and Mimir sit in the middle because they are the primary
// backends: Nines delivers recording and burn-rate rules to them. The other
// adapters are experimental, which the dashed connectors and tags say in text
// as well as in line style.
const providers = [
  {
    name: "Datadog",
    href: "./docs/provider-adapters/",
    detail: "Native SLO publication",
  },
  {
    name: "New Relic",
    href: "./docs/new-relic/",
    detail: "Native SLO publication",
  },
  {
    name: "Prometheus",
    href: "./docs/deployment/metrics-and-rules/",
    detail: "Recording and burn-rate rules",
    primary: true,
  },
  {
    name: "Grafana Mimir",
    href: "./docs/deployment/metrics-and-rules/",
    detail: "Recording and burn-rate rules",
    primary: true,
  },
  {
    name: "Dash0",
    href: "./docs/dash0/",
    detail: "Native SLO publication",
  },
  {
    name: "Google Cloud Monitoring",
    href: "./docs/google-cloud/",
    detail: "Native SLO publication",
  },
  {
    name: "VictoriaMetrics",
    href: "./docs/provider-adapters/",
    detail: "Collection only",
  },
];

const width = 700;
const column = width / providers.length;

export function ProviderHub() {
  // The provider whose connection is highlighted, from hovering or focusing
  // its tile or hovering its connector.
  const [active, setActive] = useState<number | null>(null);
  return (
    <figure
      className="provider-hub"
      aria-labelledby="provider-hub-caption"
      data-active={active === null ? undefined : true}
    >
      <div className="provider-hub-core">
        <svg
          className="provider-hub-rings"
          viewBox="0 0 240 240"
          aria-hidden="true"
        >
          <circle cx="120" cy="120" r="54" />
          <circle cx="120" cy="120" r="86" />
          <circle cx="120" cy="120" r="118" />
        </svg>
        <span className="provider-hub-mark">
          <svg viewBox="0 0 80 88" aria-hidden="true">
            <g
              fill="none"
              strokeWidth="11"
              strokeLinecap="round"
              strokeLinejoin="round"
            >
              <circle cx="38" cy="30" r="21" />
              <path d="M59 30v22c0 15-10 25-25 25h-7" />
            </g>
          </svg>
        </span>
        <strong>Nines</strong>
        <span>SLOs, journeys and burn-rate rules</span>
      </div>
      <svg
        className="provider-hub-wires"
        viewBox={`0 0 ${width} 96`}
        preserveAspectRatio="none"
        aria-hidden="true"
      >
        {providers.map((p, i) => {
          const x = column * (i + 0.5);
          const d = `M${width / 2} 0 C${width / 2} 56 ${x} 40 ${x} 96`;
          return (
            <g
              key={p.name}
              className={
                [p.primary ? "is-primary" : "", active === i ? "is-active" : ""]
                  .filter(Boolean)
                  .join(" ") || undefined
              }
              onMouseEnter={() => setActive(i)}
              onMouseLeave={() => setActive(null)}
            >
              <path d={d} vectorEffect="non-scaling-stroke" />
              {/* A wider invisible stroke makes the thin connector easy to hover. */}
              <path
                className="provider-hub-hit"
                d={d}
                vectorEffect="non-scaling-stroke"
              />
            </g>
          );
        })}
      </svg>
      <ul className="provider-hub-list" aria-label="Telemetry providers">
        {providers.map((p, i) => (
          <li
            key={p.name}
            className={
              [p.primary ? "is-primary" : "", active === i ? "is-active" : ""]
                .filter(Boolean)
                .join(" ") || undefined
            }
            onMouseEnter={() => setActive(i)}
            onMouseLeave={() => setActive(null)}
            onFocus={() => setActive(i)}
            onBlur={() => setActive(null)}
          >
            <a href={p.href}>
              <span className="provider-hub-tag">
                {p.primary ? "Primary" : "Experimental"}
              </span>
              <strong>
                {p.name}
                <ArrowUpRight size={14} aria-hidden="true" />
              </strong>
              <span>{p.detail}</span>
            </a>
          </li>
        ))}
      </ul>
      <figcaption id="provider-hub-caption">
        Prometheus and Grafana Mimir are the primary supported backends and
        receive generated recording and burn-rate rules. The other adapters are
        experimental, with provider-specific capabilities.
      </figcaption>
    </figure>
  );
}
