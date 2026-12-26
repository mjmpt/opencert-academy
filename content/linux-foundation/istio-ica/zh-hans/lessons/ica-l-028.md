---
id: ica-l-028
exam: istio-ica
exam_version: ICA curriculum released 2025-08-12
objective_ids:
- istio-ica-troubleshooting-3
lang: zh-hans
title: 沿着数据平面追踪请求
summary: 使用代理状态和 Envoy 配置，定位请求偏离预期路由的位置。
origin: ai-draft
sources:
- url: https://istio.io/latest/docs/ops/diagnostic-tools/proxy-cmd/
  title: Debugging Envoy and Istiod (Istio)
  checked: '2026-12-13'
  expect:
  - SYNCED
- url: https://istio.io/latest/docs/ops/common-problems/
  title: Common Problems (Istio)
  checked: '2026-12-13'
  expect:
  - Common Problems
  - troubleshooting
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
一家媒体公司为其目录服务部署了一个新的 `DestinationRule`。来自一个客户端部署的请求返回连接错误，而来自第二个命名空间的请求则成功。操作员需要确定流量是否到达预期代理、Envoy 是否具有匹配的路由和集群，以及是否存在可用端点。
:::

## 你需要了解的内容

### 将请求视为一条路径

网格请求会经过多个边界。应用解析服务名称并打开连接。在 sidecar 模式下，出站流量会重定向到客户端 Pod 的 Envoy 代理。Envoy 选择监听器和路由，选择集群，然后将流量发送到端点。接收方工作负载的代理随后处理入站流量，之后应用才会收到流量。Ingress 网关会为外部请求增加一个代理跳转。任何环节发生故障，都可能表现为应用超时，因此在检查配置前，应先确定源 Pod、目标、端口、协议和时间。

Istio 提供 `istioctl proxy-status` 来查看网格同步情况，并提供 `istioctl proxy-config` 来检查生成的 Envoy 配置。前者有助于定位存在配置分发问题的代理。后者显示特定代理已安装的配置。对于出站故障，先检查客户端代理；如果证据表明请求已到达目标工作负载，再检查服务器代理。在 ambient 模式下，应使用该路径涉及的 ztunnel 或 waypoint 诊断信息；仅使用 sidecar 命令无法描述 ambient 数据平面的每个跳转。

### 了解 Envoy 对象

监听器在地址和端口上接收流量。HTTP 监听器使用路由配置来匹配主机和路径。路由会选择一个集群。集群描述上游目标和发现行为。端点是集群可用的实际地址。路由可以存在，但其集群没有健康端点。如果请求选择了不同的集群，那么健康的端点列表也无济于事。应沿依赖链进行追踪，而不是不带具体问题地转储所有代理对象。

`DestinationRule` 会影响服务发现后的流量策略，包括子集和连接设置。`VirtualService` 用于选择路由行为。如果路由中的子集名称与目标工作负载上的标签不对应，生成的集群可能没有可用端点。策略对象即使是有效的 YAML，也仍可能产生不符合操作员预期的路径。应将路由的目标主机和子集与规则及工作负载标签进行比较。

### 结合上下文读取代理诊断信息

选择确切的 Pod 和命名空间。不带命名空间的名称可能会意外指向当前上下文中的资源或其他工作负载。`proxy-config routes` 可以显示针对某个主机选择的路由，而 `proxy-config clusters` 可以显示相应集群是否存在。`proxy-config endpoints` 可以显示集群报告的地址和健康状态。这些命令只读取代理当前配置，不会修复资源，也不会强制进行更新。

当代理缺少预期配置时，将其 `proxy-status` 行与健康的对等代理进行比较。如果受影响的代理配置过期，应检查其控制平面连接和配置分发状态。如果代理已同步，则比较已安装的监听器、路由、集群和端点。等效副本之间的差异可能揭示发布不同步、工作负载标签、命名空间范围或选择差异。进行更改前保存输出，并在修正后再次运行相同命令。

### 区分网格故障与应用故障

代理连接成功并不能证明应用返回了预期响应。Envoy 可能连接到一个返回应用错误的端点。反过来，应用容器可能处于健康状态，但代理没有路由或端点。应结合应用日志、Pod 就绪状态、Kubernetes 服务端点和代理诊断信息进行判断。如果应用会生成请求标识符，则使用该标识符，并明确标出源和目标命名空间。

直接请求 Pod 可以作为受控对比，但会改变请求路径，并可能绕过策略或路由行为。应将其视为诊断实验，而不是正常服务路径有效的证据。不要为了查看错误是否消失而广泛禁用网格安全或流量策略。范围有限且可逆的观察更安全，也能保留有用证据。

