---
id: clf-l-3.4
exam: clf-c02
lang: zh-hant
title: "AWS 上的資料庫：RDS、Aurora、DynamoDB 與專用引擎"
summary: "自行管理與受管資料庫的差異、關聯式與 NoSQL 的比較、哪一種專用引擎適合快取、圖形或文件資料，以及 AWS DMS 如何在停機時間很短的情況下搬移資料庫。"
---

## 情境

一家旅遊訂房公司在自家資料中心的兩台伺服器上執行 Oracle。資料庫團隊每季要花兩天進行修補與檢查備份，去年一顆磁碟故障還造成六小時的停機。新的行動應用程式需要一個購物車儲存空間，無論規模多大、包括限時特賣期間，都要在幾毫秒內回應。風險控管團隊想找出共用信用卡、裝置與地址的關聯帳戶群組。資料主管收到一張工單：「為每項需求提出一種資料庫，並提出一套讓 Oracle 停機時間少於一小時的搬遷方式。」

## 核心知識

### 自行管理或受管

您可以用兩種方式在 AWS 上執行資料庫。

| 方式 | 由您管理的部分 | AWS 管理的部分 | 何時選擇 |
|---|---|---|---|
| **Amazon EC2 上的資料庫** | 安裝資料庫引擎、修補、備份、複寫、容錯移轉、作業系統 | 硬體、虛擬化管理程式 | 不常見的引擎或版本，或需要作業系統層級的存取 |
| **受管資料庫服務** | 您選擇的結構描述、資料、使用者、調校與設定 | 佈建、修補、備份、容錯移轉、硬體 | 大多數工作負載，可減少例行工作 |

每季的修補與備份週末，正是受管服務能免除的工作。

### 關聯式資料庫：Amazon RDS

**關聯式資料庫**以列與欄的表格儲存資料，會強制執行關聯性，並以 SQL 查詢。**Amazon Relational Database Service（Amazon RDS）**以受管服務的方式執行關聯式引擎。支援的引擎包括 MySQL、PostgreSQL、MariaDB、Oracle、Microsoft SQL Server 與 IBM Db2。RDS 會處理以下工作：

- **自動備份**與時間點還原，以及手動快照。
- 在您選擇的維護時段內**進行修補**。
- **多可用區部署**：在另一個可用區放置備援執行個體，並可自動容錯移轉。
- **讀取複本**：提供讀取流量的副本，減輕主要執行個體的負擔。

### Amazon Aurora

**Amazon Aurora** 是 AWS 為雲端打造、並與 **MySQL** 與 **PostgreSQL** 相容的關聯式資料庫引擎。它的儲存層分散在多個可用區，並會自動擴充。**Aurora Serverless** 會依需求調整容量。當您希望使用 MySQL 或 PostgreSQL 相容性，同時獲得比 RDS 標準引擎更高的效能與可用性時，就應選擇 Aurora。

### NoSQL：Amazon DynamoDB

**NoSQL** 資料庫以鍵值組或文件等彈性格式儲存資料，並能水平擴展。**Amazon DynamoDB** 是一種**無伺服器 NoSQL** 資料庫，適用於鍵值與文件資料。您建立資料表並選擇主鍵即可；不需要伺服器，也沒有執行個體大小的選擇。無論規模多大，它都能提供個位數毫秒的效能。**隨需容量**模式依請求次數計費，而**全域資料表**則可在各區域之間複寫資料。購物車很適合使用 DynamoDB。

### 專用資料庫

| 需求 | 服務 | 說明 |
|---|---|---|
| 記憶體內快取、工作階段儲存 | **Amazon ElastiCache** | 支援 Valkey、Redis OSS 或 Memcached；在資料庫前提供微秒級讀取 |
| 具持久性的記憶體內資料庫 | **Amazon MemoryDB** | 相容於 Valkey 與 Redis OSS，並具備持久性 |
| 圖形關係 | **Amazon Neptune** | 詐欺帳戶群組、社交網路、推薦圖形 |
| 相容於 MongoDB 的 JSON 文件 | **Amazon DocumentDB** | 使用 MongoDB 驅動程式的文件工作負載 |
| 分析用資料倉儲 | **Amazon Redshift** | 大型分析查詢，會在分析課程中說明 |

### 關聯式或 NoSQL

| 問題 | 關聯式（RDS、Aurora） | NoSQL（DynamoDB） |
|---|---|---|
| 資料形態 | 固定結構描述、相關聯的資料表 | 彈性項目，以鍵值存取 |
| 查詢 | 複雜的 join 與臨時 SQL | 依鍵值存取已知的存取模式 |
| 擴展 | 主要為垂直擴展，另可加上讀取複本 | 水平擴展，實際上幾乎沒有上限 |
| 典型用途 | 訂單、會計、ERP | 購物車、工作階段、使用者設定檔、遊戲狀態 |

