---
id: cka-l-1.2
exam: cka
exam_version: "CKA Curriculum v1.37 competencies; exam environment Kubernetes v1.37"
objective_ids: [cka-1.2]
lang: zh-hans
title: "使用 kubeadm 安装集群: 先构建控制平面"
summary: "准备节点前置条件(含容器运行时与 kubelet)并使用 kubeadm 创建 Kubernetes 集群。"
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

:::brief 变更工单: 用 kubeadm 搭建三节点实验集群
平台团队需要在内部集成测试前，在 Linux 主机上部署一套全新的三节点 Kubernetes 集群。此前的手动搭建中途失败，原因是某台主机未关闭 swap，另一台主机上 containerd 与 kubelet 的 cgroup 驱动不一致，且没人核对 pod CIDR 是否与所选 CNI 插件匹配。请统一准备三台主机，使用 `kubeadm init` 初始化控制平面，安装 Pod 网络插件，并干净地加入两个工作节点。
:::

## 安装软件包前先准备主机前置条件

多数 `kubeadm` 初始化失败源自跳过的操作系统前置条件，而非 Kubernetes 本身。执行 `kubeadm init` 前，在每个节点核对四个方面: 身份与网络唯一性、swap 处理、内核数据包转发设置以及容器运行时配置。

每台主机必须拥有唯一的主机名、MAC 地址和 `product_uuid`。Kubernetes 默认将主机名作为 Node 对象名称，重复的机器标识可能干扰网络插件或云控制器。确认节点之间在必需的控制平面与 kubelet 端口上互通，尤其是 API 服务器的 TCP `6443` 和 kubelet API 的 TCP `10250`。保持各主机时钟同步，确保初始化签发的 TLS 证书在所有节点立即可用。

对于 swap，标准 `kubeadm` 路径通过 `sudo swapoff -a` 关闭 swap，并注释 `/etc/fstab` 中的 swap 条目以在重启后保持关闭。如果在较新的 Linux 内核上确实需要启用 swap，则必须显式配置 `failSwapOn: false` 和 `memorySwap.swapBehavior` 等 kubelet 参数，而非沿用默认值。

启用内核数据包转发以确保容器流量在 Pod 之间和跨节点正确路由。在 `/etc/sysctl.d/` 下设置 `net.ipv4.ip_forward = 1`，并根据运行时或 CNI 要求加载内核模块(需要网桥 netfilter 时加载 `overlay` 和 `br_netfilter`)。运行 `sudo sysctl --system` 生效，并用 `sysctl net.ipv4.ip_forward` 核验当前值。

## 配置容器运行时并安装匹配版本软件包

Kubernetes 将容器生命周期操作委托给 `containerd` 或 `CRI-O` 等容器运行时接口(CRI)实现。容器运行时和 kubelet 应使用相同的 cgroup 驱动。在基于 systemd 的 Linux 发行版上推荐使用 `systemd`，避免混用两个 cgroup 管理器导致内存压力下资源统计异常。

对于 `containerd`，核查 `/etc/containerd/config.toml` 中 CRI 插件未被禁用，且使用 systemd 时 runc 选项中设置了 `SystemdCgroup = true`。修改后重启 `containerd`。随后添加目标次版本(例如 `v1.37`)的官方 Kubernetes 软件包仓库，安装 `kubelet`、`kubeadm`、`kubectl`，并锁定版本(如 `apt-mark hold kubelet kubeadm kubectl`)以防日常系统更新意外升级 Kubernetes 组件。

| 前置条件 | kubeadm 检查原因 | 遗漏后的常见症状 |
|---|---|---|
| 唯一主机名与 MAC | 区分每个 Node 对象和网卡 | 节点覆盖或无法正常注册 |
| 关闭(或显式配置) swap | 确保 kubelet 内存核算稳定 | `kubelet` 预检失败或拒绝启动 |
| `net.ipv4.ip_forward=1` | 在 Pod 和 Service 网络间转发流量 | 跨节点 Pod 通信挂起或丢包 |
| 一致的 cgroup 驱动 | 统一 CPU 与内存控制 | 主机资源吃紧时 Pod 不稳定 |
| 锁定 `kubeadm`/`kubelet` 版本 | 符合版本偏差策略 | 预检不匹配或 API 不兼容 |

## 使用 kubeadm init 初始化控制平面

所有主机准备完毕后，在控制平面节点运行 `kubeadm init`。它会依次执行预检、生成集群 CA 和组件证书、在 `/etc/kubernetes/` 下生成 kubeconfig、在 `/etc/kubernetes/manifests/` 写入 `kube-apiserver`、`kube-controller-manager`、`kube-scheduler`、`etcd` 的静态 Pod 清单、等待控制平面就绪、为控制平面节点添加 `NoSchedule` 污点、生成引导令牌并安装 CoreDNS 与 `kube-proxy` 等默认插件。

