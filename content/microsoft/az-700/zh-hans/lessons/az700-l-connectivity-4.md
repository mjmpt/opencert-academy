---
id: az700-l-connectivity-4
exam: az-700
exam_version: Skills measured as of July 27, 2026
objective_ids:
- az700-connectivity-4
lang: zh-hans
title: 虚拟 WAN 架构、SKU 和中心服务
summary: 选择适合分支机构和云连接需求的虚拟 WAN 架构，并大规模部署中心网关。
origin: ai-draft
sources:
- url: https://learn.microsoft.com/en-us/credentials/certifications/resources/study-guides/az-700
  title: AZ-700 study guide
  checked: '2026-12-12'
  expect:
  - Design and implement an Azure Virtual WAN architecture
- url: https://learn.microsoft.com/en-us/azure/virtual-wan/virtual-wan-about
  title: What is Azure Virtual WAN?
  checked: '2026-12-12'
  expect:
  - Azure Virtual WAN is a networking service that brings many networking
  - Connectivity automation from Virtual WAN Partner devices
- url: https://learn.microsoft.com/en-us/azure/virtual-wan/virtual-wan-site-to-site-portal
  title: Create a site-to-site connection using Virtual WAN
  checked: '2026-12-12'
  expect:
  - use Virtual WAN to connect to your resources
  - Create a virtual WAN Configure virtual hub Basic settings
- url: https://learn.microsoft.com/en-us/cli/azure/network/vhub?view=azure-cli-latest
  title: Azure CLI virtual hub reference
  checked: '2026-12-12'
  expect:
  - az network vhub list List virtual hubs. Extension GA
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
一家零售商运营着 140 家门店、一支远程员工队伍，以及分布在多个 Azure 区域的工作负载。每家门店都有一台托管式 SD-WAN 设备，安全团队希望对选定流量进行集中检查。当前设计使用单独配置的 VPN 网关，并维护许多手动路由。平台团队正在评估 Virtual WAN，必须决定哪种 SKU、中心布局和网关规模符合服务要求。
:::

## 需要了解的内容

### Virtual WAN 是一种编排和中转架构

Azure Virtual WAN 将分支机构连接、远程用户 VPN、ExpressRoute、VNet 中转、路由和安全服务整合到基于中心的架构中。Virtual WAN 资源是全局控制平面容器。虚拟中心是由 Microsoft 管理的区域网络构造，其中承载网关和中心路由器。虚拟网络和分支站点作为分支连接到中心。

当组织需要集中管理许多分支机构、用户和 Azure 网络之间的连接时，Virtual WAN 很有用。它可以自动完成连接模型中的部分工作，但不会消除路由设计、地址规划、提供商依赖项或运维测试。中心不同于客户管理的 VNet。必须规划中心地址空间，避免与已连接网络冲突。

### Basic 和 Standard 适用于不同的架构

Basic 面向有限的站点到站点 VPN 架构。Standard 支持用于生产中转设计的更广泛 Virtual WAN 功能，包括多种网关类型、VNet 连接和高级中心路由。选择 SKU 前，请确认当前功能矩阵，因为各项服务的可用性可能会变化。

Virtual WAN 类型是一项生命周期决策。需要 VNet 传递连接、ExpressRoute 集成、远程用户访问或高级中心路由的设计通常需要 Standard。不要假定 Basic WAN 之后无需迁移就能提供所有 Standard 功能。应根据所需服务和连接模式作出选择，而不仅仅看站点数量。

### 中心是区域性的，网关容量需要明确规划

在组织需要网络中转的 Azure 区域中创建中心。在每个中心中部署所需的网关类型，例如站点到站点 VPN、点到站点 VPN 或 ExpressRoute。一个中心可以承载多种网关类型。每个网关都有自己的规模单位配置和容量特征。规模单位不是所有网关类型通用的衡量标准，因此应使用相应服务的具体大小规划指南。

估算分支机构数量、远程用户并发数、吞吐量、路由数量和预期故障转移负载。仅按平均利用率确定大小的网关，在区域性事件期间可能无法满足需求。还要考虑 VPN 隧道数量和已连接分支设备的能力。在中心中部署网关并不意味着每个分支网络都可访问，除非已配置关联、传播和路由意图。

### 有针对性地选择架构类型和服务

