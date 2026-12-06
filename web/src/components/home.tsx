import { MetricCard } from "./ui/notchset/metric-card";
import { OverviewSLI } from "./overview-sli";
import { SLIValue } from "./sli-value";
import { OverviewCharts } from "./overview-charts";
import { LabelRollup } from "./label-rollup";
import { SLOTypesOverview } from "./slo-types-overview";
import { AdoptionReview } from "./adoption-review";
import type { RequestScope } from "@/lib/api";
import { providerLabel } from "@/lib/telemetry-providers";
import { useState } from "react";
import { Pagination } from "@astryxdesign/core/Pagination";
import { ReplayLabel } from "@/components/replay-label";
import {
  Activity,
  ArrowRight,
  BellRing,
  Database,
  ShieldCheck,
  CircleCheck,
  CircleHelp,
  TriangleAlert,
  CircleX,
} from "lucide-react";
import {
  Table,
  TableBody,
  TableCell,
  TableHead,
  TableHeader,
  TableRow,
} from "@/components/ui/table";
import { Progress } from "@/components/ui/progress";
import { duration } from "@/lib/history";
import { Button } from "@/components/ui/button";
import { Card, CardContent } from "@/components/ui/card";
import { Status } from "@/components/status";
import { Heading } from "@astryxdesign/core/Heading";
import { Text } from "@astryxdesign/core/Text";
import { Collapsible } from "@astryxdesign/core/Collapsible";
import { ClickableCard } from "@astryxdesign/core/ClickableCard";
import {
  healthOf,
  percent,
  stepLayers,
  type Data,
  type Journey,
} from "@/lib/api";

const ROWS = 8;
const healthOrder = ["degraded", "at_risk", "unknown", "healthy"];

function BudgetBar({ value }: { value: number | null }) {
  if (value === null)
    return <span className="text-xs text-muted-foreground">No estimate</span>;
  return (
    <span className="flex items-center gap-2">
      <Progress
        className="min-w-16 flex-1"
        value={Math.max(0, Math.min(100, value * 100))}
        aria-label="Error budget remaining"
      />
      <span className="w-12 text-right text-xs tabular-nums">
        {percent(value, 1)}
      </span>
    </span>
  );
}

