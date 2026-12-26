---
id: az700-l-private-1
exam: az-700
exam_version: Skills measured as of July 27, 2026
objective_ids:
- az700-private-1
lang: zh-hans
title: 使用 Azure Private Link 服务发布服务
summary: 在标准负载均衡器后构建提供程序端的 Private Link 服务，管理审批，并规划使用者终结点连接。
origin: ai-draft
sources:
- url: https://learn.microsoft.com/en-us/azure/private-link/private-link-service-overview
  title: What is Azure Private Link service? (Microsoft Learn)
  checked: '2026-12-13'
  expect:
  - Azure Private Link service is the reference to your own service
  - Your service that is running behind Azure Standard Load Balancer
  - Consumers to your service can access it privately from their own VNets
- url: https://learn.microsoft.com/en-us/azure/private-link/private-endpoint-overview
  title: What is a private endpoint? (Microsoft Learn)
  checked: '2026-12-13'
  expect:
  - network interface that uses a private IP address
  - connections can be established in a single direction only
  - On-premises environments that use VPN or Express Route
- url: https://learn.microsoft.com/en-us/azure/private-link/private-link-overview
  title: What is Azure Private Link? (Microsoft Learn)
  checked: '2026-12-13'
  expect:
  - Azure Private Link enables you to access Azure PaaS Services
  - the service travels the Microsoft backbone network
  - Access services running in Azure from on-premises over ExpressRoute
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
某金融平台公开一个报告 API，供多个 Azure 订阅中的应用程序使用。服务团队目前发布了一个公共终结点，并向每个使用者分享访问密钥。安全团队要求每个使用者通过自己的虚拟网络连接，并要求提供程序审批每个连接。你负责使用 Azure Private Link 服务设计提供程序端，并说明使用者的专用终结点工作流。
:::

## 需要了解的内容

### 使用者和提供程序的角色

Azure Private Link 可在使用者虚拟网络与受支持的服务之间提供专用连接。专用终结点是使用者虚拟网络中的网络接口，具有专用 IP 地址。它代表该网络中的客户端访问服务。连接由使用者发起。提供程序不会获得进入使用者网络的通用路由，连接是从使用者到服务的单向连接。

对于 Azure 平台服务，使用者在创建终结点时选择受支持的资源和目标子资源。对于由组织或合作伙伴拥有的服务，提供程序可以在标准负载均衡器后发布 Private Link 服务。使用者使用服务资源 ID 或别名创建专用终结点。此模型允许不同的使用者网络访问提供程序，而无需对等互连每个使用者 VNet，也无需将应用程序公开为公共服务。

Private Link 服务与专用终结点不是同一种资源。提供程序创建该服务并控制是否接受连接。使用者创建终结点，并控制其本地子网位置和 DNS 集成。在架构图和运行手册中，应将这些职责分开。提供程序必须通过带外渠道分享别名或资源 URI，并明确由谁审批请求。使用者必须在请求访问前确认目标真实可信。

### 构建提供程序服务

标准提供程序架构将应用程序置于 Azure 标准负载均衡器之后。Private Link 服务引用该负载均衡器上的前端 IP 配置，并使用提供程序子网中的 NAT IP 配置。服务看到的使用者流量源地址来自 NAT 地址池。因此，应用程序必须将这些源地址视为 Private Link 服务路径的地址，不能假设后端能看到原始客户端地址。

创建服务前，应规划 NAT 子网容量和地址归属。Microsoft 建议标准部署的子网至少提供八个 NAT IP 地址。NAT 地址不是使用者终结点地址，而是在提供程序端用于转换流量。避免在无关设计中与这些地址重叠或随意重复使用。如果服务部署在多个前端配置上，或连接量较大，应根据实际拓扑评估文档中说明的扩展能力和子网要求。

创建服务后，Azure 会生成一个全局唯一的别名。将该别名或资源 URI 分享给获准的使用者。谨慎配置可见性和自动审批权限。服务可以允许特定订阅查看或请求连接，而审批决定请求的连接能否使用。如果每个租户都需要审核，手动审批很有价值。对于受信任的订阅集合，自动审批可以减少运维工作，但应仅限于预期的身份。

