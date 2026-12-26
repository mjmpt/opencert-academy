---
id: az700-l-connectivity-1
exam: az-700
exam_version: Skills measured as of July 27, 2026
objective_ids:
- az700-connectivity-1
lang: zh-hans
title: 设计 Azure 站点到站点 VPN 网关
summary: 选择站点到站点 VPN 模型、网关配置和可用性设计，然后排查其路由和隧道路径。
origin: ai-draft
sources:
- url: https://learn.microsoft.com/en-us/credentials/certifications/resources/study-guides/az-700
  title: AZ-700 study guide (Microsoft Learn)
  checked: '2026-12-12'
  expect:
  - Design a site-to-site VPN connection
  - Select an appropriate virtual network gateway stock-keeping unit
  - Diagnose and resolve virtual network gateway connectivity issues
- url: https://learn.microsoft.com/en-us/azure/vpn-gateway/vpn-gateway-about-vpn-gateway-settings
  title: About VPN Gateway (Microsoft Learn)
  checked: '2026-12-12'
  expect:
  - A virtual network gateway is composed of two or more Azure-managed VMs
  - The gateway type determines how the virtual network gateway is used
  - Route-based VPN gateways are built on a different platform
- url: https://learn.microsoft.com/en-us/azure/vpn-gateway/tutorial-site-to-site-portal
  title: Create a site-to-site VPN connection (Microsoft Learn)
  checked: '2026-12-12'
  expect:
  - Create a local network gateway
  - Azure VPN gateway and your on-premises VPN device
  - In this tutorial, you use the Azure portal
- url: https://learn.microsoft.com/en-us/azure/vpn-gateway/about-gateway-skus
  title: About gateway SKUs (Microsoft Learn)
  checked: '2026-12-12'
  expect:
  - SKU that satisfies your requirements based on the types of workloads
  - They have zone-redundant options and are recommended for all new deployments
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
一家区域零部件经销商正将库存和调度系统迁移到 Azure。其数据中心有两条互联网线路和一对边缘防火墙，而 Azure 应用必须在任一边缘设备进行计划维护期间仍可访问。设计审查发现，拟议的单一 VPN 网关连接会留下一个隐蔽的单点故障。你需要选择网关架构、挑选合适的 SKU，并创建 Azure 端的站点到站点 (S2S) 连接，同时避免将网关冗余误认为完整的应用可用性。
:::

## 需要了解的内容

### 选择资源前先梳理连接路径

S2S VPN 使用 IPsec 隧道，通过公共互联网连接 Azure 虚拟网络网关和客户边缘 VPN 设备。Azure 网关部署在专用的 `GatewaySubnet` 中；客户设备在 Azure 中由本地网络网关表示。本地网络网关是一个配置对象，记录远程 VPN 设备的公共 IP 地址，以及该设备后方可访问的专用地址前缀。它不是虚拟设备，也不会自行创建隧道。

Azure 虚拟网络网关是托管式 VPN 终结点。它属于一个虚拟网络，并与该网络的网关子网关联。VPN 设备必须具有 Azure 可访问的公共终结点，并使用兼容的 IPsec/IKE 配置。两端需要匹配的提议、共享密钥或其他已配置的身份验证材料，以及一致的流量选择器或路由交换行为。隧道可能显示为已连接，但应用流量仍然失败，因为通告的前缀、有效路由、安全规则或主机防火墙配置有误。

将路径视为一个顺序链路：应用子网、有效路由、Azure VPN 网关、加密的互联网路径、客户网关、远程路由和目标。逐一测试每个边界。这可以避免一种常见的支持误区：实际故障是前缀重叠或缺少返回路由，却反复修改加密设置。

### 区分网关实例弹性与站点弹性

VPN 网关 SKU 决定功能和规模特征。应根据当前 Azure 文档列出的吞吐量、隧道数量、功能支持和可用性设计要求选择。不要只根据名称选择。SKU 系列及其功能会发生变化，有些网关功能需要特定代际或部署模型。生产部署前，请确认当前功能表，并验证目标 SKU 同时支持所需 VPN 类型和冗余模式。

设计可用性时，要区分主动备用和主动主动。在主动备用模式下，Azure 运行一个主实例和一个备用实例。计划内或计划外的故障转移会改变处理流量的实例。在主动主动模式下，两个网关实例都可以建立隧道，客户设备必须分别与每个 Azure 实例建立隧道。如果设计声称端到端可用性，客户边缘也应配备冗余设备或接口。两个 Azure 实例连接到一台断电的客户防火墙，并不能保护远程端。

