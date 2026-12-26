---
id: az700-l-security-2
exam: az-700
exam_version: Skills measured as of July 27, 2026
objective_ids:
- az700-security-2
lang: zh-hans
title: 部署和管理 Azure Firewall 与安全中心辐射型网络
summary: 选择 Azure Firewall 规则类型、部署形态和策略范围，然后通过 Firewall Manager 验证路由和管理。
origin: ai-draft
sources:
- url: https://learn.microsoft.com/en-us/azure/firewall/overview
  title: Azure Firewall overview (Microsoft Learn)
  checked: '2026-12-13'
  expect:
  - Azure Firewall is a cloud-native, intelligent network firewall security service
  - It's a fully stateful firewall as a service
  - 'Azure Firewall is available in three SKUs: Basic, Standard, and Premium'
- url: https://learn.microsoft.com/en-us/azure/firewall/tutorial-firewall-deploy-portal
  title: Deploy and configure Azure Firewall using the Azure portal (Microsoft Learn)
  checked: '2026-12-13'
  expect:
  - create a simplified single virtual network with two subnets
  - Configure an application rule to allow access to www.google.com
  - The www.google.com request should succeed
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
一家地区性保险公司正在将理赔应用迁移到 Azure。安全团队要求检查出站流量、受控发布入站服务，并采用一种可供集中审查的策略模型。网络团队拥有一个中心辐射型 VNet 和多个工作负载辐射 VNet，但规则目前分散在不同设备中，变更工单也难以审计。本课将选择受支持的 Azure Firewall 设计，并在适当的范围内应用策略。
:::

## 需要了解的内容

### 防火墙的作用和流量路径

Azure Firewall 是一项托管的有状态网络安全服务。它根据已配置的网络规则、应用程序规则和威胁情报规则筛选流量。有状态检查意味着，允许连接的返回数据包会作为该流的一部分进行跟踪。它不是主机防火墙，而且在中心 VNet 中部署它并不会自动强制所有辐射 VNet 数据包都经过它。路由必须将预期流量导向防火墙，并且防火墙必须有允许该流量的规则。

选择规则之前，先按流量类别拆分需求。网络规则根据地址、协议和端口条件进行匹配。应用程序规则支持出站 HTTP、HTTPS 及其他受支持的应用程序协议，并使用完全限定域名等目标。NAT 规则会转换入站目标地址。这些规则类型解决不同的问题。对于固定的专用地址和端口，适合使用网络规则；如果需求指定了经批准的服务终结点，应用程序规则会更清晰。不要仅仅因为网络规则编写起来更快，就使用宽泛的网络允许规则。

Azure Firewall 策略提供了一个可重复使用的位置，用于管理规则集合和设置。策略可以与防火墙关联，也可以继承自父策略，从而支持集中基线和范围更小的区域策略。规则集合组用于建立管理结构和优先级。在集合内，规则顺序和操作决定流量是允许还是拒绝。如果本地编辑似乎不起作用，请检查生效策略及其继承关系。Azure Firewall Manager 可协调多个防火墙和安全虚拟中心之间的策略与部署。防火墙负责检查流量；Manager 是用于组织部署和策略的管理平面。

### 选择部署形态

中心辐射型设计通常会在中心 VNet 中部署防火墙，并通过用户定义路由将辐射 VNet 的出站流量导向该防火墙。中心 VNet 需要使用文档规定的 AzureFirewallSubnet，其地址范围必须满足所选防火墙配置的部署要求。工作负载子网应与防火墙子网分开。某些管理配置可能需要专用管理子网。在批准地址规划之前，请在部署页面上确认当前的大小和 SKU 要求。

SKU 的选择取决于所需功能和流量特征。根据项目需求比较可用功能、扩展行为、可用性需求和运维模式。不要假定每个 SKU 都具备所有防火墙功能，也不要假定更改功能选项不会带来部署影响。生产环境中做出选择之前，请查看 Microsoft 当前的 SKU 比较信息。Firewall Manager 还可以将 Azure Firewall 部署到 Azure Virtual WAN 中心，形成安全虚拟中心。这种架构通过 Virtual WAN 和 Manager 工作流进行管理，不能把虚拟中心当作常规 VNet 子网来处理。

### 策略范围和运维控制

对于必须统一应用的控制措施，例如经批准的出站目标或威胁情报设置，请使用父策略。当某个区域需要额外的工作负载专用规则时，附加子策略。记录每个规则集合组的负责人、优先级，以及相关工单或服务。集中策略可减少配置偏差，但无法取代路由审查、诊断和变更控制。

防火墙日志和指标是重要的运维证据。如果调查和警报需要诊断数据，请将其发送到 Log Analytics 等受支持的目标。确认已启用所需的诊断类别和目标。部署成功本身并不能证明路由路径经过防火墙，也不能证明运维团队可以看到被拒绝的流量。

### 比较常见选项

| 需求 | 适用控制项 | 原因 |
| --- | --- | --- |
| 允许辐射 VNet 工作负载访问一个专用服务端口 | 网络规则 | 目标是一个地址和传输端口 |
| 允许出站访问指定的 Web 服务 | 应用程序规则 | 策略可以指定目标应用程序名称 |
| 通过转换后的入站地址发布服务 | NAT 规则 | 目标地址或端口会被转换 |
| 对多个受管理防火墙应用基线 | 使用 Manager 管理的 Firewall Policy | 集中策略管理支持一致的管理方式 |
| 检查 Virtual WAN 中心中的流量 | 安全虚拟中心部署 | 防火墙已集成到 Virtual WAN 中心架构中 |

