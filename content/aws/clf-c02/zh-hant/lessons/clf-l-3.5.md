---
id: clf-l-3.5
exam: clf-c02
exam_version: "exam guide revision 1.3 (2026-10-29), latest on the revisions page"
objective_ids: [clf-3.5]
lang: zh-hant
title: "AWS 上的網路服務：VPC、子網路、安全群組、網路 ACL 與 Route 53"
summary: "了解 VPC 的配置架構、流量如何到達公用與私有子網路、具狀態安全群組與無狀態網路 ACL 的差異，以及 DNS 與邊緣服務如何路由使用者。"
origin: ai-draft
sources:
  - url: https://docs.aws.amazon.com/vpc/latest/userguide/what-is-amazon-vpc.html
    title: "What is Amazon VPC? (AWS documentation)"
    checked: 2026-11-24
    expect: ["subnet", "internet gateway"]
  - url: https://docs.aws.amazon.com/vpc/latest/userguide/vpc-security-groups.html
    title: "Control traffic to your AWS resources using security groups (AWS documentation)"
    checked: 2026-11-24
    expect: ["stateful"]
  - url: https://docs.aws.amazon.com/vpc/latest/userguide/vpc-network-acls.html
    title: "Control subnet traffic with network access control lists (AWS documentation)"
    checked: 2026-11-24
    expect: ["stateless"]
  - url: https://docs.aws.amazon.com/Route53/latest/DeveloperGuide/Welcome.html
    title: "What is Amazon Route 53? (AWS documentation)"
    checked: 2026-11-24
    expect: ["DNS", "health checking"]
  - url: https://docs.aws.amazon.com/global-accelerator/latest/dg/what-is-global-accelerator.html
    title: "What is AWS Global Accelerator? (AWS documentation)"
    checked: 2026-11-24
    expect: ["static IP addresses"]
  - url: https://docs.aws.amazon.com/cli/latest/reference/ec2/describe-vpcs.html
    title: "describe-vpcs (AWS CLI Command Reference)"
    checked: 2026-12-24
    expect: ["Describes your VPCs", "VpcId"]
review:
  expert: { by: "", date: "" }
  second: { by: "", date: "" }
status: draft
---

:::brief SaaS 入口網站 VPC 架構設計
一家 SaaS 公司正在 `eu-west-1` 建置正式環境 VPC，並制定了四項明確規則：客戶必須能透過自動 DNS 容錯移轉連線到 `portal.example.com`、必須在子網路邊界明確封鎖惡意 IP 網段（`203.0.113.0/24`）、網頁伺服器須位於私有子網路並能向外下載作業系統修補程式，且 PostgreSQL 資料庫不可有任何網際網路暴露。分層配置 **Route 53**、**公用／私有子網路**、**NAT Gateway**、**Network ACLs** 與 **Security Groups**，即可乾淨俐落地滿足每一項要求。
:::

## 追蹤 Amazon VPC 架構中的流量路徑

一個 **Amazon VPC** 涵蓋單一 **AWS Region** 並擁有選定的 CIDR 區塊（例如 `10.0.0.0/16`），內部可劃分為多個**子網路（subnets）**，且**每個子網路只會存在於恰好一個 Availability Zone 內**。

