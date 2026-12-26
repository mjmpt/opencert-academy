---
id: az700-l-connectivity-1b
exam: az-700
exam_version: Skills measured as of July 27, 2026
objective_ids:
- az700-connectivity-1
lang: zh-hans
title: 排查站点到站点 VPN 路由和策略
summary: 隔离站点到站点隧道协商、IPsec 策略、路由、返回路径和 Azure Extended Network 设计问题。
origin: ai-draft
sources:
- url: https://learn.microsoft.com/en-us/credentials/certifications/resources/study-guides/az-700
  title: AZ-700 study guide (Microsoft Learn)
  checked: '2026-12-12'
  expect:
  - Create and configure an IPsec/Internet Key Exchange (IKE) policy
  - Diagnose and resolve virtual network gateway connectivity issues
  - Implement Azure Extended Network Design, implement, and manage
- url: https://learn.microsoft.com/en-us/azure/vpn-gateway/vpn-gateway-about-vpn-gateway-settings
  title: VPN Gateway configuration settings (Microsoft Learn)
  checked: '2026-12-12'
  expect:
  - The gateway VMs contain routing tables and run specific gateway services
  - Route-based VPN gateways are built on a different platform
  - The gateway type determines how the virtual network gateway is used
- url: https://learn.microsoft.com/en-us/windows-server/manage/windows-admin-center/azure/azure-extended-network
  title: Extend your on-premises subnets into Azure using extended network for Azure (Microsoft Learn)
  checked: '2026-12-12'
  expect:
  - stretch an on-premises subnet into Azure
  - keep their original on-premises private IP addresses
  - a bidirectional VXLAN tunnel between two Windows Server 2019 VMs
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
一家制造企业的 Azure VPN 隧道运行稳定，但用户报告一个子网无法访问数据中心中的新应用程序。数据包捕获显示流量进入了隧道，却没有收到响应。网络团队还计划更换防火墙，并且必须在变更期间保持服务。你负责按层定位故障、确认 IPsec 策略，并制定可衡量的故障转移计划。
:::

## 需要了解的内容

### 按状态顺序验证隧道

VPN 连接包含多个彼此独立的条件。网关必须已预配，对等端点必须可达，IKE 协商必须完成，IPsec 安全关联必须已安装，并且流量必须匹配协商出的选择器或路由。仅凭控制平面状态无法证明工作负载路径正常。记录每项测试的状态和时间，以便区分暂时性的协商故障与持续存在的路由缺陷。

首先检查 Azure 连接状态和诊断事件。检查客户设备上对应的 IKE 和 IPsec 安全关联状态。如果 Azure 端报告已断开，请比较对等地址、共享密钥、IKE 版本、提议以及预共享密钥轮换日期。如果报告已连接，请先检查路由和数据包计数器，再更改加密设置。确认客户设备的公有地址没有变化，并确认沿途防火墙允许所需的 IPsec 流量。

进行数据平面检查时，从已知源测试已知目标，并记录源地址、目标地址、协议和时间。检查 VM 的有效路由，确认发往数据中心前缀的流量选择了虚拟网络网关。检查远程设备的路由表，确认发往 Azure 前缀的流量选择了 VPN。然后检查 NSG、Azure Firewall、客户防火墙规则以及目标主机防火墙。返回流量必须遵循有效路由；即使正向路径正确，非对称路由也可能破坏有状态检查。

### 匹配 IPsec 和 IKE 参数

Internet Key Exchange (IKE) 用于协商 IPsec 所使用的安全关联。两个对等端都需要兼容的设置，包括 IKE 版本、加密和完整性算法、Diffie-Hellman 组以及生存期值。确切支持的值取决于网关 SKU 和配置。请使用 Azure 当前支持的策略表和客户设备厂商的说明。不要照搬与当前隧道无关的加密策略，并假定该策略受支持。

当合作伙伴要求使用特定算法或计时器时，自定义 IPsec/IKE 策略会很有用。必须在 Azure 连接和客户设备上保持一致。如果不匹配，协商可能完全无法完成。如果不需要自定义策略，默认策略可以减少配置偏差。更改策略时，请协调两端，并在应用之前保存回滚配置。

基于策略的流量选择器也是一个容易引起混淆的方面。选择器定义由隧道保护的本地和远程地址范围。基于路由的网关通常根据路由来决定流量处理方式，而基于策略的设计则使用显式的选择器对。如果只有部分前缀失败，请将选择器以及通告或配置的路由与实际地址规划进行比较。如果所有流量都在协商阶段失败，应先调查 IKE 和对等端可达性。

### 排查路由和前缀

