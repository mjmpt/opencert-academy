---
id: ccst-l-3.4
exam: ccst-net
exam_version: objective domain PDF 'CCST Networking Objective Domain' (version and date not stated in the PDF)
objective_ids:
- ccst-3.4
lang: zh-hans
title: 在客户端操作系统上配置并检查连通性
summary: 演示如何使用常用工具和无线设置在 Windows、Linux、macOS、Android 和 iOS 上配置并检查网络连通性。
origin: ai-draft
sources:
- url: https://learn.microsoft.com/en-us/windows-server/administration/windows-commands/ipconfig
  title: ipconfig (Windows Commands)
  checked: 2026-12-09
  expect:
  - subnet mask
  - default gateway
  - Dynamic Host Configuration Protocol (DHCP)
- url: https://learn.microsoft.com/en-us/windows-server/administration/windows-commands/ping
  title: ping (Windows Commands)
  checked: 2026-12-09
  expect:
  - Internet Control Message Protocol
  - ping
- url: https://man7.org/linux/man-pages/man8/ip-address.8.html
  title: ip-address(8) Linux manual page
  checked: 2026-12-09
  expect:
  - protocol address management
  - ip address command
- url: https://man7.org/linux/man-pages/man8/ping.8.html
  title: ping(8) Linux manual page
  checked: 2026-12-09
  expect:
  - send ICMP ECHO_REQUEST to network hosts
  - ICMP protocol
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
一批新入职设备刚到货：一台 Windows 笔记本、一台 Linux 工作站、一台从设计部借来的 Mac、一部 Android 手机和一部用于测试的 iPhone。每台设备都必须连入办公 Wi-Fi、通过 DHCP 获取地址、解析文件服务器名称，并验证连通性后才能关闭交付工单。各系统的设置界面大相径庭，但背后的排查逻辑处处相同：连入正确网络、获取 IP 地址、确认默认网关、确认 DNS、确认目标主机可达。初级网络支持胜任力意味着能够熟练带领上述任一系统完成这五项检查，而不必去死记长得一模一样的菜单。
:::

## 核心知识

### 永不改变的五项检查

第一项检查是关联或物理链路。在有线网络上，链路指示灯和协商速率证明线缆路径正常；在 Wi-Fi 上，客户端必须关联到目标 SSID 并通过身份认证。第二项检查是编址。DHCP 应下发 IPv4 地址、掩码、网关和 DNS 服务器，或者由受管配置文件提供等价设置。即使无线关联已成功，Windows 上出现 `169.254` 回退地址依然表明 DHCP 失败。第三项检查是网关可达性，通常就是 ping 默认网关地址。

第四项检查是名称解析。按主机名或域名 ping 目标：如果按 IP 地址成功而按名称失败，问题就隔离在 DNS。第五项检查是通过真实服务端口验证目标可达性，例如按名称打开内部网页或访问文件共享。尽管各操作系统的工具名称不同，但每个平台都会提供地址信息、网关信息、解析器信息以及连通性测试工具。记住排查目标而非死背菜单路径的技术人员，可以在不同平台之间自如切换。

无线客户端设置值得优先关注。频段偏好、手机上的私有随机 MAC 地址轮换、VPN 自动连接规则以及过期的证书，每一种都会表现得像网络故障。在部分客户端默认逻辑中，信号强但错误的隐藏网络可能会压倒信号弱但正确的办公网络。在工单中明确记录实际连接的网络名称，可以省去数小时毫无意义的服务器端猜测。当用户无法用网络术语描述状态时，请让他们直接拍下 Wi-Fi 设置界面照片。

### Windows、Linux 与 macOS 工具

Windows 通过“设置”、“控制面板”网络视图以及 `ipconfig` 命令展示地址数据。`ipconfig` 以紧凑格式显示 IPv4/IPv6 地址、掩码、网关和 DNS 服务器；`ipconfig /all` 补充了 DHCP 启用状态、租约时间、MAC 地址和网卡详情。`ping` 测试回显可达性；`tracert` 揭示路由跳数；`nslookup` 直接向指定 DNS 服务器发起查询。`netsh wlan show interfaces` 报告当前连接的 Wi-Fi 名称、频段、信道、信号强度和收发速率，是确认笔记本电脑是否以合理速率连入目标网络的最快方式。

Linux 通过 `ip` 命令族提供相同的信息。`ip address show` 列出接口、地址和链路状态；`ip route show` 列出默认路由和直连路由；`ip neighbor show` 列出已解析的链路层地址；`ping` 发送带次数控制的 ICMP 回显请求；基于 systemd 的系统上的 `resolvectl status` 显示每个接口的 DNS 服务器、缓存和学到的域名。图形化网络管理器也在面板中展示这些信息，但工单中应优先粘贴命令行输出，因为面板截图在多次排查间难以对比。

