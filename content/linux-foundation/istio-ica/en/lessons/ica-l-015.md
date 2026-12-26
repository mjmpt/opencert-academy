---
id: ica-l-015
exam: istio-ica
exam_version: ICA curriculum released 2025-08-12
objective_ids:
- istio-ica-traffic-4
lang: en
title: Shift a service release with weighted routing
summary: Use weighted routes to expose a new workload version gradually while monitoring
  the effect.
origin: ai-draft
sources:
- url: https://istio.io/latest/docs/tasks/traffic-management/traffic-shifting/
  title: Traffic Shifting (Istio)
  checked: '2026-12-13'
  expect:
  - sequence of routing rules
  - migrated traffic
- url: https://istio.io/latest/docs/reference/config/networking/virtual-service/
  title: Virtual Service (Istio)
  checked: '2026-12-13'
  expect:
  - VirtualService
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
A regional ticketing company is replacing the inventory API behind `inventory.shop.svc.cluster.local`. Version 1 handles checkout reliably, while version 2 adds a new reservation path. The team wants a limited production exposure during a staffed change window, with a quick route change available if errors rise. It must keep both versions independently scalable and avoid treating pod counts as the traffic control.
:::

## What you need to know

### Weighted destinations

Istio can divide requests among destinations named in an HTTP route. The route lives in a `VirtualService`; each destination can identify a service and, when using versions within that service, a subset. The configured weights are relative values. A destination's share is its weight divided by the sum of weights in the route. Values therefore need not add to 100, although using totals of 100 makes a change easier for an operator to read.

For example, weights 95 and 5 describe the same proportions as 19 and 1. A destination with weight zero receives no traffic from that route. If a route has only one destination, it receives all traffic. Weighted routing controls selection among destinations for requests matching the route; it does not change the number of pods, guarantee an exact count in a small sample, or assess whether the application is healthy.

### Version identity and subsets

Kubernetes services commonly select pods by labels. Istio's `DestinationRule` can define named subsets whose label selectors identify versions, such as `stable` and `candidate`. A `VirtualService` can then send traffic to the same service host with a different subset. The subset names referenced by the route must correspond to definitions in the rule, and the pod labels must actually match those selectors. A typo or mismatched label can leave a destination without endpoints even though the YAML parses.

The route also needs a host that matches the service clients address. Fully qualified service names reduce ambiguity across namespaces. Keep the route and destination policy aligned with the same host, and inspect the deployed resources when the observed split differs from the intended one. A successful `kubectl apply` confirms that Kubernetes accepted the object, not that every proxy has a usable route or endpoint.

### Release progression and independent scaling

A canary progression changes weights in deliberate steps. The team might begin with a small candidate share, review request volume, latency, error rates, and business outcomes, then increase exposure if the evidence supports it. The exact increments and observation window belong to the service's risk and traffic profile. A five percent share may yield few requests for a low-volume API, so a percentage alone does not provide a meaningful sample.

Istio's weighted routing is separate from deployment scaling. Each version can have its own replica count and autoscaling behavior while the route controls the proportion directed to it. Scaling a candidate deployment does not by itself direct a chosen share to that candidate. Conversely, changing the route weight does not ensure the candidate has enough capacity. Capacity planning and request distribution are related decisions, but they use different controls.

### The control plane and data plane

The `VirtualService` describes routing intent. Istiod distributes configuration to Envoy proxies that handle the traffic. During rollout, check both the Kubernetes resource and proxy configuration or telemetry. A stale proxy, a route that is not selected, or a destination with no healthy endpoints can make actual behavior differ from the manifest. Traffic metrics should be segmented by destination or version where possible, so a rise in candidate errors is not hidden in an aggregate service graph.

Weighted request routing is not a promise that every client sees a fixed sequence or that all requests from one user remain on one version. If the application requires session affinity, evaluate the relevant routing and application behavior separately. Do not infer persistence from a percentage split. The objective here is to configure the distribution between destinations and interpret the rollout safely.

## How it works in practice

Assume the service pods carry `app: inventory` and version labels `stable` or `candidate`. First verify those labels and the service endpoints. Then define the subsets and route. This sample makes the candidate receive five percent of matching HTTP traffic:

