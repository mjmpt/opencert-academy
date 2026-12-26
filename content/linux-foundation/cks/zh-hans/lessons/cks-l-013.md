---
id: cks-l-013
exam: cks
exam_version: CKS Curriculum v1.37; exam environment Kubernetes v1.37
objective_ids:
- cks-2.2
lang: zh-hans
title: 停止工作负载继承不必要的默认身份
summary: 审计命名空间默认身份，并防止不调用 Kubernetes API 的 Pod 接收 API 凭据。
origin: ai-draft
sources:
- url: https://kubernetes.io/docs/tasks/configure-pod-container/configure-service-account/
  title: ServiceAccount credential mounting
  checked: '2026-12-13'
  expect:
  - automatically mounted service account credentials
- url: https://kubernetes.io/docs/concepts/security/service-accounts/
  title: Service Accounts (Kubernetes)
  checked: '2026-12-13'
  expect:
  - default API discovery permissions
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
一个医疗分析团队发现，`reports` 命名空间中的多个批处理 Pod 从未调用 Kubernetes API，但每个 Pod 都会收到一个 ServiceAccount 令牌。该命名空间还包含一个通过 API 读取 ConfigMap 的工作负载。安全负责人要求平台团队移除不必要的凭据，同时不影响唯一合法的客户端。
:::

## 需要了解的内容

### 即使没有人请求，也会分配身份

Kubernetes 会在每个命名空间中创建一个名为 `default` 的 ServiceAccount。当 Pod 规范省略 `serviceAccountName` 时，控制平面会为其分配该命名空间的 `default` 身份。这种兼容性行为很有用，但并不意味着每个应用都需要凭据。账户名称用于向 API 服务器标识 Pod。授权是另一个问题，由配置的授权系统决定，通常使用 RBAC。

启用 RBAC 后，默认 ServiceAccount 会获得 Kubernetes 默认的 API 发现权限。这些权限用于 API 发现，不代表可以广泛读取应用数据。集群管理员仍应检查绑定，而不要假设某个身份没有权限，或认为身份名称意味着权限集是安全的。同一命名空间中的 RoleBinding 或 ClusterRoleBinding 都可能向默认身份授予额外访问权限。这些绑定可能影响所有继承该身份的 Pod。

ServiceAccount 令牌是一种持有者凭据。能够读取已挂载令牌的进程可以向 API 服务器出示该令牌，以该身份进行操作。如果进程没有 API 相关任务，该令牌就会带来可避免的凭据暴露途径。如果攻击者在该容器中获得代码执行能力，就可能尝试使用该身份拥有的 API 权限。限制令牌的下发可以减少暴露，而 RBAC 则限制已下发凭据能够执行的操作。这些控制措施针对风险的不同部分。

### 在不需要 API 访问的地方禁用自动挂载

`automountServiceAccountToken` 字段可以设置在 ServiceAccount 上，也可以设置在单个 Pod 上。将其设为 `false`，即可选择退出自动挂载 API 凭据。如果 Pod 和其 ServiceAccount 都指定了该值，则以 Pod 字段为准。在事件响应期间，这种优先级很重要：即使账户级的值为 false，Pod 也可以显式选择重新启用，因此应检查渲染后的 Pod 模板，而不应只检查 ServiceAccount 对象。

对于工作负载不需要 Kubernetes API 访问的命名空间，将该命名空间的默认 ServiceAccount 设置为不自动挂载令牌，可以建立有用的基线。这不是命名空间范围的准入策略。Pod 可以选择其他 ServiceAccount，单个 Pod 规范也可以覆盖账户的自动挂载选择。准入控制或策略引擎可以强制执行更广泛的规则，但其行为取决于集群配置，且不属于清单级控制的范畴。

工作负载需要 API 访问时，应使用专用身份并仅授予所需权限。不要通过向默认账户绑定宽泛角色来解决令牌错误。身份名称应对应应用或功能；除非有充分理由需要跨命名空间访问，否则应将身份保留在工作负载所在的命名空间中，并仅绑定所需的最少动词和资源。检查 RoleBinding 和 ClusterRoleBinding，确认没有意外授权。

### 比较控制措施

| 控制措施 | 更改内容 | 适用场景 | 不会执行的操作 |
|---|---|---|---|
| Pod 级 `automountServiceAccountToken: false` | 停止为该 Pod 自动挂载令牌 | 单个工作负载没有 API 客户端 | 不会阻止显式卷或其他凭据 |
| ServiceAccount 级的 automount false | 为使用该身份的 Pod 设置默认值 | 专用身份不应自动接收凭据 | Pod 级的值可以优先生效 |
| RBAC Role 或 ClusterRole 绑定 | 授权身份执行 API 操作 | 工作负载有明确的 API 任务 | 不会阻止令牌下发 |
| 准入策略 | 可以拒绝或修改不符合要求的 Pod | 集群需要一致的强制执行机制 | 必须单独配置和测试 |

## 实际工作方式

平台工程师首先盘点受影响命名空间中的 ServiceAccount、Pod 和绑定。`kubectl auth can-i` 会针对某个资源检查特定身份和动词；应使用它来验证有效授权，而不是据此推断是否挂载了令牌。Pod 规范及其运行时卷挂载情况可以回答凭据是否下发的问题。

