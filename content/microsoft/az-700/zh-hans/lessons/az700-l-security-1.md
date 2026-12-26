---
id: az700-l-security-1
exam: az-700
exam_version: Skills measured as of July 27, 2026
objective_ids:
- az700-security-1
lang: zh-hans
title: 应用和排查 Azure 网络安全控制措施
summary: 使用 NSG 和 ASG 筛选工作负载流量，使用 IP 流验证诊断决策，并恰当选择 Bastion 和 VNet Manager 安全功能。
origin: ai-draft
sources:
- url: https://learn.microsoft.com/en-us/azure/virtual-network/network-security-groups-overview
  title: Azure network security groups overview (Microsoft Learn)
  checked: 2026-12-13
  expect:
  - A network security group contains security rules
  - lower numbers have higher priority
  - Rules are processed in priority order
- url: https://learn.microsoft.com/en-us/azure/virtual-network/application-security-groups
  title: Application security groups (Microsoft Learn)
  checked: 2026-12-13
  expect:
  - network interfaces assigned to an application security group
  - group virtual machines and define network security policies based on those groups
- url: https://learn.microsoft.com/en-us/azure/network-watcher/diagnose-vm-network-traffic-filtering-problem
  title: Diagnose a virtual machine network traffic filtering problem (Microsoft Learn)
  checked: 2026-12-13
  expect:
  - Using the IP flow verify results, you determine the security rule
  - effective security rules for a network interface to determine
- url: https://learn.microsoft.com/en-us/azure/bastion/bastion-overview
  title: What is Azure Bastion? (Microsoft Learn)
  checked: 2026-12-13
  expect:
  - supports all VMs in the virtual network using private IP addresses
  - your virtual machines don't need a public IP address
- url: https://learn.microsoft.com/en-us/azure/network-watcher/vnet-flow-logs-manage
  title: Manage Virtual Network Flow Logs (Microsoft Learn)
  checked: 2026-12-13
  expect:
  - Create a flow log for your virtual network, subnet, or network interface
  - This flow log is saved in an Azure storage account
- url: https://learn.microsoft.com/en-us/azure/network-watcher/vnet-flow-logs-overview
  title: Virtual Network Flow Logs overview (Microsoft Learn)
  checked: 2026-12-13
  expect:
  - log information about IP traffic flowing through a virtual network
  - Virtual network flow logs are a feature of Azure Network Watcher
- url: https://learn.microsoft.com/en-us/azure/virtual-network-manager/concept-security-admins
  title: Security admin rules in Azure Virtual Network Manager (Microsoft Learn)
  checked: 2026-12-13
  expect:
  - security admin rules have a higher priority than NSGs
  - are evaluated before NSG rules
  - traffic evaluation terminates after the security admin rule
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
一家软件公司在多个 Azure 虚拟网络中部署了三个应用层。一次新部署将 Web 和 API 虚拟机放在不同子网中。更改网络安全组后，API 运行状况检查失败。安全团队还希望管理员能够连接到 Linux 和 Windows 计算机，同时不开放公共管理端口。你需要找出阻止流量的规则、修正流量策略，并说明哪些控制措施适用于本地和集中管理。
:::

## 需要了解的内容

### 网络安全组用于筛选流量

网络安全组（NSG）包含入站和出站安全规则。规则会根据源、目标、协议、端口范围、方向和访问操作等流量属性进行匹配。优先级决定评估顺序。数值较低的优先级先于数值较高的优先级进行评估。匹配规则一旦确定操作，后续规则就不会覆盖它。因此，放在范围更广的拒绝规则之后的精确允许规则可能永远不会被评估到。

Azure 会在 NSG 中提供默认规则。自定义规则如果优先级更高，可以先于这些默认规则生效。请查看有效规则集，而不只是资源中的自定义条目。NSG 可以关联到子网，也可以关联到网络接口。当两个层级都适用时，流量必须通过这两个位置的相关控制。在一个层级允许流量，并不能取消另一个层级的拒绝操作。

理解流量时要考虑有状态行为。如果允许一个入站连接，该连接的响应流量会作为已建立连接的一部分进行处理。不要因此推断每个反向方向都需要匹配一条范围广泛的入站规则。对于从反向方向发起的新连接，应单独评估该方向的规则。

### 应用程序安全组让规则跟随角色

应用程序安全组（ASG）允许你在 NSG 规则中按应用程序角色引用虚拟机网络接口。与其在多条规则中反复填写会变化的专用 IP 地址，不如将接口加入 `asg-web` 和 `asg-api` 等组，然后在受支持的规则中将这些组用作源或目标。规则可以表达允许 Web 工作负载通过应用程序端口访问 API 工作负载，同时拒绝其他入站流量。

ASG 本身不是防火墙。它是 NSG 规则使用的分组引用。对于会变化或横向扩展的工作负载，ASG 可以简化策略，但网络接口和规则仍须正确配置。请确认接口已关联到预期的 ASG，并确认规则使用了正确的方向和目标端口。

