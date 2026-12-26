---
id: cnpe-l-027
exam: cnpe
objective_ids:
- cnpe-4.2
lang: en
title: Measure delivery flow and deployment stability
summary: Use service-level delivery indicators to find bottlenecks and assess changes without turning metrics into
  quotas.
origin: ai-draft
sources:
- url: https://dora.dev/guides/dora-metrics/
  title: DORA software delivery performance metrics
  checked: '2026-12-13'
  expect:
  - Change lead time
  - Deployment frequency
  - Deployment rework rate
- url: https://sre.google/workbook/monitoring/
  title: Google SRE Workbook, Monitoring
  checked: '2026-12-13'
  expect:
  - Compare the behavior of the system before and after a change
  - trends in resource usage or service health
review:
  expert:
    by: ''
    date: ''
  second:
    by: ''
    date: ''
status: draft
exam_version: Current CNCF CNPE curriculum, unversioned
---

:::brief Scenario
A regional health services platform has a monthly release review after a checkout change caused a burst of failed deployments. Leaders see that deployment frequency increased and conclude that the platform is improving. The platform team needs a service-level view that pairs delivery throughput with deployment instability and helps identify where a safe improvement is possible.
:::

## What you need to know

### Indicators describe outcomes, not targets

Deployment and performance indicators turn operational events into evidence that teams can discuss over time. They help answer questions such as whether a release path is becoming slower, whether a rollback is more common, or whether users wait longer after a change. A metric is useful when its definition, scope, and time window are clear. A graph without those details can make different services appear comparable even when their release processes differ.

DORA's current software delivery model describes five metrics. Change lead time measures elapsed time from a change committed to version control until it reaches production. Deployment frequency measures deployments over a period or the time between them. Failed deployment recovery time measures how long recovery takes after a deployment fails and needs immediate intervention. Change fail rate is the proportion of deployments that require immediate intervention. Deployment rework rate captures unplanned deployments caused by a production incident. Together, they describe throughput and instability rather than a single score.

### Define the unit before collecting data

Choose one application or service as the unit of analysis. A platform team can calculate indicators separately for the payments API, internal developer portal, and batch processing service. Their release frequency, risk, and user impact may differ. Combining them into one organization-wide average can conceal a deteriorating service behind unrelated high-volume deployments.

Write down event boundaries. For example, decide whether a deployment is counted when an automation system starts, when a rollout completes, or when production traffic reaches the new version. Define what qualifies as an intervention, such as a rollback or an urgent corrective change. These decisions make the series repeatable. Keep the definition stable when comparing the last month with the previous month.

### Read measures together

A rise in deployment frequency does not establish that users receive value faster or more safely. If change lead time falls while change fail rate rises, teams should inspect change size, tests, approvals, and rollout behavior. If deployment frequency stays flat but lead time grows, work may be waiting in review or release queues. A shorter failed deployment recovery time can reduce the duration of impact, but it does not remove the need to reduce recurring causes.

Do not treat metrics as individual performance targets. A quota can encourage teams to split deployments artificially, avoid necessary changes, or classify interventions differently. Use trends to start an investigation and agree on an improvement experiment. DORA also cautions against comparing services with different contexts. A low-volume regulated workflow and a high-volume web API do not share identical operating constraints.

### Pair delivery measures with user and runtime evidence

Delivery indicators describe the path of a change. They do not prove that the service is healthy. Pair them with service indicators such as request success, latency, saturation, and an agreed service level objective. When a release changes both lead time and latency, the team can see the delivery consequence and the user consequence. A monitoring system should also make it possible to compare behavior before and after a change and to inspect trends in resource use or service health.

Prefer a small set of measures tied to a real decision. If the review asks why a release takes six days, segment the elapsed time into coding, review, test, and rollout stages. If the concern is operational instability, inspect failures and recovery events alongside rollout records. Keep raw event definitions and service identity so an aggregate can be audited later.

## How it works in practice

A platform team reviews the `catalog-api` deployment process. Its release event stream records commit, production rollout completion, and urgent intervention timestamps. The team calculates each change's lead time, counts completed production deployments, and marks interventions according to the agreed definition. The figures below are illustrative observations for one service, not recommended targets.

| Indicator | Previous 30 days | Current 30 days | Initial interpretation |
| --- | ---: | ---: | --- |
| Change lead time, median | 3.8 days | 2.4 days | Changes reached production sooner |
| Production deployments | 12 | 20 | More changes completed deployment |
| Change fail rate | 8% | 15% | More deployments needed immediate intervention |
| Failed deployment recovery time, median | 42 min | 18 min | Recovery was faster when intervention occurred |
| Deployment rework rate | 2 | 5 | More incident-driven deployments occurred |

