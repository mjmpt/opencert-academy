---
id: kcn-l-orch-2b
exam: kcna
exam_version: Updated KCNA domains and competencies, effective no earlier than 2025-11-24
objective_ids:
- kcn-orch-2
lang: zh-hans
title: Pod 准入策略与最小权限访问
summary: 部署 Pod 安全准入，并将 RBAC 授权范围限定为工作负载的实际需求。
origin: ai-draft
sources:
- url: https://kubernetes.io/docs/concepts/security/pod-security-admission/
  title: Pod Security Admission
  expect:
  - Pod Security Standards
  - enforce
  - warn
  checked: '2026-12-12'
- url: https://kubernetes.io/docs/concepts/security/pod-security-standards/
  title: Pod Security Standards
  expect:
  - Privileged
  - Baseline
  - Restricted
  checked: '2026-12-12'
- url: https://kubernetes.io/docs/reference/access-authn-authz/rbac/
  title: RBAC Authorization
  expect:
  - RoleBinding
  - ClusterRoleBinding
  - resourceNames
  checked: '2026-12-12'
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
某医疗网络正在将一个由供应商管理的报告工作负载接入共享集群。安全审查发现，该命名空间允许使用主机网络的 Pod，而供应商要求集群范围的只读访问权限，以便检查配置。平台团队必须选择 Pod 安全准入的部署模式，并确定是否确实需要任何 API 权限。
:::

## 需要了解的内容

### Pod 安全标准与准入

Pod 安全标准为 Pod 规范定义了三个策略级别。Privileged 有意不施加限制。Baseline 会阻止已知的权限提升，同时允许常见的工作负载模式。Restricted 则采用更严格的一组控制措施，旨在落实当前的 Pod 加固最佳实践。这些级别帮助团队制定一致的策略，无需为每个 Pod 字段编写自定义准入规则。

Pod 安全准入是内置的准入控制器，用于应用这些标准。命名空间标签用于选择级别和执行模式。`enforce` 模式会拒绝违反所选策略的新 Pod。`audit` 模式会在审计上下文中记录违规，`warn` 则会向 API 客户端返回警告。团队准备切换到更严格策略时，可以为这三种模式设置不同的级别。

例如，团队可以先将 `warn` 和 `audit` 配置为目标级别，同时让 `enforce` 保持在兼容级别。这样可以发现需要修改的工作负载，而不会立即阻止部署。团队审查警告并修复清单后，可以提高强制级别。这属于分阶段迁移，并不意味着可以免除最终策略。仅仅因为命名空间标签发生变化，现有 Pod 不会被追溯驱逐；策略会在相关准入请求上进行评估。工作负载控制器之后可能会创建替代 Pod，因此更改标签前应评估其模板。

策略版本标签可以将行为固定到某个 Kubernetes 次要版本。固定版本可以防止集群升级时悄然改变应用于命名空间的标准。团队应明确选择固定版本还是跟随集群版本，并针对有代表性的工作负载测试所选策略。集群必须启用准入控制器，其控制平面配置可能因发行版或托管服务而异。

### RBAC 应符合实际 API 工作流程

供应商要求的广泛只读访问权限，需要转换为具体的 API 操作。如果应用程序只读取自身挂载的配置并将数据发送到外部端点，可能完全不需要 Kubernetes API 权限。如果某个运维工具必须读取一个 ConfigMap，可以使用命名空间范围的 Role 授予针对该资源的特定动词。不要仅仅因为客户端库能够发现 API，就授予对所有对象的访问权限。

Role 可以授予命名空间范围的权限。ClusterRole 可以授予集群范围的权限，也可以复用于命名空间范围的授权。绑定决定授权适用的范围。一个命名空间中的 RoleBinding 可以绑定 ClusterRole，但授权范围仍仅限于该命名空间。ClusterRoleBinding 则会将所引用的 ClusterRole 应用于整个集群范围的主体。这是管理任务中的一个常见区别：角色的定义与绑定的范围是两个独立的决策。

