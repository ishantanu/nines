import { useEffect, useState } from "react";
import { Trash2 } from "lucide-react";
import { Button } from "@/components/ui/button";
import { Input } from "@/components/ui/input";
import { Label } from "@/components/ui/label";
import { NativeSelect } from "@/components/ui/select";
import { Textarea } from "@/components/ui/textarea";
import { WorkflowCanvas } from "./workflow-canvas";
import { canEdit, message, type Journey, type RequestScope } from "@/lib/api";
import {
  approveAutomation,
  budgetStates,
  builtinSkills,
  coverages,
  fromYAML,
  idList,
  keepConditionsValid,
  newStep,
  newTrigger,
  planAutomation,
  saveAutomation,
  skillTools,
  stepKind,
  stepLabels,
  toYAML,
  triggerKind,
  triggerLabels,
  type AutomationResource,
  type BurnFilter,
  type ResourcePlan,
  type SkillResource,
  type TriggerKind,
  type WorkflowResource,
  type WorkflowStep,
} from "@/lib/automation";

const field = "h-9 w-full rounded-md border bg-background px-3 text-sm";

type Editable = WorkflowResource | SkillResource;

// Save, approval and the code view, shared by the workflow and skill
// editors. The builder and the code view edit one resource; switching views
// parses or prints it, so they never disagree.
function EditorShell<T extends Editable>({
  scope,
  value,
  onChange,
  existing,
  onSaved,
  children,
}: {
  scope: RequestScope;
  value: T;
  onChange: (value: T) => void;
  existing?: AutomationResource;
  onSaved: (name: string) => void;
  children: React.ReactNode;
}) {
  const [view, setView] = useState<"builder" | "code">("builder");
  const [code, setCode] = useState("");
  const [codeError, setCodeError] = useState("");
  const [plan, setPlan] = useState<ResourcePlan | null>(null);
  const [error, setError] = useState("");
  const [busy, setBusy] = useState(false);
  const [reason, setReason] = useState("");
  const writable = canEdit(scope);
  const latest = existing?.latest;
  const pending =
    latest &&
    !latest.approval &&
    existing?.active?.revision !== latest.revision;
  // A check describes exactly what was checked; any edit needs a new one.
  useEffect(() => setPlan(null), [value]);

  function show(next: "builder" | "code") {
    if (next === view) return;
    if (next === "code") {
      setCode(toYAML(value));
      setCodeError("");
      setView("code");
      return;
    }
    try {
      onChange(fromYAML<T>(code, value.kind));
      setCodeError("");
      setView("builder");
    } catch (e) {
      setCodeError(message(e));
    }
  }
  // The resource as it would be saved: from the code view when it is open.
  function current(): T {
    return view === "code" ? fromYAML<T>(code, value.kind) : value;
  }
  async function run(work: () => Promise<void>) {
    setBusy(true);
    setError("");
    try {
      await work();
    } catch (e) {
      setError(message(e));
    } finally {
      setBusy(false);
    }
  }

  return (
    <div className="space-y-4">
      <div
        role="group"
        aria-label="Editor view"
        className="flex flex-wrap items-center gap-2"
      >
        <Button
          size="sm"
          variant={view === "builder" ? "default" : "outline"}
          aria-pressed={view === "builder"}
          onClick={() => show("builder")}
        >
          Builder
        </Button>
        <Button
          size="sm"
          variant={view === "code" ? "default" : "outline"}
          aria-pressed={view === "code"}
          onClick={() => show("code")}
        >
          Code
        </Button>
        <span className="text-xs text-muted-foreground">
          Both views edit the same nines.dev/v1beta1 YAML.
        </span>
      </div>
      {view === "builder" ? (
        children
      ) : (
        <div className="space-y-2">
          <Label htmlFor="automation-code">YAML</Label>
          <Textarea
            id="automation-code"
            className="min-h-96 font-mono text-xs"
            value={code}
            spellCheck={false}
            onChange={(e) => {
              setCode(e.target.value);
              setPlan(null);
            }}
          />
          {codeError ? (
            <p role="alert" className="text-sm text-amber-900">
              {codeError}
            </p>
          ) : null}
        </div>
      )}

      {error ? (
        <p
          role="alert"
          className="rounded-md border border-amber-200 bg-amber-50 p-3 text-sm text-amber-900"
        >
          {error}
        </p>
      ) : null}
      {plan ? (
        <div role="status" className="rounded-md border p-3 text-sm">
          <p className="font-medium">
            {plan.action === "unchanged"
              ? "No changes to save."
              : plan.action === "create"
                ? "Ready to save as revision 1."
                : `Ready to save as revision ${plan.expectedRevision + 1}.`}
          </p>
          {[...(plan.warnings ?? []), ...(plan.notes ?? [])].map((w) => (
            <p key={w} className="mt-1 text-xs text-muted-foreground">
              {w}
            </p>
          ))}
        </div>
      ) : null}
      {writable ? (
        <div className="flex flex-wrap gap-2">
          <Button
            variant="outline"
            disabled={busy}
            onClick={() =>
              void run(async () =>
                setPlan(await planAutomation(scope, current())),
              )
            }
          >
            Check
          </Button>
          <Button
            disabled={busy || !plan || plan.action === "unchanged"}
            onClick={() =>
              void run(async () => {
                const next = current();
                await saveAutomation(scope, next, plan!.expectedRevision);
                setPlan(null);
                onSaved(next.metadata.name);
              })
            }
          >
            Save revision
          </Button>
        </div>
      ) : null}

      {latest ? (
        <section
          aria-labelledby="automation-approval"
          className="space-y-2 border-t pt-4"
        >
          <h3 id="automation-approval" className="text-sm font-medium">
            Approval
          </h3>
          <p className="text-sm">
            Revision {latest.revision} saved by{" "}
            {latest.savedByName || latest.savedBy} on{" "}
            {new Date(latest.savedAt).toLocaleString()}.{" "}
            {existing?.active
              ? `Revision ${existing.active.revision} is active.`
              : "No revision is active yet."}
          </p>
          <p className="break-all font-mono text-xs text-muted-foreground">
            SHA-256 {latest.digest}
          </p>
          {latest.approval ? (
            <p className="text-sm text-muted-foreground">
              Approved by {latest.approval.byName || latest.approval.by} on{" "}
              {new Date(latest.approval.at).toLocaleString()}
              {latest.approval.reason ? `: ${latest.approval.reason}` : "."}
            </p>
          ) : pending && writable && !existing?.canApprove ? (
            <p className="text-sm text-muted-foreground">
              Waiting for an owner or editor other than its author to approve
              it.
            </p>
          ) : pending && writable && existing?.canApprove ? (
            <div className="space-y-2">
              <p className="text-sm text-muted-foreground">
                A person other than the author approves the revision they read.
                It becomes the active one.
              </p>
              <Label htmlFor="approval-reason">Reason (optional)</Label>
              <Input
                id="approval-reason"
                value={reason}
                maxLength={500}
                onChange={(e) => setReason(e.target.value)}
              />
              <Button
                disabled={busy}
                onClick={() =>
                  void run(async () => {
                    await approveAutomation(scope, latest, reason);
                    setReason("");
                    onSaved(latest.name);
                  })
                }
              >
                Approve revision {latest.revision}
              </Button>
            </div>
          ) : null}
        </section>
      ) : null}
    </div>
  );
}

