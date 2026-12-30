export interface DocPage {
  slug: string;
  title: string;
  source: string;
  description: string;
}
export interface DocGroup {
  title: string;
  pages: DocPage[];
}
const page = (
  slug: string,
  title: string,
  description: string,
  source = `docs/public/${slug || "index"}.md`,
): DocPage => ({ slug, title, description, source });
export const docGroups: DocGroup[] = [
  {
    title: "Getting started",
    pages: [
      page(
        "",
        "Introduction",
        "Choose a starting point and understand how Nines measures reliability.",
      ),
      page(
        "deployment/playground",
        "Local playground",
        "Run the complete Prometheus flow with Docker Compose.",
      ),
      page(
        "deployment/ai-playground",
        "AI workload playground",
        "Compare task outcomes, evaluation coverage and inference reliability with synthetic metrics.",
      ),
      page(
        "deployment",
        "Installation",
        "Choose a binary, Compose, Kubernetes or operator deployment.",
      ),
      page(
        "architecture",
        "Architecture",
        "Understand the server, CLI, tenant boundaries and telemetry flow.",
      ),
    ],
  },
  {
    title: "Define reliability",
    pages: [
      page(
        "slo-guide",
        "How to define an SLO",
        "Understand SLIs, targets and error budgets with a practical SLO example.",
      ),
      page(
        "slo-types",
        "SLO types",
        "Compare availability, latency, session, good-minute, per-customer and journey SLOs and choose one.",
      ),
      page(
        "slo-extensions",
        "SLO extensions",
        "Publish typed measurement recipes, pinned bundles and evaluation contracts.",
      ),
      page(
        "slo-templates",
        "SLI menus and templates",
        "Choose a categorized starting point and generate editable SLO YAML.",
      ),
      page(
        "agent-slos",
        "Agent, LLM and inference SLOs",
        "Measure task outcomes, evaluation verdicts, budgets and serving latency.",
      ),
      page(
        "measurements",
        "SLOs and measurements",
        "Define successful events, targets and rolling windows in one YAML resource.",
      ),
      page(
        "measurement-quality",
        "Measurement quality",
        "Inspect freshness, event counts, observation limits and failing cohorts.",
      ),
      page(
        "error-budget-policy",
        "Error-budget policies",
        "Define responsible owners and evidence-based operational responses.",
      ),
      page(
        "provider-adapters",
        "Provider adapters",
        "Understand supported backends and the boundaries for native provider extensions.",
      ),
      page(
        "new-relic",
        "New Relic",
        "Find custom-event data and publish reviewed native service levels on approved entities.",
      ),
      page(
        "dash0",
        "Dash0",
        "Configure dataset-scoped collection and review native SLO publication.",
      ),
      page(
        "openslo",
        "OpenSLO interoperability",
        "Export a supported OpenSLO subset and inspect omitted Nines semantics.",
      ),
      page(
        "google-cloud",
        "Google Cloud Monitoring",
        "Collect exact event counts and review native Cloud Monitoring SLO revisions.",
      ),
      page(
        "latency-slos",
        "Latency SLOs",
        "Measure requests within a duration threshold using histogram buckets.",
      ),
      page(
        "critical-user-journeys",
        "Critical user journeys",
        "Connect user outcomes to the SLOs on which each journey step depends.",
      ),
      page(
        "service-dependencies",
        "Service dependencies",
        "Discover Kubernetes relationships and review visual service maps linked to SLOs.",
      ),
      page(
        "budget-burns",
        "Budget burns",
        "Times users got worse service than an SLO allows, or were paged for something no SLO caught: the error budget spent, affected journeys, links to your incident tool and postmortem, and action items.",
      ),
      page(
        "slo-retirement",
        "Retire SLOs",
        "Review references, archive retained evidence and verify owned-rule cleanup before deletion.",
      ),
      page(
        "compatibility",
        "Compatibility and deprecation",
        "What you can rely on across releases, what counts as breaking, and how deprecations are announced and warned about.",
      ),
      page(
        "resource-format",
        "Resource format (v1beta1)",
        "Write SLOs, journeys, bindings and maps as v1beta1 YAML, with standard defaults and the changes from v1alpha1.",
      ),
      page(
        "migration",
        "Migrate from Sloth or Pyrra",
        "Convert Sloth and Pyrra definitions into reviewed Nines SLOs and run them beside your current rules.",
      ),
      page(
        "git-delivery",
        "Git delivery",
        "Open a pull request for a reviewed SLO so your repository and pipeline deploy it.",
      ),
      page(
        "slo-editing",
        "Edit and version SLOs",
        "Change an SLO under the same identity and retain its previous evidence.",
      ),
      page(
        "promql-validation",
        "PromQL validation",
        "Understand syntax checks and the limits of static query validation.",
      ),
    ],
  },
  {
    title: "Work with agents",
    pages: [
      page(
        "visual-evaluations",
        "Visual journey evidence",
        "Assess consented screenshots, inspect model receipts and record human review.",
      ),
      page(
        "system-one",
        "System One advice",
        "Use optional Jev judgments for template category and definition clarity.",
      ),
      page(
        "intents",
        "Create from a goal",
        "Move from a reliability goal to confirmed measurements and reviewed changes.",
      ),
      page(
        "intent-roadmap",
        "Intent workflow plan",
        "Independent milestones from scoped context to reviewed maintenance proposals.",
      ),
      page(
        "slo-practices-roadmap",
        "SLO practices plan",
        "Planned SLO capabilities and the status of each, from composed availability to per-customer objectives.",
      ),
      page(
        "headless-workflows",
        "Headless workflows",
        "Prepare, review, apply, verify and restore SLO changes through CLI, API and MCP.",
      ),
      page(
        "github-reviews",
        "GitHub reviews",
        "Publish explicitly reviewed SLO evidence for a selected PR commit.",
      ),
      page(
        "workflows-as-code",
        "Workflows and skills as code",
        "Define reliability workflows and the agent skills they run, versioned and approved by a second person.",
      ),
      page(
        "workflow-webhooks",
        "Workflow webhooks",
        "Send signed, tenant-scoped workflow notifications to your integrations.",
      ),
      page(
        "intent-governance",
        "Approvals, audit and rollback",
        "Review recommendation rationale and restore configuration safely.",
      ),
      page(
        "intent-evaluations",
        "Model evaluation",
        "Configure providers and understand measured workflow limitations.",
      ),
      page(
        "api",
        "HTTP API",
        "Authenticate, inspect SLOs and integrate reviewed workflows over HTTP.",
      ),
      page(
        "cli",
        "CLI reference",
        "Use deterministic offline commands and tenant-scoped connected operations.",
        "docs/cli.md",
      ),
      page(
        "mcp",
        "MCP and skills",
        "Connect agent clients using scoped tools and deterministic CLI skills.",
      ),
      page(
        "remote-mcp",
        "Remote MCP with OAuth",
        "Connect managed agent clients through scoped HTTP authorization and explicit tenant bindings.",
      ),
      page(
        "maturity",
        "Feature maturity",
        "See which capabilities are beta and which are experimental, and what each level promises.",
      ),
      page(
        "experimental",
        "Experimental features",
        "Check the current support boundary before enabling a feature.",
      ),
    ],
  },
  {
    title: "Deploy and connect",
    pages: [
      page(
        "platform-administration",
        "Platform administration",
        "Manage global identities, tenant access, Jev limits and platform audit history.",
      ),
      page(
        "configuration",
        "Server configuration",
        "Configure tenants, sources, identity and credentials.",
      ),
      page(
        "threat-model",
        "Threat model",
        "See what Nines protects, whom it trusts and what is left to you.",
      ),
      page(
        "deployment/container-images",
        "Container images",
        "Run, verify and pin the published server and operator images.",
      ),
      page(
        "deployment/docker-compose",
        "Docker Compose",
        "Run a persistent server with PostgreSQL.",
      ),
      page(
        "deployment/kubernetes",
        "Kubernetes server",
        "Deploy the portal and API with explicit configuration and secrets.",
      ),
      page(
        "deployment/operator",
        "Kubernetes operator",
        "Reconcile GitOps resources and publish portal-owned SLOs.",
      ),
      page(
        "deployment/collectors",
        "Collector scheduling",
        "Separate collection from the control plane and review measured capacity and failover limits.",
      ),
      page(
        "deployment/linux-service",
        "Linux service",
        "Run the native server under a service manager.",
      ),
      page(
        "deployment/identity-and-tenants",
        "Identity and tenants",
        "Configure local accounts, Entra/OIDC, LDAP and tenant access.",
      ),
      page(
        "deployment/identity-acceptance",
        "Identity acceptance",
        "Test browser and CLI authorization using controlled and real providers.",
      ),
      page(
        "deployment/metrics-and-rules",
        "Prometheus and Mimir",
        "Choose the query dataset and the destination that evaluates generated rules.",
      ),
      page(
        "deployment/automatic-rules",
        "Automatic rule deployment",
        "Enable reconciliation and inspect runtime evidence or pause delivery.",
      ),
      page(
        "deployment/audit-archive",
        "Immutable audit archive",
        "Configure optional S3 or compatible object storage and inspect verified delivery.",
      ),
      page(
        "deployment/backup-and-restore",
        "Backup and restore",
        "Preserve definitions, identities and retained evidence.",
      ),
      page(
        "deployment/monitoring",
        "Monitor Nines itself",
        "Export traces, metrics and logs, and alert on collection, tenants and sign-in.",
      ),
    ],
  },
  {
    title: "Operate and contribute",
    pages: [
      page(
        "session-replay",
        "Session replay",
        "Record the current tab with consent, inspect masked playback and export a portable replay.",
      ),
      page(
        "operations",
        "Operational limits",
        "Understand retention, coverage and the supported operating envelope.",
      ),
      page(
        "testing",
        "Testing",
        "Run the relevant unit, database and provider acceptance checks.",
      ),
      page(
        "verification",
        "Verification record",
        "Read dated evidence and the limits of each verification pass.",
      ),
      page(
        "release",
        "Releases",
        "Build, verify and publish an attributable release candidate.",
      ),
      page(
        "release-notes",
        "Release notes",
        "What changed in this release, how to upgrade and its current limits.",
      ),
      page(
        "upgrading",
        "Upgrading",
        "Upgrade an installation safely, and what each release needs from you.",
      ),
      page(
        "site",
        "Website and docs",
        "Preview and maintain this static documentation site.",
      ),
    ],
  },
];
export const docPages = docGroups.flatMap((group) => group.pages);
export const repository = "https://github.com/ishantanu/nines";
export const docPath = (page: Pick<DocPage, "slug">) =>
  `docs/${page.slug ? `${page.slug}/` : ""}`;
export function pageForSource(source: string) {
  return docPages.find((page) => page.source === source);
}
export function pageForPath(pathname: string) {
  const match = pathname.match(/(?:^|\/)docs(?:\/(.*))?$/);
  if (!match) return undefined;
  const slug = (match[1] ?? "")
    .replace(/\/?index\.html$/, "")
    .replace(/\/+$/, "");
  return docPages.find((page) => page.slug === slug);
}
export function rootForPage(page: DocPage) {
  return "../".repeat(1 + (page.slug ? page.slug.split("/").length : 0));
}
export function documentationLink(source: string, root = "./") {
  const suffixAt = source.search(/[?#]/);
  const file = suffixAt < 0 ? source : source.slice(0, suffixAt);
  const suffix = suffixAt < 0 ? "" : source.slice(suffixAt);
  const page = pageForSource(file);
  return page
    ? root + docPath(page) + suffix
    : `${repository}/blob/main/${source}`;
}