提供程序可以检查传入的专用终结点连接，并批准或拒绝这些连接。处于待处理或已拒绝状态的终结点无法传输应用程序流量。审批不等同于应用程序授权。连接建立后，应用程序仍需进行自己的身份检查，并使用令牌、证书或其他控制措施。专用网络位置不能证明调用方有权访问财务数据。

### 使用者终结点规划

部署前，选择放置终结点网络接口的 VNet 和子网。终结点必须与其 VNet 位于相同的区域和订阅中。检查子网策略和地址容量。每个终结点在其生命周期内都会占用该子网中的一个专用地址。目标服务可能公开多个子资源，例如特定的存储服务终结点。选择错误的子资源可能会创建出有效的网络接口，却无法访问预期的应用程序组件。

使用者需提供资源 ID 或别名、目标子资源、连接方式，以及可选的请求消息。如果使用者没有权限审批提供程序端的连接，请使用手动审批工作流，并在消息中包含环境、工作负载和联系人信息。检查最终连接状态。只有经过审批的连接才能用于发送流量。

可以从其 VNet、适当对等互连的 VNet，以及通过 VPN 或 ExpressRoute 连接的本地环境访问专用终结点。网络路由和 DNS 都必须正常工作。仅有专用地址并不能确保客户端会将服务主机名解析为该地址。配套课程会介绍 DNS 配置，但从一开始就应将其纳入终结点设计。

### 比较服务终结点和 Private Link 服务模式

| 设计 | 提供程序设置 | 使用者设置 | 网络结果 |
| --- | --- | --- | --- |
| Azure PaaS 专用访问 | 受支持的 Azure 资源 | 指向资源和子资源的专用终结点 | 使用者 VNet 中的专用 IP 接口 |
| 组织的共享服务 | 标准负载均衡器和 Private Link 服务 | 使用别名或资源 ID 创建专用终结点 | 到提供程序服务的使用者专用路径 |
| 服务终结点 | 在子网上启用服务终结点并更新服务防火墙 | 无终结点 NIC，也无需提供程序审批 | VNet 身份通过 Azure 网络访问服务公共终结点 |
| VNet 对等互连 | VNet 地址空间和对等互连策略 | 两个网络中都建立对等关系 | 对等互连 VNet 之间的网络级可达性 |

当提供程序需要通过独立连接，将自己的服务专用地提供给多个使用者 VNet 时，应使用 Private Link 服务。如果需求是访问受支持的 Azure 服务，并由子网身份控制，且不需要专用 IP 终结点，则应使用服务终结点。如果需要网络到网络的连接，且预期提供广泛的路由访问，则应使用对等互连。这些模式解决的是不同的信任和路由问题。

## 实际工作方式

金融服务提供程序拥有 `vnet-provider`，应用程序部署在标准负载均衡器 `slb-reporting` 后。应用程序在负载均衡器后端端口上侦听。提供程序使用预期的负载均衡器前端和专用 NAT 子网创建 Private Link 服务。团队分配足够的 NAT 地址，确认这些地址不会与提供程序路由重叠，并将服务配置为对新租户要求手动审批。

服务所有者将生成的别名复制到使用者加入工单中。使用者工程师通过提供程序批准的渠道验证别名，在 `vnet-finance-app` 中创建专用终结点，选择文档指定的目标子资源，并提供如下请求消息：`finance-prod reporting API change 1842`。提供程序在审批前检查订阅、请求者和目标环境。两个团队都要等到连接状态变为已批准且终结点完成预配。

提供程序验证后端运行状况和应用程序授权。使用者验证名称解析，并使用常规服务主机名访问 API。使用者不会将主机名替换为硬编码 IP，因为这样会绕过基于 DNS 的故障转移和证书名称行为。使用者的测试必须从 VNet 或能够路由到专用终结点的已连接网络发起。

合格的验收记录应包含终结点资源 ID、目标资源、子资源、专用 IP、DNS 解析结果、审批状态、提供程序 NAT 范围，以及成功的经过身份验证的应用程序请求。记录还应包含一项负向测试，证明未经审批的终结点无法连接。提供程序监视连接请求，并拒绝过期或无法识别的请求。使用者退役时，双方应协调移除终结点并清理连接。

简单的网络示意图如下：

```text
使用方应用 -> 使用方专用终结点 IP -> Private Link 网络
             -> 提供方 NAT IP -> Standard Load Balancer -> 服务实例
```

