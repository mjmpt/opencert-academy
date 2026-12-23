---
id: saa-l-3.4
exam: saa-c03
exam_version: "exam guide revision 1.1 (2026-10-29)"
objective_ids: [saa-3.4]
lang: zh-hant
title: "網路架構設計：VPC 配置、IP 位址、路由、Peering 與 Transit Gateway"
summary: "規劃位址空間，並追蹤 VPC peering 或 Transit Gateway 連線的雙向流量。"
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

:::brief 共用服務在一個 VPC 可用，在另一個 VPC 卻連不上
一家零售商為新應用程式與測試環境新增 VPC。兩者都必須連到既有的內部帳務服務，但兩個環境彼此仍須隔離。測試應用程式移到新子網路後，DNS 仍能解析帳務端點，客戶端卻無法完成請求。變更單要求設計可擴展的連線方式，並證明回程流量能抵達應用程式。
:::

## 建立連線附件前先保留位址空間

為需要互相路由的 VPC 與內部部署網路選擇不重疊的 CIDR 區塊。使用 Amazon VPC IP Address Manager，或由中央維護的位址計畫，追蹤配置與成長。每個子網路屬於一個 AZ。若某個層級必須承受 AZ 故障，請將該層級分散到不同 AZ，並為擴充、負載平衡器介面、VPC endpoints，以及暫時同時執行新舊版本的部署預留位址。記錄各層需要的私有子網路，並明確指定預期使用的 route table。

公有子網路會有一條通往 internet gateway 的網際網路路由。執行個體還需要合適的位址與網路控制，才能和外部對等端通訊。若路由與對外流量設計有此需求，私有子網路可透過 NAT gateway 存取允許的外部 IPv4 目的地。資料庫子網路可使用另一個僅允許必要網路的 route table。對標準 AWS IPv4 子網路配置，AWS 會保留前四個位址和最後一個位址。IPv4 `/26` 含有 64 個位址，其中 59 個可供指派。即使執行個體配額足夠，可用的介面位址仍可能限制上線作業。

此零售商可為應用程式 VPC 選擇 `10.40.0.0/16`，為帳務 VPC 選擇 `10.60.0.0/16`，並為測試環境保留另一個不同區塊。以能為未來層級留空間的方式切分應用程式子網路。記錄每個位址範圍的負責團隊，以及哪些範圍可出現在共用路由中樞。兩個 VPC 隔離時，重疊位址可能暫時沒有影響；一旦連線，路由便無法可靠判斷目的範圍屬於哪一個 VPC。若要使用重疊 CIDR 建立中樞附件，先規劃重新編址或服務層級存取。

