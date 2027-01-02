import { useEffect, useState } from "react";
import { RefreshCw } from "lucide-react";
import { Badge } from "@/components/ui/badge";
import { Button } from "@/components/ui/button";
import { Card } from "@/components/ui/card";
import {
  canEdit,
  message,
  type Journey,
  type Objective,
  type RequestScope,
} from "@/lib/api";
import {
  badEventsText,
  budgetText,
  coverageLabels,
  evidenceRange,
  detectionLag,
  formatTime,
  listIncidents,
  openedBy,
  saveActionItems,
  saveIncidentLinks,
  stateLabels,
  toolName,
  worstImpact,
  type ActionItem,
  type Incident,
  type IncidentLinks,
  type IncidentState,
} from "@/lib/incidents";
import { useResourceRoute } from "@/lib/navigation";
import { cn } from "@/lib/utils";
import { EvidenceLinks } from "./evidence-links";
import { ActionItemsEditor, IncidentLinksEditor } from "./incident-record";

function StateBadge({ state }: { state: IncidentState }) {
  return (
    <Badge
      variant={
        state === "detected"
          ? "destructive"
          : state === "resolved"
            ? "outline"
            : "secondary"
      }
    >
      {stateLabels[state]}
    </Badge>
  );
}

export function IncidentDetail({
  scope,
  incident,
  objectives,
  journeys = [],
  writable,
  busy,
  onSaveLinks,
  onSaveActionItems,
  onDefineSLO,
  onSLO,
  onJourney,
}: {
  scope: RequestScope;
  incident: Incident;
  objectives: Objective[];
  journeys?: Journey[];
  writable: boolean;
  busy: boolean;
  onSaveLinks: (links: IncidentLinks) => void;
  onSaveActionItems: (items: ActionItem[]) => void;
  onDefineSLO?: () => void;
  onSLO: (id: string) => void;
  onJourney: (id: string) => void;
}) {
  const name = (id: string) =>
    objectives.find((o) => o.slo.id === id)?.slo.name || id;
  return (
    <div className="space-y-6 p-4">
      <div className="flex flex-wrap items-start justify-between gap-3">
        <div className="min-w-0 space-y-2">
          <div className="flex flex-wrap items-center gap-2">
            <h2 className="section-label break-words">{incident.title}</h2>
            <StateBadge state={incident.state} />
          </div>
          <p className="text-xs text-muted-foreground">
            {openedBy(incident)} · {formatTime(incident.openedAt)} · revision{" "}
            {incident.revision}
          </p>
        </div>
      </div>

      <CoverageNote incident={incident} onDefineSLO={onDefineSLO} />

      {incident.postmortemRequirement ? (
        <PostmortemRequirementNote
          requirement={incident.postmortemRequirement}
        />
      ) : null}

      <IncidentLinksEditor
        incident={incident}
        writable={writable}
        busy={busy}
        onSave={onSaveLinks}
      />

      {incident.signals?.length ? (
        <section aria-labelledby="incident-signals">
          <h3 id="incident-signals" className="mb-2 text-sm font-medium">
            Alerts from other tools
          </h3>
          <ul className="space-y-2 text-sm">
            {incident.signals.map((s) => (
              <li key={s.source + s.key}>
                <span className="font-medium">{s.title}</span>{" "}
                <span className="text-xs text-muted-foreground">
                  {toolName(s.source)} ·{" "}
                  {s.firing
                    ? `firing since ${formatTime(s.firingSince)}`
                    : `resolved ${formatTime(s.clearedAt)}`}
                </span>
                {s.url ? (
                  <a
                    href={s.url}
                    target="_blank"
                    rel="noreferrer noopener"
                    className="ml-2 text-xs underline"
                  >
                    Open in {toolName(s.source)}
                  </a>
                ) : null}
              </li>
            ))}
          </ul>
        </section>
      ) : null}

      <section aria-labelledby="incident-impact">
        <h3 id="incident-impact" className="mb-2 text-sm font-medium">
          Impact
        </h3>
        {incident.slos.length === 0 ? (
          <p className="text-sm text-muted-foreground">
            No SLOs are linked to this burn, so Nines cannot measure its impact.
            Alerts on SLOs join it when they share a journey.
          </p>
        ) : (
          <div className="overflow-x-auto">
            <table className="w-full text-sm">
              <thead className="text-left text-xs text-muted-foreground">
                <tr>
                  <th className="py-1 pr-4 font-medium">SLO</th>
                  <th className="py-1 pr-4 font-medium">Impact started</th>
                  <th className="py-1 pr-4 font-medium">Alert</th>
                  <th className="py-1 pr-4 font-medium">Bad events</th>
                  <th className="py-1 pr-4 font-medium">Budget consumed</th>
                  <th className="py-1 font-medium">Data coverage</th>
                </tr>
              </thead>
              <tbody>
                {incident.slos.map((slo) => {
                  const impact = incident.impact.find(
                    (i) => i.sloId === slo.id,
                  );
                  const lag = detectionLag(slo, impact);
                  return (
                    <tr key={slo.id} className="border-t align-top">
                      <td className="py-2 pr-4">
                        <button
                          className="text-left underline-offset-2 hover:underline"
                          onClick={() => onSLO(slo.id)}
                        >
                          {name(slo.id)}
                        </button>
                        <p className="text-xs text-muted-foreground">
                          Definition revision {slo.configRevision}
                        </p>
                      </td>
                      <td className="py-2 pr-4 tabular-nums">
                        {formatTime(impact?.impactStartedAt)}
                        {lag ? (
                          <p className="text-xs text-muted-foreground">
                            {lag} before the alert
                          </p>
                        ) : null}
                      </td>
                      <td className="py-2 pr-4">
                        {slo.firing
                          ? `Firing since ${formatTime(slo.firingSince)}`
                          : slo.clearedAt
                            ? `Cleared ${formatTime(slo.clearedAt)}`
                            : "Not firing"}
                      </td>
                      <td className="py-2 pr-4 tabular-nums">
                        {impact ? badEventsText(impact) : "Unknown"}
                      </td>
                      <td className="py-2 pr-4">
                        {impact ? budgetText(impact) : "Unknown"}
                        {impact?.reason ? (
                          <p className="text-xs text-muted-foreground">
                            {impact.reason}
                          </p>
                        ) : null}
                      </td>
                      <td className="py-2 tabular-nums">
                        {impact
                          ? `${(impact.coverage * 100).toFixed(0)}%`
                          : "—"}
                      </td>
                    </tr>
                  );
                })}
              </tbody>
            </table>
          </div>
        )}
        <p className="mt-2 text-xs text-muted-foreground">
          Computed from stored measurements with the same arithmetic as SLO
          status. Missing data stays unknown, never zero.
        </p>
      </section>

      {incident.slos.map((slo) => {
        const range = evidenceRange(incident, slo);
        return (
          <EvidenceLinks
            key={slo.id}
            scope={scope}
            slo={slo.id}
            title={`Logs, traces and dashboards for ${name(slo.id)}`}
            rangeLabel={
              range.to
                ? "Opens the burn, from 15 minutes before it started."
                : "Opens from 15 minutes before the burn started until now."
            }
            from={range.from}
            to={range.to}
            refreshKey={range.to ? undefined : incident}
          />
        );
      })}

      <section aria-labelledby="incident-journeys">
        <h3 id="incident-journeys" className="mb-2 text-sm font-medium">
          Affected critical user journeys
        </h3>
        {incident.journeys.length ? (
          <ul className="space-y-1 text-sm">
            {incident.journeys.map((j) => (
              <li key={j.id}>
                <button
                  className="underline-offset-2 hover:underline"
                  onClick={() => onJourney(j.id)}
                >
                  {j.id}
                </button>{" "}
                <span className="text-xs text-muted-foreground">
                  revision {j.revision}
                </span>
              </li>
            ))}
          </ul>
        ) : (
          <p className="text-sm text-muted-foreground">
            None of the affected SLOs belongs to a critical user journey.
          </p>
        )}
      </section>

      <ActionItemsEditor
        incident={incident}
        objectives={objectives}
        journeys={journeys}
        writable={writable}
        busy={busy}
        onSave={onSaveActionItems}
      />

      <section aria-labelledby="incident-timeline">
        <h3 id="incident-timeline" className="mb-2 text-sm font-medium">
          Timeline
        </h3>
        <ol className="space-y-3 border-l pl-4">
          {incident.timeline.map((e, n) => (
            <li key={n} className="text-sm">
              <p className="text-xs text-muted-foreground">
                <time dateTime={e.time}>{formatTime(e.time)}</time> ·{" "}
                {e.actor ? e.actor : "Nines"}
              </p>
              <p className="break-words">{e.message}</p>
            </li>
          ))}
        </ol>
      </section>
    </div>
  );
}

