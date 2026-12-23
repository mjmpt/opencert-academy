---
id: saa-l-2.1c
exam: saa-c03
exam_version: "exam guide revision 1.1 (2026-10-29)"
objective_ids: [saa-2.1]
lang: zh-hant
title: "AWS 上的容器: ECS、EKS、Fargate、ECR 與應用程式容器化移轉"
summary: "選擇合適的 AWS 容器平台，並診斷發行過程如何放置、啟動與驗證新的服務任務。"
origin: ai-draft
sources:
  - url: https://docs.aws.amazon.com/AmazonECS/latest/developerguide/Welcome.html
    title: "What is Amazon Elastic Container Service?"
    checked: 2026-12-23
    expect: ["task definition", "cluster"]
  - url: https://docs.aws.amazon.com/eks/latest/userguide/what-is-eks.html
    title: "What is Amazon EKS?"
    checked: 2026-12-23
    expect: ["kubernetes", "auto mode"]
  - url: https://docs.aws.amazon.com/eks/latest/userguide/fargate.html
    title: "Simplify EKS compute management with AWS Fargate"
    checked: 2026-12-23
    expect: ["fargate profile", "daemonsets"]
  - url: https://docs.aws.amazon.com/AmazonECR/latest/userguide/what-is-ecr.html
    title: "What is Amazon Elastic Container Registry?"
    checked: 2026-12-23
    expect: ["container images", "repository"]
  - url: https://docs.aws.amazon.com/AmazonECS/latest/developerguide/task_execution_IAM_role.html
    title: "Amazon ECS task execution IAM role"
    checked: 2026-12-23
    expect: ["task execution role", "logs"]
  - url: https://docs.aws.amazon.com/AmazonECS/latest/developerguide/fargate-task-networking.html
    title: "Amazon ECS task networking options for Fargate"
    checked: 2026-12-23
    expect: ["elastic network interface", "vpc endpoint"]
  - url: https://docs.aws.amazon.com/AmazonECS/latest/developerguide/deployment-circuit-breaker.html
    title: "How the Amazon ECS deployment circuit breaker detects failures"
    checked: 2026-12-23
    expect: ["deployment circuit breaker", "rollback"]
  - url: https://docs.aws.amazon.com/cli/latest/userguide/cli_ecs_code_examples.html
    title: "Amazon ECS examples using AWS CLI"
    checked: 2026-12-23
    expect: ["describe-services", "deployment"]
review:
  expert: { by: "", date: "" }
  second: { by: "", date: "" }
status: draft
---

:::brief 付款發行必須安全替換節點
一家銀行在兩台 EC2 執行個體上執行 Java 付款服務。手動修補後，測試環境與正式環境使用了不同的程式庫版本。下次發行會將相依項目封裝進容器映像。維運人員需要說明為何儘管 Amazon ECR 中已有新映像，舊版本仍在處理流量。
:::

## 選擇由誰負責排程與運算

容器映像封裝了應用程式及其執行時期相依項目。容器運行在相容的核心與 CPU 架構上。請從可重複建置發佈新映像，並使用摘要（digest）或不可變發行標籤，讓上線與回復可參照可識別的成品。任務仍可能依賴外部組態、存取權限與可到達的資料服務。請將這些相依項目寫入發行記錄，因為執行相同映像的兩個任務在這些輸入不同時可能有不同行為。

Amazon ECS 使用任務定義描述容器、資源、網路、權限與日誌記錄。任務是從定義建立的執行單元。ECS 服務管理預期任務數與其替換。ECS 服務可將任務登錄至負載平衡器目標群組，讓應用程式在替換期間維持可連線。ECS 叢集將任務與服務和其運算組態分組管理。

Amazon EKS 提供受管 Kubernetes 控制平面。當既有工作負載仰賴 Kubernetes API、資訊清單與工具，或團隊已在維運 Kubernetes 時選擇它。運算可包含 EKS 受管節點群組、EKS Auto Mode 或 Fargate 上符合條件的工作負載。EKS Fargate 上的 Pod 必須符合 Fargate 設定檔。若應用程式需要 DaemonSets、特殊權限容器或 EBS 支援的 Pod，請選擇除 EKS Fargate 外的相容運算選項。

| 需求 | 選擇 | 團隊仍需負責的範圍 |
|---|---|---|
| 執行與 AWS 整合的服務且不管理主機 | Fargate 上的 ECS | 任務定義、資源、網路路徑與服務行為 |
| 將既有 Kubernetes 資訊清單用於節點層級工作負載 | 搭配相容節點運算的 EKS | Kubernetes 工作負載資訊清單與服務組態 |
| 控制 ECS 機群中的 EC2 執行個體選擇 | EC2 容量上的 ECS | 除任務定義外的 EC2 容量與生命週期 |
| 儲存並發佈具版本的容器映像 | Amazon ECR | 映像建置、儲存庫行為與發行參照 |

## 為提取映像與應用程式本身規劃存取權限

