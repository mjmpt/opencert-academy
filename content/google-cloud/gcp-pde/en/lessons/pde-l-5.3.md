---
id: pde-l-5.3
exam: gcp-pde
exam_version: "standard exam guide v4.2 (version taken from the PDF title; no date printed)"
objective_ids: [pde-5.3]
lang: en
title: "Organizing workloads by business requirements: priorities, SLAs and quotas"
summary: "Consequence classes define service levels before tools are chosen. Reservations isolate deadline work from exploratory bursts. Calendars move deferrable load away from business peaks. Quotas bound each class so contention stays contained. Cost attribution keeps critical labels honest over time."
origin: ai-draft
sources:
  - url: https://docs.cloud.google.com/bigquery/docs/slots
    title: "Understand slots in BigQuery (Google Cloud)"
    checked: 2026-12-10
    expect: ["slot"]
  - url: https://cloud.google.com/scheduler/docs/overview
    title: "Cloud Scheduler overview (Google Cloud)"
    checked: 2026-12-10
    expect: ["Cloud Scheduler"]
review:
  expert: { by: "", date: "" }
  second: { by: "", date: "" }
status: draft
---
:::brief Scenario
Month end arrives and every workload fights for the same warehouse capacity. Finance close queries queue behind exploratory analysis, a marketing backfill starves the morning dashboards, and nobody can say which jobs are business critical. The platform lead must organise workloads into priority classes with service levels per class, reserve capacity for deadline work, throttle exploratory load by quota, and schedule by business calendar so capacity follows value rather than arrival order.
:::

## What you need to know

### Classify work by business consequence

Workload organisation begins with classification by consequence. Deadline class work feeds finance close, regulatory reporting, and morning operations, where lateness has contractual or revenue cost. Business hours class work feeds dashboards and same day decisions, where minutes matter but queues hurt less. Exploratory class work serves analysis and experiments, where delay is acceptable and value is optional until proven. Each class receives a service level: completion deadline, freshness promise, and queue position under contention. Classification is a business agreement recorded by owners, not a guess by the scheduler. Exam stems describe critical and exploratory jobs colliding. The expected first move is explicit classes with service levels, because capacity tools cannot prioritise intent that was never stated.

### Reservations protect deadline classes

BigQuery workload management uses reservations to allocate slot capacity to groups of queries, with assignments by project, folder, or user targeting. Deadline class jobs assign to a reservation sized for close peaks, exploratory jobs assign to a smaller shared reservation or on demand pool subject to limits. Autoscale settings within reservations flex capacity inside bounds. Quotas per project cap API and load pressure so one team cannot consume the estate. The design principle is isolation of consequence: exploratory bursts degrade exploratory latency, never finance close. Exam options that share one undifferentiated pool fail the collision stem. Options that reserve by class and bound the rest pass. Slot numbers follow measured peak demand per class, the optimisation discipline from earlier lessons.

### Scheduling follows the business calendar

Priority is temporal as well as categorical. Month end, quarter close, and trading open windows concentrate deadline demand, while quiet periods invite backfills and experiments. Schedules encode the calendar: deferrable work avoids close windows, exploratory quotas tighten during peaks, and precomputation runs ahead of known dashboard storms. Cloud Scheduler and orchestrator calendars implement the plan, with sensors ensuring inputs precede starts. The platform reviews the calendar each close cycle, promoting recurring pain into permanent class or capacity decisions. Exam language hints at calendars through phrases such as during close week or before markets open. Answers that schedule by fixed hours regardless of business peaks miss the organisation point entirely.

### Chargeback makes priorities honest

Classification without cost visibility decays into everything is critical. Attributing spend by team, class, and workload through labels, billing exports, and job history keeps requests honest. Quarterly reviews compare class service levels against spend: exploratory usage billed at deadline rates gets reclassified or throttled, deadline reservations sized beyond measured peaks get trimmed. Showback reports precede hard chargeback in most organisations, building trust in the numbers first. The exam pattern pairs quota fights with missing cost attribution. The complete answer classifies, reserves, schedules, and attributes. Any single mechanism alone leaves the others to fail during the next close.

### Priority inversion when shared quotas bind

