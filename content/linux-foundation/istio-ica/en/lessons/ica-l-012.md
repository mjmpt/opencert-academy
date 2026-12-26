---
id: ica-l-012
exam: istio-ica
exam_version: ICA curriculum released 2025-08-12
objective_ids:
- istio-ica-traffic-2
lang: en
title: Combine ordered matches and route destinations safely
summary: Design precise mesh routing rules and verify how matches select destinations.
origin: ai-draft
sources:
- url: https://istio.io/latest/docs/tasks/traffic-management/request-routing/
  title: Request Routing (Istio)
  checked: '2026-12-13'
  expect:
  - PathPrefix
- url: https://istio.io/latest/docs/concepts/traffic-management/
  title: Traffic Management Concepts (Istio)
  checked: '2026-12-13'
  expect:
  - VirtualService
  - routing rules
- url: https://istio.io/latest/docs/tasks/traffic-management/traffic-shifting/
  title: Traffic Shifting (Istio)
  checked: '2026-12-13'
  expect:
  - Apply weight-based routing
  - approximately 50% of the time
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
A healthcare software team operates an internal `records` API with a stable workload and a newly deployed `v2` workload. During a scheduled change window, the team must send requests marked for a new client to `v2`, keep legacy clients on the stable workload, and preserve a safe default for all other requests. The change needs to be reversible by editing one routing resource.
:::

## What you need to know

### Model each decision explicitly

An Istio `VirtualService` can express several HTTP routes for a host. Each route can contain one or more match blocks and one or more destinations. Matches are evaluated in the order written, so route ordering carries operational meaning. Put the narrowest intended condition before broad conditions, and keep a final route for traffic that should follow the default behavior.

An HTTP route can combine conditions such as URI, method, and header values. Multiple fields within one match block describe a request that must satisfy those conditions together. Multiple match blocks under a route provide alternatives. This distinction matters: combining a path and a header in one block is narrower than listing them as separate alternatives. Read the YAML structure carefully instead of assuming every condition is implicitly combined.

A route destination identifies a host, and it may identify a port or subset. The service host normally remains stable while subsets distinguish endpoint groups. The subset is declared in a `DestinationRule`, where labels select workload instances. A route that names a subset that does not exist can be accepted by the API but fail to deliver traffic as intended. Validate both resources as one change.

### Keep routing and traffic shifting distinct

Weighted destinations distribute matching requests among multiple destinations. This is traffic shifting, often used when progressively introducing a new version. A match can narrow which callers participate in the shift, while weights control the distribution among the listed destinations. Weights express proportions, not a guarantee that every small batch of requests has an exact ratio.

Header-based selection is useful for targeted validation, such as a designated client or tester. It should not be confused with a production percentage rollout. A header can be supplied by a caller, so any security decision must be enforced through an authentication or authorization mechanism. Weighted routing also does not replace health checks or application monitoring. Operators should watch error rates and latency before increasing exposure.

### Choose the intended request context

Hosts determine which service names the route applies to. A rule for `records.health.svc.cluster.local` is not automatically a rule for every similarly named service in another namespace. Explicit service names reduce ambiguity in reviews. If a `VirtualService` is intended for mesh traffic only, leave gateway attachment consistent with that intention. Gateway attachment changes the contexts in which routing rules are used.

The protocol matters as well. HTTP routing supports path, header, and method attributes. TCP routing works at the connection level and does not inspect HTTP paths. A request to an HTTP application can still be treated as opaque TCP if its service port is not identified correctly. Before investigating match syntax, confirm the protocol and port declaration.

## How it works in practice

The records team has a `records` Service in namespace `health`. Its stable pods carry `track: stable`, and new pods carry `track: v2`. A `DestinationRule` defines those subsets. The first routing stage sends a marked client to the new subset. The next route sends all remaining requests to stable:

```yaml
apiVersion: networking.istio.io/v1
kind: VirtualService
metadata:
  name: records-routing
  namespace: health
spec:
  hosts:
    - records.health.svc.cluster.local
  http:
    - match:
        - headers:
            x-client-channel:
              exact: pilot
      route:
        - destination:
            host: records.health.svc.cluster.local
            subset: v2
            port:
              number: 8080
    - route:
        - destination:
            host: records.health.svc.cluster.local
            subset: stable
            port:
              number: 8080
```

