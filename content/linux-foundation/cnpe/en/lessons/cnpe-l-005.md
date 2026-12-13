---
id: cnpe-l-005
exam: cnpe
objective_ids:
- cnpe-1.2
lang: en
title: Right-size workload requests safely
summary: Adjust Kubernetes requests using representative demand, scheduling evidence, and controlled rollout.
origin: ai-draft
sources:
- url: https://kubernetes.io/docs/concepts/configuration/manage-resources-containers/
  title: Resource Management for Pods and Containers (Kubernetes)
  checked: '2026-12-13'
  expect:
  - The kube-scheduler uses this information to decide which node to place the Pod on
- url: https://kubernetes.io/docs/concepts/workloads/autoscaling/
  title: Autoscaling Workloads
  checked: '2026-12-13'
  expect:
  - Autoscaling Workloads
review:
  expert:
    by: ''
    date: ''
  second:
    by: ''
    date: ''
status: draft
exam_version: Current CNCF CNPE curriculum, unversioned
---

## Scenario

A healthcare scheduling platform has frequent pending Pods during a weekday peak. The cluster team finds that several services request far more CPU than their typical daytime use, but one service also runs a nightly reconciliation job. The team needs to reduce over-reservation without causing peak failures or disrupting the batch window.

## What you need to know

### A request is a scheduling contract

Kubernetes schedules a Pod using its resource requests. The scheduler evaluates whether a node has enough allocatable capacity for the Pod's effective request. It does not simply pack Pods according to the last observed CPU sample. A large request can leave usable CPU idle while the scheduler reports insufficient room. A request that is too small can place too many workloads together and increase contention.

CPU and memory need different treatment. CPU is compressible: a container can be throttled when it reaches its limit. Memory is not safely reclaimed in the same way. Exceeding a memory limit can cause termination under pressure. Therefore, a CPU right-sizing trial may focus on throttling and latency, while a memory trial must watch peak working set and restart or OOM evidence.

### Establish a safe baseline

Collect measurements across normal demand, known peaks, deployments, and scheduled jobs. A short average hides burst patterns. Compare requested resources with observed usage, but also check pending scheduling events, node pressure, CPU throttling, latency objectives, and replica behavior. An autoscaler that targets CPU utilization relies on requests when interpreting utilization. Changing requests can therefore change scaling behavior even if application demand is identical.

Limits and requests are separate controls. A request influences placement and relative CPU weight under contention. A CPU limit imposes a ceiling and may create throttling. For memory, a low limit can turn a temporary peak into a restart. Avoid copying a request directly into a limit without evaluating the workload's burst profile and the operational consequences.

### Use a controlled change

Change one workload class at a time. Start with a canary or a small replica subset when the delivery system supports it. Keep a rollback value and define stop conditions before rollout. Useful stop conditions include a rise in latency, throttling, failed scheduling, restarts, or queue age. A successful rollout means the service met its reliability target during representative load, not just that the Pods became Ready.

| Signal | Possible interpretation | Follow-up |
|---|---|---|
| Request far above usage | Potential over-reservation | Inspect peaks and scheduled work |
| Pending Pods with insufficient CPU | Requests or node capacity constrain placement | Check events and node allocatable totals |
| High CPU throttling | CPU limit may constrain execution | Compare latency and remove accidental ceiling only through review |
| Memory restarts | Limit or application footprint may be inadequate | Inspect termination reason and peak memory |
| HPA replica oscillation | Metric, target, or workload behavior may be unstable | Review scaling signals and stabilization settings |

## How it works in practice

The service owner provides a peak window and a rollback contact. The platform operator records a baseline, then updates a Deployment in source control. For example, an illustrative manifest can make the request explicit:

```yaml
resources:
  requests:
    cpu: 250m
    memory: 384Mi
  limits:
    memory: 768Mi
```

