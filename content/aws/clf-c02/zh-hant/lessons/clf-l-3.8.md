---
id: clf-l-3.8
exam: clf-c02
lang: zh-hant
title: "其他範圍內服務：訊息傳遞、商業應用程式、開發人員工具、終端使用者運算與 IoT"
summary: "SQS、SNS 與 EventBridge 用於解耦，Amazon Connect 與 Amazon SES 支援商業需求，CodeBuild、CodePipeline 與 X-Ray 服務開發人員，WorkSpaces、Amplify 與 AWS IoT Core。"
---

## 情境

一家電商公司的訂單服務，每當倉儲系統變慢就會當機，因為每筆訂單都要等倉儲系統回覆，才會向客戶確認。客服團隊希望改用雲端客服中心，取代舊的電話系統。行銷團隊需要大量寄送訂單確認電子郵件。另一個國家的外包人員需要一台裝有公司工具的 Windows 桌面，而公司不想寄送筆記型電腦給他們。開發人員希望自動化建置，也希望能看出結帳流程中哪個部分比較慢。平台團隊在同一次衝刺規劃會議中，收到這五項需求。

## 核心知識

### 應用程式整合

解耦的意思是，元件之間透過緩衝區或訊息代理程式溝通，而不是彼此直接呼叫。如果其中一個部分變慢或失敗，其他部分仍能繼續運作。

| 服務 | 模式 | 運作方式 | 範例 |
|---|---|---|---|
| **Amazon SQS** | **佇列** | 生產者將訊息送入佇列；消費者準備好時拉取訊息，處理完成後刪除 | 訂單在佇列中等待，直到倉儲系統接手 |
| **Amazon SNS** | **發布與訂閱** | 發布者將一則訊息送到主題；SNS 會把副本推送給每個訂閱者（電子郵件、SMS、HTTP、SQS、Lambda） | 「訂單已出貨」同時送給客戶與分析系統 |
| **Amazon EventBridge** | **事件匯流排** | 來自 AWS 服務、您的應用程式與 SaaS 合作夥伴的事件，會依規則比對，並路由到目標 | 付款失敗時，啟動 Lambda 函式 |

SQS 提供吞吐量非常高的**標準佇列**，以及會保留順序並確保每則訊息只處理一次的 **FIFO 佇列**。佇列會依您設定的保留期間保存訊息，因此處理較慢的消費者之後可以追上進度，不會遺失工作。

### 商業應用程式

- **Amazon Connect** 是用於語音與聊天的雲端客服中心。您只需為實際使用量付費，不需要電話硬體。它可以搭配 Amazon Lex 機器人提供自助服務。
- **Amazon Simple Email Service（Amazon SES）** 可大量寄送交易性與行銷電子郵件，也可以接收電子郵件。

### 開發人員工具

| 服務 | 角色 |
|---|---|
| **AWS CodeBuild** | 編譯原始碼、執行測試並產生建置成品，無需管理建置伺服器 |
| **AWS CodePipeline** | 自動化從原始碼、建置、測試到部署的發布流程 |
| **AWS CodeDeploy** | 自動化部署到 EC2、地端伺服器、Lambda 與 ECS |
| **AWS X-Ray** | 追蹤分散式應用程式中的請求，找出變慢或失敗的元件 |

### 終端使用者運算

- **Amazon WorkSpaces** 提供 Windows 或 Linux 的虛擬桌面，使用者幾乎可以從任何裝置連線。資料保存在 AWS 中，而不是保存在裝置上。
- WorkSpaces 系列還包括應用程式串流，可將單一桌面應用程式串流到瀏覽器，以及 **Amazon WorkSpaces Secure Browser**。後者是一種受管理的瀏覽器，可讓您從非受管裝置存取內部網站與 SaaS 應用程式。

### 前端、行動與 IoT

- **AWS Amplify** 用於建置、代管並擴展網頁應用程式，並已串接託管 Postgres 資料庫與使用者登入功能，連到 AWS 服務。
- **AWS AppSync** 為應用程式提供受管理的 GraphQL API。
- **AWS IoT Core** 將裝置連接到雲端，讓裝置安全地收發訊息，並將其資料路由到其他 AWS 服務。

### 客戶賦能

任務陳述也列出了客戶賦能，也就是 AWS Support。這部分在支援課程中說明。

### 為什麼解耦對可靠性很重要

在緊密耦合的設計中，每個呼叫都要等待下一個元件回應。倉儲系統變慢，訂單服務就會跟著變慢；倉儲系統當機，訂單服務也會當機。佇列可以切斷這條連鎖。訂單服務只需要佇列接受訊息即可，而 SQS 是一項受管理且高可用的服務，因此即使倉儲系統中斷，訂單服務仍能繼續運作。這是 Well-Architected Framework 中「解耦元件」的設計原則，只是改用受管理服務，而不是自行撰寫程式碼來實現。

