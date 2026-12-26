---
id: sap-l-1.4b
exam: sap-c03
exam_version: exam guide for SAP-C03 (no version number or date shown on the guide pages read)
objective_ids:
- sap-1.4
lang: zh-hans
title: 安全网络设计：分段、负载均衡与 DNS
summary: 安全组引用组，NACL 按序过滤子网。 ALB 智能路由 HTTP，NLB 大规模转发 TCP 与 UDP。 负载测试与健康检查路径必须反映应用真实就绪条件。 故障转移路由只有 TTL 让客户端快速迁移时才有帮助。 管理应放在托管会话访问后，而不是开放端口。
origin: ai-draft
sources:
- url: https://docs.aws.amazon.com/elasticloadbalancing/latest/application/what-is-load-balancer.html
  title: Application Load Balancer (Elastic Load Balancing)
  checked: 2026-12-10
  expect:
  - elastic load balancing
- url: https://docs.aws.amazon.com/Route53/latest/DeveloperGuide/routing-policy.html
  title: Choosing a routing policy (Amazon Route 53)
  checked: 2026-12-10
  expect:
  - routing policy
- url: https://docs.aws.amazon.com/Route53/latest/DeveloperGuide/dns-failover.html
  title: Creating Amazon Route 53 health checks (AWS)
  checked: 2026-12-10
  expect:
  - health checks
  - failover
- url: https://docs.aws.amazon.com/vpc/latest/userguide/what-is-amazon-vpc.html
  title: What is Amazon VPC (AWS)
  checked: 2026-12-10
  expect:
  - virtual private cloud
  - amazon vpc
- url: https://docs.aws.amazon.com/waf/latest/developerguide/waf-chapter.html
  title: AWS WAF (AWS)
  checked: 2026-12-10
  expect:
  - aws waf
  - firewall manager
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
一个平台团队发现每台服务器都能访问其他所有服务器，数据库接受整个 VPC 的连接，公共 Web 层通过带公共地址的单个实例暴露。流量尖峰使站点瘫痪，因为没有负载均衡器，两个大洲的用户从单个源站得到缓慢响应。您需要与分层设计匹配的分段、负载均衡和基于 DNS 的流量导向。
:::

## 核心知识

### 用安全组和网络 ACL 分段

安全组是附加到实例和弹性网卡的有状态虚拟防火墙。返回流量自动允许，规则按身份引用其他安全组，组可叠加在实例和负载均衡器上。这种按身份引用正是分层设计所需：数据库安全组只允许应用安全组在其端口连接，应用组只允许负载均衡器组在其端口连接。网络 ACL 是带编号、按序评估的子网级无状态过滤器，双向生效，因此返回流量需要显式临时端口规则。NACL 是粗粒度的子网边界工具，适合作为整层的护栏，而安全组承载精确的层到层策略。

专业分段设计同时用两层而不制造困惑。NACL 在子网边缘拒绝宽泛的不希望的范围，并低成本阻断已知不良来源。安全组表达应用意图。来自互联网的入口只落在负载均衡器安全组，经 HTTPS。管理访问经 Systems Manager Session Manager 等托管窗口，或经专用子网中来源严格的堡垒机，绝不经永久开放的 SSH 规则。负载均衡器前的 Web Application Firewall 在第 7 层添加托管规则组应对常见 Web 攻击，安全组和 NACL 都无法表达。考试按状态性、范围和规则引用区分这些层。

### 按层和协议选负载均衡器

Application Load Balancer 在第 7 层运行于 HTTP 和 HTTPS，按路径、主机头、查询字符串和头路由，并按应用版本设目标组。它是 Web 层默认选择，因为它支持基于路径的路由、部署期间在版本间加权迁移、身份验证功能和 WAF 关联。Network Load Balancer 在第 4 层运行于 TCP 和 UDP，可选择保留客户端源 IP，应对极高连接率，置于非 HTTP 协议及游戏或流媒体流量之前。Gateway Load Balancer 在第 3 层把第三方虚拟设备插入流中，适合集中检查设计，而非普通应用服务。

负载均衡器把无状态设计转为可用性。健康检查移除故障目标，跨区目标组分散风险，注销设置让部署排空连接。无法外置状态的应用才用粘性会话，但它削弱替换自由，应作为有文档的例外。跨区负载均衡、在负载均衡器用 ACM 证书终止 TLS、以及监听器规则相互作用，因此设计应明确写出终止点、证书处理和健康检查路径。单实例公共暴露在上述每一点上都使场景失败：无基于健康的移除、无区分散、无中心证书点、无 WAF 附加。

### 用 Route 53 策略和健康检查做 DNS 导向

Amazon Route 53 用路由策略回答 DNS 查询，把用户导向正确端点。简单路由返回单个端点。加权路由按比例拆分流量，支持渐进迁移和金丝雀发布。延迟路由把每个用户送到实测延迟最低的 Region。故障转移路由在健康检查失败时返回主端点和次端点。地理位置和地理临近策略按用户位置导向，多值应答结合多个端点供客户端选择。别名记录把名称指向负载均衡器和 CloudFront 分发等 AWS 资源，无需管理 IP 地址。

