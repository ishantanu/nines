import { api, type RequestScope } from "./api";

export type IncidentState =
  "detected" | "mitigated" | "monitoring" | "resolved";
export type IncidentSLO = {
  id: string;
  configRevision: number;
  policy?: string;
  firingSince?: string;
  clearedAt?: string;
  firing: boolean;
};
export type IncidentSignal = {
  source: string;
  key: string;
  title: string;
  url?: string;
  firingSince?: string;
  clearedAt?: string;
  firing: boolean;
};
export type IncidentEvent = {
  time: string;
  kind: string;
  actor?: string;
  sloId?: string;
  message: string;
};
export type IncidentImpact = {
  sloId: string;
  impactStartedAt?: string;
  from: string;
  to: string;
  badEvents: number | null;
  badEventsAtLeast?: boolean;
  budgetConsumedFraction: number | null;
  coverage: number;
  reason?: string;
};
export type ActionKind = "prevent" | "detect" | "mitigate";
export type ActionItem = {
  id: string;
  title: string;
  owner: string;
  due?: string;
  kind: ActionKind;
  slos?: string[];
  journeys?: string[];
  done: boolean;
};
export type OpenActionItem = {
  burnId: string;
  burnTitle: string;
  overdue: boolean;
  item: ActionItem;
};
// Kept on an incident no SLO detected until the SLO exists.
export const DEFINE_SLO_ACTION = "define-slo";
// Kept on a burn whose SLOs did not alert before the page.
export const TUNE_ALERTS_ACTION = "tune-alerts";
export const STANDING_ACTIONS = [DEFINE_SLO_ACTION, TUNE_ALERTS_ACTION];
// How SLOs saw the burn.
export type Coverage = "alerted" | "silent" | "uncovered";
export const coverageLabels: Record<Coverage, string | null> = {
  alerted: null,
  silent: "SLO didn't alert",
  uncovered: "No SLO covers this",
};
export const actionLabels: Record<ActionKind, string> = {
  prevent: "Prevent",
  detect: "Detect",
  mitigate: "Mitigate",
};
export type IncidentLinks = {
  incident?: string;
  postmortem?: string;
  postmortemPublished?: boolean;
};
export type Incident = {
  id: string;
  revision: number;
  title: string;
  source: "alert" | "manual" | "external";
  state: IncidentState;
  declaredBy?: string;
  openedAt: string;
  mitigatedAt?: string;
  resolvedAt?: string;
  slos: IncidentSLO[];
  signals?: IncidentSignal[];
  detectedBySLO: boolean;
  coverage?: Coverage;
  journeys: { id: string; revision: number }[];
  timeline: IncidentEvent[];
  impact: IncidentImpact[];
  links: IncidentLinks;
  actionItems: ActionItem[];
  postmortemRequirement?: {
    required: boolean;
    reasons: { sloId: string; consumed: number; threshold: number }[];
    unknown?: string[];
    published: boolean;
  };
};

// Nines closes incidents itself: burning while any alert fires, recovering
// once all clear, closed after they stay clear for an hour. "mitigated" is
// only on incidents recorded before that.
export const stateLabels: Record<IncidentState, string> = {
  detected: "Burning",
  mitigated: "Mitigated",
  monitoring: "Recovering",
  resolved: "Closed",
};

// The range to look for evidence of one SLO's burn: from 15 minutes before
// users were affected, to see what changed, until its alerts cleared. No end
// means it is still burning.
export function evidenceRange(incident: Incident, slo: IncidentSLO) {
  const starts = [
    incident.impact.find((i) => i.sloId === slo.id)?.impactStartedAt,
    slo.firingSince,
  ].flatMap((t) => (t ? [Date.parse(t)] : []));
  const start = starts.length
    ? Math.min(...starts)
    : Date.parse(incident.openedAt);
  return {
    from: new Date(start - 15 * 60_000).toISOString(),
    to: slo.firing ? undefined : (slo.clearedAt ?? incident.resolvedAt),
  };
}

