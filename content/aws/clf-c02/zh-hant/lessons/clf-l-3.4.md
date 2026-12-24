---
id: clf-l-3.4
exam: clf-c02
exam_version: "exam guide revision 1.3 (2026-10-29), latest on the revisions page"
objective_ids: [clf-3.4]
lang: zh-hant
title: "AWS 上的資料庫：RDS、Aurora、DynamoDB 與專用資料庫引擎"
summary: "比較自管與受管資料庫、關聯式與 NoSQL、適合快取與圖形或文件的專用引擎，以及 AWS DMS 如何以極短停機時間遷移資料庫。"
origin: ai-draft
sources:
  - url: https://docs.aws.amazon.com/AmazonRDS/latest/UserGuide/Welcome.html
    title: "What is Amazon RDS? (AWS documentation)"
    checked: 2026-11-24
    expect: ["relational database", "Db2"]
  - url: https://docs.aws.amazon.com/AmazonRDS/latest/AuroraUserGuide/CHAP_AuroraOverview.html
    title: "What is Amazon Aurora? (AWS documentation)"
    checked: 2026-11-24
    expect: ["MySQL", "PostgreSQL"]
  - url: https://docs.aws.amazon.com/amazondynamodb/latest/developerguide/Introduction.html
    title: "What is Amazon DynamoDB? (AWS documentation)"
    checked: 2026-11-24
    expect: ["serverless", "NoSQL"]
  - url: https://docs.aws.amazon.com/AmazonElastiCache/latest/dg/WhatIs.html
    title: "What is Amazon ElastiCache? (AWS documentation)"
    checked: 2026-11-24
    expect: ["cache", "Valkey"]
  - url: https://docs.aws.amazon.com/neptune/latest/userguide/intro.html
    title: "What Is Amazon Neptune? (AWS documentation)"
    checked: 2026-11-24
    expect: ["graph"]
  - url: https://docs.aws.amazon.com/documentdb/latest/developerguide/what-is.html
    title: "What is Amazon DocumentDB? (AWS documentation)"
    checked: 2026-11-24
    expect: ["MongoDB"]
  - url: https://docs.aws.amazon.com/dms/latest/userguide/Welcome.html
    title: "What is AWS Database Migration Service? (AWS documentation)"
    checked: 2026-11-24
    expect: ["migrate"]
  - url: https://docs.aws.amazon.com/AmazonRDS/latest/UserGuide/Concepts.MultiAZSingleStandby.html
    title: "Multi-AZ DB instance deployments for Amazon RDS (AWS documentation)"
    checked: 2026-12-24
    expect: ["standby DB instance", "can't use a standby replica to serve read traffic"]
  - url: https://docs.aws.amazon.com/cli/latest/reference/rds/describe-db-instances.html
    title: "describe-db-instances (AWS CLI Command Reference)"
    checked: 2026-12-24
    expect: ["Describes provisioned RDS instances", "DBInstanceIdentifier"]
review:
  expert: { by: "", date: "" }
  second: { by: "", date: "" }
status: draft
---

:::brief 旅遊訂房資料庫現代化
一個旅遊訂房平台在兩台地端伺服器上執行 Oracle，DBA 每季得花整整兩天進行修補與備份測試，去年還曾因硬碟故障導致六小時當機。同時，行動團隊需要一個在任何規模下都能於個位數毫秒內回應的限時搶購購物車，而詐欺分析師則需要查詢共用信用卡與裝置的關聯集團。將每種存取模式對應至 AWS 的**專用受管資料庫**與 **AWS DMS**，能徹底告別每季的修補週末，並將切換停機時間縮短至一小時以內。
:::

## 在 EC2 上自管資料庫與 AWS 受管資料庫服務

唯有在需要作業系統層級存取或使用不支援的舊版引擎時，才適合直接在 **Amazon EC2** 上執行資料庫，因為客戶必須自行負責作業系統與引擎修補、備份、複寫及容錯移轉。遷移至 **AWS 受管資料庫**可將佈建、硬體、修補、自動備份與 Multi-AZ 容錯移轉交由 AWS 處理，讓團隊專注於結構綱要（schemas）、查詢效能、加密選擇與安全性。

## 專用 AWS 資料庫決策矩陣

