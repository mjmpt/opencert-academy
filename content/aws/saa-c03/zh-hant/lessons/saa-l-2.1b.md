---
id: saa-l-2.1b
exam: saa-c03
lang: zh-hant
title: "無伺服器架構：Lambda、Fargate、API Gateway 與 Step Functions"
summary: "決定何時使用無伺服器運算，並使用 Lambda、API Gateway 與 Step Functions 設計 API 與工作流程。"
---

## 情境

一家新創公司正在建置相片分享後端。流量呈現尖峰分布：夜間幾乎沒有流量，但在寄發行銷電子郵件後會出現龐大的突發流量。四人團隊沒有專門的維運人員。上傳的相片必須經過調整大小、掃描與建立索引，而新使用者註冊流程包含多個可能失敗且必須重試的步驟。他們希望沒有伺服器需要修補、成本能隨實際用量計費，並擁有無需容量規劃即可自動擴展的設計。

## 核心知識

### 無伺服器的含義

無伺服器服務不需要您佈建或修補伺服器，會隨需求自動擴展，具備內建的高可用性，並依實際使用量而非閒置容量計費。AWS 上主要的無伺服器建置區塊包含 Lambda（運算）、Fargate（容器）、API Gateway（API）、Step Functions（工作流程）、DynamoDB、S3、SQS、SNS、EventBridge 與 Aurora Serverless。

### AWS Lambda

Lambda 會以函式形式回應事件並執行您的程式碼。主要特性如下：

- **觸發程序**：S3 事件、API Gateway、SQS、SNS、EventBridge、DynamoDB Streams、Kinesis 等。
- **組態設定**：記憶體可設定為 128 MB 至 10,240 MB。CPU 會依記憶體比例分配，因此受限於 CPU 的函式在配置更多記憶體後，通常執行速度更快，有時甚至更便宜。隨需 Lambda Event Functions 每次呼叫最多執行 30 分鐘。在 Lambda Managed Instances 上，符合條件的非同步呼叫和事件來源對應呼叫最多執行 90 分鐘。`/tmp` 目錄的暫時性儲存空間（ephemeral storage）最高可達 10,240 MB。
- **並行（Concurrency）**：每個同時發生的請求都需要一個執行環境。帳戶具有預設的區域並行配額（每個區域 1,000 個，可申請提高）。**保留並行（Reserved concurrency）**可保證並限制特定函式的配額份額。**佈建並行（Provisioned concurrency）**可預先維持初始化完成的環境，以消除冷啟動延遲。
- **冷啟動（Cold starts）**：新執行環境中的第一個請求需要支付初始化延遲。可透過縮減套件大小、選用較輕量的執行時期、使用佈建並行或在支援的執行時期啟用 SnapStart 來降低冷啟動影響。
- **叫用類型**：同步叫用（API Gateway 會等待回應）、非同步叫用（S3 與 SNS，具備重試與 DLQ 或失敗時目的地）、以及事件來源映射（Lambda 主動輪詢 SQS、Kinesis、DynamoDB Streams）。
- **VPC 存取**：函式可連接至私有子網路以存取 RDS 資料庫。請使用 RDS Proxy 以避免耗盡資料庫連線數。
- **層（Layers）與容器映像**用於封裝相依套件。Lambda 函式是無狀態的，因此狀態須存放於 DynamoDB、S3 或 ElastiCache 中。

Lambda 適合短時間、事件驅動且具突發性的工作。對於需要長時間連續執行的工作，請比較呼叫模式的時限與 Fargate 任務所需的執行時間。

### AWS Fargate

Fargate 是適用於 ECS 與 EKS 上容器的無伺服器運算引擎。您只需為每個任務（task）或 Pod 定義 CPU 與記憶體，AWS 便會代為執行，無需您管理 EC2 執行個體。它適合長時間執行的服務、超出 Lambda 限制的任務，以及已經使用容器的團隊。

### Amazon API Gateway

API Gateway 可在任何規模下建立、發佈並保護 API。

| 類型 | 用途 |
|---|---|
| REST API | 完整功能集：API 金鑰、使用方案、請求驗證、快取、WAF、資源政策、私有 API |
| HTTP API | 較低的成本與延遲、JWT 授權者（authorizers）、較精簡的功能 |
| WebSocket API | 雙向通訊、聊天室與即時儀表板 |

它可透過 VPC 連結（VPC links）與 Lambda、HTTP 後端、其他 AWS 服務及 VPC 資源整合。須掌握的功能包含：節流（預設帳戶層級限制，並可依階段與方法覆寫）、REST API 的回應**快取**、階段與金絲雀發佈（canary releases）、授權者（IAM、Cognito、Lambda），以及請求與回應轉換。當遭到節流時，API Gateway 會回傳 HTTP 429。

### AWS Step Functions

