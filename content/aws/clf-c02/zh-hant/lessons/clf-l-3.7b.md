---
id: clf-l-3.7b
exam: clf-c02
exam_version: "exam guide revision 1.3 (2026-10-29), latest on the revisions page"
objective_ids: [clf-3.7]
lang: zh-hant
title: "AWS 上的分析服務：Kinesis、Glue、Athena、Redshift、EMR 與 AWS Quick"
summary: "了解從蒐集串流資料到編目、查詢、倉儲與儀表板的完整分析鏈，以及如何在 Athena、Redshift、EMR 與 OpenSearch 之間做選擇。"
origin: ai-draft
sources:
  - url: https://docs.aws.amazon.com/aws-certification/latest/cloud-practitioner-02/cloud-practitioner-02-domain3.html
    title: "CLF-C02 exam guide, Domain 3: Cloud Technology and Services"
    checked: 2026-12-24
    expect: ["amazon athena, amazon kinesis, aws glue, amazon quick", "Amazon Quick"]
  - url: https://docs.aws.amazon.com/athena/latest/ug/what-is.html
    title: "What is Amazon Athena? (AWS documentation)"
    checked: 2026-12-24
    expect: ["SQL", "Amazon S3"]
  - url: https://docs.aws.amazon.com/glue/latest/dg/what-is-glue.html
    title: "What is AWS Glue? (AWS documentation)"
    checked: 2026-12-24
    expect: ["ETL"]
  - url: https://docs.aws.amazon.com/streams/latest/dev/introduction.html
    title: "What is Amazon Kinesis Data Streams? (AWS documentation)"
    checked: 2026-12-24
    expect: ["real time"]
  - url: https://docs.aws.amazon.com/quick/latest/userguide/what-is.html
    title: "What is AWS Quick? (AWS documentation)"
    checked: 2026-12-24
    expect: ["AWS Quick Sight", "business intelligence", "QuickSight APIs"]
  - url: https://docs.aws.amazon.com/cli/latest/reference/athena/get-query-execution.html
    title: "get-query-execution (AWS CLI Command Reference)"
    checked: 2026-12-24
    expect: ["query-execution-id"]
review:
  expert: { by: "", date: "" }
  second: { by: "", date: "" }
status: draft
---

:::brief 保險資料湖與車聯網遙測管線
這家保險公司在 Amazon S3 中存放了六年的 CSV 與 Parquet 理賠檔案，業務主管卻得等上一個星期讓開發人員代為查詢。同時，四萬輛投保汽車每隔幾秒就串流回傳駕駛遙測資料，需要一分鐘內的即時安全警報，而財務部門則需要每月的區域成本儀表板。串接 AWS 的五階段分析鏈，就能乾淨俐落地同時解決即時串流與無伺服器 SQL 報表需求。
:::

## AWS 分析鏈如何從原始事件流向儀表板

