---
id: cka-l-3.3b
exam: cka
exam_version: "CKA Curriculum v1.37 competencies; exam environment Kubernetes v1.37"
objective_ids: [cka-3.3]
lang: en
title: "Endpoints, headless Services, and Service DNS discovery"
summary: "Understand endpoints objects, headless Service discovery, EndpointSlices, and DNS naming for Services."
origin: ai-draft
sources:
  - url: https://kubernetes.io/docs/concepts/services-networking/service/
    title: "Service (Kubernetes)"
    checked: 2026-12-11
    expect: ["Service abstraction enables this decoupling"]
  - url: https://kubernetes.io/docs/concepts/cluster-administration/networking/
    title: "Cluster Networking (Kubernetes)"
    checked: 2026-12-11
    expect: ["networking"]
review:
  expert: { by: "", date: "" }
  second: { by: "", date: "" }
status: draft
---

## Scenario

A StatefulSet client cannot discover which pods exist to connect to the leader, and a broken deployment behind a Service returns connection refused despite ready pods in listings. Endpoint mechanics explain both: headless Services publish per-pod DNS records, and endpoint slices track ready addresses behind every Service. Service discovery depth separates guessing from diagnosis.

## What you need to know

### Endpoints track ready pod addresses

The endpoints controller populates Endpoints, now EndpointSlices in modern clusters, with IPs and ports of ready pods matching the Service selector, gated by readiness. kube-proxy programmes forwarding from those slices. Empty endpoints mean no traffic path whatever the Service YAML says. Readiness, terminating states, and port names all shape slice contents. The scenario refused connections trace to endpoints emptied by failing readiness probes, not selector errors. Listing endpoints is the second diagnostic after DNS resolution in Service incidents.

Empty endpoints, no path. Readiness writes endpoints, not Deployments.

### Headless Services publish per-pod DNS

A Service with clusterIP set to None is headless: no virtual IP, DNS resolves to all endpoint A records. StatefulSet patterns use headless Services so pods get stable hostnames podname.service.namespace.svc.cluster.local for peer discovery. Clients performing DNS lookups receive every pod address and choose themselves. The scenario database peers discover the leader through headless records plus application election logic. Headless discovery suits stateful coordination and custom load balancing by clients.

Headless means DNS answers list pods directly. Stateful peers depend on it.

### Service DNS naming is a contract

Full names follow service.namespace.svc.cluster.local, with search domains letting same namespace clients use short names. SRV records expose named ports. DNS TTL and caching behaviour make stale answers briefly possible during endpoint churn, usually seconds. CoreDNS serves these records from cluster state watchers. Wrong namespace short names fail resolution while FQDNs work, a classic debugging split. The administrator tests FQDN first during incidents to eliminate search domain guessing.

Test fully qualified names first. Search domain surprises vanish from diagnosis.

### EndpointSlices scale discovery for large fleets

EndpointSlices shard endpoint addresses across multiple objects per Service, bounding object size at fleet scale where a single Endpoints object historically strained etcd. Topology information per slice supports topology aware routing hints. kube-proxy consumes slices directly. Exam level knowledge treats slices as endpoints implementation detail with visible objects kubectl get endpointslices. The scenario inspects slices to confirm zone distribution of ready addresses during a node drain. Discovery internals become visible when fleets grow beyond toy sizes.

Slices replaced monolithic endpoints at scale. Inspect them like endpoints.

