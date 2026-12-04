---
id: saa-l-3.3b
exam: saa-c03
lang: zh-hant
title: "資料庫效能：僅供讀取複本、快取、連線管理與遷移"
summary: "透過僅供讀取複本、ElastiCache 與 DAX、RDS Proxy、儲存調校與使用 DMS 的正確遷移路徑來提升資料庫效能。"
---

## 情境

某旅遊訂房網站在每次假期促銷開始時，其關聯式資料庫就會變得異常緩慢。監控數據顯示 85% 的查詢都是讀取每隔幾分鐘才變更一次的票價資料表；應用程式為每個請求都開啟新的連線；同時另一個團隊希望以最少停機時間將內部部署的 Oracle 報表資料庫遷移至 AWS。您必須消除讀取壓力、控管連線數量並規劃遷移方案。

## 核心知識

### 判讀效能症狀

選擇工具之前必須先找出瓶頸所在。CloudWatch 與 Performance Insights 會顯示 CPU、記憶體、IOPS、延遲、連線數、等待事件與熱門 SQL。如果 CPU 偏高是因為重複執行相同的讀取，快取可以提供協助。如果讀取量大但查詢各不相同，複本會有所幫助。如果連線數是問題所在，Proxy 可以解決。如果是由單一慢速查詢主導，先建立索引或改寫查詢最有效。垂直擴展執行個體（升級至較大的類別）是最簡單的垂直方案，但存在上限。

### 僅供讀取複本

僅供讀取複本會從非同步複寫的主資料庫複本中提供唯讀查詢服務。在 RDS 中，您可以為 MySQL、MariaDB、PostgreSQL、Oracle 與 SQL Server 建立同區域或跨區域的僅供讀取複本。每個複本都有自己的端點，由應用程式自行決定將查詢發送至何處，或使用讀取器 Proxy 端點。複本也可以提升為獨立資料庫。在 Aurora 中，複本共用叢集磁碟區，因此複寫延遲通常僅為毫秒級，且**讀取器端點**會在各複本間進行負載平衡。Aurora Auto Scaling 可根據 CPU 或連線數自動增減複本。

僅供讀取複本適用於：讀取密集工作負載、會拖慢主資料庫的報表與分析查詢、服務位於其他區域的使用者，以及作為災難復原計畫的一部分。請勿期望複本能擴展寫入效能，且應用程式設計必須考量**複寫延遲**：剛儲存好訂房資料的使用者不應讀到舊的資料。請在寫入後的幾秒內從主資料庫讀取自己的寫入，或將該工作階段導向寫入節點。

### 使用 ElastiCache 與 DAX 進行快取

快取直接從記憶體提供頻繁讀取的資料。**ElastiCache**（Redis OSS 或 Valkey、Memcached）配置於 RDS 或 Aurora 旁：應用程式會先檢查快取（延遲載入），更新時同步寫入並設定 TTL。Redis 支援複寫、Multi-AZ 容錯移轉、持久化以及有序集合與串流等豐富資料類型。Memcached 則採用多執行緒且架構單純。無伺服器選項可自動擴展。

**DynamoDB Accelerator (DAX)** 是專為 DynamoDB 打造的通寫式記憶體內快取。它能將讀取延遲從毫秒級縮短至微秒級，且具備 API 相容性：應用程式只需將 DynamoDB 用戶端替換為 DAX 用戶端即可。它適合讀取密集、重複讀取相同項目的情境，但無法加速會繞過快取的強一致性讀取，也不適合寫入密集負載。

| 問題情境 | 使用服務 |
|---|---|
| 重複讀取極少變更的關聯式資料 | 在 RDS 或 Aurora 前端配置 ElastiCache |
| 重複讀取 DynamoDB 項目 | DAX |
| 大量不同的讀取，可容忍數秒內的資料陳舊 | 僅供讀取複本 |
| 工作階段存放區、排行榜 | ElastiCache for Redis 或 MemoryDB |
| HTTP 回應、靜態資產 | CloudFront |

### 使用 RDS Proxy 管理連線

資料庫能同時處理的並行連線數量有限。Lambda 函式與大型容器機群可能會同時開啟數千條連線。**RDS Proxy** 會匯集並共用連線、保持連線處於暖機狀態、減少建立與關閉連線所消耗的 CPU，並支援 IAM 驗證與 Secrets Manager。它同時能提供更快速、更平順的容錯移轉。它支援 RDS 與 Aurora 上的 MySQL、PostgreSQL、MariaDB 與 SQL Server。當 Lambda 需要連線至 VPC 內的資料庫時，請將其與 RDS Proxy 搭配使用。

### 儲存與執行個體調校

