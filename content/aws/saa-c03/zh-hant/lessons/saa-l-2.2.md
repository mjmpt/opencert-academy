---
id: saa-l-2.2
exam: saa-c03
exam_version: "exam guide revision 1.1 (2026-10-29)"
objective_ids: [saa-2.2]
lang: zh-hant
title: "高可用性基礎: 區域、可用區域、Route 53 與消除單點故障"
summary: "利用多 AZ、負載平衡、健全狀態檢查與 Route 53 路由設計能承受元件與可用區域故障的架構。"
origin: ai-draft
sources:
  - url: https://docs.aws.amazon.com/wellarchitected/latest/reliability-pillar/rel_fault_isolation_multiaz_region_system.html
    title: "REL10-BP01 Deploy the workload to multiple locations"
    checked: 2026-12-23
    expect: ["availability zones", "multiple locations"]
  - url: https://docs.aws.amazon.com/elasticloadbalancing/latest/application/target-group-health-checks.html
    title: "Health checks for Application Load Balancer target groups"
    checked: 2026-12-23
    expect: ["fails open", "target.responsecodemismatch"]
  - url: https://docs.aws.amazon.com/Route53/latest/APIReference/API_AliasTarget.html
    title: "Route 53 AliasTarget API reference"
    checked: 2026-12-23
    expect: ["evaluatetargethealth", "target groups"]
  - url: https://docs.aws.amazon.com/Route53/latest/DeveloperGuide/routing-policy.html
    title: "Choosing a routing policy"
    checked: 2026-12-23
    expect: ["latency", "weighted", "geolocation"]
  - url: https://docs.aws.amazon.com/Route53/latest/DeveloperGuide/health-checks-how-route-53-chooses-records.html
    title: "How Amazon Route 53 chooses records when health checking is configured"
    checked: 2026-12-23
    expect: ["evaluate target health", "secondary record"]
  - url: https://docs.aws.amazon.com/cli/latest/reference/elbv2/describe-target-health.html
    title: "AWS CLI reference: elbv2 describe-target-health"
    checked: 2026-12-23
    expect: ["--target-group-arn", "targethealthdescriptions"]
  - url: https://docs.aws.amazon.com/vpc/latest/userguide/nat-gateways-regional.html
    title: "Regional NAT gateways for automatic multi-AZ expansion"
    checked: 2026-12-23
    expect: ["regional nat gateway", "automatic mode"]
  - url: https://docs.aws.amazon.com/ebs/latest/userguide/ebs-multi-az-volumes.html
    title: "Amazon EBS Multi-AZ volumes"
    checked: 2026-12-23
    expect: ["standby replica", "synchronously replicates"]
review:
  expert: { by: "", date: "" }
  second: { by: "", date: "" }
status: draft
---

:::brief 理賠入口網站失去了唯一的可用區域
一家保險公司在單台 EC2 執行個體上執行其入口網站與 MySQL 資料庫。一次電力事故讓入口網站離線五小時。變更工單要求在單一可用區域故障時客戶仍能繼續提交理賠。業務目標為 99.95% 年度可用性。理賠人員也需要明確判斷故障前後提交的理賠是否已記錄。
:::

## 從瀏覽器到持久儲存追蹤理賠請求

一個區域包含多個可用區域（AZ）。EC2 執行個體與單 AZ EBS 磁碟區各自位於一個 AZ。子網路只屬於一個 AZ，因此選擇同一 AZ 的兩個子網路只是在同一故障邊界內取得兩個網段。Application Load Balancer（ALB）與 EC2 Auto Scaling 群組可橫跨不同 AZ 的子網路。在資料路徑上，RDS Multi-AZ 資料庫執行個體部署可在另一 AZ 提供待命執行個體。請使用資料庫端點而非儲存目前執行個體位址。將上傳檔案存放在跨 AZ 備援儲存的合適 S3 儲存類別中。對於仰賴區塊儲存的自管服務，EBS 在受支援組態下也提供 Multi-AZ 磁碟區。請將運算與應用程式復原和磁碟區容錯移轉分開規劃。

入口網站必須在理賠交易層級維持存活，包含文件上傳與對應資料庫記錄。資料庫認可後遺失 HTTP 回應的客戶可能會重試。用戶端產生的提交 ID 可讓應用程式查詢首次嘗試而非建立重複理賠。工作階段狀態也必須承受目標變更。若瀏覽器可能重新連線至任意執行個體，該執行個體必須能從共用存放區找到既有工作階段或依用戶端請求驗證工作階段。

