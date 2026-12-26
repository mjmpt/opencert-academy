---
id: az700-l-core-2
exam: az-700
exam_version: Skills measured as of July 27, 2026
objective_ids:
- az700-core-2
lang: zh-hans
title: 配置 VNet 名称解析和 DNS 区域
summary: 为 VNet 选择 Azure 提供的 DNS 或自定义 DNS，配置名称解析行为，并为相应的命名空间使用公共和专用 DNS 区域。
origin: ai-draft
sources:
- url: https://learn.microsoft.com/en-us/azure/virtual-network/virtual-networks-name-resolution-for-vms-and-role-instances
  title: Azure Virtual Network name resolution (Microsoft Learn)
  checked: 2026-12-12
  expect:
  - Azure virtual networks support multiple name resolution methods
- url: https://learn.microsoft.com/en-us/azure/dns/private-dns-overview
  title: Azure Private DNS overview (Microsoft Learn)
  checked: 2026-12-12
  expect:
  - Azure Private DNS manages and resolves domain names in the virtual network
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
一家零售企业将 Web 层和数据库迁移到新的辐射 VNet。Web 服务器可以解析公共网站，但无法解析数据库的专用名称，而分支机构用户仍依赖本地 DNS 服务器解析内部名称。你需要设计一种能在 Azure 内部和混合边界之间正常工作的名称解析方案。
:::

## 需要了解的内容

### DNS 是独立于 IP 可达性的依赖项

路由成功并不保证应用程序能够找到其目标。名称解析会将 `orders-db.internal.example` 这样的名称转换为地址。客户端即使具有网络连接，也仍可能失败，因为它查询了错误的解析器、没有区域链接，或者收到指向错误终结点的记录。

默认情况下，Azure 虚拟机使用 Azure 提供的 DNS 进行名称解析。Azure 提供的 DNS 可以解析 VNet 内的主机名和公共名称。Azure 平台解析器使用特殊地址 168.63.129.16。该地址是平台虚拟 IP，不是应放入子网的普通 VM 地址。对于基本的 VNet 场景，Azure 提供的名称解析很方便，但它不会自动让 Azure 工作负载能够访问任意本地专用区域。

VNet 可以使用 Azure 提供的 DNS，也可以使用自定义 DNS 服务器 IP 地址。DNS 服务器配置适用于 VNet 中的 VM。更改 VNet DNS 设置后，现有 VM 可能需要续订 DHCP 租约或重新启动，才会使用新的解析器配置。新 VM 会在网络配置期间获取该设置。应将此设置更改视为会影响客户端的更新，而不只是门户中的属性编辑。

### 选择 Azure 提供的 DNS 或自定义 DNS

当工作负载只需要简单的 VNet 主机解析和公共名称解析，且不需要查询集中式企业 DNS 平台时，使用 Azure 提供的 DNS。当组织需要特定的条件转发、集成目录命名空间、筛选或集中式解析器策略时，使用自定义 DNS。自定义解析器可以是 DNS 服务器 VM、通过连接可访问的本地服务器，或 Azure DNS Private Resolver。

当 VNet 使用自定义 DNS 服务器时，这些服务器必须可访问，并且经过配置，能够解析所有必需的命名空间。如果服务器只了解企业区域，则除非它将未知区域转发给适当的递归解析器，否则公共查询可能会失败。同样，只了解公共名称而不了解 Azure 专用区域的解析器，会导致应用程序无法找到专用服务地址。应记录每个命名空间的查询路径。

### 公共 DNS 区域

Azure DNS 公共区域托管发布到公共 DNS 系统的权威记录。在 Azure 中创建公共区域本身并不会将域委派给 Azure。域注册商或父 DNS 区域必须将其名称服务器记录指向分配给 Azure DNS 区域的名称服务器。在委派生效之前，外部解析器可能仍会查询先前的权威 DNS 提供商。

公共记录应将客户端指向预期的公共终结点。对于具有稳定公共前端的服务，A 或 AAAA 记录可以引用一个地址。在支持的情况下，别名记录集可以引用受支持的 Azure 资源，并避免使用硬编码地址。DNS 记录不会创建目标资源，也不会授予网络访问权限。终结点必须存在、接受流量，并在使用 TLS 时配置与所请求主机名匹配的证书。

### 专用 DNS 区域和 VNet 链接