过时的本地网络网关前缀可能会将 Azure 流量错误地导向其他位置。将其与客户路由表及正式批准的站点前缀列表进行比较。检查它是否与 Azure VNet 范围、对等互连网络和其他 VPN 站点重叠。在 Azure VM 上检查有效路由，而不只是子网路由表资源。更具体的路由或通过 BGP 学习到的路由，可能会优先于预期的宽泛路由。

如果使用 BGP，请检查两端的对等状态、通告的前缀和所选路由。BGP 已建立并不意味着通告了正确的网络。检查客户设备是否筛除了 Azure 前缀，或者故障转移期间是否撤回了路由。如果不使用 BGP，请通过变更控制更新本地网络网关和客户路由。每次变更后都要验证两个方向。

### 将 Azure Extended Network 规划为明确的扩展

Azure Extended Network 是学习指南中的一项目标子技能，但它是一种有独立先决条件和受支持部署模式的解决方案。不要将其视为每个 VPN 连接都通用的功能，也不要用它来为未经规划的地址空间重叠开脱。在提出方案之前，请查阅当前 Azure Extended Network 文档，了解受支持的场景、组件和运行限制。说明它要满足的实际需求，例如扩展现有网络设计，然后验证它是否适用于组织的拓扑和变更计划。

记录责任边界。Azure VPN 网关和客户 VPN 端点仍需分别监控。Microsoft Learn 中的设计说明将本地子网扩展到 Azure，使选定的虚拟机在迁移期间能够保留原有的专用地址。该方案使用一对 Windows Server 虚拟设备，一台位于本地，一台位于 Azure，通过双向 VXLAN 隧道连接。每个扩展子网都需要自己的一对设备。Microsoft 文档说明，该方案最多支持 250 个 IP 地址，聚合吞吐量约为 700 Mbps，实际吞吐量会因设备 CPU 而异。同一 Learn 页面指出，在版本 2410 中，Windows Admin Center 扩展目前无法从扩展源获取。规划部署之前，请检查当前扩展的可用性，并将该方案视为受限的迁移桥梁，而不是通用网络设计。验证所选架构中的路由、名称解析和故障恢复行为。针对计划内维护和远程端点丢失分别制定测试。设计标签不能替代经过测试的路径图。

## 实际工作方式

仓库子网 `10.51.12.0/24` 无法访问数据中心服务 `10.20.44.18`。VPN 状态为已连接。工程师首先捕获指向 `10.20.44.18` 的 VM 有效路由；该路由指向虚拟网络网关。远程管理员确认，数据中心路由表中没有 `10.51.0.0/16`。修复方法是在客户设备上通告或添加 Azure 前缀，然后验证返回路径。无需更改 IKE 策略。

另一个间歇性问题是，防火墙变更后，两个对等端都显示 IKE 协商反复失败。变更记录显示，远程公有端点已更新，但本地网络网关仍包含旧地址。通过已批准的变更更新该端点，确认其可达性，并比较两端的 IKE 策略值。协商成功后，记录连接状态和数据平面测试结果。

维护窗口期间，可以将实际测试记录为结构化文本：

```text
测试：warehouse-to-inventory
源：10.51.12.25
目标：10.20.44.18:443
Azure 有效路由：虚拟网络网关
到 10.51.0.0/16 的客户路由：VPN 接口
IKE/IPsec 状态：已建立
应用结果：TCP 握手成功
返回路径：经 VPN 对称返回
```

这份记录可以将“VPN 已启动”转化为可测试的描述。如果服务之后发生故障，可以将有效路由、对等状态和数据包计数器与此基线进行比较。避免在工单中包含机密或完整的数据包负载。数据包捕获应仅包含所需元数据，并按照组织的数据处理规则加以保护。

对于防火墙更换，如果设计允许，应并行配置新设备，验证其公有端点和匹配的 IPsec 策略，并协调隧道变更与 Azure 配置。如果新设备更改了公有 IP 或支持的提议，请在维护窗口期间更新 Azure 本地网络网关或连接策略。保留之前的配置，直到入站和出站应用程序测试均通过。通过在受控测试中有意禁用主路径，确认监控警报会触发。

### 对照症状和可能的故障层

| 症状 | 首先收集的证据 | 可能区域 |
| --- | --- | --- |
| 连接已断开 | 对等端可达性和 IKE 日志 | 端点、密钥或 IKE 协商 |
| 已连接，但所有子网均不可用 | 有效路由和两端的路由表 | 前缀或返回路径 |
| 一个前缀失败 | 选择器、BGP 通告、特定路由 | 前缀筛选或过时配置 |
| 一个应用程序端口失败 | NSG、防火墙和主机规则 | 安全策略或服务侦听器 |
| 故障转移期间流量失败 | 两条隧道的状态和路由收敛 | 冗余配置或远程边缘 |