依據 I/O 型態匹配儲存類型：一般用途選用具備可調式 IOPS 的 gp3，持續高 IOPS 則選用 io2。Aurora 儲存會自動擴展，其 I/O-Optimized 組態能免除高負載工作下的每次 I/O 計費。選擇具備足夠記憶體的執行個體類別，讓工作集能完整容納於緩衝池中。啟用 **Performance Insights** 與增強型監控以取得可視性。參數群組則負責保存引擎設定。對於 DynamoDB，效能關鍵在於良好的索引鍵設計、足夠的容量（或隨選模式）、避免熱分割區以及善用索引。

### 使用 AWS DMS 與 SCT 進行遷移

**AWS Database Migration Service (DMS)** 透過複寫執行個體（或 DMS Serverless）將資料從來源端搬移至目標端。它會執行**完整載入**，接著進行持續的**異動資料擷取 (CDC)**，讓來源端在切換前保持線上運作，使停機時間降至最低。對於**同質**遷移，DMS 可直接搬移資料，而原生工具（例如 `pg_dump` 或 Oracle Data Pump）也能提供協助。對於**異質**遷移，**AWS Schema Conversion Tool (SCT)** 或 DMS Schema Conversion 會轉換結構描述、程式碼與預存程序，並報告哪些部分需要手動重構。DMS 也能將資料載入 S3、Redshift、DynamoDB 與串流服務。

## 實務運作方式

改善訂房網站效能的步驟如下：

1. 開啟 Performance Insights，確認票價查詢佔了 70% 的負載。
2. 新增具備 Multi-AZ 的 ElastiCache for Redis 叢集。使用延遲載入將票價查詢結果快取 120 秒。
3. 建立兩個 Aurora 複本，將搜尋與報表流量導向讀取器端點。訂房確認的讀取仍保留在寫入節點上。
4. 在叢集前端配置 RDS Proxy。應用程式與 Lambda 價格提醒函式皆連線至 Proxy 端點。
5. 針對 Oracle 報表資料庫：執行 SCT 評估轉換為 Aurora PostgreSQL 的可行性、轉換結構描述、透過 DMS 執行完整載入搭配 CDC，並在短暫的維護視窗完成切換。

```bash
aws rds create-db-instance --db-instance-identifier fares-r1 --db-cluster-identifier fares-cluster \
  --db-instance-class db.r6g.xlarge --engine aurora-postgresql
aws rds create-db-proxy --db-proxy-name fares-proxy --engine-family POSTGRESQL \
  --auth '[{"AuthScheme":"SECRETS","SecretArn":"arn:aws:secretsmanager:eu-west-1:111122223333:secret:fares-db","IAMAuth":"DISABLED"}]' \
  --role-arn arn:aws:iam::111122223333:role/proxy-secrets --vpc-subnet-ids subnet-0a subnet-0b
```

應用程式程式碼中的快取檢查與回退邏輯如下：

```python
fare = cache.get(key)
if fare is None:
    fare = reader_db.fetch_fare(route)
    cache.setex(key, 120, fare)
```

## 常見誤區

- **針對寫入問題新增複本。** 複本只能分擔讀取壓力。
- **從複本讀取剛剛寫入的資料。** 複寫延遲會顯示舊資料。需要即時一致性時請從寫入節點讀取。
- **設定快取卻沒有 TTL 或失效機制。** 票價與庫存資料會變得過時。
- **每次叫用 Lambda 都開啟一條新連線。** 請使用 RDS Proxy。
- **跨引擎使用 DMS 卻沒有轉換結構描述。** DMS 負責搬移資料，SCT 負責轉換結構。
- **在最佳化查詢之前先升級基礎架構。** 補上一個遺漏的索引遠勝過升級任何更大型的執行個體。

## 考試重點

- 根據症狀（大量讀取、重複讀取、過多連線）選擇僅供讀取複本、快取或 Proxy。
- DynamoDB 選擇 DAX，關聯式資料庫快取選擇 ElastiCache。
- 設定 Aurora 讀取節點與讀取器端點，並理解複寫延遲的影響。
- 使用 DMS 與 SCT 規劃同質與異質遷移，並搭配 CDC 將停機時間降至最低。
- 依據 I/O 模式匹配儲存與執行個體設定。

## 總結

- 先行診斷：Performance Insights 與 CloudWatch 能顯示時間消耗在何處。
- 僅供讀取複本以非同步方式擴展讀取能力。Aurora 複本共用儲存空間，提供極低延遲。
- ElastiCache 與 DAX 從記憶體提供重複讀取的資料。
- RDS Proxy 為 Lambda 與大型機群匯集資料庫連線。
- 搭配 CDC 的 DMS 可在極少停機時間下完成遷移；SCT 則負責跨引擎轉換結構描述。
- 在擴展硬體規格之前，請先調校查詢與索引。
