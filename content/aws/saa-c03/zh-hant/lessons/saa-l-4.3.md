---
id: saa-l-4.3
exam: saa-c03
exam_version: "exam guide revision 1.1 (2026-10-29)"
objective_ids: [saa-4.3]
lang: zh-hant
title: "成本最佳化資料庫：容量模式、無伺服器選項與承諾方案"
summary: "比較 on-demand 容量、無伺服器暫停、快取與價格承諾前，先量測資料庫使用率與應用程式延遲。"
origin: ai-draft
sources:
  - url: https://docs.aws.amazon.com/AmazonCloudWatch/latest/monitoring/Database-Insights.html
    title: "CloudWatch Database Insights"
    checked: 2026-12-23
    expect: ["database insights", "performance"]
  - url: https://docs.aws.amazon.com/amazondynamodb/latest/developerguide/on-demand-capacity-mode.html
    title: "DynamoDB on-demand capacity mode"
    checked: 2026-12-23
    expect: ["previous peak", "read request units"]
  - url: https://docs.aws.amazon.com/amazondynamodb/latest/developerguide/capacity-mode.html
    title: "DynamoDB read/write capacity modes"
    checked: 2026-12-23
    expect: ["on-demand", "provisioned"]
  - url: https://docs.aws.amazon.com/amazondynamodb/latest/developerguide/TTL.html
    title: "Using Time To Live in DynamoDB"
    checked: 2026-12-23
    expect: ["few days", "unix epoch time"]
  - url: https://docs.aws.amazon.com/AmazonRDS/latest/AuroraUserGuide/aurora-serverless-v2-auto-pause.html
    title: "Scaling to zero ACUs with automatic pause and resume for Aurora serverless"
    checked: 2026-12-23
    expect: ["rds proxy", "zero acus"]
  - url: https://docs.aws.amazon.com/cli/latest/reference/rds/describe-db-clusters.html
    title: "AWS CLI reference: describe-db-clusters"
    checked: 2026-12-23
    expect: ["serverlessv2scalingconfiguration", "secondsuntilautopause"]
  - url: https://docs.aws.amazon.com/AmazonRDS/latest/AuroraUserGuide/Aurora.Overview.StorageReliability.html
    title: "Amazon Aurora storage"
    checked: 2026-12-23
    expect: ["i/o-optimized", "cluster volume"]
  - url: https://docs.aws.amazon.com/savingsplans/latest/userguide/plan-types.html
    title: "AWS Savings Plans types"
    checked: 2026-12-23
    expect: ["database savings plans", "dynamodb"]
review:
  expert: { by: "", date: "" }
  second: { by: "", date: "" }
status: draft
---

:::brief 三個資料庫都在付費，但只有一個持續繁忙
一家軟體公司執行 RDS PostgreSQL production 資料庫、DynamoDB session table 與開發用 Aurora cluster。Production CPU 的月平均看起來很閒，但月底財務報表會出現尖峰。Session table 在平日有高峰，其他時段則長時間閒置。開發人員每天只使用 Aurora 幾個小時。工單要求降低成本，且不能增加客戶逾時，也不能失去每月結帳能力。
:::

## 比較各工作負載的成本來源

檢查運算、請求、儲存、I/O、資料傳輸與保留的備份。將新增複本或 cache 的預期成本列入，再計算縮小 primary 能省下多少。以具代表性的活躍負載，為報表與容錯移轉預留預算。例如，資料庫 CPU 平均使用率為 20%，仍可能是適當規模，因為關鍵報表期間接近飽和，或真正瓶頸是記憶體壓力。使用 CloudWatch Database Insights 與應用程式指標找出尖峰期間的工作。承諾增加 primary 容量前，先比較索引查詢或移動報表的方案。

| 工作負載行為 | 候選方案 | 比較內容 |
|---|---|---|
| 資源使用可預測且持續的交易工作負載 | 適當規模的佈建 RDS 或 Aurora 與符合條件的價格選項 | CPU、等待、儲存 I/O，以及報表尖峰後的利用率 |
| DynamoDB table 的讀寫量不確定或間歇發生 | On-demand capacity | 實際請求組合、先前尖峰與量測到的節流成本 |
| DynamoDB 基準可預測且每天有尖峰 | Provisioned capacity 搭配 Auto Scaling 或合適排程 | 佈建單位、使用單位，以及尖峰開始後最初幾分鐘的容量 |
| 開發 cluster 閒置數小時 | 支援暫停與恢復的 Aurora Serverless v2 | 實際容量、閒置期間與重新連線延遲 |
| 繁忙 primary 上重複且可接受過期資料的讀取 | 經量測的 cache 試用 | 額外 cache 費用、延遲、命中率與冷啟動影響 |

若報表可接受非同步更新，有些報表可從複本執行。另一些可移到獨立分析路徑，例如資料倉儲或策展後的 S3 匯出。月底演練時，驗證報表總額相同且應用程式回應時間符合需求。讀取複本會增加運算與可能的其他費用，請將總成本和舊環境比較。Aurora cluster 應以相同工作負載比較 Aurora Standard I/O 費用與 Aurora I/O-Optimized 的執行個體及儲存總成本。

