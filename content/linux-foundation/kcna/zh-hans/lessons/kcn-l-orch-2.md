---
id: kcn-l-orch-2
exam: kcna
exam_version: Updated KCNA domains and competencies, effective no earlier than 2025-11-24
objective_ids:
- kcn-orch-2
lang: zh-hans
title: Kubernetes 身份与工作负载安全
summary: 区分 API 身份、RBAC 权限、Pod 准入策略和 Secret 保护。
origin: ai-draft
sources:
- url: https://kubernetes.io/docs/concepts/security/overview/
  title: Kubernetes Security Overview
  expect:
  - Authentication
  - Authorization
  - Pod Security Standards
  checked: '2026-12-12'
- url: https://kubernetes.io/docs/concepts/security/rbac-good-practices/
  title: RBAC good practices
  expect:
  - least privilege
  - RoleBindings
  - ServiceAccounts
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
一家区域零售商正在为支付对账服务准备一个新命名空间。部署团队请求一个 ServiceAccount 令牌、对 Secrets 的广泛访问权限，以及特权 Pod，因为镜像初始化步骤在当前策略下失败。平台运维人员必须确定哪些 Kubernetes 安全控制分别适用于这些请求，并在发布窗口前提出范围有限且可测试的变更。
:::

## 需要了解的内容

### 身份、身份验证和授权

Kubernetes 将证明身份与决定该身份可以执行哪些操作分开处理。身份验证根据提交给 API server 的凭据识别人或工作负载。授权则依据已配置的策略评估请求。即使用户成功通过身份验证，如果适用策略不允许其对该资源执行相应动词，仍可能收到 Forbidden 响应。理解这一区别有助于运维人员排查访问问题，而不必一开始就授予广泛权限。

Kubernetes 没有在其 API 中定义通用用户对象。人类身份通常由外部身份提供商或证书配置提供。工作负载则使用 ServiceAccounts 作为集群内的身份。Pod 可以使用 ServiceAccount 发出 API 请求，但仅仅分配身份并不会赋予有用的权限。授权来自适用于该身份的绑定和角色。

RBAC 使用 Role 和 ClusterRole 描述允许的操作，并使用 RoleBinding 和 ClusterRoleBinding 将主体关联到这些权限。Role 的作用域是命名空间。ClusterRole 可以描述集群范围的权限，也可以通过命名空间级 RoleBinding 重用权限。即使 RoleBinding 引用了 ClusterRole，它授予的权限也仅在该 RoleBinding 所属的命名空间内生效。ClusterRoleBinding 则将其引用的权限授予整个集群。因此，绑定的作用域和角色名称同样重要。

RBAC 规则通常会指定 API 组、资源和动词。例如，`get`、`list` 和 `watch` 是读取操作，而 `create`、`update`、`patch` 和 `delete` 可以更改状态。如果明确的资源和动词集合已足够，就应避免使用通配符。允许对 Pod 执行 `get` 的规则不会自动允许读取 Secret 对象。不过，如果用户可以创建挂载 Secrets 的 Pod，创建 Pod 就可能间接暴露 Secrets。要审查实际工作流程，而不只是直接 API 调用。

### 工作负载身份与 ServiceAccount 令牌

Pod 使用其 Pod 规范中指定的 ServiceAccount。如果没有指定账号，Kubernetes 会分配该命名空间的 `default` ServiceAccount。对于不调用 Kubernetes API 的工作负载，这个默认身份很方便。但不应为了方便而给它添加权限，并将其当作共享应用身份，因为命名空间内其他无关 Pod 也可能继承该身份。

现代 Kubernetes 可以向 Pod 提供短期有效的投射式 ServiceAccount 令牌。这些令牌绑定到受众，并由 kubelet 轮换。Pod 的投射令牌卷与手动创建的、基于 Secret 的长期令牌不同。对于不需要 API 访问的工作负载，可在 ServiceAccount 或 Pod 上设置 `automountServiceAccountToken: false`，以禁用自动令牌挂载。如果工作负载需要 API 访问，应为其分配专用 ServiceAccount 和范围有限的 RBAC，然后验证它实际发出的请求。

令牌是凭据，不是授权策略。将令牌复制到清单或工单中会带来凭据泄露风险，也无法解决缺少 RoleBinding 的问题。应保护令牌材料，避免将其打印到日志中，并尽可能使用平台支持的身份集成。如果 ServiceAccount 没有匹配的权限，即使令牌有效，它发出的 API 请求也应失败。

### 准入与 Pod 安全

在准入控制决定是否接受 API 请求之前，会先进行身份验证和授权。准入控制器可以验证或变更对象。Pod Security Admission 使用命名空间级别的标签来执行、审计和警告 Pod Security Standards。除了不施加限制的 Privileged 配置文件外，这些标准还定义了 Baseline 和 Restricted 配置文件。它们涵盖 Pod 安全设置，例如权限提升、主机命名空间、capabilities 和卷类型。

