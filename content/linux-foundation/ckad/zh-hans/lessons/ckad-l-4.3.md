---
id: ckad-l-4.3
exam: ckad
exam_version: CKAD curriculum v1.37; exam environment Kubernetes v1.37
objective_ids:
- ckad-4.3
lang: zh-hans
title: 请求、限制与命名空间配额
summary: 区分容器资源设置、命名空间配额准入和节点调度。
origin: ai-draft
sources:
- url: https://kubernetes.io/docs/concepts/policy/resource-quotas/
  title: Resource Quotas
  checked: '2026-12-12'
  expect:
  - Resource quotas are a tool for administrators
  - provides constraints that limit aggregate resource consumption per namespace
- url: https://kubernetes.io/docs/concepts/configuration/manage-resources-containers/
  title: Resource Management for Pods and Containers
  checked: '2026-12-12'
  expect:
  - the kube-scheduler uses this information to decide
review:
  expert:
    by: ''
    date: ''
  second:
    by: ''
    date: ''
status: draft
---

:::brief 场景
一家区域零售商在迁移期间，让多个开发团队共用一个 Kubernetes 命名空间。一批新 Pod 一直处于 Pending 状态，命名空间团队还报告说，他们的部署流水线无法再创建一个 Service。平台工程师必须区分每个容器的资源请求和限制与命名空间级配额，然后再决定是否修改清单或集群容量。
:::

## 需要了解的内容

### 三种控制分别回答三个不同的问题

请求描述容器在放置 Pod 时要求调度器预留的资源量。CPU 或内存限制描述对该容器强制实施的最大资源用量。ResourceQuota 限制命名空间中的资源总用量或对象数量。这些控制的作用范围各不相同。更改其中一项不会自动更改其他项。

进行调度时，Kubernetes 会考虑 Pod 中各容器的请求。如果某个 Pod 请求的资源无法放入任何符合条件的节点，即使它当前的用量很低，也可能一直处于 Pending 状态。调度器不会根据对 Pod 未来行为的估计来保证放置。较低的 CPU 请求可能允许更密集地放置 Pod，但如果内存请求很高，节点的可分配内存不足时仍可能无法放置。

限制针对的是运行时用量。当容器尝试超过其 CPU 限额时，CPU 限制会通过节流强制执行。内存限制则以反应式方式强制执行：如果容器超出限制，且节点无法回收足够的内存，容器可能因超出内存限制而被终止。限制不是预留。即使容器尚未达到限制，如果请求无法放入节点，调度仍可能失败。

命名空间配额是一种总量策略。它可以限制 CPU 和内存的请求量或限制量，也可以限制 Pod、Service 或持久卷声明等对象的数量。配额不会为某个团队预留特定节点上的固定资源份额。它控制哪些对象可以在命名空间中获准创建，而不决定获准的 Pod 会运行在哪里。

### 配额准入与资源声明

如果命名空间为 `requests.cpu` 等资源设置了配额，那么消耗该资源的新建或更新对象必须提供相应的请求。LimitRange 可以为省略请求或限制的容器提供默认值。默认值可能让工作负载符合准入条件，但也可能导致有效值与作者预期不同。诊断拒绝原因之前，请检查命名空间中的这两种策略对象。

例如，配额可能将内存请求总量限制为 `24Gi`，CPU 请求总量限制为 `12`，Pod 数量限制为 `40`。如果现有工作负载的内存请求合计为 `23Gi`，一个包含三个副本且每个副本请求 `512Mi` 的新 Deployment 就会超出内存配额 `512Mi`。即使节点有空闲内存，API 服务器仍可能拒绝创建这些副本。反过来，Deployment 可能符合配额并获准创建，但由于没有节点具备足够的可分配容量，其 Pod 仍可能处于 Pending 状态。

配额根据命名空间中声明的资源和对象用量进行核算。它不是实时计量器，不会因为应用实际使用的 CPU 较少就调整每个 Pod 的请求。配额也可以只限制对象数量，而不设置任何 CPU 或内存要求。当故障看起来像容量不足，实际原因却是命名空间对象数量上限时，这一区别就很重要。

