---
id: cc-l-4.2
exam: isc2-cc
exam_version: "exam outline effective 2026-09-01"
objective_ids: [cc-4.2]
lang: zh-hans
title: "网络安全架构：分段、DMZ、VLAN、零信任与安全远程访问"
summary: "如何设计能够限制破坏范围的网络：使用子网和 VLAN 进行分段、为公共服务部署 DMZ、微隔离、网络访问控制、零信任原则、安全远程访问，以及 IoT 和 OT 设备的安置策略。"
origin: ai-draft
sources:
  - url: https://csrc.nist.gov/glossary/term/demilitarized_zone
    title: "Demilitarized zone (NIST CSRC glossary)"
    checked: 2026-12-23
    expect: ["demilitarized zone"]
  - url: https://csrc.nist.gov/pubs/sp/800/207/final
    title: "SP 800-207, Zero Trust Architecture (NIST)"
    checked: 2026-12-23
    expect: ["zero trust"]
  - url: https://csrc.nist.gov/pubs/sp/800/41/r1/final
    title: "SP 800-41 Rev. 1, Guidelines on Firewalls and Firewall Policy (NIST)"
    checked: 2026-12-23
    expect: ["firewall"]
review:
  expert: { by: "", date: "" }
  second: { by: "", date: "" }
status: draft
---

:::brief 扁平办公网使恶意软件触及财务VLAN
一所大学运行着一个大型扁平网络。学生笔记本电脑、教职工 PC、实验室仪器、楼宇摄像头、薪资服务器以及公共网站全部共用同一个地址段。当一名学生的笔记本电脑感染蠕虫后，该蠕虫在一小时内就波及了薪资服务器和两台实验室仪器。事后复盘指出，正是网络设计将一次小规模感染演变成了重大事件。网络安全架构师受命重新设计网络，确保一台受攻陷的设备无法触及整个网络。
:::

## 设计分段、DMZ、VLAN、零信任与远程访问

### 为什么架构设计至关重要

**扁平网络（flat network）**允许任何设备与任何其他设备通信。一旦其中一台设备遭到攻陷，攻击者便可以自由移动，这被称为**横向移动（lateral movement）**。安全架构通过**网络分段（segmentation）**以及区域之间的受控路径来限制每台设备的可达范围。这在网络层面践行了纵深防御和最小权限原则。

### 网络分段

**网络分段**将网络划分为多个更小的区域，并在区域之间实施控制：

- **子网（Subnets）**拆分 IP 地址范围，由路由器或防火墙控制子网间的流量。
- **VLAN（虚拟局域网）**在相同的物理交换机上从逻辑层面（第 2 层）隔离流量。每个 VLAN 构成独立的广播域。跨 VLAN 的流量需要经过路由器或防火墙并接受规则检查。
- **物理隔离（air gap）**使关键网络完全断开外部连接。这种方式较为少见，但在部分工业控制和涉密系统中仍有采用。

典型分区包括：用户区、服务器区、管理区、访客区、IoT 区、支付系统区、开发环境和生产环境。每个区域都根据自身业务需求配置相应规则。

### DMZ

**非军事区（DMZ）**，又称**屏蔽子网（screened subnet）**，是位于互联网与内部网络之间的网段。它专门承载**面向公众的服务**，例如 Web 服务器、邮件中继和 DNS 服务器。防火墙通常允许：

- 互联网到 DMZ：仅开放必要端口（例如指向 Web 服务器的 443 端口）。
- DMZ 到内部网络：极其有限，仅允许特定连接（例如 Web 服务器访问某个数据库端口）。
- 互联网到内部网络：禁止任何直接连接。

即使 DMZ 中的服务器遭到攻陷，攻击者仍然处于内部网络之外。

### 微隔离

**微隔离（Micro-segmentation）**实施极其细粒度的访问规则，可精确到单个工作负载或应用程序，在数据中心和云环境中常借助软件定义网络（SDN）或主机防火墙实现。即使两台服务器位于同一子网，除非规则明确允许，否则依然会被禁止互相通信。

### 网络访问控制

