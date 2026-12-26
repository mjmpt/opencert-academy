---
id: pcdb-l-012
exam: gcp-pcdb
exam_version: Exam guide v1.2
objective_ids:
- gcp-pcdb-1.3
lang: en
title: Control database sessions and audit activity
summary: Bound application concurrency with connection pools and select audit evidence that answers operational
  and compliance questions.
origin: ai-draft
sources:
- url: https://docs.cloud.google.com/sql/docs/mysql/manage-connections
  title: Manage database connections (Google Cloud)
  checked: '2026-12-13'
  expect:
  - Connection Pooling
- url: https://docs.cloud.google.com/sql/docs/mysql/audit-logging
  title: Cloud SQL audit logging (Google Cloud)
  checked: '2026-12-13'
  expect:
  - Cloud Audit Logs
- url: https://docs.cloud.google.com/logging/docs/audit
  title: Cloud Audit Logs overview (Google Cloud)
  checked: '2026-12-13'
  expect:
  - Data Access audit logs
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
A subscription service moves its API to a container platform and sees periodic connection failures during traffic bursts. Database CPU remains moderate, but session counts rise sharply as replicas scale out. A separate audit request asks which identity changed instance settings and which application actions can be traced to database activity.
:::

## What you need to know

### Why session count needs a design

Opening a database connection consumes resources and adds setup work. Applications that create a new connection for every request can overload a database during bursts, even when individual queries are small. A connection pool reuses established connections and places a bound on how many sessions an application process can hold. It can reduce connection churn, but it does not make queries cheaper or eliminate database capacity limits.

Set pool limits in relation to the full deployment, not one process in isolation. If a service has 20 replicas and each process can open 30 sessions, the aggregate ceiling can reach 600 sessions before accounting for workers, scheduled jobs, or administrators. Autoscaling may multiply that ceiling. Estimate the maximum across every client and leave operational headroom. Then monitor database connection metrics and application pool wait time to see whether the estimate matches actual demand.

A pool can be managed inside the application driver or by a separate pooling layer. The best fit depends on engine support, transaction behavior, failover requirements, and where the pool runs. Confirm how a pool handles idle connections, timeouts, transactions, and reconnection. A session held across a long idle transaction can block work even if the application has a numeric cap. Use workload tests that include peak concurrency and failure recovery.

### Interpret audit records by question

Cloud Audit Logs records Google Cloud administrative and access activity according to the service's logging behavior and configuration. Admin Activity logs capture administrative operations. Data Access logs can record data access activity, but are generally disabled by default for most services and may require explicit enablement. The exact events available depend on the service and operation. Check the Cloud SQL audit logging documentation for supported database audit requirements; do not assume that a general cloud audit entry contains every SQL statement or row-level change.

Audit evidence should answer a specific question. To determine who changed instance configuration, inspect administrative audit activity and its principal and timestamp. To investigate database statements, use the supported database audit capabilities and their documented event coverage. Application request logs can associate a user request with a service operation, but they are not a substitute for database audit records. Combine sources carefully and align timestamps without copying credentials or sensitive query values into broad logs.

Logging has cost, retention, access, and privacy implications. Enable only the categories and detail needed for the requirement, set retention consistent with policy, and restrict who can read the logs. Test the query or alert that an auditor will use before the incident. A log category that is not enabled cannot be reconstructed retroactively. A record that is retained but inaccessible to the response team is also not a useful control.

### Pooling and audit are complementary controls

Connection management protects database capacity and improves application behavior under concurrency. Audit logging supports investigation and accountability. Neither grants application access. IAM and database grants decide who may connect and what operations they can perform. These mechanisms should be designed together because connection pooling can make many end-user actions appear through a smaller number of database sessions. If user-level attribution matters, preserve a safe application request identity or use a supported database identity model that maintains the needed distinction.

| Need | Appropriate mechanism | Evidence to inspect |
|---|---|---|
| Limit concurrent sessions per app process | Driver or service connection pool | Pool size, wait time, active sessions |
| Identify cloud control-plane changes | Cloud Audit Logs Admin Activity | Principal, method, resource, timestamp |
| Record supported data access events | Enabled Data Access or service audit capability | Event coverage, principal, retention |
| Trace a customer request | Application logs and correlation IDs | Request ID, service identity, time window |

## How it works in practice

The API team models the maximum connection budget before changing replica limits. It estimates peak replicas multiplied by pool size, then adds worker and administrative sessions. The database team checks that this aggregate is within the service's practical capacity and runs a load test. During the test, operators watch database connection metrics, query latency, and pool wait time. If wait time rises while database capacity remains available, they investigate application pool sizing or transaction duration. If the database is saturated, increasing every pool would amplify the problem.

