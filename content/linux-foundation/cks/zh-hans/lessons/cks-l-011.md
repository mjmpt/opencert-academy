---
id: cks-l-011
exam: cks
exam_version: CKS Curriculum v1.37; exam environment Kubernetes v1.37
objective_ids:
- cks-2.1
lang: zh-hans
title: 围绕团队的实际工作设计 RBAC 角色
summary: 将支持团队的只读职责转化为范围精确的 Kubernetes 规则，并验证这些规则允许哪些操作。
origin: ai-draft
sources:
- url: https://kubernetes.io/docs/reference/access-authn-authz/rbac/
  title: Namespace-scoped roles
  checked: '2026-12-13'
  expect:
  - A Role always sets permissions within a particular namespace
- url: https://kubernetes.io/docs/concepts/security/rbac-good-practices/
  title: RBAC least privilege
  checked: '2026-12-13'
  expect:
  - Least privilege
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
一家地区医院为患者门户和内部报告系统分别运行独立的命名空间。服务台需要在事件期间检查 Pod 健康状况并读取近期日志，但工作人员不得更改工作负载或查看 Secret 值。一次访问审查发现，为了协助故障排查，有人将一个集群范围的管理员组添加了进来。平台团队必须用符合工单工作流程的权限取代这项宽泛授权。
:::

## 需要了解的内容

### 授权会评估请求

Kubernetes 身份验证用于确定身份。随后，授权会判断该身份是否可以对某个 API 资源执行请求的操作。RBAC 是一种授权模式。一条规则包含 API 组、资源和动词。动词描述请求的操作，例如 `get`、`list`、`watch`、`create`、`update`、`patch` 或 `delete`。还可以通过资源名称进一步限制访问。能够读取 Pod 的用户不会因此自动获得编辑 Deployment 的权限，除非另有规则授予这种能力。

在审查期间，区分资源和动词很重要。`get`读取一个指定对象，`list`检索一个集合，`watch`则持续接收随时间发生的更改。持续刷新的控制台除了 `list` 之外，可能还需要 `watch`。如果服务台只使用一个命令来获取指定的 Pod，则可能只需要 `get`。添加权限前，请确认客户端的实际行为。像 `*` 这样的宽泛动词会让之后新增的 API 无需经过角色审查就能获得授权。

### 角色定义权限，绑定分配权限

`Role`在一个命名空间内定义权限。`ClusterRole`定义的权限可在整个集群中使用，或绑定到某个命名空间。`RoleBinding`在一个命名空间内授予 Role 或 ClusterRole 的权限。`ClusterRoleBinding`则在整个集群中授予 ClusterRole 的权限。绑定可以将用户、组或 ServiceAccount 指定为主体。这种分离方式使管理员能够定义可复用的权限集，并单独将其关联到相应的身份。

对待绑定时也要像对待角色一样谨慎。即使 Role 范围很窄，通过 ClusterRoleBinding 绑定后，仍可能访问整个集群中的命名空间级资源。同样，在 `portal`命名空间中的 RoleBinding 不会授予在 `reports`中的访问权限，即使引用的是同一个 ClusterRole。可复用并不意味着全局范围；权限适用的范围取决于绑定类型和命名空间。

### 精确的规则可以减少意外访问

最小权限原则应从所需任务出发，而不是照搬其他团队使用的标准角色。列出工作流程所需的对象和操作。服务台可能需要读取 Pod、Pod 日志和 Events 的权限，但很可能不需要对 Deployment、Secret 或 RoleBinding 的写入权限。读取 `pods/log`是独立于读取 Pod 对象的子资源权限，因此如果任务包括读取日志，就应明确加入此权限。

除非工作需要，否则不要授予 Secret 访问权限。即使用户不能更改工作负载，读取 Secret 的权限仍可能暴露凭据。避免授予主体创建或修改 RoleBinding、Role 或 ClusterRoleBinding 的权限，因为这些操作可能扩大访问范围。对 API 组、资源和动词使用通配符也需要特别审查，因为它们可能授予对角色初次编写时未考虑的资源类型的权限。

## 实际操作方式

平台团队创建一个可复用的只读 ClusterRole，然后将其分别绑定到服务台工作的各个命名空间。该角色不包含 Secrets 或任何写入动词。以下示例允许读取 Pod、Pod 日志和 Events。团队会先在非生产命名空间中测试。

```yaml
apiVersion: rbac.authorization.k8s.io/v1
kind: ClusterRole
metadata:
  name: service-desk-observer
rules:
- apiGroups: [""]
  resources: ["pods", "pods/log", "events"]
  verbs: ["get", "list", "watch"]
```

