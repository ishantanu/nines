import { useEffect, useState } from "react";
import {
  CheckCircle2,
  Circle,
  CircleDashed,
  Loader2,
  PauseCircle,
  Play,
  XCircle,
} from "lucide-react";
import { Badge } from "@/components/ui/badge";
import { Button } from "@/components/ui/button";
import { Input } from "@/components/ui/input";
import { Label } from "@/components/ui/label";
import { NativeSelect } from "@/components/ui/select";
import {
  apiAll,
  api,
  canEdit,
  message,
  type Objective,
  type RequestScope,
} from "@/lib/api";
import {
  approveStep,
  cancelRun,
  finished,
  listRuns,
  runStateLabels,
  startRun,
  stepLabels,
  stepStateLabels,
  triggerText,
  type StepState,
  type WorkflowRun,
  type WorkflowRunStep,
} from "@/lib/automation";
import { listIncidents, type Incident } from "@/lib/incidents";
import { workspacePath } from "@/lib/navigation";
import { cn } from "@/lib/utils";

const field = "h-9 w-full rounded-md border bg-background px-3 text-sm";

function StepIcon({ state }: { state: StepState }) {
  const cls = "size-4 shrink-0";
  switch (state) {
    case "succeeded":
      return (
        <CheckCircle2
          className={cn(cls, "text-[var(--status-healthy)]")}
          aria-hidden
        />
      );
    case "failed":
      return (
        <XCircle
          className={cn(cls, "text-[var(--status-degraded)]")}
          aria-hidden
        />
      );
    case "running":
      return <Loader2 className={cn(cls, "animate-spin")} aria-hidden />;
    case "waiting_approval":
      return <PauseCircle className={cn(cls, "text-amber-600")} aria-hidden />;
    case "skipped":
      return (
        <CircleDashed
          className={cn(cls, "text-muted-foreground")}
          aria-hidden
        />
      );
    default:
      return (
        <Circle className={cn(cls, "text-muted-foreground")} aria-hidden />
      );
  }
}

function runBadge(run: WorkflowRun) {
  const variant =
    run.state === "failed"
      ? "destructive"
      : run.state === "succeeded" || run.state === "cancelled"
        ? "outline"
        : "secondary";
  return <Badge variant={variant}>{runStateLabels[run.state]}</Badge>;
}

const when = (value?: string) =>
  value ? new Date(value).toLocaleString() : "";

function Step({
  scope,
  run,
  step,
  busy,
  onApprove,
}: {
  scope: RequestScope;
  run: WorkflowRun;
  step: WorkflowRunStep;
  busy: boolean;
  onApprove: (step: string, reason: string) => void;
}) {
  const [reason, setReason] = useState("");
  return (
    <li className="flex gap-3">
      <div className="pt-0.5">
        <StepIcon state={step.state} />
      </div>
      <div className="min-w-0 flex-1 space-y-1">
        <p className="text-sm">
          <span className="font-medium">
            {stepLabels[step.action] ?? step.action}
          </span>{" "}
          <span className="text-xs text-muted-foreground">
            {step.id} · {stepStateLabels[step.state]}
            {step.findings ? " · reported findings" : ""}
          </span>
        </p>
        {step.message ? (
          <p className="break-words text-sm text-muted-foreground">
            {step.message}
          </p>
        ) : null}
        <div className="flex flex-wrap gap-x-3 text-xs">
          {step.review ? (
            <a
              className="underline"
              href={workspacePath(scope.tenant, "investigations", step.review)}
            >
              Open the review
            </a>
          ) : null}
          {step.actionItem && run.trigger.burn ? (
            <a
              className="underline"
              href={workspacePath(scope.tenant, "burns", run.trigger.burn)}
            >
              See the action item on the burn
            </a>
          ) : null}
          {step.evidenceDigest ? (
            <span className="break-all font-mono text-muted-foreground">
              sha256:{step.evidenceDigest.slice(0, 16)}…
            </span>
          ) : null}
        </div>
        {step.state === "waiting_approval" && canEdit(scope) ? (
          <div className="flex flex-wrap items-end gap-2 pt-1">
            <div className="min-w-48 flex-1 space-y-1">
              <Label htmlFor={`approve-${run.id}-${step.id}`}>
                Reason (optional)
              </Label>
              <Input
                id={`approve-${run.id}-${step.id}`}
                value={reason}
                maxLength={500}
                onChange={(e) => setReason(e.target.value)}
              />
            </div>
            <Button
              size="sm"
              disabled={busy}
              onClick={() => onApprove(step.id, reason)}
            >
              Approve and continue
            </Button>
          </div>
        ) : null}
      </div>
    </li>
  );
}

