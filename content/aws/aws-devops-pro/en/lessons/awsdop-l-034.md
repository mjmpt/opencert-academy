---
id: awsdop-l-034
exam: aws-devops-pro
exam_version: DOP-C02
objective_ids:
- awsdop-5-3
lang: en
title: Trace application failures through logs and dependencies
summary: Correlate logs, metrics, deployment history, and dependency health to isolate an application failure.
origin: ai-draft
sources:
- url: https://docs.aws.amazon.com/aws-certification/latest/devops-engineer-professional-02/devops-engineer-professional-02-domain5.html
  title: DOP-C02 Domain 5 task statements
  checked: '2026-12-13'
  expect:
  - Troubleshoot system and application failures
- url: https://docs.aws.amazon.com/AmazonCloudWatch/latest/monitoring/WhatIsCloudWatch.html
  title: What is Amazon CloudWatch?
  checked: '2026-12-13'
  expect:
  - Collect, store, and query logs
- url: https://docs.aws.amazon.com/AmazonCloudWatch/latest/logs/AnalyzingLogData.html
  title: Analyzing log data with CloudWatch Logs Insights
  checked: '2026-12-13'
  expect:
  - CloudWatch Logs Insights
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
A subscription service begins returning intermittent HTTP 5xx responses after a deployment. CPU and instance status remain normal, so the infrastructure team initially sees no obvious host fault. The incident lead must use timestamps, request identifiers, metrics, and dependency health to isolate the failing component before deciding whether to roll back.
:::

## What you need to know

### Build a timeline from correlated evidence
Application troubleshooting starts by defining the impact: which requests, users, Regions, and time range are affected. Pick a representative failed request and follow its request or trace identifier across application logs and dependency calls. Normalize timestamps and account for time zone differences. A log line without a timestamp or resource identity is difficult to correlate during a distributed incident.

Metrics show patterns across time, while logs describe selected events and context. Neither is sufficient alone. A rise in latency can indicate saturation, a slow dependency, or a retry storm. A log error can be harmless if it is expected and recovered. Compare the rate of failures with successful requests and with a known healthy period. Use dimensions such as service, deployment version, availability zone, and operation, but avoid high-cardinality dimensions that make dashboards expensive or difficult to interpret.

### Follow the request boundary by boundary
Trace the path from client or load balancer through the application and into each dependency. Check whether the request reaches the target, whether the handler starts, and which downstream call takes the most time. Distinguish a timeout before connection, an application exception, an authorization denial, and a dependency response. These failures have different owners. A single status code at the edge can hide multiple causes.

Use structured log fields where available. A JSON record with timestamp, severity, service, version, request ID, operation, and error code is easier to query than an unstructured sentence. Do not log secrets or full sensitive payloads. Preserve enough context to find related events without exposing credentials, tokens, or personal data. Apply retention and access controls appropriate to the content and incident process.

| Evidence | Useful for | Limitation |
|---|---|---|
| Service metrics | Rates, latency, saturation, and trends | Often lacks request level detail |
| Structured logs | Error context and correlation identifiers | Can be incomplete or noisy |
| Trace spans | Per-request timing across dependencies | Sampling may omit some requests |
| Deployment events | Change timing and version comparison | Correlation does not prove causation |

### Test the smallest useful hypothesis
Form a hypothesis from evidence, then gather a discriminating observation. If errors affect only the new version, compare its configuration and dependency calls with the previous version. If all versions fail against one downstream service, inspect that dependency’s health and network path. If only one Region or subnet is affected, compare local routing and resource configuration. Avoid changing several variables at once because that makes the result hard to interpret.

Deployment timing is useful but not conclusive. Check whether the incident began immediately after a release, whether rollout was gradual, and whether the same behavior appears in another environment. Review configuration changes, feature flags, secret rotation, schema migrations, and dependency version changes. Use a rollback only when its impact is understood, especially when the change includes a data migration that is not backward compatible.

## How it works in practice

The incident team selects a 15-minute window around the first customer report and one affected request ID. It checks the load balancer’s target health, service error rate, latency percentiles, and deployment version. The host metrics are stable, but application logs show a timeout to the pricing service on the new version. A healthy request to the same endpoint succeeds on the prior version, which narrows the next check to the new client configuration and timeout behavior.

CloudWatch Logs Insights can query structured logs. A representative query is:

```text
fields @timestamp, requestId, version, level, dependency, error
| filter requestId = "req-example-123"
| sort @timestamp asc
| limit 100
```

Adjust field names to the application’s actual schema. Check the log group, Region, and time range before interpreting an empty result. A query returning no records may mean the request ID was not logged or the wrong log group was selected. Avoid copying sensitive request bodies into an incident ticket.

