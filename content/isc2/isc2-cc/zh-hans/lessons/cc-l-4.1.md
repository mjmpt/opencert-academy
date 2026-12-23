---
id: cc-l-4.1
exam: isc2-cc
exam_version: "exam outline effective 2026-09-01"
objective_ids: [cc-4.1]
lang: zh-hans
title: "安全视角下的网络基础：模型、寻址、端口与协议"
summary: "安全从业人员必备的网络知识：OSI 和 TCP/IP 模型、IPv4 和 IPv6 寻址、常见端口及其安全替代方案、Wi-Fi 安全，以及防火墙和 VPN 的作用。"
origin: ai-draft
sources:
  - url: https://csrc.nist.gov/glossary/term/firewall
    title: "Firewall (NIST CSRC glossary)"
    checked: 2026-11-24
    expect: ["firewall"]
  - url: https://csrc.nist.gov/glossary/term/virtual_private_network
    title: "Virtual private network (NIST CSRC glossary)"
    checked: 2026-11-24
    expect: ["virtual private network"]
review:
  expert: { by: "", date: "" }
  second: { by: "", date: "" }
status: draft
---

:::brief 防火墙变更工单混淆加密端口与明文端口
一家区域性互联网零售商的新任 SOC 分析师收到一条告警："Outbound TCP 23 from 10.20.4.17 to 203.0.113.50." 资深分析师提出了三个问题：该端口对应哪种协议、源地址和目的地址分别属于内部还是外部、防火墙应在哪一层拦截该流量？新分析师熟悉安全概念，但对网络知识了解不多。于是资深分析师花了一个下午的时间，系统讲解每个安全岗位都必须依赖的网络基础知识。
:::

## 关联网络模型、寻址、端口与协议

### 为什么网络知识对安全至关重要

大多数攻击都通过网络传播。要看懂告警、编写防火墙规则或理解安全事件，您必须了解数据的传输方式，包括地址、端口、协议以及它们所属的网络层级。

### OSI 模型

**OSI 模型**用七个层级描述网络通信，从物理信号一直到应用程序：

1. **物理层（Physical）**：线缆、无线电信号、连接器。
2. **数据链路层（Data link）**：局域网上的数据帧、MAC 地址、交换机、VLAN。
3. **网络层（Network）**：IP 地址和跨网络路由、路由器。
4. **传输层（Transport）**：基于 TCP 或 UDP 的端到端传输、端口号。
5. **会话层（Session）**：建立和管理应用程序之间的会话。
6. **表示层（Presentation）**：数据格式、编码、加密和压缩。
7. **应用层（Application）**：用户和应用程序使用的协议，例如 HTTP、DNS 和 SMTP。

从第 1 层往上的英文助记口诀为："Please Do Not Throw Sausage Pizza Away"。

### TCP/IP 模型

**TCP/IP 模型**是互联网实际采用的模型，包含四个层级：**网络接入层（network access / 链路层）**、**互联网层（internet / IP）**、**传输层（transport / TCP 或 UDP）**和**应用层（application）**。它大致对应 OSI 模型的第 1 至 2 层、第 3 层、第 4 层和第 5 至 7 层。

### TCP 与 UDP

- **TCP** 面向连接且可靠。它通过**三次握手（three-way handshake）**（SYN、SYN-ACK、ACK）建立连接，对数据编号并确认接收，还会重传丢失的分片。常用于网页浏览、电子邮件和文件传输。
- **UDP** 无连接且速度快，不提供交付保障。常用于 DNS 查询、流媒体、语音通信以及许多在线游戏。

### IP 寻址

- **IPv4** 地址长度为 32 位，写作四个十进制数，例如 192.168.1.10。总数约为 43 亿个，不足以分配给每台设备。
- **私有地址范围**（RFC 1918）用于组织内部网络，不会在互联网上路由：**10.0.0.0/8**、**172.16.0.0/12** 和 **192.168.0.0/16**。**网络地址转换（NAT）**在网络边界将私有地址映射为公有地址。
- **IPv6** 地址长度为 128 位，写作十六进制分段形式，例如 2001:db8::1，提供了极其庞大的地址空间。安全工具也必须支持 IPv6，否则攻击者可能将其作为监控盲区加以利用。
- **子网（Subnets）**将网络划分为更小的网段，既有利于路由管理，也有利于安全隔离。

告警中的 10.20.4.17 属于内部私有地址；203.0.113.50 属于外部地址。

### 常见端口与安全替代协议

端口在传输层标识服务。知名端口（Well-known ports）范围为 0 至 1023。

```text
Insecure / plain text            Secure alternative
FTP      20/21                   SFTP 22 (over SSH) or FTPS 990
Telnet   23                      SSH 22
HTTP     80                      HTTPS 443
SMTP     25 (server to server)   SMTP with STARTTLS 587 (submission)
POP3     110                     POP3S 995
IMAP     143                     IMAPS 993
SNMP v1/v2c 161                  SNMPv3
LDAP     389                     LDAPS 636
DNS      53                      DNS over TLS 853 / DNS over HTTPS 443
RDP      3389                    RDP behind VPN or gateway, with MFA
```

