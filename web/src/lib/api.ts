import { observedFetch } from "./observability";
import type { MeasurementKind } from "./measurement";
export type Health = "healthy" | "at_risk" | "unknown" | "degraded";
export type SLOLifecycle =
  "experimental" | "aspirational" | "committed" | "deprecated";
export interface CohortOutliers {
  state: "available" | "incomplete" | "insufficient";
  threshold: number;
  items: {
    labels: Record<string, string>;
    total: number;
    reliability: number;
    peerReliability: number;
    zScore: number;
  }[];
  limitations: string[];
}
export interface CohortConcentration {
  state: "available" | "no_failures" | "insufficient_failures" | "incomplete";
  verdict?: "concentrated" | "spread";
  failures: number;
  events: number;
  topShare: number;
  effectiveCohorts: number;
  entropy: number;
  contributors: {
    labels: Record<string, string>;
    failures: number;
    events: number;
    failureShare: number;
    eventShare: number;
    representation?: number;
  }[];
  limitations: string[];
}
export interface BurnRatePolicy {
  minEvents?: number;
  /** 0 (off) or 0.5 to 0.9999: raises each window's error-rate threshold as traffic falls. */
  confidence?: number;
  name?: string;
  severity?: "critical" | "warning" | "info";
  shortWindowSeconds: number;
  longWindowSeconds: number;
  burnRate: number;
  forSeconds: number;
  minCoverage: number;
}
export type MeasurementSpec = {
  type: MeasurementKind;
  metric: string;
  /** Sessions only: counter incremented once per session that had the event. */
  eventMetric?: string;
  labels: Record<string, string>;
  successLabels?: Record<string, string>;
  countFrom?: "counter" | "histogram";
  thresholdSeconds?: number;
  scrapeIntervalSeconds: number;
  observationPoint: string;
};
export interface MeasurementQualityPolicy {
  minEvents?: number;
  maxSampleAgeSeconds?: number;
  cohortLabels?: string[];
}
export interface MeasurementQuality {
  collectedSourceDigest?: string;
  sourceFrom?: string;
  sourceTo?: string;
  apiVersion: string;
  tenant: string;
  sloId: string;
  revision: number;
  definitionDigest: string;
  sourceDigest: string;
  observedAt: string;
  evaluatedAt: string;
  state: "usable" | "limited" | "unavailable";
  good: number;
  total: number;
  coverage: number;
  minimumEvents: number;
  observationPoint?: string;
  freshness: {
    state: string;
    lastSampleAt?: string;
    ageAtObservationSeconds?: number;
    staleAfterSeconds: number;
  };
  checks: { code: string; state: string; message: string }[];
  limitations: string[];
  cohorts?: {
    concentration?: CohortConcentration;
    outliers?: CohortOutliers;
    state: string;
    message: string;
    at: string;
    windowSeconds: number;
    labels: string[];
    matchesAggregate: boolean;
    items: {
      labels: Record<string, string>;
      good: number | null;
      total: number;
      reliability: number | null;
      burnRate: number | null;
      state: string;
    }[];
  };
}
export interface BudgetBand {
  name: string;
  /** Active when the remaining budget fraction is at or below this. */
  below: number;
  response: string;
}
export interface ErrorBudgetPolicy {
  owner: string;
  runbookURL: string;
  reviewBelow: number;
  onExhausted?: "blocked" | "review_required";
  /** Agreed responses as the budget falls. They never change the decision. */
  bands?: BudgetBand[];
  /** Budget share one budget burn may consume before a postmortem is required. */
  postmortemAbove?: number;
}
export interface ErrorBudgetDecision {
  /** The agreed response level for the remaining budget, when bands apply. */
  band?: { name: string; below: number; response: string };
  /** Budget burns whose postmortem the policy requires, none published yet. */
  requiredPostmortems?: {
    burnId: string;
    title: string;
    consumed: number;
    threshold: number;
  }[];
  /** Open budget burn action items on this SLO that are past due. */
  overdueActionItems?: {
    burnId: string;
    burnTitle: string;
    id: string;
    title: string;
    owner?: string;
    due: string;
  }[];
  evidence?: {
    coverage: number;
    total: number;
    minimumEvents: number;
    freshness: MeasurementQuality["freshness"];
    checks: MeasurementQuality["checks"];
  };
  apiVersion: string;
  tenant: string;
  sloId: string;
  revision: number;
  definitionDigest: string;
  sourceDigest: string;
  policyDigest?: string;
  observedAt: string;
  evaluatedAt: string;
  state:
    | "not_configured"
    | "insufficient_evidence"
    | "review_required"
    | "blocked"
    | "proceed";
  reasonCodes: string[];
  message: string;
  owner?: string;
  runbookURL?: string;
  budgetRemainingFraction: number | null;
  qualityState: string;
  advisory: boolean;
}
export interface CustomerPolicy {
  label: string;
  customers: { value: string; name?: string; target?: number }[];
}
export interface CustomerResult {
  name: string;
  alias: string;
  state:
    | "observed"
    | "low_traffic"
    | "no_traffic"
    | "missing_numerator"
    | "no_series";
  good: number | null;
  total: number;
  target: number;
  reliability: number | null;
  burnRate: number | null;
  budgetRemainingFraction: number | null;
  maskedByAggregate: boolean;
}
export interface CustomerReport {
  sloId: string;
  revision: number;
  tenant: string;
  state: "available" | "unavailable" | "unsupported" | "not_configured";
  message: string;
  at: string;
  windowSeconds: number;
  label?: string;
  serviceBurnRate: number | null;
  items: CustomerResult[];
  limitations: string[];
}
/** Judge intervals by exactly one rule: errorRate (good-minute) or minGoodEvents (throughput). */
export interface BadIntervalPolicy {
  /** Good-minute: an interval is bad when its error rate exceeds this fraction (0 to 1, exclusive). */
  errorRate?: number;
  /** Good-minute: intervals with fewer events are not judged (at least one event is always required). */
  minEvents?: number;
  /** Throughput: an interval is good when it records at least this many good events. */
  minGoodEvents?: number;
}
export interface SLO {
  /** Opt-in per-customer reporting for an explicit allowlist. */
  customers?: CustomerPolicy;
  /** When set, the SLO counts judged intervals instead of events. */
  badInterval?: BadIntervalPolicy;
  /** Classification labels (team, product, ...); they never change measurement. */
  labels?: Record<string, string>;
  retirement?: import("./retirement").RetirementState;
  errorBudgetPolicy?: ErrorBudgetPolicy;
  quality?: MeasurementQualityPolicy;
  lifecycle?: SLOLifecycle;
  intent?: import("./intent").IntentSpec;
  measurement?: MeasurementSpec;
  providerWindow?: {
    goodSelector: string;
    /** Sessions only: good is the total minus this event counter. */
    badSelector?: string;
    totalSelector: string;
    scrapeIntervalSeconds: number;
  };
  measurementBinding?: { name: string; revision: number; digest: string };
  source?: string;
  revision?: number;
  id: string;
  project: string;
  service: string;
  name: string;
  target: number;
  windowSeconds: number;
  stepSeconds: number;
  queryLanguage?: string;
  goodQuery?: string;
  totalQuery?: string;
  policies?: BurnRatePolicy[];
  policy?: BurnRatePolicy;
}
export interface Snapshot {
  sloId: string;
  at: string;
  from: string;
  good: number;
  total: number;
  bad: number;
  coverage: number;
  reliability: number | null;
  budgetRemainingFraction: number | null;
  burnRate: number | null;
  dataStatus: string;
  alert: {
    suppressedReason?: string;
    phase: string;
    policies?: Record<
      string,
      { phase: string; severity: string; policy: string }
    >;
  };
}
export interface Objective {
  budgetDecision?: ErrorBudgetDecision;
  quality?: MeasurementQuality;
  collection?: {
    state: string;
    points: number;
    completedAt?: string;
    sloRevision?: number;
  };
  measurementHealth?: {
    state: string;
    message: string;
    checkedAt: string;
    evaluationBlocked: boolean;
  };
  slo: SLO;
  status: Snapshot;
}
export interface Link {
  id: string;
  dimension: string;
  required: boolean;
}
export interface Step {
  id: string;
  name: string;
  actor: "user" | "service" | "agent" | "human";
  dependsOn?: string[];
  sloRefs: string[];
}
export interface Manifest {
  apiVersion: string;
  kind: string;
  metadata: { name: string; project: string };
  spec: {
    displayName: string;
    description: string;
    owner: string;
    criticality: string;
    slos: Link[];
    steps: Step[];
    agentic?: {
      successDefinition: string;
      maxDurationSeconds?: number;
      maxCostUSD?: number;
      maxSteps?: number;
      approvalRequired: boolean;
    };
    runObjective?: { target: number; windowSeconds: number; minRuns: number };
  };
}
export interface JourneyRunObjective {
  state: "available" | "no_runs" | "insufficient_runs";
  target: number;
  windowSeconds: number;
  minRuns: number;
  from: string;
  to: string;
  passed: number;
  failed: number;
  violated: number;
  unjudged: number;
  otherRevision: number;
  judged: number;
  reliability: number | null;
  burnRate: number | null;
  budgetRemainingFraction: number | null;
  truncated: boolean;
  limitations: string[];
}
export interface Revision {
  manifest: Manifest;
  revision: number;
  digest: string;
  appliedAt: string;
}
export interface Journey {
  resource: Revision;
  health: Health;
  links: { link: Link; slo: SLO; status: Snapshot; health: Health }[];
  reasons: string[];
  runObjective?: JourneyRunObjective;
}
export interface Run {
  evidence: {
    id: string;
    journeyRevision: number;
    startedAt: string;
    finishedAt: string;
    outcome: string;
    costUSD?: number;
    steps?: number;
    approvalObserved?: boolean;
    policyViolations?: string[];
  };
  journeyId: string;
  contractDigest: string;
  verdict: string;
  findings: string[];
  receivedAt: string;
}
export interface Delivery {
  event: {
    configRevision?: number;
    id: string;
    sloId: string;
    kind: string;
    time: string;
    shortBurn: number;
    longBurn: number;
  };
  status: string;
  attempts: number;
  lastError?: string;
}
export interface Workspace {
  mode: string;
  /** A retired tenant stays readable and refuses changes. */
  retired?: boolean;
  prometheusConfigured: boolean;
  journeysConfigured: boolean;
  tenant: { id: string; name: string };
  connections?: { id: string; kind: string }[];
  source: {
    kind: string;
    configured: boolean;
    connectionCount?: number;
  };
  role: Role;
  workflowsConfigured: boolean;
  replayCaptureEnabled?: boolean;
  /** Gated experimental features this server has turned on. */
  features?: string[];
}
export type Role = "owner" | "editor" | "agent" | "viewer";
export interface Tenant {
  id: string;
  name: string;
  role: Role;
  /** A retired tenant stays readable and refuses changes. */
  retired?: boolean;
}
export interface RequestScope {
  token: string;
  tenant: string;
  role: Role;
  signal: AbortSignal;
  csrfToken?: string;
}
export interface TenantSession extends RequestScope {
  close: () => void;
}
export function createTenantSession(
  token: string,
  tenant: string,
  role: Role,
  csrfToken?: string,
): TenantSession {
  if (!tenant) throw new Error("Select a tenant before making a request");
  const controller = new AbortController();
  return {
    token,
    tenant,
    role,
    csrfToken,
    signal: controller.signal,
    close: () => controller.abort(),
  };
}
export interface Data {
  journeys: Journey[];
  objectives: Objective[];
  events: Delivery[];
  workspace: Workspace;
}
export interface Plan {
  action: string;
  expectedRevision: number;
  digest: string;
  manifest: Manifest;
  previous?: Revision;
}
export interface Point {
  time: string;
  good: number;
  total: number;
}
export interface Skill {
  id: string;
  version: string;
  name: string;
  description: string;
  digest: string;
  instructions: string;
}
export interface WorkflowRecord {
  id: string;
  kind: "investigate" | "propose_journey";
  state:
    | "completed"
    | "awaiting_approval"
    | "approved"
    | "applied"
    | "rejected"
    | "conflicted";
  version: number;
  skill: { id: string; version: string; digest: string };
  journeyId?: string;
  note: string;
  createdAt: string;
  updatedAt: string;
  findings: {
    code: string;
    severity: "info" | "warning" | "critical";
    resource: string;
    message: string;
  }[];
  proposal?: Plan;
  applied?: Revision;
  decision?: { action: string; reason: string; at: string };
  error?: string;
}
export function workflowDecision(
  workflow: WorkflowRecord,
  action: "approve" | "reject",
  reason: string,
) {
  return {
    expectedVersion: workflow.version,
    reason:
      workflow.state === "approved"
        ? (workflow.decision?.reason ?? "")
        : reason,
    ...(action === "approve" ? { digest: workflow.proposal?.digest } : {}),
  };
}
export class APIError extends Error {
  status: number;
  constructor(status: number, message: string) {
    super(message);
    this.status = status;
  }
}
async function request<T>(
  path: string,
  token: string,
  options: RequestInit = {},
): Promise<T> {
  return (await requestPage<T>(path, token, options)).data;
}
// requestPage also returns the next page's path from a Link: rel="next"
// header, which list endpoints send while more items remain.
async function requestPage<T>(
  path: string,
  token: string,
  options: RequestInit = {},
): Promise<{ data: T; next: string | null }> {
  options.signal?.throwIfAborted();
  const headers = new Headers(options.headers);
  if (options.body && !headers.has("Content-Type"))
    headers.set("Content-Type", "application/json");
  if (token) headers.set("Authorization", `Bearer ${token}`);
  const response = await observedFetch(path, {
    ...options,
    credentials: "same-origin",
    headers,
  });
  options.signal?.throwIfAborted();
  if (!response.ok) {
    if (
      (response.status === 401 || response.status === 403) &&
      typeof window !== "undefined" &&
      path.startsWith("/api/") &&
      path !== "/api/tenants"
    )
      window.dispatchEvent(new CustomEvent("nines-access-changed"));
    let message = `Request failed (${response.status})`;
    try {
      const body = await response.json();
      if (typeof body.error === "string") message = body.error;
      else if (typeof body.error?.message === "string")
        message = body.error.message;
    } catch {
      /* Non-JSON error response. */
    }
    options.signal?.throwIfAborted();
    throw new APIError(response.status, message);
  }
  const result = (await response.json()) as T;
  options.signal?.throwIfAborted();
  return { data: result, next: nextLink(response.headers?.get?.("Link")) };
}
// nextLink reads the rel="next" target of a Link header. Only same-origin API
// paths are followed.
export function nextLink(header: string | null | undefined): string | null {
  for (const part of (header ?? "").split(",")) {
    const match = /^\s*<([^>]*)>\s*;\s*rel="?next"?\s*$/.exec(part);
    if (match && match[1].startsWith("/api/")) return match[1];
  }
  return null;
}
export function discoverTenants(
  token: string,
  signal: AbortSignal,
): Promise<Tenant[]> {
  return request<Tenant[]>("/api/tenants", token, { signal });
}
export function api<T>(
  path: string,
  scope: RequestScope,
  options: RequestInit = {},
): Promise<T> {
  const headers = new Headers(options.headers);
  // A scope is immutable for its lifetime. Per-request options cannot override it.
  headers.set("X-Nines-Tenant", scope.tenant);
  if (!scope.token && scope.csrfToken)
    headers.set("X-CSRF-Token", scope.csrfToken);
  const signal = options.signal
    ? AbortSignal.any([scope.signal, options.signal])
    : scope.signal;
  return request<T>(path, scope.token, { ...options, headers, signal });
}
// apiAll reads every page of a list endpoint by following its next links. Each
// request is bounded on the server; the portal still needs the whole list for
// tenant-wide counts.
export async function apiAll<T>(
  path: string,
  scope: RequestScope,
  options: RequestInit = {},
): Promise<T[]> {
  const headers = new Headers(options.headers);
  headers.set("X-Nines-Tenant", scope.tenant);
  if (!scope.token && scope.csrfToken)
    headers.set("X-CSRF-Token", scope.csrfToken);
  const signal = options.signal
    ? AbortSignal.any([scope.signal, options.signal])
    : scope.signal;
  const out: T[] = [];
  let next: string | null = path;
  for (let pages = 0; next; pages++) {
    if (pages >= 1000) throw new Error(`Too many pages from ${path}`);
    const page: { data: T[]; next: string | null } = await requestPage<T[]>(
      next,
      scope.token,
      { ...options, headers, signal },
    );
    out.push(...page.data);
    next = page.next;
  }
  return out;
}
export async function loadData(
  scope: RequestScope,
  signal: AbortSignal,
): Promise<Data> {
  const [journeys, objectives, events, workspace] = await Promise.all([
    apiAll<Journey>("/api/journeys", scope, { signal }),
    apiAll<Objective>("/api/slos", scope, { signal }),
    api<Delivery[]>("/api/events", scope, { signal }),
    api<Workspace>("/api/workspace", scope, { signal }),
  ]);
  return { journeys, objectives, events, workspace };
}
export function healthOf(s: Snapshot): Health {
  if (
    s.alert.phase === "firing" ||
    (s.budgetRemainingFraction !== null && s.budgetRemainingFraction <= 0)
  )
    return "degraded";
  if (s.reliability === null || s.coverage < 1) return "unknown";
  if (s.alert.phase === "pending" || (s.burnRate !== null && s.burnRate > 1))
    return "at_risk";
  return "healthy";
}
export function percent(n: number | null | undefined, digits = 2) {
  return n == null ? "N/A" : `${(n * 100).toFixed(digits)}%`;
}
export function date(s: string) {
  return new Date(s).toLocaleString(undefined, {
    month: "short",
    day: "numeric",
    hour: "2-digit",
    minute: "2-digit",
  });
}
export function message(e: unknown) {
  return e instanceof Error ? e.message : "Something went wrong";
}
// Stable topological layers preserve parallel branches, independent of input order.
export function stepLayers(steps: Step[]): Step[][] {
  const done = new Set<string>();
  const layers: Step[][] = [];
  while (done.size < steps.length) {
    const next = steps.filter(
      (s) => !done.has(s.id) && (s.dependsOn ?? []).every((d) => done.has(d)),
    );
    if (!next.length) return [...layers, steps.filter((s) => !done.has(s.id))];
    layers.push(next);
    next.forEach((s) => done.add(s.id));
  }
  return layers;
}

export interface AuthInfo {
  enabled: boolean;
  authenticated: boolean;
  csrfToken?: string;
  actor?: {
    id: string;
    name: string;
    kind: string;
    provider?: string;
    identitySubject?: string;
    platformAdmin?: boolean;
    expiresAt?: string;
  };
  providers: { id: string; name: string; type: "oidc" | "ldap" | "local" }[];
}
export function authSession(signal?: AbortSignal): Promise<AuthInfo> {
  return request<AuthInfo>("/auth/session", "", { signal });
}
export function authAction<T>(
  path: string,
  csrfToken: string,
  body?: unknown,
): Promise<T> {
  return request<T>(path, "", {
    method: "POST",
    headers: { "X-CSRF-Token": csrfToken },
    ...(body === undefined ? {} : { body: JSON.stringify(body) }),
  });
}
export function canEdit(scope: RequestScope): boolean {
  return scope.role === "owner" || scope.role === "editor";
}