RBAC 权限是累加的。Kubernetes RBAC 没有拒绝规则，无法抵消其他绑定授予的权限。要了解有效访问权限，请检查适用于该身份及其组的所有绑定。ServiceAccount 主体包含其命名空间和名称。人类身份和组字符串由身份验证器提供，因此创建绑定前应确认它们的准确形式。

对于某些操作，限定资源名称可以进一步降低暴露范围。`resourceNames` 限制可以将请求限定到指定对象，但并非适用于所有动词或请求形式。特别是，list 和 watch 请求必须包含匹配的字段选择器，才能按资源名称进行限制。复制规则前，应检查它是否兼容客户端的实际请求。使用 `kubectl auth can-i` 测试权限，并尽可能使用非生产身份进行测试。

### Pod 字段与纵深防御

Restricted 工作负载通常需要明确设置安全上下文。根据策略版本，相关字段可能包括以非 root 用户身份运行、移除 Linux capabilities、禁用权限提升、使用允许的 seccomp 配置文件，以及限制卷或主机命名空间的使用。具体要求由所选标准版本定义。即使容器镜像本身安全，只要缺少一个必需字段，工作负载仍可能无法通过准入。

安全上下文设置作用于 Pod 级别或容器级别。应在正确的级别设置字段，因为根据 API 字段的语义，容器专属值可能会覆盖或补充 Pod 级别的值。应针对目标集群验证清单，不要假设本地架构或不同次要版本完全相同。Restricted 策略既是对工作负载作者的兼容性约定，也是准入屏障。

准入策略不能取代运维控制。命名空间资源配额限制总资源消耗。在网络实现支持强制执行时，网络策略会管理选定的流量。镜像扫描和签名验证用于应对供应链问题。RBAC 用于控制 Kubernetes API 请求。每项控制都应针对其自身的威胁和故障模式来选择。

## 实际运作方式

平台团队在目标配置的警告模式下观察供应商的部署情况。工作负载请求使用主机网络并以 root 身份运行，因此团队会与供应商一起审查这些设置。团队移除主机网络，调整镜像以支持非 root UID，并检查应用程序是否会发起 API 请求。检查结果显示它不会发起。因此，应用程序不会获得额外的 RBAC 授权。

命名空间配置可以表达分阶段策略。级别和版本值应与集群计划采用的策略及其支持的次要版本相匹配。

```yaml
apiVersion: v1
kind: Namespace
metadata:
  name: vendor-reports
  labels:
    pod-security.kubernetes.io/enforce: baseline
    pod-security.kubernetes.io/enforce-version: v1.35
    pod-security.kubernetes.io/audit: restricted
    pod-security.kubernetes.io/audit-version: v1.35
    pod-security.kubernetes.io/warn: restricted
    pod-security.kubernetes.io/warn-version: v1.35
```

此配置强制执行 Baseline，同时报告违反 Restricted 的情况。运维人员审查警告和审计发现，然后安排单独的变更，在应用负责人完成修复后强制执行 Restricted。仅当 `v1.35` 是集群团队选定并支持的策略版本时，固定到该版本才合适；不要不加判断地将其复制到其他集群。

对于确实需要读取某个指定 ConfigMap 的 API 客户端，应在目标命名空间中定义最小权限，并且只将其绑定到该客户端身份。此示例允许读取指定对象，不允许列出所有 Secrets 或修改工作负载。

```yaml
apiVersion: rbac.authorization.k8s.io/v1
kind: Role
metadata:
  name: report-config-reader
  namespace: vendor-reports
rules:
- apiGroups: [""]
  resources: ["configmaps"]
  resourceNames: ["report-settings"]
  verbs: ["get"]
---
apiVersion: rbac.authorization.k8s.io/v1
kind: RoleBinding
metadata:
  name: report-config-reader
  namespace: vendor-reports
subjects:
- kind: ServiceAccount
  name: report-agent
  namespace: vendor-reports
roleRef:
  apiGroup: rbac.authorization.k8s.io
  kind: Role
  name: report-config-reader
```

