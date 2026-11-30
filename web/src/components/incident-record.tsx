import { useEffect, useState } from "react";
import { ExternalLink, Plus, Trash2 } from "lucide-react";
import { Button } from "@/components/ui/button";
import { Input } from "@/components/ui/input";
import { Label } from "@/components/ui/label";
import { NativeSelect } from "@/components/ui/select";
import type { Journey, Objective } from "@/lib/api";
import {
  DEFINE_SLO_ACTION,
  STANDING_ACTIONS,
  actionLabels,
  toolName,
  type ActionItem,
  type ActionKind,
  type Incident,
  type IncidentLinks,
} from "@/lib/incidents";

const field = "h-9 w-full rounded-md border bg-background px-3 text-sm";

// Where the response and the postmortem live. Nines links to them; the
// team's incident tool and documents stay the record.
export function IncidentLinksEditor({
  incident,
  writable,
  busy,
  onSave,
}: {
  incident: Incident;
  writable: boolean;
  busy: boolean;
  onSave: (links: IncidentLinks) => void;
}) {
  const [links, setLinks] = useState<IncidentLinks>(incident.links ?? {});
  const [editing, setEditing] = useState(false);
  useEffect(() => {
    setLinks(incident.links ?? {});
    setEditing(false);
    // Only a new revision replaces what is being edited; the 30-second
    // refresh of the same revision does not.
    // eslint-disable-next-line react-hooks/exhaustive-deps
  }, [incident.id, incident.revision]);
  const tool = incident.signals?.[0]?.source;
  if (!editing)
    return (
      <section aria-labelledby="incident-links" className="space-y-2">
        <div className="flex items-center justify-between gap-2">
          <h3 id="incident-links" className="text-sm font-medium">
            Response and postmortem
          </h3>
          {writable ? (
            <Button
              size="sm"
              variant="outline"
              disabled={busy}
              onClick={() => setEditing(true)}
            >
              Edit links
            </Button>
          ) : null}
        </div>
        <ul className="space-y-1 text-sm">
          <li>
            {incident.links?.incident ? (
              <a
                href={incident.links.incident}
                target="_blank"
                rel="noreferrer noopener"
                className="inline-flex items-center gap-1 underline"
              >
                Open the incident{tool ? ` in ${toolName(tool)}` : ""}
                <ExternalLink className="size-3" aria-hidden />
              </a>
            ) : (
              <span className="text-muted-foreground">
                No link to the incident in your response tool.
              </span>
            )}
          </li>
          <li>
            {incident.links?.postmortem ? (
              <>
                <a
                  href={incident.links.postmortem}
                  target="_blank"
                  rel="noreferrer noopener"
                  className="inline-flex items-center gap-1 underline"
                >
                  Open the postmortem
                  <ExternalLink className="size-3" aria-hidden />
                </a>{" "}
                <span className="text-xs text-muted-foreground">
                  {incident.links.postmortemPublished ? "Published" : "Draft"}
                </span>
              </>
            ) : (
              <span className="text-muted-foreground">
                No postmortem linked.
              </span>
            )}
          </li>
        </ul>
      </section>
    );
  return (
    <form
      aria-labelledby="incident-links-edit"
      className="space-y-3 rounded-md border p-3"
      onSubmit={(e) => {
        e.preventDefault();
        onSave({
          incident: links.incident?.trim() || undefined,
          postmortem: links.postmortem?.trim() || undefined,
          postmortemPublished:
            !!links.postmortem?.trim() && !!links.postmortemPublished,
        });
      }}
    >
      <h3 id="incident-links-edit" className="text-sm font-medium">
        Response and postmortem
      </h3>
      <div className="space-y-1">
        <Label htmlFor="incident-link">Incident in your response tool</Label>
        <Input
          id="incident-link"
          type="url"
          placeholder="https://"
          maxLength={2048}
          value={links.incident ?? ""}
          onChange={(e) => setLinks({ ...links, incident: e.target.value })}
        />
      </div>
      <div className="space-y-1">
        <Label htmlFor="postmortem-link">Postmortem</Label>
        <Input
          id="postmortem-link"
          type="url"
          placeholder="https://"
          maxLength={2048}
          value={links.postmortem ?? ""}
          onChange={(e) => setLinks({ ...links, postmortem: e.target.value })}
        />
      </div>
      <label className="flex items-center gap-2 text-sm">
        <input
          type="checkbox"
          checked={!!links.postmortemPublished}
          disabled={!links.postmortem?.trim()}
          onChange={(e) =>
            setLinks({ ...links, postmortemPublished: e.target.checked })
          }
        />
        The postmortem is published
      </label>
      <p className="text-xs text-muted-foreground">
        A published postmortem satisfies the error budget policy.
      </p>
      <div className="dialog-actions">
        <Button
          type="button"
          variant="outline"
          onClick={() => {
            setLinks(incident.links ?? {});
            setEditing(false);
          }}
        >
          Cancel
        </Button>
        <Button type="submit" disabled={busy}>
          Save links
        </Button>
      </div>
    </form>
  );
}

