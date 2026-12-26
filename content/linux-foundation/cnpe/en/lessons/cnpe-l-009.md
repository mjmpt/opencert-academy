---
id: cnpe-l-009
exam: cnpe
exam_version: Current CNCF CNPE curriculum, unversioned
objective_ids:
- cnpe-1.3
lang: en
title: Allocate shared capacity using measured demand
summary: Balance tenant guarantees and cluster efficiency by comparing requests, usage, quota consumption, and placement
  outcomes.
origin: ai-draft
sources:
- url: https://kubernetes.io/docs/concepts/scheduling-eviction/
  title: Scheduling, Preemption and Eviction (Kubernetes)
  checked: '2026-12-13'
  expect:
  - scheduling
  - requests and limits
- url: https://kubernetes.io/docs/concepts/policy/resource-quotas/
  title: Resource Quotas (Kubernetes)
  checked: '2026-12-13'
  expect:
  - resource quotas
  - quotas are a tool for administrators to address this concern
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
A regional retailer runs customer-facing services and data preparation jobs on one cluster. The monthly review shows a few namespaces with large memory requests and low observed use, while a nightly job regularly queues during the same period that a service scales out. The platform team must improve utilization without creating unpredictable contention or weakening tenant safeguards.
:::

## What you need to know

### Requests, limits, and actual use

A resource request participates in scheduling. The scheduler evaluates requested resources against node capacity and other placement constraints. A Pod can remain Pending even when a monitoring dashboard shows low average CPU, because the scheduler uses declared requests rather than a recent usage snapshot as its primary fit input. Requests therefore influence placement and the capacity that a cluster can promise to workloads.

A limit sets a runtime ceiling for a container resource where Kubernetes supports that behavior. CPU usage can be throttled when it exceeds a CPU limit. Memory is not throttled in the same way; exceeding a memory limit can cause the container to be terminated. Actual use is time-varying and should be measured over representative peak and seasonal windows. An average hides bursts, queue depth, cache warm-up, and synchronized events.

The platform needs several views: requested capacity, observed use, quota consumption, Pod scheduling results, and service-level outcomes. A ratio between average usage and requests can identify a candidate for investigation, but it is not an automatic right-sizing instruction. A low average may coexist with a critical burst. A high request may be justified by a startup spike or a latency objective. Before changing it, consult the application owner and examine a time range that includes normal and peak behavior.

### Fairness is a policy choice

Multi-tenant optimization has at least three competing goals: predictable capacity for critical services, efficient use of nodes, and a usable self-service experience. Namespace quotas bound aggregate requests or limits, but a quota does not reserve a particular node or guarantee that all tenant allowances fit at once. The platform must size aggregate budgets against cluster allocatable capacity and define how it will handle competing demand.

Kubernetes scheduling considers Pod requests and node availability. Priority and preemption are distinct mechanisms for ordering some scheduling decisions. They should be designed carefully because a high-priority workload can affect lower-priority tenants. Neither priority nor a namespace quota is a substitute for accurate resource requests. A preempted Pod may be disrupted, and an over-quota creation may be rejected before scheduling is attempted.

There is no universally fair split. A platform may use fixed per-team budgets, a shared pool with request review, or separate node pools for workloads with different operational needs. Fixed allocations improve predictability but can leave idle capacity. A shared pool can improve utilization but requires clear escalation and priority rules. Separate pools can reduce interference but may fragment capacity. Make the tradeoff explicit to service owners.

### Right-sizing without hiding risk

For each candidate adjustment, compare the declared request with observed demand over a period that contains representative peaks. Check restart counts, throttling, latency, queue depth, and Pending duration. If a request is reduced, verify that the Pod schedules where expected and that performance remains within the service's objective. If a limit changes, examine the corresponding runtime signal. Keep rollback steps and an owner in the change record.

Review quota distribution as a portfolio. If one tenant has unused budget and another has repeated demand, a temporary transfer or a reviewed quota adjustment may be appropriate. Do not assume unused quota equals physically free capacity, since other namespaces and system components consume resources. Include Kubernetes system workloads, DaemonSets, and operational headroom when calculating allocatable room.

Efficiency indicators should be paired with reliability indicators. For example, a falling ratio of requested CPU to node allocatable may suggest over-reservation, but if the same period has increased tail latency, the reduced requests might be damaging placement. A rising number of quota rejections can indicate a legitimate workload change or runaway object creation. Human review of context prevents a metric target from becoming a reason to weaken controls.

## How it works in practice

