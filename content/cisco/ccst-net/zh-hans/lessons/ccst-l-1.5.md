---
id: ccst-l-1.5
exam: ccst-net
exam_version: objective domain PDF 'CCST Networking Objective Domain' (version and date not stated in the PDF)
objective_ids:
- ccst-1.5
lang: zh-hans
title: 应用与协议
summary: 按功能、传输协议、端口和可靠性说明 TCP、UDP、FTP、SFTP、TFTP、HTTP、HTTPS、DHCP、DNS、ICMP 和 NTP。
origin: ai-draft
sources:
- url: https://www.rfc-editor.org/rfc/rfc9293.txt
  title: Transmission Control Protocol (RFC 9293)
  checked: 2026-12-09
  expect:
  - Transmission Control Protocol
  - three-way handshake
- url: https://www.rfc-editor.org/rfc/rfc768.txt
  title: User Datagram Protocol (RFC 768)
  checked: 2026-12-09
  expect:
  - User Datagram Protocol
- url: https://www.rfc-editor.org/rfc/rfc9110.txt
  title: HTTP Semantics (RFC 9110)
  checked: 2026-12-09
  expect:
  - Hypertext Transfer Protocol
  - HTTP semantics
- url: https://www.rfc-editor.org/rfc/rfc959.txt
  title: File Transfer Protocol (RFC 959)
  checked: 2026-12-09
  expect:
  - File Transfer Protocol
  - data connection
- url: https://www.rfc-editor.org/rfc/rfc2131.txt
  title: Dynamic Host Configuration Protocol (RFC 2131)
  checked: 2026-12-09
  expect:
  - Dynamic Host Configuration Protocol
  - subnet mask
- url: https://www.rfc-editor.org/rfc/rfc1035.txt
  title: Domain Names Implementation and Specification (RFC 1035)
  checked: 2026-12-09
  expect:
  - Domain Name System
  - resource records
- url: https://www.rfc-editor.org/rfc/rfc792.txt
  title: Internet Control Message Protocol (RFC 792)
  checked: 2026-12-09
  expect:
  - Internet Control Message Protocol
  - Echo Request
- url: https://www.rfc-editor.org/rfc/rfc5905.txt
  title: Network Time Protocol Version 4 (RFC 5905)
  checked: 2026-12-09
  expect:
  - Network Time Protocol
  - synchronization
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
一位用户报障称共享驱动器可以正常使用，网页加载缓慢，打印机时钟偏差了几分钟，而且一台新笔记本电脑显示以 169.254 开头的地址。五项抱怨听起来毫无关联，直到用协议名称把它们归类：共享驱动器使用基于 TCP 的文件服务；网页使用基于 TCP 的 HTTP（加密后为 HTTPS）；时间偏差指向 NTP；169.254.0.0/16 网段的地址表明 DHCP 获取失败并回退到了本地自动编址。每种协议都有明确的职责、传输方式和常用端口。初级网络支持在很大程度上就是识别出哪种协议对应当前症状。
:::

## 核心知识

### 传输层选择：TCP 的可靠性与 UDP 的低开销

TCP 提供面向连接的可靠字节流。通信双方先完成三次握手，利用序列号保证字节流顺序，通过确认应答确认收到数据，重传丢失的报文段，并利用流量控制和拥塞控制调节发送节奏。TCP 适用于网页流量、文件传输、邮件提交、安全外壳 (SSH) 以及任何丢失字节就会破坏结果的服务。其代价是协议开销和队头阻塞等待：由于接收方应用程序要求按顺序接收字节，一个报文段丢失就可能延迟后续数据的交付。

UDP 提供无连接的数据报传输，没有握手过程、没有重传机制，也不保证顺序。它的头部很小、延迟可预测，适合 DNS 查询、DHCP、NTP、流媒体、语音和在线游戏。需要可靠性的应用若运行在 UDP 之上，必须由应用自身实现校验与重传，或者能够容忍偶尔丢包。DNS 在进行短查询时主要使用 UDP 端口 53，遇到大响应或区域传送时会切换到 TCP。DHCP 发现和请求通过 UDP 广播传输。NTP 使用 UDP 端口 123 双向交换时间戳。

