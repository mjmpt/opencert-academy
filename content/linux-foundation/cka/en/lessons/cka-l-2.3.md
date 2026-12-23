---
id: cka-l-2.3
exam: cka
exam_version: "CKA Curriculum v1.37 competencies; exam environment Kubernetes v1.37"
objective_ids: [cka-2.3]
lang: en
title: "Workload autoscaling with HorizontalPodAutoscaler"
summary: "Configure HorizontalPodAutoscaler targets, metrics, and scaling behaviour for Deployments."
origin: ai-draft
sources:
  - url: https://v1-37.docs.kubernetes.io/docs/concepts/workloads/autoscaling/horizontal-pod-autoscale/
    title: "Horizontal Pod Autoscaling (Kubernetes v1.37)"
    checked: 2026-12-23
    expect: ["missing metrics", "stabilizationWindowSeconds"]
  - url: https://v1-37.docs.kubernetes.io/docs/tasks/run-application/horizontal-pod-autoscale-walkthrough/
    title: "HorizontalPodAutoscaler walkthrough (Kubernetes v1.37)"
    checked: 2026-12-23
    expect: ["php-apache", "metrics-server"]
review:
  expert: { by: "", date: "" }
  second: { by: "", date: "" }
status: draft
---

:::brief Performance ticket: scale the web workers during a report burst
An internal reporting site runs as a Deployment in `stage`. The team wants two to six replicas based on CPU utilization. A new autoscaler shows an unknown CPU target. The operator must identify whether the metrics pipeline is broken or the workload is missing a required request, then verify what happened as load rose and fell. The change ticket asks for the target, actual replica count and the reason for any pending Pod.
:::

## Follow the controller from metrics to replica count

A HorizontalPodAutoscaler (HPA) updates a workload's desired replica count through its scale interface. A Deployment still owns its ReplicaSets, and the scheduler still places the Pods. An HPA does not add memory or CPU to existing Pods. If the autoscaler requests more replicas and the cluster has no eligible capacity, some of the new Pods can remain Pending even though the autoscaler is working.

For CPU utilization, the controller compares CPU use with the containers' CPU requests. A Pod using `200m` while requesting `400m` is at 50 percent utilization. A request is the denominator here. The limit controls a different aspect of container resource usage. When a relevant container lacks a CPU request, utilization for that Pod is undefined. Check every container in the workload that is included in the Pod CPU metric, including sidecars. A working Metrics API is also necessary for the resource utilization example. Custom and external metrics require other APIs and adapters.

| Symptom | Read first | What it distinguishes |
|---|---|---|
| Current CPU metric is unknown | `kubectl describe hpa` and `kubectl top pods` | Metric collection failure versus an incomplete resource request |
| Desired count is higher than ready count | Deployment and Pod events | Successful scale recommendation versus scheduling or startup failure |
| Replicas stay at the maximum | HPA conditions and actual load | Replica cap versus an unavailable metric |
| Replicas do not shrink immediately after load drops | HPA behavior and recent recommendations | Stabilization versus a failed scale operation |

## Use the upstream HPA manifest with a different scale range

