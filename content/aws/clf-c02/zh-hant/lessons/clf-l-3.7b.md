---
id: clf-l-3.7b
exam: clf-c02
lang: zh-hant
title: "AWS 上的分析服務：Kinesis、Glue、Athena、Redshift、EMR 與 Amazon Quick"
summary: "從收集串流資料、編目、查詢、資料倉儲到儀表板的分析流程，以及如何在 Athena、Redshift、EMR 與 OpenSearch 之間做選擇。"
---

## 情境

同一家保險公司有多年的理賠資料，以 CSV 與 Parquet 檔案儲存在 Amazon S3 中。開發團隊以外的人無法查詢，因此主管每份報表都要等上一週。車聯網團隊也從 40,000 輛投保汽車的裝置收集駕駛資料，每輛車大約每幾秒回傳一筆讀數，他們希望能在一分鐘內發現危險駕駛行為。財務團隊則希望有一份依地區統計理賠成本的月報儀表板。分析負責人收到一張工單：「讓 S3 中的資料能以 SQL 查詢，即時處理汽車資料，並為財務團隊提供儀表板，而且不需要購買資料中心。」

## 核心知識

### 分析流程

大多數分析設計都遵循相同的步驟。每項 AWS 服務通常負責其中的一到兩個步驟。

| 步驟 | 問題 | 服務 |
|---|---|---|
| **收集** | 資料如何抵達，是批次還是串流？ | Amazon Kinesis、Amazon Data Firehose、AWS DataSync |
| **儲存** | 資料存放在哪裡？ | Amazon S3（資料湖）、Amazon Redshift |
| **編目與轉換** | 資料裡有什麼，我們要如何清理？ | AWS Glue |
| **查詢與處理** | 我們要如何向資料提出問題？ | Amazon Athena、Amazon Redshift、Amazon EMR、Amazon OpenSearch Service |
| **視覺化** | 人們如何看到結果？ | Amazon Quick |

### Amazon Kinesis

**Amazon Kinesis Data Streams** 能即時收集並處理大量的串流資料紀錄。資料產生端（例如汽車裝置）會把紀錄寫入串流。資料消費端（例如 Lambda 函式或分析應用程式）則會在數秒內讀取並採取行動。**Amazon Data Firehose**（前身為 Kinesis Data Firehose）只需少量設定，就能把串流資料載入 S3、Redshift 或 OpenSearch 等目的地。當資料必須在抵達時就處理，而不是數小時後才處理時，就應使用 Kinesis。

### AWS Glue

**AWS Glue** 是一項無伺服器的資料整合服務，其組成包括：

- **爬網程式**會掃描 S3 與其他儲存空間中的資料，並推斷結構描述。
- **AWS Glue Data Catalog** 會儲存資料表定義，讓 Athena 與 Redshift 等服務知道檔案中包含哪些內容。
- **ETL 任務**負責擷取、轉換與載入資料，例如把 CSV 轉換為 Parquet，或合併兩個來源。

Glue 通常是讓資料湖能夠實際使用的第一步。

### Amazon Athena

**Amazon Athena** 是一項無伺服器的互動式查詢服務，可以直接對 Amazon S3 中的資料執行標準 SQL。不需要載入資料，也不需要管理伺服器。您只需為每次查詢掃描的資料量付費，因此 Parquet 這類壓縮的欄式格式，以及已分割的資料，都能降低成本。Athena 適合在資料湖上進行臨時性的問題查詢。

### Amazon Redshift

**Amazon Redshift** 是受管的 PB 級資料倉儲。它以針對複雜分析查詢最佳化的欄式格式儲存資料，能對大型資料集執行分析，而且許多使用者可以同時執行報表。**Redshift Serverless** 免除了設定叢集規模的需要。當您需要對結構化資料進行頻繁、複雜的報表，且效能很重要時，就應選擇 Redshift。

### Amazon EMR 與 Amazon OpenSearch Service

- **Amazon EMR** 以受管服務的方式執行 Apache Spark、Apache Hadoop 等大數據框架，適用於大規模處理與機器學習前置資料準備。
- **Amazon OpenSearch Service** 提供搜尋與日誌分析，常用於應用程式日誌與全文搜尋。

### Amazon Quick

