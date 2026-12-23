---
id: cka-l-1.2b
exam: cka
exam_version: "CKA Curriculum v1.37 competencies; exam environment Kubernetes v1.37"
objective_ids: [cka-1.2]
lang: zh-hans
title: "管理工作节点: 标签、污点与节点生命周期"
summary: "随着集群成员变化，执行工作节点加入、打标签、设置污点、drain 驱逐与移除操作。"
origin: ai-draft
sources:
  - url: https://kubernetes.io/docs/setup/production-environment/tools/kubeadm/install-kubeadm/
    title: "Installing kubeadm (Kubernetes)"
    checked: 2026-12-23
    expect: ["the command to bootstrap the cluster"]
  - url: https://www.cncf.io/certification/expert/cka
    title: "CKA (CNCF)"
    checked: 2026-12-23
    expect: ["Cluster Architecture, Installation & Configuration", "Troubleshooting"]
review:
  expert: { by: "", date: "" }
  second: { by: "", date: "" }
status: draft
---

:::brief 维护工单: 在不中断服务的前提下下线故障工作节点
硬件监控发现 `worker-3` 出现内存错误，其上正运行着多个无状态 API 副本、一个 DaemonSet 日志代理以及一个独立维护 Pod。替代节点 `worker-4` 已上架，准备加入集群承担专用 GPU 工作负载池。你需要遵守 PodDisruptionBudget 安全驱逐 `worker-3`，同时清理 Kubernetes Node 对象和主机状态，加入 `worker-4`，并设置标签与污点，确保只有获批的 GPU 工作负载能调度到该节点。
:::

## 工作节点加入同时绑定主机身份与 API 对象

向 `kubeadm` 集群添加工作节点会在两侧建立关联: etcd 中保存的 `Node` 对象，以及 Linux 主机 `/etc/kubernetes/` 和 `/var/lib/kubelet/` 下的 kubelet 配置与客户端证书。工作节点运行 `kubeadm join` 时，kubelet 会使用引导令牌连接 API 服务器，校验证书哈希，生成自身客户端证书，并携带容量、可分配资源、运行时版本和拓扑标签注册 Node 对象。

由于节点成员关系同时存在于两侧，仅删除 Node 对象并不会重置主机。该主机上的 kubelet 仍保留旧证书，可能尝试重连或与后续重新加入冲突。计划复用或重新加入机器时，务必将控制平面上的 `kubectl delete node <name>` 与下线主机上的 `sudo kubeadm reset` 配对执行。

## 标签将调度引导至匹配的硬件池

标签是附加在 Node 对象上的键值对，用于标示 `topology.kubernetes.io/zone`、环境层级、存储速度或 GPU 硬件等调度属性。工作负载通过 `nodeSelector` 或 `nodeAffinity` 引用这些标签。在节点池所有成员上保持标签一致，可以让调度行为可预测，并保障专用硬件留给真正需要的任务。

使用 `kubectl label nodes` 添加、覆盖或删除标签:

```bash
kubectl label nodes worker-4 pool=gpu accelerator=nvidia-a100
kubectl label nodes worker-4 pool=gpu-prod --overwrite
kubectl label nodes worker-4 accelerator-
```

末尾加短横线即可移除对应标签键。修改节点标签不会驱逐已在节点上运行的 Pod，仅影响 `kube-scheduler` 的后续调度决定。宣布节点池就绪前，请与工作负载 `nodeSelector` 的键名和取值逐字核对。

## 污点与 cordon 控制哪些 Pod 可以落地

标签用来吸引兼容的工作负载，污点(taint)则用来排斥不兼容的工作负载。污点包含键、可选值和效果(effect)三部分。Kubernetes 支持三种污点效果:

| 污点效果 | 对无匹配容忍度的新 Pod 的影响 | 对已运行 Pod 的影响 |
|---|---|---|
| `NoSchedule` | 禁止调度到该节点 | 保持继续运行，不受影响 |
| `PreferNoSchedule` | 调度器尽量避免调度到该节点 | 保持继续运行，不受影响 |
| `NoExecute` | 禁止调度到该节点 | 驱逐(立即或在 `tolerationSeconds` 后) |

要让 `worker-4` 专供 GPU 工作负载使用，可执行 `kubectl taint nodes worker-4 dedicated=gpu:NoSchedule`。只有携带匹配容忍度的 Pod 才能调度到此节点。将污点与标签(`pool=gpu`)配合使用可兼顾两面: 污点阻止普通 Pod 落入，标签加 `nodeSelector`/`nodeAffinity` 将 GPU Pod 引导过来。移除污点同样使用末尾短横线语法: `kubectl taint nodes worker-4 dedicated=gpu:NoSchedule-`。

