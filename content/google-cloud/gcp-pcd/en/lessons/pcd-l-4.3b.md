---
id: pcd-l-4.3b
exam: gcp-pcd
exam_version: "English exam guide PDF, no version number or date printed"
objective_ids: [gcp-pcd-4.3]
lang: en
title: "Use Error Reporting and trace IDs to diagnose incidents"
summary: "Group recurring exceptions, move from error reports to individual traces, and preserve enough context for an actionable incident."
origin: ai-draft
sources:
  - url: https://cloud.google.com/error-reporting/docs
    title: "Error Reporting documentation"
    checked: 2026-12-19
    expect: ["aggregates and displays errors", "root causes"]
  - url: https://cloud.google.com/trace/docs/trace-context
    title: "Trace context"
    checked: 2026-12-19
    expect: ["trace ID", "trace context"]
review:
  expert: { by: "", date: "" }
  second: { by: "", date: "" }
status: draft
---

:::brief Scenario
A clinic scheduling system reports intermittent failures after a dependency update. The team sees hundreds of log entries but cannot tell whether they are separate errors or one recurring exception. The incident lead needs to find the affected release, identify a representative request, and determine whether failures share a downstream trace pattern.
:::

## What you need to know

### Error Reporting groups recurring exceptions

Error Reporting analyzes exception data from supported Google Cloud environments and groups similar errors so teams can identify recurring problems. Grouping helps prioritize an error affecting many requests over an isolated stack trace. A group is a diagnostic aid, not proof that every occurrence has the same root cause.

The application should capture exceptions with useful stack traces and service context. Avoid catching and suppressing errors without logging a meaningful result. If an exception is handled as an expected client error, record a suitable structured event rather than reporting it as an unhandled server failure. Do not include secrets or sensitive customer content in the exception message.

Use error group trends to compare first seen, recent occurrence, and affected versions. Check whether a release or configuration change aligns with the increase. A recurring error can come from different underlying causes if messages are too generic or stack traces are normalized. Include enough code and operation context to distinguish them without creating a unique group for every request.

### Trace IDs connect an error to request behavior

A trace ID identifies a distributed trace. When it is present in a log entry, an operator can move from an error report or log to the corresponding trace and inspect spans. The trace can show whether time was spent in application code or a downstream API, and which dependency returned an error.

Preserve trace context from the inbound request through internal calls. For asynchronous work, pass context through the message where appropriate and start a consumer span. If there is no incoming trace context, create one at the boundary. Traces may be sampled, so a missing trace does not mean the request did not occur. Keep logs with correlation IDs and metrics for broader coverage.

### Incident investigation should move from aggregate to specific

Start with the error rate or error group trend. Filter by service, version, region, and time. Select a representative occurrence and inspect its structured log fields. Follow its trace ID to locate dependency spans and timing. Then compare a successful request from the same time and version to identify the difference.

Check deployment history, feature flags, dependency status, IAM changes, and resource saturation. A stack trace can point to where a failure surfaced, not necessarily where it originated. If a timeout appears in the application, the cause might be a database lock, network path, quota, or overloaded downstream service. Use metrics and traces to test those explanations.

| Investigation step | Evidence | Possible next action |
|---|---|---|
| Find error trend | Error group and occurrence rate | Compare deployment and traffic changes |
| Select a request | Structured log and request ID | Open its trace if retained |
| Inspect spans | Service and dependency timing | Check the slow or failing dependency |
| Compare good and bad | Matching request path across cases | Isolate input, version, or capacity difference |
| Confirm root cause | Logs, metrics, config, and dependency evidence | Apply a bounded fix and monitor recovery |

## How it works in practice

The on-call engineer sees a new exception group after release `2026.12.19.2`. They filter the group by service version and select a recent occurrence. The log includes service, region, request ID, trace ID, and error class. The trace shows that the request spent most of its time waiting on the address validation dependency, which began returning deadline errors after a configuration change.

```text
Error group: AddressLookupDeadline
Service: appointment-api
Version: 2026.12.19.2
Region: us-central1
Trace: projects/clinic-prod/traces/4bd8...
Dependency span: address-validator, 4.8 s, deadline exceeded
```

The team checks the dependency latency metric and compares requests from the previous release. It confirms the service timeout was shortened below the dependency's normal response range. The fix adjusts the timeout within the user request budget and adds a bounded retry for the documented transient response. The team watches error group volume and p95 latency until both return to expected levels.

The incident record includes a trace ID and sanitized error summary, not a patient payload. The team adds a regression test for timeout handling and a release check for dependency timeouts. If no trace was retained, request logs and metric labels still provide a starting point.

