---
id: saa-l-2.1
exam: saa-c03
exam_version: "exam guide revision 1.1 (2026-10-29)"
objective_ids: [saa-2.1]
lang: zh-hant
title: "松耦合：SQS、SNS、EventBridge 和事件驅動設計"
summary: "使用佇列、主題和事件總線解除組件間的依賴，讓各組件獨立擴容、處理故障和更新。"
origin: ai-draft
sources:
  - url: https://docs.aws.amazon.com/AWSSimpleQueueService/latest/SQSDeveloperGuide/welcome.html
    title: "What is Amazon SQS?"
    checked: 2026-12-23
    expect: ["amazon sqs", "queue"]
  - url: https://docs.aws.amazon.com/AWSSimpleQueueService/latest/SQSDeveloperGuide/sqs-dead-letter-queues.html
    title: "Using dead-letter queues in Amazon SQS"
    checked: 2026-12-23
    expect: ["dead-letter queue"]
  - url: https://docs.aws.amazon.com/AWSSimpleQueueService/latest/SQSDeveloperGuide/sqs-fifo-queues.html
    title: "Amazon SQS FIFO queues"
    checked: 2026-12-23
    expect: ["first-in-first-out", "exactly-once"]
  - url: https://docs.aws.amazon.com/sns/latest/dg/welcome.html
    title: "What is Amazon SNS?"
    checked: 2026-12-23
    expect: ["amazon sns", "publish"]
  - url: https://docs.aws.amazon.com/eventbridge/latest/userguide/eb-what-is.html
    title: "What is Amazon EventBridge?"
    checked: 2026-12-23
    expect: ["eventbridge", "event bus"]
  - url: https://docs.aws.amazon.com/cli/latest/userguide/cli_sqs_code_examples.html
    title: "Amazon SQS examples using AWS CLI"
    checked: 2026-12-23
    expect: ["send-message", "receive-message", "delete-message"]
  - url: https://docs.aws.amazon.com/cli/latest/reference/sqs/delete-message.html
    title: "AWS CLI command reference: delete-message"
    checked: 2026-12-23
    expect: ["receipthandle", "most recent"]
  - url: https://docs.aws.amazon.com/AWSSimpleQueueService/latest/SQSDeveloperGuide/sqs-visibility-timeout.html
    title: "Amazon SQS visibility timeout"
    checked: 2026-12-23
    expect: ["visibility timeout", "delete"]
  - url: https://docs.aws.amazon.com/AWSSimpleQueueService/latest/SQSDeveloperGuide/FIFO-queues-exactly-once-processing.html
    title: "Exactly-once processing in Amazon SQS"
    checked: 2026-12-23
    expect: ["deduplication interval", "message deduplication id"]
  - url: https://docs.aws.amazon.com/sns/latest/dg/sns-message-filtering-scope.html
    title: "Amazon SNS subscription filter policy scope"
    checked: 2026-12-23
    expect: ["messageattributes", "messagebody"]
  - url: https://docs.aws.amazon.com/sns/latest/dg/subscribe-sqs-queue-to-sns-topic.html
    title: "Subscribing an Amazon SQS queue to an Amazon SNS topic"
    checked: 2026-12-23
    expect: ["sqs:sendmessage", "access policy"]
review:
  expert: { by: "", date: "" }
  second: { by: "", date: "" }
status: draft
---

:::brief 結賬故障：發票工作處理停滯
一家網路商店收到訂單後，要先生成發票併發送確認郵件，才向瀏覽器返回回應。促銷期間，發票服務的工作處理程序全部繁忙。顧客遇到逾時後再次下單，支付團隊發現部分訂單有兩次支付嘗試。變更工單要求，只要訂單已持久儲存，結賬頁面就能先返回確認，讓後台工作處理程序繼續處理積壓任務。確認信息需要明確訂單是待支付還是已付款。
:::

## 將訂單決策和後台工作分開

在請求路徑上完成訂單驗證並決定是否接單。接受訂單後，必須持久儲存訂單記錄。若支付授權在後台進行，頁面就顯示待支付。待支付成功後，發票和郵件流程可以各自啓動。確認頁面必須等到支付結果返回，才能向顧客顯示已付款。

