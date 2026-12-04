---
id: saa-l-3.5
exam: saa-c03
lang: zh-hant
title: "資料擷取與串流：Kinesis、Firehose、MSK 與擷取模式"
summary: "依據頻率、資料量、順序性與取用者選擇串流與擷取服務，並保護擷取端點的安全。"
---

## 情境

一家智慧電表公司每分鐘從兩百萬台裝置收集讀數。分析團隊希望在數秒內看到儀表板、將每筆記錄的複本儲存至 S3 供日後分析，並在讀數超出範圍時發出警示。目前的設計將每筆讀數直接寫入關聯式資料庫，在尖峰負載下難以負荷。您受託設計擷取層。

## 核心知識

### 擷取模式

依據資料的頻率、資料量與所需速度選擇模式：

| 模式 | 頻率 | 範例 | 服務 |
|---|---|---|---|
| 批次 | 定期（每小時、每天） | 資料庫匯出、日誌、檔案投放 | DataSync、Transfer Family、S3 上傳、Glue、DMS |
| 微批次或近即時 | 數秒至數分鐘 | 送往資料湖的點擊流 | Data Firehose |
| 串流（即時） | 持續、亞秒級 | IoT 遙測、詐欺偵測、日誌 | Kinesis Data Streams、MSK |
| 異動資料擷取 | 持續 | 資料庫複寫 | DMS、DynamoDB Streams |

擷取安全性：驗證產生者身分（IAM、Cognito、用於 IoT 的 X.509）、使用 KMS 進行傳輸中與靜態加密、透過 VPC 端點與資源原則限制端點存取，並對產生者與取用者套用最小權限原則。

### Amazon Kinesis Data Streams

Kinesis Data Streams 會擷取並儲存有序的記錄以供重播。串流由**分片（shards）**組成（在佈建模式下），每個分片在寫入方面最高可接受每秒 1 MB 或每秒 1,000 筆記錄，在讀取方面最高支援每秒 2 MB。隨需模式（on-demand mode）會自動擴展分片。**分割區索引鍵（partition key）**決定記錄歸屬的分片，具有相同索引鍵的記錄會保持順序。保留期間預設為 24 小時，最長可延長至 365 天。取用者透過 Kinesis Client Library、Lambda 事件來源對應或**增強型扇出（enhanced fan-out）**讀取資料，後者能為每個取用者提供專屬的讀取輸送量。當您需要即時處理、重播、多個獨立取用者與自訂邏輯時，請使用它。

### Amazon Data Firehose

Firehose（原名 Kinesis Data Firehose）是一項全受管傳遞服務。它會依大小或時間緩衝傳入的資料、選擇性地使用 Lambda 進行轉換、轉換格式（將 JSON 轉為 Parquet 或 ORC）、進行壓縮，並傳遞至 S3、Redshift、OpenSearch Service、Splunk、Apache Iceberg 資料表與 HTTP 端點。無須管理任何分片，且傳遞為近即時，緩衝時間為數秒至數分鐘。請使用它將串流資料落地至資料湖。它不提供重播或自訂取用者功能。

### Amazon Managed Streaming for Apache Kafka（Amazon MSK）

Amazon MSK 執行 Apache Kafka 叢集（佈建或無伺服器）。當您已經使用 Kafka API、連接器與工具，或需要大量具備 Kafka 語意的主題與取用者群組時，請選擇它。MSK Connect 執行 Kafka Connect 連接器。Kinesis 操作較簡單，MSK 則提供相容性。

### Amazon Managed Service for Apache Flink（Flink 受管服務）

Flink 使用 SQL 或 Java 與 Python 處理串流，以計算視窗彙總、聯結與異常偵測。它從 Kinesis 或 MSK 讀取資料，並寫入 S3、Kinesis、OpenSearch 或資料庫。

### 服務比較

| 需求 | 選擇 |
|---|---|
| 即時自訂處理、重播、多個取用者 | Kinesis Data Streams |
| 免程式碼將串流資料載入 S3 或 Redshift | Data Firehose |
| 現有 Kafka 應用程式 | Amazon MSK |
| 串流上的視窗分析 | Managed Service for Apache Flink |
| 解耦工作佇列，跨取用者無須排序 | SQS |
| 具備通訊協定支援與規則的 IoT 裝置 | AWS IoT Core |