Verification means reading cluster state back through a second command rather than remembering the apply you issued. For the invisible database peers, describe the object with kubectl get and kubectl describe, then check the fields that grade the task: image, replicas, ready count, endpoints, bindings, or conditions. Watch rollout and readiness settle instead of assuming the API accepted equals the cluster converged, because controllers reconcile asynchronously and exam snapshots wait for ready state. Check neighbours too: a Service with the wrong selector, a PVC bound to the wrong PV, or a NetworkPolicy selecting the wrong pods all pass apply while failing behaviour. Record the exact kubectl output with timestamps in the ticket, since on a performance exam the controller-visible state is the only evidence that counts, and behaviour after your fix is what the grader simulates. Treat the invisible database peers as a convergence problem rather than a single command: the API server accepting your manifest is the starting pistol, not the finish line, because controllers, kubelets, and cloud integrations each need their own reconciliation passes before the desired state becomes observable behaviour. Build second-source checks matched to the object type. Deployments converge through ReplicaSet counts and rollout status. Services prove themselves through DNS answers and endpoint slices, never through Service YAML alone. Storage claims prove themselves through Bound status and successful pod mounts in sequence. Nodes prove themselves through conditions returning to Ready with kubelet logs free of the original fault. When two sources disagree, the controller-visible runtime state wins over configuration intentions, and the fix belongs at the source layer feeding the mistaken view. Record command output with timestamps in the ticket, enrol a peer to reproduce your checks without your narration, and only then declare completion. That discipline converts lucky applies into defensible operations, and on a timed performance exam it also stops the most expensive failure mode of all: moving to the next task while the previous one quietly never converged. Under time pressure, run the fastest read-only proof first and the slowest convergence watch second, so partial progress is banked in evidence before the clock forces a decision about where attention earns the most marks.

## How it works in practice

Diagnose discovery for a headless stateful service and a broken ClusterIP service.

1. List EndpointSlices for the API Service and correlate ready pods.
2. Break readiness and watch slices empty.
3. Create the headless Service for database peers and query its DNS.
4. Resolve per-pod hostnames for StatefulSet members.
5. Restore readiness and confirm slices repopulate.

```bash
kubectl get endpointslices -n production
kubectl get endpoints api -n production
kubectl exec deploy/api -n production -- nslookup db-headless.database.svc.cluster.local
kubectl exec deploy/api -n production -- nslookup db-0.db-headless.database.svc.cluster.local
```

Slice listing shows ready addresses behind the Service, the data kube-proxy programmes. Headless DNS returns all pod IPs instead of a virtual IP. Per-pod hostname lookup proves StatefulSet stable naming. The paired broken and fixed states teach that discovery objects, not Service objects, carry forwarding truth.

| Object | Source of truth | Use in diagnosis |
|---|---|---|
| Service | Declared intent ports and selector | What should exist |
| EndpointSlice | Ready pod addresses | What traffic reaches |
| Headless DNS | Per-pod A records | Stateful peer discovery |
| Pod readiness | Probe outcomes | Why slices change |

## Common pitfalls

- **Reading Service YAML as routing truth.** Slices programme traffic. List slices.
- **Short name DNS guessing.** Namespaces alter search results. Test FQDNs.
- **Headless surprises for clients expecting one IP.** DNS returns lists. Clients must choose.
- **Blaming DNS for empty endpoints.** Readiness emptied slices first. Check probes.
- **Ignoring terminating endpoints.** Draining pods linger briefly. Expect transient states.

## Exam focus

- Inspect EndpointSlices behind Services.
- Use headless Services for per-pod DNS discovery.
- Apply Service DNS naming rules accurately.
- Trace discovery failures through readiness to slices.

## Summary

- The invisible database peers comes first: read current cluster state before changing anything.
- **Endpoints track ready pod addresses**: The endpoints controller populates Endpoints, now EndpointSlices in modern clusters, with IPs and ports of ready pods matching the Service selector, gated by readiness.
- **Headless Services publish per-pod DNS**: A Service with clusterIP set to None is headless: no virtual IP, DNS resolves to all endpoint A records.
- **Service DNS naming is a contract**: Full names follow service.
- **EndpointSlices scale discovery for large fleets**: EndpointSlices shard endpoint addresses across multiple objects per Service, bounding object size at fleet scale where a single Endpoints object historically strained etcd.
- Prove controller-visible state with describe output and ready counts, not apply success alone.
