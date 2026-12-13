---
id: cka-l-3.4
exam: cka
lang: zh-hans
title: "Gateway API：Ingress 之外的 HTTP 路由"
summary: "使用 GatewayClass、Gateway 和 HTTPRoute 表达入口流量路由，包括路由委派和优先级。"
---

## 场景

多个团队共用一个入口，需要按路径和 header 路由、按权重拆分流量，并允许各团队在自己的命名空间配置规则。传统 Ingress annotation 很难清楚表达这些需求。平台采用 Gateway API：平台团队管理包含 listener 的 Gateway，应用团队则在各自命名空间创建 HTTPRoute 并附加到 Gateway。Gateway API 是近期明确加入 CKA 的能力目标。

## 需要了解的内容

### Gateway 将基础设施和路由分开

GatewayClass 定义 controller 实现及其参数。Gateway 实例会配置端口、协议和主机名等 listener，并由具体实现配置底层负载均衡器或代理。应用命名空间中的 Route 通过 parentRefs 请求附加到 listener，而 listener 的 allowedRoutes 决定哪些命名空间和路由种类可以附加。平台团队可管理入口，应用团队可管理路由，而不必修改共享的大型入口配置。Listener 的 TLS 终止模式负责绑定 Gateway 侧的证书。场景中，平台团队通过 listener.allowedRoutes 将附加范围限定为批准的团队命名空间。

平台管理 Gateway，团队管理 HTTPRoute。附加边界由 listener 的 allowedRoutes 定义。

### HTTPRoute 表达现代路由规则

HTTPRoute rule 可按路径、主机名、header、查询参数和 HTTP method 匹配请求，再通过带权重的 backendRefs 转发流量，实现 canary 拆分。Filter 可修改请求，例如操作 header、重定向或重写 URL。BackendRef 通常指向 Service。遇到冲突时，先按 match 的具体程度确定优先级；相同时优先选择创建时间较早的 Route；仍相同时按 namespace/name 字母顺序决定。场景用 90/10 权重拆分 canary 流量，以便分析结果，无需从 annotation 中猜测路由含义。Gateway API 相较 Ingress 的优势之一就是路由能力更丰富。

权重、header 和 filter 都是路由对象的原生字段。

### 跨命名空间 backend Service 需要 ReferenceGrant

Route 使用 parentRefs 附加到 Gateway 时，由 Gateway listener 的 allowedRoutes 控制，不需要 ReferenceGrant。若 HTTPRoute 引用其他命名空间中的 Service backend，则需在目标 Service 所在命名空间创建 ReferenceGrant，授权指定来源命名空间的 HTTPRoute 引用该 Service。此规则可避免未经允许的跨命名空间 backend 引用。CKA 要求理解 ReferenceGrant 的用途，尤其是在 backend 引用遭拒时诊断授权问题。

Gateway 附加由 parentRefs 和 listener.allowedRoutes 控制。跨命名空间 backend Service 引用则需要在目标命名空间创建 ReferenceGrant。

### Status 字段报告附加和配置状态

Gateway status 会显示 listener condition 和已配置的地址。Route status 会列出其 parent，并通过 Accepted condition 说明是否附加。即使 Accepted 为 True，backend 引用仍可能因缺少 ReferenceGrant 而在 ResolvedRefs condition 中报告 RefNotPermitted。应分别检查 Accepted 和 ResolvedRefs。管理员排查 canary 时，应先读取 HTTPRoute parent condition，再改 Gateway。考试会检查 Gateway API status 资源中的状态信息。相比之下，Ingress status 通常只提供地址。

Condition 会说明是否接受。排查 Route 时先查看 status。

验证时要用第二条命令读取集群当前状态，而不是只记得刚刚执行了什么 apply。拆分共享入口流量后，用 kubectl get 和 kubectl describe 检查对象，再查看任务要求的字段，例如 image、replicas、ready 数量、endpoint、binding 或 condition。要观察 rollout 和 readiness 是否收敛，不要把 API 接受请求当作集群已完成变更。控制器会异步协调，考试环境也会等待资源达到就绪状态。还要检查相邻对象：selector 错误的 Service、绑定到错误 PV 的 PVC、或选择错 Pod 的 NetworkPolicy，都可能成功 apply，却无法实现预期行为。将带时间戳的 kubectl 输出记录在工单中。性能考试中，控制器可见的状态才是有效证据，修复后的实际行为才是评分依据。