| 工作負載／存取模式 | AWS 資料庫服務 | 核心考試重點 |
|---|---|---|
| **受管關聯式 SQL（6 種引擎）** | **Amazon RDS** | 支援 **MySQL、PostgreSQL、MariaDB、Oracle、Microsoft SQL Server、IBM Db2**；**Multi-AZ** = 高可用性與自動容錯移轉；**Read Replicas** = 擴展讀取效能 |
| **雲端原生大規模 MySQL / PostgreSQL** | **Amazon Aurora** | 專為雲端打造；相容 **MySQL** 與 **PostgreSQL**；跨多個 AZ 的分散式儲存空間可自動擴展；**Aurora Serverless** 可自動縮放運算能力 |
| **任何規模的無伺服器鍵值／NoSQL** | **Amazon DynamoDB** | **無伺服器 NoSQL**，在任何規模下提供**個位數毫秒**延遲；隨需依請求計費；**Global Tables** 支援跨 Region 複寫 |
| **微秒級記憶體內快取** | **Amazon ElastiCache** | 位於資料庫前方的受管 **Valkey**、Redis OSS 或 Memcached 快取層（非系統權威紀錄來源） |
| **具持久性的記憶體內 Redis/Valkey 資料庫** | **Amazon MemoryDB** | 相容 Valkey / Redis OSS 且具備完整 Multi-AZ **持久性**的記憶體內資料庫 |
| **高度互連的圖形查詢** | **Amazon Neptune** | 適用於詐欺集團、社群網路與知識圖譜的受管**圖形**資料庫 |
| **相容 MongoDB 的 JSON 文件** | **Amazon DocumentDB** | 支援 **MongoDB** 驅動程式的受管 JSON 文件資料庫 |
| **PB 級分析型資料倉儲** | **Amazon Redshift** | 適用於大型 BI 報表的欄式 OLAP 資料倉儲 |

## 透過 AWS Database Migration Service (AWS DMS) 最小化停機時間

**AWS DMS** 可在**來源資料庫保持上線並持續接受流量的同時**，將資料從地端或雲端資料庫複寫到 AWS（包含完整載入與持續變更資料擷取 CDC）。DMS 同時支援**同質（homogeneous）**遷移（Oracle -> RDS Oracle）與**異質（heterogeneous）**遷移（Oracle -> Aurora PostgreSQL，搭配 **AWS Schema Conversion Tool / DMS Schema Conversion** 來轉換結構綱要與預存程序）。

```bash
# 讀取單一訓練資料庫執行個體的已驗證組態。這是唯讀請求。
aws rds describe-db-instances \
  --db-instance-identifier ledger-train \
  --query 'DBInstances[0].{Status:DBInstanceStatus,MultiAZ:MultiAZ,Endpoint:Endpoint.Address,Public:PubliclyAccessible}' \
  --region eu-west-1 \
  --output json
```

```json
{
  "Status": "available",
  "MultiAZ": true,
  "Endpoint": "ledger-train.abcexample.eu-west-1.rds.amazonaws.com",
  "Public": false
}
```

## 將容錯移轉保護與讀取容量分開考量

預測題中的兩項 RDS 功能解決的是完全不同的問題。標準的 Multi-AZ DB 執行個體部署會在另一個 Availability Zone 維護同步待命（standby）執行個體，以提供可用性與受管容錯移轉。該待命執行個體不能用來承載報表查詢的讀取流量。唯讀複本（read replica）則透過非同步複寫來服務符合條件的唯讀查詢，因此其資料可能會落後主寫入端。至於 RDS Multi-AZ DB 叢集則是另一種部署類型，包含一個寫入端與兩個可同時提供讀取與容錯移轉的讀取端執行個體。請務必檢查確切的部署類型，不要假設每個包含 Multi-AZ 的名稱都具有相同的讀取行為。

對旅遊平台而言，訂房寫入端需要交易一致性與復原計畫，因此受支援的 Multi-AZ 部署能有效應對 Availability Zone 故障。限時搶購購物車屬於以鍵值為基礎的存取模式且需求變化劇烈，DynamoDB 可能比硬把購物車塞進關聯式設計更合適。分析師面對的五倍報表查詢暴增則是另一個問題。如果報表能容忍複本延遲且屬唯讀查詢，唯讀複本可以分擔寫入端負載；若報表需要最新已提交的值，請先檢查查詢計畫、索引、連線上限與時間視窗。複本並不是免費的一致性保證，加一台複本也修不好一個會掃描整張資料表的低效查詢。

請將上方的唯讀 CLI 回應視為組態證據。在這份模擬資料中，輸出回報 `Status: available`、`MultiAZ: true` 與 `Public: false`。這些數值顯示執行個體目前可用、已啟用 Multi-AZ 設定，且 RDS 未將其標記為可公開存取。它們無法證明確實發生過容錯移轉、無法顯示復原耗時、無法證明用戶端能連上端點，也無法確認報表查詢是否符合延遲目標。`ledger-train` 識別碼與 `abcexample` 端點皆為合成模擬值，切勿當作真實資料庫端點使用。

