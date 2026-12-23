---
id: cka-l-1.1
exam: cka
exam_version: "CKA Curriculum v1.37 competencies; exam environment Kubernetes v1.37"
objective_ids: [cka-1.1]
lang: zh-hans
title: "RBAC: 角色、绑定与最小权限"
summary: "使用 Role、ClusterRole、RoleBinding 和 ClusterRoleBinding 管理基于角色的访问控制。"
origin: ai-draft
sources:
  - url: https://kubernetes.io/docs/reference/access-authn-authz/rbac/
    title: "RBAC (Kubernetes)"
    checked: 2026-12-23
    expect: ["Role-based access control (RBAC) is a method of regulating access"]
  - url: https://www.cncf.io/certification/expert/cka
    title: "CKA (CNCF)"
    checked: 2026-12-23
    expect: ["Cluster Architecture, Installation & Configuration", "Troubleshooting"]
review:
  expert: { by: "", date: "" }
  second: { by: "", date: "" }
status: draft
---

:::brief 故障工单: 宽泛的 cluster-admin 授权掩盖了删除命名空间的操作者
平台团队在迁移窗口期为了减少权限工单，将 `cluster-admin` 授予了所有开发人员和 CI 运行器。一个月后，一条流水线脚本删除了包含共享报表服务的命名空间。审计日志记录了认证身份，但数十个用户和机器人共享了相同的无限制权限。安全负责人要求按最小权限原则重新设计: 为交付团队使用命名空间级别的 Role，为每个工作负载创建专用 ServiceAccount，仅在确实需要集群级权限时使用 ClusterRole，并在关闭工单前附上 `kubectl auth can-i` 的验证结果。
:::

## Role、ClusterRole 与累加式 RBAC 规则

Kubernetes 基于角色的访问控制(RBAC)通过 `rbac.authorization.k8s.io/v1` API 组中的对象评估权限。RBAC 规则严格采用累加模型，原生 RBAC 不存在显式拒绝规则。如果没有任何规则允许主体对某资源执行某个动词，API 服务器就会拒绝该请求。这种设计要求从零权限出发，仅授予完成任务所需的最小权限。

`Role` 在单个命名空间内定义规则，为 `pods`、`deployments`、`configmaps`、`secrets` 等命名空间级资源授予 `get`、`list`、`watch`、`create`、`update`、`patch`、`delete` 等动词。`ClusterRole` 不属于任何命名空间，有三种用途: 授予 `nodes` 和 `persistentvolumes` 等集群级资源权限、授予 `/healthz` 等非资源端点权限，或定义一套可复用的命名空间级规则，再通过 `RoleBinding` 分别绑定到各个命名空间。

每条规则都包含 `apiGroups`、`resources` 和 `verbs`。核心 API 组在 YAML 中用空字符串 `""` 表示，涵盖 `pods`、`services`、`configmaps`、`secrets` 和 `nodes`；`deployments`、`statefulsets` 位于 `apps` API 组。写错 `apiGroups` 是新建 Role 无法按预期授权的常见原因。还可以用 `resourceNames` 将规则限制到特定名称的对象(例如单个 ConfigMap)，但无法限制 `create` 请求，因为创建前对象名称未必出现在 URL 路径中。

动词与资源同样关键。只读动词并非天然安全。对 `secrets` 授予 `get`、`list` 或 `watch` 允许主体读取 base64 编码的凭据与令牌。在存在高权限 ServiceAccount 的命名空间内允许 `create pods`，使用者就可以调度一个挂载该账号或 Secret 的 Pod。应逐个审视动词需求，而不是为了省事成组授权。

| 对象 | 作用域 | 可绑定目标 | 典型管理用途 |
|---|---|---|---|
| `Role` | 单个命名空间 | 同命名空间的 `RoleBinding` | 交付团队管理 Pod、Deployment、ConfigMap |
| `ClusterRole` | 集群范围 | `RoleBinding` 或 `ClusterRoleBinding` | Node、PersistentVolume、CRD 或可复用权限模板 |
| `RoleBinding` | 单个命名空间 | 绑定 `Role` 或 `ClusterRole` | 将内置 `view` 等 ClusterRole 限制到单个团队命名空间 |
| `ClusterRoleBinding` | 整个集群 | 仅绑定 `ClusterRole` | 集群级平台控制器或应急管理员账号 |

## Binding、主体与可复用权限模板

绑定对象将一个 `roleRef` 与一个或多个 `subjects` 关联起来。`roleRef` 创建后不可修改。如果绑定错了 Role 名称或类型，必须删除并重建绑定，而不能原地 patch 修改 `roleRef`。主体可以是 `User`、`Group` 或 `ServiceAccount`。Kubernetes 不在 etcd 中存储普通人类 User 对象，而是在请求到达时由外部认证系统、客户端证书或令牌提供用户名和组信息。