在支持的情况下，区域冗余网关部署可以应对可用性区域故障。这与部署两台客户边缘设备是不同的设计维度。弹性设计应记录要容忍的故障类型：实例维护、Azure 区域中断、客户设备故障或互联网线路丢失。然后为每种故障映射一条经过测试的备用路径。未经检查路由收敛和应用自身的重试行为，不要承诺故障转移期间服务不会中断。

### 有意选择基于策略或基于路由的 VPN

基于路由的 VPN 使用 IP 转发和路由来确定哪些流量进入隧道。这是 Azure VPN 网关的通用模型，并支持广泛的拓扑和功能，包括动态路由，以及在所选配置允许时建立多个连接。基于策略的 VPN 使用流量选择器，有时也称为加密域，用于指定由隧道保护的本地和远程地址范围。它适用于某些较旧的设备和受限的互操作场景，但功能支持范围较窄。

如果合作方防火墙支持基于路由的 VPN，请优先使用该模式，除非有明确记录的要求规定使用其他模式。如果合作方要求使用基于策略的选择器，请在确定方案前检查 Azure 支持的基于策略的配置及其限制。不要以为“策略”一词指的是 Azure Firewall 策略。这是两个无关概念：一个描述 IPsec 流量选择，另一个管理防火墙规则。

### 地址和路由前提条件

对于常规路由，Azure VNet、远程站点和所有中转网络必须使用互不重叠的地址空间。本地网络网关中的地址前缀用于描述隧道另一端的网络。前缀错误可能导致 Azure 将流量发送到隧道中，而远程设备却将回复发送到其他位置。维护经过审核的远程前缀和公共终结点信息源，并在站点网络发生变化时通过变更控制流程更新。

如果 Azure 网关配置和客户设备都支持，基于路由的连接可以使用边界网关协议 (BGP)。BGP 可以交换路由并减少手动维护前缀的工作，但它无法修复糟糕的地址规划，也不能免除检查路由通告、对等状态和路由选择的必要性。不使用 BGP 时，应准确配置本地网络网关前缀，并在远程网络发生变化时及时维护这些前缀。

## 实际操作方式

该经销商有一个地址范围为 `10.80.0.0/16` 的 Azure VNet `vnet-hub`。数据中心使用 `10.20.0.0/16`，其边缘防火墙的公共地址为 `198.51.100.24`。IPAM 已确认这些地址与其他已连接网络没有重叠。网络团队已选择基于路由的设计，以及一个当前功能表中符合吞吐量和主动主动要求的网关 SKU。以下 Azure CLI 展示了 Azure 端资源的创建顺序。请将示例值替换为已批准的部署参数，并在变更窗口前查看当前 CLI 参考。

首先创建专用网关子网。网关资源要求使用保留名称的子网：

```bash
az network vnet subnet create \
  --resource-group rg-network \
  --vnet-name vnet-hub \
  --name GatewaySubnet \
  --address-prefixes 10.80.255.0/27
```

创建公共 IP 资源和虚拟网络网关。此示例使用 VpnGw2AZ，这是 Microsoft 当前基于路由的网关 CLI 演练文档中介绍的 SKU。部署前，请根据当前 SKU 表确认区域可用性和容量。

```bash
az network public-ip create \
  --resource-group rg-network \
  --name pip-vpngw-hub \
  --sku Standard \
  --allocation-method Static

az network vnet-gateway create \
  --resource-group rg-network \
  --name vpngw-hub \
  --vnet vnet-hub \
  --gateway-type Vpn \
  --vpn-type RouteBased \
  --sku VpnGw2AZ \
  --public-ip-addresses pip-vpngw-hub
```

使用远程公共终结点和其后方的前缀创建本地网络网关。此处的地址前缀是远程数据中心网络，而不是防火墙的公共地址：

```bash
az network local-gateway create \
  --resource-group rg-network \
  --name lng-datacenter \
  --gateway-ip-address 198.51.100.24 \
  --local-address-prefixes 10.20.0.0/16
```

然后创建连接，并通过已批准的机密处理方式提供受保护的共享密钥。不要将生产密钥留在 shell 历史记录或已提交到代码库的文件中。安全的运维部署应使用组织的机密存储或安全的交互式工作流。以下命令形式在提示时读取变量值，而不是嵌入示例机密：

