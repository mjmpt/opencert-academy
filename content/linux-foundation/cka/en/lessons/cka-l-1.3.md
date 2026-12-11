---
id: cka-l-1.3
exam: cka
exam_version: "CKA Curriculum v1.37 competencies; exam environment Kubernetes v1.37"
objective_ids: [cka-1.3]
lang: en
title: "Cluster lifecycle and a highly available control plane"
summary: "Manage cluster lifecycle including version upgrades, and implement a highly available control plane topology."
origin: ai-draft
sources:
  - url: https://kubernetes.io/docs/setup/production-environment/tools/kubeadm/high-availability/
    title: "High-availability kubeadm (Kubernetes)"
    checked: 2026-12-11
    expect: ["Highly Available topology"]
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

Growth pushes the single control plane beyond comfort: one API server host is a single point of failure for every workload decision. The platform team moves to a stacked highly available topology with three control plane nodes, upgrades the cluster by one minor version in sequence, and rehearses node upgrades without drama. HA topology choices and upgrade ordering are senior CKA knowledge the curriculum names explicitly.

## What you need to know

### Stacked HA runs three control plane nodes

In a stacked topology each control plane node runs its own etcd member with the API servers, schedulers, and controller managers. Three nodes tolerate one failure while keeping quorum. Clients reach any API server through a load balanced endpoint or by listing multiple endpoints in kubeconfig. Certificates and keys are shared across control plane nodes during init joins. The topology trades hardware cost for failure tolerance. Exam knowledge includes topology names, quorum arithmetic, and why two control plane nodes are worse than one, since losing one of two breaks quorum entirely.

Odd counts tolerate floor failures. Two-node control planes fail on any single loss.

### Upgrades proceed one minor version at a time

Kubernetes supports upgrade by one minor version per step. kubeadm upgrade plan shows available paths from the current version. Control plane nodes upgrade first with kubeadm upgrade apply, then kubelet and kubectl on all nodes follow, with kubeadm upgrade node on workers applying kubelet configuration changes. Skew policy keeps kubelets within defined distance behind the API server. CNI and CSI components carry their own upgrade compatibility. The scenario upgrades 1.31 to 1.32 as one rehearsed step rather than leaping versions, because skipped minors are unsupported paths that break APIs between versions.

One minor at a time, control plane first. Skipped minors are unsupported, not shortcuts.

### Lifecycle includes addon and component care

Cluster lifecycle covers more than versions: CNI upgrades, CSI driver updates, kube-proxy changes, and certificate rotation on long lived clusters. kubeadm upgrade node refreshes kubelet configuration during worker upgrades. Component health is watched through kubectl get componentstatuses alternatives and etcd health endpoints in modern setups. The curriculum added lifecycle management explicitly in recent revisions, signalling examiners test upgrade sequencing and HA topology selection rather than only installation. Platform runbooks therefore version the whole stack, not just kubeadm binaries.

Lifecycle means versions plus addons plus certificates. Runbooks version all of it.

### Failure domains decide HA value

Three control plane nodes in one rack share fate despite quorum arithmetic. Real HA spreads nodes across fault domains so single infrastructure failures cannot take quorum. Load balancer health checks must target API server readiness, or clients hammer dead endpoints. Backup thinking belongs to etcd operations generally, while the CKA curriculum no longer lists etcd backup procedures as a tested competency, a revision candidates must respect instead of drilling retired topics. Topology design names failure domains explicitly before counting nodes.

Quorum without fault-domain spread is arithmetic theatre. Place nodes across failure domains.

