---
id: cka-l-2.2
exam: cka
lang: zh-hans
title: "ConfigMap：为工作负载提供外部配置"
summary: "从字面值和文件创建 ConfigMap，将其作为卷或环境变量挂载，并安全更新使用方。"
---

## 场景

应用设置写在容器镜像中，导致每次调整环境都要重新构建镜像。团队将配置移至 ConfigMap：把 properties 文件挂载到 /etc/app，并将部分键值作为环境变量。更改应用行为只需更新 ConfigMap 并重启 Pod，不必重建镜像。ConfigMap 是 CKA 的明确目标，考试会检查多种使用方式。

## 需要了解的内容

### ConfigMap 保存键值配置

ConfigMap 保存字符串键及其数据，可以是字面值、完整文件，或放在 binaryData 中的二进制类内容。可以使用 kubectl create configmap 的 --from-literal、--from-file 参数，也可以写声明式 YAML 创建。ConfigMap 属于命名空间，Pod 只能使用同一命名空间中的 ConfigMap。大小限制意味着它应保存配置，而非大量数据。场景中，应用将 application.properties 文件和字面值 feature flag 放在同一个 ConfigMap 中。键名会被挂载和环境变量引用，因此应采用清晰稳定的命名方式。

ConfigMap 的键名是接口约定。名称稳定，使用方式才可预测。

### 挂载卷会将键投射为容器文件

卷挂载会把每个键作为文件放到挂载路径下。可使用 item 映射重命名键或只选择部分键。也可在容器启动时将 ConfigMap 键注入环境变量。envFrom 会一次性把全部键导入为环境变量。ConfigMap 变化后，已挂载文件会更新，但应用进程必须重新加载或重启才能看到变更。正在运行的容器不会更新环境变量。管理员将可热重载的设置挂载为文件，将启动时使用的设置作为环境变量，让更新方式符合应用行为。

卷中的文件会更新，环境变量在容器启动时确定。根据重新加载方式选择。

### 更新配置时要考虑 rollout

更改 ConfigMap 不会自动重启 Pod。读取文件的应用必须监视变化或自行重新加载；依赖环境变量的应用则需要重启 Pod。可通过 Deployment rollout restart 或 Pod 模板中的 hash annotation 触发滚动重启。在 GitOps 流程中，模板 annotation 放入配置 checksum，可自动在 ConfigMap 变化时重启。场景中的管理员为 Deployment 添加配置 hash，使 ConfigMap 更新后 Pod 自动滚动替换。考试任务可能要求检查运行中容器里的挂载文件和环境变量值，以验证对不同消费方式的理解。

ConfigMap 变化本身不会重启 Pod。要明确配置 rollout 触发方式。

### Immutability 可保护热配置

ConfigMap 可以设置为 immutable，阻止修改，避免共享该配置的多个 Pod 意外受到热配置变更影响。不可变卷仍会在 Pod 启动时正确挂载文件。取舍是更安全，但更新需要删除并重建 ConfigMap。场景中，staging 的误操作通过共享 ConfigMap 影响了 production，因此团队将相关配置设为 immutable。Immutable 设置和命名空间范围共同限制故障影响面。理解 immutable 字段也是 ConfigMap 目标所要求的知识。

Immutable ConfigMap 会明确拒绝更新，有时这正是需要的保护。

验证时要用第二条命令读取集群当前状态，而不是只记得刚刚执行了什么 apply。无需重建镜像的配置变更后，用 kubectl get 和 kubectl describe 检查对象，再查看任务要求的字段，例如 image、replicas、ready 数量、endpoint、binding 或 condition。要观察 rollout 和 readiness 是否收敛，不要把 API 接受请求当作集群已完成变更。控制器会异步协调，考试环境也会等待资源达到就绪状态。还要检查相邻对象：selector 错误的 Service、绑定到错误 PV 的 PVC、或选择错 Pod 的 NetworkPolicy，都可能成功 apply，却无法实现预期行为。将带时间戳的 kubectl 输出记录在工单中。性能考试中，控制器可见的状态才是有效证据，修复后的实际行为才是评分依据。

