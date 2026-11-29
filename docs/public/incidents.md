# Incident records

> **Experimental.** Turn it on with `NINES_FEATURES=incidents`. It may change in any release; see [feature maturity](maturity.md).

An incident record is the error budget side of an incident. Nines measures reliability; your incident tool runs the response. Nines fills in what it already knows, so nobody retypes it:

- when each critical burn alert fired and cleared;
- the error budget the incident consumed on each affected SLO;
- the critical user journeys those SLOs belong to;
- the SLO and journey revisions in force at the time.

People add two things: links to the incident in their response tool and to the postmortem written there, and the action items that change SLOs and journeys.

Nines does not page anyone, run incident command, or host postmortems. Keep your paging, response and writing tools.

## How incidents open

- **From a critical burn alert.** When a policy with `severity: critical` fires, or the single unnamed policy of an SLO that has only one, Nines opens an incident starting when the alert fired.
- **From another alerting tool.** Alertmanager, PagerDuty, cloud alerts or a script can send alerts that open or join incidents; see below.

Incidents are not declared by hand in Nines. Declare them in your incident tool and send its alert here, so both records start from the same signal.

One incident groups related alerts:

- A firing alert joins the open incident that already includes its SLO.
- Otherwise it joins an open incident that shares a critical user journey with the SLO, because a broken journey is one user-visible problem.
- Otherwise it opens a new incident.

Nines checks after every evaluation, so incidents catch up after a restart or a missed evaluation, and concurrent alerts join one incident rather than opening two.

## Alerts from other tools

SLOs catch problems users feel on the journeys you measure. Causes elsewhere, such as an unmeasured service, a certificate or a network path, can still reach users before an SLO covers them. Send your paging alerts to Nines so those incidents are recorded too.

`POST /api/incidents/alerts` accepts:

- **An Alertmanager webhook** as is (one notification group is one alert);
- **`{"signals": [...]}`** from any other tool, each with:
  - `source`, such as `pagerduty`;
  - `key`, the same across repeated notifications;
  - `status`: `firing` or `resolved`;
  - `title`, and optionally `severity`, `url`, `startedAt`, `slos` and `journeys`.

How alerts are handled:

- **What opens an incident.** Only firing alerts open incidents. Alerts with severity `warning`, `info` or `none` are ignored, so route only paging alerts here.
- **Repeats and resolution.** A repeated notification changes nothing. A resolved alert is recorded; when nothing fires any more, the incident is recovering, as with SLO alerts.
- **Link to the incident.** The first alert's `url` becomes the incident's link to your tool; you can change it on the incident.
- **Grouping.** Label an alert with `nines_slo` or `nines_journey` (comma-separated IDs) to group it with incidents on those SLOs or journeys. A later burn alert on the same journey joins it.
- **"Not detected by any SLO".** An incident no SLO alert fired for is marked this way. Nines cannot measure its impact, and the portal offers to define an SLO that would catch the next one.
- **Credentials.** Sending alerts needs a token with the editor role. Give each tool its own token, granted for exactly one tenant: then the tool needs no `X-Nines-Tenant` header, which Alertmanager cannot always set. Links must be http or https without embedded credentials, or they are dropped.

```yaml
# alertmanager.yml
receivers:
  - name: nines
    webhook_configs:
      - url: https://nines.example/api/incidents/alerts
        http_config:
          authorization:
            credentials_file: /etc/alertmanager/nines-token
route:
  routes:
    - matchers: [severity="critical"]
      receiver: nines
      continue: true
```

## Lifecycle

Nines moves incidents itself, from their alerts:

| State      | Meaning                                                              |
| ---------- | -------------------------------------------------------------------- |
| Burning    | At least one alert in the incident is firing.                        |
| Recovering | Every alert has cleared. If one fires again, it is burning again.    |
| Closed     | Every alert stayed clear for an hour. A later burn opens a new incident. |

- A flapping alert stays one incident, because it refires within the hour.
- There are no lifecycle buttons. Mitigation and resolution are decisions your incident tool records; Nines measures the budget until the alerts stay clear.
- Incidents recorded before this change may show **Mitigated**; they close the same way.

## Impact