### 遷移資料庫：AWS DMS

**AWS Database Migration Service（AWS DMS）**會把資料從來源資料庫搬到 AWS 上的目標資料庫。搬遷期間來源資料庫仍可使用，而且 DMS 可以持續複寫變更，直到切換為止，因此停機時間能維持很短。它支援**同質**遷移（Oracle 到 Oracle）與**異質**遷移（Oracle 到 Aurora PostgreSQL）。在異質遷移中，**AWS Schema Conversion Tool** 與 DMS Schema Conversion 會轉換結構描述與程式碼物件。

## 實務運作方式

資料主管撰寫提案。

```text
需求                          服務                          原因
訂房資料庫（Oracle）          Amazon RDS for Oracle，       同一引擎，修補與備份由 AWS 處理，
                              Multi-AZ                      待命副本位於第二個可用區
購物車                        Amazon DynamoDB，隨需        任何規模都是毫秒級，
                                                            沒有伺服器，依請求付費
工作階段與搜尋快取            Amazon ElastiCache（Valkey）  熱資料可在微秒內讀取
詐欺集團                      Amazon Neptune                跨共用卡片、裝置與地址的圖形查詢
遷移                          AWS DMS，完整載入加上        來源保持上線，切換在
                              持續複寫                      短暫的變更時段內完成
```

### Oracle 切換計畫

1. 建立具多可用區、備份保留期間，並且維護時段避開尖峰訂房時間的 RDS for Oracle 執行個體。
2. 建立 DMS 複寫執行個體、來源與目標端點，以及一項具有**完整載入與變更資料擷取**的任務。
3. 在舊伺服器持續接受訂房的同時，讓完整載入完成。接著 DMS 會套用持續產生的變更。
4. 在變更時段內，停止寫入來源資料庫，讓 DMS 套用最後的變更，將應用程式指向 RDS 端點，然後進行測試。
5. 將舊伺服器保留為唯讀一週，作為備援方案。

### 團隊仍需自行決定的設定

```text
aws rds create-db-instance --db-instance-identifier bookings-prod --engine oracle-se2 --db-instance-class db.m6i.xlarge --allocated-storage 500 --multi-az --backup-retention-period 14 --storage-encrypted --master-username admin --manage-master-user-password
```

這個指令顯示，即使是受管服務，仍需要您決定引擎、規格、儲存空間、多可用區、備份保留期間與加密。主要密碼會存放在 AWS Secrets Manager 中，而不是放在指令列上。

## 常見誤區

- **為了省錢而在 EC2 上執行資料庫，卻沒有計入人力時間。** 修補、備份與容錯移轉都是實際的工作，RDS 會替您處理。
- **混淆多可用區與讀取複本。** 多可用區用於提升可用性並可自動容錯移轉；讀取複本則用於擴展讀取能力。
- **為複雜 join 與臨時報表選擇 DynamoDB。** NoSQL 適合已知的存取模式；關聯式資料庫則適合複雜查詢。
- **以為 Aurora 是另一種 SQL 方言。** 它與 MySQL 和 PostgreSQL 相容。
- **把 ElastiCache 當作主要的記錄系統。** 它是快取；權威資料應保存在資料庫中。

## 考試重點

- 說明 EC2 上的資料庫與受管資料庫服務之間的差異。
- 關聯式需求選擇 RDS 或 Aurora，無伺服器 NoSQL 需求選擇 DynamoDB。
- 將專用需求對應到 ElastiCache、MemoryDB、Neptune 與 DocumentDB。
- 說明多可用區與讀取複本各自提供什麼。
- 認出 AWS DMS 可用於以最短停機時間遷移資料庫，包括跨引擎遷移。

## 總結

- 受管資料庫可以免除團隊在佈建、修補、備份與容錯移轉方面的工作。
- RDS 支援 MySQL、PostgreSQL、MariaDB、Oracle、SQL Server 與 Db2；Aurora 則是 AWS 與 MySQL、PostgreSQL 相容的引擎。
- DynamoDB 是無伺服器 NoSQL，無論規模多大都能提供個位數毫秒的效能。
- ElastiCache 負責快取，Neptune 負責圖形，DocumentDB 負責與 MongoDB 相容的文件。
- AWS DMS 可在來源資料庫持續運作的情況下遷移資料庫。
