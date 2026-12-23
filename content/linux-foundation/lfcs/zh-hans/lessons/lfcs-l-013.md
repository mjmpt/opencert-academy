---
exam: lfcs
lang: zh-hans
id: lfcs-l-013
title: 在 Linux 网关上过滤并转换流量
summary: 为转发流量、端口重定向和出站地址转换构建最小 nftables 策略。
---

:::brief 通过站点网关控制流量
某小型配送中心在工作站 VLAN 与上行链路之间部署了一台 Linux 网关。工作站可以访问网关，但无法访问获准的软件镜像站。变更工单还要求网关在 TCP 端口 8443 上发布内部状态服务。你需要确定数据包的传输路径，仅允许所需的转发流量，并在加载规则前确保变更内容可供检查。
:::

## 转发、过滤和地址转换

### 过滤和转换解决不同的问题

数据包过滤决定流量能否继续传输。网络地址转换（NAT）会在数据包跨越边界时修改地址或端口字段。接受数据包的过滤规则不会自动对其进行转换。NAT 规则也不能取代经过审慎设计的过滤策略。请分别考虑以下问题：允许哪些数据包通过，以及这些数据包应使用什么目标地址或源地址？

Linux nftables 规则集将规则组织在表和链中。基链连接到数据包处理钩子，例如 input、forward、output、prerouting 或 postrouting。input 钩子处理发往本机的数据包。forward 钩子处理经由本机路由的数据包。output 钩子处理本机生成的数据包。prerouting 在路由决策之前运行，而 postrouting 在路由决策之后运行。这些处理位置说明了目标转换通常为何发生在转发之前，而源转换发生在流量离开时。

过滤链可以采用 drop 作为默认策略，然后添加特定的 accept 规则。NAT 链的作用不同：连接的首个数据包会建立转换状态，conntrack 会将该映射应用于此连接中的后续数据包。因此，更改 NAT 规则不会像评估新流量那样，以相同方式重写已建立连接中的数据包。测试变更时，请使用新连接，并在适用时检查计数器或 conntrack 状态。

### 端口转发和出站访问

目标 NAT（DNAT）会在路由之前更改数据包的目标地址。可以将公共服务地址和 TCP 端口映射到内部服务器地址和端口。网关必须有到该服务器的路由，并且服务器的返回路径必须经过网关，或者以其他方式保持转换路径对称。过滤策略也必须允许转发该流量。如果缺少其中任一条件，即使 DNAT 规则正确，连接仍会失败。

源 NAT（SNAT）会在流量发出时更改源地址。如果 SNAT 地址稳定且已知，请使用显式 SNAT 地址。伪装是一种源地址转换形式，它使用出站接口当前的地址，适用于地址会变化的链路。伪装应放在 postrouting NAT 链中。它不是用于转换目标地址或发往网关本身的流量的通用方法。

Redirect 是一种特殊的目标转换，目标为本机。它可以将到达路由器的流量发送给本地守护进程，例如监听另一个端口的代理。DNAT 则选择另一个目标地址，通常是另一台主机。请根据服务运行的位置进行选择。网关上的代理适用 redirect；LAN 主机上的应用服务器适用 DNAT。

### 转发是内核设置

主机即使在两个网络上都有地址和路由，也不一定会在接口之间路由数据包。IPv4 转发由内核的 `net.ipv4.ip_forward` 设置控制。内核文档指出，其默认值为禁用。设置该项可启用数据包转发，并且更改这一特殊变量会将相关 IPv4 配置参数重置为主机或路由器默认值。因此，更改后应检查相关设置，而不要假设单次 sysctl 写入不会影响其他设置。

sysctl 设置不是防火墙策略。启用转发后，内核可以路由符合条件的数据包，而 nftables 决定规则集接受哪些转发流量。基于 systemd 的发行版通常将持久配置存储在 `/etc/sysctl.d/`，然后通过发行版的 sysctl 机制应用。请同时验证当前生效值以及重启后将恢复该设置的文件。未经确认获准使用的接口和网络，不要因一次故障就进行范围过大的永久路由变更。

### 根据数据包路径确定规则位置

对于发往转发服务的入站连接，数据包首先到达网关的入口接口。prerouting NAT 链可以更改其目标地址。随后进行路由查询，并选择内部接口。forward 过滤链决定是否允许该路由数据包通过。如果设计需要，postrouting 规则可以更改其源地址。回复会经由网关返回，连接跟踪会在此反向应用转换。

对于工作站的出站流量，网关会在 LAN 接口上收到数据包。路由查询选择上行链路。forward 链检查所选接口、目标和协议。之后，postrouting 伪装可将私有源地址替换为上行链路地址。接收服务看到的是转换后的地址。如果路由错误，NAT 无法建立可达性。如果过滤器丢弃该流量，NAT 也无法使其变为允许流量。

