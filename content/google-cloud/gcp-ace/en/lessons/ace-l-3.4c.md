---
id: ace-l-3.4c
exam: gcp-ace
exam_version: "exam guide current on 2026-11-22 (PDF carries no date)"
objective_ids: [ace-3.4]
lang: en
title: "Alerting, incidents, uptime checks and application diagnostics"
summary: "Create alert policies and notification channels, use uptime checks, SLO thinking and error, trace and profiling tools to find faults."
origin: ai-draft
sources:
  - url: https://cloud.google.com/monitoring/alerts
    title: "Alerting overview (Google Cloud)"
    checked: 2026-11-23
    expect: ["alerting polic"]
  - url: https://cloud.google.com/monitoring/uptime-checks
    title: "Uptime checks (Google Cloud)"
    checked: 2026-11-23
    expect: ["uptime check"]
  - url: https://cloud.google.com/error-reporting/docs
    title: "Error Reporting (Google Cloud)"
    checked: 2026-11-23
    expect: ["error reporting"]
  - url: https://cloud.google.com/trace/docs/overview
    title: "Cloud Trace overview (Google Cloud)"
    checked: 2026-11-23
    expect: ["trace"]
review:
  expert: { by: "", date: "" }
  second: { by: "", date: "" }
status: draft
---

:::brief Operational scenario
Last month the checkout service was slow for two hours before anyone noticed. The alert that existed fired on CPU, which was normal throughout. You are asked to alert on what users feel, notify the on-call engineer, avoid waking people for blips and give developers the tools to find the slow code.
:::

## Alert policies, uptime checks and diagnostics

### Alert policies

An **alerting policy** watches a condition and opens an **incident** when it holds true. A policy has one or more **conditions**, **notification channels** and optional documentation that tells the responder what to do. Condition types:

| Type | Triggers when |
|---|---|
| Metric threshold | A metric is above or below a value for a duration |
| Metric absence | No data arrives for a duration |
| Forecast | A metric is predicted to cross a threshold |
| Log match | A matching log entry appears |
| Uptime check failure | Probes from several locations fail |
| PromQL | A PromQL expression is true |

The **duration** (how long the condition must hold) prevents noise from blips. Use a rolling window and a percentile for latency, such as the 95th percentile of request latency above 1.5 seconds for 5 minutes. **Notification channels** include email, SMS, mobile push, Slack, Pub/Sub, webhooks and PagerDuty. Policies can combine conditions with AND and OR, and can use **snooze** to silence planned maintenance.

### Alerting design

Alert on **symptoms**: errors users see and latency, rather than on every cause. CPU at 90 percent may be fine. High error rates and slow responses are never fine. A **service level objective (SLO)** states a target, such as 99.9 percent of requests succeed over 30 days. Cloud Monitoring supports SLO monitoring with **burn rate** alerts that fire when the error budget is being consumed too fast. Write documentation in each policy with the dashboard link and first diagnostic steps, so the responder acts on the alert.

### Uptime checks

An **uptime check** sends requests to a public endpoint from several regions on an interval. It can validate status codes, response content and TLS certificate expiry. **Private uptime checks** reach internal resources using a service directory and a VPC. A failing check from more than one location suggests a real outage rather than a probe problem.

### Application diagnostics

| Tool | Answers |
|---|---|
| **Error Reporting** | Groups exceptions and stack traces, counts, first and last seen, and notifies on new errors |
| **Cloud Trace** | Where time goes in one request across services (spans and latency) |
| **Cloud Profiler** | Which functions use CPU and memory in production, with low overhead |
| **Logs and Cloud Code** | Inspect running code through logs and IDE tooling, since Cloud Debugger is no longer available |
| **Gemini Cloud Assist** | Natural-language help to investigate issues and explain logs and errors |

Trace works with OpenTelemetry instrumentation. Cloud Run, App Engine and GKE with proper libraries emit traces. Sampling keeps cost down.

## Turn noisy signals into actionable incidents

Create a notification channel and an alert policy for checkout latency. First the channel:

```bash
gcloud beta monitoring channels create --display-name="On-call email" \
  --type=email --channel-labels=email_address=oncall@retail.example
gcloud beta monitoring channels list --format="table(displayName,name)"
```

Then the policy from a file. This alerts when the 95th percentile of Cloud Run request latency exceeds 1500 ms for five minutes:

