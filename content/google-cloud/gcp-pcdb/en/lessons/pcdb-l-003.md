---
id: pcdb-l-003
exam: gcp-pcdb
exam_version: Exam guide v1.2
objective_ids:
- gcp-pcdb-1.1
lang: en
title: Match capacity dimensions to performance and cost
summary: Evaluate compute, storage, and configuration choices against workload evidence
  and budget.
origin: ai-draft
sources:
- url: https://docs.cloud.google.com/spanner/docs/compute-capacity
  title: Compute capacity, nodes and processing units (Spanner)
  checked: '2026-12-13'
  expect:
  - measured in processing units (PUs) or nodes
  - 1000 PUs being equal to 1 node
- url: https://docs.cloud.google.com/sql/docs/introduction
  title: Cloud SQL overview (Google Cloud)
  checked: '2026-12-13'
  expect:
  - How much storage you provision
  - How many CPUs you select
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
A media company runs a customer subscription database and is reviewing its monthly cloud bill. Storage growth is modest, but a new recommendation feature has increased query time and CPU use during evening traffic. The database team must explain which capacity dimension is constrained and compare remedies without buying excess capacity across the board.
:::

## What you need to know

### Capacity is a set of constraints

A database can have enough disk and still be too slow. It can have spare CPU and still fail a storage limit or experience long scans. Evaluate compute, memory, storage size, storage performance, network path, and concurrency independently before deciding what to change. These dimensions interact, so the question is which constraint is binding for the important workload during the failing interval.

A capacity report should pair a symptom with evidence. Slow queries during high CPU use suggest a different investigation from slow queries with low CPU and high storage latency. A growing database nearing its allowed storage needs a growth plan even if current requests are fast. Connection saturation can arise from application pooling behavior and does not by itself prove insufficient database compute. Use query statistics and workload traces to avoid turning every complaint into a larger instance.

### Understand the product capacity unit

Capacity units have service-specific meaning. For Spanner, Google documents compute in processing units (PUs) or nodes, with 1,000 PUs equal to one node. Compute capacity provides server and storage resources to databases in the instance. The documentation says capacity below 1,000 PUs must be specified in PUs, selected in multiples of 100. At 1,000 PUs and above, capacity can be expressed in PUs or nodes. These details are specific to Spanner and must not be applied to Cloud SQL or Bigtable.

Spanner capacity is replicated across zones in its entirety, rather than divided among zones. This matters when reasoning about the logical instance setting, but cost estimation still needs applicable configuration and price rules. The compute capacity page also relates capacity to storage allotment and warns that small instances can show non-linear scaling for some workloads. Examine compute pressure, storage usage, and observed performance together.

Cloud SQL configuration pricing considers provisioned storage, CPUs, memory, location, network egress, and IP addresses. This makes a useful checklist for cost modeling, not a complete invoice formula. Use current pricing pages and the calculator with intended region, edition, availability configuration, backups, network, and usage assumptions. Do not copy a previous environment's unit cost without checking what differs.

### Connect evidence to a decision

When CPU is the constraint, options may include a suitable compute increase, query optimization, caching, batching, or moving an analytical task away from transactions. When storage growth is the constraint, evaluate retention, archival, data model changes, and allowed capacity. When latency is high but utilization is not, inspect query plans, indexes, data locality, lock waits, connection setup, and network distance. A larger machine can conceal an inefficient query and raise cost without fixing the root cause.

Compare the cost of a planned scale change with the operational cost of missed targets. The least expensive configuration is not automatically best if it cannot support the objective. The largest configuration is not automatically safest if it introduces recurring cost or hides a need to redesign a workload. A good proposal states the measured bottleneck, expected effect, how it will be measured, and the next action if it does not help.

## How it works in practice

The media database team inspects a representative evening period. CPU stays above the team's alert threshold during expensive recommendation queries, while storage remains below its planned ceiling. The team captures query latency percentiles and execution statistics, then tests two changes: reducing a repeated lookup through an application cache, and increasing database compute in staging. Both tests use the same request replay and dataset snapshot.

The team estimates the alternatives separately. For the compute option, it records current and proposed configuration, region and edition, and whether the change requires a maintenance window. For the query option, it measures cache hit ratio, freshness behavior, and application memory cost. It compares test results with the business target. If caching reduces database reads but leaves a write-heavy query family unchanged, the team does not claim that every performance issue is solved.

| Observation | Evidence | Candidate response | Validation |
|---|---|---|---|
| CPU rises with recommendation latency | Query traces show repeated lookup work | Cache stable recommendation metadata | Repeat peak replay and check freshness |
| Storage forecast approaches service limit | Monthly retained bytes trend upward | Confirm retention or increase allowed capacity | Recalculate forecast and test writes |
| Latency rises without CPU pressure | Wait and network data identify another cause | Fix the measured wait source | Compare same percentile after change |

For a Spanner proposal, the team records the chosen capacity unit and verifies permitted increments and storage guidance. For Cloud SQL, it records engine, region, machine selection, storage, and high availability choice. It does not compare the numeric size of a Spanner node to a Cloud SQL machine as if units were interchangeable. Each service needs a workload test and product-specific estimate.

The change request includes a success condition, such as meeting p95 latency during a defined load with error rate below the application target. After the change, operators compare the same metric window and query mix. If cost rises but the bottleneck remains, they revert or continue the investigation rather than treating spend as proof of capacity.

### Make the estimate reviewable

Keep the estimate with its input assumptions. Record the measured period, observed peak, proposed configuration, and pricing date. Identify which values came from telemetry and which are forecasts. A reviewer should be able to reproduce the comparison without guessing whether the estimate includes backups, egress, or a second region. If an option requires a design change, include application effort and operational ownership in the decision record. Revisit the estimate after deployment because utilization and traffic mix may differ from staging.

## Comparison

| Concern | Evidence | Example response |
|---|---|---|
| Compute saturation | CPU, concurrency, query profile | Tune query or increase compute after test |
| Storage growth | Retained bytes and growth slope | Adjust retention or plan capacity |
| Slow data access | I/O behavior, query plan, locality | Improve access path or data placement |
| Connection pressure | Pool size, wait time, active sessions | Correct client pooling and concurrency |
| Cost increase | Configuration and usage breakdown | Remove idle capacity or avoidable work |

:::warning Common pitfalls
- **Treating a capacity unit as portable across products.** Use each service's own model.
- **Scaling compute to solve every latency problem.** Verify the measured bottleneck first.
- **Comparing only storage prices.** Include compute, region, network, availability, and usage.
- **Ignoring operational effects.** Check maintenance requirements and application impact.
- **Calling a test successful because CPU fell.** Confirm user-facing latency and error objectives.
:::

:::exam-lens Exam focus
- Distinguish compute, storage, and workload bottlenecks.
- Apply product-specific capacity units and documented constraints.
- Compare scaling with query or workload optimization.
- Include regional configuration and usage factors in a cost estimate.
:::

:::predict Evening query time and CPU rose after a recommendation feature shipped, while storage growth stayed modest. Which evidence should guide the capacity recommendation?
Compare query plans and query-family latency with CPU, memory, storage latency, and concurrency during evening traffic. If CPU is binding, evaluate compute and query optimization; do not scale storage without evidence.
:::

## Summary

- Diagnose the constrained resource from correlated evidence.
- Use service-specific capacity units and limits.
- Test targeted remedies against the same workload and objective.
- Model cost from intended configuration and observed usage.