| 要求 | 机制 | 典型钩子或设置 |
|---|---|---|
| 仅允许选定的路由数据包 | 过滤规则 | `forward` 链 |
| 将入站端口转发到另一台主机 | DNAT | NAT `prerouting` 链 |
| 将流量发送到本地守护进程 | Redirect | NAT `prerouting` 或 `output` 链 |
| 转换稳定的出站源地址 | SNAT | NAT `postrouting` 链 |
| 使用上行链路当前的源地址 | 伪装 | NAT `postrouting` 链 |
| 允许 IPv4 数据包跨接口传输 | 内核转发设置 | `net.ipv4.ip_forward` |

## 检查已批准的网关规则集

假设 `lan0` 是 `10.24.8.0/24`，`wan0` 是上行链路，而内部状态服务器是 `10.24.8.40`。首先检查接口、路由、当前规则和转发状态。编辑前，将当前规则集保存到变更记录中。规则文件比一系列没有文档记录的临时命令更便于审核。

```sh
ip -br address
ip route
nft list ruleset
sysctl net.ipv4.ip_forward
```

下面的最小示例展示了对象及其顺序。调整示例之前，必须确认实际服务端口、地址、现有表的所有权以及发行版防火墙管理器。不要在由 firewalld 或其他规则集管理器管理的主机上盲目加载新规则集。

```nft
 table inet site_filter {
   chain forward {
     type filter hook forward priority filter; policy drop;
     iifname "lan0" oifname "wan0" ip saddr 10.24.8.0/24 ct state established,related accept
     iifname "wan0" oifname "lan0" ip daddr 10.24.8.0/24 ct state established,related accept
     iifname "lan0" oifname "wan0" ip saddr 10.24.8.0/24 ip daddr 198.51.100.60 tcp dport 443 ct state new accept
     iifname "wan0" oifname "lan0" ip daddr 10.24.8.40 tcp dport 8443 ct state new accept
   }
 }
 table ip site_nat {
   chain prerouting {
     type nat hook prerouting priority dstnat; policy accept;
     iifname "wan0" tcp dport 8443 dnat to 10.24.8.40:8443
   }
   chain postrouting {
     type nat hook postrouting priority srcnat; policy accept;
     oifname "wan0" ip saddr 10.24.8.0/24 masquerade
   }
 }
```

此策略有意将示例中的新建出站连接限制为 TCP 443，并允许已建立连接的回复。只添加工单要求的流量，然后使用目标系统的 nftables 工具在应用前验证语法。请确保能够通过控制台访问主机，并确认一个无关端口仍处于关闭状态。

如需在临时实验中测试转发，请安排受控维护窗口并检查当前生效状态：

```sh
sysctl -w net.ipv4.ip_forward=1
sysctl net.ipv4.ip_forward
nft list table inet site_filter
nft list table ip site_nat
```

Netfilter 手册介绍了用 `nft --check` 验证命令且不应用变更的方法。示例仅允许发往文档地址 `198.51.100.60` 上已获准镜像站的出站新建 HTTPS 连接。当获准的流已建立后，两条分别匹配两个方向的 established 规则会允许后续数据包。路由查询先选择出口，再由 forward 过滤器检查数据包。通过获准的防火墙管理工具应用已审核规则后，分别测试到镜像站和发布的状态服务的新连接，包括回复路径。还需用未获准的目标验证拒绝结果。

```console
$ sudo nft --check --file site-gateway.nft
```

## 路由顺序和回复流量

- **将伪装放在 forward 链中。** 这是用于 postrouting 的 NAT 操作。应在出口路径上路由选择之后放置。
- **以为 accept 规则会启用路由。** 内核转发设置也必须允许 IPv4 转发。
- **添加 DNAT 却没有过滤规则放行。** 转换会更改目标地址；forward 过滤器仍需允许该流量。
- **对另一台服务器使用 redirect。** Redirect 会将数据包发送到本地主机。目标是另一台机器时，请使用 DNAT。
- **忘记返回路由。** 回复必须经由执行转换的网关返回，conntrack 才能反向应用映射。
- **替换由其他程序管理的规则集。** 首先确定管理者。firewalld 重新加载或网络管理器可能会覆盖手动插入的规则。

:::exam-lens 选择适当的数据包 hook
- 根据过滤或转换要求，确定匹配的数据包钩子。
- 根据地址变化的位置和目标位置，区分 DNAT、SNAT、伪装和 redirect。
- 说明为何 IP 转发设置与 forward 链放行规则是两个独立的控制项。
- 按顺序分析数据包路径，并判断缺失的是路由、过滤规则还是转换规则。
:::

## 验证允许和拒绝的流量

- 过滤会允许或拒绝流量；NAT 会重写数据包的地址或端口。
- DNAT 通常在路由之前更改目标地址，而 SNAT 和伪装在出站时起作用。
- Redirect 的目标是本地服务；DNAT 可以将流量转发到另一台主机。
- 根据内核文档，IPv4 转发默认处于禁用状态。
- 部署前请确认过滤策略、路由、返回路径、持久配置和规则集的管理者。
