---
id: az700-l-core-3b
exam: az-700
exam_version: Skills measured as of July 27, 2026
objective_ids:
- az700-core-3
lang: zh-hans
title: 使用 Route Server 和 NAT Gateway 满足不同的网络需求
summary: 与受支持的 NVA 动态交换路由，并为选定子网提供托管出站源地址转换。
origin: ai-draft
sources:
- url: https://learn.microsoft.com/en-us/azure/route-server/overview
  title: Azure Route Server overview (Microsoft Learn)
  checked: 2026-12-12
  expect:
  - Azure Route Server is a fully managed Azure service
- url: https://learn.microsoft.com/en-us/azure/virtual-network/nat-gateway/nat-overview
  title: Azure NAT Gateway overview (Microsoft Learn)
  checked: 2026-12-12
  expect:
  - A NAT gateway doesn't permit unsolicited inbound connections from the internet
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
一家媒体公司运行着两个中心网络虚拟设备，它们与 Azure 工作负载交换路由。维护窗口即将到来，网络团队希望停止在每台设备上维护静态路由。另一个应用程序子网需要可预测的出站源地址，以便供应商将其加入允许列表。你必须判断 Azure Route Server 适用于什么场景，以及 NAT Gateway 能否满足第二项要求。
:::

## 需要了解的内容

### Azure Route Server 交换路由

Azure Route Server 是一项托管服务，可在虚拟网络设备与 Azure 虚拟网络之间启用动态路由。它使用边界网关协议（BGP）与受支持的网络虚拟设备交换路由。设备向 Route Server 通告前缀，Route Server 也可以向设备通告 Azure 虚拟网络路由。当连接网络的前缀发生变化时，这可以减少在设备上手动维护路由列表的需要。

Route Server 是一种控制平面路由交换服务。它不会检查数据包、筛选流量、提供互联网出站转换，也不能替代防火墙。NVA 仍负责转发和实施任何安全策略。BGP 学到的路由可以影响路由集，但数据平面仍需要有效的下一跃点、设备转发能力，以及兼容的子网路由选择。

一种常见设计是在中心 VNet 中部署 Route Server 和 NVA。设备通过 BGP 与 Route Server 建立对等互连。设计必须考虑设备供应商支持的 BGP 配置和 Azure 的 Route Server 部署要求。部署需要一个专用子网，名称为 AzureRouteServerSubnet，并满足所需的地址空间大小和服务限制。不要在该子网中放置无关工作负载。分配中心网络地址范围前，请确认当前的部署要求。

当 NVA 必须动态学习 Azure VNet 路由，或 Azure 必须学习 NVA 通告的路由时，Route Server 很有用。并非所有中心辐射型设计都需要它。对于规模较小且固定的拓扑，使用 UDR 可能更简单。对于前缀或设备不断变化的动态拓扑，只要 NVA 支持所需的 BGP 行为，就可以从路由交换中受益。

### NAT Gateway 提供出站源地址转换

Azure NAT Gateway 是一项面向子网的托管出站连接服务。它为出站流量提供源网络地址转换，并使用关联的公共 IP 地址或公共 IP 前缀作为外部源地址。当外部服务要求将一组稳定的源地址加入允许列表时，这项服务很有用。子网关联决定哪些工作负载流量使用 NAT Gateway。

NAT Gateway 不接受未经请求的入站连接。它不是负载均衡器、入站防火墙，也不能替代 VPN Gateway。它也不会选择经由 NVA 的任意路由。路由和出站转换彼此相关，但属于不同的决策：路由决定下一跃点，NAT Gateway 则为其关联子网中的受支持流量提供出站转换。

NAT Gateway 可以使用多个公共 IP 地址或一个前缀来提供出站 SNAT 容量。这会明确指定外部源地址集合，但使用该服务的合作伙伴必须允许所有已分配的地址。如果地址稳定性很重要，请避免依赖团队以后可能会解除关联的地址。在更改关联的公共 IP 资源前，记录资源的所有权并更新合作伙伴的允许列表。

