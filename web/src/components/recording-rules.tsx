import { NativeSLOResults } from "./native-slo-results";
import { useEffect, useRef, useState } from "react";
import { api, message, percent, type RequestScope, type SLO } from "@/lib/api";
import { duration } from "@/lib/history";
import { Button } from "@/components/ui/button";
import { Card, CardContent } from "@/components/ui/card";
import { Badge } from "@/components/ui/badge";
import { Tabs, TabsContent, TabsList, TabsTrigger } from "@/components/ui/tabs";
import {
  Table,
  TableBody,
  TableCell,
  TableHead,
  TableHeader,
  TableRow,
} from "@/components/ui/table";
import { type Stage } from "./integration-status";

interface Rule {
  record?: string;
  alert?: string;
  expr: string;
  for?: string;
  labels: Record<string, string>;
  annotations?: Record<string, string>;
}
interface NativeQueries {
  goodEvents: { nrql: string; accountId: number };
  validEvents: { nrql: string; accountId: number };
  indicator: { nrql: string; accountId: number };
}
interface Plan {
  nativeNewRelic?: {
    origin: string;
    entityGUID: string;
    nativeID?: string;
    nativeGUID?: string;
    url?: string;
    matches: boolean;
    warnings: string[];
    resultQueries?: NativeQueries;
  };
  digest: string;
  yaml: string;
  resourceYAML?: string;
  nativeDatadog?: {
    origin: string;
    nativeID?: string;
    url?: string;
    matches: boolean;
    warnings: string[];
  };
  nativeGoogleCloud?: {
    origin: string;
    priorDigest?: string;
    matches: boolean;
    warnings: string[];
  };
  nativeSLO?: {
    origin: string;
    priorVersion?: string;
    matches: boolean;
    warnings: string[];
  };
  sloRevision: number;
  group: { name: string; interval: string; rules: Rule[] };
  target: {
    connection: string;
    kind: string;
    queryURL: string;
    rulerURL?: string;
    mimirOrgID?: string;
    namespace: string;
    directory?: string;
    reload?: boolean;
    autoDeploy?: boolean;
    publisher?: string;
    providerKind?: string;
    dataset?: string;
    newRelicAccountID?: string;
    newRelicEntityGUID?: string;
    googleProjectID?: string;
    googleServiceID?: string;
  };
}
export function RecordingRules({
  slo,
  scope,
  onConnections,
  onApplied,
}: {
  slo: SLO;
  scope: RequestScope;
  onConnections: () => void;
  onApplied?: () => void;
}) {
  const applyRequest = useRef<AbortController | null>(null);
  const [plan, setPlan] = useState<Plan | null>(null);
  const [loading, setLoading] = useState(true);
  const [deploying, setDeploying] = useState(false);
  const [error, setError] = useState("");
  const [result, setResult] = useState<RuleApplyResult | null>(null);
  const [refresh, setRefresh] = useState(0);
  const [stale, setStale] = useState(false);
  useEffect(() => {
    const controller = new AbortController();
    applyRequest.current?.abort();
    setDeploying(false);
    setLoading(true);
    setError("");
    setResult(null);
    setPlan(null);
    setStale(false);
    api<Plan>(`/api/slos/${slo.id}/rules/plan`, scope, {
      method: "POST",
      signal: controller.signal,
    })
      .then((value) => {
        if (!controller.signal.aborted) setPlan(value);
      })
      .catch((e: unknown) => {
        if (!controller.signal.aborted) setError(message(e));
      })
      .finally(() => {
        if (!controller.signal.aborted) setLoading(false);
      });
    return () => {
      controller.abort();
      applyRequest.current?.abort();
    };
  }, [slo.id, slo.revision, scope, refresh]);
  async function deploy(withdraw = false) {
    if (!plan || stale) return;
    const request = new AbortController();
    applyRequest.current = request;
    setDeploying(true);
    setError("");
    setResult(null);
    try {
      const response = await api<RuleApplyResult>(
        `/api/slos/${slo.id}/rules/${withdraw ? "withdraw" : "apply"}`,
        scope,
        {
          method: "POST",
          body: JSON.stringify({ expectedDigest: plan.digest }),
          signal: request.signal,
        },
      );
      if (!request.signal.aborted) {
        setResult(response);
        if (
          withdraw ||
          plan.nativeSLO ||
          plan.nativeGoogleCloud ||
          plan.nativeDatadog ||
          plan.nativeNewRelic
        )
          setStale(true);
        onApplied?.();
      }
    } catch (e) {
      if (request.signal.aborted) return;
      setError(message(e));
      setStale(true);
    } finally {
      if (!request.signal.aborted) setDeploying(false);
    }
  }
  const recordings = plan?.group.rules.filter((r) => r.record) ?? [];
  const alerts = plan?.group.rules.filter((r) => r.alert) ?? [];
  const policies = slo.policies ?? (slo.policy ? [slo.policy] : []);
  const destination =
    plan?.target.kind === "operator"
      ? `${plan.target.namespace}/ServiceLevelObjective/${slo.id}`
      : plan?.target.kind === "prometheus"
        ? `${plan.target.directory?.replace(/\/$/, "")}/${plan.target.namespace}-${plan.group.name}.yaml`
        : plan
          ? `${plan.target.rulerURL?.replace(/\/$/, "")}/config/v1/rules/${encodeURIComponent(plan.target.namespace)}`
          : "";
  const nativePublication =
    plan?.nativeSLO ??
    plan?.nativeGoogleCloud ??
    plan?.nativeDatadog ??
    plan?.nativeNewRelic;
  const isNewRelic = plan?.target.kind === "newrelic";
  const nativeQueries =
    result?.nativeQueries ?? plan?.nativeNewRelic?.resultQueries;
  const isDatadog = plan?.target.kind === "datadog";
  const isGoogle = plan?.target.kind === "googlecloud";
  if (plan && nativePublication) {
    return (
      <div className="space-y-4">
        <Card className="gap-0 py-0">
          <div className="panel-header">
            <h2 className="section-label">
              {isNewRelic
                ? "New Relic native SLO"
                : isDatadog
                  ? "Datadog native SLO"
                  : isGoogle
                    ? "Google Cloud native SLO"
                    : "Dash0 native SLO"}
            </h2>
            <Button variant="outline" size="sm" onClick={onConnections}>
              Telemetry connections
            </Button>
          </div>
          <CardContent className="space-y-5 p-5">
            <dl className="grid gap-4 text-sm sm:grid-cols-2">
              {Object.entries({
                Connection: plan.target.connection,
                ...(isNewRelic
                  ? {
                      Account: plan.target.newRelicAccountID ?? "Unavailable",
                      "Associated entity":
                        plan.target.newRelicEntityGUID ?? "Unavailable",
                      "Native SLO ID":
                        plan.nativeNewRelic?.nativeID ??
                        "Assigned after publication",
                      "Current revision": nativePublication.matches
                        ? "Stored"
                        : "New resource",
                    }
                  : isDatadog
                    ? {
                        "Ownership scope": plan.target.namespace,
                        "Native SLO ID":
                          plan.nativeDatadog?.nativeID ??
                          "Assigned after publication",
                        "Current revision": nativePublication.matches
                          ? "Stored"
                          : "New resource",
                      }
                    : isGoogle
                      ? {
                          Project: plan.target.googleProjectID ?? "Unavailable",
                          "Ownership scope": plan.target.namespace,
                          Service: plan.target.googleServiceID ?? "Unavailable",
                          Resource: nativePublication.origin,
                          "Native revision": nativePublication.matches
                            ? "Stored"
                            : "New resource",
                        }
                      : {
                          Dataset: plan.target.dataset ?? "Unavailable",
                          Origin: nativePublication.origin,
                          "Upstream version":
                            plan.nativeSLO?.priorVersion ?? "New resource",
                        }),
              }).map(([label, value]) => (
                <div key={label} className="min-w-0">
                  <dt className="text-xs text-muted-foreground">{label}</dt>
                  <dd className="mt-1 break-all font-medium">{value}</dd>
                </div>
              ))}
            </dl>
            <section className="space-y-2" aria-label="Publication scope">
              <h3 className="text-sm font-semibold">
                Review evaluation differences
              </h3>
              <ul className="list-disc space-y-2 pl-5 text-sm leading-6 text-muted-foreground">
                {nativePublication.warnings.map((warning) => (
                  <li key={warning}>{warning}</li>
                ))}
              </ul>
            </section>
            <p className="text-sm leading-6 text-muted-foreground">
              {isNewRelic
                ? "Publication creates an immutable New Relic event-count SLI/SLO on the configured entity. Older revisions are retained. Native derived metrics need fresh telemetry; no alert conditions or notifications are created."
                : isDatadog
                  ? "Publication creates an immutable Datadog metric SLO revision. Older revisions are retained. Nines collection and burn alerts remain independent; native monitors are not created. Verify provider removal checks manual removal without issuing a delete."
                  : isGoogle
                    ? "Publication creates an immutable Google Cloud SLO revision. Older native revisions are retained. Nines collection and burn alerts run independently; native alert policies are not published. Verify provider removal confirms manual removal without issuing a delete."
                    : "Publication stores an OpenSLO definition in Dash0. Nines collection and burn alerts run independently. Native Dash0 check rules are not published by this action. Withdrawal disables the owned SLO and retains its definition."}
            </p>
            <div className="flex flex-wrap gap-2">
              <Button
                variant="outline"
                size="sm"
                disabled={deploying}
                onClick={() => setRefresh((n) => n + 1)}
              >
                Refresh plan
              </Button>
              <Button
                size="sm"
                disabled={deploying || stale || scope.role !== "owner"}
                onClick={() => void deploy()}
              >
                {deploying ? "Applying..." : "Publish reviewed SLO"}
              </Button>
              <Button
                variant="outline"
                size="sm"
                disabled={deploying || stale || scope.role !== "owner"}
                onClick={() => void deploy(true)}
              >
                {isGoogle || isDatadog || isNewRelic
                  ? "Verify provider removal"
                  : "Disable reviewed SLO"}
              </Button>
            </div>
            {scope.role !== "owner" ? (
              <p className="text-sm text-muted-foreground">
                An owner role is required for native SLO publication controls.
              </p>
            ) : null}
            {error ? (
              <p role="alert" className="text-sm text-destructive">
                {error} Refresh the plan before retrying.
              </p>
            ) : null}
            {stale ? (
              <p role="status" className="text-sm text-muted-foreground">
                {isGoogle || isDatadog || isNewRelic
                  ? "Refresh the plan to review the current native resource before another action."
                  : "Refresh the plan to review the current upstream version before another action."}
              </p>
            ) : null}
            {plan.nativeNewRelic?.url ? (
              <a
                className="text-sm underline underline-offset-4"
                href={plan.nativeNewRelic.url}
                target="_blank"
                rel="noreferrer"
              >
                Open native SLO in New Relic
              </a>
            ) : null}
            {nativeQueries ? (
              <section aria-label="New Relic SLI queries" className="space-y-3">
                <h3 className="text-sm font-semibold">
                  Inspect native SLI metrics
                </h3>
                <p className="text-sm leading-6 text-muted-foreground">
                  Run these provider-generated queries in the configured New
                  Relic account. Derived metrics need fresh events after
                  publication; empty results do not establish health.
                </p>
                {(
                  [
                    ["Good events", nativeQueries.goodEvents],
                    ["Valid events", nativeQueries.validEvents],
                    ["SLI ratio", nativeQueries.indicator],
                  ] as const
                ).map(([label, query]) => (
                  <details key={label} className="space-y-2">
                    <summary className="cursor-pointer text-sm font-medium">
                      {label}
                    </summary>
                    <pre
                      className="code-block max-h-48 overflow-auto"
                      tabIndex={0}
                      aria-label={`New Relic ${label} query`}
                    >
                      {query.nrql}
                    </pre>
                  </details>
                ))}
              </section>
            ) : null}
            {plan.nativeDatadog?.url ? (
              <a
                className="text-sm underline underline-offset-4"
                href={plan.nativeDatadog.url}
                target="_blank"
                rel="noreferrer"
              >
                Open native SLO in Datadog
              </a>
            ) : null}
            {result ? <RuleApplyEvidence result={result} /> : null}
          </CardContent>
        </Card>
        {isDatadog || isNewRelic ? (
          <NativeSLOResults
            key={`${slo.id}-${slo.revision}`}
            slo={slo}
            scope={scope}
            provider={isDatadog ? "datadog" : "newrelic"}
          />
        ) : null}

        <Card className="gap-0 py-0">
          <div className="panel-header">
            <h2 className="section-label">
              {isNewRelic
                ? "New Relic SLO document"
                : isDatadog
                  ? "Datadog SLO document"
                  : isGoogle
                    ? "Google Cloud SLO document"
                    : "OpenSLO document"}
            </h2>
          </div>
          <CardContent className="min-w-0 space-y-3 p-5">
            <pre
              className="code-block max-h-96 overflow-auto"
              tabIndex={0}
              aria-label={
                isNewRelic
                  ? "Reviewed New Relic SLO YAML"
                  : isDatadog
                    ? "Reviewed Datadog SLO YAML"
                    : isGoogle
                      ? "Reviewed Google Cloud SLO YAML"
                      : "Reviewed OpenSLO YAML"
              }
            >
              {plan.yaml}
            </pre>
            <p className="break-all text-xs text-muted-foreground">
              SLO revision {plan.sloRevision} · plan digest{" "}
              <span className="font-mono">{plan.digest}</span>
            </p>
          </CardContent>
        </Card>
      </div>
    );
  }
  return (
    <div className="space-y-4">
      <div className="panel-grid">
        <Card className="gap-0 py-0">
          <div className="panel-header">
            <h2 className="section-label">Rule destination</h2>
            <Button variant="ghost" size="sm" onClick={onConnections}>
              Telemetry connections
            </Button>
          </div>
          <CardContent className="space-y-3 p-5">
            <dl className="grid gap-4 text-sm sm:grid-cols-2">
              {Object.entries({
                Connection: plan?.target.connection ?? slo.source ?? "primary",
                Engine:
                  (plan?.target.kind === "operator"
                    ? `Kubernetes operator (${plan.target.providerKind})`
                    : plan?.target.kind) ??
                  (loading ? "Preparing plan" : "Unavailable"),
                Namespace:
                  plan?.target.namespace ??
                  (loading ? "Preparing plan" : "Unavailable"),
                ...(plan?.target.kind === "operator"
                  ? { Publisher: plan.target.publisher ?? "Unavailable" }
                  : {
                      "Mimir tenant":
                        plan?.target.mimirOrgID ??
                        (plan
                          ? "Not applicable"
                          : loading
                            ? "Preparing plan"
                            : "Unavailable"),
                    }),
              }).map(([label, value]) => (
                <div key={label}>
                  <dt className="text-xs text-muted-foreground">{label}</dt>
                  <dd className="mt-1 break-all font-medium">{value}</dd>
                </div>
              ))}
            </dl>
            <p className="text-xs leading-5 text-muted-foreground">
              The SLO's source selects the dataset and server-configured rule
              destination. Recording and alerting rules are deployed together in
              one owned rule group.{" "}
              {plan?.target.autoDeploy
                ? "Automatic deployment is enabled. Saved SLO revisions reconcile in the background, with retries and periodic drift checks. See Integration status for progress and pause controls."
                : "Manual deployment is configured. Review and apply this plan explicitly."}
              {plan
                ? plan.target.kind === "operator"
                  ? " Reviewed apply publishes a Kubernetes SLO; the operator owns provider rule reconciliation. The namespace, publisher and service account are configured by the administrator."
                  : plan.target.kind === "mimir"
                    ? " Mimir activates the stored group through its ruler."
                    : plan.target.reload
                      ? " Automatic Prometheus reload is enabled after reviewed apply."
                      : " Automatic reload is disabled. Arrange a Prometheus reload after writing the file."
                : ""}
            </p>
          </CardContent>
        </Card>
        <Card className="gap-0 py-0">
          <div className="panel-header">
            <h2 className="section-label">Burn-rate alert policies</h2>
            <Badge variant="secondary">
              {policies.length
                ? `${policies.length} configured`
                : "No policies"}
            </Badge>
          </div>
          <CardContent className="space-y-3 p-5">
            {policies.length ? (
              <div className="space-y-4">
                {policies.map((policy, i) => (
                  <div
                    key={policy.name ?? i}
                    className="space-y-2 border-b pb-3 last:border-0"
                  >
                    <p className="text-sm font-medium">
                      {policy.name ?? "Primary"}{" "}
                      <Badge variant="outline">
                        {policy.severity ?? "critical"}
                      </Badge>
                    </p>
                    <dl className="grid grid-cols-2 gap-2 text-xs">
                      {Object.entries({
                        "Short / long window": `${duration(policy.shortWindowSeconds)} / ${duration(policy.longWindowSeconds)}`,
                        "Burn threshold": `${policy.burnRate}×`,
                        Pending: duration(policy.forSeconds),
                        Coverage: percent(policy.minCoverage, 1),
                      }).map(([label, value]) => (
                        <div key={label}>
                          <dt className="text-muted-foreground">{label}</dt>
                          <dd className="mt-1">{value}</dd>
                        </div>
                      ))}
                    </dl>
                  </div>
                ))}
                <p className="text-xs text-muted-foreground">
                  Every policy requires both burn windows and sufficient
                  coverage. Severity labels support external notification
                  routing.
                </p>
              </div>
            ) : (
              <p className="text-sm text-muted-foreground">
                Add alert policies in Configuration. Recording rules can be
                deployed without alerts.
              </p>
            )}
          </CardContent>
        </Card>
      </div>
      <Card className="gap-0 py-0">
        <div className="panel-header">
          <h2 className="section-label">Generated rules</h2>
          <div className="flex flex-wrap gap-2">
            <Button
              variant="outline"
              size="sm"
              disabled={loading || deploying}
              onClick={() => setRefresh((n) => n + 1)}
            >
              {loading ? "Preparing plan…" : "Refresh plan"}
            </Button>
            {plan ? (
              <Button
                size="sm"
                disabled={
                  loading || deploying || stale || scope.role !== "owner"
                }
                onClick={() => void deploy()}
              >
                {deploying ? "Applying..." : "Apply reviewed rules"}
              </Button>
            ) : null}
            {plan ? (
              <Button
                variant="outline"
                size="sm"
                disabled={
                  loading || deploying || stale || scope.role !== "owner"
                }
                onClick={() => void deploy(true)}
              >
                Withdraw reviewed rules
              </Button>
            ) : null}
          </div>
        </div>
        <CardContent className="space-y-4 p-5">
          {error ? (
            <p
              role="alert"
              className="rounded-md border border-amber-200 bg-amber-50 p-3 text-sm text-amber-900"
            >
              {error}
              {stale
                ? " Refresh the plan before retrying."
                : " Review the selected connection and SLO queries in Telemetry connections and Configuration."}
            </p>
          ) : null}
          {result ? <RuleApplyEvidence result={result} /> : null}
          {loading ? (
            <p role="status" className="empty-state">
              Preparing rule definitions and destination…
            </p>
          ) : plan ? (
            <>
              <dl className="grid gap-3 text-xs sm:grid-cols-2">
                <div>
                  <dt className="text-muted-foreground">
                    Rule group · evaluation interval
                  </dt>
                  <dd className="mt-1 break-all font-mono">
                    {plan.group.name} · {plan.group.interval}
                  </dd>
                </div>
                <div>
                  <dt className="text-muted-foreground">
                    Metrics dataset · query endpoint
                  </dt>
                  <dd className="mt-1 break-all">
                    {plan.target.queryURL}
                    {plan.target.mimirOrgID
                      ? ` · tenant ${plan.target.mimirOrgID}`
                      : ""}
                  </dd>
                </div>
                <div className="sm:col-span-2">
                  <dt className="text-muted-foreground">
                    {plan.target.kind === "operator"
                      ? "Kubernetes SLO resource"
                      : plan.target.kind === "mimir"
                        ? "Ruler namespace endpoint"
                        : "Prometheus rule file"}
                  </dt>
                  <dd className="mt-1 break-all font-mono">{destination}</dd>
                </div>
              </dl>
              <Tabs defaultValue="recording" className="min-w-0">
                <TabsList>
                  <TabsTrigger value="recording">
                    Recording rules ({recordings.length})
                  </TabsTrigger>
                  <TabsTrigger value="alerting">
                    Alerting rules ({alerts.length})
                  </TabsTrigger>
                  {plan.resourceYAML ? (
                    <TabsTrigger value="resource">Kubernetes YAML</TabsTrigger>
                  ) : null}
                  <TabsTrigger value="yaml">
                    {plan.resourceYAML ? "Rule preview YAML" : "YAML"}
                  </TabsTrigger>
                </TabsList>
                <TabsContent value="recording" className="h-96 overflow-auto">
                  <div className="h-full overflow-auto rounded-md border">
                    <Table>
                      <TableHeader>
                        <TableRow>
                          <TableHead className="max-w-none">Metric</TableHead>
                          <TableHead className="max-w-none">Window</TableHead>
                          <TableHead>Expression</TableHead>
                        </TableRow>
                      </TableHeader>
                      <TableBody>
                        {recordings.map((rule, i) => (
                          <TableRow key={i}>
                            {/* Astryx cells cap their width and break words
                                anywhere, which squeezed these columns to one
                                character; names and windows stay whole. */}
                            <TableCell className="max-w-none align-top whitespace-nowrap font-mono text-xs">
                              {rule.record}
                            </TableCell>
                            <TableCell className="max-w-none align-top whitespace-nowrap text-xs">
                              {rule.labels.window ?? "Interval"}
                            </TableCell>
                            <TableCell className="min-w-64 align-top whitespace-normal break-words font-mono text-xs leading-5">
                              {rule.expr}
                            </TableCell>
                          </TableRow>
                        ))}
                      </TableBody>
                    </Table>
                  </div>
                </TabsContent>
                <TabsContent
                  value="alerting"
                  className="h-96 space-y-4 overflow-auto"
                >
                  {alerts.length ? (
                    alerts.map((rule) => (
                      <div key={rule.alert} className="space-y-3">
                        <h3 className="text-sm font-semibold">{rule.alert}</h3>
                        <p className="text-sm text-muted-foreground">
                          {rule.annotations?.summary} · pending{" "}
                          {rule.for ?? "0s"}
                        </p>
                        <pre className="code-block">{rule.expr}</pre>
                        <dl className="flex flex-wrap gap-x-5 gap-y-2 text-xs">
                          {Object.entries(rule.labels).map(([label, value]) => (
                            <div key={label}>
                              <dt className="text-muted-foreground">{label}</dt>
                              <dd className="mt-1 font-mono">{value}</dd>
                            </div>
                          ))}
                        </dl>
                      </div>
                    ))
                  ) : (
                    <p className="empty-state">
                      This rule plan contains no burn-rate alerts. Add an alert
                      policy to the SLO definition to generate them.
                    </p>
                  )}
                </TabsContent>
                {plan.resourceYAML ? (
                  <TabsContent value="resource" className="h-96 overflow-auto">
                    <pre className="code-block h-full max-h-full">
                      {plan.resourceYAML}
                    </pre>
                  </TabsContent>
                ) : null}
                <TabsContent value="yaml" className="h-96 overflow-auto">
                  <pre className="code-block h-full max-h-full">
                    {plan.yaml}
                  </pre>
                </TabsContent>
              </Tabs>
              {plan.resourceYAML ? (
                <p className="text-xs leading-5 text-muted-foreground">
                  Publish the Kubernetes resource through Nines so the reviewed
                  destination is recorded. A new resource receives its owner UID
                  at publication; generated rules are a preview until then.
                </p>
              ) : null}
              <p className="break-all text-xs text-muted-foreground">
                SLO revision {plan.sloRevision} · plan digest{" "}
                <span className="font-mono">{plan.digest}</span>
              </p>
              {scope.role !== "owner" ? (
                <p className="text-xs text-muted-foreground">
                  An owner role is required for manual deployment and automation
                  controls. Automatic deployment follows the telemetry
                  connection policy for saved definitions.
                </p>
              ) : null}
            </>
          ) : (
            <p className="empty-state">
              No deployable plan. Configure a rule destination and both
              interval-count queries to generate rules.
            </p>
          )}
        </CardContent>
      </Card>
      <Card className="gap-0 py-0">
        <div className="panel-header">
          <h2 className="section-label">
            Evaluation and notification delivery
          </h2>
          <Badge variant="outline">Check Integration status above</Badge>
        </div>
        <CardContent className="space-y-2 p-5 text-sm leading-6 text-muted-foreground">
          <p>
            Mimir evaluates the deployed group in its ruler and writes recorded
            series to the configured Mimir tenant. Prometheus requires the
            generated file in <code>rule_files</code> and a reload; remote-write
            routing is configured in Prometheus.
          </p>
          <p>
            Configure the ruler's Alertmanager integration and notification
            routes separately. The Nines alert activity view shows its own
            evaluator transitions; it does not ingest external ruler alerts. A
            successful deployment does not verify evaluation or delivery.
          </p>
        </CardContent>
      </Card>
    </div>
  );
}