一个实用的考试条件反射是将每种应用与其传输协议配对。FTP、SFTP、HTTP、HTTPS、SSH 和 SMTP 运行在 TCP 之上；DNS、DHCP、TFTP、SNMP 查询、NTP、RTP 媒体以及由 ICMP 驱动的工具则具有数据报特征，其中 ICMP 本身与 IP 并列，而不封装在 TCP 或 UDP 内。在文件传输协议中，TFTP 是需要特别记住的例外：尽管它用于传输文件，却运行在 UDP 端口 69 上，以牺牲功能为代价换取极简实现，因此常出现在设备启动引导和配置文件传输场景中。

### 文件传输与 Web 协议

FTP 是一种较早的文件传输协议，使用 TCP 端口 21 进行控制连接，并使用独立的数据连接传输文件。除非显式使用安全变体，否则 FTP 会以明文形式发送凭据和文件内容。SFTP 是另一个名字相似但完全不同的协议：它作为 SSH 的子系统运行在 TCP 端口 22 上，对凭据和数据进行加密。FTPS 则是将 FTP 封装在 TLS 中的第三种变体。考题常利用这几个几乎相同的缩写设陷阱，作答时应紧扣安全属性：普通 FTP 明文暴露数据，SFTP 在 SSH 内部加密文件传输，FTPS 使用证书为 FTP 提供 TLS 加密。

HTTP 是 Web 传输协议，定义了请求与响应的语义、GET 和 POST 等方法、状态码以及头部字段。明文 HTTP 使用 TCP 端口 80，路径上的任何设备都可能读取其内容。HTTPS 将 HTTP 封装在 TLS 中并通过 TCP 端口 443 传输，利用证书验证服务器身份并加密交互内容。浏览器弹出证书警告指向的是 HTTPS 身份验证问题，而不是 Ethernet 故障。从端口 80 重定向到端口 443 属于正常网站行为；如果在 DNS 和路由都成功之后连接失败，则可能是防火墙规则拦截了端口 443。

文件传输支持工作高度依赖协议端口。放行端口 22 但拦截端口 21 的防火墙会导致 FTP 失败而 SFTP 正常。被动模式与主动模式 FTP 的数据连接使用额外端口且方向不同，会让防火墙规则更加复杂。TFTP 不需要身份认证也不提供加密，因此它仅存的适用场景是受信任的本地设备配置下发。当存在 SFTP 或 HTTPS 托管传输方案时，技术支持规范绝不应通过明文 FTP 或 TFTP 发送生产环境凭据。

### 每个症状背后的基础设施协议

DHCP 自动为客户端分配 IP 地址、子网掩码、默认网关和 DNS 服务器地址。经典交互过程包括 Discover、Offer、Request 和 Acknowledgement，常被总结为 DORA。未获得租约的客户端可能会在 IPv4 上配置 `169.254` 链路本地地址。该地址最多只能与本地链路上的对等节点通信，这解释了为什么一台笔记本电脑看似插好了网线却无法访问本网段以外的任何资源。续租计时器通常会在租约到期前刷新租约，因此间歇性地址丢失可能是 DHCP 服务器或中继故障所致。

DNS 将名称转换为地址，并维护多种记录类型。A 记录和 AAAA 记录分别返回 IPv4 和 IPv6 地址；CNAME 记录将一个名称别名为另一个名称；MX 记录指定邮件服务器；PTR 记录支持反向解析。浏览器、操作系统和服务器都会按照各自接收到的生存时间 (TTL) 缓存查询结果。按 IP 地址 ping 成功而按名称 ping 失败，可以把问题隔离到 DNS。按名称 ping 解析出错误地址，则指向缓存、hosts 文件编辑或解析器配置错误。

ICMP 与 IP 并列传输错误通知和诊断消息。Echo Request 和 Echo Reply 支撑了 `ping`；Time Exceeded 消息帮助 `traceroute` 探测经过的每一跳；Destination Unreachable 代码用于说明网络、主机和端口不可达原因。防火墙经常限制 ICMP，因此没有响应只能作为较弱的排查证据。NTP 使用 UDP 端口 123 和名为 stratum 的分层服务器来保持时钟同步。时钟偏差会破坏证书验证、日志关联、身份认证断言以及文件时间戳。电脑时间快了几分钟就可能拒绝有效的 HTTPS 证书，因为浏览器会认为该证书尚未生效或已经过期。

## 实践运作方式

