---
id: az700-l-private-2
exam: az-700
exam_version: Skills measured as of July 27, 2026
objective_ids:
- az700-private-2
lang: zh-hans
title: 使用服务终结点和终结点策略控制 Azure 服务访问
summary: 使用子网服务终结点识别可信的虚拟网络流量，然后通过服务终结点策略限制对受支持 Azure Storage 资源的访问。
origin: ai-draft
sources:
- url: https://learn.microsoft.com/en-us/azure/virtual-network/virtual-network-service-endpoints-overview
  title: Azure virtual network service endpoints overview (Microsoft Learn)
  checked: 2026-12-13
  expect:
  - secure and direct connectivity to Azure services over an optimized route
  - secure critical Azure service resources exclusively to your virtual networks
- url: https://learn.microsoft.com/en-us/azure/virtual-network/virtual-network-service-endpoint-policies-overview
  title: Virtual network service endpoint policies for Azure Storage (Microsoft Learn)
  checked: 2026-12-13
  expect:
  - Endpoint policies allow you to specify the Azure Storage accounts
  - restricts access to all the other storage accounts
- url: https://learn.microsoft.com/en-us/azure/virtual-network/virtual-network-service-endpoint-policies
  title: Create and associate service endpoint policies (Microsoft Learn)
  checked: 2026-12-13
  expect:
  - enable service endpoint for Azure Storage
  - Create a service endpoint policy to allow access only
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
某区域分析团队在一个子网中运行批处理工作进程，并将报告写入 Azure Storage。工作进程还需要读取一个共享配置帐户。安全审查发现，该子网能够访问同一区域内的其他 Storage 帐户，形成了可避免的数据外泄路径。网络变更必须将该子网限制为仅访问获准的帐户，同时不更改应用程序所用的专用终结点地址。
:::

## 需要了解的内容

### 服务终结点将子网标识提供给 Azure 服务

服务终结点是在虚拟网络子网上为某项服务启用的。它通过 Azure 主干网络，将子网标识扩展到受支持的 Azure 服务。当工作负载连接到服务的公共终结点时，Azure 可以将流量与来源虚拟网络和子网关联起来。服务资源随后可以使用其网络防火墙允许该子网，并拒绝其他网络来源。

这会更改服务防火墙使用的网络标识，但不会在虚拟网络中为 Storage 帐户配置专用 IP 地址。应用程序继续使用常规服务主机名和公共终结点地址。流量离开虚拟网络后仍会留在 Microsoft 网络中，但不应将服务终结点设计描述为专用终结点或地址转换机制。

服务终结点按子网和服务进行配置。为 Microsoft.Storage 启用终结点不会自动授予对所有存储帐户的访问权限。它使子网标识可用于受支持的网络访问规则。存储帐户防火墙仍需配置规则，以允许预期的虚拟网络或子网。一个子网可以为不同的 Azure 服务配置多个服务终结点。

服务终结点策略为 Azure Storage 增加了第二层、更精细的控制。附加到子网的策略可以指定允许访问的 Storage 资源 ID。如果没有此筛选器，服务终结点和范围限定到虚拟网络的 Storage 防火墙规则，仍可能允许访问获准列表之外的 Storage 帐户，具体取决于帐户侧的网络规则。该策略会将子网的出站流量限制到已配置的 Storage 资源。应将它视为出站边界，并确保 Storage 帐户防火墙与同一获准网络设计保持一致。

### 根据适用位置区分控制项

子网承载终结点配置和服务终结点策略。目标 Storage 帐户有自己的网络访问配置。这些控制项回答不同的问题。子网策略规定来自该子网的流量可以访问哪些受支持的 Storage 资源。目标防火墙规定哪些网络可以访问该帐户。两端都应允许预期的流量。

终结点策略针对特定服务。文档说明的策略功能适用于 Azure Storage。不要假定同一个策略对象也能筛选 Key Vault、SQL Database 或任意 Internet 流量。对于需要专用寻址或专用 DNS 行为的目标，应单独评估 Private Link 和专用终结点。对于一般子网流量，应使用网络安全组、路由和其他适当的出站控制。

| 控制项 | 应用位置 | 主要决策 | 应用程序看到的寻址方式 |
| --- | --- | --- | --- |
| 服务终结点 | 子网和目标服务防火墙 | 此子网是否属于允许的网络来源？ | 服务公共终结点和主机名 |
| 服务终结点策略 | 子网 | 此子网可以访问哪些受支持的 Storage 资源？ | 服务公共终结点和主机名 |
| 专用终结点 | 虚拟网络子网和 Private Link 资源 | 客户端能否通过服务的专用终结点访问服务？ | 通过终结点 DNS 设计使用专用 IP |
| 网络安全组 | 子网或网络接口 | 允许哪些 IP、协议和端口流量？ | 不提供特定服务资源的允许列表 |

