---
id: clf-l-3.8
exam: clf-c02
exam_version: "exam guide revision 1.3 (2026-10-29), latest on the revisions page"
objective_ids: [clf-3.8]
lang: zh-hant
title: "其他考試範圍服務：訊息傳遞、商務應用、開發工具、終端使用者運算與 IoT"
summary: "了解用於解耦的 SQS、SNS 與 EventBridge，用於商務需求的 Amazon Connect 與 Amazon SES，開發人員用的 CodeBuild、CodePipeline 與 X-Ray，以及 WorkSpaces、Amplify 與 AWS IoT Core。"
origin: ai-draft
sources:
  - url: https://docs.aws.amazon.com/aws-certification/latest/cloud-practitioner-02/cloud-practitioner-02-domain3.html
    title: "CLF-C02 exam guide, Domain 3: Cloud Technology and Services"
    checked: 2026-12-24
    expect: ["amazon workspaces secure browser", "aws codebuild, aws codepipeline, and aws x-ray", "Amazon Simple Queue Service", "Amazon Simple Notification Service", "Amazon EventBridge"]
  - url: https://docs.aws.amazon.com/xray/latest/devguide/xray-sdk-daemon-timeline.html
    title: "X-Ray SDK and Daemon Support timeline (AWS documentation)"
    checked: 2026-12-24
    expect: ["Maintenance mode", "security issues only", "OpenTelemetry"]
  - url: https://docs.aws.amazon.com/AWSSimpleQueueService/latest/SQSDeveloperGuide/welcome.html
    title: "What is Amazon Simple Queue Service? (AWS documentation)"
    checked: 2026-12-24
    expect: ["queue"]
  - url: https://docs.aws.amazon.com/sns/latest/dg/welcome.html
    title: "What is Amazon SNS? (AWS documentation)"
    checked: 2026-12-24
    expect: ["publish"]
  - url: https://docs.aws.amazon.com/connect/latest/adminguide/what-is-amazon-connect.html
    title: "What is Amazon Connect? (AWS documentation)"
    checked: 2026-12-24
    expect: ["contact center"]
  - url: https://docs.aws.amazon.com/ses/latest/dg/Welcome.html
    title: "What is Amazon SES? (AWS documentation)"
    checked: 2026-12-24
    expect: ["email"]
  - url: https://docs.aws.amazon.com/workspaces/latest/adminguide/amazon-workspaces.html
    title: "What is WorkSpaces? (AWS documentation)"
    checked: 2026-12-24
    expect: ["virtual"]
  - url: https://docs.aws.amazon.com/amplify/latest/userguide/welcome.html
    title: "What is AWS Amplify Hosting? (AWS documentation)"
    checked: 2026-12-24
    expect: ["builds, hosts, and scales your web app"]
  - url: https://docs.aws.amazon.com/iot/latest/developerguide/what-is-aws-iot.html
    title: "What is AWS IoT? (AWS documentation)"
    checked: 2026-12-24
    expect: ["devices"]
  - url: https://docs.aws.amazon.com/AWSSimpleQueueService/latest/SQSDeveloperGuide/sqs-resources-required-process-messages.html
    title: "Resources required to process Amazon SQS messages (AWS documentation)"
    checked: 2026-12-24
    expect: ["ApproximateNumberOfMessagesVisible", "approximate"]
  - url: https://docs.aws.amazon.com/eventbridge/latest/userguide/eb-what-is.html
    title: "What is Amazon EventBridge? (AWS documentation)"
    checked: 2026-12-24
    expect: ["event bus", "events"]
  - url: https://docs.aws.amazon.com/AWSSimpleQueueService/latest/SQSDeveloperGuide/FIFO-queues-exactly-once-processing.html
    title: "Amazon SQS FIFO send deduplication (AWS documentation)"
    checked: 2026-12-24
    expect: ["5-minute deduplication interval"]
  - url: https://docs.aws.amazon.com/AWSSimpleQueueService/latest/SQSDeveloperGuide/sqs-visibility-timeout.html
    title: "Amazon SQS visibility timeout (AWS documentation)"
    checked: 2026-12-24
    expect: ["message becomes visible again"]
  - url: https://docs.aws.amazon.com/AWSSimpleQueueService/latest/APIReference/API_GetQueueAttributes.html
    title: "Amazon SQS GetQueueAttributes (AWS documentation)"
    checked: 2026-12-24
    expect: ["at least 1 minute after the producers stop sending messages"]
