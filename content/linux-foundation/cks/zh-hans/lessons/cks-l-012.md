---
id: cks-l-012
exam: cks
exam_version: CKS Curriculum v1.37; exam environment Kubernetes v1.37
objective_ids:
- cks-2.1
lang: zh-hans
title: 审计绑定并确认有效访问边界
summary: 沿着 RBAC 绑定追踪身份，并在考虑命名空间和资源范围的前提下测试访问权限。
origin: ai-draft
sources:
- url: https://kubernetes.io/docs/reference/access-authn-authz/rbac/
  title: RoleBinding scope
  checked: '2026-12-13'
  expect:
  - A RoleBinding grants permissions within a specific namespace
- url: https://kubernetes.io/docs/reference/access-authn-authz/authorization/
  title: Authorization modules
  checked: '2026-12-13'
  expect:
  - When multiple authorization modules are configured, each is checked in sequence
- url: https://kubernetes.io/docs/concepts/security/rbac-good-practices/
  title: RBAC wildcard permissions
  checked: '2026-12-13'
  expect:
  - Avoid providing wildcard permissions when possible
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
某托管 Kubernetes 提供商承载着一家媒体公司的生产和预发布命名空间。审计期间，一名工程师发现部署自动化组可以更新生产环境中的工作负载，尽管其服务账号原本只用于预发布环境。预发布环境中的直接 RoleBinding 看起来正确，因此团队需要先追踪继承的组成员关系、集群范围的绑定和间接访问路径，再更改权限。
:::

## 需要了解的内容

### 有效访问权限是所有授权的并集

Kubernetes RBAC 是累加式的。只要适用规则授予了某项权限，请求就会被允许。RBAC 没有拒绝规则可以撤销其他角色授予的权限。这意味着，范围精确限定的 RoleBinding 并不能抵消范围更广的 ClusterRoleBinding。审计必须考虑适用于已认证用户及其组的所有规则，包括由其他平台团队或已安装组件创建的授权。

从 API 服务器看到的准确身份开始检查。人类用户可能通过外部身份验证系统接入，并带有用户名和多个组。工作负载使用包含其命名空间和名称的 ServiceAccount 身份。绑定中的主体必须与该身份匹配。拼写错误或意外的组声明可能导致绑定不起作用，而多个部门共用的常见组可能使授权覆盖到超出预期的人员。

绑定中的 roleRef 用于标识 Role 或 ClusterRole。主体列表用于标识谁会获得这些权限。Kubernetes 不允许修改现有绑定的 roleRef 来指向其他角色；这类变更需要通过受控的替换操作完成。这种不可变性有助于避免悄然改变现有授权的含义，但也意味着自动化应明确管理替换操作，并审查最终的主体和范围。

### 命名空间范围不等于资源范围

Role 和 RoleBinding 在命名空间内运行。Role 规则可以针对该命名空间中的命名空间级资源。ClusterRole 也可以为集群级资源（如 Nodes）或非资源端点定义规则。ClusterRoleBinding 是集群范围的分配机制。引用 ClusterRole 的 RoleBinding 只会在该 RoleBinding 所属的命名空间内应用该角色的命名空间级权限，不会将命名空间级权限变为集群范围的访问权限。

有些权限会产生间接权限。创建 Pod 的权限可能允许用户在命名空间中以某个 ServiceAccount 身份运行 Pod，但还要受其他控制措施约束。创建或更新工作负载的权限同样可能允许用户选择某个 ServiceAccount。如果该账号拥有特权，工作负载的创建者就可能行使这些权限。因此，审查敏感访问时，除了针对敏感资源的直接 `get` 规则，还必须检查谁能创建工作负载，以及这些工作负载可以使用哪些 ServiceAccount。

### 封闭权限提升路径

RBAC 在授予权限方面设有防护措施。创建或更新角色和绑定本身就可能很敏感。能够绑定权限更强角色的用户可能扩大访问范围。能够授予自己并不拥有的权限的用户可能跨越边界。管理员应限制这些操作动词，并检查谁可以修改角色定义、绑定和准入控制。

