---
id: sap-l-1.4c
exam: sap-c03
exam_version: exam guide for SAP-C03 (no version number or date shown on the guide pages read)
objective_ids:
- sap-1.4
lang: zh-hans
title: 规模连接：Transit Gateway、PrivateLink 与中心辐射设计
summary: Transit Gateway 是带分段路由表的中心路由器。 对等连接只连配对，永不传递路由。 PrivateLink 经端点提供私有提供者与消费者访问。 网关端点经路由表服务 S3 和 DynamoDB。 中心网络中路由表设计决定谁能到达谁。
origin: ai-draft
sources:
- url: https://docs.aws.amazon.com/vpc/latest/tgw/how-transit-gateways-work.html
  title: How AWS Transit Gateway works (Amazon VPC)
  checked: 2026-12-10
  expect:
  - transit gateway
- url: https://docs.aws.amazon.com/vpc/latest/privatelink/concepts.html
  title: AWS PrivateLink concepts (Amazon VPC)
  checked: 2026-12-10
  expect:
  - privatelink
- url: https://docs.aws.amazon.com/vpc/latest/userguide/vpc-endpoints.html
  title: VPC endpoints and PrivateLink concepts (Amazon VPC)
  checked: 2026-12-10
  expect:
  - vpc endpoints
  - privatelink
- url: https://docs.aws.amazon.com/directconnect/latest/UserGuide/Welcome.html
  title: What is Direct Connect (AWS)
  checked: 2026-12-10
  expect:
  - direct connect
- url: https://docs.aws.amazon.com/ram/latest/userguide/what-is.html
  title: AWS Resource Access Manager (AWS)
  checked: 2026-12-10
  expect:
  - resource access manager
  - ram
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
一个集团在三个账户中增长到 40 个 VPC。工程师手工添加 VPC 对等连接，直到无人能画出网络，某些 VPC 配对无法通信，因为对等连接不传递，一个共享报表数据库必须从每个 VPC 可达，却不能公开暴露。您需要一种可扩展、分段账户，并从许多网络提供私有服务访问的中心设计。
:::

## 核心知识

### Transit Gateway 作为区域中心路由器

AWS Transit Gateway 是区域虚拟路由器，附加 VPC、VPN 连接、Direct Connect 网关和 Connect 附加，并用中转网关路由表在它们之间路由。每附加关联一张路由表，路由可从 VPC 路由表传播或静态添加。多张路由表造成类似虚拟路由表的分段，使同一中心上生产附加可与开发附加隔离。单个中心取代对等连接网状结构，每辐条只需一次附加，路由变更在一个地方发生。中心经 AWS Resource Access Manager 共享时，附加跨账户工作，这正是中心网络账户服务工作负载账户的方式。

Transit Gateway 并非无设计工作。ECMP 和 MTU 行为、供有状态设备对称检查的设备模式，以及路由传播范围，都须设计而非接受默认值。路由只在预期处传播，连接一切的默认路由表会以中心之名重现扁平网络。跨 Region 的区际对等连接在 AWS 主干上连接不同 Region 的中转网关。考试把这种中心模型与对等连接对比：对等连接是无传递路由的直接配对链路，中转网关则提供带中心路由治理的传递中心路由。

### VPC 对等连接限制及何时对等仍合适

VPC 对等连接把两个 VPC 相连，使其实例可经私有地址通信，如同同一网络。每端管理自身路由，每对只有一个对等连接，且无传递：与中心 VPC 对等的 VPC A，无法经中心到达第三个 VPC，除非第三个单独对等。互联网网关、NAT 等边缘路由路径不能经对等链路穿过到对等 VPC。对等连接仍适合少数稳定配对，例如同一团队拥有的两个 VPC，有直接流量需求且无中心治理要求。

场景中的故障模式是大规模治理。40 个 VPC 意味着数百可能配对，每个 VPC 路由表都须手工维护，事故期间出现非传递性意外。那正是中转网关值得其费用和路由表复杂度的时点。正确的考试答案写明决定因素：VPC 数量、传递路由需求、分段要求，以及谁拥有路由变更。为大环境因每链路更简单而选对等连接，忽视链路和路由编辑的二次增长。

### PrivateLink 从许多网络私有访问服务

