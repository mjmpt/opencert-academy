---
id: cka-l-2.5
exam: cka
lang: zh-hans
title: "准入和调度限制：Requests、Limits 与 Quota"
summary: "设置资源 requests 和 limits，应用 LimitRange 与 ResourceQuota，并理解准入行为。"
---

## 场景

一个嘈杂团队占用了所有节点 CPU，影响其他团队的工作负载。由于 request 只是随意猜测，scheduler 仍不断把 Pod 塞到节点上。管理员为工作负载设置真实的 requests 和 limits，用 LimitRange 为缺省值补默认值，再用 ResourceQuota 限制命名空间。CKA 明确考查准入和调度资源字段。审计发现 production Pod 的实际 CPU 使用量是 request 的三倍，而 staging Pod 仅使用 request 的十分之一。

## 需要了解的内容

### Request 决定调度，Limit 限制上限

CPU 和内存 request 是调度预留值：scheduler 会将 Pod 放到 allocatable 容量足以满足 requests 的节点上。Limit 是运行时实施的上限：CPU limit 会触发节流，超过内存 limit 的容器可能因内存不足而被终止。Request 应反映正常使用量，limit 则应反映可容忍的最大使用量。Request 过小无法靠 limit 修复。场景中的审计发现，各工作负载的 requests 总和远低于实际使用量，导致节点过度分配和节流。真实数值应根据指标历史测量，而不是复制模板。准备工作从指标管线开始。安装 metrics-server 后，可用 kubectl top pod 和 kubectl top node 查看工作负载当前使用量；kubectl describe pod 会显示运行时实际收到的 requests 和 limits。Request 应接近容器正常负载下的常见使用量，并为短暂峰值留少量空间。Limit 则应设在可接受节流或终止容器的最大值。CPU 使用核心数或 millicore 表示，500m 是半个核心，100m 是十分之一个核心。Scheduler 会将节点上 Pod 的 requests 总和与 allocatable 容量比较；allocatable 已从原始容量中扣除系统预留。如果总和超出容量，新 Pod 会因 FailedScheduling 事件保持 Pending，即使节点看起来空闲。节点有富余时，容器可能使用超出 request 的容量，这称为 bursting，但 scheduler 不保证这些富余资源一直存在。因此，低估 request 不能节省资源，只会把准入时可见的问题推迟成运行时竞争，最终表现为节流、延迟和终止。

Request 预留调度位置，limit 实施上限。两者都应以测量数据为依据。

### LimitRange 为缺省值提供默认值

命名空间中的 LimitRange 可设置 requests 和 limits 默认值，以及准入时检查的最小值和最大值。未在 Pod 中设置资源的工作负载会继承默认值，不会以随意猜测的资源配置运行。违反 min 或 max 时，准入会拒绝 Pod。管理员为 production 设置符合平台标准的默认值，确保新服务有合理起点。LimitRange 可按容器或 Pod 层级生效，取决于条目类型。考试任务可能要求创建 LimitRange，并通过 describe 已创建的 Pod 验证资源，因为默认值会写入准入后的对象，而不是原始清单。默认值只在存在 LimitRange 的命名空间生效，因为准入插件逐个命名空间应用配置。LimitRange 可包含 Container 条目中的 default、defaultRequest、min 和 max 字段，也可包含限制整个 Pod 的 Pod 条目，或管理存储请求的 PersistentVolumeClaim 条目。maxLimitRequestRatio 可限制 limit 与 request 的比率，例如在团队设置合理 request 后又为了缓解节流而取消上限时，该规则能拒绝不合理配置。默认值由 API server 在准入时添加，所以即使清单中没有资源块，存储后的 Pod 对象也会显示有效值。用 kubectl get pod -o yaml 读取对象，并与 kubectl describe limitrange 显示的规则比较。Git 中的清单与运行中对象不同，是默认值生效后的正常行为，并非配置漂移。若只比较文件而不检查集群状态，审查人员容易误解。使用 GitOps 的团队应在清单旁记录命名空间默认值，方便理解额外出现的字段。

默认值会出现在准入后的 Pod 中。验证对象 spec，不要只看清单文件。

