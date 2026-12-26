---
id: az700-l-connectivity-3
exam: az-700
exam_version: Skills measured as of July 27, 2026
objective_ids:
- az700-connectivity-3
lang: zh-hans
title: ExpressRoute 电路模型、容量规划与韧性设计
summary: 根据专用连接需求选择 ExpressRoute 模型、电路层级和韧性设计。
origin: ai-draft
sources:
- url: https://learn.microsoft.com/en-us/credentials/certifications/resources/study-guides/az-700
  title: AZ-700 study guide
  checked: '2026-12-12'
  expect:
  - Design and implement ExpressRoute to meet requirements
- url: https://learn.microsoft.com/en-us/azure/expressroute/expressroute-introduction
  title: Azure ExpressRoute overview
  checked: '2026-12-12'
  expect:
  - extend your on-premises networks into the Microsoft cloud
  - Each ExpressRoute circuit consists of two connections
  - Microsoft recommends that you establish connection to two ExpressRoute circuits
- url: https://learn.microsoft.com/en-us/azure/expressroute/expressroute-circuit-peerings
  title: ExpressRoute circuits and routing domains
  checked: '2026-12-12'
  expect:
  - ExpressRoute circuits connect your on-premises infrastructure to Microsoft
  - Each circuit has a fixed bandwidth
  - New ExpressRoute circuits can include two independent peerings
- url: https://learn.microsoft.com/en-us/cli/azure/network/express-route?view=azure-cli-latest
  title: Azure CLI ExpressRoute reference
  checked: '2026-12-12'
  expect:
  - List all ExpressRoute circuits for the current subscription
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
一家地区医院正将患者预约系统迁移到 Azure。网络团队需要从两个数据中心获得可预测的专用连接，在另一个地缘政治区域访问 Azure 以用于恢复，并且要求设计能够承受服务提供商或对等互连位置中断。采购团队收到了 ExpressRoute Local、Standard、Premium 和 ExpressRoute Direct 的报价，但这些名称代表不同的决策。
:::

## 需要了解的内容

### 连接模型描述服务提供商交接方式

ExpressRoute 电路是客户网络与 Microsoft 之间的逻辑第 3 层连接，通过连接服务提供商或受支持的直连模型建立。电路不是 Azure 安装在你数据中心中的物理电缆。应根据客户边缘网络与 Microsoft 网络的连接位置，以及由哪一方提供交叉连接，选择连接模型。

常见的服务提供商安排包括任意到任意 IP VPN、点对点以太网，以及通过托管设施中的交换节点建立虚拟交叉连接。在每种情况下，服务提供商都必须支持所需的 ExpressRoute 位置和电路带宽。服务提供商配置其一侧，而 Azure 提供电路资源及其服务密钥。服务密钥用于标识待配置的电路。它不是密码，不应视为安全凭据。

ExpressRoute Direct 是另一种交接模型。客户通过专用端口，在受支持的对等互连位置连接到 Microsoft。Direct 可支持更大的总容量，并让客户更灵活地在端口上创建电路。同时，它也将更多运营责任交给客户，包括物理连接、端口利用率和冗余规划。Direct 端口不能替代对当前文档中区域可用性和具体带宽选项的核查。

### 区分电路层级和电路带宽

电路带宽是该电路上已启用对等互连共享的配置容量。这并不意味着每个对等互连都能分别获得全部容量。由于协议开销、网关容量、本地限制、服务提供商流量整形或共享电路繁忙，应用程序的吞吐量可能更低。

SKU 层级控制地理覆盖范围及相关功能。Local 适用于连接到与附近 ExpressRoute 位置相关联的 Azure 区域。Standard 可连接到与对等互连位置相关联的地缘政治区域内的目标。Premium 可将覆盖范围扩展至跨地缘政治边界，并支持更大的路由限制。这些选择不会创建额外的物理电路。如果设计需要跨区域覆盖，应选择合适的层级，并在实施前确认目标区域和服务支持情况。

ExpressRoute Direct 并非单纯的更高层级。Direct 描述物理连接模型。Local、Standard 和 Premium 描述电路覆盖范围。不要仅因工作负载需要跨地理范围连接就选择 Direct，也不要假设 Premium 能提供物理路径多样性。

