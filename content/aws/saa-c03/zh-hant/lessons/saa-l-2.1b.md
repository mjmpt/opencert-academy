---
id: saa-l-2.1b
exam: saa-c03
exam_version: "exam guide revision 1.1 (2026-10-29)"
objective_ids: [saa-2.1]
lang: zh-hant
title: "無伺服器架構: Lambda、Fargate、API Gateway 與 Step Functions"
summary: "將請求處理與非同步媒體處理分開，並在 Step Functions 工作流程中驗證重試行為。"
origin: ai-draft
sources:
  - url: https://docs.aws.amazon.com/lambda/latest/dg/gettingstarted-limits.html
    title: "Lambda quotas"
    checked: 2026-12-23
    expect: ["30 minutes", "90 minutes", "10,240 mb"]
  - url: https://docs.aws.amazon.com/lambda/latest/dg/lambda-concurrency.html
    title: "Understanding Lambda function scaling"
    checked: 2026-12-23
    expect: ["reserved concurrency", "provisioned concurrency"]
  - url: https://docs.aws.amazon.com/AmazonECS/latest/developerguide/AWS_Fargate.html
    title: "AWS Fargate for Amazon ECS"
    checked: 2026-12-23
    expect: ["fargate", "task"]
  - url: https://docs.aws.amazon.com/apigateway/latest/developerguide/http-api-vs-rest.html
    title: "Choose between REST APIs and HTTP APIs"
    checked: 2026-12-23
    expect: ["jwt", "api keys"]
  - url: https://docs.aws.amazon.com/step-functions/latest/dg/choosing-workflow-type.html
    title: "Choosing workflow type in Step Functions"
    checked: 2026-12-23
    expect: ["at-most-once", "at-least-once"]
  - url: https://docs.aws.amazon.com/step-functions/latest/dg/concepts-error-handling.html
    title: "Handling errors in Step Functions workflows"
    checked: 2026-12-23
    expect: ["maxdelayseconds", "backoffrate"]
  - url: https://docs.aws.amazon.com/step-functions/latest/dg/connect-lambda.html
    title: "Invoke an AWS Lambda function with Step Functions"
    checked: 2026-12-23
    expect: ["lambda:invoke", "payload"]
  - url: https://docs.aws.amazon.com/cli/latest/reference/stepfunctions/validate-state-machine-definition.html
    title: "AWS CLI reference: stepfunctions validate-state-machine-definition"
    checked: 2026-12-23
    expect: ["--definition", "diagnostics"]
review:
  expert: { by: "", date: "" }
  second: { by: "", date: "" }
status: draft
---

:::brief 上傳速度超過了工作程序的處理能力
一個小型媒體團隊接受照片上傳。一次活動後，後端在建立縮圖與掃描影像時發生逾時。團隊希望使用者看到持久化的上傳與待處理狀態，並在處理完成後查看結果。系統必須能處理重複請求並檢查失敗作業，而不需維護 Web 伺服器機群。
:::

## 決定瀏覽器何時可以離開

使用者請求上傳權限，使用傳回的預先簽署 URL 將物件傳送至 S3，接著向 API 查詢處理狀態。請使用穩定的上傳 ID 持久儲存狀態。服務可確認儲存完成，同時顯示處理仍待進行。工作程序可取用上傳通知或佇列作業，並使用該 ID 避免建立多筆公開記錄。在逾時後啟動另一項作業前，工作程序可檢查哪些步驟已記錄。

對於包含 JWT 授權方與 Lambda 整合的簡單狀態 API，請使用 Amazon API Gateway HTTP API。若需求包含搭配 API 金鑰的 API Gateway 使用量計畫、受管 API 快取或僅限 REST API 提供的功能，請選擇 REST API。API 金鑰用於在使用量計畫中識別用戶端，而授權方控制存取。若應用程式需要雙向連線以提供即時進度更新，請使用 WebSocket API。若不需要持續連線，輪詢狀態端點是另一種選擇。

規劃用戶端在何處得知背壓。API Gateway 可對傳入請求進行節流。收到 HTTP 429 的呼叫方可等待並有限重試。佇列提供獨立空間來保存已接受的工作，直到工作程序就緒。讓團隊能看見佇列等待時間與失敗指標。上傳 API 的成功回應無法證明佇列中的掃描已向前推進。

## 為突發與長時間執行工作設定邊界

| 工作 | AWS 選項 | 設計邊界 |
|---|---|---|
| 在數秒內調整縮圖大小 | Lambda | 依實測工作量選擇記憶體、逾時與並行度 |
| 轉碼可能耗時 100 分鐘的批次 | 搭配 ECS 的 Fargate 任務 | 規劃 CPU 與記憶體並觀察任務完成狀態 |
| 等待多個步驟並記錄失敗 | Step Functions | 選擇工作流程類型並定義任務重試與攔截行為 |
| 下游服務飽和時保存作業 | SQS | 追蹤積壓狀況並讓工作程序能安全重複執行 |

隨選 Lambda Event Function 叫用最長可執行 30 分鐘。Lambda Managed Instances 也支援同步叫用最長 30 分鐘，以及符合條件的非同步與事件來源對應叫用最長 90 分鐘。Amazon MQ 與 Amazon DocumentDB 事件來源對應是 90 分鐘限制的例外。對於隨選函式，設定的記憶體也決定 CPU 配置。請先在訓練環境中測試較大記憶體設定，並比較相同輸入集合的執行時間與運算成本後再選擇。暫存儲存空間可在處理期間保存中繼檔案。將最終記錄與衍生物件持久寫入儲存，以免執行環境替換時遺失應用程式狀態。