export function Incidents({
  scope,
  objectives,
  journeys = [],
  onDefineSLO,
  onSLO,
  onJourney,
}: {
  scope: RequestScope;
  objectives: Objective[];
  journeys?: Journey[];
  onDefineSLO?: () => void;
  onSLO: (id: string) => void;
  onJourney: (id: string) => void;
}) {
  const [items, setItems] = useState<Incident[]>([]);
  const [selected, setSelected] = useResourceRoute(scope.tenant, "burns");
  const [loading, setLoading] = useState(true);
  const [busy, setBusy] = useState(false);
  const [error, setError] = useState("");
  const writable = canEdit(scope);
  const current = items.find((i) => i.id === selected) ?? items[0];

  async function reload() {
    setError("");
    try {
      setItems(await listIncidents(scope, scope.signal));
    } catch (e) {
      if (!scope.signal.aborted) setError(message(e));
    } finally {
      setLoading(false);
    }
  }
  useEffect(() => {
    void reload();
    // Incidents change as alerts fire and clear; refresh while open.
    const timer = window.setInterval(() => void reload(), 30_000);
    return () => window.clearInterval(timer);
    // eslint-disable-next-line react-hooks/exhaustive-deps
  }, [scope]);

  async function act(run: () => Promise<Incident>) {
    setBusy(true);
    setError("");
    try {
      const updated = await run();
      setItems((prev) =>
        [updated, ...prev.filter((i) => i.id !== updated.id)].sort((a, b) =>
          b.openedAt.localeCompare(a.openedAt),
        ),
      );
      setSelected(updated.id);
      return true;
    } catch (e) {
      setError(message(e));
      return false;
    } finally {
      setBusy(false);
    }
  }

  return (
    <>
      <div className="mb-4 flex flex-wrap items-center justify-between gap-3">
        <p className="text-xs text-muted-foreground">
          A burn is a stretch of time when users got worse service than an SLO
          allows, or a page from your incident tool that no SLO caught. Each
          shows the error budget it spent when Nines can measure it, and closes
          after an hour without alerts. Your incident tool runs the response.
        </p>
        <div className="flex gap-2">
          <Button
            variant="outline"
            size="sm"
            disabled={busy}
            onClick={() => void reload()}
            aria-label="Reload budget burns"
          >
            <RefreshCw className="size-4" />
          </Button>
        </div>
      </div>
      {error ? (
        <p
          role="alert"
          className="mb-4 rounded-md border border-amber-200 bg-amber-50 p-3 text-sm text-amber-900"
        >
          {error}
        </p>
      ) : null}
      <div className="investigation-workspace">
        <Card className="investigation-list">
          <div className="panel-header">
            <h2 className="section-label">Budget burns</h2>
          </div>
          <div className="min-h-0 flex-1 overflow-y-auto p-2">
            {items.map((item) => (
              <button
                key={item.id}
                className={cn(
                  "mb-1 w-full rounded-md border border-transparent p-3 text-left hover:bg-muted focus-visible:outline-2 focus-visible:outline-ring",
                  current?.id === item.id && "border-border bg-muted",
                )}
                onClick={() => setSelected(item.id)}
                aria-current={current?.id === item.id ? "true" : undefined}
              >
                <p className="mb-2 break-words text-sm font-medium">
                  {item.title}
                </p>
                <div className="flex flex-wrap items-center gap-2 text-xs text-muted-foreground">
                  <StateBadge state={item.state} />
                  {item.coverage && coverageLabels[item.coverage] ? (
                    <Badge variant="outline">
                      {coverageLabels[item.coverage]}
                    </Badge>
                  ) : null}
                  <span>{formatTime(item.openedAt)}</span>
                </div>
                <p className="mt-1 text-xs text-muted-foreground">
                  {worstImpact(item)}
                </p>
              </button>
            ))}
            {loading && !items.length ? (
              <p role="status" className="p-3 text-sm">
                Loading budget burns…
              </p>
            ) : !items.length ? (
              <p className="p-3 text-sm text-muted-foreground">
                No budget burns. A critical burn alert, or a paging alert sent
                from your incident tool, opens one.
              </p>
            ) : null}
          </div>
        </Card>
        {current ? (
          <Card className="investigation-main overflow-y-auto">
            <IncidentDetail
              scope={scope}
              incident={current}
              objectives={objectives}
              writable={writable}
              busy={busy}
              journeys={journeys}
              onSaveLinks={(links) =>
                void act(() => saveIncidentLinks(scope, current, links))
              }
              onSaveActionItems={(next) =>
                void act(() => saveActionItems(scope, current, next))
              }
              onDefineSLO={onDefineSLO}
              onSLO={onSLO}
              onJourney={onJourney}
            />
          </Card>
        ) : null}
      </div>
    </>
  );
}