### 区分内置冗余和站点韧性

ExpressRoute 电路在其对等互连位置连接到 Microsoft 边缘路由器，并具有冗余连接。这可以防护单个 Microsoft 边缘设备故障，但无法防护服务提供商中断、客户路由器故障、建筑问题或对等互连位置中断。因此，单个电路并不等同于端到端灾难恢复设计。

对于有高可用性要求的工作负载，应评估在不同 ExpressRoute 位置建立第二条电路、采用不同的服务提供商路径、使用不同的客户边缘设备，以及采用独立的电源或建筑路径。Microsoft 建议在两个对等互连位置部署两条电路，以实现最高韧性。单独的 VPN 路径也可提供备用路由，但必须将其容量和路由行为纳入恢复计划。如果冗余电路共用同一管道或服务提供商汇聚点，可能无法提供预期的物理独立性。

### Global Reach、FastPath 和 Direct 解决不同问题

Global Reach 通过 ExpressRoute 电路连接客户场所，让流量能够经由 Microsoft 网络在本地站点之间传输。这不代表每个 Azure 虚拟网络都会自动连接，也不会自行增加电路带宽。

FastPath 是某些 ExpressRoute 网关连接支持的选项。它允许符合条件的流量在不经过虚拟网络网关数据路径的情况下到达虚拟网络资源。依赖此功能前，应检查支持的网关 SKU、电路配置和功能限制。它不会取消网关连接的需要，也不会让所有路由都符合条件。

ExpressRoute Direct 为客户提供连接至 Microsoft 的专用端口。它不是连接两个本地网络的功能。此类用例对应 Global Reach。对于跨地理范围的覆盖，应考虑 Premium 层级；对于位置韧性，应在不同位置部署冗余电路。

| 需求 | 需要评估的设计选择 | 无法保证的事项 |
| --- | --- | --- |
| 连接附近的 Azure 区域，并采用本地数据传输模型 | 在受支持的位置使用 Local 电路层级 | 能够抵御位置故障 |
| 覆盖同一地缘政治区域内的多个区域 | Standard 层级 | 覆盖跨地缘政治边界的区域 |
| 覆盖跨地缘政治边界的区域 | Premium 层级及路由限制需求 | 额外的物理路径多样性 |
| 通过 Microsoft 连接两个客户站点 | 在符合条件的电路上启用 Global Reach | 单独实现 Azure VNet 连接 |
| 绕过符合条件的网关数据路径 | FastPath 支持情况及前提条件 | 普遍支持无网关连接 |
| 使用专用高容量端口交接 | ExpressRoute Direct | 自动实现灾难恢复 |
| 承受对等互连位置中断 | 在不同位置部署相互独立的电路 | 服务提供商路径汇聚时仍能保持独立 |

### 围绕路由和服务覆盖范围进行规划

ExpressRoute 使用边界网关协议动态交换路由。专用对等互连路径用于 Azure 虚拟网络地址空间。Microsoft 对等互连适用于受支持的 Microsoft 公共服务，需要单独规划路由和地址。只选择符合需求的对等互连。启用 Microsoft 对等互连并不会让私有 VNet 路由通过该对等互连变得可用。

服务提供商、电路层级和对等互连位置会限制流量可到达的位置。架构应列出源前缀、目标前缀、路由通告和预期的故障转移路径。确认地址空间与已连接网络没有重叠。BGP 无法让含糊不清的重叠前缀变得安全。对于恢复设计，应记录电路故障时撤销哪条路由，以及预期由哪条备用路径接管。

## 实际工作方式

这家医院的主数据中心靠近一个受支持的 ExpressRoute 位置，恢复数据中心位于另一个大都市区域。Azure 工作负载运行在两个区域。评审从需求入手，而不是猜测 SKU。