```yaml
displayName: "checkout p95 latency high"
combiner: OR
conditions:
- displayName: "p95 latency over 1.5 s"
  conditionThreshold:
    filter: 'resource.type="cloud_run_revision" AND resource.labels.service_name="checkout" AND metric.type="run.googleapis.com/request_latencies"'
    aggregations:
    - alignmentPeriod: 60s
      perSeriesAligner: ALIGN_PERCENTILE_95
    comparison: COMPARISON_GT
    thresholdValue: 1500
    duration: 300s
notificationChannels:
- projects/ecom-web-prod-4821/notificationChannels/1234567890
documentation:
  content: "Open the checkout dashboard. Compare revisions. Roll back with gcloud run services update-traffic."
  mimeType: text/markdown
```

```bash
gcloud alpha monitoring policies create --policy-from-file=checkout-latency.yaml
```

Create an uptime check for the public site and an alert that fires when it fails from two locations:

```bash
gcloud monitoring uptime create shop-homepage --resource-type=uptime-url \
  --resource-labels=host=shop.retail.example,project_id=ecom-web-prod-4821 \
  --protocol=https --path=/healthz --period=1 --regions=europe,usa-oregon,asia-pacific
```

Use Error Reporting to see a new exception group after a release. It appears automatically for logs that contain stack traces from supported languages. In Cloud Trace, open the trace list, filter by latency over 1 second, open one trace and read the span waterfall. If a `GET /inventory` span takes 1.4 seconds while others take milliseconds, the inventory call is the cause. Enable the profiler in a service to see a flame graph:

```bash
pip install google-cloud-profiler
# in application start-up code: googlecloudprofiler.start(service="checkout", service_version="1.5.0")
```

### From alert to resolution

1. The alert fires and the responder opens the linked dashboard.
2. Compare revisions or versions to see if the change correlates with a release.
3. Roll back if yes (lesson 3.1c). Investigate with trace and logs.
4. Resolve, and record the cause and a prevention action.
5. Tune the policy if it was noisy or late.

### Noise, ownership and review

An alert policy is a promise that someone will act. Give every policy an owner, a severity and a runbook link, and review the list each quarter. Delete policies that never fire usefully, raise durations on policies that fire and self-resolve, and add policies for incidents that happened without an alert. Count pages per on-call shift, since more than a few per shift for the same cause indicates a design problem rather than an alerting problem.

Use **multiple conditions** to cut false positives: for example, page only if the error rate is above 2 percent AND request volume is above a floor, so a quiet night with three requests and one error does not wake anyone. Use **notification rate limits** to avoid message storms, and **alert grouping** so that related incidents are one thread. During planned work, create a snooze for the affected policies instead of disabling them, so that the policies come back by themselves.

For internal services without public URLs, a private uptime check or a synthetic monitor run from a Cloud Run job can test the user path, including login and checkout. Synthetic checks catch failures that component metrics miss, such as a broken payment redirect. Keep the checks small, use test accounts, and alert only after two consecutive failures from different locations.

## Operational gotchas to watch for

- **Alerting only on infrastructure metrics.** Users do not feel CPU. Alert on errors and latency.
- **No duration.** One slow request pages someone at night.
- **No documentation in the policy.** The responder starts from zero.
- **Using averages for latency.** Percentiles show slow tails.
- **One notification channel with one person.** Use rotations and a second channel.
- **Alerting on everything.** Noise trains people to ignore alerts.

:::warning Alert on symptoms, not noisy transient blips
Configure alerting policies with a meaningful **duration window** (for example, 5 minutes sustained error rate above 2%) so a single dropped health probe at 03:00 never wakes the on-call engineer. Attach a concise **documentation block** linking straight to the runbook and relevant dashboard.
:::

:::predict An external marketing site returns HTTP `503` for users in Europe while internal VM CPU metrics stay flat at 5%. Which Cloud Monitoring tool catches this immediately from the outside?
Configure a **Cloud Monitoring Uptime Check** probing the public HTTPS endpoint from multiple global regions and tie an alert policy directly to uptime check failures.
:::

Review alert fatigue monthly: track which alert policies fired without requiring human action and tune thresholds, duration windows, or notification channels accordingly.

Test every new notification channel end to end with a controlled synthetic alert before closing the setup ticket so critical paging reaches the active on-call engineer immediately.

:::exam-lens What the exam tests
- Create an alert policy with the right condition, duration and channel.
- Choose uptime checks, log-match alerts or metric alerts from the symptom.
- Use Error Reporting, Trace and Profiler for the right diagnostic question.
- Explain SLOs and error budget burn alerts at a basic level.
- Silence planned maintenance with snoozes.
:::
