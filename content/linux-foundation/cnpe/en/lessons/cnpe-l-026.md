---
id: cnpe-l-026
exam: cnpe
objective_ids:
- cnpe-4.1
lang: en
title: Turn service indicators into actionable alerts
summary: Design alert rules that identify user impact and route evidence to responders.
origin: ai-draft
sources:
- url: https://prometheus.io/docs/prometheus/latest/configuration/alerting_rules/
  title: Alerting rules (Prometheus)
  checked: '2026-12-13'
  expect:
  - alerting rules allow you to define alert conditions
- url: https://kubernetes.io/docs/tasks/debug/debug-application/debug-running-pod/
  title: Debug Running Pods (Kubernetes)
  checked: '2026-12-13'
  expect:
  - Debug Running Pods
- url: https://kubernetes.io/docs/concepts/cluster-administration/observability/
  title: Observability
  checked: '2026-12-13'
  expect:
  - Observability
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
A regional payments platform wakes its on-call engineer for every short CPU spike, but a sustained rise in failed checkout requests generated no notification. The platform group needs alerts that represent service impact, include enough diagnostic context, and route to the team that owns the affected service. The immediate task is to correct the signal and notification path without hiding real failures behind a long delay.
:::

## What you need to know

### Alert on symptoms with a clear owner

An alert rule evaluates an expression. In Prometheus, a rule becomes active for label sets where the expression returns vector elements. A `for` duration can require the condition to remain active before the alert fires. This can filter brief fluctuations, but it also adds detection delay. Choose a delay based on the service objective and expected noise, not by copying a generic duration.

User-visible symptoms are usually stronger paging signals than low-level resource changes. A rising server error ratio or a sustained latency objective breach communicates impact. CPU pressure may explain a symptom, but by itself it does not establish that users are affected. Resource alerts remain useful when they predict exhaustion or require action, such as persistent memory pressure threatening workload availability. Separate pages that need immediate human response from lower-priority notifications that belong in a ticket or dashboard.

A good alert has a stable name, severity, service and owner labels, and annotations that explain the condition and provide a runbook link. Keep labels bounded and consistent. Do not place changing diagnostic text in labels, because labels define alert identity and can create new alert instances. Use annotations for human-readable details. Route based on labels that the notification system understands, and test that the owning team receives a sample notification.

### Detection, grouping, and delivery are distinct

The rule evaluator detects a condition. An alerting component can group related alerts, inhibit lower-value notifications when a higher-level incident is active, and deliver messages to receivers. These are separate stages. A correct expression does not guarantee delivery if routing labels do not match or the receiver is unavailable. Monitor the rule evaluator, alert delivery, and notification receiver as production dependencies.

Grouping can prevent a burst of one alert per replica from overwhelming responders. Group by meaningful dimensions such as service and cluster, while retaining enough labels to locate affected instances. Inhibition can suppress derivative alerts when a broader outage already explains them. It must not conceal independent failures. Silence is a time-bounded operational action for planned work or known noise, not a way to repair a bad rule. Record the reason and expiry.

### Use duration and thresholds with context

A threshold is a decision boundary, not a universal truth. A latency of 800 ms may be acceptable for one asynchronous workflow and severe for a synchronous checkout. Define the indicator against the service objective and traffic pattern. A rate window smooths individual events, but longer windows react more slowly. A `for` clause adds another persistence requirement. Consider total detection time as expression window plus pending duration plus notification delivery.

Missing telemetry needs an explicit policy. If a target disappears, a query over application metrics may return no series rather than a value of zero. An alert based only on an error ratio can therefore fail to fire when scraping stops. Add an independent availability condition and alert on absent expected targets where appropriate. Avoid interpreting absent as healthy. Check labels and service discovery so that a renamed target does not create a blind spot.

### Compare alert types

| Alert basis | Example use | Strength | Risk to control |
|---|---|---|---|
| User symptom | Error ratio exceeds service budget | Closely tied to impact | Ensure enough traffic for stable ratio |
| Resource saturation | Memory pressure persists | Can warn before failure | Avoid paging on harmless short spikes |
| Target availability | Expected scrape target is missing | Detects monitoring gaps | Keep expected target inventory accurate |
| Diagnostic condition | Restart count increased | Helps triage a known pattern | Often needs context before paging |

## How it works in practice

A simple rule can detect a sustained increase in the 5xx ratio. The expression assumes the application exposes request counters with consistent labels. In production, validate the query against real series, including zero traffic and missing targets, before enabling paging.

```yaml
groups:
- name: checkout-service
  rules:
  - alert: CheckoutHighServerErrorRatio
    expr: |
      sum by (cluster, service) (rate(http_server_requests_total{service="checkout",status=~"5.."}[5m]))
      /
      sum by (cluster, service) (rate(http_server_requests_total{service="checkout"}[5m])) > 0.02
    for: 10m
    labels:
      severity: page
      team: payments
    annotations:
      summary: Checkout server error ratio remains above the alert threshold
      description: Check service health, recent rollout, and downstream spans.
      runbook: https://runbooks.example.invalid/checkout-errors
```

