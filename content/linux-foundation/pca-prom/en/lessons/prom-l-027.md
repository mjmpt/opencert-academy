---
id: prom-l-027
exam: pca-prom
exam_version: Current PCA outline on Linux Foundation certification page, checked 2026-12-13. Version number not
  stated.
objective_ids:
- pca-prom-alerting-alertmanager
lang: en
title: Route and control notifications with Alertmanager
summary: Use grouping, routing, inhibition, silences, and receivers to deliver actionable Prometheus notifications
  during incidents.
origin: ai-draft
sources:
- url: https://prometheus.io/docs/alerting/latest/alertmanager/
  title: Alertmanager (Prometheus)
  checked: 2026-12-13
  expect:
  - deduplicating, grouping, and routing
  - Grouping categorizes alerts of similar nature into a single notification
  - inhibition
  - silences
  - point Prometheus to a list of all Alertmanagers
- url: https://prometheus.io/docs/alerting/latest/configuration/
  title: Alertmanager configuration (Prometheus)
  checked: 2026-12-13
  expect:
  - route
  - group_by
  - receiver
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
A regional payment platform opens an incident after a network change cuts database access for several application nodes. Prometheus produces one alert per affected node, and the on-call engineer receives dozens of near-identical pages. You need to make the notification useful while preserving the affected instance details for investigation.
:::

## What you need to know

### Alertmanager is the notification layer

Prometheus evaluates alerting rules and sends alert state to Alertmanager. Alertmanager handles the notification workflow: it groups related alerts, routes them to receivers, and applies silences or inhibition rules. A receiver is a named destination configuration, such as an email integration or an incident-management integration. The rule decides what condition is active. Alertmanager decides how and where notifications about that condition are delivered.

This split matters during an incident. Changing a PromQL expression changes detection. Changing a route changes the notification path. Changing a silence temporarily suppresses matching notifications. Keep these responsibilities distinct when troubleshooting. If an alert is absent from Prometheus, an Alertmanager route cannot create it. If an alert is visible in Prometheus but no message arrives, inspect delivery configuration and Alertmanager state.

### Routes select destinations and policy

Alertmanager configuration has a route tree. The top-level route is the root policy, and child routes can match alert labels and select a receiver or more specific notification behavior. For example, a child route can send `severity="page"` to an urgent receiver while a broader route sends informational alerts to a ticket queue. Matchers should use stable labels that the rule actually attaches to alerts. A route that matches a misspelled or absent label will not behave as intended.

Routes can also define grouping labels and timing behavior. Grouping by `cluster` and `alertname` commonly condenses many instances of the same incident into one notification per cluster, while the notification still represents the individual alerts in the group. Grouping too broadly hides useful separation. Grouping by an unstable per-instance label creates many messages and defeats aggregation. Choose labels based on the unit of response: a database outage may need one page per service and cluster, while distinct customer-facing services might need separate groups.

### Grouping is different from deduplication

Grouping collects alerts with similar labels into one notification. Deduplication prevents repeat notifications when the alert group has not materially changed, subject to the configured timing and state. Neither feature deletes the underlying alert. The notification should summarize the incident and retain enough member information to identify affected targets. An operator can then open Prometheus or an observability view to inspect each alert label set.

### Inhibition expresses dependency

Inhibition suppresses notifications for one set of alerts when another alert is firing and their configured labels match. A useful example is a cluster-unreachable alert suppressing individual host and service alerts for that same cluster. The underlying alerts remain meaningful and visible; inhibition avoids paging on symptoms when a higher-level cause already explains them. Configure equality labels carefully. If the source and target alerts do not share the labels used to relate them, suppression will not apply. If the relation is too broad, a failure in one cluster could silence symptoms in another.

### A silence is a time-bounded operational action

A silence mutes notifications for alerts matching its matchers during a chosen interval. It is appropriate for an approved maintenance window or a known noisy condition being repaired. A silence does not change the Prometheus rule and does not resolve an alert. Use precise matchers, an expiration time, and an operational comment that identifies the change or ticket. Review active silences during handover so a temporary action does not become an unnoticed blind spot. Prefer a narrow service or instance matcher to a broad `severity` matcher unless the full scope is intended.

### High availability needs direct fan-out

Alertmanager can run as a cluster. Prometheus should be configured with the addresses of all Alertmanager instances rather than a load balancer between Prometheus and the cluster. Each instance receives alerts independently, while silences and notification state are replicated among peers. This design helps preserve notification availability if one Alertmanager is unavailable. It does not remove the need to monitor delivery integrations, configuration validity, or peer health.

| Mechanism | What it changes | Typical operational use |
|---|---|---|
| Grouping | Combines related alerts in a notification | Reduce repeated pages during one shared outage |
| Routing | Selects receiver and route policy | Send page-level alerts to on-call, warnings to a queue |
| Inhibition | Suppresses notifications based on another firing alert | Mute dependent symptoms during a cluster outage |
| Silence | Mutes matcher-selected alerts for a time interval | Planned maintenance or a tracked temporary exception |
| Deduplication | Avoids repeated delivery of an unchanged group | Limit duplicate messages while a condition persists |

## How it works in practice

A team has a `cluster` label on its alerts and wants to group by cluster and alert name. Urgent pages go to the on-call receiver. A root receiver handles anything that does not match the urgent child route.