执行模式会拒绝违反策略的 Pod 请求。审计模式会记录违规情况，警告模式会向 API 客户端报告违规情况，但不会拒绝请求。团队可以先使用审计和警告标签发现不兼容的工作负载，再在完成修复后将命名空间切换为执行模式。标签中包含策略级别和版本，因此固定版本可以让不同 Kubernetes 升级版本间的策略行为更可预测。规划推出策略之前，应检查集群版本及其支持的准入配置。

Pod Security Admission 并不是完整的网络策略、镜像信任系统或运行时威胁检测器。它根据 Pod 安全上下文和相关字段控制准入。NetworkPolicy 在网络插件实现支持的情况下控制选定的网络流量。镜像来源验证和漏洞策略可能需要单独的准入集成。安全由多个层次构成，每种机制解决的问题都不同。

### Secrets 与命名空间边界

Kubernetes Secret 对象保存密码、令牌或密钥等值。清单中的 Base64 编码并不等于加密。应通过 RBAC 限制对 Secrets 的访问，集群运维人员还应考虑对后端数据存储启用静态加密。避免将 Secret 值放入命令历史、问题评论或渲染后的诊断输出中。命名空间提供了有用的策略作用域，但它本身无法阻止获准的集群级主体读取跨命名空间的对象。

应仔细审查访问路径。可以在命名空间中创建 Pod 的用户，可能设法让 Pod 使用某个 Secret，即使该用户无法通过 API 直接读取它。可以创建或修改 RoleBinding 的用户，可能获得授予额外权限的能力，具体取决于 RBAC 的权限提升检查和现有权限。只授予部署工作流程所需的操作，并使用目标身份进行测试。

## 实际工作方式

运维人员首先将发布工作分成身份和准入两类问题。该应用只调用外部支付端点，因此没有理由调用 Kubernetes API。它的 Pod 可以避免挂载 ServiceAccount 令牌。随后，团队检查现有绑定，并确认 Pod 是否违反命名空间当前的 Pod Security Admission 策略。

```yaml
apiVersion: v1
kind: ServiceAccount
metadata:
  name: reconciler
  namespace: payments
  automountServiceAccountToken: false
---
apiVersion: apps/v1
kind: Deployment
metadata:
  name: reconciliation-worker
  namespace: payments
spec:
  replicas: 2
  selector:
    matchLabels:
      app: reconciliation-worker
  template:
    metadata:
      labels:
        app: reconciliation-worker
    spec:
      serviceAccountName: reconciler
       automountServiceAccountToken: false
      containers:
      - name: worker
        image: registry.example.invalid/payments/worker:v4
        securityContext:
          allowPrivilegeEscalation: false
          runAsNonRoot: true
          capabilities:
            drop: ["ALL"]
```

该清单仅用于说明。在生产环境中，应使用组织的真实镜像仓库，并确认镜像支持以非 root 用户运行。有效 YAML 中的 ServiceAccount 字段应与 metadata 对齐；运维人员应在应用变更前，针对目标集群运行架构验证。Pod 级别的令牌设置明确表达了该工作负载的意图。如果未来的功能需要访问 Kubernetes API，应创建单独的工作负载身份，并授予最少权限，而不是复用命名空间范围的默认身份。

只读命令有助于检查策略和生效的绑定。使用指向目标集群的上下文，并在审查期间避免获取 Secret 数据。

```bash
kubectl config current-context
kubectl get namespace payments --show-labels
kubectl get serviceaccount reconciler -n payments -o yaml
kubectl get role,rolebinding -n payments
kubectl get clusterrole,clusterrolebinding
kubectl auth can-i get secrets -n payments --as=system:serviceaccount:payments:reconciler
kubectl auth can-i create pods -n payments --as=system:serviceaccount:payments:reconciler
```

`kubectl auth can-i` 会针对指定身份检查授权问题。它不会测试准入策略、运行时行为，也不会验证应用是否能访问外部端点。检查 Pod Security Admission 的审计和警告输出，查看 Pod 的安全上下文，并在受控环境中使用有代表性的部署进行验证。不要在没有确定具体所需内核或设备操作的情况下，通过设置 `privileged: true` 来解决初始化问题。

团队发现该工作进程没有 Kubernetes API 调用，而失败的 init 容器试图写入一个由 root 拥有的路径。正确的修复方式是调整镜像中的可写目录，并以兼容的非 root 用户运行。运维人员保留命名空间策略，验证清单，监控发布状态，并在变更工单中记录准入结果。这样可以避免将打包缺陷变成永久的集群特权。

## 对比

