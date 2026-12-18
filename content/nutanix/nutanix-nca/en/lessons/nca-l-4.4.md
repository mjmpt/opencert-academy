---
id: nca-l-4.4
exam: nutanix-nca
exam_version: "NCA 7.5"
objective_ids: [nca-4.4]
lang: en
title: "Review workload performance without guessing at cause"
summary: "Compare workload behavior with a baseline, identify shared constraints, and validate a likely cause before changing resources."
scenario: "A database team reports slower transactions after an increase in demand. The administrator must use Prism workload views and application evidence to decide whether the constraint is compute, storage, network, or inside the guest."
origin: ai-draft
sources:
  - url: https://www.nutanix.com/library/datasheets/nutanix-prism
    title: "Nutanix Prism"
    checked: 2026-12-18
    expect: ["performance, and capacity through real-time monitoring", "real-time monitoring and advanced analytics"]
  - url: https://www.nutanix.com/blog/what-is-new-in-nutanix-prism-7-5
    title: "What's New in Nutanix Prism Central 7.5"
    checked: 2026-12-18
    expect: ["NCC-based health checks across their environment", "Run Health Checks from Alerts"]
review:
  expert: { by: "", date: "" }
  second: { by: "", date: "" }
status: draft
---

## Scenario

A database team reports slower transactions after a demand increase. The administrator sees that cluster CPU use is higher than last week and proposes adding vCPUs to every database VM. Before changing resources, you need to compare workload behavior with a baseline and determine whether the constraint is compute, storage, network, or inside the guest.

## What you need to know

### Performance is a relationship between workload and time

Prism provides visibility into infrastructure health, performance, and capacity through real-time monitoring. A single utilization value is not enough to explain a performance issue. Review the affected workload, metric, time range, and business activity. Compare the incident window with a representative healthy period that had similar demand.

Look for duration and pattern. A brief CPU peak during a scheduled report may be expected. Sustained high demand that aligns with slow transactions may deserve investigation. Averages can hide short stalls, while a single peak can exaggerate normal variation. Use the most detailed time range available for the question and compare related metrics across the same interval.

### Check the workload and its dependencies

Start at the VM or workload reported by the application owner. Compare its resource demand, recent configuration changes, and observed response time. Then inspect shared resources and the host or cluster that serves it. If several unrelated workloads show the same symptom on one host or storage path, a shared dependency becomes a useful lead. If only one VM is affected, inspect its guest, application, and configuration as well.

Do not assume that assigning more resources improves performance. Additional virtual CPUs can increase contention or expose application limits. More memory can change guest behavior but will not resolve a slow storage path. A VM can show moderate CPU while users experience delay caused by storage waits, packet loss, application locks, or an external dependency. Use metrics to narrow the investigation, then validate with the owning team.

### Separate capacity from performance

Capacity answers whether resources are available for planned or current demand. Performance describes how the workload behaves under that demand. A cluster can have free capacity while one workload is constrained by placement, configuration, or an external service. A cluster can also have acceptable average latency while approaching a capacity limit that threatens future workload growth.

Review trends over a time horizon appropriate to the decision. For an incident, use a short interval around the reported event. For sizing, examine longer term demand and planned growth. Keep units and sampling windows consistent when comparing values. If a dashboard uses a different aggregation or time zone, note that before drawing conclusions.

### Form and test a narrow hypothesis

A good hypothesis links an observed symptom to evidence and predicts what another check should show. For example: “Several VMs on host 2 became slow after a storage alert. If the host path is involved, their latency and alert timeline should overlap.” A vague hypothesis such as “the cluster is overloaded” does not tell the operator what to inspect next.

Prefer low-risk observations before configuration changes. Compare affected and unaffected VMs, inspect alerts and tasks, and ask the application team for transaction-level timing. If a mitigation is needed to restore service, follow the incident process and measure the result. Record the previous state so that the change can be evaluated or rolled back.

| Observation | Possible lead | Validation step |
|---|---|---|
| One VM is slow while peers are normal | Guest, application, or VM configuration | Compare guest metrics and application logs |
| Several VMs on one host are slow | Shared host or placement resource | Compare host timeline and unaffected hosts |
| Latency rises with a storage alert | Storage path or capacity condition | Correlate object, node, task, and time window |
| Network symptoms span workloads on one segment | Virtual or physical network path | Check VM network, host uplink, and upstream evidence |
| Cluster utilization grows over weeks | Capacity planning concern | Compare trend with growth and service targets |

## How it works in practice

For the database complaint, work from a defined interval rather than changing vCPU counts immediately.

1. Ask the database owner for affected transactions, start time, duration, and expected response time.
2. Select the affected VM and compare current resource behavior with a similar healthy period.
3. Check related cluster and host metrics over the same time range.
4. Review alerts, events, and tasks for changes that overlap the slow transactions.
5. Compare the affected database VM with a healthy peer using the same service path where possible.
6. Form one testable hypothesis and ask the appropriate platform or application owner to validate it.
7. If a change is approved, change one relevant variable, monitor the same indicators, and document the result.

Suppose CPU demand increased after the application added a reporting workload, but database response time tracks a storage alert more closely than CPU. Adding vCPUs would not test the strongest evidence. Check whether the alert affects the database's storage object and whether other VMs using that path show a similar interval. If the evidence points to the guest or database, involve that team before changing cluster placement or storage configuration.

When you lack a baseline, create one from a known normal period and label its limits. A baseline from a quiet weekend may not represent a weekday peak. Compare like with like, and include planned batch jobs or backups. If demand has changed materially, old measurements may no longer be a fair comparison.

Close the investigation with a concise finding: the affected workload, measured symptom, interval, correlated platform evidence, hypothesis tested, and outcome. If no cause is confirmed, say so and list the next owner and check. This prevents a performance chart from being treated as an explanation when it only shows correlation.

## Common pitfalls

- **Increasing VM resources from one utilization number.** Check the workload and dependency evidence first.
- **Comparing different time windows or units.** Align periods and metric definitions before interpretation.
- **Using a quiet-period baseline for peak demand.** Compare workloads under similar conditions.
- **Blaming the platform when only one application is affected.** Include guest and application evidence.
- **Changing multiple variables at once.** Test one approved change and measure its effect.

## Exam focus

- Review performance at workload, host, and cluster scope as appropriate.
- Compare affected behavior with a meaningful baseline and time window.
- Distinguish utilization and capacity from actual service performance.
- Correlate metrics with alerts, events, tasks, and application observations.
- Select a targeted next check instead of assuming a cause from one metric.

## Summary

- Performance interpretation requires workload, metric, and time context.
- Follow dependencies from the affected VM to shared platform resources.
- A high utilization value is a clue, not proof of root cause.
- Compare similar periods and workloads before changing resources.
- State what is confirmed, what remains a hypothesis, and how it will be tested.
