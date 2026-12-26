---
id: az700-l-core-2b
exam: az-700
exam_version: Skills measured as of July 27, 2026
objective_ids:
- az700-core-2
lang: zh-hans
title: 为混合名称解析设计 Azure DNS Private Resolver
summary: 使用入站和出站终结点、转发规则集和 VNet 链接，在混合网络中解析 Azure 和本地命名空间。
origin: ai-draft
sources:
- url: https://learn.microsoft.com/en-us/azure/dns/dns-private-resolver-overview
  title: Azure DNS Private Resolver overview (Microsoft Learn)
  checked: 2026-12-12
  expect:
  - Azure DNS Private Resolver is a fully managed, highly available service
- url: https://learn.microsoft.com/en-us/azure/dns/dns-private-resolver-get-started-portal
  title: Create an Azure DNS Private Resolver (Microsoft Learn)
  checked: 2026-12-12
  expect:
  - walks you through the steps to create an Azure DNS Private Resolver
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
一家制造商通过 ExpressRoute 将 Azure 中心连接到两个数据中心。Azure 应用团队使用专用 DNS 区域，而数据中心托管制造和目录区域。管理员一直在每个区域维护 DNS 转发器虚拟机，一次服务器修补导致了间歇性的名称解析故障。网络团队希望使用托管 DNS 转发，并明确两个方向的路径。
:::

## 需要了解的内容

### 混合 DNS 的两个方向

混合名称解析有两个不同的查询方向。Azure 客户端可能需要解析托管在本地的名称。本地客户端可能需要解析 Azure 专用 DNS 区域中托管的名称。一个终结点不会自动解决两个方向的问题。Azure DNS Private Resolver 提供托管终结点和规则集，使 DNS 查询可以跨越 Azure 与本地网络的边界，而无需部署 DNS 转发器虚拟机。

入站终结点为其虚拟网络外部的 DNS 客户端提供一个可访问的地址，客户端可以向该地址发送查询以进行 Azure DNS 解析。本地解析器可以将针对所选 Azure 专用命名空间的查询转发到此终结点。该终结点位于委派给解析器服务的子网中，并使用该子网中的 IP 地址。客户端仍需具备网络连接，并确保防火墙规则允许 DNS 流量到达该终结点。

出站终结点为 Azure 根据转发规则发送到外部 DNS 服务器的查询提供来源。DNS 转发规则集包含特定于域的规则和目标 DNS 服务器 IP 地址。规则集与 VNet 相关联，以便其中的工作负载使用转发行为。对于必须解析由本地 DNS 托管的企业区域的 Azure 客户端，这就是相应的查询路径。

### 解析器 VNet 和终结点放置

解析器与一个 VNet 相关联，其终结点部署在委派子网中。根据当前部署要求，为入站和出站终结点规划专用子网。不要重复使用托管无关工作负载的子网。部署前，请在当前 Azure DNS Private Resolver 文档中确认所需的委派、地址可用性和子网限制。

解析器 VNet 必须能够通过网络路径访问目标 DNS 服务器和使用其终结点的客户端网络。这可以通过 VNet 对等互连、VPN、ExpressRoute 或受支持的中心设计实现。规则集可以指定 DNS 目标，但不会创建路由或防火墙权限。请沿实际路径验证地址可达性以及 UDP 和 TCP DNS 流量处理。

应将解析器的入站终结点地址视为客户端使用的托管 DNS 目标。如果中央本地解析器可以转发相关区域，请避免将该地址硬编码到大量独立 VM 配置中。集中转发可以简化客户端配置，并使查询路径更易于审计。

### 规则和规则集链接

转发规则将域后缀映射到一个或多个 DNS 服务器 IP 地址。例如，针对 `corp.example` 的规则可以将该后缀下名称的查询发送到组织的本地 DNS 服务器。该规则属于与出站终结点相关联的转发规则集。随后，规则集链接到一个或多个应应用转发行为的 VNet。

