---
id: cka-l-3.4
exam: cka
exam_version: "CKA Curriculum v1.37 competencies; exam environment Kubernetes v1.37"
objective_ids: [cka-3.4]
lang: en
title: "Gateway API: HTTP routing beyond Ingress"
summary: "Model ingress traffic with GatewayClass, Gateway, and HTTPRoute resources including delegation and priorities."
origin: ai-draft
sources:
  - url: https://gateway-api.sigs.k8s.io/
    title: "Gateway API"
    checked: 2026-12-11
    expect: ["Gateway API"]
  - url: https://kubernetes.io/docs/concepts/services-networking/ingress/
    title: "Ingress (Kubernetes)"
    checked: 2026-12-11
    expect: ["Ingress"]
review:
  expert: { by: "", date: "" }
  second: { by: "", date: "" }
status: draft
---

## Scenario

Several teams share one ingress entry point and need path routing, header matching, weighted traffic splits, and delegation per team namespace. Classic Ingress annotations cannot express this cleanly. The platform adopts the Gateway API: infrastructure Gateway with listeners, application HTTPRoutes attached per namespace. Gateway API is an explicit recent CKA competency.

## What you need to know

### Gateway separates infrastructure from routes

A GatewayClass defines the controller implementation and parameters. A Gateway instance provisions listeners on ports and protocols with hostnames, attaching underlying load balancer or proxy configuration per implementation. Routes from application namespaces attach to listeners by parentRefs and grant rules. This separation lets platform teams own entry points while application teams own routing without editing shared ingress monoliths. TLS termination modes on listeners handle certificate binding Gateway side. The scenario grants each team route attachment rights only to their namespace Gateway section.

Platform owns Gateways. Teams own HTTPRoutes. Boundaries are type-level.

### HTTPRoute expresses modern routing intent

HTTPRoute rules match paths, hosts, headers, query params, and methods, then forward to backendRefs with weights for canary splits. Filters modify requests: header operations, redirects, URL rewrites. BackendRefs can be Services or other route resources enabling delegation. Priority and tie-breaking rules resolve conflicting routes deterministically by creation time, specificity, and listener attachment order under conformance semantics. The scenario splits traffic ninety ten by weight for canary analysis without annotation archaeology. Expressiveness is the Gateway API value proposition over Ingress.

Weights, headers, and filters are first-class routing fields.

### Reference grants bound cross namespace references

Routes referencing Gateways or backends in other namespaces require ReferenceGrant resources permitting the specific kind, name, and namespace combinations. This replaces Ingress annotation trust with explicit grant objects. The scenario grants the shared platform Gateway attachment to team namespaces, denying other attachments. Gateway API security model is namespace-aware by design. Exam knowledge includes ReferenceGrant purpose because scenarios test cross namespace attachment refusals diagnosis.

Cross namespace references need explicit grants. Refusals name missing grants.

### Status fields report attachment and programming

Gateway status shows listener conditions and programmed addresses. Route status shows parents with conditions Accepted True or False with reasons. Rejected routes explain hostname conflicts or missing grants in status rather than silent drops. The administrator debugs a canary by reading HTTPRoute parent conditions before touching Gateways. Gateway API observability through status resources is a designer feature curriculum tasks exercise. Ingress status by comparison offers addresses only.

Conditions explain acceptance. Debug routes through status first.

