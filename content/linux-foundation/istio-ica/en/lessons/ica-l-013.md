---
id: ica-l-013
exam: istio-ica
exam_version: ICA curriculum released 2025-08-12
objective_ids:
- istio-ica-traffic-3
lang: en
title: Shape service traffic with DestinationRule subsets
summary: Define service-wide and version-specific destination policies, then connect
  subsets to routing rules.
origin: ai-draft
sources:
- url: https://istio.io/latest/docs/reference/config/networking/destination-rule/
  title: DestinationRule reference (Istio)
  checked: '2026-12-13'
  expect:
  - outlier detection
- url: https://istio.io/latest/docs/concepts/traffic-management/
  title: Traffic management concepts (Istio)
  checked: '2026-12-13'
  expect:
  - VirtualService
  - routing rules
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
A regional online retailer runs the `catalog` service in Kubernetes. A new build is deployed beside the stable build, and the release team wants a route for a small internal test group. The team also needs a service-wide balancing policy and a separate connection limit for the candidate version. The route and the destination policy must agree on the service name and subset name.
:::

## What you need to know

### Routing and destination policy have separate jobs

Istio separates selection of a destination from policies applied to that destination. A `VirtualService` matches requests and sends them to a service, optionally naming a subset. A `DestinationRule` describes subsets of a service and configures policies for the service or its subsets. The destination rule is evaluated after virtual service routing, so it operates on the resolved destination. This distinction matters during troubleshooting. If a request goes to the wrong service, inspect routing. If it reaches the intended service but uses an unexpected load balancing or connection policy, inspect the destination rule.

The `host` in a destination rule identifies a service known to the mesh service registry. Kubernetes short names are interpreted relative to the namespace where the destination rule resides. A rule called `catalog` in namespace `shop` means `catalog.shop.svc.cluster.local`, even if the intended service lives elsewhere. Prefer the fully qualified service name when namespaces make interpretation unclear. A misspelled or unknown host does not create a service, and rules for hosts absent from the registry are ignored.

### Service policies and subsets

A service-level `trafficPolicy` applies across the destination service. It can configure load balancing, connection pools, outlier detection, TLS, and other supported traffic settings. Subsets are named groups of endpoints, commonly selected by Kubernetes labels such as `version: stable` or `version: candidate`. A subset can override selected service-level policy fields. Fields not overridden retain the applicable parent policy, subject to the specific API behavior of nested and port-level settings.

Defining a subset does not send traffic to it. A route must name that subset. This prevents a frequent mistaken assumption that adding a `candidate` subset automatically diverts a percentage of requests. The route owns the traffic decision. The destination rule gives the route a named endpoint group and an optional set of policies for it.

### Scope and precedence

Destination rules are resolved through namespace visibility rules. By default, a rule is exported to all namespaces unless `exportTo` narrows visibility. A rule in another namespace may be the rule considered for a client, depending on the resolution hierarchy and visibility. When a policy appears ignored, check where the client workload runs, where the destination rule is stored, the rule's host, and its export scope.

Policy can be specified at the service level, subset level, and destination port level. Port-level settings target a port on the destination service and override destination-level settings for that port. The reference warns that omitted fields in a port-level override take defaults rather than inheriting the destination-level values. Avoid assuming that a small port override merges every parent field. Declare the settings needed for that port explicitly and verify the resulting proxy configuration.

### Choose the policy that matches the symptom

Load balancing controls how eligible endpoints receive requests. Connection pool settings constrain upstream connection and request behavior. Outlier detection removes unhealthy hosts from the load balancing pool according to configured failure observations. These controls act at different points. A low connection ceiling can cause local rejection under load even when endpoints are healthy. Outlier detection can reduce the available endpoint pool after failures. Neither is a substitute for route matching or version selection.

| Need | DestinationRule area | What it changes |
|---|---|---|
| Prefer a balancing algorithm for the service | `trafficPolicy.loadBalancer` | Endpoint selection behavior |
| Set a different policy for one version | Subset `trafficPolicy` | Behavior after a route selects that subset |
| Limit upstream connection volume | `connectionPool` | Connection and pending request capacity |
| Evict failing endpoints temporarily | `outlierDetection` | Membership in the usable load balancing pool |
| Change policy for one service port | `portLevelSettings` | Port-specific policy with override semantics |

## How it works in practice

The release engineer labels the stable and candidate Deployments. The example uses a service in namespace `shop`, and the destination rule is also in `shop`. A VirtualService routes the internal test header to the candidate subset. All other requests use stable. A service-wide policy uses `LEAST_REQUEST`, while the candidate gets a bounded connection pool for the database-backed preview workload.

```yaml
apiVersion: networking.istio.io/v1
kind: DestinationRule
metadata:
  name: catalog
  namespace: shop
spec:
  host: catalog.shop.svc.cluster.local
  trafficPolicy:
    loadBalancer:
      simple: LEAST_REQUEST
  subsets:
  - name: stable
    labels:
      version: stable
  - name: candidate
    labels:
      version: candidate
    trafficPolicy:
      connectionPool:
        tcp:
          maxConnections: 40
```

The route must use names that exactly match the `DestinationRule` host and subset. A simplified route can use a header match for the internal test group and an ordinary default route for other requests. The subset declaration provides the label selector. It does not configure the split by itself.