## 实际操作

发生故障的客户端 Pod 是命名空间 `storefront` 中的 `catalog-ui-7d9c8b7f5d-q2m8n`。目标服务是命名空间 `inventory` 中的 `catalog`，端口为 `8080`。首先定位代理并验证配置分发：

```sh
istioctl proxy-status
istioctl proxy-config routes catalog-ui-7d9c8b7f5d-q2m8n -n storefront
istioctl proxy-config clusters catalog-ui-7d9c8b7f5d-q2m8n -n storefront
```

假设路由选择了 `outbound|8080|v2|catalog.inventory.svc.cluster.local`。集群存在，但端点命令没有显示任何地址。检查匹配的 `DestinationRule` 子集标签以及目标 Pod 的标签。如果子集要求 `version: v2`，而 Pod 带有 `track: v2`，Envoy 就无法将这些 Pod 用于该子集。通过批准的配置路径修正选择器或工作负载标签，然后再次验证路由、集群和端点。

要检查特定集群的端点成员，请运行：

```sh
istioctl proxy-config endpoints catalog-ui-7d9c8b7f5d-q2m8n -n storefront \
  --cluster 'outbound|8080|v2|catalog.inventory.svc.cluster.local'
```

结合请求路径解读输出。如果存在健康端点，但请求仍然失败，则检查目标侧入站配置、应用日志、协议预期和网络策略。如果客户端没有针对该主机的路由，则应先检查服务和路由资源，再更改端点健康设置。集群名称可以提示所选子集，但不能保证应用支持该版本。

### 根据症状确定检查方向

| 观察结果 | 下一步检查 | 可能的问题 |
|---|---|---|
| `proxy-status` 中的代理处于过期状态 | 连接和 Istiod 分发证据 | 为什么该代理尚未确认其配置？ |
| 路由缺失 | 监听器、主机匹配和路由资源 | 该代理是否选择了预期主机和网关？ |
| 路由存在，集群缺失 | 集群视图和目标主机/子集 | 路由是否引用了已配置的目标？ |
| 集群存在，端点为空 | 端点视图、标签和服务发现 | 符合条件的工作负载是否匹配该子集？ |
| 端点健康，但错误仍持续 | 目标代理和应用日志 | 请求是否到达应用，应用返回了什么？ |

:::warning 常见陷阱
- **检查任意副本。** 使用发生故障的请求所对应的确切源 Pod，并与健康的对等 Pod 进行比较。
- **发现路由后就停止检查。** 继续检查所选集群及其端点列表。
- **认为集群没有端点就意味着 Istiod 已停止。** 应先检查服务成员关系和子集标签。
- **将直接调用 Pod 当作网格成功的证明。** 这种调用可能绕过正在调查的路由或策略。
- **未形成假设就转储所有代理状态。** 按顺序检查监听器、路由、集群和端点证据。
:::

:::exam-lens 考试重点
- 识别 Envoy 配置中监听器、路由、集群和端点的作用。
- 使用 `proxy-status` 查找同步问题，并使用 `proxy-config` 检查已安装状态。
- 沿着子集路由追踪到对应集群和可用端点地址。
- 区分控制平面配置分发、代理路由、网络可达性和应用响应问题。
:::

:::predict storefront Pod catalog-ui-7d9c8b7f5d-q2m8n 发出的目录请求失败。其代理路由选择 outbound|8080|v2|catalog.inventory.svc.cluster.local，集群存在，但端点视图为空。DestinationRule 子集要求 version=v2，而所有就绪的 catalog Pod 都带有 track=v2 标签。另一个命名空间通过不同路由请求成功。这主要属于路由、集群、端点还是应用故障？更改标签前应验证什么？
端点成员资格是最可能的故障阶段。客户端有匹配的路由和集群，但子集选择器要求 version=v2，而就绪 Pod 带有 track=v2，因此这些 Pod 不符合条件。修正经审查的源配置前，应与服务负责人一起核实实时 DestinationRule、Service 选择器、Pod 标签和预期子集约定。另一个命名空间成功并不能证明此路径健康，因为它选择了不同路由。修正后重新检查端点列表并发送受控请求。
:::

## 总结

- 根据源 Pod、目标、端口和命名空间诊断特定请求路径。
- `proxy-status` 显示同步情况；`proxy-config` 显示生成的代理状态。
- 路由必须指向具有可用端点的集群，上游流量才能继续传输。
- 子集没有生成端点时，应比较配置和标签。
- 进行受控对比时，不要禁用策略，也不要在不知情的情况下改变请求路径。
