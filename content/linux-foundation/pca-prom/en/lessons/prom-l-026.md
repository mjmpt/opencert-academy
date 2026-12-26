---
id: prom-l-026
exam: pca-prom
objective_ids:
- pca-prom-alerting-rules
lang: en
title: Writing and validating Prometheus alerting rules
summary: Define alert conditions as PromQL rules, understand pending and firing states, add useful labels and annotations,
  and validate rules before loading them into Prometheus.
origin: ai-draft
sources:
- url: https://prometheus.io/docs/prometheus/latest/configuration/alerting_rules/
  title: Alerting rules (Prometheus)
  checked: 2026-12-13
  expect:
  - active during each evaluation
  - pending state
  - alerting rules are good at figuring what is broken right now
- url: https://prometheus.io/docs/prometheus/latest/configuration/recording_rules/
  title: Defining recording rules (Prometheus)
  checked: 2026-12-13
  expect:
  - promtool check rules
  - rule_files field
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
A payment platform has occasional five-second bursts of server errors during routine deployments. Each burst creates an alert and wakes an engineer, although the customer impact is negligible. The operations lead asks for a rule that detects a sustained error fraction, identifies the affected service, and gives responders a useful starting point without encoding a notification policy in the rule itself.
:::

## What you need to know

### An alerting rule evaluates a PromQL condition

Prometheus alerting rules are configured in rule files and evaluated at regular intervals. An alert rule has a name, an expression, optional duration and labels or annotations. When the expression returns one or more vector elements, each element’s label set defines an active alert instance. If the expression returns no element for a label set at an evaluation, that alert instance is no longer active unless a configured firing retention interval applies.

The expression should represent an actionable condition. A raw threshold may be a useful starting point, but it does not explain impact by itself. A proportion of failed requests, a sustained saturation signal, or a target unavailable for a meaningful interval is often more operationally useful than a noisy instantaneous value. Pick a threshold based on service objectives and measured behavior. The Prometheus syntax can evaluate a condition; it cannot decide the organization’s acceptable risk or who must respond.

### Pending and firing states

optional `for` clause causes Prometheus to wait requires an expression result to remain active for a specified duration before the alert is considered firing. Until that duration completes, the alert is pending. With no `for` clause, an active alert can become firing on its first evaluation. A longer duration filters brief excursions but delays response. Choose it based on the time-to-impact and the signal’s normal variability, not as a substitute for fixing a noisy metric.

The optional `keep_firing_for` clause continues firing for a duration after the expression stops matching. It can reduce flapping or avoid a false resolution during a temporary data gap. It changes alert lifecycle behavior, so teams should understand how it affects recovery visibility. Neither option means “send a notification every X minutes.” Prometheus rule evaluation determines alert state. Alertmanager handles notification routing and related behavior.

An alerting rule can add labels that classify the alert, such as severity or team. Rule labels can overwrite conflicting labels on the input series. Annotations are descriptive fields, often used for a summary, a runbook link, or a sentence containing the affected labels and current value. Keep labels stable and bounded because they identify and group alert instances. Put changing explanatory text in annotations rather than creating a new label value for every sample.

### Rule groups and loading

Alerting rules belong to rule groups, like recording rules. Prometheus evaluates rules in a group sequentially at a regular interval, and rules in that group share an evaluation time. Group labels can add or overwrite labels before results are stored; labels specified on a rule take precedence on collision. A group can be loaded by referencing its file through `rule_files` in the main Prometheus configuration.

A syntactically valid rule is not automatically a good alert. Validation catches malformed YAML and PromQL parse problems, but it does not establish that the metric is present, the threshold is useful, or responders can act. Test the expression against real time series, inspect its output labels, and review whether it fires for expected cases. Validate rule files with `promtool check rules` before deploying them.

| Mechanism | Purpose | Example use |
|---|---|---|
| Alerting rule | Creates pending or firing alert instances from an expression | Sustained error fraction above a service threshold |
| Recording rule | Precomputes an expression into a new time series | Repeatedly used service-level rate calculation |
| Alertmanager | Handles notification routing, grouping, silencing, and related delivery behavior | Send a firing alert to the owning on-call route |

### Make each alert useful to a responder

Name alerts consistently so their purpose is clear in the Alerts view and downstream notifications. Include labels that support ownership and routing, but do not add every source label by default. A `team` or `severity` label can support operational policy when it is controlled. An annotation should explain what happened and where to look. A runbook reference is useful only if it resolves to an accessible, maintained procedure.

The Prometheus Alerts tab shows active alerts and their label sets. Prometheus also stores synthetic `ALERTS` series for pending and firing states. These are useful for inspecting rule behavior. They are not a replacement for the external notification layer. An alert that is firing in Prometheus may still fail to reach the right person if Alertmanager or its routing configuration is wrong.

## How it works in practice

Assume the payment service exports `http_requests_total` with `service` and `code` labels. The team wants an alert when 5xx requests exceed two percent of total requests for ten minutes. The exact metric names and threshold must be checked against the application and its service objective. A representative rule is:

```yaml
groups:
  - name: payment-service
    interval: 30s
    rules:
      - alert: PaymentHighServerErrorRatio
        expr: |
          sum by (service) (rate(http_requests_total{service="payments", code=~"5.."}[5m]))
          /
          sum by (service) (rate(http_requests_total{service="payments"}[5m])) > 0.02
        for: 10m
        labels:
          severity: page
          team: payments
        annotations:
          summary: "Payment server error ratio is high"
          description: "{{ $labels.service }} has a sustained server error ratio above 2 percent. Check the service dashboard and deployment history."
```

