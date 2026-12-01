import { parse, stringify } from "yaml";
import { api, type RequestScope } from "./api";

// Tenant Workflows and Skills, as the v1beta1 resources people write. The
// builder and the code view edit the same object; YAML is its text form.

export type BurnFilter = {
  slos?: string[];
  journeys?: string[];
  coverage?: ("alerted" | "silent" | "uncovered")[];
};
export type WorkflowTrigger = {
  manual?: Record<string, never>;
  burnOpened?: BurnFilter;
  burnClosed?: BurnFilter;
  budgetState?: { slos?: string[]; states: string[] };
  schedule?: { cron: string; slos?: string[]; journeys?: string[] };
};
export type TriggerKind = keyof WorkflowTrigger;
export type StepCondition = {
  step: string;
  outcome: "succeeded" | "failed" | "findings";
};
export type WorkflowStep = {
  id: string;
  if?: StepCondition;
  captureEvidence?: Record<string, never>;
  runSkill?: { skill: string; question: string };
  requireApproval?: { reason?: string };
  addActionItem?: { title: string; kind: string; owner?: string };
  notify?: { message?: string };
};
export type StepKind = Exclude<keyof WorkflowStep, "id" | "if">;
export type Metadata = { name: string; project: string };
export type WorkflowResource = {
  apiVersion: "nines.dev/v1beta1";
  kind: "Workflow";
  metadata: Metadata;
  spec: {
    displayName: string;
    description?: string;
    trigger: WorkflowTrigger;
    steps: WorkflowStep[];
  };
};
export type SkillResource = {
  apiVersion: "nines.dev/v1beta1";
  kind: "Skill";
  metadata: Metadata;
  spec: {
    displayName: string;
    description?: string;
    scopeKinds: ("ServiceLevelObjective" | "CriticalUserJourney")[];
    tools: string[];
    instructions: string;
  };
};
export type AutomationKind = "Workflow" | "Skill";
export type AutomationRevision = {
  kind: AutomationKind;
  name: string;
  revision: number;
  digest: string;
  manifest: { spec: unknown; metadata: Metadata };
  savedAt: string;
  savedBy: string;
  savedByName?: string;
  approval?: { by: string; byName?: string; at: string; reason?: string };
  evaluations?: SkillEvaluation[];
};
export type SkillEvaluation = {
  tier: "contract" | "behaviour";
  at: string;
  by: string;
  model?: { provider: string; model: string };
  suiteDigest: string;
  passed: number;
  total: number;
  cases: {
    name: string;
    passed: boolean;
    answer?: string;
    problems?: string[];
  }[];
};
export type AutomationResource = {
  kind: AutomationKind;
  name: string;
  displayName: string;
  latest: AutomationRevision;
  active?: AutomationRevision;
  canApprove: boolean;
};
export type ResourcePlan = {
  action: "create" | "update" | "unchanged";
  expectedRevision: number;
  digest: string;
  warnings?: string[];
  notes?: string[];
};

export const triggerLabels: Record<TriggerKind, string> = {
  manual: "Run by hand",
  burnOpened: "A budget burn opens",
  burnClosed: "A budget burn closes",
  budgetState: "An SLO's budget state changes",
  schedule: "On a schedule",
};
export const stepLabels: Record<StepKind, string> = {
  captureEvidence: "Capture evidence",
  runSkill: "Run a skill",
  requireApproval: "Require approval",
  addActionItem: "Add an action item",
  notify: "Notify the team",
};
export const stepKinds = Object.keys(stepLabels) as StepKind[];
export const budgetStates = [
  "proceed",
  "review_required",
  "blocked",
  "insufficient_evidence",
  "not_configured",
];
export const coverages = ["alerted", "silent", "uncovered"] as const;
export const skillTools = ["read_context", "read_objective", "read_assessment"];
export const builtinSkills = [
  "reliability-review",
  "measurement-review",
  "evidence-check",
];

export function stepKind(step: WorkflowStep): StepKind | undefined {
  return stepKinds.find((k) => step[k] !== undefined);
}
export function triggerKind(t: WorkflowTrigger): TriggerKind | undefined {
  return (Object.keys(triggerLabels) as TriggerKind[]).find(
    (k) => t[k] !== undefined,
  );
}

// A one-line description of a step, for the step list.
export function stepSummary(step: WorkflowStep): string {
  if (step.runSkill)
    return `${step.runSkill.skill || "Choose a skill"}: ${step.runSkill.question || "no question yet"}`;
  if (step.addActionItem) return step.addActionItem.title || "No title yet";
  if (step.notify) return step.notify.message || "Signed event to the webhook";
  if (step.requireApproval)
    return step.requireApproval.reason || "An owner or editor approves";
  return "SLOs, journeys and the burn, under a digest";
}

export function newTrigger(kind: TriggerKind): WorkflowTrigger {
  switch (kind) {
    case "manual":
      return { manual: {} };
    case "burnOpened":
      return { burnOpened: {} };
    case "burnClosed":
      return { burnClosed: {} };
    case "budgetState":
      return { budgetState: { states: ["blocked"] } };
    case "schedule":
      return { schedule: { cron: "0 9 * * 1" } };
  }
}

