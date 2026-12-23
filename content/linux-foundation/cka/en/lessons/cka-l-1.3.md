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
    checked: 2026-12-23
    expect: ["Highly Available topology"]
  - url: https://kubernetes.io/docs/setup/production-environment/tools/kubeadm/install-kubeadm/
    title: "Installing kubeadm (Kubernetes)"
    checked: 2026-12-23
    expect: ["the command to bootstrap the cluster"]
review:
  expert: { by: "", date: "" }
  second: { by: "", date: "" }
status: draft
---

:::brief Architecture and change review: HA topology and v1.36 to v1.37 upgrade
A growing production cluster runs on a single control plane host. Any planned kernel patch or unexpected power loss on that host freezes scheduling and blocks API requests across the cluster. Management approved expanding to a three-node highly available control plane behind a load balancer and stepping the cluster version up one minor release from `v1.36` to `v1.37`. Your task is to choose the right HA topology, spread failure domains, and execute the upgrade in the supported order.
:::

## Stacked HA vs external etcd topologies

`kubeadm` supports two highly available (HA) control plane topologies: stacked etcd and external etcd. Both require a stable load-balanced endpoint in front of the `kube-apiserver` instances so `kubelet`, `kubectl`, and controllers never depend on a single host IP address.

In a **stacked etcd** topology, each control plane node runs the full control plane stack (`kube-apiserver`, `kube-scheduler`, `kube-controller-manager`) alongside a local `etcd` member. It requires fewer total machines (minimum three control plane nodes) and is simpler to deploy and monitor. The trade-off is failure coupling: if one control plane host dies, both an API server instance and an etcd member go offline together.

In an **external etcd** topology, the etcd cluster runs on its own dedicated set of odd-numbered hosts separate from the API server hosts. Losing a control plane node does not remove an etcd quorum member, and you can scale or patch control plane nodes independently of storage nodes. However, it requires at least six hosts (three control plane plus three etcd) and adds separate certificate and network management.

| Topology | Minimum HA hosts | Failure isolation | Operational complexity |
|---|---|---|---|
| Single control plane | 1 host | None (single point of failure) | Lowest, suitable only for labs |
| Stacked etcd HA | 3 control plane hosts | Coupled API server and etcd per host | Moderate, default kubeadm HA path |
| External etcd HA | 3 control plane + 3 etcd hosts | Decoupled API server and etcd failure domains | Higher, separate etcd lifecycle |

## Quorum arithmetic and fault domains

etcd uses the Raft consensus protocol, which requires a strict majority of members to agree before accepting writes. A cluster of size N needs at least floor(N / 2) + 1 healthy members for quorum. That arithmetic explains why odd numbers are mandatory for HA designs:

- **1 node**: quorum is 1; tolerates 0 failures.
- **2 nodes**: quorum is 2; tolerates 0 failures (worse than 1 node because losing either host breaks quorum).
- **3 nodes**: quorum is 2; tolerates 1 failure.
- **5 nodes**: quorum is 3; tolerates 2 failures.

Always pair quorum counts with real physical fault domains. Running three stacked control plane nodes as VMs on the same hypervisor or inside the same rack gives quorum on paper only. A single rack switch or power failure takes out all three members simultaneously. Place each control plane node in a separate availability zone, rack, or physical host. Configure the front-end load balancer with active TCP or HTTPS readiness checks against the API servers (`/readyz` on port `6443`) so dead endpoints drop out of rotation automatically.

:::predict A team runs a two-node control plane cluster to "save one server" while staying redundant. During maintenance they reboot one control plane node. What happens to cluster writes?
Cluster writes halt completely. With two etcd members, Raft quorum requires both members to be online. Losing either host removes majority, making a two-node control plane less resilient than a single-node control plane.
:::

## Joining additional control plane nodes

When initializing a stacked HA cluster with `kubeadm init`, specify `--control-plane-endpoint` pointing to the DNS name or VIP of your load balancer and `--upload-certs` so `kubeadm` temporarily encrypts and uploads shared control plane certificates into a Secret for two hours. Secondary control plane nodes then join with `kubeadm join --control-plane`, the bootstrap token, the CA cert hash, and the `--certificate-key`.