当一个子网有多种出站机制时，请确定哪种机制控制该流量。Azure 将关联到子网的 NAT Gateway 记录为首选出站方法。不要只根据示意图推断实际流量路径。请检查路由表、子网关联、防火墙要求，以及目标端观察到的源地址。如果策略要求集中检查流量，请通过预期的防火墙架构发送流量，并确认 NAT Gateway 应放在工作负载子网还是其他出站点。

### 根据转发问题选择服务

Route Server 解决 Azure 与 NVA 之间的动态路由交换问题。NAT Gateway 解决出站源地址转换和可扩展 SNAT 问题。防火墙负责策略检查和筛选。VPN 或 ExpressRoute Gateway 提供与外部网络的专用连接。这些服务可以共存，但不能仅仅因为需求中出现了“网络”一词就选择某项服务。

| 需求 | 适用的服务或功能 | 不具备的功能 |
| --- | --- | --- |
| 与 NVA 动态交换路由 | 使用 BGP 的 Azure Route Server | 不检查数据包，也不转换源地址 |
| 为子网提供可预测的出站公共源地址 | 配有公共 IP 资源的 NAT Gateway | 不接受新的入站流，也不筛选应用程序流量 |
| 检查流量并允许或拒绝流量 | 防火墙或已配置的 NVA | 未配置路由时，不会自动通告所有路由 |
| 私密访问站点网络 | VPN 或 ExpressRoute Gateway | 不提供用于互联网访问的通用出站 SNAT 地址池 |

## 实际工作方式

媒体公司为其中心网络和工作负载网络使用 10.50.0.0/16。NVA 供应商支持 BGP，并通告一个分支网络汇总路由。工程师在中心网络的专用 Route Server 子网中部署 Route Server，配置设备的 BGP 对等互连，并验证两端是否都显示预期的 Azure 和分支网络前缀。随后，他们检查测试工作负载 NIC 上的有效路由，以确认访问分支目标时选择了哪个下一跃点。

出站应用程序有另一项需求。供应商只接受来自已批准公共源地址的流量。团队创建一个 Standard 公共 IP 或公共 IP 前缀，创建 NAT Gateway，将地址资源关联到 NAT Gateway，再将 NAT Gateway 关联到应用程序子网。团队从应用程序发起受控测试，以确认供应商看到的公共源地址。将生产工作负载迁移前，团队会在允许列表变更工单中记录该地址。

可以使用 CLI 工作流创建 NAT Gateway 资源。名称和区域必须与部署计划一致：

```bash
az network public-ip create \
  --resource-group rg-edge-prod \
  --name pip-egress-prod \
  --location eastus \
  --sku Standard \
  --allocation-method Static

az network nat gateway create \
  --resource-group rg-edge-prod \
  --name nat-app-prod \
  --location eastus \
  --public-ip-addresses pip-egress-prod

az network vnet subnet update \
  --resource-group rg-app-prod \
  --vnet-name vnet-app-east \
  --name snet-workers \
  --nat-gateway nat-app-prod
```

工程师在门户中验证资源关联，并测试真实的出站连接。创建 NAT Gateway 并不能证明正确的子网正在使用它、防火墙策略允许该连接，或第三方已更新允许列表。这些都需要分别验收。

对于 Route Server，请验证 NVA 上的 BGP 对等互连状态和通告的路由。然后检查 Azure 学到的路由，以及目标子网中 VM 的有效路由。如果路由存在但流量失败，请检查 NVA 转发和防火墙策略，不要反复更改 BGP。如果静态 UDR 覆盖了预期的已学习路由，请有计划地调整路由设计，并重新测试返回方向。

变更记录应区分控制平面证据和数据平面证据。BGP 会话处于已建立状态，只能证明路由邻接关系，不能证明应用程序可访问。NAT Gateway 关联只能证明子网配置已完成，不能证明应用程序连接成功。变更窗口期间，应保存路由输出、设备日志和观察到的出站地址，为回滚提供明确的基准。