// Each journey lists its steps in dependency order with the SLOs they rely on,
// so a degraded objective is read in terms of the user outcome it affects.
function stepHealth(j: Journey, refs: readonly string[]) {
  const worst = refs
    .map((ref) => j.links.find((l) => l.link.id === ref)?.health ?? "unknown")
    .reduce(
      (a, b) => (healthOrder.indexOf(b) < healthOrder.indexOf(a) ? b : a),
      "healthy",
    );
  return refs.length ? worst : "unknown";
}
function JourneyPanel({
  journeys,
  onJourney,
  onSLO,
  onAll,
}: {
  journeys: Journey[];
  onJourney: (id: string) => void;
  onSLO: (id: string) => void;
  onAll: () => void;
}) {
  const unknown = journeys.filter((j) => j.health === "unknown").length;
  const sorted = [...journeys].sort(
    (a, b) => healthOrder.indexOf(a.health) - healthOrder.indexOf(b.health),
  );
  return (
    <Card className="overview-journeys gap-0 py-0">
      <div className="overview-panel-heading">
        <div>
          <h2 className="text-sm font-semibold">Critical user journeys</h2>
        </div>
        <Button variant="ghost" size="sm" onClick={onAll}>
          View journeys
          <ArrowRight className="size-3.5" aria-hidden="true" />
        </Button>
      </div>
      <CardContent className="overview-journey-list p-0">
        {unknown ? (
          <p className="border-b px-5 py-3 text-sm text-muted-foreground">
            {unknown} {unknown === 1 ? "journey has" : "journeys have"}{" "}
            incomplete evidence. Missing data does not confirm service impact.
          </p>
        ) : null}
        {sorted.length ? (
          sorted.slice(0, 3).map((j) => {
            const spec = j.resource.manifest.spec;
            const steps = stepLayers(spec.steps ?? []).flat();
            return (
              <div
                key={j.resource.manifest.metadata.name}
                className="overview-journey"
              >
                <div className="flex items-start justify-between gap-3">
                  <div className="min-w-0">
                    <button
                      className="overview-resource-name text-left text-sm"
                      onClick={() =>
                        onJourney(j.resource.manifest.metadata.name)
                      }
                    >
                      {spec.displayName}
                    </button>
                    <p className="mt-0.5 text-xs text-muted-foreground">
                      {spec.owner} · {j.links.length} linked SLOs
                    </p>
                  </div>
                  {j.health === "unknown" ? (
                    <span className="inline-flex items-center gap-1.5 text-xs text-muted-foreground">
                      <CircleHelp className="size-3.5" aria-hidden="true" />
                      Incomplete evidence
                    </span>
                  ) : (
                    <Status value={j.health} />
                  )}
                </div>
                {steps.length ? (
                  <ol className="overview-journey-steps">
                    {steps.slice(0, 4).map((step, i) => (
                      // The marker takes the step's worst linked SLO health,
                      // and a rail joins the markers so the steps read as one
                      // journey. An unlinked reference counts as unknown.
                      <li
                        key={step.id}
                        data-health={stepHealth(j, step.sloRefs)}
                      >
                        <span
                          className="overview-step-index"
                          aria-hidden="true"
                        >
                          {i + 1}
                        </span>
                        <div className="min-w-0">
                          <span className="text-sm font-medium">
                            {step.name}
                          </span>
                          <ul className="overview-step-slos">
                            {step.sloRefs.map((ref) => {
                              const link = j.links.find(
                                (l) => l.link.id === ref,
                              );
                              return (
                                <li key={ref}>
                                  {link ? (
                                    <>
                                      <button
                                        className="overview-resource-name text-left"
                                        onClick={() => onSLO(link.slo.id)}
                                      >
                                        {link.slo.name}
                                      </button>
                                      <Status value={link.health} />
                                    </>
                                  ) : (
                                    <span className="text-muted-foreground">
                                      {ref}: not linked
                                    </span>
                                  )}
                                </li>
                              );
                            })}
                          </ul>
                        </div>
                      </li>
                    ))}
                  </ol>
                ) : null}
              </div>
            );
          })
        ) : (
          <p className="empty-state">
            Link objectives to a critical user journey to track impact.
          </p>
        )}
      </CardContent>
    </Card>
  );
}
export function Home({
  data,
  scope,
  onNavigate,
  onSLO,
  onJourney,
}: {
  data: Data;
  scope?: RequestScope;
  onNavigate: (
    page:
      | "objectives"
      | "journeys"
      | "connections"
      | "access"
      | "clients"
      | "intents",
  ) => void;
  onSLO: (id: string) => void;
  onJourney: (id: string) => void;
}) {
  const [reviewOnly, setReviewOnly] = useState(false);
  const [page, setPage] = useState(1);
  const active = data.objectives.filter((o) => !o.slo.retirement);
  const attention = active
    .filter((o) => healthOf(o.status) !== "healthy")
    .sort(
      (a, b) =>
        (a.status.budgetRemainingFraction ?? Infinity) -
        (b.status.budgetRemainingFraction ?? Infinity),
    );
  const count = (key: string) =>
    active.filter((o) => healthOf(o.status) === key).length;
  const degraded = count("degraded"),
    atRisk = count("at_risk"),
    firing = active.filter((o) => o.status.alert.phase === "firing").length,
    pending = active.filter((o) => o.status.alert.phase === "pending").length;
  const tiles = [
    {
      key: "healthy",
      label: "Meeting target",
      Icon: CircleCheck,
      count: count("healthy"),
      detail: `of ${active.length} active`,
    },
    {
      key: "at-risk",
      label: "Burning budget",
      Icon: TriangleAlert,
      count: degraded + atRisk,
      detail: `${degraded} degraded · ${atRisk} at risk`,
    },
    {
      key: "unknown",
      label: "Unknown or missing data",
      Icon: CircleHelp,
      count: count("unknown"),
      detail: "Not counted as good or bad",
    },
    {
      key: "degraded",
      label: "Burn-rate alerts",
      Icon: BellRing,
      count: firing,
      detail: `firing · ${pending} pending`,
    },
  ];
  const rank = (o: (typeof active)[number]) =>
    healthOrder.indexOf(healthOf(o.status));
  const visible = (reviewOnly ? attention : [...active]).sort(
    (a, b) =>
      rank(a) - rank(b) ||
      (a.status.budgetRemainingFraction ?? Infinity) -
        (b.status.budgetRemainingFraction ?? Infinity),
  );
  const currentPage = Math.min(
    page,
    Math.max(1, Math.ceil(visible.length / ROWS)),
  );
  const visibleAll = [...active].sort(
    (a, b) =>
      rank(a) - rank(b) ||
      (a.status.budgetRemainingFraction ?? Infinity) -
        (b.status.budgetRemainingFraction ?? Infinity),
  );
  return (
    <div className="overview space-y-5">
      <section className="overview-brief" aria-labelledby="overview-focus">
        <div className="flex flex-wrap items-start justify-between gap-4">
          <div>
            <Heading level={2} type="display-3" id="overview-focus">
              {!active.length
                ? "Start measuring reliability"
                : attention.length
                  ? `${attention.length} ${attention.length === 1 ? "objective needs" : "objectives need"} review`
                  : "No objectives require attention"}
            </Heading>
            <Text as="p" color="secondary" className="mt-2 max-w-2xl">
              {active.length
                ? `${active.length} active ${active.length === 1 ? "objective" : "objectives"} across ${new Set(active.map((o) => o.slo.service)).size} ${new Set(active.map((o) => o.slo.service)).size === 1 ? "service" : "services"} and ${data.journeys.length} critical user ${data.journeys.length === 1 ? "journey" : "journeys"}.`
                : "Define an SLO to start monitoring service reliability."}
            </Text>
          </div>
          {!active.length ? (
            <Button size="sm" onClick={() => onNavigate("intents")}>
              Create an SLO from a goal
              <ArrowRight className="size-4" aria-hidden="true" />
            </Button>
          ) : (
            <Button
              size="sm"
              variant={attention.length ? "default" : "outline"}
              onClick={() =>
                attention.length
                  ? setReviewOnly(true)
                  : onNavigate("objectives")
              }
            >
              {attention.length ? "Review objectives" : "Open objectives"}
              <ArrowRight className="size-4" aria-hidden="true" />
            </Button>
          )}
        </div>
        {active.length ? (
          <dl className="overview-health-counts">
            {tiles.map(({ key, label, Icon, count, detail }) => (
              <MetricCard
                key={key}
                value={count}
                valueType="display-3"
                detail={detail}
                label={
                  <>
                    <Icon
                      className={`size-4 status-${key}`}
                      aria-hidden="true"
                    />
                    <ReplayLabel>{label}</ReplayLabel>
                  </>
                }
              />
            ))}
          </dl>
        ) : null}
      </section>
      {active.length || data.journeys.length ? (
        <div className="overview-focus-grid">
          {active.length ? (
            <OverviewSLI
              objectives={visibleAll}
              initial={(attention[0] ?? visibleAll[0])?.slo.id}
              scope={scope}
            />
          ) : null}
          <JourneyPanel
            journeys={data.journeys}
            onJourney={onJourney}
            onSLO={onSLO}
            onAll={() => onNavigate("journeys")}
          />
        </div>
      ) : null}
      <Card className="gap-0 py-0">
        <section aria-labelledby="overview-objectives-title">
          <div className="overview-panel-heading">
            <div>
              <h2
                id="overview-objectives-title"
                className="text-sm font-semibold"
              >
                Service level objectives
              </h2>
            </div>
            <Button
              variant="ghost"
              size="sm"
              onClick={() => onNavigate("objectives")}
            >
              View all SLOs
              <ArrowRight className="size-3.5" />
            </Button>
          </div>
          <div
            className="overview-objective-filters"
            role="group"
            aria-label="Overview objective filter"
          >
            <Button
              size="sm"
              variant={!reviewOnly ? "secondary" : "ghost"}
              aria-pressed={!reviewOnly}
              onClick={() => {
                setReviewOnly(false);
                setPage(1);
              }}
            >
              All ({active.length})
            </Button>
            <Button
              size="sm"
              variant={reviewOnly ? "secondary" : "ghost"}
              aria-pressed={reviewOnly}
              onClick={() => {
                setReviewOnly(true);
                setPage(1);
              }}
            >
              Needs review ({attention.length})
            </Button>
          </div>
          {visible.length ? (
            <Table className="overview-slo-table">
              <TableHeader>
                <TableRow>
                  <TableHead>Objective</TableHead>
                  <TableHead>Target</TableHead>
                  <TableHead>Window</TableHead>
                  <TableHead>Attainment</TableHead>
                  <TableHead>Error budget</TableHead>
                  <TableHead>Burn rate</TableHead>
                  <TableHead>Status</TableHead>
                </TableRow>
              </TableHeader>
              <TableBody>
                {visible
                  .slice((currentPage - 1) * ROWS, currentPage * ROWS)
                  .map((o) => (
                    <TableRow key={o.slo.id} data-slot="overview-slo-row">
                      <TableCell>
                        <button
                          className="overview-resource-name text-left text-sm"
                          onClick={() => onSLO(o.slo.id)}
                        >
                          {o.slo.name}
                        </button>
                        <div className="mt-0.5 text-xs text-muted-foreground">
                          {o.slo.project} / {o.slo.service}
                        </div>
                      </TableCell>
                      <TableCell className="tabular-nums">
                        {percent(o.slo.target, 2)}
                      </TableCell>
                      <TableCell className="tabular-nums">
                        {duration(o.slo.windowSeconds)}
                      </TableCell>
                      <TableCell>
                        <SLIValue
                          status={o.status}
                          target={o.slo.target}
                          compact
                          showAlerts={false}
                        />
                      </TableCell>
                      <TableCell className="min-w-36">
                        <BudgetBar value={o.status.budgetRemainingFraction} />
                      </TableCell>
                      <TableCell className="tabular-nums">
                        {o.status.burnRate == null
                          ? "N/A"
                          : `${o.status.burnRate.toFixed(2)}×`}
                      </TableCell>
                      <TableCell>
                        <Status value={healthOf(o.status)} />
                      </TableCell>
                    </TableRow>
                  ))}
              </TableBody>
            </Table>
          ) : (
            <div className="empty-state space-y-3">
              <p>
                {active.length
                  ? "No objectives require attention."
                  : "Your active objectives will appear here."}
              </p>
              {reviewOnly ? (
                <Button
                  variant="outline"
                  size="sm"
                  onClick={() => setReviewOnly(false)}
                >
                  Show all objectives
                </Button>
              ) : !active.length ? (
                <Button
                  variant="outline"
                  size="sm"
                  onClick={() => onNavigate("objectives")}
                >
                  Open objectives
                </Button>
              ) : null}
            </div>
          )}
          {visible.length > ROWS && (
            <div className="overview-slo-pages">
              <p className="text-sm text-muted-foreground">
                {visible.length} objectives, prioritised by alert state and
                remaining budget.
              </p>
              <Pagination
                page={currentPage}
                onChange={setPage}
                totalItems={visible.length}
                pageSize={ROWS}
                size="sm"
                label="Overview objective pages"
              />
            </div>
          )}
        </section>
      </Card>
      <LabelRollup objectives={data.objectives} />
      <SLOTypesOverview objectives={data.objectives} />
      <AdoptionReview objectives={data.objectives} journeys={data.journeys} />
      <OverviewCharts objectives={active} />
      <Card className="workspace-setup gap-0 py-0">
        <Collapsible
          trigger={
            <span className="flex flex-wrap items-center justify-between gap-3">
              <Text weight="medium">Workspace setup</Text>
              <Text size="sm" color="secondary">
                {data.workspace.source.configured
                  ? "Telemetry configured"
                  : "Manual ingestion"}{" "}
                · {data.workspace.role}
              </Text>
            </span>
          }
        >
          <div className="grid gap-3 p-3 md:grid-cols-3">
            {[
              {
                page: "connections" as const,
                label: "Telemetry connections",
                detail: data.workspace.source.configured
                  ? (data.workspace.source.connectionCount ?? 1) > 1
                    ? `${data.workspace.source.connectionCount} configured connections`
                    : `${providerLabel(data.workspace.source.kind)} configured`
                  : "No connected source · manual ingestion",
                Icon: Database,
              },
              {
                page: "access" as const,
                label: "Access control",
                detail: `Your tenant role: ${data.workspace.role}`,
                Icon: ShieldCheck,
              },
              {
                page: "clients" as const,
                label: "API and clients",
                detail: "Go SDK, CLI and YAML resource API",
                Icon: Activity,
              },
            ].map((x) => (
              <ClickableCard
                key={x.page}
                label={x.label}
                onClick={() => onNavigate(x.page)}
              >
                <span className="flex min-w-0 items-start gap-3 text-left">
                  <x.Icon
                    className="mt-0.5 size-4 shrink-0 text-muted-foreground"
                    aria-hidden="true"
                  />
                  <span>
                    <Text as="span" weight="medium" className="block">
                      {x.label}
                    </Text>
                    <Text
                      size="sm"
                      color="secondary"
                      as="span"
                      className="mt-1 block"
                    >
                      {x.detail}
                    </Text>
                  </span>
                </span>
              </ClickableCard>
            ))}
          </div>
        </Collapsible>
      </Card>
    </div>
  );
}
