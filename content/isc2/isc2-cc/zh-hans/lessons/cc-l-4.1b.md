---
id: cc-l-4.1b
exam: isc2-cc
exam_version: "exam outline effective 2026-09-01"
objective_ids: [cc-4.1]
lang: zh-hans
title: "网络威胁与防御：DDoS、中间人攻击、恶意软件、IDS 与 IPS"
summary: "针对网络及其主机的常见攻击（拒绝服务、中间人攻击、欺骗、恶意软件与旁路手段），以及用于检测或阻断这些攻击的防御措施：IDS、IPS、反恶意软件、过滤与监控。"
origin: ai-draft
sources:
  - url: https://csrc.nist.gov/glossary/term/intrusion_detection_system
    title: "Intrusion detection system (NIST CSRC glossary)"
    checked: 2026-11-24
    expect: ["intrusion detection system"]
  - url: https://csrc.nist.gov/glossary/term/firewall
    title: "Firewall (NIST CSRC glossary)"
    checked: 2026-11-24
    expect: ["firewall"]
review:
  expert: { by: "", date: "" }
  second: { by: "", date: "" }
status: draft
---

:::brief IDS对端口扫描和可疑外联发出告警
在"黑色星期五"当天，一家在线电子产品商店的网站变得极其缓慢，访问流量达到了平时的 40 倍，且来自数千个不同地址。同一周，一名销售代表在酒店连接了名为 "Hotel_Guest_Free" 的免费 Wi-Fi，随后发现自己的邮箱密码遭到篡改。此外，仓库一台 PC 上的终端安全工具告警称，有文件正在加密共享驱动器。安全团队必须向管理层解释每起攻击的原理，并说明哪些防御措施本可以阻止或检测到这些攻击。
:::

## 区分DDoS、MitM、恶意软件、IDS与IPS行为

### 拒绝服务

**拒绝服务（DoS）**攻击试图通过耗尽系统资源或利用漏洞使系统无法使用。**分布式拒绝服务（DDoS）**攻击则利用大量攻击源（通常是由受感染设备组成的**僵尸网络 botnet**），从而很难通过封禁单个地址来阻断。常见类型包括：

- **容量耗尽型（Volumetric）**：用海量流量淹没网络链路，例如 UDP 泛洪，或滥用开放 DNS 或 NTP 服务器的放大攻击。
- **协议型（Protocol）**：耗尽服务器或防火墙资源，例如发起大量 TCP 握手却从不完成的 **SYN 泛洪（SYN flood）**。
- **应用层型（Application layer）**：发送大量看似合法的请求，例如在电商网站上反复发起搜索，从而耗尽应用处理能力。

防御措施包括：由服务商或云平台提供的、可吸收并清洗流量的 **DDoS 防护服务**、**内容分发网络（CDN）**、速率限制、SYN cookies、冗余带宽与容量，以及与互联网服务提供商预先制定的应急响应方案。

### 中间人攻击与路径上攻击

在**中间人（MITM）**或**路径上（on-path）**攻击中，攻击者暗中潜伏在通信双方之间，窃听或篡改流量。常见例子包括：

- **邪恶双胞胎（Evil twin）** Wi-Fi：使用看似可信名称的虚假无线接入点。
- **ARP 欺骗（ARP spoofing / 中毒 poisoning）**：在局域网内，攻击者冒充另一台设备的 IP 地址，使流量经由自己转发。
- **DNS 欺骗（DNS spoofing）**：发送伪造的 DNS 响应，诱使用户访问假冒网站。
- **会话劫持（Session hijacking）**：窃取会话令牌以接管已登录的会话。

防御措施包括：带身份认证的加密协议（**TLS/HTTPS**、VPN）、证书校验、网站启用 HSTS、在可用时部署 **DNSSEC**、交换机启用防 ARP 欺骗特性，以及针对公共 Wi-Fi 的用户安全意识培训。

### 欺骗与其他攻击

