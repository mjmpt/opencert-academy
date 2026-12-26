---
id: cks-l-014
exam: cks
exam_version: CKS Curriculum v1.37; exam environment Kubernetes v1.37
objective_ids:
- cks-2.2
lang: zh-hans
title: 为 API 客户端分配专用服务账户和有时限的令牌
summary: 为实际 API 任务创建工作负载身份，只授予必需的 RBAC 权限，并优先使用投射的短期凭据。
origin: ai-draft
sources:
- url: https://kubernetes.io/docs/concepts/security/service-accounts/
  title: Service account permissions
  checked: '2026-12-13'
  expect:
  - grant the minimum permissions required
- url: https://kubernetes.io/docs/reference/access-authn-authz/service-accounts-admin/
  title: Managing Service Accounts (Kubernetes)
  checked: '2026-12-13'
  expect:
  - The kubelet fetches time-bound tokens using the TokenRequest API
  - using TokenRequest to obtain short-lived API access tokens is recommended instead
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
某物流平台在 `dispatch` 命名空间中运行一个控制器。它监视由独立维护进程创建的 Job，并更新自身自定义资源的状态。该控制器目前使用命名空间默认账户，某个旧版部署还挂载了手动创建的令牌 Secret。集群安全团队需要为其设置具有最低必要 API 访问权限的独立身份，并制定旧凭据的迁移计划。
:::

## 需要了解的内容

### 区分身份、权限和凭据

ServiceAccount 是在 Pod 中运行的进程或外部客户端所使用的身份。创建账户本身不会授予应用权限。绑定会将该身份关联到 Role 或 ClusterRole，其中列出了允许访问的 API 组、资源和动词。随后，Pod 必须通过 `spec.serviceAccountName` 选择该账户。这是三个不同的决定：进程是谁、它可以做什么，以及它如何证明自己的身份。

对于具有明确 API 用途的工作负载，应使用专用 ServiceAccount。这样可以避免让无关应用共用一个身份。如果多个工作负载共享一个账户，那么所有能够访问其凭据的 Pod 都具有相同的有效 API 身份，因此更难追踪操作来源和控制安全事件的影响范围。独立身份有助于缩小绑定权限并使日志更清晰。它无法隔离工作负载免受命名空间内的其他风险，因此还应配合适当的 Pod 和命名空间控制措施。

RBAC 权限是累加的。Role 授予命名空间范围内的访问权限，并通过 RoleBinding 绑定。RoleBinding 也可以引用 ClusterRole，同时将授权范围限制在该 RoleBinding 所属的命名空间内。ClusterRoleBinding 则会将其 ClusterRole 的权限授予整个集群。应选择满足任务要求的最小范围。已知确切 API 需求时，应避免使用通配符资源和动词。`get`、`list` 和 `watch` 是不同的动词。监视 Job 的控制器通常需要相应的读取动词，而更新状态则需要该 API 的 status 子资源和写入动词。请核实应用实际使用的 API 组和资源名称。

### 优先使用自动管理的投射凭据

在当前版本的 Kubernetes 中，kubelet 通过 TokenRequest API 获取短期 ServiceAccount 令牌，并通过投射卷将令牌提供给 Pod。令牌可以轮换；绑定的令牌会在 Pod 或 ServiceAccount 删除后失效。令牌在有效期内仍属于敏感信息。不要记录令牌、将其复制到工单中，或将其打包进镜像。

手动创建包含 ServiceAccount 令牌的 Secret 是一种旧式做法。这类令牌可能长期有效，也不会像自动投射的凭据那样轮换。Kubernetes 文档建议使用 TokenRequest 来实现短期 API 访问。某些集成可能仍然需要外部获取的令牌或非标准受众。在这种情况下，应申请具有明确合理有效期和受众的令牌，妥善保护其传递过程，并记录撤销和续期方式。不要仅仅因为旧教程中有这种做法，就创建长期有效的令牌 Secret。

受众用于标识令牌的预期接收方。面向 Kubernetes API 的令牌不应随意重复用于无关服务。验证应用时，应使用预期受众和适当的验证机制。较短的过期时间可以限制暴露时长，但令牌有效期间，其 RBAC 权限不会因此降低。仍然必须遵循最小权限授权原则。