For an audit request, the cloud administrator identifies whether the question concerns configuration changes, database statements, or application requests. They verify the relevant log category is enabled, query a narrow time range, and confirm the principal and resource. The response includes only the evidence needed for the finding. The team records any logging gap and changes the configuration prospectively, rather than claiming that an unavailable event can be recovered.

A practical review sequence is:

1. Inventory clients, replicas, workers, and scheduled jobs.
2. Calculate the aggregate session ceiling and reserve capacity for administration.
3. Set bounded pools and finite connection and transaction timeouts.
4. Load test bursts and database failover behavior.
5. Identify audit questions and map each to a supported event source.
6. Enable needed logging, restrict log access, and set retention.
7. Validate queries and alerts using a controlled change or test event.

When a burst causes failures, compare application error times with session metrics and pool wait times. If sessions approach the calculated ceiling, determine whether replicas grew faster than expected or a code path leaks connections. If pool waits rise with a low database session count, the client pool may be too small or transactions may be held open. Change one bounded parameter at a time and observe its effect. Avoid an immediate large pool increase because it can transfer the bottleneck to the database.

:::predict The order service opens 140 database sessions during a short traffic burst although request volume rises only 20 percent; connection logs show repeated short-lived clients and the database reaches its connection ceiling. Which change should the team investigate first, and what evidence would distinguish connection churn from slow queries?

Investigate application-side connection reuse and pool sizing first. Correlate session creation and close rates with request counts, pool metrics, and query duration. The mismatch between 140 sessions and a 20 percent request rise supports connection churn, while slow queries require latency and execution evidence. Set bounded pool limits and test peak behavior before rollout.
:::

```oca-lab
{
  "id": "pcdb-012-pool-triage",
  "type": "branch",
  "title": "Triage a connection surge",
  "start": "pcdb012-a",
  "nodes": {
    "pcdb012-a": {
      "prompt": "Order API reports elevated DB connection count. Requests rose 20 percent, but logs show 140 new sessions per minute and median query time is unchanged. What is the first diagnostic action?",
      "choices": [
        {
          "label": "Increase the database connection ceiling immediately",
          "verdict": "avoid",
          "outcome": "Order API reports elevated DB connection count. Requests rose 20 percent, but logs show 140 new sessions per minute and median query time is unchanged. What is the first diagnostic action?: record the selected diagnostic and evidence in the change or incident record.",
          "explain": "A higher ceiling can postpone saturation without correcting excess session creation. Preserve current evidence and inspect pool reuse before changing capacity."
        },
        {
          "label": "Compare session creation and close rates with application pool metrics",
          "verdict": "best",
          "outcome": "Order API reports elevated DB connection count. Requests rose 20 percent, but logs show 140 new sessions per minute and median query time is unchanged. What is the first diagnostic action?: record the selected diagnostic and evidence in the change or incident record.",
          "explain": "The unchanged query time and disproportionate session churn point to client connection lifecycle. Check pool reuse and bounded limits, then trace one request through the pool.",
          "next": "pcdb012-b"
        }
      ]
    },
    "pcdb012-b": {
      "prompt": "Choose the next controlled test",
      "choices": [
        {
          "label": "Set bounded reuse in staging and compare session rate at the same request load",
          "verdict": "best",
          "outcome": "Choose the next controlled test: record the selected diagnostic and evidence in the change or incident record.",
          "explain": "Holding request load steady isolates the pool change. Compare open sessions, creation rate, latency, and errors before proposing production settings."
        },
        {
          "label": "Rewrite the slowest SQL statement first",
          "verdict": "avoid",
          "outcome": "Choose the next controlled test: record the selected diagnostic and evidence in the change or incident record.",
          "explain": "The provided median query time is unchanged and no query regression is shown. Query tuning may be useful later, but it does not explain the jump in session creation."
        }
      ]
    }
  }
}
```

:::warning Common pitfalls
- **Sizing each pool without multiplying by replicas.** Calculate the aggregate ceiling across all clients.
- **Increasing pool limits to fix every timeout.** Determine whether the wait is in the app pool or database first.
- **Assuming admin logs show SQL statements.** Match the investigation question to the documented event source.
- **Expecting disabled logs to appear later.** Enable required categories before the audit period.
- **Logging secrets for correlation.** Use request IDs and principal metadata without credentials.
:::

:::exam-lens Exam focus
- Explain how bounded pooling reduces connection churn while preserving capacity limits.
- Calculate aggregate session demand across scaling application instances.
- Distinguish administrative audit records from database data access events.
- Plan logging configuration, access, retention, and evidence validation.
:::

## Summary

- Connection pools reuse sessions and need an aggregate capacity budget.
- Autoscaling can multiply per-process pool limits quickly.
- Audit evidence depends on the event type and logging configuration.
- Admin Activity and Data Access logs answer different questions.
- Validate logs and pool behavior before relying on them during an incident.
