---
id: cka-l-1.6
exam: cka
lang: zh-hans
title: "CustomResourceDefinition：扩展 API"
summary: "通过 CustomResourceDefinition 声明自定义资源，并理解 schema 验证和版本。"
---

## 场景

平台团队需要一个 Application 对象，用一份声明描述完整技术栈，包括 deployment、service、configmap 和扩缩容规则。Kubernetes 核心没有 Application 这种 kind，因此团队定义 CustomResourceDefinition，创建其实例，再由 controller 负责处理。CRD 以声明方式扩展 API，也是 CKA 明确列出的能力目标。

## 需要了解的内容

### CRD 向 API server 注册新 kind

CustomResourceDefinition 声明 API group、kind、复数名称、范围（Namespaced 或 Cluster）和版本。应用 CRD 后，API server 就会接受该 kind 的对象，可以列出、watch，并像内置资源一样存入 etcd。kubectl 也能直接使用，例如 kubectl get applications。CRD 定义 schema 契约，实例承载数据。单独安装 CRD 不会产生行为，必须有组件处理实例，通常是 operator controller。这就是 CRD 会与 operator 一起出现在平台组件中的原因。

CRD 负责注册 API。实际行为来自读取实例的 controller。

### 使用版本和 schema 保证实例有效

每个 CRD 会列出已提供服务的版本、一个存储版本，并可为每个版本配置 OpenAPIV3 schema 验证，规定必填字段、类型、枚举值和数值范围。结构化 schema 会在 apply 阶段拒绝格式错误的实例。升级期间可同时提供多个版本；对于结构化 schema，API server 会处理版本转换。场景团队先在 staging 用 v1alpha1 测试 Application，待验证规则稳定后，再将 v1beta1 设为存储版本。严格的 schema 可防止 controller 收到无法安全协调的无效实例。

在 API 边界验证 schema，可以保护下游 controller。

### Scope 决定实例所在范围

Namespaced CRD 会在命名空间中创建对象，并遵循团队预期的 RBAC 和配额行为。Cluster 范围的 CRD 则创建集群级对象，适用于平台资源。选择 scope 是带有安全影响的 API 设计决定。大多数应用级 CRD 都是 Namespaced。描述集群或 storage class 的平台 CRD 通常是 Cluster 范围。考试可能要求根据给定的 group、version、kind 和 scope 创建 CRD，再创建实例并用 kubectl get 验证。YAML 字段必须准确。

应用对象通常使用 Namespaced，平台对象可使用 Cluster 范围。

### 生命周期包含应用、验证、版本管理和退役

CRD 和其他清单一样使用 kubectl apply 安装。删除 CRD 会同时删除它的全部实例，因此在生产环境中必须谨慎。Operator 项目可使用 controller-gen 和 kubebuilder 从 Go 类型生成 CRD，但 CKA 考生应能正确手写小型 CRD。场景中的团队谨慎管理 Application 版本，并先在 staging 演练删除。理解 CRD 也有助于理解 operator 安装流程，因为 operator 通常将 CRD、RBAC 和 controller deployment 一并打包。

删除 CRD 会删除所有实例。应先在 staging 演练退役。

验证时要用第二条命令读取集群当前状态，而不是只记得刚刚执行了什么 apply。创建 Application 平台对象后，用 kubectl get 和 kubectl describe 检查对象，再查看任务要求的字段，例如 image、replicas、ready 数量、endpoint、binding 或 condition。要观察 rollout 和 readiness 是否收敛，不要把 API 接受请求当作集群已完成变更。控制器会异步协调，考试环境也会等待资源达到就绪状态。还要检查相邻对象：selector 错误的 Service、绑定到错误 PV 的 PVC、或选择错 Pod 的 NetworkPolicy，都可能成功 apply，却无法实现预期行为。将带时间戳的 kubectl 输出记录在工单中。性能考试中，控制器可见的状态才是有效证据，修复后的实际行为才是评分依据。