## 实际工作方式

某个变更工单要求理赔辐射 VNet 通过 HTTPS 访问供应商 API，同时要求继续执行集中基线。网络团队首先确认，辐射 VNet 路由会将默认 Internet 流量发送到中心防火墙。然后，团队创建或选择策略，添加范围严格的应用程序规则，关联该策略，并测试实际流量路径。

以下 Azure CLI 示例展示如何创建策略和规则集合组。应根据变更环境中使用的已安装 Azure CLI 模块版本，核对资源名称和命令参数。示例使用针对指定 HTTPS 目标的应用程序规则，而不是开放任意出站 TCP 流量。

```bash
az network firewall policy create \
  --resource-group rg-network \
  --name claims-policy \
  --location eastus

az network firewall policy rule-collection-group create \
  --resource-group rg-network \
  --policy-name claims-policy \
  --name claims-egress \
  --priority 300
```

在门户或版本匹配的部署模板中，向该组添加一个应用程序规则集合，设置允许操作、源地址为理赔子网、协议为端口 443 上的 HTTPS，并指定供应商 API 的 FQDN。将生成的策略与防火墙关联。示例有意不虚构供应商主机名。工单负责人必须提供准确的终结点，应用程序团队必须确认是否会使用重定向或辅助终结点。

按以下顺序完成验证：

1. 检查理赔工作负载接口上的生效路由表。确认默认路由或更具体的必需前缀指向防火墙专用 IP。
2. 确认防火墙策略已与目标防火墙关联，并且规则位于预期的集合组中。
3. 检查源子网是否与实际工作负载地址匹配，目标主机名是否与应用程序请求匹配。
4. 查看测试时段内的防火墙诊断数据。记录到的拒绝操作可能表明策略不匹配；没有日志可能表示路由绕过了防火墙，或者未配置诊断。
5. 分别测试应用程序名称解析和 TLS。防火墙允许流量并不能证明 DNS、证书或远程服务运行正常。

对于安全 Virtual WAN 中心，工作流有所不同。创建或选择虚拟中心，通过 Firewall Manager 启用安全中心功能，选择防火墙部署设置，关联策略，然后配置路由意图或中心路由，让所需流量类别经过检查。确认哪些流量会通过安全中心路由，哪些流量仍留在本地。这样可以避免误以为仅关联策略就会改变所有路由。

### 防火墙证据审查示例

路由到防火墙只是证据的一部分。针对准确目标地址检查工作负载 NIC 的有效路由，并确认下一跃点指向预期防火墙。然后核实防火墙关联了预期策略，且规则集合组和优先级均已生效。草稿策略中的规则即使正确，如果未关联到接收流量的防火墙，也不会产生效果。根据应用请求确认源地址和目标 FQDN，并纳入有文档记录的重定向或备用主机名。

安排简短且受控的测试时段，将工作负载请求时间与防火墙诊断日志对照。如果出现拒绝事件，记录规则和准确流量，再申请范围有限的变更。如果没有事件，检查诊断设置是否涵盖相关类别，以及路由是否确实经过防火墙。任何获准变更后，都要用相同主机名重新测试，并检查网络事件和应用响应。防火墙允许事件并不能证明 DNS、TLS 或供应商服务成功。
:::predict Claims 子网有一条指向中心防火墙的路由，但它向供应商 API 发出的 HTTPS 请求超时，防火墙日志中也没有拒绝事件。变更负责人在放宽规则前应检查什么？
确认源端的有效路由、防火墙策略关联、诊断设置，以及应用规则中准确的目标主机名和协议。没有拒绝记录，可能表示流量绕过了防火墙，也可能是诊断设置没有涵盖测试时段。修改策略前，将定时请求与防火墙和应用日志进行对照。不要用宽泛的出站 TCP 访问替代对指定目标的要求。
:::

:::warning 常见问题
- **把防火墙部署当作自动插入流量。** 检查每个预期流量的生效路由和中心路由配置。
- **对所有 Web 目标都使用网络规则。** 当策略针对指定 Web 服务且协议受支持时，优先使用应用程序规则。
- **将工作负载资源放在防火墙子网中。** 保持所需防火墙子网专用，并依据当前部署指南验证地址大小。
- **编辑子策略前未检查继承关系。** 修改规则前，请检查父子策略链和生效优先级。
- **混淆 Manager 与数据平面。** Firewall Manager 用于组织和管理部署；Azure Firewall 负责评估流量。
- **认为成功连接就证明流量经过检查。** 验证路由和日志。工作负载可能通过绕行路径访问目标。
:::

:::exam-lens 考试重点
- 将流量需求对应到网络规则、应用程序规则或 NAT 规则。
- 根据有文档依据的功能和部署需求选择受支持的防火墙 SKU。
- 区分防火墙策略与 Firewall Manager 的职责。
- 描述将流量导向 Azure Firewall 的中心辐射型路由路径。
- 了解安全 Virtual WAN 中心需要适当的部署和路由配置。
:::

## 总结

- Azure Firewall 是一项有状态的托管网络安全服务。
- 路由决定流量是否会到达防火墙并接受检查。
- 网络规则、应用程序规则和 NAT 规则分别满足不同的匹配和转换需求。
- Firewall Policy 存储规则和设置；Firewall Manager 负责协调管理。
- 安全 Virtual WAN 中心需要正确的防火墙策略和路由配置。
- 分别验证生效路由、策略范围、诊断数据和应用程序行为。