通配符会让权限随着时间推移变得难以预测。针对所有资源或所有操作动词的条目，可能覆盖角色获批时尚不存在的未来 API。应优先使用明确的列表，并定期审查。内置角色可以作为有用的起点，但要检查其规则，并确认其范围适合预期任务。`view`、`edit` 或 `admin` 等名称不能代替对敏感资源和权限提升路径的检查。

## 实际运作方式

审计团队记录受影响的身份、操作、资源和命名空间。团队首先列出 RoleBinding 和 ClusterRoleBinding 中的主体，然后通过每个 roleRef 找到对应规则。以下命令可以生成初步清单，但不会自动说明外部身份提供商中的组成员关系，因此团队会将命令输出与提供商的身份记录进行比对。

```sh
kubectl get rolebindings,clusterrolebindings -A -o wide
kubectl get role,clusterrole -A
kubectl describe rolebinding deploy-bot -n staging
kubectl describe clusterrolebinding platform-operators
kubectl get clusterrole workload-maintainer -o yaml
```

假设 `deploy-bot` 是 `staging` 中的一个 ServiceAccount，预期组为 `release-automation`。`staging` 中的 RoleBinding 可能会授予一个 ClusterRole，该角色包含在预发布环境中更新 Deployment 的权限。如果 ClusterRoleBinding 还将 `release-automation` 绑定到权限范围更广的角色，该组成员就可能拥有生产环境访问权限。应检查 ClusterRoleBinding 中的主体，而不能只看 RoleBinding 的名称。名称只是描述性标签，不能强制实施边界。

接下来，使用该身份测试有代表性的操作。模拟 ServiceAccount 身份时，使用完整的 Kubernetes 用户名格式，并确保执行测试的操作员有权模拟该身份。对生产环境更新访问的检查结果为肯定，说明存在一项授权，但无法指出是哪条绑定提供了该权限。追踪每项适用授权，确定应删除或缩小哪一项。

```sh
kubectl auth can-i update deployments -n production \
  --as=system:serviceaccount:staging:deploy-bot
kubectl auth can-i update deployments -n staging \
  --as=system:serviceaccount:staging:deploy-bot
kubectl auth can-i create rolebindings -n production \
  --as=system:serviceaccount:staging:deploy-bot
kubectl auth can-i get secrets -n production \
  --as=system:serviceaccount:staging:deploy-bot
```

将观察到的结果与预期矩阵进行比较。部署身份可能需要在预发布环境中更新 Deployment，但在生产环境中不应拥有任何权限，也不应有创建 RoleBinding 或读取 Secret 的权限。如果生产环境测试返回允许，应检查所有直接授权和通过组获得的授权。删除某个 ClusterRoleBinding 可能会影响其他团队，因此更改前要列出它的所有主体和使用者。然后通过经过审查的变更创建或调整范围精确限定的命名空间级 Role 和 RoleBinding。

更改后，重新进行允许和拒绝检查。还要与工作负载负责人一起测试一项实际的非敏感工作流。授权成功并不能保证准入策略、API 验证或控制器会接受该操作。记录所用的身份字符串、命令、上下文、命名空间和结果，以便后续审计可以重现检查。运行清单命令或修改对象前，先检查当前 kubeconfig 上下文，因为即使命令本身正确，在错误的集群上运行也可能造成严重影响。

### 查看常见的范围组合

| 定义 | 分配方式 | 命名空间级规则的适用范围 |
|---|---|---|
| Role | RoleBinding | 一个命名空间 |
| ClusterRole | RoleBinding | 一个命名空间 |
| ClusterRole | ClusterRoleBinding | 跨命名空间 |
| Role | ClusterRoleBinding | 无效组合 |

此矩阵适用于命名空间级规则；ClusterRole 也可以包含集群级资源。不要根据角色名称推断结果。应查看其规则和绑定类型。为确保审计结果可靠，应同时记录对象范围和主体范围：一个组可能包含许多用户，而 ServiceAccount 主体则由命名空间和账号名称确定。

