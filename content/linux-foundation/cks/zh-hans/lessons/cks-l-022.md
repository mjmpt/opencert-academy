---
id: cks-l-022
exam: cks
exam_version: CKS Curriculum v1.37; exam environment Kubernetes v1.37
objective_ids:
- cks-3.2
lang: zh-hans
title: 将 Kubernetes API 身份的权限范围限定为其所需操作
summary: 追踪经过身份验证的 Kubernetes 主体与 Role 及绑定的关系，然后验证每个人员或工作负载仅获得其所需的 API 权限。
origin: ai-draft
sources:
- url: https://kubernetes.io/docs/reference/access-authn-authz/rbac/
  title: Using RBAC Authorization (Kubernetes)
  checked: '2026-12-13'
  expect:
  - If you want to define a role within a namespace, use a Role
  - A RoleBinding grants permissions within a specific namespace
- url: https://kubernetes.io/docs/concepts/security/service-accounts/
  title: Service Accounts (Kubernetes)
  checked: '2026-12-13'
  expect:
  - A service account is a type of non-human account
- url: https://training.linuxfoundation.org/certification/certified-kubernetes-security-specialist/
  title: CKS competencies
  checked: '2026-12-13'
  expect:
  - Domains & Competencies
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
一家地区医院将面向患者的工作负载与其报告命名空间隔离。一个定时报告生成器需要读取少量配置对象，但它当前使用该命名空间的默认服务账户，该账户因旧集成而积累了权限。安全团队必须找出实际主体，仅授予报告作业所需的读取权限，并证明它无法修改工作负载或读取无关的 Secret。
:::


:::predict 在 reports 命名空间中，分析员可以读取一个 ConfigMap，但无法列出 Secrets；RoleBinding 指向 audit-readers 组，而身份验证日志显示调用方属于 audit-viewers 组。首先应修正什么？
先解决身份映射不一致，并仅将预期的组绑定到所需的只读 Role。观察到的权限缺口由主体不匹配导致，因此将 Role 扩展为通配符资源既会授予不必要的访问权限，也无法修复绑定主体。
:::

## 你需要了解的内容

### 身份验证用于识别 API 调用方

Kubernetes API 请求携带的身份由集群的身份验证配置确定。根据环境不同，该身份可能代表人员、服务账户或其他受支持的主体。身份验证回答谁在发出请求，但它本身并不决定调用方可以读取或更改哪些 API 对象。更改授权策略之前，访问审查必须追踪经过身份验证的主体。

服务账户用于在 Pod 中运行且需要向 API 标识自身的进程。Pod 在其规范中指定服务账户。如果未指定，Kubernetes 会分配该命名空间的 `default` 服务账户。默认身份本身并不一定拥有特权，但可能已为它配置 Role 和绑定。切勿假定使用 `default` 就意味着没有权限或权限安全。请检查当前生效的绑定和工作负载配置。

人员访问通常使用由组织管理的 kubeconfig 凭据。上下文会选择集群、命名空间和用户条目，但其名称只是本地标签。进行管理性更改之前，请验证当前上下文和经过身份验证的用户。过期的上下文可能会指向错误的集群。凭据和 RBAC 授权是两个不同的事实。

### RBAC 规则描述动词、资源和范围

基于角色的访问控制（RBAC）会评估与主体关联的规则。规则指定 API 组、资源或非资源 URL，以及动词。Role 授予一个命名空间内的权限。ClusterRole 可以描述适用于集群范围的权限，也可以通过命名空间绑定重复使用。RoleBinding 会在其所在的命名空间内，将所引用的 Role 或 ClusterRole 授予主体。ClusterRoleBinding 则会在整个集群范围内授予其引用的 ClusterRole。绑定用于将主体连接到权限集。

最小权限原则意味着只授予完成指定任务所需的操作和资源。如果报告作业要读取 `reporting` 中的 ConfigMap，就不应获得针对每种资源和动词的 `*`。通配符风险尤其高，因为随着 API 演进，新的资源或动词也可能被纳入。应从范围最窄的命名空间、API 组、已知的资源名称以及所需的读取动词开始。如果任务不需要，请避免使用 `create`、`update`、`patch`、`delete` 或 `impersonate`。

读取 Secret 的权限需要仔细审查，因为其中可能包含凭据。Pod 可能需要挂载 Secret，但不需要通过 API 列出 Secret。根据工作负载需求选择数据提供方式，然后分别验证 API 授权以及对已提供数据的访问。RBAC 控制 API 请求，并不控制数据到达进程的所有途径。