当子网需要通过服务终结点连接服务，但不应广泛访问 Storage 帐户时，终结点策略很有用。如果设计要求通过专用 IP 路径连接到特定服务资源，则专用终结点是另一种选择。不要仅凭要求中的“专用”一词来做选择。应明确要求涉及的是子网标识、允许的目标资源，还是专用寻址。

### 策略定义和资源范围

服务终结点策略包含用于标识服务以及策略允许访问的服务资源的定义。对于 Storage，资源条目使用 Azure 资源 ID。这比 NSG 服务标记（例如区域 Storage 标记）更精确。服务标记可以汇集大量服务地址，但不能标识单个帐户。策略定义可以指定获准的帐户资源。

该策略不会取代身份和数据授权。允许网络路径并不会授予托管标识或用户访问 Blob 的权限。反过来，RBAC 权限正确也无法使被阻止的网络路径正常工作。网络可达性和数据平面授权仍是独立的检查项。排查应用程序收到的授权或连接错误时，应同时规划这两方面的检查。

## 实际工作方式

假设 `vnet-data-east` 中的 `analytics` 子网有两个获准的 Storage 帐户：`streporting` 和 `stconfig`。变更范围仅限于此子网。首先记录子网当前的终结点和策略设置，确认这两个 Storage 帐户位于预期环境中，并找出任何现有的应用程序目标。网络访问变更可能会中断工作负载，因此应安排变更窗口，并保留先前的配置以便回滚。

在子网上启用 Microsoft.Storage 服务终结点。在 Azure 门户中，打开虚拟网络，选择 Subnets，打开 `analytics`，然后在服务终结点下选择 Microsoft.Storage。保存子网。随后创建服务终结点策略，并使用获准的 Storage 资源 ID 创建定义。将该策略关联到 `analytics`。具体的门户操作顺序可能会随着界面更新而变化，因此应核实最终的子网配置，而不能只依赖保存成功通知。

Azure CLI 操作示例如下：

```bash
az network vnet subnet update \\
  --resource-group rg-network \\
  --vnet-name vnet-data-east \\
  --name analytics \\
  --service-endpoints Microsoft.Storage \\
  --service-endpoint-policy endpoint-policy-storage
```

策略及其定义必须先创建，然后才能关联。定义使用资源 ID，而不是帐户显示名称。资源 ID 示例：

```text
/subscriptions/11111111-2222-3333-4444-555555555555/resourceGroups/rg-data/providers/Microsoft.Storage/storageAccounts/streporting
```

以上标识符仅为示例。请替换为部署中的实际订阅、资源组和帐户值。验证策略定义中的服务为 Microsoft.Storage，并确认每个资源 ID 都指向获准的帐户。不要将示例标识符复制到生产环境。

接下来，根据设计为每个 Storage 帐户配置网络访问规则，以允许该虚拟网络或子网。终结点策略本身并不是目标防火墙规则。确认工作负载的托管标识或其他获准身份具有所需的数据权限。测试从 `stconfig` 读取数据以及向 `streporting` 写入数据，然后向一个未经批准的帐户发起受控请求，并确认网络策略会阻止该请求。

验证时应检查预期的允许路径和拒绝路径。检查子网终结点和策略关联、Storage 网络配置以及应用程序日志。如果有效帐户请求失败，应分别排查 DNS 解析、路由选择、Storage 防火墙规则、策略关联和身份授权。排查时避免添加宽泛的临时允许规则。如果获准的变更流程要求添加此类规则，应在关闭变更前将其移除。

### 示例决策顺序

1. 要求指出子网必须通过服务终结点路径访问某个 Storage 帐户。在该子网上启用 Microsoft.Storage。
2. 要求列出了获准帐户。将这些资源 ID 添加到终结点策略定义中。
3. Storage 帐户必须允许该子网。相应配置帐户网络规则。
4. 工作负载仍需要数据平面权限。分配并验证其 Storage 数据角色或其他获准授权。
5. 从同一子网测试获准帐户和未列入策略的帐户。

此顺序能让各项控制保持明确。能够连接到某个获准帐户，并不能证明未获准的目标已被阻止。请求被阻止，也不能证明预期帐户已获得正确授权。

