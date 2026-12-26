---
id: pcdb-l-024
exam: gcp-pcdb
exam_version: Exam guide v1.2
objective_ids:
- gcp-pcdb-2.2
lang: en
title: Troubleshoot quotas, limits, and missing telemetry
summary: Separate project quotas, service limits, and capacity pressure while investigating
  database errors and metric gaps.
origin: ai-draft
sources:
- url: https://docs.cloud.google.com/bigtable/quotas
  title: Quotas and limits for Bigtable
  checked: '2026-12-17'
  expect:
  - quotas and system limits restrict how much of a resource
  - system limits are fixed values
- url: https://docs.cloud.google.com/sql/docs/troubleshooting
  title: Troubleshooting Cloud SQL
  checked: '2026-12-13'
  expect:
  - compare the metric gap time window with graphs for CPU utilization
  - Verify active connections against the instance limit
- url: https://docs.cloud.google.com/spanner/quotas
  title: Quotas & limits (Spanner)
  checked: '2026-12-13'
  expect:
  - To change your quotas
review:
  expert:
    by: ''
    date: ''
  second:
    by: ''
    date: ''
status: draft
---

:::brief Scenario
A data platform team starts a scheduled Bigtable table-management job and receives failed administrative requests. At the same time, a Cloud SQL dashboard has gaps during a separate load spike. Operators propose requesting quota increases for both incidents. Before doing so, the service owner needs to establish whether each failure is a project quota, an unchangeable service limit, resource exhaustion, or a monitoring delivery problem.
:::

## What you need to know

### Quotas and limits describe different constraints

A quota restricts how much of a Google Cloud resource a project can use. Quotas commonly protect shared service capacity and are generally scoped to a project. Applications in the same project share the applicable quota. A limit is a service boundary that applies to a resource or configuration. Some quotas can be adjusted through a request, while system limits cannot. The exact distinction and adjustment process are service-specific, so inspect the documentation for the affected database rather than assuming every limit is adjustable.

Bigtable documentation explicitly separates quotas from system limits and notes that batch operations count each individual operation toward the applicable quota or limit. Therefore, a client that sends a batch of many mutations can consume more operations than the number of HTTP or RPC calls suggests. The service’s administrative quotas may be different from data-serving capacity concerns. Increasing an admin quota will not repair an overloaded cluster or inefficient client behavior.

Spanner quota visibility and editing also require IAM permissions. An operator who cannot see quota information may lack `serviceusage.quotas.get`; permission to update requires `serviceusage.quotas.update`. An authorization failure is distinct from exhausting a quota. Diagnose the permission error before requesting a limit change.

### Distinguish quota exhaustion from service pressure

Start with the exact error, method, resource, project, timestamp, and principal. A quota error usually identifies a constrained request class or quota metric. A service limit can reject an operation even when a project-level quota appears available. Resource pressure shows a different pattern: high CPU, memory, storage, or connections, along with increased request latency or throttling. Retry behavior can amplify load and make an incident worse. Use exponential backoff where the client should retry a transient rate limit, and avoid rapidly repeating administrative operations that do not need to be repeated.

Review current quota usage and limit in the project context. For Bigtable, its quota documentation describes project-level usage and how quota increases are requested, while system limits cannot be changed. For Spanner, the Quotas page describes required permissions and directs operators to the Cloud console for current project quotas. Do not copy a quota number from a different project or assume a value is universal, because values and service configurations can change.

### Investigate metric gaps as an incident signal

A missing chart segment can result from resource exhaustion, a monitoring agent issue, network delivery, or the absence of a time series. For Cloud SQL, documented causes of metric gaps include high CPU, memory pressure, reaching database connection limits, agent unresponsiveness, and connectivity disruption. Compare the gap window with CPU, memory, active connections, engine logs, restarts, and application behavior. If multiple unrelated metrics disappear together, investigate collection or delivery. If metrics stop during a resource spike and engine logs show distress, investigate database exhaustion.

Do not treat a gap as zero. A chart’s rendering behavior does not establish service health. Record which metrics are missing, whether other monitoring sources remain available, and whether the issue affects one instance or a wider project. Check if the relevant metric has a normal sampling delay before deciding that its absence is anomalous.

### Escalation and change control

If the exact quota is exhausted and the workload is legitimate, evaluate a quota adjustment request with expected demand and operational evidence. If it is an immutable limit, redesign the workload or resource layout within documented constraints. If the client issues unnecessary admin calls, correct the call pattern. If database resources are exhausted, consider right-sizing, pooling, query improvement, or workload scheduling after evaluating impact. Each remedy addresses a different cause.

Maintain a quota inventory for critical workloads. Include project, service, quota name, current usage, owner, alert or review process, and expansion lead time if known. Review it before launches and large backfills. Do not hard-code assumed quota values into production logic unless the service’s behavior and change process are understood. A quota review is part of capacity planning, but a quota increase should not be used to mask wasteful retries or inefficient batching.

## How it works in practice

For the Bigtable job, the operator captures the failed method and project from the error. The job issues several administrative operations per table, and its retry loop launches duplicate work after a timeout. The operator checks the Bigtable quota page and discovers the administrative operation budget is the relevant constraint. Since usage is being driven by redundant requests, the team first deduplicates jobs and applies bounded retry backoff. It records the legitimate peak demand before deciding whether a quota adjustment is also needed.