## 依據請求歷程配置 session 容量

DynamoDB on-demand 依讀取與寫入 request unit 計費。請根據實際 table class、項目大小與區域部署，確認目前資格與價格。同樣事件速率下，如果 session item 增大或索引增加寫入量，應用程式的 request unit 消耗也會不同。Provisioned mode 依設定的輸送量容量計費。Auto Scaling 可跟隨目標利用率，但它無法預先知道每個平日整點會開始的尖峰。使用流量歷程設計所需容量時段，再與實際節流及延遲比較。On-demand 會依流量調整，但仍有擴展行為與服務限制。

對能自然過期的 session 啟用 DynamoDB Time To Live（TTL）。以包含 Unix epoch 秒數的 DynamoDB Number 儲存到期時間。到期與實體刪除是兩個事件。由於 TTL 刪除可能需要數天，應用程式讀取時必須自行檢查 session 是否過期。也要估算清理完成前仍保留的儲存量。如果 table 複寫到其他 Region，請確認所選 global table mode 的 TTL 支援與複寫刪除費用。

## 檢查開發 cluster 的暫停設定

AWS 文件說明支援引擎組態的 [Aurora scaling to zero ACUs](https://docs.aws.amazon.com/AmazonRDS/latest/AuroraUserGuide/aurora-serverless-v2-auto-pause.html)。對符合條件且可接受恢復等待時間的 cluster，將最低值設為零。最低容量為 0.5 ACU 時仍會保留非零下限。部分連線或組態會阻止自動暫停，例如關聯的 RDS Proxy 維持開啟連線。請檢查實際 cluster 設定與觀察到的活動，不要假設開發環境就會暫停運算。

[AWS CLI describe-db-clusters 參考](https://docs.aws.amazon.com/cli/latest/reference/rds/describe-db-clusters.html) 說明這些值位於 `ServerlessV2ScalingConfiguration`。以下唯讀命令假設訓練 cluster 已存在。請替換示意 cluster 名稱與 Region，改用沙盒中的值。

```bash
aws rds describe-db-clusters --region eu-west-1 \
  --db-cluster-identifier dev-training \
  --query 'DBClusters[0].{Cluster:DBClusterIdentifier,Minimum:ServerlessV2ScalingConfiguration.MinCapacity,Maximum:ServerlessV2ScalingConfiguration.MaxCapacity,PauseAfterSeconds:ServerlessV2ScalingConfiguration.SecondsUntilAutoPause}' \
  --output json
```

對支援的零最低容量與閒置間隔設定，測試執行個體實際何時暫停。檢查 Database Insights 與 cluster 容量指標，並記錄恢復後從第一次連線到成功查詢的時間。比較時也要保留儲存、備份與其他持續性費用。如果探測程式每分鐘重新連線，可能會改變原本閒置的開發資料庫行為。決定可節省多少閒置運算前，先使用等同 production 的連線模式測試。

## 工作負載穩定後檢查承諾方案

Reserved DB Instances 依照條款，為符合條件且比對成功的 RDS 用量提供帳務折扣。AWS 也提供 Database Savings Plans，適用於指定資料庫服務與目前執行個體世代中的合格用量。依組織計畫中的變更，比較方案涵蓋費率與合格用量。承諾不會消除資料庫帳單的其他項目。驗證目前用量資格，不要把物件儲存、snapshot 或傳輸費用算入承諾基準。將預測與假設保留在核准紀錄中。

試行後檢查月底查詢回應、終端使用者延遲、DynamoDB 用量與開發容量。以相近工作負載與保留期間比較成本。某個項目可能變便宜，但卸載的處理工作轉移到其他服務後，總成本反而增加。標記節省前，請加上 cache、資料傳輸、分析掃描與保留 snapshot 費用。確認方案仍可使用保留的備份復原。

:::exam-lens 找出未使用資源以降低支出
根據量測到的請求需求選擇 DynamoDB 容量模式。在工作負載與 cluster 支援的情況下使用 Aurora Serverless v2 擴展與暫停。依實際查詢模式選用低成本讀取路徑與複本。將價格承諾放在最後一步，先確認所需容量。
:::

## 將維護時段與復原演練費用納入考量

比較下個月資料庫支出前，為每個訓練 cluster 加上工作負載標籤，並記錄重播、snapshot 還原、結構描述遷移或複本測試的計費期間。驗證期間的讀取量可能遠高於一般夜間。以正常流量模式加上這些活動來預估月成本，並另做一份依預期使用者成長估算的版本。

對開發 cluster，量測閒置一段時間後從首次連線嘗試到成功查詢的時間。另設應用程式回應時間驗收條件。暫停可降低運算用量，但重試可能延遲第一個請求。如果開發流程可接受這段延遲，就在該環境保留此設定，並定期確認閒置時段仍然存在。