export function newStep(kind: StepKind, taken: string[]): WorkflowStep {
  const base = kind
    .replace(/[A-Z]/g, (c) => "-" + c.toLowerCase())
    .replace(/^-/, "");
  let id = base;
  for (let n = 2; taken.includes(id); n++) id = `${base}-${n}`;
  switch (kind) {
    case "captureEvidence":
      return { id, captureEvidence: {} };
    case "runSkill":
      return { id, runSkill: { skill: "reliability-review", question: "" } };
    case "requireApproval":
      return { id, requireApproval: {} };
    case "addActionItem":
      return { id, addActionItem: { title: "", kind: "detect" } };
    case "notify":
      return { id, notify: {} };
  }
}

export function newWorkflow(project: string): WorkflowResource {
  return {
    apiVersion: "nines.dev/v1beta1",
    kind: "Workflow",
    metadata: { name: "", project },
    spec: {
      displayName: "",
      trigger: { burnOpened: {} },
      steps: [
        { id: "capture-evidence", captureEvidence: {} },
        {
          id: "run-skill",
          runSkill: {
            skill: "reliability-review",
            question: "What changed before the burn?",
          },
        },
      ],
    },
  };
}

export function newSkill(project: string): SkillResource {
  return {
    apiVersion: "nines.dev/v1beta1",
    kind: "Skill",
    metadata: { name: "", project },
    spec: {
      displayName: "",
      scopeKinds: ["ServiceLevelObjective"],
      tools: ["read_context", "read_assessment"],
      instructions: "",
    },
  };
}

// Puts an object's keys in the order people write them; stored documents
// can come back in another order.
function ordered<T extends object>(value: T, keys: string[]): T {
  const v = value as Record<string, unknown>;
  const out: Record<string, unknown> = {};
  for (const k of [...keys, ...Object.keys(v)])
    if (v[k] !== undefined && !(k in out)) out[k] = v[k];
  return out as T;
}
const stepOrder = ["id", "if", ...stepKinds];

// Stored revisions use the v1alpha1 apiVersion; the shape is the same.
export function fromStored<T extends WorkflowResource | SkillResource>(
  r: AutomationRevision,
): T {
  const spec = r.manifest.spec as Record<string, unknown>;
  const canonical =
    r.kind === "Workflow"
      ? ordered(
          {
            ...spec,
            steps: ((spec.steps as WorkflowStep[]) ?? []).map((s) =>
              ordered(s, stepOrder),
            ),
          },
          ["displayName", "description", "trigger", "steps"],
        )
      : ordered(spec, [
          "displayName",
          "description",
          "scopeKinds",
          "tools",
          "instructions",
        ]);
  return {
    apiVersion: "nines.dev/v1beta1",
    kind: r.kind,
    metadata: ordered(r.manifest.metadata, ["name", "project"]),
    spec: canonical,
  } as T;
}

export function toYAML(value: WorkflowResource | SkillResource): string {
  return stringify(value, { lineWidth: 0 });
}

// Reads YAML from the code view. It must be one resource of the expected
// kind; the server validates the rest.
export function fromYAML<T extends WorkflowResource | SkillResource>(
  text: string,
  kind: AutomationKind,
): T {
  const value = parse(text) as T | null;
  if (!value || typeof value !== "object" || Array.isArray(value))
    throw Error("Write one resource as YAML.");
  if (value.apiVersion !== "nines.dev/v1beta1" || value.kind !== kind)
    throw Error(`Use apiVersion nines.dev/v1beta1 and kind ${kind}.`);
  if (!value.metadata || !value.spec)
    throw Error("A resource needs metadata and spec.");
  return value;
}

const path = (kind: AutomationKind) =>
  kind === "Workflow" ? "/api/workflow-definitions" : "/api/skill-definitions";

export function listAutomations(
  scope: RequestScope,
  kind: AutomationKind,
  signal?: AbortSignal,
) {
  return api<{ items: AutomationResource[] }>(path(kind), scope, {
    signal,
  }).then((r) => r.items);
}
export function planAutomation(
  scope: RequestScope,
  value: WorkflowResource | SkillResource,
) {
  return api<ResourcePlan>("/api/resources/plan", scope, {
    method: "POST",
    headers: { "Content-Type": "application/yaml" },
    body: toYAML(value),
  });
}
export function saveAutomation(
  scope: RequestScope,
  value: WorkflowResource | SkillResource,
  expectedRevision: number,
) {
  return api<{ revision: number; digest: string }>(
    "/api/resources/apply",
    scope,
    {
      method: "POST",
      headers: {
        "Content-Type": "application/yaml",
        "If-Match": `"${expectedRevision}"`,
      },
      body: toYAML(value),
    },
  );
}
export function approveAutomation(
  scope: RequestScope,
  revision: AutomationRevision,
  reason: string,
) {
  return api<AutomationRevision>(
    `${path(revision.kind)}/${encodeURIComponent(revision.name)}/revisions/${revision.revision}/approve`,
    scope,
    {
      method: "POST",
      body: JSON.stringify({ digest: revision.digest, reason }),
    },
  );
}