review:
  expert: { by: "", date: "" }
  second: { by: "", date: "" }
status: draft
---

:::brief 電商平台衝刺需求包
一家電子商務公司在同一次衝刺中提出了五項務實需求：將經常當機的結帳 API 與緩慢的倉庫後端解耦、以雲端客服中心取代老舊的辦公室交換機、寄送大量訂單確認電子郵件、免寄筆電即可讓海外約聘人員使用安全的虛擬 Windows 桌面，以及自動化 CI/CD 發布流程並追蹤緩慢的結帳呼叫。每一項需求都精準對應到特定的受管 AWS 服務。
:::

## 使用 SQS、SNS 與 EventBridge 解耦分散式應用程式

緊密耦合的 API 會一同故障：當倉庫後端變慢時，結帳前端就會逾時並遺失訂單。透過受管訊息緩衝層進行解耦，即可切斷這條故障連鎖：

```oca-walkthrough
{
  "id": "clf-l-3-8-decoupling-flow",
  "mode": "flow",
  "platform": "AWS Application Integration (SQS & SNS)",
  "title": "透過 Amazon SQS 解耦結帳訂單並使用 Amazon SNS 扇出出貨通知",
  "caption": "Amazon SQS 緩衝訂單訊息，使緩慢的倉庫絕不會拖垮結帳系統；Amazon SNS 則將單筆出貨事件同步推送給多個訂閱者。",
  "trademark": "Original OpenCert Academy architectural diagram based on AWS documentation. Amazon Web Services and AWS are trademarks of Amazon.com, Inc. or its affiliates. OpenCert Academy is not affiliated with or endorsed by Amazon Web Services.",
  "nodes": [
    { "id": "ord", "role": "生產者", "label": "結帳訂單 API" },
    { "id": "sqs", "role": "拉取式佇列", "label": "Amazon SQS" },
    { "id": "wh", "role": "消費者", "label": "倉庫背景工作程式" },
    { "id": "sns", "role": "發布／訂閱扇出", "label": "Amazon SNS 主題" },
    { "id": "sub", "role": "訂閱者", "label": "客戶 SES 與分析系統" }
  ],
  "edges": [
    { "from": "ord", "to": "sqs", "label": "send-message" },
    { "from": "sqs", "to": "wh", "label": "依自身步調輪詢" },
    { "from": "wh", "to": "sns", "label": "發布已出貨事件" },
    { "from": "sns", "to": "sub", "label": "推送扇出" }
  ],
  "steps": [
    {
      "label": "1. 非同步緩衝訂單（Amazon SQS）",
      "note": "結帳系統將每筆訂單放入 Amazon SQS 並確認收單。FIFO 佇列會在群組內維持訊息順序並於設定的區間內去除重複傳送。消費者仍應讓訂單處理具備冪等性。",
      "activeNodes": ["ord", "sqs"],
      "activeEdge": "ord->sqs",
      "states": { "sqs": "訂單已安全緩衝" },
      "badge": "即使倉庫停擺，訂單也會安全留在 SQS 中而不會拖垮結帳"
    },
    {
      "label": "2. 以可持續的速度拉取並處理（倉庫背景工作程式）",
      "note": "倉庫工作程式主動輪詢 SQS、依自身步調處理訂單，並刪除每筆完成的訊息。即使遇到限時搶購尖峰也不會遺漏任何訂單。",
      "activeNodes": ["sqs", "wh"],
      "activeEdge": "sqs->wh",
      "states": { "wh": "輪詢並刪除訊息" },
      "badge": "SQS = 拉取式佇列；SNS = 推送式發布／訂閱"
    },
    {
      "label": "3. 將出貨事件扇出給多個消費者（Amazon SNS）",
      "note": "出貨完成時，倉庫只需向 Amazon SNS 主題發布一次事件，SNS 便會同步推送給 Amazon SES 電子郵件流程與分析佇列，完全不必修改倉庫程式碼。",
      "activeNodes": ["wh", "sns", "sub"],
      "activeEdge": "sns->sub",
      "states": { "sns": "1 次發布 -> N 個目標" },
      "badge": "需要依規則跨 AWS 與 SaaS 路由結構化事件時，請選用 Amazon EventBridge"
    }
  ]
}
```

