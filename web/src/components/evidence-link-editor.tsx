import { Trash2 } from "lucide-react";
import { Button } from "@/components/ui/button";
import { Input } from "@/components/ui/input";
import { FormField, FormSection } from "@/components/ui/form-layout";

export interface EvidenceLinkTemplate {
  name: string;
  url: string;
}
const MAX_LINKS = 6;

export function EvidenceLinkEditor({
  links,
  onChange,
}: {
  links: EvidenceLinkTemplate[];
  onChange: (links: EvidenceLinkTemplate[]) => void;
}) {
  const update = (n: number, next: Partial<EvidenceLinkTemplate>) =>
    onChange(links.map((l, i) => (i === n ? { ...l, ...next } : l)));
  return (
    <FormSection
      title="Logs, traces and dashboards"
      description="Links shown on each SLO that uses this connection, and on its budget burns. Nines fills them in and never reads what they open."
    >
      {links.length ? (
        <p className="text-xs leading-5 text-muted-foreground">
          Use HTTPS. Placeholders: {"${service}"}, {"${project}"}, {"${slo}"},{" "}
          {"${tenant}"}, {"${label.team}"} for any SLO label, and {"${from}"}{" "}
          and {"${to}"} in milliseconds. Add .seconds or .iso for other time
          formats, as in {"${from.iso}"}.
        </p>
      ) : null}
      {links.map((link, n) => (
        <div key={n} className="space-y-2">
          <div className="flex items-end gap-2">
            <FormField
              htmlFor={`evidence-link-name-${n}`}
              label={`Link ${n + 1} name`}
              className="flex-1"
            >
              <Input
                id={`evidence-link-name-${n}`}
                required
                maxLength={40}
                placeholder="Logs"
                value={link.name}
                onChange={(e) => update(n, { name: e.target.value })}
              />
            </FormField>
            <Button
              type="button"
              variant="outline"
              size="icon"
              aria-label={`Remove link ${n + 1}`}
              onClick={() => onChange(links.filter((_, i) => i !== n))}
            >
              <Trash2 className="size-4" />
            </Button>
          </div>
          <FormField
            htmlFor={`evidence-link-url-${n}`}
            label={`Link ${n + 1} URL`}
          >
            <Input
              id={`evidence-link-url-${n}`}
              required
              maxLength={2000}
              placeholder="https://grafana.example.com/d/api?var-service=${service}"
              value={link.url}
              onChange={(e) => update(n, { url: e.target.value })}
            />
          </FormField>
        </div>
      ))}
      {links.length < MAX_LINKS ? (
        <Button
          type="button"
          variant="outline"
          size="sm"
          onClick={() => onChange([...links, { name: "", url: "" }])}
        >
          Add link
        </Button>
      ) : null}
    </FormSection>
  );
}
