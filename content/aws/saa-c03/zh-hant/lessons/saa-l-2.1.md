---
id: saa-l-2.1
exam: saa-c03
lang: zh-hant
title: "鬆散耦合：SQS、SNS、EventBridge 與事件驅動設計"
summary: "使用佇列、主題與事件匯流排來解耦應用程式元件，使每個部分都能獨立擴展、失敗處理與變更。"
---

## 情境

一家線上商店在單一單體式（monolithic）Web 應用程式中處理訂單。當付款供應商回應緩慢時，結帳流程就會卡住。當行銷團隊舉辦促銷活動時，負責呈現網頁的同一批伺服器同時也要產生發票與寄送電子郵件，進而導致伺服器崩潰。修改發票程式碼就需要重新部署整個應用程式。您受託重新設計訂單流程，使單一緩慢或故障的元件不會拖垮其他元件，並讓每個部分能獨立擴展。

## 核心知識

### 緊密耦合及其弊端

當一個元件直接呼叫另一個元件並等待回應時，這兩個元件便處於**緊密耦合（tightly coupled）**狀態。如果被呼叫端變慢，呼叫端也會變慢。如果被呼叫端故障，呼叫端就會失敗。兩者必須一起擴展。**鬆散耦合（loose coupling）**在兩者之間放入一個中介層。傳送端交出訊息後便繼續處理其他事務。接收端則在有能力時進行處理。每一端都能獨立故障、擴展、部署與替換。鬆散耦合是 Well-Architected Framework 中可靠性與效能的核心原則。

### 佇列：Amazon SQS

Amazon SQS 是全受管的訊息佇列服務。生產者傳送訊息，消費者輪詢訊息、處理它們，然後予以刪除。佇列會跨多個可用區域持久儲存訊息。關鍵概念如下：

- **標準佇列（Standard queues）**提供近乎無限的輸送量、至少一次（at-least-once）傳遞以及盡力而為（best-effort）的順序。由於同一訊息可能抵達兩次，消費者必須具備冪等性（idempotent）。
- **FIFO 佇列**在訊息群組內保留順序並支援僅一次（exactly-once）處理（搭配重複資料刪除），但輸送量低於標準佇列。佇列名稱必須以 `.fifo` 結尾。
- **可見性逾時（Visibility timeout）**會在某個消費者處理訊息期間，對其他消費者隱藏該訊息。若消費者未在時限內刪除訊息，訊息將會重新出現。請將此逾時設為長於處理時間。
- **長輪詢（Long polling）**（`ReceiveMessageWaitTimeSeconds` 最長可達 20 秒）可減少空回應並降低成本。
- **無效字母佇列（DLQ）**會接收在達到設定的重試次數（`maxReceiveCount`）後仍處理失敗的訊息。請使用 DLQ 來隔離有毒訊息（poison messages）並針對失敗發出警示。
- **延遲佇列（Delay queues）**與訊息計時器可延後訊息的傳遞。保留期間可設定為 1 分鐘至 14 天。

佇列同時也是緩衝區。當生產者速度快於消費者時，訊息會累積且**佇列深度（queue depth）**指標會上升。Auto Scaling 群組可以依據每個執行個體分配到的訊息數量來擴展消費者。

### 主題：Amazon SNS

Amazon SNS 是發佈/訂閱（publish/subscribe）服務。發佈者將單一訊息傳送至**主題（topic）**，SNS 會將副本推送給每個訂閱者：SQS 佇列、Lambda 函式、HTTP 端點、電子郵件、簡訊與行動推播。這稱為**扇出（fan-out）**。常見的模式是將 SNS 連接至多個 SQS 佇列，讓每個下游系統擁有各自的持久緩衝區與重試行為。**訊息篩選（Message filtering）**讓訂閱者僅接收屬性符合其篩選政策的訊息。SNS FIFO 主題可為 FIFO 佇列維持順序並去除重複訊息。

### 事件：Amazon EventBridge

EventBridge 是無伺服器的事件匯流排（event bus）。事件來源包含 AWS 服務（例如 EC2 狀態變更或 GuardDuty 調查結果）、您自己的應用程式以及 SaaS 合作夥伴。**規則（Rules）**依據模式比對事件，並將其路由至目標（Lambda、SQS、Step Functions、API 目的地等）。EventBridge 亦提供用於排程或單次任務的 **Scheduler**，以及用於具備篩選與豐富化（enrichment）功能之點對點整合的 **Pipes**。當您需要依據事件內容進行複雜路由、整合眾多 AWS 服務事件、串接 SaaS 或管理結構描述（schemas）時，請選擇 EventBridge；當您需要將同一訊息高輸送量地扇出至多個端點時，請選擇 SNS。

### 比較各項服務

