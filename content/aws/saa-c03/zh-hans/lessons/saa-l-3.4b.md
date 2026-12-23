---
id: saa-l-3.4b
exam: saa-c03
lang: zh-hans
title: "边缘与混合网络：CloudFront、Global Accelerator、负载均衡器选型、VPN 与 Direct Connect"
summary: "选择合适的边缘服务、负载均衡器和混合连接方案，以降低延迟并扩展网络访问能力。"
---

## 场景

一家多人游戏工作室在法兰克福和弗吉尼亚托管了服务器。亚洲玩家通过公网连接时遇到 250 毫秒延迟和偶发丢包。该工作室的营销网站混合了静态和动态内容，目前从单个区域提供服务。此外，工作室办公室还需要一条稳定、高速的私有连接通往其 AWS VPC，以应对每天数 TB 的构建产物传输。您必须选择正确的边缘服务、负载均衡和混合连接方案。

## 核心知识

### Amazon CloudFront

CloudFront 是一个拥有数百个边缘站点的分发网络。它缓存 HTTP 和 HTTPS 内容，并通过在就近位置终止查看器连接以及使用 AWS 网络回源来加速动态请求。它适用于网站、API、视频流、软件下载和 S3 静态内容。其功能包括：缓存策略和源站请求策略、TTL、缓存失效（invalidation）、签名 URL 和签名 Cookie、字段级加密、用于故障转移的源站组、WebSocket 支持、Lambda@Edge 和 CloudFront Functions、WAF 和 Shield 集成，以及针对 S3 的源站访问控制（OAC）。对于优化 HTTP 延迟和减轻源站负载，它是理想选择。

### AWS Global Accelerator

Global Accelerator 提供两个静态 **anycast** IP 地址作为应用程序前端。流量从最近的边缘站点进入 AWS 全球网络，并经由骨干网传输到健康的终端节点：位于一个或多个区域中的 ALB、NLB、EC2 实例或弹性 IP。它支持 TCP 和 UDP，因此非常适合游戏、VoIP 和 IoT 场景。健康检查和**流量拨号（traffic dial）**可在数秒内跨区域切换流量，不受 DNS 缓存延迟影响。它能够提升非 HTTP 流量以及需要静态 IP 的 HTTP 流量的性能并实现快速故障转移。

| 需求 | CloudFront | Global Accelerator |
|---|---|---|
| 缓存静态和动态 HTTP 内容 | 支持 | 不缓存 |
| 协议 | HTTP、HTTPS、WebSocket | TCP、UDP |
| 静态 anycast IP | 无（使用 DNS 名称） | 有，两个 |
| 无需等待 DNS TTL 的快速区域故障转移 | 源站组 | 支持，内置功能 |
| 典型用例 | 网站、媒体、API | 游戏、VoIP、非 HTTP、静态 IP 白名单 |

### 选择负载均衡器

对于营销网站的后端，采用基于路径路由的 ALB 是正确选择。对于需要静态 IP 的游戏服务器 UDP 和 TCP 流量，请使用 NLB，也可选择置于 Global Accelerator 之后。Gateway Load Balancer 适合流量检测设备。面向互联网的负载均衡器应置于公有子网，内部负载均衡器置于私有子网。请启用多 AZ、在合适时开启跨区域负载均衡，并使用 ACM 证书进行 TLS 卸载。利用加权目标组实现蓝绿部署和金丝雀发布。

### Site-to-Site VPN

AWS Site-to-Site VPN 通过互联网在您的网络与虚拟私有网关或传输网关之间建立 IPsec 隧道。每条连接包含位于不同 AZ 中的两条隧道以实现冗余。它部署快速且成本较低。单条隧道的吞吐量有限（标准隧道最高约 1.25 Gbps），且网络质量受限于互联网状况。配合传输网关使用时，**等价多路径（ECMP）**可以聚合多条隧道以获得更高带宽。路由支持 BGP（动态）或静态路由。**加速 VPN（Accelerated VPN）**通过 Global Accelerator 边缘站点传输隧道流量，以提供更佳性能。**AWS Client VPN** 则是面向个人用户的托管 VPN。 连接到 Transit Gateway 或 AWS Cloud WAN 的受支持 Large Bandwidth Tunnel 最高可达 5 Gbps。请测量链路的实际吞吐量。

### AWS Direct Connect

Direct Connect 提供从您的站点（或合作伙伴位置）到 AWS 的专用私有网络连接，具有稳定的延迟和带宽：专用连接速率为 1、10 或 100 Gbps（在支持地区提供更高速率），以及由合作伙伴提供的较低速率托管连接。它使用虚拟接口（VIF）：