寫入訂單和發佈事件是兩項操作。如果訂單寫入成功而發佈失敗，下游系統要等生產者重試才能看到訂單。一種做法是在同一交易中寫入訂單和 outbox 記錄。獨立的發佈程式將事件複製到訊息服務，再記錄發送結果。如果訊息已經發出，程式卻在記錄成功前重試，事件可能再次送達。使用穩定的訂單 ID 或事件 ID，便於消費者識別重復記錄。客服也可以直接從持久儲存的訂單記錄查詢狀態。

## 按消費者的需求選擇交接服務

| 需求 | 服務 | 驗證內容 |
|---|---|---|
| 保存發票工作，等待工作處理程序接手 | Amazon SQS | 工作處理程序成功處理訊息後明確刪除它 |
| 將同一事件分別交給賬單和通知系統 | Amazon SNS，由不同的 SQS 佇列訂閱 | 各團隊用自己的佇列接收副本，處理各自的重試積壓 |
| 根據事件字段向不同目標發送倉庫事件 | Amazon EventBridge | 只有匹配規則的事件才送到相應目標 |

如果發票作業無須按順序處理，而且處理程序可以用同一個訂單 ID 安全重試，就先考慮 SQS 標準佇列。兩個工作處理程序從同一個佇列取件時，會競爭同一批任務。如果配送系統和郵件系統各自需要一份事件，就給它們分別創建佇列，並訂閱同一個 SNS 主題。這樣郵件處理變慢時，積壓留在郵件佇列，配送仍可繼續。如果要按多個字段選擇去向，可使用 EventBridge。一條規則可以把某個應用的訂單事件送到審核目標，另一條規則處理倉庫事件。

SNS 訂閱篩選預設檢查訊息屬性。顯式把 `FilterPolicyScope` 設成 `MessageBody` 後，才會按訊息正文篩選。如果應用把 `total` 寫進 JSON 正文，可以改用正文篩選，或者把相同字段作為訊息屬性發佈。直接向 SQS 發送訊息，只能驗證佇列和消費者。要驗證訂閱鏈路，需向 SNS 發佈測試事件，確認佇列策略允許指定主題 ARN 調用 `sqs:SendMessage`。

## 跟蹤發票訊息的處理過程