把共享入口流量拆分视为收敛过程，而不是单条命令。API server 接受清单只是开始。控制器、kubelet 和云集成组件都要完成协调，期望状态才会成为可观察行为。按对象类型构建第二来源验证：Deployment 查看 ReplicaSet 数量和 rollout 状态；Service 检查 DNS 响应和 EndpointSlice，不要只看 Service YAML；存储声明检查 Bound 状态，并确认 Pod 能成功挂载；Node 检查 condition 是否恢复为 Ready，以及 kubelet 日志是否不再出现原故障。如果来源之间的结果不一致，应以控制器可见的运行时状态为准，并在产生错误状态的配置源处修复。把命令输出和时间写入工单，让同事不依赖你的口头说明也能复现检查，再宣布完成。这样可以避免误把偶然成功的 apply 当作可靠操作。在限时考试中，先做最快的只读验证，再观察较慢的收敛过程。即使时间不够，也能先保存已取得的证据。

## 实际操作

创建带 listener 的 Gateway，并从团队命名空间附加加权 HTTPRoute。

1. 检查集群中可用的 GatewayClass。
2. 创建带 HTTP listener 和主机名的 Gateway，并配置 allowedRoutes。
3. 如需引用另一个命名空间的 Service backend，在该 Service 所在命名空间创建 ReferenceGrant。
4. 附加按权重在不同版本间拆分流量的 HTTPRoute。
5. 查看 Route 和 Gateway status condition，验证接受状态。

```yaml
apiVersion: gateway.networking.k8s.io/v1
kind: HTTPRoute
metadata: {name: api-canary, namespace: team-a}
spec:
  parentRefs:
  - {name: shared-gateway, namespace: platform}
  hostnames: ["api.example.com"]
  rules:
  - matches:
    - path: {type: PathPrefix, value: /api}
    backendRefs:
    - {name: api-v1, port: 80, weight: 90}
    - {name: api-v2, port: 80, weight: 10}
```

示例中的两个本地 Service 与 HTTPRoute 同在 team-a 命名空间，因此不需要 ReferenceGrant。HTTPRoute 通过 parentRefs 请求附加到 platform 命名空间的共享 Gateway。listener 必须通过 allowedRoutes 接受 team-a 命名空间中的 HTTPRoute。这个附加不使用 ReferenceGrant。若 backend Service 位于其他命名空间，才需要在 Service 所在命名空间创建 ReferenceGrant。规则先匹配主机名和路径前缀，再按权重将流量分到不同 backend Service。父对象 status condition 会报告 controller 接受或拒绝 Route 的原因。加权 backend 可直接实现声明式 canary，而无需使用 Ingress annotation。

| 资源 | 负责方 | 用途 |
|---|---|---|
| GatewayClass | 平台或供应商 | 选择 Gateway controller 实现 |
| Gateway | 平台团队 | 配置 listener、地址和 TLS 入口 |
| HTTPRoute | 应用团队 | 定义路由和流量拆分 |
| allowedRoutes | Gateway listener | 控制哪些 route namespace 和 kind 可以附加 |
| ReferenceGrant | backend 目标命名空间 | 授权跨命名空间资源引用 |

## 常见错误

- **期待 Ingress annotation 可以原样迁移。** Gateway API 原生表达路由。应重写路由意图。
- **误认为 Route 附加 Gateway 需要 ReferenceGrant。** 附加由 parentRefs 和 listener.allowedRoutes 控制。检查 listener 配置。
- **跨命名空间引用 Service backend 却缺少 ReferenceGrant。** 在目标 Service 所在命名空间显式授权，并读取 status 中的拒绝原因。
- **给每个团队配置一个 Gateway。** 入口资源会大量重复。使用共享 Gateway 和独立 Route。
- **忽视 parent condition 原因。** 拒绝状态会说明问题。先读 status。
- **加权拆分却没有观测能力。** Canary 需要指标验证。为路由配套监控面板。

## 考试重点

- 使用 GatewayClass 和 Gateway listener 定义入口。
- 使用 HTTPRoute match、filter 和权重路由流量。
- 使用 listener.allowedRoutes 控制 Route 附加。
- 使用 ReferenceGrant 授权跨命名空间 backend Service 引用。
- 通过 status condition 排查接受状态。

## 小结

- 拆分共享入口流量前，先读取当前集群状态，再做变更。
- **Gateway 将基础设施和路由分开：** GatewayClass 定义 controller 实现和参数。
- **HTTPRoute 表达现代路由规则：** HTTPRoute 按路径、主机名、header、查询参数或 method 匹配，并可通过权重转发到 backendRefs。
- **跨命名空间 backend Service 需要 ReferenceGrant：** Route 附加由 parentRefs 和 listener.allowedRoutes 管理；跨命名空间 backend 引用需要在目标命名空间授权。
- **Status 字段报告附加和配置状态：** Gateway status 显示 listener condition 和已配置地址。
- 使用 describe 输出和就绪数量证明控制器可见的状态，不要只凭 apply 成功判断完成。
