---
id: saa-l-3.5
exam: saa-c03
exam_version: "exam guide revision 1.1 (2026-10-29)"
objective_ids: [saa-3.5]
lang: zh-hant
title: "資料擷取與串流：Kinesis、Firehose、MSK 與擷取模式"
summary: "選擇擷取模式，以記錄速率與資料量估算串流容量，並處理產生者批次中部分成功的結果。"
origin: ai-draft
sources:
  - url: https://docs.aws.amazon.com/streams/latest/dev/introduction.html
    title: "What is Amazon Kinesis Data Streams?"
    checked: 2026-12-23
    expect: ["data streams", "shard"]
  - url: https://docs.aws.amazon.com/streams/latest/dev/service-sizes-and-limits.html
    title: "Amazon Kinesis Data Streams quotas and limits"
    checked: 2026-12-23
    expect: ["1,000 records/sec", "10 mib"]
  - url: https://docs.aws.amazon.com/streams/latest/dev/developing-producers-with-sdk.html
    title: "Develop Kinesis Data Streams producers"
    checked: 2026-12-23
    expect: ["failedrecordcount", "partition key"]
  - url: https://docs.aws.amazon.com/cli/latest/reference/kinesis/put-records.html
    title: "AWS CLI reference: kinesis put-records"
    checked: 2026-12-23
    expect: ["raw-in-base64-out", "partitionkey"]
  - url: https://docs.aws.amazon.com/firehose/latest/dev/what-is-this-service.html
    title: "What is Amazon Data Firehose?"
    checked: 2026-12-23
    expect: ["apache iceberg", "deliver"]
  - url: https://docs.aws.amazon.com/msk/latest/developerguide/what-is-msk.html
    title: "What is Amazon MSK?"
    checked: 2026-12-23
    expect: ["apache kafka", "msk serverless"]
review:
  expert: { by: "", date: "" }
  second: { by: "", date: "" }
status: draft
---

:::brief 每分鐘開始時大量電表讀數壓垮資料庫
兩百萬台電表每分鐘傳送讀數。公司需要在數秒內發出警示，並保留耐久副本供日後分析。目前每次請求都會連線到關聯式資料庫。大量裝置同時回報時，工作程序會變慢。工單要求讓警示與封存由不同取用者獨立處理、能重播遺漏工作，並同時滿足記錄數與資料量的容量需求。
:::

## 選擇誰讀取事件，以及資料必須何時送達

批次工作負載可以接受每日匯出，再處理完整檔案。串流工作負載則需要在事件抵達時就採取動作。請為警示期限與封存目的地分別設定目標。警示可能必須在數秒內檢查每筆讀數。若分析人員可以等候緩衝，S3 傳遞工作則可將多筆事件合併成較大的物件。儲存裝置 ID、事件 ID 與裝置記錄的時間，讓取用者可以辨識重複事件並判斷遲到資料。

| 需求 | 服務或模式 | 驗證內容 |
|---|---|---|
| 多個取用者需要各自重播與檢查點 | Kinesis Data Streams 或 Amazon MSK | 每個取用者都能在設定的保留期間內恢復處理 |
| 現有產生者與取用者使用 Kafka API | Amazon MSK | 訊息鍵、topic 與 partition 計畫、consumer group 行為及客戶端相容性 |
| 將緩衝後的串流資料傳遞到 S3 | Amazon Data Firehose | 傳遞時間、格式轉換結果與失敗傳遞記錄 |
| 將讀數與門檻比對並計算滾動視窗 | Managed Service for Apache Flink 等串流處理取用者 | 遲到與重複讀數的輸出，以及視窗遲到規則 |
| 將每項工作交給多個工作程序中的其中一個 | Amazon SQS | 確認處理方式與重複安全性 |

Kinesis Data Streams 會保留資料，讓獨立取用者在保留期限內讀取。請確認取用者是否共用讀取輸送量，或改用具有獨立輸送量與成本的 enhanced fan-out。Amazon MSK 為既有應用程式保留 Kafka 通訊協定與生態系。Consumer group offset 是其重播模型的一部分。Amazon Data Firehose 提供受管傳遞，可送到支援的目的地，也能轉換或改變支援的資料格式。若應用程式取用者需要獨立重播，請保留串流或其他權威來源。Firehose 的傳遞緩衝時間與直接從串流讀取的低延遲取用者不同。

## 同時估算兩種輸送量限制並驗證分布

每分鐘兩百萬筆記錄，若平均分布，約為每秒 33,333 筆。每筆 500 bytes 時，約為每秒 1,670 萬 bytes。佈建模式下，每個 shard 寫入上限為每秒 1,000 筆記錄或每秒 1 MB。僅記錄數限制就至少需要 34 個 shard；若只按十進位單位的位元組速率計算，約 17 個 shard 即可。這只是下限，尚未計入尖峰、重試或 partition key 不均。若每分鐘開始時的記錄速率是平均值的兩倍，且資料量也同比增加，僅記錄數就需要估算 67 個 shard。

以裝置識別碼作為 partition key，可以提供許多不同的鍵值。請檢查實際流量分布。單一裝置若異常頻繁地傳送資料，仍可能對其所在 shard 造成不成比例的負載。對需要一起處理的事件使用相同識別碼，並保留事件時間戳記或每台裝置的序號，讓取用者能辨識亂序抵達。AWS 文件指出，單筆 Kinesis data payload 上限為 10 MiB，並將大型記錄支援描述為突發容量。應依實際持續寫入限制與記錄大小分布，決定如何傳送較大的樣本。On-demand capacity 會改變容量管理方式，但仍須考量配額、hot key 與預期流量成長。

