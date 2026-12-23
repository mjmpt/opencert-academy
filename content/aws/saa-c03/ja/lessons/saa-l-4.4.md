---
id: saa-l-4.4
exam: saa-c03
exam_version: "exam guide revision 1.1 (2026-10-29)"
objective_ids: [saa-4.4]
lang: ja
title: "コスト最適化ネットワーク: NAT gateway、VPC endpoint、data transfer、CloudFront"
summary: "課金対象のdata経路を追跡し、endpointとegress方式を選び、必要な可用性を保ったまま削減を検証します。"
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

:::brief 内部data移動がnetwork請求に現れる
出版社は3つのAZでrender workerを稼働させています。workerは同じRegionのS3から多くのvideo inputを読み、結果をthird-party serviceへ送ります。network reportにはNAT処理とAZ間data transferが記録されています。変更ticketでは不要な中継を減らし、AZ障害時もegressを維持して、実際の課金usageが減ったことを確認する必要があります。
:::

## topologyを変える前にbyteの流れを追う

通信元、宛先、次のhopを特定します。同じbyteでもnetwork serviceの処理料金と境界を越えるtransfer料金が両方かかることがあります。たとえばNAT gatewayを使うprivate workerからS3へuploadすると、通常の同一Region transferが無料でもNAT処理料金が発生する場合があります。zonal NATへAZをまたいでrouteすると別料金が加わることがあります。resourceにtagを付け、Cost Explorerのdataをservice、Region、usage type、時刻で分けます。請求情報をtraffic観測値とcopy jobのbyte数に照合します。input fileが大きくなったりbatchを再実行したりすると、topologyの回帰と似た増加になるためです。

| 通信 | 評価する選択肢 | 費用または可用性の観点 |
|---|---|---|
| Region内の対応S3またはDynamoDB endpointへ向かうEC2 worker | VPC gateway endpoint | NAT処理を通さず対象serviceへrouteし、gateway endpointの追加料金は不要 |
| 他の対応AWS serviceへprivate接続する | interface VPC endpoint | AZごとのendpoint時間、処理byte、data transferを確認 |
| IPv4でpartnerのpublic serviceへegressする | 適切なNAT gatewayまたは既存の承認済みegress | NAT時間、処理、transfer、冗長性を確認 |
| publicで再利用可能なassetを配信する | 適切なcache policyのCloudFront | requestとtransfer usage、cache動作、適用planを比較 |
| オンプレミスとAWS間で大量通信する | Direct Connect、VPNまたは適切なtransfer方式 | 接続費用、transfer量、冗長capacity、到着期限を比較 |

S3 gateway endpointへのrouteは、そのendpointに関連付けられたroute tableに適用されます。AWS管理prefix list routeは対応Regionのservice trafficを扱います。他の宛先は既存routeを引き続き使えます。render workerが必要とするactionについてendpoint permission policyとbucket permissionを確認します。gateway endpointは対応するVPC source向けです。オンプレミスnetworkからのaccessなど、gateway endpointが対応しない経路が要件に含まれる場合は別typeのendpointを評価します。

