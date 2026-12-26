---
id: gcd-l-029
exam: google-cloud-devops-pro
exam_version: Exam guide live November 23, 2026
objective_ids:
- gcd-4.1
lang: en
title: Collecting service telemetry without drowning in metrics
summary: Collecting service telemetry without drowning in metrics.
origin: ai-draft
sources:
- url: https://docs.cloud.google.com/monitoring/settings
  title: Metrics scopes overview (Google Cloud)
  checked: '2026-12-13'
  expect:
  - A metrics scope in Cloud Monitoring lets you define
  - The scoping project stores the alerting policies
- url: https://docs.cloud.google.com/monitoring/api/v3/metric-model
  title: Components of the metric model (Google Cloud)
  checked: '2026-12-13'
  expect:
  - number of unique combinations of values
  - metric cardinality
- url: https://docs.cloud.google.com/monitoring/synthetic-monitors/create
  title: Create a synthetic monitor (Google Cloud)
  checked: '2026-12-13'
  expect:
  - Synthetic monitors let you periodically test
  - records the execution status and latency
- url: https://docs.cloud.google.com/monitoring/docs/metrics-management
  title: View and manage metric usage (Google Cloud)
  checked: '2026-12-13'
  expect:
  - analyze ingestion volume
  - identify unused high-cost metrics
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
A regional food distributor is moving its order API to Cloud Run. During a warehouse shift change, support sees delayed orders but cannot tell whether requests are slow, failing, or simply absent. The platform team needs useful signals across projects and a synthetic check that exercises the customer path.
:::

## What you need to know

### Start with a question, then choose a signal
Observability begins with a question an operator must answer. “Is the order API healthy?” is too broad to guide instrumentation. Break it into request volume, errors, latency, and saturation. A request counter answers how much work arrived. An error ratio answers whether requests failed. A latency distribution shows how long successful and failed operations take. Saturation describes a constrained resource such as CPU, connections, or queue capacity. These measures are useful because they connect a customer symptom to a component that can be changed.

Cloud Monitoring automatically collects many metrics for Google Cloud services. Application-specific behavior requires instrumentation or a metric derived from logs. User-defined metrics can record facts such as queued orders or validation failures. Google recommends OpenTelemetry for instrumenting and collecting these metrics. Prometheus and the Monitoring API are other documented paths. A log-based metric is appropriate when the application already emits a stable structured event and the desired measure can be counted or extracted from those entries.

Metrics are time series, not isolated numbers. A metric descriptor defines the metric type and its labels. A monitored resource identifies the source, such as a Cloud Run revision or virtual machine. Each unique combination of metric labels and resource labels can create a separate time series. This is cardinality. A label with a small, bounded set of values such as region or result class is often useful. A request ID, user email, or full URL path can create a nearly unbounded set and multiply the number of series. Keep high-cardinality details in logs or traces, where an operator can inspect individual events.

### Collect at the right boundary
Use built-in service metrics for platform behavior and application instrumentation for business or request behavior. Avoid recreating a service metric in application code unless the service metric cannot answer the operational question. For example, Cloud Run request latency can show platform-observed request behavior. An application histogram around a downstream database call can reveal where time is spent inside a request. Both can be valuable, but they describe different boundaries.

A useful metric has a stable name, unit, meaning, and label set. Document whether a counter is cumulative, whether a gauge represents a current value, and what distribution a histogram measures. When teams use inconsistent units or labels, charts can look valid while comparisons are wrong. Put stable dimensions in labels, and put event-specific detail in structured logs or trace attributes. Never put secrets or personal data in telemetry labels.

### Synthetic checks complement internal telemetry
A service can report healthy internal metrics while a user cannot complete the main workflow. Uptime checks and synthetic monitors test from outside the application’s normal request path. A basic uptime check can probe an HTTP, HTTPS, or TCP endpoint. A synthetic monitor runs a Node.js test function and records execution status and latency. It can exercise multiple steps, such as loading a page and submitting a test request. Choose a safe test account and a non-destructive transaction. Do not send real customer messages or create durable orders as a side effect.

A monitor is not a substitute for application metrics. A synthetic check tells you whether a selected path works from selected locations and intervals. It does not explain every internal failure or represent all users. Application telemetry gives more detail about actual traffic, while a synthetic check can reveal a broken path when there is no customer traffic. Alert on a monitor’s failure signal and ensure the notification reaches an owned channel. The console can offer a default policy for synthetic monitors; API-created monitors require an alerting policy configured for their check metric.

### Cross-project visibility
A Cloud Monitoring metrics scope defines which projects’ time series a scoping project can chart and monitor. By default, a project’s scope includes only itself. A central operations project can be configured to include production projects, allowing shared dashboards and alert policies to use those metrics. The scoping project stores its dashboards, alerting policies, uptime checks, synthetic monitors, services, and monitoring groups. A metrics scope provides visibility. It does not grant IAM access to the underlying project resources, and it does not merge project identities or ownership.

Plan the scope around operating responsibility. A central team may own shared service health, while application teams keep project-specific dashboards. Verify that the central project has permission to view metrics from each monitored project. A dashboard with a blank chart can indicate a missing scope, missing permission, incorrect resource filter, or absent telemetry. Check these causes separately rather than assuming that a blank chart means the service is idle.

