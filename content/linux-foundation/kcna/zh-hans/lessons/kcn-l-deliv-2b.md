---
id: kcn-l-deliv-2b
exam: kcna
exam_version: Updated KCNA domains and competencies, effective no earlier than 2025-11-24
objective_ids:
- kcn-deliv-2
lang: zh-hans
title: 排查 Kubernetes Service 连通性
summary: 在原始客户端上下文中调试 Service 选择、端点、端口映射、DNS 和策略。
origin: ai-draft
sources:
- url: https://kubernetes.io/docs/tasks/debug/debug-application/debug-service/
  title: Debugging Services
  expect:
  - kubectl get endpoints
  - selector
  - nslookup
  checked: 2026-12-12
- url: https://kubernetes.io/docs/concepts/services-networking/service/
  title: Services
  expect:
  - EndpointSlices
  - targetPort
  - clusterIP
  checked: 2026-12-12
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
物流团队部署了一个新的库存 API，并确认每个 Pod 都是 Ready 状态。来自另一个命名空间的请求仍然超时，而直接向 Pod IP 发送请求可以成功。平台工程师必须先确定故障出在 Service 选择、端口映射、DNS 还是网络策略，然后再考虑更改应用代码。
:::

## 需要了解的内容

### Service 将稳定名称连接到所选后端

工作负载重新调度或替换时，Pod 地址可能会变化。Service 为客户端提供稳定的虚拟地址和 DNS 名称，同时选择后端 Pod。对于典型的基于选择器的 Service，Service 选择器中的标签会与 Pod 标签匹配。匹配结果通过 EndpointSlice 表示。如果 Service 没有就绪端点，应先检查选择器、Pod 标签和就绪状态，再调查外部路由。

Service 的 `port` 是客户端在 Service 上使用的端口。`targetPort` 是流量被转发到每个后端 Pod 的端口。两者可以使用相同的端口号，也可以不同。命名的目标端口可以引用命名的容器端口。如果应用监听端口、Pod 端口配置和 Service 的 targetPort 不匹配，Service 仍可能存在并能通过 DNS 解析，但连接会失败。

ClusterIP Service 可在集群内通过虚拟 IP 和服务名称访问。默认情况下，它不是公共互联网端点。NodePort 会在集群节点上公开一个端口，但能否访问取决于网络连通性和集群配置。在选择暴露类型时，应依据预期的客户端边界，而不是把它当作调试捷径。

### 按顺序跟踪请求路径

逐层独立测试，可以更容易地调试失败的请求。首先确认 Service 存在于预期的命名空间中，并检查其选择器和端口。然后检查 EndpointSlice 或端点输出，查看是否选中了就绪后端。接下来，从与故障调用方处于相同上下文的客户端 Pod 测试名称解析。最后测试连接到 Service 名称和端口，并在策略允许时与直接测试后端进行比较。

不带命名空间的 Service 名称会根据调用方的命名空间搜索行为进行解析。位于另一个命名空间的客户端应使用限定名称，例如 `inventory-api.fulfillment`，必要时也可以使用完全限定的集群 DNS 名称。DNS 查询成功只能证明名称解析返回了一个地址，不能证明后端健康或可达。

如果 Pod IP 可以访问，但 Service 地址不行，应重点检查选择器、端点、端口映射和 Service 数据平面行为。如果 Service 在自身命名空间中可用，但在其他命名空间中不可用，应比较调用方使用的名称、命名空间和网络策略。如果 DNS 失败，但已知的 Service IP 可以访问，应调查 DNS 配置和查询行为。每组比较都能隔离请求路径中的不同阶段。

### 端点选择取决于标签和就绪状态

Service 选择器是一个标签查询。拼写错误、过时的标签，或无法匹配任何 Pod 的选择器，都会导致 Service 没有可用后端。将 Service 显示的选择器与候选 Pod 上的标签进行比较。不要假设 Deployment 的标签就是 Pod 的标签。Service 选择的是 Pod，其选择器必须匹配 Pod 模板元数据中的标签。

就绪状态会影响 Pod 是否被视为可供正常 Service 流量使用。如果所有匹配的 Pod 都未通过就绪检查，即使 Pod 处于 Running 状态，Service 也可能没有就绪端点。应结合端点数据检查 Pod 条件和探针失败情况。对于特殊场景，设置 `publishNotReadyAddresses` 会改变端点发布行为，但它不会让未就绪的应用变得健康。不要将其作为修复健康检查故障的通用方法。

有些 Service 不使用选择器。其端点可以单独管理，从而支持集群外部的后端或人工维护的目标地址。如果没有选择器，未自动选中 Pod 可能是有意设计的。更改标签前，应先检查 Service 规范和端点管理模式。

### 网络策略与应用监听器属于不同层

如果集群网络实现会强制执行 NetworkPolicy 资源，这些资源就可以控制允许的 Pod 流量。策略可以隔离选定的 Pod，并仅允许符合其入站和出站规则的流量。应检查源命名空间和目标命名空间中的策略，包括命名空间选择器和 Pod 选择器。允许了错误标签的策略可能表现得像应用超时。

Service 无法让应用在某个端口上监听。应确认进程在 Pod 内绑定到了预期的接口和端口。只绑定到 loopback 的进程可能能从自身容器响应请求，却无法接受通过 Pod 网络到达的流量。使用应用日志、容器配置和获准的诊断方法确认监听器状态。在没有明确测试证明哪些流量被拒绝之前，避免大范围更改策略。

