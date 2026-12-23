---
id: cka-l-5.1
exam: cka
exam_version: "CKA Curriculum v1.37 competencies; exam environment Kubernetes v1.37"
objective_ids: [cka-5.1]
lang: zh-hans
title: "排查集群与节点：conditions 和事件"
summary: "根据 describe 输出和事件诊断节点 NotReady、kubelet 故障及集群健康状况。"
origin: ai-draft
sources:
  - url: https://v1-37.docs.kubernetes.io/docs/tasks/debug/debug-cluster/
    title: "Debugging Clusters (Kubernetes)"
    checked: 2026-12-23
    expect: ["kubectl describe node kube-worker-1"]
  - url: https://v1-37.docs.kubernetes.io/docs/reference/node/node-status/
    title: "Node Status (Kubernetes v1.37)"
    checked: 2026-12-23
    expect: ["SchedulingDisabled", "node.kubernetes.io/unreachable"]
  - url: https://v1-37.docs.kubernetes.io/docs/concepts/architecture/leases/
    title: "Leases (Kubernetes v1.37)"
    checked: 2026-12-23
    expect: ["kube-node-lease", "spec.renewTime"]
  - url: https://v1-37.docs.kubernetes.io/docs/concepts/overview/working-with-objects/field-selectors/
    title: "Field Selectors (Kubernetes v1.37)"
    checked: 2026-12-23
    expect: ["spec.nodeName", "involvedObject.name"]
---

:::brief 发布过程中一个工作节点停止上报
报表应用的新副本迟迟未能启动。监控中 `worker-east-2` 显示 NotReady，相邻节点仍能处理流量，`kubectl` 也能列出 Node。重启服务之前，收集最后一次心跳、工作负载受影响的范围以及指向故障组件的证据。
:::

## 区分上报异常和停止上报

先确认终端使用的 context 和节点名称。在同一环境选一个正常节点进行比较。若 API 请求普遍失败，先检查连接目标和控制平面。确认是一个节点状态陈旧，还是类似配置的多个节点都不再上报。

参考[Node 状态文档](https://v1-37.docs.kubernetes.io/docs/reference/node/node-status/)，查看 `Ready` 条件的详情。`True` 表示节点正常并具备接收 Pod 的能力，`False` 表示节点正在报告异常。`Unknown` 可能表示控制平面没有及时收到心跳。结合原因、消息和转换时间判断。kubelet 故障或节点与 API 服务器间连接中断均可导致心跳停滞。

kubelet 通过 `kube-node-lease` 命名空间下同名 [Lease 的 `spec.renewTime`](https://v1-37.docs.kubernetes.io/docs/concepts/architecture/leases/#node-heartbeats)记录节点心跳。对比正常节点，再过一段时间重新读取。续约只说明近期能够向 API 上报。若 Lease 正常更新但 `Ready=False`，根据条件消息检查容器运行时或其他故障组件。

`SchedulingDisabled` 是 `spec.unschedulable` 的显示标记，可以与 `Ready=True` 同时出现。应另行查看污点。控制平面可对 `Ready=Unknown` 加上 `node.kubernetes.io/unreachable`，或对 `Ready=False` 加上 `node.kubernetes.io/not-ready`。污点效果与 Pod 容忍度决定调度或驱逐行为。发现 `DiskPressure` 等条件时，继续核对所涉资源和用量。

## 在工单指定的工作节点上收集证据

以下只读命令以[Kubernetes 工作节点排障示例](https://v1-37.docs.kubernetes.io/docs/tasks/debug/debug-cluster/#example-debugging-a-downunreachable-node)为基础，增加了 Lease 和工作负载位置的查询。

```bash
kubectl config current-context
kubectl get nodes -o wide
kubectl describe node worker-east-2
kubectl -n kube-node-lease get lease worker-east-2 -o jsonpath='{.spec.renewTime}{"\n"}'
kubectl get pods -A --field-selector spec.nodeName=worker-east-2 -o wide
```

Node 的 `describe` 结果包含条件、污点、可分配资源和最近事件。字段筛选找到分配给该节点的 Pod。若某个 Pending Pod 尚未分配节点，应查看该 Pod 的调度事件，同时核查请求量、选择器、亲和性、容忍度与数据卷。控制器创建的替代副本可能落到另一节点，通过所有者与就绪状态确认它确实承担了原来的工作。

节点不可达时，API 中保存的容器状态可能落后于实际状态。涉及持久存储或单写入者要求时，在采取强制处置前查清旧实例是否仍在运行。记录条件转换、Lease 最后续约和监控告警的三个时间点，这些记录分别反映不同的现象，可用于判断观察到的先后顺序。

:::warning 在重启前保留证据
重启获准的节点服务前收集 Node 条件、最后一次心跳和限定时间范围的日志。如果用 systemd 管理 kubelet，查看节点日志与相应 unit 的配置。
:::

## 分别验证节点恢复和应用恢复

确认 Lease 继续更新、节点变为 `Ready=True` 且不再报告原来的故障。如果节点曾被 cordon，按维护计划恢复调度。再次观察该节点和健康参照节点，确认故障没有扩散。随后检查控制器能否调度替代副本并使其达到 Ready。如果应用经过 Service 对外提供服务，核对可用端点，并在原报表客户端发出代表性请求。若心跳恢复后 Pod 仍无法启动，通过 Pod 事件检查运行时或 CNI。将原始条件、最后心跳、修复和恢复验证的时间一并写入工单。

:::exam-lens 用故障对应的证据验证恢复
用 Node 条件与 Lease 判断节点是无法上报还是正在报告异常。结合调度事件、就绪状态及客户端实际请求，证明工作负载受到的影响及恢复情况。
:::
