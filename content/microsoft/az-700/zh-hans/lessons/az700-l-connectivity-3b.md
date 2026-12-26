---
id: az700-l-connectivity-3b
exam: az-700
exam_version: Skills measured as of July 27, 2026
objective_ids:
- az700-connectivity-3
lang: zh-hans
title: ExpressRoute 对等互连、网关和路由操作
summary: 配置线路对等互连和网关连接，然后分析路由、加密和故障检测。
origin: ai-draft
sources:
- url: https://learn.microsoft.com/en-us/credentials/certifications/resources/study-guides/az-700
  title: AZ-700 study guide
  checked: '2026-12-12'
  expect:
  - Create and configure an ExpressRoute gateway
- url: https://learn.microsoft.com/en-us/azure/expressroute/expressroute-circuit-peerings
  title: ExpressRoute circuits and routing domains
  checked: '2026-12-12'
  expect:
  - Each peering consists of a pair of independent BGP sessions
  - An ExpressRoute circuit can have one or both peerings enabled
  - Each circuit has a fixed bandwidth
- url: https://learn.microsoft.com/en-us/azure/expressroute/expressroute-howto-linkvnet-portal-resource-manager
  title: Connect a VNet to an ExpressRoute circuit
  checked: '2026-12-12'
  expect:
  - Ensure that Azure private peering gets configured
  - link a virtual network to Azure ExpressRoute circuits
- url: https://learn.microsoft.com/en-us/cli/azure/network/express-route?view=azure-cli-latest
  title: Azure CLI ExpressRoute reference
  checked: '2026-12-12'
  expect:
  - Get the details of an express route peering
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
一家制造公司有一条已启用的 ExpressRoute 线路，但其新的 Azure VNet 无法访问工厂网络。线路显示为已预配，而服务提供商报告称专用对等互连已启用。工程师必须分层检查路径，确认 VNet 网关连接，并修正路由通告，同时不更改无关的 Microsoft 公共服务路由。
:::

## 需要了解的内容

### 对等互连属于独立的路由域

ExpressRoute 线路可以启用 Azure 专用对等互连、Microsoft 对等互连，或同时启用两者。专用对等互连承载通过 ExpressRoute 网关连接的专用 Azure 虚拟网络的路由。Microsoft 对等互连用于受支持的 Microsoft 公共服务。每种对等互连都有冗余 BGP 会话。线路资源正常运行本身并不能证明已配置正确的对等互连，也不能证明路由正在交换。

应将对等互连视为不同的设计对象。对于专用对等互连，应规划对等互连配置所需的客户侧和 Azure 侧子网、ASN 值、服务提供商提供的 VLAN 信息以及 BGP 地址。对于 Microsoft 对等互连，应根据当前 Microsoft 指南核实受支持的服务、公共前缀要求和路由筛选器。避免向 Microsoft 公共服务对等互连通告范围过广的内部路由集。

### 网关将 VNet 连接到专用对等互连

VNet 需要 ExpressRoute 虚拟网络网关，以及一个将该网关链接到线路的连接对象。只要具备所需权限并完成配置，线路和 VNet 可以位于不同订阅中。线路必须由连接服务提供商启用，并且必须先配置专用对等互连，连接才有用。

网关选择取决于容量和功能。查看当前网关 SKU 指南，了解吞吐量、扩展能力和 FastPath 资格。较大的线路不会自动让小型网关承载相同速率的流量。端到端上限受线路、网关、服务提供商、客户边缘设备和工作负载模式影响。应使用测量结果和已发布的 SKU 指南，而不是将线路带宽等同于应用程序吞吐量。

### 路由通告决定可达性

BGP 动态交换前缀。客户边缘设备向 Microsoft 通告本地部署路由，Azure 则向客户通告符合条件的 VNet 前缀。路由可能缺失，因为网络未通告、VNet 未连接、地址空间重叠，或中间路由筛选器拒绝了该路由。路由也可能存在，但被更具体或优先级更高的路由取代。

创建连接前应规划通告的前缀。路由集应足够精简，只满足业务需要。在可用的情况下，检查两侧的有效路由和已学习路由。如果路由缺失，请将预期前缀与实际 BGP 表以及 Azure 连接状态进行比较。如果路由从未通告，不要一开始就更改网关 SKU。

### 加密和 BFD 是额外的控制措施

ExpressRoute 提供专用连接，但专用传输本身并不意味着流量已实现端到端加密。如果策略要求加密，应设计 IPsec over private connection 等覆盖网络，并确认两端支持相应配置。覆盖网络会占用资源，并可能改变有效 MTU，因此应测试大数据包和应用程序行为。不能仅仅因为线路避开了公共互联网，就称其已加密。

双向转发检测 (BFD) 有助于更快地检测受支持对等端之间的转发路径故障，无需等待常规 BGP 保持计时器超时。它必须在相关的完整路径上受支持并完成配置。BFD 无法修复故障线路，检测协议也不能保证应用程序恢复。仍需测试路由收敛、备用容量和工作负载重试行为。

### 按顺序诊断连接

按层检查：服务提供商线路预配、Azure 线路状态、预期的对等互连状态、BGP 会话状态、路由交换、网关预配、VNet 连接状态、有效路由，最后检查安全控制和应用程序侦听行为。此顺序有助于区分控制平面问题与数据平面或应用程序问题。

