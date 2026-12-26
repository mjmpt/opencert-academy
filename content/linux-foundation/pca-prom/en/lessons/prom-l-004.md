---
id: prom-l-004
exam: pca-prom
objective_ids:
- pca-prom-observability-logs-events
lang: en
title: Use events and logs to reconstruct an operational timeline
summary: Preserve event context in records while using Prometheus metrics to measure the impact of a change.
origin: ai-draft
sources:
- url: https://opentelemetry.io/docs/specs/otel/logs/data-model/
  title: OpenTelemetry logs data model
  checked: '2026-12-13'
  expect:
  - represent logs from various sources
- url: https://prometheus.io/docs/introduction/overview/
  title: Prometheus overview
  checked: '2026-12-13'
  expect:
  - Prometheus scrapes metrics
  - stores all scraped samples locally
- url: https://prometheus.io/docs/practices/instrumentation/
  title: Prometheus instrumentation practices
  checked: '2026-12-13'
  expect:
  - for every line of logging code you should also have a counter
review:
  expert:
    by: ''
    date: ''
  second:
    by: ''
    date: ''
status: draft
exam_version: Current PCA outline on Linux Foundation certification page, checked 2026-12-13. Version number not
  stated.
---

:::brief Scenario
A healthcare software provider has a planned database maintenance window followed by a rise in API errors. The service owner asks whether the maintenance caused the errors and needs an incident timeline for an audit. Prometheus shows an higher error rate, application logs contain connection failures, and the change system records a maintenance event. The operator must correlate these sources carefully while preserving the distinction between an observed occurrence and a numerical measure of impact.
:::

## What you need to know

### An event record captures occurrence and context

A meaningful operational event is a discrete occurrence that changes or explains system context. Examples include a deployment starting, a node entering maintenance, a backup completing, or a certificate rotation failing. A useful event record states when it occurred, which component or environment was involved, what action or result was observed, and a stable identifier for follow-up. It should identify its source so that an audit reader can distinguish application telemetry from a change-management system.

Logs are a common transport for machine-generated event records, but a log line is not automatically an authoritative change record. A deployment log may say that a process started. The release system may be the source of truth for who approved that deployment and which artifact was selected. Preserve the authoritative record and link to it from the incident timeline. Do not infer the actor or approval status from a service message that does not contain those facts.

### Timestamps and context need interpretation

Different systems may record event time and observation time separately. An application timestamp may be created when code emits a record. A collector may observe and forward it later. If clocks are not synchronized or an agent buffers data, arrival order may not equal occurrence order. When reconstructing a timeline, note the timestamp field used and check for clock offset or delivery delay. OpenTelemetry's log model includes timestamp and observed timestamp concepts alongside resource and attribute context.

Use stable identity fields such as service, environment, host, region, and deployment identifier. Avoid relying on message text alone when structured attributes are available. Free-form messages change across releases and are difficult to query consistently. Do not add a high-cardinality event identifier to every metric series simply to make the dashboard clickable. Link from an alert or dashboard to a protected log or trace search using the time range and stable dimensions.

### Metrics quantify effects

Prometheus provides numerical time series for measuring what changed around an event. A request failure counter can be converted into a rate, and an error ratio can compare failures with total attempts. A latency histogram can show whether the distribution shifted after a maintenance action. These measurements help establish timing and magnitude. They do not prove that the event caused the effect. Other changes, traffic patterns, or dependencies can affect the same metrics.

A counter is particularly useful when the event is too detailed for metric dimensions but its frequency matters. Prometheus instrumentation guidance recommends pairing logging with a counter in appropriate cases so operators can measure how often a significant log condition occurs. Use a bounded label for a known error category, not the full message. Count the event class and keep its specific record in the log system.

### Correlation is a method, not a guarantee

A defensible timeline combines sources with explicit limits. Start with the alert interval and identify the first visible metric change. Compare it with the event time, allowing for scrape intervals and pipeline delays. Search the relevant logs for matching service and environment fields. Follow trace context when available to understand a request path. Confirm the change in its authoritative system. Record gaps, such as missing logs or uncertain clock offsets.

| Evidence | What it can establish | What it cannot establish alone |
|---|---|---|
| Prometheus time series | Magnitude and trend of measured behavior | Exact content or identity of every request |
| Structured log record | Component report and occurrence context | That every occurrence was recorded or delivered |
| Change event record | Declared action, owner, and change reference | That the action caused a later service symptom |
| Trace | Timed path of an observed request across spans | Population-wide error rate or full request coverage |

## How it works in practice

The service owner first identifies the time range when the error-rate graph changes. In Prometheus, the team compares failed requests with total requests using counters already exposed by the service. It groups by service and response class, keeping labels bounded. The graph shows a sustained increase beginning shortly after the maintenance event, but that is correlation rather than a causal verdict.

The responder then searches logs using the service name, environment, and event interval. A representative record might include `service.name`, `deployment.id`, `error.type`, and a trace identifier. The operator checks whether the logs use event timestamps or collector observation timestamps and whether the collector reported delays. They search the change system for the maintenance reference and verify its start and completion times. If one affected request has a trace identifier, they inspect the relevant spans for connection-pool waits or downstream errors.

