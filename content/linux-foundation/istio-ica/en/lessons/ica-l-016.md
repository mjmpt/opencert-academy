---
id: ica-l-016
exam: istio-ica
exam_version: ICA curriculum released 2025-08-12
objective_ids:
- istio-ica-traffic-4
lang: en
title: Stage traffic shifts with ordered route matches
summary: Structure route matches and weight changes so a canary receives only the
  intended traffic.
origin: ai-draft
sources:
- url: https://istio.io/latest/docs/reference/config/networking/virtual-service/
  title: Virtual Service (Istio)
  checked: '2026-12-13'
  expect:
  - VirtualService
- url: https://istio.io/latest/docs/tasks/traffic-management/traffic-shifting/
  title: Traffic Shifting (Istio)
  checked: '2026-12-13'
  expect:
  - 50% of traffic
  - 100% of traffic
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
A payroll provider is releasing a replacement calculation service ahead of a monthly close. The team first wants employee requests from an internal test group to reach the candidate, then plans a small general canary after validation. A broad catch-all route was added during a prior release and now appears before the test route. The change owner must reason about route order and weights so that the special test traffic does not silently bypass its intended destination.
:::

## What you need to know

### Matching and forwarding are separate decisions

A `VirtualService` can contain ordered HTTP route rules. Istio uses the first rule whose match conditions fit the request. Within a rule, a list of match blocks can express alternatives, while conditions inside one match block must all apply together. After a rule matches, its actions determine whether traffic is forwarded, redirected, or handled in another supported way. For traffic shifting, the forwarding route can contain multiple weighted destinations.

This creates two separate questions during review. First, which route rule will handle this request? Second, if that rule forwards, how is its traffic divided among its destinations? A correct weight does not help if an earlier broad rule captures the request. Likewise, a carefully ordered match does not create a canary split unless the selected forwarding rule names the intended destinations and weights.

### Route order and targeted exposure

Place specific conditions before a general fallback. A header or URI match can identify a test population, while the final rule can handle ordinary requests. Ensure the criteria actually identify the intended clients and are controlled by an authorized gateway or application. A header that any public caller can set is not an access-control boundary. Routing can select a code version, but authentication and authorization determine who may use a privileged path.

For instance, an internal test request may carry a controlled header such as `x-release-ring: payroll-test`. That request can be sent entirely to the candidate subset while ordinary requests continue to the stable subset. During a later stage, the general route can assign a small relative weight to the candidate. Keep test routing and broad canary routing explicit so that modifying one does not unintentionally change the other.

### Percentage is local to the selected route

Weights apply to the destinations within the matching forwarding rule. They are relative proportions, calculated from each weight divided by the sum of weights in that rule. A 10 and 90 split means one tenth and nine tenths. Another route can independently use a different split or send all matching traffic to a single destination. Do not combine weights mentally across unrelated rules.

Weight-based shifting distributes traffic at the mesh routing layer. It does not update a Kubernetes Deployment's replica distribution, nor does a deployment rolling update automatically create the same version share. The sample in Istio's task keeps versions separately scalable while the route controls the proportion each receives. This separation helps operators reason about capacity, but it means both routing and capacity need review.

### Promotion and rollback decisions

Progression should correspond to evidence. Before broadening a candidate, examine enough requests to evaluate its behavior, including the dimensions that matter to the service: successful responses, latency, resource saturation, and business correctness. A quiet candidate may simply have received too little traffic. Agree on a stop condition and the person authorized to change the route before starting the window.

Promotion can be represented as successive route revisions. The team may start with a test-only route, then introduce a small share on the general route, increase it in later reviewed steps, and finally send all requests to the candidate. Rollback usually means setting candidate exposure to zero or restoring the previous route. The actual manifest should preserve a clear stable path so a reviewer can see how to return traffic. A route change takes effect through control-plane distribution; validate proxy configuration and observed traffic after applying it.

Not every failure is fixed by routing. If both versions share an incompatible schema, switching new requests back may leave candidate-written data behind. If the candidate has no ready endpoints, a positive weight can still produce failed requests. If the request did not match the intended route, changing its weights will not affect it. Diagnose which layer failed before selecting the corrective action.

### When multiple services are destinations

Weighted destinations can refer to subsets of one Kubernetes service or to distinct service hosts. Subsets are useful when versions share a service identity and are distinguished by labels. Separate hosts can be appropriate when deployments or service ownership differ. In either design, verify destination names and endpoint availability. If a `DestinationRule` is used for subsets, its host and subset selectors must agree with the route and workload labels.

## How it works in practice

Suppose `payroll` runs in namespace `finance` with `stable` and `candidate` subsets. A specific test rule precedes the general rule. The first sends only matching test traffic to the candidate. The fallback sends 95 relative parts to stable and 5 to candidate:

```yaml
apiVersion: networking.istio.io/v1
kind: VirtualService
metadata:
  name: payroll
  namespace: finance
spec:
  hosts:
  - payroll.finance.svc.cluster.local
  http:
  - match:
    - headers:
        x-release-ring:
          exact: payroll-test
    route:
    - destination:
        host: payroll.finance.svc.cluster.local
        subset: candidate
      weight: 100
  - route:
    - destination:
        host: payroll.finance.svc.cluster.local
        subset: stable
      weight: 95
    - destination:
        host: payroll.finance.svc.cluster.local
        subset: candidate
      weight: 5
```