### 绑定可能扩大范围有限的角色

仅审查 Role 无法看出谁能使用它。请查找引用它的所有绑定及其中的每个主体。RoleBinding 可以引用权限范围很广的 ClusterRole，而 ClusterRoleBinding 会在整个集群范围内授予其权限。命名空间用于组织对象并限定 Role 的范围，但不能限制拥有集群范围权限的主体。

RBAC 授权是累加的。范围有限的 RoleBinding 不会取消其他绑定所授予的权限。拥有只读 Role 的用户如果同时属于管理员组，获得的权限就是两者的合并结果。请审查适用于该身份、群组和服务账户的所有绑定，而不只是工单中的清单。

使用 `kubectl auth can-i` 测试指定主体执行指定操作时的有效权限。结果为 `yes` 表示授权允许该请求，但不能证明对象存在或准入控制会接受该请求。请测试所需权限和重要的拒绝情形。

| RBAC 对象或身份 | 提供的内容 | 范围检查 |
|---|---|---|
| ServiceAccount | 命名空间中的工作负载身份 | 哪个 Pod 选择了它？哪些绑定将它列为主体？ |
| Role | 一个命名空间内的权限 | 资源、动词和名称是否比任务需求更精确？ |
| ClusterRole | 可重复使用的权限规则，包括集群资源 | 它是在本地绑定，还是在整个集群范围内绑定？ |
| RoleBinding | 在一个命名空间中将主体连接到 Role 或 ClusterRole | 主体中是否包含意外的用户或群组？ |
| ClusterRoleBinding | 在整个集群范围内将主体连接到 ClusterRole | 此任务是否确实需要集群范围的访问权限？ |

### 明确指定工作负载使用的身份

如果某个工作负载的 API 需求与其他 Pod 不同，请为其创建专用服务账户。如果进程不需要 Kubernetes API 凭据，请设置 `automountServiceAccountToken: false`。这会阻止为该 Pod 或服务账户设置自动挂载令牌，但不会移除该身份的 RBAC 权限。如果 Pod 不需要 API 访问，禁用令牌可避免向应用程序代码提供未使用的凭据。如果确实需要 API 访问，请为该服务账户配置用途明确的绑定，并避免与无关工作负载共享。

通过受支持的机制，可以生成受众限定且有时效限制的投射式服务账户令牌。切勿将令牌复制到源代码管理、构建日志或静态清单中。遵循集群的令牌流程，并验证应用程序预期的受众和身份。凭据轮换与 RBAC 审查解决的是不同风险。

## 实际操作方式

报告应用程序会读取命名空间 `reporting` 中两个指定名称的 ConfigMap，但不会管理 Pod 或读取 Secret。操作员会创建专用服务账户和命名空间级 Role，并明确指定资源名称。

```yaml
apiVersion: v1
kind: ServiceAccount
metadata:
  name: report-reader
  namespace: reporting
automountServiceAccountToken: true
---
apiVersion: rbac.authorization.k8s.io/v1
kind: Role
metadata:
  name: report-config-reader
  namespace: reporting
rules:
- apiGroups: [""]
  resources: ["configmaps"]
  resourceNames: ["report-settings", "column-map"]
  verbs: ["get"]
---
apiVersion: rbac.authorization.k8s.io/v1
kind: RoleBinding
metadata:
  name: report-config-reader
  namespace: reporting
subjects:
- kind: ServiceAccount
  name: report-reader
  namespace: reporting
roleRef:
  apiGroup: rbac.authorization.k8s.io
  kind: Role
  name: report-config-reader
```

应用之前，审查人员会确认核心 API 组、命名空间匹配，以及是否需要 `get`。如果挂载 ConfigMap 就能满足应用程序需求，则禁用令牌自动挂载并移除绑定。否则保留令牌和范围精确的规则。

通过常规变更系统应用获批的清单，然后验证实际生效的授权决定。对于服务账户，请在授权检查中指定完整的主体格式：

```sh
kubectl auth can-i get configmaps/report-settings \
  --as=system:serviceaccount:reporting:report-reader \
  -n reporting
kubectl auth can-i list secrets \
  --as=system:serviceaccount:reporting:report-reader \
  -n reporting
kubectl auth can-i delete deployments.apps \
  --as=system:serviceaccount:reporting:report-reader \
  -n reporting
```