// One run: what started it, then each step in order with its outcome.
export function RunView({
  scope,
  run,
  onChange,
}: {
  scope: RequestScope;
  run: WorkflowRun;
  onChange: (run: WorkflowRun) => void;
}) {
  const [busy, setBusy] = useState(false);
  const [error, setError] = useState("");
  async function act(work: () => Promise<WorkflowRun>) {
    setBusy(true);
    setError("");
    try {
      onChange(await work());
    } catch (e) {
      setError(message(e));
    } finally {
      setBusy(false);
    }
  }
  return (
    <div className="space-y-4">
      <div className="flex flex-wrap items-start justify-between gap-2">
        <div className="space-y-1">
          <div className="flex flex-wrap items-center gap-2">
            <h3 className="text-sm font-medium">{run.workflow}</h3>
            {runBadge(run)}
          </div>
          <p className="text-xs text-muted-foreground">
            {triggerText(run)} · {when(run.createdAt)} · revision {run.revision}
            {run.trigger.slos?.length
              ? ` · SLOs ${run.trigger.slos.join(", ")}`
              : ""}
          </p>
          {run.trigger.burn ? (
            <a
              className="text-xs underline"
              href={workspacePath(scope.tenant, "burns", run.trigger.burn)}
            >
              Open the burn
            </a>
          ) : null}
        </div>
        {!finished(run.state) && canEdit(scope) ? (
          <Button
            size="sm"
            variant="outline"
            disabled={busy}
            onClick={() => void act(() => cancelRun(scope, run))}
          >
            Cancel run
          </Button>
        ) : null}
      </div>
      {error ? (
        <p role="alert" className="text-sm text-amber-900">
          {error}
        </p>
      ) : null}
      <ol className="space-y-4 border-l pl-4" aria-label="Steps">
        {run.steps.map((s) => (
          <Step
            key={s.id}
            scope={scope}
            run={run}
            step={s}
            busy={busy}
            onApprove={(step, reason) =>
              void act(() => approveStep(scope, run, step, reason))
            }
          />
        ))}
      </ol>
    </div>
  );
}