function MetadataFields<T extends Editable>({
  value,
  onChange,
  isNew,
  noun,
}: {
  value: T;
  onChange: (value: T) => void;
  isNew: boolean;
  noun: string;
}) {
  return (
    <div className="grid gap-3 sm:grid-cols-2">
      <div className="space-y-1">
        <Label htmlFor="automation-display-name">Name</Label>
        <Input
          id="automation-display-name"
          value={value.spec.displayName}
          maxLength={120}
          onChange={(e) =>
            onChange({
              ...value,
              spec: { ...value.spec, displayName: e.target.value },
            })
          }
        />
      </div>
      <div className="space-y-1">
        <Label htmlFor="automation-id">ID</Label>
        <Input
          id="automation-id"
          value={value.metadata.name}
          maxLength={63}
          disabled={!isNew}
          placeholder={`${noun}-id`}
          onChange={(e) =>
            onChange({
              ...value,
              metadata: { ...value.metadata, name: e.target.value },
            })
          }
        />
      </div>
      <div className="space-y-1 sm:col-span-2">
        <Label htmlFor="automation-description">Description</Label>
        <Input
          id="automation-description"
          value={value.spec.description ?? ""}
          maxLength={500}
          onChange={(e) =>
            onChange({
              ...value,
              spec: {
                ...value.spec,
                description: e.target.value || undefined,
              },
            })
          }
        />
      </div>
    </div>
  );
}