Virtual WAN 拓扑可以围绕单个中心或多个区域中心组织。单个中心减少了构造数量，但会形成更大的故障影响范围和距离范围。多个中心可以让中转更靠近工作负载和分支机构，但需要明确制定中心间连接和路由策略。

服务集可以包括 VPN 连接、ExpressRoute、VNet 中转、Azure Firewall 和第三方网络虚拟设备。根据流量流向选择服务。例如，门店可以通过 SD-WAN 连接到 VPN 中心，而 Azure 应用程序 VNet 则连接到同一中心以进行中转。如果必须进行检查，应让相关流量经过选定的防火墙或 NVA 路径，并验证返回路由。

| 需求 | Virtual WAN 设计元素 | 设计问题 |
| --- | --- | --- |
| 分支机构到 Azure 的连接 | 站点到站点 VPN 网关或合作伙伴自动化 | 必须支持多少个站点和隧道？ |
| 远程员工访问 | 点到站点网关 | 需要哪些身份验证方式和客户端规模？ |
| 专用线路访问 | ExpressRoute 网关 | 需要哪些线路、区域和路由？ |
| VNet 中转 | Standard 中心和 VNet 连接 | 哪些分支 VNet 可以通信，流量经过什么路径？ |
| 集中检查 | Azure Firewall 或受支持的 NVA 集成 | 哪些路由前缀必须经过检查？ |
| 区域恢复 | 多个中心和经过测试的备用路径 | 中心或区域不可用时会发生什么？ |

## 实际运作方式

这家零售商先在靠近其主要 Azure 区域的位置部署两个 Standard Virtual WAN 中心。网络团队盘点门店位置、分支设备类型、用户并发数、应用程序前缀和区域依赖项。团队确定哪些门店使用合作伙伴自动化，哪些需要手动配置站点到站点隧道。

平台团队创建 Virtual WAN 资源和具有不重叠地址空间的区域中心。团队部署所需的 VPN 和 ExpressRoute 网关，根据当前容量指南和测得的峰值选择规模单位。每个 VNet 都连接到指定中心。随后，团队定义路由关联和传播，使门店、VNet 和远程用户路由仅在必要位置可见。

设计可以记录在运维工作表中：

```text
WAN SKU：Standard
中心区域：North Europe，中心前缀：10.250.0.0/23
分支连接：合作伙伴 SD-WAN 连接到站点到站点 VPN 网关
Azure 连接：辐射 VNet 连接到区域中心
流量检查：选定的 Internet 和东西向前缀经 NVA 转发
验证：分支路由、VNet 有效路由、返回路径、故障转移
```

这些地址和服务选择仅为示例，并非部署命令。创建资源前，团队会核实区域可用性、中心前缀容量、网关扩展选项、权限、配额和提供商准备情况。团队先构建一个试点分支和一个测试分支 VNet，验证两个方向的流量，然后分批逐步扩展。监控应包括隧道状态、路由变化、网关指标和应用程序级可达性。

### 使用 Azure CLI 查看中心清单

Virtual WAN 命令组由 virtual-wan CLI 扩展提供。在将中心与区域设计进行比较之前，先列出所选资源组中的中心：

```bash
az network vhub list --resource-group rg-network --output table
```

此清单命令为只读操作。请将每个中心的区域和地址前缀与容量工作表及 IPAM 记录进行核对。

### 案例演练：将门店需求转化为中心辐射式集线器测试

零售商有 140 家门店，这个数量本身并不能确定容量。应收集并发连接数、预期带宽、流量方向、区域工作负载的位置，以及哪些流量必须经过集中检查。区分门店到 Azure 的中转需求与远程用户访问需求，因为两者可能使用不同的网关服务和策略。明确哪些集线器路由表接收门店前缀，以及能学习到哪些工作负载前缀；为不得中转到其他网段的流量划定明确边界。将各区域工作负载映射到预定的集线器，并确定某个区域或服务提供商路径不可用时路由如何处理。平台团队应使用有代表性的门店和受控工作负载开展试点，检查有效路由，并在扩大设计前记录吞吐量和故障转移观测结果。使用获批的测试流量验证检查路径，并确认未选中的流量遵循已记录的路由。网关规模和 SKU 应依据这些测量结果及服务功能来确定，而不是根据门店数量猜测一对一的对应关系。这样，采购团队可以做出有依据的决定，运维团队也能获得可重复使用的迁移清单。

