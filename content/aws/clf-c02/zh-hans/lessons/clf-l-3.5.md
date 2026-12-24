---
id: clf-l-3.5
exam: clf-c02
exam_version: "exam guide revision 1.3 (2026-10-29), latest on the revisions page"
objective_ids: [clf-3.5]
lang: zh-hans
title: "AWS 网络：VPC、子网、安全组、网络 ACL 与 Route 53"
summary: "VPC 的布局方式、流量如何到达公有与私有子网、有状态安全组与无状态网络 ACL 的区别，以及 DNS 与边缘服务如何路由用户。"
origin: ai-draft
sources:
  - url: https://docs.aws.amazon.com/vpc/latest/userguide/what-is-amazon-vpc.html
    title: "What is Amazon VPC? (AWS documentation)"
    checked: 2026-11-24
    expect: ["subnet", "internet gateway"]
  - url: https://docs.aws.amazon.com/vpc/latest/userguide/vpc-security-groups.html
    title: "Control traffic to your AWS resources using security groups (AWS documentation)"
    checked: 2026-11-24
    expect: ["stateful"]
  - url: https://docs.aws.amazon.com/vpc/latest/userguide/vpc-network-acls.html
    title: "Control subnet traffic with network access control lists (AWS documentation)"
    checked: 2026-11-24
    expect: ["stateless"]
  - url: https://docs.aws.amazon.com/Route53/latest/DeveloperGuide/Welcome.html
    title: "What is Amazon Route 53? (AWS documentation)"
    checked: 2026-11-24
    expect: ["DNS", "health checking"]
  - url: https://docs.aws.amazon.com/global-accelerator/latest/dg/what-is-global-accelerator.html
    title: "What is AWS Global Accelerator? (AWS documentation)"
    checked: 2026-11-24
    expect: ["static IP addresses"]
  - url: https://docs.aws.amazon.com/cli/latest/reference/ec2/describe-vpcs.html
    title: "describe-vpcs (AWS CLI Command Reference)"
    checked: 2026-12-24
    expect: ["Describes your VPCs", "VpcId"]
review:
  expert: { by: "", date: "" }
  second: { by: "", date: "" }
status: draft
---

:::brief SaaS 门户 VPC 架构设计
一家 SaaS 公司正在 `eu-west-1` 构建生产 VPC，并提出四条硬性规则：客户通过自动 DNS 故障转移访问 `portal.example.com`，恶意 IP 网段（`203.0.113.0/24`）必须在子网边界显式阻断，Web 服务器位于私有子网但能主动出站下载操作系统补丁，且 PostgreSQL 数据库对互联网零暴露。分层组合 **Route 53**、**公有/私有子网**、**NAT Gateway**、**Network ACLs** 和 **Security Groups** 可清晰满足每项需求。
:::

## 跟踪流量穿过 Amazon VPC 架构

一个 **Amazon VPC** 跨越单个 **AWS Region** 并使用选定 CIDR 网段（如 `10.0.0.0/16`），划分为多个**子网**，且**每个子网仅位于一个 Availability Zone 内**。

