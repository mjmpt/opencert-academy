---
id: sap-l-1.3
exam: sap-c03
exam_version: exam guide for SAP-C03 (no version number or date shown on the guide pages read)
objective_ids:
- sap-1.3
lang: zh-hans
title: 混合云集成：连接、身份与一致的运维
summary: VPN 快速且基于互联网，Direct Connect 私有且可预测。 Transit gateway 中心以分段路由表扩展到许多 VPC 和站点。 混合链路承载流量，但本身不赋予信任。 人员经 Identity Center 联合身份，工作负载使用角色。 每个工作负载在链路故障时都需要明确行为。
origin: ai-draft
sources:
- url: https://docs.aws.amazon.com/directconnect/latest/UserGuide/Welcome.html
  title: What is Direct Connect (AWS)
  checked: 2026-12-10
  expect:
  - direct connect
- url: https://docs.aws.amazon.com/vpn/latest/s2svpn/what-is-vpn.html
  title: AWS Site-to-Site VPN (AWS)
  checked: 2026-12-10
  expect:
  - site-to-site vpn
- url: https://docs.aws.amazon.com/outposts/latest/userguide/what-is-outposts.html
  title: What is AWS Outposts (AWS)
  checked: 2026-12-10
  expect:
  - outposts
- url: https://docs.aws.amazon.com/vpc/latest/tgw/how-transit-gateways-work.html
  title: How AWS Transit Gateway works (Amazon VPC)
  checked: 2026-12-10
  expect:
  - transit gateway
- url: https://docs.aws.amazon.com/singlesignon/latest/userguide/what-is.html
  title: What is IAM Identity Center (AWS)
  checked: 2026-12-10
  expect:
  - iam identity center
- url: https://docs.aws.amazon.com/aws-certification/latest/solutions-architect-professional-03/solutions-architect-professional-03.html
  title: AWS Certified Solutions Architect Professional (SAP-C03) exam guide (AWS)
  checked: 2026-12-10
  expect:
  - aws certified solutions architect
  - sap-c03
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
一家制造集团因工厂控制系统在互联网中断期间需要本地运行，而把它们保留在本地。财务系统已在 AWS 中运行，公司希望工厂应用能使用云分析而不搬动控制流量，共享一次登录体验，并在两端应用相同的日志和补丁纪律。您需要一种混合设计，在连接、身份和运维上做出有意选择。
:::

## 核心知识

### 混合链路的连接选择

AWS Site-to-Site VPN 通过公共互联网用 IPsec 把本地路由器连接到虚拟私有网关或 Transit Gateway。它能快速建立，适合分支站点和备份路径，吞吐量和延迟受互联网连接限制。AWS Direct Connect 从设施或托管提供商到 AWS 提供私有物理连接，以配置时间和端口费用为代价，提供更可预测的性能和带宽选项。Direct Connect 流量不走公共互联网，Direct Connect 网关可把一条连接扩展到多个 Region 的多个 VPC。许多设计以 Direct Connect 作稳定的主路径，以 VPN 作备份，或用于无法证明一条物理电路合理的站点。

路由决定混合网络增长后的行为。单个 VPC 加虚拟私有网关足以对付一个站点。Transit Gateway 增加一个中心，附加许多 VPC、VPN 连接和 Direct Connect 网关，并以路由表分段生产、开发和共享服务。本地路由器与 AWS 之间的 BGP 传播可达前缀并支持故障转移。混合链路建立前必须规划前缀设计，因为本地与 AWS 中重叠的 CIDR 范围会阻塞对等连接和中转设计，直到所有范围重新编址。考试把连接、路由和 CIDR 规划视为一个设计决策，而不是三笔独立采购。

### 两端都成立的身份

人员需要一套连贯的身份叙事。IAM Identity Center 可连接外部身份提供商，使员工用在别处使用的相同凭证和 MFA 登录 AWS，并以权限集把岗位角色映射到 AWS 账户。工作负载身份则不同：调用 AWS 的本地应用应使用经受控路径获取临时凭证的 IAM 角色，而不是把长期访问密钥复制到工厂服务器。当 Active Directory 在本地仍为权威时，AWS Managed AD 或身份联合等目录集成选项，可使组归属在 AWS 中仍有意义，无需手工复制每个账户。

信任边界需要显式设计。混合链路是网络路径，不是信任授予。安全组、网络 ACL 和路由表应只允许设计预期的流，例如工厂历史数据库复制到 S3、运维人员访问跳板机，同时拒绝工厂系统与云工作负载之间一般的东西向移动。通过 VPC 端点的私有连接使服务流量避开互联网路径，混合名称的 DNS 解析需要 Route 53 Resolver 规则，使私有托管区在两端一致解析。身份、网络分段和 DNS 是考试在混合答案中期待的三种控制，连同链路本身。

### 跨边界的一致运维

当云端可观测而本地是盲区，或反过来，混合运维就会失败。CloudTrail、Config 和 CloudWatch 覆盖 AWS 账户，本地环境则需要相应地把日志发送、时间同步和补丁报告送进同一运维视图，尽可能实现。Systems Manager 可经混合激活管理混合实例，以与 AWS 相同的定义应用补丁策略、收集清单和运行 Automation 手册。工具允许时，配置管理和基础设施即代码应同时描述两端，使站点重建走相同经评审模板，而不是依赖部落知识。

