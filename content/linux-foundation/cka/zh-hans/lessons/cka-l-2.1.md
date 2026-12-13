---
id: cka-l-2.1
exam: cka
lang: zh-hans
title: "Deployment 与滚动更新"
summary: "创建 Deployment，理解 ReplicaSet 管理，并以受控可用性执行滚动更新。"
---

## 场景

一次发布更新了 API 镜像，但 Pod 重启速度快于就绪速度，导致服务中断四分钟。管理员将工作负载改为使用滚动更新策略的 Deployment：新的 ReplicaSet 逐步创建 Pod，只有在替代 Pod 确认就绪后，旧 Pod 才会退出。Deployment 是默认的工作负载控制器，滚动更新也是 CKA 的核心术语。

## 需要了解的内容

### Deployment 通过 ReplicaSet 管理期望状态

Deployment 声明副本数、Pod 模板和 selector。Deployment controller 会创建管理匹配 Pod 的 ReplicaSet，并自动替换故障 Pod。ReplicaSet 会持续确保 Pod 数量符合要求。Status 记录已更新副本、可用副本和进度 condition。编辑 Deployment 模板会触发 rollout：使用新模板的 ReplicaSet 开始创建 Pod，旧 ReplicaSet 则缩容。历史记录会保存各次 rollout revision。这种控制器层级让 Deployment 操作采用声明式方式：更改模板，然后由控制器协调实际状态。

Deployment 管理 ReplicaSet，ReplicaSet 管理 Pod。修改模板后，由控制器完成协调。

### 滚动更新策略平衡可用性和速度

RollingUpdate 策略会根据 maxSurge 和 maxUnavailable 同时调整新旧 ReplicaSet 的规模。这两个字段可以使用百分比或绝对数量。默认 maxSurge 为 25%，maxUnavailable 也是 25%，取整方向按规则处理。将 maxUnavailable 设为零可保证 rollout 期间保持可用性，但速度较慢。Recreate 策略会先终止所有旧 Pod，适合新旧版本不能同时运行的工作负载。场景中的 API 使用 maxUnavailable 0 和 maxSurge 1，确保工作时间内每次 rollout 都不会造成停机。

百分比的取整方向不完全相同。要熟悉 surge 和 unavailable 默认值。

### Readiness 决定新 Pod 何时可用

新 Pod 只有通过 readiness probe 并更新 endpoint 后，才计入可用数量。随着新 Pod 就绪，rollout 会逐步调整 ReplicaSet 副本数。`kubectl rollout status` 可监视进度；若无法收敛，则会超时。Progress deadline seconds 可使停滞的 rollout 标记失败，让发布流水线及时发现。排查停滞时，要查看 Deployment condition 和 Pod probe 故障。场景中的中断源于新 Pod 就绪前旧 Pod 已被终止。正确设置策略字段可以防止此类问题。

停滞的 rollout 会指出 probe 故障。强制调整 deadline 前，先查看 condition。

### 扩缩容和模板变更是不同操作

`kubectl scale` 可更改副本数而不修改模板。`kubectl set image` 会更改模板并启动 rollout。编辑 Deployment YAML 可以同时表达两类变更。考试任务可能组合操作：扩到三个副本，更新镜像，设置策略字段，并验证就绪副本。要清楚每项配置属于哪个字段，例如策略位于 spec.strategy，模板位于 spec.template，这样 apply 才不会失败。管理员在每一步后都通过 rollout history 和 status 检查结果，不假设 apply 返回就代表工作完成，因为控制器会异步收敛。

扩缩容、镜像和策略是三种不同字段，作用也不同。分别验证。

验证时要用第二条命令读取集群当前状态，而不是只记得刚刚执行了什么 apply。API 无停机发布后，用 kubectl get 和 kubectl describe 检查对象，再查看任务要求的字段，例如 image、replicas、ready 数量、endpoint、binding 或 condition。要观察 rollout 和 readiness 是否收敛，不要把 API 接受请求当作集群已完成变更。控制器会异步协调，考试环境也会等待资源达到就绪状态。还要检查相邻对象：selector 错误的 Service、绑定到错误 PV 的 PVC、或选择错 Pod 的 NetworkPolicy，都可能成功 apply，却无法实现预期行为。将带时间戳的 kubectl 输出记录在工单中。性能考试中，控制器可见的状态才是有效证据，修复后的实际行为才是评分依据。

