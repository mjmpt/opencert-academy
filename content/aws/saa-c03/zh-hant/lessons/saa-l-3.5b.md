---
id: saa-l-3.5b
exam: saa-c03
exam_version: "exam guide revision 1.1 (2026-10-29)"
objective_ids: [saa-3.5]
lang: zh-hant
title: "資料湖、轉換與分析：S3、Glue、Lake Formation、Athena、EMR 與 AWS Quick Sight"
summary: "在 Athena 轉換測試資料集、比較查詢結果，並驗證不同分析使用者可讀取的內容。"
origin: ai-draft
sources:
  - url: https://docs.aws.amazon.com/lake-formation/latest/dg/what-is-lake-formation.html
    title: "What is AWS Lake Formation?"
    checked: 2026-12-23
    expect: ["fine-grained access", "data catalog"]
  - url: https://docs.aws.amazon.com/athena/latest/ug/what-is.html
    title: "What is Amazon Athena?"
    checked: 2026-12-23
    expect: ["standard sql", "amazon s3"]
  - url: https://docs.aws.amazon.com/athena/latest/ug/ctas-examples.html
    title: "Examples of Athena CTAS queries"
    checked: 2026-12-23
    expect: ["parquet", "write_compression"]
  - url: https://docs.aws.amazon.com/athena/latest/ug/ctas-considerations-limitations.html
    title: "Considerations and limitations for Athena CTAS queries"
    checked: 2026-12-23
    expect: ["external_location", "workgroup"]
  - url: https://docs.aws.amazon.com/glue/latest/dg/catalog-and-crawler.html
    title: "Data discovery and cataloging in AWS Glue"
    checked: 2026-12-23
    expect: ["data catalog", "metadata"]
  - url: https://docs.aws.amazon.com/redshift/latest/mgmt/welcome.html
    title: "What is Amazon Redshift?"
    checked: 2026-12-23
    expect: ["data warehouse", "serverless"]
  - url: https://docs.aws.amazon.com/emr/latest/EMR-Serverless-UserGuide/emr-serverless.html
    title: "What is Amazon EMR Serverless?"
    checked: 2026-12-23
    expect: ["spark", "hive"]
  - url: https://docs.aws.amazon.com/quick/latest/userguide/what-is.html
    title: "What is AWS Quick?"
    checked: 2026-12-23
    expect: ["aws quick sight", "business intelligence"]
review:
  expert: { by: "", date: "" }
  second: { by: "", date: "" }
status: draft
---

:::brief 行銷需要銷售總額，但不應看到客戶電子郵件
一家零售商將門市與網站交易資料匯入 S3。分析人員掃描一整年的 CSV 檔案來產生日報儀表板。行銷需要依門市彙總的銷售額，財務則需要交易明細進行對帳。變更單要求減少掃描資料量、保留原始匯入檔，並證明行銷無法從共用資料路徑讀取不必要的客戶資訊。
:::

## 定義要保留的輸入與分析輸出

使用 S3 原始位置儲存收到的檔案。另設一個策展位置存放標準化記錄，再設一個取用層存放彙總或受限制的檢視資料。原始副本可讓團隊在結構描述有問題或轉換失敗後重新處理資料。限制只有適當人員與工作能使用它。將來源結構描述、位置與分割區註冊在 AWS Glue Data Catalog。Crawler 可以推斷定義，但團隊應以預期型別測試結構描述變更。例如，前置零不能遺失的識別碼可能被誤判為數值。請驗證轉換後代表性資料仍保留原樣。

Parquet 這類欄式格式會依欄位組織值。若查詢只使用部分欄位，依格式與儲存配置，讀取量可以低於列式 CSV。按日期分割資料時，如果查詢篩選分割區鍵，就能略過其他日期的資料。若要查詢整年資料，仍需讀取較大的範圍。避免每筆交易都建立一個檔案。大量極小物件會增加規劃與檔案存取負擔。請使用實際檔案大小與常見查詢條件量測效能。

| 分析工作 | AWS 選項 | 檢查內容 |
|---|---|---|
| 編目 S3 檔案並建立可重複執行的轉換 | AWS Glue Data Catalog 與 AWS Glue jobs | 結構描述、分割區註冊、工作結果與輸出驗證 |
| 偶爾直接對 S3 資料執行 SQL | Amazon Athena | 掃描 bytes、分割區篩選、workgroup 與查詢結果 |
| 執行重複且多使用者並行的分析報表 | Amazon Redshift 或 Redshift Serverless | 所選配置的查詢效能、工作負載並行與成本 |
| 執行自訂 Spark 或 Hive 轉換 | Amazon EMR 或 EMR Serverless | 支援的執行環境、資源使用與輸出正確性 |
| 控制受支援服務與資料路徑對已編目湖資料的存取 | AWS Lake Formation | 每個身分、欄位、資料列與底層 S3 位置的存取權 |
| 呈現分析儀表板 | AWS Quick Sight | Dataset 權限、檢視者存取與重新整理時間 |

## 改寫供應商 Athena CTAS 格式範例

