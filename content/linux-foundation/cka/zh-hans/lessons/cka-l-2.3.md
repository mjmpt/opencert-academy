---
id: cka-l-2.3
exam: cka
lang: zh-hans
title: "使用 HorizontalPodAutoscaler 自动扩缩工作负载"
summary: "为 Deployment 配置 HorizontalPodAutoscaler 目标、指标和扩缩行为。"
---

## 场景

活动期间流量增长到原来的三倍，API Pod 接近饱和，但集群其他节点大多空闲。人工增加副本时，流量高峰已经过去。管理员配置 HorizontalPodAutoscaler，以 CPU 使用率为目标自动调整副本数。近期修订的 CKA 课程明确加入了自动扩缩配置。

## 需要了解的内容

### HPA 根据指标调整 Deployment 副本数

HorizontalPodAutoscaler 会引用扩缩目标，通常是 Deployment，并指定一项或多项指标。经典指标是 CPU 使用率与 Pod request 的比率，也可以通过 Prometheus adapter 使用内存和自定义指标。HPA controller 从 metrics API 读取数据，并在 minReplicas 与 maxReplicas 范围内调整目标副本数。Deployment 的 scale 子资源允许 HPA 写入副本数量。设置 HPA 后，它会接管副本数，原先的手动副本数量成为起始值。场景将下限设为 3、上限设为 12，以合理限制成本并保留容量。

HPA 接管后，会在边界范围内管理副本数。手动扩缩容会与它冲突。

### 指标依赖 requests 和 metrics server

CPU 使用率百分比是按 Pod CPU request 计算的，因此未配置 request 会导致 HPA 无法正确计算。安装 metrics server 后，kubectl top 和 HPA 才能读取资源指标。缺少 metrics server 时，HPA 会显示未知目标并停止扩缩容。还可以通过 behavior 字段设置稳定窗口，减少扩缩振荡。管理员在调整 HPA 前先确认容器已配置 request。考试环境会提供 metrics server 或类似组件，任务可能要求设置目标百分比，并通过 kubectl get hpa 查看当前和目标副本数。

没有 request，就无法正确计算使用率。先确保 metrics server 工作，再调整扩缩参数。

### 扩缩行为包括稳定窗口

缩容稳定窗口会在负载下降后延迟缩小副本数，避免来回振荡。扩容策略则可控制副本增长速度。Behavior 字段能按方向设置规则，替代较旧的统一稳定默认值。HPA 频繁振荡会浪费容量并反复创建 Pod。场景中，团队设置缩容稳定时间，避免活动结束后集群立即剧烈调整。理解字段概念比记住每个策略名称更重要，因为考试会检查模拟负载下的扩缩结果。

稳定窗口可以减少波动。频繁振荡通常是配置问题，而不是 HPA 故障。

### 自动扩缩边界保护集群和成本

maxReplicas 可限制异常指标造成的影响范围，minReplicas 则保障最低可用容量。HPA 与 cluster autoscaler 配合时，可按 Pod 需求增加节点。Vertical Pod Autoscaler 可以给出更合适的 request 建议，是相关但不同的工具。课程目标是配置工作负载自动扩缩，主要指创建并验证 HPA。管理员会通过生成负载证明副本数在边界内上升，再确认负载下降后副本数经过稳定窗口缩回。

边界是安全设计。要在负载下验证扩容和缩容两个方向。

验证时要用第二条命令读取集群当前状态，而不是只记得刚刚执行了什么 apply。活动流量高峰后，用 kubectl get 和 kubectl describe 检查对象，再查看任务要求的字段，例如 image、replicas、ready 数量、endpoint、binding 或 condition。要观察 rollout 和 readiness 是否收敛，不要把 API 接受请求当作集群已完成变更。控制器会异步协调，考试环境也会等待资源达到就绪状态。还要检查相邻对象：selector 错误的 Service、绑定到错误 PV 的 PVC、或选择错 Pod 的 NetworkPolicy，都可能成功 apply，却无法实现预期行为。将带时间戳的 kubectl 输出记录在工单中。性能考试中，控制器可见的状态才是有效证据，修复后的实际行为才是评分依据。