- **IP 欺骗（IP spoofing）**：伪造数据包的源地址，常用于 DDoS 攻击。
- **MAC 欺骗（MAC spoofing）**：更改设备的硬件地址以绕过简单的网络访问控制。
- **重放攻击（Replay）**：截获合法流量（例如身份认证消息）并再次发送。防御手段包括时间戳、一次性随机数（nonces）和会话令牌。
- **通过网络发起的密码攻击**：暴力破解（brute force）、使用泄露密码进行的撞库（credential stuffing），以及针对大量账户尝试常见密码的密码喷洒（password spraying）。防御手段包括 MFA、账户锁定或限流，以及持续监控。

### 恶意软件

**恶意软件（Malware）**是为造成危害而设计的软件。常见类型包括：

- **病毒（Virus）**：附着在文件上，在文件被运行时传播。
- **蠕虫（Worm）**：无需用户操作即可通过网络自行传播。
- **木马（Trojan）**：伪装成有用软件，但内部包含恶意功能。
- **勒索软件（Ransomware）**：加密或窃取数据并索要赎金。
- **间谍软件（Spyware）**与**键盘记录器（keyloggers）**：暗中收集信息。
- **Rootkit**：隐藏在系统深层以维持特权访问。
- **僵尸网络代理（Botnet agent）**：使攻击者能够将设备作为集群的一部分进行远程控制。
- **无文件恶意软件（Fileless malware）**：借助系统内置工具在内存中运行，几乎不在磁盘留下文件。

防御措施包括：反恶意软件与**终端检测与响应（EDR）**、及时打补丁、最小权限、应用程序白名单、邮件与网页过滤、网络分段，以及应对勒索软件的离线备份。

### 入侵检测与防御

- **入侵检测系统（IDS）**监控网络流量或主机活动，并在发现可疑行为时**发出告警**。它属于**检测型**控制，通常部署为旁路监听流量副本。
- **入侵防御系统（IPS）**以**串联（inline）**方式部署，能够实时**阻断**恶意流量。它属于**预防型**控制，但误报可能会阻断正常业务流量。
- **基于网络的系统**（NIDS/NIPS）监控网络流量；**基于主机的系统**（HIDS/HIPS）运行在单个系统之上。
- 检测方法分为**基于特征（signature-based）**（匹配已知模式，误报率低，但会漏掉新攻击）和**基于异常或行为（anomaly- or behaviour-based）**（识别偏离基线的行为，可发现新攻击，但误报较多）。

### 监控与日志记录

防火墙、IDS/IPS、服务器和终端都会产生日志。**SIEM** 会收集并关联分析这些日志，从而将跨多个系统的模式（例如多次登录失败后紧接着来自新国家的成功登录）汇总为一条有效告警。

### 网络攻防中的 AI

攻击者利用 AI 编写更具欺骗性的钓鱼信息并自动化扫描目标；防御方则在异常检测和 EDR 中使用机器学习技术。基于 AI 的检测依然需要规则调优与人工复核。

### 旁路与物理网络攻击

有些攻击并不需要恶意软件。攻击者可以直接将小型设备插入会议室的空闲网络端口，或架设流氓 Wi-Fi 接入点。端口安全、NAC 以及定期无线扫描能够检测或阻断此类威胁。