部署时，先创建 NSG，添加经过批准的入站或出站规则，然后将 NSG 关联到预期的子网或网络接口。只有当网络接口与该组已有接口属于同一个虚拟网络时，才将其加入 ASG。然后在 NSG 规则中引用该组。请同时检查规则关联和接口成员资格。规则即使编写正确，如果 VM 不在其适用范围内或不属于所引用的 ASG，也不会生效。

### 更改规则前先诊断

Network Watcher 中的 IP 流验证会针对某个虚拟机，按照五元组风格的流量信息评估有效网络安全配置。你需要提供方向、协议、本地和远程地址以及端口。结果会指出受测流量是允许还是拒绝，并标明负责该决策的规则。它只针对提供的 VM 和流量执行一次即时诊断。它不能证明应用程序运行正常、名称解析成功或存在正在侦听的进程。

有效安全规则会显示 Azure 合并相关 NSG 关联和默认规则后，应用于网络接口的规则。需要检查完整规则集时，请使用此功能。Network Watcher 的连接故障排除功能可帮助诊断更广泛的可达性问题。如需持续记录流量，请使用虚拟网络流日志。日志目标可以是虚拟网络、子网或网络接口，并可为记录选择存储帐户。必须注册 Microsoft.Insights 资源提供程序才能启用日志记录。流记录提供网络流量事实和评估信息，可帮助定位异常流量或被拒绝的流量。请结合时间、源和目标地址、端口、协议、方向及决策上下文进行解读。使用记录调查趋势或确认观察到的流量，不要用它代替使用 IP 流验证测试当前 NSG 决策。

门户操作路径为 Network Watcher、Logs、Flow logs、Create。选择 Virtual network 作为日志类型，选择目标和存储帐户，在可用时配置保留期，然后检查并创建。NSG 流日志计划于 September 30, 2027 停用。Microsoft 记录了迁移到虚拟网络流日志的方案，因此新设计应在满足监控要求时使用当前的 VNet 流日志功能。

### Bastion 会改变管理访问路径

Azure Bastion 可让你通过 VM 的专用 IP 地址，使用浏览器或本机客户端访问虚拟机。管理员连接到 Bastion 服务，再由该服务通过虚拟网络连接到目标 VM。这样无需为每台 VM 分配公共 IP，也无需将 SSH 或 RDP 直接暴露到 Internet。VM 的 NSG 和路由仍须允许预期的 Bastion 到 VM 管理流量。Bastion 不能取代最低权限身份控制、适当授权或安全的工作负载配置。

请明确各自的作用：Bastion 是管理连接服务，不是通用应用程序负载均衡器，也不是 NSG 的替代品。它为管理员提供受控访问路径。使用 NSG 管理网络流量，并使用身份控制决定谁可以发起 Bastion 会话。

### VNet Manager 安全管理规则提供集中策略

Azure Virtual Network Manager 可以在所选网络组中应用安全管理规则。这些规则先于 NSG 规则进行评估，并支持 Allow、Always Allow 和 Deny 操作。Deny 会在 NSG 评估前停止流量。Always Allow 会允许流量并停止后续 NSG 评估。Allow 会将流量交由 NSG 评估，NSG 仍可以拒绝流量。这些规则用于在受管理的网络范围内集中实施策略。NSG 仍适用于工作负载专属的筛选。如果集中规则拒绝某个流量，本地 NSG 的允许规则无法让该流量成功。

| 需求 | 主要控制措施 | 评估或提供的内容 | 诊断线索 |
| --- | --- | --- | --- |
| 允许工作负载层之间使用某个端口 | NSG，可选择配合 ASG 使用 | 流量属性和应用程序角色组 | IP 流验证会标出匹配的规则 |
| 避免在层级规则中维护 VM IP 列表 | 在 NSG 规则中引用的 ASG | 网络接口在应用程序组中的成员资格 | 检查 ASG 成员资格和有效规则 |
| 在受管理的虚拟网络间集中拒绝流量 | VNet Manager 安全管理规则 | NSG 评估前应用的集中策略 | 检查管理规则的范围和操作 |
| 安全地访问 VM 进行管理 | Azure Bastion 和 VM 网络控制措施 | 到 VM 专用地址的会话路径 | 检查 Bastion 配置和 VM 端规则 |
| 检查应用于 VM 接口的规则 | 有效安全规则 | 来自适用 NSG 的合并规则 | 将有效规则列表与预期关联进行比较 |

## 实际工作方式

假设 `vm-web-01` 的地址为 `10.20.1.4`，必须通过 TCP 8443 调用地址为 `10.20.2.5` 的 `vm-api-01`。NSG 策略应允许这一特定流量，并拒绝无关的入站流量。编辑前，先确定 NSG 关联在 API 子网、API NIC，还是两者都有。检查 API NIC 的有效规则，并记录适用于其网络组的任何 VNet Manager 安全管理规则。