Because certificate keys expire after two hours, generate a new key on an existing control plane node when adding capacity later with `sudo kubeadm init phase upload-certs --upload-certs`. Always verify that `kubeadm join --control-plane` completes cleanly and that the new host shows the `control-plane` role in `kubectl get nodes`.

## Minor version upgrades follow strict ordering

Kubernetes supports upgrading **one minor version at a time** (for example, `v1.36` to `v1.37`, never skipping directly from `v1.35` to `v1.37`). Skipping minor versions bypasses API deprecation warnings and storage migration steps and is not supported. Before starting, verify add-on compatibility for your CNI plugin, CSI driver, and Ingress or Gateway controller against the target Kubernetes release.

Execute a `kubeadm` upgrade in this exact sequence on each node:

1. **Upgrade the first control plane node.** Unhold and upgrade `kubeadm` to the target patch version (`v1.37.0`), run `sudo kubeadm upgrade plan` to verify available paths and manual actions, then run `sudo kubeadm upgrade apply v1.37.0`.
2. **Drain the first control plane node** with `kubectl drain <node> --ignore-daemonsets`, unhold and upgrade `kubelet` and `kubectl`, reload systemd and restart `kubelet` (`sudo systemctl daemon-reload && sudo systemctl restart kubelet`), and uncordon the node.
3. **Upgrade remaining control plane nodes one by one.** On secondary control plane nodes, upgrade `kubeadm` and run `sudo kubeadm upgrade node` (not `upgrade apply`), then drain, upgrade `kubelet` and `kubectl`, restart `kubelet`, and uncordon.
4. **Upgrade worker nodes one by one (or in small batches).** On each worker, upgrade `kubeadm`, run `sudo kubeadm upgrade node`, drain the worker from an admin workstation, upgrade `kubelet` and `kubectl`, restart `kubelet`, and uncordon.

```bash
# On the first control plane node (example stepping from v1.36.x to v1.37.0).
sudo kubeadm upgrade plan
sudo kubeadm upgrade apply v1.37.0

# After draining the node from your admin workstation:
sudo systemctl daemon-reload
sudo systemctl restart kubelet

# On secondary control plane nodes and worker nodes:
sudo kubeadm upgrade node
```

Keep version-skew rules in mind throughout the process. `kubelet` may lag behind `kube-apiserver` by up to three minor versions, but `kubelet` must never be newer than `kube-apiserver`. Upgrading the control plane before workers guarantees you never violate that boundary.

:::warning Notice the CKA v1.37 curriculum scope
As recorded in the CKA Curriculum v1.37 notes, etcd backup and restore is no longer listed as a standalone exam competency after the v1.32 revision. In real production clusters, of course, take and verify an etcd snapshot before every control plane upgrade as part of your change ticket rollback plan.
:::

## Lifecycle covers certificates and API readiness

Cluster lifecycle does not end after a minor version upgrade. `kubeadm`-managed client and serving certificates default to one-year validity. Check expiration dates regularly with `sudo kubeadm certs check-expiration`, and note that `kubeadm upgrade apply` renews control plane certificates automatically as part of the upgrade flow. If a cluster remains on the same minor version past its certificate renewal window, rotate certificates explicitly with `sudo kubeadm certs renew all` and restart the control plane static Pods.

After completing all node upgrades, confirm three independent signals: `kubectl get nodes` lists every node as `Ready` on the target `kubelet` version; `kubectl get pods -n kube-system` shows healthy control plane, CoreDNS, and CNI Pods; and an HTTPS request to the load balancer endpoint (`https://<lb-endpoint>:6443/readyz`) succeeds cleanly even when one control plane node is temporarily cordoned or unreachable.

:::exam-lens Separate upgrade apply from upgrade node
The classic exam distinction is simple: run `kubeadm upgrade apply vX.Y.Z` on the **first** control plane node only. Run `kubeadm upgrade node` on every **additional** control plane node and every **worker** node. Always drain before restarting `kubelet`, uncordon afterward, and re-hold packages so automatic OS updates do not skew your cluster version.
:::