把 Application 平台对象视为收敛过程，而不是单条命令。API server 接受清单只是开始。控制器、kubelet 和云集成组件都要完成协调，期望状态才会成为可观察行为。按对象类型构建第二来源验证：Deployment 查看 ReplicaSet 数量和 rollout 状态；Service 检查 DNS 响应和 EndpointSlice，不要只看 Service YAML；存储声明检查 Bound 状态，并确认 Pod 能成功挂载；Node 检查 condition 是否恢复为 Ready，以及 kubelet 日志是否不再出现原故障。如果来源之间的结果不一致，应以控制器可见的运行时状态为准，并在产生错误状态的配置源处修复。把命令输出和时间写入工单，让同事不依赖你的口头说明也能复现检查，再宣布完成。这样可以避免误把偶然成功的 apply 当作可靠操作。在限时考试中，先做最快的只读验证，再观察较慢的收敛过程。即使时间不够，也能先保存已取得的证据。

## 实际操作

定义 Application CRD，创建实例并验证 schema 行为。

1. 编写 group 为指定值、Namespaced scope、版本为 v1beta1 的 CRD。
2. 添加 OpenAPIV3 schema，要求必须提供 image 和 replicas 字段。
3. 应用 CRD，并确认 kubectl api-resources 已列出该 kind。
4. 创建有效和无效实例，观察 schema 如何拒绝无效内容。
5. 使用 kubectl get 和 describe 验证实例字段。

```yaml
apiVersion: apiextensions.k8s.io/v1
kind: CustomResourceDefinition
metadata:
  name: applications.platform.example.com
spec:
  group: platform.example.com
  scope: Namespaced
  names:
    kind: Application
    plural: applications
  versions:
  - name: v1beta1
    served: true
    storage: true
    schema:
      openAPIV3Schema:
        type: object
        required: [spec]
        properties:
          spec:
            type: object
            required: [image, replicas]
            properties:
              image: {type: string}
              replicas: {type: integer, minimum: 1}
```

这个 CRD 注册了 group platform.example.com、Namespaced scope 和一个服务版本，该版本同时用于存储。Schema 要求 spec.image 和 spec.replicas 在 apply 时提供。应用定义后，Application 会成为 kubectl 可直接操作的资源。无效实例会立即验证失败，从而保护之后负责协调它们的 controller。

| 字段 | 含义 | 考试易错点 |
|---|---|---|
| group | API group 前缀 | 必须符合复数名称后缀约定 |
| scope | Namespaced 或 Cluster | 错误范围会导致实例位置不符 |
| versions[].storage | 实际存储数据的版本 | 每个 CRD 只能有一个存储版本 |
| schema | 实例验证规则 | apply 时会拒绝缺失字段 |

## 常见错误

- **以为 CRD 本身会产生行为。** 行为由 controller 实现。CRD 只注册类型。
- **随意删除 CRD。** 删除定义会删除全部实例。先备份实例。
- **配置多个存储版本。** 只能有一个版本存储数据。其他版本负责转换。
- **跳过 schema 验证。** 无效实例会使 controller 无法处理。在 API 边界验证。
- **选错 scope。** 将应用资源设为集群范围会使 RBAC 设计混乱。慎重选择。

## 考试重点

- 声明 CRD 的 group、kind、scope 和版本。
- 使用 OpenAPIV3 结构化 schema 验证实例。
- 创建并检查自定义资源实例。
- 安全规划 CRD 版本管理和退役。

## 小结

- 创建 Application 平台对象前，先读取当前集群状态，再做变更。
- **CRD 向 API server 注册新 kind：** CustomResourceDefinition 声明 group、kind、复数名称、Namespaced 或 Cluster 范围及版本。
- **使用版本和 schema 保证实例有效：** CRD 可声明服务版本、唯一存储版本，以及字段类型、枚举和数值范围等 OpenAPIV3 验证规则。
- **Scope 决定实例所在范围：** Namespaced CRD 会在命名空间中创建对象，并遵循 RBAC 和配额规则。
- **生命周期包含应用、验证、版本管理和退役：** CRD 和其他清单一样使用 kubectl apply 安装。
- 使用 describe 输出和就绪数量证明控制器可见的状态，不要只凭 apply 成功判断完成。
