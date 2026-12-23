---
exam: lfcs
lang: zh-hans
id: lfcs-l-009
title: 恢复可预测的地址分配和名称解析
summary: 诊断链路状态正常但地址、路由或 DNS 不正确的服务器，然后通过其网络管理器使修复持久生效。
---

:::brief 新地址与过时的 DNS 配置
一家小型医疗账单办公室在更换交换机后，将一台应用服务器迁移到预留地址。服务器可以连接网关，但员工无法解析内部应用程序名称，而且重启后又恢复为旧的 DHCP 租约。你可以访问控制台，必须先确定出错的网络层，再更改持久配置文件。
:::

## 实时地址、路由和解析器配置

### 区分各个网络层

接口可以处于管理状态的启用状态，却没有可用地址。地址可能有效，但路由表可能将发往子网外的流量发送到错误的网关。IP 连接可能正常，但 DNS 可能失败。应分别测试这些情况，不要把“网络故障”当作单一问题处理。

从 `ip link` 和 `ip address` 开始。前者报告接口状态和链路属性；后者显示已分配的地址和前缀长度。前缀长度定义哪些目标位于本地链路上。例如，`192.0.2.34/24` 将 `192.0.2.0` 到 `192.0.2.255` 视为本地子网。错误的 `/16` 会改变主机对许多目标的路由决策。

使用 `ip route` 检查内核路由表。如果没有更具体的路由匹配，就会使用默认路由。确认其下一跳在已连接的网络上可达。路由表中显示某条路由，并不能证明上游路由器具有可用路径；它只描述本地的转发决策。

### 地址分配和持久性

Linux 主机通常通过动态方式获取地址，也可以使用静态地址。动态主机配置协议（DHCP）可以提供地址、前缀、网关、DNS 服务器和搜索域。静态配置必须提供本地设计所需的值。NetworkManager 的 `ipv4.method` 值 `auto` 会启用 IPv4 自动配置。`manual` 会启用静态配置，并且至少需要一个地址和前缀。在使用 NetworkManager 的主机上，配置文件通常是持久配置的权威来源，而不是临时的 `ip address add` 命令。

不要假设每个 Linux 系统都使用 NetworkManager。有些主机使用 systemd-networkd、发行版特定的配置或其他管理器。编辑文件前，先确定当前负责管理网络的组件。两个服务同时尝试配置同一接口时，可能会相互覆盖或发生竞争。在适用时检查 `systemctl is-active NetworkManager` 和 `systemctl is-active systemd-networkd`，如果 NetworkManager 正在运行，则检查 `nmcli device status`。

IPv6 是独立的地址族。根据网络策略和客户端配置，主机可能会自动获得链路本地地址，也可能通过路由器通告或 DHCPv6 获得全局地址。IPv6 链路本地地址可用于其所在的本地链路，但不能替代用于访问远程网络的可路由地址。应独立于 IPv4 检查 `ip -6 address` 和 `ip -6 route`。不要在遇到 IPv4 问题时首先禁用 IPv6。

### 名称解析不等于路由

解析器会将名称转换为地址。`/etc/hosts` 可以提供本地静态映射。DNS 服务器会为其区域内的名称回答查询，而搜索域可以帮助补全单标签名称。解析器配置路径取决于系统。在使用 systemd-resolved 的系统上，`/etc/resolv.conf` 可能指向存根解析器，而每条链路的 DNS 数据由 resolved 及其网络管理器集成维护。仅查看该文件可能无法显示所有实际生效的每链路设置。

使用 `getent ahosts app.internal.example` 测试系统名称服务路径，应用程序通常会使用该路径。在运行 systemd-resolved 的系统上，将其结果与 `resolvectl status` 进行比较。使用 `ping` 或 `ip route get` 单独测试 IP 地址。已知地址的 ping 成功而名称查询失败，说明问题可能出在名称解析；两者都失败则可能表示地址分配、路由、防火墙或远程服务存在问题。ICMP 可能会被过滤，因此应将 ping 失败视为一项证据，而非确凿诊断。

搜索域可能会产生意外结果。短名称（例如 `app`）可能会被尝试解析为 `app.office.example`，具体取决于解析器配置。诊断时使用完全限定名称可减少歧义。除非设计要求使用本地静态映射，否则绝不要通过在 `/etc/hosts` 中硬编码地址来“修复”名称解析问题。这样的条目可能会掩盖 DNS 修复，并随着时间推移变得过时。

### 比较修复方法

| 方法 | 最适用的情况 | 持久性和注意事项 |
| --- | --- | --- |
| 通过当前网络管理器使用 DHCP | 地址由集中式系统分配 | 管理器会续租配置；检查收到的 DHCP 选项 |
| 使用 `manual` 的 NetworkManager 配置文件 | 主机需要规划好的静态地址 | 在配置文件中保存地址、前缀、网关和 DNS；确认不存在地址冲突 |
| `ip address` 或 `ip route` 命令 | 短期诊断或临时更改 | 仅运行时生效的更改可能会在重新连接或重启后消失 |
| `/etc/hosts` 条目 | 有意进行小范围的本地覆盖 | 仅对一台主机生效，容易遗留过时内容；不会修复 DNS 服务 |