function Choices({
  legend,
  options,
  chosen,
  onChange,
  labels = {},
}: {
  legend: string;
  options: readonly string[];
  chosen: string[];
  onChange: (next: string[]) => void;
  labels?: Record<string, string>;
}) {
  return (
    <fieldset className="space-y-1">
      <legend className="text-sm font-medium">{legend}</legend>
      <div className="flex flex-wrap gap-x-4 gap-y-1">
        {options.map((o) => (
          <label key={o} className="flex items-center gap-2 text-sm">
            <input
              type="checkbox"
              checked={chosen.includes(o)}
              onChange={(e) =>
                onChange(
                  e.target.checked
                    ? [...chosen, o]
                    : chosen.filter((x) => x !== o),
                )
              }
            />
            {labels[o] ?? o.replaceAll("_", " ")}
          </label>
        ))}
      </div>
    </fieldset>
  );
}

function IdsField({
  id,
  label,
  value,
  onChange,
}: {
  id: string;
  label: string;
  value?: string[];
  onChange: (next: string[] | undefined) => void;
}) {
  return (
    <div className="space-y-1">
      <Label htmlFor={id}>{label}</Label>
      <Input
        id={id}
        placeholder="All, or a, b"
        defaultValue={(value ?? []).join(", ")}
        onBlur={(e) => {
          const ids = idList(e.target.value);
          onChange(ids.length ? ids : undefined);
        }}
      />
    </div>
  );
}

function TriggerEditor({
  value,
  onChange,
}: {
  value: WorkflowResource["spec"]["trigger"];
  onChange: (next: WorkflowResource["spec"]["trigger"]) => void;
}) {
  const kind = triggerKind(value) ?? "manual";
  const burn: BurnFilter | undefined = value.burnOpened ?? value.burnClosed;
  const setBurn = (next: BurnFilter) =>
    onChange(
      kind === "burnOpened" ? { burnOpened: next } : { burnClosed: next },
    );
  return (
    <section aria-labelledby="trigger-heading" className="space-y-3">
      <h3 id="trigger-heading" className="text-sm font-medium">
        When
      </h3>
      <NativeSelect
        aria-label="Trigger"
        className={field}
        value={kind}
        onChange={(e) => onChange(newTrigger(e.target.value as TriggerKind))}
      >
        {(Object.keys(triggerLabels) as TriggerKind[]).map((k) => (
          <option key={k} value={k}>
            {triggerLabels[k]}
          </option>
        ))}
      </NativeSelect>
      {burn ? (
        <div key={kind} className="grid gap-3 sm:grid-cols-2">
          <IdsField
            id="trigger-slos"
            label="SLOs"
            value={burn.slos}
            onChange={(slos) => setBurn({ ...burn, slos })}
          />
          <IdsField
            id="trigger-journeys"
            label="Journeys"
            value={burn.journeys}
            onChange={(journeys) => setBurn({ ...burn, journeys })}
          />
          <div className="sm:col-span-2">
            <Choices
              legend="Coverage (any when none is chosen)"
              options={coverages}
              chosen={burn.coverage ?? []}
              onChange={(c) =>
                setBurn({
                  ...burn,
                  coverage: c.length
                    ? (c as BurnFilter["coverage"])
                    : undefined,
                })
              }
            />
          </div>
        </div>
      ) : null}
      {value.budgetState ? (
        <div className="grid gap-3">
          <Choices
            legend="Budget states"
            options={budgetStates}
            chosen={value.budgetState.states}
            onChange={(states) =>
              onChange({ budgetState: { ...value.budgetState!, states } })
            }
          />
          <IdsField
            id="trigger-budget-slos"
            label="SLOs"
            value={value.budgetState.slos}
            onChange={(slos) =>
              onChange({ budgetState: { ...value.budgetState!, slos } })
            }
          />
        </div>
      ) : null}
      {value.schedule ? (
        <div className="grid gap-3 sm:grid-cols-3">
          <div className="space-y-1">
            <Label htmlFor="trigger-cron">Cron, in UTC</Label>
            <Input
              id="trigger-cron"
              className="font-mono"
              value={value.schedule.cron}
              onChange={(e) =>
                onChange({
                  schedule: { ...value.schedule!, cron: e.target.value },
                })
              }
            />
            <p className="text-xs text-muted-foreground">
              Minute, hour, day, month, weekday. 0 9 * * 1 is Mondays at 09:00.
            </p>
          </div>
          <IdsField
            id="trigger-schedule-slos"
            label="SLOs to review"
            value={value.schedule.slos}
            onChange={(slos) =>
              onChange({ schedule: { ...value.schedule!, slos } })
            }
          />
          <IdsField
            id="trigger-schedule-journeys"
            label="Journeys to review"
            value={value.schedule.journeys}
            onChange={(journeys) =>
              onChange({ schedule: { ...value.schedule!, journeys } })
            }
          />
        </div>
      ) : null}
    </section>
  );
}