**网络访问控制（NAC）**在设备接入网络之前对其进行检查。借助 **802.1X** 等标准，它可以对用户或设备进行身份认证，检查设备健康状态（是否已打补丁、是否运行防病毒软件），然后将设备分配至正确的 VLAN，若未通过检查则放入隔离 VLAN。

### 零信任

**零信任（Zero trust）**假定不存在基于网络位置的隐式信任。NIST SP 800-207 将零信任架构描述为将防御重心从静态网络边界转移至用户、资产和资源。其核心理念包括：

- 每次访问请求都必须基于身份、设备健康状况和上下文进行认证与授权。
- 按照最小权限原则，逐会话、逐资源授予访问权限。
- 假定网络本身不可信，因此流量需全程加密并接受监控。
- 由**策略决策点（policy decision point）**做出判断，并由**策略执行点（policy enforcement point）**执行放行或阻断。

零信任并不会取代网络分段，而是在分段的基础上为每一次访问增加基于身份的校验。

### 安全远程访问

居家办公或出差的员工需要访问内部资源，常用方案包括：

- 配合 MFA 的 **VPN**：在公网上建立通往内部网络的加密隧道。这是传统方案，但往往会赋予较宽泛的网络访问权限。
- **零信任网络访问（ZTNA）**：在校验身份与设备状态后，仅授予对特定应用程序的访问权限，而不会将设备直接接入内部网络。
- **跳板机 / 堡垒机（Jump servers / bastion hosts）**：经过加固的专用服务器，管理员必须通过它才能访问管理接口，且所有操作均会记录日志。
- 使用**远程桌面网关**，而不是将 RDP 直接暴露在互联网上。

### IoT 与 OT 设备

**物联网（IoT）**设备（摄像头、传感器、智能电视）和**运营技术（OT）**系统（例如楼宇自控和实验室仪器）通常无法运行防病毒软件、默认配置较弱且极少获得更新。应将其放入**专用网段**并施加严格规则，修改默认凭据并持续监控。

### 嵌入式与云网络

同样的架构理念也适用于云环境：虚拟网络、子网、安全组和私有终结点。由于规则可以通过代码定义，云架构往往更容易实现精细分段。

### 架构文档化

网络拓扑图和数据流向图必须保持最新状态，以便响应人员在事件发生时清楚掌握各区域之间的连通关系。

```oca-walkthrough
{
  "id": "cc-l-4-2-segmentation-zones",
  "mode": "flow",
  "platform": "网络安全架构",
  "title": "从互联网到数据层的分区分段",
  "caption": "分层网络区域限制爆炸半径，并在每个边界强制执行明确检查。",
  "trademark": "依据 ISC2 Certified in Cybersecurity (CC) 考试大纲绘制的示意图。ISC2 与 Certified in Cybersecurity 为 ISC2, Inc. 的商标。OpenCert Academy 与 ISC2 无关联。",
  "nodes": [
    {
      "id": "inet",
      "label": "不可信互联网",
      "sub": "外部调用方"
    },
    {
      "id": "dmz",
      "label": "DMZ / 隔离网段",
      "sub": "公开Web代理"
    },
    {
      "id": "app",
      "label": "内部应用区域",
      "sub": "分段VLAN"
    },
    {
      "id": "data",
      "label": "受限数据层",
      "sub": "无直接外网"
    }
  ],
  "steps": [
    {
      "label": "1. 外部请求到达",
      "note": "不可信流量仅能通过经批准的边界防御进入。",
      "activeNodes": [
        "inet"
      ]
    },
    {
      "label": "2. 在DMZ终结",
      "note": "对外服务器位于DMZ，即使失陷也不能直接进入内部LAN。",
      "activeNodes": [
        "dmz"
      ]
    },
    {
      "label": "3. 转发至应用区域",
      "note": "仅明确允许的协议可以进入内部应用VLAN。",
      "activeNodes": [
        "app"
      ]
    },
    {
      "label": "4. 查询受限数据",
      "note": "数据层只接受来自受授权应用身份的连接。",
      "activeNodes": [
        "data"
      ]
    }
  ]
}
```

## 在网络区域之间执行明确的信任边界

The architect's new design:

```text
Internet
  |
Edge firewall (deny by default)
  |-- DMZ: public website, mail relay       (443/25 in; web -> DB 5432 only)
  |
Core firewall between internal zones
  |-- VLAN 10 Staff PCs          -> servers on app ports only
  |-- VLAN 20 Student devices    -> internet only; library portal 443
  |-- VLAN 30 Servers (payroll)  <- from staff app subnet and admin jump host
  |-- VLAN 40 Lab instruments    <- from lab PCs only; no internet
  |-- VLAN 50 Cameras/IoT        -> video recorder only
  |-- VLAN 60 Management         <- admin jump host with MFA only
  |-- VLAN 99 Quarantine (NAC)   -> remediation server only
Remote access: ZTNA for staff apps; VPN + MFA for admins via jump host
NAC: 802.1X for staff and student Wi-Fi; unknown devices to quarantine
```

### 重演蠕虫传播场景

在新架构下，受感染的学生笔记本电脑位于 VLAN 20。它可以访问互联网和图书馆门户，但核心防火墙阻止了它访问服务器 VLAN 和实验室 VLAN。蠕虫被限制在单一区域内，同时 IDS 针对防火墙处的扫描尝试发出了告警。

### 分阶段上线

团队利用每个周末的变更窗口逐个区域迁移，首先从最容易隔离的摄像头和实验室仪器入手。防火墙规则先以"监控"模式记录日志，确认业务所需的数据流后再正式启用阻断。

### 逐条验证边界规则

将分段原则应用于现代混合工作负载，包括容器、API 网关和托管式 AI 推理端点。明确规定入口和出口流量，避免被攻陷的 Web 前端任意连接内部数据库或管理接口。远程管理必须使用经过身份验证和加密的通道；在允许访问敏感企业网段前，还要核验设备状态。用简明架构图记录网段之间预期的数据流；主要应用变更引入外部依赖或共享集成路径后，应重新审查。

批准规则前，网络工程师应记录源区域、目标、协议和端口、业务责任人及理由。“员工应用子网到薪资数据库的 TCP 5432”可以审查；“任何内部网络到任何服务器”则不能。默认策略仍应为拒绝，例外规则必须关联变更单，并设定到期日或复查日期。在变更窗口内，从每个受影响区域测试一个代表性获准流量和一个禁止流量。确认应用仍正常、防火墙记录了预期决策，并且被拒绝的流量没有通过第二个接口走另一条路径。只有在平台支持且风险允许时，才先进入监控模式；随后执行获批规则并再次检查日志。NIST 防火墙指南强调策略定义、测试、部署和持续管理。零信任还会在允许访问前检查身份与设备；内部地址本身并不代表可信。

:::predict 零信任架构为何仍要验证来自公司内网的请求？
零信任假定任何网络位置都不天然可信，每次请求都要评估身份、设备状态和最小权限。
:::

:::warning 避免仅因流量来自LAN内部就予以信任
- **采用扁平网络**，使每台设备都能访问其他所有设备。
- **划分了 VLAN 却未在 VLAN 之间设置过滤。**真正的隔离需要配合防火墙或 ACL 规则。
- **允许 DMZ 对内部网络拥有宽泛访问权限。**
- **认为零信任只是单一产品。**它是一套架构理念与原则体系。
- **将仍使用默认密码的 IoT 设备接入办公网络。**
:::

:::exam-lens 将公开与内部资产放入正确的网络区域
- 说明如何使用子网、VLAN 和物理隔离实现网络分段。
- 描述 DMZ 的用途与流量控制规则。
- 描述微隔离、NAC 和零信任的概念。
- 选择合适的安全远程访问方式：VPN、ZTNA、跳板机。
- 将 IoT 和 OT 设备安置在受保护的独立网段中。

核心要点:

- 网络分段在系统遭攻陷后能够限制横向移动。
- VLAN 和子网划分区域，防火墙控制区域间的通信流量。
- DMZ 位于互联网和内网之间，专门承载面向公众的服务。
- 零信任针对每次访问校验身份和设备状态，而不依赖网络位置。
- 隔离 IoT 和 OT 设备，并使用 VPN、ZTNA 或跳板机实现安全远程访问。
:::
