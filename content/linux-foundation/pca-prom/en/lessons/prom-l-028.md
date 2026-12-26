---
id: prom-l-028
exam: pca-prom
exam_version: Current PCA outline on Linux Foundation certification page, checked 2026-12-13. Version number not
  stated.
objective_ids:
- pca-prom-alerting-basics
lang: en
title: Choose alerts that lead to useful action
summary: Decide when to alert, what condition to measure, and how to make a notification actionable without creating
  avoidable noise.
origin: ai-draft
sources:
- url: https://prometheus.io/docs/practices/alerting/
  title: Alerting (Prometheus)
  checked: 2026-12-13
  expect:
  - alert on symptoms
  - user-visible errors
  - Allow for slack in alerting
- url: https://prometheus.io/docs/prometheus/latest/configuration/alerting_rules/
  title: Alerting rules (Prometheus)
  checked: 2026-12-13
  expect:
  - pending state
  - keep_firing_for
  - annotations
- url: https://prometheus.io/docs/alerting/latest/alertmanager/
  title: Alertmanager (Prometheus)
  checked: 2026-12-13
  expect:
  - deduplicating
  - grouping
  - routing
  - silencing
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
A regional online retailer has a weekly review of monitoring pages. The team finds that a disk-usage alert fires during routine batch processing, while customers have reported slow checkout without a corresponding page. The operations lead asks you to redesign the alerts around user impact and clear responder actions.
:::

## What you need to know

### Alert on a condition that needs a response

An alert should represent a condition whose persistence or severity warrants a human or automated response. A graph is useful for exploration, but a page should tell the responder that a decision or action is needed. A metric threshold is only a signal. It becomes a useful alert when the threshold, time window, affected service, and response path reflect an operational concern.

Start with the symptom that matters to users or service owners. For checkout, examples may include a higher fraction of failed requests or sustained latency above a service target. A low-level cause, such as CPU usage, can help diagnose that symptom but may not independently prove customer impact. Alerting on symptoms makes the alert more stable when implementation details change. Cause-oriented alerts still have a role when they identify a failure that requires immediate intervention, such as a critical dependency becoming unavailable. Use them with a clear response purpose.

### Choose signal, scope, and persistence

A useful rule has three questions answered. What signal represents the condition? Which service, region, or tenant does it affect? How long must it remain true before notification is warranted? Prometheus evaluates the expression at rule evaluation times. If an expression returns a vector element, that element is active for its label set. An optional `for` duration keeps it pending until the condition has remained active across the configured interval. This filters short-lived spikes. It also delays notification, so the duration should match the tolerated response time.

A rule without `for` becomes active on its first evaluation. That can suit an immediate, unambiguous failure, but it can also produce noisy pages for transient conditions. `keep_firing_for` can keep an alert firing for a configured duration after the condition stops matching. This can reduce flapping or avoid a false resolution during a brief data gap. It is not a substitute for understanding missing telemetry. A disappearing series can mean a target is down, a label changed, or instrumentation stopped. Pair service alerts with target-health monitoring where appropriate.

Labels determine alert identity and routing context. Keep labels bounded and useful, such as service, cluster, region, and severity. A label that changes every request or carries an unbounded identifier can create excessive distinct time series and alert instances. Annotations provide descriptive information. Use them for a human-readable summary, details, and a runbook link. Template values such as `$labels.instance` and `$value` can insert context from the alert instance. Avoid putting a volatile value into a label when it belongs in an annotation.

### Make notifications actionable

The responder should be able to answer: what is affected, what evidence triggered the alert, how urgent is it, and what first step is safe? A useful summary identifies the service and symptom. A description can include the observed value, relevant labels, and a runbook. Do not write an annotation that claims a cause unless the rule actually measures that cause. A high error ratio says errors are above the measured baseline; it does not prove a database is the cause.

Alertmanager adds notification grouping, rate control, silences, and alert dependencies. This is separate from deciding whether a rule should exist. Good rules reduce noise at the source. Good notification policy then combines related events and delivers them to the right responders. Neither stage replaces a dashboard, log search, or incident procedure. Dashboards help investigate patterns; alerts interrupt people when a response is required.

### Calibrate thresholds from service behavior

A threshold should have a reason. Use an agreed service objective, a documented operational limit, or observed failure behavior. A static threshold may be appropriate for a hard capacity limit. A proportion or rate can be more useful when traffic volume changes. Evaluate the rule against normal peaks and known incidents before routing it as a page. If a batch job predictably raises disk use, consider whether the threshold should represent remaining time to exhaustion or an actual service risk, not merely a percentage that is regularly crossed.

