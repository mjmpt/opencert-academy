---
id: az700-l-delivery-1
exam: az-700
exam_version: Skills measured as of July 27, 2026
objective_ids:
- az700-delivery-1
lang: zh-hans
title: 选择并配置 Azure Load Balancer 处理区域流量
summary: 为工作负载匹配 Load Balancer 的范围和 SKU，然后有计划地配置前端、后端、探测、负载均衡和出站行为。
origin: ai-draft
sources:
- url: https://learn.microsoft.com/en-us/azure/load-balancer/load-balancer-overview
  title: What is Azure Load Balancer? (Microsoft Learn)
  checked: 2026-12-12
  expect:
  - distribute Layer 4 TCP or UDP traffic
  - single point of contact for clients
  - flows are distributed according to configured
  - backend pool instances can be Azure virtual machines
- url: https://learn.microsoft.com/en-us/azure/load-balancer/load-balancer-custom-probe-overview
  title: Health probes in Azure Load Balancer (Microsoft Learn)
  checked: 2026-12-12
  expect:
  - detects the health status of your application instances
  - sends a request to the instances to check
  - health probes support multiple protocols
  - the interval value determines how frequently the health probe checks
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
某区域售票平台在虚拟机规模集中运行其 API。部署必须在替换实例期间保持服务可访问，运维团队还需要一个稳定的出站地址，以便支付合作伙伴将其加入允许列表。网络工程师必须选择合适的负载均衡范围，并分别定义运行状况、入站分发和出站转换。
:::

## 需要了解的内容

### 服务边界

Azure Load Balancer 在第 4 层分发 TCP 或 UDP 流。它不会检查 HTTP 路径、终止 TLS，也不会根据主机名作出决策。客户端连接到前端 IP 和端口。负载均衡规则将此前端地址和端口组合映射到后端池及后端端口。服务使用运行状况探测来决定哪些池成员可以接收新流。现有流的行为和连接持久性与应用程序会话管理是不同的问题，因此需要基于路径进行路由或使用 Cookie 关联会话的设计，应采用 Application Gateway 之类的应用程序代理。

数据路径包含四个部分：前端 IP 配置、后端池、运行状况探测和规则。没有运行状况正常的后端，规则就无法提供流量服务。没有规则的后端池不会通过该前端接收客户端流量。请在变更记录中明确列出侦听端口和后端端口。TCP 443 上的前端可以映射到不同的后端端口，前提是服务确实在该端口侦听，但 Load Balancer 本身不会解密或重新加密 TLS。

### 范围和 SKU 选择

当后端实例位于一个 Azure 区域，且需要该区域的第 4 层虚拟 IP 时，请使用区域 Load Balancer。跨区域 Load Balancer 提供一个全局前端，将流量分发到各区域的 Load Balancer。它不会取代区域数据平面：每个参与区域仍需要合适的区域部署和正常运行的容量。跨区域分发适用于区域复原能力或第 4 层全局入口。若客户端必须根据地理位置或性能策略解析到不同终结点，它不能替代基于 DNS 的终结点选择。

“公共”和“内部”描述前端的可访问范围。公共前端接受来自公共网络的流量，同时仍受设计中其他控制措施约束。内部前端使用虚拟网络中的专用地址，为具有专用连接的调用方提供服务。内部并不意味着不需要路由或访问控制。子网、对等互连、路由和网络安全规则仍会决定调用方能否访问前端。

对于新设计，Standard SKU 是合适的默认选择。它支持现代功能集，并采用默认安全行为。Basic SKU 公共 IP 和 Load Balancer 资源已于 2025 年退役，因此新部署不应以 Basic 为设计基础。SKU 选择也会影响支持的功能、后端类型、区域行为和配置兼容性。更改生产前端前，请确认当前区域和服务限制，因为 SKU 迁移可能需要替换资源，而不能直接切换。

### 规则、探测和流行为

