---
id: cka-l-1.2
exam: cka
exam_version: "CKA Curriculum v1.37 competencies; exam environment Kubernetes v1.37"
objective_ids: [cka-1.2]
lang: en
title: "Installing a kubeadm cluster: control plane first"
summary: "Prepare nodes and create a Kubernetes cluster with kubeadm, including container runtime and kubelet prerequisites."
origin: ai-draft
sources:
  - url: https://kubernetes.io/docs/setup/production-environment/tools/kubeadm/install-kubeadm/
    title: "Installing kubeadm (Kubernetes)"
    checked: 2026-12-13
    expect: ["failSwapOn"]
  - url: https://kubernetes.io/docs/setup/production-environment/tools/kubeadm/create-cluster-kubeadm/
    title: "Creating a cluster with kubeadm (Kubernetes)"
    checked: 2026-12-13
    expect: ["pod-network-cidr", "admin.conf"]
review:
  expert: { by: "", date: "" }
  second: { by: "", date: "" }
status: draft
---

## Scenario

A small platform team must stand up a three node cluster from bare Ubuntu machines. The administrator checks the Kubernetes package repository and runtime prerequisites, configures swap for kubelet, loads required kernel modules, then uses kubeadm init to bring up the control plane. The administrator follows the sequence deliberately, because most first-boot failures trace to prerequisites skipped under time pressure: swap left on, wrong runtime socket, or firewall rules fighting the CNI that comes next.

## What you need to know

### Node preparation precedes kubeadm init

Each node needs a container runtime recognised by kubelet and compatible kubeadm and kubelet packages. In the standard kubeadm setup, disable swap or explicitly configure kubelet to tolerate it. Prepare the kernel modules and sysctl settings required by the chosen CNI. Hostnames must be unique and resolvable. Time synchronisation matters for certificate validity windows. These prerequisites are not ceremony; kubeadm preflight checks report each failure precisely when run. The administrator fixes preflight findings before init rather than forcing past them, because forced clusters degrade mysteriously later.

Run preflight honestly. Forcing past swap or runtime errors stores failures for later.

### kubeadm init bootstraps the control plane

kubeadm init pulls control plane images, generates certificates, writes the kubeconfig for cluster administration, and installs static pod manifests for the API server, scheduler, controller manager, and etcd. The output prints a kubeadm join command with a token and discovery details for workers. The admin kubeconfig at ~/.kube/config grants cluster administration and must be protected accordingly. Installing a CNI such as Calico, Cilium, or Flannel follows, because nodes stay NotReady until pod networking exists. Verifying with kubectl get nodes shows the control plane Ready after CNI deployment, the first real success signal.

NotReady without CNI is expected. Ready nodes after CNI prove the bootstrap chain.

### Tokens and join commands enrol workers securely

The token printed by init expires by default after a period, forcing fresh token creation with kubeadm token create for later joins. The join command carries the API server endpoint, token, and a CA certificate hash that pins the cluster identity. Workers run the join command with sudo, install the same package versions, and appear as nodes pending CNI readiness. Resetting a mistyped join with kubeadm reset cleans local state. Exam tasks simulate installed clusters, but command shapes and token handling are graded knowledge, including knowing workers join rather than init.

Tokens expire by design. Create fresh join commands instead of hoarding old ones.

### Configuration files describe intent declaratively

kubeadm config files let teams version control cluster shape: API server endpoints, pod and service CIDRs, feature gates, and image repositories. kubeadm init --config applies them deterministically, preferable to interactive defaults for repeatable builds. Networking CIDRs chosen at init constrain later growth, so sizing pod and service ranges belongs in design. The scenario team records its config file in git, making rebuilds reproducible. Declarative intent also helps debugging, because running configuration can be diffed against the file that produced it.

Version the kubeconfig and cluster config together. Reproducible inits beat remembered incantations.

