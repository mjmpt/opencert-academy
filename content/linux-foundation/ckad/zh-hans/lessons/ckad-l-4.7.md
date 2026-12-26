---
id: ckad-l-4.7
exam: ckad
exam_version: CKAD curriculum v1.37; exam environment Kubernetes v1.37
objective_ids:
- ckad-4.7
lang: zh-hans
title: 将 ServiceAccount 用作工作负载身份
summary: 将 ServiceAccount 用作工作负载身份。
origin: ai-draft
sources:
- url: https://kubernetes.io/docs/concepts/security/service-accounts/
  title: Service Accounts (Kubernetes)
  checked: '2026-12-12'
  expect:
  - A service account is a type of non-human account
  - Each service account is bound to a Kubernetes namespace
- url: https://kubernetes.io/docs/tasks/configure-pod-container/configure-service-account/
  title: Configure Service Accounts for Pods (Kubernetes)
  checked: '2026-12-12'
  expect:
  - serviceAccountName
  - automountServiceAccountToken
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
定时报表任务只需读取 `reports` 命名空间中的 ConfigMap。Pod 已使用专用 ServiceAccount，但 API 请求仍返回 403。变更单要求以最小权限修正授权，并提供确认身份和范围的证据。
:::

## 工作负载身份与 API 访问

调用 Kubernetes API 的 Pod 需要经过身份验证的身份。ServiceAccount 是一种命名空间范围的 API 对象，可为工作负载进程提供该身份。它本身不会授予列出、读取、创建或修改对象的权限。授权由单独的机制决定，通常由 RBAC 授权器使用 Role、ClusterRole 和绑定来完成。将这些步骤分开可以更轻松地诊断问题：请求可能是因为没有提供可用凭据而失败，也可能是因为所提供的身份缺少对指定资源执行指定操作的权限。

每个命名空间都有一个名为 `default` 的 ServiceAccount。未设置 `spec.serviceAccountName` 的 Pod 会使用该账户。Kubernetes 自动提供默认账户，并不意味着它适合作为所有应用共享的身份。当工作负载需要 API 访问、需要单独审核其访问权限，或运维人员希望在 Pod 规范中明确指定账户时，应为该工作负载创建专用账户。ServiceAccount 名称只在各自的命名空间内唯一，因此 `tools` 中的 `catalog-reader` 与 `staging` 中的同名账户是不同的主体。

Pod 字段 `serviceAccountName` 位于 Pod spec 层级。它不是容器级字段，也不接受带命名空间限定的值。该账户必须存在于 Pod 所在的命名空间。Deployment 会在其 Pod 模板中保存此选择；更改现有 Deployment 模板会触发 Pod 替换。运行中的 Pod 不能直接原地切换 ServiceAccount。滚动更新后，请检查控制器模板和新 Pod，尤其是在多个命名空间中存在同名账户时。

## 身份验证与授权并不相同

启用令牌自动挂载时，Kubernetes 会向 Pod 提供投射的凭据。现代集群通常使用短时有效、会轮换的投射令牌，而不是永久性令牌 Secret。客户端库可以使用挂载的凭据向 API server 进行身份验证。令牌用于标识 ServiceAccount。随后，RBAC 会根据经过身份验证的用户名评估适用的绑定，用户名通常采用 `system:serviceaccount:<namespace>:<name>` 的形式。

如果应用不需要 Kubernetes API 凭据，可在 Pod 上设置 `automountServiceAccountToken: false`。也可以在 ServiceAccount 上设置此项。对于该 Pod，Pod 级的值优先。禁用自动挂载可以减少凭据暴露，但不会移除账户的权限，也不能阻止所有其他可能的凭据传递方式。反过来，启用自动挂载只会提供凭据，不会授予授权。即使有凭据，应用在 RBAC 拒绝请求时仍可能收到 `Forbidden`。

RBAC 规则会匹配 API 组、资源和操作动词。例如，在核心 API 组中读取 ConfigMap，需要根据具体情况授予 `get`、`list` 或 `watch`；读取指定名称的对象通常只需 `get`。Role 的作用范围是命名空间。在某个命名空间中的 RoleBinding 可以引用该命名空间内的 Role，也可以引用 ClusterRole，但该绑定只会在绑定所在的命名空间内授予权限。ClusterRoleBinding 会在整个集群范围内授予所引用 ClusterRole 的权限。应根据任务要求选择作用范围，而不是为了方便而使用现有的宽泛角色。

## 为 catalog worker 配置最小权限

假设 `catalog` 命名空间中的一个 worker 需要读取名为 `index-settings` 的配置对象。它不需要发现所有 ConfigMap、检查 Secret 或写入资源。以下对象只授予它在该命名空间中对 ConfigMap 执行 `get` 的权限。工作负载引用其专用身份；由于进程会调用 API，因此明确启用了令牌挂载。

```yaml
apiVersion: v1
kind: ServiceAccount
metadata:
  name: catalog-reader
  namespace: catalog
---
apiVersion: rbac.authorization.k8s.io/v1
kind: Role
metadata:
  name: read-index-settings
  namespace: catalog
rules:
- apiGroups: [""]
  resources: ["configmaps"]
  resourceNames: ["index-settings"]
  verbs: ["get"]
---
apiVersion: rbac.authorization.k8s.io/v1
kind: RoleBinding
metadata:
  name: catalog-reader-settings
  namespace: catalog
subjects:
- kind: ServiceAccount
  name: catalog-reader
  namespace: catalog
roleRef:
  apiGroup: rbac.authorization.k8s.io
  kind: Role
  name: read-index-settings
---
apiVersion: apps/v1
kind: Deployment
metadata:
  name: catalog-worker
  namespace: catalog
spec:
  replicas: 1
  selector:
    matchLabels:
      app: catalog-worker
  template:
    metadata:
      labels:
        app: catalog-worker
    spec:
      serviceAccountName: catalog-reader
      automountServiceAccountToken: true
      containers:
      - name: worker
        image: registry.example.invalid/catalog-worker:v1
```

