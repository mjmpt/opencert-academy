---
id: pde-l-5.4
exam: gcp-pde
exam_version: "standard exam guide v4.2 (version taken from the PDF title; no date printed)"
objective_ids: [pde-5.4]
lang: en
title: "Monitoring data processes: metrics, logs and alert design"
summary: "Monitor data promises first, infrastructure health second. Absent data requires alerts on missing successes. Structured run logs make gates alertable and auditable. Freshness burn alerts warn before deadlines breach. Owned routing with context prevents alert fatigue."
origin: ai-draft
sources:
  - url: https://cloud.google.com/monitoring/docs/monitoring-overview
    title: "Cloud Monitoring overview (Google Cloud)"
    checked: 2026-12-10
    expect: ["Cloud Monitoring"]
  - url: https://cloud.google.com/logging/docs/overview
    title: "Cloud Logging overview (Google Cloud)"
    checked: 2026-12-10
    expect: ["Cloud Logging"]
review:
  expert: { by: "", date: "" }
  second: { by: "", date: "" }
status: draft
---
:::brief Scenario
A revenue pipeline fails silently for six hours. Jobs show green on infrastructure dashboards because workers stayed healthy, while no data landed and finance presented yesterday numbers as today. The on call engineer learns about the failure from the CFO. The platform lead must design monitoring around data promises: freshness and completeness metrics per pipeline, log based signals for quality gates, absent data alerts, and notification routing that reaches the owning team with a runbook link instead of a generic infrastructure alarm.
:::

## What you need to know

### Monitor promises, not machines

Data process monitoring starts from promises: each pipeline states freshness deadline, expected volume range, and quality gates. Metrics derive from those promises, such as minutes since last successful partition, rows landed versus manifest expectation, and gate pass or fail per run. Infrastructure health such as worker CPU remains useful for capacity work, but a healthy idle worker is precisely the silent failure pattern. Cloud Monitoring metrics and custom metrics carry promise signals, while log based metrics extract gate outcomes from Cloud Logging entries. Exam stems that describe green infrastructure with missing data are testing this reframe. The correct design alerts on data absence and quality failure first, infrastructure second. Nobody ever presented stale revenue because a virtual machine was cold.

### Absent data needs explicit alerts

Most alerting watches things that happen. Data pipelines fail by things not happening: no file, no partition, no scheduled run. Absent data alerts need a metric that stays absent, such as success events per hour, with an alert when the count drops to zero beyond the schedule tolerance. Freshness metrics with burn alerts as deadlines approach give early warning before breach. Thresholds derive from schedules and supplier behaviour, with grace windows for known late sources. The exam pattern of a CFO discovering stale numbers maps directly to a missing absent data alert. Design the alert from the promise, set the window from real arrival variance, and route it to the pipeline owner with the runbook attached.

### Logs carry gate evidence

Structured logs record run identifiers, input manifests, gate results, row counts, and error classes in fields alerting can filter. Log based metrics count gate failures and quarantine growth, alert policies fire on those counts, and dashboards show gate history per partition. Log sinks route important entries to BigQuery or storage for retention beyond console defaults, satisfying audit horizons. The discipline is field design: timestamps, pipeline, logical date, status, and counts on every run record, with errors carrying machine readable codes. Exam options that log free text for humans to grep fail the alerting requirement. Structured, metric extracting logs turn operations into queries instead of archaeology during incidents.

### Route alerts to owners with context

An alert without an owner is a broadcast into fatigue. Notification channels route per pipeline to the owning team, messages carry the promise breached, current value, threshold, dashboard link, and runbook link. Severity tiers separate page now conditions such as deadline breaches from ticket conditions such as gradual quarantine growth. Suppression windows prevent alert storms during known backfills. Post incident, alert quality reviews tune thresholds from false positive history. The monitoring lesson closes with people mechanics because signals nobody owns decay into ignored channels. Exam stems mention alerts nobody saw or too many to read. Both are routing and tuning failures, fixed by ownership, tiers, and evidence review.

### Dashboard design for operators under pressure

Monitoring dashboards serve two audiences with different needs. Executives need promise status by pipeline with freshness and gate outcomes in one glance. Operators need run identifiers, error classes, and drill links into logs and job history without hunting through menus. Designing for pressure means the first screen answers three questions: what is broken, since when, and what do I click next. Trend panels show burn against budgets, while tables rank pipelines by minutes since success. Alert annotations mark incidents on trend lines so patterns accumulate visually. Exam stems that describe dashboards full of infrastructure graphs while data promises go unseen test audience design. Build the operator view from incident tasks, link every metric to its runbook section, and test the dashboard during game days with the night operator role rather than its author. A dashboard only its builder can use is documentation of intentions, not an operational tool.

Freshness metrics need business time semantics, not only clock time. A pipeline due at 07:00 after a 05:30 supplier landing has a different tolerance on public holidays, supplier maintenance windows, and month end surges. Encoding the business calendar into freshness thresholds prevents false pages on known quiet days and missed pages when holiday calendars shift deadlines. Operators maintain the calendar with finance owners quarterly, including exceptional close adjustments announced in advance. Alert messages reference the applicable deadline rule so responders judge urgency correctly. Exam stems mention business calendars in scheduling contexts, and monitoring inherits the same discipline. Promises are calendar objects, not durations alone. A minutes since success metric without calendar context generates noise exactly when teams are thinnest. Encode calendars into metrics, alerts, and dashboards, and review exceptions after each close cycle for permanent schedule improvements.