Verification means reading cluster state back through a second command rather than remembering the apply you issued. For the shared entry point split, describe the object with kubectl get and kubectl describe, then check the fields that grade the task: image, replicas, ready count, endpoints, bindings, or conditions. Watch rollout and readiness settle instead of assuming the API accepted equals the cluster converged, because controllers reconcile asynchronously and exam snapshots wait for ready state. Check neighbours too: a Service with the wrong selector, a PVC bound to the wrong PV, or a NetworkPolicy selecting the wrong pods all pass apply while failing behaviour. Record the exact kubectl output with timestamps in the ticket, since on a performance exam the controller-visible state is the only evidence that counts, and behaviour after your fix is what the grader simulates. Treat the shared entry point split as a convergence problem rather than a single command: the API server accepting your manifest is the starting pistol, not the finish line, because controllers, kubelets, and cloud integrations each need their own reconciliation passes before the desired state becomes observable behaviour. Build second-source checks matched to the object type. Deployments converge through ReplicaSet counts and rollout status. Services prove themselves through DNS answers and endpoint slices, never through Service YAML alone. Storage claims prove themselves through Bound status and successful pod mounts in sequence. Nodes prove themselves through conditions returning to Ready with kubelet logs free of the original fault. When two sources disagree, the controller-visible runtime state wins over configuration intentions, and the fix belongs at the source layer feeding the mistaken view. Record command output with timestamps in the ticket, enrol a peer to reproduce your checks without your narration, and only then declare completion. That discipline converts lucky applies into defensible operations, and on a timed performance exam it also stops the most expensive failure mode of all: moving to the next task while the previous one quietly never converged. Under time pressure, run the fastest read-only proof first and the slowest convergence watch second, so partial progress is banked in evidence before the clock forces a decision about where attention earns the most marks.

## How it works in practice

Stand up a Gateway with listeners and attach weighted HTTPRoutes from a team namespace.

1. Inspect available GatewayClasses in the cluster.
2. Create a Gateway with HTTP listener and hostname.
3. Create a ReferenceGrant allowing team route attachment.
4. Attach HTTPRoutes splitting traffic by weight between versions.
5. Read route and gateway status conditions to verify acceptance.

```yaml
apiVersion: gateway.networking.k8s.io/v1
kind: HTTPRoute
metadata: {name: api-canary, namespace: team-a}
spec:
  parentRefs:
  - {name: shared-gateway, namespace: platform}
  hostnames: ["api.example.com"]
  rules:
  - matches:
    - path: {type: PathPrefix, value: /api}
    backendRefs:
    - {name: api-v1, port: 80, weight: 90}
    - {name: api-v2, port: 80, weight: 10}
```

The HTTPRoute attaches to the shared platform Gateway by parentRef, requiring a ReferenceGrant for cross namespace attachment. Rules match host and path prefix then split traffic ninety ten across backend Services by weight. Status conditions on parents report acceptance or rejection reasons from the controller. Weighted backends implement canaries declaratively without ingress annotations.

| Resource | Owner | Purpose |
|---|---|---|
| GatewayClass | Platform, vendor supplied | Controller implementation selection |
| Gateway | Platform team | Listeners, addresses, TLS entry |
| HTTPRoute | Application teams | Routing and traffic splitting rules |
| ReferenceGrant | Granting namespace | Cross namespace permission bound |

## Common pitfalls

- **Expecting Ingress annotations to port.** Gateway API models routing natively. Rewrite intent, not annotations.
- **Missing ReferenceGrants.** Cross namespace attachments refuse mysteriously without reading status. Grant explicitly.
- **One Gateway per team default sprawl.** Shared Gateways scale platform entry. Delegate routes instead.
- **Ignoring parent condition reasons.** Rejections explain themselves. Read status first.
- **Weighted splits without observability.** Canary outcomes need metrics. Pair routes with dashboards.

## Exam focus

- Model entry points with GatewayClass and Gateway listeners.
- Route traffic with HTTPRoute matches, filters, and weights.
- Delegate attachment with ReferenceGrants.
- Debug acceptance through status conditions.

## Summary

- The shared entry point split comes first: read current cluster state before changing anything.
- **Gateway separates infrastructure from routes**: A GatewayClass defines the controller implementation and parameters.
- **HTTPRoute expresses modern routing intent**: HTTPRoute rules match paths, hosts, headers, query params, and methods, then forward to backendRefs with weights for canary splits.
- **Reference grants bound cross namespace references**: Routes referencing Gateways or backends in other namespaces require ReferenceGrant resources permitting the specific kind, name, and namespace combinations.
- **Status fields report attachment and programming**: Gateway status shows listener conditions and programmed addresses.
- Prove controller-visible state with describe output and ready counts, not apply success alone.
