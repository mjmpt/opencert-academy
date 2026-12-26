---
id: cks-l-016
exam: cks
exam_version: CKS Curriculum v1.37; exam environment Kubernetes v1.37
objective_ids:
- cks-2.3
lang: zh-hans
title: 限制 API 权限并验证访问边界
summary: 应用范围精确的 RBAC 绑定，并验证 API 访问权限，不扩大集群权限。
origin: ai-draft
sources:
- url: https://kubernetes.io/docs/reference/access-authn-authz/rbac/
  title: RoleBinding scope
  checked: '2026-12-13'
  expect:
  - A RoleBinding grants permissions within a specific namespace
- url: https://kubernetes.io/docs/reference/access-authn-authz/authorization/
  title: Authorization
  checked: '2026-12-13'
  expect:
  - access is denied by default
  - kubectl provides the auth can-i subcommand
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
一家物流公司将生产、预发布和可观测性工作负载分别放在不同的命名空间中。一次发布期间，支持工程师需要检查预发布环境中的 Pod，但不应读取 Secret、修改 Deployment 或检查其他团队的命名空间。当前绑定授予了宽泛的集群角色，审计已将其标记为需要复查。平台管理员必须收紧访问权限并展示由此形成的边界。
:::

## 需要了解的内容

### Kubernetes 授权会评估完整请求

API 请求包含调用者身份、动词、资源或非资源端点，通常还包含命名空间和对象名称。已配置的授权器会根据策略评估这些属性。如果没有已配置的授权机制允许完整请求，Kubernetes 授权默认拒绝。授权通常不会检查对象内部的任意字段。依赖特定对象内容的策略决策由准入控制器处理。

RBAC 是许多集群使用的标准策略模型。Role 包含在一个命名空间内生效的规则。ClusterRole 可以表示针对集群范围资源的权限，也可以定义可重用的资源权限。RoleBinding 会在一个命名空间内授予其引用角色的权限。它可以引用该命名空间中的 Role，也可以引用 ClusterRole，但命名空间级 RoleBinding 仍会将授权范围限制在其自身的命名空间内。ClusterRoleBinding 会在整个集群范围内授予所引用 ClusterRole 的权限。绑定的范围与角色名称同样重要。

规则用于标识 API 组、资源和动词。核心 API 组用空字符串表示。例如，Pod 使用核心组，而 Deployment 使用 `apps` 组。`get`、`list` 和 `watch` 等动词与 `create`、`update`、`patch` 和 `delete` 不同。只读故障排查角色不应仅仅因为内置角色使用方便，就包含写入动词。通配符可能会悄然涵盖日后新增的资源或操作，因此显式规则更便于审计。

### 仔细理解命名空间范围和资源名称

RoleBinding 可以将 ClusterRole 绑定到某个命名空间。这是一种有用的方式，可以重用通用规则集，同时限制其生效范围。这并不会将集群范围资源变成命名空间级资源。例如，读取 Node 需要集群范围的授权。反过来，如果开发人员只需要查看一个命名空间中的 Pod，就不应仅仅因为角色定义为 ClusterRole 而授予 ClusterRoleBinding。

`resourceNames` 可以将某些权限限制到指定对象，但有其局限。创建顶层对象的请求无法按对象名称加以限制，因为授权时可能还不知道名称。按名称限制的 list 或 watch 请求需要匹配的 `metadata.name` 字段选择器。不要假定添加 `resourceNames` 就能让每个动词都安全或有效。应测试客户端实际发出的请求形式。

ServiceAccount 是工作负载和控制器使用的身份。应分别检查人类用户的角色和工作负载的 ServiceAccount。将访问权限绑定到 default ServiceAccount，可能会扩大命名空间内许多 Pod 所受的影响。工作负载需要 API 访问权限时，优先使用专用 ServiceAccount 和范围精确的绑定，然后验证只有预期的工作负载在使用它。

### 以预期身份验证授权

`kubectl auth can-i` 会询问授权层是否允许指定操作。这是一项有用的定向检查，但无法证明调用者能够访问端点、成功通过身份验证、通过准入检查，或完成对象内容违反策略的操作。应使用与实际客户端相同的上下文和凭据进行检查。只有在管理员获准模拟指定身份时，模拟标志才能帮助其测试该身份；这些标志无法模拟外部身份提供程序的所有行为。

RBAC 还设有防止权限提升的保护措施。创建 Role 或绑定权限强大的 ClusterRole 会受到限制：调用者必须已经拥有所委派的权限，或拥有明确的 `escalate` 或 `bind` 权限。这些保护措施有助于防止拥有对象编辑权限的用户为自己授予更广泛的访问权限，但不能取代审查。拥有特权的管理员仍可能有意创建权限过大的授权，而将宽泛的内置角色广泛绑定仍然有风险。

## 实际操作方式

支持团队需要在 `staging` 中读取 Pod 和 Deployment，但不能拥有写入动词或访问 Secret 的权限。定义一个只包含所需读取权限的可重用 ClusterRole，然后在目标命名空间中绑定它：

