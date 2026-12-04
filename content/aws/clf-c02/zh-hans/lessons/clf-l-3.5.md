---
id: clf-l-3.5
exam: clf-c02
lang: zh-hans
title: "AWS 上的网络服务：VPC、子网、安全组、网络 ACL 与 Route 53"
summary: "VPC 的布局方式、流量如何进出公有和私有子网、有状态安全组与无状态网络 ACL 的区别，以及 DNS 和边缘服务如何路由用户流量。"
---

## 场景

一家 SaaS 公司正在将其客户门户迁移到 AWS。Web 服务器必须能够通过负载均衡器从互联网访问。数据库绝不能从互联网直接访问，但数据库服务器仍需要下载操作系统补丁。安全团队还希望在上个月的攻击事件之后，针对整个 Web 子网拦截某个恶意 IP 网段；产品团队则希望客户通过 `portal.example.com` 访问门户，并在主站点宕机时自动故障转移。网络工程师在构建工单开始前绘制了如下架构设计。

## 核心知识

### Amazon VPC

**Virtual Private Cloud (VPC)** 是单个 Region 内逻辑隔离的虚拟网络，使用您选择的 IP 地址范围，例如 `10.0.0.0/16`。您在其中创建**子网（subnets）**，每个子网分配该地址范围的一部分。**每个子网仅位于一个 Availability Zone 内**，因此高可用设计必须在至少两个 AZ 中创建子网。

| 组件 | 作用 |
|---|---|
| **子网（Subnet）** | 单个 AZ 内用于放置资源的 IP 地址段 |
| **路由表（Route table）** | 决定来自子网的流量去向的规则 |
| **互联网网关（Internet gateway）** | 双向连接 VPC 与互联网 |
| **NAT 网关（NAT gateway）** | 允许私有子网中的实例向互联网发起出站连接，同时阻止外部主动发起的连接 |
| **VPC 终端节点（VPC endpoint）** | 从 VPC 私有连接到 S3 等 AWS 服务，无需经过互联网 |

### 公有子网与私有子网

- **公有子网（Public subnet）** 包含指向互联网网关的路由。负载均衡器和堡垒机放在这里。
- **私有子网（Private subnet）** 没有指向互联网网关的路由。应用服务器和数据库放在这里。如果它们需要出站访问（例如下载补丁），其路由表会将互联网流量发送到公有子网中的 NAT 网关。

### 安全组与网络 ACL

| | 安全组（Security group） | 网络 ACL（Network ACL） |
|---|---|---|
| 作用对象 | 实例或网络接口 | 子网 |
| 状态特性 | **有状态（Stateful）**：返回流量自动放行 | **无状态（Stateless）**：返回流量需要单独配置规则 |
| 规则类型 | 仅支持允许规则 | 同时支持允许和拒绝规则 |
| 评估方式 | 综合评估所有规则 | 按规则编号顺序评估，首次匹配即生效 |
| 默认配置 | 新建安全组：拒绝所有入站，允许所有出站 | 默认 ACL 允许所有入站和出站流量 |
| 典型用途 | “数据库 5432 端口仅接受来自 Web 安全组的流量” | “对整个子网拒绝 `203.0.113.0/24`” |

安全组是主要控制手段。网络 ACL 在子网级别增加额外防护层，例如拒绝特定 IP 网段，这是仅支持允许规则的安全组无法实现的。

### 连接多个网络

- **VPC 对等连接（VPC peering）** 将两个 VPC 私有互联。对等连接不具传递性：如果 A 与 B 对等、B 与 C 对等，A 无法通过 B 访问 C。
- **AWS Transit Gateway** 作为中心枢纽，连接多个 VPC 和本地网络。
- **AWS Site-to-Site VPN** 和 **AWS Direct Connect** 将数据中心或办公室连接到 AWS，已在部署课程中介绍。
- **AWS PrivateLink** 将服务私有暴露给其他 VPC。

### DNS 与边缘网络

- **Amazon Route 53** 是高可用 DNS 服务，提供域名注册、DNS 解析和**健康检查**。路由策略包括简单路由、加权路由、基于延迟路由、故障转移路由和地理位置路由。
- **Amazon CloudFront** 是内容分发网络，在边缘站点缓存内容。
- **AWS Global Accelerator** 为您的应用提供两个**静态 IP 地址**，并通过 AWS 全球网络将用户流量引导至最近的健康端点，适用于非 HTTP 应用以及需要固定 IP 地址的场景。