## CLF-C02 任務 3.8 完整服務配對參考表

| 類別 | AWS 服務 | 核心職責與考試關鍵字 |
|---|---|---|
| **訊息與整合** | **Amazon SQS** | 受管**佇列**（拉取式解耦；**Standard** 與 **FIFO** 佇列） |
| **訊息與整合** | **Amazon SNS** | **發布／訂閱**推送扇出至主題（SMS、電子郵件、HTTP、Lambda、SQS） |
| **訊息與整合** | **Amazon EventBridge** | 無伺服器**事件匯流排**，透過規則比對 AWS、自訂與 **SaaS 合作夥伴事件** |
| **商務應用** | **Amazon Connect** | 依用量計費的雲端**客服中心**（語音與聊天；可整合 Amazon Lex） |
| **商務應用** | **Amazon SES** | 大量交易型與行銷型**電子郵件**寄送與接收 |
| **開發 CI/CD 與追蹤** | **AWS CodeBuild** | 無伺服器建置與測試執行器（編譯程式碼並執行單元測試） |
| **開發 CI/CD 與追蹤** | **AWS CodePipeline** | 協調端對端發布階段（來源 -> 建置 -> 測試 -> 部署） |
| **開發 CI/CD 與追蹤** | **AWS CodeDeploy** | 自動化將應用程式部署至 EC2、地端、Lambda 與 ECS |
| **開發 CI/CD 與追蹤** | **AWS X-Ray** | 分散式**請求追蹤**，精準定位緩慢或失敗的微服務呼叫 |
| **終端使用者運算** | **Amazon WorkSpaces** | 受管的虛擬 Windows 或 Linux 桌面。資料傳輸取決於已設定的控制項與儲存位置。 |
| **終端使用者運算** | **Amazon WorkSpaces Secure Browser** | 受管的安全瀏覽器，可從未受管裝置存取內部網頁／SaaS 應用程式 |
| **網頁、行動與 IoT** | **AWS Amplify** | 用於建置全端網頁應用程式並託管其前端網站的工具 |
| **網頁、行動與 IoT** | **AWS AppSync** | 受管的無伺服器 **GraphQL** API |
| **網頁、行動與 IoT** | **AWS IoT Core** | 安全地將數百萬台 **IoT 裝置**連接至 AWS 服務 |

針對訂單 A-1042，結帳生產者可透過 SQS `SendMessage` 將小型工作項目排入佇列，由倉庫消費者另行處理。下方的唯讀佇列檢查能為維運人員提供積壓訊號，而不會實際傳送或接收訊息。

:::predict 檢查前先預測：開發人員需要追蹤**哪個微服務步驟**造成了 80% 的結帳延遲，同時需要透過模式比對規則，將外部 SaaS 供應商的付款失敗事件路由至 AWS Lambda 處理函式。請說出這兩項確切的 AWS 服務。
**1. AWS X-Ray**（用於診斷緩慢請求的分散式追蹤與服務地圖）。**2. Amazon EventBridge**（透過規則路由 AWS、自訂與 SaaS 合作夥伴事件的無伺服器事件匯流排）。
:::

:::warning 常見的整合與開發工具混淆
- **當慢速消費者需要緩衝的拉取式儲存時誤用 SNS**：SNS 會立即推送；**SQS** 則會安全保存訊息直到消費者主動拉取。
- **混淆 CodeBuild、CodePipeline 與 X-Ray**：**CodeBuild** 負責編譯與測試；**CodePipeline** 負責協調發布階段；**X-Ray** 負責追蹤即時分散式請求。
- **當約聘人員只需要內部網頁應用時誤選完整 WorkSpaces**：**Amazon WorkSpaces Secure Browser** 可提供受管瀏覽器，無須佈建完整桌面虛擬機器。
:::

:::exam-lens CLF-C02 Domain 3 (clf-3.8) 檢查重點
- 區分 **SQS**（拉取式佇列、Standard/FIFO）、**SNS**（發布／訂閱推送扇出）與 **EventBridge**（含 SaaS 事件的規則型事件匯流排）。
- 快速配對：**Connect**（雲端客服中心）、**SES**（電子郵件）、**CodeBuild**（編譯／測試）、**CodePipeline**（CI/CD 協調）、**CodeDeploy**（部署）、**X-Ray**（分散式追蹤）、**WorkSpaces / WorkSpaces Secure Browser**（虛擬桌面／安全瀏覽器）、**Amplify**（網頁託管）、**AppSync**（GraphQL）、**IoT Core**（連網裝置）。
:::

