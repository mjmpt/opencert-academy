---
id: saa-l-2.1e
exam: saa-c03
lang: zh-hant
title: "多層式設計、快取、邊緣加速與讀取複本"
summary: "設計多層式架構，並為每一層套用快取、內容傳遞、讀取複本與合適的儲存類型。"
---

## 情境

一個新聞網站服務數百萬名讀者。首頁在每次請求時都要從關聯式資料庫重新組裝，導致資料庫 CPU 長期處於 90%。圖片儲存在 Web 伺服器的本機磁碟上，因此每台新伺服器在提供服務前都必須先複製這些圖片。當伺服器位於愛爾蘭時，亞洲的讀者抱怨頁面載入緩慢。您受託在多個層級套用快取、將靜態內容移至正確的儲存服務，並卸載資料庫的讀取負載。

## 核心知識

### 多層式架構

多層式設計將職責拆分為不同層級：展示層（Web）、應用層（商業邏輯）與資料層。每一層皆可獨立擴展、套用安全性設定與變更。典型的 AWS 對應架構為：在邊緣與入口處配置 CloudFront 與 ALB，應用層採用 EC2、容器或 Lambda，資料層使用 RDS、Aurora 或 DynamoDB，並在各層之間配置快取。請將每一層放在各自的子網路中，並透過安全群組參照僅允許上一層連線至下一層。

### 快取策略

快取會將資料副本儲存在距離消費者更近的位置或更快速的儲存媒體中。快取可配置於多個層級：

| 層級 | 服務 | 快取內容 |
|---|---|---|
| 瀏覽器與邊緣 | CloudFront | 全球邊緣節點的靜態與動態網頁內容 |
| API | API Gateway 快取 | 附帶 TTL 的 REST API 方法回應 |
| 應用程式 | ElastiCache for Redis OSS 或 Valkey、ElastiCache for Memcached | 查詢結果、工作階段資料、運算後的片段 |
| DynamoDB | DynamoDB Accelerator (DAX) | 無需修改資料模型即可為 DynamoDB 提供微秒級讀取 |
| 資料庫 | 讀取複本（Read replicas）、Aurora 複本 | 並非快取，但能卸載讀取流量 |

須掌握的策略：

- **延遲載入（Lazy loading / cache-aside）**：應用程式先檢查快取，若未命中（miss）則讀取資料庫並寫入快取。系統只會快取實際被請求的資料，但每次未命中會耗費三次往返，且資料可能會過時。
- **寫入穿透（Write-through）**：每次寫入都會同時更新快取與資料庫，因此快取始終保持最新，但可能會儲存從未被讀取的資料。
- **TTL（存活時間，time to live）**：讓項目過期以限制資料陳舊的程度。

ElastiCache 提供 Redis OSS/Valkey（豐富的資料類型、持久性、複寫、多可用區域容錯移轉、發佈/訂閱）與 Memcached（單純、多執行緒、無複寫）。多數設計請選擇相容 Redis 的引擎；若需要單純且水平分割的快取則選擇 Memcached。

### 使用 CloudFront 進行邊緣加速

Amazon CloudFront 是內容傳遞網路（CDN）。請求會被路由至最近的邊緣節點（edge location）。它依據快取金鑰快取內容，並由快取政策、TTL 與無效化（invalidations）機制控制。它支援 HTTPS、WAF、簽章 URL、用於輕量請求邏輯的 Lambda@Edge 與 CloudFront Functions，以及兩個來源之間的來源容錯移轉（origin failover）。由於前往來源的連線會經由 AWS 骨幹網路傳輸，它也能加速動態內容。對於非 HTTP 通訊協定或需要靜態 IP 的情境，替代方案為 AWS Global Accelerator（將於網路課程中涵蓋）。

### 讀取複本

**讀取複本（read replica）**是用於處理讀取流量的資料庫副本。RDS 支援 MySQL、MariaDB、PostgreSQL、Oracle 與 SQL Server 的讀取複本，並支援跨區域複本。複寫為非同步進行，因此複本可能存在延遲（lag），應用程式必須能容忍些微陳舊的讀取結果。讀取複本可擴展讀取能力而非寫入能力，且可升級為獨立資料庫（災難復原的潛在步驟）。Aurora 提供共用相同儲存磁碟區的 Aurora 複本（Aurora Replicas），因此複製延遲更低，且可作為容錯移轉目標。應用程式需要使用獨立的端點：用於寫入的寫入器端點（writer endpoint），以及用於平衡讀取流量的讀取器端點（reader endpoint）。**多可用區域待命執行個體（Multi-AZ standby）**則不同：它用於高可用性，在標準的 RDS Multi-AZ 執行個體部署中並不提供讀取服務。