| 需求 | 服務 | 原因 |
|---|---|---|
| 緩衝工作負載，使消費者能獨立擴展與重試 | SQS | 提取（Pull）模型、持久儲存、待辦工作（backlog）指標 |
| 將單一訊息廣播給多個訂閱者 | SNS | 推送（Push）模型、扇出、篩選功能 |
| 依據內容路由事件、回應 AWS 或 SaaS 事件 | EventBridge | 規則、目標、結構描述登錄（schema registry） |
| 嚴格順序與重複資料刪除 | SQS FIFO 或 SNS FIFO | 訊息群組 ID |
| 具備重播功能與多讀取端的串流 | Kinesis Data Streams | 將於資料擷取課程中涵蓋 |

### 事件驅動架構

在事件驅動設計中，元件會發出描述已發生事項的事件（例如「OrderPlaced」），其他元件則對此做出反應。生產者不知道誰會消費該事件。無需修改生產者即可新增消費者。其取捨在於最終一致性、較難進行追蹤（請使用 X-Ray 與關聯 ID），以及處理程序必須具備冪等性。

## 實務運作方式

重構該線上商店：

1. Web 層驗證訂單、將其寫入 DynamoDB 並發佈 `OrderPlaced` 事件至 SNS 主題，接著回傳確認頁面。
2. 該主題扇出至三個 SQS 佇列：`payments`、`invoices` 與 `emails`。每個佇列皆配置一個 `maxReceiveCount` 為 5 的 DLQ。
3. 由 EC2 執行個體（或 Lambda 函式）組成的消費者群組各自讀取對應的佇列。發票處理工作程式會根據每個執行個體的待辦訊息數量進行擴展。發票處理變慢不再拖累結帳。
4. CloudWatch 警示會監控每個佇列的 `ApproximateAgeOfOldestMessage` 以及 DLQ 深度。
5. EventBridge 將來自倉儲系統的 `OrderShipped` 事件路由至電子郵件佇列與分析用的 Lambda 函式。

透過 CLI 建立附帶 DLQ 的佇列：

```bash
aws sqs create-queue --queue-name invoices-dlq
aws sqs create-queue --queue-name invoices \
  --attributes '{"VisibilityTimeout":"120","ReceiveMessageWaitTimeSeconds":"20","RedrivePolicy":"{\"deadLetterTargetArn\":\"arn:aws:sqs:eu-west-1:111122223333:invoices-dlq\",\"maxReceiveCount\":\"5\"}"}'
```

將佇列訂閱至主題並針對訂單金額設定篩選條件：

```bash
aws sns subscribe --topic-arn arn:aws:sns:eu-west-1:111122223333:orders \
  --protocol sqs --notification-endpoint arn:aws:sqs:eu-west-1:111122223333:invoices \
  --attributes '{"FilterPolicy":"{\"total\":[{\"numeric\":[\">=\",100]}]}"}'
```

該佇列還需要設定佇列政策（queue policy），以允許該主題將訊息傳送至佇列。

## 常見誤區

- **可見性逾時短於處理時間。** 訊息會重新出現並被處理兩次。無論如何，請讓處理程序具備冪等性。
- **在需要順序保證時使用 SQS 標準佇列。** 請改用搭配訊息群組 ID 的 FIFO 佇列，並接受較低的輸送量。
- **未設定無效字母佇列（DLQ）。** 單一有毒訊息會陷入無限迴圈並掩蓋真正的問題。
- **到處使用短輪詢。** 這會回傳大量空回應並增加成本。請使用長輪詢。
- **抱持「僅此一次」的心態同步呼叫下游服務。** 只要出現一個同步呼叫，緊密耦合就會再次出現。
- **忘記為 SNS 設定佇列政策。** 訂閱雖然存在，但訊息傳遞會悄悄失敗。

## 考試重點

- 根據需求識別解耦服務：緩衝（SQS）、扇出（SNS）、事件路由（EventBridge）。
- 正確選擇標準或 FIFO 佇列，並設定可見性逾時、DLQ 與長輪詢。
- 結合 SNS 與 SQS 實現具備獨立重試機制的扇出架構。
- 使用佇列深度來擴展消費者，而非僅依賴 CPU 使用率。
- 說明事件驅動架構的優點以及冪等性的必要性。

## 總結

- 鬆散耦合讓元件能獨立故障、擴展與部署。
- SQS 緩衝工作負載（提取模式）。SNS 扇出訊息（推送模式）。EventBridge 依據內容路由事件。
- 標準佇列採至少一次傳遞且不保證順序。FIFO 佇列保證順序並去除重複。
- 無效字母佇列與警示能讓失敗狀況變得可見。
- 佇列深度驅動消費者的擴展作業。
- 事件驅動系統需要具備冪等性的處理程序與良好的追蹤機制。
