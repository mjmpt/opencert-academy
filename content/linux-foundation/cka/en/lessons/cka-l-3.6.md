---
id: cka-l-3.6
exam: cka
exam_version: "CKA Curriculum v1.37 competencies; exam environment Kubernetes v1.37"
objective_ids: [cka-3.6]
lang: en
title: "CoreDNS: cluster name resolution service"
summary: "Operate CoreDNS, inspect its configuration, and debug Service DNS resolution failures."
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

Pods suddenly fail every Service lookup while external names still resolve. CoreDNS pods are CrashLooping after a configuration edit. The administrator inspects the CoreDNS ConfigMap, corrects a broken server block, and watches resolution recover cluster wide. CoreDNS operation is a named CKA competency because DNS failures present as application outages.

## What you need to know

### CoreDNS serves cluster discovery records

CoreDNS runs in kube-system as a Deployment with a Service at kube-dns. It watches Kubernetes API objects and serves records for Services, endpoints, headless per-pod names, and namespaces under cluster.local. External names forward upstream per configuration. Pod resolv.conf templates point at cluster DNS IPs with ndots and search domains shaping short name behaviour. The scenario config identifies the faulty Corefile edit as the outage origin. DNS is cluster critical infrastructure disguised as background plumbing until it breaks.

CoreDNS is discovery infrastructure. Treat its config as production code.

### Records encode Services and endpoints live

Service DNS answers derive continuously from Service and endpoint objects, so selector changes and readiness changes propagate without DNS restarts. NXDOMAIN means name or namespace absent. NODATA or empty answers mean name exists without matching records such as ports or headless records. SERVFAIL indicates resolver errors reaching upstream or internal failures. The administrator distinguishes NXDOMAIN from timeouts during diagnosis because causes diverge completely: missing Service versus broken resolver.

NXDOMAIN, empty, and SERVFAIL are different incidents. Name them precisely.

### Configuration lives in the Corefile ConfigMap

The coredns ConfigMap holds the Corefile server block with plugins: kubernetes zone handling, forward upstream, cache, health, reload, and metrics. Edits apply through ConfigMap updates picked up by reload plugin or pod rollout depending on version. Syntax errors crashloop pods with logs naming parse failures. The scenario faulty edit broke a server block brace, visible in pod logs within a minute. Configuration change discipline for CoreDNS mirrors production change control anywhere.

Corefile syntax errors crashloop DNS. Logs name the parse failure.

### Debugging descends from client to resolver

Test DNS from an affected pod with nslookup or dig against FQDNs, then dig against CoreDNS service IP directly, then inspect CoreDNS pods, logs, and Corefile. Host resolv.conf issues localise differently from cluster DNS failures. The administrator compares working node resolution against pod resolution to isolate scope. Exam tasks simulate DNS outages expecting this descent. CoreDNS metrics and health endpoints support readiness judgement during recovery verification.

Descend pod, service IP, pods, logs, Corefile. Each layer clears or convicts.

Verification means reading cluster state back through a second command rather than remembering the apply you issued. For the cluster wide DNS outage, describe the object with kubectl get and kubectl describe, then check the fields that grade the task: image, replicas, ready count, endpoints, bindings, or conditions. Watch rollout and readiness settle instead of assuming the API accepted equals the cluster converged, because controllers reconcile asynchronously and exam snapshots wait for ready state. Check neighbours too: a Service with the wrong selector, a PVC bound to the wrong PV, or a NetworkPolicy selecting the wrong pods all pass apply while failing behaviour. Record the exact kubectl output with timestamps in the ticket, since on a performance exam the controller-visible state is the only evidence that counts, and behaviour after your fix is what the grader simulates. Treat the cluster wide DNS outage as a convergence problem rather than a single command: the API server accepting your manifest is the starting pistol, not the finish line, because controllers, kubelets, and cloud integrations each need their own reconciliation passes before the desired state becomes observable behaviour. Build second-source checks matched to the object type. Deployments converge through ReplicaSet counts and rollout status. Services prove themselves through DNS answers and endpoint slices, never through Service YAML alone. Storage claims prove themselves through Bound status and successful pod mounts in sequence. Nodes prove themselves through conditions returning to Ready with kubelet logs free of the original fault. When two sources disagree, the controller-visible runtime state wins over configuration intentions, and the fix belongs at the source layer feeding the mistaken view. Record command output with timestamps in the ticket, enrol a peer to reproduce your checks without your narration, and only then declare completion. That discipline converts lucky applies into defensible operations, and on a timed performance exam it also stops the most expensive failure mode of all: moving to the next task while the previous one quietly never converged. Under time pressure, run the fastest read-only proof first and the slowest convergence watch second, so partial progress is banked in evidence before the clock forces a decision about where attention earns the most marks.

## How it works in practice

Restore broken CoreDNS configuration and prove resolution from pods.

1. Reproduce failure with nslookup from an application pod.
2. Inspect CoreDNS pods, logs, and the coredns ConfigMap Corefile.
3. Correct the syntax error with a reviewed change.
4. Roll out or reload CoreDNS and watch pods become Ready.
5. Verify Service FQDN resolution and external forwarding from pods.

```bash
kubectl exec deploy/api -n production -- nslookup api.production.svc.cluster.local
kubectl get pods -n kube-system | grep coredns
kubectl logs -n kube-system -l k8s-app=kube-dns --tail=30
kubectl get configmap coredns -n kube-system -o yaml | head -60
```

Client nslookup reproduces user-visible failure at the application layer. CoreDNS pod status and logs localise crashloops to configuration parse errors. ConfigMap inspection shows the faulty Corefile server block before correction. Recovery verification repeats the same client lookup, proving end state rather than restart hope.

| Symptom | Layer | Action |
|---|---|---|
| NXDOMAIN for Service FQDN | Object missing | Check Service and namespace names |
| Timeouts everywhere | Resolver down | CoreDNS pods and logs |
| External names fail only | Forward plugin or upstream | Corefile forward block |
| Short names fail only | Search domains | Pod resolv.conf templates |

## Common pitfalls

- **Editing CoreDNS without backup.** Broken server blocks outage DNS. Save working Corefiles.
- **Restarting CoreDNS blindly.** Parse errors persist across restarts. Read logs.
- **Blaming Services for NXDOMAIN.** Missing objects answer authoritatively. Verify names first.
- **Ignoring ndots search surprises.** Short names expand unexpectedly. Test FQDNs diagnostically.
- **Single replica CoreDNS edits.** DNS has no redundancy during rollout. Keep replicas healthy.

## Exam focus

- Operate CoreDNS deployment and Service in kube-system.
- Read and fix Corefile configuration safely.
- Distinguish NXDOMAIN, empty, and SERVFAIL outcomes.
- Debug resolution from pods layer by layer.

## Summary

- The cluster wide dns outage comes first: read current cluster state before changing anything.
- **CoreDNS serves cluster discovery records**: CoreDNS runs in kube-system as a Deployment with a Service at kube-dns.
- **Records encode Services and endpoints live**: Service DNS answers derive continuously from Service and endpoint objects, so selector changes and readiness changes propagate without DNS restarts.
- **Configuration lives in the Corefile ConfigMap**: The coredns ConfigMap holds the Corefile server block with plugins: kubernetes zone handling, forward upstream, cache, health, reload, and metrics.
- **Debugging descends from client to resolver**: Test DNS from an affected pod with nslookup or dig against FQDNs, then dig against CoreDNS service IP directly, then inspect CoreDNS pods, logs, and Corefile.
- Prove controller-visible state with describe output and ready counts, not apply success alone.
