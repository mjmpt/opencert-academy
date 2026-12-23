---
id: saa-l-4.4
exam: saa-c03
exam_version: "exam guide revision 1.1 (2026-10-29)"
objective_ids: [saa-4.4]
lang: zh-hant
title: "成本最佳化網路：NAT gateway、VPC endpoint、資料傳輸與 CloudFront"
summary: "追蹤計費資料路徑、選擇 endpoint 與 egress 設計，並在保留服務所需可用性的同時驗證節省。"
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

:::brief 內部資料移動出現在網路帳單上
一家出版商在三個 AZ 執行轉碼工作程序。工作程序大多從同一 Region 的 S3 讀取影片輸入，並將結果送往第三方服務。網路報告出現 NAT 處理費與跨 AZ 資料傳輸費。變更單要求移除不必要的轉送、AZ 故障期間仍維持對外流量，並驗證變更確實降低已計費用量。
:::

## 改變拓撲前先追蹤位元組

找出流量來源、目的地與下一個 hop。同一批位元組可能同時產生網路服務處理費與跨邊界傳輸費。例如，私有工作程序透過 NAT gateway 上傳到 S3，即使一般同 Region 傳輸不收費，仍可能產生 NAT 處理費。若流量跨 AZ 到達 zonal NAT，還可能產生另一筆費用。以 tag 標記資源，並依服務、Region、用量類型與時間拆解 Cost Explorer 資料。將帳務情況與流量觀察及複製工作位元組數比較，因為輸入檔變大或批次重播可能看起來像拓撲回歸。

| 流量 | 可評估選項 | 成本或可用性考量 |
|---|---|---|
| EC2 工作程序到 Region 內支援的 S3 或 DynamoDB endpoint | VPC gateway endpoint | 讓符合條件的服務流量不經 NAT 處理，且 gateway endpoint 不另收費 |
| 私下存取另一個受支援 AWS 服務 | Interface VPC endpoint | 檢查每個 AZ 的 endpoint 使用時數、處理位元組數與資料傳輸費 |
| IPv4 對外流量到合作夥伴公有服務 | 合適的 NAT gateway 或既有核准 egress | 驗證 NAT 使用時數、處理費、傳輸費與備援 |
| 發布公有且可重複使用的資產 | 搭配合適 cache policy 的 CloudFront | 比較請求與傳輸用量、快取行為及適用方案 |
| 內部部署與 AWS 間的大量流量 | Direct Connect、VPN 或其他合適傳輸選項 | 比較連線成本、傳輸量、備援容量與交付期限 |

S3 gateway endpoint 路由會套用到與它關聯的 route table。AWS 管理的 prefix list 路由可處理支援 Region 的服務流量。其他目的地仍可使用既有路由。檢查 endpoint policy 與 bucket 權限，確認轉碼工作程序需要的操作獲准。Gateway endpoint 適用於支援的 VPC 來源。如果需求包含從內部部署網路存取，或經由不支援 gateway endpoint 的其他連線路徑存取，請評估其他 endpoint 類型。

