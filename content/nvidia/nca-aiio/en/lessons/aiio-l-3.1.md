---
id: aiio-l-3.1
exam: nca-aiio
exam_version: "not stated on the page"
objective_ids: [aiio-3.1]
lang: en
title: "AI data center management and monitoring essentials"
summary: "Describe facility, cluster, job, and model monitoring layers, alerting, capacity views, and incident workflow for AI data centers."
origin: ai-draft
sources:
  - url: https://www.nvidia.com/en-us/data-center/
    title: "NVIDIA Data Center Platform (NVIDIA)"
    checked: 2026-12-09
    expect: ["gpu", "training", "inference", "ethernet"]
  - url: https://www.nvidia.com/en-us/data-center/dgx-superpod/
    title: "NVIDIA DGX SuperPOD (NVIDIA)"
    checked: 2026-12-09
    expect: ["gpu", "training", "inference", "power"]
review:
  expert: { by: "", date: "" }
  second: { by: "", date: "" }
status: draft
---

:::brief Scenario
An operations review finds power alerts in one system, failed jobs in a notebook, fabric errors in a spreadsheet, and no single view that connects a slow training run to its cause. Each team monitored its own layer competently and the incident still took a day to localise. Your management design must join facility, cluster, job, and model signals into one incident workflow with named owners.
:::

## What you need to know

### Core ideas for this decision

**Facility layer signals**: Power draw, cooling temperatures, leak detection, and feed status report whether the hall can carry the current load safely. Facility alerts page immediately because they threaten hardware and every job in the affected row at once. Page facility faults before job faults.

**Cluster layer signals**: Node health, fabric errors, storage latency, and scheduler queues report whether capacity is usable and where jobs are waiting. Cluster views answer capacity questions that device level charts cannot, such as how many accelerators are actually allocatable. Report allocatable capacity, not inventory counts.

**Job layer signals**: Queue time, utilisation, checkpoint success, and failure codes report whether admitted jobs are progressing efficiently. Job views separate user code failures from platform failures, which protects both sides from misdirected escalation. Split platform faults from job faults in reporting.

| Layer | Key signals | First owner |
|---|---|---|
| Facility | Power, cooling, leaks | Facilities on call |
| Cluster | Nodes, fabric, storage, queues | Platform team |
| Job | Progress, checkpoints, failures | Platform plus job owner |
| Model | Drift, quality, latency | Model owner |

### How the pieces fit together

**Model layer signals**: Input drift, output quality proxies, latency percentiles, and cost per request report whether the deployed model still serves its purpose. Model signals catch silent degradation that every infrastructure dashboard shows as green. Monitor model behaviour, not only servers.

**Incident workflow and ownership**: Each alert needs an owner, a runbook, and a correlation key that joins facility, cluster, job, and model records for the same time window. The workflow artefact is a timeline staff can reconstruct after the incident, not a pile of screenshots. Correlate signals by time and job identity.

## How it works in practice

The layer sketch is the missing join in the ticket. Correlation keys at the end are what turn four competent dashboards into one incident timeline.

```bash
cat <<'EOF'
monitoring-layers:
  facility: power-cooling-leaks
  cluster: nodes-fabric-storage-queues
  job: progress-checkpoints-failures
  model: drift-quality-latency-cost
correlation: timestamp + job-id + node-id
EOF
```

The day long localisation happened because each layer reported truthfully about itself while nobody owned the joins. A thermal event throttling devices, a fabric error stalling steps, and a drift alert on the model can all belong to one incident or to three separate ones. Time, job, and node keys let the responder test those hypotheses in minutes. The workflow also needs paging rules by layer, because facility threats justify immediate response while a single job failure usually belongs in a queue. Designing those rules before the incident is the management deliverable.

### Worked incident: correlate the facility alert to one training run

Consider a synthetic ticket for node `gpu-07`. At 14:02, the facility monitor records a cooling alert for its row. At 14:03, the training job `train-481` reports a slower step time and the GPU clock sample falls. The scheduler queue depth remains at its normal recorded range, the node stays registered, and the fabric error count does not rise. These observations form a useful incident record because each one has a timestamp and an owner. They do not prove that the facility alert caused the job slowdown, but they make that hypothesis the first one to test.

The facilities responder should confirm the affected row, current cooling status, and whether other nodes on that row show the same change. The platform responder should match the job ID and node ID to the GPU clock series and record whether other jobs on the node slowed at the same time. If several jobs on the affected row show a matching clock change, that broad scope supports a shared infrastructure issue. If only `train-481` slows while other jobs on the same node retain normal clocks, the job owner should inspect its workload and data path as well. A correlation key lets both teams compare the same interval instead of screenshots from unrelated windows.

Capacity reporting should use the scheduler's allocatable healthy devices, not the physical inventory count. If a node is excluded from placement during the incident, the inventory is unchanged while usable capacity falls. The cluster dashboard should therefore label total installed devices separately from allocatable devices and show exclusions with a reason. This prevents a user from interpreting an idle but drained GPU as available for a new job. It also gives capacity planners a defensible number for queue forecasts.

A complete incident record joins the alert, node, job, and affected interval. It includes the first alert time, clock and throughput changes, relevant queue and fabric observations, the owner contacted, and the resolution or next action. When model quality or latency also changes, attach those records to the same incident only if their timestamps and request or model identifiers support that relationship. A model alert that began earlier may be a separate issue. The team should preserve evidence before changing job placement or restarting work, because an intervention can erase the original symptom.

The alert policy should make these handoffs explicit. Facility safety alerts page facilities immediately. Node health, fabric, storage, and scheduler issues go to the platform team with the affected node or queue attached. A single job's code failure includes its job ID and failure code and brings in the job owner. Model quality and request latency alerts go to the model owner, with platform support when infrastructure signals align. This routing reduces duplicate investigations and avoids asking a model owner to diagnose power equipment from an application dashboard.

:::predict Evidence: a training job slows during a facility power alert; GPU clocks fall at the same timestamp, while the scheduler queue and fabric counters remain within their recorded ranges. Which owner should lead the first response?
Facilities should lead the power event response, with the platform team correlating device clocks and job impact by timestamp, node, and job ID. The evidence aligns a facility signal with device throttling, while the normal queue and fabric views do not support starting with scheduler or network changes.
:::

:::warning Common pitfalls
- **Four dashboards, no joins.** Local truth still produces global confusion.
- **Counting inventory as capacity.** Allocatable healthy devices decide planning.
- **Mixing platform and job faults.** Owners need failure codes that separate the two.
- **Green servers, degraded model.** Model signals catch silent quality loss.
- **Alerts without owners.** Unowned alerts become archived noise.
:::

:::exam-lens Exam focus
A power alarm establishes timing. Correlate it with rack scope, enforced limits and device clocks before attributing the slowdown to a facility event. Keep the facilities owner involved when the affected devices share a supply path.
:::

## Summary

- Facility layer signals: Page facility faults before job faults.
- Cluster layer signals: Report allocatable capacity, not inventory counts.
- Job layer signals: Split platform faults from job faults in reporting.
- Model layer signals: Monitor model behaviour, not only servers.
- Incident workflow and ownership: Correlate signals by time and job identity.
