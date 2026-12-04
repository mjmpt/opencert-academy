---
id: saa-l-3.5b
exam: saa-c03
lang: zh-hant
title: "資料湖、轉換與分析：S3、Glue、Lake Formation、Athena、EMR 與 QuickSight"
summary: "建置並保護資料湖安全、在不同格式之間轉換資料，以及選擇查詢與視覺化服務。"
---

## 情境

一家連鎖零售商希望為來自門市、網站與 CRM 的銷售資料建立單一集中位置。如今分析師將 CSV 匯出檔複製到自己的筆記型電腦。在 S3 中查詢一年的 CSV 資料需要數分鐘且花費高昂。合規團隊希望財務資料僅對財務群組可見，且行銷部門不得看到客戶電子郵件地址。您需要設計一個具備轉換、查詢與視覺化層的資料湖。

## 核心知識

### 資料湖建置區塊

**資料湖（data lake）**以原始格式大規模儲存原始與已處理的資料（通常位於 Amazon S3 中），並使用獨立服務進行編目、轉換、治理、查詢與視覺化。典型區域包括：原始區（落地）、清理或策展區（標準化格式），以及取用區（供報表使用的彙總資料）。S3 提供耐久性、低成本、儲存類別與事件通知。請依日期等欄位將資料分區，例如 `s3://lake/sales/year=2026/month=11/`，使查詢僅掃描所需資料。

### 資料格式

格式會改變成本與速度。**CSV** 與 **JSON** 為列導向（row-oriented），易於閱讀但掃描緩慢。**Apache Parquet** 與 **ORC** 為**欄導向（columnar）**壓縮格式，可讓查詢僅讀取所需的欄位，從而大幅減少掃描的位元組數與成本。將 CSV 轉換為經過壓縮且分區的 Parquet 是標準最佳化作法。Avro 適合列導向串流與結構描述演進（schema evolution）。Apache Iceberg 等資料表格式則在 S3 上增加了 ACID 交易、結構描述演進與時間旅行（time travel）功能。

### AWS Glue

Glue 是一項無伺服器資料整合服務。元件包括：

- **Glue Data Catalog**：中央中繼資料儲存庫（資料庫、資料表、結構描述、分割區），供 Athena、Redshift Spectrum、EMR 與 Lake Formation 使用。
- **爬蟲程式（Crawlers）**：掃描 S3 或資料庫中的資料、推斷結構描述，並建立或更新目錄資料表。
- **ETL 作業**：執行擷取、轉換與載入的 Spark（Python 或 Scala）或 Python shell 作業。Glue Studio 與 Glue DataBrew 提供視覺化與免程式碼準備工具。作業書籤（Job bookmarks）會追蹤已處理的資料，使作業僅讀取新資料。
- **工作流程與觸發條件**，以及 **Glue Data Quality** 規則。

無伺服器 ETL 與編目請使用 Glue。若需對 Spark、Hive 與 Presto 架構及自訂叢集進行更多控制，請使用 EMR。

### Amazon Athena

Athena 使用 Glue Data Catalog，無須伺服器即可直接在 S3 中的資料上執行標準 SQL。您依掃描的資料量付費，因此 Parquet、壓縮與分區可大幅降低成本。它支援對其他來源的聯合查詢（federated queries）、用於成本控制的工作群組（workgroups），以及用於轉換格式的 CTAS（create table as select）。對於資料湖上的臨時與偶發查詢，請選擇 Athena。

### Amazon Redshift

Redshift 是一個欄導向、大規模平行處理的資料倉儲，適合快速複雜的 SQL 與眾多並行使用者，並提供 Redshift Serverless、可查詢 S3 資料的 **Spectrum** 以及具體化檢視表（materialized views）。對於重複執行、效能關鍵的分析與 BI，請選擇它。Athena 適合臨時且不頻繁的查詢；Redshift 適合繁重、頻繁且高並行度的報表作業。

### AWS Lake Formation

Lake Formation 負責建置並保護資料湖。它會註冊 S3 位置，並透過集中授權模型提供**細粒度權限**（資料庫、資料表、欄位、列與儲存格層級），而不必為每個團隊撰寫 S3 與 IAM 原則。它支援標籤型存取控制（tag-based access control）與跨帳戶共用，並為 Athena、Redshift Spectrum、EMR 與 Glue 強制執行權限。資料篩選器可對行銷部門隱藏客戶電子郵件等敏感欄位。

### Amazon EMR

EMR 在叢集或無伺服器環境上大規模執行 Spark、Hive、Presto 等框架。當您需要大型自訂處理、機器學習資料準備以及微調框架時，請選擇它。暫時性叢集（transient clusters）可節省成本。

