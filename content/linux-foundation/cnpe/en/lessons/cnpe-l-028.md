---
id: cnpe-l-028
exam: cnpe
objective_ids:
- cnpe-4.2
lang: en
title: Measure Kubernetes platform resource efficiency
summary: Relate workload requests, observed use, scaling behavior, and service performance before changing platform
  capacity.
origin: ai-draft
sources:
- url: https://kubernetes.io/docs/concepts/cluster-administration/observability/
  title: Observability
  checked: '2026-12-13'
  expect:
  - Observability
  - Observability
- url: https://kubernetes.io/docs/concepts/workloads/autoscaling/horizontal-pod-autoscale/
  title: Horizontal Pod Autoscaling
  checked: '2026-12-13'
  expect:
  - average utilization
  - resource requests
- url: https://sre.google/workbook/monitoring/
  title: Google SRE Workbook, Monitoring
  checked: '2026-12-13'
  expect:
  - percentiles
  - trends in resource usage or service health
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

:::brief Scenario
A media company runs a Kubernetes platform shared by editorial, streaming, and analytics teams. The monthly infrastructure bill rose, yet streaming requests still have high tail latency during evening peaks. The platform group needs to decide whether to right-size requests, change autoscaling, or add capacity without sacrificing the service objective.
:::

## What you need to know

### Efficiency is useful work under a service constraint

Platform efficiency is not simply low CPU use or a smaller node pool. A low-utilization platform may have excess capacity, but it may also be protecting a latency-sensitive service against a predictable peak. High utilization can reduce cost per unit of work until contention, queueing, throttling, or failed scheduling harms users. Evaluate resource use alongside the workload's output and service performance.

Kubernetes resource requests influence scheduling and provide a declared amount of CPU or memory needed by a container. Limits constrain resource consumption according to Kubernetes behavior for that resource. A pod's request is part of the scheduling and accounting model, while observed usage is what the workload actually consumes over time. When requests are far above sustained use, schedulable capacity can be stranded. When requests are too low, workloads compete for a smaller declared share and can experience pressure. Memory also needs careful treatment because an exceeded memory limit can lead to termination rather than gradual CPU-style throttling.

### Collect measurements with context

A metric should identify what was measured, for which workload, and over what interval. Useful views include requested versus observed CPU and memory, pending pods, node pressure, throughput, and latency percentiles. Averages can hide short peaks. A service with acceptable median latency may still have poor 99th percentile latency during an evening burst.

Kubernetes observability describes metrics as a way to monitor resource usage and cluster behavior. The resource metrics pipeline supplies CPU and memory metrics used by mechanisms such as Horizontal Pod Autoscaling. It is not a full historical monitoring system. Operational efficiency reviews generally need retained time series and service-level views from a monitoring stack. Keep the data path and freshness visible, because stale or missing measurements can make an apparent low-use period misleading.

### Understand autoscaling signals

The Horizontal Pod Autoscaler adjusts a workload's desired replica count based on observed metrics and a target. For a resource utilization target, utilization is calculated relative to the relevant resource request. If a container does not define the request for the resource being evaluated, utilization for that metric can be undefined and the autoscaler cannot act on it as expected. Thus a percentage is not meaningful without knowing the configured request and the metric source.

Scaling replicas can help when more workload instances can process the work and the bottleneck is at the application tier. It does not create node capacity by itself. If new pods remain pending because the cluster has no schedulable capacity, the team must investigate node capacity or the cluster autoscaling layer. Conversely, adding nodes does not fix a serial database bottleneck or an inefficient query. Match the intervention to evidence about the constrained layer.

### Compare periods and preserve service quality

Use comparable periods that include normal and peak demand. Compare workload output, resource use, and service indicators before and after a request or scaling change. A deployment that reduces average CPU but worsens tail latency is not an efficiency win for a latency-sensitive service. A resource increase that restores latency may be justified, especially if the cost of a service failure exceeds the saved capacity.

Look for recurring patterns rather than reacting to one spike. Segment measurements by workload, node pool, and time of day where possible. Avoid high-cardinality labels such as request IDs, which make monitoring expensive and difficult to query. Keep a stable review dashboard and a drill-down path for diagnosis.

## How it works in practice

The platform team observes the streaming API over one week. Requests stay around 900 millicores per pod, while typical CPU use is 250 to 400 millicores. During the evening peak, CPU usage rises and the 99th percentile latency breaches the service objective. Several new pods also remain Pending while the node pool is full. The team separates two constraints: replica scaling can address application concurrency, but pending pods indicate the cluster also lacks schedulable capacity.

The team first validates that metrics are current and that requests are defined on every container used by the HPA metric. It inspects the autoscaler status and workload resource settings:

```shell
kubectl get hpa -n streaming
kubectl describe hpa streaming-api -n streaming
kubectl get deployment streaming-api -n streaming -o yaml
kubectl top pods -n streaming
kubectl get pods -n streaming --field-selector=status.phase=Pending
```