### ResourceQuota 限制命名空间总用量

ResourceQuota 会限制命名空间资源总量，例如 CPU requests、内存、Pod 数量、PVC 数量和对象数量。超限的创建请求会被准入拒绝，并返回明确错误。Quota 为团队提供与节点容量无关的可预测上限。场景中，团队限制 staging Pod 数量和 CPU，避免实验工作负载占用 production 节点池。Quota status 会跟踪 used 和 hard 数值。LimitRange 的单 Pod 下限与 ResourceQuota 的总量上限结合后，可为每个命名空间建立合理的资源范围。Quota 键名准确指定统计对象，例如 requests.cpu、requests.memory、limits.cpu、limits.memory、count/pods 或 PVC 的 requests.storage。当命名空间存在 CPU 或内存 quota 时，每个新 Pod 都必须为该资源设置 requests 或 limits，否则准入会拒绝。错误通常是 403，指出 Pod 超出 quota 并说明受限资源。这表示限制规则正常工作，不是集群故障。更改上限前，先运行 kubectl describe quota，检查每个资源的 Used 和 Hard 值。Quota 不会驱逐或调整已经运行的 Pod，只会拒绝新的创建请求，因此工作负载重启或删除前，命名空间可能继续超过目标状态。Quota 与节点容量也彼此独立。增加节点不会增加命名空间 quota，quota 也可能远低于或高于节点可提供的资源。Scope selector 还可按 PriorityClass 限制 quota，使平台团队在共享命名空间内为关键系统工作负载单独预留范围。

Quota 限制命名空间总量。LimitRange 塑造单个 Pod。两者应配合使用。

### 服务质量类别由 Requests 和 Limits 推导

Pod 的 QoS 类别根据 requests 和 limits 计算，类别包括 Guaranteed、Burstable 和 BestEffort。类别是内存压力下驱逐决策的一项参考，但不能单独当作驱逐顺序。Guaranteed 要求所有容器的 CPU 和内存 request 与 limit 相等；BestEffort Pod 完全没有 requests 和 limits。Burstable 指设置了至少一个 request 或 limit，但不满足 Guaranteed 条件。计算会包含 Pod 中所有容器，也包括 init container。节点内存压力下，kubelet 会先考虑使用量超过 requests 的 Pod；同一组内先考虑 priority 较低的 Pod，再比较使用量相对 requests 的程度。QoS 类别只能作为提示，不是驱逐顺序的完整规则。CPU 压力处理方式不同，内核会节流 CPU 而不是杀死容器，因此驱逐风暴通常是内存问题。工单中要区分 OOMKill 和 eviction：OOMKill 会终止超出内存 limit 的单个容器，Pod 通常会在原位置重启该容器；Eviction 会把整个 Pod 从节点移除，若控制器允许则在其他节点重新创建。Describe 中的 reason 字段可区分两者。关键服务只有在 requests 和 limits 真实的情况下才适合设置为 Guaranteed，因为 request 很小的 Guaranteed Pod 仍可能在调度时让位给预留量更大的相邻 Pod。

QoS 类别可提供线索，但不是驱逐顺序本身。要检查 priority 及使用量相对 requests 的情况。

验证时要用第二条命令读取集群当前状态，而不是只记得刚刚执行了什么 apply。处理 noisy neighbour 饱和后，用 kubectl get 和 kubectl describe 检查对象，再查看任务要求的字段，例如 image、replicas、ready 数量、endpoint、binding 或 condition。要观察 rollout 和 readiness 是否收敛，不要把 API 接受请求当作集群已完成变更。控制器会异步协调，考试环境也会等待资源达到就绪状态。还要检查相邻对象：selector 错误的 Service、绑定到错误 PV 的 PVC、或选择错 Pod 的 NetworkPolicy，都可能成功 apply，却无法实现预期行为。将带时间戳的 kubectl 输出记录在工单中。性能考试中，控制器可见的状态才是有效证据，修复后的实际行为才是评分依据。