:::predict 这家零售商有 140 家 SD-WAN 门店、多区域工作负载，并要求集中检查选定流量；许多手动维护的 VPN 路由越来越难管理。团队应验证哪种 Virtual WAN 设计？
评估采用 Standard Virtual WAN、区域集线器和适当 VPN/SD-WAN 连接的方案，然后为选定流量定义路由表和安全检查路径。根据需求确定网关规模，并在迁移手动配置的网关前测试门店到工作负载的可达性及流量检查行为。
:::
```oca-lab
{
  "id": "az700-connectivity-4-vwan-hub-review",
  "type": "branch",
  "title": "为分布式门店规划 Virtual WAN 集线器",
  "start": "requirements",
  "nodes": {
    "requirements": {
      "prompt": "这家零售商有 140 家 SD-WAN 门店、分布在多个 Azure 区域，并要求集中检查选定流量。首先应采取什么设计步骤？",
      "choices": [
        {
          "label": "创建一个大型集线器，并将所有路由传播到各处，以尽量减少管理工作。",
          "verdict": "avoid",
          "outcome": "广泛传播路由可能会让网段之间互通，而安全要求原本希望将这些网段隔离。",
          "explain": "集中管理必须包含明确的路由边界。应定义路由表和允许的路径，而不是假定所有路由都能安全地传播到各处。"
        },
        {
          "label": "梳理门店和工作负载前缀、区域连接需求、并发流量，以及需要检查的流量。",
          "verdict": "best",
          "outcome": "集线器规划以连接需求、网络分段和可测量的容量要求为依据。",
          "explain": "仅凭门店数量无法确定集线器规模或路由策略。选择 SKU 和容量前，应盘点路径和流量检查要求。",
          "next": "pilot"
        }
      ]
    },
    "pilot": {
      "prompt": "集线器布局草案已经完成。在迁移所有门店前应证明什么？",
      "choices": [
        {
          "label": "先迁移所有门店，再通过支持工单发现错误路由或流量检查缺口。",
          "verdict": "avoid",
          "outcome": "在团队验证设计前，路由或流量检查错误就可能影响整个环境。",
          "explain": "大规模迁移前，平台需要进行受控且有代表性的测试。应在试点中验证可达性、网络分段和故障转移。"
        },
        {
          "label": "试点测试有代表性的门店路径，并验证有效路由、指定流量检查、吞吐量以及向预定区域的故障转移。",
          "verdict": "best",
          "outcome": "在大范围迁移前，运维团队已经取得服务路径和恢复行为的实测证据。",
          "explain": "试点可以验证配置是否符合实际路由和安全要求。应根据既定的工作负载和故障转移目标记录结果。"
        }
      ]
    }
  }
}
```

:::warning 常见陷阱
- 因为 Basic 支持最初的一个站点而选择它，之后才发现需要 Standard 功能。部署前应梳理近期所需的全部服务。
- 将 Virtual WAN 视为自动路由策略。应配置并验证关联、传播和路由意图。
- 将 VNet 或本地网络地址范围用于中心。应在 IPAM 中预留唯一的中心前缀。
- 仅根据站点数量确定网关规模。还应考虑吞吐量、隧道、并发数和故障转移需求。
- 假设所有 Virtual WAN 功能在每个区域或 SKU 中都可用。应核实当前支持矩阵。
- 构建一个大型中心，却不测试其区域故障影响。应定义恢复路径并进行演练。
:::

:::exam-lens 考试重点
- 根据连接和路由要求选择 Basic 或 Standard。
- 将分支机构、远程用户、专用线路和 VNet 需求与中心服务相匹配。
- 根据拓扑选择区域中心和网关类型。
- 根据特定服务的容量要求评估网关规模。
- 识别地址规划、路由设计和区域韧性方面的注意事项。
:::

## 摘要

- Virtual WAN 通过全局资源和区域中心集中管理连接。
- 与 Basic 相比，Standard 支持更广泛的生产中转和路由功能。
- 中心承载网关服务，并连接分支机构和 Azure 网络。
- 网关规模取决于网关类型和实际流量特征。
- 地址、路由、流量检查和故障转移仍需明确设计。
- 扩大部署前，应先试点连接并验证返回路径。
