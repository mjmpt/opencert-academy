---
id: ckad-l-4.2
exam: ckad
exam_version: CKAD curriculum v1.37; exam environment Kubernetes v1.37
objective_ids:
- ckad-4.2
lang: zh-hans
title: 通过访问控制追踪 API 请求
summary: 通过访问控制追踪 API 请求。按照以可观察的 Kubernetes 状态为依据的可重复工作流程进行排查。
origin: ai-draft
sources:
- url: https://kubernetes.io/docs/concepts/security/controlling-access/
  title: Controlling Access to the Kubernetes API
  checked: 2026-12-12
  expect:
  - human users and Kubernetes service accounts
- url: https://kubernetes.io/docs/reference/access-authn-authz/authentication/
  title: Authenticating (Kubernetes)
  checked: 2026-12-12
  expect:
  - All Kubernetes clusters have two categories of users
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
交付流水线可以列出 `staging` 中的 Deployment，但在引入新的 ServiceAccount 后无法更新其中一个。队友建议将 `cluster-admin` 绑定到流水线身份，以便解除发布阻塞。安全审查人员要求采用范围更小的修复方案，并说明身份验证、授权和准入控制分别在哪个环节发挥作用。工程师必须识别请求身份，并且只授予所需的命名空间权限。
:::

## 需要了解的内容

### 身份验证用于识别调用方

Kubernetes API 请求首先需要一个身份。身份验证用于确认发起请求的人员或对象。人类用户通常通过外部身份机制表示，而工作负载使用 ServiceAccount。客户端会提供证书、Bearer Token 或外部身份验证器的凭据等身份凭证。API Server 会验证凭据，并将请求关联到用户名和组。

身份验证不会授予执行操作的权限。即使身份有效，如果授权拒绝了相应的动词、资源、命名空间或子资源，请求仍可能收到 `Forbidden`。凭据缺失或无效通常会导致身份验证失败。在编辑 RBAC 之前，请查看完整响应，并确认客户端正在使用哪个 kubeconfig context 和身份。如果流水线提供的是另一个 ServiceAccount 的凭据，那么即使 RoleBinding 写得正确，也无济于事。

### 授权决定该身份是否可以执行操作

授权会根据经过身份验证的身份以及请求的操作和对象进行评估。Kubernetes 支持多种授权模式，RBAC 是一种常见的策略机制。Role 定义一个命名空间内的权限。RoleBinding 会将 Role 或 ClusterRole 授予该命名空间中的主体。ClusterRole 定义可重复使用的权限，而 ClusterRoleBinding 会在整个集群范围内授予这些权限。绑定的主体可以是用户、组或 ServiceAccount。

RBAC 权限采用累加方式。规则会指定 API 组、资源、动词，有时还会指定资源名称。绑定到 ClusterRole 的 RoleBinding 仍会将授权范围限制在 RoleBinding 所属的命名空间内。ClusterRoleBinding 则适用于整个集群。除非任务明确要求，否则应避免使用通配符动词或资源。条件允许时，使用 `kubectl auth can-i` 并指定预期身份，测试具体操作。这项检查可以作为有用的证据，但不能代替对绑定和命名空间的检查。

### 准入控制在授权之后评估请求

准入控制会在身份验证和授权之后、对象持久化之前拦截 API 请求。准入控制器可以验证、拒绝或修改请求。因此，请求即使已通过身份验证和授权，仍可能被准入策略拒绝。例如，策略可能要求设置资源限制，或禁止使用不允许的镜像仓库。准入控制不能代替身份验证或 RBAC，它决定当前形式的请求是否可以被接受。

按此顺序检查有助于判断故障类型。身份验证错误通常指向凭据或身份映射问题。`Forbidden` 响应通常指向授权问题，但仍应查看服务器返回的具体响应。策略拒绝可能会包含说明验证约束的消息。应检查对象和服务器响应，而不是遇到任何故障都通过增加权限来处理。

### ServiceAccount 将工作负载与 API 身份关联起来

Pod 可以在其命名空间中以 ServiceAccount 的身份运行。ServiceAccount 为 Pod 内进程发出的 API 请求提供身份。如果工作负载需要特定身份，请设置 `spec.serviceAccountName`。默认 ServiceAccount 不适合累积彼此无关的应用权限。应将专用 ServiceAccount 绑定到所需的动词和资源，并且只授予这些权限。

现代集群可以向 Pod 提供投射的 ServiceAccount Token，Token 的处理由 Kubernetes 机制控制。不要将 Token 复制到清单中，也不要假设每个 Pod 都需要访问 API。如果应用不会调用 Kubernetes API，应在适当情况下禁用自动挂载 Token。如果应用会调用 API，应一并核实 ServiceAccount、绑定、命名空间和请求的 API 组。

## 实际操作方式