```oca-walkthrough
{
  "id": "clf-l-3-5-vpc-traffic-flow",
  "mode": "flow",
  "platform": "Amazon VPC Multi-Tier Networking",
  "title": "Route 53、IGW、Network ACLs、Security Groups 与 NAT Gateway 如何保护三层应用",
  "caption": "Route 53 将域名解析到配置的公有 ALB，Internet Gateway 承载公网流量，Network ACLs 在子网边界过滤，有状态 Security Groups 限制 ALB 到应用再到数据库的访问，私有服务器经 NAT Gateway 发起出站连接。",
  "trademark": "OpenCert Academy 基于 AWS 文档绘制的原创架构图。Amazon Web Services 与 AWS 是 Amazon.com, Inc. 或其关联公司的商标。OpenCert Academy 与 Amazon Web Services 无关，亦未获其背书。",
  "nodes": [
    { "id": "r53", "role": "全局 DNS", "label": "Route 53 + IGW" },
    { "id": "pub", "role": "公有子网", "label": "NACL + ALB + NAT GW" },
    { "id": "app", "role": "私有子网", "label": "应用层（SG 仅放行 ALB）" },
    { "id": "db", "role": "隔离子网", "label": "数据库层（仅 5432 端口）" }
  ],
  "edges": [
    { "from": "r53", "to": "pub", "label": "HTTPS 443" },
    { "from": "pub", "to": "app", "label": "SG 到 SG 8080" },
    { "from": "app", "to": "db", "label": "SG 到 SG 5432" }
  ],
  "steps": [
    {
      "label": "1. 通过健康检查故障转移解析 portal.example.com（Route 53 + IGW）",
      "note": "Route 53 返回配置的 ALB DNS 记录。主记录健康检查失败时，故障转移路由可返回备用记录。客户端经 Internet Gateway (IGW) 连接公有 ALB。",
      "activeNodes": ["r53"],
      "states": { "r53": "健康检查 = 正常" },
      "badge": "公有子网路由表将 0.0.0.0/0 指向 IGW"
    },
    {
      "label": "2. 在子网边缘显式拒绝恶意网段（Network ACL）",
      "note": "由于 Security Groups 仅支持 Allow 规则，请在托管 ALB 与 NAT Gateway 的公有子网上于规则 100（Allow all）之前添加无状态 Network ACL 规则 90（Deny 203.0.113.0/24）。",
      "activeNodes": ["r53", "pub"],
      "activeEdge": "r53->pub",
      "states": { "pub": "规则 90 阻断攻击者" },
      "badge": "NACL 无状态、子网级、按编号排序且支持显式 Deny"
    },
    {
      "label": "3. 串联有状态 Security Groups 并经 NAT Gateway 下载补丁",
      "note": "私有应用子网无直连 IGW 路由，其 0.0.0.0/0 指向 NAT Gateway 以便发起出站连接下载系统补丁。sg-web 仅允许来自 sg-alb 的入站 8080 端口。",
      "activeNodes": ["pub", "app"],
      "activeEdge": "pub->app",
      "states": { "app": "仅经 NAT GW 出站" },
      "badge": "Security Groups 有状态（返回流量自动放行）"
    },
    {
      "label": "4. 将数据库隔离在无互联网路由的私有子网中",
      "note": "数据库子网没有任何互联网路由；sg-db 仅接受来自 sg-web 的 5432 端口流量。若私有子网需访问 S3/DynamoDB 而不想经过公网，请使用 VPC Endpoints。",
      "activeNodes": ["app", "db"],
      "activeEdge": "app->db",
      "states": { "db": "零互联网路由" },
      "badge": "纵深防御：私有路由 + 串联 Security Groups"
    }
  ]
}
```

## Security Groups 对比 Network ACLs（CLF-C02 必考表）

| 特性 | Security Group | Network ACL (NACL) |
|---|---|---|
| **附加对象** | **实例 / ENI** | **子网** |
| **状态属性** | **有状态**（返回流量自动允许） | **无状态**（必须显式放行返回临时端口） |
| **规则类型** | **仅 Allow 规则**（不能显式 Deny IP） | **Allow 与 Deny 规则** |
| **评估顺序** | **同时评估所有规则** | 按**规则编号升序**评估（首条匹配生效） |
| **默认行为** | 新建 SG 默认拒绝所有入站、允许所有出站 | 默认 NACL 允许所有入站与出站 |

## 跨 VPC、DNS 与边缘网络服务