export function listIncidents(scope: RequestScope, signal?: AbortSignal) {
  return api<{ burns: Incident[] }>("/api/burns?limit=100", scope, {
    signal,
  }).then((r) => r.burns);
}
export function readIncident(scope: RequestScope, id: string) {
  return api<Incident>(`/api/burns/${encodeURIComponent(id)}`, scope);
}
export function saveIncidentLinks(
  scope: RequestScope,
  incident: Incident,
  links: IncidentLinks,
) {
  return api<Incident>(
    `/api/burns/${encodeURIComponent(incident.id)}/links`,
    scope,
    {
      method: "POST",
      body: JSON.stringify({ ...links, expectedRevision: incident.revision }),
    },
  );
}
export function saveActionItems(
  scope: RequestScope,
  incident: Incident,
  items: ActionItem[],
) {
  return api<Incident>(
    `/api/burns/${encodeURIComponent(incident.id)}/action-items`,
    scope,
    {
      method: "POST",
      body: JSON.stringify({ items, expectedRevision: incident.revision }),
    },
  );
}
export function listOpenActionItems(
  scope: RequestScope,
  filter: { slo?: string; journey?: string },
  signal?: AbortSignal,
) {
  const q = filter.slo
    ? `?slo=${encodeURIComponent(filter.slo)}`
    : filter.journey
      ? `?journey=${encodeURIComponent(filter.journey)}`
      : "";
  return api<{ items: OpenActionItem[] }>(`/api/action-items${q}`, scope, {
    signal,
  }).then((r) => r.items);
}

const count = new Intl.NumberFormat(undefined, { maximumFractionDigits: 0 });

// Bad events stay unknown without data, and are a floor when some intervals
// are missing; never shown as zero when they are not known.
export function badEventsText(i: IncidentImpact): string {
  if (i.badEvents === null) return "Unknown";
  return (i.badEventsAtLeast ? "At least " : "") + count.format(i.badEvents);
}

// The budget consumed, or Unknown; the reason is shown beside it.
export function budgetText(i: IncidentImpact): string {
  if (i.budgetConsumedFraction === null) return "Unknown";
  const pct = i.budgetConsumedFraction * 100;
  return `${pct < 0.1 && pct > 0 ? "<0.1" : pct.toFixed(1)}% of the error budget`;
}

// The incident's largest known budget impact, for the list.
export function worstImpact(incident: Incident): string {
  const known = incident.impact.filter(
    (i) => i.budgetConsumedFraction !== null,
  );
  if (known.length === 0)
    return incident.impact.length ? "Impact unknown" : "No SLOs linked";
  const worst = known.reduce((a, b) =>
    (b.budgetConsumedFraction ?? 0) > (a.budgetConsumedFraction ?? 0) ? b : a,
  );
  return `${budgetText(worst)} on ${worst.sloId}`;
}

// How long before the alert users were affected, if Nines can tell.
export function detectionLag(
  slo: IncidentSLO,
  impact?: IncidentImpact,
): string | null {
  if (!slo.firingSince || !impact?.impactStartedAt) return null;
  const seconds =
    (Date.parse(slo.firingSince) - Date.parse(impact.impactStartedAt)) / 1000;
  if (!(seconds > 0)) return null;
  const m = Math.floor(seconds / 60);
  const s = Math.round(seconds % 60);
  return m ? `${m} min ${s ? `${s} s` : ""}`.trim() : `${s} s`;
}

const toolNames: Record<string, string> = {
  alertmanager: "Alertmanager",
  pagerduty: "PagerDuty",
  "incident.io": "incident.io",
  rootly: "Rootly",
  opsgenie: "Opsgenie",
  grafana: "Grafana",
};
export function toolName(source: string): string {
  return toolNames[source.toLowerCase()] ?? source;
}

export function openedBy(incident: Incident): string {
  if (incident.source === "alert") return "Opened by a critical burn alert";
  if (incident.source === "external")
    return `Opened by an alert from ${toolName(incident.signals?.[0]?.source ?? "another tool")}`;
  return `Declared by ${incident.declaredBy}`;
}

export function formatTime(value?: string): string {
  return value ? new Date(value).toLocaleString() : "—";
}
