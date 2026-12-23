---
id: saa-l-3.4b
exam: saa-c03
exam_version: "exam guide revision 1.1 (2026-10-29)"
objective_ids: [saa-3.4]
lang: zh-hans
title: "边缘与混合网络：CloudFront、Global Accelerator、负载均衡器选择、VPN 与 Direct Connect"
summary: "选择独立的边缘和混合网络路径，并分别验证流量、就绪状态和故障转移。"
origin: ai-draft
sources:
  - url: https://docs.aws.amazon.com/AmazonCloudFront/latest/DeveloperGuide/Introduction.html
    title: "What is Amazon CloudFront?"
    checked: 2026-12-23
    expect: ["edge location", "origin"]
  - url: https://docs.aws.amazon.com/global-accelerator/latest/dg/what-is-global-accelerator.html
    title: "What is AWS Global Accelerator?"
    checked: 2026-12-23
    expect: ["static ip", "anycast"]
  - url: https://docs.aws.amazon.com/global-accelerator/latest/dg/about-endpoint-groups-traffic-dial.html
    title: "Use traffic dials to adjust traffic flow to Regions"
    checked: 2026-12-23
    expect: ["traffic dial", "new connections"]
  - url: https://docs.aws.amazon.com/vpn/latest/s2svpn/VPNTunnels.html
    title: "Tunnel options for AWS Site-to-Site VPN"
    checked: 2026-12-23
    expect: ["1.25 gbps", "5 gbps", "transit gateway"]
  - url: https://docs.aws.amazon.com/directconnect/latest/UserGuide/resiliency_toolkit.html
    title: "AWS Direct Connect Resiliency Toolkit"
    checked: 2026-12-23
    expect: ["maximum resiliency", "failover test"]
  - url: https://docs.aws.amazon.com/directconnect/latest/UserGuide/monitoring-cloudwatch.html
    title: "Monitor AWS Direct Connect with CloudWatch"
    checked: 2026-12-23
    expect: ["connectionstate", "connectionbpsingress"]
  - url: https://docs.aws.amazon.com/cli/latest/reference/directconnect/describe-connections.html
    title: "AWS CLI reference: directconnect describe-connections"
    checked: 2026-12-23
    expect: ["connectionstate", "bandwidth"]
  - url: https://docs.aws.amazon.com/vpc/latest/privatelink/concepts.html
    title: "AWS PrivateLink concepts"
    checked: 2026-12-23
    expect: ["endpoint network interfaces", "endpoint policies"]
review:
  expert: { by: "", date: "" }
  second: { by: "", date: "" }
status: draft
---

:::brief 三种流量路径有三种不同的时限
一家零部件供应商面向全球发布网页目录，为经销商提供 TCP 集成服务，并每天向 AWS 发送 5 TB（十进制）的仓库记录。客户需要快速下载图片。经销商将固定入口地址加入允许列表，并希望在某个 Region 故障时能够重新连接。仓库团队要求数据即使遇到连接故障，也能在早间处理窗口前到达。
:::

## 根据协议和入口选择边缘服务

| 需求 | 选项 | 验证内容 |
|---|---|---|
| 在靠近访问者的位置交付可复用 HTTP 对象 | Amazon CloudFront | 缓存行为、源站请求和客户端响应时间 |
| 为支持的应用提供固定全球 IP 地址 | AWS Global Accelerator | 入口地址、端点就绪状态以及故障转移后的新连接 |
| 在一个 Region 内按主机名或路径路由 HTTP 请求 | Application Load Balancer | 每条路径的监听器规则和目标健康状态 |
| 将 TCP 流量转发到有固定地址要求的区域目标 | Network Load Balancer | 监听器协议、地址和真实客户端连接 |
| 向另一个 VPC 暴露单个私有服务 | 适当的 AWS PrivateLink endpoint | DNS 解析、支持时的 endpoint policy 和获准服务请求 |

CloudFront 会在访问者附近缓存符合条件的 HTTP 响应。URL 中带有版本号的产品图片可以使用较长缓存时间。已登录用户的订单状态响应需要适当的行为和授权。应分别测量缓存命中和源站负载，因为某个缓存对象的低延迟不能说明未缓存请求的表现。如果应用需要将 HTTP 请求路由到多个目标组，可在边缘后方使用 ALB。

Global Accelerator 标准加速器提供静态 Anycast 入口地址。AWS 网络会根据端点健康状态、客户端位置和加速器配置，将相关流量路由到区域端点。这适合经销商对 TCP 固定全球地址的要求，但它不提供 HTTP 响应缓存。应从有代表性的经销商网络测试静态地址和新的客户端连接。端点不可用后，长期运行的 TCP 连接仍可能需要客户端重新连接。应将客户端行为纳入计时。

