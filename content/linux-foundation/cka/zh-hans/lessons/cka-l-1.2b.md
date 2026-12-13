---
id: cka-l-1.2b
exam: cka
lang: zh-hans
title: "管理工作节点：标签、污点与节点生命周期"
summary: "随集群成员变化加入、标记、设置污点、排空并移除工作节点。"
---

## 场景

一台工作节点未通过硬件检查，需要退出集群，但不能直接强行终止其 Pod。管理员先 cordon 节点以停止新调度，再将 Pod drain 到其他节点，随后从集群成员中移除该节点，并为替代节点添加 GPU 工作负载池标签。节点生命周期操作是常见的集群管理任务，但自愿中断和 DaemonSet 处理都需要谨慎。

## 需要了解的内容

### 加入节点会带入身份和容量

工作节点使用 kubeadm join 命令注册，命令携带来自控制平面的 endpoint、token 和 CA 哈希。节点以主机名、kubelet 版本、capacity、allocatable 资源及拓扑等标签注册。Ready 状态完成之前，Node 对象就可能已出现在 kubectl get nodes 中。重置过的节点重新加入时，命令形式相同，但应使用新 token。Kubernetes 中的节点身份由 Node 对象和主机上的 kubelet 凭证共同构成，因此只删除 Node 对象不能清理加入错误的主机。要在主机上运行 kubeadm reset，使其回到加入前状态，以便干净地复用。

Node 对象和主机 kubelet 状态必须一致。只清理一侧会使集群成员状态悬空。

### 标签描述与调度有关的事实

topology.kubernetes.io/zone、节点池角色和 GPU 是否存在等标签，可通过 nodeSelector 和 affinity 影响调度。管理员可以用标签表示节点池、环境和硬件类型。kubectl label node 按键值更新标签。一个节点池中的标签保持一致，affinity 规则才可预测。没有标签的节点可能接收到不适合其硬件的工作负载。考试任务会要求标记节点并验证调度效果，因此标签键是否准确比标签数量更重要。

为同一节点池保持标签一致。Affinity 规则的效果取决于节点标签是否正确。

### Taint 会阻止未容忍该条件的调度

effect 为 NoSchedule 的 taint 会阻止新 Pod 调度到节点，除非 Pod 配置了相应 toleration。PreferNoSchedule 是软性建议。NoExecute 会驱逐不容忍该 taint 的现有 Pod。运行 kubectl cordon 会在节点上设置维护所需的 NoSchedule taint。Taint 可保护特殊硬件节点池，避免普通工作负载进入，也可阻止新 Pod 调度到正在维修的节点。场景中应先 cordon 故障节点，再 drain，让新 Pod 停止进入，同时妥善迁移现有 Pod。

Cordon 会应用 NoSchedule taint，只停止新调度，不会停止当前运行的工作负载。

### Drain 会在遵守约束的情况下主动驱逐 Pod

kubectl drain 会先 cordon 节点，然后按照 PodDisruptionBudget 驱逐 Pod。可使用参数忽略由 DaemonSet 管理的 Pod；只有策略允许时才强制处理。由控制器管理的工作负载会在其他节点重新创建，并在 PDB 限制内维持可用性。独立 Pod 没有控制器重建，因此 drain 会发出警告。排空后，删除 Node 对象并在主机上运行 kubeadm reset，才算完成移除。之后加入替代节点、添加标签并接受调度。考试会模拟的生命周期步骤是 cordon、drain、验证、移除和替换。

Drain 遵守 PDB，并对独立 Pod 发出警告，这是有原因的。强制处理前先阅读警告。

验证时要用第二条命令读取集群当前状态，而不是只记得刚刚执行了什么 apply。退役故障工作节点后，用 kubectl get 和 kubectl describe 检查对象，再查看任务要求的字段，例如 image、replicas、ready 数量、endpoint、binding 或 condition。要观察 rollout 和 readiness 是否收敛，不要把 API 接受请求当作集群已完成变更。控制器会异步协调，考试环境也会等待资源达到就绪状态。还要检查相邻对象：selector 错误的 Service、绑定到错误 PV 的 PVC、或选择错 Pod 的 NetworkPolicy，都可能成功 apply，却无法实现预期行为。将带时间戳的 kubectl 输出记录在工单中。性能考试中，控制器可见的状态才是有效证据，修复后的实际行为才是评分依据。