```oca-walkthrough
{
  "id": "clf-l-3-7b-analytics-flow",
  "mode": "flow",
  "platform": "AWS Serverless Analytics & Streaming Pipeline",
  "title": "從即時汽車遙測與 S3 資料湖到 SQL 查詢與 AWS Quick Sight 儀表板",
  "caption": "Kinesis 與 Data Firehose 將即時串流寫入 S3，AWS Glue 爬蟲編目並將 CSV 轉換為 Parquet，Amazon Athena 直接對 S3 執行無伺服器 SQL，最後由 AWS Quick Sight 呈現高階主管儀表板。",
  "trademark": "Original OpenCert Academy architectural diagram based on AWS documentation. Amazon Web Services and AWS are trademarks of Amazon.com, Inc. or its affiliates. OpenCert Academy is not affiliated with or endorsed by Amazon Web Services.",
  "nodes": [
    { "id": "kin", "role": "即時串流", "label": "Kinesis & Data Firehose" },
    { "id": "s3", "role": "資料湖", "label": "Amazon S3" },
    { "id": "glue", "role": "編目與 ETL", "label": "AWS Glue" },
    { "id": "ath", "role": "無伺服器 SQL", "label": "Amazon Athena" },
    { "id": "qs", "role": "BI 儀表板", "label": "AWS Quick Sight" }
  ],
  "edges": [
    { "from": "kin", "to": "s3", "label": "傳送串流" },
    { "from": "s3", "to": "glue", "label": "爬蟲與轉換 Parquet" },
    { "from": "glue", "to": "ath", "label": "Data Catalog 資料表" },
    { "from": "ath", "to": "qs", "label": "視覺化報表" }
  ],
  "steps": [
    {
      "label": "1. 蒐集並回應即時串流（Kinesis + Data Firehose）",
      "note": "Amazon Kinesis Data Streams 接收來自 40,000 輛車的即時讀數，讓 Lambda 在數秒內標記急煞事件；Amazon Data Firehose 則將原始串流持續交付至 Amazon S3。",
      "activeNodes": ["kin", "s3"],
      "activeEdge": "kin->s3",
      "states": { "kin": "分鐘級以內警報", "s3": "原始資料湖已儲存" },
      "badge": "當資料抵達時必須即時處理，請選用 Kinesis"
    },
    {
      "label": "2. 探索結構綱要並轉換為 Parquet（AWS Glue）",
      "note": "無伺服器的 AWS Glue Crawlers 會推斷結構綱要並寫入 Glue Data Catalog，夜間的 Glue ETL 工作則將龐大的 CSV 檔轉成經過壓縮與分區的 Parquet 檔案。",
      "activeNodes": ["s3", "glue"],
      "activeEdge": "s3->glue",
      "states": { "glue": "CSV -> 分區 Parquet" },
      "badge": "Parquet 搭配分區能大幅降低下游 SQL 掃描成本"
    },
    {
      "label": "3. 直接對 S3 執行依查詢計費的 SQL（Amazon Athena）",
      "note": "Amazon Athena 透過 Glue Data Catalog 直接對 S3 執行標準 SQL，無須管理伺服器或預先載入資料，並嚴格依照掃描的 TB 數計費。",
      "activeNodes": ["glue", "ath"],
      "activeEdge": "glue->ath",
      "states": { "ath": "依查詢計費 SQL" },
      "badge": "當高並行重度 BI 資料倉儲足以支撐叢集時，請改用 Amazon Redshift"
    },
    {
      "label": "4. 分享瀏覽器 BI 儀表板（AWS Quick Sight）",
      "note": "AWS Quick Sight 可直接連接 Athena、Redshift 或 S3，讓財務主管無須撰寫 SQL 或接觸原始儲存貯體即可瀏覽區域成本地圖。",
      "activeNodes": ["ath", "qs"],
      "activeEdge": "ath->qs",
      "states": { "qs": "財務儀表板已上線" },
      "badge": "無須將原始資料搬進試算表也能視覺化呈現答案"
    }
  ]
}
```

## 在 AWS 分析與查詢服務之間做選擇

| 分析需求 | AWS 服務 | 關鍵考試區別 |
|---|---|---|
| **即時串流擷取與處理** | **Amazon Kinesis Data Streams** / **Amazon Data Firehose** | 次秒級串流警報（Kinesis）與將串流受管交付至 S3／Redshift／OpenSearch（Firehose） |
| **無伺服器 ETL 與中繼資料目錄** | **AWS Glue** | 爬蟲可推斷結構綱要並寫入 **Data Catalog**；無伺服器 **ETL** 將 CSV 轉換為 Parquet |
| **直接對 S3 執行即席無伺服器 SQL** | **Amazon Athena** | 零伺服器、免載入資料；**依查詢（掃描資料量）計費** |
| **PB 級欄式資料倉儲** | **Amazon Redshift**（與 Redshift Serverless） | 跨大型結構化資料集的高並行複雜分析 SQL 報表 |
| **受管 Apache Spark / Hadoop 大數據** | **Amazon EMR** | 開源大數據處理框架（Spark、Hadoop、Hive） |
| **全文檢索與應用程式日誌分析** | **Amazon OpenSearch Service** | 搜尋引擎與互動式維運日誌儀表板 |
| **商業智慧（BI）儀表板** | **AWS Quick Sight** | 無伺服器瀏覽器儀表板與 AI 輔助 BI 分析 |

