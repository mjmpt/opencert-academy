---
id: cka-l-1.6b
exam: cka
lang: zh-hans
title: "Operator：协调自定义资源的 controller"
summary: "安装和配置 operator，并理解 controller 如何将自定义资源协调到集群状态。"
---

## 场景

数据库 operator 提供自助 PostgreSQL 实例：只需声明 Postgres 自定义资源，operator 就会配置存储、deployment、service 和备份。管理员安装 operator 包，创建实例，并观察子对象出现。Operator 是基于 CRD 实现自动化的常见模式，配置 operator 也是 CKA 明确列出的能力目标。

## 需要了解的内容

### Operator 通过 controller 编码运维知识

Operator 是监视自定义资源并协调子对象以达到期望状态的 controller。它把运行手册逻辑写入自动化，例如先创建 PVC、安排启动顺序、处理升级和轮换凭证。Kubernetes 文档中的 operator pattern 正是这种应用专属自动化控制循环。使用 controller-runtime 构建的 controller 采用相似的协调模式：获取实例、比较实际状态、采取操作，然后重新排队。自定义资源的 status 字段会向用户报告进度和错误。理解 reconcile 循环，比记住某个厂商 operator 的实现更有助于排障。

Reconcile 循环是适用于各种 operator 的通用知识。

### 安装会部署 CRD、RBAC 和 Deployment

Operator 软件包会安装 CustomResourceDefinition、具有管理资源所需 RBAC 规则的 service account，以及 controller Deployment。常见的安装方式包括 Helm chart 和 OLM subscription。管理时应验证 CRD 已注册、operator Pod Ready，并且 RBAC 足以创建子对象。场景中用 Helm 安装 PostgreSQL operator，确认 postgres kind 已出现，然后在 staging 创建首个实例。若 RBAC 不足，实例可能一直未协调，operator 日志会出现 forbidden 错误。实例卡住时，应先查看 operator 日志。

Operator 日志中的 forbidden 错误指向 RBAC，而不是实例定义。

### 自定义资源声明应用的期望状态

用户可以 apply 一个自定义资源实例，指定数据库版本、存储大小、副本数和备份策略。Operator 会将声明转换为 Pod、Service、PVC、Secret 和 NetworkPolicy。Status condition 会显示 Ready、Progressing 或 Degraded 等状态。修改实例 spec 会驱动扩容或版本升级等协调过程。删除实例时，finalizer 会有序清理子对象。复杂工作负载常使用 operator，因为一个对象即可管理人们原本需要手动编写脚本实现的生命周期。

一个自定义资源声明可以管理整个应用生命周期。

### 沿着 reconcile 循环排查 operator

实例卡住表示协调循环未能收敛。按顺序检查 operator Pod 日志、实例事件、子对象状态和 RBAC 错误。对自定义资源运行 kubectl describe 可查看 controller 事件。Status 中提及的子对象能指出协调停止的位置。场景中实例引用了不存在的 storage class，管理员修正 spec 后观察协调完成。理解 operator 就是把 Kubernetes controller 的排障方法递归应用到应用层，因此课程将其归在集群架构中。

按获取、比较、执行、重新排队的顺序诊断。卡住的步骤通常能指出故障。

验证时要用第二条命令读取集群当前状态，而不是只记得刚刚执行了什么 apply。检查自助数据库 operator 后，用 kubectl get 和 kubectl describe 检查对象，再查看任务要求的字段，例如 image、replicas、ready 数量、endpoint、binding 或 condition。要观察 rollout 和 readiness 是否收敛，不要把 API 接受请求当作集群已完成变更。控制器会异步协调，考试环境也会等待资源达到就绪状态。还要检查相邻对象：selector 错误的 Service、绑定到错误 PV 的 PVC、或选择错 Pod 的 NetworkPolicy，都可能成功 apply，却无法实现预期行为。将带时间戳的 kubectl 输出记录在工单中。性能考试中，控制器可见的状态才是有效证据，修复后的实际行为才是评分依据。