function StepForm({
  step,
  earlier,
  skills,
  journeys,
  onChange,
  onRemove,
}: {
  step: WorkflowStep;
  earlier: string[];
  skills: string[];
  journeys: Journey[];
  onChange: (next: WorkflowStep) => void;
  onRemove: () => void;
}) {
  const kind = stepKind(step);
  return (
    <div className="space-y-3 rounded-md border p-3">
      <div className="flex flex-wrap items-center justify-between gap-2">
        <h4 className="text-sm font-medium">
          {kind ? stepLabels[kind] : "Step"}
        </h4>
        <Button variant="outline" size="sm" onClick={onRemove}>
          <Trash2 className="size-4" />
          Remove step
        </Button>
      </div>
      <div className="grid gap-3 sm:grid-cols-2">
        <div className="space-y-1 sm:col-span-2">
          <Label htmlFor="step-id">Step ID</Label>
          <Input
            id="step-id"
            value={step.id}
            maxLength={63}
            onChange={(e) => onChange({ ...step, id: e.target.value })}
          />
        </div>
        <div className="space-y-1">
          <Label htmlFor="step-if">Only if step</Label>
          <NativeSelect
            id="step-if"
            className={field}
            value={step.if?.step ?? ""}
            onChange={(e) =>
              onChange({
                ...step,
                if: e.target.value
                  ? {
                      step: e.target.value,
                      outcome: step.if?.outcome ?? "succeeded",
                    }
                  : undefined,
              })
            }
          >
            <option value="">Always run</option>
            {earlier.map((id) => (
              <option key={id} value={id}>
                {id}
              </option>
            ))}
          </NativeSelect>
        </div>
        {step.if ? (
          <div className="space-y-1">
            <Label htmlFor="step-outcome">Had outcome</Label>
            <NativeSelect
              id="step-outcome"
              className={field}
              value={step.if.outcome}
              onChange={(e) =>
                onChange({
                  ...step,
                  if: {
                    ...step.if!,
                    outcome: e.target.value as "succeeded",
                  },
                })
              }
            >
              <option value="succeeded">succeeded</option>
              <option value="failed">failed</option>
              <option value="findings">reported findings</option>
            </NativeSelect>
          </div>
        ) : null}
      </div>
      {step.runSkill ? (
        <div className="grid gap-3">
          <div className="space-y-1">
            <Label htmlFor="step-skill">Skill</Label>
            <NativeSelect
              id="step-skill"
              className={field}
              value={step.runSkill.skill}
              onChange={(e) =>
                onChange({
                  ...step,
                  runSkill: { ...step.runSkill!, skill: e.target.value },
                })
              }
            >
              {[...new Set([...builtinSkills, ...skills, step.runSkill.skill])]
                .filter(Boolean)
                .map((s) => (
                  <option key={s} value={s}>
                    {s}
                  </option>
                ))}
            </NativeSelect>
          </div>
          <div className="space-y-1">
            <Label htmlFor="step-question">Question</Label>
            <Textarea
              id="step-question"
              value={step.runSkill.question}
              maxLength={4000}
              onChange={(e) =>
                onChange({
                  ...step,
                  runSkill: { ...step.runSkill!, question: e.target.value },
                })
              }
            />
          </div>
        </div>
      ) : null}
      {step.requireApproval ? (
        <div className="space-y-1">
          <Label htmlFor="step-reason">What the approver checks</Label>
          <Input
            id="step-reason"
            value={step.requireApproval.reason ?? ""}
            maxLength={500}
            onChange={(e) =>
              onChange({
                ...step,
                requireApproval: { reason: e.target.value || undefined },
              })
            }
          />
        </div>
      ) : null}
      {step.addActionItem ? (
        <div className="grid gap-3 sm:grid-cols-3">
          <div className="space-y-1 sm:col-span-3">
            <Label htmlFor="step-action-title">Action item</Label>
            <Input
              id="step-action-title"
              value={step.addActionItem.title}
              maxLength={300}
              onChange={(e) =>
                onChange({
                  ...step,
                  addActionItem: {
                    ...step.addActionItem!,
                    title: e.target.value,
                  },
                })
              }
            />
          </div>
          <div className="space-y-1">
            <Label htmlFor="step-action-kind">Kind</Label>
            <NativeSelect
              id="step-action-kind"
              className={field}
              value={step.addActionItem.kind}
              onChange={(e) =>
                onChange({
                  ...step,
                  addActionItem: {
                    ...step.addActionItem!,
                    kind: e.target.value,
                  },
                })
              }
            >
              <option value="prevent">Prevent</option>
              <option value="detect">Detect</option>
              <option value="mitigate">Mitigate</option>
            </NativeSelect>
          </div>
          <div className="space-y-1">
            <Label htmlFor="step-action-owner">Owner</Label>
            <Input
              id="step-action-owner"
              value={step.addActionItem.owner ?? ""}
              maxLength={200}
              onChange={(e) =>
                onChange({
                  ...step,
                  addActionItem: {
                    ...step.addActionItem!,
                    owner: e.target.value || undefined,
                  },
                })
              }
            />
          </div>
        </div>
      ) : null}
      {step.proposeJourneyChange ? (
        <div className="space-y-1">
          <Label htmlFor="step-journey">Journey</Label>
          <NativeSelect
            id="step-journey"
            className={field}
            value={step.proposeJourneyChange.journey}
            onChange={(e) =>
              onChange({
                ...step,
                proposeJourneyChange: { journey: e.target.value },
              })
            }
          >
            <option value="">Choose a journey</option>
            {journeys.map((j) => (
              <option
                key={j.resource.manifest.metadata.name}
                value={j.resource.manifest.metadata.name}
              >
                {j.resource.manifest.spec.displayName}
              </option>
            ))}
          </NativeSelect>
          <p className="text-xs text-muted-foreground">
            The proposal still needs its own approval before it is applied.
          </p>
        </div>
      ) : null}
      {step.notify ? (
        <div className="space-y-1">
          <Label htmlFor="step-message">Message</Label>
          <Input
            id="step-message"
            value={step.notify.message ?? ""}
            maxLength={500}
            onChange={(e) =>
              onChange({
                ...step,
                notify: { message: e.target.value || undefined },
              })
            }
          />
          <p className="text-xs text-muted-foreground">
            Sent, signed, to the tenant's workflow webhook. The operator sets
            the destination.
          </p>
        </div>
      ) : null}
      {step.captureEvidence ? (
        <p className="text-sm text-muted-foreground">
          Captures the SLOs, journeys and burn as they are, under a digest, for
          the steps after it.
        </p>
      ) : null}
    </div>
  );
}

