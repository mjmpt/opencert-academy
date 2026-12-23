---
id: cka-l-2.5b
exam: cka
exam_version: "CKA Curriculum v1.37 competencies; exam environment Kubernetes v1.37"
objective_ids: [cka-2.5]
lang: zh-hans
title: "用于调度控制的 affinity、anti-affinity 与 taint"
summary: "使用 nodeSelector、affinity 规则、Pod anti-affinity 以及 taint 和 toleration 引导调度。"
sources:
  - url: https://v1-37.docs.kubernetes.io/docs/concepts/scheduling-eviction/assign-pod-node/
    title: "Assigning Pods to Nodes (Kubernetes v1.37)"
    checked: 2026-12-23
    expect: ["requiredDuringSchedulingIgnoredDuringExecution", "topologyKey"]
  - url: https://v1-37.docs.kubernetes.io/docs/concepts/scheduling-eviction/taint-and-toleration/
    title: "Taints and Tolerations (Kubernetes v1.37)"
    checked: 2026-12-23
    expect: ["NoSchedule", "NoExecute", "tolerationSeconds"]
---

:::brief 调度工单：为批处理任务保留高速存储节点
集群有两个工作节点池，其中一池配备了获准用于高强度报表索引任务的本地 SSD 层，通用池应继续运行其他工作负载。团队给 SSD 节点打了标签并加上污点以排斥无关调度。首个任务 Pod 停留在 Pending，因为它带了标签要求但模板缺少匹配的容忍度。变更工单要求强制节点选择，并验证合格容量耗尽时的行为。
:::

## 区分资格、偏好与排斥

节点标签描述属性。`nodeSelector` 要求目标节点具备选择器中的每个标签。硬性 nodeAffinity 可通过 matchExpressions 表达更复杂的规则。软性（preferred）affinity 影响合格节点的打分，但不保证落到匹配节点上。如果任务必须使用特定磁盘层，就用硬性要求；如果只是优化选项，就用软性偏好并做好落到其他节点的准备。

节点上的 taint 会排斥不具备对应 toleration 的 Pod。toleration 只是为合格 Pod 移除这道障碍，并不会把 Pod 吸引到带污点节点上。必须使用专用池的工作负载需要同时具备选择该池的规则和容忍其污点的 toleration。只有 toleration 而无放置规则的工作负载仍可能运行在无污点节点上，当两个节点池都有余量时这种差异非常明显。

| 需求 | 控制手段 | 目标不可用时的后果 |
|---|---|---|
| 要求节点具备特定标签 | `nodeSelector` 或硬性 `nodeAffinity` | 在出现满足规则及其他约束的节点前 Pod 保持未调度 |
| 优先选择更快或更近的节点 | 软性 `nodeAffinity` | scheduler 可以选择其他合格节点 |
| 让冲突的工作负载彼此分开 | 带目标 topology 的 Pod anti-affinity | 若所有匹配拓扑域都被占用，硬性反亲和会阻止放置 |
| 排斥无关放置 | taint 与作用域狭窄的 toleration | 缺少匹配 toleration 的 Pod 无法调度到 `NoSchedule` 节点 |

`IgnoredDuringExecution` 表示标签变化不会让已调度的运行中 Pod 因此被驱逐，但不会取消其他驱逐机制。`NoSchedule` 污点通常影响新调度；`PreferNoSchedule` 是软性避让；`NoExecute` 可同时影响新调度和已绑定 Pod。匹配的 `NoExecute` toleration 可通过 `tolerationSeconds` 决定污点持续期间 Pod 还能保留多久。修改共享节点污点前务必评估对现有工作负载的影响。

## 在目标节点池上复用上游 affinity 示例

