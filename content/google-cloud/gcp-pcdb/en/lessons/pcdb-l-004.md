---
id: pcdb-l-004
exam: gcp-pcdb
exam_version: Exam guide v1.2
objective_ids:
- gcp-pcdb-1.1
lang: en
title: Validate a capacity plan with representative tests
summary: Use controlled workload tests and operating signals to confirm capacity assumptions.
origin: ai-draft
sources:
- url: https://docs.cloud.google.com/bigtable/docs/overview
  title: Bigtable overview (Google Cloud)
  checked: '2026-12-13'
  expect:
  - Cluster resizing without downtime
  - continuously monitor cluster CPU capacity
- url: https://docs.cloud.google.com/spanner/docs/compute-capacity
  title: Compute capacity, nodes and processing units (Google Cloud)
  checked: '2026-12-13'
  expect:
  - non-linear scaling and performance issues
  - limited compute resources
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
A public-sector permit portal expects a threefold traffic increase when a new application period opens. A previous load test used synthetic records and one request type, so it did not reproduce the mix of searches, submissions, and status checks seen in production. The service owner needs evidence that the planned database configuration meets the agreed response targets and that operators can detect a capacity shortfall.
:::

## What you need to know

### A useful test represents production behavior

A capacity test should represent important query families, data size, key or tenant distribution, concurrency, and burst pattern. It should include both ordinary activity and the expected peak. A test that sends the correct number of requests but repeats one cached key may produce misleading results. A small dataset can also hide scans or working-set pressure that emerge only at production scale.

Use sanitized or generated data with realistic distributions. Preserve skew where one tenant or key is much more active than others. Include writes and reads in the expected ratio, along with background jobs and reporting if they overlap with user traffic. Record the test environment's database configuration, region, client location, software version, and cache state. If the test differs from production in an important way, state the limitation rather than presenting the result as equivalent.

### Define pass criteria before running

Agree on measurable criteria in advance. These can include latency percentiles for important operations, minimum sustained throughput, error rate, completion time for a batch, and acceptable resource utilization. Ensure the application team defines the response target at the user boundary. A database-only timing may not include connection establishment, application processing, or network travel.

Run long enough to reach a stable state and observe delayed effects. Some workloads warm caches, trigger compaction or maintenance, or accumulate queues over time. A short burst might prove that the first minute works, but not that the system can sustain the expected hour. Avoid test behavior that risks production or triggers uncontrolled spending. Use an isolated environment and a change approval for any test against shared systems.

### Observe causes as well as outcomes

Collect database metrics and application traces together. Useful evidence includes latency distribution, errors, request and transaction rates, CPU, memory, storage capacity and throughput, connections, queue depth, and relevant query statistics. Product dashboards expose only part of the picture. Correlate timestamps and use the same time zone. A high latency graph without a corresponding request mix or resource view is difficult to interpret.

A capacity plan needs an operational signal before users report failure. Choose alerts based on sustained conditions or clear exhaustion signals, not every brief fluctuation. Document the scale trigger, person or team who responds, and the change path. Where a service offers autoscaling, know its measured signal, permitted range, and potential delay. Bigtable documentation describes autoscaling based on continuously monitoring cluster CPU capacity and adjusting node count. It also notes that cluster resizing under load typically takes time to balance performance. Validate this behavior in the selected setup instead of assuming instantaneous reaction.

### Interpret test limitations carefully

Tests measure a chosen workload and environment. They do not prove all future workloads will fit. State the tested envelope: data size, request mix, concurrency, duration, and expected growth. Compare results with production observations after launch and revise the model. If the production distribution changes, a previously passing test may no longer be relevant.

Do not infer that a service will scale linearly. Spanner documentation warns that instances below 1,000 PUs have limited compute resources and can experience non-linear scaling or intermittent latency increases for some workloads. That specific caution should inform tests of small Spanner instances. It is not a universal rule for every database. Likewise, a successful Bigtable cluster resize does not establish that a relational workload can use the same scaling method.

## How it works in practice

The permit team prepares a staging database with generated records matching current row counts and a projected growth case. The load script replays three operation families: address search, new permit submission, and status polling. Test users are spread across realistic tenants, with a small number of high-volume jurisdictions retained in the mix. The test begins at normal traffic, rises to forecast peak, holds there, and then returns to baseline.

Before execution, the database engineer writes the acceptance record:

| Measure | Pass condition | Capture point |
|---|---|---|
| Search response | p95 within the approved target | Client trace and database query metric |
| Submission failures | Below the service error budget | Application logs and database errors |
| Sustained capacity | Forecast request rate maintained for test window | Load generator and request metrics |
| Resource margin | No sustained exhaustion signal | Database monitoring dashboard |
| Recovery | Backlog returns to normal after peak | Queue and latency charts |

The team captures a baseline first. It then runs the forecast peak and high scenario, with a rest period to clear queued work. The test operator watches a stop condition for unexpected errors or resource exhaustion. If latency rises, engineers correlate it with the relevant operation family and resource measurements. They do not immediately increase capacity before understanding whether a particular query, connection pool, or key distribution caused the issue.

After a successful run, the team documents what the evidence supports: this configuration handled the tested request mix and data size in staging under the measured conditions. It does not claim that every future event is covered. Operations add a dashboard for the agreed user-facing target and a separate signal for the suspected database constraint. The runbook says when to throttle a rollout, who can approve a scaling change, and how to verify service health afterward.

### Preserve the run record

Keep the load script version, generated data recipe, and metric links with the test result. A later engineer can then determine whether a new test is comparable. Record deviations such as a skipped background job or an unavailable monitoring panel. These details prevent an incomplete run from being mistaken for evidence that the planned capacity is sufficient.

## Comparison

| Test approach | Strength | Limitation |
|---|---|---|
| Single operation benchmark | Isolates a query or API path | Misses competition among workload types |
| Mixed workload replay | Represents competing work | Requires realistic test data and careful analysis |
| Short burst test | Finds immediate bottlenecks | May miss sustained queues or delayed effects |
| Production observation | Shows real behavior | Cannot safely test every high-demand scenario |

:::warning Common pitfalls
- **Testing only one query.** Replay a representative mix with realistic key distribution.
- **Using a tiny dataset.** Match current and forecast data scale closely enough to expose growth effects.
- **Setting success criteria after the run.** Agree on thresholds before measuring.
- **Trusting a single dashboard.** Correlate application outcomes with database and workload evidence.
- **Assuming autoscaling is immediate.** Measure response time and provide a safe operating margin.
:::

:::exam-lens Exam focus
- Select representative test inputs for workload, data, concurrency, and burst behavior.
- Define measurable performance and reliability criteria before testing.
- Correlate user outcomes with database resource signals.
- Explain what a test proves, its limits, and how monitoring closes the gap.
:::

:::predict The permit portal test used synthetic records and one request type, but production combines searches, submissions, and status checks during a threefold traffic spike. Is the current test enough to approve capacity?
No. Run a controlled test with representative data size, query mix, key distribution, concurrency, and peak burst. Compare results with predeclared latency and error targets, and retain the run record.
:::

```oca-lab
{
  "id": "pcdb-capacity-test",
  "type": "branch",
  "title": "Validate capacity: representative test",
  "prompt": "A permit portal test omitted production query mix and data size.",
  "start": "review",
  "nodes": {
    "review": {
      "prompt": "What test should run before approval?",
      "choices": [
        {
          "label": "Approve based on request count alone.",
          "verdict": "avoid",
          "outcome": "A request count can hide slow query groups.",
          "explain": "Request volume without workload shape can mislead."
        },
        {
          "label": "Test representative data, query families, key distribution, concurrency, and peak against agreed targets.",
          "next": "action",
          "verdict": "best",
          "outcome": "The test includes the distribution of work across keys.",
          "explain": "The test can reveal workload limits a single request type misses."
        }
      ]
    },
    "action": {
      "prompt": "Latency breaches occur only during the submission burst. What next?",
      "choices": [
        {
          "label": "Increase compute and declare success without rerunning.",
          "verdict": "avoid",
          "outcome": "The original latency problem remains untested.",
          "explain": "There is no measured outcome without a repeat test."
        },
        {
          "label": "Correlate latency with database and application signals, adjust the demonstrated bottleneck, and rerun the same test.",
          "verdict": "best",
          "outcome": "A repeat run can measure the effect of the change.",
          "explain": "A controlled repeat measures whether the change meets its target."
        }
      ]
    }
  }
}
```

## Summary

- Reproduce the workload mix and data shape that matter.
- Set pass and stop criteria before a run.
- Correlate metrics with operation-level traces.
- Treat a passing test as evidence for a defined envelope, then compare it with production.
