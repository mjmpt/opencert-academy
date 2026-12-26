---
id: az700-l-connectivity-4b
exam: az-700
exam_version: Skills measured as of July 27, 2026
objective_ids:
- az700-connectivity-4
lang: zh-hans
title: 虚拟中心路由和网络虚拟设备
summary: 控制 Virtual WAN 路由表、传播和第三方 NVA 路径，实现可预测的云流量传输。
origin: ai-draft
sources:
- url: https://learn.microsoft.com/en-us/credentials/certifications/resources/study-guides/az-700
  title: AZ-700 study guide
  checked: '2026-12-12'
  expect:
  - Design and implement an Azure Virtual WAN architecture
- url: https://learn.microsoft.com/en-us/azure/virtual-wan/about-virtual-hub-routing
  title: About virtual hub routing
  checked: '2026-12-12'
  expect:
  - The routing capabilities in a virtual hub are provided by a router
  - A virtual hub can contain multiple gateways
  - A route includes its name, a label, a destination type
- url: https://learn.microsoft.com/en-us/azure/virtual-wan/about-nva-hub
  title: About NVAs in a Virtual WAN hub
  checked: '2026-12-12'
  expect:
  - Customers can deploy select Network Virtual Appliances
  - Not all Network Virtual Appliances in Azure Marketplace
- url: https://learn.microsoft.com/en-us/cli/azure/network/vhub/route-table?view=azure-cli-latest
  title: Azure CLI virtual hub route table reference
  checked: '2026-12-12'
  expect:
  - List all route tables in the virtual hub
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
一家软件公司将开发、生产和共享服务 VNet 连接到 Virtual WAN 中心。第三方防火墙 NVA 检查选定应用层与通过 ExpressRoute 连接的数据中心之间的流量。更新路由后，一个辐射网络可以访问数据中心，却无法让流量返回。网络工程师必须检查路由关联、传播和下一跃点行为，同时避免让所有前缀都经过 NVA。
:::

## 需要了解的内容

### 中心路由器提供传输

虚拟中心包含由 Microsoft 管理的路由器，用于处理已连接网关和虚拟网络之间的路由。它可以在已连接的 VNet 和网关之间提供传输。中心路由表表示中心连接资源使用的目标和下一跃点。它不能替代对辐射网络 NIC、NVA、本地路由器和应用子网中路由的检查。

虚拟中心路由使用路由表和路由标签，确定哪些路由与连接相关联，以及连接会向哪些路由表传播路由。关联决定通过某个连接进入的流量使用哪张路由表。传播决定哪些路由表会学习该连接的前缀。这是两个独立操作。一个连接可以使用一张路由表，同时将其路由传播到其他路由表。

### 路由关联和传播构成策略

从流量需求着手。确定哪些 VNet、分支和网关应直接通信，哪些流量应经过检查，哪些网络应隔离。然后定义路由表和标签来表达这些分组。不要仅仅因为共享默认表是最简单的初始设置，就让所有连接都使用默认表。

路由包含目标前缀和下一跃点信息。多条路由匹配时，所选路由取决于前缀特异性和路由行为。如果预期的路由表中没有传播的路由，该路由就无法承载流量。即使路由指向 NVA，如果 NVA 缺少返回路由、安全策略阻止了流量，或设备未按所选集成模型配置，连接仍可能失败。

存在有状态检查时，应规划对称路径。如果正向流量经过 NVA，而回复绕过 NVA，防火墙可能会丢弃该会话。对于每个所需流量，追踪源、目标、正向下一跃点和返回下一跃点。确认两端的路由都符合检查策略。

### 为选定云路径集成 NVA

Virtual WAN 支持在虚拟中心中集成第三方 NVA，以实现连接和安全模式。部署模型和受支持的产品决定设备的预配、扩展和管理方式。请遵循所选产品供应商当前的集成说明和 Microsoft 支持矩阵。不要假定放置在中心中的通用 VM 具备与受支持 NVA 产品相同的托管路由集成功能。

根据架构和配置，NVA 路径可用于检查分支到 VNet、VNet 到 VNet 或其他获准的流量。在更改传播设置之前，先定义流量类别。只将相关目标路由经过该设备。保持管理和运行状况流量可达，并提供明确的返回路径。如果 NVA 执行源 NAT，请记录其对日志、允许列表和故障排除的影响。

### 从路由状态开始逐步诊断

当辐射网络无法访问某个目标时，首先确认 VNet 连接已预配，并且关联到了预期路由表。检查该表中是否包含目标前缀，以及所选下一跃点是否符合设计。然后检查 NVA 路由和策略、下游网关或本地路由器，以及返回路由。VM NIC 上的有效路由有助于判断子网路由、系统路由或 UDR 是否改变了预期路径。