For each affected SLO, the impact is the bad events from when users started to be affected until its alerts cleared (or now), divided by the error budget the SLO's window allowed at that moment. These are the same quantities the SLO's status uses.

- **When impact started.** A burn alert fires after its windows and pending time have passed, so users are affected before it fires. Nines walks back from the alert through consecutive intervals that burned budget faster than the SLO allows, up to the alert's long window, and reports where that run began. A gap in the data stops the walk, so the start is never earlier than the evidence shows.
- **Missing data.** When some intervals during the incident have no data, the observed bad events are reported as a floor ("at least"), because the missing intervals can only add more. The budget consumed stays unknown: the missing traffic would also have changed the budget.

The impact is computed when you read the incident, never stored. The budget consumed is **unknown**, with the reason given, when:

- any interval during the incident has no data;
- the SLO's window had no traffic, so it allowed no budget;
- the SLO's definition changed after the incident, so its samples are not comparable;
- the telemetry provider evaluates the SLO's windows itself, so per-interval samples are not stored.

## Links and action items

- **Links.** Each incident links to the incident in your response tool and to its postmortem. Mark the postmortem published once it is; that satisfies the [error budget policy](error-budget-policy.md#require-a-postmortem).
- **Action items.** Record the follow-up work that prevents, detects or mitigates the next incident, with an owner, a due date, and the SLO or journey it changes. Open items show on that SLO's or journey's page, overdue first, until marked done.
- **Not detected by any SLO.** Such an incident keeps an action item to define an SLO that would have caught it. It can be marked done, never removed.
- **Revisions.** Each change states the incident revision it was made against, so two people cannot overwrite each other. Changes go on the timeline with who made them.

## In the portal

Open **Incidents** under Reliability. The list shows each incident's state and its largest known budget impact.

- **Detail.** For each affected SLO, the detail shows:
  - when impact started, and how long before the alert that was;
  - the alert's firing or cleared time;
  - bad events, where "At least" means some data is missing;
  - the budget consumed, or **Unknown** with the reason;
  - data coverage and the definition revision in force.

  Below that are the links, the action items, the affected journeys and the timeline.
- **Editing.** Editors and owners edit links and action items. Viewers and agents see them but cannot change them.

## Using the API

Reading incidents needs any role. Changing links and action items needs the editor or owner role.

```sh
# Recent incidents, newest first, with impact.
curl -H "Authorization: Bearer $TOKEN" -H "X-Nines-Tenant: $TENANT" "$NINES_URL/api/incidents?limit=20"

# Link the postmortem and mark it published, at the revision you read.
curl -X POST -H "Authorization: Bearer $TOKEN" -H "X-Nines-Tenant: $TENANT" \
  -d '{"incident":"https://example.pagerduty.com/incidents/P123","postmortem":"https://docs.example/pm-123","postmortemPublished":true,"expectedRevision":3}' \
  "$NINES_URL/api/incidents/INCIDENT_ID/links"

# Replace the action items, at the revision you read.
curl -X POST -H "Authorization: Bearer $TOKEN" -H "X-Nines-Tenant: $TENANT" \
  -d '{"items":[{"id":"retry-budget","title":"Cap client retries","owner":"payments","due":"2026-12-15","kind":"prevent","slos":["checkout-availability"],"done":false}],"expectedRevision":4}' \
  "$NINES_URL/api/incidents/INCIDENT_ID/action-items"

# Open action items for one SLO (or ?journey=ID), overdue first.
curl -H "Authorization: Bearer $TOKEN" -H "X-Nines-Tenant: $TENANT" "$NINES_URL/api/action-items?slo=checkout-availability"
```

## When a postmortem is required

An SLO's [error budget policy](error-budget-policy.md#require-a-postmortem) can require a postmortem when one incident consumes more than a set share of its budget. The incident then says so and why, and the SLO's budget decision lists it until the incident links a postmortem marked published.

## Reviews

Write postmortems in the tool your team already uses, and link them here. To look back across incidents, use a [reliability review](architecture.md) of the SLO or journey: it sees every incident that touched it. Reviews scoped to a single incident can no longer be started; ones started earlier stay readable.

## Out of scope

Nines stays on the measurement side. It does not page, run incident command, host postmortems or run CAST or STPA analyses; use your incident and writing tools for those, and link the results here.