| 服务 | 范围 / 层级 | 核心职责 |
|---|---|---|
| **VPC Peering** | 两个 VPC 间的私有 1 对 1 连接 | 低延迟私有路由（**非传递性**：A-B 与 B-C 不互通 A-C） |
| **AWS Transit Gateway** | 区域级中心网络枢纽 | 连接数十上百个 VPC 及本地 VPN/Direct Connect，避免网状蔓延 |
| **VPC Endpoints / AWS PrivateLink** | AWS 骨干网私有连接 | 无需 IGW 或 NAT Gateway 私密访问 S3、DynamoDB 或伙伴服务 |
| **Amazon Route 53** | 全局 DNS 与域名注册商 | 域名注册、DNS 路由（简单、加权、延迟、故障转移、地理位置）与**健康检查** |
| **Amazon CloudFront** | HTTP/HTTPS CDN 边缘缓存 | 在靠近全球用户的 Edge Locations 缓存 Web/媒体内容 |
| **AWS Global Accelerator** | 网络层（TCP/UDP）配 **2 个静态任播 IP** | 为非 HTTP 或固定 IP 负载经 AWS 骨干网提供快速确定性路由与故障转移 |

使用一条受限的只读命令确认 VPC 身份与主 CIDR：

```bash
aws ec2 describe-vpcs \
  --vpc-ids vpc-0123456789abcdef0 \
  --query 'Vpcs[0].{Id:VpcId,Cidr:CidrBlock,State:State}' \
  --region eu-west-1 \
  --output json
```

```json
{
  "Id": "vpc-0123456789abcdef0",
  "Cidr": "10.30.0.0/16",
  "State": "available"
}
```

## 修改规则前先诊断完整路径

上述 CLI 示例是刻意收窄的清单读取，仅确认 `eu-west-1` 中单个 VPC 的 ID、主 CIDR 与 `available` 状态，并不展示子网、路由表、安全组或 DNS 解析是否正常。门户超时时，请沿调用方到数据库逐层收集证据：先核实 `portal.example.com` DNS 解析与 Route 53 健康检查，再查负载均衡器子网的路由表（公有子网需指向 IGW，私有应用子网经 NAT Gateway 出站，数据库子网不应有公网路由），最后检查源/目的 IP、端口及协议五元组。

请记住：Security Groups 有状态，放行入站后自动允许回包；Network ACL 无状态，必须同时放行去程和回程端口。排查时切勿以 `0.0.0.0/0` 临时开放数据库作为捷径。每次仅做一项获批变更并从同一源地址复测；记录变更前快照、子网与 AZ、路由表 ID、安全组 ID 和 NACL 规则编号，修复首个路径后再复核第二个可用区子网以确保完整覆盖。

:::predict 先预测再查看：安全工程师需要在整个公有子网上**显式阻断**来自单一恶意 CIDR（`203.0.113.0/24`）的所有入站数据包。应该把 Deny 规则加在 **Security Group** 还是 **Network ACL** 中？
**Network ACL。** **Security Groups 仅支持 Allow 规则**，无法创建显式 Deny；**Network ACLs** 在子网边界按编号升序评估 Allow 与 Deny 规则。
:::

:::warning VPC 与边缘网络考试陷阱
- **误以为 NAT Gateway 允许互联网主动连入私有实例**：NAT Gateway 仅允许**出站发起**的连接。
- **在自定义 Network ACL 上遗漏返回流量规则**：NACL 为**无状态**，入站与出站返回规则必须成对匹配。
- **混淆 CloudFront 与 Global Accelerator**：**CloudFront** 在边缘缓存 HTTP 内容；**Global Accelerator** 提供**两个静态 IP 地址**并在 AWS 全球网络上路由 TCP/UDP 流量。
:::

:::exam-lens CLF-C02 第 3 域（clf-3.5）检查点
- 熟记 VPC 基础组件：**VPC**（1 个 Region）、**Subnet**（1 个 AZ）、**Internet Gateway**（公有子网双向公网）、**NAT Gateway**（私有子网仅出站）和 **VPC Endpoint**（私密访问 AWS 服务）。
- 精通 **Security Groups**（实例级、**有状态**、**仅 Allow**）对比 **Network ACLs**（子网级、**无状态**、编号 **Allow + Deny**）。
- 区分 **VPC Peering**（非传递 1:1）与 **Transit Gateway**（中心枢纽），以及 **Route 53**（DNS + 健康检查）、**CloudFront**（CDN 缓存）和 **Global Accelerator**（AWS 网络上的静态 IP）。
:::
