---
id: cissp-l-4.1
exam: isc2-cissp
exam_version: Exam outline effective 2024-04-15
objective_ids:
- cissp-4.1
lang: zh-hans
title: 网络架构中的安全设计原则
summary: OSI 与 TCP/IP 模型、IPv4 与 IPv6、安全协议、分段与微分段、SDN 与 SD-WAN、无线与蜂窝网络、CDN 以及融合协议，并应用于一次真实的网络重新设计。
origin: ai-draft
sources:
- url: https://csrc.nist.gov/pubs/sp/800/215/final
  title: SP 800-215, Guide to a Secure Enterprise Network Landscape (NIST)
  checked: 2026-11-25
  expect:
  - enterprise network
- url: https://csrc.nist.gov/glossary/term/software_defined_networking
  title: Software-defined networking (NIST CSRC glossary)
  checked: 2026-11-25
  expect:
  - software
- url: https://csrc.nist.gov/pubs/sp/800/153/final
  title: SP 800-153, Guidelines for Securing Wireless Local Area Networks (NIST)
  checked: 2026-11-25
  expect:
  - wireless
- url: https://datatracker.ietf.org/doc/html/rfc8200
  title: RFC 8200, Internet Protocol, Version 6 (IPv6) Specification (IETF)
  checked: 2026-11-25
  expect:
  - ipv6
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
一家制造企业运行着一个扁平网络。办公室电脑、网络摄像头、楼宇控制设备、工厂 PLC 和 ERP 数据库全部共享同一个 VLAN 和同一个地址段。一名承包商在会议室连接了一台感染病毒的笔记本电脑，不到一小时，蠕虫就已扩散到每一台 Windows 主机，包括生产线上的 HMI 工作站。工厂停工两天。董事会批准了网络重新设计，并下达了一项指令：“确保一台受感染的设备再也无法触及所有系统。”安全架构师必须设计一套按信任程度和用途隔离流量的架构，使用安全协议，并兼顾无线网络、云端和远程站点。
:::

## 核心知识

### 网络模型

**OSI 模型**有七层：物理层、数据链路层、网络层、传输层、会话层、表示层和应用层。**TCP/IP 模型**有四层：链路层、网际层、传输层和应用层。安全人员使用这些模型来确定协议、攻击和控制措施分别位于哪一层：

| 层次（OSI） | 示例 | 典型攻击 | 典型控制措施 |
|---|---|---|---|
| 1 物理层 | 线缆、无线电 | 窃听、干扰 | 物理防护、光纤 |
| 2 数据链路层 | 以太网、Wi-Fi、ARP | ARP 欺骗、MAC 泛洪 | 端口安全、802.1X、动态 ARP 检测 |
| 3 网络层 | IP、ICMP、路由 | IP 欺骗、路由劫持 | 过滤、uRPF、IPsec |
| 4 传输层 | TCP、UDP | SYN 泛洪、端口扫描 | 有状态防火墙、SYN cookies |
| 5 至 7 层 | TLS、HTTP、DNS、SQL | 注入、会话劫持 | WAF、安全编码、TLS |

### IPv4 与 IPv6

IPv4 使用 32 位地址，包括私有地址段（10.0.0.0/8、172.16.0.0/12、192.168.0.0/16）并依赖 NAT。IPv6 使用 128 位地址（RFC 8200），地址空间极其庞大，以邻居发现协议取代 ARP，并在设计时就考虑了对 IPsec 的支持。IPv6 的安全风险主要来自运维层面：默认启用但无人监控的 IPv6 主机、把 IPv6 封装在 IPv4 中以绕过过滤器的过渡隧道，以及恶意的路由器通告。规则很简单：要么有计划地管理 IPv6，要么在不使用的地方将其禁用，但绝不能置之不理。

### 安全协议

以受保护的协议替代明文协议：用 SSH 替代 Telnet，用 SFTP 或 FTPS 替代 FTP，用 HTTPS 替代 HTTP，用 SNMPv3 替代 SNMPv1 和 v2c，用 LDAPS 或带 StartTLS 的 LDAP 替代普通 LDAP，并用 DNSSEC 保障普通 DNS 的完整性；在政策允许的情况下，还可使用加密的 DNS 传输方式。**IPsec** 在网络层保护流量，**TLS** 则在传输层和应用层提供保护。

