---
id: pcdb-l-034
exam: gcp-pcdb
exam_version: Exam guide v1.2
objective_ids:
- gcp-pcdb-2.5
lang: en
title: Monitor service objectives and manage database upgrades
summary: Connect database telemetry to service objectives, alert on actionable symptoms, and stage managed upgrades
  with validation and rollback planning.
origin: ai-draft
sources:
- url: https://docs.cloud.google.com/sql/docs/postgres/monitor-instance
  title: Monitor Cloud SQL instances (Google Cloud)
  checked: '2026-12-13'
  expect:
  - The Cloud SQL System Insights dashboard helps you detect and analyze system performance problems
  - Cloud Monitoring offers predefined dashboards
- url: https://docs.cloud.google.com/sql/docs/postgres/maintenance
  title: Maintenance updates on Cloud SQL instances (Google Cloud)
  checked: '2026-12-13'
  expect:
  - database version upgrades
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
A payments company has a database service objective of 99.9% monthly availability and a p95 query latency target. During a recent database engine update, CPU utilization remained normal while connection errors rose. The service owner must establish useful monitoring and a safe upgrade process instead of relying on one green dashboard tile.
:::

:::predict After a managed upgrade, API connection errors rise while Cloud SQL CPU and successful query latency remain near baseline. What is the first evidence-based investigation path?
Compare timestamped application pool logs, connection resets, and fresh-connection results using the service identity. The evidence points first to stale session recovery when query latency and CPU remain steady. Validate bounded reconnect and transaction retry behavior before resizing the database.
:::

## What you need to know

### A service objective starts with a user outcome

A service level indicator (SLI) is a measured signal about service behavior. Availability might measure successful application requests divided by eligible requests. Latency might measure a percentile of request duration. A service level objective (SLO) is the target for that indicator over a stated window. The database's CPU metric is useful diagnostic context, but it is not automatically the application's availability SLI.

Choose signals that connect to the promise made to users. For a database-backed API, track successful transactions, request latency, connection failures, and the relevant database metrics. Monitoring only the database endpoint can miss an application pool that cannot connect. Conversely, an application error can be caused by a dependency outside the database. A good dashboard shows the service outcome and the signals that help locate a cause.

### Cloud SQL monitoring signals

Cloud SQL provides a default Cloud Monitoring dashboard for general health of primary and replica instances. The instance Overview page exposes metrics including storage use, CPU, memory, read and write operations, and network bytes. System Insights helps detect and analyze system performance problems. These views support diagnosis, but teams should add custom dashboards for indicators and dimensions that fit their architecture.

Alert policies should be actionable. A sustained rise in connection errors may call for checking maintenance events, client pools, or network paths. High CPU can indicate a sizing or workload issue, but a brief spike may not justify paging an operator. Use duration, threshold, and notification routing that match the severity. Set an alert owner and include a runbook link or first diagnostic steps. Avoid paging on every metric fluctuation.

Metric interpretation matters. Disk growth can affect capacity and, in some circumstances, maintenance eligibility. CPU and memory are capacity clues. Read operations served from disk can help explain cache behavior. Ingress and egress show traffic volume, not query correctness. Database-specific metrics can be aggregated for instances with very many databases, so understand the scope of the chart before making a per-database conclusion.

### Upgrade as a controlled change

Cloud SQL maintenance may deliver minor database version updates and operating system patches. The service can update instances to supported current versions. A planned system maintenance event is distinct from a customer-initiated major version upgrade. A major upgrade can change behavior and compatibility, so the owner should inventory extensions, drivers, SQL features, and application assumptions before scheduling it.

Stage the change. First review release notes and the supported database version policy. Reproduce the production schema and representative workload in a test instance. Validate application startup, critical queries, migration scripts, monitoring, and recovery procedures. Then schedule a production change with an owner, communication plan, success criteria, and a fallback decision. A backup is important, but rollback may require restoring to another instance and changing application traffic. State that sequence explicitly.

### Monitoring an SLO without confusing it with a resource threshold

An SLO alert should consider error budget over time, not just one raw metric crossing. If availability is below target for a short interval, an alert may need to page. A slower burn can be routed to a ticket. Latency and availability can disagree: requests may all succeed but take too long to meet the user's expectation. Keep separate indicators when they describe different outcomes.

An upgrade can cause a brief connection interruption while resource graphs look ordinary. Use event and log context alongside metrics. Correlate database operations, client error logs, and application request data on a common timeline. Capture the start of the maintenance window, first failed request, reconnection, and recovery. This evidence helps decide whether the upgrade met the service objective and whether retry behavior needs adjustment.

| View or control | Answers | Does not establish by itself |
|---|---|---|
| Cloud SQL Overview metrics | What resource usage and traffic look like | Whether users completed the intended workflow |
| Cloud Monitoring alert | Whether a configured condition persisted | Why the condition occurred |
| Application SLI dashboard | Whether requests met user-facing targets | Which database resource caused a regression |
| Maintenance and operation logs | What managed event ran or was scheduled | Whether the application recovered correctly |
| Upgrade test results | Whether selected test cases passed | That every production workload is represented |

