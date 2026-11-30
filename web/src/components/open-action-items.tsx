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
// first. Shows nothing when there are none, or when budget burns are off.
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
  const burnsOn = useFeature("burns");
  useEffect(() => {
    if (!burnsOn) return;
    const controller = new AbortController();
    listOpenActionItems(scope, { slo, journey }, controller.signal)
      .then(setItems)
      .catch(() => setItems([]));
    return () => controller.abort();
  }, [scope, slo, journey, burnsOn]);
  if (!burnsOn || !items.length) return null;
  return (
    <section
      aria-labelledby="open-action-items"
      className="rounded-md border p-3"
    >
      <h3 id="open-action-items" className="mb-2 text-sm font-medium">
        Open action items from budget burns
      </h3>
      <ul className="space-y-1 text-sm">
        {items.map((a) => (
          <li key={a.burnId + a.item.id}>
            <button
              className="text-left underline-offset-2 hover:underline"
              onClick={() =>
                navigateTo(workspacePath(scope.tenant, "burns", a.burnId))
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