For the Cloud SQL dashboard gap, the operator compares the gap interval with CPU, memory, and active connections, then reads engine logs for out-of-memory events, aborted connections, or restarts. The metrics show high active connections and memory pressure. The team examines connection pooling and application retry behavior before considering a larger instance. It preserves the period, query filters, and log evidence in the incident record.

```text
Failure review
1. Capture exact error, API method, resource, project, and timestamp.
2. Verify the principal has permission to inspect quota information.
3. Check current usage and the applicable quota or service limit.
4. Compare request volume with batching and retry behavior.
5. Correlate metric gaps with CPU, memory, connections, logs, and restarts.
6. Choose a fix that matches the cause and verify recovery.
```

The operator should not request a quota increase before determining whether the error is an access denial, immutable limit, inefficient client, or true demand exceeding an adjustable quota. Likewise, a Cloud SQL metric gap alone does not justify resizing. First establish whether database pressure or metric delivery explains the missing points. If visibility is incomplete, use logs and application telemetry while the collection issue is investigated.

### Match evidence to the constraint

| Evidence | Likely area to investigate | Typical response direction |
| --- | --- | --- |
| Explicit quota-exceeded error for an API method | Project quota or service quota | Verify usage, reduce request churn, assess adjustment eligibility |
| Permission denied while reading quota | IAM permission | Confirm required quota-view permission and principal |
| Error states a fixed resource boundary | Service limit | Redesign resource or workload within documented limit |
| High CPU, memory, connections, or latency | Database resource pressure | Inspect queries, pooling, sizing, and workload timing |
| Metrics disappear while logs continue | Collection or delivery path | Check agent, network, sampling, and monitoring configuration |
| Metrics and service health both degrade | Resource or service incident | Correlate logs and app symptoms, then restore capacity safely |

```oca-lab
{
  "id": "gcp-pcdb-2-2-bigtable-quota-telemetry",
  "type": "branch",
  "title": "Separate quota failure from missing telemetry",
  "prompt": "Classify two database symptoms before requesting a limit change.",
  "start": "first",
  "nodes": {
    "first": {
      "prompt": "A Bigtable request is rejected at a documented adjustable project quota. Cloud SQL has a metric gap while logs show successful writes and adjacent samples are normal. What should happen?",
      "choices": [
        {
          "label": "Confirm Bigtable quota usage and need for a quota request, while investigating the Cloud SQL gap against logs and neighboring metrics.",
          "verdict": "best",
          "outcome": "Each symptom gets a matching investigation",
          "explain": "The rejection supports quota review. Successful writes and adjacent samples make telemetry collection worth checking for Cloud SQL.",
          "next": "second"
        },
        {
          "label": "Request quota increases for both services because each symptom appeared during a busy period.",
          "verdict": "avoid",
          "outcome": "The graph gap is misclassified as capacity",
          "explain": "A missing series is not proof of quota exhaustion. Correlate Cloud SQL resource state and telemetry."
        }
      ]
    },
    "second": {
      "prompt": "Bigtable documentation identifies a separate fixed system limit for another operation. The team wants it raised. What is the correct response?",
      "choices": [
        {
          "label": "Submit a project quota request for the fixed system limit and assume approval will remove it.",
          "verdict": "avoid",
          "outcome": "The request targets the wrong control",
          "explain": "A quota request cannot change a documented fixed service limit."
        },
        {
          "label": "Treat the fixed limit as non-adjustable and redesign or schedule the workload within the documented boundary.",
          "verdict": "best",
          "outcome": "The plan respects the service boundary",
          "explain": "A fixed system limit differs from an adjustable project quota. Keep the Cloud SQL telemetry investigation separate."
        }
      ]
    }
  }
}
```

:::warning Common pitfalls
- Calling every rejection a quota issue. Read the exact error and identify its scope and request type.
- Assuming quota increases are available for all limits. Service documentation distinguishes adjustable quotas from fixed limits.
- Counting a batch as one quota operation. Bigtable counts each operation in a batch.
- Repeating failed administrative calls aggressively. Retry storms can increase pressure and delay recovery.
- Reading a missing metric as a zero value. Check adjacent metrics, logs, agent health, and sampling delay.
- Requesting more database capacity before examining connection pools and query behavior.
:::

:::predict A Bigtable administrative request is rejected after the project reaches a documented adjustable request quota. Separately, a Cloud SQL CPU graph has a gap during a period when application logs show successful writes and adjacent metric samples are normal. Which issue belongs in a quota request, and what should the team investigate for the graph?
Request a quota adjustment for the Bigtable project quota after confirming the workload need and current usage. Investigate the Cloud SQL graph as a telemetry gap by comparing its time window with other metrics, logs, and resource state. The graph gap alone does not establish database failure or quota exhaustion. A fixed service limit also cannot be treated as an adjustable project quota.
:::

:::exam-lens Exam focus
- Distinguish project quota, IAM access, service limit, and resource exhaustion.
- Review quota usage in the correct project and service context.
- Apply the service-specific rule for batched operations and quota adjustment.
- Investigate Cloud SQL metric gaps using resource graphs and engine logs.
- Match the corrective action to the diagnosed cause instead of applying a generic increase.
:::

## Summary

- Quotas restrict project consumption; service limits may be immutable.
- A permission error is different from exhausting a quota.
- Batch operations and retries can increase effective request consumption.
- Metric gaps can accompany resource pressure or telemetry delivery problems.
- Correlate charts, logs, connections, and application behavior before changing capacity.
- Request adjustments only after confirming the constraint and legitimate demand.
