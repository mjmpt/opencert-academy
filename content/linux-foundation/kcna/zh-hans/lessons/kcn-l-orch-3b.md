---
id: kcn-l-orch-3b
exam: kcna
exam_version: Updated KCNA domains and competencies, effective no earlier than 2025-11-24
objective_ids:
- kcn-orch-3
lang: zh-hans
title: 诊断 Kubernetes Service 和集群故障
summary: 沿着 selector、EndpointSlice、DNS 和集群信号，追踪连接失败的原因。
origin: ai-draft
sources:
- url: https://kubernetes.io/docs/tasks/debug/debug-application/debug-service/
  title: Debug Services
  expect:
  - EndpointSlices
  - selector
  - targetPort
  checked: '2026-12-12'
- url: https://kubernetes.io/docs/concepts/services-networking/network-policies/
  title: Network Policies
  expect:
  - ingress
  - egress
  - podSelector
  checked: '2026-12-12'
- url: https://kubernetes.io/docs/tasks/debug/debug-cluster/
  title: Debugging Clusters
  expect:
  - kubectl get nodes
  - node controller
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
一家医院的数据分析团队报告称，一个看起来健康的 API Pod 无法通过集群内的 Service 访问。另一条告警指出，一个节点上的工作负载正变得不可用。平台运维人员必须沿着 Kubernetes 对象追踪流量，区分 selector 或端口不匹配与更广泛的节点或控制平面问题，并在更改路由或重启组件前收集证据。
:::

## 需要了解的内容

### 从 Service 追踪到它选择的 Pod

Service 为一组不断变化的 Pod 提供稳定的虚拟端点。对于典型的基于 selector 的 Service，控制平面会将 Service selector 与 Pod 标签进行匹配，并在 EndpointSlice 中发布后端地址。因此，访问 Service 的客户端不一定会连接到 Service 对象中指定名称的 Pod。排查时必须沿着这条链路逐层检查：客户端名称解析、Service、EndpointSlice、被选中的 Pod，以及应用监听器。

首先读取 Service 定义。检查其类型、selector、端口和 targetPort。Service 端口是客户端访问 Service 地址时使用的端口。targetPort 指定被选中端点上的目标端口。数字型 targetPort 直接指定端口。命名型 targetPort 会解析为被选中 Pod 中名称匹配的容器端口。即使 Service 有后端，端口不匹配也可能导致流量被发送到错误端口。

检查预期 Pod 的标签，确认每个 selector 键和值都匹配。标签是精确字符串；拼写或发布标签不匹配可能导致没有端点。端点列表为空，有力地表明 Service 当前没有被选中且就绪的后端，但在断定唯一原因是 selector 标签之前，还要检查 EndpointSlice 和 Pod 就绪状态。EndpointSlice 表示端点信息及其状态，包括就绪状态。拓扑和控制器行为也可能影响该对象，因此应查看实际的当前数据。

### 验证端口和应用监听器

Service 即使选中了正确的 Pod，也可能把流量发送到无法使用的端口。比较 `port`、`targetPort` 和应用配置的监听端口。containerPort 声明记录的是 Pod 模板中的一个端口；它不会让应用自动在该端口监听，也不会打开防火墙。确认应用进程绑定到 Pod 网络可访问的地址。若应用仅绑定到 loopback，本地探测可能成功，但来自 Pod IP 的连接会被拒绝。

Service 协议和命名端口也很重要。客户端必须使用 Service 预期的协议和端口。DNS 名称解析正确，只能证明该处的名称解析正常。这并不能说明后端已就绪、端口正确，或网络策略允许连接。应从合适的集群内诊断环境逐层测试，并记录源和目标。

Headless Service 的行为与 ClusterIP Service 不同。Headless Service 将 `clusterIP: None` 设为 None，并通过 DNS 返回端点地址，而不是提供单一虚拟 IP。有状态工作负载可能使用这种模式直接发现端点。排查 headless Service 时，不要期待 ClusterIP 地址或相同的连接行为。先确认 Service 类型，再据此解读 DNS 应答。

### 谨慎使用 DNS 和 NetworkPolicy 证据

Kubernetes DNS 会为 Service 提供记录，并根据配置和对象类型为 Pod 提供记录。名称查询失败，指向的层与查询成功后连接超时不同。检查客户端使用的确切名称、命名空间和搜索后缀。短 Service 名称通常会在调用方的命名空间内解析；跨命名空间客户端应使用带命名空间限定的名称。DNS 查询成功并不能证明目标接受流量。

NetworkPolicy 资源描述所选流入和流出规则。其效果取决于能够实施 NetworkPolicy 的网络实现。策略只适用于由其 podSelector 选中的 Pod，规则会结合所选对端、端口和流量方向。策略生效时，源端的流出限制和目标端的流入限制都可能产生影响。一个命名空间中的宽松策略不会覆盖另一个被选中工作负载中的限制性策略。

