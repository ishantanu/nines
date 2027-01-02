# Budget burns

> **Experimental.** Turn it on with `NINES_FEATURES=burns` (`incidents`, its earlier name, still works). It may change in any release; see [feature maturity](maturity.md).

A budget burn is a stretch of time when users got worse service than an SLO allows, or a page from your incident tool that no SLO caught. Each shows the error budget it spent, when Nines can measure it. Nines measures it; your incident tool runs the response. Nines fills in what it already knows, so nobody retypes it:

- when each critical burn alert fired and cleared;
- the error budget the burn consumed on each affected SLO;
- the critical user journeys those SLOs belong to;
- the SLO and journey revisions in force at the time.

People add two things: links to the incident in their response tool and to the postmortem written there, and the action items that change SLOs and journeys.

Nines does not page anyone, run incident command or host postmortems. Keep your paging, response and writing tools.

## How burns open

- **From a critical burn alert.** When a policy with `severity: critical` fires, or the single unnamed policy of an SLO that has only one, Nines opens a burn starting when the alert fired.
- **From another alerting tool.** Alertmanager, PagerDuty, cloud alerts or a script can send alerts that open or join burns; see below.

Burns are not opened by hand. Declare incidents in your incident tool and send its alerts here, so both records start from the same signal.

One burn groups related alerts:

- A firing alert joins the open burn that already includes its SLO.
- Otherwise it joins an open burn that shares a critical user journey with the SLO, because a broken journey is one user-visible problem.
- Otherwise it opens a new burn.

Nines checks after every evaluation, so burns catch up after a restart or a missed evaluation, and concurrent alerts join one burn rather than opening two.

## Alerts from other tools

SLOs catch problems users feel on the journeys you measure. Causes elsewhere, such as an unmeasured service, a certificate or a network path, can still reach users before an SLO covers them. Send your paging alerts to Nines so those are recorded too.

`POST /api/burns/alerts` accepts:

- **An Alertmanager webhook** as is (one notification group is one alert);
- **`{"signals": [...]}`** from any other tool, each with:
  - `source`, such as `pagerduty`;
  - `key`, the same across repeated notifications;
  - `status`: `firing` or `resolved`;
  - `title`, and optionally `severity`, `url`, `startedAt`, `slos` and `journeys`.

How alerts are handled:

- **What opens a burn.** Only firing alerts open burns. Alerts with severity `warning`, `info` or `none` are ignored, so route only paging alerts here.
- **Repeats and resolution.** A repeated notification changes nothing. A resolved alert is recorded; when nothing fires any more, the burn is recovering, as with SLO alerts.
- **Link to the incident.** The first alert's `url` becomes the burn's link to the incident in your tool; you can change it.
- **Grouping.** Label an alert with `nines_slo` or `nines_journey` (comma-separated IDs) to group it with burns on those SLOs or journeys. A later burn alert on the same journey joins it.
- **Coverage gaps.** A burn no SLO alert fired for is marked as one of two gaps:
  - **No SLO covers this:** the page names no SLO, so Nines cannot measure the budget spent. The portal offers to define an SLO that would catch the next one.
  - **SLO didn't alert:** the page names SLOs (through `nines_slo` or `nines_journey`) whose burn alerts did not fire. The impact is measured; the SLO's target or alert thresholds are too loose to page before people do.
- **Credentials.** Give each alert sender its own token with the `alerts` role, a server token or a service account created under **Access control**. That role can send alerts and nothing else, so a leaked Alertmanager credential cannot read the tenant or change its definitions. Editors and owners can also send alerts. Grant each token for exactly one tenant: then the tool needs no `X-Nines-Tenant` header, which Alertmanager cannot always set. Links must be http or https without embedded credentials, or they are dropped.

```yaml
# alertmanager.yml
receivers:
  - name: nines
    webhook_configs:
      - url: https://nines.example/api/burns/alerts
        http_config:
          authorization:
            credentials_file: /etc/alertmanager/nines-token
route:
  routes:
    - matchers: [severity="critical"]
      receiver: nines
      continue: true
```

## States

Nines moves burns itself, from their alerts:

| State      | Meaning                                                               |
| ---------- | --------------------------------------------------------------------- |
| Burning    | At least one alert in the burn is firing.                             |
| Recovering | Every alert has cleared. If one fires again, it is burning again.     |
| Closed     | Every alert stayed clear for an hour. A later alert opens a new burn. |

- A flapping alert stays one burn, because it refires within the hour.
- There are no lifecycle buttons. Mitigation and resolution are decisions your incident tool records; Nines measures the budget until the alerts stay clear.
- Burns recorded by earlier releases may show **Mitigated**; they close the same way.

## Impact