下面的绑定会将这组权限限制在 `portal`。所有者确认有此需要后，还可以在 `reports`使用第二个 RoleBinding 引用同一个 ClusterRole。

```yaml
apiVersion: rbac.authorization.k8s.io/v1
kind: RoleBinding
metadata:
  name: service-desk-observer
  namespace: portal
subjects:
- kind: Group
  name: service-desk
  apiGroup: rbac.authorization.k8s.io
roleRef:
  apiGroup: rbac.authorization.k8s.io
  kind: ClusterRole
  name: service-desk-observer
```

应用之前，请检查清单，并确认组名称与身份提供程序的 Kubernetes 组声明相符。通过经过审查的变更流程应用。然后，以一个有代表性的组身份进行模拟，执行授权检查。`kubectl auth can-i`回答的是一个特定的授权问题；它不能证明每个所需命令都能正常工作，也不能证明身份提供程序会发出预期的组信息。

```sh
kubectl apply --dry-run=server -f service-desk-rbac.yaml
kubectl auth can-i list pods -n portal --as-group=service-desk
kubectl auth can-i get pods/log -n portal --as-group=service-desk
kubectl auth can-i get secrets -n portal --as-group=service-desk
kubectl auth can-i list pods -n reports --as-group=service-desk
```

除非另有绑定授予访问权限，否则前两项检查的预期结果为“是”，后两项为“否”。如果拒绝访问符合预期，这就是有用的证据。如果 `kubectl auth can-i`对 Secrets 返回“是”，请检查该身份适用的所有绑定，而不只是正在审查的清单。有效授权可能是多项授权的合并结果。

### 比较 RBAC 构件

| 对象 | 权限范围 | 典型用途 |
|---|---|---|
| Role | 一个命名空间 | 命名空间特定权限 |
| ClusterRole | 集群资源或可复用的权限定义 | Nodes、非资源 URL 或可复用的命名空间级规则 |
| RoleBinding | 一个命名空间 | 在该命名空间内关联 Role 或 ClusterRole |
| ClusterRoleBinding | 整个集群 | 在整个集群中关联集群范围的访问权限 |

团队会在变更工单中记录业务所有者、组的来源、所需动词和命名空间。定期审查时，团队会同时检查定义和绑定。从一个绑定中移除某个主体，如果另一个绑定授予了相同操作的权限，仍可能无法撤销该权限。同样，修改角色可能影响引用该角色的所有绑定，因此修改可复用的 ClusterRole 之前，需要先清点其使用方。

:::warning 常见问题
- **为只读支持使用 `edit`。** 明确列出支持命令所需的具体资源和动词。
- **为了方便而授予对 Secrets 的 `get`。** Secret 值属于敏感信息。不要将其纳入通用诊断角色。
- **混淆 RoleBinding 和 ClusterRoleBinding。** 检查绑定类型和命名空间，以确定实际的访问范围。
- **认为 `list`等同于 `get`。** API 会分别评估各个动词。请分别验证集合操作和指定对象操作。
- **使用通配符以避免后续维护。** 明确列出资源和动词，并在需求变化时进行审查。
- **只审查 Role。** 检查所有绑定和身份所属的组，因为权限会在多项授权中累积。
:::

:::exam-lens 考试重点
- 区分身份验证和授权，并确定 RBAC 的作用。
- 根据资源范围和复用需求选择 Role 或 ClusterRole。
- 根据任务描述匹配 API 组、资源、子资源和动词。
- 选择能够限制授权范围的绑定类型和命名空间。
- 通过授权检查验证允许和拒绝的操作。
:::

:::predict 在 `portal` 命名空间中，支持组可以列出 Pod 并读取 pods/log，但由于仪表板会持续监视 Pod 集合，因此无法打开仪表板。仪表板先发送 list 请求，再发送 watch 请求。根据这些证据，应进行哪项范围精确的更改？
确认仪表板使用的身份后，在命名空间范围的 Pod 规则中添加 watch，并重新测试 list、watch、日志读取以及被拒绝的 Deployment 更新。不要授予 edit 或通配符权限。观察到的缺失动词可以解释故障，扩大角色则会增加无关的写入权限。
:::

## 总结

- RBAC 规则表达对 API 组和资源允许执行的动词。
- 角色定义权限，绑定则将这些权限分配给主体。
- RoleBinding 将授权限制在其命名空间内，即使它引用了 ClusterRole 也是如此。
- 应明确考虑访问 `pods/log`以及访问 Secret 数据的权限。
- 多个绑定可能合并生效，因此应审查整个集群中的有效权限。
- 授权检查有助于验证必要的访问权限和预期的拒绝结果。