在選用服務前，請先訂立可量測的驗收計畫。例如，團隊可以將代表性的報表查詢拉高到平時五倍的並行量，追蹤 p95 延遲與寫入端 CPU，並比較將唯讀流量導向核准複本前後的結果。團隊也可在非正式環境中單獨測試容錯移轉，記錄用戶端重新連線所需時間，並在復原後驗證一筆已知的訂房資料列。這些都是客戶端的測試標準，並非 AWS 預設值或可用性保證。對於應用程式連線變更，也應保留回復（rollback）計畫，例如在複本延遲或錯誤率超過協議門檻時，立即切回原本的寫入端點設定。

## 將資料庫引擎遷移規劃為一場變更，而非單純複製

AWS DMS 可以執行完整載入並擷取持續的來源變更，但光是複寫任務正常運作，並不能證明目標結構綱要或應用程式已準備就緒。同質的 Oracle 移至 RDS Oracle 遷移能保留更多既有引擎行為；異質的 Oracle 移至 Aurora PostgreSQL 遷移則需要結構綱要轉換與應用程式測試。DMS 負責搬移資料，而 AWS Schema Conversion Tool 或 DMS Schema Conversion 則協助辨識並轉換結構綱要物件。預存程序、資料型別、序列、SQL 函式與特定供應商語法都值得明確審查，因為轉換輸出往往仍需人工調整。

若要執行低風險的首次遷移，請在開始前盤點資料表、預估資料量、相依性與復原負責人。在完整載入階段驗證任務狀態與資料表統計；當 CDC 追上進度後，比對代表性資料表的列數、執行應用程式層級的讀取，並確認測試期間的寫入是否正確出現在目標端。總和檢查碼或業務彙總值可以增強信心，但無法取代檢查關鍵關聯性或應用程式真實交易路徑。切換前，請與服務負責人共同議定最大可接受複寫延遲與最終的寫入凍結視窗。

若目標端未通過驗收，請停止切換並維持原寫入端作為權威來源。切勿讓部分用戶端指向目標端，同時讓其他用戶端繼續寫入來源端。如果正式寫入已經同時抵達兩座資料庫，把 DNS 切回來源端可能會導致資料遺失或分岔。變更計畫應清楚說明如何暫停寫入、保留日誌、決定哪一座資料庫為權威來源，以及如何協調僅存在於目標端的變更。驗收並完成切換後，僅在核准計畫允許時才將舊資料庫保持唯讀，並在確認備份、監控與負責人簽核後予以除役。AWS DMS 能在適合的情境下大幅縮短遷移停機時間，但它不會自動讓回復變得安全。

```text
Travel booking database mapping:
- Core bookings (Oracle)   -> Amazon RDS for Oracle Multi-AZ (migrated live via AWS DMS)
- Flash-sale shopping cart -> Amazon DynamoDB (On-Demand serverless NoSQL)
- Hot session/search cache -> Amazon ElastiCache (Valkey)
- Fraud ring detection     -> Amazon Neptune (graph database)
```

:::predict 檢查前先預測：某個使用 **Amazon RDS** 的應用程式同時需要（1）在 Availability Zone 故障時自動容錯移轉，以及（2）額外容量以承受暴增 5 倍的唯讀報表查詢而不拖垮主資料庫。哪兩項不同的 RDS 功能能分別解決這兩個需求？
**1. RDS Multi-AZ** 在另一個 Availability Zone 提供同步待命執行個體，實現**高可用性與自動容錯移轉**。**2. RDS Read Replicas** 透過非同步方式分擔並擴展**以讀取為主的流量**。
:::

:::warning 常見的資料庫考試陷阱
- **混淆 RDS Multi-AZ 與 Read Replicas**：Multi-AZ = 可用性與容錯移轉；Read Replicas = 讀取擴展。
- **對即席多表 SQL JOIN 選用 DynamoDB**：複雜的多表關聯查詢屬於關聯式 **RDS** 或 **Aurora**；**DynamoDB** 擅長大規模的鍵值存取模式。
- **把 ElastiCache 當作主要持久性資料庫**：ElastiCache 是易失性快取；若需要具持久性的 Valkey/Redis 儲存，請選擇 **MemoryDB**。
:::

:::exam-lens CLF-C02 Domain 3 (clf-3.4) 檢查重點
- 快速配對所有引擎：**RDS**（MySQL、PostgreSQL、MariaDB、Oracle、SQL Server、**Db2**）、**Aurora**（雲端原生 MySQL/PostgreSQL）、**DynamoDB**（無伺服器 NoSQL，個位數毫秒）、**ElastiCache**（Valkey/Redis/Memcached 快取）、**MemoryDB**（持久性記憶體內資料庫）、**Neptune**（圖形）、**DocumentDB**（相容 MongoDB 的 JSON）。
- 清楚區分 **Multi-AZ**（自動容錯移轉）與 **Read Replicas**（讀取擴展）。
- 遇到停機時間極短的同質或異質資料庫遷移時，選擇 **AWS DMS**（更換資料庫引擎時搭配 **Schema Conversion Tool**）。
:::