编辑规则前先检查策略和标签。确定源 Pod 标签、目标 Pod 标签、命名空间、方向、协议和端口。然后检查 CNI 是否支持并实施该资源。如果集群的网络实现不实施 NetworkPolicy，添加策略对象可能不会产生预期的过滤效果。反过来，从特权节点或主机网络环境进行测试，可能绕过普通 Pod 使用的路径，导致结果产生误导。

### 区分本地工作负载问题与节点或集群问题

单个 Pod 故障可能与其镜像、配置、资源使用或应用有关。同一节点上多个无关 Pod 故障，则提示可能存在共享的节点级问题。按节点、命名空间、Deployment 和启动时间比较受影响的工作负载。`kubectl get nodes` 会显示节点的 Ready 状态和与调度相关的污点。`kubectl describe node` 会补充显示状态、容量、可分配资源和近期事件。节点 NotReady 或出现内存压力状态，会改变 Pod 特定原因的可能性。

节点处于 Ready 状态时，某个特定工作负载仍可能不健康。反过来，节点级问题也可能影响多个命名空间中的 Pod。内存压力、磁盘压力和 PID 压力等节点状态会报告资源状况。调度和驱逐是不同的过程：调度器可能会停止将新 Pod 放置到不适合的节点上，而 kubelet 的操作可能影响现有 Pod。不要仅凭一个状态词推断确切原因。应结合状态变化、事件和工作负载症状进行分析。

控制平面组件负责集群管理功能，而节点上的 kubelet 和容器运行时负责管理本地 Pod。在托管服务中，运维人员可能无法直接访问控制平面主机或日志。应使用服务提供商支持的状态和集群可观测性界面。在自管理环境中，查阅部署文档中说明的控制平面和节点日志。不要仅凭应用连接问题报告就重启控制平面进程。

### 使用日志和指标确定影响范围

集群级排查依赖时间线和影响范围。在同一时间段内比较应用错误、Service 请求速率、DNS 故障、节点状态和近期发布事件。多个命名空间同时突发故障，可能指向共享依赖或集群组件。只有一个 Service 的端点数为零，则可能指向该 Service 的选择配置或工作负载就绪状态。指标可以显示故障是否局限于某处，但不能替代对象检查。

Kubernetes 组件日志因安装方式而异。托管控制平面可能会通过服务提供商控制台提供审计、API server、scheduler 或 controller manager 日志。根据部署方式，自管理集群可能将这些组件作为静态 Pod 或服务运行。不要假定日志路径通用。应使用集群文档说明的方法，并遵循授予运维人员的角色权限。KCNA 考查的是对组件职责和排查信号的认识，而不是访问某个特定供应商的控制平面实现。

记录简洁的事件信息：上下文和时间、对象名称、相关状态、事件摘录、Service 和 EndpointSlice 数据、节点分配情况，以及变更历史。避免反复导出集群中的每个资源。简洁的证据集能让其他运维人员复现推理过程，并尽量减少无关数据的暴露。

### 进行范围最小的纠正并验证路径

证据确定不匹配后，应更改负责该问题的最小范围对象。selector 修正应与预期 Pod 标签匹配。targetPort 修正应与监听器的实际端口匹配。NetworkPolicy 变更应只包含预期对端和协议。节点修复应遵循集群维护流程，并考虑工作负载中断。在防火墙或策略中广泛绕过限制，可能会掩盖缺陷，同时扩大暴露面。

应用清单前，检查渲染后的差异和范围。确认命名空间、被选中的 Pod、端口和预期效果。变更后，再次检查 Service 和 EndpointSlice，然后从有代表性的客户端 Pod 测试名称解析和连接。检查应用响应和遥测，而不只是确认端点存在。如果涉及滚动更新，应确认新 Pod 已就绪，且旧后端已按预期移除。

从一个客户端测试成功，并不能证明所有网络路径都正常。不同的命名空间、标签或流出策略可能产生不同结果。记录测试的源和目标。如果症状仍然存在，应回到逐层检查的方法，根据新证据重新审视假设，而不是继续叠加推测性的变更。

## 实际工作方式

医院 API 的 Service 没有就绪的 EndpointSlice 条目。运维人员检查 selector 是否匹配当前 Pod 标签，然后比较 targetPort 与应用监听器。以下命令可以显示对象关系，且不会进行更改：

```sh
kubectl get service analytics-api -n reporting -o yaml
kubectl get pods -n reporting --show-labels -o wide
kubectl get endpointslice -n reporting \
  -l kubernetes.io/service-name=analytics-api -o yaml
kubectl describe service analytics-api -n reporting
```