```sql
-- 直接讀取 S3 中 2026 年 Parquet 分區的無伺服器 Amazon Athena 查詢
SELECT region, count(*) AS claims, sum(amount) AS total_cost
FROM claims
WHERE year = 2026
GROUP BY region
ORDER BY total_cost DESC;
```

:::predict 檢查前先預測：某位分析師每週需要直接對存放在 Amazon S3 的 Parquet 檔案執行十次即席 SQL 查詢，且不想管理任何伺服器；另一組團隊則必須對 50 TB 的結構化資料倉儲表格執行重度、高並行的每日 BI 報表。請將兩個團隊各自配對至合適的 AWS 服務。
**1. Amazon Athena** 適合直接對 S3 執行偶發性的無伺服器依查詢計費 SQL。**2. Amazon Redshift** 適合重度且高並行的結構化資料倉儲作業。
:::

:::warning 常見的分析服務考試陷阱
- **用 Amazon Athena 做即時次秒級遙測警報**：Athena 查詢的是已儲存在 S3 的物件；即時串流事件請使用 **Amazon Kinesis Data Streams**。
- **把 AWS Quick 誤當成資料庫**：**AWS Quick Sight** 是位於 Athena、Redshift 或 S3 之上的 **BI 視覺化與儀表板服務**。
- **跳過 Glue ETL / Parquet 轉換**：用 Athena 直接掃描未壓縮的原始 CSV 檔案，會同時拉高查詢延遲與每 TB 掃描費用。
:::

:::exam-lens CLF-C02 Domain 3 (clf-3.7 Analytics) 檢查重點
- 清楚配對全部七項服務：**Kinesis / Firehose**（即時串流）、**AWS Glue**（無伺服器 ETL + Data Catalog）、**Athena**（對 S3 執行無伺服器 SQL、依掃描量計費）、**Redshift**（PB 級欄式資料倉儲）、**EMR**（受管 Spark/Hadoop）、**OpenSearch Service**（搜尋與日誌分析）以及 **AWS Quick Sight**（屬於 **AWS Quick** 內的 BI 儀表板功能）。
:::

## 在不啟動查詢的前提下檢查 Athena 執行紀錄

財務分析師回報某份每月 Athena 報表掃描了 18 GiB，遠高於預期的 2 GiB。在修改資料表或重新執行 SQL 之前，維運人員應先檢查該筆已完成查詢的執行中繼資料。下方查詢執行 ID 為訓練紀錄中的虛構範例。`get-query-execution` 只會讀取該筆已儲存的執行紀錄，不會提交或執行新的查詢、不會讀取查詢結果列，也不會變更資料表。帳戶、Region、工作群組權限與查詢 ID 依然重要，因為該 API 只會回傳呼叫者有權檢視的執行紀錄。

```bash
# 讀取既有的已完成訓練查詢之中繼資料。此指令不會執行 SQL。
aws athena get-query-execution \
  --region us-east-1 \
  --query-execution-id 11111111-2222-3333-4444-555555555555 \
  --query 'QueryExecution.{State:Status.State,ScannedBytes:Statistics.DataScannedInBytes,OutputLocation:ResultConfiguration.OutputLocation,WorkGroup:WorkGroup}' \
  --output json
```

訓練模擬資料可能會回傳 `SUCCEEDED`、`19327352832` 掃描位元組（18 GiB），以及位於虛構 `s3://training-results/` 前綴底下的輸出路徑。維運人員應比對的是掃描位元組數（而不僅僅是執行耗時），確認它是否與工單預期的分區與日期範圍相符。如果紀錄顯示僅掃描 2 GiB 且查詢成功完成，請記錄結果並進一步調查異常帳單是否來自另一筆查詢或工作群組。如果紀錄確實顯示 18 GiB，請在核准下次執行之前先檢查資料表分區、篩選條件與檔案格式。這道指令純屬讀取執行中繼資料，既不會讓 Athena 再次掃描資料表計費，也不能證明原本那筆查詢執行時很便宜。Athena 會依據適用的定價與工作群組組態對已執行的查詢收費；本課不會實際提交查詢。