把 noisy neighbour 饱和处理视为收敛过程，而不是单条命令。API server 接受清单只是开始。控制器、kubelet 和云集成组件都要完成协调，期望状态才会成为可观察行为。按对象类型构建第二来源验证：Deployment 查看 ReplicaSet 数量和 rollout 状态；Service 检查 DNS 响应和 EndpointSlice，不要只看 Service YAML；存储声明检查 Bound 状态，并确认 Pod 能成功挂载；Node 检查 condition 是否恢复为 Ready，以及 kubelet 日志是否不再出现原故障。如果来源之间的结果不一致，应以控制器可见的运行时状态为准，并在产生错误状态的配置源处修复。把命令输出和时间写入工单，让同事不依赖你的口头说明也能复现检查，再宣布完成。这样可以避免误把偶然成功的 apply 当作可靠操作。在限时考试中，先做最快的只读验证，再观察较慢的收敛过程。即使时间不够，也能先保存已取得的证据。

## 实际操作

使用 requests、limits、LimitRange 和 ResourceQuota 限制命名空间资源。

1. 根据指标数据审计 Pod requests 和实际使用量。
2. 根据测量结果为容器设置 requests 和 limits。
3. 应用带有 production 默认值和边界的 LimitRange。
4. 应用 ResourceQuota，限制命名空间 CPU、内存和 Pod 数量。
5. 验证新 Pod 的准入默认值，以及超额请求被 quota 拒绝。

```yaml
resources:
  requests: {cpu: "250m", memory: "256Mi"}
  limits: {cpu: "500m", memory: "512Mi"}
---
apiVersion: v1
kind: LimitRange
metadata: {name: defaults, namespace: production}
spec:
  limits:
  - type: Container
    default: {cpu: "500m", memory: "512Mi"}
    defaultRequest: {cpu: "250m", memory: "256Mi"}
    max: {cpu: "2", memory: "2Gi"}
```

容器资源字段将预留值与上限分开，使用考试要求熟悉的 millicore 和 MiB 单位。LimitRange 会将默认值写入缺少资源配置的 Pod，并在准入时拒绝超过 max 的请求。完整流程中还需配合 ResourceQuota，一起限制单个 Pod 和命名空间总用量。

| 机制 | 范围 | 执行组件 |
|---|---|---|
| requests | 每个容器的调度预留 | Scheduler 选定节点 |
| limits | 每个容器的资源上限 | Runtime 节流或终止容器 |
| LimitRange | 命名空间默认值和边界 | Admission controller |
| ResourceQuota | 命名空间总量 | Admission controller |

## 常见错误

- **复制猜测的资源值。** 可能导致过度分配或容器终止。先测量使用量。
- **只设 limit，不设 request。** 调度无法依据真实需求。分别设置两者。
- **为了塞进节点而把 request 设得很小。** Scheduler 会按虚假预留做调度。设置真实 request。
- **忽视 QoS 和驱逐因素。** 节点压力下其他 Pod 可能被驱逐。检查优先级及相对 requests 的使用量。
- **只用 ResourceQuota，不用 LimitRange。** Pod 在总量上限内仍可能缺少资源配置。两种机制配合使用。

## 考试重点

- 根据测得的使用量设置 requests 和 limits。
- 使用 LimitRange 设置默认值和范围。
- 使用 ResourceQuota 限制命名空间总量。
- 解释 QoS 类别及其对驱逐决策的影响。

## 小结

- 处理 noisy neighbour 饱和前，先读取当前集群状态，再做变更。
- **Request 决定调度，Limit 限制上限：** CPU 和内存 request 是调度预留值；limit 则由运行时实施。
- **LimitRange 为缺省值提供默认值：** 命名空间中的 LimitRange 可提供 requests、limits 默认值，以及准入时检查的 min 和 max。
- **ResourceQuota 限制命名空间总用量：** ResourceQuota 会限制 CPU requests、内存、Pod 数量、PVC 数量和对象数量等资源总量。
- **服务质量类别由 Requests 和 Limits 推导：** Pod 的请求值和上限会决定其 Guaranteed、Burstable 或 BestEffort 类别，类别是内存压力下驱逐决策的参考之一。
- 使用 describe 输出和就绪数量证明控制器可见的状态，不要只凭 apply 成功判断完成。
