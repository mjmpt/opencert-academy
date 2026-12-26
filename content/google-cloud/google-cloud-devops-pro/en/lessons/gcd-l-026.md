---
id: gcd-l-026
exam: google-cloud-devops-pro
exam_version: Exam guide live November 23, 2026
objective_ids:
- gcd-3.2
lang: en
title: Autoscaling and continuous service improvement
summary: Autoscaling and continuous service improvement. Apply the operational controls through evidence, bounded
  changes, and measured feedback.
origin: ai-draft
sources:
- url: https://docs.cloud.google.com/kubernetes-engine/docs/concepts/horizontalpodautoscaler
  title: Horizontal Pod autoscaling
  checked: '2026-12-13'
  expect:
  - Horizontal Pod autoscaling doesn’t change the number of nodes
  - custom metrics
  - external metrics
- url: https://docs.cloud.google.com/kubernetes-engine/docs/how-to/horizontal-pod-autoscaling
  title: Configuring horizontal Pod autoscaling
  checked: '2026-12-13'
  expect:
  - automatically scale workload replicas
  - custom and external metrics
- url: https://docs.cloud.google.com/run/docs/about-instance-autoscaling
  title: About instance autoscaling in Cloud Run services
  checked: '2026-12-13'
  expect:
  - Cloud Run autoscaling adjusts the number of container instances
  - custom CPU and concurrency targets
  - maximum instances limit is a limit for each revision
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
A media processing team runs an image metadata API on GKE. Its morning imports create bursts, but the service also slows during ordinary traffic because Pods wait on a third-party metadata endpoint. The on-call team needs to choose an autoscaling signal, preserve service stability, and turn each incident into a better capacity model.
:::

## What you need to know

### Choose a signal that matches demand
Autoscaling automates one response to changing demand. It does not decide whether the application is healthy, whether a dependency can absorb more requests, or whether the forecast was realistic. A useful scaling policy connects a measurable signal to a workload action and includes a safe operating range. The signal should move before users experience sustained failure, while avoiding constant oscillation caused by noisy measurements.

In GKE, HorizontalPodAutoscaler (HPA) changes the replica count of a scalable workload such as a Deployment. It can use CPU or memory utilization, custom metrics, or external metrics. A custom metric can represent requests or writes per second. An external metric can represent work outside the cluster, such as a Pub/Sub backlog. The right signal depends on the limiting resource. CPU is useful for compute-bound tasks. Queue depth or oldest-message age may better represent asynchronous work. Request concurrency can help a service whose work per request is stable.

HPA does not change the number of cluster nodes. If an HPA requests more Pods than current nodes can schedule, Pods can remain pending until capacity becomes available. GKE Standard cluster autoscaling can resize node pools to fit unschedulable workload demand, subject to configured node pool limits and constraints. The two controllers solve separate layers of the capacity problem. A workload can have an HPA that asks for replicas and a cluster autoscaler that supplies nodes, but neither can overcome quota limits or incompatible scheduling constraints.

### Stability, requests, and dependencies
Resource requests influence how Kubernetes places Pods and how utilization based on requested CPU or memory is interpreted. If requests are far below observed needs, a target percentage can lead to undesirable decisions. If requests are much higher than actual needs, placement can become inefficient. Set requests from measurement and validate them under representative load. Limits and application behavior also matter: a CPU-throttled container or memory pressure can produce symptoms that an HPA signal alone does not fix.

Scaling has a delay. A metric must be collected, a controller must decide, a Pod must be scheduled, and the application must become ready. If node capacity is also needed, node startup adds more delay. A burst can outpace that chain. For predictable events, pre-provisioning or a tested warm baseline can complement autoscaling. For sudden, short spikes, admission control, queueing, caching, or load shedding may protect core transactions better than unlimited replicas.

Dependencies define a ceiling. In the scenario, each new API Pod could create more outbound calls to the metadata provider. Scaling replicas might reduce local queueing while exhausting the provider’s rate allowance. The team should use bounded concurrency, caching, retries with backoff, and circuit-breaking behavior as appropriate to the application, then define the maximum safe replica count. Autoscaling should not turn a dependency slowdown into a retry storm.

### Compare policy choices

