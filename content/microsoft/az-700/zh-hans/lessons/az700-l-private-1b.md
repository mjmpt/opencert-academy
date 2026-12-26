---
id: az700-l-private-1b
exam: az-700
exam_version: Skills measured as of July 27, 2026
objective_ids:
- az700-private-1
lang: zh-hans
title: 将专用终结点与 DNS 和混合网络集成
summary: 规划专用 DNS、解析器转发、路由和本地访问专用终结点，同时保留服务主机名。
origin: ai-draft
sources:
- url: https://learn.microsoft.com/en-us/azure/private-link/private-endpoint-dns
  title: Azure Private Endpoint DNS configuration (Microsoft Learn)
  checked: '2026-12-13'
  expect:
  - correctly configure your DNS settings to resolve the private endpoint IP address
  - A private DNS zone can be linked to your virtual network
  - DNS resolution and access control are independent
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
一家制造商在其生产 VNet 中为 Azure Storage 帐户创建了专用终结点。本地生成系统通过 ExpressRoute 专用对等互连访问 Azure，但生成网络解析存储主机名时仍会得到公共地址。安全团队阻止了公共访问，因此即使 VNet 连接正常，生成任务仍会失败。你必须修正 DNS 解析并验证完整的本地访问路径，同时不更改应用程序连接字符串。
:::

## 你需要了解的内容

### 专用终结点连接包含两个平面

该终结点会在子网中创建一个专用 IP 接口，并连接到受支持的 Azure 服务或 Private Link 服务。网络路径负责将数据包传送到该地址。DNS 告诉客户端服务主机名应使用哪个地址。两者都必须正确。客户端可能有到专用 IP 的有效路由，但仍会因解析到公共服务地址而失败。反过来，DNS 可能返回专用地址，但如果路由缺失或网络路径受阻，连接仍会失败。

对于许多 Azure 服务，应用程序继续使用相同的公共服务 FQDN。公共 DNS 会返回一条 CNAME 链，而专用 DNS 区域会在已链接的虚拟网络中覆盖解析，使这条链最终解析到专用终结点地址。这样可以保留应用程序连接字符串和 TLS 主机名验证。不要在应用程序配置中将服务主机名替换为 IP 地址。服务证书是为主机名颁发的，而不是为专用地址颁发的。

专用 DNS 区域必须使用 Microsoft 文档中规定的特定服务区域名称。专用终结点上的区域组可以使终结点与 DNS 记录关联保持一致。将区域链接到 VNet 后，使用该 VNet 的 Azure DNS 解析的客户端便可以收到专用记录。终结点 NIC 包含检查该记录所需的 FQDN 和专用地址详细信息。hosts 文件条目适用于范围有限的测试，但不适合作为生产 DNS 设计。

### 为混合客户端规划 DNS

本地客户端不会自动查询 Azure 专用 DNS 区域。DNS 查询必须到达能够从已链接 Azure 区域提供答案的解析器路径。一种方法是使用 Azure DNS Private Resolver，并在可通过 VPN 或 ExpressRoute 访问的 VNet 中部署入站终结点。本地 DNS 有条件地将服务的专用 DNS 后缀转发到解析器的入站 IP。另一种受支持的设计是使用能够解析专用区域的 Azure DNS 服务器。架构必须同时包含查询路径和数据路径。

转发范围应明确。服务专用链接区域的条件转发器应指向能够访问已链接区域的 Azure 解析器。除非 DNS 架构明确支持递归和公共解析，否则不要将所有公共 DNS 查询都转发到隔离的解析器。如果其他终结点仍需要公共区域，则不要在没有记录转发方案的情况下替换该区域。范围过大的覆盖可能导致无关客户端无法正确解析该服务。

DNS 解析和授权彼此独立。公共查询可能会显示指向专用链接命名空间的 CNAME，但不会显示专用终结点地址，也不会授予服务访问权限。如果禁用了公共网络访问、调用方不在防火墙允许范围内、专用终结点尚未获批，或者应用程序身份缺少权限，服务仍可能拒绝连接。应诊断发生故障的层，而不要把 DNS 当作访问控制。

### 本地网络路径

要实现混合访问，客户端网络需要通过已连接的 Azure VNet 路由到专用终结点 IP。VPN 或 ExpressRoute 提供传输，路由播发、用户定义路由和防火墙策略决定可达性。只有在设计支持时，对等互连的 VNet 才能提供传输；VNet 对等互连不会自动提供经由其他 VNet 的任意传输。确认客户端网络的有效路由，并确认安全策略允许访问目标和服务端口。

专用终结点使用其 VNet 子网中的一个 IP。规划地址范围时，应确保该范围可达，且不与本地网络重叠。如果存在多个终结点，应确保其地址属于已播发的 VNet 前缀，并确保路由不会将目标发送到其他站点。在同一 VNet 中的 Azure VM 上进行连接测试，不能充分证明本地客户端具有相同的路由或 DNS 答案。

必须了解目标子网和服务的专用终结点策略及网络安全控制。终结点提供专用连接，但服务的网络访问设置和终结点连接审批仍然重要。禁用公共终结点后，只要专用终结点、DNS、路由和应用程序授权配置正确，仍可成功进行专用访问。

### 分层排查

从应用程序使用的准确服务 FQDN 开始。在受影响的本地主机上查询该名称，并记录完整的 CNAME 链和最终地址。将该答案与专用终结点 NIC 地址进行比较。如果返回的是公共地址，则检查条件转发、解析器可达性、专用区域链接状态和区域组记录。不要先添加静态主机条目，以免掩盖底层解析器问题。

