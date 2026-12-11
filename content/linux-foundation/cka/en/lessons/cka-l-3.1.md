---
id: cka-l-3.1
exam: cka
exam_version: "CKA Curriculum v1.37 competencies; exam environment Kubernetes v1.37"
objective_ids: [cka-3.1]
lang: en
title: "Connectivity between pods and the cluster network model"
summary: "Explain flat pod networking, pod IPs, namespaces, and how Services expose pods beyond direct addressing."
origin: ai-draft
sources:
  - url: https://kubernetes.io/docs/concepts/cluster-administration/networking/
    title: "Cluster Networking (Kubernetes)"
    checked: 2026-12-11
    expect: ["networking"]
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

A developer curls a pod IP from another node expecting stable access, and traffic works until the pod restarts with a new IP. The team learns the cluster networking model: every pod gets a routable IP on a flat network, IPs are ephemeral identities, and Services provide stable endpoints. Pod connectivity concepts underpin every Service, ingress, and policy lesson that follows.

## What you need to know

### The model gives every pod a cluster IP

Kubernetes networking requires every pod to have its own IP address, pods on a node communicate without NAT between containers in the pod, and agents on a node communicate with pods on that node without NAT. The CNI plugin implements this flat model by programming node networking or overlays. Pods reach each other directly by IP across nodes, no port mapping proxies involved. This simplicity is deliberate: applications discover peers through DNS and Services rather than container ports on hosts. Docker style host port publishing is absent by design.

Flat network, pod IPs everywhere. No container-to-host port translation.

### Pod IPs are ephemeral, Services are stable

Pod IPs change whenever pods recreate. Services allocate a stable ClusterIP and DNS name backed by endpoints tracking ready pods. Direct IP access works diagnostically from inside the cluster, proving connectivity layers, but production traffic uses Services. The administrator curls a pod IP to prove CNI health during an outage, then fixes Service selectors for the real fault. Exam tasks distinguish pod IP reachability tests from Service discovery tests because each localises different layers: CNI versus endpoints versus DNS.

Pod IPs prove plumbing. Services carry production traffic.

### Namespaces sit inside the pod network namespace

Each pod owns a network namespace with its own loopback and interfaces, shared by its containers. Containers in a pod communicate over localhost. Host network pods break the model deliberately for node agents and performance cases. Network namespaces also mean port conflicts exist per pod, not per node, so two pods can bind the same port safely. Understanding namespace boundaries explains localhost surprises and hostNetwork exception risks during troubleshooting.

Localhost means the pod, not the node, unless hostNetwork says otherwise.

### Connectivity debugging descends layer by layer

Pod-to-pod IP failures implicate CNI, routes, or NetworkPolicies. Service name failures implicate DNS, selectors, or endpoints. External failures add ingress and gateway layers. The administrator tests from a debug pod at each layer in order, never guessing whole-stack causes. Tools include kubectl exec curl or wget probes, nslookup for DNS, and node route inspection. This layered model is the exam troubleshooting method for domain five, practised here as architecture understanding.

Debug IP first, then endpoints, then DNS, then edge layers.

Verification means reading cluster state back through a second command rather than remembering the apply you issued. For the hard-coded pod IP, describe the object with kubectl get and kubectl describe, then check the fields that grade the task: image, replicas, ready count, endpoints, bindings, or conditions. Watch rollout and readiness settle instead of assuming the API accepted equals the cluster converged, because controllers reconcile asynchronously and exam snapshots wait for ready state. Check neighbours too: a Service with the wrong selector, a PVC bound to the wrong PV, or a NetworkPolicy selecting the wrong pods all pass apply while failing behaviour. Record the exact kubectl output with timestamps in the ticket, since on a performance exam the controller-visible state is the only evidence that counts, and behaviour after your fix is what the grader simulates. Treat the hard-coded pod IP as a convergence problem rather than a single command: the API server accepting your manifest is the starting pistol, not the finish line, because controllers, kubelets, and cloud integrations each need their own reconciliation passes before the desired state becomes observable behaviour. Build second-source checks matched to the object type. Deployments converge through ReplicaSet counts and rollout status. Services prove themselves through DNS answers and endpoint slices, never through Service YAML alone. Storage claims prove themselves through Bound status and successful pod mounts in sequence. Nodes prove themselves through conditions returning to Ready with kubelet logs free of the original fault. When two sources disagree, the controller-visible runtime state wins over configuration intentions, and the fix belongs at the source layer feeding the mistaken view. Record command output with timestamps in the ticket, enrol a peer to reproduce your checks without your narration, and only then declare completion. That discipline converts lucky applies into defensible operations, and on a timed performance exam it also stops the most expensive failure mode of all: moving to the next task while the previous one quietly never converged. Under time pressure, run the fastest read-only proof first and the slowest convergence watch second, so partial progress is banked in evidence before the clock forces a decision about where attention earns the most marks.

## How it works in practice

Prove flat pod networking and locate the Service layer above it.

1. Inspect pod IPs across nodes and curl pod to pod directly.
2. Restart a pod and observe IP change with Service IP unchanged.
3. Exec into a pod and verify localhost behaviour between containers.
4. Resolve the Service DNS name and compare endpoints to pod IPs.
5. Map a simulated failure to its network layer.

```bash
kubectl get pods -o wide
kubectl exec deploy/client -- curl -s http://10.244.1.15:8080/health
kubectl get svc,endpoints
kubectl exec deploy/client -- nslookup api.production.svc.cluster.local
```

Pod listing shows node placement and IPs across the flat network. Direct curl to a pod IP proves CNI routing independent of Services. Service and endpoint listing shows the stable abstraction layer above ephemeral IPs. DNS lookup from a client pod verifies discovery naming, completing the layered connectivity proof.

| Layer | Stable identity | Failure symptom |
|---|---|---|
| Pod IP | None, ephemeral | Works until pod recreates |
| CNI routing | Node network programming | Cross node IP timeouts |
| Service ClusterIP | Stable virtual IP | Selector or endpoint faults |
| DNS name | Stable service discovery | NXDOMAIN or wrong answers |

## Common pitfalls

- **Hardcoding pod IPs in clients.** Restarts break references. Use Service DNS names.
- **Expecting host port publishing.** Pods own namespaces, nodes do not map ports. Use Services.
- **Blaming DNS for IP failures.** Layers differ. Test pod IP reachability first.
- **Ignoring hostNetwork exceptions.** Shared node namespaces surprise port assumptions. Reserve deliberately.
- **Skipping layered tests.** Whole-stack guessing wastes hours. Descend layer by layer.

## Exam focus

- Explain the flat pod networking model.
- Distinguish pod IPs from Service identities.
- Understand pod network namespaces and localhost scope.
- Debug connectivity layer by layer.

## Summary

- The hard-coded pod ip comes first: read current cluster state before changing anything.
- **The model gives every pod a cluster IP**: Kubernetes networking requires every pod to have its own IP address, pods on a node communicate without NAT between containers in the pod, and agents on a node communicate with pods on that node without NAT.
- **Pod IPs are ephemeral, Services are stable**: Pod IPs change whenever pods recreate.
- **Namespaces sit inside the pod network namespace**: Each pod owns a network namespace with its own loopback and interfaces, shared by its containers.
- **Connectivity debugging descends layer by layer**: Pod-to-pod IP failures implicate CNI, routes, or NetworkPolicies.
- Prove controller-visible state with describe output and ready counts, not apply success alone.