在一台 Windows 笔记本电脑上，可以分别测试名称解析、回显流量和地址分配情况。测试结果会将 DNS、ICMP 处理和 DHCP 状态清晰区分开。

```
Windows 检查
ipconfig /all
ping -n 4 192.168.20.1
ping -n 4 printer.local
nslookup fileserver
w32tm /query /status
```

ping 网关用于测试本地 IP 可达性；ping `printer.local` 用于测试名称解析及解析出的地址。`nslookup` 直接向 DNS 服务器发起查询并显示作答的服务器，从而把解析器缓存问题与服务器数据问题区分开。`ipconfig /all` 显示 DHCP 是否提供了地址、网关和 DNS 服务器，还是网卡回退到了 `169.254`。时钟查询显示时间同步状态，这在 HTTPS 证书看似无效时非常关键。一份工单、四种协议、四个明确结论。

| 服务 | 传输层 | 常用端口 | 核心职责 |
| --- | --- | --- | --- |
| HTTP | TCP | 80 | 明文网页传输 |
| HTTPS | TCP 配合 TLS | 443 | 加密网页传输 |
| FTP | TCP | 21 控制端口 | 早期文件传输 |
| SFTP | TCP SSH | 22 | 加密文件传输 |
| TFTP | UDP | 69 | 简单本地文件传输 |
| DHCP | UDP | 67 和 68 | 自动地址分配 |
| DNS | 主要 UDP，必要时 TCP | 53 | 域名解析 |
| ICMP | 与 IP 并列 | 无端口 | 错误报告与回显诊断 |
| NTP | UDP | 123 | 时钟同步 |

### 工单分析示例：将每种症状对应到相关服务

169.254 地址是最明显的线索，表明笔记本电脑没有获得正常的 DHCP 配置。因此应先检查链路状态和租约详情，而不是尝试修复打印机或网页浏览器。共享驱动器和网页使用基于 TCP 的应用协议，但性能问题可能各有原因；网页缓慢本身不能证明 TCP 已损坏。打印机时钟不准，说明应检查 NTP 配置或可达性，并将其时间与已配置的时间源进行比较。在检查用户权限之前，先确认共享驱动器名称能够解析，且文件服务端点可达。访问网页时，应区分 DNS 查询和连接 HTTPS 服务。记录每项检查对应的协议和预期服务。协议名称可以缩小故障范围，但技术人员仍需在该边界获得实际测试结果。这个流程可以避免把无关症状混成含糊的“网络”事件，并为下一支持团队留下可复现的记录。

:::predict 一台新笔记本电脑使用 169.254 地址，打印机时钟不准，用户还报告网页缓慢；应先调查哪个症状，为什么？
先检查笔记本电脑的 DHCP 租约和链路证据，因为 169.254.0.0/16 表示设备未获得正常配置后使用了本地自动寻址。单独根据 NTP 检查打印机时间，并将网页名称查询与 HTTPS 连接计时分开处理，不要把三者视为同一个故障。
:::

:::warning 常见误区
- 将 SFTP 与 FTPS 混淆，或误以为 FTP 会加密流量。
- 把 ICMP 当作使用端口号的 TCP 或 UDP 服务。
- 将 `169.254` 地址当作可路由的互联网地址。
- 因系统时钟偏差导致证书报错时，却去责怪 Web 服务器。
- 在连 IP 都 ping 不通的情况下，把 ping 失败当作 DNS 故障的证据。
:::

:::exam-lens 考试重点
- TCP 可靠且有序；UDP 无连接且开销低。
- FTP 是明文 TCP 文件传输，SFTP 是端口 22 上的 SSH 文件传输，TFTP 使用 UDP 端口 69。
- HTTP 使用端口 80 明文传输，HTTPS 在端口 443 上增加了 TLS 加密。
- DHCP 提供地址参数，DNS 提供名称解析，ICMP 提供错误与回显消息，NTP 提供时间同步。
- 牢记端口 53、67 和 68、69、80、123、443 以及 22。
:::

## 总结

- 识别协议有助于迅速将故障症状对应到责任组件。
- IP ping 成功而域名 ping 失败可以把问题隔离在 DNS。
- DHCP 失败常导致主机出现 `169.254` 链路本地地址。
- 时钟健康是 HTTPS 证书校验和日志可信度的基础。
- 文件传输的安全性取决于选择 FTP、SFTP 还是 FTPS。
