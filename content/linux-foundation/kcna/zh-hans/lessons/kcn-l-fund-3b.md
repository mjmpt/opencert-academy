---
id: kcn-l-fund-3b
exam: kcna
exam_version: Updated KCNA domains and competencies, effective no earlier than 2025-11-24
objective_ids:
- kcn-fund-3
lang: zh-hans
title: 调度：分散部署与工作负载关系
summary: 使用拓扑和 Pod 关系，在常见故障期间保持副本可用。
origin: ai-draft
sources:
- url: https://kubernetes.io/docs/concepts/scheduling-eviction/kube-scheduler/
  title: Kubernetes Scheduler
  checked: '2026-12-12'
  expect:
  - newly created Pods that have no Node assigned
- url: https://kubernetes.io/docs/concepts/scheduling-eviction/assign-pod-node/
  title: Assigning Pods to Nodes
  checked: '2026-12-12'
  expect:
  - topology spread constraints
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
一家小型在线零售商有三个 API 副本，但节点池重建后，三个副本都调度到了同一个机架。机架交换机故障导致整个服务中断，尽管集群其他位置仍有健康容量。平台工单要求配置一种分布策略，使服务能够承受单个拓扑故障，同时不把每个副本固定到特定机器上。您必须区分分散部署、反亲和性和简单的节点选择。
:::

## 您需要了解的内容

### 拓扑标签定义故障域

Kubernetes 调度策略需要一种方式来识别哪些节点位于同一位置。节点通常带有表示可用区和区域的拓扑标签，运维人员也可以使用自定义标签表示机架或硬件域。拓扑键用于指定将节点分组到各个域的标签。标签属于元数据，因此其准确性和一致应用仍是运维职责。

拓扑分布约束描述匹配的 Pod 应如何分布到这些域中。选择器用于标识需要统计数量的 Pod。`maxSkew` 设置符合条件的域中 Pod 数量最多与最少之间允许的差值。`whenUnsatisfiable` 决定违反约束时是否阻止调度，还是仅作为偏好。`DoNotSchedule` 是硬约束。`ScheduleAnyway` 允许放置 Pod，并优先选择能减少分布偏差的位置。

分布策略不会创建容量。如果某个域没有符合条件的节点，或者资源请求无法在该域中满足，那么在硬规则下，调度器仍可能让 Pod 保持 Pending。运维人员必须确保所选节点具有预期的拓扑键，并且每个域都能运行该工作负载。基于缺失或不一致标签制定的策略可能导致难以理解的行为。

### 反亲和性和分布约束回答相关问题

Pod 反亲和性可以防止匹配的 Pod 共享同一个拓扑域。当不允许共同放置时很有用，例如需要将副本分散到不同节点上。但随着副本数量增加或拓扑变得不均衡，必需的反亲和性可能会变得限制过多。严格规定每个节点只能放置一个 Pod，也要求符合条件的节点数量足以容纳所有副本。

拓扑分布约束表达的是平衡目标，并且可以覆盖多个故障域。它允许一定程度的共同放置，同时将副本数量差异控制在定义的偏差范围内。这可能比严格的反亲和性规则更加灵活。这两种机制都不是自动扩缩器，也不能保证应用副本不健康或其存储和网络依赖发生故障时服务仍然可用。

节点亲和性根据节点标签选择节点。Pod 亲和性和反亲和性会将一个 Pod 与其他 Pod 进行比较。拓扑分布会统计各个域中的匹配 Pod 数量。这些机制可以组合使用，但每增加一个条件，都可能缩小可行节点范围。应从故障场景出发，使用能够保护该场景的最少规则。

### 选择器准确性很重要

分布选择器应匹配工作负载模板中 Pod 的标签。如果它选中了过多无关 Pod，这些 Pod 的数量会扭曲分布。如果它没有选中任何 Pod，调度器就没有可用于平衡的有效对象。在变更期间，应一并检查工作负载的选择器、Pod 模板和拓扑约束中的标签。

