---
id: awsscs-l-024
exam: aws-security-specialty
exam_version: SCS-C03, in use beginning 2025-12-02
objective_ids:
- awsscs-infra-3.3
lang: zh-hans
title: 保护混合连接路径并减少不必要的可达性
summary: 为混合环境选择私有连接和分段控制，然后识别并移除不必要的路径。
origin: ai-draft
sources:
- url: https://docs.aws.amazon.com/aws-certification/latest/security-specialty-03/security-specialty-03-domain3.html
  title: SCS-C03 Infrastructure Security task 3.3
  checked: '2026-12-13'
  expect:
  - Design secure connectivity between hybrid and multi-cloud networks
  - Identify unnecessary network access
- url: https://docs.aws.amazon.com/vpc/latest/userguide/what-is-amazon-vpc.html
  title: What is Amazon VPC?
  checked: '2026-12-13'
  expect:
  - Use a transit gateway
  - which acts as a central hub
  - Connect your VPCs to your on-premises networks using AWS Virtual Private Network
- url: https://docs.aws.amazon.com/vpn/latest/s2svpn/VPC_VPN.html
  title: What is AWS Site-to-Site VPN?
  checked: '2026-12-13'
  expect:
  - AWS Site-to-Site VPN
- url: https://docs.aws.amazon.com/vpc/latest/network-access-analyzer/what-is-network-access-analyzer.html
  title: What is Network Access Analyzer?
  checked: '2026-12-13'
  expect:
  - identify potential network paths that do not meet your specified requirements
- url: https://docs.aws.amazon.com/verified-access/latest/ug/what-is-verified-access.html
  title: What is AWS Verified Access?
  checked: '2026-12-13'
  expect:
  - you can provide secure access to your applications without requiring the use of a virtual private network (VPN)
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
一家制造商将其工厂网络连接到 AWS，以运行生产遥测应用程序。现在要添加第二个云环境用于分析，而原有 VPN 设计允许多个范围较广的办公网络访问 VPC。安全运营团队需要具备弹性的连接，同时限制哪些用户和工作负载可以访问各个应用程序。
:::

## 需要了解的内容

### 根据网络需求选择连接方式

AWS Site-to-Site VPN 在 VPC 或网络与外部网络之间提供 IPsec 连接。它适用于通过互联网建立加密连接，并且可以通过部署多个隧道来实现高可用性。AWS Direct Connect 从某个位置向 AWS 提供专用网络连接。它常用于需要稳定私有连接或更高吞吐量的场景，需单独考虑加密要求。Direct Connect 本身不是防火墙，也不会定义已连接网络可以访问哪些应用程序。

Transit Gateway 充当中心枢纽，用于在 VPC 和本地连接之间路由。枢纽可以减少点对点连接的数量，但也会集中路由决策。路由表关联和传播应体现信任区域。避免默认向每个连接通告所有网络。地址范围重叠会使路由更加复杂，应在连接环境之前解决或进行有意转换。

MAC Security (MACsec) 在数据链路层保护受支持的点对点以太网链路。它适用于服务和物理位置均支持 MACsec 的某些 Direct Connect 连接。它不能替代 IP 层过滤、身份检查或应用程序授权。应根据可用性、吞吐量、延迟、加密和运维要求选择连接类型，然后在工作负载边界添加控制措施。

### 区分网络可达性和用户访问

VPN 可建立网络连接，但这并不意味着连接网络上的每个人都应能访问每个应用程序。AWS Verified Access 无需传统 VPN 连接即可提供应用程序访问，并根据配置的访问策略以及身份和设备上下文进行评估。它适用于用户和设备上下文应影响授权的应用程序访问场景。它不能替代所有工作负载协议的通用路由。

工作负载之间的路径仍需要网络控制。数据中心服务可能会调用 AWS 中的 API，而 AWS 工作线程可能需要一条不同的路径返回工厂数据库。应明确方向和连接发起方。使用安全组和网络分段来限制允许的服务流量。对于用户访问，在适用时采用感知身份的访问模式，同时确保网络路由不会留下更宽泛的绕行路径。