AWS CLI 用戶指南的 [Amazon SQS 命令示例](https://docs.aws.amazon.com/cli/latest/userguide/cli_sqs_code_examples.html) 展示了發送、接收和刪除訊息。下面的演練用這三項操作模擬一條發票工作。資源名稱和輸出都是演示資料，查看演練無需 AWS 賬戶或安裝 CLI。

```oca-walkthrough
{
  "id": "saa-l-2-1-sqs-receipt",
  "mode": "flow",
  "platform": "Amazon SQS",
  "title": "發送、接收並確認發票工作",
  "caption": "按 AWS CLI v2 的 Amazon SQS 示例改編的操作流程。",
  "trademark": "Amazon SQS 和 AWS 是 Amazon.com, Inc. 或其關聯公司的商標。OpenCert Academy 與 AWS 無隸屬關係。",
  "nodes": [
    {
      "id": "send",
      "label": "發送",
      "sub": "send-message"
    },
    {
      "id": "receive",
      "label": "接收",
      "sub": "receive-message"
    },
    {
      "id": "commit",
      "label": "保存發票",
      "sub": "訂單 ORD-1042"
    },
    {
      "id": "delete",
      "label": "確認",
      "sub": "delete-message"
    }
  ],
  "steps": [
    {
      "label": "發送任務",
      "note": "生產者發送訂單 ID。SQS 分配 MessageId。",
      "activeNodes": [
        "send"
      ]
    },
    {
      "label": "讀取任務",
      "note": "回應包含正文、MessageId 和本次交付的接收控制代碼。可見性逾時開始計時。",
      "activeNodes": [
        "receive"
      ]
    },
    {
      "label": "保存發票記錄",
      "note": "工作處理程序按穩定的訂單 ID 保存發票。如果本次接收逾時，下一次交付可以查找已保存的發票。",
      "activeNodes": [
        "commit"
      ]
    },
    {
      "label": "刪除本次交付的訊息",
      "note": "發票持久儲存後，將最新的接收控制代碼傳給 delete-message。MessageId 用於識別訊息，確認時需要接收控制代碼。",
      "activeNodes": [
        "delete"
      ]
    }
  ]
}
```

若要在 AWS 沙盒復現操作，使用一個已經存在的標準佇列。將佇列的 URL 填入 `queue_url`，並確認 CLI 使用佇列所在的區域。調用方需要在該佇列上執行三項操作的權限。最後一個命令會刪除訊息，請使用一次性測試記錄。例子中的訂單號代表任務使用的業務識別碼。

```bash
queue_url='https://sqs.eu-west-1.amazonaws.com/111122223333/invoices-training'
aws sqs send-message --queue-url "$queue_url" --message-body 'ORD-1042'
aws sqs receive-message --queue-url "$queue_url" \
  --max-number-of-messages 1 --wait-time-seconds 10 --visibility-timeout 60
```

第一個命令返回 `MessageId`。第二個命令最多返回一條可用訊息，其中包含 `Body` 和 `ReceiptHandle`。其他工作處理程序可能更早取走任務，所以發送成功也可能收到空回應。若要只跟蹤一次交付，可在無其他消費者的佇列中重復練習。十秒等待時間用於接收請求，六十秒可見性逾時用於本次返回的訊息。將用戶端的 HTTP 回應逾時設置為長於輪詢等待時間。

發票保存成功後，從該次接收回應中複製 `ReceiptHandle` 來確認訊息。如果任務再次送達，使用新一次交付的控制代碼。該命令成功時沒有輸出。使用舊控制代碼的請求可能看起來執行成功，但訊息沒有實際刪除。

```bash
receipt_handle='<ReceiptHandle from the most recent receive response>'
aws sqs delete-message --queue-url "$queue_url" --receipt-handle "$receipt_handle"
```

## 處理重新遞送，從佇列邊界排查問題

假設工作處理程序在 10:00:00 接收訂單，10:00:16 保存發票，卻在發出刪除請求前異常結束。到 10:01:00 左右，訊息可見性逾時結束，另一個工作處理程序可以接到同一任務。它用穩定的訂單 ID 查找已完成的發票，然後確認自己收到的訊息。如果兩個工作處理程序同時嘗試寫入，資料庫的唯一鍵可以防止生成兩條發票記錄。發送發票郵件等其他操作也需要各自的重復處理機制。

FIFO 佇列按訊息組維持交付順序。例如，同一訂單的所有變更使用一個訊息組 ID，其他訂單使用不同的組 ID。FIFO 佇列會在五分鐘去重窗口內對重復發送進行去重。若消費者丟失接收控制代碼，或完成處理後未能刪除訊息，仍可能再次收到同一任務，因此發票保存操作依然需要支持安全重試。

如果團隊需要查看多次收到卻無法處理的作業，可以配置無效信件佇列。先創建無效信件佇列，然後為源佇列設置合適的接收次數上限。例如把 `maxReceiveCount` 設為五次，調查客戶識別碼無效的作業，修正後再重新處理。為暫時性故障留出恢復時間。對於標準佇列，無效信件佇列的保留時間應長於源佇列，因為訊息到期仍按最初進入佇列的時間計算。

出現故障時，將最早排隊任務的等待時間與業務時限比較，再檢查處理用時和錯誤。促銷期間持續積壓，可能需要增加工作處理程序。若只有一條無效記錄，通常要修正資料。長輪詢可以減少空接收請求。降低輪詢頻率無法解決工作處理程序在完成保存前反復逾時的問題。

:::predict 發票已保存，但工作處理程序在調用 `delete-message` 前異常結束。可見性逾時後會發生甚麼？
任務重新變得可接收。下一個工作處理程序用穩定的訂單 ID 找到已保存的發票，再用自己收到的接收控制代碼刪除訊息。
:::

:::exam-lens 確定需要調整的交接邊界
用佇列緩衝待處理的工作，用主題給獨立訂閱者分發副本，用事件總線按事件內容匹配目標。當選項聲稱只要修改可見性設置就能消除重復副作用時，要核對消費者如何實現冪等。若題目要求順序，先找出哪些訊息必須保持相對順序，再選擇訊息組。
:::