### 規模估算與容量

估算輸送量：每秒記錄數乘以記錄大小。對於電表車隊而言，200 萬台裝置每分鐘各自傳送一筆 500 位元組的讀數，約為每秒 33,333 筆記錄，以及約每秒 16.7 MB。在每個佈建分片每秒 1 MB 的限制下，您至少需要 17 個分片，並需為尖峰與不均勻的分割區索引鍵預留餘裕。隨需模式無須規劃即可處理此負載，但單位價格較高。請使用裝置 ID 作為分割區索引鍵（高基數）以避免熱點分片（hot shards）。請監控 `WriteProvisionedThroughputExceeded` 與 `GetRecords.IteratorAgeMilliseconds` 以掌握延遲狀況。

## 實務運作方式

針對電表公司的設計：

1. 裝置透過 AWS IoT Core 發佈資料。IoT 規則會將每筆讀數寫入 Kinesis 資料串流（隨需模式），並以裝置 ID 作為索引鍵。
2. Lambda 取用者（或 Flink 應用程式）評估閾值並將警示發佈至 SNS。
3. Data Firehose 從同一個串流讀取資料（作為取用者），並以 5 分鐘緩衝將依日期分區的 Parquet 檔案傳遞至 S3。
4. 儀表板讀取 Flink 寫入 OpenSearch Service 或 DynamoDB 的彙總結果。
5. 所有產生者與取用者皆使用具備最小權限的 IAM 角色。串流使用客戶受管 KMS 金鑰加密。介面 VPC 端點使取用者流量保持私密。

```bash
aws kinesis create-stream --stream-name meter-readings --stream-mode-details StreamMode=ON_DEMAND
aws kinesis put-record --stream-name meter-readings --partition-key device-4417 --data "$(echo -n '{"kwh":1.82}' | base64)"
```

Firehose 傳遞串流設定摘要：來源為 Kinesis 串流、使用 Glue 資料表結構描述將記錄格式轉換為 Parquet、目的地 S3 前綴 `readings/year=!{timestamp:yyyy}/month=!{timestamp:MM}/`、緩衝區 128 MB 或 300 秒、壓縮格式 Snappy。

當您選擇擷取服務時，也請以預期資料量估算成本：Kinesis Data Streams 依分片或隨需輸送量計費、Firehose 依擷取與處理的資料量計費，而 MSK 則依代理程式（broker）執行個體與儲存體計費。使用真實資料進行小規模概念驗證能提供比猜測更準確的數字。

## 常見誤區

- **將每個事件直接寫入資料庫。** 請使用串流或佇列來吸收尖峰流量。
- **不當的分割區索引鍵。** 低基數索引鍵會造成熱點分片與節流。
- **在需要重播或自訂取用者時使用 Firehose。** 請改用 Data Streams。
- **佈建分片規模不足。** 請考量尖峰與不均勻的索引鍵，或改用隨需模式。
- **忽略取用者延遲。** 請監控迭代器存留時間（iterator age）。緩慢的取用者會在保留期屆滿時遺失資料。
- **讓擷取端點維持開放。** 必須要求驗證與加密。

## 考試重點

- 依據延遲、重播與取用者需求，選擇 Kinesis Data Streams、Firehose、MSK 或 SQS 進行擷取。
- 根據輸送量估算串流規模並挑選良好的分割區索引鍵。
- 挑選擷取模式：批次、微批次、串流。
- 使用 IAM、KMS 與 VPC 端點保護擷取安全。
- 設計能將資料落地至資料湖並支援即時警示的串流架構。

## 總結

- 依據頻率與資料量挑選擷取模式。
- Kinesis Data Streams 儲存有序記錄，供多個取用者重播使用。
- Firehose 將串流資料傳遞至 S3、Redshift 等目標，並支援轉換與格式轉換。
- MSK 提供受管 Kafka。Flink 負責處理串流。
- 根據每秒記錄數與記錄大小估算分片規模，並使用高基數索引鍵。
- 保護產生者、取用者與端點的安全。
