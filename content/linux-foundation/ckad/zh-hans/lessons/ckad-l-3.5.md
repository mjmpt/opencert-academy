---
id: ckad-l-3.5
exam: ckad
exam_version: CKAD curriculum v1.37; exam environment Kubernetes v1.37
objective_ids:
- ckad-3.5
lang: zh-hans
title: 从症状到原因排查工作负载
summary: 从症状到原因排查工作负载。按照可重复的工作流程，根据可观测的 Kubernetes 状态逐步排查。
origin: ai-draft
sources:
- url: https://kubernetes.io/docs/tasks/debug/debug-application/
  title: Debugging common containerized application issues
  checked: 2026-12-12
  expect:
  - Debugging common containerized application issues
- url: https://kubernetes.io/docs/tasks/debug/debug-cluster/
  title: Debugging common cluster issues
  checked: 2026-12-12
  expect:
  - Debugging common cluster issues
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
一家区域性在线零售商在季节性促销活动前部署了结账 API。Deployment 报告期望有三个副本，但只有一个处于 Ready 状态。Service 已存在，DNS 也能解析，但请求间歇性返回错误。事件工单记录了最近一次镜像变更和一次节点替换。应用团队要求重启，而平台工程师需要收集证据，以区分容器故障、探针失败、调度问题和网络路径问题。
:::

## 需要了解的内容

### 从范围最小的可观测症状开始

Kubernetes 故障排查是一个从外部可见的症状逐步定位到负责组件的过程。请求失败并不能证明容器不健康。Service 可能没有端点，Pod 可能尚未 Ready，进程可能监听了不同的端口，也可能是 NetworkPolicy 阻止了流量。先从工单中指定的命名空间和对象入手。`kubectl get` 可以提供简洁的状态视图，而 `kubectl describe` 会补充条件、事件、选择器和近期状态变更。

把对象状态当作排查路线图。处于 `Pending` 状态的 Pod 尚未进入正常的容器执行阶段。检查调度事件、资源是否满足要求、节点选择器、污点和 PVC 绑定状态。`ContainerCreating` 通常指向镜像拉取、卷挂载或沙箱设置问题。`ImagePullBackOff` 表示镜像反复拉取失败。`CrashLoopBackOff` 表示容器反复退出，且重启间隔逐渐增加。它本身并不是诊断结论。在更改工作负载之前，先读取前一个容器实例的日志和终止状态。

### 沿着控制器链追踪

Deployment 管理 ReplicaSet，ReplicaSet 创建 Pod。如果 Deployment 的可用副本少于期望数量，就检查 ReplicaSet，然后检查其 Pod。即使 API server 接受了滚动更新，新 Pod 仍可能无法变为 Ready。`kubectl rollout status` 会报告是否已收敛，而 `kubectl rollout history` 有助于识别修订版本。不要一开始就删除 Pod：控制器可能会按同一份故障配置重新创建 Pod，并抹去有用的证据。

排查 Service 故障时，要比较 Service 选择器与 Pod 标签，并检查 EndpointSlice。Service 即使存在，也可能没有任何就绪后端。确认目标端口与进程的监听端口一致，并在适当情况下从同一命名空间中的 Pod 发起测试。DNS 解析成功只能证明名称解析正常，不能证明端点健康或应用行为正确。按层逐步测试：名称、连接、HTTP 响应，然后是应用行为。

### 结合上下文读取事件和日志

事件是按时间排序的线索流，并非持久审计记录。筛选受影响的命名空间，并检查相关对象。`FailedScheduling` 事件可能报告 CPU 不足、节点选择器不匹配或污点未被容忍。镜像拉取事件可能指出标签无效或镜像仓库授权问题。卷事件可以揭示缺少声明或挂载错误。将事件时间戳与事件时间线中的滚动更新和节点替换进行比较。

容器日志回答的是另一个问题：进程向标准输出和标准错误写入了什么？使用 `kubectl logs` 查看当前实例，在重启后使用 `kubectl logs --previous` 查看前一个实例。对于包含多个容器的 Pod，要明确指定容器名称。日志可能揭示缺少环境变量或应用启动异常。但日志无法显示进程启动前发生的内核级故障，因此要结合 Pod 事件和节点条件检查。

### 区分应用故障和集群故障

如果同一节点上的多个无关工作负载同时失败，应先怀疑节点或共享依赖，而不是逐个修改工作负载。检查节点就绪状态、压力条件和近期事件。如果只有一个应用在健康节点上失败，就检查它的镜像、命令、配置、探针和资源设置。如果某个命名空间中的所有 Pod 都无法访问同一个后端，就检查 Service 选择器、EndpointSlice 和网络策略。有效的诊断既要说明影响范围，也要说明直接错误。

