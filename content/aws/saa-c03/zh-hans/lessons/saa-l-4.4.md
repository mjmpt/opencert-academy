---
id: saa-l-4.4
exam: saa-c03
exam_version: "exam guide revision 1.1 (2026-10-29)"
objective_ids: [saa-4.4]
lang: zh-hans
title: "成本优化的网络：NAT Gateway、VPC endpoint、数据传输与 CloudFront"
summary: "追踪计费数据路径，选择 endpoint 和出口设计，并在满足服务可用性要求的同时核实节省。"
origin: ai-draft
sources:
  - url: https://aws.amazon.com/vpc/pricing/
    title: "Amazon VPC pricing"
    checked: 2026-12-23
    expect: ["regional nat gateway pricing", "data processing"]
  - url: https://docs.aws.amazon.com/vpc/latest/userguide/nat-gateways-regional.html
    title: "Regional NAT gateways for automatic multi-AZ expansion"
    checked: 2026-12-23
    expect: ["regional nat gateway", "automatic mode"]
  - url: https://docs.aws.amazon.com/vpc/latest/privatelink/gateway-endpoints.html
    title: "Gateway endpoints"
    checked: 2026-12-23
    expect: ["no additional charge", "dynamodb"]
  - url: https://aws.amazon.com/privatelink/pricing/
    title: "AWS PrivateLink pricing"
    checked: 2026-12-23
    expect: ["interface endpoint pricing", "data processing"]
  - url: https://docs.aws.amazon.com/cli/latest/reference/ec2/describe-vpc-endpoints.html
    title: "AWS CLI reference: describe-vpc-endpoints"
    checked: 2026-12-23
    expect: ["vpcendpointtype", "routetableids"]
  - url: https://docs.aws.amazon.com/cli/latest/reference/ec2/describe-route-tables.html
    title: "AWS CLI reference: ec2 describe-route-tables"
    checked: 2026-12-23
    expect: ["destinationprefixlistid", "natgatewayid", "state"]
  - url: https://docs.aws.amazon.com/vpc/latest/privatelink/vpc-endpoints-s3.html
    title: "Gateway endpoints for Amazon S3"
    checked: 2026-12-23
    expect: ["route tables", "prefix list", "gateway endpoint"]
  - url: https://aws.amazon.com/cloudfront/pricing/
    title: "Amazon CloudFront pricing"
    checked: 2026-12-23
    expect: ["pay-as-you-go", "flat-rate"]
  - url: https://docs.aws.amazon.com/cost-management/latest/userguide/ce-what-is.html
    title: "Analyzing costs with AWS Cost Explorer"
    checked: 2026-12-23
    expect: ["cost explorer", "usage"]
review:
  expert: { by: "", date: "" }
  second: { by: "", date: "" }
status: draft
---

:::brief 内部数据移动出现在网络账单上
一家出版公司在三个 AZ 中运行渲染工作进程。它们的大部分视频输入来自同一 Region 的 S3，结果则发送给第三方服务。网络报告显示 NAT 处理和跨 AZ 数据传输。变更工单要求消除不必要的中转，在 AZ 故障时保持出口可用，并验证变更是否减少了实际计费用量。
:::

## 修改拓扑前先追踪字节

确定流量来源、目标和下一跳。同一批字节可能同时产生网络服务处理费和跨边界传输费。例如，私有工作进程经 NAT Gateway 上传到 S3，即使常规同 Region 传输免费，也可能产生 NAT 处理费。若跨 AZ 将流量送到分区 NAT，还会产生独立费用。给资源加标签，并在 Cost Explorer 中按服务、Region、用量类型和时间拆分数据。将账单与流量观测和复制作业字节数比较，因为输入文件增大或批处理重放也可能看起来像拓扑回归。