// Follow-up work that changes SLOs and journeys. Items linked to an SLO or
// a journey show on its page until done.
export function ActionItemsEditor({
  incident,
  objectives,
  journeys,
  writable,
  busy,
  onSave,
}: {
  incident: Incident;
  objectives: Objective[];
  journeys: Journey[];
  writable: boolean;
  busy: boolean;
  onSave: (items: ActionItem[]) => void;
}) {
  const [items, setItems] = useState<ActionItem[]>(incident.actionItems ?? []);
  useEffect(() => {
    setItems(incident.actionItems ?? []);
    // eslint-disable-next-line react-hooks/exhaustive-deps
  }, [incident.id, incident.revision]);
  const changed =
    JSON.stringify(items) !== JSON.stringify(incident.actionItems ?? []);
  const disabled = !writable || busy;
  const update = (n: number, next: Partial<ActionItem>) =>
    setItems((prev) => prev.map((x, i) => (i === n ? { ...x, ...next } : x)));
  return (
    <section aria-labelledby="incident-actions" className="space-y-3">
      <h3 id="incident-actions" className="text-sm font-medium">
        Action items
      </h3>
      {!items.length ? (
        <p className="text-sm text-muted-foreground">
          No action items. Add the work that prevents, detects or mitigates the
          next one, and link the SLO or journey it changes.
        </p>
      ) : null}
      {items.map((a, n) => {
        const standing = STANDING_ACTIONS.includes(a.id);
        return (
          <div key={a.id} className="space-y-2 rounded-md border p-3">
            <div className="flex flex-wrap items-center gap-2">
              <label className="flex items-center gap-2 text-sm">
                <input
                  type="checkbox"
                  checked={a.done}
                  disabled={disabled}
                  onChange={(e) => update(n, { done: e.target.checked })}
                />
                Done
              </label>
              <Input
                aria-label={`Action ${n + 1}`}
                className="min-w-0 flex-1"
                value={a.title}
                maxLength={300}
                disabled={disabled || standing}
                onChange={(e) => update(n, { title: e.target.value })}
              />
              {standing ? null : (
                <Button
                  variant="outline"
                  size="sm"
                  disabled={disabled}
                  aria-label={`Remove action ${n + 1}`}
                  onClick={() =>
                    setItems((prev) => prev.filter((_, i) => i !== n))
                  }
                >
                  <Trash2 className="size-4" />
                </Button>
              )}
            </div>
            {standing ? (
              <p className="text-xs text-muted-foreground">
                {a.id === DEFINE_SLO_ACTION
                  ? "No SLO covers this burn, so this item stays until one does. Mark it done then."
                  : "The SLO's alerts did not fire before the page, so this item stays until they would. Mark it done then."}
              </p>
            ) : null}
            <div className="grid gap-2 sm:grid-cols-5">
              <Input
                aria-label={`Action ${n + 1} owner`}
                placeholder="Owner"
                value={a.owner}
                maxLength={200}
                disabled={disabled}
                onChange={(e) => update(n, { owner: e.target.value })}
              />
              <Input
                type="date"
                aria-label={`Action ${n + 1} due`}
                value={a.due ?? ""}
                disabled={disabled}
                onChange={(e) =>
                  update(n, { due: e.target.value || undefined })
                }
              />
              <NativeSelect
                aria-label={`Action ${n + 1} kind`}
                className={field}
                value={a.kind}
                disabled={disabled}
                onChange={(e) =>
                  update(n, { kind: e.target.value as ActionKind })
                }
              >
                {(Object.keys(actionLabels) as ActionKind[]).map((k) => (
                  <option key={k} value={k}>
                    {actionLabels[k]}
                  </option>
                ))}
              </NativeSelect>
              <NativeSelect
                aria-label={`Action ${n + 1} SLO`}
                className={field}
                value={a.slos?.[0] ?? ""}
                disabled={disabled}
                onChange={(e) =>
                  update(n, { slos: e.target.value ? [e.target.value] : [] })
                }
              >
                <option value="">No SLO</option>
                {objectives.map((o) => (
                  <option key={o.slo.id} value={o.slo.id}>
                    {o.slo.name || o.slo.id}
                  </option>
                ))}
              </NativeSelect>
              <NativeSelect
                aria-label={`Action ${n + 1} journey`}
                className={field}
                value={a.journeys?.[0] ?? ""}
                disabled={disabled}
                onChange={(e) =>
                  update(n, {
                    journeys: e.target.value ? [e.target.value] : [],
                  })
                }
              >
                <option value="">No journey</option>
                {journeys.map((j) => (
                  <option
                    key={j.resource.manifest.metadata.name}
                    value={j.resource.manifest.metadata.name}
                  >
                    {j.resource.manifest.spec.displayName}
                  </option>
                ))}
              </NativeSelect>
            </div>
          </div>
        );
      })}
      {writable ? (
        <div className="flex flex-wrap gap-2">
          <Button
            variant="outline"
            size="sm"
            disabled={disabled || items.length >= 50}
            onClick={() =>
              setItems((prev) => [
                ...prev,
                {
                  id: crypto.randomUUID(),
                  title: "",
                  owner: "",
                  kind: "prevent",
                  done: false,
                },
              ])
            }
          >
            <Plus className="size-4" />
            Add action item
          </Button>
          {changed ? (
            <>
              <Button
                size="sm"
                disabled={disabled || items.some((a) => !a.title.trim())}
                onClick={() => onSave(items)}
              >
                Save action items
              </Button>
              <Button
                size="sm"
                variant="outline"
                disabled={busy}
                onClick={() => setItems(incident.actionItems ?? [])}
              >
                Discard changes
              </Button>
            </>
          ) : null}
        </div>
      ) : null}
    </section>
  );
}