`kubectl debug` 可以创建临时调试容器或 Pod 副本以供调查，但具体取决于集群版本和策略。当应用镜像缺少 shell 工具时，这种方式很有用。调试容器有自己的镜像和安全上下文，它不会自动修复应用容器。可以用它检查连通性或共享命名空间，并按照团队的运维流程移除临时资源。

## 实际操作方式

结账故障中有一个 Ready 副本，两个新 Pod 正在反复重启。先在不更改状态的情况下收集信息：

```sh
kubectl -n shop get deploy,rs,pods -o wide
kubectl -n shop describe deploy checkout
kubectl -n shop get events --sort-by=.lastTimestamp
kubectl -n shop describe pod checkout-7c9f8b6d9f-km2r4
kubectl -n shop logs checkout-7c9f8b6d9f-km2r4 -c api --previous
```

假设前一个实例的日志显示进程无法读取 `/etc/checkout/config.yaml`，而 Pod 事件显示投射的 ConfigMap 卷已成功挂载。这就把原因范围缩小到应用期望的路径，而非调度或镜像拉取问题。检查 Pod 模板和 ConfigMap 键：

```sh
kubectl -n shop get deploy checkout -o yaml
kubectl -n shop get configmap checkout-config -o yaml
kubectl -n shop get pods -l app=checkout --show-labels
kubectl -n shop get endpointslices -l kubernetes.io/service-name=checkout
```

如果卷将一个键挂载为 `settings.yaml`，而进程期望的文件名是 `config.yaml`，则应通过正常的变更流程修正源清单或应用设置。然后观察状态是否收敛：

```sh
kubectl -n shop rollout status deploy/checkout --timeout=120s
kubectl -n shop get pods -l app=checkout
kubectl -n shop get endpointslices -l kubernetes.io/service-name=checkout
```

第二项检查很重要。如果 Ready 的 Pod 没有出现在 EndpointSlice 中，可能是选择器或就绪状态存在问题。滚动更新成功只能证明 Deployment 的可用性条件已满足，并不能证明每条用户请求路径都正常。最后，从获准的客户端或测试 Pod 发起受控请求，并在工单中记录状态码和时间戳。

| 观察结果 | 可能需要检查的层 | 有用的后续检查 |
|---|---|---|
| Pod 一直处于 Pending | 调度器、PVC、节点约束 | Pod 事件和声明状态 |
| 容器反复退出 | 进程启动或配置 | 前一个实例的日志和终止状态 |
| Pod Ready，但 Service 没有后端 | 标签、就绪状态、选择器 | EndpointSlice 和 Service 选择器 |
| 同一节点上的多个工作负载失败 | 节点或共享运行时 | 节点条件和节点事件 |
| DNS 可解析，但连接失败 | 端口、端点、策略 | 监听端口、targetPort、NetworkPolicy |

:::warning 常见误区
- **把退避状态标签当作根本原因。** 先读取终止状态、事件和前一个实例的日志。
- **尚未收集证据就重启。** 重启可能清除最有用的故障上下文。先收集状态和日志。
- **以为 Service 对象存在就表示流量有目标。** 检查 EndpointSlice 和就绪状态。
- **只依赖日志作为证据。** 调度和挂载故障可能发生在应用进程写入任何内容之前。
- **一次更改多个变量。** 只做一项有针对性的修正，然后比较相同的状态指标。
- **把 API 接受请求误认为故障已恢复。** 等待滚动更新收敛，并验证真实请求路径。
:::

:::exam-lens 考试重点
- 选择能够区分调度、镜像、进程、探针和 Service 症状的命令。
- 使用事件和前一个容器实例的日志识别近期故障。
- 在修改 Deployment 之前，沿着 ReplicaSet 和 Pod 进行追踪。
- 通过选择器和就绪端点验证 Service，而不能只看对象是否存在。
:::

:::predict checkout rollout 已显示 Ready，但其 Service EndpointSlice 中没有地址。在宣布用户请求路径已恢复前，应检查哪些证据？
('将 Service selector 与 Ready Pod 的标签进行比较，然后核对 target port，并通过已批准路径发起受控请求。', 'EndpointSlice')
:::

## 总结

- 从受影响的命名空间开始，先读取状态，再修改对象。
- 把 `CrashLoopBackOff` 视为需要通过日志和事件证据进一步调查的症状。
- 对于流量故障，要比较选择器、标签、就绪状态和 EndpointSlice。
- 根据节点范围和工作负载范围，区分集群故障与应用故障。
- 通过滚动更新状态和请求路径检查确认故障已恢复。