Step Functions 將工作流程協調為以 Amazon States Language 定義的**狀態機（state machines）**。狀態類型包含 Task、Choice、Parallel、Map、Wait、Pass、Succeed 與 Fail。內建的重試與擷取（retry and catch）、錯誤處理與視覺化執行歷程記錄，免除了撰寫自訂協調程式碼的需求。共有兩種工作流程類型：

| 類型 | 持續時間 | 典型用途 |
|---|---|---|
| Standard | 最長一年，僅一次（exactly-once）工作流程執行 | 長時間執行的商業程序、人工核准 |
| Express | 最長五分鐘，至少一次（at-least-once），極高速率 | 串流資料處理、物聯網（IoT）、大量事件處理 |

Step Functions 可直接與超過 200 項 AWS 服務整合，因此許多步驟無需撰寫 Lambda 程式碼。請使用它來取代彼此直接呼叫的 Lambda 函式串連，因為直接串連會產生耦合並隱藏失敗。

### 其他受管建置區塊

AWS Transfer Family 提供由 S3 或 EFS 支援的受管 SFTP、FTPS 與 FTP 端點，讓傳統合作夥伴整合無需維護伺服器。Amazon Cognito 處理使用者登入。AWS AppSync 提供受管的 GraphQL 服務。選擇**專用受管服務（purpose-built managed services）**可消除維運工作：使用 DynamoDB 而非自行管理的鍵值儲存，使用 SQS 而非自行維運訊息代理程式。

## 實務運作方式

相片處理管線：

1. 行動應用程式使用預先簽章 URL 將相片上傳至 S3。
2. S3 事件叫用 Lambda 函式來產生縮圖（經測試後將記憶體設為 1,024 MB）。
3. 執行 Step Functions Standard 工作流程：使用 Amazon Rekognition 掃描影像、透過 Choice 狀態依據結果分流、將中繼資料寫入 DynamoDB，並透過 SNS 通知使用者。每個 Task 皆配置具備指數退避的重試機制，以及將錯誤導向失敗處理程序的 Catch 區塊。
4. API Gateway（搭配來自 Cognito 的 JWT 授權者的 HTTP API）透過讀取 DynamoDB 的 Lambda 函式對外公開相片清單。
5. 在縮圖函式上設定 200 的保留並行，以保護資料庫與其他函式免受突發洪峰衝擊。

附帶重試機制的狀態機片段：

```json
{
  "StartAt": "ScanImage",
  "States": {
    "ScanImage": {
      "Type": "Task",
      "Resource": "arn:aws:states:::lambda:invoke",
      "Parameters": { "FunctionName": "scan-image", "Payload.$": "$" },
      "Retry": [{ "ErrorEquals": ["States.TaskFailed"], "IntervalSeconds": 2, "MaxAttempts": 3, "BackoffRate": 2 }],
      "Catch": [{ "ErrorEquals": ["States.ALL"], "Next": "NotifyFailure" }],
      "Next": "SaveMetadata"
    },
    "SaveMetadata": { "Type": "Succeed" },
    "NotifyFailure": { "Type": "Fail" }
  }
}
```

透過 CLI 設定記憶體與逾時時間：

```bash
aws lambda update-function-configuration --function-name thumbnailer --memory-size 1024 --timeout 60
```

## 常見誤區

- **將 Lambda 用於執行時間長達一小時的工作。** 分配長時間工作之前，請確認呼叫模式的時限。工作時間若超過該上限，可以考慮 Fargate 或 Batch。
- **任由 Lambda 擴展並壓垮資料庫。** 數千個並行連線可能會使 RDS 承受過大負荷。請使用 RDS Proxy 或保留並行。
- **將狀態儲存在函式內。** 執行環境會隨時被重複使用或捨棄。請使用 DynamoDB 或 S3。
- **透過直接呼叫串連函式。** 請改用 Step Functions 或佇列。
- **將 API 金鑰視為身分驗證。** 請使用授權者（authorizers）。
- **忽略對延遲敏感路徑上的冷啟動問題。** 請使用佈建並行或採用不同的運算模型。

## 考試重點

- 判斷何時適合無伺服器架構，以及何時容器或執行個體更為合適。
- 依據記憶體、逾時與並行來規劃 Lambda 規格，並了解其限制。
- 選擇合適的 API Gateway 類型與授權方式。
- 選擇 Step Functions 進行協調流程，並區分 Standard 與 Express 模式。
- 使用 Transfer Family 與其他受管服務，以取代自行維運的伺服器。

## 總結

- 無伺服器服務可自動擴展、無需修補且依實際用量計費。
- Lambda 執行短時間的事件驅動程式碼：隨需呼叫最長 30 分鐘、最高 10,240 MB 記憶體，並具備並行控制。
- Fargate 無需伺服器即可執行容器，且沒有短時間執行上限。
- API Gateway 發佈具備節流、快取與授權者功能的 REST、HTTP 與 WebSocket API。
- Step Functions 協調各個步驟並提供重試與錯誤處理。
- 使用專用的受管服務來減少維運工作。