## How it works in practice

The service owner begins with two indicators: successful checkout transactions and p95 checkout latency. The team defines the measurement window, excludes only documented test traffic, and writes down what counts as an eligible request. It then builds a dashboard with these application indicators beside Cloud SQL CPU, memory, disk, read/write operations, network traffic, and connection errors. This lets the on-call engineer see both customer impact and database context.

For alerting, the team creates a Cloud Monitoring policy for sustained connection failures and another for the user-facing availability burn rate. The first is a diagnostic page when failures persist; the second is the primary service objective alert. Each notification identifies the instance, environment, measured time range, and runbook. The operator checks whether a maintenance event or export operation overlaps the incident before changing machine size or tuning queries.

For an engine upgrade, a change ticket records the current and target versions, application owner, test data source, and maintenance window. The team restores a recent backup into a nonproduction instance, applies the proposed upgrade, and runs its migration and smoke-test suite. It compares query latency and error rates with a baseline. The team also tests the application pool's behavior during a controlled interruption. A passing database startup alone is not the acceptance test.

The production runbook sets a change window and an observation period. Before the window, the on-call engineer checks backup status, storage headroom, current error budget, and conflicting operations. During the update, dashboards show request success, latency, connection failures, and database health. Afterward, the team runs a read and a safe write check, watches traffic through the observation period, and confirms that alert conditions have cleared.

The fallback decision is based on impact, not discomfort with a changed version. If critical queries fail or service indicators breach the agreed threshold, the operator stops dependent rollout steps and follows the tested restore or traffic-switch procedure. If the database is healthy but one dashboard is noisy, the owner investigates metric scope and aggregation before rolling back. The change record includes evidence, version details, actual interruption, and follow-up actions.

```oca-lab
{
  "id": "pcdb034-slo-upgrade",
  "type": "branch",
  "title": "Investigate upgrade symptoms",
  "prompt": "API connection failures rose after an upgrade while CPU stayed near baseline. Choose the diagnostic path.",
  "start": "signals",
  "nodes": {
    "signals": {
      "prompt": "Which evidence best separates database pressure from stale client sessions?",
      "choices": [
        {
          "label": "Compare pool errors and fresh service-role connections with API success and latency.",
          "verdict": "best",
          "outcome": "Pool errors and a fresh service-role connection can distinguish stale sessions from broader database pressure when compared with API success and latency.",
          "explain": "CPU stayed near baseline, so compare connection evidence and user-path measures before assigning a capacity cause.",
          "next": "gate"
        },
        {
          "label": "Raise capacity because connection errors prove CPU saturation.",
          "verdict": "avoid",
          "outcome": "Increasing capacity does not address stale sessions and the evidence does not show CPU saturation.",
          "explain": "A connection error alone is not proof of compute pressure; use pool and fresh-connection results."
        }
      ]
    },
    "gate": {
      "prompt": "Set a measurable acceptance gate.",
      "choices": [
        {
          "label": "Add reconnect checks, a representative transaction, and a named mitigation owner to the next window.",
          "verdict": "best",
          "outcome": "The acceptance gate tests reconnect behavior and a representative transaction while naming who owns mitigation if either fails.",
          "explain": "The agreed checks make the next maintenance window measurable and actionable."
        },
        {
          "label": "Use CPU alone as the availability objective.",
          "verdict": "avoid",
          "outcome": "CPU alone cannot establish API availability or connection health.",
          "explain": "A resource metric that stayed near baseline does not replace reconnect and transaction checks."
        }
      ]
    }
  }
}
```

:::warning Common pitfalls
- **Treating CPU as the service objective.** CPU diagnoses resource pressure, while the SLO should describe a user-visible outcome.
- **Alerting on a brief spike.** Use persistence and impact to separate actionable incidents from normal variation.
- **Watching only database health.** Include application connection and request signals to detect client-side failures.
- **Assuming a minor maintenance update tests a major upgrade path.** Validate customer-initiated upgrades separately.
- **Calling a backup a rollback plan.** Test the restore and traffic redirection steps with realistic timing.
- **Ignoring metric aggregation.** Verify whether a chart represents an instance, database, or aggregated set.
:::

:::exam-lens Exam focus
- Select Cloud SQL metrics and Cloud Monitoring views for diagnosis.
- Connect application-level indicators with database resource data.
- Distinguish managed maintenance updates from planned major version upgrades.
- Choose staged validation, alerting, and fallback controls for an upgrade.
:::

## Summary

- Define an SLI and SLO in terms of user outcomes and a measurement window.
- Use Cloud SQL metrics and System Insights as diagnostic context.
- Make alerts persistent, actionable, owned, and connected to a runbook.
- Test upgrades against representative workloads and application behavior.
- Verify recovery and service indicators after the change before closing it.
