import { useEffect, useState } from "react";
import { Plus } from "lucide-react";
import { Badge } from "@/components/ui/badge";
import { Button } from "@/components/ui/button";
import { Card } from "@/components/ui/card";
import { canEdit, message, type Journey, type RequestScope } from "@/lib/api";
import {
  fromStored,
  listAutomations,
  newSkill,
  newWorkflow,
  type AutomationKind,
  type AutomationResource,
  type SkillResource,
  type WorkflowResource,
} from "@/lib/automation";
import { cn } from "@/lib/utils";
import { SkillEditor, WorkflowEditor } from "./workflow-builder";
import { TestRun, WorkflowRuns } from "./workflow-runs";
import { SkillEvaluations } from "./skill-evaluations";

function status(r: AutomationResource) {
  if (r.active?.revision === r.latest.revision)
    return (
      <Badge variant="secondary">Active · revision {r.latest.revision}</Badge>
    );
  return (
    <Badge variant="outline">
      Revision {r.latest.revision} awaiting approval
      {r.active ? ` · ${r.active.revision} active` : ""}
    </Badge>
  );
}

// The team's Workflows or Skills: a list beside the builder.
export function AutomationPanel({
  scope,
  kind,
  journeys,
}: {
  scope: RequestScope;
  kind: AutomationKind;
  journeys: Journey[];
}) {
  const [items, setItems] = useState<AutomationResource[]>([]);
  const [skills, setSkills] = useState<string[]>([]);
  const [selected, setSelected] = useState<string | null>(null);
  const [creating, setCreating] = useState(false);
  const [refresh, setRefresh] = useState(0);
  const [error, setError] = useState("");
  const [runsRefresh, setRunsRefresh] = useState(0);
  const noun = kind === "Workflow" ? "workflow" : "skill";
  useEffect(() => {
    const controller = new AbortController();
    Promise.all([
      listAutomations(scope, kind, controller.signal),
      kind === "Workflow"
        ? listAutomations(scope, "Skill", controller.signal)
        : Promise.resolve([]),
    ])
      .then(([list, team]) => {
        setItems(list);
        setSkills(team.map((s) => s.name));
        setError("");
      })
      .catch((e: unknown) => {
        if (!controller.signal.aborted) setError(message(e));
      });
    return () => controller.abort();
  }, [scope, kind, refresh]);
  const current = creating
    ? undefined
    : (items.find((i) => i.name === selected) ?? items[0]);
  const project = journeys[0]?.resource.manifest.metadata.project ?? "default";
  const saved = (name: string) => {
    setCreating(false);
    setSelected(name);
    setRefresh((n) => n + 1);
  };
  return (
    <div className="automation-workspace">
      <Card className="automation-list gap-0 py-0">
        <div className="panel-header">
          <h2 className="section-label">
            {kind === "Workflow" ? "Team workflows" : "Team skills"}
          </h2>
          {canEdit(scope) ? (
            <Button size="sm" onClick={() => setCreating(true)}>
              <Plus className="size-4" />
              New {noun}
            </Button>
          ) : null}
        </div>
        <div className="p-2">
          {items.map((r) => (
            <button
              key={r.name}
              className={cn(
                "mb-1 w-full rounded-md border border-transparent p-3 text-left hover:bg-muted focus-visible:outline-2 focus-visible:outline-ring",
                !creating &&
                  current?.name === r.name &&
                  "border-border bg-muted",
              )}
              aria-current={
                !creating && current?.name === r.name ? "true" : undefined
              }
              onClick={() => {
                setCreating(false);
                setSelected(r.name);
              }}
            >
              <p className="mb-2 break-words text-sm font-medium">
                {r.displayName || r.name}
              </p>
              {status(r)}
            </button>
          ))}
          {!items.length ? (
            <p className="p-3 text-sm text-muted-foreground">
              No team {noun}s yet.
              {canEdit(scope) ? ` Choose New ${noun} to build one.` : ""}
            </p>
          ) : null}
        </div>
      </Card>
      <Card className="min-w-0 p-4">
        {error ? (
          <p
            role="alert"
            className="mb-4 rounded-md border border-amber-200 bg-amber-50 p-3 text-sm text-amber-900"
          >
            {error}
          </p>
        ) : null}
        {kind === "Workflow" && (creating || current) ? (
          <WorkflowEditor
            key={current ? `${current.name}-${current.latest.revision}` : "new"}
            scope={scope}
            initial={
              current
                ? fromStored<WorkflowResource>(current.latest)
                : newWorkflow(project)
            }
            existing={current}
            skills={skills}
            journeys={journeys}
            onSaved={saved}
          />
        ) : kind === "Skill" && (creating || current) ? (
          <SkillEditor
            key={current ? `${current.name}-${current.latest.revision}` : "new"}
            scope={scope}
            initial={
              current
                ? fromStored<SkillResource>(current.latest)
                : newSkill(project)
            }
            existing={current}
            onSaved={saved}
          />
        ) : (
          <p className="text-sm text-muted-foreground">
            Workflows run steps when something happens to your SLOs, with a
            person approving each revision before it runs. Build one here or
            write it as YAML.
          </p>
        )}
        {kind === "Skill" && !creating && current ? (
          <SkillEvaluations
            scope={scope}
            revision={current.latest}
            onEvaluated={() => setRefresh((n) => n + 1)}
          />
        ) : null}
        {kind === "Workflow" && !creating && current ? (
          <section
            aria-labelledby="workflow-runs"
            className="mt-6 space-y-4 border-t pt-4"
          >
            <h3 id="workflow-runs" className="text-sm font-medium">
              Runs
            </h3>
            {current.active ? (
              canEdit(scope) ? (
                <TestRun
                  scope={scope}
                  workflow={current.name}
                  onStarted={() => setRunsRefresh((n) => n + 1)}
                />
              ) : null
            ) : (
              <p className="text-sm text-muted-foreground">
                It runs once a revision is approved.
              </p>
            )}
            <WorkflowRuns
              scope={scope}
              workflow={current.name}
              refresh={runsRefresh}
            />
          </section>
        ) : null}
      </Card>
    </div>
  );
}
