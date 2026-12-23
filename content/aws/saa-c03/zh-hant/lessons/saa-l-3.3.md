---
id: saa-l-3.3
exam: saa-c03
lang: zh-hant
title: "選擇高效能資料庫：引擎、關聯式與非關聯式以及專用資料庫選項"
summary: "挑選符合資料模型與存取模式的資料庫類型、服務與引擎。"
---

## 情境

某行動遊戲公司正在開發三項新功能：玩家個人檔案與道具庫（數百萬次依玩家 ID 進行的查詢，要求個位數毫秒延遲）、持續更新且供所有玩家讀取的排行榜，以及每天夜間聯結數十億筆事件以分析留存趨勢的報表作業。團隊提議為所有功能使用同一座大型 MySQL 資料庫。您必須為每項需求匹配正確的資料存放區與引擎。

## 核心知識

### 從存取模式著手

資料庫的選擇取決於應用程式向資料提出的問題。請先釐清以下條件：

- **資料模型**：包含關聯與聯結的資料表、文件、鍵值對、圖形、時間序列、寬欄位。
- **存取模式**：讀取密集或寫入密集、單點查詢或複雜查詢、OLTP（大量小型交易）或 OLAP（大型分析掃描）。
- **一致性與交易**：強一致性、跨資料列或跨資料表的 ACID 交易。
- **規模與延遲**：資料量大小、每秒請求數、全球分佈需求。
- **維運模式**：受管服務、無伺服器、與現有引擎的相容性。

### 關聯式資料庫：Amazon RDS 與 Aurora

**Amazon RDS** 可代管 MySQL、MariaDB、PostgreSQL、Oracle Database、SQL Server 與 Db2，涵蓋佈建、修補、備份、Multi-AZ 與僅供讀取複本。您需選擇執行個體類別與儲存類型（如 gp3、io2 等）。**Amazon Aurora** 是相容於 MySQL 與 PostgreSQL 的 AWS 雲端原生關聯式引擎。它將資料儲存在分散式叢集磁碟區中，會自動以區段方式擴展（支援的版本最高 256 TiB，上限依引擎版本而異），且根據 AWS 的說明，其吞吐量可達標準 MySQL 與 PostgreSQL 的數倍。Aurora 還具備快速的複本提升、Aurora 複本、Global Database、Serverless v2 以及針對 I/O 密集工作負載的 Aurora I/O-Optimized。請將關聯式資料庫用於結構化資料、聯結查詢與交易處理。

**引擎選擇**：MySQL 與 PostgreSQL 之間的選擇主要取決於現有技能與功能需求（PostgreSQL 擁有更豐富的資料類型與擴充套件，例如 PostGIS）。選擇 Oracle 與 SQL Server 通常是為了應用程式相容性或授權考量。**同質遷移**（相同引擎，例如 Oracle 遷移至 RDS for Oracle）請使用原生工具或 AWS DMS。**異質遷移**（Oracle 遷移至 Aurora PostgreSQL）請使用 AWS Schema Conversion Tool 或 DMS Schema Conversion，再搭配 DMS 搬移資料。

### 非關聯式資料庫：DynamoDB

DynamoDB 是一種無伺服器的鍵值對與文件資料庫，能在任何規模下提供個位數毫秒延遲，並內建自動多 AZ 複寫。資料依**分割區索引鍵**（以及選用的排序索引鍵）組織。使用索引鍵進行查詢時效率極高。設計資料表時應以存取模式為核心，而非實體關聯，並透過選擇高基數的索引鍵來避免熱分割區。核心功能包含：**容量模式**（隨選模式依請求計費，適合不可預測的流量；佈建模式搭配自動擴展，適合可預測的流量）、全域次要索引、本機次要索引、**交易**、TTL、Streams、global tables、提供微秒級讀取的 **DAX**，以及時間點復原。DynamoDB 不適合臨時聯結與複雜分析查詢。

### 其他專用資料庫

| 需求 | 服務 |
|---|---|
| 記憶體內快取、排行榜、工作階段、亞毫秒級延遲 | Amazon ElastiCache（Redis OSS 或 Valkey、Memcached）、Amazon MemoryDB（具耐用性、相容 Redis 的主要資料庫） |
| 分析、對結構化資料進行資料倉儲運算 | Amazon Redshift（欄式儲存、大規模平行處理、Redshift Serverless、用於查詢 S3 的 Spectrum） |
| 相容於 MongoDB 的文件資料 | Amazon DocumentDB |
| 寬欄位、相容於 Cassandra | Amazon Keyspaces |
| 圖形關聯運算 | Amazon Neptune |
| 時間序列（IoT、指標） | Amazon Timestream for InfluxDB。Timestream for LiveAnalytics 僅供現有客戶使用。 |
| 搜尋與日誌分析 | Amazon OpenSearch Service |