健康检查是让故障转移真实成立的触发器。Route 53 健康检查探测端点，计算健康检查把子检查组合成复合条件，例如同时要求 Region 主端点和就绪信号。TTL 选择控制客户端多快遵从 DNS 变更，因此长 TTL 的故障转移设计，会在 DNS 应答变更许久后仍把用户滞留在故障端点上。Global Accelerator 是互补服务：需要固定任播入口点、把流量导向 AWS 主干到选定端点，并以自身基于健康的端点引导。基于 DNS 的故障转移和 Global Accelerator 解决相关问题而引导机制不同，考试期待这一区分。

## 实践运作方式

以横跨公共子网的 Application Load Balancer、分段安全组和主记录的 Route 53 健康检查替换暴露的实例。命令块创建驱动故障转移路由的健康检查。

```bash
aws route53 create-health-check --caller-reference primary-web-2026-12 \
  --health-check-config Type=HTTPS,FullName=www.example.com,ResourcePath=/health,Port=443,FailureThreshold=3,MeasureLatency=true,RequestInterval=30
```

步骤 1：把负载均衡器放在公共子网，安全组只允许互联网 HTTPS 和 HTTP 重定向流量。把监听器指向私有子网的应用目标组，并配置应用实际提供的健康检查路径。

步骤 2：按引用设层安全组。应用组只允许负载均衡器组在其端口连接。数据库组只允许应用组在其数据库端口连接。移除每个开放管理规则，把管理移到 Session Manager。

步骤 3：添加 NACL 作子网护栏，拒绝非应用子网到数据层的流量，包括返回临时范围，把精确规则留在归属它们的安全组。

步骤 4：把公共名称以别名发布到负载均衡器，在应用端点附加 Route 53 健康检查，并把故障转移记录配置到次 Region 部署。在窗口中让健康检查失败，并确认 DNS 和用户按所选 TTL 迁移，以此测试。

### 对比

| 控制 | 层与状态 | 最擅长 |
| --- | --- | --- |
| 安全组 | 实例级、有状态 | 引用其他组的层到层规则 |
| 网络 ACL | 子网级、无状态、按序 | 粗粒度护栏和已知不良来源阻断 |
| Application Load Balancer | 第 7 层、感知 HTTP | 路径路由、版本迁移、WAF 附加 |
| Network Load Balancer | 第 4 层、TCP 与 UDP | 极高连接率和源 IP 需求 |
| Route 53 故障转移策略 | 由健康检查驱动的 DNS 应答 | 把用户导离故障端点 |

### 案例复盘：让每一层执行自己负责的边界控制

平台证据显示东西向访问未受限制、数据库规则范围过宽，而且一台公有实例要为各大洲的用户提供服务。应将它们作为不同的审核发现分别处理。使用安全组表达有状态的工作负载关系：应用安全组接收来自负载均衡器安全组的流量，数据库安全组则只允许应用安全组访问数据库端口。网络 ACL 仅用于子网级别的粗粒度无状态防护，并纳入返回流量的影响。在需要 HTTP 路径路由、目标运行状况检查和 WAF 集成时，将 Web 服务置于 Application Load Balancer 后方。让目标分布在多个可用区，并在受控负载测试期间检查目标运行状况和扩缩容行为。对于地理流量，根据实际需求选择 Route 53 路由策略：端点不可用时使用运行状况检查故障转移；关注用户跨区域延迟时使用合适的基于延迟的路由。DNS 运行状况应答不会修复不健康的源站，因此要验证运行状况检查和备用部署。通过检查规则、确认目标健康的证据以及各区域的响应测量来关闭工单，不要仅凭负载均衡器就声称全球可用性问题已解决。

:::predict 数据库接受来自所有 VPC 主机的连接，唯一的公有 Web 服务器在流量激增时发生故障，远处的用户也反映响应缓慢；审核应如何调整设计并验证结果？
将数据库入站流量限制为仅来自应用安全组，让健康的应用目标分布在多个可用区的 Application Load Balancer 后方，并选择合适的 Route 53 策略，检查运行状况端点或区域延迟证据。验证目标运行状况、非预期数据库路径被拒绝，并测量两个区域用户的响应情况。
:::

:::warning 常见误区
- 用安全组做本属网络 ACL 的宽泛子网阻断，或反过来凭习惯错层。
- 因安全组从教程复制，数据库在整个 VPC 可达。
- 为免外置状态而选粘性会话，随后失去自由替换实例的能力。
- 在故障转移记录设长 DNS TTL，健康检查触发后用户仍留在故障端点。
- 把单实例公开暴露，而非在负载均衡器带健康检查置前。
:::

:::exam-lens 考试重点
- 用有状态安全组做层规则、用无状态 NACL 作子网护栏进行分段。
- HTTP 第 7 层需求选 ALB，第 4 层规模选 NLB，设备插入选 GWLB。
- 为负载均衡器提供有意义的健康检查和跨区目标组。
- 用 Route 53 路由策略配健康检查和短故障转移 TTL。
- 在负载均衡器附加 WAF 做第 7 层 Web 攻击防护。
:::

## 总结

- 安全组引用组，NACL 按序过滤子网。
- ALB 智能路由 HTTP，NLB 大规模转发 TCP 与 UDP。
- 负载测试与健康检查路径必须反映应用真实就绪条件。
- 故障转移路由只有 TTL 让客户端快速迁移时才有帮助。
- 管理应放在托管会话访问后，而不是开放端口。