Priority classes fail subtly when a shared quota outside the reservation binds first. API rate limits, load job concurrency, and shuffle capacity can throttle deadline work while slots remain available, inverting the intended priority. Workload organisation therefore inventories every shared ceiling along the path, from source extract quotas through warehouse reservations to dashboard query limits. Deadline classes receive headroom at each shared ceiling, not only the famous one. Monitoring queue reasons distinguishes slot waiting from quota waiting, which directs the fix correctly. Exam stems sometimes name a quota in passing while slot arguments dominate the surface. That passing phrase is the intended constraint. Map the full chain per class, size headroom by measured peaks, and review ceilings after every incident caused by contention. Priority is a property of the weakest shared limit, and designs that protect only one limit protect nothing during the close that matters.

Reservation sizing deserves a worked peak model rather than a percentage guess. The platform lead sums deadline class slot demand during close hour from job history, adds growth allowances agreed with finance owners, and subtracts exploratory demand that will be capped during the window. The resulting reservation covers the modelled peak with autoscale headroom, while the exploratory assignment receives the remainder explicitly. Weekly utilisation reports then compare modelled against actual peaks, and variance beyond twenty percent triggers resizing discussions before the next close. This arithmetic turns quota arguments into evidence reviews. Exam stems that mention close week collisions expect exactly this modelling habit: classes, measured peaks, reservations, caps, and calendar scheduling composed together. A reservation chosen by dividing capacity evenly among teams fails the consequence test even when total capacity suffices. Model demand per class first, then assign capacity to the model, revisiting after each close cycle with actuals.

## How it works in practice

The platform defines three query classes with reservations and project quotas, then schedules exploratory backfills outside close windows. The SQL below reports slot consumption by user during close week from job history, feeding the next reservation sizing review.

```sql
SELECT
  user_email,
  SUM(total_slot_ms) / 1000 AS slot_seconds,
  COUNT(*) AS jobs
FROM `region-us`.INFORMATION_SCHEMA.JOBS_BY_PROJECT
WHERE creation_time >= TIMESTAMP_SUB(CURRENT_TIMESTAMP(), INTERVAL 7 DAY)
  AND total_slot_ms IS NOT NULL
GROUP BY user_email
ORDER BY slot_seconds DESC
LIMIT 20
```

Close week evidence shows deadline queries consuming a minority share while two exploratory identities dominate slots during business hours. Reservations rebalance toward the close class, exploratory assignments receive a capped share, and recurring backfills move to overnight slots by schedule. The next close finishes inside its deadline with exploratory latency degraded only during the peak. Organisation by consequence replaced arrival order as the allocation rule, and the report keeps it honest.

Tracing a close delay that reservations did not explain, the team finds load job concurrency limits in the landing project binding before slots queued. Headroom requests for the deadline class across both ceilings restore the intended priority the next close. Monitoring now reports wait reason per class, so future inversions surface with their cause attached. Organisation by consequence finally holds end to end.

### Comparison

| Workload class | Service level | Capacity treatment |
| --- | --- | --- |
| Deadline: close and regulatory | Finish by stated time | Dedicated reservation sized to peak |
| Business hours: dashboards | Interactive latency target | Shared reservation with priority |
| Exploratory: analysis and tests | Best effort within quota | Capped share, off peak scheduling |
| Deferrable: backfills | Complete by window end | Scheduled into quiet periods |

If everything is critical, nothing is. Force the classification conversation with owners and calendar evidence.

:::predict At month end, a finance close query waited 38 minutes while an exploratory notebook consumed most shared slots; the close deadline is fixed and the notebook has no delivery commitment. How should the platform assign capacity and priority?
Protect finance close with an appropriate reservation or guaranteed capacity class, and schedule exploratory work outside the close window where practical. The fixed deadline and discretionary workload explain the queue better than a general shortage. Review actual usage before buying more capacity.
:::

:::warning Common pitfalls
- Sharing one undifferentiated capacity pool across all classes.
- Letting exploratory backfills run during finance close.
- Reserving deadline capacity from guesses instead of measured peaks.
- Skipping cost attribution until quota fights become political.
- Scheduling by fixed hours that ignore the business calendar.
:::

:::exam-lens Exam focus
- Classify workloads by consequence with explicit service levels.
- Reserve capacity for deadline classes and cap exploratory shares.
- Schedule around business peaks such as close and market open.
- Attribute spend by class and team to keep priorities honest.
:::

## Summary

- Consequence classes define service levels before tools are chosen.
- Reservations isolate deadline work from exploratory bursts.
- Calendars move deferrable load away from business peaks.
- Quotas bound each class so contention stays contained.
- Cost attribution keeps critical labels honest over time.