### 對應情境需求

- 依 ID 查詢玩家個人檔案：**DynamoDB**（鍵值對、易擴展、低延遲），必要時可搭配 DAX。
- 排行榜：ElastiCache 或 MemoryDB 中的 Redis **有序集合（sorted set）**，直接在記憶體內進行排名與更新。
- 留存分析報表：使用 **Redshift** 或透過 Athena 直接查詢 S3 中的資料。繁重的分析查詢不應在交易型資料庫上執行。
- 需要交易與關聯完整性的帳務與購買紀錄：**Aurora** 或 RDS。

### 資料庫容量規劃

對於 RDS 與 Aurora，請選擇適當的執行個體類別（vCPU 與記憶體）、儲存類型與 IOPS。佈建 IOPS（io2 或 io1）適合持續的高負載 I/O。Aurora Serverless v2 以 Aurora 容量單位（ACU）衡量容量，並能以小幅階梯自動擴展。對於 DynamoDB，容量以讀取與寫入**容量單位**（佈建模式）或依請求計費（隨選模式）來衡量。一個 RCU 可為最大 4 KB 的項目提供每秒一次強一致性讀取，而一個 WCU 可為最大 1 KB 的項目提供每秒一次寫入。最終一致性讀取的消耗僅為一半。請針對尖峰流量加上成長空間進行規劃，並啟用自動擴展。

## 實務運作方式

針對該遊戲公司的架構設計如下：

1. 建立名為 `Players` 的 DynamoDB 資料表，以 `playerId` 作為分割區索引鍵；上線初期採用隨選模式，啟用時間點復原，並為暫時性項目設定 TTL。
2. 若個人檔案讀取占主導地位且微秒級延遲相當重要，則在前端加上 DAX。
3. 為排行榜建立 MemoryDB 或 ElastiCache for Redis 叢集，並使用 `ZADD` 與 `ZREVRANGE`。
4. 透過 Amazon Data Firehose 將遊戲事件串流寫入 S3，並使用 Redshift 或 Athena 進行留存分析查詢。
5. 將付款資料保留在具備 Multi-AZ 的 Aurora PostgreSQL 中，並為必須與交易保持一致性的報表提供讀取器端點。

```bash
aws dynamodb create-table --table-name Players \
  --attribute-definitions AttributeName=playerId,AttributeType=S \
  --key-schema AttributeName=playerId,KeyType=HASH --billing-mode PAY_PER_REQUEST
```

```text
ZADD leaderboard 4200 player:991
ZREVRANGE leaderboard 0 9 WITHSCORES
```

容量計算範例：以強一致性讀取一個 6 KB 的項目，每次讀取需要 2 個 RCU（6 除以 4 後無條件進位）。在每秒 500 次讀取的情況下，共需 1,000 個 RCU；若改用最終一致性讀取，則僅需 500 個 RCU。

## 常見誤區

- **用單一資料庫處理所有工作負載。** 交易、分析與快取的需求截然不同。
- **像設計關聯式架構一樣為 DynamoDB 建模。** 請從存取模式出發進行設計。
- **熱分割區索引鍵。** 例如使用日期作為索引鍵會導致寫入集中。請加上後綴或選擇分散度高的索引鍵。
- **在 OLTP 資料庫上執行分析查詢。** 這會拖慢應用程式效能。請改用 Redshift、Athena 或複本。
- **未確認引擎是否變更就選擇遷移工具。** 不同引擎之間需要進行結構描述轉換。
- **計算容量時忽略項目大小。** 較大的項目會倍增所需的容量單位。

## 考試重點

- 在 RDS、Aurora、DynamoDB、ElastiCache、Redshift 與其他專用資料庫之間做出選擇。
- 決定資料庫引擎，包含 MySQL 與 PostgreSQL 的差異，以及同質遷移與異質遷移。
- 進行容量規劃：執行個體類別、佈建 IOPS、DynamoDB 容量模式與容量單位。
- 辨識資料存取模式：讀取密集、寫入密集、鍵值對、分析型。
- 為變動性負載選擇無伺服器資料庫選項。

## 總結

- 應根據資料模型與存取模式選擇資料庫，而非出於習慣。
- RDS 與 Aurora 負責關聯式工作負載。Aurora 額外提供雲端原生的擴展性與高可用性。
- DynamoDB 是無伺服器的鍵值對與文件存放區，能在大規模下提供個位數毫秒延遲。
- ElastiCache 與 MemoryDB 處理記憶體內需求；Redshift 負責分析運算。
- 同質遷移使用原生工具或 DMS；異質遷移則需加上結構描述轉換。
- 透過執行個體類別、IOPS 與容量單位妥善規劃容量。
