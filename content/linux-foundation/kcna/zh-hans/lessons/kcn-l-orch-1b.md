---
exam: kcna
exam_version: Updated KCNA domains and competencies, effective no earlier than 2025-11-24
objective_ids:
- kcn-orch-1
lang: zh-hans
origin: ai-draft
review:
  expert:
    by: ''
    date: ''
  second:
    by: ''
    date: ''
status: draft
id: kcn-l-orch-1b
title: Pod 网络与 NetworkPolicy
summary: 当网络插件实施 NetworkPolicy 时，它会按方向、对端和端口控制允许的 Pod 流量。
sources:
- url: https://kubernetes.io/docs/concepts/services-networking/network-policies/
  title: Network Policies
  checked: '2026-12-12'
  expect:
  - isolation
  - ingress
- url: https://kubernetes.io/docs/concepts/extend-kubernetes/compute-storage-net/network-plugins/
  title: Network Plugins
  checked: '2026-12-12'
  expect:
  - Container Network Interface (CNI) plugins
  - cluster networking
---

:::brief 场景
一个医疗软件团队在同一个 Kubernetes 命名空间中运行公共 API、内部计费工作进程和指标采集器。新增诊断 Pod 后，尽管工单只授权访问指标，操作该 Pod 的人员却可以连接 API 和计费服务。平台工程师必须分析集群网络路径，并添加策略，在保留 API 预期入站流量的同时允许所需连接。
:::

## 你需要了解的内容

### Kubernetes 网络模型

Kubernetes 网络描述 Pod 之间以及 Pod 与 Service 之间的连接。该模型要求每个 Pod 都有自己的集群 IP，并允许 Pod 在常规集群模型中直接通信，无需网络地址转换。Service 为一组不断变化的后端提供稳定的虚拟目标地址。这些抽象描述了预期行为。集群网络实现通常由容器网络接口插件提供，负责实际的网络接口、路由、Service 转发和策略实施。

API 对象无法证明底层网络运行正常。Pod 可能处于 Running 状态，但网络接口、路由、DNS 查询或后端监听进程仍可能出现故障。NetworkPolicy 可以描述允许的流量，但只有网络实现支持并实施 NetworkPolicy 时，它才会生效。诊断事件时，在更改配置前，先确定源 Pod、目标 Pod 或 Service、协议、端口、方向、命名空间和相关策略。

Pod 到 Pod 的流量与 Service 流量有关，但路径并不完全相同。Service 名称通过集群 DNS 解析，然后流量经由 Service 的虚拟地址或特定实现的处理方式转发到某个端点。直接使用 Pod 地址会绕过 Service 提供的稳定发现层。网络策略的选择与实施涉及 Pod 流量，策略必须匹配预期的源 Pod、目标 Pod 和端口。

### NetworkPolicy 选择 Pod 并允许流量

NetworkPolicy 具有命名空间作用域，并使用 `podSelector` 选择 Pod。它可以声明入站规则、出站规则，或两者兼有。策略不会创建路由或监听进程。网络插件实现该 API 时，策略会改变所选 Pod 的允许流量范围。空的 `podSelector` 会选择该策略所在命名空间中的所有 Pod。带有标签的选择器只会选择匹配这些标签的 Pod。

对于被选中的 Pod，当入站策略选择该 Pod 时，入站隔离便开始生效。当出站策略选择该 Pod 时，出站隔离便开始生效。按照 NetworkPolicy 模型，未在某个方向上被隔离的 Pod 会允许该方向的流量。一旦被隔离，该方向的流量只有匹配至少一条适用于该 Pod 的策略规则时才会获准通过。策略采用累加方式。第二条策略不会覆盖或撤销另一条策略的允许规则。

因此，第一条策略会产生重要影响。若策略选择了某个 Pod，但没有为某个方向定义规则，该方向就会被隔离，并且该策略不会允许任何对端通过。因此，空的 `ingress: []` 或 `egress: []` 与完全省略该方向不同。在累加模型中，添加范围狭窄的允许规则，只会恢复匹配该规则的连接，而已有的宽泛规则仍然有效。

### 仔细阅读规则对端和端口