在多团队集群中，将 `ClusterRole` 与 `RoleBinding` 搭配使用是标准做法。例如五个应用团队都需要只读查看各自命名空间，不必复制五份相同 Role，只需在每个团队命名空间内用 `RoleBinding` 绑定内置 `view` ClusterRole 即可。各团队仅能查看自己的资源，跨命名空间访问仍被拒绝。

```yaml
apiVersion: rbac.authorization.k8s.io/v1
kind: Role
metadata:
  name: delivery-reader
  namespace: payments
rules:
  - apiGroups: [""]
    resources: ["pods", "pods/log", "services"]
    verbs: ["get", "list", "watch"]
  - apiGroups: ["apps"]
    resources: ["deployments", "replicasets"]
    verbs: ["get", "list", "watch"]
---
apiVersion: rbac.authorization.k8s.io/v1
kind: RoleBinding
metadata:
  name: payments-ci-reader
  namespace: payments
subjects:
  - kind: ServiceAccount
    name: ci-deployer
    namespace: payments
roleRef:
  kind: Role
  name: delivery-reader
  apiGroup: rbac.authorization.k8s.io
```

`pods/log`、`pods/exec`、`deployments/scale` 等子资源必须在 `resources` 中显式声明。仅授予 `pods` 的 `get` 权限并不允许读取容器日志。上例通过添加 `pods/log`，使 CI ServiceAccount 可以查看失败发布的日志，同时不授予交互式进入容器的 `pods/exec` 权限。

## 将 ServiceAccount 作为工作负载身份

每个命名空间都有一个 `default` ServiceAccount。若 Pod 清单未指定 `spec.serviceAccountName`，Kubernetes 会自动分配 `default`。将过宽权限绑定给 `default` 存在风险，因为该命名空间内所有挂载令牌的容器都会继承这些 API 权限。

在生产环境中，应为每个应用或控制器创建专用 ServiceAccount，并仅绑定其所需权限。对于不需要调用 Kubernetes API 的 Pod 或 ServiceAccount，设置 `automountServiceAccountToken: false` 关闭自动挂载令牌。在绑定中引用 ServiceAccount 时，`name` 和 `namespace` 必须与实际创建的对象一致。你也可以将 `ci-system` 命名空间中的 ServiceAccount 绑定到 `payments` 命名空间的 `RoleBinding` 中，让中央运行器仅在获批命名空间内操作。

使用 `kubectl auth can-i` 检查 ServiceAccount 权限时，必须提供完整 RBAC 身份格式 `system:serviceaccount:<namespace>:<name>`。漏掉前缀或写错命名空间会评估一个完全不同的人类用户名，导致结果失真。

## 内置角色、聚合与最小权限审计

Kubernetes 内置了 `cluster-admin`、`admin`、`edit`、`view` 等 ClusterRole。它们适合作为基线，但分配前仍需核实具体规则。`view` 默认排除 Secrets 与 RoleBindings，但仍会暴露拓扑结构和 ConfigMap 内容。`admin` 允许在命名空间内创建 RoleBinding，这意味着它可以在自身权限上限内进行权限委派。

聚合 ClusterRole(Aggregated ClusterRole)通过 `aggregationRule.clusterRoleSelectors` 自动合并多个小型 ClusterRole 的规则，内置的 `admin`、`edit`、`view` 就采用这一机制。当 Operator 安装 CRD 时，如果附带带有 `rbac.authorization.k8s.io/aggregate-to-view: "true"` 标签的 ClusterRole，拥有 `view` 角色的用户会自动获得该自定义资源的读取权限。审计时不仅要检查自定义清单，还要查看聚合后的最终 `rules`。

:::warning 避免通配符动词和通配符资源
包含 `verbs: ["*"]` 或 `resources: ["*"]` 的规则会授权匹配 API 组下的所有操作或对象类型，包括日后集群升级或新装 CRD 引入的资源。审计时应列出所有引用通配符规则的绑定，并要求保留前提供书面业务理由。
:::

## 使用 kubectl auth can-i 验证有效权限

阅读 YAML 只能看出操作者的意图，而 `kubectl auth can-i` 直接询问 API 服务器授权层主体当前真正能做什么。请同时测试允许的操作和应被拒绝的越权操作。在工单场景中，合格的整改需证明 `ci-deployer` 能在 `payments` 列出 Pods 和读取 Deployments，同时删除命名空间或读取 Secrets 仍被拒绝。