### 開發人員工具如何搭配運作

典型的發布流程始於開發人員合併程式碼。CodePipeline 會偵測來源儲存庫的變更並啟動管線。CodeBuild 編譯程式碼並執行單元測試。測試通過後，CodeDeploy 或其他部署動作會推出新版本，通常會先推到測試階段，經核准後再推到正式環境。接著，X-Ray 會顯示新版本在真實流量下的行為。每個工具各自負責一項工作，合在一起則取代了人工發布清單。

## 實務運作方式

平台團隊回應這五項需求。

```text
需求                           服務                      備註
訂單服務當機                   Amazon SQS 佇列           訂單服務負責送出，倉儲端負責輪詢
訂單通知                       Amazon SNS 主題           客戶電子郵件加上分析佇列
雲端客服中心                   Amazon Connect            Lex 機器人處理「我的訂單在哪裡」
訂單確認電子郵件               Amazon SES                已驗證的寄件網域
承包商桌面                     Amazon WorkSpaces         Windows 套件，公司工具映像檔
建置與結帳緩慢                 CodePipeline、CodeBuild、 每次合併都觸發管線；
                               AWS X-Ray                 追蹤結帳請求
```

### 解耦訂單服務

以前，訂單服務會呼叫倉儲 API 並等待結果。現在，它會把訊息寫入佇列，並立即向客戶確認訂單。

```text
aws sqs send-message --queue-url https://sqs.eu-west-1.amazonaws.com/111122223333/orders --message-body '{"order":"A-1042","items":3}'
```

倉儲工作程序會輪詢佇列，處理每筆訂單，然後刪除訊息：

```text
aws sqs receive-message --queue-url https://sqs.eu-west-1.amazonaws.com/111122223333/orders --wait-time-seconds 20
```

如果倉儲系統變慢，訊息會在佇列中等待。訂單服務不再當機，也不會遺失任何訂單。

### 使用 SNS 進行扇出

訂單出貨時，倉儲系統會向 SNS 主題發布一則訊息。該主題有兩個訂閱者：一個是客戶的電子郵件端點，另一個是供分析使用的 SQS 佇列。一次發布，兩次投遞。之後如果要新增第三個訂閱者，倉儲系統的程式碼不需要修改。

### 找出結帳中較慢的步驟

開發人員為結帳 API 及其 Lambda 函式開啟 X-Ray 追蹤。X-Ray 服務地圖顯示，結帳時間的 80% 都花在等待稅額計算呼叫，團隊因此決定將該結果快取。

## 常見誤區

- **當消費者必須依自己的速度處理每一則訊息時，卻使用 SNS。** SNS 會推送訊息；SQS 則會保存訊息，直到消費者拉取。
- **想把一則訊息送給多個接收者，卻使用 SQS。** 應改用 SNS 扇出，將訊息送到多個佇列或端點。
- **把 EventBridge 與 SQS 混為一談。** EventBridge 依規則把事件路由到目標；SQS 則為消費者緩衝訊息。
- **使用者只需要一個應用程式或一個瀏覽器，卻選擇 WorkSpaces。** 應用程式串流或 WorkSpaces Secure Browser 可能更合適。
- **以為 X-Ray 會建置程式碼。** X-Ray 追蹤請求；CodeBuild 負責建置，CodePipeline 負責協調發布。

## 考試重點

- 依解耦、扇出或事件路由需求，選擇 SQS、SNS 或 EventBridge。
- 認出 Amazon Connect 是用於客服中心的服務，Amazon SES 是用於電子郵件的服務。
- 將 CodeBuild、CodePipeline、CodeDeploy 與 X-Ray 對應到各自的角色。
- 辨識 WorkSpaces 與 WorkSpaces Secure Browser 屬於終端使用者運算。
- 了解 AWS Amplify 適用於代管與擴展網頁應用程式（含託管資料庫與登入），AWS IoT Core 用於連接裝置。

## 總結

- SQS 將訊息排入佇列，讓元件依自己的速度運作；SNS 會把一則訊息推送給多個訂閱者。
- EventBridge 依規則，路由來自 AWS、您的應用程式與 SaaS 合作夥伴的事件。
- Amazon Connect 是雲端客服中心；Amazon SES 用於大量寄送電子郵件。
- CodeBuild 負責建置，CodePipeline 自動化發布，X-Ray 追蹤請求。
- WorkSpaces 提供虛擬桌面；Amplify 用於建置並代管網頁應用程式；IoT Core 用於連接裝置。