假设 Service selector 要求 `app: analytics-api` 和 `track: stable`，但就绪的 Pod 带有 `track: current`。这种不匹配解释了为什么 Service 没有符合条件的后端。运维人员检查 Deployment 发布记录以确定应使用哪个标签，然后通过正常的审核流程更新 Service selector 或工作负载模板。运维人员不会根据单个 Pod 名称猜测。

对于另一个超时问题，有代表性的客户端 Pod 会先测试 DNS，再测试目标端口。测试会记录命名空间和客户端 Pod，因为 NetworkPolicy 的选择取决于标签和方向。在具备所需工具的受控诊断镜像中，命令可以包括：

```sh
kubectl exec -n reporting deploy/reporting-client -- \
  nslookup analytics-api.reporting.svc.cluster.local
kubectl exec -n reporting deploy/reporting-client -- \
  wget -S -O- --timeout=3 http://analytics-api.reporting.svc.cluster.local:8080/health
kubectl get networkpolicy -A
kubectl get pods -n reporting -o wide
kubectl get nodes
kubectl describe node worker-7
```

DNS 查询成功后连接超时，说明排查范围应超出名称解析。运维人员会比较 Service 端口映射、端点就绪状态、应用监听地址和策略方向。如果 `worker-7` 上多个无关 Pod 也报告故障，且节点显示压力状态，那么证据支持这是一个节点范围的事件。如果只有该 Service 受影响，且其端点为空，那么更可能是 Service 选择路径的问题。运维人员会遵循集群的托管或自管理流程，收集更深入的组件证据，并避免未经文档授权的主机访问。

## 对比

| 信号 | 下一步可能检查的层 | 重要限制 |
|---|---|---|
| Service DNS 名称无法解析 | 客户端命名空间、DNS 查询、DNS 服务健康状况 | 不能证明特定 Pod 健康 |
| DNS 已解析，但 Service 没有就绪端点 | selector、Pod 标签、就绪状态、EndpointSlice | 名称已解析仍可能没有可用后端 |
| 存在端点，但连接失败 | Service 端口映射、监听器、策略、路由 | 端点存在并不能验证完整数据路径 |
| 同一节点上的多个工作负载故障 | 节点状态、运行时、kubelet、共享网络路径 | 按节点关联只是线索，不能证明原因 |
| 一个工作负载在多个健康节点上都故障 | 工作负载模板、应用、共享依赖 | 节点列表健康不能证明应用健康 |
| 多个命名空间同时出现故障 | 共享集群服务或基础设施依赖 | 托管控制平面的访问可能由服务提供商中介 |

:::warning 常见误区
- 认为 Service 对象存在就代表其 selector 正确。应与就绪 Pod 的标签进行比较。
- 混淆 Service `port` 和 `targetPort`，或假设声明了 containerPort 就会创建监听器。
- 将 DNS 查询成功视为端到端连接正常的证明。还要继续检查端点、端口、策略和应用行为。
- 未检查流量方向和 selector 标签，或不了解 CNI 是否实施策略，就编辑 NetworkPolicy。
- 根据单个应用症状重启节点或控制平面组件。应先确定影响范围并遵循集群流程。
- 使用与客户端 Pod 路径不同的主机级诊断路径，然后假定结果适用于工作负载。
:::

:::exam-lens 考试重点
- 沿着 selector、EndpointSlice、Pod 就绪状态和监听端口追踪 Service 流量。
- 区分 Service 端口与 targetPort，以及 ClusterIP 与 headless Service 的行为。
- 将 DNS 结果作为一层证据，而非完整的连接测试。
- 分析 NetworkPolicy 的 selector、方向、对端、端口和实现支持情况。
- 在判定为集群或节点事件之前，比较各工作负载和节点的故障范围。
:::

:::predict 客户端报告 `catalog` 偶尔超时。Service 存在且 DNS 解析正常，但 EndpointSlice 中没有就绪端点。Pod 处于 Running 状态，针对 `/ready` 的就绪探针却失败了。同一时间还修改了 NetworkPolicy。应先检查什么来解释 Service 没有后端？
先查看当前就绪探针结果和应用的 `/ready` 响应。Running 不代表 Pod 可以作为就绪端点接收流量。DNS 成功只确认了名称解析。策略变更可能影响客户端连接，但不能仅据此解释 EndpointSlice 中没有就绪端点。
:::

## 总结

- Service 会路由到被选中的端点，标签和就绪状态决定哪些后端可用。
- DNS、路由、策略、端口映射和应用监听是不同的检查项。
- NetworkPolicy 的行为取决于 selector、方向和 CNI 实施情况。
- 多个工作负载的关联故障可能揭示共享的节点或集群依赖问题。
- 从有代表性的客户端验证修正后的路径，并记录测试范围。