:::predict 存储子网使用服务终结点，NSG 也允许工作负载通信，但测试发现它能访问超出此应用获准范围的存储帐户。负责人还应核实哪项控制？
检查应用于该子网的 Azure Storage 服务终结点策略，确认其中只列出获准资源。服务终结点会向服务标识子网，但不会单独将该子网限制为两个帐户。分别测试访问获准帐户和未获准帐户，并记录两种结果。将 DNS、路由、NSG 和服务策略证据分别保存，避免把路径可用误认为资源已获授权。
:::

```oca-lab
{
  "id": "az700-storage-endpoint-policy-scope",
  "type": "branch",
  "title": "将服务终结点访问限制在获准存储资源内",
  "start": "first",
  "nodes": {
    "first": {
      "prompt": "应用子网已启用 Azure Storage 服务终结点，但测试发现它能访问超出此工作负载获准范围的存储帐户。负责人应如何调整？",
      "choices": [
        {
          "label": "为获准帐户添加更宽泛的 NSG 允许规则，并认为这些规则会限制存储服务的目标范围。",
          "verdict": "avoid",
          "outcome": "这项 NSG 变更没有表达 Azure Storage 资源所需的允许列表。",
          "explain": "NSG 用于筛选网络流量。使用受支持的服务终结点策略限定资源范围，并将 NSG 保留为独立的流量控制措施。"
        },
        {
          "label": "为子网应用服务终结点策略，只允许获准的存储资源，然后测试允许和拒绝的目标。",
          "verdict": "best",
          "outcome": "服务可以识别该子网，策略则缩小其允许访问的存储资源范围。",
          "explain": "仅有服务终结点不会将子网限制为指定帐户。终结点策略提供额外的资源边界；请验证允许和拒绝访问的结果。",
          "next": "second"
        }
      ]
    },
    "second": {
      "prompt": "关联策略后，获准的批处理仍失败，而无关帐户已被拒绝访问。在修改允许列表前应核实什么？",
      "choices": [
        {
          "label": "暂时添加所有存储帐户以完成批处理，之后再检查策略。",
          "verdict": "avoid",
          "outcome": "临时变更移除了正在调查的边界，而且可能会一直保留。",
          "explain": "不要通过扩大访问范围来掩盖配置不匹配。保持获准资源集合不变，同时检查源子网和策略关联。"
        },
        {
          "label": "确认工作负载使用的子网正是配置了终结点和策略的子网，并核实获准资源标识符。",
          "verdict": "best",
          "outcome": "负责人可以找出部署位置或标识符不匹配的问题，而无需扩大到其他帐户的访问范围。",
          "explain": "策略按配置的子网和资源范围生效。修改允许列表前，先检查实际源路径和获准标识符。"
        }
      ]
    }
  }
}
```

:::warning 常见问题
- **把服务终结点当作专用终结点。** 应用程序仍连接到服务主机名和公共终结点。若要求使用专用终结点寻址，应选择 Private Link。
- **认为仅启用终结点就能锁定帐户。** 应配置目标服务防火墙。终结点为该控制提供子网标识。
- **使用区域服务标记作为帐户允许列表。** 区域标记可能代表大量服务地址。对于 Storage 资源允许列表，应使用受支持的终结点策略资源定义。
- **将策略关联到错误的子网。** 策略会筛选来自其关联子网的流量。部署后应核实具体的虚拟网络和子网。
- **认为网络许可会授予数据访问权限。** 网络控制和 Storage 授权是分开的。应检查这两个层面。
- **类推将 Storage 策略功能用于其他服务。** 在以终结点策略为设计依据前，应确认该服务受此功能支持。
:::

:::exam-lens 考试重点
- 了解服务终结点会将子网标识关联到受支持的 Azure 服务流量。
- 根据寻址方式和连接模型区分服务终结点与专用终结点。
- 当必须将 Azure Storage 出站访问限制到指定资源时，选择服务终结点策略。
- 识别子网关联和目标防火墙是两个不同的配置点。
- 将网络筛选与基于身份的数据授权分开处理。
:::

## 总结

- 服务终结点通过 Azure 主干网络将子网标识扩展到受支持的 Azure 服务。
- 使用服务终结点时，仍会使用服务主机名和公共终结点。
- 服务终结点策略可以将子网的出站流量限制到指定的 Azure Storage 资源。
- 配置子网侧设置和 Storage 帐户网络规则。
- 同时验证获准目标和未列入策略的目标。
- 网络访问不会取代 Storage 数据授权。