| Signal or control | Measures | Good fit | Check before use |
|---|---|---|---|
| CPU utilization | Compute pressure against requests | CPU-bound synchronous work | Correct requests and throttling |
| Custom request metric | Application demand or saturation | Network or I/O bottleneck | Metric quality and adapter health |
| External queue metric | Work waiting outside the cluster | Asynchronous consumers | Backlog age and downstream throughput |
| Cluster autoscaling | Node capacity for scheduled Pods | Standard cluster capacity gap | Quotas, node pool bounds, scheduling rules |

## How it works in practice

The team starts by separating the morning import queue from interactive API traffic. It records queue size, oldest-message age, per-Pod processing rate, CPU, memory, outbound request rate, and provider errors. A load test establishes how many messages each Pod can process before latency or provider errors rise. It then chooses an external backlog metric for the worker Deployment and sets a maximum replica count below the provider’s safe request ceiling.

A simplified HPA shape illustrates the intent; the actual metric source must be configured and available to the cluster:

```yaml
apiVersion: autoscaling/v2
kind: HorizontalPodAutoscaler
metadata:
  name: metadata-worker
spec:
  scaleTargetRef:
    apiVersion: apps/v1
    kind: Deployment
    name: metadata-worker
  minReplicas: 2
  maxReplicas: 18
  metrics:
  - type: External
    external:
      metric:
        name: backlog_messages
      target:
        type: AverageValue
        averageValue: "40"
```

The team confirms the external metric is reported and the HPA shows a current metric before relying on it. It observes how quickly replicas increase, whether the node pool can schedule them, and whether the queue age falls. If HPA reports unavailable metrics, it investigates the metrics pipeline. An HPA does not scale down based on missing metrics, so missing observations should not be mistaken for a healthy low-demand signal.

The team then runs a controlled test. It increases input at a known rate, observes HPA decisions and pending Pods, and verifies node scaling separately. It stops before the provider’s limit. A second test simulates provider slowdown. In that case, the queue should grow visibly and the worker should limit outbound concurrency rather than add uncontrolled pressure. The on-call playbook names the metric, dashboard, controller events, and safe manual action.

Continuous improvement closes the loop. After a peak, compare forecast and actual arrivals, time to scale, queue age, error budget consumption, and cost drivers. Ask whether the chosen signal moved early enough. Look for workload changes, such as larger payloads or slower dependency responses, that invalidate the prior model. Update requests, metric thresholds, replica limits, or architecture through review. Preserve a clear record of what changed and the evidence used to change it.

Lifecycle planning also includes graceful retirement. Before removing a workload or changing its scaling policy, identify its owner, callers, data flows, dashboards, alerts, and rollback path. A service with no recent traffic may still serve a scheduled job or emergency route. Use observed usage and dependency maps to confirm the lifecycle decision. For a decommission, communicate the date, verify consumers have moved, and remove obsolete permissions and alerts only after the service is no longer needed. This prevents a cost optimization from becoming an unnoticed outage.

:::warning Common pitfalls
- **Scaling on a convenient metric instead of the bottleneck.** Validate the metric against latency, queue age, and dependency behavior.
- **Assuming HPA creates nodes.** Track pending Pods and node-pool capacity as separate signals.
- **Ignoring metric availability.** Verify the current value and adapter before depending on custom or external metrics.
- **Setting no upper bound.** Establish a safe ceiling based on quota and dependency throughput.
- **Treating one successful load test as a forecast.** Revisit the model when request mix or dependencies change.
:::

:::exam-lens Exam focus
- Match CPU, custom, and external metrics to workload behavior.
- Distinguish application replica scaling from infrastructure capacity scaling.
- Identify scheduling, quota, and dependency limits that constrain autoscaling.
- Use post-incident measurements to revise the scaling model.
:::

:::predict GKE CPU utilization stays below target while queue age and request latency rise whenever the third-party metadata endpoint slows; Pods are not CPU-bound and replica count is at its configured maximum. Should the team lower the CPU target to force more replicas?
No. The evidence points to downstream wait and a maximum-replica ceiling, not CPU pressure. First inspect concurrency, queueing, endpoint latency, and safe downstream capacity; then choose a scaling signal that reflects pending work and adjust the cap only within quota and dependency limits. Lowering a CPU target may add Pods without improving blocked requests and could increase pressure on the dependency. Validate with a controlled load window.
:::

## Summary

- HPA adjusts replicas based on configured resource or application signals.
- Node scaling and Pod scaling operate at different layers.
- Metrics must be available, representative, and linked to a real bottleneck.
- Bound scale using downstream capacity and quotas.
- Treat every traffic event as evidence for the next capacity review.