```oca-lab
{
  "id": "cka-l-1-1-rbac-audit",
  "type": "terminal",
  "title": "审计 payments 命名空间的 RBAC 权限",
  "prompt": "验证 CI ServiceAccount 的允许与拒绝操作，并列出 payments 命名空间中的 RoleBindings。",
  "trademark": "Browser simulation based on Kubernetes documentation. Kubernetes is a trademark of The Linux Foundation. OpenCert Academy is not affiliated with The Linux Foundation.",
  "promptText": "admin$",
  "hostTitle": "Kubernetes RBAC audit lab",
  "envBadge": "kubectl v1.37 simulation",
  "welcome": "模拟从共享账号移除 cluster-admin 后的集群环境。使用 kubectl auth can-i 验证 system:serviceaccount:payments:ci-deployer 的有效权限。",
  "helpText": "请查看 Hint 获取此控制台支持的精确 kubectl 命令。",
  "commands": {
    "kubectl auth can-i list pods -n payments --as=system:serviceaccount:payments:ci-deployer": "yes",
    "kubectl auth can-i get secrets -n payments --as=system:serviceaccount:payments:ci-deployer": "no",
    "kubectl auth can-i delete namespaces --as=system:serviceaccount:payments:ci-deployer": "no",
    "kubectl get rolebindings -n payments": "NAME                  ROLE                   AGE\npayments-ci-reader    Role/delivery-reader   14m"
  },
  "tasks": [
    {
      "id": "allow-pods",
      "prompt": "确认 payments 中的 ci-deployer 可以在 payments 内 list pods。",
      "hint": "kubectl auth can-i list pods -n payments --as=system:serviceaccount:payments:ci-deployer",
      "accept": ["^kubectl auth can-i list pods -n payments --as=system:serviceaccount:payments:ci-deployer$"],
      "success": "已允许。delivery-reader Role 授予了 payments 内核心资源 pods 的 list 权限。"
    },
    {
      "id": "deny-secrets",
      "prompt": "确认 payments 中的 ci-deployer 无法在 payments 内 get secrets。",
      "hint": "kubectl auth can-i get secrets -n payments --as=system:serviceaccount:payments:ci-deployer",
      "accept": ["^kubectl auth can-i get secrets -n payments --as=system:serviceaccount:payments:ci-deployer$"],
      "success": "已拒绝。delivery-reader 未包含读取 secrets 的权限。"
    },
    {
      "id": "deny-ns-delete",
      "prompt": "确认 ci-deployer 无法在集群范围 delete namespaces。",
      "hint": "kubectl auth can-i delete namespaces --as=system:serviceaccount:payments:ci-deployer",
      "accept": ["^kubectl auth can-i delete namespaces --as=system:serviceaccount:payments:ci-deployer$"],
      "success": "已拒绝。移除宽泛的 ClusterRoleBinding 后消除了删除命名空间的风险。"
    },
    {
      "id": "list-bindings",
      "prompt": "列出 payments 命名空间中的 RoleBindings 以核对所绑定的 Role。",
      "hint": "kubectl get rolebindings -n payments",
      "accept": ["^kubectl get rolebindings -n payments$"],
      "success": "验证完成。payments-ci-reader 在 payments 内绑定了 Role/delivery-reader。"
    }
  ]
}
```

:::predict 开发者在 `dev` 命名空间创建了一个允许 `get` 和 `list` `pods` 的 `Role`，并通过 `RoleBinding` 绑定到 `dev` 的 ServiceAccount `reporter`。但执行 `kubectl auth can-i get pods -n dev --as=reporter` 返回 `no`，为什么？
`--as` 参数遗漏了 ServiceAccount 前缀。RBAC 要求 `--as=system:serviceaccount:dev:reporter`，而非 `--as=reporter`。缺少前缀时，API 服务器会按没有任何绑定的人类用户名 `reporter` 进行评估。
:::

## 命令式快速创建与清理

在实时排障或考试窗口中，命令式命令能快速生成语法正确的 RBAC 清单，避免 `apiVersion` 或 `roleRef` 拼写错误。需要补充 `resourceNames` 或 `pods/log` 等子资源时，用 `--dry-run=client -o yaml` 导出检查后再应用。

```bash
kubectl create serviceaccount ci-deployer -n payments
kubectl create role delivery-reader -n payments \
  --verb=get,list,watch \
  --resource=pods,pods/log,services,deployments.apps
kubectl create rolebinding payments-ci-reader -n payments \
  --role=delivery-reader \
  --serviceaccount=payments:ci-deployer
kubectl get clusterrolebindings -o wide
```

`--resource` 中的 `deployments.apps` 写法显式指定了 API 组，防止 `kubectl` 默认使用错误组名。应用任何绑定变更后，运行 `kubectl auth can-i --list -n payments --as=system:serviceaccount:payments:ci-deployer` 审查该身份的全部有效规则，并将输出与移除的绑定名称一并记录到变更工单。

:::exam-lens 精准把握作用域、API 组与验证命令
考试任务经常组合考查创建 ServiceAccount、定义 Role 或 ClusterRole、建立绑定以及验证权限。请核对题目要求的是命名空间级 Role 还是 ClusterRole，记住 `pods/log` 是子资源且 `roleRef` 不可变，并务必使用 `kubectl auth can-i` 同时验证允许的操作与相邻被拒操作。
:::