This arrangement is deterministic for the matched header and gives other clients a stable destination. For a percentage-based rollout, the team can instead give one route two destinations with weights, after defining the subsets. For example, a weight of 10 for `v2` and 90 for `stable` expresses a 10 to 90 split among requests that reach that route. It does not mean that ten of every hundred requests are guaranteed to use `v2` in every short time interval.

The change process is part of correctness. The operator checks that the subset selectors match the workload labels, applies the `DestinationRule`, then applies the `VirtualService`. They inspect both resources and run analysis before using test clients. In a lab, representative commands could be:

```sh
kubectl apply -f records-destination.yaml
kubectl apply -f records-routing.yaml
istioctl analyze -n health
kubectl get destinationrule,virtualservice -n health
```

The team then sends two controlled requests: one with the `pilot` header and one without it. It observes the destination through application logs or proxy telemetry. If both go to stable, check whether the actual request hostname matches the `hosts` entry and whether the header is spelled and cased as expected by the client and configuration. If the marked request fails, inspect the subset definition and endpoints before changing route order.

Rollback is a routing edit. The team can remove the specialized route or direct it to stable, then apply and confirm the resulting configuration. Removing the `v2` deployment before updating routes risks leaving a destination reference with no endpoints. Coordinate routing rollback and workload cleanup as one change plan.

### Comparison: targeted match versus weighted route

| Need | Match design | Destination design | Main validation |
|---|---|---|---|
| Test a new version with a controlled caller | Header exact match | One `v2` subset | Confirm only intended clients set the header |
| Send a portion of matching traffic to a new version | Broad or scoped match | Stable and `v2` with weights | Observe actual volume, errors, and latency |
| Keep all ordinary traffic on current version | Catch-all after specific rules | Stable subset | Confirm the default route is last |
| Separate HTTP paths by API version | URI exact or prefix match | Selected service or subset | Test both matching and nonmatching paths |

### Debug in a fixed order

Start with what the client actually sends: destination host, port, path, method, and headers. Compare those values with the `VirtualService` host and ordered route list. Next verify the selected destination host, port, and subset. Then inspect the `DestinationRule` selector and Kubernetes endpoints. This sequence keeps the investigation focused on one decision at a time.

If the resource includes multiple match blocks, test each alternative separately. If a single match contains several fields, send a request satisfying every required field. A failed test may be caused by a route that is too narrow rather than a broken proxy. For weighted routes, several observed requests may not reveal the intended proportions. Generate enough representative traffic and use telemetry that identifies the destination version.

:::predict During a records API change, requests with x-client-ring: preview and /v2/search reach the stable workload; the VirtualService places an unqualified /v2 prefix route before the header-specific route, and the rollback request must affect routing only. What is the safest correction?
Reorder the routes so the combined preview header and /v2/search match is evaluated first, direct it to the v2 destination, and retain the stable default afterward. Then test preview, legacy, and unmatched requests independently. The observed stable response fits an earlier broad match, not necessarily a failed v2 deployment. A routing-only change is reversible in the VirtualService and avoids altering workload labels or the Kubernetes Service.
:::

:::warning Common pitfalls
- **Writing a broad route before a specialized route.** Specific traffic can fall through the wrong decision. Order the rules deliberately.
- **Confusing alternatives with combined conditions.** Check whether conditions share one match block or sit in separate blocks.
- **Referencing an undefined subset.** Create the `DestinationRule` subset and ensure pod labels satisfy its selector.
- **Assuming a weight is an exact short-window count.** Treat it as a distribution target and validate over representative volume.
- **Using a caller header as a security boundary.** Use identity and policy controls for authorization decisions.
- **Deleting a version before removing its route.** Update routing first and confirm no active rule targets the retiring subset.
:::

:::exam-lens Exam focus
- Determine which ordered route matches a given host, path, header, and method.
- Explain how match blocks represent combined conditions or alternatives.
- Distinguish targeted request routing from weighted traffic shifting.
- Trace a subset destination to its `DestinationRule` selector and workload labels.
:::

## Summary

- Route order and YAML structure determine which requests match.
- A match can narrow traffic before a route chooses its destination.
- Subsets require a matching `DestinationRule` and workload labels.
- Weights describe a distribution across destinations, not an exact short-term count.
- Validate requests, selected destinations, and rollback behavior during the change window.
