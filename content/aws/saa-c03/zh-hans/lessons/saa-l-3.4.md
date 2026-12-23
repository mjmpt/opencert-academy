---
id: saa-l-3.4
exam: saa-c03
exam_version: "exam guide revision 1.1 (2026-10-29)"
objective_ids: [saa-3.4]
lang: zh-hans
title: "网络架构设计：VPC 布局、IP 编址、路由、对等连接与 Transit Gateway"
summary: "规划地址空间，并双向追踪 VPC peering 或 Transit Gateway 连接中的流量。"
origin: ai-draft
sources:
  - url: https://docs.aws.amazon.com/vpc/latest/userguide/vpc-cidr-blocks.html
    title: "VPC CIDR blocks"
    checked: 2026-12-23
    expect: ["cidr block", "overlap"]
  - url: https://docs.aws.amazon.com/vpc/latest/userguide/subnet-sizing.html
    title: "Subnet CIDR blocks"
    checked: 2026-12-23
    expect: ["first four ip addresses", "last ip address"]
  - url: https://docs.aws.amazon.com/vpc/latest/userguide/route-tables-priority.html
    title: "How VPC route priority works"
    checked: 2026-12-23
    expect: ["longest prefix match", "static routes"]
  - url: https://docs.aws.amazon.com/vpc/latest/peering/vpc-peering-basics.html
    title: "How VPC peering connections work"
    checked: 2026-12-23
    expect: ["transitive peering", "limitations"]
  - url: https://docs.aws.amazon.com/vpc/latest/tgw/tgw-transit-gateways.html
    title: "Transit gateways in AWS Transit Gateway"
    checked: 2026-12-23
    expect: ["route table", "route propagation"]
  - url: https://docs.aws.amazon.com/vpc/latest/tgw/tgw-vpc-attachments.html
    title: "Amazon VPC attachments in AWS Transit Gateway"
    checked: 2026-12-23
    expect: ["availability zone", "attachment"]
  - url: https://docs.aws.amazon.com/cli/latest/reference/ec2/describe-route-tables.html
    title: "AWS CLI reference: ec2 describe-route-tables"
    checked: 2026-12-23
    expect: ["--filters", "destinationcidrblock"]
review:
  expert: { by: "", date: "" }
  second: { by: "", date: "" }
status: draft
---

:::brief 共享服务在一个 VPC 中可用，在另一个 VPC 中却失败
一家零售商为新应用和测试环境新增了 VPC。两个环境都需要访问现有的内部计费服务，但彼此仍须隔离。测试应用迁移到新子网后，DNS 仍能解析计费端点，客户端却无法完成请求。变更工单要求设计可扩展的连接方案，并证明返回流量能够到达应用。
:::

## 创建附件前先预留地址空间

为需要互联的 VPC 以及计划路由到的本地网络选择互不重叠的 CIDR 网段。使用 Amazon VPC IP Address Manager，或由中央团队维护的计划，跟踪分配和增长空间。一个子网属于一个 AZ。若某层需要承受 AZ 故障，应将其划分到不同 AZ，并为扩容、负载均衡器接口、VPC endpoint 以及短期并行运行的两个版本预留地址。记录每层所需的私有子网，并明确其路由表。

公有子网具有用于互联网流量的 Internet Gateway 路由。实例还需要适当的地址和网络控制，才能与外部对端通信。若路由和出口设计允许，私有子网可通过 NAT Gateway 访问获准的外部 IPv4 目标。数据库子网可使用仅允许访问所需网络的独立路由表。对于标准 AWS IPv4 子网，AWS 保留每个子网的前四个地址和最后一个地址。IPv4 `/26` 包含 64 个地址，其中 59 个可分配。即使实例配额充足，可用接口地址数量仍可能决定发布能否进行。

这家零售商可为应用 VPC 选择 `10.40.0.0/16`，为计费 VPC 选择 `10.60.0.0/16`，并为测试环境预留不同网段。划分应用子网时要给未来层级留下空间。记录每个地址范围的负责人，以及哪些网段可以出现在共享路由枢纽中。两个 VPC 隔离时，重叠网段可能暂时没有影响；连接后，路由无法可靠判断目标地址属于哪一个 VPC。若枢纽附件涉及重叠 CIDR，应先规划重新编号或服务级访问。