把故障节点退役视为收敛过程，而不是单条命令。API server 接受清单只是开始。控制器、kubelet 和云集成组件都要完成协调，期望状态才会成为可观察行为。按对象类型构建第二来源验证：Deployment 查看 ReplicaSet 数量和 rollout 状态；Service 检查 DNS 响应和 EndpointSlice，不要只看 Service YAML；存储声明检查 Bound 状态，并确认 Pod 能成功挂载；Node 检查 condition 是否恢复为 Ready，以及 kubelet 日志是否不再出现原故障。如果来源之间的结果不一致，应以控制器可见的运行时状态为准，并在产生错误状态的配置源处修复。把命令输出和时间写入工单，让同事不依赖你的口头说明也能复现检查，再宣布完成。这样可以避免误把偶然成功的 apply 当作可靠操作。在限时考试中，先做最快的只读验证，再观察较慢的收敛过程。即使时间不够，也能先保存已取得的证据。

## 实际操作

安全退役故障工作节点，并让带标签的替代节点投入使用。

1. Cordon 故障节点，并确认调度状态已改变。
2. 在遵守中断预算的情况下 drain Pod，并明确处理 DaemonSet Pod。
3. 确认节点已清空，删除 Node 对象，并在主机上运行 kubeadm reset。
4. 使用新 token 加入替代节点。
5. 为替代节点添加节点池标签，并确认 Ready 状态和容量。

```bash
kubectl get nodes
kubectl cordon node3
kubectl drain node3 --ignore-daemonsets --delete-emptydir-data
kubectl get pods -A --field-selector spec.nodeName=node3
kubectl delete node node3
kubectl label node node4 pool=gpu disktype=ssd
kubectl describe node node4 | head -30
```

Cordon 会先停止新调度，接着 drain 迁移已有工作负载。PDB 会保护驱逐期间的可用性，独立 Pod 警告则能提醒操作人员，避免静默丢失。清空节点后删除 Node 对象即可完成成员移除。新节点从加入之初就添加标签，调度便能按节点池工作。describe 输出可同时证明 taint、condition 和容量。

| 操作 | 对调度的影响 | 对运行中 Pod 的影响 |
|---|---|---|
| cordon | 应用 NoSchedule taint | 无，Pod 继续运行 |
| drain | 在 PDB 限制内驱逐 | Pod 移至其他节点 |
| 删除 Node | 移除集群成员关系 | 若已排空则无影响 |
| 标记 Node | 启用按标签选择调度 | 不会立即影响现有 Pod |

## 常见错误

- **未 drain 就删除节点。** Pod 会被直接终止，而不是重新调度。先 cordon，再 drain。
- **强制越过 PDB 执行 drain。** 可用性约束需要遵守。先阅读驱逐拒绝信息。
- **忽视独立 Pod 警告。** 没有控制器会重建它们。明确迁移或接受丢失。
- **替代节点池没有标签。** 工作负载可能避开正确节点，或落到错误节点。加入时就加标签。
- **只 reset 主机，不删除 Node 对象。** 主机和集群对成员状态的认知不一致。两侧都完成清理。

## 考试重点

- 使用 token 和证书固定信息加入工作节点。
- 为调度节点池一致地添加标签。
- 尊重中断预算，cordon 并 drain 节点。
- 移除并替换节点时，同时清理主机和集群状态。

## 小结

- 退役故障工作节点时，先读取当前集群状态，再做变更。
- **加入节点会带入身份和容量：** 工作节点通过 kubeadm join 使用控制平面提供的 endpoint、token 和 CA 哈希注册。
- **标签描述与调度有关的事实：** topology.kubernetes.io/zone 等标签可描述拓扑、节点池角色和硬件类型。
- **Taint 会阻止未容忍该条件的调度：** effect 为 NoSchedule 的 taint 会阻止没有对应 toleration 的 Pod 调度到节点。
- **Drain 会在遵守约束的情况下主动驱逐 Pod：** kubectl drain 会 cordon 节点，并按照 PodDisruptionBudget 驱逐 Pod；也可明确忽略 DaemonSet 管理的 Pod。
- 使用 describe 输出和就绪数量证明控制器可见的状态，不要只凭 apply 成功判断完成。