The team does not label the current month a success based only on the increased count. It samples the five incident-driven deployments and finds that three followed a common configuration change. It then traces the change through review and rollout records. A small pre-production validation step is proposed, and the next review will compare the same measures for the same service and window.

A minimal event query can be expressed without tying the method to a specific vendor tool:

```text
for each production deployment:
    lead_time = production_completed_at - committed_at
    failed = immediate_intervention_within_defined_window
    recovery_time = recovered_at - intervention_started_at
    rework = deployment_triggered_by_production_incident

report per service and time window:
    deployment_count
    median(lead_time)
    percent(failed)
    median(recovery_time where failed)
    count(rework)
```

The calculation is only as sound as its event boundaries. The team confirms that all production rollout records use the same completion event and that intervention labels are not inferred from a failed pipeline that never reached production. It links each point to the release record so an operator can inspect context instead of treating a chart as a diagnosis.

### Compare a change safely

Before the validation step is introduced, record the current definitions and baseline window. After introduction, use a comparable window and examine both delivery and runtime measures. If change fail rate falls but lead time doubles, inspect whether the new step added a long queue. If lead time improves while user error rate worsens, investigate the rollout and application behavior. Metrics help direct this work; they do not prove the cause by themselves.

A useful review asks whether the service improved for its users, which part of the delivery path changed, and whether the result persisted. If the sample is small, state that uncertainty. Avoid presenting a percentage from a handful of deployments as a stable trend. Keep the observation distinct from the decision to change the system.

## Comparison

| Measure group | Typical indicators | Question answered | What it cannot establish alone |
| --- | --- | --- | --- |
| Throughput | Change lead time, deployment frequency | How quickly do changes reach production? | Whether the resulting service is healthy |
| Instability | Change fail rate, deployment rework rate | How often do deployments require intervention or incident-driven work? | The root cause of a failure |
| Recovery | Failed deployment recovery time | How long does recovery take after a failed deployment? | Whether failures are becoming less frequent |
| Runtime health | Latency, errors, saturation, SLO status | What does the service experience look like? | Whether delivery process changes caused it |

### Worked diagnostic: interpret throughput with instability and runtime

The service completed more production deployments this month and its median change lead time fell, but change fail rate and incident-driven rework both rose. This is mixed evidence, not an automatic improvement or failure verdict. Confirm the production-completion event and intervention definition are unchanged, then inspect the incident-linked deployments and runtime service signals for the same window. In the example review, several rework deployments share a configuration change; that association is a lead to investigate, not proof that the change caused every failure. Propose a small validation experiment and compare the same service, definitions, and observation windows afterward. Include sample size and user-facing health so a small number of events is not presented as a stable trend.

:::predict For `catalog-api`, production deployments rose from 12 to 20 and median lead time fell, while change fail rate rose from 8% to 15% and rework deployments rose from 2 to 5. Is the delivery process clearly healthier?
No. Throughput improved on those measures, but instability and incident-driven work also increased. Verify that event definitions are consistent, inspect the incident-linked changes and runtime health, and treat the figures as evidence for a focused experiment rather than a score or root-cause claim.
:::

:::warning Common pitfalls
- Combining unrelated services hides a service that is getting worse. Report measures per application or service before any broader summary.
- Counting pipeline starts as production deployments includes changes that never reached users. Define a production completion event and use it consistently.
- Calling higher deployment frequency an improvement ignores failure and rework. Review throughput and instability together.
- Comparing a small number of events as if it were a stable rate creates false confidence. Include the sample size and widen the observation window when appropriate.
- Setting a quota encourages gaming and weakens the evidence. Use the measure to choose an experiment, then review the outcome.
- Treating a metric change as a root cause skips investigation. Inspect release records, service health, and the actual change before acting.
:::

:::exam-lens Exam focus
- Distinguish change lead time and deployment frequency from failure and rework indicators.
- Recognize why metrics should be scoped to an application or service and interpreted in context.
- Pair delivery measures with runtime evidence when evaluating platform efficiency.
- Use before-and-after observations to evaluate a change, while checking definitions and sample size.
- Treat metrics as input to improvement work rather than a team quota or a diagnosis by themselves.
:::

## Summary

- Delivery indicators describe throughput, instability, and recovery from different angles.
- Define the service, event boundaries, and time window before comparing results.
- Higher deployment frequency does not by itself establish better performance.
- Pair delivery data with user-facing health and resource trends.
- Use trends to investigate and test a change, not to assign blame or set quotas.