```yaml
apiVersion: networking.istio.io/v1
kind: VirtualService
metadata:
  name: catalog
  namespace: shop
spec:
  hosts:
  - catalog.shop.svc.cluster.local
  http:
  - match:
    - headers:
        x-release-ring:
          exact: preview
    route:
    - destination:
        host: catalog.shop.svc.cluster.local
        subset: candidate
  - route:
    - destination:
        host: catalog.shop.svc.cluster.local
        subset: stable
```

First verify the Kubernetes labels on the pods and the service endpoints. Then apply the destination rule and virtual service through the team's normal change process. Inspect both resources after reconciliation. Send a request with the preview header and one without it. Use access logs or a controlled test endpoint to confirm which version answered. If the candidate policy seems inactive, verify that the request really selected `candidate`, and then check the sidecar's received configuration. This sequence separates label selection, route selection, and policy application.

For weighted rollout, the VirtualService can route to both named subsets with weights. Weighting belongs in the route, while subset names and policies belong in the destination rule. If the destination rule contains only a `candidate` subset but the route still sends all traffic to the service without a subset, the route does not select candidate-specific behavior. If a route names `canary` while the rule defines `candidate`, the mismatch prevents the intended subset from resolving as expected.

Use the following diagnostic sequence for a policy that appears absent:

1. Confirm the destination rule's namespace and fully qualified host.
2. Confirm that the service exists in the mesh registry and that the rule is visible to the client namespace.
3. Check labels on ready endpoints, not only Deployment templates.
4. Compare the route's destination host and subset with the rule exactly.
5. Inspect the final proxy cluster configuration to see whether the policy reached the data plane.

Do not begin by increasing limits. A limit change may hide the symptom while leaving the route pointed at the wrong subset. Likewise, a successful `kubectl apply` only confirms that Kubernetes accepted the object. It does not prove that a route selects it, that endpoint labels match, or that proxies received the intended configuration.

```oca-lab
{
  "id": "ica-l-013-decision-lab",
  "title": "Trace and verify the service change",
  "type": "branch",
  "start": "first",
  "nodes": {
    "first": {
      "prompt": "Candidate pods are ready and correctly labeled, but preview traffic uses stable and the proxy has no candidate cluster. What do you compare first?",
      "choices": [
        {
          "label": "Compare VirtualService host and subset with DestinationRule host and subset, then check visibility.",
          "verdict": "best",
          "next": "second",
          "outcome": "The route and subset references can be reconciled.",
          "explain": "Labels do not select a subset; route names and policy visibility must resolve."
        },
        {
          "label": "Raise the candidate connection limit.",
          "verdict": "avoid",
          "outcome": "The missing subset remains unavailable.",
          "explain": "A capacity limit cannot create a missing cluster."
        }
      ]
    },
    "second": {
      "prompt": "Names match, but the rule is invisible to the caller namespace. What is next?",
      "choices": [
        {
          "label": "Add replicas and assume visibility changes.",
          "verdict": "avoid",
          "outcome": "More replicas share the same visibility gap.",
          "explain": "Replica count does not change namespace visibility."
        },
        {
          "label": "Adjust placement or export visibility under policy, reconcile, then verify proxy cluster and response.",
          "verdict": "best",
          "outcome": "The intended caller can resolve the subset.",
          "explain": "Visibility governs policy resolution; confirm delivery after reconciliation."
        }
      ]
    }
  }
}
```

:::predict The catalog DestinationRule defines subset candidate with label version: candidate and a 40-connection cap; ready candidate pods have that label, but preview requests still use stable endpoints and the proxy shows no candidate cluster. What evidence should determine the next fix?
Compare the VirtualService destination host and subset name with the DestinationRule host and candidate name, then verify rule visibility from the caller namespace and inspect the resulting proxy configuration after reconciliation. Matching pod labels prove candidate endpoints exist, but a DestinationRule subset does not divert traffic on its own. The route must select candidate, and the policy must resolve for that client. Do not raise the connection cap because the candidate cluster is not being selected.
:::

:::warning Common pitfalls
- **Treating a subset as a traffic split.** Define routing in a VirtualService, then reference the named subset there.
- **Using a short host from the wrong namespace.** Use a fully qualified service hostname when namespace resolution could be ambiguous.
- **Defining labels that no ready pod has.** Check actual endpoint labels and readiness before diagnosing policy fields.
- **Expecting a destination policy to choose a route.** The DestinationRule controls behavior after the route has selected a destination.
- **Assuming port overrides merge all parent fields.** Review the documented override semantics and specify required port settings explicitly.
:::

:::exam-lens Exam focus
- Distinguish request routing in a VirtualService from destination policies in a DestinationRule.
- Identify how a subset name and label selector describe version-specific endpoints.
- Recognize that a route must explicitly reference a subset before its policy applies.
- Evaluate host namespace resolution and rule visibility when a policy is not observed.
- Compare service-level, subset-level, and port-level traffic policies.
:::

## Summary

- DestinationRule policies apply after routing resolves a destination.
- A subset names endpoints selected by labels and can override service policy.
- A VirtualService must reference the subset for subset-specific policy to take effect.
- Host names, namespace scope, endpoint labels, and route names must align.
- Port-level policy overrides require careful inspection of omitted fields.