### Comparison

| Signal or tool | Best question answered | Main limitation |
|---|---|---|
| Built-in metric | Is the Google Cloud resource behaving as expected? | Does not explain application-specific steps |
| User-defined metric | Is a domain or application measure changing? | Poor labels can create excessive time series |
| Log-based metric | How often does a matching log event occur? | Depends on the event being logged and routed |
| Uptime check | Can a simple endpoint be reached? | Exercises a narrow request path |
| Synthetic monitor | Does a scripted user workflow work? | Requires safe test behavior and owned alerting |

## How it works in practice

The distributor instruments request count, response class, and latency. It uses bounded labels: `environment`, `region`, and `response_class`. The customer or order identifier remains in a structured log field, not a metric label. The team adds its three production projects to an operations project’s metrics scope, then builds a dashboard with request rate, error ratio, and a latency percentile. It verifies each chart by filtering one known project and comparing a short time window with the service’s request logs.

Next, the team creates a synthetic monitor for a test endpoint. The script checks that the landing page responds, authenticates with a dedicated test identity, submits a non-persistent validation request, and verifies the expected status. A notification channel is attached to an alert policy. The team deliberately causes a controlled test failure in a staging environment to ensure the monitor records failure and the on-call channel receives the notification. It records test frequency, origin limitations, and owner in the runbook.

To reduce metric waste, an operator opens Metrics Management and reviews ingestion volume, usage in queries, dashboards, and alert policies, along with cardinality. The operator does not blindly exclude every metric lacking a dashboard. A metric may support an alert, a service-level objective, or an investigation that occurs infrequently. For a candidate metric, the owner identifies its source, use, and effect of removal. Then the team updates instrumentation or an exclusion rule in a controlled change and checks that required alerts still have data.

:::warning Common pitfalls
- **Adding request identifiers as metric labels.** Put event-level identifiers in logs or traces and keep labels bounded.
- **Treating a missing series as zero.** Check collection, permissions, filters, and time range before drawing that conclusion.
- **Using only synthetic checks.** Pair external path tests with internal service and application telemetry.
- **Creating a metric for every log message.** Derive a metric only from a stable event with an operational use.
- **Assuming a metrics scope grants access.** Configure IAM separately and verify visibility from the scoping project.
:::

:::exam-lens Exam focus
- Match a monitoring question to built-in metrics, custom metrics, log-based metrics, or synthetic checks.
- Recognize how labels and resource dimensions affect time-series cardinality.
- Explain what a metrics scope centralizes and what it does not change.
- Choose an alert signal that represents an observable service condition and has an owner.
:::

```oca-lab
{
  "id": "gcd-l-029-cardinality-branch",
  "type": "branch",
  "title": "Reduce metric cardinality safely",
  "prompt": "Choose the safest evidence-led operational response.",
  "start": "first",
  "nodes": {
    "first": {
      "prompt": "Ingestion doubled after customer_id was added to a latency metric, while structured logs already retain that identifier. What should the team change first?",
      "choices": [
        {
          "label": "Replace customer_id with bounded operational dimensions and retain request detail in controlled logs.",
          "next": "second",
          "verdict": "best",
          "outcome": "Metric schema corrected",
          "explain": "This removes the unbounded series source while preserving the latency signal and event-level investigation path."
        },
        {
          "label": "Exclude the entire latency metric from Monitoring.",
          "verdict": "avoid",
          "outcome": "Useful latency evidence lost",
          "explain": "The evidence points to one unsafe label. Dropping the metric removes an important trend and alert input."
        }
      ]
    },
    "second": {
      "prompt": "Instrumentation is updated. What evidence should close the change?",
      "choices": [
        {
          "label": "Check only a quiet development hour and declare the reduction complete.",
          "verdict": "avoid",
          "outcome": "Peak behavior remains unknown",
          "explain": "Low volume cannot show whether bounded dimensions behave at production scale or whether alerts still have data."
        },
        {
          "label": "Check series volume during peak load and verify dashboards, alerts, and log-based investigation still work.",
          "verdict": "best",
          "outcome": "Cost and coverage checked",
          "explain": "Representative traffic tests cardinality reduction and confirms the service remains observable."
        }
      ]
    }
  }
}
```

:::predict Monitoring ingestion doubled after a metric gained a customer_id label; dashboards and alert policies show no use of that label, while structured request logs retain customer IDs. Should the team exclude the whole metric to control cost?
No. The unbounded label is the cause, and removing the whole metric would discard its useful latency signal. Change instrumentation to retain bounded dimensions such as region and response class, move customer-level investigation to controlled logs, then verify series count and alert behavior over peak traffic. A general traffic increase is a competing explanation, but the timing and cardinality evidence identify the schema change. Review consumers before any exclusion.
:::

## Summary

- Start from the operational question and choose a signal that can answer it.
- Use built-in metrics for platform behavior and instrumentation for application behavior.
- Keep metric labels bounded to control cardinality and protect sensitive data.
- Synthetic checks test a customer path, while internal telemetry explains live workload behavior.
- A metrics scope centralizes visibility across projects but does not replace IAM.