负载均衡规则定义前端协议和端口、后端端口、后端池、探测以及分发行为。分发设置控制新流的分配方式。五元组哈希使用源 IP、源端口、目标 IP、目标端口和协议。源 IP 关联模式使用的字段较少，可以让客户端持续指向一个后端，但当许多客户端共用一个源地址时，分发可能不均衡。这两种模式都不能保证应用程序级会话状态。如果应用程序需要会话状态，请将其存储在共享服务中，或使用应用层功能。

运行状况探测是可用性信号，不是完整的合成测试。TCP 探测会检查能否建立连接。HTTP 或 HTTPS 探测会请求一个路径并评估响应。应用程序应公开一个能够反映此流量就绪状态的路径。如果探测只检查进程是否接受 TCP 连接，那么即使实例的依赖项不可用，它仍可能被标记为健康。相反，依赖项检查过于严格时，共享的下游故障可能导致所有后端都被移除。请选择与服务恢复行为匹配的探测协议、端口、路径、间隔和不健康阈值。

入站 NAT 规则与负载均衡规则不同。NAT 规则会将特定前端端口映射到特定后端实例和端口。它适用于直接管理或故障排除路径，不过管理访问通常应使用 Bastion 之类的受控服务。NAT 规则不会在池中分散请求。避免将相同的前端协议和端口分配给互相冲突的规则。

出站连接也需要单独设计。显式出站规则定义后端实例如何使用公共前端进行 SNAT。与依赖隐式行为相比，这能让出站源地址和分配的端口容量更可预测。请估算并发出站连接数和 SNAT 端口需求。如果工作负载需要大规模且可预测的出站连接，请比较 NAT Gateway 与 Load Balancer 出站规则，不要假设入站规则也会提供出站连接能力。

### 比较不同决策

| 要求 | Load Balancer 选择 | 适用原因 |
| --- | --- | --- |
| 专用客户端需要区域 TCP 终结点 | 内部区域前端 | 可通过专用路由访问该前端 |
| Internet 客户端需要区域 TCP 终结点 | 公共区域前端 | 该前端可通过公共网络寻址 |
| 单个第 4 层入口点横跨多个区域 | 跨区域 Load Balancer | 区域负载均衡器仍作为区域后端 |
| 客户端请求需要 URL 或主机路由 | Application Gateway | Load Balancer 不会检查 HTTP 应用程序数据 |
| 某个后端需要固定的入站端口映射 | 入站 NAT 规则 | NAT 会将前端端口映射到特定实例 |
| 后端需要稳定且明确的 SNAT 行为 | 显式出站规则或 NAT Gateway | 出站流量与入站分发分别配置 |

## 实际工作方式

售票平台在美国东部区域的规模集中运行两个 API 实例。API 侦听 TCP 8443，而客户端连接到 TCP 443。就绪终结点只有在进程已加载其配置并能够处理请求后才会返回 HTTP 200。客户流量需要使用 Standard 公共前端，支付合作伙伴则要求使用已知的出站源地址。

操作员先从规模集创建后端池，然后在 API 实际侦听的端口和就绪路径上创建探测。规则将前端 TCP 443 连接到后端 TCP 8443。明确记录这一映射很有价值：这样审核人员就不会误以为 VM 在 443 端口侦听。在门户中，对应的操作顺序是 Load balancers、所选资源、Backend pools、Health probes 和 Load balancing rules。前端在 Frontend IP configuration 下创建。名称应能标明环境和用途，例如 `fe-public-prod` 和 `probe-api-ready`。

用于配置规则的 Azure CLI 示例：

```bash
az network lb rule create \
  --resource-group rg-ticketing-prod \
  --lb-name lb-ticketing-east \
  --name rule-https-api \
  --protocol Tcp \
  --frontend-port 443 \
  --backend-port 8443 \
  --frontend-ip-name fe-public-prod \
  --backend-pool-name pool-api \
  --probe-name probe-api-ready \
  --idle-timeout 15
```