PrivateLink 把服务暴露在 VPC 端点服务之后，该服务由提供者子网中弹性网卡支撑，消费者在自有 VPC 创建以该服务为目标的接口 VPC 端点。流量在消费者与提供者间留在 AWS 主干，不经互联网穿越、无公共 IP、无 NAT 路径。同一机制服务 AWS 服务和第三方服务，包括共享会计服务，或 SaaS 提供商经 PrivateLink 前置、基于负载均衡器的内部应用。端点接口上的端点策略和安全组控制哪些主体和端口可连接。

PrivateLink 解决提供者与消费者访问，这与中心路由是不同形状。有了 PrivateLink，每个消费者 VPC 建自有端点，提供者不路由消费者网络，DNS 名称解析为消费者 VPC 中的端点地址。这适合 SaaS 访问、向许多 VPC 提供的共享内部服务，以及流量绝不能穿越互联网的受监管访问。Amazon S3 和 DynamoDB 的网关端点是更简单的同胞机制：路由表项把服务流量送经 AWS 网络内的网关端点，无端点网卡、无接口端点那样的小时端点费用模式。混淆网关端点与接口端点，或与任一中转路由混淆，是标准考试陷阱。

## 实践运作方式

把辐条 VPC 附加到网络账户的中转网关，路由表分段，并经 PrivateLink 发布共享数据库服务，供不得路由到中心的消费者 VPC 使用。命令块创建中转网关 VPC 附加。

```bash
aws ec2 create-transit-gateway-vpc-attachment \
  --transit-gateway-id tgw-0123456789abcdef0 \
  --vpc-id vpc-0123456789abcdef0 \
  --subnet-ids subnet-111aaa,subnet-222bbb \
  --options ApplianceModeSupport=disable
```

步骤 1：在网络账户创建中转网关，经 Resource Access Manager 共享给工作负载账户。先决定路由表分段：生产、非生产和共享服务表，每附加分别关联，传播只在设计预期可达处。

步骤 2：在每个辐条所服务的区至少一个子网附加每个辐条 VPC，检查需对称路由处有意设定设备模式，并在每个 VPC 路由表把辐条路由加到中转网关，最具体前缀在前。

步骤 3：替换手工对等网状结构。只为有文档的直接配对需求保留对等连接，移除陈旧对等路由，使旧路径不能绕过中心分段。

步骤 4：把共享数据库服务发布为端点服务。在消费者 VPC 创建接口端点，端点策略仅限消费者账户，并从消费者实例验证服务私有解析且不涉及互联网路由。

### 对比

| 机制 | 拓扑 | 选择时机 |
| --- | --- | --- |
| VPC 对等连接 | 直接配对、无传递 | 少数稳定 VPC 配对，各有一次直接需求 |
| Transit Gateway | 带路由表的中心辐射 | 许多 VPC 需传递分段路由 |
| PrivateLink 接口端点 | 提供者服务到许多消费者 VPC | 无路由的私有 SaaS 或共享服务访问 |
| S3 与 DynamoDB 网关端点 | 路由表项到两项 AWS 服务 | S3 或 DynamoDB 流量须避开互联网路径 |
| Direct Connect 或 VPN 附加 | 本地网络加入中心 | 混合站点需像 VPC 一样经中心路由 |

### 案例复盘：审慎选择中心路由和服务暴露方式

当 VPC 数量达到 40 时，手工搭建全互联网格会带来不断增长的运维负担，每增加一对 VPC 都要处理新连接，而且对等连接不支持传递路由。Transit Gateway 可以集中管理连接和路由表分段，但只有在路由表明确规定预期边界时，这个中心才有用。将生产、非生产和共享服务划分为不同的路由域，记录哪些连接关联到各路由表，以及哪些路由通过传播获得或显式添加。只有在替代路径通过测试后，才移除过期的对等连接路由，否则清理操作可能造成故障。报告数据库的需求不同：使用者需要私下连接到提供方的一项服务，而不是广泛访问提供方 VPC 的 IP 地址。发布端点服务，并为指定的使用方账户批准接口端点，同时将端点策略限定在这些账户范围内。从有代表性的使用方 VPC 测试，并确认未获批准的账户无法连接。检查流日志和连接路由表，查找非预期路径。这样可以将 Transit Gateway 的网络转发职责与 PrivateLink 的特定服务访问控制区分开来，并为网络团队提供可重复使用的接入清单，避免再增加手工对等连接。