The team writes a timeline with separate columns for observed time, source, evidence, and confidence. It includes the metric time series as the evidence for aggregate impact, the logs for specific failure context, and the approved maintenance record for the planned action. The timeline says that the error increase followed the maintenance and that records show connection failures. It does not claim causation until tests, comparisons, or system knowledge support that conclusion.

To improve the next investigation, the service adds a counter for connection failures if that failure category is operationally useful and can be represented with a bounded label. The application continues to log a detailed failure record with trace context. A deployment event includes the release identifier, while a deployment metric counts completed releases by environment if that trend is useful. The team avoids putting a full commit hash on request-level metrics because each rollout could create additional time series across every request metric.

Before the next maintenance window, the operator tests that a controlled failure increments the expected counter and creates a structured record. They confirm that both systems use an agreed service and environment vocabulary. They test links from the dashboard to the log search, but they do not assume the link's selected time range captures delayed records. A runbook explains which timestamp to use, how to check collector health, and where the authoritative change record lives.

This workflow also helps when records disagree. If the metric rises but no matching log exists, the responder checks logging configuration, collector queues, filters, and retention. If a log records repeated connection errors but the metric count does not rise, the counter may be missing from one code path or may count only completed requests. If the change record time differs from the application event, the owner verifies clock synchronization and whether the two systems record start, completion, or ingestion time. The team fixes the evidence pipeline instead of silently adjusting the narrative.

:::predict During an API incident, the request counter rises normally, p99 latency jumps from 250 ms to 3 seconds, and structured logs show timeouts only for requests routed to shard-b. A deploy event exists at 10:03, but the latency change began at 10:11. Which evidence should you correlate next to distinguish a deployment effect from a shard-specific fault?
Compare the request path and error details for shard-b with other shards, then inspect shard-b health and its contemporaneous events. The eight-minute gap means the deployment is relevant but does not establish cause. Check whether the affected requests share a trace or span path, whether other shards remain healthy, and whether the same symptom began on any instance that received the deployment. Align clocks and use the same interval across metrics, logs, traces, and event records. A trace can show where time accumulated in an individual request; it cannot by itself establish fleet-wide frequency. Keep the incident timeline explicit about observed facts and hypotheses.
:::

```oca-lab
{
  "id": "pca-prom-004-incident-timeline",
  "type": "branch",
  "title": "Trace the shard incident",
  "start": "inspect",
  "nodes": {
    "inspect": {
      "prompt": "The API release finished at 10:03. At 10:11 p99 rose from 250 ms to 3 seconds. Logs name shard-b. Which evidence would you collect?",
      "choices": [
        {
          "label": "Compare shard-b and other shards on the same release before and after 10:11.",
          "verdict": "best",
          "outcome": "Only shard-b has a sharp increase in timeouts.",
          "explain": "Matching the release and time window reduces the chance of mistaking a deployment-wide problem for a shard fault.",
          "next": "resolve"
        },
        {
          "label": "Blame the release because it came before the first timeout.",
          "verdict": "avoid",
          "outcome": "The eight-minute gap remains unexplained.",
          "explain": "The deployment time provides a lead. It cannot explain why the other shards remain healthy."
        }
      ]
    },
    "resolve": {
      "prompt": "A connection pool change for shard-b was recorded at 10:10. What would test that explanation?",
      "choices": [
        {
          "label": "Restart all shards and change the pool size together.",
          "verdict": "avoid",
          "outcome": "Several conditions change at once.",
          "explain": "Even if latency falls, the team cannot tell which intervention mattered."
        },
        {
          "label": "Restore the approved prior pool setting in a controlled trial and compare timeouts.",
          "verdict": "best",
          "outcome": "Requests to shard-b recover under similar load.",
          "explain": "Changing one setting and comparing the affected shard with its peers gives a useful test of the suspected cause."
        }
      ]
    }
  },
  "trademark": "Prometheus is a trademark of The Linux Foundation. OpenCert Academy is not affiliated with or endorsed by The Linux Foundation."
}
```

:::warning Common pitfalls
- **Calling a nearby event the cause.** State the timing relationship and gather supporting evidence before asserting causation.
- **Sorting records by arrival time without checking timestamps.** Identify event time and observation time, then account for delivery delay.
- **Using message text as the only searchable field.** Prefer stable structured attributes and retain readable body text for human diagnosis.
- **Treating service logs as change approval evidence.** Link to the authoritative deployment or maintenance record.
- **Adding unique event IDs to metric labels.** Keep metrics aggregatable and place identifiers in records or links.
- **Assuming absent records mean nothing happened.** Check pipeline health, filters, clocks, and retention.
:::

:::exam-lens Exam focus
- Explain how logs and events preserve occurrence-specific context.
- Use metrics to quantify a trend or impact around an event.
- Distinguish correlation in a timeline from proof of causation.
- Recognize why timestamp semantics and ingestion delays affect investigations.
:::

## Summary

- Event records explain what a component or change process reports happened.
- Prometheus metrics quantify numerical behavior across time and dimensions.
- Correlation combines event time, metrics, logs, and traces with known limitations.
- Structured fields support reliable search better than unstable message text alone.
- Counters can measure the frequency of meaningful log conditions without storing each detail as a series.
- Keep unique occurrence context in records and retain an authoritative change record for audits.