Kubernetes [硬性 node affinity 示例](https://v1-37.docs.kubernetes.io/docs/concepts/scheduling-eviction/assign-pod-node/#node-affinity)按标签筛选节点，[专用节点示例](https://v1-37.docs.kubernetes.io/docs/concepts/scheduling-eviction/taint-and-toleration/#example-use-cases)将 taint 与标签配对使用。下方沙盒改写示例使用集群负责人已应用的 `storage-tier=fast-ssd` 标签和 `dedicated=reporting:NoSchedule` 污点。先查看节点设置，不要在本练习中给共享节点打标签或加污点，使用获准 `stage` 命名空间中的临时 Pod 测试调度行为。

```yaml
apiVersion: v1
kind: Pod
metadata:
  name: report-placement-check
  namespace: stage
  labels:
    app: report-placement-check
spec:
  affinity:
    nodeAffinity:
      requiredDuringSchedulingIgnoredDuringExecution:
        nodeSelectorTerms:
          - matchExpressions:
              - key: storage-tier
                operator: In
                values:
                  - fast-ssd
  tolerations:
    - key: dedicated
      operator: Equal
      value: reporting
      effect: NoSchedule
  containers:
    - name: check
      image: registry.k8s.io/busybox:1.27.2
      command: ["/bin/sh", "-c", "sleep 300"]
      resources:
        requests:
          cpu: "100m"
          memory: "64Mi"
```

该 Pod 仍需要具有足够可分配容量且没有其他未容忍污点的节点。硬性 node affinity 中的多个 `nodeSelectorTerms` 是“或”关系，同一 term 内的多个表达式是“与”关系。如果 Pod 同时设置了 `nodeSelector`，节点必须两者都满足。排查不匹配时请读取生效 Pod，因为策略或控制器可能注入了源片段中不存在的默认值。

将清单保存为 `report-placement-check.yaml`。在沙盒中查看带所需标签的节点，然后核查分配的节点或调度事件。标签查询只显示候选节点，并不保证它们可调度或资源充足。

```bash
kubectl get nodes -l storage-tier=fast-ssd
kubectl apply -f report-placement-check.yaml
kubectl -n stage get pod report-placement-check -o wide
kubectl -n stage describe pod report-placement-check
```

检查目标节点上确切的 taint 键、值和 effect。示例中的 `operator: Equal` 将此 toleration 限制为 `dedicated=reporting`；同一键上更宽泛的 `Exists` 会容忍团队无意放行的值。当 Pod 处于 Pending 时，先阅读调度事件再考虑放宽容忍度。事件可能指出未容忍的污点、标签不匹配或资源不足。Pod 有时会同时存在多个未满足约束，首次修正后需重新验证全部要求。

## 在关键拓扑层级上分散工作负载

node affinity 评估节点标签，Pod affinity 与 anti-affinity 则评估其他 Pod 的标签以及 `topologyKey`。例如使用 `kubernetes.io/hostname` 时，Pod anti-affinity 可避免两个匹配副本落到同一主机。在合适配置的集群中，可用区拓扑可表达更强的故障域要求。对于面向用户的服务，需明确该规则是硬性可用性要求，还是容量不足时可妥协的偏好。如果没有与现有匹配不同的合格拓扑域，硬性 anti-affinity 会阻止新副本调度。

更新生产工作负载前先核查目标节点的拓扑标签。如果意图是跨主机分散但新 Pod 仍落在另一个副本旁边，检查 Pod 标签选择器、`topologyKey` 以及规则是硬性还是软性。如果添加正确 toleration 后仍处于 Pending，继续排查其余 affinity 与容量约束。不读证据就盲目放宽放置条件会破坏设立专用节点池的初衷。

:::predict 一个 Pod 容忍了专用池的污点，但没有配置 nodeSelector 或 affinity。scheduler 是否必须把它放到 SSD 节点上？
不需要。toleration 只允许 Pod 被放置到带匹配污点的节点上（同时受其他约束限制），并不要求必须有 SSD 标签。如果工作负载不能运行在其他池上，请显式添加放置要求。
:::

## 同时验证反例与成功放置

在专用沙盒中对比两个资源 request 相当且都硬性要求 SSD 标签的 Pod 模板：第一个模板带上匹配的 toleration，第二个省略它。如果没有其他匹配节点且 SSD 节点有容量，只有第一个能够调度。查看第二个 Pod 的事件以确认污点才是真正原因。仅证明第一个 Pod 放置正确，并不能说明该节点池能排斥无关 Pod。

再用一个容忍污点但没有硬性节点要求的 Pod 验证反方向：它可能落到无污点节点上。即使某次测试恰好落到 SSD 节点，这仍属于允许的调度。相比复现某次打分结果，规则语法和调度事件是更有力的证据。测试仅限沙盒范围，记录结果后清理临时 Pod。

:::exam-lens 将调度资格与驱逐作为独立要求来解读
用标签选择目标节点，用 toleration 让 Pod 通过匹配污点，用拓扑规则控制与其他 Pod 的相对位置。关闭任务前核实分配的节点或确切的调度事件。
:::