```oca-walkthrough
{
  "id": "clf-l-3-5-vpc-traffic-flow",
  "mode": "flow",
  "platform": "Amazon VPC Multi-Tier Networking",
  "title": "Route 53、IGW、Network ACLs、Security Groups 與 NAT Gateway 如何保護三層式應用程式",
  "caption": "Route 53 將主機名稱解析至已設定的公用 ALB。Internet Gateway 承載公用流量，Network ACLs 在子網路邊界進行過濾，具狀態的 Security Groups 則限制 ALB 至應用程式再至資料庫的存取。私有伺服器可透過 NAT Gateway 發起對外連線。",
  "trademark": "Original OpenCert Academy architectural diagram based on AWS documentation. Amazon Web Services and AWS are trademarks of Amazon.com, Inc. or its affiliates. OpenCert Academy is not affiliated with or endorsed by Amazon Web Services.",
  "nodes": [
    { "id": "r53", "role": "全球 DNS", "label": "Route 53 + IGW" },
    { "id": "pub", "role": "公用子網路", "label": "NACL + ALB + NAT GW" },
    { "id": "app", "role": "私有子網路", "label": "應用程式層 (SG 僅允許 ALB)" },
    { "id": "db", "role": "隔離島子網路", "label": "資料庫層 (僅開放 Port 5432)" }
  ],
  "edges": [
    { "from": "r53", "to": "pub", "label": "HTTPS 443" },
    { "from": "pub", "to": "app", "label": "SG-to-SG 8080" },
    { "from": "app", "to": "db", "label": "SG-to-SG 5432" }
  ],
  "steps": [
    {
      "label": "1. 透過健康檢查容錯移轉解析 portal.example.com（Route 53 + IGW）",
      "note": "Route 53 會回傳已設定的 ALB DNS 記錄。當主要目標未通過已設定的健康評估時，容錯移轉路由可改為回傳備援記錄。用戶端會透過 Internet Gateway (IGW) 連線至公用 ALB。",
      "activeNodes": ["r53"],
      "states": { "r53": "健康檢查 = Healthy" },
      "badge": "公用子網路的路由表具有指向 IGW 的 0.0.0.0/0 項目"
    },
    {
      "label": "2. 在子網路邊界明確拒絕惡意 CIDR（Network ACL）",
      "note": "由於 Security Groups 僅支援允許規則，請在承載 ALB 與 NAT Gateway 的公用子網路上，於規則 100（允許全部）之前新增無狀態 Network ACL 規則 90（拒絕 203.0.113.0/24）。",
      "activeNodes": ["r53", "pub"],
      "activeEdge": "r53->pub",
      "states": { "pub": "規則 90 封鎖攻擊者" },
      "badge": "NACL 為無狀態、子網路層級、具編號，且支援明確拒絕"
    },
    {
      "label": "3. 串聯具狀態 Security Groups 並透過 NAT Gateway 路由修補流量",
      "note": "私有應用程式子網路沒有直接通往 IGW 的路由。其 0.0.0.0/0 路由指向 NAT Gateway，讓主機能主動發起對外連線（例如抓取作業系統修補程式）。NAT Gateway 不會依用途過濾流量。sg-web 僅允許來自 sg-alb 的 8080 傳入流量。",
      "activeNodes": ["pub", "app"],
      "activeEdge": "pub->app",
      "states": { "app": "經由 NAT GW 僅限對外發起" },
      "badge": "Security Groups 具狀態（回應流量自動獲得允許）"
    },
    {
      "label": "4. 將資料庫封裝在隔離的私有子網路內",
      "note": "資料庫子網路沒有任何網際網路路由；sg-db 僅接受來自 sg-web 的連接埠 5432 流量。當私有子網路需要存取 S3 或 DynamoDB 而不經過網際網路時，請使用 VPC Endpoints。",
      "activeNodes": ["app", "db"],
      "activeEdge": "app->db",
      "states": { "db": "無網際網路路由" },
      "badge": "縱深防禦：私有路由搭配串聯式 Security Groups"
    }
  ]
}
```

## Security Groups 與 Network ACLs 的比較（CLF-C02 必考表）

| 特性 | Security Group（安全群組） | Network ACL（網路存取控制清單） |
|---|---|---|
| **附加對象** | **執行個體／ENI** | **子網路（Subnet）** |
| **狀態追蹤** | **具狀態（Stateful）**（自動允許回應流量） | **無狀態（Stateless）**（必須明確允許回應的臨時連接埠） |
| **規則類型** | **僅允許（Allow）規則**（無法明確拒絕特定 IP） | **允許（Allow）與拒絕（Deny）規則皆可** |
| **評估順序** | 一併評估**所有規則** | 依**規則編號遞增順序**評估（第一條相符即決定） |
| **預設行為** | 新建 SG 拒絕所有傳入、允許所有傳出 | 預設 NACL 允許所有傳入與傳出 |

