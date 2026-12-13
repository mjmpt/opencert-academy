---
id: cka-l-2.5b
exam: cka
lang: zh-hans
title: "用于控制调度位置的 Affinity、Anti-affinity 和 Taint"
summary: "使用节点 selector、affinity 规则、Pod anti-affinity，以及 taint 和 toleration 控制调度。"
---

## 场景

三个 API 副本都被调度到同一节点，一次节点故障便会使服务中断。同时，GPU 任务与通用工作负载争用相同节点。管理员使用 preferred anti-affinity 分散副本，并为 GPU 节点添加 taint，让只有配置 toleration 的 GPU Pod 能调度到该节点。Placement control 与资源限制一起构成调度目标的完整部分。

## 需要了解的内容

### Node selector 和 affinity 选择节点

nodeSelector 会将 Pod 固定到具有指定标签值的节点。Node affinity 可以表达更灵活的规则：requiredDuringScheduling 是硬约束，preferredDuringScheduling 是带权重的偏好。In、NotIn、Exists 和 Gt 等运算符可用于选择节点池和拓扑。Zone 等 topology key 可将工作负载分散到不同故障域。场景使用 preferred zone affinity，尽量分散副本，但拓扑受限时仍允许调度。Required 规则可绝对保护硬件节点池，preferred 规则则能在资源紧张时灵活选择。

Required affinity 会施加硬限制，preferred affinity 提供软性引导。应有意选择约束强度。

### Pod anti-affinity 分散副本

Pod anti-affinity 会阻止或尽量避免与匹配标签的 Pod 共处同一节点或拓扑域。Required anti-affinity 会在拓扑允许范围内强制分散；若无法满足，Pod 会保持 Pending。带权重的 preferred anti-affinity 则会尽量分散。场景中的管理员为 API 副本配置按主机名分散的 preferred anti-affinity，允许资源紧张时共置。使用 zone 作为 topologyKey 可跨可用区分布，以获得更强故障容忍能力。考试可能要求检查应用 affinity 后副本在节点间的分布，这是容易验证的调度结果。

按所需故障容忍程度，选择按 hostname 或 zone 分散副本。

### Taint 会阻止没有 toleration 的 Pod 调度

具有 NoSchedule effect 的节点 taint 会阻止没有匹配 toleration 的 Pod 调度。GPU 节点可以设置 gpu=true:NoSchedule，只接受容忍该 taint 的 GPU 任务。控制平面 taint 默认会阻止普通工作负载进入主节点。PreferNoSchedule 提供较软的排斥效果。NoExecute 还会驱逐当前运行且不容忍该 taint 的 Pod。Taint 和 toleration 是节点池与工作负载之间的约定。场景中，团队给 GPU 节点池添加 taint，并只为 GPU 工作负载添加 toleration，避免普通任务占用稀缺加速器。

Taint 是默认关闭的入口，toleration 是工作负载要出示的通行条件。

### 通过事件和原因排查调度问题

无法调度的 Pod 会出现 FailedScheduling 事件，逐个列出节点上的 affinity、taint 和资源限制原因。kubectl describe pod 会汇总调度失败的具体情况。Required 规则过多会在节点故障时造成大量 Pending。场景中的管理员会在可用区减少时适当放宽 preferred 规则，而不是删除 Deployment。掌握调度就是知道如何读取失败原因，而不只是发现 Pod Pending。CKA 任务会要求实现指定调度结果并排查约束，因此读懂事件是直接考查的能力。

FailedScheduling 事件会逐项说明违反了哪些规则。先读事件，再决定是否放宽限制。

验证时要用第二条命令读取集群当前状态，而不是只记得刚刚执行了什么 apply。检查副本都集中到单节点的问题后，用 kubectl get 和 kubectl describe 检查对象，再查看任务要求的字段，例如 image、replicas、ready 数量、endpoint、binding 或 condition。要观察 rollout 和 readiness 是否收敛，不要把 API 接受请求当作集群已完成变更。控制器会异步协调，考试环境也会等待资源达到就绪状态。还要检查相邻对象：selector 错误的 Service、绑定到错误 PV 的 PVC、或选择错 Pod 的 NetworkPolicy，都可能成功 apply，却无法实现预期行为。将带时间戳的 kubectl 输出记录在工单中。性能考试中，控制器可见的状态才是有效证据，修复后的实际行为才是评分依据。