尋找瀏覽器到資料庫明顯路徑之外的相依項目。例如入口網站可能需要呼叫外部位址驗證服務。若使用可用區域級公有 NAT gateway，請為每個 AZ 配置獨立閘道與本機路由。或是在適合設計時使用 Regional NAT gateway，透過單一區域級閘道 ID 提供跨 AZ 傳出。自動模式下閘道會擴展至存在工作負載的 AZ。[VPC 使用者指南](https://docs.aws.amazon.com/vpc/latest/userguide/nat-gateways-regional.html) 說明了兩種模式與路由配置。從每個存活子網路測試傳出呼叫，並考量下游的來源位址允許清單。

## 在故障發生前預留容量

假設負載測試顯示理賠提交尖峰為每秒 180 請求，三個 AZ 中每個 AZ 的目標可安全承載每秒 90 請求。機群平時每個 AZ 承載每秒 60 請求。單一 AZ 停止服務時，健康的兩 AZ 各承載 90，在假設條件下剛好涵蓋尖峰。請為流量不均、同時部署與資料庫連線爭用增加餘量。目標是在受損 AZ 退出時由既有健康容量繼續服務，因為啟動新執行個體可能超過應用程式容忍時間。

99.95% 年度可用性在 365 天中的示範預算約為 4 小時 23 分鐘。五小時事故已超出該預算。對 Web 層 99.99% 與資料庫層 99.95% 的獨立串聯相依進行粗略估算，整體約為 99.94%。這說明若復原最慢的是資料庫，改善很少失敗的層級效果有限。產品 SLA 依自身條款衡量。追蹤入口網站目標時，請透過外部探測與正式環境遙測統計成功的理賠交易。

:::predict 三 AZ 機群尖峰需要 180 請求/秒，每個 AZ 可承載 75。它能在尖峰承受單 AZ 故障嗎？
存活的兩個 AZ 合計只能承載每秒 150 請求。請增加每個 AZ 的預先佈建容量、降低尖峰負載，或允許將需求拉回容量內的降級模式。
:::

## 變更期間檢查目標群組

為沙盒中的理賠接聽程式調整第一個 [AWS CLI target-health 範例](https://docs.aws.amazon.com/cli/latest/reference/elbv2/describe-target-health.html#examples)。此命令為唯讀操作。請替換為沙盒目標群組 ARN 並使用其區域。帳戶號碼與識別碼僅供示範。

```bash
target_group_arn='arn:aws:elasticloadbalancing:eu-west-1:111122223333:targetgroup/claims-training/73e2d6bc24d8a067'
aws elbv2 describe-target-health --region eu-west-1 \
  --target-group-arn "$target_group_arn" \
  --query 'TargetHealthDescriptions[].{Target:Target.Id,State:TargetHealth.State,Reason:TargetHealth.Reason}' \
  --output json
```

以下模擬輸出從回應結構描述投影出目標 ID、狀態與原因。健康目標沒有原因代碼。第二個目標傳回了超出所設成功比對器範圍的回應碼。

```json
[
  {"Target": "i-0123456789abcdef0", "State": "healthy", "Reason": null},
  {"Target": "i-0fedcba9876543210", "State": "unhealthy", "Reason": "Target.ResponseCodeMismatch"}
]
```

如果新部署目標在健全狀態檢查路徑上全部傳回重導向，請確認探測連接埠、路徑與比對器接受的狀態碼。確認該路徑確實測試了處理請求的能力。請另外探測完整理賠交易，讓維運人員仍能看見資料庫故障。若啟用 AZ 內的目標群組所有目標皆異常，ALB 可能執行 fail open 並繼續將流量路由給它們。因此全機群故障期間看見請求到達異常目標是可能的。請診斷回應碼本身，不要只為了儀表板變綠而放寬比對器。

## 為每個端點選擇 DNS 決策

目標檢查回答 ALB 是否應將請求送往特定後端；Route 53 選擇 DNS 答案。當 Route 53 別名指向 ALB 並啟用 `EvaluateTargetHealth` 時，每個包含已登錄目標的關聯目標群組都必須有健康目標，而沒有已登錄目標的關聯目標群組會視為異常。上線期間關聯目標群組前，請檢視空群組對別名的影響。對於容錯移轉配對，請維持健康次要端點，並獨立於 ALB 個別目標測試其健全狀態組態。

Route 53 變更選擇後，遞迴解析器仍可能傳回先前快取的答案。應用程式也需處理重試與既有連線。演練期間請同時從一般解析器用戶端與全新 DNS 查詢進行量測。維護端點應告知客戶是否可接受理賠。健康的維護頁可減少區域中斷時的困惑，而達成提交目標則需要可用的復原堆疊。

| DNS 需求 | Route 53 原則 | 維運決策 |
|---|---|---|
| 主要端點異常時使用備援端點 | Failover | 驗證主要端點故障行為，包含次要端點同時故障的情況 |
| 變更期間轉移部分 DNS 回應 | Weighted | 確認實際請求率，因為 DNS 快取會分離權重與流量 |
| 優先選擇對使用者延遲較低的區域 | Latency | 在候選區域部署就緒的應用程式堆疊 |
| 依地理位置將使用者對應至端點 | Geolocation | 為無更精確相符項目的位置提供預設記錄 |

## 執行單 AZ 驗收測試

在隔離環境執行經核准演練，將單一 AZ 的應用程式目標下線。記錄各 AZ 健康目標數、理賠成功率、復原時間與測試理賠 ID。比對每筆已接受理賠的上傳與資料庫結果。納入一次傳出驗證呼叫，以找出架構審查遺漏的路由相依項目。接著恢復該 AZ 並確認健康容量回歸後再測試下一個故障。區域級災難復原需要具獨立驗收標準的專門演練。

:::exam-lens 將部署邊界對應至故障範圍
單一 AZ 內的多台執行個體可提升執行個體備援。承受 AZ 遺失需要在另一 AZ 擁有就緒容量與存活資料路徑。ALB 健全狀態控制目標選擇，Route 53 健全狀態控制 DNS 選擇。針對題目描述的故障選擇合適的路由原則與復原機制。
:::