interface endpointは対応API trafficをNAT経由にせずprivate接続でき、費用とは別のprivate access要件にも応えます。[AWS PrivateLink料金ガイド](https://aws.amazon.com/privatelink/pricing/)にはAZごとのendpoint時間とdata processingが記載されています。多数のVPCに多数のservice endpointを配置すると予想以上の料金になる場合があります。baselineと比べ、endpoint数とAZ配置、処理byte、追加transfer料金を見積もります。公称data chargeだけでendpointを選ばず、dependencyの到達性とpolicy動作も含めます。

## render workerが実際に使うendpointを確認する

[AWS CLI endpoint例](https://docs.aws.amazon.com/cli/latest/reference/ec2/describe-vpc-endpoints.html#examples)ではVPC内endpointの確認に`describe-vpc-endpoints`を使います。[route table CLI reference](https://docs.aws.amazon.com/cli/latest/reference/ec2/describe-route-tables.html)には、`describe-route-tables`のroute宛先、target、state、association fieldが記載されています。[S3 gateway endpointガイド](https://docs.aws.amazon.com/vpc/latest/privatelink/vpc-endpoints-s3.html)では、endpoint route tableにservice prefix-list routeが追加され、gateway endpointをtargetにすることを説明しています。読み取り専用terminal演習では、既存sandbox endpointと2台のrender workerにこれらのdocumented commandを適用します。fixture ID、table association、出力は例示で、実resourceではありません。

最初のmilestoneでは`VpcEndpointType`、state、`RouteTableIds`を確認します。次のmilestoneでは各worker subnetに実際に関連付けられたroute tableを調べます。routeの表示では`DestinationPrefixListId`と`DestinationCidrBlock`の両方に加え、`GatewayId`、`NatGatewayId`、`State`を出します。同じtable内でS3 service routeとdefault egress routeを見分けられます。

```oca-lab
{
  "id": "saa-l-4-4-s3-route-path-audit",
  "type": "terminal",
  "title": "render workerからS3へのrouteを追跡する",
  "prompt": "S3 gateway endpointと両方のrender subnetの実際のrouteを確認します。1台のworkerが今もNAT経由で通信する理由を特定してください。コマンドはすべて読み取り専用です。resourceと出力はシミュレーションです。",
  "promptText": "aws-readonly$",
  "hostTitle": "AWS CLI v2 | VPC route audit",
  "envBadge": "Read-only simulation | eu-west-1",
  "welcome": "AWS CLIのシミュレーションです。IDと応答は学習用fixtureで、実resourceではありません。一覧のcommandは読み取り専用です。",
  "helpText": "現在のmilestoneで使う正確なcommandはHintを選ぶと表示されます。このlabはdescribe-vpc-endpointsとdescribe-route-tablesだけをシミュレートします。",
  "trademark": "Amazon VPC, Amazon S3, and AWS are trademarks of Amazon.com, Inc. or its affiliates. OpenCert Academy is not affiliated with AWS.",
  "commands": {
    "aws ec2 describe-vpc-endpoints --region eu-west-1 --vpc-endpoint-ids vpce-0123456789abcdef0 --query 'VpcEndpoints[0].{Endpoint:VpcEndpointId,Service:ServiceName,Type:VpcEndpointType,State:State,RouteTables:RouteTableIds}' --output json": "{\n  \"Endpoint\": \"vpce-0123456789abcdef0\",\n  \"Service\": \"com.amazonaws.eu-west-1.s3\",\n  \"Type\": \"Gateway\",\n  \"State\": \"available\",\n  \"RouteTables\": [\n    \"rtb-0123456789abcdef0\",\n    \"rtb-0fedcba9876543210\"\n  ]\n}",
    "aws ec2 describe-route-tables --region eu-west-1 --route-table-ids rtb-0123456789abcdef0 rtb-0abc1234def567890 --query 'RouteTables[].{RouteTable:RouteTableId,VPC:VpcId,Associations:Associations[].{Subnet:SubnetId,Main:Main},Routes:Routes[].{CIDR:DestinationCidrBlock,PrefixList:DestinationPrefixListId,Gateway:GatewayId,NAT:NatGatewayId,State:State}}' --output json": "[\n  {\n    \"RouteTable\": \"rtb-0123456789abcdef0\",\n    \"VPC\": \"vpc-0123456789abcdef0\",\n    \"Associations\": [\n      {\n        \"Subnet\": \"subnet-0aaa1111bbb222ccc\",\n        \"Main\": false\n      }\n    ],\n    \"Routes\": [\n      {\n        \"CIDR\": \"10.80.0.0/16\",\n        \"PrefixList\": null,\n        \"Gateway\": \"local\",\n        \"NAT\": null,\n        \"State\": \"active\"\n      },\n      {\n        \"CIDR\": null,\n        \"PrefixList\": \"pl-63a5400a\",\n        \"Gateway\": \"vpce-0123456789abcdef0\",\n        \"NAT\": null,\n        \"State\": \"active\"\n      },\n      {\n        \"CIDR\": \"0.0.0.0/0\",\n        \"PrefixList\": null,\n        \"Gateway\": null,\n        \"NAT\": \"nat-0123456789abcdef0\",\n        \"State\": \"active\"\n      }\n    ]\n  },\n  {\n    \"RouteTable\": \"rtb-0abc1234def567890\",\n    \"VPC\": \"vpc-0123456789abcdef0\",\n    \"Associations\": [\n      {\n        \"Subnet\": \"subnet-0bbb2222ccc333ddd\",\n        \"Main\": false\n      }\n    ],\n    \"Routes\": [\n      {\n        \"CIDR\": \"10.80.0.0/16\",\n        \"PrefixList\": null,\n        \"Gateway\": \"local\",\n        \"NAT\": null,\n        \"State\": \"active\"\n      },\n      {\n        \"CIDR\": \"0.0.0.0/0\",\n        \"PrefixList\": null,\n        \"Gateway\": null,\n        \"NAT\": \"nat-0123456789abcdef0\",\n        \"State\": \"active\"\n      }\n    ]\n  }\n]",
    "aws ec2 describe-route-tables --region eu-west-1 --route-table-ids rtb-0123456789abcdef0 --query 'RouteTables[].{RouteTable:RouteTableId,VPC:VpcId,Associations:Associations[].{Subnet:SubnetId,Main:Main},Routes:Routes[].{CIDR:DestinationCidrBlock,PrefixList:DestinationPrefixListId,Gateway:GatewayId,NAT:NatGatewayId,State:State}}' --output json": "[\n  {\n    \"RouteTable\": \"rtb-0123456789abcdef0\",\n    \"VPC\": \"vpc-0123456789abcdef0\",\n    \"Associations\": [\n      {\n        \"Subnet\": \"subnet-0aaa1111bbb222ccc\",\n        \"Main\": false\n      }\n    ],\n    \"Routes\": [\n      {\n        \"CIDR\": \"10.80.0.0/16\",\n        \"PrefixList\": null,\n        \"Gateway\": \"local\",\n        \"NAT\": null,\n        \"State\": \"active\"\n      },\n      {\n        \"CIDR\": null,\n        \"PrefixList\": \"pl-63a5400a\",\n        \"Gateway\": \"vpce-0123456789abcdef0\",\n        \"NAT\": null,\n        \"State\": \"active\"\n      },\n      {\n        \"CIDR\": \"0.0.0.0/0\",\n        \"PrefixList\": null,\n        \"Gateway\": null,\n        \"NAT\": \"nat-0123456789abcdef0\",\n        \"State\": \"active\"\n      }\n    ]\n  }\n]"
  },
  "tasks": [
    {
      "id": "inspect-s3-gateway-endpoint",
      "prompt": "Milestone 1: S3 endpointのtypeとstateを確認し、関連付けられたRouteTablesを記録します。これで両方のsubnetがendpointを使うと分かりますか。",
      "hint": "aws ec2 describe-vpc-endpoints --region eu-west-1 --vpc-endpoint-ids vpce-0123456789abcdef0 --query 'VpcEndpoints[0].{Endpoint:VpcEndpointId,Service:ServiceName,Type:VpcEndpointType,State:State,RouteTables:RouteTableIds}' --output json",
      "accept": [
        "^aws ec2 describe-vpc-endpoints --region eu-west-1 --vpc-endpoint-ids vpce-0123456789abcdef0 --query 'VpcEndpoints\\[0\\]\\.\\{Endpoint:VpcEndpointId,Service:ServiceName,Type:VpcEndpointType,State:State,RouteTables:RouteTableIds\\}' --output json$"
      ],
      "success": "endpointはavailableで、typeはGatewayです。RouteTablesにはendpointに関連付けられたtableが並びます。各worker subnetに実際に関連付けられたroute tableも確認してください。",
      "diagnostics": [
        {
          "match": "^aws ec2 describe-route-tables",
          "why": "最初にdescribe-vpc-endpointsを使い、endpoint typeと関連付けられたRouteTablesを確認してください。その後、各subnetを調べます。"
        }
      ]
    },
    {
      "id": "trace-worker-route-tables",
      "prompt": "Milestone 2: render-aとrender-bに関連付けられたroute tableを比較します。有効なS3 prefix-list routeを見つけ、render-bがNAT経由でegressする理由を説明してください。",
      "hint": "aws ec2 describe-route-tables --region eu-west-1 --route-table-ids rtb-0123456789abcdef0 rtb-0abc1234def567890 --query 'RouteTables[].{RouteTable:RouteTableId,VPC:VpcId,Associations:Associations[].{Subnet:SubnetId,Main:Main},Routes:Routes[].{CIDR:DestinationCidrBlock,PrefixList:DestinationPrefixListId,Gateway:GatewayId,NAT:NatGatewayId,State:State}}' --output json",
      "accept": [
        "^aws ec2 describe-route-tables --region eu-west-1 --route-table-ids rtb-0123456789abcdef0 rtb-0abc1234def567890 --query 'RouteTables\\[\\]\\.\\{RouteTable:RouteTableId,VPC:VpcId,Associations:Associations\\[\\]\\.\\{Subnet:SubnetId,Main:Main\\},Routes:Routes\\[\\]\\.\\{CIDR:DestinationCidrBlock,PrefixList:DestinationPrefixListId,Gateway:GatewayId,NAT:NatGatewayId,State:State\\}\\}' --output json$"
      ],
      "success": "render-aにはGatewayId vpce-0123456789abcdef0を指す有効なS3 prefix-list routeがあります。render-bは別のroute tableに関連付けられています。そのtableには該当routeがなく、0.0.0.0/0はNAT gatewayを使います。承認済み変更でrender-bのroute tableをendpointへ関連付け、その後、読み取り専用確認を繰り返すことが次の候補です。このlabではresourceを変更しません。",
      "diagnostics": [
        {
          "match": "^aws ec2 describe-route-tables --region eu-west-1 --route-table-ids rtb-0123456789abcdef0 --query 'RouteTables\\[\\]\\.\\{RouteTable:RouteTableId,VPC:VpcId,Associations:Associations\\[\\]\\.\\{Subnet:SubnetId,Main:Main\\},Routes:Routes\\[\\]\\.\\{CIDR:DestinationCidrBlock,PrefixList:DestinationPrefixListId,Gateway:GatewayId,NAT:NatGatewayId,State:State\\}\\}' --output json$",
          "why": "有効な結果ですが、render-aのroute tableしか対象にしていません。render-bのsubnetについては分かりません。両方のroute table IDを含め、Associations.Subnetと各Routes destinationを比べてください。"
        },
        {
          "match": "^aws ec2 describe-vpc-endpoints",
          "why": "endpointは関連付けられたroute tableを示しますが、各workerが使うtableは示しません。次は2つのsubnet route tableを確認してください。"
        }
      ]
    }
  ]
}
```

シミュレーション結果では、`render-a`は有効なS3 prefix-list routeが`vpce-0123456789abcdef0`を指すtableを使います。`render-b`には別の明示的route tableが使われます。そのtableでlocal以外のrouteはNAT gatewayを指す`0.0.0.0/0`だけなので、S3 public endpointへのrequestはdefault routeを通ります。endpoint stateが`available`でも、VPC内のすべてのroute tableにrouteが追加されるわけではありません。workerがgateway endpointを使うには、endpoint commandの`RouteTables` listにそのworkerのroute tableが含まれている必要があります。

fixtureには明示的なsubnet associationがあります。明示的associationがないsubnetは暗黙的にVPCのmain route tableを使うため、`describe-route-tables`はそのsubnet IDをimplicit associationとして返しません。routeがないと判断する前に`Main` associationを確認し、main tableを調べます。実際の変更では、workerのroute tableをS3 gateway endpointへ関連付け、prefix-list routeの追加を確認してから承認済みobject readを試す方法が候補です。このlabは変更を行いません。同一RegionのS3 trafficにはendpoint routeが一致します。routeがなければ有効なdefault routeでNATへ送られます。public egressが引き続き必要な宛先について残存NAT usageを別に記録します。

## AZ復旧要件を費用modelに含める

各AZにzonal NAT gatewayを配置し、private subnetから同じAZのgatewayへrouteできます。これによりegressが別AZに依存することを避け、NATへのAZ間trafficも回避できます。Regional NAT gatewayは1つのgateway IDを持ち、automatic modeでworkload AZへ拡張できます。AWSはRegional NAT gatewayの時間料金を設定済みの各AZについて課金し、data processing料金と該当するtransfer料金も加算します。IDが1つでも、対応する3つのAZ全体で時間料金が1回だけとは限りません。

studioではS3 gateway endpointにより、現在NAT処理されている月8,000 GBを別経路へ移せると見積もります。そのbyteのNAT処理回避額と、残るAZ間またはinternet経路を分けて計算します。partner serviceにNATが必要なら、NAT gateway時間は設計に残ります。各AZを独立して利用可能にするmodelとも比較し、各AZのworkerからS3とpartnerの両方へ試験します。egressを単一gatewayに集約する前提の節約見積もりは、復旧目標を壊す可能性があります。

CloudFront distributionは、originへ届くpublic video preview request数を減らせます。request量、配信byte、cache hit、origin負荷、適用するCloudFront pricing planを分析します。Region間transferとprivate trafficのAZ越えには担当者を明確にします。まとめる前に、そのtransferが冗長性、latency、data移動のどの要件を支えるかを確認します。最新topologyを元の配信期限と新しいcost reportの両方で測定します。

:::exam-lens 課金されるhopと必要な障害境界を特定する
VPCからの対象S3とDynamoDB trafficにはgateway endpointを使います。interface endpoint料金をNATやprivate connectivity要件と比較します。Regional NAT gatewayはroute設定を簡素化しますが、対応AZごとに時間が計上されます。全経路と可用性を確認してから総額の削減を報告します。
:::

## route変更後に請求を見直す

deployment前にrender処理の比較可能な時間帯を2つ選びます。完了job、S3から取得したbyte、NAT byte、external APIへ送ったbyteを記録します。worker subnetの1つでrouteを変更し、同じworkloadを再実行します。roleが承認済みassetを読み、期待したoutputを書けることを確認します。job数が増えれば、jobあたりのroute費用が下がってもtransfer総額は上がる場合があります。

2番目のAZからprivate endpointへ接続できるか確認します。障害訓練中は別subnetのworkerで同じread/writeを試します。失敗した場合は残りのworkloadを移す前にroute table associationとendpoint policyを調べます。変更後の時間料金とtrafficを確認し、実測需要で月額見込みを計算します。請求にNAT処理が残るなら、default routeを通るexternal APIまたはpackage repository向けflowを特定し、別に計上します。
:::