把单节点副本堆积问题的修复视为收敛过程，而不是单条命令。API server 接受清单只是开始。控制器、kubelet 和云集成组件都要完成协调，期望状态才会成为可观察行为。按对象类型构建第二来源验证：Deployment 查看 ReplicaSet 数量和 rollout 状态；Service 检查 DNS 响应和 EndpointSlice，不要只看 Service YAML；存储声明检查 Bound 状态，并确认 Pod 能成功挂载；Node 检查 condition 是否恢复为 Ready，以及 kubelet 日志是否不再出现原故障。如果来源之间的结果不一致，应以控制器可见的运行时状态为准，并在产生错误状态的配置源处修复。把命令输出和时间写入工单，让同事不依赖你的口头说明也能复现检查，再宣布完成。这样可以避免误把偶然成功的 apply 当作可靠操作。在限时考试中，先做最快的只读验证，再观察较慢的收敛过程。即使时间不够，也能先保存已取得的证据。

## 实际操作

用 affinity 分散副本，并通过 taint 保留 GPU 节点。

1. 按节点池和 zone 拓扑标记节点。
2. 为 Deployment 添加按 hostname 分散的 preferred anti-affinity。
3. 为 GPU 节点添加 NoSchedule taint，并只为 GPU 任务添加 toleration。
4. 验证副本已分散，且 GPU Pod 只被调度到 GPU 节点。
5. 从节点池中移除一个节点，观察 preferred 规则的行为。

```yaml
affinity:
  podAntiAffinity:
    preferredDuringSchedulingIgnoredDuringExecution:
    - weight: 100
      podAffinityTerm:
        labelSelector: {matchLabels: {app: api}}
        topologyKey: kubernetes.io/hostname
tolerations:
- {key: gpu, operator: Equal, value: "true", effect: NoSchedule}
```

权重最高的 preferred anti-affinity 会在容量允许时将 API 副本分散到不同主机，但不会在资源紧张时硬性阻止调度。GPU 任务配置容忍键后才会通过 GPU taint。两边的 label selector 必须精确匹配，否则规则可能完全不起作用，这是常见的调度实验故障。

| 机制 | 约束强度 | 对 Pod 的影响 |
|---|---|---|
| nodeSelector | 标签完全相等的硬约束 | 仅调度到匹配节点 |
| required affinity | 硬规则 | 无法满足时保持 Pending |
| preferred affinity | 带权重的偏好 | 资源不足时可以放宽 |
| taint + toleration | 节点默认排斥 | 仅允许可容忍的 Pod |

## 常见错误

- **所有规则都使用 required。** 节点故障会造成 Pending 风暴。分散副本时优先考虑软性规则。
- **两侧 selector 标签不匹配。** 规则可能静默地匹配不到对象。检查两边标签。
- **加 taint 却没有 toleration 方案。** 工作负载会无法使用节点池。提前说明如何容忍。
- **单节点集群配置 anti-affinity。** 没有其他拓扑可供分散。按实际拓扑设置规则。
- **忽视 FailedScheduling 原因。** 猜测会取代诊断。读取汇总事件。

## 考试重点

- 使用 node selector 和 affinity 控制调度位置。
- 使用 Pod anti-affinity 分散副本。
- 使用 taint 和 toleration 保留节点池。
- 从 FailedScheduling 事件定位原因。

## 小结

- 修复副本集中在单节点的问题前，先读取当前集群状态，再做变更。
- **Node selector 和 affinity 选择节点：** nodeSelector 会把 Pod 固定到具有指定标签值的节点。
- **Pod anti-affinity 分散副本：** Pod anti-affinity 会阻止或尽量避免匹配标签的 Pod 共处于同一节点或拓扑域。
- **Taint 会阻止没有 toleration 的 Pod 调度：** 带 NoSchedule effect 的 taint 会排斥没有匹配 toleration 的 Pod。
- **通过事件和原因排查调度问题：** 不可调度 Pod 的 FailedScheduling 事件会列出 affinity、taint 和资源限制等原因。
- 使用 describe 输出和就绪数量证明控制器可见的状态，不要只凭 apply 成功判断完成。