macOS 将网络状态放在“系统设置”和“网络”偏好面板中，同时管理 Wi-Fi、Ethernet、VPN 以及扩展坞网卡等各类接口。终端工具包括查看接口详情的 `ifconfig`、查询默认网关的 `route -n get default`、用于回显测试的 `ping`，以及用于深入检查的 `scutil` 和 `networksetup` 命令。在受支持的版本上，按住 Option 键点击菜单栏 Wi-Fi 图标即可显示信道、频段和协商速率。平台名称虽不同，但五项检查清单完全一致。

### Android 与 iOS 客户端检查

Android 在已保存连接的“网络详情”视图中显示当前连接的 Wi-Fi 名称、信号强度、频段、链路速率，以及 IP 地址、网关、前缀长度和 DNS 分配信息。飞行模式、移动数据自动切换、VPN 配置文件以及分应用的私人 DNS 设置都可能把流量引离办公路径。临时关闭移动数据再测试，能够证明办公 Wi-Fi 路径本身是否可用。省电规则会暂停后台联网，这可以解释为什么亮屏时邮件正常、熄屏时却延迟收到。

iOS 在布局上比桌面系统隐藏得更深，但在设置详情中同样能看到已加入的网络、Wi-Fi 助理行为、私有无线局域网地址轮换以及网关详情。设置界面确认连接状态，而访问本地网络上的自检页面可以验证从设备出发的实际可达性。轮换私有 MAC 地址是正常的隐私保护功能，必须与故障区分开。依靠硬件地址做准入认证的企业网络必须考虑随机地址轮换的影响，或者改用基于证书的接入方式。准确说出该特性名称，就能终止许多不必要的误升级工单。

移动端排查顺序保持不变：确认网络名称；单次测试期间关闭移动数据回退；读取分配到的地址和网关；按 IP 地址访问本地测试主机；按名称访问；测试真实应用；并在可用时记录频段和信号。分支机构遵循同样的规律：只跟随某一部手机出现的故障是客户端配置问题；而同一房间内所有手机都出现的故障则属于 WLAN 或网关问题。

## 实践运作方式

先在 Windows 上执行这五项检查，然后在 Linux 上用对应命令完成同样验证。当地址、网关、解析和目标主机测试全部通过时，通常无需再抓包。

```
Windows
ipconfig /all
ping 192.168.20.1
ping fileserver
netsh wlan show interfaces

Linux
ip address show
ip route show
ping -c 4 192.168.20.1
ping -c 4 fileserver
ip -s link show
```

Windows 的 `ipconfig` 输出列出了网卡名称、DHCP 状态、地址、掩码、网关和 DNS；如果出现 `169.254` 地址，排查就在第二项停下。Linux 的 `ip route` 显示经过同一网关的默认路由。网关地址有回复即可证明前三项检查通过。按名称 ping 成功则完成第四项检查，证明名称解析有效。Linux 的链路统计选项 `-s` 还能暴露错误计数，当错误数持续攀升时提示线缆或无线射频问题。两套平台、两套命令词汇，得出完全相同的五个结论。

| 平台 | 地址视图 | 网关视图 | 名称测试 |
| --- | --- | --- | --- |
| Windows | `ipconfig` 与 `ipconfig /all` | 按网卡分别显示 | `ping` 名称、`nslookup` |
| Linux | `ip address show` | `ip route show default` | `ping` 名称、`resolvectl status` |
| macOS | 网络设置、`ifconfig` | `route get default` | `ping` 名称、终端查询命令 |
| Android | Wi-Fi 网络详情 | 详情视图字段 | 浏览器或按名称 ping 工具 |
| iOS | Wi-Fi 设置与详情 | 本地测试页验证 | 浏览器按本地名称访问 |

:::predict 一台 Windows 笔记本电脑的 IP 地址和网关均有效，按 IP 地址 ping 通，但按文件服务器名称 ping 不通。接下来应检查什么？
核对已配置的 DNS 服务器并执行名称查询，因为 IP 测试成功已表明到目标的网络路径可用。
:::

:::warning 常见误区
- 在无线关联尚未完成时就先按域名测试并宣称 DNS 坏了。
- 把移动数据自动回退当成办公 Wi-Fi 正常工作的证明。
- 忽视现代手机上的私有 MAC 地址轮换和频段信息。
- 把 `169.254` 当作正常分配到的有效网络地址。
- 只留截图而不在工单中记录网络名称、IP 地址和网关文本。
:::

:::exam-lens 考试重点
- 五项检查顺序：接入关联、地址获取、网关可达、名称解析、目标可达。
- 在 Windows 上，`ipconfig /all` 可补充详细的 DHCP 租约证据。
- 在 Linux 上，`ip address` 和 `ip route` 提供同样的事实依据。
- 对移动设备进行干净的单路径测试时，应先关闭蜂窝回退路径。
- 务必记录网络名称、频段、速率、地址、网关和 DNS。
:::

## 总结

- 不同平台的菜单设计各异，但排查逻辑完全一致。
- 地址证据将 DHCP 故障与路由故障区分开。
- 在 IP 测试通过后，名称测试可将问题隔离到解析器。
- 无线连接详情能避免连错网络的混淆。
- 一次有线测试通过依然胜过对无线的各种猜测。