Amazon ECR 儲存映像。ECS 任務執行角色讓代理程式執行必要操作，例如從私有 ECR 儲存庫提取映像或寫入容器日誌。任務角色則授予容器內執行之應用程式權限。例如，付款任務可擁有用於提取發行映像的執行角色，以及用於讀取應用程式組態的獨立任務角色。修改原則前先確認是哪個身分發起了失敗操作。

Fargate 任務使用具有彈性網路介面的任務層級網路。位於私有子網路的任務需要通往其呼叫服務的路徑。合適的 VPC 端點或 NAT 傳出組合可支援映像提取、日誌與其他相依項目。若映像提取失敗，先檢查任務能否解析並到達儲存庫及所需圖層儲存端點，再檢查執行角色的提取權限。若任務已啟動但無法讀取 DynamoDB 項目，請調查任務角色與執行中應用程式使用的網路路徑。

替換第一個正式環境任務前先將狀態外部化。對此銀行而言，一個任務可能發起付款，另一個任務處理下一個 HTTP 請求。交易 ID 與目前狀態屬於持久服務。若連續性需要，請集中儲存使用者工作階段，並將上傳檔案放入合適的共用儲存服務。移轉至容器初期可將 Java 應用程式保留為單一服務；待發行擁有權、擴縮容與資料邊界合理後再拆分。

## 替換前先檢查 ECS 服務

[AWS CLI ECS 指南](https://docs.aws.amazon.com/cli/latest/userguide/cli_ecs_code_examples.html) 展示了單一服務的 `describe-services`。此唯讀調整版本選取具名訓練叢集與付款服務。請替換為沙盒中的實際名稱。查詢會投影作用中的任務定義、部署以及最新服務事件。

```bash
aws ecs describe-services --region eu-west-1 \
  --cluster payments-training --services payment-api \
  --query 'services[0].{Desired:desiredCount,Running:runningCount,TaskDefinition:taskDefinition,Deployments:deployments[].{Status:status,Rollout:rolloutState,Definition:taskDefinition,Running:runningCount},Event:events[0].message}' \
  --output json
```

在此模擬中，舊修訂版仍執行兩個任務，新的主要部署尚未啟動目標任務。回應中出現新修訂版只證明 ECS 接受了更新，不能證明新容器已能處理付款。

```json
{
  "Desired": 2,
  "Running": 2,
  "TaskDefinition": "arn:aws:ecs:eu-west-1:111122223333:task-definition/payment-api:42",
  "Deployments": [
    {"Status": "PRIMARY", "Rollout": "IN_PROGRESS", "Definition": "arn:aws:ecs:eu-west-1:111122223333:task-definition/payment-api:42", "Running": 0},
    {"Status": "ACTIVE", "Rollout": "COMPLETED", "Definition": "arn:aws:ecs:eu-west-1:111122223333:task-definition/payment-api:41", "Running": 2}
  ],
  "Event": null
}
```

此範例省略事件欄位，以強調單靠投影狀態無法識別原因。請檢查服務事件、停止任務的原因與應用程式日誌。映像無法提取所需的修正不同於容器啟動後未通過目標群組健全狀態檢查。無法放置額外任務則可能表示可用位址或運算容量不足。比對同一時段新任務的目標群組結果與容器日誌，並將修訂版與任務 ID 保留在事件記錄中。

使用兩個可捨棄的任務定義擴展練習。一個將映像參照指向訓練儲存庫中刻意省略的發行標籤；另一個提供正確發佈的映像，但接聽連接埠與設定的健全狀態檢查不同。比較觀察到的失敗階段。前者無法啟動預期的應用程式容器；後者可啟動容器但目標永遠無法變為健康。回復至正常任務定義並確認應用程式回到預期的健康任務數。此演練有助於辨識下次故障位於映像傳遞路徑還是請求路徑。

## 從付款用戶端驗證上線

對於 ECS 滾動更新，部署斷路器（deployment circuit breaker）可偵測無法穩定的部署。若啟用自動回復且存在先前已完成的部署，ECS 可將其還原。團隊仍需檢查用戶端可見結果。新任務可能通過輕量健全狀態檢查，卻使用不相容的資料庫結構描述。允許變更繼續前請在訓練環境執行一筆合成付款，保留其交易 ID 並確認請求切換至新修訂版後仍可讀取已儲存交易。在回復版本上重複該驗證。

假設兩個任務正在執行舊映像，且群組在更新期間可額外容納一個任務。第三個任務通過相關檢查後即可接收請求，接著服務可移除一個舊任務並維持計畫容量。若新修訂版未通過健全狀態檢查，確認健康的舊目標仍可用，並使用服務事件找出失敗階段。確保擴縮容原則衡量有意義的需求指標，並為上線與回復皆保留容量。

同時記錄映像摘要與任務定義修訂版。回復後檢查已登錄目標版本，以驗證用戶端實際到達的成品。

:::exam-lens 區分儲存庫、編排器與運算容量
ECR 保存映像，ECS 或 EKS 排程工作負載，Fargate 或節點容量負責執行。請選擇支援應用程式介面與維運需求的組合。依觀察到的邊界診斷發行：提取、放置、容器啟動、負載平衡器健全狀態或失敗的業務請求。
:::