```sh
kubectl get serviceaccounts -n reports
kubectl get pods -n reports -o custom-columns=NAME:.metadata.name,SA:.spec.serviceAccountName,AUTOMOUNT:.spec.automountServiceAccountToken
kubectl get rolebindings,clusterrolebindings -A
kubectl auth can-i get configmaps --as=system:serviceaccount:reports:report-reader -n reports
```

团队将未使用的默认账户设置为选择退出自动挂载，然后为读取 API 的工作进程分配另一个账户。此示例仅展示身份分配和令牌行为；仍需通过 Role 和 RoleBinding 授予该工作进程文档中规定的 API 权限。

```yaml
apiVersion: v1
kind: ServiceAccount
metadata:
  name: default
  namespace: reports
automountServiceAccountToken: false
---
apiVersion: v1
kind: ServiceAccount
metadata:
  name: report-reader
  namespace: reports
---
apiVersion: apps/v1
kind: Deployment
metadata:
  name: archive-exporter
  namespace: reports
spec:
  replicas: 2
  selector:
    matchLabels:
      app: archive-exporter
  template:
    metadata:
      labels:
        app: archive-exporter
    spec:
      serviceAccountName: default
      automountServiceAccountToken: false
      containers:
      - name: exporter
        image: registry.example.invalid/reports/exporter:v2
```

上面的镜像名称仅用于说明，无法拉取。生产环境中，团队使用经过批准的不可变镜像引用。读取 API 的 Deployment 则会设置 `serviceAccountName: report-reader`，仅当该 Pod 或账户允许自动挂载时才会收到令牌。安全审查会检查 Helm、Kustomize 或其他部署工具渲染后的最终 Pod 模板。基础清单正确，并不能证明覆盖配置保留了该设置。

接下来，操作员会使用相同的账户和模板设置创建一个一次性测试 Pod。测试会验证应用仍能执行其业务功能，并确认禁用自动挂载后，进程无法读取自动挂载的 API 令牌。操作员还会针对预期和非预期动词运行 `kubectl auth can-i`。专用身份应能成功执行预期操作；无关的读取和写入操作应被拒绝。正反两方面的测试可以发现意外授予过多权限的情况。

仅仅编辑账户对象，并不会追溯性地更改正在运行的 Pod 的身份。应更新工作负载模板，以便根据已批准的规范创建替换 Pod。在更新期间，应观察就绪状态和应用错误。如果应用因依赖 API 访问而失败，应使用专用身份和范围狭窄的绑定恢复服务。不要仅仅为了消除表面症状而重新启用权限宽泛的默认账户。

在变更工单中记录命名空间、工作负载、所选 ServiceAccount、自动挂载设置、已审查的绑定和测试结果。这将为后续工作负载变更建立可重复的基线。对于关键服务，应在部署审查中添加策略检查，标记未指定 ServiceAccount 或自动挂载设置异常的情况。该检查应考虑确实需要 Kubernetes API 访问的工作负载，而不应将所有令牌都视为自动禁止项。

:::warning 常见陷阱
- **将 `default` 视为授权保证。** 检查 RoleBinding 和 ClusterRoleBinding，因为任一绑定都可能扩大其权限。
- **只在账户上禁用自动挂载。** Pod 级的值优先，因此应检查实际的 Pod 模板。
- **混淆身份验证和授权。** 令牌下发会为进程提供身份；RBAC 决定允许执行哪些 API 操作。
- **假设该设置会阻止所有凭据途径。** 它控制 ServiceAccount 凭据的自动挂载，不控制显式卷或外部密钥。
- **更改 ServiceAccount 后假设现有 Pod 已更改。** 应更新工作负载并检查替换 Pod。
- **只测试允许的请求。** 还应验证不必要的读取和写入操作会被拒绝。
:::

:::exam-lens 考试重点
- 识别当 Pod 省略身份时，命名空间 `default` ServiceAccount 的分配行为。
- 区分自动挂载令牌和 RBAC 授权。
- 选择 Pod 级或 ServiceAccount 级的自动挂载控制，并考虑优先级。
- 在判断默认身份是否拥有过多权限之前检查绑定。
:::

:::predict `reports` 命名空间中的批处理 Pod 挂载了投射的 ServiceAccount 令牌，但其清单未指定 serviceAccountName，且应用只向外部队列写入数据。管理员应更改并验证什么？
在 Pod 或其专用 ServiceAccount 上将 automountServiceAccountToken 设为 false，然后重新创建 Pod，并验证投射令牌卷已消失，同时队列投递仍正常。即使工作负载没有指定 ServiceAccount，命名空间的默认身份也可能提供凭据。
:::

## 总结

- 每个命名空间都有一个 `default` ServiceAccount；未指定身份的 Pod 会使用它。
- 默认身份可以通过 RBAC 绑定获得权限，因此应检查有效授权。
- 工作负载不需要自动 API 凭据时，应设置 `automountServiceAccountToken: false`。
- Pod 级的自动挂载值优先于 ServiceAccount 值。
- 对确实需要 API 访问的工作负载，应使用具有狭窄 RBAC 权限范围的专用账户。