如果名称解析到专用地址，则测试路由和传输。确认本地路由表包含通过 Azure 连接到达专用终结点子网的路由。检查适用的防火墙和 NSG。然后测试目标服务端口，并检查终结点连接状态。最后使用正常主机名测试身份验证和服务授权。这个顺序可以区分 DNS、路由、终结点审批、服务网络策略和身份故障。

| 症状 | 可能的层 | 首先检查 |
| --- | --- | --- |
| 主机解析到公共 IP | DNS 转发或区域链接 | 从受影响的客户端查询，并检查条件转发器 |
| 主机解析到专用 IP，但连接超时 | 路由或网络筛选 | 有效路由、VPN 或 ExpressRoute 路径以及防火墙策略 |
| TCP 连接成功，但服务返回拒绝 | 终结点审批、服务策略或身份 | 连接状态、服务防火墙和应用程序权限 |
| TLS 名称不匹配 | 应用程序使用了 IP 或错误的主机名 | 恢复服务 FQDN 并验证证书名称 |
| Azure VM 正常，但本地访问失败 | 混合 DNS 或路由 | 比较本地解析器答案和路由 |

## 实际工作方式

生成系统连接到 `stbuild01.blob.core.windows.net`。专用终结点位于 `vnet-prod` 中的 `snet-private` 子网。该终结点的专用地址位于 `10.50.8.0/24`。特定服务的专用 DNS 区域已链接到 `vnet-prod`，并且终结点的 DNS 区域组会创建预期记录。该 VNet 中的 Azure VM 会将存储主机名解析为专用终结点地址。

DNS 团队在可访问的解析器子网中部署 Azure DNS Private Resolver 入站终结点。团队记录其专用 IP，并确认可通过 ExpressRoute 专用对等互连从本地访问该 IP。本地 DNS 为相关专用链接后缀添加一个指向该入站终结点的条件转发器。团队不会将所有 Internet 名称都转发给它。复制完成后，生成主机查询其配置的 DNS 服务器，并确认结果是终结点的专用 IP。

网络团队检查专用终结点子网前缀是否已播发到数据中心或以其他方式路由到数据中心，并确认该前缀不与其他本地地址范围重叠。防火墙允许生成子网通过文档规定的协议和端口访问存储服务。专用终结点连接已获批，存储帐户网络策略也已配置为支持预期的专用访问。生成工具继续使用原始存储主机名，从而保留 TLS 验证。

验证过程记录每个阶段：

```text
nslookup stbuild01.blob.core.windows.net
# 确认最终应答是专用终结点地址。

tracert 10.50.8.12
# 确认路径进入预期的 Azure 专用路由。

curl -I https://stbuild01.blob.core.windows.net/
# 确认服务通过该主机名和策略正常响应。
```

这些命令是诊断示例。即使 DNS 和传输正常，存储 API 也可能对未经身份验证的请求返回授权响应。该响应与超时或名称解析错误不同。在变更工单中记录解析器、返回地址、TCP 结果、终结点审批状态和应用程序身份结果。如果 DNS 正确但路由失败，请联系负责网络路径的人员。如果传输正常但服务拒绝访问，请检查服务防火墙、终结点连接状态和身份权限。

:::predict 混合客户端可以路由到专用终结点子网，但在本地 DNS 解析器上运行 `nslookup` 查询存储服务时仍返回公共地址。网络团队接下来应核实什么？
从本地客户端开始，沿其配置的解析器和转发规则追踪 DNS 路径，直到 Azure 专用 DNS 数据。确认该客户端可见专用区域记录和解析器链接，然后将结果与已连接 VNet 中的查询结果比较。能够路由到专用终结点，并不会强制服务主机名以专用地址解析。不要用硬编码终结点 IP 取代受支持的名称解析设计。
:::

:::warning 常见问题
- 假设 VNet 专用 DNS 区域会自动对本地 DNS 可见。请配置可访问的解析器和条件转发。
- 在应用程序中硬编码专用 IP。应保留服务主机名，以用于 TLS 和服务路由。
- 将公共 CNAME 视为流量经过公共服务路径的证明。应跟踪完整解析链并检查最终答案。
- 将 DNS 解析成功视为已获授权。应分别检查终结点审批、服务网络策略和身份。
- 只从 Azure VM 测试。应从实际的本地客户端网络重复 DNS 和路由测试。
- 替换仍在使用的公共 DNS 区域，却未考虑其他记录和客户端。
:::

:::exam-lens 考试重点
- 规划专用 DNS 区域链接和区域组，以解析终结点名称。
- 通过受支持的解析器和条件转发，将本地 DNS 连接到 Azure 专用区域。
- 跟踪混合客户端通过 VPN 或 ExpressRoute 到达专用终结点地址的路由。
- 区分 DNS 故障、路由故障、终结点审批、服务防火墙和身份拒绝。
- 保留服务 FQDN，以确保 TLS 和应用程序连接行为有效。
:::

## 总结

- 专用终结点既需要专用网络路由，也需要正确的 DNS 答案。
- 专用 DNS 区域提供专用地址，同时客户端继续使用常规服务 FQDN。
- 本地客户端需要将 DNS 转发到能够访问已链接区域的 Azure 解析器。
- VPN 或 ExpressRoute、路由和防火墙策略负责将流量传送到终结点子网。
- 名称解析不会批准终结点，也不会授权数据访问。