示例中的镜像主机名仅用于说明；部署前必须替换为组织实际使用的镜像引用。`resourceNames` 会将 `get` 权限限定到指定对象名称；它通常不适用于 `list` 或 `watch`，因为这类请求不会以相同方式指定单个对象。如果 worker 后续需要监视所有 ConfigMap，这就属于另一项权限需求。应有意更新规则，并记录为何需要扩大对象发现范围。

## 验证整个链路，而不只是 YAML

从实际命名空间和控制器开始检查。`kubectl get deployment catalog-worker -n catalog -o yaml` 会显示预期的 Pod 模板。`kubectl get serviceaccount catalog-reader -n catalog` 可确认该主体存在。检查 RoleBinding 及其 `roleRef`；即使 Role 编写正确，如果没有绑定，也不会授予任何人访问权限。同样，若绑定指向错误的 ServiceAccount 名称或命名空间，也无法授权工作负载身份。

使用准确的主体和操作查询授权状态。例如，`kubectl auth can-i get configmap/index-settings -n catalog --as=system:serviceaccount:catalog:catalog-reader` 会检查该名称。还应查询同一身份是否能读取其他 ConfigMap 或 Secret；根据此规则，这些操作应被拒绝。发起模拟查询的测试账户本身必须获准模拟该 ServiceAccount。模拟身份检查失败，并不能证明 worker 的 RBAC 配置有误。

应用 Deployment 更改后，等待滚动更新完成并检查新创建的 Pod。确认 `spec.serviceAccountName`、命名空间和令牌投射行为。如果应用报告身份验证错误，请检查是否挂载了凭据，以及客户端是否使用集群内配置。如果应用报告授权被拒绝，请检查主体、操作动词、API 组、资源、命名空间和绑定。事件和应用日志有助于区分这些情况。`kubectl apply` 报告成功，只能确认对象已被接受，不能证明进程调用 API 时会成功。

## 比较身份和作用范围选项

| 机制 | 产生的作用范围 | 适用场景 |
|---|---|---|
| `default` ServiceAccount | 一个命名空间内由未指定账户的 Pod 共用的身份 | 不需要独立身份的简单工作负载 |
| 专用 ServiceAccount | 命名空间内属于某个命名工作负载的主体 | 需要单独审计记录或单独管理权限 |
| Role 的 RoleBinding | 在绑定所在命名空间内授予该 Role 的权限 | 访问一个命名空间内的命名空间级资源 |
| ClusterRole 的 RoleBinding | ClusterRole 规则仅限于绑定所在命名空间 | 重用规则集，但不授予集群范围的访问权限 |
| ClusterRoleBinding | 在集群范围内授予 ClusterRole 权限 | 文档说明其功能需要广泛作用范围的控制器 |
| 禁用令牌自动挂载 | 不自动提供投射的 API 凭据 | 应用无需向 Kubernetes API 进行身份验证 |

:::warning 常见问题
- **把 ServiceAccount 当作权限授予机制。** 它用于标识调用方；RBAC 授权由绑定提供。
- **绑定人类运维人员，而不是 Pod 身份。** 主体必须指定工作负载所在命名空间中的 ServiceAccount。
- **在单个命名空间场景中使用 ClusterRoleBinding。** RoleBinding 可以绑定 ClusterRole，同时保留命名空间作用范围。
- **因为一次 `get` 失败就添加 `list`。** 扩大操作动词权限前，先检查准确的 API 请求和对象名称。
- **程序仍在调用 API 时禁用令牌投射。** 关闭自动挂载前，先确认应用已不再需要该凭据。
- **更改身份后只检查 Deployment。** 还要验证替换后的 Pod，因为现有 Pod 会保留原始规范。
:::

:::exam-lens 考试重点
- 在 Pod 规范中找到 `serviceAccountName` 并确定其命名空间。
- 区分基于令牌的身份验证与 RBAC 授权。
- 根据所需作用范围选择 RoleBinding 或 ClusterRoleBinding。
- 一起检查规则的 API 组、资源、操作动词和可选资源名称。
- 使用以 ServiceAccount 为主体的 `kubectl auth can-i` 测试具体操作。
:::

## 总结

- ServiceAccount 为工作负载提供命名空间范围的身份。
- RBAC 规则和绑定决定经过身份验证的身份可以执行哪些操作。
- Pod 级令牌自动挂载设置控制是否自动投射凭据。
- RoleBinding 可以在单个命名空间内授予 ClusterRole 权限。
- 验证工作负载模板、绑定主体和准确的授权请求。

:::predict report-export Pod 从 Kubernetes API 收到 HTTP 403。Pod spec 指定了 `report-reader`，并且 `reports` 命名空间中存在 RoleBinding。哪些证据可以区分身份错误和权限规则不完整？

检查运行中 Pod 的命名空间和 ServiceAccount，再检查 RoleBinding 的 subject 和 Role 规则。使用 `kubectl auth can-i` 以 `system:serviceaccount:reports:report-reader` 身份测试确切请求。如果身份匹配但仍被拒绝，问题指向规则中的资源、API group、verb 或命名空间范围。
:::