### 儲存類型與特性

| 類型 | 服務 | 存取方式 | 典型用途 |
|---|---|---|---|
| 物件儲存 | Amazon S3 | HTTP API、無限擴展、以物件為單位 | 圖片、媒體、備份、資料湖、靜態網站 |
| 區塊儲存 | Amazon EBS、執行個體儲存（instance store） | 掛載至單一執行個體（特定情況下支援 EBS Multi-Attach） | 開機磁碟區、資料庫、低延遲隨機 I/O |
| 檔案儲存 | Amazon EFS、Amazon FSx | 透過 NFS 或 SMB 由多個用戶端共用 | 共用內容、家目錄、直接遷移（lift-and-shift）應用程式 |

將使用者圖片從執行個體磁碟移至 S3（並透過 CloudFront 提供存取），能移除 Web 層的狀態並實現自由擴展。

### 專用服務

請選擇符合存取模式的資料服務：大規模鍵值對選擇 DynamoDB，記憶體內存取選擇 ElastiCache，搜尋選擇 OpenSearch Service，分析選擇 Redshift，圖形選擇 Neptune，時間序列選擇 Timestream。避免將所有資料強行塞入單一關聯式資料庫中。

## 實務運作方式

改善該新聞網站：

1. 在 ALB 前方配置 CloudFront，並設定快取政策：首頁快取 60 秒、圖片快取一天。來源設定為：圖片指向 S3（搭配 OAC），頁面指向 ALB。
2. 將圖片移至 S3 並更新應用程式以直接寫入 S3。移除對本機磁碟的依賴。
3. 新增 ElastiCache for Redis 叢集。應用程式採用延遲載入將首頁查詢結果快取 30 秒 TTL。
4. 在不同可用區域新增兩個 RDS 讀取複本。將報表與搜尋查詢導向複本端點。
5. 將工作階段儲存於 ElastiCache，讓任何 Web 伺服器都能服務任何讀者。
6. 監控 CloudFront 的 `CacheHitRate`、ElastiCache 的 `CacheHits` 與 `Evictions`，以及 RDS 的 `ReplicaLag`。

延遲載入程式碼片段：

```python
def get_article(article_id):
    key = f"article:{article_id}"
    cached = redis.get(key)
    if cached:
        return json.loads(cached)
    row = db.query_one("SELECT * FROM articles WHERE id = %s", article_id)
    redis.setex(key, 300, json.dumps(row))
    return row
```

透過 CLI 建立讀取複本：

```bash
aws rds create-db-instance-read-replica --db-instance-identifier news-db-r1 --source-db-instance-identifier news-db
```

## 常見誤區

- **使用快取卻沒有無效化計畫。** 使用者會看到過時內容。請使用 TTL 與精準的無效化機制。
- **使用讀取複本達成高可用性。** Multi-AZ 用於容錯移轉；複本則用於讀取擴展（儘管複本可被升級）。
- **假設複本永遠是最新的。** 非同步複寫可能產生延遲。
- **誤將個人化頁面快取在邊緣節點。** 請將正確的標頭或 Cookie 納入快取金鑰，或略過快取。
- **將工作階段保留在本機記憶體中。** 執行個體向內縮減時會使工作階段遺失。
- **在 S3 更適合的情境下選擇 EFS。** 對於靜態內容，物件儲存成本更低且擴展性更高。

## 考試重點

- 選擇適當的快取層級：CloudFront、API Gateway 快取、ElastiCache 或 DAX。
- 區分延遲載入與寫入穿透，以及 Redis 與 Memcached 的差異。
- 判斷何時適合使用讀取複本，以及何時應該選擇 Multi-AZ 或快取。
- 依據工作負載需求配對儲存類型（物件、區塊、檔案）。
- 設計各層無狀態且可獨立擴展的多層式架構。

## 總結

- 多層式設計分離 Web、應用與資料層，以實現獨立擴展與安全管控。
- 在邊緣（CloudFront）、應用程式（ElastiCache）、DynamoDB（DAX）以及 API 層套用快取。
- 延遲載入依需求填入快取。寫入穿透維持快取即時性。TTL 限制陳舊時間。
- 讀取複本以非同步方式擴展讀取能力。Multi-AZ 提供容錯移轉。
- 物件、區塊與檔案儲存各自服務不同的存取模式。
- 優先為每種存取模式選用專用的資料服務。