### 按顺序查看信号

从确切的故障信息开始。报告 CPU 或内存不足的 `FailedScheduling` 事件，指向节点放置和资源请求。创建或扩容操作因配额消息被拒绝，则指向命名空间总量用量。容器反复重启且终止原因是 `OOMKilled`，则指向相对于内存限制的内存用量或节点压力。这些情况彼此相关，但需要采取不同的修正措施。

在每条检查命令中明确指定命名空间：

```sh
kubectl get resourcequota -n checkout
kubectl describe resourcequota checkout-budget -n checkout
kubectl get limitrange -n checkout
kubectl describe pod checkout-api-7c9f9 -n checkout
kubectl get events -n checkout --sort-by=.lastTimestamp
```

配额描述会报告硬性上限和当前用量。将每项当前值与对应的硬性值比较。仔细检查资源名称。`requests.memory` 和 `limits.memory` 是两个独立的维度。配额可能限制其中一个、两个或都不限制。如果被拒绝的操作会创建 Service 或持久卷声明等对象，也要检查 `services` 或 `persistentvolumeclaims` 等对象数量。

Pod 检查结果会显示准入后生效的请求和限制。如果 LimitRange 提供了默认值，或工作负载模板发生了变化，Pod 规格就是有用的证据。事件会补充调度器或 API 服务器给出的原因。不要用 `kubectl top` 代替配额核算：它报告的是观测到的用量，而 `requests.cpu` 等配额条目依据的是声明的请求。

## 示例

某团队的配额为 `requests.cpu: 8`、`requests.memory: 16Gi` 和 `pods: 30`。当前命名空间用量为 `7` CPU、`15Gi` 内存和 `28` 个 Pod。一次发布配置了四个副本，每个副本请求 `250m` CPU 和 `512Mi` 内存。新增请求总量为 `1` CPU 和 `2Gi`，发布还需要四个 Pod 对象。

这次发布超出了各项剩余额度：CPU 只剩 `1`，因此 CPU 刚好符合；内存只剩 `1Gi`，因此超出配额 `1Gi`；Pod 对象只剩两个，因此对象数量超出两个。按当前配额，API 服务器无法准入全部新增资源。降低 CPU 限制不能解决内存请求或 Pod 数量问题。降低请求量可能改变配额核算和调度结果，但前提是调整后的数值仍能如实反映工作负载。平台工程师可以协调修改配额、减少发布副本，或在确认安全后移除过时对象。

调整后，再次检查配额并观察发布情况。提高配额可以允许对象准入，但不能保证 Pod 成功放置。如果 Pod 已获准创建但处于 Pending 状态，应单独检查调度事件和节点可分配容量。明确区分这些问题，可以避免操作人员为了修复节点级放置问题而提高命名空间配额。

## 对比：配额、请求和限制

| 设置 | 作用范围 | 主要决策 | 常见证据 |
| --- | --- | --- | --- |
| 请求 | 容器，在 Pod 调度时汇总 | 放置时应考虑多少容量？ | Pod 规格和 `FailedScheduling` 事件 |
| 限制 | 容器 | 容器可以使用多少 CPU 或内存？ | Pod 规格、节流或终止状态 |
| ResourceQuota | 命名空间总量 | 该命名空间是否可以继续消耗资源或创建对象？ | 配额硬性值和已用值、准入消息 |

ResourceQuota 可以保护共享集群，避免命名空间无限增长，但不能取代节点容量规划。请求帮助调度器决定 Pod 放置位置，但不会设定运行时用量上限。限制会约束运行时用量，但不会预留容量。在故障排查工单中，提出更改建议前，先指出发生故障的控制项作用范围。