The Kubernetes [HPA walkthrough](https://v1-37.docs.kubernetes.io/docs/tasks/run-application/horizontal-pod-autoscale-walkthrough/#autoscaling-on-multiple-metrics-and-custom-metrics) includes an `autoscaling/v2` example for `php-apache`. The adaptation below uses a sandbox Deployment named `report-web`, a 60 percent target and a two-to-six replica range. Start with a Deployment of that name in `stage`, configure CPU requests on its Pod template, and confirm the Resource Metrics API is working. This manifest creates an HPA, not the target Deployment.

```yaml
apiVersion: autoscaling/v2
kind: HorizontalPodAutoscaler
metadata:
  name: report-web
  namespace: stage
spec:
  scaleTargetRef:
    apiVersion: apps/v1
    kind: Deployment
    name: report-web
  minReplicas: 2
  maxReplicas: 6
  metrics:
    - type: Resource
      resource:
        name: cpu
        target:
          type: Utilization
          averageUtilization: 60
  behavior:
    scaleDown:
      stabilizationWindowSeconds: 180
```

The stabilization window is explicit in the ticket. During scale-down, the controller considers recent recommendations rather than immediately selecting the lowest new recommendation. That gives the site a chance to absorb another burst without replacing Pods unnecessarily. The replica range and stabilization window address different operational risks. The range bounds the count. The window reduces the impact of short metric drops.

The basic estimate multiplies the current count by the current-to-target metric ratio and rounds up. For three ready replicas averaging 90 percent utilization with a 60 percent target, the idealized recommendation is `ceil(3 × 90 / 60)`, or five. Assume valid metrics for all Pods and no other constraint for that calculation. The real controller can adjust the result based on tolerance, Pod readiness, missing metrics, the replica bounds and configured scaling policies. With multiple metrics it evaluates each metric separately and generally takes the largest recommendation. If a metric fails and the available metrics only recommend shrinking, Kubernetes can skip that shrink.

## Select the evidence before changing the autoscaler

```oca-lab
{
  "id": "cka-l-2-3-hpa-evidence",
  "type": "branch",
  "title": "Diagnose an unknown CPU utilization target",
  "prompt": "The reporting site's HPA shows unknown CPU utilization. Pick the next check and follow the result.",
  "trademark": "Browser simulation based on Kubernetes documentation. Kubernetes is a trademark of The Linux Foundation. OpenCert Academy is not affiliated with The Linux Foundation.",
  "start": "metric",
  "nodes": {
    "metric": {
      "prompt": "The HPA cannot calculate its current CPU utilization. Which evidence separates data collection from a workload configuration error?",
      "choices": [
        {"label": "Check Pod metrics and describe the HPA", "next": "request", "verdict": "best", "outcome": "Pod CPU measurements are present", "explain": "The HPA events report a missing CPU request on the proxy sidecar."},
        {"label": "Raise the maximum replica count", "verdict": "avoid", "outcome": "CPU utilization is still unknown", "explain": "Changing the cap cannot supply a missing CPU request or metric."}
      ]
    },
    "request": {
      "prompt": "The sidecar has no CPU request in the admitted Pod shown in the ticket. What change should the team validate?",
      "choices": [
        {"label": "Set a measured CPU request in the template and check new Pods", "verdict": "best", "outcome": "The autoscaler can evaluate CPU utilization", "explain": "After replacement Pods become ready and the metrics arrive, verify the HPA's measured percentage and desired replica count."},
        {"label": "Keep the template and watch only Deployment availability", "verdict": "avoid", "outcome": "Ready Pods do not resolve the denominator", "explain": "Availability alone cannot establish that the requested utilization metric is defined."}
      ]
    }
  }
}
```

## Verify scale decisions and confirm capacity

In the sandbox, save the manifest as `report-hpa.yaml`. Apply it, check the HPA's scale target and use the selector that belongs to the Deployment when inspecting Pods. `kubectl top` requires the metrics API. Seeing measurements there helps show that the API can serve Pod CPU data. It does not show that the HPA can compute the utilization target from the Pod request values.

```bash
kubectl apply -f report-hpa.yaml
kubectl -n stage get hpa report-web
kubectl -n stage describe hpa report-web
kubectl -n stage top pods
kubectl -n stage get deployment report-web
```

If the Deployment's current replica count rises but expected Pods never become ready, look at its ReplicaSets and Pod conditions. CPU and memory requests, taints and placement requirements can all affect scheduling. Use scheduling events before changing the autoscaling threshold. When load falls, account for the configured stabilization window. Keep a timeline of load, utilization, desired replicas and ready replicas, because a single snapshot may show a change that is still in progress.

When a delivery tool owns the Deployment manifest, coordinate changes to the replica field. Reapplying a fixed `replicas` value can fight automated scaling. The Kubernetes walkthrough describes removing that field from a manifest managed alongside the HPA. Evaluate how the deployment tool will apply the change and check resulting capacity. Do not remove resource requests simply to leave room for more replicas. They are part of both scheduler placement and utilization calculation.

## Trace an HPA event across two observation windows

Before a load test, record the starting replica count, the resource requests on the actual Pods, and the HPA target. Run only a controlled load test in the approved sandbox. During the test, record the traffic rate and the HPA's measured utilization. Estimate the scale recommendation using the documented formula, then compare it with the controller's desired replica count. If the count is limited, inspect which condition or behavior rule constrained it. The raw recommendation is useful evidence, but it does not replace the real controller decision.

As the load falls, watch a second observation window. For example, after a brief pause immediately following a peak, the new recommendation can be two replicas while the HPA retains a higher recent recommendation. With the example's three-minute scale-down stabilization window, the earlier high recommendation still influences scaling until it ages out. Check again after that observation period. If the load has recovered, you may never see a scale-down at that time. The behavior prevents quick churn when the next traffic burst arrives.

Record the count that the scale target reports separately from the Pods that can answer requests. If the current count rose from three to five but only three Pods are available, derive the next check from events for the two missing or unready Pods. A failed quota check can block Pod creation. Failed scheduling can leave admitted Pods Pending. A slow startup check can keep scheduled Pods unready. Each condition belongs to a different layer, so a change to the HPA target alone is unlikely to resolve all three.

Avoid adding a memory metric as a guess when CPU data is absent. First verify the intended service objective, obtain metrics for the selected signal, and confirm the request against which utilization is calculated. After modifying the metric, repeat the same planned observation rather than comparing independent load patterns.

:::exam-lens Separate a scaling decision from actual service capacity
Check `scaleTargetRef`, metric type, target, limits and events. Confirm the desired count changes when expected, then confirm the Pods become ready and the service handles the test traffic.
:::