Deployment 滚动更新可能会暂时创建额外的 Pod。请考虑新旧副本是否共享选择器，以及这些 Pod 会如何影响分布偏差。对于有三个副本的服务，滚动更新期间可能会短暂存在三个以上的匹配 Pod。如果预期滚动更新不中断，策略就必须能够容忍这种常规变更。

## 实际工作方式

此 Deployment 要求调度器尽量让匹配的副本在各个可用区之间保持合理平衡。选择器匹配 Pod 模板中的应用标签。`ScheduleAnyway` 表示团队重视分布平衡，但当可用区容量不均衡时，相比严格阻止放置，更倾向于让副本运行起来。

```yaml
apiVersion: apps/v1
kind: Deployment
metadata:
  name: store-api
spec:
  replicas: 3
  selector:
    matchLabels:
      app: store-api
  template:
    metadata:
      labels:
        app: store-api
    spec:
      topologySpreadConstraints:
      - maxSkew: 1
        topologyKey: topology.kubernetes.io/zone
        whenUnsatisfiable: ScheduleAnyway
        labelSelector:
          matchLabels:
            app: store-api
      containers:
      - name: api
        image: registry.example.net/store-api:5.2.0
        resources:
          requests:
            cpu: 200m
            memory: 192Mi
```

应用策略前，使用 `kubectl get nodes -L topology.kubernetes.io/zone` 检查节点拓扑标签。确认存在多个符合条件的可用区，并且目标可用区能够满足资源请求。滚动更新后，使用 `kubectl get pods -l app=store-api -o wide` 检查 Pod 的放置位置，然后按可用区统计副本数。如果分布结果出乎预期，应先检查标签选择器和节点标签，再更改 `maxSkew`。

严格的可用性策略也可以改用 `DoNotSchedule`，但这会改变故障表现。如果某个可用区没有符合条件的容量，替换副本可能会保持 Pending。当副本位于错误位置会违反要求时，这可能是正确做法。服务负责人必须接受严格分布与调度可用性之间的权衡。

## 比较

| 策略 | 回答的问题 | 运维权衡 |
|---|---|---|
| 节点亲和性 | 哪些节点符合条件或优先级更高？ | 可能大幅缩小节点范围 |
| Pod 反亲和性 | 匹配的 Pod 是否应避免共享同一个域？ | 容量紧张时，必需规则可能阻止副本调度 |
| 拓扑分布 | 匹配的 Pod 在各个域之间应保持多大程度的平衡？ | 严格模式可能使 Pod 保持 Pending |
| 不设置拓扑策略 | 每个 Pod 可以放置到哪些位置？ | 副本可能集中在同一个故障域 |

### 拓扑规则的容量规划

启用严格分布前，应统计符合条件的节点，并估算每个域中的请求容量。如果目标是在三个可用区之间实现完全均匀分布，那么三个副本需要在每个可用区都有符合条件的放置机会。维护窗口移除一个可用区后，可用域数量会减少，严格策略可能因此暂缓放置替换 Pod。该策略可以维持分布约束，同时减少正在运行的副本数量，因此必须同时考虑可用性目标。

拓扑标签应反映真实的故障边界。如果两个可用区共享同一个电力依赖，而策略却将它们视为独立域，那么分布看起来可能很均衡，却无法抵御目标事件。反过来，如果把每个机架都标记为独立域，也可能过度限制小型集群。请与基础设施团队一起验证拓扑映射，并定期将标签与实际拓扑进行对照。

应在常规调度和滚动更新后观察分布情况。稳定状态下的数量可能看起来正确，但滚动更新期间，新 Pod 可能会暂时集中在一起。应将 Pod 模板、选择器、滚动更新策略和事件作为同一变更的一部分进行检查。如果调度器无法满足策略，请决定是增加容量、调整滚动更新速度，还是修改可用性要求。不要只为消除警告就先修改约束。

