---
id: ccst-l-5.5
exam: ccst-net
exam_version: objective domain PDF 'CCST Networking Objective Domain' (version and date not stated in the PDF)
objective_ids:
- ccst-5.5
lang: zh-hans
title: Cisco show 命令与设备证据
summary: 在工程师指导下运行只读 show 命令，收集接口、邻居、路由、版本与 MAC 表证据。
origin: ai-draft
sources:
- url: https://www.cisco.com/c/en/us/td/docs/switches/lan/catalyst9200/software/release/17-15/command_reference/b_1715_9200_cr/interface_and_hardware_commands.html
  title: "Interface and Hardware Commands (Catalyst 9200, IOS XE 17.15)"
  checked: 2026-12-26
  expect: ["show ip interface brief", "IP-Address"]
- url: https://www.kernel.org/doc/html/latest/networking/index.html
  title: Networking (Linux Kernel Documentation)
  checked: 2026-12-09
  expect:
  - Networking
  - Ethernet
- url: https://www.rfc-editor.org/rfc/rfc4251.txt
  title: SSH Protocol Architecture (RFC 4251)
  checked: 2026-12-09
  expect:
  - Secure Shell
  - transport layer
- url: https://www.rfc-editor.org/rfc/rfc894.txt
  title: Transmission of IP Datagrams over Ethernet Networks (RFC 894)
  checked: 2026-12-09
  expect:
  - Standard for the Transmission of IP Datagrams over Ethernet Networks
  - Ethernet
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
电话里一位工程师在批准上门前，要分支交换机五项读数。接口简表找死端口。邻居清单证明布线对端。路由表解释缺失子网。运行配置审计变更。版本输出确认软件列车和运行时间。每条命令回答一个精确问题。能在指导下运行 `show` 命令的初级人员，能保全专家时间，并收集工程师信任的证据。`show` 命令只读的性质使它们可广泛安全地请求，组合起来威力强大。
:::

## 核心知识

### 接口与邻居证据

`show ip interface brief` 汇总每个接口的 IP 地址、工作状态和链路协议状态。`up up` 表示链路和协议健康。`down down` 通常表示无物理链路，或管理关闭端口且无信号。`up down` 常见表示链路信号存在而链路协议失败，例如串口式链路上的保活或封装不匹配，或某些介质上的速率与双工问题。“管理员关闭”措辞把故意关闭与故障分开。简表示每个远程诊断请求的第一张截图。

`show cdp neighbors` 列出直连的 Cisco 发现协议邻居，含设备标识符、本地接口、远程端口、能力和平台。邻居证据在不信任线缆标签的情况下证明物理相邻和设备身份。一台本应连另一台交换机却列出桌面电脑的交换机，立刻暴露跳接错误。CDP 在二层运行，无需 IP 可达。实验室和混合厂商站点还用类似的 `show lldp neighbors` 命令查 LLDP 邻居。有链路灯的端口若无邻居，暗示发现被禁用、对端不发言，或是静默终端类别。

接口计数器扩展简表视图。`show interfaces` 增加数据包总数、错误、丢弃、复位和最后输入或输出时间。单端口输入错误上升，牵连布线或光纤。输出丢弃牵连拥塞。遗留半双工链路上的碰撞牵连双工不匹配。测试前后的计数器把印象变成比率。工程师只向上爬所需的层级，这就是简表证据居首的原因。

### 路由与寻址证据

`show ip route` 打印路由表，用代码标记直连、静态和动态学习来源。最后手段网关指明默认路由。每条表项携带前缀、掩码、下一跳或出接口，以及方括号对中的距离加度量值。转发逻辑中的读取顺序遵循最长前缀匹配，而不是打印顺序。默认路由存在而分支子网缺失，可能是向远端无法回程的默认方向汇总，或静态路由输错了下一跳。直连路由只证明接口寻址，绝不证明端到端健康。

`show running-config` 打印包含接口、寻址、VLAN 成员、访问列表引用和管理设置的活动配置。选择性输出形式可按节查看细节，如接口节和功能块，让回答保持可读。运行配置不同于为重启保存的启动配置。变更在写入前只存在于运行内存中。审计把运行状态与变更记录中的预期状态对比。现代输出中秘密以掩码形式出现，原始导出仍须遵循处理策略。

`show ip interface` 在简表形式之外增加逐接口地址、掩码、助手地址和辅助寻址细节。`show arp` 和 IPv6 邻居视图列出路由设备上解析的二层到三层映射，是交换机 MAC 表的路由器一侧对应物。助手地址配置在中继工作时解释跨子网 DHCP。每条命令扩展简表摘要证明必要的一个侧面，而不是替代它。

### 身份、交换表与版本证据

`show version` 报告硬件型号、软件版本和镜像名、配置寄存器、运行时间、上次重启原因和序列号。版本证据决定哪些功能和命令语法适用。运行时间把长期不稳定与五分钟前重启的设备分开。上次重启原因代码如电源失败或用户重载，塑造下一个问题。较大平台上的许可和内存摘要补齐身份图景。拍下前面标签再粘贴 `show version` 输出，可永久终结身份争论。