:::predict 四十个 VPC 需要分段互连，同时每个账户都需要私下访问一个报告数据库，且不能普遍访问提供方 VPC；应审核什么设计？
使用 Transit Gateway 路由表分段转发型 VPC 连接，并通过端点服务公开报告服务，配置已批准的接口端点和范围受限的端点策略。验证有代表性的路由和使用方访问；只有替代路径通过连通性检查后，才移除旧的对等连接路径。
:::

```oca-lab
{
  "id": "sap-c03-transit-private-service-review",
  "type": "branch",
  "title": "扩展 VPC 网络，同时保持报告访问的私有性",
  "start": "first",
  "nodes": {
    "first": {
      "prompt": "四十个 VPC 之间存在未记录的对等连接网格，新账户需要分段互连。首先应采取哪项设计措施？",
      "choices": [
        {
          "label": "补齐所有缺少的 VPC 对等连接，并依赖网格转发流向其他 VPC 的流量。",
          "verdict": "avoid",
          "outcome": "网格会越来越难以运维，而且仍然无法通过对等连接实现传递路由。",
          "explain": "VPC 对等连接是两个 VPC 之间的直接连接，不支持传递路由。增加单独的对等连接既不能形成可扩展的路由中心，也不能明确安全域。"
        },
        {
          "label": "在连接分支 VPC 之前，先为生产、非生产和共享服务定义 Transit Gateway 路由表域。",
          "verdict": "best",
          "outcome": "中心网络从明确且可审核的路由边界开始，后续每个账户加入时都可以据此检查。",
          "explain": "Transit Gateway 支持中心辐射式路由，但路由表关联和传播决定分段效果。迁移现有路径之前先设定这些规则。",
          "next": "second"
        }
      ]
    },
    "second": {
      "prompt": "共享报告数据库应向获批准的使用方 VPC 提供服务，同时避免广泛暴露提供方网络。应如何提供这项服务？",
      "choices": [
        {
          "label": "将每个使用方到提供方 VPC 的路由都传播过去，并允许访问提供方所有子网目标。",
          "verdict": "avoid",
          "outcome": "这条路由授予的网络访问范围超出了单项报告服务的需求。",
          "explain": "需求是访问特定服务，而不是访问整个网络。使用端点服务，并验证只有获批准的使用方端点可以连接。"
        },
        {
          "label": "发布端点服务，为指定账户批准接口端点，并使用范围受限的端点策略。",
          "verdict": "best",
          "outcome": "使用方获得私有的特定服务访问能力，同时提供方 VPC 不会作为一般路由网络暴露。",
          "explain": "PrivateLink 无需向提供方 VPC 开放广泛路由，即可为使用方提供私有服务访问。审批和策略范围用于限制可使用该服务的对象。"
        }
      ]
    }
  }
}
```

:::warning 常见误区
- 假定对等连接传递，经已对等中心 VPC 路由辐条到辐条流量。
- 把每个附加放进同一默认中转网关路由表，连接一切到一切。
- 本可用 S3 网关端点路由项满足需求，却建接口端点。
- 共享中转网关却不在生产与非生产账户间做路由分段。
- 忘记中转网关附加每区一个子网，破坏区本地可达性。
:::

:::exam-lens 考试重点
- 许多 VPC 需要带中心分段的传递路由时用 Transit Gateway。
- 对等连接保留给少数直接配对，并说明其非传递限制。
- 用 PrivateLink 无中心路由向许多消费者 VPC 私有提供服务。
- 用网关端点处理 VPC 路由表内的 S3 和 DynamoDB 服务流量。
- 把中转网关路由表设计为网络策略，而不是事后补充。
:::

## 总结

- Transit Gateway 是带分段路由表的中心路由器。
- 对等连接只连配对，永不传递路由。
- PrivateLink 经端点提供私有提供者与消费者访问。
- 网关端点经路由表服务 S3 和 DynamoDB。
- 中心网络中路由表设计决定谁能到达谁。