Azure Private DNS 区域可在已链接的虚拟网络内提供名称解析，而不会将这些记录公开到公共 DNS 层次结构中。专用区域适用于专用工作负载之间的服务发现，也适用于将专用服务名称映射到专用终结点地址。必须先将专用 DNS 区域链接到 VNet，该 VNet 中的 VM 才能通过 Azure 提供的 DNS 解析该区域中的记录。

专用 DNS 区域可以链接到多个 VNet，包括在权限和配置允许的情况下链接到不同订阅中的 VNet。VNet 链接确定解析范围。它不会对等互连 VNet、创建路由或授权应用程序连接。VM 可以解析专用名称，但如果没有网络路径或防火墙许可，仍可能无法访问该地址。

自动注册是专用区域链接的一项属性，可自动注册受支持的 VM 记录。它不是适用于每种 Azure 资源的通用注册机制。用于 Private Endpoint DNS 的专用区域有其自身的集成模式，不要仅仅因为某个区域是专用区域就启用自动注册。遵循服务文档中规定的区域名称和链接模式，以避免记录冲突。

### 了解解析路径

对于使用 Azure 提供的 DNS 的 Azure VM，如果相关区域已链接到 VNet 且记录存在，则针对专用区域名称的查询会得到应答。如果 VNet 使用自定义 DNS，客户端会改为向该服务器发送查询。此时，自定义服务器需要具有转发或托管路径来解析 Azure 专用命名空间。将专用区域链接到 VNet 不会自动重定向来自任意自定义 DNS 服务器的查询。

DNS 架构通常需要多个命名空间：面向客户的公共记录、内部服务终结点的专用记录，以及由本地环境管理的企业记录。应确定每个区域由哪个解析器提供权威解析，以及哪个解析器会将查询转发给其他解析器。避免在多个位置分别创建相同的专用区域，却配置不一致的记录。权威副本发生冲突时，客户端会根据查询路径获得不同答案。

### 比较区域类型和解析器选项

| 选项 | 可见范围和作用 | 常见适用场景 |
| --- | --- | --- |
| Azure 提供的 DNS | 用于 VNet 和公共名称查询的 Azure 平台解析器 | 不需要自定义策略的基本 Azure 工作负载 |
| 自定义 DNS 服务器 | 由组织选择并在 VNet 上配置的解析器 | 企业区域、条件转发或集中式控制 |
| Azure DNS 公共区域 | 配置委派后的公共权威记录 | 面向 Internet 的域记录 |
| Azure Private DNS 区域 | 可通过已链接 VNet 访问的专用记录 | 内部名称和专用终结点记录 |
| DNS Private Resolver | 托管的入站和出站 DNS 转发终结点 | 无需运行 DNS VM 的混合解析 |

## 实际工作方式

零售团队选择名为 `internal.example` 的专用区域来存放工作负载记录，并将其链接到应用程序 VNet。该 VNet 仍配置为使用 Azure 提供的 DNS。团队创建一条 A 记录，将 `orders-db.internal.example` 指向数据库的专用地址，然后从已链接 VNet 中的 VM 验证解析结果。团队还会单独确认路由和网络安全规则允许应用程序连接到该地址。

可以使用 Azure CLI 创建 VNet 链接。此示例假定两项资源均已存在，并且操作员具有将 VNet 链接到该区域的权限。

```bash
az network private-dns link vnet create \
  --resource-group rg-dns-prod \
  --zone-name internal.example \
  --name link-app-east \
  --virtual-network vnet-app-east \
  --registration-enabled false
```

选择 `registration-enabled` 是经过考虑的。此区域用于应用程序记录和专用终结点记录，而不是用于自动注册 VM 主机名。随后，DNS 管理员按照文档中的区域工作流创建或管理所需的记录集。Azure VM 上的测试会运行 `nslookup orders-db.internal.example`，并检查返回的记录以及提供应答的解析器。

对于分支机构用户，组织不能假定将专用区域链接到 Azure VNet 就会改变本地 DNS 的行为。此设计必须提供转发路径，下一课将使用 Azure DNS Private Resolver 介绍这一内容。推出期间，应从每种客户端类型进行测试：使用 Azure 提供的 DNS 的 Azure VM、使用当前自定义 DNS 设置的 VM，以及本地工作站。一个客户端成功解析，并不能证明其他查询路径也已配置。

对于公共客户域，团队只有在协调权威名称服务器委派后，才会在 Azure DNS 中托管公共区域。团队会从外部解析器验证公共记录，并检查目标终结点和 TLS 证书是否已就绪。专用记录和公共记录可以使用相关名称，但团队会将其权威区域和客户端可见性作为独立设计事项处理。

