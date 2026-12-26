---
id: nca-l-4.4b
exam: nutanix-nca
exam_version: "NCA 7.5"
objective_ids: [nca-4.4]
lang: en
title: "Compare performance evidence before changing resources"
summary: "Use a comparable baseline and workload scope to distinguish an actual bottleneck from normal variation."
scenario: "A finance report ran slowly during month end. The cluster dashboard shows a short CPU peak, and the team asks for more vCPU. The administrator must compare the right time window and related workload evidence before changing capacity."
origin: ai-draft
sources:
  - url: https://www.nutanix.com/library/datasheets/nutanix-prism
    title: "Nutanix Prism"
    checked: 2026-12-18
    expect: ["infrastructure health, performance, and capacity", "real-time monitoring and advanced analytics"]
  - url: https://www.nutanix.com/blog/what-is-new-in-nutanix-prism-7-5
    title: "What's New in Nutanix Prism Central 7.5"
    checked: 2026-12-18
    expect: ["resource consumption before issues arise", "CPU, memory, and disk resources"]
review:
  expert: { by: "", date: "" }
  second: { by: "", date: "" }
status: draft
---

:::brief Scenario
A finance report ran slowly during month end. The cluster dashboard shows a short CPU peak, and the application team asks for more vCPU on the database VM. The report usually runs quickly, but this month it also processed more rows. You need to compare a fair baseline, inspect the affected workload and its dependencies, and decide whether a resource change is supported by evidence.
:::

## What you need to know

### Define the performance question first

Prism provides visibility into infrastructure health, performance, and capacity. Before opening charts, define the affected operation, expected response, observed result, start and end time, and user impact. A statement such as “report generation took 18 minutes instead of 7” is more useful than “the cluster was slow.” It allows the operator to compare the same operation across similar periods.

Choose the metric and scope that answer the question. A VM metric can show resource behavior for one workload. A host or cluster metric can reveal shared pressure. A capacity trend helps with planning but may not explain a short incident. Keep the time interval aligned across the workload, host, and cluster views so a peak on one chart is not compared with an unrelated period on another.

### Use a representative baseline

A baseline should reflect comparable demand. Month end may differ from an ordinary weekday because of data volume, concurrent jobs, or backup activity. Compare the current report with a prior month end or a run with similar row counts. If no comparable period exists, label the limitation and use the available data as context rather than proof.

Check duration, not just maximum value. A short CPU peak may be normal for a batch report. Sustained resource use that aligns with slow transactions is stronger evidence, but it still needs comparison with other metrics and application behavior. Averages can hide short stalls. A maximum can overstate a brief event. Use the sampling and aggregation shown in the view and keep units consistent.

### Follow the dependency path

Start with the reporting VM and follow relevant dependencies to its host, storage, and network. Compare the affected VM with a similar database or an unaffected workload on the same host. If multiple unrelated VMs show the same delay on a shared resource, investigate that resource. If only one VM is affected, review guest metrics and application details before proposing a cluster change.

Performance can be limited by compute, memory, storage, network, guest behavior, application locks, or an external dependency. One metric does not distinguish all of these. If CPU is high but storage latency also rose, determine which pattern aligns with the slow operation. If memory pressure appears only in the guest, involve its owner. If network errors appear on a shared path, ask the network team to validate that segment.

### Keep capacity planning separate from incident diagnosis

Capacity views help an operator understand consumption and plan for growth. They do not automatically explain why a particular transaction slowed down. A cluster can have free capacity while one VM is constrained by placement or configuration. Conversely, average performance can be acceptable while a sustained growth trend suggests that the cluster will need more resources soon.

For a capacity request, include trend, expected growth, peak demand, and maintenance headroom. For an incident, focus on the time window and affected object. Do not mix the two decisions. A team may need capacity planning even after the immediate incident is fixed, but adding nodes is not a substitute for finding the current bottleneck.

| Evidence pattern | What it may indicate | Useful comparison |
|---|---|---|
| Short CPU peak during a batch, no user impact | Expected workload burst | Same report at similar volume and duration |
| Sustained CPU on one VM, peer VM normal | Guest, query, or VM configuration constraint | Application metrics and peer configuration |
| Several VMs slow on one host | Shared host or placement resource | Host timeline and VMs on other hosts |
| Slow operation aligns with storage alert | Storage path or object condition | Storage object, alert time, and unaffected workloads |
| Cluster use grows over several weeks | Capacity planning need | Trend, forecast, peak, and maintenance reserve |

## How it works in practice

For the month end report, do not approve vCPU changes based only on the short cluster peak.