规则基于后缀。最具体的匹配规则应代表预期的命名空间路径。除非已明确了解并测试优先级行为，否则应避免重叠规则将相同名称发送到不同目标。记录域、目标解析器、负责团队和已链接的 VNet。如果数据中心迁移期间更改了目标服务器，这些记录可以清楚显示规则集变更的影响。

规则集链接具有作用范围。未与规则集关联的 VNet 不会仅仅因为与已链接的 VNet 建立了对等互连就使用该规则集。在符合服务限制的前提下，将规则集链接到需要使用已配置转发行为的每个 VNet。请从每个已链接 VNet 中的 VM 验证。

### 将入站解析连接到专用区域

若要让本地客户端解析 Azure 专用记录，其 DNS 服务器会将相关后缀转发到解析器的入站终结点 IP。随后，解析器可以使用 Azure DNS 解析名称，包括根据区域链接设计对其 VNet 可见的专用 DNS 区域中的记录。专用 DNS 区域仍需包含正确的记录，并具有适当的 VNet 链接。入站终结点不会创建专用区域，也不会填充缺失的记录。

若要让 Azure 客户端解析本地记录，请将转发规则集与 VNet 相关联，并为企业后缀配置一条规则，将其指向可访问的本地 DNS 服务器。这两个查询路径互为补充。常见模式是在中心中使用入站终结点处理本地到 Azure 的查询，并使用出站终结点和规则集处理 Azure 到本地的查询。

### 恢复能力和运维

DNS 通常是应用程序启动、服务发现和身份验证的依赖项。部署解析器时，应提供所需的终结点容量和弹性连接。如果有多个数据中心，请将 DNS 服务器目标设为能够通过规划的网络拓扑访问的服务器。避免让解析器地址只能通过一条发生故障的线路或一条防火墙路径访问，从而形成单点依赖。

运维检查应区分不同的故障类型。如果客户端无法访问终结点 IP，请检查路由和防火墙策略。如果客户端能够访问终结点但收到未解析响应，请检查区域链接、记录、规则后缀和 DNS 目标。如果只有一个分支 VNet 出现故障，请将其规则集关联和路由路径与正常工作的分支 VNet 进行比较。使用 `nslookup` 或 `dig` 从有代表性的客户端进行测试，并检查输出中显示的服务器地址。

Azure DNS Private Resolver 是一项托管服务，但其依赖项仍由网络团队负责：终结点子网、VNet 链接、路由传播、对等互连、到 DNS 目标的连接，以及目标服务器运行状况。监视应同时涵盖查询结果和底层网络路径的状态。

### 比较转发方式

| 模式 | 查询方向 | 配置位置 | 典型用途 |
| --- | --- | --- | --- |
| 入站终结点 | 本地到 Azure DNS | 本地条件转发器将目标设为入站 IP | 从分支机构或数据中心客户端解析 Azure 专用区域 |
| 出站终结点和规则集 | Azure 到本地 DNS | 规则集域规则将目标设为企业 DNS 服务器；VNet 链接规则集 | 从 Azure 工作负载解析目录或数据中心名称 |
| DNS 转发器 VM | 取决于 VM 配置 | 操作系统和 DNS 软件 | 现有的自定义解析器设计，或托管服务未满足的功能 |

## 实际工作方式

制造商将 DNS Private Resolver 部署到中心 VNet。在确认当前最低要求后，预留一个委派的入站子网和另一个独立的委派出站子网。中心已经具有通往两个数据中心 DNS 服务器的 ExpressRoute 路由。网络安全策略允许从出站终结点到这些目标服务器，以及从数据中心到入站终结点的 DNS 流量。

团队创建一个出站终结点，然后创建与其相关联的转发规则集。团队添加一条针对 `corp.example` 的规则，将目标设为两个数据中心 DNS 服务器地址。随后将规则集链接到应用程序分支 VNet。VNet 链接至关重要：仅有对等互连不会将 DNS 转发规则应用到分支 VNet 的 Azure DNS 客户端。