本练习改编自 [AWS 子网大小指南](https://docs.aws.amazon.com/vpc/latest/userguide/subnet-sizing.html) 中的地址保留规则。私有子网和发布计划均为示例，不会创建 AWS 资源。

```oca-lab
{
  "id": "saa-l-3-4-vpc-addresses",
  "type": "subnet",
  "title": "检查 AWS 子网的地址容量",
  "prompt": "发布计划使用标准 AWS IPv4 子网 10.40.10.0/26。计算可分配的地址数量和可用范围。",
  "trademark": "Amazon VPC 和 AWS 是 Amazon.com, Inc. 或其关联公司的商标。OpenCert Academy 与 AWS 无关联。",
  "cidr": "10.40.10.0/26",
  "questions": [
    {
      "field": "usable",
      "label": "可分配的 IPv4 地址数",
      "answer": "59",
      "explain": "/26 包含 64 个地址。AWS 保留前四个和最后一个地址，因此剩余 59 个。"
    },
    {
      "field": "first",
      "label": "第一个可分配的 IPv4 地址",
      "answer": "10.40.10.4",
      "explain": "此子网中以 .0、.1、.2 和 .3 结尾的地址均为保留地址。"
    },
    {
      "field": "last",
      "label": "最后一个可分配的 IPv4 地址",
      "answer": "10.40.10.62",
      "explain": "子网到 10.40.10.63 结束。AWS 保留最后一个地址，因此最后一个可分配地址是 .62。"
    }
  ]
}
```

如果某个 AZ 的子网目前有 44 个接口占用地址，剩余 15 个可用地址必须同时满足新实例组和并发创建接口的需要。如果在删除旧接口之前先添加 18 个接口，子网会短缺 3 个地址。应在变更窗口前调整资源放置或分阶段发布。验证报告应使用实际子网可用地址和发布顺序。

## 选择符合拓扑的连接模型

| 需求 | 设计 | 验证内容 |
|---|---|---|
| 两个 VPC 需要直接私有通信 | VPC peering | 对等连接已接受，双方路由表都有相应路由 |
| 多个 VPC 需要区域级路由枢纽 | AWS Transit Gateway | 子网到枢纽的路由，以及枢纽上正确的路由表和附件 |
| 应用团队需要共享一个服务，同时保持网络隔离 | 评估 AWS PrivateLink | 配置 endpoint 和服务，无需路由整个应用 VPC CIDR |
| 一个 VPC 需要访问两个对等方 | 建立两个独立对等连接，或采用支持中转的路由设计 | 确认实际存在的路径，尤其是对端充当中间节点时 |

VPC peering 是一对一连接。若应用 VPC 与计费 VPC 对等，计费 VPC 又与测试 VPC 对等，这并不会建立应用 VPC 经计费 VPC 到测试 VPC 的路由。使用枢纽时，附件会关联到一张 Transit Gateway 路由表。关联的路由表决定从该附件进入的流量如何转发。路由传播则控制该附件的路由向哪些 Transit Gateway 路由表发布。这两种控制可以不同。若生产和测试需要共享部分服务、但不能拥有彼此的通用路由，应使用独立路由表。

为 VPC attachment 选择需要 Transit Gateway 连通性的 AZ 中的附件子网。检查源 VPC 子网路由、源附件关联的 Transit Gateway 路由表，以及接收端 VPC 子网中供返回流量使用的路由。源子网上有匹配目标的路由只是第一步。如果返回流量进入的 Transit Gateway 路由表不同，该表也必须包含返回目标路由。应从每个预期子网进行测试，因为 VPC 主路由表中的路由未必适用于某个子网实际关联的路由表。

## 只读检查子网路由

[AWS CLI 路由表示例](https://docs.aws.amazon.com/cli/latest/reference/ec2/describe-route-tables.html#examples) 使用 `describe-route-tables` 查看路由元数据。下面的只读命令适配一个现有 sandbox 路由表，并投影路由和子网关联。请替换示例路由表 ID 和 Region。

```bash
aws ec2 describe-route-tables --region eu-west-1 \
  --route-table-ids rtb-0123456789abcdef0 \
  --query 'RouteTables[0].{VPC:VpcId,Subnets:Associations[].SubnetId,IPv4:Routes[?DestinationCidrBlock!=null].{Destination:DestinationCidrBlock,TransitGateway:TransitGatewayId,State:State}}' \
  --output json
```

在模拟中，假定应用子网的路由表包含一条经 Transit Gateway 到 `10.60.0.0/16` 的路由，以及一条用于普通出口的 `0.0.0.0/0` 路由。发往 `10.60.20.15` 的数据包匹配更具体的 `/16`。AWS 通常选择最长前缀匹配。若另有一条指向 `10.60.20.0/24` 的更具体路由，它优先级更高，可能会改道该服务流量。检查路由状态和目标。如果子网没有显式关联，还要检查 VPC 主路由表。另一个子网使用的路由表看起来正确，并不代表测试端点也在使用它。

如果源子网能够路由到计费 VPC，而计费子网没有返回 `10.40.0.0/16` 的路由，单向检查路由表可能看似正确，连接仍会超时。检查计费 VPC 路由表和其附件关联的 Transit Gateway 路由表。绘制两个方向的路径，并标出流量进入枢纽时使用的关联路由表。确认客户端实际经过的路径后，再检查安全规则。若服务名称会解析到多个地址，还应单独核对服务可达性。

从每个预期应用子网中的客户端开始验收。解析服务名称，将目标地址与路由进行对照，并验证一条预期的计费请求。若仅测试子网失败，应将其实际路由表关联和返回路由与正常工作的应用子网进行比较。随后检查目标应用流量所需的安全组规则和子网网络 ACL。记录源子网、目标地址、接口或附件以及成功的应用响应。关闭变更前，确认只有获准的通信路径可用。

:::exam-lens 双向追踪路由选择
地址规划决定哪些网络可以连接。Peering 连接一对 VPC，而 Transit Gateway 可作为带隔离能力的路由枢纽。沿实际源子网关联逐跳检查目标查找，再追踪返回客户端的路径。网络路由可达性与子网容量应分别验证。
:::