The team compares failed and successful request paths, then confirms whether the deployment changed the dependency endpoint or timeout. If a rollback is safe, it stages the previous version and watches the same error and latency metrics. If rollback is unsafe, the team can disable the new feature path or route traffic while the application owner prepares a fix. In either case, verify recovery with customer-path tests and monitor for delayed or queued work.

### Make the incident repeatable
Record the query, metric names, selected time window, deployment identifiers, and findings. Keep a small set of known useful dashboards and saved queries, but make sure the incident procedure includes how to select the correct Region and service dimensions. Review the post-incident timeline and add missing correlation fields or alerts where they would shorten future diagnosis. Do not add a new alert for every log message; alert on actionable symptoms with an owner and response.

When a dependency failure is suspected, check its documented health signal and the application’s retry policy. Excessive retries can amplify load on an impaired service. A timeout that is too long can occupy workers, while one that is too short can fail healthy slow operations. Tune behavior using measured latency and service requirements, and deploy changes through the normal review process. Keep a circuit breaker or fallback behavior consistent with the business operation rather than hiding errors that require intervention.


### Keep query results useful and safe
Set a narrow time range before running a broad query across a large log group. Begin with a service name, request ID, error code, or version, then add fields that separate the competing explanations. Inspect a few results before building an alert from the query. A query that returns every warning can bury a new failure, while a query that assumes one exact message may miss a changed application version. Save the query with its assumptions and update it when the log schema changes.

Access to telemetry should follow the same care as access to production data. Restrict log group permissions by team need, avoid exporting complete records to public issue trackers, and use redaction at collection when sensitive fields are not operationally necessary. Keep incident artifacts only for the retention period required by policy. If a useful correlation field is itself sensitive, use a stable opaque identifier instead of recording the underlying value.

:::predict 5xx responses follow a release; host checks are normal and dependency timeouts rise. What should the lead investigate?
Correlate failed request IDs and timestamps with dependency timeouts before blaming the healthy fleet.
:::
```oca-lab
{
  "id": "awsdop-34-branch-01",
  "type": "branch",
  "title": "Trace release errors",
  "start": "first",
  "nodes": {
    "first": {
      "prompt": "5xx responses follow a release with normal host checks and dependency timeouts. What should the lead correlate?",
      "choices": [
        {
          "label": "Compare failed request IDs and times with dependency timeout metrics.",
          "verdict": "best",
          "outcome": "The evidence can localize the failing path.",
          "explain": "Request and dependency timelines connect symptoms.",
          "next": "second"
        },
        {
          "label": "Restart the whole fleet immediately.",
          "verdict": "avoid",
          "outcome": "A broad restart adds disruption without locating cause.",
          "explain": "Normal host checks favor focused dependency investigation."
        }
      ]
    },
    "second": {
      "prompt": "The timeout spike is limited to the new release. What should the incident lead compare next?",
      "choices": [
        {
          "label": "Compare the old and new dependency settings and check the agreed rollback criteria.",
          "verdict": "best",
          "outcome": "The team can act on a version-specific failure.",
          "explain": "The version split helps distinguish a client configuration change from a dependency outage affecting all callers."
        },
        {
          "label": "Increase every timeout and declare the release healthy.",
          "verdict": "avoid",
          "outcome": "Requests could remain blocked longer.",
          "explain": "A longer wait can conceal errors while increasing end-to-end latency."
        }
      ]
    }
  }
}
```

:::warning Common pitfalls
- **Treating a deployment as proof of cause.** Compare versions and gather a discriminating test.
- **Reading one error log in isolation.** Correlate request IDs and timestamps across layers.
- **Ignoring successful traffic.** Compare failure and success paths to identify differences.
- **Logging sensitive data for convenience.** Record identifiers and error context, not secrets or payloads.
- **Retrying every dependency error.** Check whether retries amplify load and whether the error is transient.
- **Declaring recovery from host metrics.** Verify the user-facing request path and backlog behavior.
:::

:::exam-lens Exam focus
- Combine metrics, logs, traces, and deployment events during fault isolation.
- Follow a request through service and dependency boundaries.
- Choose queries that narrow a hypothesis without exposing sensitive data.
- Evaluate rollback and retry behavior before changing a live service.
:::

## Summary

- Define scope and time before querying telemetry.
- Correlation identifiers connect evidence across distributed components.
- Metrics, logs, traces, and deployment records answer different questions.
- Test one hypothesis at a time and understand rollback consequences.
- Verify recovery on the user path and preserve a useful incident record.
