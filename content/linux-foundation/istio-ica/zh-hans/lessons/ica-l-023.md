---
id: ica-l-023
exam: istio-ica
exam_version: ICA curriculum released 2025-08-12
objective_ids:
- istio-ica-security-1
lang: zh-hans
title: AuthorizationPolicy 作为工作负载访问边界
summary: 使用 AuthorizationPolicy 定义哪些主体可以访问哪些工作负载操作，然后在扩大其范围之前验证生效的策略。
origin: ai-draft
sources:
- url: https://istio.io/latest/docs/reference/config/security/authorization-policy/
  title: Authorization Policy Reference (Istio)
  checked: '2026-12-13'
  expect:
  - AuthorizationPolicy
- url: https://istio.io/latest/docs/tasks/security/authorization/authz-http/
  title: Authorization for HTTP traffic (Istio)
  checked: '2026-12-13'
  expect:
  - AuthorizationPolicy
  - principals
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
一家区域性支付公司已将其结账 API 部署在 Istio ingress gateway 后面。安全审查发现，集群中任何经过身份验证的服务账号都可以调用管理退款端点。团队需要一条限定工作负载范围的规则，允许 billing 身份读取和更新退款，同时保留一条范围狭窄的健康探测路径。
:::

## 需要了解的内容

### 身份验证和授权回答不同的问题

身份验证用于确定请求的属性，例如通过双向 TLS 建立的工作负载身份，或经验证的 JSON Web Token 中携带的声明。授权会根据策略评估这些属性，并决定特定操作是否可以访问选定的工作负载。策略无法创建请求本身不具备的身份。如果规则引用了数据平面无法确定的主体，则匹配会失败；在允许策略管辖该工作负载时，访问将被拒绝。

Istio 使用 `AuthorizationPolicy` 资源表达工作负载访问控制。其 selector 根据 pod 标签识别策略所在命名空间中的工作负载。因此，带有 selector 的策略会受到命名空间位置和标签准确性的影响。没有 selector 的命名空间范围策略适用于该命名空间中的工作负载。网格范围策略放置在根命名空间中，且没有工作负载 selector。从狭窄范围开始：位置错误的宽泛策略可能影响许多服务，而过窄的 selector 可能使预期工作负载不受规则约束。

### 操作和策略评估

支持的操作包括 `ALLOW`、`DENY`、`AUDIT` 和 `CUSTOM`。当工作负载存在允许策略时，`ALLOW` 策略会定义获准的请求。如果至少有一条允许策略适用，请求必须匹配某条允许规则。如果没有任何规则匹配，则请求会被拒绝。`DENY` 策略会拒绝匹配的请求，匹配的拒绝规则优先于允许规则。`AUDIT` 会将匹配的请求标记为审核对象，前提是代理和审核提供程序支持此功能；它本身不会授予或拒绝访问。`CUSTOM` 会将决策委托给网格中配置的外部授权提供程序。

当工作负载没有适用的允许或拒绝策略时，Istio 默认允许流量。引入第一条 `ALLOW` 策略会改变该工作负载的安全状态：未被允许规则涵盖的请求会被拒绝。这是部署过程中常见的隐患。在应用限制性规则之前，应梳理调用方、健康检查、遥测路径和网关流量。一条看似增加权限的策略，实际上可能会为所有未匹配到选定工作负载的请求启用默认拒绝。

### 匹配字段和请求属性

规则可以匹配源属性、请求操作属性和条件。源字段包括主体和命名空间。操作字段包括 HTTP 方法、路径和主机，前提是这些属性可用。条件可以比较其他请求属性，例如 JWT 声明。缺失的属性不会自动匹配某个值。例如，只有代理将请求识别为 HTTP 时，才能匹配 HTTP 方法和路径。对于不透明的 TCP 流量，HTTP 属性并不存在，因此应使用该协议可用的属性来设计策略。

一条规则由 `from`、`to` 和 `when` 约束组合而成。同一列表中的约束通常表示可选条件，而同一规则中的各部分会组合生效。策略中的多条规则表示可选条件。编辑列表时务必准确：添加第二个 `from` 项可能会扩大可访问资源的主体范围，而不是要求两个身份同时满足。若所需权限是彼此独立的可选项，请使用不同规则；若源和操作约束都必须满足，请将它们组合在同一规则中。

