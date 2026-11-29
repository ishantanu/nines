import { useEffect, useState } from "react";
import type { RequestScope } from "@/lib/api";
import { useFeature } from "@/lib/features";
import { navigateTo, workspacePath } from "@/lib/navigation";
import {
  actionLabels,
  listOpenActionItems,
  type OpenActionItem,
} from "@/lib/incidents";

// Open incident action items that change this SLO or journey, overdue
// first. Shows nothing when there are none, or when incidents are off.
export function OpenActionItems({
  scope,
  slo,
  journey,
}: {
  scope: RequestScope;
  slo?: string;
  journey?: string;
}) {
  const [items, setItems] = useState<OpenActionItem[]>([]);
  const incidentsOn = useFeature("incidents");
  useEffect(() => {
    if (!incidentsOn) return;
    const controller = new AbortController();
    listOpenActionItems(scope, { slo, journey }, controller.signal)
      .then(setItems)
      .catch(() => setItems([]));
    return () => controller.abort();
  }, [scope, slo, journey, incidentsOn]);
  if (!incidentsOn || !items.length) return null;
  return (
    <section
      aria-labelledby="open-action-items"
      className="rounded-md border p-3"
    >
      <h3 id="open-action-items" className="mb-2 text-sm font-medium">
        Open action items from incidents
      </h3>
      <ul className="space-y-1 text-sm">
        {items.map((a) => (
          <li key={a.incidentId + a.item.id}>
            <button
              className="text-left underline-offset-2 hover:underline"
              onClick={() =>
                navigateTo(
                  workspacePath(scope.tenant, "incidents", a.incidentId),
                )
              }
            >
              {a.item.title}
            </button>{" "}
            <span className="text-xs text-muted-foreground">
              {actionLabels[a.item.kind]}
              {a.item.owner ? ` · ${a.item.owner}` : ""}
              {a.item.due ? ` · due ${a.item.due}` : ""}
              {a.overdue ? " · overdue" : ""}
            </span>
          </li>
        ))}
      </ul>
    </section>
  );
}