| 流量 | 可评估方案 | 成本或可用性注意事项 |
|---|---|---|
| EC2 工作进程访问 Region 中受支持的 S3 或 DynamoDB endpoint | VPC gateway endpoint | 符合条件的服务流量不经 NAT 处理，且 gateway endpoint 不额外收费 |
| 私有访问其他受支持 AWS 服务 | Interface VPC endpoint | 检查每 AZ 的 endpoint 小时数、处理字节和数据传输 |
| IPv4 出口访问合作方公共服务 | 合适的 NAT Gateway 或现有获准出口 | 核对 NAT 小时、处理、传输和冗余 |
| 分发公开且可复用的资源 | 使用适当缓存策略的 CloudFront | 比较请求和传输用量、缓存行为及适用方案 |
| 本地环境与 AWS 之间的大量流量 | Direct Connect、VPN 或其他合适传输方案 | 比较连接成本、传输量、冗余容量和交付时限 |

指向 S3 gateway endpoint 的路由应用于关联的路由表。AWS 托管的前缀列表路由可承载受支持 Region 的服务流量。其他目标的请求可以继续使用原有路由。检查 endpoint policy 和 bucket 权限，确保渲染工作进程拥有所需操作权限。Gateway endpoint 适用于受支持的 VPC 来源。如果需求包括从本地网络或不支持 gateway endpoint 访问路径的连接访问，应评估其他 endpoint 类型。