:::predict 隧道已建立，流量也进入隧道，但新的数据中心子网没有收到响应；同时还计划更换防火墙。工程师应检查并证明什么？
检查新子网通告和学习到的前缀、有效路由及返回路径，然后确认 IKE/IPsec 设置和防火墙策略相匹配。记录基线可达性，并在更换期间测试两条隧道路径，以实测故障转移，而不是凭假设判断。
:::
```oca-lab
{
  "id": "az700-connectivity-1b-route-failover",
  "type": "branch",
  "title": "追踪无法连通的数据中心子网，并演练防火墙维护",
  "start": "route",
  "nodes": {
    "route": {
      "prompt": "VPN 已建立且数据包已进入隧道，但新的数据中心子网没有响应。工程师应先验证什么？",
      "choices": [
        {
          "label": "比较 Azure 学习到的路由中是否包含新前缀，以及数据中心通告的返回路由，然后检查有效路由。",
          "verdict": "best",
          "outcome": "这项调查要验证该特定子网的两个方向是否都有有效路由。",
          "explain": "隧道已连接只能证明控制平面连通，不能证明每个新前缀都已通告或存在返回路径。应检查两端的路由证据。",
          "next": "maintenance"
        },
        {
          "label": "既然隧道已经建立，就立即重建 VPN 网关。",
          "verdict": "avoid",
          "outcome": "大范围更改网关可能中断正常工作的隧道，却仍未查明缺失的子网路径。",
          "explain": "隧道正常时，故障只涉及一个前缀。更换网关前先追踪路由通告和有效路由。"
        }
      ]
    },
    "maintenance": {
      "prompt": "修正后路由已恢复，且将更换一台边缘防火墙。变更记录应要求什么？",
      "choices": [
        {
          "label": "因为配置中列出了备用隧道，就假设它运行正常并关闭变更。",
          "verdict": "avoid",
          "outcome": "计划中没有实测证据证明主边缘设备不可用时流量能够成功切换。",
          "explain": "配置中存在某项设置，不能证明路由已收敛或应用可达。应在计划的维护期间测量路径。"
        },
        {
          "label": "记录基线可达性，并在获批的维护窗口内测试备用隧道、返回路由和应用路径。",
          "verdict": "best",
          "outcome": "团队验证了实际故障转移行为；如果备用路径不完整，也能够恢复服务。",
          "explain": "配置了第二条路径并不代表故障转移有效。应在受控变更条件下测试两个方向的路由，以及经由仍可用边缘设备访问应用的情况。"
        }
      ]
    }
  }
}
```

:::warning 常见陷阱
- **把已连接状态当作应用程序可达的证明。** 使用实际源、目标、端口和反向路径进行验证。
- **尚未检查路由就更改加密设置。** 首先确定 IKE 是否已建立，以及是否选择了正确的路由。
- **只更新 Azure 端。** 两端的对等端点、策略参数和路由必须在双方管理员的变更计划中保持一致。
- **忽略返回路由。** 即使请求已到达远程网络，有状态防火墙仍可能因流量非对称而丢弃它。
- **假设 Azure Extended Network 是通用的地址重叠解决方案。** 请在当前 Learn 文档中确认确切的受支持场景和设计边界。
- **未测试备用路径。** 冗余拓扑图不能证明故障转移、路由收敛和应用程序恢复正常。
:::

:::exam-lens 考试重点
- 按照隧道协商、路由选择、安全筛选和应用程序响应的顺序排查。
- 判断何时可能是 IPsec/IKE 策略不匹配，以及何时路由证据指向其他问题。
- 区分过时前缀、选择器问题和返回路径故障。
- 将 Azure Extended Network 视为范围明确的子技能，并根据当前文档单独核实。
- 选择能够区分控制平面连接状态与实际数据平面运行状况的诊断方法。
:::

## 总结

- S2S 故障排查需要区分对等端可达性、IKE/IPsec 协商、路由、筛选和应用程序运行状况。
- 隧道已连接时，仍可能因路由通告或缺少返回路由而发生故障。
- 自定义 IPsec/IKE 策略值必须受支持，并与对等端配置匹配。
- 在更改加密设置之前，先比较有效路由和远程路由表。
- 根据当前官方文档验证 Azure Extended Network 的先决条件和拓扑。
- 计划中的故障转移测试应证明应用程序路径可用，而不只是另一条隧道处于何种状态。
