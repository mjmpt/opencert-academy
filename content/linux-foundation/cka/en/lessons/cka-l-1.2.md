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
    checked: 2026-12-23
    expect: ["failSwapOn"]
  - url: https://kubernetes.io/docs/setup/production-environment/tools/kubeadm/create-cluster-kubeadm/
    title: "Creating a cluster with kubeadm (Kubernetes)"
    checked: 2026-12-23
    expect: ["pod-network-cidr", "admin.conf"]
  - url: https://v1-37.docs.kubernetes.io/docs/reference/setup-tools/kubeadm/kubeadm-token/
    title: "kubeadm token (Kubernetes v1.37 reference)"
    checked: 2026-12-23
    expect: ["--print-join-command", "/etc/kubernetes/admin.conf"]
  - url: https://v1-37.docs.kubernetes.io/docs/reference/setup-tools/kubeadm/kubeadm-reset/
    title: "kubeadm reset (Kubernetes v1.37 reference)"
    checked: 2026-12-23
    expect: ["best effort revert"]
review:
  expert: { by: "", date: "" }
  second: { by: "", date: "" }
status: draft
---

:::brief Change ticket: standing up a three-node lab cluster with kubeadm
A platform team needs a fresh three-node Kubernetes cluster on Linux hosts before an internal integration test. Previous manual builds failed partway through because one host still had swap enabled, another used the wrong cgroup driver between containerd and kubelet, and no one checked whether the pod CIDR matched the chosen CNI plugin. You are asked to prepare all three hosts consistently, initialize the control plane with `kubeadm init`, install a pod network add-on, and join the two workers cleanly.
:::

## Prepare host prerequisites before installing packages

Most `kubeadm` bootstrap failures come from skipped operating system prerequisites rather than Kubernetes itself. Before running `kubeadm init`, verify four areas on every node in the cluster: identity and network uniqueness, swap handling, kernel packet forwarding settings, and container runtime configuration.

Each host must have a unique hostname, a unique MAC address, and a unique `product_uuid`. Kubernetes uses the hostname as the default Node object name, and duplicate machine identifiers can confuse networking plugins or cloud controllers. Confirm that nodes can reach each other over the required control plane and kubelet ports, notably TCP `6443` for the Kubernetes API server and TCP `10250` for the kubelet API. Keep system clocks synchronized across all hosts so TLS certificates issued during bootstrap are valid immediately on every node.

For swap, the standard `kubeadm` path disables swap with `sudo swapoff -a` and comments out swap entries in `/etc/fstab` so swap stays off across reboots. If your environment intentionally runs with swap enabled on modern Linux kernels, you must explicitly configure kubelet swap settings such as `failSwapOn: false` and the chosen `memorySwap.swapBehavior` instead of leaving the defaults in place.

Packet forwarding must be enabled in the kernel so container traffic routes correctly between Pods and across nodes. Set `net.ipv4.ip_forward = 1` under `/etc/sysctl.d/` and load any kernel modules required by your container runtime or chosen CNI plugin, such as `overlay` and `br_netfilter` when bridge netfilter rules are needed. Apply the sysctl settings with `sudo sysctl --system` and verify the active value with `sysctl net.ipv4.ip_forward`.

## Configure the container runtime and install matching packages

Kubernetes delegates container lifecycle operations to a Container Runtime Interface (CRI) implementation such as `containerd` or `CRI-O`. Both the container runtime and the kubelet should use the same cgroup driver. On systemd-based Linux distributions, `systemd` is the recommended driver because running two separate cgroup managers (`systemd` for host services and `cgroupfs` for containers) can cause resource accounting instability under memory pressure.

For `containerd`, verify that the CRI plugin is not disabled in `/etc/containerd/config.toml` and that `SystemdCgroup = true` is set in the runc runtime options when using systemd. Restart `containerd` after any configuration change. Then add the official Kubernetes package repository for the target minor version (for example, `v1.37`) and install `kubelet`, `kubeadm`, and `kubectl`. Hold the packages with your package manager (for example, `apt-mark hold kubelet kubeadm kubectl`) so routine operating system upgrades do not advance Kubernetes components unexpectedly.

| Prerequisite | Why kubeadm checks it | Common symptom when missed |
|---|---|---|
| Unique hostname and MAC | Identifies each Node object and interface | Nodes overwrite or refuse to register cleanly |
| Swap disabled (or configured) | Predictable kubelet memory accounting | `kubelet` fails preflight or refuses to start |
| `net.ipv4.ip_forward=1` | Routes traffic between Pod and Service networks | Cross-node Pod connectivity hangs or drops |
| Matching cgroup driver | Consistent CPU and memory enforcement | Unstable Pods under host resource pressure |
| Pinned `kubeadm`/`kubelet` versions | Respects supported version skew | Preflight mismatch or broken API compatibility |

## Initialize the control plane with kubeadm init

When prerequisites pass on all hosts, run `kubeadm init` on the control plane node. `kubeadm` executes a series of clear phases: preflight checks, generating the cluster CA and component certificates, writing kubeconfigs under `/etc/kubernetes/`, writing static Pod manifests to `/etc/kubernetes/manifests/` for `kube-apiserver`, `kube-controller-manager`, `kube-scheduler`, and `etcd`, waiting for the control plane to become healthy, marking the control plane node with a `NoSchedule` taint, generating a bootstrap token, and installing default add-ons such as CoreDNS and `kube-proxy`.