```yaml
apiVersion: networking.istio.io/v1
kind: DestinationRule
metadata:
  name: inventory
  namespace: shop
spec:
  host: inventory.shop.svc.cluster.local
  subsets:
  - name: stable
    labels:
      version: stable
  - name: candidate
    labels:
      version: candidate
---
apiVersion: networking.istio.io/v1
kind: VirtualService
metadata:
  name: inventory
  namespace: shop
spec:
  hosts:
  - inventory.shop.svc.cluster.local
  http:
  - route:
    - destination:
        host: inventory.shop.svc.cluster.local
        subset: stable
      weight: 95
    - destination:
        host: inventory.shop.svc.cluster.local
        subset: candidate
      weight: 5
```

Review the namespace, host, labels, and subset names against the live service before applying. Save the change with the release ticket and use the team's normal review process. Then inspect the route and watch version-specific telemetry. If the candidate behaves as expected and receives enough representative requests, a later revision can raise its weight. To promote it fully, set stable to zero and candidate to 100, or leave only the candidate as the destination. The Istio traffic shifting task demonstrates progression from a split to all traffic on the new version.

If the candidate triggers errors, return its weight to zero and direct the route to stable. This is a routing rollback; it does not roll back an incompatible database migration, undo writes already made, or remove candidate pods. Plan data compatibility and application rollback independently. After changing the route, confirm that proxies received the updated configuration and that requests again reach the intended version.

When a route uses weights 80 and 20, the intended distribution is four-fifths and one-fifth over an appropriate sample. It is not a guarantee that every consecutive five requests contain exactly one candidate request. Short windows, low volume, retries, or uneven client request rates can make observed counts fluctuate. Compare a sufficiently representative window and use per-version metrics rather than assuming a single small sample disproves the configuration.

## Comparison

| Control | What it changes | What it does not establish |
|---|---|---|
| VirtualService route weight | Relative share sent to each matching destination | Candidate health or capacity |
| Deployment replica count | Number of workload instances available | Desired percentage of requests |
| DestinationRule subset | Which labeled endpoints represent a version | The share assigned to that version |
| Application rollback | Code or data behavior, depending on deployment process | Immediate proxy route distribution unless route is changed |

:::warning Common pitfalls
- **Scaling pods instead of shifting requests.** More replicas affect available capacity, not the configured version share. Change the route weights for distribution.
- **Assuming the sum must equal 100.** Weights are relative. A total of 100 is clearer for people, but proportions come from each value divided by the sum.
- **Routing to a nonexistent subset.** Check the `DestinationRule` subset name and matching pod labels before the change window.
- **Treating a small sample as an exact ratio.** A percentage is a distribution target across requests, not a fixed sequence. Inspect a sufficient sample and per-version metrics.
- **Calling a route rollback a complete release rollback.** It changes where new matching requests go. Handle database changes, in-flight work, and candidate capacity separately.
:::

:::predict During a checkout release, a 20 percent canary shows 6 percent 5xx responses while the stable subset remains at 0.2 percent; request volume is balanced and the new pods pass readiness. What should the change owner do next?
Pause the weight increase and compare canary logs, dependency calls, and version-specific configuration with stable before deciding to roll back. The evidence shows a higher error rate specific to the new subset, but readiness only proves the configured probe passes. A broad rollback is a reasonable protection if impact is active, while the diagnosis should still test whether a dependency or canary-only setting explains the difference. Do not shift more traffic based on readiness alone.
:::

:::exam-lens Exam focus
- Identify `VirtualService` as the resource that assigns traffic shares to destinations.
- Calculate a relative share from the configured weights.
- Distinguish route weight from deployment replica scaling.
- Match subset references to `DestinationRule` definitions and workload labels.
- Describe a canary progression and the limits of a routing rollback.
:::

## Summary

- HTTP route weights divide matching requests proportionally among destinations.
- A zero weight excludes that destination from the route's traffic.
- Subsets name endpoint groups, while a VirtualService chooses their shares.
- Replica counts and traffic weights solve different operational problems.
- Observe version-specific health and capacity before increasing exposure.
- A route rollback redirects traffic but does not reverse data or code changes.