| 症状 | 首先检查的证据 | 可能所在层 |
| --- | --- | --- |
| 线路未预配 | 服务提供商预配状态和服务密钥映射 | 服务提供商交接 |
| 对等互连已断开 | VLAN、ASN、BGP 地址和会话状态 | 对等互连配置 |
| BGP 已建立，但子网不可访问 | 通告的前缀和有效路由 | 路由 |
| 线路和路由看似正常，但 VNet 未连接 | 网关和连接预配状态 | Azure 网关连接 |
| 小流量正常，大型传输停滞 | MTU、分段和覆盖网络行为 | 数据包转发 |
| 故障转移时间超过目标 | BFD 支持、路由收敛和备用路径 | 复原能力运维 |

## 实际工作方式

针对工厂网络中断，工程师记录发生故障的 VNet 前缀和一个可正常访问的本地部署目标。他们检查线路资源，并确认服务提供商已完成预配。随后检查专用对等互连，并验证两个 BGP 会话均已建立。客户路由器的通告前缀表必须包含工厂网络范围，Azure 侧也必须学习到预期路由。

接下来，工程师检查 VNet 是否有 ExpressRoute 网关，以及该网关的连接是否引用了正确的线路。他们会验证 VNet 地址空间与工厂前缀不存在重叠。在测试 VM 上，有效路由可以显示预期的本地部署前缀是否指向虚拟网络网关。确认路由后，才检查网络安全规则和主机防火墙设置。

变更请求应明确说明修正前后的预期路由：

```text
目标：10.80.0.0/16
Azure 中的预期下一跃点：虚拟网络网关
预期通告路径：客户边缘到专用对等互连
验证：BGP 学习到的路由、VM 有效路由、应用 TCP 检查
回滚：恢复之前已批准的前缀筛选器并重新检查 BGP 表
```

以上前缀仅为示例。它们必须与组织分配的地址规划相符。如果需要加密，网络团队应另外记录隧道终结点、算法、密钥轮换和 MTU 测试，并采用受支持的 Microsoft 设计。运维人员应在计划的维护窗口中测试 BFD 和线路故障转移，测量路由丢失和应用程序恢复情况，而不能假定 BGP 指示灯为绿色就代表测试成功。

### 使用 Azure CLI 检查专用对等互连

选择正确的订阅后，查询对等互连状态，不更改配置：

```bash
az network express-route peering show \
  --circuit-name er-primary \
  --name AzurePrivatePeering \
  --resource-group rg-network \
  --output json
```

结合查询返回的状态和前缀详细信息，并参考网络两端的 BGP 证据。此查询无法证明应用程序流量具有有效的返回路径。

### 案例演练：让故障路由留在专用对等互连路径中

服务提供商的报告确认线路和专用对等互连正常，但 VNet 仍需要自己的网关连接和正确的路由交换。先检查 VNet 连接状态、网关部署情况以及通往工厂前缀的有效路由。比较数据中心通告的前缀与 Azure 学习到的前缀，然后检查 VNet 地址范围的返回路由通告。路由可能缺失、比预期更具体，或在某个边界被筛除。更改配置前，记录准确的源前缀、目标前缀和下一跃点。此诊断针对的是专用路径，因此不要检查 Microsoft 公共对等互连；更改它无法修复缺失的 VNet 网关或专用路由，还可能干扰无关服务。进行范围明确的修正后，从有代表性的终端验证两个方向，并确认无关的公共服务路由未发生变化。工单应记录学习到的路由和测试结果，以便今后接入 VNet 时重复使用相同检查。

:::predict ExpressRoute 已预配且专用对等互连已启用，但新的 VNet 无法访问工厂；必须保持无关的 Microsoft 公共服务路由不变。工程师应追踪什么？
验证 VNet 的 ExpressRoute 网关连接、网关子网和专用对等互连路由通告，然后检查两个方向的有效路由。只修复缺失的专用前缀路径，并重新测试工厂目标；针对这个专用网络可达性问题，不要更改 Microsoft 对等互连。
:::

:::warning 常见陷阱
- 将专用对等互连和 Microsoft 对等互连视为可互换。确认需求指定的是哪种流量类别。
- 认为线路处于活动状态就表示 VNet 已连接。验证网关和连接对象。
- 通告错误或重叠的前缀。根据 IPAM 比较 BGP 表和有效路由。
- 只根据线路带宽选择网关。应单独评估网关容量和 FastPath 前提条件。
- 声称 ExpressRoute 默认会加密有效负载。如果策略要求加密，应添加并验证加密设计。
- 将 BFD 单独视为复原能力解决方案。它负责检测故障，仍需备用路由和应用程序恢复机制。
:::

:::exam-lens 考试重点
- 根据工作负载需求选择专用对等互连、Microsoft 对等互连或两者。
- 通过 ExpressRoute 网关和连接来连接 VNet。
- 建议路由通告方式并诊断路径缺失问题。
- 判断何时需要加密或 BFD，以及各自的作用。
- 区分服务提供商、线路、对等互连、网关、路由和安全故障。
:::

## 总结

- 对等互连是各自具有独立配置的不同 BGP 路由域。
- 访问专用 VNet 需要专用对等互连和网关连接。
- 路由必须沿整条路径完成通告、学习和选择。
- 如有要求，必须采用明确且受支持的设计来实现加密。
- BFD 可以改善故障检测，但无法提供备用路径。
- 应按顺序从服务提供商状态排查到应用程序行为。