### 查找并移除超出需求的路径

Network Access Analyzer 可根据指定的访问范围，帮助识别到资源及来自资源的网络路径。使用它来测试资源是否可从互联网网关、特定网络或其他定义的边界访问。Amazon Inspector 的网络可达性调查结果可以识别与受支持资源相关的暴露路径。这些调查结果是调查输入，并不能自动证明存在漏洞的应用程序可被利用。

将观察到的或建模的路径与已批准的流量清单进行比较。访问路径可能经过路由、对等连接、传输网关、互联网网关、负载均衡器或安全组。该路径可能是有意设置但未记录，也可能已经过时。移除之前应确定负责人和业务需求。若删除有效的紧急路径且没有运维替代方案，可能导致服务中断。

### 设计跨混合环境的分段

创建信任区域图，展示本地网络、云 VPC、共享服务和外部提供商。为每个连接指定用途、源范围、目标范围、协议、负责人和审核日期。将管理、生产应用程序、开发和合作伙伴流量分开。共享路由枢纽不应消除这些边界。必要时使用单独的路由表或连接，并避免宽泛的路由传播导致意外的传递式可达性。

混合控制需要测试两个方向的路由和故障行为。只有在路由按预期收敛且远程网络具有返回路由时，冗余隧道或链路才有帮助。应在受控时段测试故障转移。单独验证 DNS 行为，因为名称解析可能会将客户端引导至无法访问或非预期的终端节点。监控隧道状态和应用程序级运行状况，同时要认识到，隧道状态为绿色并不能证明某项特定服务可访问。

| 需求 | 候选控制措施 | 安全问题 |
|---|---|---|
| 通过 IP 网络建立加密连接 | Site-to-Site VPN | 交换哪些 CIDR 和路由，如何测试故障转移？ |
| 连接到 AWS 的专用链路 | Direct Connect | 哪些加密和过滤控制措施可保护流量？ |
| 连接许多 VPC 和外部网络 | Transit Gateway | 哪个路由表向哪些网络开放每个连接？ |
| 用户访问选定的应用程序 | Verified Access | 哪些身份和设备上下文允许建立应用程序会话？ |
| 分析非预期的网络路径 | Network Access Analyzer | 哪个建模路径违反了已批准的流量清单？ |

## 实际工作方式

制造商首先明确连接需求：工厂控制器将遥测数据发送到 AWS 摄取服务，而只有指定的运维小组可以访问维护门户。工厂网络不得向分析 VPC 发起会话。工程师在选择连接方式之前，记录不同的 CIDR、应用程序端口、负责人和数据方向。

对于工厂到 AWS 的路径，架构团队比较 Site-to-Site VPN 和 Direct Connect。现有站点已有冗余互联网连接且带宽需求适中，因此初期选择 VPN 作为私有路由连接。该 VPN 使用两个隧道，并且只将工厂遥测源范围的路由指向摄取子网。目标团队确保响应通过预期连接返回。当吞吐量或可预测的私有传输成为需求时，团队可以评估 Direct Connect，并单独记录加密和过滤控制措施。

新的分析 VPC 连接到 Transit Gateway。网络团队将它置于一个只接收所需共享数据服务路由的路由表中。团队不会将分析连接关联到工厂路由表。摄取接口上的安全组仅接受来自工厂源范围的遥测侦听器流量。另一个应用程序组控制从摄取层到分析环境的调用。由此形成分层实施：路由可见性限制路径，安全组则限制可以使用这些路径的工作负载。

季度审核使用 Network Access Analyzer，并设置代表已批准外部和内部边界的范围。一个结果显示，某个旧测试实例可以从互联网网关接收流量，因为其子网路由和安全组允许建立该路径。实例负责人确认测试已于数月前结束。团队移除该公网路径，并验证分析器不再报告此路径。另一个调查结果涉及已批准的公网负载均衡器，团队将其记录为带有负责人和审核日期的例外，而不是盲目移除。

