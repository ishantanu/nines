import { useEffect, useState } from "react";
import { api, percent, type Objective, type RequestScope } from "@/lib/api";
import {
  duration,
  historyRetentionSeconds,
  type SLOHistory,
} from "@/lib/history";
import { Timeline } from "@/components/timeline";
import { Card } from "@/components/ui/card";
import {
  Select,
  SelectContent,
  SelectItem,
  SelectTrigger,
  SelectValue,
} from "@/components/ui/select";
import { Text } from "@astryxdesign/core/Text";

// About 120 points across the SLO window keeps the overview chart readable
// without asking the server for every collection interval.
function historyQuery(o: Objective) {
  const { windowSeconds, stepSeconds } = o.slo;
  const range = Math.min(
    windowSeconds,
    historyRetentionSeconds(windowSeconds, stepSeconds),
  );
  const step = Math.max(1, stepSeconds);
  const resolution = Math.max(step, Math.ceil(range / 120 / step) * step);
  return new URLSearchParams({
    rangeSeconds: String(range),
    resolutionSeconds: String(resolution),
  });
}

// The headline overview chart: one objective's SLI against its SLO target
// over the SLO window, chosen from the tenant's active objectives. Budget burn
// has its own chart further down, so this one shows what users experienced.
// Incomplete intervals stay gaps.
export function OverviewSLI({
  objectives,
  initial,
  scope,
}: {
  objectives: Objective[];
  initial?: string;
  scope?: RequestScope;
}) {
  const [chosen, setChosen] = useState(initial ?? objectives[0]?.slo.id ?? "");
  const selected = objectives.find((o) => o.slo.id === chosen) ?? objectives[0];
  const id = selected?.slo.id ?? "";
  const key = selected
    ? `${scope?.tenant}/${id}/${selected.slo.revision ?? 1}/${selected.status.at}`
    : "";
  const [result, setResult] = useState<{
    key: string;
    history?: SLOHistory;
    error?: boolean;
  } | null>(null);
  const [index, setIndex] = useState(0);
  useEffect(() => {
    if (!scope || !selected) return;
    const controller = new AbortController();
    api<SLOHistory>(
      `/api/slos/${encodeURIComponent(id)}/history?${historyQuery(selected)}`,
      scope,
      { signal: controller.signal },
    )
      .then((history) => {
        if (controller.signal.aborted) return;
        setResult({ key, history });
        setIndex(history.points.length - 1);
      })
      .catch(() => {
        if (!controller.signal.aborted) setResult({ key, error: true });
      });
    return () => controller.abort();
    // The key covers the selected objective, its revision and its status time.
  }, [scope, key]);
  if (!selected) return null;
  const current = result?.key === key ? result : undefined;
  const { status, slo } = selected;
  return (
    <Card className="overview-sli gap-0 py-0">
      <div className="overview-panel-heading">
        <div>
          <h2 className="text-sm font-semibold">SLI against SLO target</h2>
          <Text as="p" size="sm" color="secondary" className="mt-1">
            {duration(slo.windowSeconds)} rolling window
          </Text>
        </div>
        <Select value={id} onValueChange={setChosen}>
          <SelectTrigger
            size="sm"
            className="overview-sli-select"
            aria-label="Objective for the SLI chart"
          >
            <SelectValue placeholder="Choose an objective" />
          </SelectTrigger>
          <SelectContent>
            {objectives.map((o) => (
              <SelectItem key={o.slo.id} value={o.slo.id}>
                {o.slo.name}
              </SelectItem>
            ))}
          </SelectContent>
        </Select>
      </div>
      <div className="overview-sli-chart">
        {!scope ? null : current?.history ? (
          current.history.points.length ? (
            <Timeline
              title={`SLI against target, ${slo.name}`}
              history={current.history}
              lines={[
                {
                  name: "SLI",
                  color: "var(--chart-sli)",
                  get: (p) => (p.coverage === 1 ? p.reliability : null),
                  missing: (p) =>
                    p.coverage > 0 && p.coverage < 1
                      ? "Not evaluated: incomplete window"
                      : undefined,
                },
              ]}
              threshold={current.history.target ?? slo.target}
              thresholdLabel="SLO target"
              percentages
              index={index}
              onIndex={setIndex}
            />
          ) : (
            <p className="empty-state">No measurements in this window yet.</p>
          )
        ) : current?.error ? (
          <p className="empty-state">
            SLI history is unavailable. Refresh to retry.
          </p>
        ) : (
          <p className="empty-state" aria-live="polite">
            Loading SLI history…
          </p>
        )}
      </div>
      <dl className="overview-sli-facts">
        <div>
          <dt>SLI</dt>
          <dd>
            {status.reliability === null || !Number.isFinite(status.reliability)
              ? "Unknown"
              : percent(status.reliability, 2)}
          </dd>
        </div>
        <div>
          <dt>Target</dt>
          <dd>{percent(slo.target, 2)}</dd>
        </div>
        <div>
          <dt>Budget left</dt>
          <dd>
            {status.budgetRemainingFraction === null
              ? "No estimate"
              : percent(status.budgetRemainingFraction, 1)}
          </dd>
        </div>
      </dl>
    </Card>
  );
}