This is an illustrative rule, not a universal threshold. Protect against a zero denominator with query logic suitable for the metric model, and add a separate target availability rule. Confirm that the `team` label matches the routing configuration. Validate rule syntax with the Prometheus tooling used by the deployment, review it in version control, and check its active state after reload. Then send a controlled test notification through the configured receiver.

During an incident, open the alert and note its labels and firing time. Compare the service error ratio with traffic volume and latency. Inspect recent changes, then check Kubernetes objects for readiness failures and restarts. If the symptom suggests a downstream dependency, use a trace or structured logs to identify where time is spent. The alert should point responders to those steps, but it should not claim a root cause that the expression cannot establish.

After recovery, confirm the symptom returns below the threshold and remains stable. Review whether the notification was timely, whether several alerts represented one incident, and whether the annotations helped. If a signal was noisy, determine whether the threshold, window, labels, or service objective was wrong. Avoid simply increasing the `for` duration, since that can trade noise for delayed detection. Record a rule change and verify it through the same review path as other production configuration.

### Worked diagnostic: separate detection from notification

A checkout error-ratio rule is active in the rule evaluator, but the payments on-call received no page. The expression detected a condition; that does not prove the notification route matched or a receiver delivered it. Inspect the active alert labels, routing configuration, receiver health, and delivery record before changing the threshold or adding a longer `for` duration. Then test the full notification path with an approved sample. A separate scrape target is also absent, so preserve that as a monitoring-availability issue rather than reading a missing error series as zero failures. Add or verify an independent expected-target availability alert, and confirm the owner knows which condition is user impact and which condition is telemetry loss.

```oca-lab
{
  "id": "cnpe-l-026-alert-delivery",
  "type": "branch",
  "title": "Trace an alert from rule to responder",
  "prompt": "Identify whether the failure is detection, routing, or missing telemetry.",
  "start": "firing",
  "nodes": {
    "firing": {
      "prompt": "The rule evaluator shows a firing checkout error-ratio alert, but the on-call received no page. What should be checked next?",
      "choices": [
        {"label": "Increase the `for` duration so the alert is less likely to be noisy.", "verdict": "avoid", "outcome": "Change detection before locating delivery failure", "explain": "The rule is already firing. A longer pending period can delay detection and does not repair routing or the receiver."},
        {"label": "Compare alert labels with routing rules, inspect receiver health and delivery records, then send an approved test notification.", "next": "missing", "verdict": "best", "outcome": "Trace the delivery path", "explain": "The evidence shows detection occurred. Routing and receiver delivery are separate stages that need independent verification."}
      ]
    },
    "missing": {
      "prompt": "A separate expected metrics target is absent, so the error-ratio series is missing. How should the team interpret that absence?",
      "choices": [
        {"label": "Treat missing telemetry as a monitoring condition and verify an independent target-availability alert; do not read it as zero errors.", "verdict": "best", "outcome": "Expose the observability gap", "explain": "A missing series can mean scraping or discovery failed, not that the service has no errors. Availability needs its own condition."},
        {"label": "Close the incident because the error-ratio query no longer returns a firing series.", "verdict": "avoid", "outcome": "Mistake missing data for recovery", "explain": "No series is not evidence that the service recovered. Confirm expected target availability and user-facing health."}
      ]
    }
  },
  "trademark": "Illustrative, simulated Prometheus alert operations exercise."
}
```

:::predict The Prometheus rule shows `CheckoutHighServerErrorRatio` firing with `team=payments`, but no page arrived and the expected metrics target is absent. Did the alert expression fail, and what should be checked next?
The active rule shows detection succeeded. Check whether the routing labels match, whether the receiver is available, and whether delivery was recorded. Treat the absent target as a separate monitoring failure; do not interpret a missing error series as zero errors. Test the notification route and expected-target alert independently.
:::

:::warning Common pitfalls
- **Paging on every brief utilization spike.** Tie urgency to user impact or credible exhaustion risk.
- **Using a long pending period without calculating detection delay.** Include query windows and delivery time.
- **Assuming a missing series means zero errors.** Alert on expected target availability separately.
- **Putting dynamic text in labels.** Keep alert identity stable and place details in annotations.
- **Testing only the expression.** Verify routing, receiver delivery, ownership, and recovery behavior.
:::

:::exam-lens Exam focus
- Distinguish the rule condition from notification routing and delivery.
- Choose persistence windows and thresholds with service objectives in mind.
- Identify missing telemetry as a monitoring failure condition.
- Use labels for stable routing and annotations for responder guidance.
:::

## Summary

- Alert on actionable symptoms and define a clear owner.
- Expression windows and pending durations both affect detection time.
- Grouping and inhibition reduce noise but require careful scope.
- Missing metrics need an explicit availability check.
- Test the full notification path and review the alert after incidents.