在门户中打开 Network Watcher，选择 IP flow verify，选中 API 虚拟机及其网络接口，然后输入入站方向、TCP、本地 IP `10.20.2.5`、本地端口 `8443`、远程 IP `10.20.1.4`，以及测试所用的客户端源端口。结果会指出允许或拒绝该流量的规则。如果结果报告了拒绝规则，请将该规则的优先级和范围与已批准的 Web 到 API 通信需求进行比较。不要仅仅为了让探测结果显示成功，就添加来自 `VirtualNetwork` 或 `Internet` 的宽泛允许规则。

NSG 规则可以使用 ASG 表示层级之间的关系。例如，API 侧的入站规则可以将源设为 `asg-web`，将目标设为 `asg-api`，并指定 TCP 和目标端口 8443。相关接口必须属于这些组。如果规则使用明确地址，请记录如何维护地址变更。根据组织策略，对所有其他源保持单独的拒绝策略。

应用经过批准的规则更改后，使用相同的元组重新运行 IP 流验证。然后测试实际的应用程序路径。确认 DNS 将 API 名称解析到预期地址、API 进程正在侦听 8443，并且主机防火墙和应用程序授权允许该请求。IP 流验证只针对其输入评估 Azure 网络安全决策，不能证明服务运行正常。

如需建立管理会话，请在目标虚拟网络设计中部署或使用 Azure Bastion。用户选择 VM，并通过 Bastion 使用 VM 的专用地址进行连接。只有在确认 Bastion 路径和操作访问需求后，才移除不必要的公共 IP 和直接从 Internet 进行管理的规则。如果 VNet Manager 将始终拒绝规则应用于管理流量，请先检查该集中策略，再调整 VM 的 NSG。经过优先评估的集中拒绝规则无法通过本地 NSG 更改覆盖。

### 按照有条理的顺序排查

1. 根据发生故障的应用程序流量，确认源和目标地址、协议、端口及方向。
2. 针对目标 VM 运行 IP 流验证，并记录标出的规则和操作。
3. 检查有效安全规则，以及子网和 NIC 上的 NSG 关联。
4. 检查是否有 VNet Manager 安全管理规则在 NSG 规则之前生效。
5. 只更改与已批准通信需求冲突的规则。
6. 重新测试完全相同的流量，然后验证 DNS、路由、主机防火墙、侦听进程和应用程序授权。

按照这一顺序排查，可以让诊断始终围绕实际连接展开，也能避免为无关流量添加规则，或把网络允许决策误认为应用程序运行正常。

:::predict IP flow verify 报告 API 流量已被 NSG 允许，但数据包仍未到达服务。该 VNet 属于一个由中心统一管理安全规则的网络组。工程师在修改 NSG 前应检查什么？
检查适用的 VNet Manager 安全管理规则范围和操作，再将 API 接口的有效安全规则与预期流量进行比较。中心拒绝规则的优先级高于 NSG，因此本地允许规则无法覆盖它。如果安全评估允许流量继续通过，再检查路由、主机防火墙、侦听器和应用。保留准确的流量五元组和结果，不要添加宽泛的 NSG 规则。
:::

:::warning 常见问题
- **把优先级顺序看反。** 数值较低的 NSG 优先级先进行评估。添加新规则前，请检查有效规则的顺序。
- **只查看一个 NSG。** 子网和 NIC 的 NSG 关联都可能影响流量。请检查目标接口上的有效规则。
- **把 ASG 当成独立防火墙使用。** ASG 只为规则提供应用程序组引用。请创建或更新使用这些引用的 NSG 规则。
- **以为 IP 流验证会测试应用程序。** 它检查所提供流量对应的 Azure 安全决策。请单独验证 DNS、路由、主机防火墙和服务运行状况。
- **为了方便而将 SSH 或 RDP 开放给 Internet。** 优先使用 Bastion 或已批准的专用管理路径，并且只保留必需的流量。
- **试图用 NSG 允许规则覆盖集中策略。** VNet Manager 安全管理规则先于 NSG 进行评估。请检查其范围和操作。
- **围绕即将停用的 NSG 流日志设计新遥测方案。** 请留意已公布的 September 30, 2027 停用日期，并为新设计评估 VNet 流日志。
:::

:::exam-lens 考试重点
- 根据方向、地址、协议、端口和优先级，判断哪条 NSG 规则匹配某个流量。
- 使用 ASG 表达工作负载之间的关系，而无需对每个 VM 地址进行硬编码。
- 正确解读 IP 流验证和有效安全规则，不要把它们当作应用程序运行状况测试。
- 选择 Bastion，在避免 VM 直接暴露公共管理入口的情况下提供管理访问。
- 识别 VNet Manager 安全管理规则先于 NSG 规则进行评估。
- 选择监控功能时，考虑 NSG 流日志的停用安排。
:::

## 总结

- NSG 使用按优先级排序的规则筛选入站和出站网络流量。
- ASG 让 NSG 规则可以按应用程序角色引用网络接口。
- IP 流验证会为受测流量指出匹配的允许或拒绝规则。
- 有效规则会显示网络接口上实际应用的 NSG 策略。
- Bastion 为 VM 专用地址提供管理连接。
- VNet Manager 安全管理规则会先于 NSG 在集中层面应用。
- NSG 流日志的已公布停用日期为 September 30, 2027。