首先识别流水线上下文和 ServiceAccount。在管理会话中检查相关对象：

```sh
kubectl -n staging get deploy release-runner -o jsonpath='{.spec.template.spec.serviceAccountName}'
kubectl -n staging get role,rolebinding
kubectl get clusterrole,clusterrolebinding
```

假设该 Pod 使用 `release-bot`，并且流水线需要在 `staging` 中读取和更新 Deployment。可以使用命名空间级别的 Role 明确此边界：

```yaml
apiVersion: rbac.authorization.k8s.io/v1
kind: Role
metadata:
  name: deployment-releaser
  namespace: staging
rules:
  - apiGroups: ["apps"]
    resources: ["deployments"]
    verbs: ["get", "list", "watch", "patch", "update"]
```

只将该 Role 绑定到此 ServiceAccount：

```yaml
apiVersion: rbac.authorization.k8s.io/v1
kind: RoleBinding
metadata:
  name: release-bot-deployments
  namespace: staging
subjects:
  - kind: ServiceAccount
    name: release-bot
    namespace: staging
roleRef:
  apiGroup: rbac.authorization.k8s.io
  kind: Role
  name: deployment-releaser
```

通过已批准的变更流程应用后，测试一项需要允许的操作，以及一项应继续拒绝的操作：

```sh
kubectl auth can-i patch deployments.apps -n staging --as=system:serviceaccount:staging:release-bot
kubectl auth can-i delete secrets -n staging --as=system:serviceaccount:staging:release-bot
kubectl -n staging describe rolebinding release-bot-deployments
```

执行模拟身份检查的操作员必须具有模拟身份权限。如果 patch 检查成功，但实际流水线仍然失败，请确认流水线使用的是同一个集群、命名空间和 ServiceAccount。如果 API 在授权之后报告策略拒绝，应调查准入消息和对象字段，而不是扩大 RBAC 权限范围。

| 阶段 | 要回答的问题 | 常见故障线索 |
|---|---|---|
| 身份验证 | 谁在发出此请求？ | 凭据无效或缺失 |
| 授权 | 此身份是否可以在此处执行此操作？ | `Forbidden`，动词或资源被拒绝 |
| 准入控制 | 此对象以当前形式是否可以被接受？ | 策略验证结果或修改结果 |
| 持久化和调谐 | 对象是否已存储，控制器是否已采取操作？ | 对象不存在、状态为 pending，或之后出现控制器错误 |

排查访问失败时，应先记录 API server、context、namespace、verb、resource 和已认证的 username，再修改 binding。`kubectl auth can-i` 会针对特定请求询问 authorization layer，但结果取决于检查所用的身份和 context。检查通过并不能证明 controller 或 admission policy 会接受该对象。反过来，admission 拒绝也不表示调用方需要更多 RBAC 权限。可用时，应查看 server 响应消息和审计信息，以确定请求在哪个阶段被拒绝。保留一项允许的操作测试，以及一项仍应被拒绝的操作测试。这样可以让最小权限变更便于审核，并发现意外扩大访问范围的情况。

:::warning 常见误区
- **为了解决命名空间问题而授予 cluster-admin。** 定义所需范围最小的 Role，并在目标命名空间中进行绑定。
- **未检查身份就修改权限。** 首先确认 kubeconfig context 和 ServiceAccount。
- **将 `Forbidden` 与清单错误混为一谈。** 区分授权拒绝和准入策略拒绝。
- **习惯性地使用 ClusterRoleBinding。** RoleBinding 可以绑定 ClusterRole，同时将授权范围限制在命名空间内。
- **向工作负载的默认 ServiceAccount 授予广泛权限。** 为不同的应用功能使用专用身份。
- **认为 `can-i` 成功就能证明整个工作流正常。** 确认实际客户端身份，并检查准入控制或控制器行为。
:::

:::exam-lens 考试重点
- 按正确的请求顺序排列身份验证、授权和准入控制。
- 命名空间范围选择 Role 和 RoleBinding，集群范围选择集群级绑定。
- 识别 Pod 的 ServiceAccount，并分析其 API 权限。
- 根据响应证据区分 RBAC 拒绝和准入拒绝。
:::

:::predict 工作负载发出的请求遭到 authorization denial，但名称解析成功。应比较哪些信息，以判断拒绝来自身份授权还是网络可达性？
('检查请求所认证的身份以及适用的授权策略决策；DNS 解析成功只能证明名称解析正常。', 'authorization')
:::

## 总结

- 身份验证将凭据映射到身份。
- 授权会根据策略评估该身份请求的操作。
- 准入控制可以在持久化之前验证或修改请求。
- RBAC 授权会累加，因此范围更窄的规则可以减少过度访问。
- 核实客户端身份，并测试允许和拒绝的操作。