// A burn no SLO alert caught is a gap: either no SLO covers what users
// experienced, or its SLOs did not alert before the page.
function CoverageNote({
  incident,
  onDefineSLO,
}: {
  incident: Incident;
  onDefineSLO?: () => void;
}) {
  const coverage =
    incident.coverage ??
    (incident.detectedBySLO
      ? "alerted"
      : incident.slos.length
        ? "silent"
        : "uncovered");
  if (coverage === "alerted") return null;
  const tool = toolName(incident.signals?.[0]?.source ?? "another tool");
  return (
    <div
      role="note"
      className="rounded-md border border-amber-200 bg-amber-50 p-3 text-sm text-amber-900"
    >
      <p className="font-medium">{coverageLabels[coverage]}</p>
      {coverage === "uncovered" ? (
        <>
          <p className="mt-1">
            A page from {tool} opened this, but no SLO measures what users
            experienced, so Nines cannot tell how much error budget it spent.
            Define an SLO for it so the next one is caught and measured.
          </p>
          {onDefineSLO ? (
            <Button
              size="sm"
              variant="outline"
              className="mt-2"
              onClick={onDefineSLO}
            >
              Define an SLO
            </Button>
          ) : null}
        </>
      ) : (
        <p className="mt-1">
          A page from {tool} came first; the burn alerts on{" "}
          {incident.slos.map((s) => s.id).join(", ")} did not fire. The impact
          below is measured. Tighten the SLO's target or burn alert thresholds
          so it alerts before people are paged.
        </p>
      )}
    </div>
  );
}

function PostmortemRequirementNote({
  requirement: r,
}: {
  requirement: NonNullable<Incident["postmortemRequirement"]>;
}) {
  const pct = (v: number) => `${(v * 100).toFixed(v < 0.1 ? 1 : 0)}%`;
  if (r.published && r.required)
    return (
      <p className="text-sm text-muted-foreground">
        The error budget policy required a postmortem, and one is published.
      </p>
    );
  if (r.required)
    return (
      <div
        role="note"
        className="rounded-md border border-amber-200 bg-amber-50 p-3 text-sm text-amber-900"
      >
        <p className="font-medium">Postmortem required</p>
        <ul className="mt-1">
          {r.reasons.map((x) => (
            <li key={x.sloId}>
              {x.sloId} consumed {pct(x.consumed)} of its error budget; its
              policy requires a postmortem above {pct(x.threshold)}.
            </li>
          ))}
        </ul>
      </div>
    );
  if (r.unknown?.length)
    return (
      <p className="text-sm text-muted-foreground">
        Whether the error budget policy requires a postmortem is unknown:{" "}
        {r.unknown.join(", ")} has missing data during the burn.
      </p>
    );
  return null;
}