:::predict Web 层可以解析公共名称，但新分支 VNet 中的虚拟机无法解析 `orders-db.internal.example`；数据库的专用地址是 `10.22.4.10`。DNS 所有者应先核实什么？

确认专用 DNS 区域 `internal.example` 包含预期的 A 记录，并且已关联到应用 VNet。在该关联 VNet 中的虚拟机上解析此名称；如果返回的专用地址无法访问，再单独检查路由和网络安全。能够解析公共名称，并不能证明专用区域记录或 VNet 关联已经配置。
:::

```oca-lab
{
  "id": "az700-core2-private-dns-v1",
  "type": "branch",
  "title": "区分专用名称解析和网络可达性",
  "start": "record",
  "nodes": {
    "record": {
      "prompt": "分支 VNet 可以解析公共名称，但无法解析 `orders-db.internal.example`。首先进行哪项 DNS 检查最合适？",
      "choices": [
        {
          "label": "检查 `internal.example` 中的 A 记录，确认该区域已关联到应用 VNet，并在该 VNet 中测试解析。",
          "verdict": "best",
          "outcome": "测试结果可以确认虚拟机是否能获得预期的数据库专用地址。",
          "explain": "VNet 通过适当的关联才能看到专用区域记录；公共 DNS 解析成功不能证明专用配置已存在。",
          "next": "path"
        },
        {
          "label": "将 VNet DNS 设计改为使用数据库专用地址的公共记录。",
          "verdict": "avoid",
          "outcome": "此更改会暴露错误的名称解析设计，也无法让专用区域对 VNet 可见。",
          "explain": "此情境要求为数据库专用地址提供专用名称解析。"
        }
      ]
    },
    "path": {
      "prompt": "关联的虚拟机现在可以将名称解析为 `10.22.4.10`，但应用连接仍然失败。团队接下来应检查哪些证据？",
      "choices": [
        {
          "label": "在检查网络路径之前，再添加一条相同的 A 记录。",
          "verdict": "avoid",
          "outcome": "重复记录无法解决与已解析地址之间的连接故障。",
          "explain": "预期地址已成功解析后，剩下的问题是网络可达性，而不是重复的 DNS 数据。"
        },
        {
          "label": "检查应用到数据库流量的有效路由和适用的网络安全规则。",
          "verdict": "best",
          "outcome": "团队可以据此区分 DNS 解析成功和独立的连接故障。",
          "explain": "专用地址解析正确，并不能证明路由获准或 TCP 连接成功。"
        }
      ]
    }
  }
}
```

:::warning 常见问题
- 认为 DNS 配置会创建路由。名称解析会返回地址，路由和防火墙规则仍决定客户端是否可以访问该地址。
- 更改 VNet 的 DNS 服务器设置后，期望每台正在运行的 VM 立即更改。应根据情况计划刷新 DHCP 或重新启动 VM。
- 链接专用 DNS 区域后，期望自定义 DNS 服务器自动查询该区域。对于使用自定义解析器的客户端，应配置转发路径。
- 创建公共区域后没有更新父级或注册商的委派。在完成委派之前，该区域对 Internet 不具权威性。
- 为需要显式服务记录的用例启用专用区域自动注册。应根据区域用途选择所需的注册行为。
- 认为 Azure 提供的 DNS 能解析每个企业专用命名空间。应为这些区域提供自定义或托管转发设计。
:::

:::exam-lens 考试重点
- 根据名称来源和策略要求，选择 Azure 提供的 DNS 或自定义 DNS。
- 区分公共权威区域和链接到 VNet 的专用区域。
- 识别 VNet 链接的作用及其不具备的作用。
- 仅在受支持的 VM 注册场景中选择自动注册。
- 跟踪 Azure 客户端和本地客户端需要解析相同专用名称时的解析器路径。
:::

## 总结

- 名称解析是独立于网络路由的依赖项。
- Azure 提供的 DNS 是默认的 VNet 解析器；自定义 DNS 需要完整的查询路径。
- 公共 DNS 区域需要域委派，才能在外部成为权威区域。
- 专用 DNS 区域通过已链接的 VNet 进行解析，并与公共 DNS 分开。
- 区域链接不会创建连接，也不会重新配置任意自定义 DNS 服务器。
- 任何 DNS 更改后，都应从每种客户端路径测试解析。