审查人员会同时验证身份和相邻操作是否被拒绝。以下授权检查回答不同的问题，有助于发现意外授予的更广泛权限。

```bash
kubectl auth can-i get configmap/report-settings -n vendor-reports --as=system:serviceaccount:vendor-reports:report-agent
kubectl auth can-i list configmaps -n vendor-reports --as=system:serviceaccount:vendor-reports:report-agent
kubectl auth can-i get secrets -n vendor-reports --as=system:serviceaccount:vendor-reports:report-agent
kubectl get rolebinding -n vendor-reports
kubectl get namespace vendor-reports --show-labels
```

`can-i` 检查成功并不能证明进程安全，也不能证明准入会接受其 Pod。它只回答针对已评估身份和请求的授权问题。部署审查会另外检查 Pod 的安全上下文、命名空间标签、镜像行为和网络需求。发布工单会记录预期的策略级别、警告发现和权限测试结果。

## 对比

| 选择 | 结果 | 适用场景 |
|---|---|---|
| `enforce` | 拒绝违反策略的 Pod 请求 | 确认工作负载兼容后应用策略 |
| `audit` | 记录策略违规，供审计处理 | 在部署期间衡量差距并保留证据 |
| `warn` | 向 API 客户端返回违规信息 | 为工作负载作者提供即时反馈 |
| Role 加 RoleBinding | 授予命名空间范围的权限 | 允许应用程序在一个命名空间中执行有限操作 |
| ClusterRole 加 RoleBinding | 可复用的权限定义，授权范围仍限于命名空间 | 在选定命名空间中应用通用的命名空间规则 |
| ClusterRoleBinding | 授予集群范围的权限 | 仅在主体确实需要集群范围的权限时使用 |

:::warning 常见陷阱
- **未清点工作负载就直接切换到 Restricted。** 先查看审计和警告发现，修复模板，然后有计划地启用强制执行。
- **误以为 audit 或 warn 会拒绝请求。** 只有强制执行模式会拒绝违规的 Pod 请求。
- **认为 ClusterRole 在任何用法下都会自动具有集群范围。** RoleBinding 可以将其授权限定在一个命名空间。
- **为命名空间范围的应用需求使用 ClusterRoleBinding。** 应优先选择能够满足工作流程的最窄绑定范围。
- **因为某个库支持 API 发现就授予 API 访问权限。** 确认应用程序实际会发起哪些调用。
- **复制 `resourceNames` 规则却不测试 list 或 watch 行为。** 名称限制取决于支持的动词和请求选择器。
:::

:::exam-lens 考试重点
- 从整体上比较 Privileged、Baseline 和 Restricted。
- 识别命名空间 `enforce`、`audit` 和 `warn` 标签的作用。
- 说明 RoleBinding 如何影响所引用 ClusterRole 的授权范围。
- 选择符合最小权限原则的 RBAC 资源、动词、主体和绑定范围。
- 认识到 Pod 准入、API 授权和网络强制执行解决的是不同问题。
:::

:::predict 部署时，系统明确提示 Pod Security Admission 因 hostPath 挂载拒绝了请求。同一服务账号可以在该命名空间创建 Pod，但其 RoleBinding 不允许更新命名空间标签。哪个环节拒绝了请求？应根据什么证据修复？
RBAC 已允许创建请求进入准入阶段，命名空间强制执行的安全配置禁止该字段，因而 Pod Security Admission 拒绝了 Pod。先检查命名空间策略和工作负载能否使用已批准的卷，再评估是否需要按流程调整配置。增加 RBAC 权限无法修复 Pod 安全违规。
:::

## 总结

- Pod 安全准入会在准入时应用所选的 Pod 安全标准。
- 强制执行会拒绝违规请求，而 audit 会记录违规，warn 会报告违规。
- 分阶段部署策略可以在更改强制执行级别前发现兼容性差距。
- 即使引用的是 ClusterRole，授权范围仍由绑定决定。
- 批准权限变更前，应针对预期身份及相邻的拒绝操作进行测试。