在计划内的隧道故障转移期间，运维团队检查隧道状态、路由选择，以及从工厂到摄取终端节点的合成请求。应用程序负责人确认记录已到达。团队还验证分析 VPC 仍无法向工厂控制器发起连接。变更证据中同时包含正向和负向测试。这可以发现意外的路由传播，而简单的“隧道已启动”指标无法发现这类问题。



:::predict 证据核查：合作方服务可通过范围宽泛的混合路由访问，但工作负载只需要一个受管服务端点。团队应如何降低暴露面？
记录所需的源、目标、协议和服务授权，然后在受支持的情况下采用适当的私有端点或 PrivateLink 路径。检查路由和安全边界中是否还存在范围过宽的访问，并使用 Network Access Analyzer 找出违反既定要求的路径。
:::

```oca-lab
{
  "id": "awsscs-024-private-path",
  "type": "branch",
  "title": "审查混合服务路径",
  "start": "first",
  "nodes": {
    "first": {
      "prompt": "某工作负载需要一个受支持的受管服务，但其混合路由允许广泛的网络访问。设计审查首选怎么做？",
      "choices": [
        {
          "label": "由于应用已能访问该服务，因此保留范围宽泛的混合路由。",
          "verdict": "avoid",
          "outcome": "工作负载仍可访问无关目标。",
          "explain": "请求成功只能证明连接可用，审查还必须考虑路由的范围。"
        },
        {
          "label": "评估受支持的私有端点路径，并将路由和授权范围限制在所需服务。",
          "verdict": "best",
          "outcome": "该设计缩小了网络访问范围，同时保留服务授权检查。",
          "explain": "私有连接可以降低暴露面，但本身不会授予服务访问权限。",
          "next": "second"
        }
      ]
    },
    "second": {
      "prompt": "Network Access Analyzer 发现一条从合作方子网出发的意外路径。负责人应怎么做？",
      "choices": [
        {
          "label": "确认该路径不属于需求范围，调整对应的路由或边界，然后重新运行分析。",
          "verdict": "best",
          "outcome": "审查将修复措施与该路径关联起来，并在之后重新核验需求。",
          "explain": "发现项表示一条需要评估的潜在路径，重新运行分析可检查修改后的设计。"
        },
        {
          "label": "由于近期流日志中没有匹配流量，因此忽略这条意外路径。",
          "verdict": "avoid",
          "outcome": "合作方子网仍然存在一条可能的路由。",
          "explain": "配置发现项描述的是潜在访问能力。抽样期间没有观察到流量，并不能消除这一问题。"
        }
      ]
    }
  }
}
```

:::warning 常见陷阱
- 将 VPN 或 Direct Connect 当作授权控制。使用路由和工作负载过滤器限制网络流量。
- 假设专用链路会自动提供加密。检查所选服务和链路的要求。
- 通过传输枢纽通告所有路由。将路由可见性限制在已记录的通信需求范围内。
- 仅使用隧道启动警报作为运行状况测试。验证真实的应用程序流量和预期的返回路径。
- 未确认负责人就根据分析器调查结果移除路径。应先确认业务需求和替代路径。
- 混淆用户应用程序访问与工作负载网络。适用时，对用户会话使用感知身份的访问方式，并单独设置工作负载控制。
:::

:::exam-lens 考试重点
- 根据拓扑和连接要求选择 VPN、Direct Connect 和 Transit Gateway。
- 认识到 MACsec 是范围有限的链路保护，而不是应用程序策略。
- 区分网络连接与用户对应用程序的授权。
- 使用可达性分析识别违反已批准访问设计的路径。
- 对混合路由进行分段，并验证故障转移和禁止流量。
:::

## 总结

- 连接服务会创建路径，但不会定义每项允许的应用程序操作。
- 传输路由必须通过有意设计的路由表来保留信任边界。
- Verified Access 用于处理用户的应用程序访问决策，而工作负载流量需要自己的控制措施。
- 可达性工具有助于发现需要根据业务意图审核的路径。
- 验证正向流量、返回路由、故障转移和负向场景。