Interface endpoint 可避免受支持 API 流量经过 NAT，也可满足私有访问要求，是否更便宜需要单独评估。[AWS PrivateLink 定价指南](https://aws.amazon.com/privatelink/pricing/) 介绍每 AZ endpoint 小时和数据处理费用。为多个 VPC 中的许多服务分别部署 endpoint，成本可能高于预期。将 endpoint 数量、AZ 放置、处理字节和额外传输费与基线比较。选择时要考虑依赖项可达性和策略行为，不能只看标称数据费。

## 检查渲染工作进程实际使用的 endpoint

[AWS CLI endpoint 示例](https://docs.aws.amazon.com/cli/latest/reference/ec2/describe-vpc-endpoints.html#examples) 使用 `describe-vpc-endpoints` 查看 VPC 中的 endpoint。[路由表 CLI 参考](https://docs.aws.amazon.com/cli/latest/reference/ec2/describe-route-tables.html) 说明 `describe-route-tables` 以及路由目标、下一跳、状态和关联字段。[S3 gateway endpoint 指南](https://docs.aws.amazon.com/vpc/latest/privatelink/vpc-endpoints-s3.html) 说明关联路由表会收到指向 gateway endpoint 的服务前缀列表路由。下面的只读终端练习将这些文档命令改编到现有 sandbox endpoint 和两个模拟渲染工作进程。fixture ID、路由表关联和输出仅为示例，不是真实资源。

第一个里程碑确认 `VpcEndpointType`、状态和 `RouteTableIds`。第二个里程碑检查每个工作进程子网实际关联的路由表。路由投影保留 `DestinationPrefixListId` 和 `DestinationCidrBlock`，以及 `GatewayId`、`NatGatewayId` 和 `State`。这样可以在同一张表中看到 S3 服务路由和默认出口路由。

```oca-lab
{
  "id": "saa-l-4-4-s3-route-path-audit",
  "type": "terminal",
  "title": "追踪渲染工作进程到 S3 的路由",
  "prompt": "检查 S3 gateway endpoint 以及两个渲染子网的实际路由。找出为什么一个工作进程仍通过 NAT 发送流量。所有命令均为只读；资源和输出均为模拟数据。",
  "promptText": "aws-readonly$",
  "hostTitle": "AWS CLI v2 | VPC 路由审计",
  "envBadge": "只读模拟 | eu-west-1",
  "welcome": "模拟 AWS CLI。ID 和响应是训练 fixture，不是真实资源。列出的命令均为只读。",
  "helpText": "点击提示可查看当前里程碑的确切命令。本实验仅模拟 describe-vpc-endpoints 和 describe-route-tables。",
  "trademark": "Amazon VPC、Amazon S3 和 AWS 是 Amazon.com, Inc. 或其关联公司的商标。OpenCert Academy 与 AWS 无关联。",
  "commands": {
    "aws ec2 describe-vpc-endpoints --region eu-west-1 --vpc-endpoint-ids vpce-0123456789abcdef0 --query 'VpcEndpoints[0].{Endpoint:VpcEndpointId,Service:ServiceName,Type:VpcEndpointType,State:State,RouteTables:RouteTableIds}' --output json": "{\n  \"Endpoint\": \"vpce-0123456789abcdef0\",\n  \"Service\": \"com.amazonaws.eu-west-1.s3\",\n  \"Type\": \"Gateway\",\n  \"State\": \"available\",\n  \"RouteTables\": [\n    \"rtb-0123456789abcdef0\",\n    \"rtb-0fedcba9876543210\"\n  ]\n}",
    "aws ec2 describe-route-tables --region eu-west-1 --route-table-ids rtb-0123456789abcdef0 rtb-0abc1234def567890 --query 'RouteTables[].{RouteTable:RouteTableId,VPC:VpcId,Associations:Associations[].{Subnet:SubnetId,Main:Main},Routes:Routes[].{CIDR:DestinationCidrBlock,PrefixList:DestinationPrefixListId,Gateway:GatewayId,NAT:NatGatewayId,State:State}}' --output json": "[\n  {\n    \"RouteTable\": \"rtb-0123456789abcdef0\",\n    \"VPC\": \"vpc-0123456789abcdef0\",\n    \"Associations\": [\n      {\n        \"Subnet\": \"subnet-0aaa1111bbb222ccc\",\n        \"Main\": false\n      }\n    ],\n    \"Routes\": [\n      {\n        \"CIDR\": \"10.80.0.0/16\",\n        \"PrefixList\": null,\n        \"Gateway\": \"local\",\n        \"NAT\": null,\n        \"State\": \"active\"\n      },\n      {\n        \"CIDR\": null,\n        \"PrefixList\": \"pl-63a5400a\",\n        \"Gateway\": \"vpce-0123456789abcdef0\",\n        \"NAT\": null,\n        \"State\": \"active\"\n      },\n      {\n        \"CIDR\": \"0.0.0.0/0\",\n        \"PrefixList\": null,\n        \"Gateway\": null,\n        \"NAT\": \"nat-0123456789abcdef0\",\n        \"State\": \"active\"\n      }\n    ]\n  },\n  {\n    \"RouteTable\": \"rtb-0abc1234def567890\",\n    \"VPC\": \"vpc-0123456789abcdef0\",\n    \"Associations\": [\n      {\n        \"Subnet\": \"subnet-0bbb2222ccc333ddd\",\n        \"Main\": false\n      }\n    ],\n    \"Routes\": [\n      {\n        \"CIDR\": \"10.80.0.0/16\",\n        \"PrefixList\": null,\n        \"Gateway\": \"local\",\n        \"NAT\": null,\n        \"State\": \"active\"\n      },\n      {\n        \"CIDR\": \"0.0.0.0/0\",\n        \"PrefixList\": null,\n        \"Gateway\": null,\n        \"NAT\": \"nat-0123456789abcdef0\",\n        \"State\": \"active\"\n      }\n    ]\n  }\n]",
    "aws ec2 describe-route-tables --region eu-west-1 --route-table-ids rtb-0123456789abcdef0 --query 'RouteTables[].{RouteTable:RouteTableId,VPC:VpcId,Associations:Associations[].{Subnet:SubnetId,Main:Main},Routes:Routes[].{CIDR:DestinationCidrBlock,PrefixList:DestinationPrefixListId,Gateway:GatewayId,NAT:NatGatewayId,State:State}}' --output json": "[\n  {\n    \"RouteTable\": \"rtb-0123456789abcdef0\",\n    \"VPC\": \"vpc-0123456789abcdef0\",\n    \"Associations\": [\n      {\n        \"Subnet\": \"subnet-0aaa1111bbb222ccc\",\n        \"Main\": false\n      }\n    ],\n    \"Routes\": [\n      {\n        \"CIDR\": \"10.80.0.0/16\",\n        \"PrefixList\": null,\n        \"Gateway\": \"local\",\n        \"NAT\": null,\n        \"State\": \"active\"\n      },\n      {\n        \"CIDR\": null,\n        \"PrefixList\": \"pl-63a5400a\",\n        \"Gateway\": \"vpce-0123456789abcdef0\",\n        \"NAT\": null,\n        \"State\": \"active\"\n      },\n      {\n        \"CIDR\": \"0.0.0.0/0\",\n        \"PrefixList\": null,\n        \"Gateway\": null,\n        \"NAT\": \"nat-0123456789abcdef0\",\n        \"State\": \"active\"\n      }\n    ]\n  }\n]"
  },
  "tasks": [
    {
      "id": "inspect-s3-gateway-endpoint",
      "prompt": "里程碑 1：确认 S3 endpoint 类型和状态，并记下其关联的 RouteTables。这能证明两个子网都在使用 endpoint 吗？",
      "hint": "aws ec2 describe-vpc-endpoints --region eu-west-1 --vpc-endpoint-ids vpce-0123456789abcdef0 --query 'VpcEndpoints[0].{Endpoint:VpcEndpointId,Service:ServiceName,Type:VpcEndpointType,State:State,RouteTables:RouteTableIds}' --output json",
      "accept": [
        "^aws ec2 describe-vpc-endpoints --region eu-west-1 --vpc-endpoint-ids vpce-0123456789abcdef0 --query 'VpcEndpoints\\[0\\]\\.\\{Endpoint:VpcEndpointId,Service:ServiceName,Type:VpcEndpointType,State:State,RouteTables:RouteTableIds\\}' --output json$"
      ],
      "success": "Endpoint 可用，类型为 Gateway。RouteTables 列出与 endpoint 关联的路由表；你仍需确认每个工作进程子网实际关联的是哪张路由表。",
      "diagnostics": [
        {
          "match": "^aws ec2 describe-route-tables",
          "why": "先确认 endpoint 类型及其关联的 RouteTables。检查各子网前先使用 describe-vpc-endpoints。"
        }
      ]
    },
    {
      "id": "trace-worker-route-tables",
      "prompt": "里程碑 2：比较 render-a 和 render-b 关联的路由表。找出活动的 S3 前缀列表路由，并说明为什么 render-b 仍通过 NAT 出口。",
      "hint": "aws ec2 describe-route-tables --region eu-west-1 --route-table-ids rtb-0123456789abcdef0 rtb-0abc1234def567890 --query 'RouteTables[].{RouteTable:RouteTableId,VPC:VpcId,Associations:Associations[].{Subnet:SubnetId,Main:Main},Routes:Routes[].{CIDR:DestinationCidrBlock,PrefixList:DestinationPrefixListId,Gateway:GatewayId,NAT:NatGatewayId,State:State}}' --output json",
      "accept": [
        "^aws ec2 describe-route-tables --region eu-west-1 --route-table-ids rtb-0123456789abcdef0 rtb-0abc1234def567890 --query 'RouteTables\\[\\]\\.\\{RouteTable:RouteTableId,VPC:VpcId,Associations:Associations\\[\\]\\.\\{Subnet:SubnetId,Main:Main\\},Routes:Routes\\[\\]\\.\\{CIDR:DestinationCidrBlock,PrefixList:DestinationPrefixListId,Gateway:GatewayId,NAT:NatGatewayId,State:State\\}\\}' --output json$"
      ],
      "success": "render-a 关联的表中有一条活动 S3 前缀列表路由，GatewayId 为 vpce-0123456789abcdef0。render-b 关联的是另一张路由表：没有该路由，其 0.0.0.0/0 目标使用 NAT Gateway。候选下一步：通过获批变更将 render-b 的路由表关联到 endpoint，然后重复这些只读检查。不要在本实验中更改资源。",
      "diagnostics": [
        {
          "match": "^aws ec2 describe-route-tables --region eu-west-1 --route-table-ids rtb-0123456789abcdef0 --query 'RouteTables\\[\\]\\.\\{RouteTable:RouteTableId,VPC:VpcId,Associations:Associations\\[\\]\\.\\{Subnet:SubnetId,Main:Main\\},Routes:Routes\\[\\]\\.\\{CIDR:DestinationCidrBlock,PrefixList:DestinationPrefixListId,Gateway:GatewayId,NAT:NatGatewayId,State:State\\}\\}' --output json$",
          "why": "这是有效结果，但只涵盖 render-a 的路由表，没有说明 render-b 子网的情况。请包含两个路由表 ID，并比较 Associations.Subnet 与各 Routes 目标。"
        },
        {
          "match": "^aws ec2 describe-vpc-endpoints",
          "why": "Endpoint 报告与其关联的路由表，而不是每个工作进程使用的路由表。现在检查两个子网路由表。"
        }
      ]
    }
  ]
}
```

在模拟结果中，`render-a` 关联的路由表包含指向 `vpce-0123456789abcdef0` 的活动 S3 前缀列表路由。`render-b` 使用另一张显式路由表。它唯一的非本地路由是指向 NAT Gateway 的 `0.0.0.0/0`，因此发往 S3 公共 endpoint 的请求会遵循默认路由。endpoint 状态为 `available` 并不会把路由安装到 VPC 的所有路由表。endpoint 命令的 `RouteTables` 必须包含工作进程使用的路由表，该工作进程才会使用 gateway endpoint。

fixture 显示的是显式子网关联。若子网没有显式关联，它会隐式使用 VPC 主路由表；对于这种隐式关联，`describe-route-tables` 不会返回该子网 ID。得出缺少路由的结论前，应检查 `Main` 关联并查看主路由表。在真实变更中，候选修正是将工作进程路由表关联到 S3 gateway endpoint，然后验证插入的前缀列表路由并测试获准对象读取。此实验不会修改资源。在同 Region 匹配的 S3 流量中，endpoint 路由会优先匹配；若没有该路由，活动的默认路由会把流量发往 NAT。仍需公共出口的目标，其残余 NAT 用量应单独记录。

## 将 AZ 故障恢复要求纳入成本模型

可以在每个 AZ 部署 zonal NAT Gateway，并让私有子网路由到本地网关。这样可避免依赖另一个 AZ 出口，也可能避免发往 NAT 的跨 AZ 流量。Regional NAT Gateway 可以有一个网关 ID，并在自动模式下扩展到承载工作负载的 AZ。AWS 会对 Regional NAT Gateway 配置所在的每个 AZ 按小时收费，另加数据处理和适用的传输费用。一个 ID 不代表三个受支持 AZ 只收一个小时的费用。

假设工作室估算 S3 gateway endpoint 每月可将 8,000 GB 当前 NAT 处理流量改道。应分别建模这些字节避免的 NAT 处理费，以及剩余跨 AZ 或互联网路径。如果合作方服务仍需要 NAT，NAT Gateway 小时费仍在设计中。将其与每个 AZ 均可独立使用的模型比较，再分别从 S3 和合作方路径测试每个 AZ 中的工作进程。只靠将所有出口缩减到一个网关而得出的节省估算，可能破坏恢复目标。

CloudFront distribution 可以减少到达源站的公开视频预览请求。分析请求量、服务字节数、缓存命中、源站负载和所选 CloudFront 计价方案。明确指定跨 Region 传输和 AZ 间私有流量的负责人。合并流量前，要确定每条传输是否满足韧性、延迟或数据移动要求。根据原交付时限和新成本报告评估最新拓扑。

:::exam-lens 找出计费跳点和所需故障边界
从 VPC 内访问符合条件的 S3 和 DynamoDB 流量时使用 gateway endpoint。将 interface endpoint 费用与 NAT 和私有连接需求比较。Regional NAT Gateway 可简化路由配置，并按受支持 AZ 计算小时费用。宣称总体节省前，验证完整流量路径和可用性。
:::

## 路由变更后复核账单

部署前选择渲染流程中两个可比小时，记录完成作业数、从 S3 读取的字节数、NAT 字节数和发送到外部 API 的字节数。修改一个工作进程子网的路由，再运行相同负载。验证角色仍能读取获准资源并写入预期输出。即使每个作业网络成本下降，完成作业更多也可能增加总传输费用。

从第二个 AZ 检查私有 endpoint 访问。在故障演练中，用备用子网中的工作进程执行相同读写检查。若有检查失败，应先查看路由表关联和 endpoint policy，再迁移其余工作负载。变更后检查小时费和流量，并根据实测需求计算预期月费用。如果账单仍显示 NAT 处理，应识别仍遵循默认路由的外部 API 或软件包仓库流量，并单独核算。
