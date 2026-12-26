---
id: ica-l-024
exam: istio-ica
exam_version: ICA curriculum released 2025-08-12
objective_ids:
- istio-ica-security-2
lang: zh-hans
title: 使用 mTLS 和 JWT 对工作负载进行身份验证
summary: 为工作负载连接选择对等身份验证，为 JWT 选择请求身份验证，然后在授权规则中使用经过验证的身份声明。
origin: ai-draft
sources:
- url: https://istio.io/latest/docs/concepts/security/
  title: Istio Security (Istio)
  checked: '2026-12-13'
  expect:
  - mutual TLS
- url: https://istio.io/latest/docs/tasks/security/authentication/authn-policy/
  title: Authentication Policy (Istio)
  checked: '2026-12-13'
  expect:
  - PeerAuthentication
  - RequestAuthentication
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
某医疗平台已将其预约服务迁移到 Istio 网格中。内部服务必须仅接受来自网格工作负载的加密连接，同时，公共 API 路由还需要身份提供方颁发的签名访问令牌。运维团队必须配置这两项检查，且不能误把加密传输当作承载令牌有效的证明。
:::

## 需要了解的内容

### 对等身份和双向 TLS

双向 TLS 会对连接两端进行身份验证，并加密参与工作负载之间的流量。Istio 会为工作负载配置凭据，并在对等方建立 mTLS 连接时使用工作负载身份。`PeerAuthentication` 资源用于设置如何处理发往工作负载的入站连接。其 `mtls` 模式可以是 `STRICT`、`PERMISSIVE` 或 `DISABLE`。`STRICT` 要求使用 mTLS。`PERMISSIVE` 同时接受 mTLS 和明文连接，这有助于迁移，但不会强制每个调用方都使用加密连接。`DISABLE` 会为选定范围关闭 Istio 双向 TLS。

对等身份验证可以在网格、命名空间或工作负载范围内配置。针对特定工作负载的策略可以覆盖范围更广的策略，以作用于选定 Pod。端口级设置指的是工作负载端口，而不是可能映射到不同目标端口的服务端口。在依赖策略之前，请根据已部署的工作负载确认 Pod 标签和端口。命名空间默认设置可以建立基准，同时由范围较窄的例外在迁移期间处理旧版端点。

用于出站连接的自动 mTLS 行为有助于客户端在目标支持 mTLS 时选择 mTLS。这种客户端行为不同于入站强制执行策略。如果接收方必须拒绝明文连接，请配置有效的严格对等策略。检查生效的配置，并在可行时使用实际的明文客户端进行测试。仅加密而没有授权策略，也无法说明哪些工作负载可以调用某项操作。应将传输身份和权限视为不同的控制措施。

### JWT 请求身份验证

`RequestAuthentication` 会告知代理如何验证来自已配置颁发者的 JSON Web Token。JWT 提供方会描述颁发者，以及用于验证签名的公钥材料或远程 JWKS URI。它还可以指定令牌的预期位置，例如授权标头。有效令牌会提供请求主体和声明，供后续策略检查。

请求身份验证策略本身并不要求每个请求都提供令牌。没有令牌的请求可以通过身份验证，但不会具有 JWT 身份。无效令牌会被拒绝；但若要要求受保护端点具有有效身份，需将令牌验证与匹配已验证主体或声明的 `AuthorizationPolicy` 规则配合使用。这种分离是有意为之：身份验证用于建立可信属性；授权用于决定哪些请求必须携带这些属性，以及它们可以访问哪些内容。

不要将任意请求标头视为经过验证的声明。应匹配已配置 JWT 验证所生成的属性。限制接受的颁发者；如果策略支持受众设置，则使用正确的受众，并保护 JWKS 端点。仅有有效签名并不能证明令牌是为此 API 签发的，也不能证明其主题有权执行某项操作。

### 组合使用这两项控制

单个请求可以同时具有来自 mTLS 的工作负载身份，以及来自 JWT 的用户或应用程序身份。这些身份代表不同的参与方。mTLS 主体描述调用方工作负载。令牌则描述由签名声明表示的用户或客户端。授权可以根据信任模型使用其中一种身份或两者。例如，只有在最终用户令牌还包含获准角色时，内部网关工作负载才可能被允许访问预约 API。

请求失败时，应分别诊断每一层。TLS 握手失败通常指向对等身份验证、证书或信任配置问题。因令牌验证而被拒绝的请求通常指向颁发者、签名、密钥获取、令牌位置或令牌有效性问题。身份验证成功后收到 403，通常表示授权规则与已建立的主体、声明、方法或路径不匹配。日志和代理配置有助于区分这些原因。

避免将宽松模式作为未跟踪的永久修复方案。迁移期间，应测量仍在使用明文连接的工作负载，迁移这些工作负载，然后转为严格强制执行。将回滚计划限定在受影响的命名空间或工作负载范围内。对于令牌，应在推出变更前与身份提供方协调密钥轮换和颁发者变更。

## 实际工作方式

预约 API 在命名空间 `care` 中使用 Pod 标签 `app: appointments`。网格已签发工作负载证书。团队首先要求该服务的入站连接使用 mTLS，然后为公共 API 配置 JWT 颁发者。示例中的密钥服务器地址是文档占位符，必须替换为身份提供方实际的 JWKS 端点。