### 分段

分段可以限制攻击者或蠕虫的横向移动范围。

| 技术 | 实现方式 | 强度 | 典型用途 |
|---|---|---|---|
| 物理分段 | 独立的交换机和线缆 | 强；成本高 | 高安全要求或 OT 网络 |
| 逻辑分段 | VLAN、VRF，以及子网之间设置防火墙 | 灵活；依赖过滤规则是否正确 | 企业各区域 |
| 微分段 | 按工作负载设置策略，通常在主机或虚拟化管理程序中实现 | 粒度细；限制东西向移动 | 数据中心、云 |
| 空气隔离 | 完全不连接任何网络 | 最强；运维负担重 | 极其关键的系统 |

**区域**模型按信任程度和功能对系统进行分组，例如用户、服务器、管理、访客、IoT 和 OT。区域之间的流量需经过设有明确规则的执行点。零信任理念则进一步推进这一思路：不因网络位置而隐式信任任何对象。

### 融合协议

许多原本使用独立网络的服务，现在都通过 IP 运行，包括存储（iSCSI、FCoE）、语音和视频（VoIP）、楼宇控制以及工业协议。融合可以节省成本，但会使关键流量与普通流量并存。应为融合流量设置独立的网段、服务质量保障，以及能够理解这些协议的监控手段。

### 软件定义网络与 SD-WAN

**SDN** 将控制平面与数据平面分离。中央控制器决定流量如何转发，并通过 API 对交换机进行编程。其优点是策略集中管理、变更迅速。主要风险在于集中化：谁控制了控制器，谁就控制了整个网络。应通过强身份认证、独立的管理网络、API 安全和变更控制来保护它。

**SD-WAN** 在中央策略下，将流量引导至多条广域网链路，例如宽带、MPLS 和 LTE。它常与云端交付的安全服务结合，形成 **SASE** 模型。云端的**虚拟私有云**则通过子网、路由表和安全组应用相同的分段理念。

### 无线、蜂窝网络与内容分发

Wi-Fi 应使用 WPA3，或至少使用带企业认证的 WPA2（即采用 EAP 的 802.1X），为访客和 IoT 设备分别设置独立的 SSID 和网段，并监控流氓接入点，相关要求见 NIST SP 800-153。其他无线技术，例如蓝牙、Zigbee、卫星链路以及专用 4G 或 5G 网络，都需要各自的风险评估。**内容分发网络**将内容缓存在靠近用户的位置，并在大规模 DDoS 攻击到达源站之前将其吸收。

## 实践运作方式

### 制造企业的重新设计

```text
区域            内容                             允许访问
USER            办公室电脑、打印机               SERVER（应用端口），通过代理访问 INTERNET
SERVER          ERP、文件服务器、邮件服务器      DB（仅限数据库端口）
DB              ERP 数据库                       除备份外，不允许任何出站流量
MGMT            跳板机、监控系统                 在管理端口上访问所有区域
OT              PLC、HMI、历史数据库             仅允许访问 OT-DMZ
OT-DMZ          历史数据库副本、补丁中继         SERVER（报表），OT（补丁，按计划执行）
IOT             摄像头、楼宇控制设备             仅允许访问其控制器
GUEST           访客 Wi-Fi                       仅允许访问 INTERNET
```

每个区域都对应一个 VLAN 和一个子网。防火墙在区域之间执行规则，默认拒绝。OT 区域绝不直接与办公网络通信。数据中心内的服务器工作负载采用微分段，使一台被攻陷的服务器无法扫描其相邻服务器。

### 需要检查的结果

- 位于 USER 区域的测试笔记本电脑无法访问任何 OT 地址。
- 管理协议（SSH、SNMPv3）只能从 MGMT 区域访问。
- IPv6 要么使用相同的规则进行完整管理，要么在不使用它的网段上被禁用。

