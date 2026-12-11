---
id: cka-l-3.5
exam: cka
exam_version: "CKA Curriculum v1.37 competencies; exam environment Kubernetes v1.37"
objective_ids: [cka-3.5]
lang: en
title: "Ingress controllers and Ingress resources"
summary: "Route external HTTP traffic with Ingress rules, TLS, and controller behaviour, and distinguish it from Gateway API."
origin: ai-draft
sources:
  - url: https://kubernetes.io/docs/concepts/services-networking/ingress/
    title: "Ingress (Kubernetes)"
    checked: 2026-12-11
    expect: ["Ingress"]
  - url: https://kubernetes.io/docs/concepts/services-networking/service/
    title: "Service (Kubernetes)"
    checked: 2026-12-11
    expect: ["Service abstraction enables this decoupling"]
review:
  expert: { by: "", date: "" }
  second: { by: "", date: "" }
status: draft
---

## Scenario

Public traffic must reach three web applications by hostname through one entry point with TLS termination. The cluster runs an ingress controller already, so Ingress resources declare host and path rules pointing at Services. The administrator also evaluates which routes should eventually migrate to Gateway API. Ingress remains widely deployed and examinable despite Gateway API succession.

## What you need to know

### Ingress controllers implement Ingress resources

An Ingress resource declares rules: host, paths, backend Services, and TLS blocks referencing Secrets. The Ingress object alone routes nothing until a controller, such as ingress-nginx, Traefik, or a cloud controller, watches Ingresses and programmes its proxy. Controller pods contain the data plane logic with config reloading. One controller can serve many Ingress objects from many namespaces. The scenario verifies controller pods Ready before blaming rules. MVP misdiagnosis blames YAML while controller is down, a layering error debugging discipline prevents.

Ingress YAML without a controller is inert documentation.

### Rules map hosts and paths to Services

Rule hosts match incoming Host headers, path types Exact, Prefix, and ImplementationSpecific govern matching, backends reference Service names and ports. Default backend catches unmatched hosts when configured. Path semantics surprises: Prefix matching is segment-aware in modern specifications yet implementations vary historically. The administrator maps api.example.com slash paths to the API Service port 80. Annotation driven features such as rewrites and rate limits vary by controller and are not portable Ingress standard. Exam tasks stay within portable fields plus controller recognition.

Portable Ingress fields stop at hosts, paths, backends, TLS.

### TLS termination binds Secrets by name

TLS blocks in Ingress reference kubernetes.io/tls Secrets in the same namespace and list hosts they secure. The controller terminates TLS at ingress and forwards HTTP, or passes through with implementation features. Certificate provisioning via cert-manager automates Secret creation in many clusters. The scenario binds the web-tls Secret created in secrets lessons to the shop Ingress. Hostname mismatches between certificates and rules produce browser warnings operable teams recognise instantly.

TLS Secrets live in the Ingress namespace. Hosts must match certificates.

### Ingress yields to Gateway API for new designs

Gateway API supersedes Ingress for new routing needs with richer matching, weighting, delegation, and status. Ingress remains in place where controllers and annotations already encode behaviour. Migration evaluates route features per application rather than flag day rewrites. The curriculum tests both competencies side by side: ingress controllers and resources, plus Gateway API management. Architecture answers distinguish resource models rather than treating them as synonyms, a discrimination examiners probe.

Ingress is legacy-stable. Gateway API is the design-forward model.

Verification means reading cluster state back through a second command rather than remembering the apply you issued. For the three hostname entry point, describe the object with kubectl get and kubectl describe, then check the fields that grade the task: image, replicas, ready count, endpoints, bindings, or conditions. Watch rollout and readiness settle instead of assuming the API accepted equals the cluster converged, because controllers reconcile asynchronously and exam snapshots wait for ready state. Check neighbours too: a Service with the wrong selector, a PVC bound to the wrong PV, or a NetworkPolicy selecting the wrong pods all pass apply while failing behaviour. Record the exact kubectl output with timestamps in the ticket, since on a performance exam the controller-visible state is the only evidence that counts, and behaviour after your fix is what the grader simulates. Treat the three hostname entry point as a convergence problem rather than a single command: the API server accepting your manifest is the starting pistol, not the finish line, because controllers, kubelets, and cloud integrations each need their own reconciliation passes before the desired state becomes observable behaviour. Build second-source checks matched to the object type. Deployments converge through ReplicaSet counts and rollout status. Services prove themselves through DNS answers and endpoint slices, never through Service YAML alone. Storage claims prove themselves through Bound status and successful pod mounts in sequence. Nodes prove themselves through conditions returning to Ready with kubelet logs free of the original fault. When two sources disagree, the controller-visible runtime state wins over configuration intentions, and the fix belongs at the source layer feeding the mistaken view. Record command output with timestamps in the ticket, enrol a peer to reproduce your checks without your narration, and only then declare completion. That discipline converts lucky applies into defensible operations, and on a timed performance exam it also stops the most expensive failure mode of all: moving to the next task while the previous one quietly never converged. Under time pressure, run the fastest read-only proof first and the slowest convergence watch second, so partial progress is banked in evidence before the clock forces a decision about where attention earns the most marks.

## How it works in practice

Publish three hostnames through one ingress controller with TLS.

1. Verify ingress controller pods and class availability.
2. Create the Ingress with host, path, and backend rules.
3. Bind the TLS Secret for the shop hostname.
4. Test hostname routing and certificate presentation externally.
5. Mark two routes as Gateway API migration candidates.

```bash
kubectl get pods -n ingress-nginx
kubectl get ingress -A
kubectl describe ingress shop -n production
curl -skI https://shop.example.com/ | head
kubectl get secret web-tls -n production
```

Controller pod verification precedes rule debugging. Ingress listing shows host rules and addresses assigned by the controller. Describe output surfaces rule translation and TLS bindings. External curl checks host routing and certificate validity together, proving the edge path from DNS through controller to Service backends.

| Field | Meaning | Trap |
|---|---|---|
| host | Virtual host matching | Wildcard and default backend confusion |
| pathType | Exact, Prefix, ImplementationSpecific | Segment semantics vary |
| backend | Service name and port | Port name versus number |
| tls.secretName | Same namespace TLS Secret | Cross namespace refs invalid |

## Common pitfalls

- **No controller running.** Rules sit inert. Verify controller pods first.
- **Path prefix surprises.** Matching semantics differ from raw string prefixes. Test real paths.
- **TLS Secret in wrong namespace.** Ingress references are namespace local. Create Secrets correctly.
- **Annotation portability assumptions.** Features beyond spec are controller specific. Prefer Gateway API for new routing.
- **Ignoring default backend leaks.** Unmatched hosts land somewhere. Configure deliberately.

## Exam focus

- Operate Ingress controllers and resources.
- Map hosts, paths, and backends portably.
- Bind TLS Secrets to Ingress hostnames correctly.
- Distinguish Ingress from Gateway API models.

## Summary

- The three hostname entry point comes first: read current cluster state before changing anything.
- **Ingress controllers implement Ingress resources**: An Ingress resource declares rules: host, paths, backend Services, and TLS blocks referencing Secrets.
- **Rules map hosts and paths to Services**: Rule hosts match incoming Host headers, path types Exact, Prefix, and ImplementationSpecific govern matching, backends reference Service names and ports.
- **TLS termination binds Secrets by name**: TLS blocks in Ingress reference kubernetes.
- **Ingress yields to Gateway API for new designs**: Gateway API supersedes Ingress for new routing needs with richer matching, weighting, delegation, and status.
- Prove controller-visible state with describe output and ready counts, not apply success alone.