把 API 无停机发布视为收敛过程，而不是单条命令。API server 接受清单只是开始。控制器、kubelet 和云集成组件都要完成协调，期望状态才会成为可观察行为。按对象类型构建第二来源验证：Deployment 查看 ReplicaSet 数量和 rollout 状态；Service 检查 DNS 响应和 EndpointSlice，不要只看 Service YAML；存储声明检查 Bound 状态，并确认 Pod 能成功挂载；Node 检查 condition 是否恢复为 Ready，以及 kubelet 日志是否不再出现原故障。如果来源之间的结果不一致，应以控制器可见的运行时状态为准，并在产生错误状态的配置源处修复。把命令输出和时间写入工单，让同事不依赖你的口头说明也能复现检查，再宣布完成。这样可以避免误把偶然成功的 apply 当作可靠操作。在限时考试中，先做最快的只读验证，再观察较慢的收敛过程。即使时间不够，也能先保存已取得的证据。

## 实际操作

将独立 Pod 工作负载转换为支持零停机滚动更新的 Deployment。

1. 创建 Deployment，设置 replicas、selector、模板和滚动策略字段。
2. 应用配置，并观察 ReplicaSet 和 Pod 达到就绪状态。
3. 更新镜像，通过 rollout status 观察 surge 行为。
4. 扩缩 Deployment，并确认 Pod 数量随之改变。
5. 记录 rollout history revision，供发布审计。

```yaml
apiVersion: apps/v1
kind: Deployment
metadata:
  name: api
  labels: {app: api}
spec:
  replicas: 3
  strategy:
    type: RollingUpdate
    rollingUpdate: {maxSurge: 1, maxUnavailable: 0}
  selector:
    matchLabels: {app: api}
  template:
    metadata:
      labels: {app: api}
    spec:
      containers:
      - name: api
        image: registry.example.com/api:v2
        ports: [{containerPort: 8080}]
```

Deployment 声明三个副本，并采用额外增加一个 Pod、始终保持目标可用性的滚动策略。Selector 必须与模板标签匹配，这是控制器要求的不变量。修改模板中的镜像会启动 rollout，readiness 决定旧 Pod 何时终止。Rollout status 和 history 可以证明协调完成并保存 revision。

| 字段 | 控制内容 | 默认行为 |
|---|---|---|
| maxSurge | rollout 期间额外 Pod 数 | 高于目标数量 25% |
| maxUnavailable | 允许不可用的 Pod 数 | 低于目标数量 25% |
| replicas | 目标 Pod 数 | 控制器持续维持该值 |
| strategy.type | RollingUpdate 或 Recreate | 默认 RollingUpdate |

## 常见错误

- **随意设置 maxUnavailable。** Rollout 时可能意外停机。明确指定可用性要求。
- **Selector 和模板标签不匹配。** Deployment 会拒绝配置或留下孤立 Pod。标签必须一致。
- **认为 apply 成功就代表已经收敛。** Rollout 是异步完成的。观察 rollout status。
- **直接编辑 Pod。** 控制器会重新创建模板中的状态。修改 Deployment 模板。
- **忽视进度 deadline。** 停滞的 rollout 可能让流水线长期挂起。尽早检查 condition。

## 考试重点

- 创建 Deployment，并理解其对 ReplicaSet 的管理。
- 有意识地配置滚动更新策略字段。
- 扩缩 Deployment，并通过模板更新镜像。
- 变更后验证 rollout status 和 history。

## 小结

- 执行 API 无停机发布前，先读取当前集群状态，再做变更。
- **Deployment 通过 ReplicaSet 管理期望状态：** Deployment 声明副本数、Pod 模板和 selector。
- **滚动更新策略平衡可用性和速度：** RollingUpdate 会根据 maxSurge 和 maxUnavailable 同时调整新旧 ReplicaSet 的规模，字段可使用百分比或绝对数量。
- **Readiness 决定新 Pod 何时可用：** 新 Pod 通过 readiness probe 且 endpoint 更新后，才会计入可用数量。
- **扩缩容和模板变更是不同操作：** kubectl scale 更改副本数，不会修改模板。
- 使用 describe 输出和就绪数量证明控制器可见的状态，不要只凭 apply 成功判断完成。