量測容量時，記錄平均速率與最大短暫尖峰。平均每秒收集 33,333 筆讀數的服務，仍可能在裝置時鐘同步時收到遠高於平均值的一批資料。若裝置群可接受，錯開傳送時間並比較新的尖峰。為正在追趕積壓資料的取用者保留容量。分開記錄寫入節流與最舊未處理讀數的時間，避免只增加寫入容量，卻掩蓋警示應用程式處理緩慢的問題。

## 使用訓練記錄執行供應商的批次範例

[AWS CLI Kinesis PutRecords 範例](https://docs.aws.amazon.com/cli/latest/reference/kinesis/put-records.html#examples) 會在一次呼叫中傳送具有不同 partition key 的記錄。此改寫會使用學員已在沙盒建立的串流與兩筆可丟棄的電表事件。請替換示意串流名稱與 Region。原始輸入設定可讓 JSON 容器以字串承載每筆記錄，CLI 再將它作為二進位資料傳送。

```bash
aws kinesis put-records --region eu-west-1 --stream-name meter-training \
  --cli-binary-format raw-in-base64-out \
  --records '[{"Data":"{\"eventId\":\"E-001\",\"kwh\":1.82}","PartitionKey":"meter-4417"},{"Data":"{\"eventId\":\"E-002\",\"kwh\":2.04}","PartitionKey":"meter-7025"}]'
```

[AWS 產生者指南](https://docs.aws.amazon.com/streams/latest/dev/developing-producers-with-sdk.html) 展示成功與失敗記錄混合的批次。以下模擬輸出使用相同回應格式。第一筆成功，第二筆回傳 shard 輸送量錯誤。回應順序讓客戶端能將每個結果對應回原始輸入。

```json
{
  "FailedRecordCount": 1,
  "Records": [
    {"SequenceNumber": "21269319989900637946712965403778482371", "ShardId": "shardId-000000000001"},
    {"ErrorCode": "ProvisionedThroughputExceededException", "ErrorMessage": "Write capacity exceeded"}
  ]
}
```

經過適當的退避時間後，只重試失敗的項目，並保留其 event ID。重試整批可能會再次送達先前已接受的記錄。如果客戶端遺失整個回應，結果可能不確定，因此取用者應依 event ID 執行可安全重複的處理。後來成功的記錄可能會先於較早記錄的重試抵達串流。對無法容忍這種亂序的需求，請採用合適的排序設計。

```oca-lab
{
  "id": "saa-l-3-5-batch-retry",
  "type": "branch",
  "title": "處理只部分成功的 Kinesis 批次",
  "prompt": "AWS CLI 範例回傳一個 sequence number 和一筆輸送量錯誤。判斷下一步要傳送什麼，以及取用者應如何處理重複項目。",
  "trademark": "Amazon Kinesis and AWS are trademarks of Amazon.com, Inc. or its affiliates. OpenCert Academy is not affiliated with AWS.",
  "start": "response",
  "nodes": {
    "response": {
      "prompt": "E-001 已成功，E-002 則收到輸送量錯誤。接下來要傳送什麼？",
      "choices": [
        {"label":"等待退避後，以相同 event ID 重試 E-002","verdict":"best","explain":"回應指出失敗的項目。每次嘗試都要保留相同 event ID。","next":"duplicate"},
        {"label":"立刻重新傳送兩筆事件","verdict":"avoid","explain":"已接受的事件可能再次送達，立即重試也會增加負載。","next":"response"}
      ]
    },
    "duplicate": {
      "prompt": "發生網路中斷後，取用者收到兩次 E-002。應如何套用它的效果？",
      "choices": [
        {"label":"使用持久化處理記錄檢查 E-002","verdict":"best","explain":"固定的 event ID 可讓取用者在寫入另一個結果前辨識重複傳遞。"},
        {"label":"將第二次傳遞視為另一筆裝置讀數","verdict":"avoid","explain":"重複傳遞可能是原事件的重試。套用前先檢查 event ID。","next":"duplicate"}
      ]
    }
  }
}
```

## 尖峰期間觀察兩條取用者路徑

記錄產生者遭節流的記錄、每個警示取用者讀取資料時的延遲，以及仍待封存的最舊資料時間。產生者操作成功不代表兩個目的地都已處理該記錄。透過管線傳送一段具有已知 ID 的測試資料。比對預期超出範圍的讀數警示，並確認封存目的地中的預期 ID 數量。從已儲存的取用者位置重跑一部分資料，同時避免重複警示。加入一筆晚於預期事件時間視窗的讀數，確認應用程式依約定政策處理。

限制權限，只允許預期的產生者與取用者操作。如果目的地可能在上游成功後拒絕記錄，請加入持久化事件狀態或下游核對。設定保留與復原目標，確保團隊能在可用重播期間內追上積壓。分別記錄發出警示時間、封存物件時間與重播結果。

使用包含範圍內讀數、超出警示門檻讀數與重複事件的訓練資料集。如果門檻測試只產生一個警示，而封存中有兩個不同 event ID，請確認這些 ID 對應到預期讀數。再加入一筆刻意延遲的輸入重測。記錄它會更新先前計算的視窗，還是進入獨立的遲到記錄流程。

:::exam-lens 分別檢查重播、傳遞與容量
取用者需要檢查點與重播時，使用可保留資料的串流。若要自動化傳遞至支援的目的地，使用 Firehose。佈建串流時，同時依每秒記錄數與每秒 bytes 估算容量，再檢查分布偏斜與尖峰速率。批次寫入時逐筆檢視結果。
:::