Athena 指南中的 [CTAS 格式與壓縮範例](https://docs.aws.amazon.com/athena/latest/ug/ctas-examples.html) 會以 Parquet 與 Snappy 壓縮格式寫入衍生資料表。此改寫會從假設的原始銷售資料表中選取一天的資料，並投影訓練匯出的部分欄位。來源結構描述使用字串 `sale_day` 作為分割區欄位，並以 decimal 儲存 `gross_amount`。執行前必須先有訓練用資料庫 `curated` 與原始資料表 `raw.sales_csv`。在真實沙盒中請使用具備適當權限的 Athena workgroup 與測試身分。此命令會建立新的 catalog 資料表，並將衍生資料寫入 S3。

```sql
CREATE TABLE curated.sales_day_training
WITH (
  format = 'PARQUET',
  write_compression = 'SNAPPY'
) AS
SELECT order_id, store_id, gross_amount, sale_day
FROM raw.sales_csv
WHERE sale_day = '2026-12-22';
```

此範例未指定 `external_location`，以符合強制使用查詢結果位置的 workgroup。Athena 會根據已設定的查詢結果位置推導新資料表的位置。如果 workgroup 允許呼叫者指定 CTAS 目的地，請使用空的 prefix。Athena 不會覆寫既有且非空的 `external_location` 中的資料。失敗的操作可能會留下檔案，因此請檢查目的地，或使用專用資料表與乾淨路徑重試。輸出要與原始檔分開，且結果位置本身也必須符合團隊的存取與保留規則。

使用相同篩選條件比較筆數與 gross total。以已知輸入樣本測試，其中包含一筆金額為零的訂單與一筆已更正交易。比較時請精確驗證 decimal 值。CTAS 成功後，可改寫下列唯讀 SELECT 陳述式。

```sql
SELECT COUNT(*) AS order_count, SUM(gross_amount) AS gross_total
FROM raw.sales_csv WHERE sale_day = '2026-12-22';

SELECT COUNT(*) AS order_count, SUM(gross_amount) AS gross_total
FROM curated.sales_day_training;
```

記錄格式轉換前後等效查詢的 Athena 掃描 bytes 與執行時間。不能只拿原始資料的全年掃描，與策展資料的單日查詢相比，當作格式改善的唯一證據。先用相同資料篩選條件與投影欄位比較，再量測分割區排除帶來的額外效果。儀表板可以讀取預先彙總的銷售額，這會同時改變查詢工作量與報表新鮮度。請記錄彙總更新時間，以及處理截止時間後才抵達輸入資料時的處理方式。

假設訓練樣本中，門市 S-05 有兩筆交易，總額為 125.00，另有一筆更正為 0.00 的交易，以及門市 S-09 的一筆交易。兩家門市的總額可能看似正確，但仍有一筆交易被歸到錯誤門市。請依門市比較筆數與 decimal 總額、檢查一個已知 order ID，並檢視結構描述變更紀錄。如果來源少了一個檔案，請將差異和轉換錯誤分開記錄。如此分析人員便能以可重現的方式判斷是否發布報表，或等待缺少的資料。

## 在資料可讀取的位置套用存取控制

Lake Formation 可利用 Glue Data Catalog 中繼資料，為受支援的服務與存取路徑套用細緻權限。依需求註冊來源，並只授予所需資料表、欄位或資料篩選權限。若團隊正在轉換既有 IAM 設定，請檢查 hybrid access mode。原始 S3 位置與 Athena 查詢結果 bucket 的權限仍須另外檢查，否則使用者可能繞過受治理的查詢路徑，直接讀取檔案。

進行財務與行銷的驗證時，請使用實際團隊角色所對應的不同測試身分。財務身分可查詢其核對所需的交易資料。行銷身分可查詢策展總額，但若嘗試核准範圍以外的操作，應收到拒絕結果。確認被拒絕的原始查詢沒有產生該測試身分可存取的新輸出。請使用合成客戶資料，並將受保護欄位排除在訓練匯出之外。記錄測試身分在語意層可查詢的內容，以及可直接存取的 S3 prefix。

AWS Quick Sight 是 AWS Quick 的商業智慧功能。較早的教材使用 Amazon QuickSight 這個名稱。對儀表板設定 dataset 與檢視者權限，並驗證所選分享方式與資料配置支援的存取控制。檢查授權的財務檢視者與行銷檢視者各自看到哪些資料列，並確認儀表板來源遵守相同資料邊界。若使用匯入的 dataset，請將重新整理延遲與來源查詢效能分開量測。

在驗收紀錄中保留分析人員預期的讀取操作。例如，財務可確認一筆 order ID 並比對每日 gross total，行銷則比較各門市銷售筆數。將儀表板重新整理時間與 Athena 執行時間一併記錄，讓使用者能將數字連結到明確核准的資料快照。

:::exam-lens 依照資料湖中的工作選擇服務
使用 Glue 編目與轉換資料，使用 Athena 對支援的資料來源執行 SQL，分析工作符合需求時使用 Redshift。Lake Formation 可對支援的已編目資料路徑套用權限。完成資料湖變更前，要比較查詢成本與存取結果。
:::