### 比较角色和令牌的选择

| 选择 | 范围或有效期 | 适用情况 | 检查要点 |
|---|---|---|---|
| Role 加 RoleBinding | 命名空间范围的权限 | 控制器操作命名空间资源 | 检查 API 组、资源、动词和命名空间 |
| ClusterRole 加 RoleBinding | 对命名空间资源而言，ClusterRole 规则受绑定所在命名空间限制 | 在一个命名空间中重复使用经过审核的规则集 | 确认使用的是 RoleBinding，而不是 ClusterRoleBinding |
| ClusterRoleBinding | 将 ClusterRole 中的规则授权到整个集群 | 任务确实需要集群范围的访问权限 | 要求明确说明理由，并审核通配符规则 |
| 投射令牌 | 自动管理的短期凭据 | Pod 需要使用其服务账户身份 | 保护挂载的令牌并验证受众 |
| 手动创建的令牌 Secret | 除非另行管理，否则属于持久凭据 | 特定旧版集成要求使用 | 记录存储、轮换和移除计划 |

## 实际工作方式

平台团队要求控制器负责人列出所有 API 操作。最终形成一份简明的权限矩阵：读取 `maintenance` 中的 Job、更新 `dispatch` 中的 `dispatches/status` 子资源，以及不访问 Secret。团队会在编写 RBAC 前，先在测试集群中确认实际 API 组和状态行为。以下示例展示了身份与授权的分离；请根据已安装控制器提供的 API 调整资源名称。

```yaml
apiVersion: v1
kind: ServiceAccount
metadata:
  name: dispatch-controller
  namespace: dispatch
---
apiVersion: rbac.authorization.k8s.io/v1
kind: Role
metadata:
  name: dispatch-status-writer
  namespace: dispatch
rules:
- apiGroups: ["delivery.example.invalid"]
  resources: ["dispatches/status"]
  verbs: ["get", "update", "patch"]
---
apiVersion: rbac.authorization.k8s.io/v1
kind: RoleBinding
metadata:
  name: dispatch-status-writer
  namespace: dispatch
subjects:
- kind: ServiceAccount
  name: dispatch-controller
  namespace: dispatch
roleRef:
  apiGroup: rbac.authorization.k8s.io
  kind: Role
  name: dispatch-status-writer
```

示例中的 API 组仅用于说明，并非声称它属于标准 Kubernetes API。控制器还需要对另一个命名空间中的 Job 进行只读访问。可以在 `maintenance` 中创建 Role，并在该命名空间中创建 RoleBinding，将其主体设为 `dispatch` 中的 `dispatch-controller` ServiceAccount。绑定应创建在授予访问权限的命名空间中。这样就不必仅为跨越一个命名空间边界而授予控制器集群范围的权限。

Deployment 会选择该账户。启用了标准自动挂载功能时，Kubernetes 会向 Pod 提供投射凭据。如果应用中的某个边车容器不需要访问 API，应配置 Pod，使令牌不挂载到该容器，或者将该边车容器拆分为凭据需求不同的独立工作负载。检查哪些容器能够读取共享的 Pod 卷；Pod 身份不会自动按容器隔离。

```yaml
spec:
  serviceAccountName: dispatch-controller
  containers:
  - name: controller
    image: registry.example.invalid/dispatch/controller:v4
```

在受控环境中应用清单后，使用确切的服务账户名称和命名空间检查授权。测试每项必需操作以及有代表性的禁止操作。`kubectl auth can-i` 用于检查请求身份是否获得授权；它不能证明控制器的令牌已存在、有效，或能被具有外部受众的服务接受。检查运行中 Pod 的卷挂载和应用日志，但不要打印凭据内容。

```sh
kubectl auth can-i list jobs --as=system:serviceaccount:dispatch:dispatch-controller -n maintenance
kubectl auth can-i get secrets --as=system:serviceaccount:dispatch:dispatch-controller -n dispatch
kubectl get rolebindings -n maintenance
kubectl get pod -n dispatch -l app=dispatch-controller -o yaml
```