## 验证分支网络配置文件

一张帮助台工单指出，服务器 `ledger01` 应使用 `192.0.2.45/24`，网关为 `192.0.2.1`，解析器为 `192.0.2.53`。示例配置文件名为 `Wired connection 1`。首先记录当前状态并确认接口名称。不要将这些文档示例地址复制到生产网络；它们是保留示例地址。

```text
nmcli device status
nmcli connection show
ip -4 address
ip -4 route
ip -6 address
ip -6 route
resolvectl status
```

如果正确的配置文件由 NetworkManager 管理，请在该配置文件中设置所需值。更改连接可能会短暂中断远程访问。在远程服务器上启用配置前，请使用带外控制台或经批准的维护时段。

```text
sudo nmcli connection modify "Wired connection 1" \
  ipv4.method manual \
  ipv4.addresses 192.0.2.45/24 \
  ipv4.gateway 192.0.2.1 \
  ipv4.dns 192.0.2.53 \
  ipv4.ignore-auto-dns yes
sudo nmcli connection up "Wired connection 1"
```

当 IPv4 方法为自动配置时，`ignore-auto-dns` 设置可防止将自动提供的 DNS 数据与显式指定的解析器列表合并。在此示例中，方法为手动配置；但明确说明配置文件中的 DNS 意图有助于提高审核的清晰度。确认命令更改的是目标连接，而不是名称相似但未启用的配置文件。

在每一层检查最终状态：

```text
ip -4 address show dev enp1s0
ip -4 route
ip route get 198.51.100.20
getent ahosts ledger.internal.example
resolvectl status
```

第一个命令中的接口名称仅为示例；请替换为 `nmcli device status` 报告的名称。确认前缀和网关。确认路由查询选择了预期的下一跳。使用完全限定的内部名称确认解析器设置和名称查询。如果地址可用但名称无法解析，应检查 DNS 可达性、搜索域、解析器集成和区域记录，而不是更改默认路由。

如果问题仅涉及 IPv6，请采用相同的分阶段方法，使用 `ip -6 address`、`ip -6 route` 和解析器测试。路由器通告行为与 DHCPv6 行为不可互换。保留网络预期的 IPv6 方法；不要仅为通过本地测试而添加猜测的网关或公共 DNS 服务器。

在运行 systemd-resolved 的主机上，systemd 257 文档介绍了用于检查特定链路 DNS 设置的 `resolvectl status LINK`。激活配置文件后，用它检查解析器接收了哪些 DNS 服务器和路由域。`~` 前缀的路由域控制 DNS 查询的转发方向，但不会作为短名称查询的后缀。如果主机使用其他解析服务，应使用该服务的检查工具。终端练习采用模拟的接口设置。

```oca-lab
{
  "id": "lfcs-009-branch",
  "type": "terminal",
  "cwd": "/home/learner",
  "title": "检查已变更接口的 DNS",
  "prompt": "只读终端模拟，仅展示部分解析器状态。",
  "promptText": "[learner@branch ~]$",
  "hostTitle": "learner@branch:~",
  "envBadge": "模拟",
  "welcome": "只读终端模拟，仅展示部分解析器状态。",
  "tasks": [
    {
      "id": "link-dns",
      "prompt": "显示 enp1s0 的 systemd-resolved 状态。",
      "hint": "执行 resolvectl status 并指定接口名称。",
      "accept": [
        "^resolvectl\\s+status\\s+enp1s0$"
      ]
    }
  ],
  "commands": {
    "resolvectl status enp1s0": "Link 2 (enp1s0)\n    Current DNS Server: 192.0.2.53\n           DNS Servers: 192.0.2.53\n            DNS Domain: ~example.test"
  }
}
```

## 配置激活与解析风险

- **未检查管理器就更改实时地址。** 确定负责管理接口的组件，并更改其持久配置文件。
- **将 DNS 故障当作 IP 故障处理。** 分别测试地址、路由和名称。
- **假设只有默认路由重要。** 更具体的路由可能会将目标流量导向其他位置。
- **诊断时使用短主机名。** 测试完全限定名称，以避免搜索列表造成的歧义。
- **在受管理的系统上编辑 `/etc/resolv.conf`。** 先检查解析器集成；生成的文件可能会被替换。
- **为消除无关错误而禁用 IPv6。** 根据 IPv6 地址和路由本身的情况进行检查。

:::exam-lens 地址、路由与名称查询
- 区分接口状态、地址分配、路由和名称解析。
- 根据所述网络要求选择动态或静态配置。
- 了解运行时地址命令可能无法在重新连接后保留的原因。
- 在保留已配置方法的同时，分别诊断 IPv4 和 IPv6。
- 通过系统实际使用的名称服务路径验证解析器行为。
:::

## 验证分支主机可达

- 编辑配置前，先确认当前网络管理器。
- 分别检查 IPv4 和 IPv6 的地址及路由。
- 地址有效并不能证明默认路由或 DNS 正确。
- 在负责管理接口的管理器中保存持久配置。
- 使用完全限定名称，并像应用程序一样测试系统名称解析。