Lambda 保留並行度（reserved concurrency）既為函式保留一部分帳戶並行額度，也限制該函式可同時執行的數量。在量測出適當並行層級後，可用它保護資料庫或其他相依項目。佈建並行度（provisioned concurrency）會預先初始化環境以滿足可預測的啟動需求，並產生容量費用。若 API 需要快速回應照片狀態而縮圖工作會突發抵達，可將其拆分為具備不同並行設定的獨立函式。設定保留前請確認帳戶與區域配額。

Fargate 為 Amazon ECS 等服務中的容器提供運算。團隊提供映像與任務需求（例如 CPU 與記憶體），由 AWS 維運底層運算。連續執行 100 分鐘的轉碼作業可作為 ECS 任務執行，因為它超過了上述單一 Event Function 最長叫用時間。將應用程式日誌與作業狀態保存在容器之外。決定呼叫方如何得知 Fargate 任務已停止、中繼結果如何寫入，以及哪些失敗作業可重試。

## 調整廠商的有界重試範例

AWS Step Functions 指南包含 [搭配 MaxDelaySeconds 的 Retry 範例](https://docs.aws.amazon.com/step-functions/latest/dg/concepts-error-handling.html) 與 [最佳化 Lambda 叫用範例](https://docs.aws.amazon.com/step-functions/latest/dg/connect-lambda.html)。將這些模式組合成 JSONPath 範例工作流程。範例函式名稱與上傳工作流程僅為示範。部署前請授予真實工作流程呼叫其特定 Lambda 函式的權限，並核實函式回應合約。

```json
{
  "StartAt": "ScanImage",
  "States": {
    "ScanImage": {
      "Type": "Task",
      "Resource": "arn:aws:states:::lambda:invoke",
      "Parameters": {
        "FunctionName": "scan-image-training",
        "Payload.$": "$"
      },
      "Retry": [
        {
          "ErrorEquals": ["Lambda.TooManyRequestsException"],
          "IntervalSeconds": 2,
          "MaxAttempts": 3,
          "BackoffRate": 2,
          "MaxDelaySeconds": 5
        }
      ],
      "Catch": [
        {
          "ErrorEquals": ["States.ALL"],
          "ResultPath": "$.scanError",
          "Next": "ProcessingFailed"
        }
      ],
      "End": true
    },
    "ProcessingFailed": {
      "Type": "Fail",
      "Error": "ScanFailed"
    }
  }
}
```

如果 Lambda 每次都節流呼叫，重試前的等待時間依序為 2 秒、4 秒與 5 秒。重試預算為初始叫用後的額外 3 次嘗試。重試耗盡時，Catch 區塊會將錯誤輸出儲存到物件型輸入的 `scanError`，並將控制權轉移給 `ProcessingFailed`。成功的函式回應會結束此範例。在完整系統中，請將成功結果連接至決定如何處理掃描結果並設定狀態的步驟。永遠無法通過驗證的損毀影像與暫時節流不同。對永久性失敗增加重試只會消耗時間而無法復原作業。

若要在不建立狀態機的情況下檢查定義，請將 JSON 儲存為 `photo-scan.asl.json`，並使用 [文件化的驗證命令](https://docs.aws.amazon.com/cli/latest/reference/stepfunctions/validate-state-machine-definition.html)。請在沙盒中使用已設定的 AWS CLI v2 憑證與其區域。

```bash
aws stepfunctions validate-state-machine-definition --region eu-west-1 \
  --type STANDARD --definition file://photo-scan.asl.json \
  --severity WARNING
```

檢查結果與診斷訊息。`OK` 結果仍可能包含警告。語法驗證成功不會測試執行角色、真實函式或其回應。在隔離練習中測試成功結果與受控暫時失敗。確認同一上傳的重複事件不會發佈多筆記錄。在每個步驟沿用相同上傳 ID，讓重試能識別已完成的任何操作。

使用已知訓練物件並記錄 API 接受上傳的時間、第一個工作流程任務啟動的時間以及應用程式顯示最終狀態的時間。在失敗練習期間保留輸入上傳 ID、錯誤名稱與嘗試時序。這能讓維運人員區分緩慢積壓與工作流程啟動後的重試延遲。若維運人員重播作業，請重複使用其 ID 並確保能識別已完成的縮圖或中繼資料記錄。例如，縮圖可使用以輸入物件版本與所選尺寸為基礎的金鑰。確認在使用者上傳取代影像時，重試不會覆寫較新的輸出。

此範例在任務層級攔截可處理的錯誤。在將 `States.ALL` 當作一般備援前，請檢視文件化的錯誤比對規則。為未寫入最終應用程式狀態即終止的執行設定警示。

## 圍繞業務流程選擇工作流程類型

Step Functions Standard 提供持久執行歷程，支援最長一年的工作流程，並可等待審查等活動。Standard 工作流程執行具有 exactly-once 語意，而設定的重試可能會刻意再次叫用任務。請設計能識別重複工作的外部操作。Express 工作流程最長執行 5 分鐘。非同步 Express 提供 at-least-once 執行，同步 Express 提供 at-most-once 執行。切換工作流程類型前應另外檢查其重試、日誌與整合需求。請依最大執行時間、整合模式與重複執行的業務影響選擇工作流程類型。

:::exam-lens 將處理、編排與准入對應至各自需求
下游工作繼續執行時，請求可先傳回。Lambda 函式執行任務，Step Functions 協調步驟，佇列緩衝工作。無法符合 Lambda 時間限制的作業需要支援其持續時間的執行環境。當問題要求可靠重試時，請核實重複執行會對已寫入資料造成什麼影響。
:::