| Design choice | Useful when | Risk to check |
|---|---|---|
| User-facing symptom | The service impact is measurable | Delayed detection if the symptom is slow to emerge |
| Cause or component health | The failure itself needs immediate action | Many low-impact component alerts |
| `for` duration | Brief spikes should not page | A real incident may wait too long |
| `keep_firing_for` | Short gaps cause alert flapping | A resolved condition may remain firing by design |
| Labels | Routing and grouping need stable dimensions | High-cardinality or changing values split identity |
| Annotations | Responders need explanatory context | Stale or unsupported claims mislead response |

## How it works in practice

Suppose the service exposes counters `checkout_requests_total` and `checkout_errors_total`, both labeled by `service` and `region`. A rule can evaluate the recent error ratio. The exact window and threshold must be selected from the service's agreed response target and traffic characteristics, not copied blindly from an example.

```yaml
groups:
  - name: checkout
    rules:
      - alert: CheckoutErrorRatioHigh
        expr: |
          sum by (service, region) (rate(checkout_errors_total[5m]))
          /
          sum by (service, region) (rate(checkout_requests_total[5m]))
          > 0.03
        for: 10m
        labels:
          severity: page
        annotations:
          summary: "Checkout error ratio is high in {{ $labels.region }}"
          description: "Service {{ $labels.service }} has an error ratio above its target. Current value: {{ $value }}. Check the checkout runbook."
```

This example illustrates expression shape, not a universal service threshold. Verify that the counters use compatible labels and that the denominator is nonzero for the traffic patterns in scope. Validate the rule file with `promtool check rules`. Then use representative time series or a staging environment to inspect the expression result, label set, and pending-to-firing transition. Confirm the alert appears in Prometheus with the intended service and region labels. Finally, test the Alertmanager route to the intended receiver and review the delivered text as an on-call person would see it.

Use a maintenance window to observe expected behavior before enabling a page. Compare the alert with a dashboard view during ordinary peaks, deploys, and a known test condition. If the rule fires too often, first determine whether the signal, threshold, scope, or persistence is wrong. Do not merely silence the alert indefinitely. If it misses user impact, check whether the expression matches the service objective and whether missing data is being misread as healthy data. Record the owner and runbook so the next team can maintain the rule when service behavior changes.

## Worked incident: evidence before action

Disk usage crossed 85 percent during four scheduled batches and recovered each time without exhaustion. Checkout complaints began Tuesday; the regional error ratio stayed above its service target for 12 minutes and confirmation latency rose. Some responders want to page earlier on disk percentage; others say checkout is the meaningful symptom. A third claims latency proves database failure. Comparing metric history with batch timing shows the disk condition is predictable in this observed window. It remains a capacity signal, with investigation tied to remaining headroom. Error ratio and latency support user impact but do not identify its cause. The team proposes a sustained error-ratio rule with service and region labels, a duration tied to response needs, and an annotation that states measured symptoms. The rule is tested against ordinary peaks and a controlled scenario before routing. An owner and review date keep the threshold current. Responders receive a reason to act while retaining uncertainty about root cause.

:::predict Disk usage crosses 85 percent during four scheduled batches and recovers; checkout errors exceed the service target for 12 minutes with higher latency. Which condition has stronger evidence for a user-impact page?
Investigate checkout first. Sustained errors above the user-facing target and higher latency support an immediate response. Review disk headroom and the batch growth trend separately to decide whether capacity work is due before the next batch.
:::

:::warning Common pitfalls
- **Paging on every metric movement:** connect the condition to a response decision, then use an appropriate persistence interval.
- **Alerting only on infrastructure causes:** include service symptoms so the team can detect impact even when the cause is uncertain.
- **Using a threshold without a service reason:** derive it from a target or operational limit and validate it against normal behavior.
- **Putting volatile values in labels:** keep identity dimensions stable and place changing detail in annotations.
- **Treating missing data as zero or healthy by assumption:** inspect target health and series behavior explicitly.
- **Leaving a noisy rule silenced indefinitely:** fix the rule or route, and use only bounded, documented silences for temporary work.
:::

:::exam-lens Exam focus
- Decide whether a condition merits interruption or belongs on a dashboard.
- Distinguish a user-visible symptom from a possible underlying cause.
- Explain how `for` affects pending and firing states, and how `keep_firing_for` affects resolution.
- Choose useful labels for identity and routing, and annotations for descriptive context.
- Recognize that Alertmanager adds notification behavior after Prometheus evaluates a rule.
:::

## Summary

- Alert on conditions that warrant a response and identify the affected service clearly.
- Prefer measurable user or service symptoms when they best represent impact.
- Use persistence to filter transients while accounting for the delay it introduces.
- Keep alert labels stable and bounded; put explanatory details in annotations.
- Validate rules against normal operations and test notification delivery before paging.
- Treat dashboards, rules, and notification routing as complementary tools.
