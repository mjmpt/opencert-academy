---
id: cka-l-5.2
exam: cka
exam_version: "CKA Curriculum v1.37 competencies; exam environment Kubernetes v1.37"
objective_ids: [cka-5.2]
lang: en
title: "Troubleshooting cluster components: control plane health"
summary: "Check API server, scheduler, controller manager, and etcd health and localise component failures."
origin: ai-draft
sources:
  - url: https://kubernetes.io/docs/tasks/debug/debug-cluster/
    title: "Debugging Clusters (Kubernetes)"
    checked: 2026-12-11
    expect: ["Debugging"]
  - url: https://kubernetes.io/docs/setup/production-environment/tools/kubeadm/install-kubeadm/
    title: "Installing kubeadm (Kubernetes)"
    checked: 2026-12-11
    expect: ["the command to bootstrap the cluster"]
review:
  expert: { by: "", date: "" }
  second: { by: "", date: "" }
status: draft
---

## Scenario

kubectl commands hang intermittently and new pods never schedule while existing pods keep running. The API server responds slowly, scheduler logs a leader election churn, and etcd shows high latency. The administrator checks component health systematically instead of restarting everything. Cluster component troubleshooting is a named CKA competency separate from node faults.

## What you need to know

### Component health has direct probes

API server health endpoints /healthz, /readyz, and /livez distinguish liveness from readiness for load balancers and kubelets. kubectl cluster-info probes discovery, kubectl get --raw=/healthz queries directly. Scheduler and controller manager health endpoints serve similar roles on secure ports. Static pod logs on control plane nodes expose component errors kubelet manages. The scenario healthz slowness localises API contention before scheduler symptoms mislead. Component checks replace superstition with endpoint evidence.

Health, ready, and live endpoints answer different questions. Probe deliberately.

### Static pods run control plane binaries

kubeadm control plane components run as static pods defined by manifests in /etc/kubernetes/manifests, managed by kubelet on each control plane node. kubectl get pods -n kube-system shows them as mirror pods. Editing manifest files directly reconfigures components, dangerous on HA clusters without coordination. The administrator reads etcd pod logs for quorum warnings before touching manifests. Static pod literacy explains why control plane pods lack Deployments and behave differently during upgrades.

Control plane pods are kubelet-managed static pods. Manifests are their specs.

### Scheduler and controller failure symptoms differ

Scheduler failure leaves pods Pending with no binding events while API remains healthy. Controller manager failure stalls ReplicaSet healing, rolling updates, and endpoint updates while scheduling continues. API failure blocks everything including kubectl reads. Symptom pattern localises component before logs confirm. The scenario combined API latency with scheduler pending, traced to etcd disk latency slowing watches cluster wide. Pattern matching symptoms to components guides log inspection targets.

Pending pods with healthy API indict scheduler. Frozen controllers indict controller manager.

### etcd health underpins everything quietly

etcd stores all cluster state; latency or quorum loss degrades API writes, watches, and leader elections together. Member health checks, database size growth, and disk fsync latency are operational signals. The curriculum removed etcd backup duties from CKA objectives, so health literacy here stays diagnostic, not backup procedure drilling. The administrator checks etcd member health and disk performance during the incident. Quorum loss symptoms, API unavailable with component pods also struggling, are unmistakable once etcd is suspected.

Slow etcd slows the whole control plane. Check member health early in API incidents.