迁移时，先部署新身份和绑定，再更新控制器的 Pod 模板。验证就绪状态、预期的 API 调用，以及与任务无关的调用会被拒绝。新 Pod 健康运行后，移除旧 Secret 引用和任何过时绑定。搜索清单和部署配置中的旧 Secret 名称，避免后续部署再次引入该 Secret。如果旧凭据曾暴露在集群外，应将其视为凭据安全事件，并遵循集群的令牌失效流程。


:::warning 常见问题
- **误以为创建账户就会授予访问权限。** 绑定适当的 Role，并测试最终权限。
- **为命名空间任务使用 ClusterRoleBinding。** 如果每个所需命名空间中的 RoleBinding 已足够，应优先使用 RoleBinding。
- **为图方便而授予对 Secret 的 `list` 权限。** 明确应用需要访问的具体资源和执行的操作。
- **误以为短期令牌没有风险。** 在令牌有效期间保护它，并限制该身份的 RBAC 权限。
- **误以为 Pod 所在命名空间中的 RoleBinding 适用于另一个命名空间。** 应在需要访问命名空间资源的地方创建绑定。
- **迁移后仍保留旧令牌 Secret。** 移除引用和绑定，并确认没有工作负载仍依赖该 Secret。
:::

:::exam-lens 考试重点
- 说明为什么 ServiceAccount 需要先有绑定，才能获得额外的 RBAC 权限。
- 根据 API 任务的访问范围，选择 RoleBinding 或 ClusterRoleBinding。
- 认识到投射的 TokenRequest 令牌是 Pod 首选的短期凭据模式。
- 识别出手动创建的长期有效令牌 Secret 属于需要明确说明理由的旧式做法。
:::

:::predict 控制器可以 get 一个指定的 ConfigMap，但其 list 请求仍返回 forbidden。Role 使用 resourceNames 限制到该 ConfigMap，而请求没有字段选择器。应如何处理？
如果控制器可以针对一个已知对象运行，就使用带对象名称的 get；否则，使用匹配的 metadata.name 字段选择器限制 list，并核实客户端发出的准确请求。仅有 resourceNames 规则并不能让未受约束的集合 list 请求成功。
:::

```oca-lab
{
  "id": "cks-l-014-admin-branch",
  "type": "branch",
  "title": "处理受名称限制的 RBAC 请求",
  "prompt": "根据提供的管理证据，选择范围明确且有依据的决策。",
  "start": "request",
  "nodes": {
    "request": {
      "prompt": "控制器需要一个已知的 ConfigMap，却发送了未受约束的 list 请求。首先应检查什么？",
      "choices": [
        {
          "label": "确定带对象名称的 get 是否可行；否则使用匹配的 metadata.name 字段选择器，并核实实际请求。",
          "next": "verify",
          "verdict": "best",
          "outcome": "请求符合对象限制",
          "explain": "规则必须与请求形式相匹配。指定名称的 get 或匹配的选择器都能保持范围精确。"
        },
        {
          "label": "移除 resourceNames，并授予对所有 ConfigMap 执行 list 的权限。",
          "verdict": "avoid",
          "outcome": "访问范围超出工单需求",
          "explain": "问题只涉及一个对象，没有依据支持命名空间范围的列表访问。"
        }
      ]
    },
    "verify": {
      "prompt": "选定的请求可以成功读取目标 ConfigMap。应如何完成控制器变更？",
      "choices": [
        {
          "label": "添加通配符动词，以覆盖控制器未来可能发生的变化。",
          "verdict": "avoid",
          "outcome": "加入了没有依据的权限",
          "explain": "未来行为需要单独审查。当前证据不支持通配符权限。"
        },
        {
          "label": "确认返回目标对象、未暴露无关 ConfigMap，并记录请求和规则。",
          "verdict": "best",
          "outcome": "成功和边界都已检查",
          "explain": "正向和负向检查能够验证配置的名称限制。"
        }
      ]
    }
  }
}
```

## 总结

- 在可行时，为每个使用 API 的工作负载分配专用 ServiceAccount。
- 创建绑定前，明确 API 组、资源、动词和命名空间。
- 使用满足任务要求的最小绑定范围。
- 投射的 TokenRequest 凭据有效期较短，并由 Kubernetes 自动管理。
- 妥善保密令牌，并在迁移后移除过时的静态凭据。