## 跨 VPC、DNS 與邊緣網路服務

| 服務 | 範圍／層級 | 主要職責 |
|---|---|---|
| **VPC Peering** | 兩個 VPC 之間的私有 1 對 1 連結 | 低延遲私有路由（**非遞移**：A 連 B 且 B 連 C，並不會連通 A 與 C） |
| **AWS Transit Gateway** | 區域集中式網路樞紐 | 連接數十至數百個 VPC 以及地端 VPN／Direct Connect 連線，避免網狀拓撲失控 |
| **VPC Endpoints / AWS PrivateLink** | 私有 AWS 骨幹網路連線 | 無須 IGW 或 NAT Gateway 即可私有存取 S3、DynamoDB 或合作夥伴服務 |
| **Amazon Route 53** | 全球 DNS 與網域註冊商 | 網域註冊、DNS 路由（簡單、加權、延遲、容錯移轉、地理位置）與**健康檢查** |
| **Amazon CloudFront** | HTTP/HTTPS CDN 邊緣快取 | 在接近全球使用者的邊緣據點快取網頁與媒體內容 |
| **AWS Global Accelerator** | 網路層（TCP/UDP）搭配**兩個靜態 Anycast IP 位址** | 透過 AWS 骨幹網路為非 HTTP 或固定 IP 工作負載提供快速、確定的全球路由與即時容錯移轉 |

透過一次限縮範圍的讀取來確認 VPC 身分與主要 CIDR：

```bash
aws ec2 describe-vpcs \
  --vpc-ids vpc-0123456789abcdef0 \
  --query 'Vpcs[0].{Id:VpcId,Cidr:CidrBlock,State:State}' \
  --region eu-west-1 \
  --output json
```

```json
{
  "Id": "vpc-0123456789abcdef0",
  "Cidr": "10.30.0.0/16",
  "State": "available"
}
```

## 修改規則前先診斷整條路徑

上方的 CLI 範例是刻意縮限範圍的清冊讀取，僅能確認單一 VPC ID、其主要 CIDR 區塊以及在 `eu-west-1` 的狀態。它不會顯示有哪些子網路、哪一張路由表與子網路關聯、安全群組是否允許來源，也不會顯示 DNS 是否解析到預期的端點。標示為 `available` 的 VPC 裡面仍可能存在無法連線的資料庫，因此切勿將這筆查詢結果解讀為入口網站已可正常連線。

遇到入口網站逾時，請從呼叫端一路追蹤到資料庫，並在每個邊界收集證據。首先確認 `portal.example.com` 是否解析至預期的公用端點，且所有 Route 53 健康檢查或容錯移轉記錄都指向正確目標。接著找出負載平衡器所在的子網路，檢查該子網路關聯的路由表。公用子網路需要指向 Internet Gateway 的路由，以及適當的公用位址路徑以承載網際網路來源流量。私有應用程式子網路通常會透過 NAT Gateway 執行對外套件更新，但該路由不會允許網際網路主動發起連向應用程式的連線。資料庫子網路更不應該僅因應用程式需要存取資料庫，就配置公用路由。

接著針對確切的五元組（five-tuple）測試安全控制：來源位址、來源連接埠、目的位址、目的連接埠與通訊協定。當架構採用串聯設計時，資料庫 ENI 上的安全群組應允許來自應用程式安全群組的 TCP 5432 流量。安全群組具狀態，因此已允許連線的回應流量會自動獲得追蹤。Network ACL 則為無狀態且關聯於子網路，因此其依序排列的傳入與傳出規則必須同時放行去程與回程封包。即使自訂 ACL 允許傳入 5432，只要阻擋了回應路徑，依然會造成逾時。NACL 也不能用來取代限縮資料庫安全群組的動作。