Before applying, inspect the complete route list, not just the edited stanza. Confirm the test rule is before any broad rule, the host matches the client destination, and the subset exists. Validate the resource and then inspect Istio's route configuration and telemetry for representative requests. Send a controlled test request with the release header and confirm the candidate handled it. Send an ordinary request and confirm it follows the expected general split.

For each promotion, change one planned stage, review the diff, and observe the service before proceeding. If the candidate meets the service's agreed criteria, increase its general share. When ready for full promotion, route all general requests to the candidate. Keep a rollback revision available and ensure the stable deployment remains available until the change owner accepts the release. After changing weights, check traffic distribution as well as application health. A YAML manifest is desired state; proxy telemetry is evidence of what is happening.

## Comparison

| Route design | Matching behavior | Traffic share behavior |
|---|---|---|
| Specific test rule before fallback | Test criteria select the first rule | Its own destinations and weights apply |
| Broad rule before test rule | Broad match may capture the request first | Later test weights may never be used |
| One destination in selected route | All selected traffic has one destination | No percentage split is needed |
| Multiple weighted destinations | Selected traffic is divided proportionally | Shares are calculated within that rule |

```oca-lab
{
  "id": "istio-ica-016-route-scope",
  "type": "branch",
  "title": "Validate a canary route match",
  "prompt": "A change ticket reports zero canary traffic. Use the request and route evidence to decide what to verify before shifting weights.",
  "start": "match",
  "nodes": {
    "match": {
      "prompt": "Canary traffic is zero despite a nonzero weight. Only requests with the pilot header should qualify. What do you check first?",
      "choices": [
        {
          "label": "Confirm host and gateway, then inspect received headers and effective ordered routes.",
          "verdict": "best",
          "outcome": "You identify the route that actually handled the request.",
          "explain": "Check the host and gateway binding, then compare the header observed by the proxy with the effective route order. This distinguishes a request mismatch from a weight problem.",
          "next": "weights"
        },
        {
          "label": "Increase the canary destination weight immediately.",
          "verdict": "avoid",
          "outcome": "More users could reach the canary without resolving the mismatch.",
          "explain": "A larger weight applies only after route selection. It cannot make a request satisfy a missing header match."
        }
      ]
    },
    "weights": {
      "prompt": "The marked request now matches the canary route, but the proxy reports no healthy upstream. What next?",
      "choices": [
        {
          "label": "Remove the header match and send all traffic to the named subset.",
          "verdict": "avoid",
          "outcome": "Other users may now reach the same empty subset.",
          "explain": "Removing the match widens exposure and does not populate an empty subset. Keep the cohort constraint while correcting endpoint selection."
        },
        {
          "label": "Check subset labels against canary workload labels and confirm ready endpoints.",
          "verdict": "best",
          "outcome": "You can distinguish a label mismatch from a readiness failure.",
          "explain": "The route is selected, so inspect whether the named subset has ready endpoints and whether its labels match the canary pods."
        }
      ]
    }
  }
}
```

:::warning Common pitfalls
- **Putting a catch-all first.** Earlier matching rules take precedence. Put narrower rules before a broad fallback and inspect the whole ordered list.
- **Assuming the canary weight is global.** Weights belong to a route's destination list. Calculate the proportions only among destinations in the selected rule.
- **Using a caller-controlled header as authorization.** A match chooses routing behavior but does not authenticate the caller. Protect sensitive test access separately.
- **Promoting based on configuration alone.** A manifest does not prove proxies received it or that traffic reached the candidate. Check route state and version-specific telemetry.
- **Expecting a route rollback to undo writes.** Returning new traffic to stable does not reverse data mutations or schema changes. Include compatibility in release planning.
:::

:::predict A route has an exact header match for x-release: canary before a catch-all route. The canary receives no requests, while header-free requests still reach stable. What evidence should you inspect before changing route weights?
Inspect the actual request headers at the proxy, the VirtualService host and gateway binding, and the deployed route order. The stable result for header-free traffic is expected under the catch-all and does not prove the canary route is broken. A missing or differently cased header, a host mismatch, or a request entering another gateway can explain zero canary traffic. Change weights only after a matching request is observed.
:::

:::exam-lens Exam focus
- Determine which ordered HTTP route matches a request.
- Distinguish route matching conditions from weighted destination selection.
- Calculate traffic proportions within one selected route.
- Explain how targeted testing and a general canary can coexist.
- Choose verification evidence after promotion or rollback.
:::

## Summary

- Istio evaluates HTTP route rules in order and uses the first match.
- A match selects a rule; that rule's destinations determine forwarding and weights.
- Weight proportions are calculated separately for each forwarding rule.
- Specific test routing can precede a general weighted canary and fallback.
- Validate subset labels, endpoints, proxy configuration, and observed traffic.
- Routing rollback redirects requests but cannot reverse application data effects.
