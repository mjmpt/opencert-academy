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

:::brief Scenario
A database team reports slower transactions after a demand increase. The administrator sees that cluster CPU use is higher than last week and proposes adding vCPUs to every database VM. Before changing resources, you need to compare workload behavior with a baseline and determine whether the constraint is compute, storage, network, or inside the guest.
:::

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

### Test competing causes against the same interval

The database owner reports slower transactions from 10:05 to 10:22 after a demand increase. Cluster CPU rises briefly from 10:04 to 10:07, storage latency increases from 10:11 to 10:20, and a peer VM remains normal. The first explanation is compute pressure because demand and CPU both increased. A second is a storage path or object issue because its timing covers more of the slow period. A third is a query plan, lock, or guest-level change that affects only this database. No single chart resolves the alternatives.

Define the user operation and compare like periods. A quiet weekend is a poor baseline for a weekday with a reporting job. Record transaction duration, volume, concurrency, and any scheduled batch work. Use aligned sampling windows for VM, host, and cluster views. The brief CPU peak is evidence, but its short duration weakens the claim that it explains a delay lasting seventeen minutes. Storage latency overlaps more of the interval, but correlation still does not establish that the database waited on the affected path.

Check whether other VMs using the same storage object or path show a similar rise. Compare a healthy peer on another path if available. Ask the database owner whether query waits or locks rose at 10:11. Review recent tasks and alerts for changes that coincide with the start. If only one VM and one database operation are affected while peers remain normal, application or guest evidence deserves priority. If multiple unrelated VMs on a shared path show matching latency, escalate the shared dependency with those examples.

The proposed vCPU increase has a competing rationale: added demand might make a larger allocation useful for future growth. That is a capacity planning question and should use longer-term trends, peak demand, and reserve. It does not answer the current incident. Keep those decisions separate. If an approved mitigation is needed, change one relevant variable, record the prior configuration, and measure the same transaction and interval afterward. If the result improves, state what changed and what else changed at the same time. Do not claim proof if an application query was also optimized.

:::predict Database transactions slow from 10:05 to 10:22; CPU usage is high only from 10:04 to 10:07, while storage latency rises from 10:11 to 10:20 and a peer VM is normal. What should be tested before adding vCPU?
Compare the database VM’s storage and application timing during the slow interval with an unaffected peer and a comparable baseline, then ask the database owner to inspect query or lock evidence. The short CPU peak does not cover most of the delay, so it does not support a cluster-wide vCPU change by itself.
:::

```oca-lab
{
  "id": "nca44-db-performance-review",
  "title": "Choose the next database performance check",
  "type": "branch",
  "start": "evidence",
  "nodes": {
    "evidence": {
      "prompt": "Transactions slow from 10:05 to 10:22. CPU peaks only until 10:07, storage latency rises from 10:11 to 10:20, and a peer VM is normal. What is the best next check?",
      "choices": [
        {
          "label": "Compare storage object and peer timelines, then request database wait or lock evidence for 10:11 to 10:20",
          "verdict": "best",
          "outcome": "The leading alternatives are testable",
          "explain": "This checks the longer overlapping storage signal and the VM-specific application explanation in the same interval.",
          "next": "decision"
        },
        {
          "label": "Resize every database VM because cluster CPU was briefly high",
          "verdict": "avoid",
          "outcome": "The change scope exceeds the evidence",
          "explain": "A short cluster peak does not explain the full delay or show that every database VM is constrained."
        }
      ]
    },
    "decision": {
      "prompt": "The storage peer shows normal latency, while database wait data shows query locks beginning at 10:11. What is the appropriate handoff?",
      "choices": [
        {
          "label": "Send the interval and query-lock evidence to the database owner, keeping platform causation unconfirmed",
          "verdict": "best",
          "outcome": "The next action follows the strongest scoped evidence",
          "explain": "The peer comparison weakens a shared storage explanation, while query locks give the application owner a concrete lead to validate."
        },
        {
          "label": "Declare the cluster storage path defective because its latency rose",
          "verdict": "avoid",
          "outcome": "The conclusion conflicts with the peer comparison",
          "explain": "The unaffected peer and query-lock timing do not support declaring a shared storage fault."
        }
      ]
    }
  }
}
```

:::warning Common pitfalls
- **Increasing VM resources from one utilization number.** Check the workload and dependency evidence first.
- **Comparing different time windows or units.** Align periods and metric definitions before interpretation.
- **Using a quiet-period baseline for peak demand.** Compare workloads under similar conditions.
- **Blaming the platform when only one application is affected.** Include guest and application evidence.
- **Changing multiple variables at once.** Test one approved change and measure its effect.
:::

:::exam-lens Exam focus
- Review performance at workload, host, and cluster scope as appropriate.
- Compare affected behavior with a meaningful baseline and time window.
- Distinguish utilization and capacity from actual service performance.
- Correlate metrics with alerts, events, tasks, and application observations.
- Select a targeted next check instead of assuming a cause from one metric.
:::

## Summary

- Performance interpretation requires workload, metric, and time context.
- Follow dependencies from the affected VM to shared platform resources.
- A high utilization value is a clue, not proof of root cause.
- Compare similar periods and workloads before changing resources.
- State what is confirmed, what remains a hypothesis, and how it will be tested.