These values are examples, not recommendations. A limit is omitted for CPU here to avoid imposing an unexamined CPU ceiling. Whether that policy is suitable depends on cluster governance. The operator validates the rendered manifest and applies it through the normal delivery path. They watch rollout status and compare the same metrics used for the baseline.

If the workload uses Horizontal Pod Autoscaling, inspect its metric target before changing requests. CPU utilization is expressed relative to the request. A request adjustment can alter the reported utilization percentage and trigger a different replica count. If the autoscaler scales from an external or custom metric, verify that metric's behavior separately. Do not assume that fewer requested millicores always reduce total cluster cost; more replicas may offset the change.

After the trial, compare scheduler fit, node count, application SLOs, and unit cost. If the workload became unstable, restore the previous request and investigate before trying a smaller step. If results are sound, update the platform's recommended defaults and owner guidance. Keep the measurement window and commit reference with the change record so a later team can reproduce the decision.

### Worked case: test a request change against an autoscaler

The healthcare team selects one stateless API Deployment for a controlled trial. Its current container request is 1 CPU, and representative peak usage is about 500 millicores. During the peak, the Horizontal Pod Autoscaler reports CPU utilization near 50 percent if the metric and request are measured on the same basis. The team considers a 500 millicore request. At the same observed usage, utilization relative to that request would be near 100 percent. That change can alter the autoscaler's replica decision even though the application's CPU demand has not changed. The operator therefore records the HPA target and current replica count before changing the request, and treats scale behavior as part of the trial result.

The team does not set the new request from one peak sample. It uses several representative windows, including the nightly reconciliation job, and checks whether the CPU usage samples cover startup, steady processing, retries, and backlog catch-up. It checks memory separately because CPU averages cannot predict the memory working set. For the selected workload, a memory request is sized from observed peak behavior with operational headroom; a memory limit is reviewed independently against restart records and node pressure. The request and limit are not made equal merely to simplify a manifest.

Before the change, the change record captures the Deployment revision, current requests, replica count, scheduling events, latency, throttling, memory use, and restart count. The owner agrees on a short canary period and stop conditions. The updated manifest is reviewed in source control and rendered through the team's normal deployment process. The operator verifies the admitted Pod specification after rollout, because a policy or mutating component can change the submitted values. The test compares new Pods with the unchanged replicas under comparable traffic, rather than comparing a quiet canary hour with yesterday's peak.

Suppose the canary Pods schedule successfully, but their HPA utilization stays above target and replicas increase. The team checks whether extra replicas improve latency and whether the node pool can place them. If replica count rises enough to erase the expected packing gain, the request change may not reduce total capacity needs. If Pending Pods appear, their events help distinguish insufficient allocatable CPU from selectors, topology, or other placement constraints. A request adjustment should not be judged solely by whether a Pod becomes Ready.

After the test, the engineer compares four outcomes: application reliability, HPA behavior, scheduler placement, and total node demand. If one fails its agreed threshold, the operator restores the previous manifest and confirms that the rollback itself has completed. If the change meets the service objective, the team updates its baseline with the measurement window and evidence. It then repeats the process for the next workload class. This staged approach keeps a single service's effects visible and avoids applying one service's resource profile to workloads with different peak or batch behavior.

## Common pitfalls

- Using a quiet-hour average. Include scheduled and seasonal peaks.
- Reducing memory based on CPU graphs. Track memory independently.
- Ignoring autoscaler math. Requests can change utilization percentages.
- Setting a CPU limit without checking throttling. Measure latency during the trial.
- Changing every service at once. Isolate effects with a controlled rollout.

## Exam focus

- Explain how requests affect scheduling and autoscaling calculations.
- Distinguish CPU throttling from memory termination behavior.
- Select evidence that supports a right-sizing change.
- Define rollback signals before changing production resources.

## Summary

- Requests reserve placement capacity and affect CPU utilization calculations.
- CPU and memory limits have different operational effects.
- Representative peaks matter more than a single average.
- Change in small steps and monitor workload reliability.
- Validate total replicas and node demand after adjusting requests.