interface RuleApplyResult {
  nativeQueries?: NativeQueries;
  nativeID?: string;
  nativeURL?: string;
  state: string;
  message: string;
  activation?: Stage;
  evaluation?: Stage;
}
export function RuleApplyEvidence({ result }: { result: RuleApplyResult }) {
  const saved =
    result.state === "submitted"
      ? "Published to Kubernetes"
      : result.state === "withdrawing"
        ? "Withdrawal pending"
        : result.state === "withdrawn"
          ? "Publication withdrawn"
          : result.state === "stored"
            ? "Native SLO stored"
            : result.state === "written"
              ? "File written"
              : result.state === "accepted" || result.state === "verified"
                ? "Stored in ruler"
                : result.state === "unchanged"
                  ? "Configuration unchanged"
                  : "Configuration result";
  const stateLabels: Record<string, string> = {
    accepted: "Accepted",
    verified: "Verified",
    failed: "Failed",
    blocked: "Blocked",
    manual: "Manual reload required",
    unknown: "Unverified",
    not_loaded: "Not loaded",
    evaluating: "Evaluating",
    pending: "Pending",
    out_of_date: "Out of date",
    stale: "Stale",
  };
  return (
    <div
      role="status"
      className="grid gap-4 rounded-md border p-4 text-sm md:grid-cols-3"
    >
      {result.nativeID ? (
        <div className="min-w-0 space-y-2 sm:col-span-3">
          <p className="break-all text-sm">Native SLO ID: {result.nativeID}</p>
          {result.nativeURL ? (
            <a
              className="text-sm underline underline-offset-4"
              href={result.nativeURL}
              target="_blank"
              rel="noreferrer"
            >
              Open native SLO
            </a>
          ) : null}
        </div>
      ) : null}
      {[
        {
          title: "Configuration",
          state: result.state,
          message: result.message,
          label: saved,
        },
        {
          ...result.activation,
          title: "Backend activation",
          label:
            stateLabels[result.activation?.state ?? "unknown"] ?? "Unverified",
        },
        {
          ...result.evaluation,
          title: "Runtime evaluation",
          label:
            stateLabels[result.evaluation?.state ?? "unknown"] ?? "Unverified",
        },
      ].map((stage) => (
        <div key={stage.title} className="min-w-0 space-y-2">
          <h3 className="font-medium">{stage.title}</h3>
          <Badge
            variant={
              stage.state === "failed" || stage.state === "blocked"
                ? "destructive"
                : "outline"
            }
          >
            {stage.label}
          </Badge>
          <p className="break-words text-xs leading-5 text-muted-foreground">
            {stage.message ?? "Check integration status for current evidence."}
          </p>
          {"nextAction" in stage && stage.nextAction ? (
            <p className="text-xs leading-5">Next step: {stage.nextAction}</p>
          ) : null}
        </div>
      ))}
    </div>
  );
}