使用 `kubectl cordon worker-3` 隔离节点会将 `spec.unschedulable` 设为 `true`，并由节点控制器加上 `node.kubernetes.io/unschedulable:NoSchedule` 污点。现有 Pod 继续运行，新 Pod 不再调度进来。这是维护窗口、硬件更换和系统补丁的第一步非破坏性操作。若无需下线节点，完成后执行 `kubectl uncordon worker-3` 即可恢复正常调度。

## drain 遵守 PodDisruptionBudget 并对裸 Pod 发出警告

隔离 `worker-3` 后，使用 `kubectl drain` 安全驱逐其上的工作负载。`drain` 会先确保节点处于 cordon 状态，再通过 Kubernetes Eviction API 逐个驱逐 Pod，从而遵守匹配的 `PodDisruptionBudget`(PDB)自愿中断规则。由 `Deployment`、`StatefulSet`、`ReplicaSet` 管理的 Pod 会自动在其他健康节点上重建。

绝大多数 drain 命令都会用到以下两个参数:

- `--ignore-daemonsets` 跳过 `DaemonSet` 管理的 Pod(例如 CNI 代理、`kube-proxy`、日志采集代理)，因为它们固定部署在每个节点上，无法简单迁移到其他节点。
- `--delete-emptydir-data` 允许驱逐挂载了本地 `emptyDir` 卷的 Pod，并提醒你其中的临时数据将在 Pod 终止时被丢弃。

:::warning 传递 force 前先看清裸 Pod 警告
如果节点上运行着不属于任何控制器的独立 Pod，默认情况下 `kubectl drain` 会拒绝驱逐它，因为删除后没有任何组件会重新创建它。传入 `--force` 会永久删除该 Pod。继续前请先确认是否仍需保留或手动迁移。
:::

```bash
kubectl cordon worker-3
kubectl drain worker-3 --ignore-daemonsets --delete-emptydir-data
kubectl get pods -A --field-selector spec.nodeName=worker-3
kubectl delete node worker-3
```

务必通过 `--field-selector spec.nodeName=worker-3` 检查节点上还残留哪些 Pod。正常情况下应仅剩 DaemonSet Pod(如果是控制平面节点，还包括静态 Pod)。关闭下线主机前，请确认被驱逐的 Deployment 和 StatefulSet 替代副本已在健康节点上变为 `Ready`。

:::predict 管理员运行 `kubectl drain worker-3 --ignore-daemonsets` 时看到报错 `Cannot evict pod as it would violate the pod's disruption budget`。是否应该立刻执行 `kubectl delete pod --force --grace-period=0` 删除该 Pod？
不应该。PodDisruptionBudget 正在替代副本尚未就绪时保护最低可用性。在考虑绕过预算前，请等待替代副本启动，或排查为何可用副本数低于 PDB 阈值。
:::

## 端到端验证替代节点

清空并从 API 删除 `worker-3` 后，在该主机执行 `sudo kubeadm reset`；如需复用该机器，还应按 CNI 文档清理残留的 CNI 或 `iptables` 状态。在 `worker-4` 上执行从控制平面新生成的 `kubeadm join` 命令，待 `kubectl get nodes` 显示 `Ready` 后打上节点池标签和专用污点，并通过 `kubectl describe node worker-4` 核验。

describe 输出中重点检查四项: `Conditions` 显示 `Ready=True` 且无内存、磁盘或 PID 压力；`Labels` 包含精确的节点池键值；`Taints` 显示精确的键、值与效果；`Allocatable` 与预期的 CPU、内存及 GPU 扩展资源一致。节点虽为 `Ready`，若缺少标签或污点，仍会在下次调度中承接错误的工作负载。

最后可调度一个匹配 GPU 节点 `nodeSelector` 和容忍度的轻量测试 Pod，验证它成功落在 `worker-4` 上，而没有该容忍度的普通 Pod 不会被调度过来。验证完毕删除测试 Pod，并将已驱逐 Pod 列表、`kubectl get nodes --show-labels` 及 `kubectl describe node worker-4` 的时间戳记录写入维护工单。

:::exam-lens 区分 cordon、uncordon、drain 与污点效果
考试常考将节点标记为不可调度、在不删除 DaemonSet 的情况下驱逐工作负载、确认 Pod 重新调度到健康节点，以及添加和删除指定污点或标签。请记住 `NoSchedule` 仅影响未来调度，`NoExecute` 会驱逐不匹配的运行中 Pod，且 `kubectl drain` 默认遵守 PDB 并拦截裸 Pod。
:::