// Runs of one workflow (or all team workflows), newest first, with the
// selected one open. Refreshes while any run is still going.
export function WorkflowRuns({
  scope,
  workflow = "",
  refresh = 0,
}: {
  scope: RequestScope;
  workflow?: string;
  refresh?: number;
}) {
  const [runs, setRuns] = useState<WorkflowRun[] | null>(null);
  const [selected, setSelected] = useState("");
  const [error, setError] = useState("");
  const [tick, setTick] = useState(0);
  useEffect(() => {
    const controller = new AbortController();
    listRuns(scope, workflow, controller.signal)
      .then((items) => {
        setRuns(items);
        setError("");
      })
      .catch((e: unknown) => {
        if (!controller.signal.aborted) setError(message(e));
      });
    return () => controller.abort();
  }, [scope, workflow, refresh, tick]);
  const active = runs?.some((r) => !finished(r.state));
  useEffect(() => {
    if (!active) return;
    const timer = window.setTimeout(() => setTick((n) => n + 1), 3000);
    return () => window.clearTimeout(timer);
  }, [active, runs]);
  if (error)
    return (
      <p role="alert" className="text-sm text-amber-900">
        {error}
      </p>
    );
  if (runs === null) return <p role="status">Loading runs…</p>;
  if (!runs.length)
    return (
      <p className="text-sm text-muted-foreground">
        No runs yet. A run starts when the trigger fires, or with Test run.
      </p>
    );
  const current = runs.find((r) => r.id === selected) ?? runs[0];
  return (
    <div className="space-y-3">
      <ul className="flex flex-wrap gap-2" aria-label="Runs">
        {runs.slice(0, 12).map((r) => (
          <li key={r.id}>
            <button
              type="button"
              aria-pressed={current.id === r.id}
              className={cn(
                "rounded-md border px-2 py-1 text-left text-xs hover:bg-muted focus-visible:outline-2 focus-visible:outline-ring",
                current.id === r.id && "border-primary",
              )}
              onClick={() => setSelected(r.id)}
            >
              {workflow ? "" : `${r.workflow} · `}
              {runStateLabels[r.state]} · {when(r.createdAt)}
            </button>
          </li>
        ))}
      </ul>
      <div className="rounded-md border p-3">
        <RunView
          key={current.id}
          scope={scope}
          run={current}
          onChange={(next) =>
            setRuns((list) =>
              (list ?? []).map((r) => (r.id === next.id ? next : r)),
            )
          }
        />
      </div>
    </div>
  );
}

// Starts the workflow's approved revision now, for a recent burn or for
// chosen SLOs, so a team can see it work before its trigger fires.
export function TestRun({
  scope,
  workflow,
  onStarted,
}: {
  scope: RequestScope;
  workflow: string;
  onStarted: () => void;
}) {
  const [burns, setBurns] = useState<Incident[]>([]);
  const [objectives, setObjectives] = useState<string[]>([]);
  const [target, setTarget] = useState("");
  const [busy, setBusy] = useState(false);
  const [error, setError] = useState("");
  useEffect(() => {
    const controller = new AbortController();
    listIncidents(scope, controller.signal)
      .then((list) => setBurns(list.slice(0, 20)))
      .catch(() => setBurns([]));
    apiAll<Objective>("/api/slos", scope, { signal: controller.signal })
      .then((list) => setObjectives(list.map((o) => o.slo.id)))
      .catch(() => setObjectives([]));
    return () => controller.abort();
  }, [scope]);
  async function run() {
    setBusy(true);
    setError("");
    try {
      const [kind, id] = target.split(":");
      await startRun(
        scope,
        workflow,
        kind === "burn" ? { burn: id } : id ? { slos: [id] } : {},
      );
      onStarted();
    } catch (e) {
      setError(message(e));
    } finally {
      setBusy(false);
    }
  }
  return (
    <div className="space-y-2">
      <div className="flex flex-wrap items-end gap-2">
        <div className="min-w-56 flex-1 space-y-1">
          <Label htmlFor="test-run-target">Run it for</Label>
          <NativeSelect
            id="test-run-target"
            className={field}
            value={target}
            onChange={(e) => setTarget(e.target.value)}
          >
            <option value="">Nothing in particular</option>
            {burns.map((b) => (
              <option key={b.id} value={`burn:${b.id}`}>
                Burn: {b.title}
              </option>
            ))}
            {objectives.map((o) => (
              <option key={o} value={`slo:${o}`}>
                SLO: {o}
              </option>
            ))}
          </NativeSelect>
        </div>
        <Button disabled={busy} onClick={() => void run()}>
          <Play className="size-4" />
          Test run
        </Button>
      </div>
      <p className="text-xs text-muted-foreground">
        Runs the approved revision now. Its steps really run: reviews are
        opened, action items added and the webhook notified.
      </p>
      {error ? (
        <p role="alert" className="text-sm text-amber-900">
          {error}
        </p>
      ) : null}
    </div>
  );
}