### 按层比较观测结果

| 测试 | 成功可以证明 | 不能证明 |
|---|---|---|
| 检查 Service 对象 | API 对象和声明的端口存在 | 有 Pod 匹配该 Service，或 Pod 能接受流量 |
| 检查 EndpointSlice | Service 已选中后端地址 | 进程正在监听，或网络策略允许流量 |
| 从客户端 Pod 查询 DNS | 名称在该客户端的上下文中可以解析 | 返回的地址可以接受连接 |
| 直接测试 Pod 地址 | 被测试的后端可以接受该请求路径 | Service 路由正常，或所有后端都可用 |
| 测试 Service 地址 | 客户端可以访问虚拟 Service 路径 | 外部客户端可以访问该 Service |

## 实际工作方式

库存团队报告说，来自命名空间 `shipping` 的请求失败。工程师在命名空间 `fulfillment` 中检查 Service 定义和端点：

```sh
kubectl get service inventory-api -n fulfillment -o yaml
kubectl get endpointslices -n fulfillment -l kubernetes.io/service-name=inventory-api
kubectl get pods -n fulfillment --show-labels
```

该 Service 选择 `app=inventory-api`，并将端口 `8080` 映射到目标端口 `8080`。选中的 Pod 带有预期标签，且状态为 Ready。工程师从 `shipping` 中的诊断 Pod 检查限定服务名称，然后请求 Service 端口。诊断镜像和命令应遵循团队批准的实践。

```sh
kubectl exec -n shipping deploy/shipping-worker -- nslookup inventory-api.fulfillment
kubectl exec -n shipping deploy/shipping-worker -- wget -S -O- http://inventory-api.fulfillment:8080/health
```

如果查询返回了 Service 地址，但请求超时，DNS 就不是首要怀疑对象。在获准的情况下，比较客户端访问后端 Pod 的结果，并检查选择了任一侧 Pod 的 NetworkPolicy。如果直接请求 Pod 成功而 Service 请求失败，应重新检查 Service 的 port 和 targetPort、端点地址以及集群网络的健康状态。如果来自 `fulfillment` 中 Pod 的 Service 请求成功，但来自 `shipping` 的请求失败，那么与 Deployment 镜像相比，命名空间特定的名称或策略更值得优先调查。

如果选择器不匹配，应通过常规审核流程修改声明式 Service 或 Pod 模板。不要手动修补每个 Pod，因为控制器会根据其模板替换 Pod。协调完成后，再次检查端点，并从原始客户端位置重复相同的请求。使用相同的来源、目标、端口和测试，才能让前后对比有意义。

有用的事件记录应说明调用方命名空间、使用的名称、Service 端口、targetPort、选中的端点地址，以及每一层的测试结果。应删除凭证和敏感响应数据。这样可以避免“网络故障”这类含糊报告引发对无关组件的更改，也能让第二位工程师无需猜测测试过哪条客户端路径，就能复现故障。

如果 Service 有意指向外部地址，或没有选择器，其调试方式会不同于基于选择器的情况。应检查单独管理的端点，并与负责团队核实其地址和端口。不要仅仅为了让 endpoints 命令显示内容而添加选择器。对象设计应与后端由集群管理还是位于外部相匹配。

:::warning 常见问题
- 检查 DNS 后就停止排查。名称解析不会测试端点连通性或应用健康状况。
- 只将 Service 选择器与 Deployment 标签比较。应验证 Service 实际选中的 Pod 标签。
- 混淆 `port` 和 `targetPort`。沿着客户端端口追踪到容器监听器。
- 假设 Running 状态的 Pod 都符合成为端点的条件。应检查就绪状态和端点数据。
- 故障来自另一个命名空间中的 Pod，却从管理员工作站进行测试。应在原始网络上下文中复现。
- 尚未检查选择器和策略匹配情况，就开放大范围网络访问。应先确定被拒绝的路径。
:::

:::predict 库存 API 的 Pods 均为 Ready，直接访问 Pod IP 也成功。Service 的 DNS 解析正常，但清理标签后 EndpointSlice 中没有地址。应先检查什么？DNS 查询成功能证明什么？
先比较 Service selector 与各 Pod 的标签，并检查 EndpointSlice 控制器所看到的匹配和就绪状态。DNS 成功只说明该客户端上下文中的 Service 名称可以解析，不能证明 Service 已选中后端，也不能证明请求能够到达应用。Pod IP 直连成功说明被测后端能接受该请求路径，但不证明 Service 路由正常。修复标签或选择器后，再检查 EndpointSlice 是否出现预期地址，并验证 Service 地址请求。
:::

:::exam-lens 考试重点
- 跟踪请求经过 DNS、Service 选择、目标端口和后端 Pod 的路径。
- 识别导致端点集合为空或不完整的选择器和就绪状态问题。
- 区分 Service 暴露类型，并理解 ClusterIP 仅供内部访问。
- 使用客户端上下文测试，将名称解析问题与连通性问题区分开来。
:::

## 总结

- Service 为客户端提供对所选后端 Pod 的稳定访问。
- 选择器必须匹配 Pod 标签，就绪状态会影响可用后端。
- `port` 是 Service 端口，`targetPort` 是后端端口。
- DNS 查询成功只是请求成功的一个环节。
- 应从故障客户端所在的命名空间进行测试，并逐层比较网络路径。
- 应根据负责维护 Service 或工作负载的配置源进行修复。