```oca-lab
{
  "id": "cc-l-4-1b-firewall-policy",
  "type": "policy",
  "title": "边界防火墙规则评估",
  "prompt": "启用最小规则，使外部客户端能访问Web网关的HTTPS(443)，同时阻断旧版Telnet(23)和来自互联网的直接数据库访问(5432)。",
  "trademark": "依据 ISC2 Certified in Cybersecurity (CC) 考试大纲构建的浏览器模拟。ISC2 与 Certified in Cybersecurity 为 ISC2, Inc. 的商标。OpenCert Academy 与 ISC2 无关联。",
  "rules": [
    {
      "id": "allow-https-web",
      "effect": "ALLOW",
      "subject": "internet_client",
      "action": "tcp:443",
      "resource": "dmz/web-gateway",
      "enabled": true
    },
    {
      "id": "allow-telnet-legacy",
      "effect": "ALLOW",
      "subject": "internet_client",
      "action": "tcp:23",
      "resource": "dmz/web-gateway",
      "enabled": true
    },
    {
      "id": "deny-telnet-edge",
      "effect": "DENY",
      "subject": "internet_client",
      "action": "tcp:23",
      "resource": "dmz/web-gateway",
      "enabled": false
    },
    {
      "id": "deny-direct-db",
      "effect": "DENY",
      "subject": "internet_client",
      "action": "tcp:5432",
      "resource": "internal/customer-db",
      "enabled": true
    }
  ],
  "requests": [
    {
      "label": "外部客户端通过TCP 443连接Web网关",
      "subject": "internet_client",
      "action": "tcp:443",
      "resource": "dmz/web-gateway",
      "expect": "ALLOW",
      "explain": "明确允许访问DMZ Web网关的HTTPS流量。"
    },
    {
      "label": "外部客户端尝试TCP 23上的Telnet连接",
      "subject": "internet_client",
      "action": "tcp:23",
      "resource": "dmz/web-gateway",
      "expect": "DENY",
      "explain": "启用 deny-telnet-edge（或禁用 allow-telnet-legacy）以阻断明文管理访问。"
    },
    {
      "label": "外部客户端尝试TCP 5432直连数据库",
      "subject": "internet_client",
      "action": "tcp:5432",
      "resource": "internal/customer-db",
      "expect": "DENY",
      "explain": "必须继续拒绝来自互联网对内部数据库的直接访问。"
    }
  ]
}
```

## Tune detection and blocking rules at the network edge

The team's explanation to management:

```text
Black Friday slowdown: application-layer DDoS from a botnet
  Would have helped: cloud DDoS protection + CDN, rate limits on search,
                     WAF rules, prearranged plan with ISP
Hotel Wi-Fi: evil twin MITM; rep logged in to a fake webmail page
  Would have helped: always-on VPN on laptops, MFA on email, training
Warehouse PC: ransomware (trojan from a fake invoice attachment)
  Detected by: EDR (encryption behaviour), contained by isolating the PC
  Would have helped more: email attachment filtering, no admin rights,
                          segmented file shares, offline backups
Monitoring: IDS on the internet edge, IPS mode after tuning; SIEM rules
```

### 调优 IPS

网络团队先将新系统以 IDS 模式运行一个月，排查并消除误报（例如将某个备份工具误判为数据外传），之后才切换为 IPS 模式，在串联路径上阻断已知漏洞利用特征。

### 测试 DDoS 预案

团队还与 DDoS 防护服务商开展了计划内的演练，确认流量能够在数分钟内切换至清洗服务，且在线商店始终保持可访问状态。

:::predict IDS与IPS在运行上的核心区别是什么？
IDS被动监测并发出告警，IPS串联部署在流量路径上可主动阻断或丢弃恶意流量。
:::

:::warning 避免将被动检测与主动防御混淆
- **混淆 IDS 与 IPS。**IDS 负责告警，IPS 负责串联阻断。
- **认为仅靠防火墙就能阻止 DDoS。**大规模泛洪流量在到达防火墙之前就已经占满了链路带宽。
- **把所有恶意软件都统称为病毒。**需要区分蠕虫、木马、勒索软件和 Rootkit。
- **假设使用 HTTPS 的网站一定安全。**钓鱼网站同样可以拥有有效的数字证书。
- **仅依赖特征检测**，这会导致漏掉新型攻击。
:::

:::exam-lens 为各类网络攻击模式选择合适的防御机制
- 描述 DoS 与 DDoS 攻击及其防御措施。
- 描述邪恶双胞胎、ARP 欺骗和 DNS 欺骗等 MITM 攻击。
- 根据行为特征识别不同类型的恶意软件。
- 区分 IDS 与 IPS、基于网络与基于主机，以及特征检测与异常检测。

核心要点:

- DDoS 利用大量攻击源耗尽可用性，云防护和 CDN 有助于抵御。
- MITM 攻击者潜伏在通信双方之间，加密与身份认证是核心防御手段。
- 不同类型的恶意软件在传播方式和破坏行为上各有差异。
- IDS 负责检测，IPS 负责串联预防；特征检测与异常检测互为补充。
- SIEM 关联多源日志，形成有价值的告警。
:::
