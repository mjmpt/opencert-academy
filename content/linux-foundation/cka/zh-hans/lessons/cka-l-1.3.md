---
id: cka-l-1.3
exam: cka
exam_version: "CKA Curriculum v1.37 competencies; exam environment Kubernetes v1.37"
objective_ids: [cka-1.3]
lang: zh-hans
title: "集群生命周期与高可用控制平面"
summary: "管理包含版本升级在内的集群生命周期，并实现高可用控制平面拓扑。"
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

:::brief 架构与变更评审: 高可用拓扑与 v1.36 到 v1.37 升级
一套快速增长的生产集群目前仍运行在单控制平面主机上。只要该主机进行内核打补丁或发生意外断电，全集群的调度与 API 请求就会中断。管理层已批准将其扩展为负载均衡后端的三节点高可用控制平面，并将版本从 `v1.36` 顺升一个次版本到 `v1.37`。请选择合适的 HA 拓扑，分散故障域，并按受支持的顺序执行升级。
:::

## 堆叠式 HA 与外部 etcd 拓扑

`kubeadm` 支持两种高可用(HA)控制平面拓扑: 堆叠式(stacked)etcd 与外部(external)etcd。两者都需要在 `kube-apiserver` 实例前方部署稳定的负载均衡端点，避免 `kubelet`、`kubectl` 和控制器依赖单一主机 IP。

在**堆叠式 etcd** 拓扑中，每台控制平面节点在运行控制平面组件(`kube-apiserver`、`kube-scheduler`、`kube-controller-manager`)的同时运行本地 `etcd` 成员。所需主机更少(最少 3 台)，部署和监控更简洁。权衡在于故障耦合: 一台控制平面主机宕机时，一个 API 服务器实例和一个 etcd 成员会同时离线。

在**外部 etcd** 拓扑中，etcd 集群独立运行在另一组奇数台专用主机上，与 API 服务器主机分离。失去一台控制平面节点不会损失 etcd 仲裁成员，也可以独立扩缩容或更新控制平面与存储节点。不过它至少需要 6 台主机(3 台控制平面加 3 台 etcd)，证书与网络管理也更复杂。

| 拓扑 | 最小 HA 主机数 | 故障隔离 | 运维复杂度 |
|---|---|---|---|
| 单控制平面 | 1 台 | 无(单点故障) | 最低，仅适合实验环境 |
| 堆叠式 etcd HA | 3 台控制平面 | 每主机耦合 API 服务器与 etcd | 适中，kubeadm 默认 HA 路径 |
| 外部 etcd HA | 3 台控制平面 + 3 台 etcd | API 服务器与 etcd 故障域解耦 | 较高，需单独管理 etcd 生命周期 |

## 仲裁计算与故障域

etcd 使用 Raft 共识协议，在接受写入前需要严格多数成员达成一致。规模为 N 的集群至少需要 floor(N / 2) + 1 个健康成员才能维持仲裁(quorum)。这一计算解释了为什么 HA 设计必须采用奇数节点:

- **1 个节点**: 仲裁数为 1，容忍 0 个故障。
- **2 个节点**: 仲裁数为 2，容忍 0 个故障(比 1 个节点更差，因为任意一台宕机都会丢失仲裁)。
- **3 个节点**: 仲裁数为 2，容忍 1 个故障。
- **5 个节点**: 仲裁数为 3，容忍 2 个故障。

务必将仲裁数量与真实的物理故障域分散结合起来。把三台堆叠式控制平面虚拟机放在同一宿主机或同一机柜内，只是纸面上的仲裁。一次机柜交换机或电源故障就会让全部三个成员同时离线。应将各控制平面节点分散到不同可用区、机柜或物理主机，并为前端负载均衡器配置针对 API 服务器 `/readyz`(端口 `6443`)的主动 TCP/HTTPS 就绪检查，自动摘除故障后端。

:::predict 某团队为了“省一台服务器又保持冗余”运行着双节点控制平面。维护重启其中一台节点时，集群写入会发生什么？
集群写入会完全停止。对于 2 个 etcd 成员，Raft 仲裁要求两个成员同时在线。任意一台离线都会丧失多数派，使双节点控制平面的容错能力反而低于单节点。
:::