```yaml
apiVersion: security.istio.io/v1
kind: PeerAuthentication
metadata:
  name: appointments-mtls
  namespace: care
spec:
  selector:
    matchLabels:
      app: appointments
  mtls:
    mode: STRICT
---
apiVersion: security.istio.io/v1
kind: RequestAuthentication
metadata:
  name: appointment-jwt
  namespace: care
spec:
  selector:
    matchLabels:
      app: appointments
  jwtRules:
  - issuer: "https://identity.example.org/"
    jwksUri: "https://identity.example.org/.well-known/jwks.json"
    fromHeaders:
    - name: Authorization
      prefix: "Bearer "
```

单独的允许策略会要求受保护操作具备经过验证的声明。以下示例展示了声明匹配方式，不能替代对身份提供方所颁发确切声明架构的确认：

```yaml
apiVersion: security.istio.io/v1
kind: AuthorizationPolicy
metadata:
  name: appointments-read
  namespace: care
spec:
  selector:
    matchLabels:
      app: appointments
  action: ALLOW
  rules:
  - from:
    - source:
        requestPrincipals: ["*"]
    to:
    - operation:
        methods: [GET]
        paths: ["/api/appointments/*"]
    when:
    - key: request.auth.claims[role]
      values: ["scheduler"]
```

请先在非生产命名空间中应用这些资源。确认选定的 Pod，检查生成的代理配置，并发送受控请求，分别使用有效令牌、签名无效的令牌、缺少令牌的请求，以及缺少所需角色的令牌。携带有效角色的请求应到达应用程序。无效凭据应被拒绝，而缺少令牌的请求应在受保护操作的授权阶段失败。还要从网格内的工作负载测试 mTLS。在严格模式下，明文探测应失败，除非存在有意配置的端口例外。

```sh
kubectl apply -f appointment-security.yaml
kubectl get peerauthentication,requestauthentication,authorizationpolicy -n care
istioctl analyze -n care
istioctl proxy-config listeners deploy/appointments -n care
```

在生产环境推出变更之前，请确认令牌的颁发者字符串与配置值完全一致，并确认代理环境可以访问 JWKS 端点。明确密钥轮换和证书问题的运维负责人。变更期间监控预期的失败代码和代理日志。不要通过添加范围过广的允许规则来解决身份验证失败。这会掩盖发生故障的层，并可能暴露无关操作。

### 控制措施比较

| 资源或行为 | 可建立的内容 | 无法建立的内容 | 典型决策 |
|---|---|---|---|
| PeerAuthentication | 工作负载连接的入站传输模式 | 用户令牌有效性或操作权限 | 要求工作负载流量经过加密并进行双向身份验证 |
| RequestAuthentication | 存在令牌时经过验证的 JWT 属性 | 要求每个请求都包含令牌 | 验证获准的颁发者，并向策略提供声明 |
| AuthorizationPolicy | 允许哪些匹配的请求 | 单独的加密身份 | 要求满足主体、声明、方法或路径条件 |

:::warning 常见陷阱
- **将 PERMISSIVE 视为强制执行。** 它在迁移期间允许明文和 mTLS，因此客户端就绪后应切换到严格模式。
- **认为 RequestAuthentication 会要求提供令牌。** 应配合要求经过验证的请求主体或声明的授权规则使用。
- **将 JWT 身份与工作负载身份混为一谈。** 它们代表不同的参与方和信任来源。
- **配置服务端口而非工作负载端口。** 对于任何端口级例外，都要验证目标 Pod 端口。
- **只排查应用程序。** TLS 或 JWT 拒绝可能发生在代理中，请求尚未到达容器。
:::

:::exam-lens 考试重点
- 为入站工作负载 mTLS 模式选择 PeerAuthentication。
- 选择 RequestAuthentication 来验证 JWT 颁发者和令牌。
- 说明为什么需要授权来要求 JWT 身份或限制声明。
- 将传输、令牌验证和授权故障作为不同层分别诊断。
:::

:::predict appointment 服务要求 STRICT peer mTLS，且 RequestAuthentication 验证颁发者 https://id.example.test。来自网格工作负载的请求完成了 TLS 握手，但收到 401。代理报告了对端身份，而请求没有 Authorization bearer token。另一个带无效令牌的请求也收到 401。责任在传输策略还是 JWT 验证？哪些两项检查可以区分它们？
这些 HTTP 401 由 JWT 验证问题导致。对端身份证明连接已通过工作负载 mTLS 建立，但它不会提供或验证 bearer token。检查请求是否携带令牌，以及其颁发者、受众、签名和过期时间是否符合 RequestAuthentication 配置。然后分别测试有效令牌和缺少令牌的请求。STRICT peer mTLS 保护工作负载连接，但不能使缺失或无效的 JWT 变为可接受。
:::

## 总结

- 严格对等身份验证要求选定的工作负载入站流量使用 mTLS。
- 宽松模式同时接受明文和 mTLS，适用于分阶段迁移。
- RequestAuthentication 会验证已配置的 JWT，并提供可信属性。
- AuthorizationPolicy 决定哪些经过身份验证的请求可以继续。
- 工作负载身份和 JWT 身份描述不同的主体。