把自助数据库 operator 视为收敛过程，而不是单条命令。API server 接受清单只是开始。控制器、kubelet 和云集成组件都要完成协调，期望状态才会成为可观察行为。按对象类型构建第二来源验证：Deployment 查看 ReplicaSet 数量和 rollout 状态；Service 检查 DNS 响应和 EndpointSlice，不要只看 Service YAML；存储声明检查 Bound 状态，并确认 Pod 能成功挂载；Node 检查 condition 是否恢复为 Ready，以及 kubelet 日志是否不再出现原故障。如果来源之间的结果不一致，应以控制器可见的运行时状态为准，并在产生错误状态的配置源处修复。把命令输出和时间写入工单，让同事不依赖你的口头说明也能复现检查，再宣布完成。这样可以避免误把偶然成功的 apply 当作可靠操作。在限时考试中，先做最快的只读验证，再观察较慢的收敛过程。即使时间不够，也能先保存已取得的证据。

## 实际操作

安装数据库 operator，并将示例实例协调至 Ready。

1. 安装 operator chart，并验证 CRD 和 controller Pod。
2. 创建示例 Postgres 实例，设置存储和副本。
3. 观察子对象生成，并等待实例 status 达到 Ready。
4. 故意设置错误的 spec 字段，然后查看 operator 日志和事件。
5. 修正 spec，确认协调完成，且没有不必要地重建对象。

```bash
helm install pg-operator community-charts/postgresql-operator -n operators
kubectl api-resources | grep -i postgres
kubectl apply -f postgres-instance.yaml
kubectl get postgresql -n databases
kubectl describe postgresql sample-db -n databases
kubectl logs -n operators deploy/pg-operator --tail=50
```

先检查 API 注册，再创建实例。实例会驱动子对象进入协调流程，status 会报告进度。Spec 字段错误会使协调无法完成，describe 输出会显示 controller 事件。Operator 日志则直接提供 reconcile 错误信息，形成完整的排查链路。

| 层级 | 对象 | 验证方式 |
|---|---|---|
| API | CustomResourceDefinition | kubectl api-resources 列出 kind |
| Controller | Operator Deployment | Pod Ready，日志无错误 |
| 实例 | 自定义资源对象 | Status condition 持续推进 |
| 子对象 | Pod、PVC、Service | 全部由 controller 创建 |

## 常见错误

- **把 RBAC 故障归咎于实例。** Operator 日志会先指出 forbidden 操作。检查权限。
- **期待立即收敛。** Reconcile 循环需要多次执行。观察 status condition 直到稳定。
- **直接编辑子对象。** 下一次协调可能覆盖手动修改。修改自定义资源 spec。
- **为删除实例而删除 CRD。** 实例会随定义一起消失。删除实例并尊重 finalizer。
- **删除时忽略 finalizer。** Finalizer 会执行清理逻辑。强制处理前检查事件。

## 考试重点

- 安装包含 CRD、RBAC 和 controller 的 operator。
- 创建自定义资源并观察协调过程。
- 从 operator 日志和实例事件中查找故障。
- 通过实例 spec 驱动变更，不要直接编辑子对象。

## 小结

- 安装自助数据库 operator 前，先读取当前集群状态，再做变更。
- **Operator 通过 controller 编码运维知识：** Operator 监视自定义资源并协调子对象达到期望状态，同时执行创建 PVC、安排启动、升级和凭证轮换等运行手册逻辑。
- **安装会部署 CRD、RBAC 和 Deployment：** Operator 包通常会安装 CRD、管理资源所需的 RBAC 和 controller Deployment。
- **自定义资源声明应用的期望状态：** 用户在自定义资源实例中指定数据库版本、存储大小、副本数和备份策略。
- **沿着 reconcile 循环排查 operator：** 实例卡住时，按顺序检查 operator 日志、实例事件、子对象和 RBAC 错误。
- 使用 describe 输出和就绪数量证明控制器可见的状态，不要只凭 apply 成功判断完成。