| 控制 | 回答的主要问题 | 作用范围或效果 | 审查示例 |
|---|---|---|---|
| 身份验证 | 谁在发出 API 请求？ | 请求身份 | 调用者是预期的用户或 ServiceAccount 吗？ |
| RBAC 授权 | 该身份能否执行此 API 操作？ | 资源、动词和绑定作用域 | reconciler 是否只能列出所需对象？ |
| Pod Security Admission | 此 Pod 规范能否进入集群？ | 命名空间策略标签和 Pod 字段 | Pod 是否请求特权模式或主机命名空间？ |
| NetworkPolicy | 哪些选定的网络连接允许通过？ | Pod 流量，取决于插件支持情况 | 工作进程是否只能访问所需服务？ |
| Secret 保护 | 谁可以检索敏感配置？ | Secret API 访问和存储保护 | 访问、加密和暴露路径是否受到控制？ |

:::warning 常见误区
- **把有效令牌当作权限。** 身份验证确立身份，RBAC 决定是否允许 API 操作。
- **给默认 ServiceAccount 添加权限。** 使用专用账号，避免无关工作负载继承应用访问权限。
- **认为命名空间就是完整的安全边界。** 检查集群范围的绑定、网络控制和间接访问路径。
- **把 Pod Security Admission 与运行时保护混为一谈。** 准入会评估对象请求，但不会检测之后发生的所有行为。
- **把 Base64 编码称为加密。** 应保护 Secret 访问，并在需要时配置存储加密。
- **用特权模式绕过不明确的错误。** 确定具体需要的 capability 或文件系统条件，并且只授予必要权限。
:::

:::exam-lens 考试重点
- 区分请求流程中的身份验证、授权和准入控制。
- 说明 Role、ClusterRole 及其绑定在作用域上的区别。
- 理解为什么工作负载应使用专用 ServiceAccount 和最小 RBAC 权限。
- 识别 Pod Security Admission 配置文件和命名空间标签的用途。
- 区分 Secret 处理和网络控制与 RBAC 权限。
:::

:::predict 支付 Pod 有有效的投射式 ServiceAccount 令牌，但列出 Secrets 的 API 请求返回 Forbidden。支付端点无需访问 Kubernetes API，命名空间还对请求特权模式的设置发出了 Pod Security Admission 警告。应先执行什么变更，才能区分身份验证、RBAC 和准入控制？
为该工作负载设置 `automountServiceAccountToken: false`，单独检查镜像初始化失败的原因后移除不必要的特权请求。有效令牌和 Forbidden 表明授权不足，但该应用没有访问 API 的需求。不要用读取 Secret 的权限处理无关的启动或准入问题。
:::

```oca-lab
{
  "id": "kcna-orch-2-payment-identity-admission",
  "type": "branch",
  "title": "区分支付工作负载身份与准入控制",
  "start": "token",
  "nodes": {
    "token": {
      "prompt": "支付进程只调用外部端点。Pod 自动挂载令牌，团队在收到 Forbidden 后要求列出 Secret 的权限。先做哪项最小范围的修正？",
      "choices": [
        {
          "label": "将默认 ServiceAccount 绑定到集群范围的 Secret 读取角色",
          "verdict": "avoid",
          "outcome": "其他 Pod 也可能获得广泛的 Secret 访问权限。",
          "explain": "Forbidden 并不能证明外部支付调用需要访问 Secret。"
        },
        {
          "label": "为此 Pod 关闭 ServiceAccount 令牌自动挂载并验证外部调用",
          "verdict": "best",
          "next": "admission",
          "outcome": "已移除闲置的 API 凭据，仍可测试实际应用路径。",
          "explain": "工作负载不需要访问 Kubernetes API。Forbidden 反映授权问题，但授予 Secret 访问权限会增加不必要的权限。"
        }
      ]
    },
    "admission": {
      "prompt": "关闭令牌挂载后仍无法启动。新 Pod 规约请求特权模式，命名空间强制策略拒绝该请求。发布负责人应怎么做？",
      "choices": [
        {
          "label": "查明初始化为何需要特权，尽量使用已批准的非特权配置",
          "verdict": "best",
          "outcome": "团队修正了被拒绝的 Pod 字段，同时保留命名空间策略。",
          "explain": "当前阻碍是准入策略。修改 RBAC 无法让被禁止的 Pod 规约通过准入。"
        },
        {
          "label": "修改 RoleBinding，允许部署团队执行更多操作",
          "verdict": "avoid",
          "outcome": "相同的 Pod 规约仍会被准入策略拒绝。",
          "explain": "提交对象的授权与对该对象的准入验证是两个独立环节。"
        }
      ]
    }
  }
}
```

## 总结

- 身份验证用于识别调用者，授权用于决定其可以执行哪些 API 操作。
- RoleBinding 将所引用的角色限制在其命名空间内；ClusterRoleBinding 授予集群范围的权限。
- 不调用 API 的工作负载不应需要自动挂载的 ServiceAccount 令牌。
- Pod Security Admission 会在准入期间根据命名空间策略评估 Pod 规范。
- Secret 编码不等于加密，命名空间名称也不能保证隔离。