export function WorkflowEditor({
  scope,
  initial,
  existing,
  skills,
  journeys,
  onSaved,
}: {
  scope: RequestScope;
  initial: WorkflowResource;
  existing?: AutomationResource;
  skills: string[];
  journeys: Journey[];
  onSaved: (name: string) => void;
}) {
  const [value, setValue] = useState(initial);
  const steps = value.spec.steps;
  // "" selects the trigger.
  const [selected, setSelected] = useState("");
  const [notice, setNotice] = useState("");
  const setSteps = (next: WorkflowStep[]) => {
    const { steps: valid, dropped } = keepConditionsValid(next);
    setNotice(
      dropped.length
        ? `Removed the condition on ${dropped.join(", ")}: it must name an earlier step.`
        : "",
    );
    setValue({ ...value, spec: { ...value.spec, steps: valid } });
  };
  const index = steps.findIndex((s) => s.id === selected);
  const current = index >= 0 ? steps[index] : undefined;
  return (
    <EditorShell
      scope={scope}
      value={value}
      onChange={setValue}
      existing={existing}
      onSaved={onSaved}
    >
      <div className="space-y-6">
        <MetadataFields
          value={value}
          onChange={setValue}
          isNew={!existing}
          noun="workflow"
        />
        <section aria-labelledby="flow-heading" className="space-y-3">
          <h3 id="flow-heading" className="text-sm font-medium">
            Flow
          </h3>
          <WorkflowCanvas
            value={value}
            selected={selected}
            disabled={!canEdit(scope)}
            onSelect={setSelected}
            onStepsChange={(next) => setSteps(next)}
            onAdd={(kind, at) => {
              const step = newStep(
                kind,
                steps.map((s) => s.id),
              );
              setSteps([...steps.slice(0, at), step, ...steps.slice(at)]);
              setSelected(step.id);
            }}
          />
          {notice ? (
            <p role="status" className="text-sm text-amber-900">
              {notice}
            </p>
          ) : null}
        </section>
        {current ? (
          <StepForm
            key={index}
            step={current}
            earlier={steps.slice(0, index).map((s) => s.id)}
            skills={skills}
            journeys={journeys}
            onChange={(next) => {
              setSteps(steps.map((s, n) => (n === index ? next : s)));
              setSelected(next.id);
            }}
            onRemove={() => {
              const rest = steps.filter((_, n) => n !== index);
              setSteps(rest);
              setSelected(rest[Math.max(0, index - 1)]?.id ?? "");
            }}
          />
        ) : (
          <div className="rounded-md border p-3">
            <TriggerEditor
              value={value.spec.trigger}
              onChange={(trigger) =>
                setValue({ ...value, spec: { ...value.spec, trigger } })
              }
            />
          </div>
        )}
      </div>
    </EditorShell>
  );
}