入站规则描述进入所选目标 Pod 的流量。规则的 `from` 对端用于指定允许的来源。出站规则描述离开所选源 Pod 的流量。规则的 `to` 对端用于指定允许的目标。对端选择器可以使用 Pod 标签、命名空间标签、IP 块，或 API 定义的组合。同一对端条目中的 `namespaceSelector` 和 `podSelector` 会选择位于匹配命名空间中且符合条件的 Pod。不同对端条目之间是可选关系；同一对端条目中的字段会共同缩小匹配范围。

端口用于限制允许连接的目标端口和协议。若省略端口，规则不会按端口缩小范围。`protocol` 可以指定 TCP、UDP 或 SCTP。端口可以是数字，也可以引用所选 Pod 上的命名端口。NetworkPolicy 不会检查 URL 路径、HTTP 方法、进程身份或应用负载。它是第 3 层和第 4 层的控制机制，不是应用防火墙。

默认情况下，策略模型允许相关方向上未被策略隔离的流量。组织通常采用默认拒绝模式，选择所有 Pod，并且不为某个方向定义任何允许规则，然后再添加特定的允许策略。如果没有列出所需流量，这种做法可能会中断 DNS、指标、健康检查或依赖调用。推出策略时应先盘点流量并制定恢复计划，特别是在入站和出站分别隔离的情况下。

### 策略不能取代其他控制措施

NetworkPolicy 可与 Service、防火墙、云安全组、路由控制和应用身份验证配合使用。它无法让不可用的端点恢复正常，也不会分配地址、发布 DNS 名称或将 Service 暴露到外部。成功建立连接还可能要求外部控制措施允许该流量路径。即使网络访问受到限制，身份验证和授权仍然必不可少。

策略应限定到由应用团队负责且稳定的工作负载标签。若标签选择器没有匹配任何 Pod，可能会造成已受到保护的错觉。若选择器匹配的 Pod 超出预期，则可能导致服务中断或意外放行流量。检查被选中的 Pod，并从具有代表性的工作负载测试一个允许路径和一个拒绝路径。API 语义之外的实施细节由集群的策略引擎和 CNI 文档决定。

### 分层排查

从身份和命名开始。确认客户端 Pod 在预期命名空间中运行，目标 Service 存在，且其选择器已找到端点。从客户端所在环境解析名称，然后测试正确的 Service 端口和协议。如果名称解析失败，先排查 DNS，再判断是否为 NetworkPolicy 问题。如果 DNS 解析成功但连接超时，检查策略和网络实现。如果连接被拒绝，检查目标端口上是否有进程正在监听。

将实际标签与策略选择器进行比较，并阅读所有选择任一端点的策略。由于允许规则采用累加方式，一条宽松策略就可能解释流量为何仍然能够通过。反过来，若被隔离的 Pod 受阻，原因可能是唯一的允许规则选择了错误的命名空间或端口。使用最小可复现测试，并避免将应用 Secret 或凭据输出到诊断信息中。

## 实际工作方式

团队为指标采集器和诊断客户端分配标签。此策略只允许 `ops` 命名空间中标记为 `role: diagnostics` 的 Pod，通过 TCP 端口 9090 连接 `apps` 命名空间中标记为 `app: metrics` 的 Pod。策略选择目标指标 Pod，因此它控制这些 Pod 的入站流量。它不会授权这些 Pod 访问其他目标，也不会覆盖选择这些 Pod 的其他策略。

```yaml
apiVersion: networking.k8s.io/v1
kind: NetworkPolicy
metadata:
  name: metrics-from-diagnostics
  namespace: apps
spec:
  podSelector:
    matchLabels:
      app: metrics
  policyTypes:
    - Ingress
  ingress:
    - from:
        - namespaceSelector:
            matchLabels:
              kubernetes.io/metadata.name: ops
          podSelector:
            matchLabels:
              role: diagnostics
      ports:
        - protocol: TCP
          port: 9090
```