**Amazon Quick**（前身為 Amazon QuickSight）提供商業智慧儀表板與 AI 驅動的分析功能。使用者可以連接 Athena、Redshift 或 S3 等來源，在瀏覽器中建立視覺化圖表並分享儀表板。財務人員無需撰寫 SQL，就能透過它看到理賠成本。

### 選擇查詢服務

| 需求 | 選擇 | 原因 |
|---|---|---|
| 偶爾對 S3 中的檔案執行 SQL | Athena | 無伺服器、依查詢付費、不需要載入資料 |
| 對大型結構化資料進行頻繁的複雜報表 | Redshift | 為分析效能打造的資料倉儲 |
| 自訂的 Spark 或 Hadoop 處理 | EMR | 受管的開源框架 |
| 搜尋與日誌分析 | OpenSearch Service | 全文搜尋與日誌儀表板 |
| 在數秒內對資料做出反應 | Kinesis Data Streams | 即時串流 |

## 實務運作方式

分析負責人繪製設計圖。

```text
批次路徑（理賠檔案）
  S3 儲存貯體 claims-lake/raw/      CSV 與 Parquet，保存 6 年
  Glue 爬網程式                     在 Data Catalog 中建立資料表
  Glue ETL 工作（每晚）             CSV 轉 Parquet，依年/月分割
  Athena                            供分析人員與主管使用的 SQL
  Amazon Quick                      財務儀表板，每天更新

串流路徑（車輛遙測）
  裝置                              將讀數寫入 Kinesis Data Streams
  Lambda 消費者                     數秒內標記急煞車
  Amazon Data Firehose              把所有讀數送到 S3 保存歷史紀錄
```

### 在 Athena 中執行第一個查詢

爬網程式執行後，資料表 `claims` 會出現在 Data Catalog 中。分析人員開啟 Athena 主控台，並執行：

```text
SELECT region, count(*) AS claims, sum(amount) AS total_cost
FROM claims
WHERE year = 2026
GROUP BY region
ORDER BY total_cost DESC;
```

Athena 只會讀取 2026 年的分割區，因此這個查詢只掃描一小部分資料，成本也很低。主管現在當天就能得到答案。

### 為什麼第一天不用 Redshift

Redshift 很適合由許多使用者每天執行的大量報表。但目前公司每天只執行幾十個查詢，因此 Athena 依查詢付費的模式比較便宜，而且不需要規劃容量。負責人也寫下了一個重新評估的觸發條件：如果查詢量或複雜度成長到效能受到影響，就把整理過的資料載入 Redshift Serverless。

### 財務儀表板

在 Amazon Quick 中，財務分析人員將 Athena 連接為資料來源，選取整理過的理賠資料表，然後建立依地區顯示成本的地圖，以及每月趨勢線。這份儀表板會分享給財務主管，他們可以在瀏覽器中檢視，而不需要存取原始資料。

## 常見誤區

- **為了 S3 檔案上的幾個臨時查詢而使用 Redshift。** 這種情況下，Athena 更簡單也更便宜。
- **使用 Athena 來做即時警示。** Athena 查詢的是已儲存的資料；Kinesis 則是在串流抵達時就處理。
- **忘記 Data Catalog。** Athena 需要資料表定義，而這些定義是由 Glue 爬網程式建立的。
- **每次都掃描原始 CSV。** 轉換為 Parquet 並進行分割，可以降低查詢成本與時間。
- **把 Amazon Quick 誤認為資料庫。** 它負責將來源資料視覺化；它不能取代資料倉儲。

## 考試重點

- 將需求對應到 Kinesis、Glue、Athena、Redshift、EMR、OpenSearch Service 或 Amazon Quick。
- 知道 Athena 直接對 S3 資料執行 SQL，並依查詢計費。
- 認出 Glue 是無伺服器的 ETL 與資料編目服務。
- 區分即時串流（Kinesis）與批次分析（Athena、Redshift）。
- 辨識 Amazon Quick（前身為 QuickSight）是商業智慧與儀表板服務。

## 總結

- AWS 上的分析遵循收集、儲存、編目、查詢與視覺化的流程。
- Kinesis 即時收集並處理串流資料；Firehose 則把串流送到儲存空間。
- Glue 負責爬取、編目與轉換資料；Athena 無需載入即可用 SQL 查詢 S3。
- Redshift 是用於大量分析報表的資料倉儲；EMR 則執行 Spark 與 Hadoop。
- Amazon Quick 把查詢結果變成可分享的儀表板。