端口 23 上的 Telnet 会以明文传输包括密码在内的所有内容。工作站发起的出站 Telnet 连接非常可疑，应当展开调查。

### 防火墙

**防火墙**强制执行关于允许哪些流量在网络间通行的规则。常见类型包括：

- **包过滤防火墙（Packet-filtering）**：按 IP 地址、端口和协议（第 3 层和第 4 层）放行或阻断流量。速度快但功能简单。
- **状态检测防火墙（Stateful）**：跟踪连接状态，因此已允许连接的返回流量会自动放行。
- **应用级防火墙 / 下一代防火墙（NGFW）**：检查应用层数据（第 7 层），识别应用程序和用户，通常还包含入侵防御功能。
- **Web 应用防火墙（WAF）**：保护 Web 应用免受 SQL 注入等攻击。

良好的实践是**默认拒绝（deny by default）**：阻断所有流量，仅放行明确需要的流量。

### VPN

**虚拟专用网络（VPN）**在不可信网络（例如互联网）之上建立加密隧道。常见用途包括**远程访问**（笔记本电脑连接到办公网络）和办公室之间的**站点到站点（site-to-site）**连接。常见技术包括 **IPsec** 和基于 **TLS** 的 VPN。

### Wi-Fi 安全

- **WPA3** 是当前标准，应优先使用；在不支持 WPA3 的场景下，使用配合 AES 的 **WPA2** 尚可接受。
- **WEP** 和初代 **WPA** 已被破解，绝不能使用。
- **企业模式（Enterprise mode）**采用 802.1X 为每位用户分配独立凭据，比所有用户共用一个共享密码更安全。
- 将**访客 Wi-Fi** 与内部网络隔离开。

### 名称解析与时间同步

两个基础支撑协议对安全尤为重要。**DNS**（端口 53）将域名解析为 IP 地址，因此攻击者常滥用它来搭建钓鱼域名或进行数据外传。**NTP**（端口 123）保持各系统时钟同步，这是在事件调查期间关联分析日志的必要前提。

## 在排障过程中核验服务端口与协议

资深分析师逐步拆解这条告警：

```text
Alert: outbound TCP 23 from 10.20.4.17 -> 203.0.113.50
Layer 3: 10.20.4.17 is private (10.0.0.0/8), internal workstation
         203.0.113.50 is public, external
Layer 4: TCP port 23 = Telnet, plain text remote login
Assessment: workstations should never Telnet to the internet;
            possible malware or misuse
Actions:
  1. Check firewall logs: was it allowed? (stateful rule set)
  2. Isolate 10.20.4.17 if unexplained; ask the endpoint team
  3. Rule change: deny outbound 23 by default; allow SSH 22 only
     from the admin jump host
```

### 防火墙规则审查的发现

审查发现，由于历史原因，出站规则在多个端口上允许 "any to any" 通行。团队随即将这些规则替换为默认拒绝的出站规则，并仅列出少量允许的服务：通过代理访问 Web（80 和 443）、仅向内部解析器发送 DNS 请求，以及仅允许邮件服务器发送邮件。

### 加密管理流量

此次审查还发现有交换机通过 Telnet 和 SNMPv2c 进行管理。团队在接下来的一个月内将它们全部迁移至 SSH 和 SNMPv3。

:::predict 管理员为要求TLS的Web门户放行TCP 80而非TCP 443。HTTPS客户端会发生什么？
除非规则匹配加密服务端口和协议，否则基于TCP 443的HTTPS流量仍会被阻断。
:::

:::warning 避免为了放行单个应用而开放宽泛端口范围
- **混淆 OSI 层级**：IP 位于第 3 层，TCP/UDP 和端口位于第 4 层。
- **认为私有地址本身就是安全的。**它们只是不会在互联网上路由而已。
- **在防火墙规则和监控中遗忘 IPv6。**
- **允许使用明文协议**（如 Telnet、FTP 和 HTTP）传输敏感数据。
- **把 VPN 当作全面防护。**它只加密通信隧道，终端设备本身仍需要安全防护。
:::

:::exam-lens 在安全决策中识别常见端口与协议
- 说出 OSI 七层的名称，并将常见设备和协议对应到相应层级。
- 比较 TCP 与 UDP，并描述三次握手过程。
- 识别私有 IPv4 地址范围以及 IPv6 的基本特点。
- 将常见端口与对应协议匹配，并选择安全的替代协议。
- 描述防火墙类型、VPN 以及 Wi-Fi 安全标准。

核心要点:

- OSI 有七层，TCP/IP 有四层。
- TCP 可靠且面向连接，UDP 快速且无连接。
- 10/8、172.16/12 和 192.168/16 是私有 IPv4 地址范围。
- 优先使用 SSH、HTTPS、SFTP、LDAPS 和 SNMPv3，避免使用明文协议。
- 防火墙执行流量规则，VPN 加密通信隧道，WPA3 保障 Wi-Fi 安全。
:::