`action` 会影响空规则内容或省略规则内容时的行为，因此不要依赖隐含意图。明确指定操作，并使用经过审慎设计的 selector。命名空间和标签范围是安全决策的一部分，而不只是组织元数据。

### 拒绝和故障排查

授权拒绝会显示在代理处，不一定会记录在应用日志中。客户端可能收到 HTTP 403，而应用根本没有收到请求。检查策略选择了哪些工作负载标签，确认请求协议，并检查代理配置和日志。`istioctl analyze` 可以检测某些配置问题，但语法有效的策略仍可能表达错误的业务规则。测试允许的请求以及必须拒绝的请求。

采用分阶段部署。在适当情况下，先应用面向审核的规则并检查观察到的调用方，然后在受控环境中引入范围狭窄的允许策略。变更记录中应包含回滚命令和预期身份列表。将通配符主体、宽泛路径和命名空间范围策略视为高影响变更，并进行明确审查。

## 实际工作方式

billing 团队在命名空间 `payments` 中为其 API pod 添加标签 `app: checkout`。命名空间 `ledger` 中名为 `billing-api` 的服务账号会调用退款端点。下面的策略仅允许该主体对 `/v1/refunds` 下的路径使用 GET 或 PATCH。它还会单独允许 kubelet 健康请求，但前提是探测请求确实通过匹配的 HTTP 路径到达选定的工作负载。在实际集群中，保留该规则前请确认探测请求的来源和路径。

```yaml
apiVersion: security.istio.io/v1
kind: AuthorizationPolicy
metadata:
  name: checkout-refunds
  namespace: payments
spec:
  selector:
    matchLabels:
      app: checkout
  action: ALLOW
  rules:
  - from:
    - source:
        principals:
        - cluster.local/ns/ledger/sa/billing-api
    to:
    - operation:
        methods: [GET, PATCH]
        paths: ["/v1/refunds", "/v1/refunds/*"]
```

操作员先在测试命名空间中应用清单，然后检查目标标签和策略：

```sh
kubectl apply -f checkout-refunds.yaml
kubectl get authorizationpolicy -n payments
istioctl analyze -n payments
kubectl logs deploy/checkout -n payments
```

`apply` 成功只表示 Kubernetes 接受了该对象。它并不能说明预期 pod 已被选中，也不能说明调用方身份已被正确识别。使用以 billing 服务账号运行的测试客户端。验证允许的 GET 和 PATCH，然后从无关主体尝试相同路径并确认请求被拒绝。还要测试不同的路径和方法。记录响应状态和相关代理日志。如果合法调用方被拒绝，请将其实际主体字符串、命名空间、服务账号、HTTP 方法和路径与规则进行比较，而不要立即扩大 selector 范围。

发生紧急情况需要回滚时，应通过相同的部署流程移除或还原策略。由于添加允许策略可能会拒绝未匹配的流量，因此回滚计划是变更的一部分。不要为了图方便而临时添加集群范围的允许规则。此类规则可能掩盖匹配错误，并暴露无关工作负载。

### 策略范围比较

| 范围 | 选择方式 | 典型用途 | 主要风险 |
|---|---|---|---|
| 工作负载策略 | 一个命名空间中的标签 | 保护单项服务 | 标签不匹配会使预期服务失去保护 |
| 命名空间策略 | 该命名空间中的所有工作负载 | 共享基线 | 未计划的服务可能继承该规则 |
| 根命名空间策略 | 未设置 selector 时覆盖整个网格 | 组织范围的防护措施 | 错误会影响许多团队 |

