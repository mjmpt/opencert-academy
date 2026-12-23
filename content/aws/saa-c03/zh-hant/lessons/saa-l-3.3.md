---
id: saa-l-3.3
exam: saa-c03
exam_version: "exam guide revision 1.1 (2026-10-29)"
objective_ids: [saa-3.3]
lang: zh-hant
title: "選擇高效能資料庫：引擎、關聯式與非關聯式及專用選項"
summary: "依資料模型、存取模式與新鮮度需求選擇資料庫，並驗證代表性查詢的成本。"
origin: ai-draft
sources:
  - url: https://docs.aws.amazon.com/amazondynamodb/latest/developerguide/Introduction.html
    title: "What is Amazon DynamoDB?"
    checked: 2026-12-23
    expect: ["key-value", "document"]
  - url: https://docs.aws.amazon.com/amazondynamodb/latest/developerguide/capacity-mode.html
    title: "DynamoDB read/write capacity modes"
    checked: 2026-12-23
    expect: ["on-demand", "provisioned"]
  - url: https://docs.aws.amazon.com/amazondynamodb/latest/developerguide/read-write-operations.html
    title: "DynamoDB read and write operations"
    checked: 2026-12-23
    expect: ["4 kb", "strongly consistent", "one-half read unit"]
  - url: https://docs.aws.amazon.com/cli/latest/userguide/cli_dynamodb_code_examples.html
    title: "Amazon DynamoDB examples using AWS CLI"
    checked: 2026-12-23
    expect: ["get-item", "return-consumed-capacity"]
  - url: https://docs.aws.amazon.com/AmazonRDS/latest/AuroraUserGuide/CHAP_Limits.html
    title: "Quotas and constraints for Amazon Aurora"
    checked: 2026-12-23
    expect: ["256 tib", "128 tib", "storage size limits"]
  - url: https://docs.aws.amazon.com/memorydb/latest/devguide/what-is-memorydb.html
    title: "What is Amazon MemoryDB?"
    checked: 2026-12-23
    expect: ["valkey", "redis oss"]
  - url: https://docs.aws.amazon.com/redshift/latest/mgmt/welcome.html
    title: "What is Amazon Redshift?"
    checked: 2026-12-23
    expect: ["data warehouse", "serverless"]
  - url: https://docs.aws.amazon.com/timestream/latest/developerguide/AmazonTimestreamForLiveAnalytics-availability-change.html
    title: "Amazon Timestream for LiveAnalytics availability change"
    checked: 2026-12-23
    expect: ["close new customer access", "6/20/25"]
review:
  expert: { by: "", date: "" }
  second: { by: "", date: "" }
status: draft
---

:::brief 遊戲上線混合了四種資料庫工作負載
一款手機遊戲需要依玩家 ID 查詢個人資料、為購買項目維護庫存帳本、顯示排行榜，並在夜間執行留存報表。初版原型把所有功能放在一個 MySQL 執行個體中。報表掃描的資料量太大，晚上尖峰時會延遲玩家個人資料請求。架構工單要求為每種流程選擇不同資料模型，並驗證其效能。
:::

## 先寫出讀寫合約

說明應用程式在查詢資料前已知的資訊。個人資料查詢已知玩家 ID，只需讀取一個項目。排行榜查詢前百名分數，且可以接受短暫更新延遲。購買操作必須將訂單與庫存異動一起記錄。留存報表會掃描事件歷程、分組記錄並聯結多個資料集。每種操作的請求形狀與一致性需求不同。把一種操作的 schema 複製到其他系統，可能增加讀寫路徑成本，也會使驗證更困難。

| 操作 | 候選服務 | 評估理由 |
|---|---|---|
| 依固定識別碼擷取或更新單一玩家 | DynamoDB | 直接讀取項目，且能將流量分散到許多玩家 key |
| 記錄購買並核對相關庫存 | Amazon RDS 或 Amazon Aurora | 關聯式 schema、joins、constraints 與 transaction semantics |
| 快速更新記憶體中的分數並讀取排行 | 與相容引擎搭配的 ElastiCache，或 MemoryDB | 判斷另一個儲存是否為 source of truth，或是否需要耐久的主要記憶體資料庫 |
| 掃描並彙總留存歷程 | Redshift，或採用 Athena 與 S3 的分析設計 | 分析工作可獨立於個人資料與購買路徑執行 |

Amazon RDS 提供受管關聯式引擎。依應用程式相容性、SQL 功能與遷移需求選擇引擎。Aurora 提供與 MySQL 和 PostgreSQL 相容的引擎，以及分散式 cluster volume。支援的 cluster volume 上限依引擎版本而異。AWS 目前文件列出相容版本最高可達 256 TiB，其他版本的限制較低，包括 128 TiB。依計畫採用的確切引擎版本，確認 extensions 支援與容量限制。剛完成購買的查詢若必須讀到已提交結果，請使用 cluster writer。