### 視覺化：Amazon Quick Suite 與 QuickSight

Amazon Quick（考試指南名稱；其商業智慧功能源自 Amazon QuickSight）提供儀表板、嵌入式分析與自然語言查詢，資料來源涵蓋 Athena、Redshift、S3、RDS 等。**SPICE** 是用於快速儀表板的記憶體內引擎。列層級安全性（row-level security）可限制每位檢視者看到的內容。準備考試時，請在文件中確認最新的名稱與功能。

### 服務選擇

| 需求 | 服務 |
|---|---|
| 目錄與無伺服器 ETL | Glue |
| 對 S3 進行臨時 SQL 查詢 | Athena |
| 繁重且重複的 BI 查詢、聯結、大量使用者 | Redshift |
| 大型自訂 Spark、Hive、Presto | EMR |
| 資料湖上的集中式權限 | Lake Formation |
| 儀表板與報表 | Quick (QuickSight) |
| 搜尋與日誌分析 | OpenSearch Service |

## 實務運作方式

針對連鎖零售商的設計：

1. 透過 Firehose、DMS 與 DataSync 將原始 CSV 落地至 `s3://retail-lake/raw/sales/`，並啟用 SSE-KMS 加密與封鎖公有存取（Block Public Access）。
2. 執行 Glue 爬蟲程式以註冊原始資料表，接著執行 Glue ETL 作業，將 CSV 轉換為位於 `curated/sales/` 的分區 Parquet。
3. 在 Lake Formation 中註冊該 S3 位置。授予財務群組對財務資料表的存取權，並為行銷部門提供排除 `email` 欄位的資料篩選器。
4. 分析師透過設有每次查詢掃描上限的 Athena 工作群組進行查詢。高階主管儀表板透過 Quick 連線至 Athena 或 Redshift Spectrum。
5. 使用 S3 生命週期規則在 90 天後將原始資料移至較便宜的儲存類別。

使用 Athena 進行格式轉換的 CTAS：

```sql
CREATE TABLE curated.sales
WITH (format = 'PARQUET', external_location = 's3://retail-lake/curated/sales/',
      partitioned_by = ARRAY['year','month'], write_compression = 'SNAPPY') AS
SELECT order_id, store_id, amount, email, year, month
FROM raw.sales_csv;
```

成本檢查：對 1 TB 的 CSV 進行查詢會掃描 1 TB。轉換為 Parquet 並從二十個欄位中選取三個欄位、僅查詢十二個月中的一個月後，掃描量可能遠低於原本的 1%。

```bash
aws lakeformation grant-permissions --principal DataLakePrincipalIdentifier=arn:aws:iam::111122223333:role/finance \
  --permissions SELECT --resource '{"Table":{"DatabaseName":"curated","Name":"sales"}}'
```

## 常見誤區

- **將資料保留為 CSV 格式。** 請轉換為經過壓縮且分區的 Parquet。
- **過度分區。** 數百萬個極小的分割區會拖慢查詢速度。請依查詢經常篩選的欄位進行分區。
- **為每個團隊使用儲存貯體原則管理存取。** 請使用 Lake Formation 進行欄位與列層級控制。
- **在每次查詢時對大型儲存貯體執行爬蟲程式。** 請排程執行，並在適用時使用分割區投影（partition projection）。
- **對罕見查詢使用 Redshift。** Athena 在閒置時不會產生任何費用。
- **忘記保護資料湖安全。** 請加密、封鎖公有存取、記錄存取日誌並套用最小權限原則。

## 考試重點

- 使用 S3、Glue Data Catalog、Lake Formation 與 Athena 建置資料湖。
- 使用 Glue 或 Athena CTAS 在不同格式之間轉換資料（例如 CSV 轉 Parquet）。
- 依作業需求選擇 Athena、Redshift、EMR 或 Glue。
- 使用欄位與列層級權限保護資料湖安全。
- 選擇視覺化方案並使用列層級安全性加以保護。

## 總結

- 資料湖將原始與策展後的資料保留在 S3 中，並為各項任務搭配獨立服務。
- 欄導向壓縮格式與分區能大幅降低查詢成本與時間。
- Glue 負責編目與轉換。Athena 以無伺服器方式查詢 S3。Redshift 服務繁重的 BI 工作負載。
- Lake Formation 集中管理細粒度權限。
- EMR 適用於大型自訂處理。
- Quick (QuickSight) 提供儀表板，並為檢視者提供列層級安全性。