:::warning 常见问题
- **只检查一个 RoleBinding。** RBAC 授权会通过绑定累加，因此还要检查集群范围和命名空间级的分配。
- **认为角色名称决定范围。** 绑定类型和命名空间决定命名空间级规则的适用范围。
- **把一次拒绝检查当作所有身份的证据。** 应针对实际请求使用的准确用户名或组进行测试。
- **忽略 ServiceAccount 的间接使用。** 检查谁能创建工作负载，以及这些工作负载可以选择哪些账号。
- **未进行影响分析就删除共享绑定。** 更改可复用授权前，列出所有主体和工作负载负责人。
- **保留权限提升操作动词。** 审查谁可以创建或修改角色和绑定，其重要性不亚于审查数据访问权限。
:::

:::exam-lens 考试重点
- 沿着主体追踪 roleRef 规则和绑定范围。
- 说明 RBAC 权限为何会累加，以及范围较窄的授权为何不能撤销范围较广的授权。
- 区分指向 ClusterRole 的 RoleBinding 和 ClusterRoleBinding。
- 识别工作负载和绑定权限可能构成的间接特权路径。
- 针对准确的身份和命名空间验证允许和拒绝的请求。
:::

:::predict 预发布环境中的 RoleBinding 指向 deploy-bot，但审计记录显示生产请求身份为 system:serviceaccount:prod:deploy-bot，且组声明中包含 release-operators。一个 ClusterRoleBinding 授予该组更新 Deployment 的权限。什么解释了生产环境中的访问？
ClusterRoleBinding 适用于匹配的 release-operators 组，因此预发布环境的 RoleBinding 并不会限制另一项独立的生产授权。确认经过身份验证的组，然后由绑定所有者移除或缩小非预期主体的授权范围，并验证两个命名空间中的有效访问权限。
:::

```oca-lab
{
  "id": "cks-l-012-admin-branch",
  "type": "branch",
  "title": "审查生产 RBAC 范围",
  "prompt": "根据提供的管理证据，选择范围明确且有依据的决策。",
  "start": "binding",
  "nodes": {
    "binding": {
      "prompt": "生产请求身份包含 release-operators，而一个 ClusterRoleBinding 授予该组更新 Deployment 的权限。审计人员应怎么做？",
      "choices": [
        {
          "label": "删除预发布 RoleBinding，因为它是唯一已经审查过的绑定。",
          "verdict": "avoid",
          "outcome": "生产授权仍然存在",
          "explain": "证据指向另一项集群范围授权。删除预发布访问可能破坏有效工作，却无法修复生产访问。"
        },
        {
          "label": "确认绑定所有者和组成员关系，缩小或移除非预期的生产主体，然后测试预发布允许、生产拒绝。",
          "next": "verify",
          "verdict": "best",
          "outcome": "已处理有效授权",
          "explain": "匹配的组和 ClusterRoleBinding 解释了生产访问。应验证预期范围和禁止范围。"
        }
      ]
    },
    "verify": {
      "prompt": "更改后，预发布更新成功，生产更新被拒绝。审计记录应包含什么？",
      "choices": [
        {
          "label": "记录身份声明、绑定变更，以及成对的允许和拒绝授权结果。",
          "verdict": "best",
          "outcome": "边界有证据支持",
          "explain": "记录将观察到的身份与已修正授权及两个范围的结果关联起来。"
        },
        {
          "label": "只记录一条生产命令失败。",
          "verdict": "avoid",
          "outcome": "结果无法复现",
          "explain": "单次失败缺少身份和请求上下文。应保留绑定信息和成对测试证据。"
        }
      ]
    }
  }
}
```

## 总结

- 有效 RBAC 访问权限来自所有适用于用户及其组的授权。
- 绑定的类型和命名空间决定命名空间级权限的适用范围。
- ClusterRole 规则可以描述集群级资源，而绑定负责分配这些规则。
- 创建工作负载和管理绑定可能暴露间接特权路径。
- 授权检查可以验证特定请求，而追踪授权可以解释权限来源。
- 变更审查应测试预期访问权限，并确认必须保持封闭的边界。