For each affected SLO, the impact is the bad events from when users started to be affected until its alerts cleared (or now), divided by the error budget the SLO's window allowed at that moment. These are the same quantities the SLO's status uses.

- **When impact started.** A burn alert fires after its windows and pending time have passed, so users are affected before it fires. Nines walks back from the alert through consecutive intervals that burned budget faster than the SLO allows, up to the alert's long window, and reports where that run began. A gap in the data stops the walk, so the start is never earlier than the evidence shows.
- **Missing data.** When some intervals during the burn have no data, the observed bad events are reported as a floor ("at least"), because the missing intervals can only add more. The budget consumed stays unknown: the missing traffic would also have changed the budget.

The impact is computed when you read the burn, never stored. The budget consumed is **unknown**, with the reason given, when:

- any interval during the burn has no data;
- the SLO's window had no traffic, so it allowed no budget;
- the SLO's definition changed after the burn, so its samples are not comparable;
- the telemetry provider evaluates the SLO's windows itself, so per-interval samples are not stored.

## Links and action items

- **Links.** Each burn links to the incident in your response tool and to its postmortem. Mark the postmortem published once it is; that satisfies the [error budget policy](error-budget-policy.md#require-a-postmortem).
- **Logs, traces and dashboards.** Each affected SLO shows the links set on its telemetry connection, from 15 minutes before the burn started until its alerts cleared, or now. See [how to add them](configuration.md#links-to-logs-traces-and-dashboards).
- **Action items.** Record the follow-up work that prevents, detects or mitigates the next one, with an owner, a due date, and the SLO or journey it changes. Open items show on that SLO's or journey's page, overdue first, until marked done. Overdue items linked to an SLO are also listed in its error budget decision (`overdueActionItems`), so `nines budget` and CI see them; they never change the decision's state.
- **Coverage gaps keep an action item.** A burn no SLO covers keeps one to define an SLO; a burn whose SLOs did not alert keeps one to tune their alerts, linked to those SLOs. Either can be marked done, never removed.
- **Revisions.** Each change states the burn revision it was made against, so two people cannot overwrite each other. Changes go on the timeline with who made them.

## In the portal

Open **Budget burns** under Reliability. The list shows each burn's state and its largest known budget impact.

- **Detail.** For each affected SLO, the detail shows:
  - when impact started, and how long before the alert that was;
  - the alert's firing or cleared time;
  - bad events, where "At least" means some data is missing;
  - the budget consumed, or **Unknown** with the reason;
  - data coverage and the definition revision in force.

  Below that are the links, the action items, the affected journeys and the timeline.
- **Editing.** Editors and owners edit links and action items. Viewers and agents see them but cannot change them.

## Using the API

Reading burns needs any role. Changing links and action items needs the editor or owner role.

```sh
# Recent burns, newest first, with impact.
curl -H "Authorization: Bearer $TOKEN" -H "X-Nines-Tenant: $TENANT" "$NINES_URL/api/burns?limit=20"

# Link the incident and the postmortem, and mark it published, at the revision you read.
curl -X POST -H "Authorization: Bearer $TOKEN" -H "X-Nines-Tenant: $TENANT" \
  -d '{"incident":"https://example.pagerduty.com/incidents/P123","postmortem":"https://docs.example/pm-123","postmortemPublished":true,"expectedRevision":3}' \
  "$NINES_URL/api/burns/BURN_ID/links"

# Replace the action items, at the revision you read.
curl -X POST -H "Authorization: Bearer $TOKEN" -H "X-Nines-Tenant: $TENANT" \
  -d '{"items":[{"id":"retry-budget","title":"Cap client retries","owner":"payments","due":"2026-12-15","kind":"prevent","slos":["checkout-availability"],"done":false}],"expectedRevision":4}' \
  "$NINES_URL/api/burns/BURN_ID/action-items"

# Open action items for one SLO (or ?journey=ID), overdue first.
curl -H "Authorization: Bearer $TOKEN" -H "X-Nines-Tenant: $TENANT" "$NINES_URL/api/action-items?slo=checkout-availability"
```

## When a postmortem is required

An SLO's [error budget policy](error-budget-policy.md#require-a-postmortem) can require a postmortem when one burn consumes more than a set share of its budget. The burn then says so and why, and the SLO's budget decision lists it until the burn links a postmortem marked published.

## Reviews

Write postmortems in the tool your team already uses, and link them here. To look back across burns, use a [reliability review](architecture.md) of the SLO or journey. Reviews of a single burn cannot be started; reviews of incidents started by earlier releases stay readable.

## Out of scope

Nines stays on the measurement side. It does not page, run incident command, host postmortems or run CAST or STPA analyses; use your incident and writing tools for those, and link the results here.