請善用觀察結果區分可能原因。如果 DNS 回傳了錯誤位址，修改路由規則並不會修好用戶端。如果解析正確但封包從未抵達負載平衡器，請檢查公用路由、位址指派與子網路傳入 ACL。如果負載平衡器健康但應用程式無法開啟 TCP 5432，請驗證應用程式至資料庫的路由、兩端的安全群組、NACL 回程連接埠以及資料庫接聽程式狀態。記錄時間戳記與來源／目的資訊，以便比對日誌條目。一次成功的 TCP 交握僅證明從該測試位置具備傳輸層可達性，並不能證明應用程式持有有效的資料庫憑證或查詢本身正確。

進行變更前，請先擷取現有的路由表關聯與規則順序。每次僅執行一項核准的變更，再從同一個來源重複相同測試。如果結果變得更糟，請回復該項特定變更，切勿一口氣開放所有傳入流量。請避免為了診斷方便而對資料庫管理開放 `0.0.0.0/0`；過於寬鬆的允許規則會掩蓋真正的路徑錯誤，同時讓服務暴露給非預期來源。復原之後，請記錄實際阻擋路徑的控制項目，並在部署審查中加入迴歸檢查。

針對變更視窗紀錄，請一併包含用戶端子網路與 AZ、解析出的目的位址、測試時間、路由表 ID、相關安全群組 ID 以及 NACL 規則編號。使用同一組用戶端與目標比對一次變更前後的請求。簡短的封包擷取或連線日誌能顯示 SYN 是否抵達目標、回應是否返回，但無法取代檢查應用程式驗證或資料庫健康狀態。請設定客觀的停止條件（例如五分鐘測試視窗內未完成成功交握），並註明誰有權核准回復。第一條路徑打通後，請再次檢查第二個子網路，避免誤把單一 AZ 路由修復當作完整修正。編輯前先保存舊有關聯與規則的主控台或 CLI 快照，能讓維運人員擁有一份精準且可逆的變更計畫，也方便下一位值班工程師追蹤。

:::predict 檢查前先預測：某位安全工程師需要在整個公用子網路層級**明確封鎖**來自單一惡意 CIDR（`203.0.113.0/24`）的所有傳入封包。他應該將拒絕（Deny）規則加到 **Security Group** 還是 **Network ACL**？
**加到 Network ACL。** **Security Groups 僅支援允許（Allow）規則**，無法建立明確拒絕規則。**Network ACLs** 運作在子網路邊界，會依編號遞增順序評估允許與拒絕規則。
:::

:::warning VPC 與邊緣網路考試陷阱
- **誤以為 NAT Gateway 能讓網際網路主動連線到私有執行個體**：NAT Gateway 僅允許由私有端**主動對外發起**的連線。
- **在自訂 Network ACL 上忘記設定回程流量規則**：NACL 是**無狀態**的，因此傳入與傳出的回應規則都必須成對設定。
- **混淆 CloudFront 與 Global Accelerator**：**CloudFront** 在邊緣據點快取 HTTP 內容；**Global Accelerator** 則提供**兩個靜態 IP 位址**並透過 AWS 全球網路路由 TCP/UDP 流量。
:::

:::exam-lens CLF-C02 Domain 3 (clf-3.5) 檢查重點
- 掌握 VPC 基本元件：**VPC**（1 個 Region）、**Subnet**（1 個 AZ）、**Internet Gateway**（公用子網路雙向網際網路）、**NAT Gateway**（私有子網路僅限對外網際網路）、**VPC Endpoint**（私有存取 AWS 服務）。
- 精通 **Security Groups**（執行個體層級、**具狀態**、**僅允許**）與 **Network ACLs**（子網路層級、**無狀態**、具編號之**允許與拒絕**）。
- 區分 **VPC Peering**（非遞移 1 對 1）與 **Transit Gateway**（集中樞紐），以及 **Route 53**（DNS + 健康檢查）、**CloudFront**（CDN 快取）與 **Global Accelerator**（透過 AWS 網路的靜態 IP）。
:::