流量拨盘控制原本已会路由到某个区域 endpoint group 的流量比例，并非整个加速器收到的所有请求的比例。团队修改拨盘时，设置只应用于新连接，不会终止现有连接来迁移流量。在 sandbox 中，对比新连接的目标和既有连接继续运行的位置。确认端点健康状态与应用路径一致。调整流量拨盘无法修复未实现所需应用协议的端点。

## 根据可用吞吐量规划混合网络链路

每天传输 5 PB 十进制数据，若平均分布在 24 小时内，单是有效载荷平均就约需 463 Mbps。若只能在 6 小时窗口内传输，平均需要约 1.85 Gbps，尚未计入开销。对于仓库截止时间，应以第二个数字作为最低估算。观察源磁盘、协议开销和重试情况。窗口内可能还有其他应用共享带宽。应为中断后的补传留出余量，并用实际数据集测试备份容量。

AWS Site-to-Site VPN 可依据延迟和容量需求作为主路径或备份路径。每个连接包含两个隧道。应分别测试两个隧道；若要求承受本地设备故障，还要检查设备或连接是否独立。[AWS VPN 隧道指南](https://docs.aws.amazon.com/vpn/latest/s2svpn/VPNTunnels.html) 记录标准隧道最高 1.25 Gbps，以及连接到 Transit Gateway 或 Cloud WAN 的符合条件 Large Bandwidth Tunnel 最高 5 Gbps。公布的最大值与可用传输速率可能不同。附件拓扑、可用带宽和路由策略共同决定备份设计能否满足 6 小时窗口。

AWS Direct Connect 可按工作负载选择专用连接容量。使用 [Resiliency Toolkit](https://docs.aws.amazon.com/directconnect/latest/UserGuide/resiliency_toolkit.html) 比较连接冗余模型并演练故障转移。两条线路若共用地点、设备或运营商路径，仍可能同时故障。检查物理路径、虚拟接口和路由状态，再从仓库客户端测试冗余路由。如果用 Direct Connect 取代基于互联网的 VPN 作为常规数据路径，应单独确认组织的流量保护要求是否仍得到满足。

## 在变更窗口检查连接元数据

[AWS CLI describe-connections 参考](https://docs.aws.amazon.com/cli/latest/reference/directconnect/describe-connections.html) 说明每条连接返回的连接状态、端口带宽和位置。下面的只读命令选择一条 sandbox 连接。请替换示例 ID，并使用所属 Region。

```bash
aws directconnect describe-connections --region eu-west-1 \
  --connection-id dxcon-01234567 \
  --query 'connections[].{Id:connectionId,State:connectionState,PortBandwidth:bandwidth,Location:location}' \
  --output json
```

这个模拟投影显示了连接状态和标称端口带宽。位置是示例代码。该结果不报告仓库传输的可用带宽，也不显示虚拟接口状态。

```json
[
  {"Id":"dxcon-01234567","State":"available","PortBandwidth":"10Gbps","Location":"example-dx-site"}
]
```

在批准的故障转移演练前对比两条线路。对于物理链路，CloudWatch `ConnectionState` 指标在连接正常时为 1，断开时为 0。检查虚拟接口健康状态，以及本地路由器向 AWS 通告和接收的 BGP 路由。然后传输一批已知仓库记录，测量字节数、耗时和校验完成情况。在冗余链路上重跑相同传输，或测量有代表性的样本来估算补传时间。记录所选路由和应用恢复可用的时刻。

假设备份路由在 2 分钟后可用，但吞吐量仅能稳定达到 700 Mbps。以该速率传输整日有效载荷需要 15 小时以上。快速重新连接虽然符合较短的网络可用性目标，却仍会错过仓库的早间截止时间。测试一种回退方案：先传输关键记录，容量允许时再发送剩余部分。连续性计划应分别记录每组数据经验证的完成时间。

## 不需要广泛路由时使用私有服务访问

如果另一个 VPC 中的工作负载只需要经销商验证服务，可通过适当 PrivateLink 配置支持的接口 endpoint 访问该服务，而不必开放完整的 VPC 到 VPC 连通性。在所需子网中配置 endpoint 网络接口，并检查各网络中应用解析到的 DNS 名称。确认谁可以使用 endpoint，以及服务如何识别获准调用者。应能区分来自私有 endpoint 的成功响应和经 Transit Gateway attachment 等更广泛连接转发的响应。

边缘路径和仓库路径可以各自独立故障。模拟一个端点不可用，验证新的经销商连接能否到达恢复 Region，并将耗时与合作方要求比较。在混合网络演练中，用预期流量测试备份传输。结束工单时记录观察到的应用行为，并分别记录路由、重连和传输时间。

:::exam-lens 让瓶颈决定网络路径
CloudFront 缓存 HTTP 内容。Global Accelerator 提供静态入口，并将新连接路由到区域端点。Site-to-Site VPN 和 Direct Connect 连接网络，PrivateLink 则提供对指定服务的访问。依赖备份链路满足截止时间前，先核实实际吞吐量和路径多样性。
:::
