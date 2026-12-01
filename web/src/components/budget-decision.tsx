import type { ErrorBudgetDecision } from "@/lib/api";
import { percent } from "@/lib/api";
import { Card, CardHeader, CardTitle, CardContent } from "./ui/card";
export function BudgetDecisionPanel({
  decision,
  frozen = false,
}: {
  decision: ErrorBudgetDecision;
  frozen?: boolean;
}) {
  const label =
    {
      not_configured: "No response policy",
      insufficient_evidence: "Insufficient evidence",
      review_required: "Owner review required",
      blocked: "Budget exhausted",
      proceed: "Within budget policy",
    }[decision.state] || "Decision unavailable";
  return (
    <Card className="gap-0 py-0">
      <CardHeader className="border-b p-4">
        <CardTitle className="text-sm">
          {frozen
            ? "Budget evidence at proposal preparation"
            : "Error-budget response"}
        </CardTitle>
      </CardHeader>
      <CardContent className="space-y-2 p-4 text-sm">
        <p className="font-medium">{label}</p>
        <p>{decision.message}</p>
        {decision.band ? (
          <p
            className="rounded-md border p-3"
            aria-label="Agreed response level"
          >
            <span className="font-medium">
              Response level: {decision.band.name}
            </span>{" "}
            (remaining budget at or below {percent(decision.band.below, 0)}).{" "}
            {decision.band.response}
          </p>
        ) : null}
        {decision.requiredPostmortems?.length ? (
          <div
            className="rounded-md border border-amber-200 bg-amber-50 p-3 text-amber-900"
            aria-label="Required postmortems"
          >
            <p className="font-medium">Postmortems required by this policy</p>
            <ul className="mt-1 space-y-1">
              {decision.requiredPostmortems.map((r) => (
                <li key={r.burnId}>
                  {r.title}: consumed {percent(r.consumed, 1)} of the budget,
                  above {percent(r.threshold, 0)}. No postmortem published yet.
                </li>
              ))}
            </ul>
          </div>
        ) : null}
        {/* The SLO page lists its open action items itself. */}
        {frozen && decision.overdueActionItems?.length ? (
          <div
            className="rounded-md border border-amber-200 bg-amber-50 p-3 text-amber-900"
            aria-label="Overdue action items"
          >
            <p className="font-medium">Overdue action items</p>
            <ul className="mt-1 space-y-1">
              {decision.overdueActionItems.map((a) => (
                <li key={`${a.burnId}/${a.id}`}>
                  {a.title} ({a.owner || "no owner"}), due {a.due}, from{" "}
                  {a.burnTitle}.
                </li>
              ))}
            </ul>
          </div>
        ) : null}
        <dl className="grid gap-3 sm:grid-cols-3">
          <div>
            <dt className="text-muted-foreground">Remaining budget</dt>
            <dd>{percent(decision.budgetRemainingFraction, 2)}</dd>
          </div>
          <div>
            <dt className="text-muted-foreground">Responsible owner</dt>
            <dd>{decision.owner || "Unassigned"}</dd>
          </div>
          <div>
            <dt className="text-muted-foreground">Definition revision</dt>
            <dd>{decision.revision}</dd>
          </div>
        </dl>
        {decision.runbookURL && /^https?:\/\//i.test(decision.runbookURL) ? (
          <a
            className="inline-block underline underline-offset-4"
            href={decision.runbookURL}
            target="_blank"
            rel="noopener noreferrer"
          >
            Open runbook
          </a>
        ) : null}
        {decision.evidence ? (
          <p className="text-xs text-muted-foreground">
            {percent(decision.evidence.coverage, 2)} window coverage ·{" "}
            {decision.evidence.total.toLocaleString()} eligible events /{" "}
            {decision.evidence.minimumEvents.toLocaleString()} minimum ·{" "}
            {decision.evidence.freshness.state} samples
          </p>
        ) : null}
        <p className="text-xs text-muted-foreground">
          Evidence cutoff: {new Date(decision.evaluatedAt).toISOString()}.{" "}
          {frozen
            ? "This saved decision is historical. Read current evidence before release."
            : "A budget decision grants no deployment permission. CI can enforce it with nines budget --check."}
        </p>
      </CardContent>
    </Card>
  );
}