These commands provide complementary evidence. The HPA status reports observed and target metrics. The deployment manifest shows declared requests and limits. `kubectl top` provides a current resource view, not a long-term history. Pending pod details and events help identify scheduling constraints. The platform dashboard retains the historical latency and CPU series used for the weekly comparison.

Before lowering requests, the team checks resource use across peak periods and rollout windows. Suppose the stable weekly profile is as follows. These figures are illustrative measurements, and no universal target is implied.

| Signal | Baseline observation | Operational question |
| --- | --- | --- |
| CPU request | 900 millicores per pod | Is declared reservation consistently above observed demand? |
| Typical CPU | 250 to 400 millicores | Are samples representative of normal traffic only? |
| Peak CPU | 820 millicores | Does the workload approach its request during bursts? |
| Memory p95 | 1.4 GiB | Is memory stable, or does it grow between restarts? |
| 99th percentile latency | 740 ms during peak | Does the service objective fail even when averages look acceptable? |
| Pending replicas | 3 during evening burst | Is there enough schedulable node capacity for the desired replicas? |

The team tests a controlled change in a canary environment. It lowers the CPU request cautiously, keeps memory settings based on observed peak use, and verifies that the HPA can read its metric. It confirms the node pool can add capacity when pods cannot schedule. During a representative peak, it watches tail latency, errors, restarts, replica count, pending pods, and node pressure.

If the HPA scales replicas but latency remains high and database connection wait increases, adding more replicas may worsen contention. The team should inspect the database or connection pool rather than scale blindly. If replica count reaches the configured maximum while traffic and latency rise, the ceiling or downstream capacity may be limiting. If pods stay pending, the relevant signal is scheduling capacity rather than the HPA CPU target alone.

### Make the decision reversible

Record changed request values, the observation window, the service objective, and a rollback condition such as sustained tail-latency breach. Scope the change to one workload and compare it with baseline results.

## Comparison

| Evidence | What it describes | Good next question |
| --- | --- | --- |
| Resource request | Declared scheduling reservation and reference for utilization calculations | Is the request representative of workload demand? |
| Current resource sample | Approximate recent CPU and memory use | What does retained history show during peaks? |
| HPA target and status | Replica scaling response to configured metrics | Are metrics available, requests defined, and replicas within bounds? |
| Pending pods and events | Scheduling could not place requested replicas | Is node capacity or a placement constraint blocking progress? |
| Latency and error percentiles | User-facing behavior across request distributions | Did the capacity change preserve the service objective? |

### Worked diagnostic: don't lower requests from an average alone

The streaming API usually uses less CPU than its request, but the evening peak approaches that request while tail latency breaches the service objective and some new replicas remain Pending. These signals point to at least two questions: whether the workload can use more replicas, and whether the cluster can schedule them. Check that the HPA has current metrics and that every relevant container defines the request used for utilization. Inspect Pending pod events and retained peak-period measurements before right-sizing. If scaling adds replicas but the database connection wait increases, do not continue scaling blindly; investigate the downstream constraint. Any canary change should preserve a rollback condition tied to latency, errors, and scheduling, not merely lower average CPU.

:::predict The streaming service's typical CPU use is below its request, but peak use approaches it, p99 latency breaches the objective, and three replicas are Pending. Is reducing the request alone a supported fix?
No. The measurements show peak demand and a scheduling-capacity issue as well as a scaling question. Confirm metric freshness and HPA requests, inspect Pending pod events and peak history, then test a scoped reversible change while watching tail latency, errors, replicas, and node capacity.
:::

:::warning Common pitfalls
- Treating current CPU use as a complete efficiency history ignores peaks and workload seasonality. Review retained metrics across a representative interval.
- Lowering requests based only on average use can cause contention during bursts. Include peak demand, latency, and scheduling behavior.
- Assuming HPA creates compute capacity confuses replica count with cluster capacity. Check for pending pods and node autoscaling behavior.
- Reading utilization percentages without checking requests ignores the denominator. Confirm requests exist for the resource metric being used.
- Using average latency can hide a poor tail. Inspect percentiles and service objectives for user-facing impact.
- Reducing node count before checking resilience and peak headroom can turn a cost change into an outage. Test the change against recovery and peak conditions.
:::

:::exam-lens Exam focus
- Relate declared requests and observed usage when evaluating resource allocation.
- Interpret autoscaling metrics in light of requests, metric availability, and replica limits.
- Separate a workload replica bottleneck from insufficient node capacity or a downstream bottleneck.
- Evaluate efficiency with service performance, including latency distributions and errors.
- Use a representative before-and-after window and define a rollback condition for capacity changes.
:::

## Summary

- Efficiency balances resource use with useful workload output and service quality.
- Requests, limits, and observed use answer different operational questions.
- HPA depends on available metrics and configured resource requests for utilization signals.
- Pending pods, workload saturation, and tail latency help locate different constraints.
- Test right-sizing and scaling changes against peak behavior and a clear rollback condition.