export function SkillEditor({
  scope,
  initial,
  existing,
  onSaved,
}: {
  scope: RequestScope;
  initial: SkillResource;
  existing?: AutomationResource;
  onSaved: (name: string) => void;
}) {
  const [value, setValue] = useState(initial);
  const spec = value.spec;
  const setSpec = (next: Partial<SkillResource["spec"]>) =>
    setValue({ ...value, spec: { ...spec, ...next } });
  return (
    <EditorShell
      scope={scope}
      value={value}
      onChange={setValue}
      existing={existing}
      onSaved={onSaved}
    >
      <div className="space-y-5">
        <MetadataFields
          value={value}
          onChange={setValue}
          isNew={!existing}
          noun="skill"
        />
        <Choices
          legend="Reviews"
          options={["ServiceLevelObjective", "CriticalUserJourney"]}
          labels={{
            ServiceLevelObjective: "SLOs",
            CriticalUserJourney: "Critical user journeys",
          }}
          chosen={spec.scopeKinds}
          onChange={(c) =>
            setSpec({ scopeKinds: c as SkillResource["spec"]["scopeKinds"] })
          }
        />
        <Choices
          legend="Read-only tools it may use"
          options={skillTools}
          chosen={spec.tools}
          onChange={(tools) => setSpec({ tools })}
        />
        <div className="space-y-1">
          <Label htmlFor="skill-instructions">Instructions</Label>
          <Textarea
            id="skill-instructions"
            className="min-h-48"
            value={spec.instructions}
            maxLength={4000}
            onChange={(e) => setSpec({ instructions: e.target.value })}
          />
          <p className="text-xs text-muted-foreground">
            At most 4000 bytes. The skill reads captured evidence with the tools
            above, cites its digest, and cannot change configuration. Its output
            is treated as untrusted findings.
          </p>
        </div>
      </div>
    </EditorShell>
  );
}