把活动流量高峰处理视为收敛过程，而不是单条命令。API server 接受清单只是开始。控制器、kubelet 和云集成组件都要完成协调，期望状态才会成为可观察行为。按对象类型构建第二来源验证：Deployment 查看 ReplicaSet 数量和 rollout 状态；Service 检查 DNS 响应和 EndpointSlice，不要只看 Service YAML；存储声明检查 Bound 状态，并确认 Pod 能成功挂载；Node 检查 condition 是否恢复为 Ready，以及 kubelet 日志是否不再出现原故障。如果来源之间的结果不一致，应以控制器可见的运行时状态为准，并在产生错误状态的配置源处修复。把命令输出和时间写入工单，让同事不依赖你的口头说明也能复现检查，再宣布完成。这样可以避免误把偶然成功的 apply 当作可靠操作。在限时考试中，先做最快的只读验证，再观察较慢的收敛过程。即使时间不够，也能先保存已取得的证据。

## 实际操作

让 API Deployment 根据 CPU 负载在 3 到 12 个副本之间自动扩缩。

1. 为容器设置 CPU request，确保可以计算使用率指标。
2. 确认 metrics server 正常，并用 kubectl top 验证。
3. 创建 CPU 使用率目标为 60% 的 HPA。
4. 生成负载，观察副本在限制范围内扩容。
5. 移除负载，并确认副本经过稳定期后缩减。

```bash
kubectl top pods -n production | head
kubectl autoscale deployment api --cpu-percent=60 --min=3 --max=12 -n production
kubectl get hpa -n production -w
kubectl describe hpa api -n production
```

配置容器 request 后，使用率才有意义。Kubectl autoscale 会按考试常见形式一次创建目标和范围。观察 HPA 事件及负载下的副本变化，可证明从 metrics server 到 controller 再到 Deployment scale 的控制链路正常。Describe 输出还会记录当前指标和每项扩缩决策的原因。

| 字段 | 含义 | 缺失时的故障 |
|---|---|---|
| scaleTargetRef | 要扩缩的 Deployment | HPA 没有目标对象 |
| minReplicas | 可用副本下限 | 只有上限时无法保障最低容量 |
| maxReplicas | 成本和容量上限 | 可能无限扩容 |
| metrics target | 使用率目标百分比 | 没有指标时显示未知目标 |

## 常见错误

- **未配置 CPU request。** 使用率计算失效。先设置 request。
- **没有 metrics server。** HPA 目标会保持未知。安装指标管线。
- **手动扩缩与 HPA 冲突。** 副本数会被改回。让 HPA 管理副本。
- **maxReplicas 没有限制。** 错误指标可能导致大规模扩容。明确设置上限。
- **没有设置稳定窗口。** 频繁振荡会反复创建 Pod。设置缩容稳定时间。

## 考试重点

- 为 Deployment 创建基于指标目标的 HPA。
- 配置 requests 和 metrics server，支持使用率计算。
- 用最小和最大副本数限制扩缩范围。
- 在负载下验证扩容和缩容行为。

## 小结

- 处理活动流量高峰前，先读取当前集群状态，再做变更。
- **HPA 根据指标调整 Deployment 副本数：** HorizontalPodAutoscaler 引用扩缩目标（通常是 Deployment）并指定指标。
- **指标依赖 requests 和 metrics server：** CPU 使用率百分比按 Pod CPU request 计算，缺少 request 会导致计算错误。
- **扩缩行为包括稳定窗口：** 缩容稳定窗口会在负载下降后延迟缩小副本数，减少振荡。
- **自动扩缩边界保护集群和成本：** maxReplicas 可以限制异常指标导致的扩容范围。
- 使用 describe 输出和就绪数量证明控制器可见的状态，不要只凭 apply 成功判断完成。