放置决策遵循延迟、弹性和数据引力。必须在 WAN 中断期间运行的控制回路留在本地，可能在 AWS Outposts 机架上：Outposts 在 AWS 管理下本地运行 AWS 服务。分析、突发计算和备份存储移到云上，因为那里的弹性有帮助。频繁变更且本地读取的数据留在本地，并复制到云以保证持久性。设计为每个工作负载记录它为何坐落于此、链路故障时发生什么，以及在两种状态下如何监控。没有链路故障行为的混合架构只是图示，不是设计。

## 实践运作方式

从 Transit Gateway 中心出发，以 Direct Connect 为主、VPN 为备份附加工厂站点。命令块创建网关和站点到站点 VPN 连接首端。

```bash
aws ec2 create-transit-gateway --description "hybrid-hub" --region us-east-1
aws ec2 create-vpn-connection \
  --type ipsec.1 \
  --customer-gateway-id cgw-0123456789abcdef0 \
  --vpn-gateway-id vgw-0123456789abcdef0 \
  --options StaticRoutesOnly=false
```

步骤 1：为本地网络和每个 AWS VPC 分配不重叠的 CIDR 范围，在任何对等连接或中转附加前记录下来。重叠范围是日后修复成本最高的混合错误。

步骤 2：经托管提供商或 Direct Connect 地点为主要工厂订购 Direct Connect，并构建始终可用的 Site-to-Site VPN 备份且启用 BGP，使路由故障转移无需手工变更。在网络账户的 Transit Gateway 上附加两者，只把本地前缀传播到正确的路由表。

步骤 3：把 IAM Identity Center 连接到企业身份提供商，并按账户映射权限集。工厂跳板机和运维人员经同一提供商带 MFA 登录。必须从本地调用 AWS 的工作负载经批准路径使用角色和短期凭证。

步骤 4：把两端日志和清单送入中心账户。配置本地域名的 Route 53 Resolver 转发，从工厂服务器和云实例测试名称解析，并在维护窗口撤下主路径，演练链路故障。

### 对比

| 选择 | 最适合 | 要记住的限制 |
| --- | --- | --- |
| Site-to-Site VPN | 建立快速、分支站点、备份路径 | 性能受互联网路径限制 |
| Direct Connect | 稳定大流量、性能可预测 | 配置时间和物理端口成本 |
| Transit Gateway 中心 | 许多 VPC 和站点且路由分段 | 路由表设计即网络策略 |
| Outposts 或本地运行 | 工作负载须在 WAN 中断期间运行 | 容量和服务子集规划 |
| Identity Center 联合 | 人员跨账户一次登录 | 权限集仍需最小权限设计 |

### 复盘示例：迁移工作负载前验证混合架构边界

工厂的要求是在 WAN 中断期间维持本地运行，因此设计时不能假设工厂的每项功能都能依赖 AWS 连接。首先盘点工厂和 VPC 的 CIDR 范围，包括预留的未来地址范围，并确认彼此不重叠。然后决定哪些流量可以跨越边界：分析数据导出和获准的应用请求可以走混合连接路径，而控制流量留在本地。若配置成本合适，可使用 Direct Connect 作为主要链路承载稳定流量；Site-to-Site VPN 可提供独立的备用路由，但必须预演路由行为，不能想当然。针对应用实际使用的域名，验证双向名称解析。联合身份验证应为人员提供统一登录入口，并分配与岗位相符的权限集；必须在离线时继续运行的本地服务，则应保留有记录的本地操作流程。最后，将网络、身份、清单和应用日志发送到约定的集中运维视图，并预演链路中断。证据应显示：工厂控制服务在本地持续可用，链路恢复后云端分析恢复运行，操作人员无需扩大访问权限作为变通办法，也能识别中断情况。

:::predict 两个工厂 CIDR 范围与规划中的 VPC 范围重叠，而且 WAN 不可用时工厂控制系统必须继续运行。架构评审首先必须解决什么问题？
在创建对等连接或传输路由前，先解决地址重叠问题，并让中断时必须运行的控制工作负载留在本地。制定不重叠的地址方案，然后测试获准的分析流量在主链路及备用链路上的路径，并在实际预演链路中断时确认本地运行不受影响。
:::

:::warning 常见误区
- 在修复 CIDR 重叠前就建混合链路，随后发现对等连接和中转附加拒绝这些范围。
- 把私有链路当作信任边界，默认允许工厂到云的宽泛流量。
- 把长期访问密钥复制到本地服务器，而不是使用临时凭证的角色。
- 只监控 AWS 端，以致站点问题的第一个迹象是云告警且无本地上下文。
- 把延迟敏感的控制工作负载放云上，却未为 WAN 中断定义行为。
:::

:::exam-lens 考试重点
- VPN 选速度和备份，Direct Connect 选稳定可预测的带宽，Transit Gateway 选规模。
- 连接任何对象前规划不重叠 CIDR 范围。
- 经 Identity Center 联合人员身份，给工作负载临时凭证的角色。
- 有意分段混合流量，并一致解析混合 DNS。
- 以共享日志、补丁和演练过的链路故障行为运维两端。
:::

## 总结

- VPN 快速且基于互联网，Direct Connect 私有且可预测。
- Transit gateway 中心以分段路由表扩展到许多 VPC 和站点。
- 混合链路承载流量，但本身不赋予信任。
- 人员经 Identity Center 联合身份，工作负载使用角色。
- 每个工作负载在链路故障时都需要明确行为。