- **Private VIF**：通过虚拟私有网关或 Direct Connect 网关连接到 VPC。
- **Transit VIF**：通过 Direct Connect 网关连接到传输网关。
- **Public VIF**：访问使用公有 IP 的 AWS 公有服务（如 S3）。

**Direct Connect 网关**可连接多个区域中的 VPC。Direct Connect **默认不加密**。如需加密，可在其上运行 VPN，或在受支持的专用连接上使用 MACsec。为保证韧性，AWS 建议在不同地点建立冗余连接，并使用 VPN 作为备份。新建连接的交付周期可能需要数周。

| 选项 | 部署时间 | 带宽 | 稳定性 | 加密 |
|---|---|---|---|---|
| Site-to-Site VPN | 数分钟至数小时 | 标准隧道最高 1.25 Gbps，受支持的 Large Bandwidth Tunnel 最高 5 Gbps | 不稳定（受互联网影响） | IPsec |
| Direct Connect | 数周 | 每条连接 1 至 100 Gbps | 稳定 | 可选（MACsec 或 VPN） |
| Direct Connect 上的 VPN | 数周 | 受限于单隧道上限 | 稳定 | IPsec |

### AWS PrivateLink 与终端节点

PrivateLink 通过接口终端节点提供从 VPC 到 AWS 服务、您自己的服务以及 SaaS 的私有访问，流量全程不经过公网，且除了终端节点本身外无需修改路由表。在服务提供方 VPC 中可配合 NLB（或 GWLB）作为服务前端。

## 实践运作方式

针对该游戏工作室的方案：

1. 创建一个 Global Accelerator，配置两个监听器（UDP 7777 和 TCP 443），在法兰克福和弗吉尼亚配置指向 NLB 的终端节点组，并将流量拨号各设为 100%。玩家使用这两个静态 IP 连接。
2. 在营销网站前端部署 CloudFront，配置 S3 源站用于静态资源，配置 ALB 源站用于动态页面，并添加 WAF Web ACL。
3. 为办公室在附近位置订购一条 10 Gbps 的 Direct Connect 专用连接，并配置 Transit VIF 连接到关联了传输网关的 Direct Connect 网关。
4. 创建一条通往同一传输网关的 Site-to-Site VPN 作为备份路径，使用 BGP 路由，并在 Direct Connect 路径上配置更高的本地优先级（local preference）。
5. 在 CloudWatch 中监控 `ConnectionState` 和隧道状态。

```bash
aws globalaccelerator create-accelerator --name game-accel --ip-address-type IPV4 --enabled
aws ec2 create-vpn-connection --type ipsec.1 --customer-gateway-id cgw-0abc --transit-gateway-id tgw-0abc
```

估算传输量：每天 5 TB 相当于 40 x 10^12 比特，除以 86,400 秒，持续速率约为 460 Mbps。单条 1 Gbps 的 Direct Connect 链路虽然在平均值上足够，但余量很小，因此应选择 10 Gbps。

## 常见误区

- **将 CloudFront 用于 UDP 游戏流量**：CloudFront 仅处理 HTTP 和 HTTPS，请使用 Global Accelerator 和 NLB。
- **误以为 Direct Connect 默认加密**：如需加密，请叠加 MACsec 或 VPN。
- **仅部署单条 Direct Connect 链路**：应在不同位置构建冗余连接，并搭配 VPN 备份。
- **依赖 DNS 故障转移进行快速切换**：解析器会缓存记录，而 Global Accelerator 无需等待即可切换流量。
- **使用 VPN 承载数 Gbps 的持续吞吐量**：请使用 Direct Connect，或至少通过 ECMP 聚合多条隧道。
- **忽略 BGP 路由优先级**：两条路径通告相同网段时，流量可能会走向错误的路径。

## 考试重点

- 根据协议、缓存需求和静态 IP 要求在 CloudFront 与 Global Accelerator 之间做出选择。
- 根据第 7 层路由、第 4 层转发和静态 IP 需求选择合适的负载均衡器。
- 根据速度、成本、部署时间和加密需求在 VPN、Direct Connect 及两者结合方案之间做出选择。
- 使用 PrivateLink 实现私有服务访问。
- 为用户规模和带宽增长设计可扩展方案。

## 总结

- CloudFront 从边缘站点缓存并加速 HTTP 内容。
- Global Accelerator 为 TCP 和 UDP 提供静态 anycast IP 和快速故障转移。
- ALB 适用于第 7 层，NLB 适用于第 4 层和静态 IP，GWLB 适用于安全设备。
- Site-to-Site VPN 部署快且已加密；Direct Connect 私有且稳定，但默认不加密。
- 将 Direct Connect 与 VPN 结合可实现备份或加密。
- PrivateLink 可私有暴露服务，而无需打通整个网络。