排行榜可用 sorted set 儲存分數並提供排名操作。檢查兩位玩家分數相同，以及更新送達兩次時的行為。判斷排名是否能從耐久的對戰結果重建。可重建的排名可放在 cache 後方；將記憶體資料結構當成主要資料庫的有狀態服務則需要耐久性設計。Amazon MemoryDB 相容於 Valkey 與 Redis OSS。依應用程式 client 檢查所選引擎與 command 版本，並在基準測試中執行具代表性的排名查詢。

專用資料庫可以直接表達其他存取模式。Amazon Neptune 適合跨關係 traversal。Amazon DocumentDB 適合完成功能相容性評估後的受支援 MongoDB 相容文件工作負載。Amazon OpenSearch Service 適合搜尋與日誌分析。時間戳記指標可評估 time-series 服務。Amazon Timestream for LiveAnalytics 已於 2025 年 6 月停止接受新客戶，因此設計新部署時請檢查可用的時間序列選項。

## 在代表性 DynamoDB key 上量測讀取容量

依服務已知的 key 設計個人資料表。使用 `playerId` 作為 partition key 時，一個請求即可取得該玩家的項目。若資料表另有 sort key，`GetItem` 必須同時提供兩個部分。若支援人員需要依不同 key 列出多位玩家，請建立合適的 query 路徑，並將它的成本與寫入影響納入設計。避免讓單一 key 承載某個繁忙日的所有事件。不同 key 值很多，只有在實際流量能分散時才有幫助。

[AWS CLI DynamoDB GetItem 範例](https://docs.aws.amazon.com/cli/latest/userguide/cli_dynamodb_code_examples.html) 會擷取單一項目並回報消耗的讀取容量。以下唯讀改寫假設已有訓練資料表，並含有字串 partition key `playerId`，沒有 sort key。請替換資料表名稱、測試玩家 ID 與 Region。範例計算使用可量測大小介於 4 KB 與 8 KB 的可丟棄 profile。

```bash
aws dynamodb get-item --region eu-west-1 --table-name PlayersTraining \
  --key '{"playerId":{"S":"player-991"}}' \
  --consistent-read --return-consumed-capacity TOTAL \
  --query 'ConsumedCapacity.{Table:TableName,Units:CapacityUnits}' \
  --output json
```

[DynamoDB 讀寫指南](https://docs.aws.amazon.com/amazondynamodb/latest/developerguide/read-write-operations.html) 說明項目以 4 KB 為單位讀取。6 KB 的項目須向上取整為兩個單位。此範例的強一致性讀取會消耗兩個單位。相同項目的最終一致性讀取消耗一個，等效大小的交易式讀取消耗四個。以 provisioned mode 計算，這類項目每秒約 500 次強一致性讀取，該請求量需要 1,000 個 read capacity unit。資料表其他位置或索引也需要容量。唯讀命令會投影實際消耗值，不會輸出 profile。

抵達模式難以預測時，on-demand capacity 很實用。它仍有配額與擴展行為，因此要演練預期尖峰並監控遭節流請求與延遲。Provisioned mode 可定義穩定需求的容量，並使用 Auto Scaling。任一模式都應依項目大小分布、尖峰輸送量與索引寫入放大估算。只用小型 profile 進行負載測試，無法代表含大型庫存屬性的 production table。

對庫存設計，比較讀取完整歷程項目的 profile 與只擷取現役裝備組合的 key 成本。如果限制檢查與大多數遊戲畫面只需要現役裝備組合，可能應將它與封存外觀項目分開。量測時使用實際序列化屬性大小。檢查玩家資料是否足夠小，能留在第一個 read-unit 邊界內，以及玩家增加項目後會如何變化。跨項目異動仍須保留交易或驗證規則。

## 透過交易與分析核實服務邊界

演練中建立合成付款與庫存異動，並依照約定的 transaction contract 驗證應用程式是否一起記錄兩者。使用合適的一致性設定驗證 profile 讀取。將同一個對戰結果執行兩次，確認排行榜符合預期更新政策。在使用 production 大小輸入測試前，先以小型已知事件集執行留存查詢。納入已解析與遭拒記錄數，以及報表 cutoff 時間。這些證據讓團隊能獨立檢查資料庫與分析行為。

將重新設計的應用程式與舊原型比較時，在與初次基準測試相同且受控的玩家流量下執行留存報表。分別量測報表完成時間與 profile 請求延遲。調整 profile 資料庫規模前，先檢查共用擷取相依服務是否已飽和。當部分輸入遲到時，也要確認隔離後的夜間報表仍使用預期的購買與玩家歷程。

若單點查詢的延遲目標是微秒等級，選擇 accelerator 前，先量測可接受最終一致性的重複讀取比例。Cache miss 或強一致性讀取仍可能需要存取底層 DynamoDB table。除了快取請求，也要比較完整混合工作負載。如果某個項目會隨時間變得很大，且存取模式允許，請分離 profile 路徑很少使用的資料，讓重複讀取維持精簡。

:::exam-lens 依存取模式與正確性需求做決定
應用程式需要的交易與 joins 適合關聯式儲存，依 key 設計的存取適合 DynamoDB，大量掃描則使用分析引擎。不同工作負載可能以不同表示法使用相同事件歷程。將請求速率換算容量前，先檢查一致性與項目大小。
:::