| 服务 | 工作层级 | 最适用于 |
|---|---|---|
| Route 53 | DNS | 域名解析、基于健康检查的故障转移、延迟路由 |
| CloudFront | 边缘 HTTP 缓存 | 靠近用户的静态与动态 Web 内容 |
| Global Accelerator | 网络层、静态任播 IP | 跨 Region 快速故障转移、TCP 或 UDP 应用 |

## 实践运作方式

网络工程师记录了如下网络布局。

```text
VPC portal-prod  10.0.0.0/16  eu-west-1

Subnet            AZ          CIDR          Route 0.0.0.0/0 to   Holds
public-a          eu-west-1a  10.0.0.0/24   internet gateway     ALB, NAT gateway
public-b          eu-west-1b  10.0.1.0/24   internet gateway     ALB
app-a             eu-west-1a  10.0.10.0/24  NAT gateway          web servers
app-b             eu-west-1b  10.0.11.0/24  NAT gateway          web servers
db-a              eu-west-1a  10.0.20.0/24  none                 database primary
db-b              eu-west-1b  10.0.21.0/24  none                 database standby

Security groups
  sg-alb   inbound 443 from 0.0.0.0/0
  sg-web   inbound 8080 from sg-alb only
  sg-db    inbound 5432 from sg-web only
Network ACL on public subnets
  rule 90  deny all from 203.0.113.0/24
  rule 100 allow all (default behavior kept)
```

### 为何数据库是安全的

数据库子网没有通往互联网的路由，因此互联网上的任何主机都无法访问它们。即使在 VPC 内部，数据库安全组也仅允许来自 Web 安全组内实例的 5432 端口流量。两层独立防护共同保护数据库。应用子网中的 Web 服务器通过 NAT 网关下载补丁，但外部无法主动向其发起连接。

### 拦截恶意 IP 网段

由于安全组不支持拒绝规则，工程师在公有子网的网络 ACL 中添加了规则 90。因为 ACL 规则按编号顺序评估，编号 90 的拒绝规则会先于编号 100 的允许规则生效。

### 带故障转移的 DNS

在 Route 53 中，工程师为 `portal.example.com` 创建了故障转移记录。主记录指向 eu-west-1 的负载均衡器并配置健康检查；备用记录指向另一 Region 中的静态维护页面。如果健康检查失败，Route 53 会返回备用记录。

```text
aws ec2 describe-route-tables --filters Name=vpc-id,Values=vpc-0abc123 --query "RouteTables[].Routes[]"
```

工程师在构建完成后运行该命令，确认只有公有子网路由到了互联网网关。

## 常见误区

- **为了“图方便”把数据库放在公有子网。** 应放在私有子网并配合安全组引用。
- **试图用安全组拒绝某个 IP 网段。** 安全组只支持允许规则；拒绝网段应使用网络 ACL。
- **在网络 ACL 中忘记放行返回流量。** ACL 是无状态的，必须允许临时端口范围的回包流量。
- **以为 NAT 网关会让互联网访问到私有实例。** 它仅允许私有实例主动发起的出站连接。
- **以为 VPC 对等连接具有传递性。** 连接多个 VPC 形成中心辐射拓扑时应使用 Transit Gateway。

## 考试重点

- 说明 VPC、子网、路由表、互联网网关和 NAT 网关的作用。
- 区分安全组（有状态、实例级、仅允许）与网络 ACL（无状态、子网级、允许和拒绝）。
- 正确将资源放置在公有子网或私有子网中。
- 掌握 Route 53 用于 DNS、域名注册和基于健康检查的路由。
- 为边缘分发和全球快速路由选择 CloudFront 或 Global Accelerator。

## 总结

- VPC 是您在单个 Region 中的隔离网络；每个子网位于一个 Availability Zone 内。
- 公有子网路由到互联网网关；私有子网仅通过 NAT 网关实现出站访问。
- 安全组是实例级有状态、仅允许的防火墙；网络 ACL 是子网级无状态、支持拒绝的规则集。
- VPC 对等连接互联两个 VPC；Transit Gateway 通过枢纽连接多个网络。
- Route 53 负责 DNS 与故障转移；CloudFront 在边缘缓存内容；Global Accelerator 通过 AWS 全球网络提供静态 IP。