:::warning 常见问题
- **假设拓扑标签存在于所有节点上。** 请检查节点标签，并在依赖约束前修复不一致的元数据。
- **选择了错误的 Pod。** 选择器不匹配意味着调度器统计了错误的对象，或者一个对象也没有统计。
- **把 `ScheduleAnyway` 当作保证。** 它会影响排序，但不会强制实现精确分布。
- **让所有规则都变成严格约束。** 必需的分布约束加上必需的反亲和性，可能会在滚动更新期间导致没有可行节点。
- **期望调度策略取代弹性设计。** 健康检查、容量、应用行为和依赖仍然决定服务恢复情况。
:::

:::predict 团队发现一个新 Pod 处于 Pending，而现有副本仍在处理流量。该 Pod 事件报告存在未容忍的污点，另一个仪表板显示该节点 CPU 使用率适中。哪些证据可以决定应更改放置策略还是 Pod 规格？
检查节点污点、Pod 容忍度以及工作负载已记录的放置意图。CPU 使用率适中并不能解释未容忍的污点。如果该工作负载获准使用此节点池，则通过经过审查的工作负载变更添加范围精确匹配的容忍度。否则应保留污点，并使用符合条件的节点。
:::

```oca-lab
{
  "id": "kcna-fund-3b-taint-triage",
  "type": "branch",
  "title": "排查带污点的节点池",
  "prompt": "工作负载因未容忍的污点而处于 Pending。先确定策略是否允许将其放置到该节点池，再验证最终放置结果。",
  "start": "intent",
  "nodes": {
    "intent": {
      "prompt": "事件指出 node-role.kubernetes.io/isolated:NoSchedule。服务负责人确认该批处理工作进程可以使用隔离节点池，但 Deployment 没有容忍度。变更应提出什么？",
      "choices": [
        {
          "label": "在工作进程模板中添加准确且已获批准的容忍度，并与节点池负责人审查变更。",
          "next": "verify",
          "verdict": "best",
          "outcome": "工作负载意图与特定受保护节点池相符",
          "explain": "事件指出了阻碍，负责人确认了预期放置位置。范围精确的容忍度可以保留节点污点对其他工作负载的保护。"
        },
        {
          "label": "移除节点污点，让所有 Pending 工作负载都能调度。",
          "verdict": "avoid",
          "outcome": "为解决单个工作负载问题而移除节点级边界",
          "explain": "移除污点会扩大所有工作负载的访问范围，超出了该服务问题所支持的证据范围。"
        }
      ]
    },
    "verify": {
      "prompt": "更新后的 Pod 已调度到隔离节点。哪些检查可以确认变更安全完成？",
      "choices": [
        {
          "label": "当 kubectl get 显示节点名称时关闭工单。",
          "verdict": "avoid",
          "outcome": "把成功调度当成工作正常的证明",
          "explain": "放置信息只能证明调度成功，仍需检查就绪状态和工作负载证据。"
        },
        {
          "label": "检查 Pod 所在节点、就绪状态、工作进程日志和预期批处理结果，然后记录变更。",
          "verdict": "best",
          "outcome": "已确认放置位置和服务行为",
          "explain": "仅仅处于已调度状态，并不能证明工作进程已就绪或正在正确处理任务。"
        }
      ]
    }
  }
}
```

:::exam-lens 考试重点
- 识别分布约束中的拓扑键和标签选择器。
- 区分硬性分布约束与尽力而为的平衡。
- 根据需求选择避免共同放置或限制数量偏差。
- 理解容量和标签质量为何会影响 Pod 放置。
:::

## 总结

- 拓扑标签将节点分组到故障域中。
- 分布约束会在这些域之间平衡匹配的 Pod。
- 如果 Pod 放置会违反偏差限制，`DoNotSchedule` 可能会阻止该 Pod。
- 反亲和性防止共同放置，分布约束控制平衡。
- 在排查调度器问题前，请验证选择器、标签和可用容量。