Verification means reading cluster state back through a second command rather than remembering the apply you issued. For the single control plane growth step, describe the object with kubectl get and kubectl describe, then check the fields that grade the task: image, replicas, ready count, endpoints, bindings, or conditions. Watch rollout and readiness settle instead of assuming the API accepted equals the cluster converged, because controllers reconcile asynchronously and exam snapshots wait for ready state. Check neighbours too: a Service with the wrong selector, a PVC bound to the wrong PV, or a NetworkPolicy selecting the wrong pods all pass apply while failing behaviour. Record the exact kubectl output with timestamps in the ticket, since on a performance exam the controller-visible state is the only evidence that counts, and behaviour after your fix is what the grader simulates. Treat the single control plane growth step as a convergence problem rather than a single command: the API server accepting your manifest is the starting pistol, not the finish line, because controllers, kubelets, and cloud integrations each need their own reconciliation passes before the desired state becomes observable behaviour. Build second-source checks matched to the object type. Deployments converge through ReplicaSet counts and rollout status. Services prove themselves through DNS answers and endpoint slices, never through Service YAML alone. Storage claims prove themselves through Bound status and successful pod mounts in sequence. Nodes prove themselves through conditions returning to Ready with kubelet logs free of the original fault. When two sources disagree, the controller-visible runtime state wins over configuration intentions, and the fix belongs at the source layer feeding the mistaken view. Record command output with timestamps in the ticket, enrol a peer to reproduce your checks without your narration, and only then declare completion. That discipline converts lucky applies into defensible operations, and on a timed performance exam it also stops the most expensive failure mode of all: moving to the next task while the previous one quietly never converged. Under time pressure, run the fastest read-only proof first and the slowest convergence watch second, so partial progress is banked in evidence before the clock forces a decision about where attention earns the most marks.

## How it works in practice

Move a single control plane to stacked HA and upgrade one minor version safely.

1. Plan three control plane nodes across fault domains behind a load balanced endpoint.
2. Add control plane nodes with certificate keys and verify etcd member health.
3. Run kubeadm upgrade plan and upgrade the control plane by one minor.
4. Upgrade kubelet and kubectl on workers and verify node versions align within skew.
5. Prove API availability by killing one control plane node connection and querying another endpoint.

```bash
kubectl get nodes -o wide
kubeadm upgrade plan
sudo kubeadm upgrade apply v1.32.0
kubectl get nodes
kubeadm upgrade node
kubectl version
curl -sk https://lb.example.com:6443/healthz
```

The topology decision precedes mechanics: three stacked nodes across fault domains behind a healthy load balancer. Upgrade planning shows the supported path before applying, control plane moves first within skew rules, and workers follow with kubeadm upgrade node refreshing kubelet configuration. The healthz probe through the load balancer proves client paths, not just node lists.

| Topology | Failure tolerance | Cost shape |
|---|---|---|
| Single control plane | Zero API failures tolerated | Cheapest, fragile |
| Stacked 3-node HA | One control plane loss tolerated | Three hosts plus load balancer |
| External etcd HA | Tolerates loss with separate etcd cluster | More moving parts |

## Common pitfalls

- **Jumping minor versions.** Unsupported paths break APIs. Upgrade one minor at a time.
- **Two node control planes.** Quorum dies with either loss. Odd counts or none.
- **Workers before control plane.** Skew violations risk incompatibility. Control plane leads.
- **HA in one rack.** Shared fate defeats quorum arithmetic. Spread fault domains.
- **Load balancer without health checks.** Clients hammer dead API servers. Probe readiness properly.

## Exam focus

- Select HA topologies by quorum and fault-domain reasoning.
- Upgrade clusters one minor version at a time in order.
- Manage addon and certificate lifecycle alongside versions.
- Prove API availability through load balanced endpoints.

## Summary

- The single control plane growth step comes first: read current cluster state before changing anything.
- **Stacked HA runs three control plane nodes**: In a stacked topology each control plane node runs its own etcd member with the API servers, schedulers, and controller managers.
- **Upgrades proceed one minor version at a time**: Kubernetes supports upgrade by one minor version per step.
- **Lifecycle includes addon and component care**: Cluster lifecycle covers more than versions: CNI upgrades, CSI driver updates, kube-proxy changes, and certificate rotation on long lived clusters.
- **Failure domains decide HA value**: Three control plane nodes in one rack share fate despite quorum arithmetic.
- Prove controller-visible state with describe output and ready counts, not apply success alone.