本練習依據 [AWS 子網路大小指南](https://docs.aws.amazon.com/vpc/latest/userguide/subnet-sizing.html) 中的保留位址規則改寫。私有子網路與發布計畫僅供說明，並未配置 AWS 資源。

```oca-lab
{
  "id": "saa-l-3-4-vpc-addresses",
  "type": "subnet",
  "title": "檢查 AWS 子網路的位址容量",
  "prompt": "發布作業使用標準 AWS IPv4 子網路 10.40.10.0/26。請計算可指派的位址數量與可用範圍。",
  "trademark": "Amazon VPC and AWS are trademarks of Amazon.com, Inc. or its affiliates. OpenCert Academy is not affiliated with AWS.",
  "cidr": "10.40.10.0/26",
  "questions": [
    {"field":"usable","label":"可指派的 IPv4 位址","answer":"59","explain":"/26 含有 64 個位址。AWS 保留前四個和最後一個，因此剩下 59 個可指派位址。"},
    {"field":"first","label":"第一個可指派的 IPv4 位址","answer":"10.40.10.4","explain":"此子網路中以 .0、.1、.2 和 .3 結尾的位址皆為保留位址。"},
    {"field":"last","label":"最後一個可指派的 IPv4 位址","answer":"10.40.10.62","explain":"子網路最後一個位址是 10.40.10.63，AWS 會保留它，因此最後一個可指派位址是 .62。"}
  ]
}
```

如果某個 AZ 的子網路目前有 44 個介面使用位址，剩餘 15 個位址必須同時容納新機群與並行建立的介面。若變更會先新增 18 個介面再刪除舊介面，子網路會少 3 個位址。請在變更時段前調整部署位置或分階段上線。驗證報告應記錄實際子網路可用量與部署順序。

## 選擇符合拓撲的連線模型

| 需求 | 設計 | 驗證內容 |
|---|---|---|
| 兩個 VPC 需要直接的私有流量 | VPC peering | 對等連線已接受，且兩端 route table 都有對應路由 |
| 多個 VPC 需要區域路由中樞 | AWS Transit Gateway | 子網路路由指向中樞，且中樞上的 route table 與附件正確 |
| 應用團隊需要共用服務，但網路仍須分開 | 考慮 AWS PrivateLink | Endpoint 與服務設定正確，且無須路由整個應用 VPC CIDR |
| 一個 VPC 必須連到兩個 peer | 建立兩條獨立 peering，或採用支援轉送的路由設計 | 確認實際存在的路徑，特別是可能充當中介的 peer |

VPC peering 是一對一連線。若應用程式 VPC 與帳務 VPC peering，而帳務 VPC 再與測試 VPC peering，這不會讓應用程式 VPC 經由帳務 VPC 路由到測試 VPC。使用 hub 時，附件會關聯到一個 Transit Gateway route table。關聯的表格決定從該附件進入的流量如何轉送。Route propagation 則控制該附件的路由要公告到哪些 Transit Gateway route table。兩者可以分開設定。若正式環境與測試環境要共用部分服務，但不能彼此有一般路由，請使用不同的表格。

建立 VPC attachment 時，請在需要 Transit Gateway 連線的 AZ 選取附件子網路。檢查來源 VPC 子網路路由、與來源附件關聯的 Transit Gateway route table，以及接收端 VPC 子網路中用於回程的路由。來源子網路有符合目的地的路由只是其中一步。如果回程流量使用另一個 Transit Gateway route table，該表格也必須包含返回目的地的路由。請從每個預期來源子網路測試，因為 VPC main route table 不一定是特定子網路實際關聯的表格。

## 以唯讀方式檢查子網路路由

[AWS CLI route table 範例](https://docs.aws.amazon.com/cli/latest/reference/ec2/describe-route-tables.html#examples) 使用 `describe-route-tables` 檢視路由中繼資料。此唯讀改寫會選取一個既有沙盒 route table，並投影路由與子網路關聯。請替換示意用的 route table ID 與 Region。

```bash
aws ec2 describe-route-tables --region eu-west-1 \
  --route-table-ids rtb-0123456789abcdef0 \
  --query 'RouteTables[0].{VPC:VpcId,Subnets:Associations[].SubnetId,IPv4:Routes[?DestinationCidrBlock!=null].{Destination:DestinationCidrBlock,TransitGateway:TransitGatewayId,State:State}}' \
  --output json
```

在此模擬中，假設應用程式子網路的 table 有一條經由 Transit Gateway 到 `10.60.0.0/16` 的路由，另有一條供一般對外流量使用的 `0.0.0.0/0` 路由。封包目的地 `10.60.20.15` 會符合較明確的 `/16`。AWS 一般會採用最長前綴匹配。若另有一條更明確的 `10.60.20.0/24` 路由，該路由優先，可能會將服務流量導向其他目標。檢查路由狀態與目標。如果子網路沒有明確關聯，還要檢查 VPC main route table。另一個子網路所關聯的 table 即使看起來正確，測試端點仍可能使用不同的表格。

若來源子網路可路由到帳務服務，但帳務子網路沒有返回 `10.40.0.0/16` 的路由，單向路由清單可能看似正常，連線仍會逾時。檢查帳務 VPC 的 route table，以及與其附件關聯的 Transit Gateway table。分別畫出兩個方向的路徑，並確認流量進入 hub 時使用哪個關聯。只有在確認客戶端實際路徑後，才進一步檢查安全性規則。如果服務名稱會解析出多個位址，請另列服務可達性檢查清單。

從每個預期的應用程式子網路開始驗收測試。解析服務名稱、將目的位址與路由比對，並確認帳務請求成功。若只有測試子網路失敗，請比較其實際 route table 關聯與回程路由，以及正常運作的應用程式子網路。接著檢查應用程式流量所需的 security group 規則與子網路 network ACL。記錄來源子網路、目的位址、介面或附件，以及成功的應用程式回應。結案前確認只有核准的通訊路徑可用。

:::exam-lens 追蹤兩個方向如何選擇路由
位址計畫決定哪些網路可以連線。Peering 連接一對 VPC，Transit Gateway 則可提供具分段能力的路由中樞。沿著來源子網路的關聯追蹤每個目的地查詢，再追蹤返回客戶端的路徑。子網路容量與網路路由可達性要分開檢查。
:::
