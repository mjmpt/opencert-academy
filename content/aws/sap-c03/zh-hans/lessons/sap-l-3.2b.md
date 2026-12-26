---
id: sap-l-3.2b
exam: sap-c03
exam_version: exam guide for SAP-C03 (no version number or date shown on the guide pages read)
objective_ids:
- sap-3.2
lang: zh-hans
title: 网络成本架构模式：中心化出口、检查与端点放置
summary: 一刀切中心化让每流为少数需要的检查付费。 网关端点是 S3 与 DynamoDB 便宜正确路径。 接口端点按区小时加处理收费。 流分类是核心网络成本架构技能。 成本归因证明设计规则是否顶住用量。
origin: ai-draft
sources:
- url: https://docs.aws.amazon.com/vpc/latest/tgw/how-transit-gateways-work.html
  title: How AWS Transit Gateway works (Amazon VPC)
  checked: 2026-12-10
  expect:
  - transit gateway
- url: https://docs.aws.amazon.com/vpc/latest/userguide/vpc-nat-gateway.html
  title: NAT gateways (Amazon VPC)
  checked: 2026-12-10
  expect:
  - nat gateway
- url: https://docs.aws.amazon.com/vpc/latest/userguide/vpc-endpoints.html
  title: VPC endpoints and PrivateLink concepts (Amazon VPC)
  checked: 2026-12-10
  expect:
  - vpc endpoints
  - privatelink
- url: https://docs.aws.amazon.com/vpc/latest/privatelink/concepts.html
  title: AWS PrivateLink concepts (Amazon VPC)
  checked: 2026-12-10
  expect:
  - privatelink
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
一家受监管集团迫使每 VPC 出口经中心账户防火墙。延迟和 NAT 处理成本攀升，开发团队抱怨批准包下载穿越三区，后期评审发现 S3 流量也发夹经检查路径。您需要一种网络成本设计：政策要求处保留强制检查，停止为应本地留或走 AWS 服务路径的流量付中转账。
:::

## 核心知识

### 中心化出口取舍

带共享服务 VPC 中防火墙或 NAT 的中转网关中心集中检查，给一个政策点、一致日志和更简审计。成本是中转网关数据处理、服务许多辐条区的 NAT 小时和处理集中、辐条流量发夹到远方检查区时跨区转移，和添跳转和设备处理造成的延迟。中转网关附加设备模式使返回流量经同一有状态设备，这正确性要求而延迟买单。成本随量扩展，因此控制平面便宜的中心设计，对数据平面流量可成为最大网络行项。

设计问题是哪些流真需要中心检查。生产工作负载互联网出口、管理路径和不可信下载通常需要。经端点的 AWS 服务流量不需要互联网检查。VPC 内层流量不需要为防火墙离网。经主干到已知 AWS 目的地的复制走自有政策。路由前按目的地分段流，是成本架构技能，并把一刀切中心路径转为针对性检查，而其他一切保留本地路径。

检查架构还与故障域相互作用，成本评审会漏掉。按正常出口定尺寸的中心防火墙集群，在区撤离幸存区发夹额外流量时可成瓶颈，把区事件转为检查容量事件。按幸存负载定检查路径尺寸，同计算容量余量分析一属。路由表设计错误是更安静风险，一条更具体路由把端点流量尽管预期端点路径却送经中心，账单数周后揭示错误。经按路由结果标记的流日志持续验证，加每 VPC 中转和 NAT 处理成本告警，在路径退化还是配置缺陷而非审计发现时捕捉。DNS 增加第三层，因为把 AWS 服务名经本地 DNS 解析器规则可既泄漏查询又绕过端点路径。成熟网络成本设计因此实证验证路径，每 VPC 对路径计量告警，并在幸存情形评审检查容量，把数据平面当治理系统而非静态图。

### 作为成本和政策设计的端点放置

接口 VPC 端点按端点按区按小时加每 GB 数据处理收费，因此每 VPC 每区默认放置会给全环境加固定税。S3 和 DynamoDB 网关端点以路由表项避开该模式，是这两服务正确默认。内部应用 PrivateLink 端点服务遵循提供者出资端点网卡的提供者与消费者经济。端点策略可限制某端点可到达哪些主体和资源，这政策收益有时证明接口端点成本合理，适用于 KMS、STS 和 S3 控制路径等敏感服务。