:::predict 两个中心 NVA 通过 BGP 与 Azure 交换路由，某工作负载子网需要稳定的出站地址，以便供应商将其加入允许列表。哪些服务可以分别满足这两项需求？

使用 Azure Route Server 与支持 BGP 的 NVA 动态交换路由，然后验证已学习的路由和有效路由。使用 NAT Gateway 和已批准的公共 IP 资源，为工作负载子网提供出站源地址。Route Server 不会转发数据包；NAT Gateway 不提供入站连接，也不能取代防火墙策略。
:::

```oca-lab
{
  "id": "az700-core3b-route-egress-v1",
  "type": "branch",
  "title": "根据需求匹配路由交换和出站身份",
  "start": "routes",
  "nodes": {
    "routes": {
      "prompt": "中心 NVA 支持 BGP，团队希望不再逐台设备维护静态路由。应评估什么方案？",
      "choices": [
        {
          "label": "在专用子网中部署 Azure Route Server，配置 BGP 对等连接，并验证通告和学习到的前缀。",
          "verdict": "best",
          "outcome": "可以结合设备和 Azure 的路由证据检查路由交换情况。",
          "explain": "Route Server 负责交换路由；NVA 仍负责转发数据包并应用自身策略。",
          "next": "egress"
        },
        {
          "label": "使用 NAT Gateway 将 NVA 的 BGP 路由分发给 Azure 工作负载。",
          "verdict": "avoid",
          "outcome": "路由交换需求仍未得到解决。",
          "explain": "NAT Gateway 提供出站源地址转换，不是 BGP 路由交换服务。"
        }
      ]
    },
    "egress": {
      "prompt": "另一个子网需要可预测的公共源地址，以便供应商将其加入允许列表。所有者应验证什么配置？",
      "choices": [
        {
          "label": "将 NAT Gateway 及其已批准的 Standard 公共 IP 或前缀关联到应用子网，然后确认实际观察到的出口地址。",
          "verdict": "best",
          "outcome": "供应商可以将该子网实际使用的源地址加入允许列表。",
          "explain": "资源关联和受控的出站检查可以验证已配置的出口身份。"
        },
        {
          "label": "依靠 Route Server 保持子网出站源地址稳定。",
          "verdict": "avoid",
          "outcome": "仅靠路由交换无法满足出口地址需求。",
          "explain": "Route Server 负责交换路由；它不提供 NAT 源地址转换。"
        }
      ]
    }
  }
}
```

:::warning 常见陷阱
- 将 Route Server 当作数据包转发设备。NVA 仍负责转发流量并实施自身策略。
- 部署 Route Server 前没有检查专用子网要求。在中心网络变得拥挤前预留足够的地址空间。
- 对于可通过 UDR 清晰管理的少量静态路由，仍选择 Route Server。应根据路由变化频率和运维归属选择服务。
- 期望 NAT Gateway 提供入站连接。它用于出站流量和源地址转换。
- 认为 NAT Gateway 能替代防火墙，或会强制流量经过检查。应分别确认路由选择和策略路径。
- NAT Gateway 可能使用一组地址，却只向合作伙伴允许列表中添加一个地址。应协调所有已关联的公共地址。
:::

:::exam-lens 考试重点
- 识别 NVA 与 Azure 之间的 BGP 路由交换是 Route Server 的适用场景。
- 区分动态路由交换与数据包检查和转发。
- 当子网需要托管出站连接和已知公共源地址时，选择 NAT Gateway。
- 排除将 NAT Gateway 用于未经请求的入站访问或防火墙筛选的情况。
- 分别验证路由学习、有效路由、子网关联和返回路径。
:::

## 总结

- Route Server 使用 BGP 与受支持的 NVA 交换路由。
- NVA 仍负责转发数据包并实施自身策略。
- NAT Gateway 为关联的子网提供托管出站源地址转换。
- NAT Gateway 不提供入站访问，也不能替代检查控制。
- 应分别验证控制平面配置和真实流量行为。