箭头表示连接方向。这不表示提供程序可以向使用者 VNet 发起会话。如果安全审查人员要求后端看到使用者的原始源地址，应说明提供程序端的 NAT 行为，并使用应用程序身份或单独受支持的客户端身份信号进行归属识别。

:::predict 使用者专用终结点具有专用 IP，客户端也将服务名称解析到该地址，但提供者侧连接状态仍为 Pending。应用团队应先排查服务侦听器吗？
先由双方负责人核实提供者侧的批准和终结点配置。即使使用者已有网络接口和 DNS 答案，待批准状态也表示连接尚不可用。通过获准渠道确认请求对应的资源、订阅和目标环境。批准后，测试经过身份验证的应用请求，并保留连接状态作为验收证据。
:::

```oca-lab
{
  "id": "az700-private-link-provider-approval",
  "type": "branch",
  "title": "核实提供者批准和使用者授权",
  "start": "first",
  "nodes": {
    "first": {
      "prompt": "使用者终结点具有专用 IP，DNS 也能解析到该地址，但提供者连接状态为 Pending。接入负责人首先应核实什么？",
      "choices": [
        {
          "label": "与提供者确认目标资源和订阅，取得批准，并等待连接变为已配置状态。",
          "verdict": "best",
          "outcome": "应用测试开始前，连接必须先经过提供者设定的批准关口。",
          "explain": "提供者负责发布服务并接受连接。使用者的网络接口和 DNS 答案不能证明服务连接可用。",
          "next": "second"
        },
        {
          "label": "将终结点改为公共路由，让应用立即访问服务。",
          "verdict": "avoid",
          "outcome": "提供者请求仍未解决时，使用者绕过了预期的专用服务连接。",
          "explain": "待处理请求不等于已批准连接。通过获准渠道确认目标资源和请求者，然后等待提供者批准并完成配置。"
        }
      ]
    },
    "second": {
      "prompt": "连接状态变为 Approved，API 请求也到达服务，但服务返回授权错误。双方团队接下来应检查什么？",
      "choices": [
        {
          "label": "批准所有待处理的使用者请求，因为专用 IP 连通性证明客户端可信。",
          "verdict": "avoid",
          "outcome": "未经核实的使用者可能获得访问路径，而应用授权错误仍未解决。",
          "explain": "处于专用网络位置不能证明调用者身份或权限。只批准预期连接，并单独执行应用授权。"
        },
        {
          "label": "检查应用针对该请求作出的身份与授权判定，保持专用终结点路径不变。",
          "verdict": "best",
          "outcome": "双方团队将网络连通性与服务的应用访问判定分开处理。",
          "explain": "Private Link 提供专用网络连接，不负责应用授权。核实调用者身份和服务权限，不要扩大网络访问范围。"
        }
      ]
    }
  }
}
```

:::warning 常见问题
- 将提供程序资源称为专用终结点。提供程序发布 Private Link 服务，使用者创建专用终结点。
- 在标准 Private Link 服务架构中使用基本负载均衡器。文档规定的服务路径要求使用标准负载均衡器。
- 将 NAT IP 视为使用者终结点地址。它们是提供程序端转换后的源地址。
- 忘记待审批状态会阻止流量。请在连接两端检查连接状态。
- 假设提供程序可以向使用者发起连接。连接由使用者发起，且为单向连接。
- 将专用连接作为唯一的授权控制措施。还要强制实施应用程序身份验证和最小特权原则。
:::

:::exam-lens 考试重点
- 区分提供程序端的 Private Link 服务和使用者端的专用终结点。
- 识别标准服务架构中的标准负载均衡器和提供程序 NAT 子网。
- 使用别名或资源 ID，以及正确的目标子资源建立使用者连接。
- 解读待处理、已批准、已拒绝和已断开连接状态。
- 根据所需范围和信任边界，选择 Private Link 服务、服务终结点或 VNet 对等互连。
:::

## 总结

- Private Link 服务允许提供程序向使用者 VNet 专用地提供自己的服务。
- 标准部署使用标准负载均衡器和提供程序端 NAT IP 配置。
- 使用者使用资源 ID 或别名创建专用终结点并发起连接。
- 提供程序控制请求审批，应用程序仍负责控制用户授权。
- 在生产部署前规划地址容量、目标子资源、路由和 DNS。