```oca-lab
{
  "id": "ica-l-023-authz-scope-branch",
  "type": "branch",
  "title": "验证 checkout 策略范围",
  "prompt": "根据策略和代理证据解决拒绝问题，不要扩大权限。",
  "start": "scope",
  "nodes": {
    "scope": {
      "prompt": "当前生效的 ALLOW 仅允许 billing 的 GET。允许 billing 使用 PATCH 的另一条 ALLOW 选择 app=checkout，但实际标签为 app=checkout-api。PATCH 返回 403。应修改什么？",
      "choices": [
        {
          "label": "检查命名空间、运行中的标签和被选中的工作负载，然后在已审核的策略中修正选择器，并测试允许和拒绝的调用。",
          "verdict": "best",
          "outcome": "策略已限定到预期的 Pod。",
          "explain": "标签不匹配可以解释规则为何未作用于目标。仅修正狭窄范围内的选择器可保留访问边界。",
          "next": "verify"
        },
        {
          "label": "为 payments 命名空间中的每个 principal 添加允许规则，以确保 billing 请求成功。",
          "verdict": "avoid",
          "outcome": "无关调用方也可能获得访问权限。",
          "explain": "billing 身份已匹配。宽泛授权绕过了调用方限制，却没有修复选择器。"
        }
      ]
    },
    "verify": {
      "prompt": "修正后的策略已选择 checkout Pod。需要哪些证据才能结束变更？",
      "choices": [
        {
          "label": "测试 billing 的 GET 和 PATCH，然后使用无关 principal 测试并确认请求被拒绝。记录被选中 Pod 的标签和策略修订版本。",
          "verdict": "best",
          "outcome": "允许和禁止的路径都已验证。",
          "explain": "正向和负向请求共同证明策略允许了预期操作，且没有悄然扩大访问范围。"
        },
        {
          "label": "将 billing PATCH 成功视为充分证据，并跳过负向测试。",
          "verdict": "avoid",
          "outcome": "可能漏掉意外授权。",
          "explain": "PATCH 成功仅验证了 billing。使用无关身份重复请求，确认请求被拒绝。"
        }
      ]
    }
  },
  "trademark": "Istio 是 Linux Foundation 的商标。OpenCert Academy 与 Linux Foundation 无关联，也未获其认可。"
}
```

:::warning 常见问题
- **假设策略会创建身份。** 单独配置 mTLS 或 JWT 验证，然后匹配由此得到的身份。
- **未梳理现有请求就添加 ALLOW 规则。** 对于受允许策略管辖的工作负载，未匹配的请求会被拒绝。
- **对不透明 TCP 使用 HTTP 字段。** 选择代理能够观察到的协议属性。
- **混淆可选条件和合取条件。** 多条规则会授予可选权限；将必须同时满足的约束组合在同一规则中。
- **认为应用成功就万事大吉。** 针对选定的工作负载测试允许和拒绝的请求。
:::

:::exam-lens 考试重点
- 当题目要求允许或拒绝工作负载请求时，选择 `AuthorizationPolicy`。
- 区分工作负载范围、命名空间范围和网格范围。
- 预测引入第一条 `ALLOW` 策略的影响。
- 使用代理可用的属性匹配主体和操作。
:::

:::predict payments 中生效的 ALLOW 仅允许 billing 的 GET。另一条 ALLOW 允许 cluster.local/ns/ledger/sa/billing-api 对 /v1/refunds 使用 GET 和 PATCH，但选择的是 app=checkout。实际 Pod 使用 app=checkout-api。日志确认主体和路径匹配。GET 成功，PATCH 返回 403。哪条策略的作用范围能解释差异？
selector 不匹配是最可能的原因。日志中的主体和请求操作符合预期规则，但由于已部署标签为 app=checkout-api，策略没有选中任何 checkout Pod。确认实时 Pod 标签和策略命名空间，然后通过经过审查的变更修正 selector，并测试允许和拒绝的主体。不要添加命名空间范围的 allow 规则。否则 403 也可能暗示身份不匹配，但准确的主体和操作证据表明，区别因素是策略范围。
:::

## 总结

- AuthorizationPolicy 根据访问规则评估请求属性。
- 身份验证提供身份；授权决定该身份可以执行哪些操作。
- selector 根据其命名空间中的工作负载标签限定策略范围。
- 存在适用的允许策略时，未匹配的请求会被拒绝。
- 扩大策略范围之前，先测试允许和拒绝的流量。