## 明確區隔分析鏈中的各項職責

Kinesis Data Streams 接收串流紀錄，讓應用程式可以在資料抵達時即時處理。Amazon Data Firehose 則是受管的交付路徑，能夠緩衝並將串流資料交付至受支援的目的地。兩者互補而非同一項操作的不同名稱。在保險遙測案例中，當需求是快速應用程式反應時請使用串流處理路徑；當主要需求是將資料受管交付到 S3 資料湖等目的地時，請使用交付服務。每天半夜對落地物件執行的 Athena 查詢，並不是次秒級事件回應。

AWS Glue 提供資料整合與編目功能。爬蟲（crawler）可以推斷結構綱要並更新目錄中繼資料，而 ETL 工作則可轉換資料。但爬蟲不會自動修復格式錯誤的來源紀錄，也不保證分區設計一定有效率。Athena 會對受支援的資料來源（通常是 S3 中的資料）執行 SQL，並依掃描資料量與定價規則計費。Redshift 是適用於重複分析工作負載與高並行需求的資料倉儲。EMR 執行受管大數據框架（例如 Spark）。OpenSearch Service 則支援搜尋與維運分析模式。資料擁有者應明確記錄哪套系統是唯一事實來源、查詢結果寫入何處，以及誰有權讀取。

商業智慧服務的名稱是 **AWS Quick Sight**，它是更廣泛的 **AWS Quick** 平台中的一項功能。AWS Quick 作為整體產品，涵蓋範圍如今已超越單純的儀表板功能。AWS Quick Sight 依然是其中的分析與視覺化功能：它可以連接資料來源、支援分析與儀表板，並在既有 **QuickSight APIs** 與整合中保留熟悉的 `quicksight` 命名空間。要求區域財務儀表板的工單對應至 AWS Quick Sight；但若工單詢問的是整個 AWS Quick 平台，就不該只簡化回答為「只是一項儀表板服務」。

對儀表板試點而言，安全的驗收檢查是確認報表確實呈現議定的帳戶、月份、幣別與成本維度，且其重新整理週期或資料來源與預期的 Athena 或資料倉儲資料集相符。失敗的範例是儀表板雖然順利載入，卻把所有區域合併成一筆或顯示過期的日期範圍。視覺畫面可能很正確，但底層輸入資料卻是錯的。請保留報表名稱、篩選條件設定、資料來源與重新整理時間戳記，讓財務團隊得以重現結果。

:::predict 某份月報儀表板變得很慢，工程師被要求證明先前的 Athena 查詢是否完成以及掃描了多少來源資料。哪一道指令屬於唯讀檢查？哪一種操作才會實際產生查詢掃描費用？
使用搭配已知執行 ID 的 `aws athena get-query-execution` 來檢查已儲存的狀態與掃描統計資料，此指令不會執行 SQL。唯有提交或重新執行查詢才會處理資料並可能產生 Athena 查詢費用。若中繼資料顯示掃描量過大，請在重跑之前先調查分區與篩選條件。
:::

:::warning 切勿將中繼資料檢查誤認為查詢測試
成功的 `get-query-execution` 呼叫僅證明呼叫者有權檢查該筆執行紀錄。它不會重新執行 SQL、不會驗證資料表目前的內容，也不會證明新報表會掃描相同的位元組數。請記錄工作群組與執行 ID 並檢視已儲存狀態，再決定是否另行執行測試查詢。
:::

:::exam-lens 目標 clf-3.7 的分析服務辨識重點
Kinesis Data Streams 支援即時串流擷取與處理。Data Firehose 將串流紀錄交付至受支援的目的地。Glue 負責編目與轉換。Athena 是常用於 S3 資料的無伺服器 SQL。Redshift 是資料倉儲，EMR 執行大數據框架，OpenSearch 支援搜尋與維運分析。AWS Quick 是廣泛的平台，而 AWS Quick Sight 是其中的 BI 與儀表板功能。使用 Athena `GetQueryExecution` 讀取中繼資料只會檢查既有執行紀錄，不會執行 SQL。
:::