第一个请求应获授权，后续检查应被拒绝。操作员需要具备模拟该主体的权限才能执行这些测试。检查 Pod 的服务账户、命名空间和令牌设置，然后确认没有其他绑定授予更广泛的权限。

对于人员操作员，请确认上下文、经过身份验证的主体和群组。测试允许的操作和禁止的操作。在一个命名空间中只读访问部署资源，应使用范围精确的 Role。需要集群范围访问时，应使用仅包含必要动词的 ClusterRole，并采用适用范围最窄的绑定。

记录用途、负责人、命名空间、资源和动词。作业退役后移除绑定。审查共享的 ClusterRole，因为授权可能会在原任务结束后继续存在。

:::warning 常见陷阱
- **假定默认服务账户没有权限。** 在依赖这一假设之前，请检查它在工作负载命名空间中的有效绑定。
- **编写了范围精确的 Role，却忽略了宽泛的绑定。** 搜索所有相关的 RoleBinding 和 ClusterRoleBinding，检查其中的主体及所引用的角色。
- **使用 `cluster-admin` 解决命名空间访问问题。** 确定准确的 API 资源和动词，然后授予满足任务所需的最小范围权限。
- **把成功的 `can-i` 检查当作操作一定会成功的证明。** 该检查只验证授权，不验证对象是否存在、准入控制、校验或连接性。
- **在 Pod 中挂载未使用的 API 令牌。** 如果进程不会调用 API，请禁用自动挂载，并单独移除不必要的权限。
- **假定命名空间边界能抵消集群范围的授权。** 检查所有绑定和群组主体所产生的累加权限。
:::

:::exam-lens 考试重点
- 区分 Kubernetes 身份验证与 RBAC 授权。
- 对命名空间级权限选择 Role 和 RoleBinding，并识别集群范围绑定更广的权限范围。
- 根据 API 组、资源、动词和范围评估规则，而不是依据其名称判断。
- 在确定有效访问权限之前，追踪 Pod 的服务账户与所有适用绑定之间的关系。
- 更改后使用允许和拒绝的授权检查来验证最小权限。
:::

```oca-lab
{
  "id": "cks-022-rbac-review",
  "title": "解决审计身份绑定问题",
  "type": "branch",
  "start": "identity",
  "nodes": {
    "identity": {
      "prompt": "请求由 audit-viewers 发出，但 RoleBinding 的主体是 audit-readers。该 Role 仅授予对 ConfigMap 的 get 权限。下一步应做出什么管理决策？",
      "choices": [
        {
          "label": "核对经过身份验证的组映射；如果该身份已获批准，则更正绑定主体。",
          "verdict": "best",
          "next": "scope",
          "outcome": "正在核实身份不匹配问题，然后再更改权限。",
          "explain": "RoleBinding 授权给其中列出的主体。先确认可信的身份映射，再绑定预期的组。"
        },
        {
          "label": "向 Role 添加通配符动词和资源，使请求成功。",
          "verdict": "avoid",
          "outcome": "审查中否决了扩大权限的做法。",
          "explain": "扩大规则无法修复主体不匹配，还会暴露其他 API 资源。"
        }
      ]
    },
    "scope": {
      "prompt": "已确认绑定已更正。分析员需要检查 reports 命名空间中的 ConfigMap，且没有使用 Secret 的需求。最终应应用什么权限范围？",
      "choices": [
        {
          "label": "将命名空间 Role 绑定到经过验证的组，仅授予其在 reports 中对 ConfigMap 的 get 权限。",
          "verdict": "best",
          "outcome": "分析员只能在 reports 中执行已批准的查询。",
          "explain": "命名空间 Role 和 RoleBinding 明确限定了资源和命名空间范围。"
        },
        {
          "label": "临时授予 cluster-admin，并在工单关闭后移除。",
          "verdict": "avoid",
          "outcome": "拒绝了临时提升权限的提议。",
          "explain": "临时授予广泛访问权限会造成不必要的暴露，完成所述只读任务并不需要这种权限。"
        }
      ]
    }
  }
}
```

## 总结

- 经过身份验证的主体及其有效权限，是 API 请求中两个不同的组成部分。
- Role 授予命名空间级规则；绑定将主体连接到权限集。
- RBAC 授权会累加，因此要审查适用于用户、群组或服务账户的所有绑定。
- 专用服务账户有助于隔离 API 需求不同的工作负载。
- 如果进程不需要 API 凭据，请禁用令牌自动挂载并移除未使用的 RBAC 授权。
- 每次更改访问权限后，都要以预期主体身份验证允许和拒绝的操作。