When the error group contains many events, compare their release version, region, request route, and dependency. If the stack traces are identical but only one region is affected, examine regional configuration and network paths. If errors begin after a dependency deploy, compare the client library version and retry policy. Keep a known-good request from the same time range to prevent the investigation from focusing only on failures.

After mitigation, confirm recovery with the same signals that identified the incident. Error count may fall because traffic stopped, not because the defect is fixed. Compare request volume, successful throughput, latency, and error rate. Close the incident only after normal traffic resumes and the error group no longer grows under representative load. Preserve the affected trace IDs and deployment identifiers for follow-up.

The incident lead assigns an owner and due date to each unresolved follow-up so evidence leads to a concrete repair.

## Case evidence: Error group investigation

A new error group appears after a release, but its stack trace is shared by two routes. In one route, the dependency span shows deadline exceeded; in the other, the request completes quickly with a validation response. Group membership alone cannot establish one root cause. Filter occurrences by route, release, error class, and trace ID, then compare a failed request with a successful request from the same interval. Check whether generic exception text or stack normalization has combined distinct events. If the dependency deadline aligns only with the first route, investigate that dependency path and preserve the other route’s expected validation behavior. A release correlation is useful but does not prove the release introduced the problem; compare deployment history and dependency changes. Keep trace IDs and sanitized summaries in the ticket, not request payloads.

:::predict One error group spans two routes; only one route has a slow dependency span, while the other returns a fast validation response. What should the incident lead do?
Split the investigation by route and inspect representative logs and traces. The shared group is not sufficient proof of a shared cause. Correlate deadline errors with the dependency path and retain the expected validation outcome separately.
:::

```oca-lab
{
  "id": "error-group-trace-review",
  "type": "branch",
  "title": "Separate grouped errors by evidence",
  "prompt": "Follow the evidence from an error group to a scoped incident action.",
  "start": "route",
  "nodes": {
    "route": {
      "prompt": "One error group spans two routes. Only one has a slow dependency span; the other returns a fast validation response. What should the lead do?",
      "choices": [
        {
          "label": "Filter occurrences by route and compare representative logs and traces before assigning a shared cause.",
          "verdict": "best",
          "outcome": "The investigation follows distinct request paths",
          "explain": "A grouped stack trace is a useful index, not proof of one cause. Route and span evidence separates the dependency delay from expected validation behavior.",
          "next": "mitigation"
        },
        {
          "label": "Treat every occurrence as a dependency outage and restart all service instances.",
          "verdict": "avoid",
          "outcome": "Expected responses and unrelated requests are disrupted",
          "explain": "The fast validation route does not show the same dependency delay. A broad restart is not supported by this evidence and removes useful operating context."
        }
      ]
    },
    "mitigation": {
      "prompt": "The slow route began after release 2026.12.19.2, but the dependency also changed its timeout policy in the same window. What is the next safe step?",
      "choices": [
        {
          "label": "Compare matched traces and deployment records, then test the suspected timeout change with the dependency owner before a bounded mitigation.",
          "verdict": "best",
          "outcome": "Competing changes are checked before action",
          "explain": "Release timing alone cannot distinguish application behavior from dependency policy. Matched traces and a controlled, owned test can resolve the cause while preserving rollback and monitoring."
        },
        {
          "label": "Increase the application timeout globally and close the incident if errors fall.",
          "verdict": "avoid",
          "outcome": "A broad change may hide the dependency behavior",
          "explain": "A global timeout change can increase resource occupancy and does not isolate the concurrent dependency change. Confirm the cause and define recovery signals first."
        }
      ]
    }
  }
}
```

:::warning Common pitfalls
- **Treating an error group as a complete root cause.** Inspect request context and dependencies.
- **Suppressing exceptions without diagnostic fields.** Preserve useful stack traces and operation context.
- **Logging sensitive values in error messages.** Redact payloads and credentials.
- **Assuming no trace means no request.** Sampling can omit trace details.
- **Investigating only a failed trace.** Compare with a successful request from the same release.
- **Changing code before checking deployment and dependency history.** Correlate incident timing with changes.
:::

:::exam-lens Exam focus
- Explain how Error Reporting groups recurring exceptions.
- Use trace IDs to connect logs and distributed request spans.
- Distinguish an error location from an underlying root cause.
- Combine error trends, logs, traces, and metrics during diagnosis.
- Protect sensitive data while preserving actionable incident context.
:::

## Summary

- Error Reporting helps prioritize and inspect recurring exceptions.
- A grouped error is an investigation starting point, not a root cause.
- Trace IDs connect an occurrence to distributed request behavior.
- Compare successful and failed traces and check dependency evidence.
- Sanitize logs and preserve useful context for incident response.