一个有代表性的 Azure CLI 工作流程会使用特定于资源的命令。确切的参数集可能会随着 CLI 的演进而变化，因此运维人员会先查阅已安装版本的 `az dns-resolver --help`，再使用文档中说明的创建命令。简化的规则集创建形式如下：

```bash
az dns-resolver forwarding-ruleset create \
  --resource-group rg-network-hub \
  --name ruleset-corporate \
  --location eastus \
  --outbound-endpoints "[{id:/subscriptions/<subscription-id>/resourceGroups/rg-network-hub/providers/Microsoft.Network/dnsResolvers/dnsr-hub-east/outboundEndpoints/outbound-east}]"
```

随后，团队为企业后缀创建转发规则，将规则集关联到分支 VNet，并检查每个资源的预配状态。由于此服务包含多个关联资源，仅成功部署解析器并不能证明完整查询路径可用。

对于反向路径，本地 DNS 管理员配置一个条件转发器，将 Azure 专用区域后缀转发到入站终结点 IP。Azure 专用 DNS 区域根据解析器设计链接到解析器 VNet。管理员从本地客户端测试一条专用记录。Azure 应用工程师则从已链接分支中的 VM 单独测试一条企业记录。这两项测试都会验证返回地址和应答服务器。

在受控变更窗口期间，团队将已知正常查询的结果与一个故意不存在的名称的结果进行比较。预期的否定响应有助于区分转发故障和记录缺失。团队记录延迟、目标服务器和 VNet。在计划测试中关闭辅助数据中心 DNS 服务器时，团队确认解析器可以使用另一个可访问的目标，并且应用程序名称查询继续正常工作。

:::predict 区域 DNS 转发器虚拟机导致间歇性解析故障，而 Azure 工作负载和两个数据中心都需要双向解析专用名称。网络团队应验证哪种托管式设计？

验证在中心部署 Azure DNS Private Resolver，并使用不同的委派入站和出站子网；配置出站终结点和转发规则集，将 `corp.example` 转发到两个数据中心 DNS 服务器。将规则集关联到应用分支 VNet，并确认路由及 DNS 安全规则允许预期流量。仅建立对等互连不会将转发规则集应用到分支 VNet。
:::

:::warning 常见问题
- 使用入站终结点进行 Azure 到本地的转发。Azure 客户端需要出站终结点和转发规则集。
- 创建出站规则后，未将其规则集链接到客户端 VNet。对等关系不等于规则集关联。
- 将企业后缀转发到 Azure 入站终结点，但权威记录仅存在于本地。应选择托管该区域的目标服务器。
- 误以为入站终结点会创建或公开所有专用 DNS 记录。区域链接和记录仍须正确配置。
- 忘记配置到 DNS 目标服务器的路由或防火墙规则。解析器配置不会提供网络连接。
- 只从中心进行测试。应验证每个使用该规则集的 VNet 和客户端群体的名称解析。
:::

:::exam-lens 考试重点
- 根据查询方向选择入站或出站终结点。
- 跟踪终结点、转发规则集、规则、VNet 关联和 DNS 目标之间的关系。
- 区分规则集关联、VNet 对等互连和专用区域链接。
- 使用客户端、终结点、路由、规则集和目标服务器诊断名称解析故障与可达性故障。
- 当需求要求双向解析时，设计 Azure 到本地和本地到 Azure 的查询路径。
:::

## 总结

- 混合 DNS 要求分别规划每个查询方向。
- 入站终结点接收外部客户端为进行 Azure DNS 解析而发送的查询。
- 出站终结点和转发规则会将选定的 Azure 查询发送到外部 DNS 服务器。
- 需要使用规则集行为的每个 VNet 都必须与转发规则集相关联。
- Azure 专用名称仍需正确的专用 DNS 区域链接和记录。
- 解析器终结点依赖可访问的网络、目标 DNS 服务器以及获准的 DNS 流量。