## 加入额外的控制平面节点

使用 `kubeadm init` 初始化堆叠式 HA 集群时，指定指向负载均衡域名或 VIP 的 `--control-plane-endpoint`，并加上 `--upload-certs`，让 `kubeadm` 将共享的控制平面证书加密上传至 Secret(有效期两小时)。后续控制平面节点使用 `kubeadm join --control-plane` 搭配引导令牌、CA 证书哈希及 `--certificate-key` 加入集群。

由于证书密钥两小时后过期，日后新增节点时可在现有控制平面节点运行 `sudo kubeadm init phase upload-certs --upload-certs` 生成新密钥。确认 `kubeadm join --control-plane` 完成后，`kubectl get nodes` 应显示新节点带有 `control-plane` 角色。

## 次版本升级遵循严格顺序

Kubernetes 仅支持**每次升级一个次版本**(例如 `v1.36` 升到 `v1.37`，禁止从 `v1.35` 直接跳到 `v1.37`)。跨版本跳升会绕过 API 弃用提示与存储迁移步骤，不受官方支持。开始前请核对 CNI 插件、CSI 驱动以及 Ingress/Gateway 控制器与目标版本的兼容性。

在各节点上按以下顺序执行 `kubeadm` 升级:

1. **升级第一台控制平面节点。** 解除 `kubeadm` 锁定并升级到目标补丁版本(`v1.37.0`)，运行 `sudo kubeadm upgrade plan` 查看可用路径和手动操作，然后运行 `sudo kubeadm upgrade apply v1.37.0`。
2. **驱逐第一台控制平面节点。** 运行 `kubectl drain <node> --ignore-daemonsets`，解除锁定并升级 `kubelet` 和 `kubectl`，执行 `sudo systemctl daemon-reload && sudo systemctl restart kubelet`，最后 uncordon 恢复调度。
3. **逐台升级其余控制平面节点。** 在辅助控制平面节点上升级 `kubeadm` 后运行 `sudo kubeadm upgrade node`(而非 `upgrade apply`)，再依次 drain、升级 `kubelet`/`kubectl`、重启 `kubelet`、uncordon。
4. **逐台(或小批)升级工作节点。** 在每个工作节点升级 `kubeadm`、运行 `sudo kubeadm upgrade node`、在管理机 drain、升级 `kubelet`/`kubectl`、重启 `kubelet` 并 uncordon。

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

整个过程要留意版本偏差策略。`kubelet` 可以落后 `kube-apiserver` 最多三个次版本，但绝不能比 `kube-apiserver` 更新。先升级控制平面再升级工作节点即可保证不违反这一边界。

:::warning 注意 CKA v1.37 考纲范围
正如 CKA Curriculum v1.37 说明所记录，自 v1.32 修订起 etcd 备份与恢复不再作为独立考核能力列出。不过在真实生产环境中，每次控制平面升级前都应备份并校验 etcd 快照，作为变更工单的回滚保障。
:::

## 生命周期同样涵盖证书与 API 可用性

集群生命周期不止于次版本升级。`kubeadm` 管理的客户端和服务端证书默认有效期为一年。定期运行 `sudo kubeadm certs check-expiration` 检查到期时间；`kubeadm upgrade apply` 会在升级期间自动续签控制平面证书。若集群长期停留在同一版本接近过期，可运行 `sudo kubeadm certs renew all` 手动续签并重启控制平面静态 Pod。

全部节点升级后核对三项独立信号: `kubectl get nodes` 显示所有节点处于目标 `kubelet` 版本且为 `Ready`；`kubectl get pods -n kube-system` 显示控制平面、CoreDNS 和 CNI Pod 全部健康；即使临时隔离或断开一台控制平面节点，访问负载均衡端点(`https://<lb-endpoint>:6443/readyz`)仍能成功响应。

:::exam-lens 区分 upgrade apply 与 upgrade node
经典考点非常清晰: 仅在**第一台**控制平面节点运行 `kubeadm upgrade apply vX.Y.Z`，在其余**辅助控制平面节点**和**所有工作节点**上运行 `kubeadm upgrade node`。重启 `kubelet` 前先 drain，结束后记得 uncordon 并重新锁定软件包版本。
:::