## How it works in practice

Each pipeline emits a structured run record at publish time, and a log based metric counts successful publishes per logical date. The SQL below reads one week of publish records from the logs dataset to compute freshness per pipeline for the operations dashboard.

```sql
SELECT
  pipeline,
  MAX(event_timestamp) AS last_success,
  TIMESTAMP_DIFF(CURRENT_TIMESTAMP(), MAX(event_timestamp), MINUTE) AS minutes_since_success
FROM `ops-prod-01.logs.pipeline_runs`
WHERE status = 'PUBLISHED'
  AND event_timestamp >= TIMESTAMP_SUB(CURRENT_TIMESTAMP(), INTERVAL 7 DAY)
GROUP BY pipeline
ORDER BY minutes_since_success DESC
```

The dashboard now ranks pipelines by minutes since success, and the alert fires when a deadline class pipeline exceeds its freshness allowance instead of waiting for a human to notice empty tables. The run record fields carry gate status and row counts, so the alert message states which promise broke and links the runbook section for that failure shape. Finance hears about risks from the platform before the meeting, with time to hold stale numbers.

Rebuilding the operations dashboard around incident tasks, the team leads with minutes since success per pipeline, gate failures, and quarantine growth, each row linking to logs and runbooks. The CFO stale numbers scenario now surfaces as a red freshness row before the meeting starts. Game day exercises confirm the night operator finds the failing stage from the dashboard alone. Infrastructure graphs move to a secondary capacity view where they belong.

### Comparison

| Signal type | Example metric | Failure caught |
| --- | --- | --- |
| Freshness | Minutes since last publish | Silent stalls with healthy workers |
| Completeness | Rows landed versus manifest | Partial loads publishing quietly |
| Quality gates | Gate failures per run | Bad data reaching consumers |
| Absence | Success events per schedule window | Missing files and dead schedules |

For every promise, name the metric that proves it and the alert that fires when proof stops. Unmonitored promises are wishes.

:::predict The worker dashboard is green, but the 07:00 partition has not published and the last success is 96 minutes old; the supplier normally lands between 05:20 and 05:50. What monitoring response best addresses this evidence?
Create a freshness or absent-success alert against the 07:00 promise, with a supplier-informed grace window and routing to the pipeline owner. Green worker health does not prove a publish occurred. Check source arrival and run records to distinguish supplier delay from downstream stall.
:::

```oca-lab
{
  "id": "pde54-freshness-signal",
  "type": "branch",
  "title": "Detect a missing data publish",
  "prompt": "At 07:00 the expected partition is absent. Worker health is green, last success is 96 minutes old, and the supplier usually lands between 05:20 and 05:50.",
  "start": "route",
  "nodes": {
    "route": {
      "prompt": "What should the team alert on?",
      "choices": [
        {
          "label": "Page on worker CPU above 80%, treating green CPU as proof of health.",
          "verdict": "avoid",
          "outcome": "Infrastructure health obscures missing output.",
          "explain": "CPU can be normal when a source is absent or schedule fails. It does not show whether the partition published."
        },
        {
          "label": "Alert on missing successful publish against the deadline, allowing supplier-informed grace.",
          "verdict": "best",
          "outcome": "Silence is detectable without paging on ordinary variance.",
          "explain": "Freshness and absent-success evidence directly represent the 07:00 promise.",
          "next": "classify"
        }
      ]
    },
    "classify": {
      "prompt": "The source landed at 05:42, but the partition is absent at 06:50. Where should the alert go?",
      "choices": [
        {
          "label": "Send “pipeline unhealthy” to every engineering channel.",
          "verdict": "avoid",
          "outcome": "Noise grows without actionable ownership.",
          "explain": "Broad routing lacks context and obscures whether arrival or processing is delayed."
        },
        {
          "label": "Route to the pipeline owner with logical date, last success, run ID, and runbook link.",
          "verdict": "best",
          "outcome": "The owner can distinguish downstream delay from source lateness.",
          "explain": "Arrival was within normal range. Include evidence and the next diagnostic path."
        }
      ]
    }
  }
}
```


:::warning Common pitfalls
- Alerting on worker health while data stops landing.
- Watching events without absent data detection.
- Logging free text that alerting cannot filter reliably.
- Broadcasting alerts to everyone with no owning team routing.
- Setting freshness thresholds without supplier variance grace windows.
:::

:::exam-lens Exam focus
- Derive metrics from freshness, completeness, and gate promises.
- Alert explicitly on absent successes beyond schedule tolerance.
- Emit structured run logs that feed log based metrics.
- Route tiered alerts to owners with dashboard and runbook links.
:::

## Summary

- Monitor data promises first, infrastructure health second.
- Absent data requires alerts on missing successes.
- Structured run logs make gates alertable and auditable.
- Freshness burn alerts warn before deadlines breach.
- Owned routing with context prevents alert fatigue.