```yaml
apiVersion: rbac.authorization.k8s.io/v1
kind: ClusterRole
metadata:
  name: staging-rollout-reader
rules:
- apiGroups: [""]
  resources: ["pods"]
  verbs: ["get", "list", "watch"]
- apiGroups: ["apps"]
  resources: ["deployments"]
  verbs: ["get", "list", "watch"]
---
apiVersion: rbac.authorization.k8s.io/v1
kind: RoleBinding
metadata:
  name: support-staging-reader
  namespace: staging
subjects:
- kind: User
  name: support-engineer@example.invalid
  apiGroup: rbac.authorization.k8s.io
roleRef:
  kind: ClusterRole
  name: staging-rollout-reader
  apiGroup: rbac.authorization.k8s.io
```

示例中的身份字符串仅用于说明。实际集群中，应使用已配置的身份验证器提供的用户名或组。若托管身份提供程序提供稳定的组，绑定到组可以简化新成员接入，但必须在 Kubernetes 之外验证并控制组成员资格。ClusterRole 可供重用；RoleBinding 则会将此授权限制在 `staging`。若要授权另一个命名空间，需要再创建一个绑定，从而明确权限范围。

应用前应审查拟用清单。确认 API 组、资源名称和动词。检查是否存在通配符，以及主体是否与经过身份验证的身份一致。确认绑定是命名空间符合预期的 RoleBinding，而不是 ClusterRoleBinding。通过获准的变更流程应用后，执行正向和负向检查：

```sh
kubectl auth can-i list pods -n staging --as=support-engineer@example.invalid
kubectl auth can-i get deployments.apps -n staging --as=support-engineer@example.invalid
kubectl auth can-i delete pods -n staging --as=support-engineer@example.invalid
kubectl auth can-i get secrets -n staging --as=support-engineer@example.invalid
kubectl auth can-i list pods -n production --as=support-engineer@example.invalid
```

预期的策略设计是前两项检查获准，后两项检查被拒绝。模拟操作需要操作员本人拥有相应授权，它只是一种向 API 授权层询问某个用户名是否有权限的方式。条件允许时，也应使用工程师的真实会话进行测试，因为外部身份验证可能会以不同方式映射身份或组。如果命令被拒绝，应先检查资源拼写、API 组、命名空间、动词和绑定主体是否准确，再考虑扩大权限范围。

| 机制 | 授权范围 | 常见用途 | 审查风险 |
|---|---|---|---|
| Role 与 RoleBinding | 一个命名空间 | 团队专属的工作负载权限 | 可能忽略 RoleBinding 所在的命名空间 |
| ClusterRole 与 RoleBinding | 命名空间级资源的一个命名空间 | 重用范围精确的通用规则集 | 可能误以为 ClusterRole 名称表示集群范围 |
| ClusterRole 与 ClusterRoleBinding | 整个集群 | 集群范围资源或有意授予的全局访问权限 | 对所有命名空间都有广泛影响 |
| `kubectl auth can-i` | 单个待查询的授权操作 | 验证允许和拒绝的情况 | 不会测试身份验证或准入控制 |

将变更记录与请求的任务、角色规则、绑定范围、身份来源，以及正向和负向检查结果一并保存。支持轮值结束后，应重新审查访问权限。如果所需任务发生变化，应记录原因后，仅添加准确所需的动词和资源。这样既能维持范围精确的权限边界，也能为后续操作人员留下可审计的说明。

:::warning 常见陷阱
- **习惯性地用 ClusterRoleBinding 绑定 ClusterRole。** 对命名空间级访问需求，应使用命名空间级 RoleBinding。
- **认为 ClusterRole 总是授予集群范围的访问权限。** 查看绑定类型和命名空间；RoleBinding 可以将其限制在一个命名空间内。
- **为方便而使用资源或动词通配符。** 列出所需的 API 组、资源和操作，避免日后新增的 API 意外扩大访问权限。
- **将 Secret 读取权限加入通用支持角色。** 应单独管理敏感访问权限，仅在任务需要且获得批准时授予。
- **将 `can-i` 当作端到端测试。** 它检查请求的授权情况，但不能证明身份验证成功、网络可达或准入检查通过。
- **按名称限制 list 请求，却不使用字段选择器。** 测试客户端实际发出的请求，并在需要时包含匹配的选择器。
:::

:::exam-lens 考试重点
- 根据资源范围和授权范围选择 Role、ClusterRole、RoleBinding 或 ClusterRoleBinding。
- 按 API 组、资源和动词解读规则，不要依赖规则显示名称。
- 应用最小权限原则，避免为普通工作负载或用户设置通配符规则。
- 以预期身份验证所需访问权限和重要的拒绝操作。
- 理解 `resourceNames` 和仅进行授权检查的局限。
:::

:::predict 一个命名空间级工作负载使用 default ServiceAccount。其 RoleBinding 授予读取 ConfigMap 的权限，但团队表示只有一个 Pod 需要这项权限。应依据哪些证据来决定如何修正？
确认使用方 Pod 及其命名空间，创建或选用专用 ServiceAccount，并仅向它绑定所需的读取规则，然后更新该工作负载。验证目标 Pod 可以成功读取，另一个使用 default 身份的 Pod 则被拒绝。共享的 default 账号会让现有授权被更广泛地使用。
:::

## 总结

- 授权决策取决于身份、请求的操作和目标。
- RoleBinding 会将授权限制在其命名空间内，即使它引用的是 ClusterRole 也是如此。
- ClusterRoleBinding 会在整个集群范围内授予权限。
- 明确指定 API 组、资源和动词更便于审查权限意图。
- `kubectl auth can-i` 检查的是授权问题，不是完整的请求处理流程。
- 验证允许和拒绝的情况，并将证据与访问权限变更一并保存。