:::warning 常见误区
- 将 Pod 处于 Pending 状态视为配额已耗尽的证据。分别检查事件和配额用量。
- 将节点内存空闲视为命名空间可以继续创建更多内存请求的证据。配额准入和节点调度是两个独立检查。
- 错误提到 `requests.memory` 时降低限制。配额跟踪的是消息中指明的资源维度。
- 将 `kubectl top` 的结果当作配额已用值。观测到的用量和声明的请求回答的是不同的问题。
- 忘记对象数量配额。命名空间可能仍有 CPU 余量，却无法再创建 Service 或 Pod。
- 认为配额会预留节点容量。配额限制的是命名空间资源总用量，调度器仍会根据具体节点进行放置。
- 修改配额前未检查 LimitRange 默认值。默认值会影响新 Pod 的请求量以及是否符合配额。
:::

:::exam-lens 考试重点
针对这项考试目标，要识别任务涉及的是容器级行为、Pod 放置，还是命名空间准入。请求会影响调度，也可能计入配额。限制会约束运行时用量。ResourceQuota 控制命名空间资源总用量或对象数量。题目包含 API 拒绝时，应检查配额；题目包含调度器事件时，应检查请求和符合条件的节点容量。考试可能会考查这一区别，而不要求重新设计整个集群的容量。

请求为调度提供依据，限制约束容器用量，ResourceQuota 限制命名空间资源总用量或对象数量。配额拒绝发生在准入阶段；调度失败则发生在调度器找不到合适节点时。修改清单、配额或集群容量之前，先确认确切的资源键和作用范围。仅提高配额并不能确保新获准的 Pod 能够运行。
:::

:::predict Deployment 扩容因 `requests.memory` 配额错误而被拒绝，但节点指标显示仍有可用内存。运维人员应首先调查哪个范围？
('先比较命名空间配额的 `requests.memory` hard 与 used 数值，并检查 Pod 实际生效的请求，然后再考虑节点容量。', 'requests.memory')
:::

```oca-lab
{
  "id": "ckad-43-quota-scale-decision",
  "type": "branch",
  "title": "处理 checkout 扩容请求被拒绝",
  "start": "admission",
  "nodes": {
    "admission": {"prompt": "checkout 扩容因 `requests.memory` 被拒绝。节点有空闲内存。首先检查什么证据？", "choices": [
      {"label": "比较命名空间配额的 hard 和 used 数值，然后检查实际生效的请求及 LimitRange 默认值", "verdict": "best", "outcome": "你正在验证返回错误所指向的准入约束。", "explain": "配额拒绝发生在调度之前。节点容量不会改变命名空间的总量核算，默认值也可能影响准入后的请求数值。", "next": "remedy"},
      {"label": "提高每个容器的内存限制", "verdict": "avoid", "outcome": "这可能增加配额消耗，而且没有处理错误指出的请求维度。", "explain": "错误指出的是 `requests.memory`。限制和请求是不同的配额维度。"}
    ]},
    "remedy": {"prompt": "配额用量只剩 1Gi，但拟增加的副本总共请求 2Gi。合理的下一项建议是什么？", "choices": [
      {"label": "提高命名空间配额，但不检查节点是否适配", "verdict": "avoid", "outcome": "准入可能成功，但 Pod 仍可能无法调度。", "explain": "配额和节点放置是不同的检查。仅调整配额不会增加节点容量。"},
      {"label": "协调经过审查的配额调整或较小的副本变更，然后单独观察调度事件", "verdict": "best", "outcome": "该建议处理准入问题，同时保留独立的放置检查。", "explain": "选择真实的请求值和经批准的命名空间额度。准入后，通过调度器事件判断适用节点能否容纳这些 Pod。"}
    ]}
  }
}
```

## 摘要

- ResourceQuota 在准入阶段限制命名空间资源总用量或对象数量。
- 请求会影响调度，限制会约束容器资源用量。
- 配额拒绝、Pod 无法调度和运行时资源故障有不同的证据。
- 提出更改建议前，检查配额作用范围、资源键和当前用量。
- 提高配额可以允许准入，但不会增加节点容量。