// Splits a comma-separated field into IDs, dropping blanks.
export function idList(text: string): string[] {
  return text
    .split(",")
    .map((s) => s.trim())
    .filter(Boolean);
}

// A step's condition must name an earlier step. After a move or a removal,
// conditions that no longer do are dropped; the names of the steps that
// lost one are returned so the change can be announced.
export function keepConditionsValid(steps: WorkflowStep[]): {
  steps: WorkflowStep[];
  dropped: string[];
} {
  const seen = new Set<string>();
  const dropped: string[] = [];
  const out = steps.map((s) => {
    const valid = !s.if || seen.has(s.if.step);
    seen.add(s.id);
    if (valid) return s;
    dropped.push(s.id);
    const { if: _gone, ...rest } = s;
    return rest;
  });
  return { steps: out, dropped };
}

export type RunState =
  | "queued"
  | "running"
  | "waiting_approval"
  | "succeeded"
  | "failed"
  | "cancelled";
export type StepState =
  | "pending"
  | "running"
  | "waiting_approval"
  | "succeeded"
  | "failed"
  | "skipped";
export type WorkflowRunStep = {
  id: string;
  action: StepKind;
  state: StepState;
  startedAt?: string;
  finishedAt?: string;
  attempts?: number;
  findings?: boolean;
  message?: string;
  evidenceDigest?: string;
  review?: string;
  reviewRun?: string;
  actionItem?: string;
  approvedBy?: string;
};
export type WorkflowRun = {
  id: string;
  workflow: string;
  revision: number;
  digest: string;
  trigger: {
    kind: string;
    eventKey: string;
    burn?: string;
    slos?: string[];
    journeys?: string[];
    startedBy?: string;
    message?: string;
  };
  state: RunState;
  steps: WorkflowRunStep[];
  createdAt: string;
  updatedAt: string;
  version: number;
};

export const runStateLabels: Record<RunState, string> = {
  queued: "Queued",
  running: "Running",
  waiting_approval: "Waiting for approval",
  succeeded: "Succeeded",
  failed: "Failed",
  cancelled: "Cancelled",
};
export const stepStateLabels: Record<StepState, string> = {
  pending: "Not started",
  running: "Running",
  waiting_approval: "Waiting for approval",
  succeeded: "Succeeded",
  failed: "Failed",
  skipped: "Skipped",
};
export const finished = (state: RunState) =>
  state === "succeeded" || state === "failed" || state === "cancelled";

export function triggerText(run: WorkflowRun): string {
  const t = run.trigger;
  switch (t.kind) {
    case "manual":
      return `Started by ${t.startedBy ?? "a person"}${t.burn ? " for a burn" : ""}`;
    case "burnOpened":
      return "A budget burn opened";
    case "burnClosed":
      return "A budget burn closed";
    case "schedule":
      return "On schedule";
    case "budgetState":
      return t.message ?? "A budget state changed";
  }
  return t.kind;
}

export function listRuns(
  scope: RequestScope,
  workflow = "",
  signal?: AbortSignal,
) {
  const q = workflow ? `?workflow=${encodeURIComponent(workflow)}` : "";
  return api<{ items: WorkflowRun[] }>(`/api/workflow-runs${q}`, scope, {
    signal,
  }).then((r) => r.items);
}
export function startRun(
  scope: RequestScope,
  workflow: string,
  context: { burn?: string; slos?: string[] },
) {
  return api<WorkflowRun>(
    `/api/workflow-definitions/${encodeURIComponent(workflow)}/runs`,
    scope,
    { method: "POST", body: JSON.stringify(context) },
  );
}
export function approveStep(
  scope: RequestScope,
  run: WorkflowRun,
  step: string,
  reason: string,
) {
  return api<WorkflowRun>(
    `/api/workflow-runs/${encodeURIComponent(run.id)}/steps/${encodeURIComponent(step)}/approve`,
    scope,
    {
      method: "POST",
      body: JSON.stringify({ expectedVersion: run.version, reason }),
    },
  );
}
export function cancelRun(scope: RequestScope, run: WorkflowRun) {
  return api<WorkflowRun>(
    `/api/workflow-runs/${encodeURIComponent(run.id)}/cancel`,
    scope,
    {
      method: "POST",
      body: JSON.stringify({ expectedVersion: run.version }),
    },
  );
}

export function evaluateSkill(
  scope: RequestScope,
  name: string,
  revision: number,
  tier: "contract" | "behaviour",
) {
  return api<SkillEvaluation>(
    `/api/skill-definitions/${encodeURIComponent(name)}/revisions/${revision}/evaluations`,
    scope,
    { method: "POST", body: JSON.stringify({ tier }) },
  );
}
