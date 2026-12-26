---
id: pcdb-l-029
exam: gcp-pcdb
exam_version: Exam guide v1.2
objective_ids:
- gcp-pcdb-2.4
lang: en
title: Scale Cloud SQL reads without hiding the bottleneck
summary: Diagnose a read-heavy Cloud SQL workload, use query evidence, and decide when a read replica or a better
  query is appropriate.
origin: ai-draft
sources:
- url: https://docs.cloud.google.com/sql/docs/postgres/using-query-insights
  title: Use query insights to improve query performance (Google Cloud)
  checked: '2026-12-13'
  expect:
  - Query insights helps you detect, diagnose, and prevent query performance problems
- url: https://docs.cloud.google.com/sql/docs/postgres/replication
  title: About replication in Cloud SQL for PostgreSQL (Google Cloud)
  checked: '2026-12-13'
  expect:
  - You use a read replica to offload work from a Cloud SQL instance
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
A regional ticketing company sees slow dashboard loads after a marketing campaign. The primary Cloud SQL for PostgreSQL instance has high CPU, while the application team reports that most requests are read-only reports. The database administrator must determine whether the cause is query shape, insufficient compute, or read demand that can safely move elsewhere.
:::

## What you need to know

### Find the expensive work first

Scaling is a capacity decision, not a substitute for diagnosis. Start with the affected time window, the service's latency objective, and the database signals that changed. A rise in CPU with stable storage use can indicate more database work, but CPU alone does not identify which statements consume it. A sudden increase in connections can also increase scheduling and memory pressure. Check whether a release changed a query, whether the workload mix shifted, and whether the same query became slower as data grew.

Query Insights for Cloud SQL helps identify, diagnose, and prevent query performance problems. Use it to compare query activity over the incident window and locate statements associated with high load or latency. Then examine the statement and its application context. An aggregate may scan a large range; an endpoint may request columns it never uses; a dashboard may issue the same lookup repeatedly. These causes call for different changes. A replica will not fix a poorly selective query that continues to saturate the primary.

### Choose the scale boundary

Cloud SQL read replicas are separate instances that can serve read traffic copied from a source instance. They can offload eligible reads, leaving more source capacity for writes and other work. They add another database instance to operate and pay for. A replica also has its own sizing needs. A replica that cannot keep up with incoming changes or query traffic can show poor performance, so verify its resource use and replication state rather than treating it as unlimited capacity.

A replica is useful when the application can tolerate replicated data and can direct suitable read-only work to it. It is not a general write scale-out mechanism. Writes still go to the primary in this design, and the replica may not reflect the latest primary commit at the moment a read occurs. Applications that require read-after-write behavior should continue reading from the primary for that path or use a design that explicitly handles freshness.

Increasing the primary's compute can help when the primary is constrained and the workload needs shared access to current data. It does not reduce wasted query work. Query optimization can reduce load without adding database capacity, but changes need validation against representative data and plans. Often the practical response combines query fixes with carefully bounded scaling.

### Treat cost as a measured outcome

A lower average CPU percentage is not itself a cost saving if it required an extra replica that stays provisioned all month. Compare the cost of the chosen capacity with the value of meeting the latency objective. Observe peak and off-peak patterns, and ask whether capacity is continuously needed or only during a known event. A bounded instance size change, scheduled application behavior, or query correction can have different operational costs even if each improves a dashboard.

Do not infer that a replica automatically lowers total spend. It can reduce contention on the primary and improve read latency, but it introduces additional provisioned resources and replication work. Similarly, a larger primary may be the simplest answer when availability of fresh data matters more than distributing reads. The decision should include the source, replica, network path, and operator time.

### Compare the remedies

| Signal or requirement | First action to evaluate | Main tradeoff |
|---|---|---|
| One query dominates load | Inspect its plan and access pattern | A query change needs correctness and regression checks |
| Many independent reads slow the primary | Route eligible reads to a read replica | Additional instance cost and replica freshness handling |
| Reads and writes both need more headroom | Evaluate primary capacity and query efficiency | More compute may help, but does not remove inefficient work |
| Reads require the latest committed data | Keep that read path on the primary | Less opportunity to offload that request |

## How it works in practice

The administrator first correlates application latency with database metrics for the same interval. In Query Insights, they identify a report query whose calls rose sharply after the campaign. They compare its normalized statement pattern with the prior day and review the application endpoint that issues it. The team finds that a filter was removed in a recent release, causing the report to read a much broader set of rows. They restore a selective filter and test the revised query with representative data before deployment.

After the query fix, the team measures again. CPU remains high during the evening reporting window, and Query Insights shows several independent read patterns rather than one dominant query. Those reports do not need to include a user's immediately committed update. The team evaluates a read replica for those paths and records which endpoints are safe to route there. The application uses a separate connection configuration for those reads. Writes and read-after-write operations remain on the primary.

