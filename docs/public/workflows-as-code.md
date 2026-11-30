# Workflows and skills as code

> **Experimental.** Turn it on with `NINES_FEATURES=workflows`. It may change in any release; see [feature maturity](maturity.md).

Teams define their own reliability workflows and the agent skills those workflows run, as versioned `nines.dev/v1beta1` resources. You save them the same way as SLOs, with `nines plan` and `nines apply`, the API or the portal. Each one runs only after a person other than its author approves it.

> **Status.** This release saves, versions and approves Workflows and Skills. Running them, and the portal's drag-and-drop builder, come in the next releases. A saved workflow does not run yet.

## Skills

A Skill is a review skill your team writes. It runs with the same contract as the built-in review skills: read-only tools, captured evidence, and a summary that cites the digest of that evidence. Nines sets the skill's mode, input and output schemas and evidence obligations; you write the rest.

```yaml
apiVersion: nines.dev/v1beta1
kind: Skill
metadata: {name: checkout-triage, project: shop}
spec:
  displayName: Checkout triage
  description: Read-only triage of checkout SLOs.
  scopeKinds: [ServiceLevelObjective, CriticalUserJourney]
  tools: [read_context, read_objective, read_assessment]
  instructions: |
    Compare the burn with the journey's linked SLOs. Separate observed
    facts from hypotheses, and say what evidence is missing.
```

- `scopeKinds` are the resources the skill reviews.
- `tools` are the read-only tools it may call: `read_context`, `read_objective` and `read_assessment`. It can always finish its review. No skill can change configuration.
- `instructions` are at most 4000 bytes. A model's output is treated as untrusted findings, never as an approval.
- The names of the built-in skills, `reliability-review`, `measurement-review` and `evidence-check`, are reserved; a workflow can run those directly.

## Workflows

A Workflow has one trigger and up to 20 steps that run in order.

```yaml
apiVersion: nines.dev/v1beta1
kind: Workflow
metadata: {name: checkout-burn-triage, project: shop}
spec:
  displayName: Triage checkout burns
  trigger:
    burnOpened: {journeys: [checkout], coverage: [alerted, silent]}
  steps:
    - id: evidence
      captureEvidence: {}
    - id: triage
      runSkill: {skill: checkout-triage, question: "What changed before the burn?"}
    - id: approve
      if: {step: triage, outcome: findings}
      requireApproval: {reason: Check the findings before notifying.}
    - id: follow-up
      addActionItem: {title: Review checkout alert thresholds, kind: detect, owner: payments}
    - id: notify
      notify: {message: Checkout triage finished.}
```

### Triggers

Set exactly one:

| Trigger       | Fires when                                                                                  |
| ------------- | ------------------------------------------------------------------------------------------- |
| `manual`      | Someone starts it.                                                                          |
| `burnOpened`  | A [budget burn](budget-burns.md) opens, optionally filtered by `slos`, `journeys` and `coverage` (`alerted`, `silent`, `uncovered`). |
| `burnClosed`  | A budget burn closes, with the same filters.                                                |
| `budgetState` | An SLO's error budget decision enters one of `states`: `proceed`, `review_required`, `blocked`, `insufficient_evidence`, `not_configured`. |
| `schedule`    | A five-field `cron` expression in UTC fires, for the `slos` or `journeys` it names. For example `0 9 * * 1` is Mondays at 09:00 UTC. |

### Steps

Each step has an `id` and exactly one action:

| Action                 | What it does                                                                                     |
| ---------------------- | ------------------------------------------------------------------------------------------------ |
| `captureEvidence`      | Captures the SLOs, journeys and burn as they are, under a digest.                                |
| `runSkill`             | Runs a Skill (or a built-in review skill) on a `question`. Its findings are untrusted.           |
| `requireApproval`      | Waits for a person with the owner or editor role.                                                |
| `addActionItem`        | Adds an action item to the triggering burn. Needs a `burnOpened` or `burnClosed` trigger.        |
| `proposeJourneyChange` | Proposes a change to a journey. Applying it still needs its own approval.                        |
| `notify`               | Sends a signed event to the tenant's [workflow webhook](workflow-webhooks.md). The destination is operator configuration; a workflow cannot choose it. |

A step can depend on an earlier one with `if: {step: ID, outcome: succeeded | failed | findings}`.

No step runs shell commands, calls arbitrary URLs, picks credentials or destinations, or approves its own work.

## Save and approve

```sh
nines validate -f checkout-burn-triage.yaml   # offline schema check
nines plan  -f checkout-burn-triage.yaml      # also checks that SLOs, journeys and skills exist
nines apply -f checkout-burn-triage.yaml --expected-revision 0   # the revision plan reports
```

- Saving needs the owner or editor role. Agents can plan, but not save or approve.
- Every save with a change creates a revision. Saving the same definition again changes nothing.
- A revision becomes active when a person with the owner or editor role, other than the person who saved it, approves it with the digest they read. The newest approved revision is the active one; earlier revisions stay readable.

```sh
# List workflows with their latest and active revisions (use skill-definitions for skills).
curl -H "Authorization: Bearer $TOKEN" -H "X-Nines-Tenant: $TENANT" "$NINES_URL/api/workflow-definitions"

# Every revision of one workflow, newest first.
curl -H "Authorization: Bearer $TOKEN" -H "X-Nines-Tenant: $TENANT" \
  "$NINES_URL/api/workflow-definitions/checkout-burn-triage/revisions"

# Approve revision 2, naming the digest you reviewed.
curl -X POST -H "Authorization: Bearer $TOKEN" -H "X-Nines-Tenant: $TENANT" \
  -d '{"digest":"DIGEST","reason":"Reviewed the steps and the skill."}' \
  "$NINES_URL/api/workflow-definitions/checkout-burn-triage/revisions/2/approve"
```