`show mac address-table` 列出学到的 MAC 地址及 VLAN 和端口分配，外加静态表项。动态表项会老化。静态表项按设计持久。启用端口安全时，安全地址绑定到端口。排查用这张表证明某台静默设备最后在哪里发言、归哪个 VLAN。活动设备无表项，指向流量模式、表溢出或端口安全关闭。清表动作必须有工程师指导，因为清表会在繁忙交换机上引发受控泛洪风暴。

`show vlan brief` 以接入形式汇总 VLAN、状态和成员端口。干道验证在工程师指导下用 `show interfaces trunk`。生成树状态在环路或阻塞端口混淆症状时通过 `show spanning-tree` 摘要出现。初级纪律恒定：运行工程师点名的只读命令，粘贴完整相关输出，不改任何东西，在证据旁注明时间与设备主机名。熟练的 `show` 能把远程工程师变成伙伴，而不是沮丧的独裁者。

## 实践运作方式

通过控制台或安全外壳会话收集实验室交换机的五项标准读数。输出首行为工单练习以文本形态展示。

```
实验环境取证会话
show version
show ip interface brief
show cdp neighbors
show ip route
show mac address-table
show running-config interface gigabitethernet1/0/24
```

版本输出在解读前确认型号、软件列车和运行时间。接口简表定位关闭的端口。邻居证明物理对端。路由表解释本设备上的子网可达性。MAC 表位置证明已知主机的 VLAN 和端口。接口运行配置节证明可疑端口的寻址、交换端口模式和关闭状态。五条命令，五个独立事实。组合起来，通常在考虑任何配置变更前就把故障逼至墙角。

| 命令 | 回答的问题 | 关键字段 | 立即用途 |
| --- | --- | --- | --- |
| `show version` | 这是什么设备和软件 | 型号、镜像、运行时间、重启原因 | 身份与功能检查 |
| `show ip interface brief` | 哪些接口在工作 | 地址、状态、协议 | 死端口定位 |
| `show cdp neighbors` | 物理上连着谁 | 设备、本地端口、远程端口 | 跳接证明 |
| `show ip route` | 流量下一步去哪 | 前缀、下一跳、代码 | 缺失子网诊断 |
| `show mac address-table` | 主机在哪里被学到 | MAC、VLAN、端口、类型 | 陈旧或错误的 VLAN 安放 |
| `show running-config` | 现在配置了什么 | 接口与功能配置节 | 变更审计 |

### 比较接口状态与路由证据

`show ip interface brief` 的结果可以显示接口是否已在管理上启用，以及线路协议是否处于运行状态。但它无法证明接口地址正确、邻居可达，或接口之外存在路由。按工单所述路径排查：找出面向主机的端口，根据已批准的记录确认预期 VLAN 或地址配置，再检查目标前缀的路由表项。缺少该前缀是一项有用证据，但无法据此确定应由哪种路由协议、网关或策略提供该路由。

使用 `show ip route` 记录设备当前已知的最佳路由，以及其下一跳或出口接口。如果没有该路由，请与已知正常的对等设备或已批准的设计进行比较，并请路由负责人检查路由源通告和策略。如果路由存在但流量仍失败，请记录下一跳并测试下一个边界，不要添加重复路由。也要检查返回路径。仅有正向路由证据，无法证明回复可以返回分支主机。

除非变更已获批准，否则只收集信息，不进行写入操作。猜测前缀和下一跳后添加路由，可能会改道与问题无关的流量，或造成非对称路由。保存命令输出，并附上设备名称、时间、源主机和目标前缀。这些信息可让其他技术人员重现观察结果，并与变更记录进行比较。只有在回答具体问题时才使用版本或邻居相关命令，例如确认设备身份或相邻连接；不要用它们代替缺失的路由证据。

:::predict 变更工单称分支主机无法访问服务器子网。面向主机的接口处于运行状态，但 `show ip route` 中没有服务器前缀的表项。技术人员在建议变更路由前应收集什么信息？
记录准确的接口和路由输出，并附上设备身份和时间，然后与网络负责人核实预期网关和路由来源。接口处于运行状态只能证明链路状态，不能证明可访问远程子网。不要仅凭目标地址猜测并编造静态路由；应先确认已批准的拓扑和返回路径。
:::

:::warning 常见误区
- 不查简表输出中的管理状态就解读关闭端口。
- 信任线缆标签而非邻居证据。
- 按路由打印顺序读而不是最长前缀逻辑。
- 混淆运行配置与保存的启动配置。
- 无工程师指导就清表或改设置。
:::

:::exam-lens 考试重点
- `show ip interface brief` 是首要端口健康摘要。
- CDP 邻居在二层证明物理相邻。
- `show ip route` 用代码加最长前缀匹配逻辑。
- `show version` 定型型号、软件和运行时间上下文。
- MAC 表把主机绑定到 VLAN 和端口。
:::

## 总结

- 只读 `show` 命令是安全的证据收集。
- 简表摘要为更深接口细节把关。
- 邻居证据审计物理布线说法。
- 运行配置节逐个审计单个接口。
- 工单中粘贴输出时带主机名和时间戳。