放置遵循流量本地性。单区接口端点私为该区实例服务，他区客户端跨区或经自有端点到达，取决于 DNS 和路由设计。每区复制端点以小时成本买本地性和区故障容忍。中心端点留在经中转网关到达的共享服务 VPC，可减少端点数并集中处理费，带延迟和传递路由含义。考试期待考生对实际流比较端点过路费与 NAT 处理和互联网出口，而非原则性处处或哪也不放端点。

### 尊重流量类的检查设计

成熟模式流量分类为不同路径类。AWS 服务流量在 VPC 内用网关或接口端点，永不碰 NAT 或防火墙检查。生产互联网出口用区级 NAT，流类要求处才中心检查，或规模证实时每区防火墙端点。层间东西向流量留在 VPC 安全组内。管理流量经受检跳板路径。混合流量经中转网关 Direct Connect 或 VPN 附加，路由表分段每类。

Cloud WAN 和基于 Gateway Load Balancer 的检查把设备插入定义路径，第三方检查功能强制时有帮助。Route53 Resolver DNS 防火墙规则可在连接尝试前阻断已知恶意域名，便宜减少出口尝试。成本可观测验证设计：按子网 NAT 处理 GB、中转网关处理、端点处理和跨可用区量，各自标记或可归因，使退化按 VPC 可见。专业答平衡强制检查要求与流分类，并以成本数据证明只有政策在乎的流付中转账。

## 实践运作方式

分类流，AWS 服务流量留在端点，只检查政策要求的出口类。命令块以限制性策略形态为敏感服务创建接口端点。

```bash
aws ec2 create-vpc-endpoint --vpc-id vpc-0123456789abcdef0 --vpc-endpoint-type Interface --service-name com.amazonaws.us-east-1.kms --subnet-ids subnet-111aaa,subnet-222bbb --security-group-ids sg-0123456789abcdef0 --region us-east-1
```

步骤 1：按目的地类分类流：AWS 服务、互联网出口、VPC 内层、混合站点、管理路径。每类记录所需检查、允许路径和将收的计量。

步骤 2：处处把 AWS 服务流量移到 S3 与 DynamoDB 网关端点，接口端点只用于政策或隐私要求的服务，延迟要求处按区放置。

步骤 3：互联网出口保留区级 NAT，生产出口经监管机构要求检查路径，彻底从该路径移除 S3 与 DynamoDB 流量。以流日志确认私有子网 S3 调用不再碰 NAT 或防火墙。

步骤 4：以成本标签仪表化每 VPC NAT 处理 GB、中转处理和端点处理，对增长告警，随新服务改变流量类季度评审中心路径。

### 对比

| 流量类 | 推荐路径 | 成本理由 |
| --- | --- | --- |
| 私有子网 S3 与 DynamoDB | 网关 VPC 端点 | 无端点小时税且无 NAT 处理 |
| 敏感 AWS 服务控制路径 | 带策略接口端点 | 隐私和政策证明小时加处理 |
| 生产互联网出口 | 区级 NAT，需要处检查 | 只出口类付处理 |
| 东西向层流量 | VPC 安全组内 | 无中转或检查税 |
| 专线混合复制 | Direct Connect 附加 | 转移待遇不同于互联网出口 |

:::predict 中央检查 VPC 处理了大多数对外流量，但账单显示 NAT 处理量很高，私有工作负载也反复访问 S3。网络团队应先评估什么？
将必要的互联网出口与服务流量分开，量化各自的流量和路径，并在适当情况下评估 S3 网关端点。保留需要检查的流量，在变更共用路由之前比较调整后的数据路径与实测处理量。
:::

:::warning 常见误区
- 包括 AWS 服务调用在内一切迫经中心检查。
- 无流需求每 VPC 每区放接口端点。
- 一共享网关省 NAT 小时成本，跨区转移付更多。
- 防火墙检查 S3 流量，增加延迟和处理成本。
- 中心化出口而无逐 VPC 成本归因证明哪流付费。
:::

:::exam-lens 考试重点
- 选路径和检查前先分类流。
- AWS 服务流量留在端点，避开 NAT 路径。
- 接口端点过路费只在隐私或政策要求处付。
- 检查强制出口类，其他本地类放行。
- 逐 VPC 归因 NAT、中转和端点处理以便评审。
:::

## 总结

- 一刀切中心化让每流为少数需要的检查付费。
- 网关端点是 S3 与 DynamoDB 便宜正确路径。
- 接口端点按区小时加处理收费。
- 流分类是核心网络成本架构技能。
- 成本归因证明设计规则是否顶住用量。