Verification means reading cluster state back through a second command rather than remembering the apply you issued. For the bare-metal three node bootstrap, describe the object with kubectl get and kubectl describe, then check the fields that grade the task: image, replicas, ready count, endpoints, bindings, or conditions. Watch rollout and readiness settle instead of assuming the API accepted equals the cluster converged, because controllers reconcile asynchronously and exam snapshots wait for ready state. Check neighbours too: a Service with the wrong selector, a PVC bound to the wrong PV, or a NetworkPolicy selecting the wrong pods all pass apply while failing behaviour. Record the exact kubectl output with timestamps in the ticket, since on a performance exam the controller-visible state is the only evidence that counts, and behaviour after your fix is what the grader simulates. Treat the bare-metal three node bootstrap as a convergence problem rather than a single command: the API server accepting your manifest is the starting pistol, not the finish line, because controllers, kubelets, and cloud integrations each need their own reconciliation passes before the desired state becomes observable behaviour. Build second-source checks matched to the object type. Deployments converge through ReplicaSet counts and rollout status. Services prove themselves through DNS answers and endpoint slices, never through Service YAML alone. Storage claims prove themselves through Bound status and successful pod mounts in sequence. Nodes prove themselves through conditions returning to Ready with kubelet logs free of the original fault. When two sources disagree, the controller-visible runtime state wins over configuration intentions, and the fix belongs at the source layer feeding the mistaken view. Record command output with timestamps in the ticket, enrol a peer to reproduce your checks without your narration, and only then declare completion. That discipline converts lucky applies into defensible operations, and on a timed performance exam it also stops the most expensive failure mode of all: moving to the next task while the previous one quietly never converged. Under time pressure, run the fastest read-only proof first and the slowest convergence watch second, so partial progress is banked in evidence before the clock forces a decision about where attention earns the most marks.

## How it works in practice

Bootstrap a single control plane cluster with kubeadm end to end.

1. Prepare all nodes: configure a supported runtime, add the Kubernetes package repository for the target minor version, install kubelet and kubeadm, disable swap or configure kubelet swap tolerance, and apply the kernel settings required by the selected CNI.
2. Run kubeadm init on the control plane node with the chosen pod CIDR.
3. Install the admin kubeconfig and restrict its file permissions.
4. Deploy a CNI plugin and wait for the control plane node to read Ready.
5. Create a fresh join token and enrol a worker, verifying its Ready state.

```bash
# Use a fresh lab node with the reviewed calico.yaml manifest and a matching POD_CIDR.
sudo swapoff -a
sudoedit /etc/fstab  # remove or comment only the active swap entry
sudo apt-get update
sudo apt-get install -y kubelet kubeadm kubectl  # after configuring the versioned Kubernetes repository
POD_CIDR="${POD_CIDR:?Set POD_CIDR from selected CNI documentation}"
sudo kubeadm init --pod-network-cidr="$POD_CIDR"
mkdir -p ~/.kube && sudo cp /etc/kubernetes/admin.conf ~/.kube/config && sudo chown $(id -u):$(id -g) ~/.kube/config
kubectl apply -f calico.yaml
kubectl get nodes
```

Preparation removes the classic kubelet blockers before init runs. Set POD_CIDR to a valid range required by the selected CNI before running the command. Do not copy a sample range without checking the plugin documentation. Protecting admin.conf matters immediately since it is cluster administration in a file. CNI installation converts the expected NotReady state into Ready, proving the chain from packages to networking.

| Step | Command shape | Proof |
|---|---|---|
| Prepare nodes | swapoff, modules, sysctls, packages | kubeadm preflight clean |
| Init control plane | kubeadm init --pod-network-cidr | admin.conf written, join command printed |
| Install CNI | kubectl apply -f cni.yaml | Node Ready |
| Join worker | sudo kubeadm join ... | Worker Ready in get nodes |

## Common pitfalls

- **Ignoring active swap.** With the default settings, kubelet refuses to start. Disable swap for this lab or deliberately configure swap tolerance.
- **Losing the join token.** Expired tokens block enrolment. Create fresh tokens with kubeadm token create.
- **Exposing admin.conf.** It is cluster root in a file. Restrict permissions immediately.
- **Expecting Ready before CNI.** Nodes stay NotReady until pod networking exists. Install CNI next.
- **Version skew improvisation.** Use compatible kubeadm and kubelet versions. Install kubectl using the version-skew policy for the target cluster.

## Exam focus

- Prepare nodes for kubeadm with runtime, swap, and kernel prerequisites.
- Initialise the control plane and protect the admin kubeconfig.
- Install CNI networking to reach Ready state.
- Enrol workers with fresh tokens and certificate pinning.

## Summary

- The bare-metal three node bootstrap comes first: read current cluster state before changing anything.
- **Node preparation precedes kubeadm init**: Each node needs a container runtime recognised by kubelet and compatible kubeadm and kubelet packages. In the standard kubeadm setup, disable swap or explicitly configure kubelet to tolerate it. Prepare the kernel modules and sysctl settings required by the chosen CNI.
- **kubeadm init bootstraps the control plane**: kubeadm init pulls control plane images, generates certificates, writes the kubeconfig for cluster administration, and installs static pod manifests for the API server, scheduler, controller manager, and etcd.
- **Tokens and join commands enrol workers securely**: The token printed by init expires by default after a period, forcing fresh token creation with kubeadm token create for later joins.
- **Configuration files describe intent declaratively**: kubeadm config files let teams version control cluster shape: API server endpoints, pod and service CIDRs, feature gates, and image repositories.
- Prove controller-visible state with describe output and ready counts, not apply success alone.