Verification means reading cluster state back through a second command rather than remembering the apply you issued. For the hanging control plane, describe the object with kubectl get and kubectl describe, then check the fields that grade the task: image, replicas, ready count, endpoints, bindings, or conditions. Watch rollout and readiness settle instead of assuming the API accepted equals the cluster converged, because controllers reconcile asynchronously and exam snapshots wait for ready state. Check neighbours too: a Service with the wrong selector, a PVC bound to the wrong PV, or a NetworkPolicy selecting the wrong pods all pass apply while failing behaviour. Record the exact kubectl output with timestamps in the ticket, since on a performance exam the controller-visible state is the only evidence that counts, and behaviour after your fix is what the grader simulates. Treat the hanging control plane as a convergence problem rather than a single command: the API server accepting your manifest is the starting pistol, not the finish line, because controllers, kubelets, and cloud integrations each need their own reconciliation passes before the desired state becomes observable behaviour. Build second-source checks matched to the object type. Deployments converge through ReplicaSet counts and rollout status. Services prove themselves through DNS answers and endpoint slices, never through Service YAML alone. Storage claims prove themselves through Bound status and successful pod mounts in sequence. Nodes prove themselves through conditions returning to Ready with kubelet logs free of the original fault. When two sources disagree, the controller-visible runtime state wins over configuration intentions, and the fix belongs at the source layer feeding the mistaken view. Record command output with timestamps in the ticket, enrol a peer to reproduce your checks without your narration, and only then declare completion. That discipline converts lucky applies into defensible operations, and on a timed performance exam it also stops the most expensive failure mode of all: moving to the next task while the previous one quietly never converged. Under time pressure, run the fastest read-only proof first and the slowest convergence watch second, so partial progress is banked in evidence before the clock forces a decision about where attention earns the most marks.

## How it works in practice

Localise a control plane degradation across API, scheduler, and etcd health.

1. Probe API health endpoints and measure response behaviour.
2. Check scheduler pending pods and binding events.
3. Inspect static pod logs for controller and scheduler components.
4. Check etcd member health and node disk latency signals.
5. Identify the degraded component and verify recovery through health endpoints.

```bash
kubectl cluster-info
kubectl get --raw=/healthz
kubectl get pods -n kube-system -o wide
kubectl logs -n kube-system etcd-node1 --tail=40
kubectl get componentstatuses 2>/dev/null || kubectl top nodes
```

cluster-info and raw healthz separate API reachability from responsiveness. System namespace pods show static control plane components and their nodes. etcd logs reveal quorum or latency warnings underneath API symptoms. Scheduler pod events in the broader workflow confirm binding stalls. Together they assign degradation to its component instead of prompting blanket restarts.

| Component | Failure symptom | First probe |
|---|---|---|
| API server | kubectl hangs or errors | /healthz and /readyz |
| Scheduler | Pods Pending, no binds | Pod events and scheduler logs |
| Controller manager | Replicas and endpoints frozen | Controller logs and conditions |
| etcd | Everything slow or unavailable | Member health and logs |

## Common pitfalls

- **Restarting components randomly.** Evidence first, action second. Probe endpoints.
- **Editing static manifests casually.** HA clusters coordinate changes. Read logs before edits.
- **Blaming workloads for control stalls.** Components serve workloads. Health-check the platform.
- **Ignoring etcd latency.** Disk sync delays propagate everywhere. Check member health.
- **Confusing healthz with readyz.** Liveness and readiness differ. Probe both deliberately.

## Exam focus

- Probe API and component health endpoints.
- Recognise static control plane pods and manifests.
- Match symptoms to scheduler, controller, or API faults.
- Check etcd member health during control degradations.

## Summary

- The hanging control plane comes first: read current cluster state before changing anything.
- **Component health has direct probes**: API server health endpoints /healthz, /readyz, and /livez distinguish liveness from readiness for load balancers and kubelets.
- **Static pods run control plane binaries**: kubeadm control plane components run as static pods defined by manifests in /etc/kubernetes/manifests, managed by kubelet on each control plane node.
- **Scheduler and controller failure symptoms differ**: Scheduler failure leaves pods Pending with no binding events while API remains healthy.
- **etcd health underpins everything quietly**: etcd stores all cluster state; latency or quorum loss degrades API writes, watches, and leader elections together.
- Prove controller-visible state with describe output and ready counts, not apply success alone.