The `for` interval is evaluated across rule evaluations. The five-minute rate window smooths individual counter increments, while the ten-minute pending period requires sustained matching results. These durations are independent choices. If the denominator has no traffic, the expression may return no meaningful ratio; the team adds a separate traffic or availability signal if zero traffic itself is an incident.

The engineer tests the expression in the expression browser and examines the output labels. Since both sides aggregate by `service`, the division matches the intended service series. The service label remains available for the annotation. The team verifies the expression during normal traffic and an incident window, including low-volume periods. It also checks that the `code` label actually uses values such as `500`, not a different field or class.

The rule file is checked before rollout:

```sh
promtool check rules payment.rules.yml
```

A successful syntax check means the file parsed. It does not prove the alert will ever fire or that its threshold matches the service objective. The team stages the change, reviews the Prometheus Alerts page after reload, and confirms the rule appears and enters pending only when the condition is true. They inspect `ALERTS{alertname="PaymentHighServerErrorRatio"}` to confirm the lifecycle state where needed.

Prometheus then sends alert state information to Alertmanager, which owns notification grouping and delivery. The platform team tests the full route with a controlled non-production condition. The operational change record notes the chosen threshold, the `for` period, expected owner, and runbook. This makes later tuning evidence-based: if alerts occur without impact, responders can compare the actual signal and customer effect before changing the condition.

## Worked incident: evidence before action

A proposed payment alert follows two 20-second crossings of a 3 percent error ratio during deployment. Synthetics remained healthy. In a separate interval, one region stayed above 3 percent for 18 minutes and synthetics repeatedly failed. Competing interpretations are that the threshold is too low, every crossing deserves a page, or aggregation hides scope. The operator checks numerator and denominator labels and evaluates the expression by service and region. The short bursts belong on a dashboard; the sustained regional symptom merits a rule with persistence matched to the response target. The team validates syntax with promtool check rules and inspects representative evaluation and pending-to-firing timing before loading it. Labels retain region and service; annotations describe evidence and link a runbook without claiming a cause. Alertmanager handles receivers separately. This preserves a meaningful signal without paging on every transient or suppressing all errors. The service owner reviews the threshold against ordinary peaks and controlled scenarios.

:::predict Two 20-second crossings of a 3 percent error ratio had healthy synthetics; a separate region stayed above 3 percent for 18 minutes with repeated synthetic failures. Should the rule page on each crossing without a persistence period?
No. Requiring persistence can filter the two brief spikes. Test the rule against the sustained regional failure as well. Choose a duration that still leaves enough time to respond within the service objective.
:::

```oca-lab
{
  "id": "pca-prom-026-decision-branch",
  "type": "branch",
  "title": "Test the alert persistence window",
  "start": "triage",
  "nodes": {
    "triage": {
      "prompt": "Two 20-second crossings of a 3 percent error ratio had healthy synthetics; a separate region stayed above 3 percent for 18 minutes with repeated synthetic failures. Should the rule page on each crossing without a persistence period?",
      "choices": [
        {
          "label": "Replay both spikes and the sustained regional failure with a pending interval.",
          "verdict": "best",
          "outcome": "The test distinguishes short crossings from sustained failures.",
          "explain": "The alert should give the team time to respond while avoiding repeated pages on brief spikes.",
          "next": "resolution"
        },
        {
          "label": "Page on every threshold crossing in any region.",
          "verdict": "avoid",
          "outcome": "Both brief crossings cause pages.",
          "explain": "The short crossings ended with successful synthetic checks and no sustained symptoms."
        }
      ]
    },
    "resolution": {
      "prompt": "A proposed rule uses a 30-minute pending interval. An 18-minute incident would end before the rule fires. What would you test next?",
      "choices": [
        {
          "label": "Try a shorter interval and verify the firing time against the response objective.",
          "verdict": "best",
          "outcome": "The test measures detection delay for the sustained failure.",
          "explain": "Evaluate the interval alongside the query window and rule evaluation frequency."
        },
        {
          "label": "Keep 30 minutes because neither brief spike triggers a page.",
          "verdict": "avoid",
          "outcome": "The regional incident is also missed.",
          "explain": "A quiet pager does not establish that the rule detects the failure it was designed for."
        }
      ]
    }
  }
}
```

:::warning Common pitfalls
- **Alerting on an instantaneous spike without considering duration.** Use `for` when the operational requirement calls for a sustained condition.
- **Assuming `for` controls notification frequency.** It controls when an alert transitions from pending to firing; notification delivery belongs to Alertmanager.
- **Using mismatched aggregations in a ratio.** Align label sets on numerator and denominator, then inspect the resulting series.
- **Treating a successful `promtool` check as semantic validation.** Test the expression against actual metrics and expected incidents.
- **Adding volatile labels.** Labels define alert instances and can fragment routing or grouping. Keep descriptive changing text in annotations.
- **Assuming Prometheus sends the page itself.** Configure and test Alertmanager as the notification component.
:::

:::exam-lens Exam focus
- Identify the role of the alert expression, `for`, labels, and annotations.
- Distinguish pending from firing and explain how a cleared expression affects state.
- Select a sustained condition that reflects operational impact rather than a brief fluctuation.
- Validate rule syntax with `promtool check rules` and separately test expression behavior.
- Separate Prometheus rule evaluation from Alertmanager notification handling.
:::

## Summary

- Alerting rules turn PromQL vector results into alert instances associated with label sets.
- `for` delays firing until a condition remains active; `keep_firing_for` can retain firing state after it clears.
- Labels classify alerts, while annotations provide responder-facing context.
- Syntax validation is necessary but does not prove that the rule is actionable.
- Prometheus evaluates alert state; Alertmanager handles notification behavior.