该命令假设 Load Balancer、前端、池和探测已存在。应用命令前，工程师会确认前端使用 Standard SKU，池包含预期的规模集，并且 Load Balancer 可以访问探测路径。后端子网的网络安全规则必须允许探测流量和应用程序流量。规则的语法即使正确，如果探测被阻止或应用程序返回意外状态，后端成员仍可能全部处于不健康状态。

对于合作伙伴出站流量，工程师会记录同一公共地址是否适合用于 SNAT，以及端口容量能否满足连接需求。如果使用出站规则，其后端池必须是预期的池，前端公共地址也必须是合作伙伴批准的地址。如果改用 NAT Gateway，则要在子网级别进行关联，并审核其地址容量和路由影响。合作伙伴应将出站路径实际使用的地址加入允许列表，而不能仅凭假设使用入站客户前端的地址。

部署分阶段进行。首先部署运行状况终结点，并从获准的网络确认其响应。接着添加一个后端并验证探测状态。然后添加规则，并测试公共侦听器和合作伙伴出站流量。最后扩展池，并观察运行状况和连接分布。回滚时，应先移除或禁用新规则，再更改现有前端；如果其他服务仍在使用共享公共 IP，就不要删除它。

:::predict 工单 API 在前端 TCP 443 上接收客户流量，在后端 TCP 8443 上侦听。添加新探测后，所有池成员都显示为不健康。在更改负载均衡规则之前，哪些检查最有助于缩小可能原因的范围？
先检查探测的协议、后端端口、就绪路径、预期响应，以及来自 Load Balancer 子网的网络安全规则。即使前端到后端的端口映射正确，只要探测指向了错误端口或路径，也会把所有实例标记为不可用。确认应用程序在配置路径上返回其文档所述的正常响应，并确认后端池包含预期的规模集。然后检查探测状态和规则关联。不要根据虚拟机的电源状态推断后端已就绪，也不要通过更改出站 SNAT 来解决入站运行状况结果。某个成员恢复正常后，应分别测试客户侦听器和合作方出站连接，因为入站流量分配与出站源地址转换属于不同配置。
:::

:::warning 常见问题
- 用 Load Balancer 进行 URL 路由。它只处理传输层地址和端口组合，因此依赖主机或路径进行路由时，应使用能够识别 HTTP 的服务。
- 把探测当成完整的用户事务。探测应能表明后端是否就绪，同时避免因外部依赖项故障而移除所有实例。
- 假设入站规则会为实例提供出站访问。请单独配置并验证 SNAT。
- 将源 IP 关联用作共享会话状态的替代方案。NAT、代理或运营商网络可能使许多用户集中在同一个地址后面。
- 只配置跨区域前端，却没有在其后配置区域 Load Balancer 和正常运行的区域容量。
- 在入站 NAT 规则中重复使用生产前端端口。部署前请检查协议和端口是否唯一。
:::

:::exam-lens 考试重点
- 将第 4 层 TCP 或 UDP 分发与合适的 Load Balancer 范围相匹配。
- 区分公共与内部前端，以及区域与跨区域设计。
- 识别后端池、规则、前端和运行状况探测各自的作用。
- 区分负载均衡、入站 NAT 和出站 SNAT 需求。
- 判断何时需要使用 Application Gateway 进行 HTTP 感知路由。
:::

## 总结

- Load Balancer 在第 4 层分发 TCP 和 UDP 流。
- 前端、后端池、探测和规则必须在端口与协议方面相互匹配。
- 公共、内部、区域和跨区域选项分别满足不同的可访问性和复原能力需求。
- 探测决定后端是否有资格接收流量；它应测量有效的就绪状态，同时避免过度依赖其他依赖项。
- 入站 NAT 将一个端口映射到一个实例，出站 SNAT 则需要单独设计。
- Standard 是新建 Load Balancer 部署的当前选择。