```yaml
global:
  resolve_timeout: 5m

route:
  receiver: platform-ticket
  group_by: [cluster, alertname]
  group_wait: 30s
  group_interval: 5m
  repeat_interval: 4h
  routes:
    - matchers:
        - severity="page"
      receiver: platform-oncall
      continue: false

receivers:
  - name: platform-ticket
    email_configs:
      - to: platform-queue@example.invalid
  - name: platform-oncall
    email_configs:
      - to: oncall@example.invalid
```

Treat the example as a routing shape, not a complete production mail setup. In a real deployment, configure delivery credentials through the supported secret mechanism, validate the file, and test to a controlled destination. First inspect the incoming alert labels. Confirm that `severity` is exactly `page`, and that `cluster` is present. Then validate the config with the installed Alertmanager tooling before reload. Use a test alert in a non-production environment to confirm the intended receiver and grouping behavior.

For the database outage, the responders can add an inhibition rule relating `ClusterUnavailable` to dependent alerts by the shared `cluster` label. They can create a silence for the planned maintenance label set and give it an end time. After the change, inspect the Alerts page and active silences. Verify that the source alert still fires, the intended dependent notifications are suppressed, and unrelated clusters still page. During a real outage, inspect both the Prometheus alert state and Alertmanager's grouped notification state. This locates whether the failure lies in detection, routing, suppression, or external delivery.

## Worked incident: evidence before action

Eighteen DatabaseConnectionFailed alerts arrive from three nodes in west, alongside a ClusterUnreachable alert. East has one database alert and no cluster alert. Responders suggest grouping by alert name, suppressing all database alerts, or applying a broad silence. Grouping by name alone could combine clusters; a global silence would hide east. Inspection shows west alerts share cluster=west and retain distinct instance labels. The route groups by cluster and alert name, preserving member details. A narrow inhibition relates the west source and dependent symptoms through the shared cluster label. The source remains visible and east remains independent. A planned maintenance silence, if needed, uses narrow matchers, a ticket, and an expiry. The operator separately verifies Prometheus alert state and delivery. The result is one useful west notification with node detail and a separate east notification. This lowers repeated pages while retaining evidence needed for diagnosis.

:::predict Eighteen node alerts share cluster=west with a firing cluster-unreachable alert; one separate database alert is in cluster=east without a cluster alert. Should a global silence suppress all database alerts?
No. The west cluster condition cannot explain the east database alert. Limit inhibition to dependent alerts whose cluster label matches the firing parent, and investigate the east alert separately.
:::

```oca-lab
{
  "id": "pca-prom-027-decision-branch",
  "type": "branch",
  "title": "Limit inhibition to the affected cluster",
  "start": "triage",
  "nodes": {
    "triage": {
      "prompt": "Eighteen node alerts share cluster=west with a firing cluster-unreachable alert; one separate database alert is in cluster=east without a cluster alert. Should a global silence suppress all database alerts?",
      "choices": [
        {
          "label": "Silence every database notification.",
          "verdict": "avoid",
          "outcome": "The unrelated east failure disappears from the notification stream.",
          "explain": "A broad silence ignores the cluster boundary."
        },
        {
          "label": "Match dependent alerts to the firing parent by cluster.",
          "verdict": "best",
          "outcome": "Only matching west notifications are suppressed.",
          "explain": "The east database has no matching parent alert and needs its own response.",
          "next": "resolution"
        }
      ]
    },
    "resolution": {
      "prompt": "West recovers. One node alert is still firing after the parent clears. What should the test verify?",
      "choices": [
        {
          "label": "Check that the remaining node alert becomes eligible for routing again.",
          "verdict": "best",
          "outcome": "The child alert can reach the responsible team.",
          "explain": "Inhibition depends on a matching firing source. Group timing still affects delivery."
        },
        {
          "label": "Mark the node recovered because the cluster alert cleared.",
          "verdict": "avoid",
          "outcome": "A continuing node failure is overlooked.",
          "explain": "The parent clearing removes the inhibition condition. It does not resolve an independent child alert."
        }
      ]
    }
  }
}
```

:::warning Common pitfalls
- **Grouping on every instance label:** this produces a separate group per target. Group on incident-relevant dimensions, then retain instance labels in the grouped alert details.
- **Treating a silence as a fix:** the alert condition continues. Track the work, set an expiry, and confirm the alert clears after remediation.
- **Using inhibition as deletion:** inhibition affects notifications only. Keep the underlying signal available for diagnosis.
- **Matching labels that are not present:** check actual alert labels from Prometheus before writing route or inhibition matchers.
- **Putting a load balancer in front of clustered Alertmanagers:** configure Prometheus with every Alertmanager address so each receives alerts.
- **Making the default route overly broad:** start with a safe default destination, then add narrow child routes and test which one matches.
:::

:::exam-lens Exam focus
- Separate Prometheus rule evaluation from Alertmanager notification handling.
- Select grouping labels that collapse incident noise while preserving diagnostic detail.
- Distinguish a time-bounded silence from dependency-based inhibition.
- Read a route tree and determine which receiver handles a labeled alert.
- Recognize the direct list-of-instances pattern for Prometheus and highly available Alertmanager deployments.
:::

## Summary

- Prometheus creates alert states; Alertmanager controls notification processing.
- Routes use alert labels to select receivers and related policy.
- Grouping combines alerts into useful notifications without removing their members.
- Inhibition suppresses dependent notifications while a source alert is active.
- Silences mute selected notifications for a defined interval and require operational follow-up.
- Configure Prometheus with all Alertmanager peers in a high-availability setup.