The platform team reviews a namespace called `batch-reports`. Its quota allows 20 CPU cores of requests. The monitoring period includes a month-end peak. The team discovers the deployment asks for 2 cores per replica, while measured p95 use is below that request. It also finds CPU throttling during peak transforms and a nightly Job that overlaps with the customer API's scale-out window. The team does not immediately lower the request. It first separates the workloads and asks each owner to explain its peak profile.

A safe review sequence is:

1. Confirm which namespace and workload own the resource requests.
2. Compare requested values with time-series usage during representative peaks.
3. Check quota `Used` and `Hard`, plus node allocatable capacity and system consumption.
4. Review Pending Pods, throttling, restarts, latency, and job completion time.
5. Propose one bounded change with a rollback value and an observation window.
6. Recheck both efficiency and service indicators after the change.

Use commands to inspect declared objects and quota state. Metrics require the configured monitoring system; `kubectl top` is a point-in-time operational view and should not replace retained time-series data.

```sh
kubectl get resourcequota -n batch-reports
kubectl describe resourcequota -n batch-reports
kubectl get pods -n batch-reports -o wide
kubectl describe pod <pending-pod> -n batch-reports
kubectl top pods -n batch-reports
```

If the evidence supports lowering the request for one deployment, change its manifest through the normal delivery process. Avoid editing a live object as an unrecorded experiment. Observe a rollout, then compare scheduling, resource use, and service-level signals against the baseline. If the workload becomes constrained, restore the previous request and investigate whether its peak pattern changed.

A quota spreadsheet can make proposed budgets visible, but it must not be the only source of truth. Generate or reconcile the view from cluster policy and usage data. Record units consistently: CPU quantities are cores or millicores, memory uses Kubernetes quantity syntax, and the observation window accompanies a usage statistic. This makes comparisons reproducible across teams.

### Comparison table

| Signal or control | What it tells the platform | What it cannot establish alone |
|---|---|---|
| Pod request | Declared scheduling demand | Actual or peak utilization |
| Container limit | Runtime ceiling for supported resource behavior | A fair namespace allocation |
| ResourceQuota usage | Counted namespace consumption against a hard value | Free node capacity or guaranteed placement |
| Time-series utilization | Observed demand across a period | Safe request reduction without workload context |
| Pending and scheduling events | Why a Pod has not been placed | Whether the service has sufficient application capacity |

### Diagnostic follow-up: decide whether a lower request is supported

The batch-reports team sees low average CPU use but also records throttling during the month-end transform. Those signals do not support an immediate request reduction. Compare usage and throttling across representative peak windows, the Job's completion time, Pending events, and application latency. If the workload uses bursty CPU, a low monthly average can hide a short period that matters to service objectives. The observation window and statistic must accompany the value.

Separate namespace quota usage from node capacity. A quota with remaining headroom does not show that an eligible node can fit the Pod. A Pending event identifies a placement constraint; an HPA or Job behavior may also change after a request update. Change one workload through the reviewed manifest, define a rollback value and observation window, then compare reliability, scheduling, and efficiency with the baseline. If a signal crosses its agreed threshold, restore the prior request and investigate the reason.

:::predict Average CPU use is below the request, but the month-end Job shows throttling and its completion time is near the service limit. What evidence should be compared before lowering the request?
Compare representative peak time-series use, throttling, completion time, latency, Pending events, and node placement with the baseline. The average alone does not show whether the request is safe to reduce.
:::

:::warning Common pitfalls
- **Right-sizing from a single sample.** Use representative retained data and include peaks, startup, and seasonal events.
- **Equating quota headroom with free cluster capacity.** Check node allocatable resources and system workloads.
- **Confusing requests and limits.** Requests affect scheduler fit; limits constrain runtime behavior.
- **Optimizing utilization as the only target.** Pair efficiency measures with latency, errors, restarts, and queue outcomes.
- **Changing several controls at once.** Use bounded changes so their effect and rollback remain clear.
:::

:::exam-lens Exam focus
- Explain how requests influence scheduling and why observed usage is a separate signal.
- Distinguish quota accounting, node capacity, and runtime limits.
- Choose a safe evidence-based process for revising a tenant budget.
- Recognize tradeoffs between fixed allocations, shared pools, and workload separation.
:::

## Summary

- Declared requests, runtime limits, observed use, and quota usage answer different questions.
- A namespace budget does not guarantee placement or reserve node capacity.
- Use peak-aware measurements and service outcomes before right-sizing.
- Fairness choices should be explicit and include system capacity and operational headroom.
- Change one bounded setting at a time, then inspect both efficiency and reliability signals.