:::predict 证据：一台承包商笔记本电脑接入了共享 VLAN，而工厂 HMI 可从该网络访问。哪项设计变更最能防止问题重演？
将承包商设备放入受限网段，并移除该网段到工厂 HMI 的路由。仅允许经受控 OT 边界传输有文档记录的流量，然后实施并测试等效的 IPv6 策略，或在未使用 IPv6 时将其关闭。从承包商、用户、管理和无线区域验证可达性；仅有 VLAN 标签并不能证明已隔离。请工厂负责人确认获准的维护路径仍可正常工作，同时承包商网络与生产设备保持隔离。
:::
```oca-lab
{
  "id": "cissp-4-1-network-zones-v1",
  "type": "branch",
  "title": "评审网络边界",
  "start": "contractor",
  "nodes": {
    "contractor": {
      "prompt": "承包商笔记本电脑需要联网参加会议，同时必须保护工厂 HMI 网络。它应接入哪里？",
      "choices": [
        {
          "label": "为方便起见，将它接入办公和工厂共用的 VLAN。",
          "verdict": "avoid",
          "outcome": "笔记本电脑因此能够访问关键系统，超出实际需要。",
          "explain": "共享网段会消除重新设计所需的边界。"
        },
        {
          "label": "将它放入受限访客网段，只允许访问互联网。",
          "verdict": "best",
          "outcome": "笔记本电脑可以联网工作，同时没有通往工厂系统的路由。",
          "explain": "访问权限应符合设备有限的信任级别和业务需要。",
          "next": "ipv6"
        }
      ]
    },
    "ipv6": {
      "prompt": "IPv4 防火墙会阻止用户流量进入 OT，但 IPv6 已启用且没有经过评审的规则。团队应如何处理？",
      "choices": [
        {
          "label": "实施并测试等效的 IPv6 策略，或在未使用 IPv6 时将其关闭。",
          "verdict": "best",
          "outcome": "该边界对已启用的流量具有明确且可验证的策略。",
          "explain": "通过受管控的覆盖措施弥补缺口，不依赖未经验证的假设。"
        },
        {
          "label": "假设 IPv4 规则也会自动应用于 IPv6。",
          "verdict": "avoid",
          "outcome": "团队会让一条未经验证的路径处于策略评审范围之外。",
          "explain": "每种地址族都需要经过审慎设计和测试的控制覆盖。"
        }
      ]
    }
  }
}
```

:::warning 常见误区
- **只分段不过滤。** 如果各 VLAN 之间的路由是开放的，仅有 VLAN 无法阻止流量。
- **忽视东西向流量。** 蠕虫大多在网络内部扩散，微分段正是针对这一点。
- **放任 IPv6 不管。** 默认启用的 IPv6 和隧道可能绕过 IPv4 的控制措施。
- **把 SDN 控制器放在用户网络中。** 它是高价值目标，需要受到保护的独立区域。
- **把 IoT 和 OT 与办公系统混在一起。** 薄弱的设备会成为入口，应予以隔离。
- **保留明文管理协议。** Telnet 和 SNMPv1 会暴露凭据。
:::

:::exam-lens 考试重点
- 将协议、攻击和控制措施对应到 OSI 与 TCP/IP 各层。
- 解释 IPv6 的安全注意事项。
- 为明文协议选择安全的替代方案。
- 比较物理分段、逻辑分段、微分段和空气隔离。
- 描述 SDN、SD-WAN、无线网络和 CDN 的安全注意事项。
:::

## 总结

- OSI 与 TCP/IP 模型有助于确定攻击和控制措施的位置。
- IPv6 必须有计划地管理；无人监控的 IPv6 会绕过控制措施。
- 使用 SSH、SFTP、HTTPS、SNMPv3、LDAPS、IPsec、TLS 和 DNSSEC 替代明文协议。
- 按信任程度和功能进行分段；微分段可以阻止东西向扩散。
- 保护 SDN 控制器，并隔离融合流量、IoT 和 OT 流量。
- 使用 WPA3 或企业级 WPA2 保护 Wi-Fi，并利用 CDN 吸收 DDoS 攻击。