## 在不取走訊息的前提下讀取佇列健康狀態

結帳團隊發現倉庫更新延遲，想知道佇列是否正在堆積。維運人員可以直接檢查 SQS 佇列屬性而不呼叫 `ReceiveMessage`，如此就不會有訊息暫時變成不可見，也不會干擾任何消費者。下方的網址與數值皆為虛構訓練資料。

```bash
# 僅檢查概略數量，此指令不會接收或刪除訊息。
aws sqs get-queue-attributes \
  --region us-east-1 \
  --queue-url https://sqs.us-east-1.amazonaws.com/111122223333/orders-training \
  --attribute-names ApproximateNumberOfMessages ApproximateNumberOfMessagesNotVisible ApproximateNumberOfMessagesDelayed
```

```json
{
  "Attributes": {
    "ApproximateNumberOfMessages": "42",
    "ApproximateNumberOfMessagesNotVisible": "8",
    "ApproximateNumberOfMessagesDelayed": "3"
  }
}
```

FIFO 傳送去重複機制涵蓋五分鐘區間內符合條件的重複傳送。如果工作程式收到訂單卻未在可見性逾時（visibility timeout）到期前刪除訊息，它可能會再次收到同一筆訂單，因此請利用訂單 ID 讓業務操作維持冪等性。AWS 也指出，這些概略計數器在生產者停止傳送後，可能需要至少一分鐘才會達到一致。

可見計數表示可供擷取的訊息數量；不可見計數約略代表處理中的訊息；延遲計數則代表因佇列或訊息延遲而尚未可用的訊息。由於 SQS 屬分散式系統，這些數值明確屬於概略值，適合用來觀察積壓趨勢，並非精確的會計帳本，也不能證明只剩下恰好 42 筆不重複訂單。正向驗收是維運人員成功讀取屬性值，同時讓所有訊息繼續留在佇列中供消費者取用。錯誤作法是為了「看看佇列」而呼叫 `receive-message`：即使呼叫者沒有刪除訊息，該讀取仍會讓訊息在可見性逾時期間變得不可見，進而干擾正式工作程式，切勿將其當作檢查步驟。

若計數在重複觀察中持續居高不下，請檢查消費者健康狀態與處理速率，接著確認死信佇列（DLQ）設定與 redrive 原則是否符合服務設計。死信佇列為空並不代表每筆訂單都已完成，訊息仍可能處於可見、處理中或等待下游服務狀態。請留意佇列類型與交付語意：Standard 佇列優先考量高吞吐量，可能產生重複或亂序交付；FIFO 佇列支援訊息群組內的順序與去重複語意，但應用程式邏輯仍須具備冪等處理能力。切勿光憑佇列類型就承諾「恰好一次」的業務結果。

## 依據通訊模式選擇整合服務

| 需求 | 服務 | 範例證據與邊界 |
|---|---|---|
| 緩衝工作直到消費者能處理 | **Amazon SQS** | 生產者將訊息送至佇列；工作程式輪詢並處理。佇列可將生產者與消費者的時序解耦。 |
| 將單一通知推送給眾多訂閱者 | **Amazon SNS** | 發布者傳送至主題，SNS 扇出給所有訂閱端點。它不是用來保存工作積壓的持久拉取佇列。 |
| 依事件模式路由 AWS 服務與應用程式事件 | **Amazon EventBridge** | 事件匯流排比對事件屬性並將相符事件路由至目標。它不同於 FIFO 訂單佇列。 |
| 處理撥入與撥出的客服中心互動 | **Amazon Connect** | 受管的客服中心流程、客服人員與通訊管道。它不是電子郵件寄送基礎設施。 |
| 寄送應用程式電子郵件 | **Amazon SES** | 用於收發電子郵件的服務。正式寄送前必須先符合身分驗證與發信規範。 |
| 建置、託管與部署網頁或行動應用程式 | **AWS Amplify** | 受管前端與應用程式工具組。它不是通用的訊息代理程式。 |
| 自動化建置與發布步驟 | **AWS CodeBuild / AWS CodePipeline** | CodeBuild 執行建置與測試指令；CodePipeline 協調發布工作流程。 |
| 跨分散式應用程式追蹤請求 | **AWS X-Ray** | 追蹤服務接收並顯示追蹤紀錄。針對新專案的觀測埋點，請遵循 AWS 的 OpenTelemetry 建議，而非從舊版 X-Ray SDK 或 daemon 起步。 |
| 提供受管的虛擬桌面 | **Amazon WorkSpaces** | 向使用者交付雲端託管桌面。帳戶、身分、網路與生命週期管理依然適用。 |
| 連接並管理 IoT 裝置 | **AWS IoT Core** | 為 IoT 工作負載提供裝置連線與訊息傳遞。它不是客服中心或電子郵件工具。 |