If your chosen CNI plugin expects a specific pod network CIDR, pass `--pod-network-cidr` during `kubeadm init` and verify that the CIDR does not overlap with your host subnet or Service CIDR (default `10.96.0.0/12`). You can also manage these settings declaratively in a configuration file using `kubeadm init --config kubeadm-config.yaml`, which makes repeat builds auditable in version control.

```bash
# Run on the control plane node after prerequisites and packages are ready.
POD_CIDR="${POD_CIDR:?Set POD_CIDR from selected CNI documentation}"
sudo kubeadm init --pod-network-cidr="$POD_CIDR"

# Configure kubectl for your non-root operator account.
mkdir -p "$HOME/.kube"
sudo cp -i /etc/kubernetes/admin.conf "$HOME/.kube/config"
sudo chown "$(id -u):$(id -g)" "$HOME/.kube/config"
chmod 600 "$HOME/.kube/config"
```

Protect `/etc/kubernetes/admin.conf` and `$HOME/.kube/config` carefully. Those files hold client certificate credentials granting `cluster-admin` privileges to the entire cluster. Restrict file permissions to `0600` and never commit kubeconfig files into a Git repository or paste them into chat tickets.

:::warning Never ignore preflight failures blindly
Passing `--ignore-preflight-errors=all` hides real blockers such as swap left active, missing `ip_forward`, or port conflicts. Fix the underlying host issue reported by preflight so the cluster starts on a supported foundation.
:::

## Install a CNI plugin and verify control plane readiness

Immediately after `kubeadm init` finishes, running `kubectl get nodes` displays the control plane node in the `NotReady` state, and CoreDNS Pods sit in `Pending`. This is expected. Kubernetes does not include a built-in pod network implementation, so the kubelet reports the network as not ready until you install a Container Network Interface (CNI) add-on such as Calico, Cilium, or Flannel.

Apply the reviewed manifest or Helm chart for your selected CNI plugin, making sure its pod CIDR configuration matches what you passed to `kubeadm init`. After the CNI DaemonSet Pods start and write configuration under `/etc/cni/net.d/`, CoreDNS Pods transition to `Running` and the control plane node flips from `NotReady` to `Ready`.

:::predict You complete `kubeadm init` without errors and copy `admin.conf` to `~/.kube/config`. `kubectl get nodes` shows `control-plane-1` as `NotReady`, and both CoreDNS Pods are `Pending`. Should you run `kubeadm reset` and reinstall?
No. A freshly initialized control plane stays `NotReady` and keeps CoreDNS `Pending` until a CNI pod network add-on is installed. Apply the CNI manifest matching your pod CIDR and wait for the node condition to transition to `Ready`.
:::

## Enrol workers with bootstrap tokens and CA pinning

At the end of `kubeadm init`, `kubeadm` prints a `kubeadm join` command containing three critical elements: the API server endpoint, a bootstrap token, and a SHA-256 hash of the cluster CA certificate (`--discovery-token-ca-cert-hash`). The CA hash pins the cluster identity so a worker refuses to join a spoofed API server.

Bootstrap tokens created by `kubeadm init` expire after 24 hours by default. If you add a worker later and the original token has expired, generate a fresh token and print the full join command on the control plane node:

```bash
sudo kubeadm token list
sudo kubeadm token create --print-join-command
```

Run the printed `kubeadm join` command with `sudo` on each worker node after completing the same host prerequisites and package installation. Diagnose the join error before retrying. On a disposable worker that partially joined, inspect the node and local state first. If you decide to discard that attempt, use `sudo kubeadm reset` on that worker. Never use reset on a working node merely to retry a command.

## Declarative kubeadm configuration for repeatable builds

Command-line flags work well for quick labs, but repeatable clusters benefit from a version-controlled configuration file. You can print the default configuration structure with `kubeadm config print init-defaults`, edit fields such as `localAPIEndpoint.advertiseAddress`, `networking.podSubnet`, `networking.serviceSubnet`, and `nodeRegistration.criSocket`, and run `sudo kubeadm init --config kubeadm-config.yaml`.

Recording the exact `kubeadm` configuration alongside your CNI manifest and package version makes future audits, rebuilds, and minor version upgrades much easier. When debugging a cluster later, you can compare the live ClusterConfiguration ConfigMap (`kubectl -n kube-system get cm kubeadm-config -o yaml`) against the file you checked into Git.

:::exam-lens Know the bootstrap sequence and artifact locations
Remember the exact order: prerequisites (swap, sysctl, runtime and cgroup driver), matching `kubeadm`/`kubelet`/`kubectl` packages, `kubeadm init` with matching `--pod-network-cidr`, copying `/etc/kubernetes/admin.conf` with restricted permissions, installing the CNI plugin so nodes become `Ready`, and joining workers with `kubeadm token create --print-join-command`. Know that static Pod manifests live under `/etc/kubernetes/manifests/`.
:::