```bash
read -s -p 'VPN shared key: ' VPN_SHARED_KEY
az network vpn-connection create \
  --resource-group rg-network \
  --name conn-hub-datacenter \
  --vnet-gateway1 vpngw-hub \
  --local-gateway2 lng-datacenter \
  --shared-key "$VPN_SHARED_KEY"
unset VPN_SHARED_KEY
```

对于主动主动模式，应规划两个 Azure 公共终结点，并按照设备供应商的 Azure 配置指南，分别从每个终结点与客户设备建立隧道。配置两端时，使用匹配的 IPsec/IKE 参数。验证两个方向的隧道状态和流量。在 Azure VM 上，检查到数据中心目标的有效路由，然后测试应用端口。在客户设备上，检查对应的路由、安全策略计数器和返回路径。记录每项测试使用的隧道。

### 比较部署选项

| 选项 | 适用场景 | 运维检查 |
| --- | --- | --- |
| 基于路由的 VPN | 设备支持现代路由式 IPsec 设计，或需要动态路由 | 确认 SKU、BGP 支持和路由通告 |
| 基于策略的 VPN | 互操作要求依赖特定流量选择器 | 验证 Azure 限制和选择器完全对称 |
| 主动备用 | 可以接受较简单的客户配置，且已测试故障转移 | 确认备用行为和应用重试容忍度 |
| 主动主动 | 两个 Azure 实例都应同时承载隧道 | 配置两个 Azure 终结点和冗余客户路径 |
| 静态前缀 | 远程范围很少变化，并通过变更控制管理 | 每次获批变更后更新本地网络网关前缀 |
| BGP | 支持路由交换，且能减少手动路由维护 | 验证对等状态、通告的路由和选定路径 |

:::predict 分销商提出的 S2S 设计只使用一个 VPN 网关连接，而且任一边缘防火墙都可能进入维护；应验证哪种网关和连接设计？
使用区域冗余的主动-主动 VPN 网关，并将本地两侧边缘设备分别配置为受支持的连接，然后验证各路径的路由和故障转移。网关实例具备韧性本身并不能证明应用可用，因此应在受控的边缘维护窗口内测试完整服务。
:::

:::warning 常见问题
- **把本地网络网关当作远程设备。** 它只是描述远程终结点和前缀的 Azure 元数据。物理或虚拟 VPN 设备仍需单独配置。
- **根据旧图表选择网关 SKU。** 重新检查当前区域和功能矩阵。一起验证吞吐量、隧道数量、BGP 和冗余要求。
- **把单一隧道称为高可用。** 确认 Azure 端和客户端各自的故障域。在受控窗口内测试备用路径。
- **需要基于路由的功能时使用策略选择器。** 选择模式前，确认合作方的要求和 Azure 的限制。
- **在本地网络网关中保留过时的远程前缀。** 隧道建立并不保证路由正确。每次网络变更后，都要比较 Azure 和远程路由表。
- **未检查可达性就修改 IKE 设置。** 调整提议前，先验证公共终结点可达性、UDP/IPsec 处理、地址重叠情况和路由。
:::

:::exam-lens 考试重点
- 将虚拟网络网关对应到 Azure 端，将本地网络网关对应到远程终结点描述。
- 比较基于策略的选择器与基于路由的转发，并识别它们在功能上的取舍。
- 只有在所需功能和规模都匹配后，才选择当前受支持的 VPN 网关 SKU。
- 区分主动主动、主动备用和区域弹性，并了解客户边缘方面的要求。
- 分别检查隧道、路由交换、有效路由、安全策略和返回路径，以排查故障。
- 将 Azure Extended Network 纳入 S2S 考纲范围，并了解何时适用有明确记录的扩展场景。
:::

## 总结

- Azure S2S VPN 使用 IPsec 将托管式虚拟网络网关连接到客户 VPN 设备。
- 本地网络网关记录远程公共地址和可访问的专用前缀。
- 网关 SKU、隧道模式、路由方法和可用性设计必须一并选择。
- 基于路由的 VPN 是通用模型；基于策略的 VPN 适用于范围较窄的互操作需求。
- 主动主动模式要求两个 Azure 实例都配置匹配的隧道，并且客户边缘设备具备相应能力。
- 即使隧道已连接，路由、前缀或返回路径错误仍可能导致应用流量无法通过。