Network Watcher 和连接故障排除工具可以帮助隔离 Azure 路径问题，但它们无法证明第三方设备策略允许该流量。在获准的情况下，将路由证据与设备会话日志和数据包捕获结果进行关联。记录时间戳和五元组详情，以便 Azure 团队和服务提供商团队匹配证据。

| 配置概念 | 作用 | 诊断问题 |
| --- | --- | --- |
| 路由表关联 | 选择连接使用的路由表 | 此源使用哪些路由？ |
| 路由传播 | 将连接的路由播发到路由表中 | 哪些路由表学习了目标前缀？ |
| 路由标签 | 对连接的传播行为进行分组 | 预期连接是否位于此传播组中？ |
| NVA 下一跃点 | 将选定流量发送到设备 | 设备是否有正向和返回路由？ |
| 安全策略 | 允许或拒绝设备上的流量 | 日志是否显示预期规则和会话？ |

## 实际工作方式

工程师在开发 VNet 中选择一台特定源 VM，以及数据中心中的一个服务地址。他们检查 VNet 连接所关联的路由表，并确认其中包含数据中心前缀。对于此流量类别，所选路由应指向 NVA。然后，他们检查 NVA 自身的路由表，并确认存在一条指向 ExpressRoute 连接路径的路由。

对于返回方向，工程师确认数据中心路由器有一条路由，可通过预期的中心路径到达开发前缀。他们检查回复流量是否会经过同一条有状态检查路径。如果不会，就按获准的拓扑修正传播或路由策略。他们通过受控的 TCP 连接进行验证，并将该流量与 NVA 会话日志关联起来。

故障排除记录应包含具体路径：

```text
流：10.30.4.12:ephemeral -> 10.90.8.25:443
辐射网络关联：rt-app-inspection
目标路由：10.90.0.0/16 经中心 NVA
NVA 出站路由：10.90.0.0/16 经 ExpressRoute 路径
返回路由：10.30.0.0/16 经相同的中心检查路径
证据：VM 有效路由、中心路由表、NVA 会话日志
```

这些值仅为示例。请使用获准的地址，避免在工单中放入敏感数据包内容。更改后，测试两个方向和第二个应用流量。验证无关前缀仍使用预期路径。保存更改前后的路由表，以便回滚时恢复之前的关联或传播设置。

### 使用 Azure CLI 列出路由表

使用中心路由表命令检查可用的策略表。这是一项只读查询。

```bash
az network vhub route-table list \
  --resource-group rg-network \
  --vhub-name hub-neu \
  --output table
```

然后检查相关路由表，并将其前缀和下一跃点与预期流量路径进行比较。此 CLI 查询无法验证 NVA 自身的安全策略或返回路由。

:::predict 流 `10.30.4.12:ephemeral -> 10.90.8.25:443` 选择了 `rt-app-inspection`，并将目标下一跳指向中心 NVA，但分支 VNet 没有收到响应。运维人员接下来应比较哪些路径证据？

检查 NVA 指向 `10.90.0.0/16` 的出口路由、设备会话证据，以及经同一有状态检查路径返回 `10.30.0.0/16` 的路由。在更改传播或关联之前，先将中心路由表和虚拟机的有效路由与预期流量进行比较。仅凭正向路由无法确认返回数据包是否经过兼容路径。
:::

:::warning 常见问题
- 混淆关联与传播。关联选择连接使用的路由表，传播控制路由会在哪些表中被学习。
- 未审查容量或返回路由，就让所有前缀都经过 NVA。应将检查范围限定为所需流量。
- 认为 Azure 中可以看到路由就能证明数据包经过了设备。请检查 NVA 策略和会话证据。
- 忽略有状态防火墙中的非对称路由。请追踪两个方向的路径。
- 部署不受支持的通用设备模型，却期望获得托管中心集成。请确认受支持的产品和部署方法。
- 只从源 VM 进行调试。还要检查中心、NVA 和目标端的返回路由。
:::

:::exam-lens 考试重点
- 说明如何通过路由表、关联、传播和标签实现虚拟中心路由。
- 确定应处理某个流量的路由表和下一跃点。
- 集成受支持的第三方 NVA，以实现云连接。
- 诊断路由缺失和非对称返回路径。
- 保留选择性检查，并验证其对无关路由的影响。
:::

## 摘要

- 中心路由器在已连接的网关和 VNet 之间提供传输。
- 关联和传播控制路由行为的不同部分。
- NVA 集成取决于受支持的部署模型。
- 有状态检查需要分析正向和返回路径。
- 结合使用路由表、有效路由和设备日志。
- 在两个方向验证限定范围内的更改，并保留回滚证据。