如果所选 CNI 插件要求特定 Pod 网段，在 `kubeadm init` 时传入 `--pod-network-cidr`，并确认其不与主机子网或 Service 网段(默认 `10.96.0.0/12`)重叠。也可以在配置文件中声明这些参数并运行 `kubeadm init --config kubeadm-config.yaml`，使重复构建更易于纳入版本控制和审计。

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

务必妥善保护 `/etc/kubernetes/admin.conf` 和 `$HOME/.kube/config`。这些文件保存着拥有全集群 `cluster-admin` 权限的客户端证书。将文件权限限制为 `0600`，严禁提交到 Git 仓库或粘贴到工单聊天中。

:::warning 切勿盲目忽略预检失败
加上 `--ignore-preflight-errors=all` 会掩盖 swap 未关闭、`ip_forward` 未开启或端口冲突等真实问题。应逐一修复预检报告的主机问题，让集群建立在受支持的基础上。
:::

## 安装 CNI 插件并验证控制平面就绪

`kubeadm init` 刚结束时，执行 `kubectl get nodes` 会看到控制平面节点处于 `NotReady` 状态，CoreDNS Pod 也停留在 `Pending`。这是正常现象。Kubernetes 本身不内置 Pod 网络实现，因此在安装 Calico、Cilium、Flannel 等容器网络接口(CNI)插件之前，kubelet 会报告网络未就绪。

应用经审阅且 Pod CIDR 与 `kubeadm init` 一致的 CNI 清单或 Helm Chart。当 CNI DaemonSet Pod 启动并在 `/etc/cni/net.d/` 写入配置后，CoreDNS Pod 会变为 `Running`，控制平面节点也会从 `NotReady` 转为 `Ready`。

:::predict 你无报错完成了 `kubeadm init`，并把 `admin.conf` 复制到 `~/.kube/config`。`kubectl get nodes` 显示 `control-plane-1` 为 `NotReady`，两个 CoreDNS Pod 为 `Pending`。是否应运行 `kubeadm reset` 重新安装？
不需要。在安装 CNI Pod 网络插件之前，刚初始化的控制平面保持 `NotReady`、CoreDNS 保持 `Pending` 属于预期行为。应用与 Pod CIDR 匹配的 CNI 清单并等待节点转为 `Ready` 即可。
:::

## 使用引导令牌和 CA 固定加入工作节点

`kubeadm init` 结束时会打印一条 `kubeadm join` 命令，包含 API 服务器地址、引导令牌以及集群 CA 证书的 SHA-256 哈希(`--discovery-token-ca-cert-hash`)。CA 哈希用于固定集群身份，防止工作节点误加入伪造的 API 服务器。

`kubeadm init` 生成的引导令牌默认 24 小时后过期。若后续新增工作节点时原令牌已过期，可在控制平面节点重新生成令牌和完整加入命令:

```bash
sudo kubeadm token list
sudo kubeadm token create --print-join-command
```

在完成相同前置条件和软件包安装的每个工作节点上，使用 `sudo` 执行打印出的 `kubeadm join` 命令。 重试前先排查加入错误。对于只完成部分加入步骤的一次性工作节点，先检查节点与本地状态。确实需要放弃本次加入时，仅在该工作节点上运行 `sudo kubeadm reset`。正常运行的节点不应该仅为了重试一个命令而重置。

## 可重复构建的声明式 kubeadm 配置

命令行标志适合快速实验，但可重复集群更适合使用纳入版本控制的配置文件。可通过 `kubeadm config print init-defaults` 输出默认结构，按需修改 `localAPIEndpoint.advertiseAddress`、`networking.podSubnet`、`networking.serviceSubnet`、`nodeRegistration.criSocket` 等字段，再运行 `sudo kubeadm init --config kubeadm-config.yaml`。

将 `kubeadm` 配置文件与 CNI 清单及软件包版本一并记录，可大幅简化日后的审计、重建和次版本升级。排障时也可以将实时 ConfigMap(`kubectl -n kube-system get cm kubeadm-config -o yaml`)与 Git 中的文件做对比。

:::exam-lens 牢记初始化顺序与关键文件位置
请记住完整顺序: 前置条件(swap、sysctl、运行时与 cgroup 驱动)、匹配版本的 `kubeadm`/`kubelet`/`kubectl`、带 `--pod-network-cidr` 的 `kubeadm init`、复制并限制权限的 `/etc/kubernetes/admin.conf`、安装 CNI 让节点达到 `Ready`，以及通过 `kubeadm token create --print-join-command` 加入工作节点。静态 Pod 清单存放在 `/etc/kubernetes/manifests/`。
:::