把免重建镜像的配置更新视为收敛过程，而不是单条命令。API server 接受清单只是开始。控制器、kubelet 和云集成组件都要完成协调，期望状态才会成为可观察行为。按对象类型构建第二来源验证：Deployment 查看 ReplicaSet 数量和 rollout 状态；Service 检查 DNS 响应和 EndpointSlice，不要只看 Service YAML；存储声明检查 Bound 状态，并确认 Pod 能成功挂载；Node 检查 condition 是否恢复为 Ready，以及 kubelet 日志是否不再出现原故障。如果来源之间的结果不一致，应以控制器可见的运行时状态为准，并在产生错误状态的配置源处修复。把命令输出和时间写入工单，让同事不依赖你的口头说明也能复现检查，再宣布完成。这样可以避免误把偶然成功的 apply 当作可靠操作。在限时考试中，先做最快的只读验证，再观察较慢的收敛过程。即使时间不够，也能先保存已取得的证据。

## 实际操作

将应用配置移入 ConfigMap，并通过卷和环境变量使用。

1. 从 properties 文件和字面值 flag 创建 ConfigMap。
2. 在 Deployment 模板中将 ConfigMap 挂载为卷。
3. 将选定键注入环境变量，供应用启动时使用。
4. 在 Pod 模板中添加配置 checksum，确保变化触发 rollout。
5. 更新 ConfigMap，并验证挂载内容和滚动重启结果。

```yaml
apiVersion: v1
kind: ConfigMap
metadata:
  name: app-config
  namespace: production
data:
  application.properties: |
    server.port=8080
    feature.cache=v2
  LOG_LEVEL: "INFO"
```

ConfigMap 的一个键保存完整 properties 文件，另一个键保存字面值日志级别。文件挂载后，键名会作为文件名，放在指定路径下。环境变量投射会在容器启动时读取 LOG_LEVEL。文件使用方可以立即看到更新后的挂载内容，但环境变量使用方仍需重启，这正是本课要区分的行为。

| 使用方式 | 更新行为 | 适用场景 |
|---|---|---|
| 卷挂载 | 文件原位更新 | 可重新加载的文件配置 |
| env valueFrom | 容器启动时固定 | 启动参数 |
| envFrom | 整组导入后固定 | 简单的批量设置 |
| Immutable ConfigMap | 拒绝更新 | 多个 Pod 共享的热配置 |

## 常见错误

- **期待环境变量自动更新。** 容器启动后环境变量不会变。更新后重启 Pod。
- **把大量数据塞入 ConfigMap。** 大小限制和 etcd 压力会带来问题。只放配置。
- **跨命名空间引用。** ConfigMap 属于命名空间。Pod 只能使用同一命名空间的对象。
- **随意重命名键。** 卷和环境变量引用可能失效。将键名视为 API 约定。
- **更新线上 ConfigMap 却不规划 rollout。** 集群内 Pod 可能读取不同配置。安排好更新步骤。

## 考试重点

- 从字面值和文件创建 ConfigMap。
- 使用 item 选择将 ConfigMap 挂载为卷。
- 将 ConfigMap 值注入环境变量。
- 在配置变化时触发 rollout。

## 小结

- 执行免重建镜像的配置变更前，先读取当前集群状态，再做变更。
- **ConfigMap 保存键值配置：** ConfigMap 保存字符串键及字面值、完整文件，或 binaryData 内容。
- **挂载卷会将键投射为容器文件：** 卷挂载会将每个键作为文件放到挂载路径，也可用 item 映射重命名或筛选。
- **更新配置时要考虑 rollout：** 更改 ConfigMap 不会自动重启 Pod。
- **Immutability 可保护热配置：** Immutable ConfigMap 阻止修改，避免共享该配置的多个 Pod 受到意外变更影响。
- 使用 describe 输出和就绪数量证明控制器可见的状态，不要只凭 apply 成功判断完成。