1. 列出每个站点必须访问的 Azure 区域和 Microsoft 服务。标明流量是否必须跨越地缘政治边界。
2. 询问服务提供商可从每个站点交付哪些对等互连位置和物理路由。要求提供路径多样性的证据，而不只是两条 BGP 会话。
3. 估算两个方向的峰值流量。纳入复制突发流量、备份、故障转移负载和增长需求。将估算值与电路容量和网关吞吐量进行比较。
4. 根据地理覆盖需求选择 Local、Standard 或 Premium。只有在交接和运营模型需要专用端口时，才评估 Direct。
5. 对高关键性路径，在不同对等互连位置部署两条电路。在可行时采用不同的服务提供商路径和客户边缘路径。
6. 与两个网络团队一起定义专用对等互连、BGP 通告、身份验证和路由筛选器。确认每一方只通告预期前缀。
7. 在计划中的变更窗口内测试电路路由撤销。记录收敛时间、应用影响，以及故障转移后承载流量的路由。

简要的设计记录可以如下所示：

```text
主线路：位置 A 的 ER 线路，Premium，专用对等互连
恢复线路：位置 B 的 ER 线路，Premium，专用对等互连
提供商路径：物理分离，已由提供商验证
Azure 区域：West Europe 和 East US
本地前缀：10.40.0.0/16, 10.52.0.0/16
故障转移测试：撤销主客户 BGP 会话，观察恢复路由
```

前缀列表仅供说明。请将其替换为经企业 IP 规划批准、互不重叠的前缀。只有在负责人就路由通告、电路容量、网关选择、服务提供商职责和故障转移验收标准达成一致后，设计才算完整。

### 使用 Azure CLI 检查电路清单

使用只读 CLI 列表操作，将计划中的电路与订阅清单进行比较。此命令不会创建或更改资源。

```bash
az network express-route list --resource-group rg-network --output table
```

请将资源组替换为已批准的环境。将电路名称、位置、层级和服务提供商状态与设计记录进行比较。此检查只是评审依据之一，不能证明服务提供商路径具有物理多样性。

:::predict 医院需要从两个数据中心建立专用连接、访问另一个地缘政治区域中的 Azure，并能应对服务提供商或对等互连位置中断；哪些 ExpressRoute 决策应分别处理？
根据服务可达范围和容量选择线路层级及带宽；只有专用端口模式符合需求时才考虑 ExpressRoute Direct；针对所述故障分别设计线路和站点冗余。确认跨区域可达需求并测试路由；单条线路的冗余无法防护每个服务提供商站点。
:::

:::warning 常见陷阱
- 将单条电路中的两条 Microsoft 边缘连接视为能够防护服务提供商或站点中断。如果需求涵盖这些故障，应使用不同位置和多样化路径。
- 混淆 Premium 和 ExpressRoute Direct。Premium 是覆盖范围层级，Direct 是物理连接模型。
- 假设每个对等互连都能独立使用全部电路带宽。带宽由电路共享，端到端吞吐量还受其他因素限制。
- 仅根据区域名称选择层级。请查阅当前文档，确认对等互连位置、关联的 Azure 区域和地理边界。
- 实际需求是访问 VNet，却启用了 Global Reach。Global Reach 用于连接客户站点；访问 VNet 则使用电路对等互连和网关连接。
- 因为电路有冗余 BGP 会话就称其具有韧性。应验证服务提供商、客户边缘和站点路径是否相互独立。
:::

:::exam-lens 考试重点
- 根据交接需求，在服务提供商连接模型和 ExpressRoute Direct 之间做出选择。
- 区分 Local、Standard 和 Premium 的覆盖范围。
- 将 Global Reach 和 FastPath 匹配到各自的预期用例。
- 通过独立电路和不同的对等互连位置设计韧性。
- 考虑共享电路带宽、BGP 路由和前缀规划。
:::

## 摘要

- ExpressRoute 是通过服务提供商或 Direct 交接提供的专用第 3 层连接。
- 电路层级定义覆盖范围；电路带宽定义共享容量。
- 内置边缘冗余无法覆盖所有故障域。
- 不同位置和独立路径是实现最高韧性的关键。
- Global Reach、FastPath 和 Direct 用于解决不同的架构需求。
- 记录通告的前缀，并在受控条件下测试故障转移。
