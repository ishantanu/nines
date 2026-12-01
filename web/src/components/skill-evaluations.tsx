import { useState } from "react";
import { CheckCircle2, XCircle } from "lucide-react";
import { Button } from "@/components/ui/button";
import { canEdit, message, type RequestScope } from "@/lib/api";
import {
  evaluateSkill,
  type AutomationRevision,
  type SkillEvaluation,
} from "@/lib/automation";

const tierLabels = {
  contract: "Contract checks",
  behaviour: "Behaviour with the model",
};

function Result({ e }: { e: SkillEvaluation }) {
  return (
    <div className="space-y-2 rounded-md border p-3">
      <p className="text-sm font-medium">
        {tierLabels[e.tier]}: {e.passed} of {e.total} passed
      </p>
      <p className="text-xs text-muted-foreground">
        {new Date(e.at).toLocaleString()} by {e.by}
        {e.model ? ` · ${e.model.provider} ${e.model.model}` : ""}
      </p>
      <ul className="space-y-2">
        {e.cases.map((c) => (
          <li key={c.name} className="flex gap-2 text-sm">
            {c.passed ? (
              <CheckCircle2
                className="mt-0.5 size-4 shrink-0 text-[var(--status-healthy)]"
                aria-label="Passed"
              />
            ) : (
              <XCircle
                className="mt-0.5 size-4 shrink-0 text-[var(--status-degraded)]"
                aria-label="Failed"
              />
            )}
            <div className="min-w-0 space-y-1">
              <p className="font-medium">{c.name}</p>
              {c.answer ? (
                <p className="break-words text-muted-foreground">{c.answer}</p>
              ) : null}
              {c.problems?.map((p) => (
                <p key={p} className="break-words text-amber-900">
                  {p}
                </p>
              ))}
            </div>
          </li>
        ))}
      </ul>
    </div>
  );
}

// The latest revision's evals: contract checks need no model; the behaviour
// tier asks the tenant's review model each case and spends its budget.
export function SkillEvaluations({
  scope,
  revision,
  onEvaluated,
}: {
  scope: RequestScope;
  revision: AutomationRevision;
  onEvaluated: () => void;
}) {
  const [busy, setBusy] = useState("");
  const [error, setError] = useState("");
  const results = revision.evaluations ?? [];
  async function run(tier: "contract" | "behaviour") {
    setBusy(tier);
    setError("");
    try {
      await evaluateSkill(scope, revision.name, revision.revision, tier);
      onEvaluated();
    } catch (e) {
      setError(message(e));
    } finally {
      setBusy("");
    }
  }
  return (
    <section
      aria-labelledby="skill-evaluations"
      className="mt-6 space-y-3 border-t pt-4"
    >
      <h3 id="skill-evaluations" className="text-sm font-medium">
        Evaluations of revision {revision.revision}
      </h3>
      <p className="text-xs text-muted-foreground">
        Write cases under spec.evals in the code view. Contract checks run the
        reviewer's own checks with scripted answers and need no model. The
        behaviour tier asks the configured model each case.
      </p>
      {canEdit(scope) ? (
        <div className="flex flex-wrap gap-2">
          <Button
            size="sm"
            variant="outline"
            disabled={!!busy}
            onClick={() => void run("contract")}
          >
            {busy === "contract" ? "Running…" : "Run contract checks"}
          </Button>
          <Button
            size="sm"
            variant="outline"
            disabled={!!busy}
            onClick={() => void run("behaviour")}
          >
            {busy === "behaviour" ? "Running…" : "Run with the model"}
          </Button>
        </div>
      ) : null}
      {error ? (
        <p role="alert" className="text-sm text-amber-900">
          {error}
        </p>
      ) : null}
      {results.length ? (
        results.map((e) => <Result key={e.tier} e={e} />)
      ) : (
        <p className="text-sm text-muted-foreground">
          No evaluation recorded for this revision.
        </p>
      )}
    </section>
  );
}