命名空间选择器和 Pod 选择器位于同一个对端条目中，因此两个条件都必须满足：源 Pod 必须带有 diagnostics 标签，并且位于 `ops` 命名空间。如果它们位于不同的对端条目中，任一对端都可能匹配，从而扩大访问范围。应用策略前，先检查标签和现有规则。应用策略后，确认集群网络插件会实施 NetworkPolicy，并分别从获得授权的诊断 Pod 和应被拒绝的 Pod 进行测试。

```bash
kubectl get pods -n apps -l app=metrics --show-labels
kubectl get pods -n ops -l role=diagnostics --show-labels
kubectl get networkpolicy -A
kubectl describe networkpolicy metrics-from-diagnostics -n apps
kubectl get endpointslices -n apps -l kubernetes.io/service-name=metrics
```

遇到超时时，在修改规则前先梳理流量：源命名空间和标签、目标命名空间和标签、目标端口、协议和方向。检查是否有策略为目标 Pod 选择了入站流量，或为源 Pod 选择了出站流量。然后再考虑插件、路由、Service 端点和进程监听情况。按此顺序排查，可以避免为了弥补无关的 DNS 或端口错误而扩大策略范围。

## 对比

| 机制 | 主要作用 | 选择或作用对象 | 不提供的能力 |
|---|---|---|---|
| Service | 稳定发现后端并转发流量 | 通过选择器选择 Pod 标签 | Pod 被替换后，无法保证直接使用 Pod IP 的客户端仍可连接 |
| NetworkPolicy | 为 Pod 流量设置 L3/L4 允许规则 | 一个命名空间中的 Pod，以及对端和端口 | 路由、DNS、HTTP 路径过滤或身份验证 |
| CNI 网络插件 | 实施 Pod 连接，并可能实施策略 | 集群网络配置和 API 行为 | 应用层授权 |
| DNS | 解析 Service 和 Pod 名称 | 名称及命名空间或 Service 记录 | 证明连接已获准或运行正常 |

:::warning 常见误区
- **假设每个集群都会实施 NetworkPolicy。** 确认已安装的网络插件是否支持。
- **把策略理解成拒绝规则。** 策略会添加允许的流量；适用的允许规则会累积生效。
- **混淆独立对端条目和组合选择器。** 不同条目之间是可选关系，而同一对端条目中的选择器会共同缩小范围。
- **忽略方向。** 入站控制进入所选 Pod 的流量；出站控制离开所选 Pod 的流量。
- **没有盘点 DNS 和依赖项就使用宽泛的默认拒绝策略。** 隔离生产工作负载前，先列出所需流量。
- **把 NetworkPolicy 当成用于过滤 HTTP 路径或用户身份的防火墙。** 这些决策应使用应用控制措施。
:::

:::exam-lens 考试重点
- 描述 Pod、Service、DNS 和端点之间的流量路径，不要混淆它们的作用。
- 确定策略选择了哪些 Pod，以及策略隔离的方向。
- 解读对端选择器和端口，判断流量是否获准。
- 多条策略选择同一个 Pod 时，应用策略累加模型。
- 识别何时需要分别排查 DNS、端点就绪状态、CNI 支持或应用监听进程。
:::

:::predict 诊断 Pod 将 `metrics.apps` 解析为 Service 地址，并连接到端口 9090；从另一个无关 Pod 发起的直接测试也成功。目标 Pod 带有 `app=metrics` 标签，获准的客户端在 `ops` 命名空间中带有 `role=diagnostics` 标签，而已审查的唯一入口策略只允许该客户端。运维人员在扩大或重写策略之前，应先排查哪种可能性？
确认集群网络插件是否执行 NetworkPolicy，并检查所有选中 metrics Pod 的策略。Service 连接成功且无关客户端也能连通，可能说明存在另一条累加允许规则，或策略根本未被执行。DNS 解析成功本身既不能证明策略已执行，也不能证明流量已获授权。
:::

## 总结

- Kubernetes 提供 Pod 网络模型，网络实现负责提供实际连接。
- NetworkPolicy 选择 Pod，并描述允许的入站或出站流量。
- 适用的策略会累加允许规则；它们不会撤销其他策略授予的权限。
- 选择器的位置、命名空间标签、方向、协议和端口共同决定规则是否匹配。
- 是否实施策略取决于网络插件；策略不能取代 DNS、路由或应用安全。