A change record can make the decision reproducible:

```text
Window: weekday campaign peak
Objective: p95 dashboard read latency under the service target
Evidence: Query Insights patterns, primary CPU, replica lag and replica CPU
Change: route named reports to replica after query correction
Guardrail: preserve primary reads for read-after-write endpoints
Rollback: restore report connection target to primary
Review: compare latency, errors, lag and total database cost
```

The team deploys during a monitored window, compares latency and errors with the baseline, and confirms that the replica handles the report load. It checks lag during the busiest period because the reports are allowed to be slightly behind but not arbitrarily stale. If lag exceeds the application's agreed limit, the route is disabled while the team investigates write volume, replica capacity, or query behavior. The team does not add replicas simply because the primary CPU graph is high.

This method separates diagnosis from capacity change. Query evidence identifies what consumes resources. Application semantics determine which reads may move. Monitoring then tests whether the capacity arrangement meets the target. Repeating the measurement after each material change avoids confusing improvement from a query release with improvement from added compute.

```oca-lab
{
  "id": "gcp-pcdb-2-4-replica-read-routing",
  "type": "branch",
  "title": "Route only suitable Cloud SQL reads",
  "prompt": "Resolve query evidence before distributing read traffic.",
  "start": "first",
  "nodes": {
    "first": {
      "prompt": "Campaign traffic raises primary CPU. Query Insights shows a report lost a selective filter after release. Other reports tolerate slight staleness. What first?",
      "choices": [
        {
          "label": "Route all SELECT statements to a replica immediately and leave the broad query unchanged.",
          "verdict": "avoid",
          "outcome": "The expensive work is copied elsewhere",
          "explain": "A replica does not correct a broad query and cannot safely serve every freshness-sensitive read."
        },
        {
          "label": "Restore and test the selective filter, then measure remaining load before deciding whether eligible reports need a replica.",
          "verdict": "best",
          "outcome": "The known query regression is addressed",
          "explain": "The release-linked filter removal is direct evidence of wasted work and gives a baseline for remaining capacity.",
          "next": "second"
        }
      ]
    },
    "second": {
      "prompt": "After the fix, named reports still load the primary and do not require read-after-write freshness. What routing plan fits?",
      "choices": [
        {
          "label": "Route only those reports to a sized replica, keep writes and freshness-sensitive reads on primary, and monitor lag, latency, and cost.",
          "verdict": "best",
          "outcome": "Read offload follows application semantics",
          "explain": "Explicit tolerance for replication delay supports named routing while preserving current reads where required."
        },
        {
          "label": "Send writes and every read to the replica, using lower primary CPU as the only success measure.",
          "verdict": "avoid",
          "outcome": "Freshness and total cost are hidden",
          "explain": "A read replica is not a write scale-out path. Primary CPU omits replica lag, user latency, and added cost."
        }
      ]
    }
  }
}
```

:::warning Common pitfalls
- **Adding a replica before identifying the workload.** The same expensive query can consume replica resources too. Use query-level evidence first.
- **Sending every SELECT to a replica.** Some reads depend on a recent write. Classify requests by freshness requirements.
- **Assuming replica capacity matches the primary.** Check the replica's own CPU, memory pressure, and replication behavior under realistic load.
- **Treating a lower CPU chart as proof of lower cost.** Include the extra provisioned instance and operational overhead in the comparison.
- **Scaling compute while leaving a broad query unchanged.** The larger instance may delay another incident without fixing the query pattern.
:::

:::predict After a campaign, Cloud SQL CPU is high. Query Insights shows one report query lost a selective filter, while other independent reports are slow and can tolerate slightly stale results. What sequence should the administrator use to relieve pressure without masking the query defect?
Restore and validate the selective filter first, then measure the remaining workload. If independent reports still pressure the primary and their freshness tolerance is explicit, evaluate routing those named reads to a read replica. Keep writes and read-after-write paths on the primary and monitor replica lag, latency, and cost. A replica alone would copy the inefficient query workload and leave the defect unresolved.
:::

:::exam-lens Exam focus
- Use query evidence to distinguish a statement problem from a general capacity shortage.
- Select a read replica when read traffic can be separated and its freshness is acceptable.
- Keep writes and freshness-sensitive reads on the source in a read-replica design.
- Compare improved latency with the cost and operational work of added capacity.
:::

## Summary

- Diagnose database work before selecting a scaling action.
- Query Insights helps locate performance problems by query pattern and time window.
- Cloud SQL read replicas can offload eligible reads, not write traffic.
- Replica reads require an application decision about acceptable freshness.
- Evaluate the source and replica together for performance and cost.