Interface endpoint 可避免支援 API 流量經過 NAT，也可獨立滿足私有存取需求，不應只從成本角度評估。[AWS PrivateLink 價格指南](https://aws.amazon.com/privatelink/pricing/) 說明每個 AZ 的 endpoint 使用時數與資料處理費。在多個 VPC 中為許多服務部署獨立 endpoint，成本可能高於預期。比較 endpoint 數量與 AZ 位置、處理位元組數，以及任何額外傳輸費與原本基準。除了名目資料費用，也要納入相依服務可達性與 policy 行為。

## 檢查轉碼工作程序實際使用的 endpoint

[AWS CLI endpoint 範例](https://docs.aws.amazon.com/cli/latest/reference/ec2/describe-vpc-endpoints.html#examples) 提供 `describe-vpc-endpoints`，用來檢視 VPC 中的 endpoint。[Route table CLI 參考](https://docs.aws.amazon.com/cli/latest/reference/ec2/describe-route-tables.html) 說明 `describe-route-tables` 以及路由目的地、目標、狀態與關聯欄位。[S3 gateway endpoint 指南](https://docs.aws.amazon.com/vpc/latest/privatelink/vpc-endpoints-s3.html) 說明 endpoint route table 會收到以 gateway endpoint 為目標的服務 prefix-list route。以下唯讀終端練習將這些已記錄的命令改寫為既有沙盒 endpoint 與兩個模擬轉碼工作程序。Fixture ID、table 關聯與輸出皆為示例，不是線上資源。

第一個里程碑確認 `VpcEndpointType`、狀態與 `RouteTableIds`。第二個里程碑檢查實際關聯到每個工作程序子網路的 route table。路由投影保留 `DestinationPrefixListId` 與 `DestinationCidrBlock`，以及 `GatewayId`、`NatGatewayId` 和 `State`。這些欄位可在同一個 table 中辨識 S3 服務路由與預設 egress 路由。

```oca-lab
{
  "id": "saa-l-4-4-s3-route-path-audit",
  "type": "terminal",
  "title": "追蹤轉碼工作程序到 S3 的路由",
  "prompt": "檢查 S3 gateway endpoint，以及兩個轉碼子網路的實際路由。找出為何其中一個工作程序仍透過 NAT 傳送流量。所有命令皆為唯讀，資源與輸出皆為模擬資料。",
  "promptText": "aws-readonly$",
  "hostTitle": "AWS CLI v2 | VPC 路由稽核",
  "envBadge": "唯讀模擬 | eu-west-1",
  "welcome": "模擬 AWS CLI。ID 與回應是訓練 fixture，不是線上資源。列出的命令都是唯讀。",
  "helpText": "使用 Hint 查看目前里程碑的精確命令。此實驗室只模擬 describe-vpc-endpoints 與 describe-route-tables。",
  "trademark": "Amazon VPC、Amazon S3 與 AWS 是 Amazon.com, Inc. 或其關係企業的商標。OpenCert Academy 與 AWS 無隸屬關係。",
  "commands": {
    "aws ec2 describe-vpc-endpoints --region eu-west-1 --vpc-endpoint-ids vpce-0123456789abcdef0 --query 'VpcEndpoints[0].{Endpoint:VpcEndpointId,Service:ServiceName,Type:VpcEndpointType,State:State,RouteTables:RouteTableIds}' --output json": "{\n  \"Endpoint\": \"vpce-0123456789abcdef0\",\n  \"Service\": \"com.amazonaws.eu-west-1.s3\",\n  \"Type\": \"Gateway\",\n  \"State\": \"available\",\n  \"RouteTables\": [\n    \"rtb-0123456789abcdef0\",\n    \"rtb-0fedcba9876543210\"\n  ]\n}",
    "aws ec2 describe-route-tables --region eu-west-1 --route-table-ids rtb-0123456789abcdef0 rtb-0abc1234def567890 --query 'RouteTables[].{RouteTable:RouteTableId,VPC:VpcId,Associations:Associations[].{Subnet:SubnetId,Main:Main},Routes:Routes[].{CIDR:DestinationCidrBlock,PrefixList:DestinationPrefixListId,Gateway:GatewayId,NAT:NatGatewayId,State:State}}' --output json": "[\n  {\n    \"RouteTable\": \"rtb-0123456789abcdef0\",\n    \"VPC\": \"vpc-0123456789abcdef0\",\n    \"Associations\": [\n      {\n        \"Subnet\": \"subnet-0aaa1111bbb222ccc\",\n        \"Main\": false\n      }\n    ],\n    \"Routes\": [\n      {\n        \"CIDR\": \"10.80.0.0/16\",\n        \"PrefixList\": null,\n        \"Gateway\": \"local\",\n        \"NAT\": null,\n        \"State\": \"active\"\n      },\n      {\n        \"CIDR\": null,\n        \"PrefixList\": \"pl-63a5400a\",\n        \"Gateway\": \"vpce-0123456789abcdef0\",\n        \"NAT\": null,\n        \"State\": \"active\"\n      },\n      {\n        \"CIDR\": \"0.0.0.0/0\",\n        \"PrefixList\": null,\n        \"Gateway\": null,\n        \"NAT\": \"nat-0123456789abcdef0\",\n        \"State\": \"active\"\n      }\n    ]\n  },\n  {\n    \"RouteTable\": \"rtb-0abc1234def567890\",\n    \"VPC\": \"vpc-0123456789abcdef0\",\n    \"Associations\": [\n      {\n        \"Subnet\": \"subnet-0bbb2222ccc333ddd\",\n        \"Main\": false\n      }\n    ],\n    \"Routes\": [\n      {\n        \"CIDR\": \"10.80.0.0/16\",\n        \"PrefixList\": null,\n        \"Gateway\": \"local\",\n        \"NAT\": null,\n        \"State\": \"active\"\n      },\n      {\n        \"CIDR\": \"0.0.0.0/0\",\n        \"PrefixList\": null,\n        \"Gateway\": null,\n        \"NAT\": \"nat-0123456789abcdef0\",\n        \"State\": \"active\"\n      }\n    ]\n  }\n]",
    "aws ec2 describe-route-tables --region eu-west-1 --route-table-ids rtb-0123456789abcdef0 --query 'RouteTables[].{RouteTable:RouteTableId,VPC:VpcId,Associations:Associations[].{Subnet:SubnetId,Main:Main},Routes:Routes[].{CIDR:DestinationCidrBlock,PrefixList:DestinationPrefixListId,Gateway:GatewayId,NAT:NatGatewayId,State:State}}' --output json": "[\n  {\n    \"RouteTable\": \"rtb-0123456789abcdef0\",\n    \"VPC\": \"vpc-0123456789abcdef0\",\n    \"Associations\": [\n      {\n        \"Subnet\": \"subnet-0aaa1111bbb222ccc\",\n        \"Main\": false\n      }\n    ],\n    \"Routes\": [\n      {\n        \"CIDR\": \"10.80.0.0/16\",\n        \"PrefixList\": null,\n        \"Gateway\": \"local\",\n        \"NAT\": null,\n        \"State\": \"active\"\n      },\n      {\n        \"CIDR\": null,\n        \"PrefixList\": \"pl-63a5400a\",\n        \"Gateway\": \"vpce-0123456789abcdef0\",\n        \"NAT\": null,\n        \"State\": \"active\"\n      },\n      {\n        \"CIDR\": \"0.0.0.0/0\",\n        \"PrefixList\": null,\n        \"Gateway\": null,\n        \"NAT\": \"nat-0123456789abcdef0\",\n        \"State\": \"active\"\n      }\n    ]\n  }\n]"
  },
  "tasks": [
    {
      "id": "inspect-s3-gateway-endpoint",
      "prompt": "里程碑 1：確認 S3 endpoint 類型與狀態，並記下關聯的 RouteTables。這能證明兩個子網路都使用 endpoint 嗎？",
      "hint": "aws ec2 describe-vpc-endpoints --region eu-west-1 --vpc-endpoint-ids vpce-0123456789abcdef0 --query 'VpcEndpoints[0].{Endpoint:VpcEndpointId,Service:ServiceName,Type:VpcEndpointType,State:State,RouteTables:RouteTableIds}' --output json",
      "accept": [
        "^aws ec2 describe-vpc-endpoints --region eu-west-1 --vpc-endpoint-ids vpce-0123456789abcdef0 --query 'VpcEndpoints\\[0\\]\\.\\{Endpoint:VpcEndpointId,Service:ServiceName,Type:VpcEndpointType,State:State,RouteTables:RouteTableIds\\}' --output json$"
      ],
      "success": "Endpoint 可用，類型為 Gateway。RouteTables 列出與 endpoint 關聯的 table；仍須找出每個工作程序子網路實際關聯的 route table。",
      "diagnostics": [
        {
          "match": "^aws ec2 describe-route-tables",
          "why": "先確認 endpoint 類型與關聯的 RouteTables。檢查各子網路前，先使用 describe-vpc-endpoints。"
        }
      ]
    },
    {
      "id": "trace-worker-route-tables",
      "prompt": "里程碑 2：比較 render-a 與 render-b 關聯的 route table。找出有效的 S3 prefix-list route，並說明為何 render-b 仍透過 NAT 對外傳送流量。",
      "hint": "aws ec2 describe-route-tables --region eu-west-1 --route-table-ids rtb-0123456789abcdef0 rtb-0abc1234def567890 --query 'RouteTables[].{RouteTable:RouteTableId,VPC:VpcId,Associations:Associations[].{Subnet:SubnetId,Main:Main},Routes:Routes[].{CIDR:DestinationCidrBlock,PrefixList:DestinationPrefixListId,Gateway:GatewayId,NAT:NatGatewayId,State:State}}' --output json",
      "accept": [
        "^aws ec2 describe-route-tables --region eu-west-1 --route-table-ids rtb-0123456789abcdef0 rtb-0abc1234def567890 --query 'RouteTables\\[\\]\\.\\{RouteTable:RouteTableId,VPC:VpcId,Associations:Associations\\[\\]\\.\\{Subnet:SubnetId,Main:Main\\},Routes:Routes\\[\\]\\.\\{CIDR:DestinationCidrBlock,PrefixList:DestinationPrefixListId,Gateway:GatewayId,NAT:NatGatewayId,State:State\\}\\}' --output json$"
      ],
      "success": "render-a 有一條有效的 S3 prefix-list route，GatewayId 為 vpce-0123456789abcdef0。render-b 關聯另一個 route table：其中沒有這條 route，而 0.0.0.0/0 目的地使用 NAT gateway。候選下一步：核准變更後將 render-b 的 route table 關聯到 endpoint，再重跑這些唯讀檢查。不要在此實驗室修改資源。",
      "diagnostics": [
        {
          "match": "^aws ec2 describe-route-tables --region eu-west-1 --route-table-ids rtb-0123456789abcdef0 --query 'RouteTables\\[\\]\\.\\{RouteTable:RouteTableId,VPC:VpcId,Associations:Associations\\[\\]\\.\\{Subnet:SubnetId,Main:Main\\},Routes:Routes\\[\\]\\.\\{CIDR:DestinationCidrBlock,PrefixList:DestinationPrefixListId,Gateway:GatewayId,NAT:NatGatewayId,State:State\\}\\}' --output json$",
          "why": "這是有效結果，但只涵蓋 render-a 的 route table，沒有說明 render-b 子網路的狀態。請包含兩個 route table ID，並比較 Associations.Subnet 與每條 Routes destination。"
        },
        {
          "match": "^aws ec2 describe-vpc-endpoints",
          "why": "Endpoint 會回報與它關聯的 route table，但不會指出每個工作程序使用哪一個 route table。接著檢查兩個子網路的 route table。"
        }
      ]
    }
  ]
}
```

模擬結果顯示，`render-a` 關聯到含有有效 S3 prefix-list route、且目標為 `vpce-0123456789abcdef0` 的 table。`render-b` 使用不同的明確 route table。它唯一非 local 的路由是指向 NAT gateway 的 `0.0.0.0/0`，因此通往 S3 公有 endpoint 的請求會使用這條預設路由。Endpoint 狀態為 `available`，不代表它的路由已安裝到 VPC 中每個 route table。工作程序使用的 route table 必須出現在 endpoint 命令的 `RouteTables` 清單中，該工作程序才能使用 gateway endpoint。

Fixture 顯示明確的子網路關聯。如果子網路沒有明確關聯，它會隱含使用 VPC main route table；`describe-route-tables` 不會在隱含關聯中回傳該子網路 ID。判定路由不存在前，請檢查 `Main` 關聯並檢視 main table。真實變更中的候選修正，是將工作程序的 route table 關聯至 S3 gateway endpoint，接著驗證新增的 prefix-list route，並測試核准的物件讀取。此實驗室不會進行任何變更。對同一 Region 中符合條件的 S3 流量，endpoint route 會優先；若沒有該路由，作用中的 default route 會將流量送到 NAT。對仍需要公有 egress 的目的地，請另外記錄殘留 NAT 用量。

## 將 AZ 復原需求納入成本模型

每個 AZ 可部署一個 zonal NAT gateway，並讓私有子網路路由指向同一 AZ 的 gateway。這可避免 egress 仰賴另一個 AZ，並可免除到 NAT 的跨 AZ 流量。Regional NAT gateway 可以只有一個 gateway ID，並在 automatic mode 擴展到工作負載所在 AZ。AWS 會對設定 Regional NAT gateway 的每個 AZ 收取每小時費用，另加資料處理費與適用的傳輸費。一個 ID 不代表三個受支援 AZ 合計只算一份每小時費用。

假設工作室估計 S3 gateway endpoint 每月可將 8,000 GB 從目前 NAT 處理量中移除。分別估算這些位元組可避免的 NAT 處理費，以及剩餘跨 AZ 或網際網路路徑的費用。如果合作夥伴服務仍需 NAT，NAT gateway 使用時數仍是設計成本的一部分。請與保留 AZ 獨立可用能力的方案比較，再從每個 AZ 的 S3 與合作夥伴路徑測試一個工作程序。若節省估算建立在把 egress 全都縮減到單一 gateway 上，可能會破壞復原目標。

CloudFront distribution 可減少抵達 origin 的公有影片預覽請求數。分析請求量、傳送位元組數、cache hit、origin 負載與所選 CloudFront 定價方案。為跨 Region 傳輸與跨 AZ 私有流量指定明確負責人。在整併流量前，先判斷每筆傳輸是否支援韌性、延遲或資料移動需求。依最新拓撲同時量測原始交付期限與新的成本報告。

:::exam-lens 找出計費 hop 與所需故障邊界
對從 VPC 發出的合格 S3 與 DynamoDB 流量使用 gateway endpoint。將 interface endpoint 費用與 NAT 及私有連線需求比較。Regional NAT gateway 可簡化路由設定，而使用時數會依受支援 AZ 計算。宣稱整體節省前，請驗證完整流量路徑與可用性。
:::

## 路由變更後檢查帳單

部署前選取兩個可比較的轉碼作業時段。記錄完成工作數、從 S3 取回的位元組、NAT 位元組及送到外部 API 的位元組。變更一個工作程序子網路的路由，再執行相同工作負載。驗證角色仍可讀取核准資產並寫入預期輸出。即使每項工作的路由成本改善，完成工作數增加也可能提高總傳輸費。

從另一個 AZ 檢查私有 endpoint 存取。故障演練期間，讓替代子網路中的工作程序執行相同讀寫檢查。若有一項失敗，請先檢查 route table 關聯與 endpoint policy，再移動其餘工作負載。變更後檢視每小時費用與流量，並依觀察到的需求計算預期月費。如果帳單仍顯示 NAT 處理費，找出仍使用 default route 的外部 API 或套件存放庫流量，並分別納入計算。