1. Ask the report owner for the run time, row count, expected duration, and whether other jobs overlapped.
2. Select the affected VM and record CPU, memory, storage, and network evidence over the report interval.
3. Compare the same report with a similar month end run. Note differences in data volume and concurrent jobs.
4. Review host and cluster views for shared pressure and nearby alerts, events, or tasks.
5. Compare an unaffected peer or another workload on the same host to separate local from shared symptoms.
6. Form one hypothesis and identify the next observation that could confirm or reject it.
7. If a change is approved, change one resource, repeat the same report, and compare the same metrics and service outcome.

Suppose the report ran slowly while CPU peaked for two minutes, but the rest of the 18 minute run had moderate CPU and storage response time rose during the slowest section. Adding vCPU does not directly test the storage evidence. Check whether the database disk or shared storage path had a related alert. Ask the database owner whether the slower segment processed more rows or waited on a query lock. The next check should distinguish those possibilities before capacity is changed.

If the next run is faster after the report query was optimized, record that result and avoid attributing the improvement to an unrelated VM resize performed at the same time. When multiple variables change together, it is difficult to know which one helped. If a change is needed for immediate service recovery, follow incident approval, measure its effect, and state that the result does not isolate a single cause.

At closure, summarize the question, comparison period, metric scope, observed pattern, and outcome. Record whether the result supports a resource change, an application fix, a storage or network investigation, or longer term capacity planning. If the cause remains unconfirmed, list the next owner and test instead of writing a definitive root cause.

If the source metrics use different sampling intervals, call that out before comparing peaks. A five minute aggregate can smooth a short queue spike that appears in a more detailed guest chart. Conversely, a guest sample can show a brief burst that has little impact on the full report. Preserve the chart interval and collection time in the note. If the dashboard cannot provide a comparable view, request the application or guest measurement needed to answer the question instead of treating unlike graphs as equivalent.

### Distinguish workload growth from a platform limit

At month end a report takes 18 minutes rather than 7 and processes 40% more rows. Cluster CPU reaches a short peak, storage latency rises during the slowest five minutes, and a peer report on another VM remains normal. The team asks for additional vCPU. One explanation is that increased row volume naturally lengthened processing. A second is a database query or lock change on the affected VM. A third is a storage delay during part of the run. The peer result reduces confidence in a cluster-wide issue, but it does not rule out a local path or configuration difference.

Start by identifying whether the comparison is fair. Check the prior report’s row count, filters, concurrency, and output destination. If those differ, the seven-minute result is context rather than a strict baseline. Align the application timings with the VM and platform sampling windows. A two-minute CPU maximum cannot by itself explain the full eleven-minute increase. The storage rise overlaps the slowest segment, so it is a useful lead, but verify whether the database actually waited on storage and whether the same object serves another workload.

Ask the application owner for query duration and wait data, and compare the affected VM with the peer’s configuration and storage placement. Review alerts, events, and tasks for the run interval. If the query processed substantially more data and database execution time accounts for the increase, route the finding to the application team. If storage waits align with the slowdown and another workload on the same path shows a similar pattern, route that scoped evidence to the platform team. If the only difference is workload size, discuss expected runtime with the report owner before calling it a platform incident.

Capacity planning remains a separate decision. A recurring increase in row volume may justify planning more resources even if the current run is behaving as expected. Use trends, peak demand, and growth assumptions for that request. For incident remediation, test one approved change and repeat a comparable report. Record row count and other conditions so the result can be interpreted. If a query optimization and VM resize happen together, the run cannot identify which action helped. State uncertainty plainly and leave a measurable next step.

:::predict The month-end report took 18 minutes with 40% more rows; CPU peaked for two minutes, storage latency rose during the slowest five minutes, and a comparable peer report was normal. Which conclusion is justified now?
The evidence supports investigating the affected report’s storage and database behavior during the slowest five minutes, while treating the brief CPU peak as a limited clue. The larger row count and normal peer complicate comparison. It does not yet justify a general vCPU increase or a confirmed storage root cause.
:::

:::warning Common pitfalls
- **Increasing vCPU from a single short peak.** Compare duration, workload, and related metrics.
- **Using a quiet period as a month end baseline.** Compare similar demand and data volume.
- **Mixing capacity trends with incident causation.** Use the right window for each decision.
- **Changing several resources before measuring.** Test one approved change and repeat the same workload.
- **Calling correlation a root cause.** State what the evidence supports and what remains uncertain.
:::

:::exam-lens Exam focus
- Choose workload, host, or cluster scope based on the question.
- Compare a current symptom with a representative baseline and matching time range.
- Distinguish utilization, capacity, and service performance.
- Follow dependencies and select a check that can test the leading hypothesis.
:::

## Summary

- Define the affected operation and impact before reading metrics.
- Use comparable periods and consistent metric windows.
- Follow the workload through host, storage, network, and application dependencies.
- A peak or capacity trend is evidence to interpret, not an automatic explanation.
- Change one variable at a time when possible and measure the same service outcome.