在結帳路徑中，API 可以將訂單訊息放進 SQS 後立即回應，不必同步等待倉庫工作程式。工作程式會依自身速度處理佇列，並在有多個獨立訂閱者需要通知時將完成事件送往 SNS。當來自服務或應用程式的事件必須經過比對再路由至不同目標時，EventBridge 便非常有用。這些模式可以並存：單一業務事件可能會先經過路由，再扇出並排入各自消費者的佇列。選擇關鍵在於需求究竟是緩衝、扇出還是事件模式路由。

訂單路徑的驗收測試可使用虛構的訂單 ID，先確認生產者已收到成功確認，再檢查消費者的完成紀錄與下游結果。負向測試則模擬工作程式無法使用，確認訂單仍保留在佇列中，不會隨失敗請求而消失；第二個負向測試可發布一則不該符合 EventBridge 規則的事件，確認無關目標不會被觸發。這些都應在受控環境中執行，而非直接對正式環境帳戶發送指令。

:::predict 選擇對應的服務家族
某結帳服務需要為可能暫時離線的工作程式緩衝訂單、將訂單完成通知發布給三個獨立訂閱者，並依事件模式路由 AWS 服務事件。哪三項服務分別適合這三個需求？
使用 Amazon SQS 作為持久工作佇列供消費者輪詢、使用 Amazon SNS 進行主題式扇出，並使用 Amazon EventBridge 進行事件模式比對與路由。單一佇列不是扇出主題，EventBridge 也不是工作程式的有序交易佇列。
:::

:::warning 佇列屬性無法證明精確的交付狀態
SQS 佇列計數屬於概略值，適合用來當作趨勢維運訊號，並非已完成業務交易的權威筆數。切勿為了檢查積壓而消費訊息、切勿從空佇列就推斷所有交易皆已完成，也切勿以為佇列語意可以取代消費者的冪等性設計。
:::

:::exam-lens CLF-C02 目標 clf-3.8：辨識服務家族
SQS 緩衝工作、SNS 向多個訂閱者發布、EventBridge 比對並路由事件。Connect 支援客服中心；SES 支援電子郵件。CodeBuild 與 CodePipeline 支援建置與交付工作流程；X-Ray 協助追蹤應用程式請求。WorkSpaces 提供虛擬桌面、Amplify 支援應用程式開發與託管，AWS IoT Core 則連接 IoT 裝置。請依通訊或應用需求做選擇，並在不暴露正式訊息或資料的前提下驗證正向與負向結果。
:::

### 確認目前的 X-Ray 埋點路徑

AWS X-Ray 依然是 AWS 的追蹤服務，但較舊的 X-Ray SDK 與 daemon 已於 2026 年 2 月 25 日進入維護模式（maintenance mode）。AWS 目前的時程表指出，這些舊版元件僅接收安全性相關修補而不再提供新功能，且未列出終止日期。AWS 建議採用 OpenTelemetry 解決方案為應用程式埋點並將追蹤資料送往 X-Ray。請將這兩項事實分開來看：選擇 X-Ray 作為接收與顯示追蹤的服務，並不代表新應用程式應該從舊版 SDK 與 daemon 開始。新服務的變更工單應明確載明 OpenTelemetry 埋點路徑、追蹤目的地以及負責驗證服務地圖的人員。既有的舊版應用程式則應記錄其目前的套件與 daemon 相依性並規劃受支援的遷移，切勿將較舊的文件歷史退役公告誤認為當前已公布的終止日期。
