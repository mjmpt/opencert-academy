---
id: clf-l-3.3
exam: clf-c02
exam_version: "exam guide revision 1.3 (2026-10-29), latest on the revisions page"
objective_ids: [clf-3.3]
lang: zh-hant
title: "AWS 上的運算服務：EC2、容器、Lambda、Auto Scaling 與負載平衡器"
summary: "了解 EC2 執行個體系列、何時選用容器或無伺服器運算、Auto Scaling 與 Elastic Load Balancing 如何協作，以及較簡便的平台選項。"
origin: ai-draft
sources:
  - url: https://docs.aws.amazon.com/ec2/latest/instancetypes/instance-types.html
    title: "Amazon EC2 instance types (AWS documentation)"
    checked: 2026-11-24
    expect: ["General purpose", "Compute optimized", "Memory optimized", "Storage optimized", "Accelerated computing"]
  - url: https://docs.aws.amazon.com/lambda/latest/dg/welcome.html
    title: "What is AWS Lambda? (AWS documentation)"
    checked: 2026-11-24
    expect: ["without provisioning or managing servers"]
  - url: https://docs.aws.amazon.com/lambda/latest/dg/configuration-timeout.html
    title: "Configure Lambda Event Function timeout (AWS documentation)"
    checked: 2026-12-23
    expect: ["1,800 seconds (30 minutes)", "5,400 seconds (90 minutes)"]
  - url: https://aws.amazon.com/lambda/pricing/
    title: "AWS Lambda pricing (AWS documentation)"
    checked: 2026-12-23
    expect: ["Provisioned Concurrency Pricing"]
  - url: https://docs.aws.amazon.com/lambda/latest/dg/with-s3.html
    title: "Process Amazon S3 event notifications with Lambda (AWS documentation)"
    checked: 2026-12-23
    expect: ["Amazon S3 invokes your function asynchronously"]
  - url: https://docs.aws.amazon.com/AmazonECS/latest/developerguide/AWS_Fargate.html
    title: "AWS Fargate for Amazon ECS (AWS documentation)"
    checked: 2026-11-24
    expect: ["Fargate"]
  - url: https://docs.aws.amazon.com/autoscaling/ec2/userguide/what-is-amazon-ec2-auto-scaling.html
    title: "What is Amazon EC2 Auto Scaling? (AWS documentation)"
    checked: 2026-11-24
    expect: ["Auto Scaling group"]
  - url: https://docs.aws.amazon.com/elasticloadbalancing/latest/userguide/what-is-load-balancing.html
    title: "What is Elastic Load Balancing? (AWS documentation)"
    checked: 2026-11-24
    expect: ["Application Load Balancer", "Network Load Balancer"]
  - url: https://docs.aws.amazon.com/elasticloadbalancing/latest/application/target-group-health-checks.html
    title: "Health checks for Application Load Balancer target groups (AWS documentation)"
    checked: 2026-12-23
    expect: ["fails open"]
  - url: https://docs.aws.amazon.com/cli/latest/reference/autoscaling/describe-auto-scaling-groups.html
    title: "Inspect an Auto Scaling group (AWS CLI v2)"
    checked: 2026-12-24
    expect: ["--auto-scaling-group-names", "LifecycleState", "DesiredCapacity"]
  - url: https://docs.aws.amazon.com/cli/latest/reference/elbv2/describe-target-health.html
    title: "Inspect Application Load Balancer target health (AWS CLI v2)"
    checked: 2026-12-24
    expect: ["--target-group-arn", "Target.ResponseCodeMismatch"]
  - url: https://docs.aws.amazon.com/elasticbeanstalk/latest/dg/Welcome.html
    title: "What is AWS Elastic Beanstalk? (AWS documentation)"
    checked: 2026-11-24
    expect: ["Elastic Beanstalk"]
  - url: https://docs.aws.amazon.com/aws-certification/latest/cloud-practitioner-02/clf-02-revisions.html
    title: "CLF-C02 exam guide revisions (AWS certification documentation)"
    checked: 2026-12-24
    expect: ["1.3", "October 29, 2026"]
  - url: https://docs.aws.amazon.com/autoscaling/ec2/userguide/autoscaling-load-balancer.html
    title: "Use Elastic Load Balancing with an Auto Scaling group (AWS documentation)"
    checked: 2026-12-24
    expect: ["automatically deregistered", "health checks"]
  - url: https://docs.aws.amazon.com/autoscaling/ec2/userguide/getting-started-elastic-load-balancing.html
    title: "Prepare to attach Elastic Load Balancing (AWS documentation)"
    checked: 2026-12-24
    expect: ["same AWS account, VPC, and Region", "takes care of registering"]
review:
  expert: { by: "", date: "" }
  second: { by: "", date: "" }
status: draft
---
:::brief 媒體平台運算現代化
一家媒體公司正準備汰換承載三種截然不同工作負載的老舊伺服器：一個每天午餐時段流量暴增三倍、深夜幾乎歸零的網站前端；一個每晚執行 2 小時的高 CPU 影片轉檔批次作業；以及一個每天僅需執行數百次、負責縮放編輯上傳圖片的簡短指令碼。將每項工作負載對應至合適的 **Amazon EC2** 系列、**Auto Scaling + Elastic Load Balancing**、**容器／Fargate** 或 **AWS Lambda**，能消除半夜伺服器警報與閒置運算支出。
:::

## Elastic Load Balancing、EC2 Auto Scaling 與 Lambda 如何協作

```oca-walkthrough
{
  "id": "clf-l-3-3-compute-flow",
  "mode": "flow",
  "platform": "AWS Elastic & Serverless Compute",
  "title": "將 Application Load Balancer 與 EC2 Auto Scaling 及事件驅動的 AWS Lambda 配對",
  "caption": "媒體網站示範架構。Application Load Balancer 檢查網頁目標，Auto Scaling 群組維持容量，S3 上傳則觸發 Lambda Event Function。",
  "trademark": "Original OpenCert Academy architectural diagram based on AWS documentation. Amazon Web Services and AWS are trademarks of Amazon.com, Inc. or its affiliates. OpenCert Academy is not affiliated with or endorsed by Amazon Web Services.",
  "nodes": [
    { "id": "alb", "role": "Layer 7 HTTP/HTTPS", "label": "Application Load Balancer" },
    { "id": "asg", "role": "Min 2 / Max 10", "label": "EC2 Auto Scaling (Multi-AZ)" },
    { "id": "s3", "role": "事件觸發來源", "label": "S3 上傳儲存貯體" },
    { "id": "lam", "role": "隨需 Event Function", "label": "AWS Lambda 圖片縮放" }
  ],
  "edges": [
    { "from": "alb", "to": "asg", "label": "已註冊目標" },
    { "from": "asg", "to": "s3", "label": "編輯上傳圖片" },
    { "from": "s3", "to": "lam", "label": "事件叫用" }
  ],
  "steps": [
    {
      "label": "1. 將 HTTP 流量路由至健康目標（Elastic Load Balancing）",
      "note": "Application Load Balancer 可依主機或路徑路由 HTTP 請求，通常只會轉發給健康目標。若啟用區域內某目標群組中的所有已註冊目標皆未通過健康檢查，負載平衡器可能會以 fail open 方式仍將流量路由至這些目標。",
      "activeNodes": ["alb"],
      "states": { "alb": "健康檢查作用中" },
      "badge": "ELB 分散流量；Auto Scaling 調整執行個體數量"
    },
    {
      "label": "2. 午餐尖峰自動擴展並修復故障（EC2 Auto Scaling）",
      "note": "此群組依據範本跨兩個 Availability Zones 啟動執行個體。本範例設定最小值 2、最大值 10，並另行設定 50% 的 CPU 目標追蹤原則。群組健康檢查會觸發替換不健康的執行個體。",
      "activeNodes": ["alb", "asg"],
      "activeEdge": "alb->asg",
      "states": { "asg": "2 -> 8 -> 2 台執行個體" },
      "badge": "確認替換執行個體已進入健康狀態"
    },
    {
      "label": "3. 在 S3 上傳後縮放圖片（AWS Lambda）",
      "note": "上傳通知會叫用所設定的隨需 Lambda Event Function，其最大逾時為 30 分鐘。此設計採用隨需請求與運算計費，且圖片處理作業耗時遠低於最大逾時限制。",
      "activeNodes": ["s3", "lam"],
      "activeEdge": "s3->lam",
      "states": { "lam": "依請求與毫秒計費" },
      "badge": "兩小時的轉檔作業以獨立批次工作執行"
    }
  ]
}
```

## 選擇合適的 EC2 執行個體系列

| EC2 執行個體系列 | 硬體強項 | 經典 CLF-C02 工作負載 |
|---|---|---|
| **General purpose（一般用途）** | 均衡的 CPU、記憶體與網路 | 網頁伺服器、小型資料庫、開發／測試 |
| **Compute optimized（運算最佳化）** | 高效能 CPU | 批次處理、**影片轉檔**、遊戲伺服器、科學模擬 |
| **Memory optimized（記憶體最佳化）** | 極高的記憶體對 CPU 比例 | 記憶體內資料庫、即時大數據分析 |
| **Storage optimized（儲存最佳化）** | 高循序讀寫本機 NVMe/SSD IOPS | 資料倉儲、日誌處理、高交易量本機資料庫 |
| **Accelerated computing（加速運算）** | 硬體 **GPU** 與專用加速器 | 機器學習訓練／推論、3D 圖形算繪 |

## 容器、無伺服器與受管平台捷徑

| 服務 | 功能說明 | 誰負責管理底層伺服器？ |
|---|---|---|
| **Amazon ECS** | AWS 原生容器協調工具 | 客戶（於 EC2 上）或 AWS（於 **Fargate** 上） |
| **Amazon EKS** | 受管的 **Kubernetes** 控制平面 | 客戶（於 EC2 上）或 AWS（於 **Fargate** 上） |
| **AWS Fargate** | 適用於 ECS 與 EKS 容器的**無伺服器運算引擎**（不是獨立的協調工具） | **AWS**（您只需定義工作 CPU 與記憶體） |
| **Amazon ECR** | 受管的私有容器映像登錄檔 | **AWS** |
| **AWS Lambda** | 無伺服器事件驅動函式。隨需 Event Functions 單次叫用最長可執行 30 分鐘。 | AWS 管理隨需運算基礎設施 |
| **AWS Elastic Beanstalk** | 受管 PaaS：上傳程式碼後 AWS 自動佈建 EC2、ELB 與 Auto Scaling，同時仍讓您檢視底層資源 | AWS 自動化協調流程；底層資源維持可見 |
| **Amazon Lightsail** | 價格可預期的固定月費虛擬伺服器方案 | 簡易網站與小型應用程式 |
| **AWS Batch** | 大規模受管動態批次運算排程 | AWS 依批次作業自動佈建與擴展運算資源 |

## 分別檢查網頁容量與目標健康狀態

媒體團隊的沙箱中已有一個名為 `web-asg` 的 Auto Scaling 群組。請使用已確認的訓練帳戶與 `eu-west-1` 執行這兩項讀取操作。第一道指令會顯示容量設定、執行個體生命週期狀態與附加的目標群組；第二道指令則使用預期群組的 ARN 來檢查負載平衡器是否可以使用每一台執行個體。唯有在檢查經授權的沙箱時，才替換對應的群組名稱與目標群組 ARN。

```bash
aws autoscaling describe-auto-scaling-groups \
  --region eu-west-1 --auto-scaling-group-names web-asg \
  --query 'AutoScalingGroups[0].{Desired:DesiredCapacity,Min:MinSize,Max:MaxSize,Instances:Instances[].{Id:InstanceId,Lifecycle:LifecycleState},TargetGroups:TargetGroupARNs}' \
  --output json

aws elbv2 describe-target-health \
  --region eu-west-1 \
  --target-group-arn arn:aws:elasticloadbalancing:eu-west-1:111122223333:targetgroup/web-tg/0123456789abcdef \
  --query 'TargetHealthDescriptions[].{Id:Target.Id,State:TargetHealth.State,Reason:TargetHealth.Reason}' \
  --output json
```

工單預期所需容量為 2、最小值為 2、最大值為 10。假設第一次讀取顯示有兩台執行個體處於 `InService`，但第二次讀取卻顯示一台為 `healthy` 且 reason 為 null，另一台為 `unhealthy` 且 reason 為 `Target.ResponseCodeMismatch`，這代表就緒檢查並未通過。請在核准上線前先檢查健康檢查路徑與應用程式的 HTTP 回應碼。如果第一次讀取回傳 null，請先核對帳戶、Region 與群組名稱，不要盲目尋找其他無關群組。當所有已註冊目標都未通過健康檢查時，負載平衡器可能會 fail open，因此請另外透過應用程式請求檢查來驗證使用者的實際體驗。

啟用 Elastic Load Balancing 健康檢查後，Auto Scaling 除了預設的 EC2 健康檢查之外，也可以依據負載平衡器的健康狀態進行判斷。此沙箱使用 600 秒的寬限期（grace period），讓應用程式有時間完成初始化，避免群組過早將其視為不健康而替換。請根據實測的初始化時間選擇數值。請注意，寬限期並不會讓負載平衡器把流量路由給尚未通過首次檢查的目標。流程導覽中的 CPU 目標則需要額外設定目標追蹤原則（target-tracking policy）。

## 為圖片工作負載設定函式逾時

[AWS Lambda 逾時指南](https://docs.aws.amazon.com/lambda/latest/dg/configuration-timeout.html)指出，隨需 Event Function 單次叫用的上限為 1,800 秒。請注意「設定的逾時時間」與「系統上限」並不相同。應在測試典型檔案與預期接受的最大輸入後再決定逾時時間，並為較慢的 S3 讀取或大型圖片預留緩衝，部署後也要持續監控錯誤與執行時間指標。同步呼叫端可能會有自己更短的回應逾時，延長函式逾時並不會延長上游連線。本圖片情境使用非同步的 S3 事件通知，因此不會讓上傳者苦等縮圖完成。

對於 Lambda Managed Instances 上的非同步叫用與合格的事件來源對應（event source mappings），AWS 文件記載的上限可達 90 分鐘。但此較長上限不適用於 Amazon MQ 與 Amazon DocumentDB 事件來源對應，且同步叫用依然受限於 30 分鐘上限。兩小時的影片轉檔同時超過了這兩項限制，因此當輸入資料具持久性且處理可獨立排程時，受管批次作業才是更適合的選擇。請將圖片處理消費者與夜間轉檔徹底分離，以免長時間批次作業拖慢新上傳圖片的處理，或干擾網頁層的擴展訊號。

本範例中的圖片函式採用一般的隨需運算，費用由請求次數與運算持續時間共同構成。Provisioned Concurrency 則只要處於設定狀態就會另外計費。其他資源（例如 S3）不論函式執行頻率為何都可能產生費用。在比較舊媒體伺服器與新架構的成本時，務必將整條管線一併納入評估。

在此設計中，請將縮放後的圖片寫入另一個獨立的目的地儲存貯體。如果函式寫回同一個儲存貯體且符合事件通知篩選條件，該輸出可能會再次觸發函式造成迴圈。[AWS 的 S3 事件通知指南](https://docs.aws.amazon.com/lambda/latest/dg/with-s3.html)特別記錄了這項風險，並建議透過輸入前綴（prefix）來篩選事件通知。

## 用小型驗收檢查確認運算選擇

就媒體前端而言，Application Load Balancer 是請求入口，Auto Scaling 群組則掌管 EC2 容量。該群組能跨兩個選定的 Availability Zones 啟動並註冊執行個體、在健康檢查回報問題時替換執行個體，並在最小值與最大值範圍內調整容量。ALB 本身不會建立 EC2 容量，Auto Scaling 群組也不會依主機或路徑路由 HTTP 請求。啟動範本提供執行個體組態，而目標群組則記錄接聽程式要把請求送往哪裡。請在工單中將這些職責清楚分開。

在沙箱部署之前，請確認目標群組與 Auto Scaling 群組位於同一個帳戶、VPC 與 Region。檢查接聽程式是否指向該目標群組，以及執行個體的安全群組是否允許來自負載平衡器的接聽與健康檢查連接埠流量。EC2 狀態健康並不等於應用程式目標健康。請在執行個體達到 `InService` 後擷取目標註冊與健康狀態；若目標持續處於不健康狀態，請在放寬網路存取之前先檢查應用程式啟動紀錄與健康檢查路徑。本範例使用 600 秒寬限期是為了提供啟動時間，這屬於情境示範值，而非通用建議。

範例中的所需容量 2 只是初始容量，並非自動 CPU 擴展原則。最小值可防止縮減至基準以下，最大值則用來限制擴張上限。若要回應午餐尖峰需求，負責人必須另行設定並測試具備合適訊號與冷卻行為的擴展原則。如果根本沒有設定原則，把最大值設為 10 也不會讓群組自動擴展到 8。當午餐請求數上升時，請同時驗證執行個體數量與健康目標數；在夜間則確認縮減作業不會移走所有服務容量。負載平衡器的健康主機警報能辨識服務目標是否耗盡，而應用程式請求檢查則能呈現使用者是否能成功完成操作。

兩小時的影片轉檔屬於具有明確開始與完成紀錄的批次工作負載。單一隨需 Lambda 叫用不可能執行兩小時：其最大逾時設定為 1,800 秒（30 分鐘）。依據文件記載的例外，AWS Lambda Managed Instances 允許非同步叫用與合格的事件來源對應執行最高 5,400 秒（90 分鐘），但不含 Amazon MQ 與 Amazon DocumentDB 對應，且同步呼叫端可能更早停止等待。90 分鐘仍然短於兩小時的作業時間。AWS Batch 在概念上更適合已排程的高 CPU 批次作業，因為它負責排程批次運算，而非強行把事件函式一直開著。當應用程式已經容器化並需要專屬執行時期時，容器工作也很有用，但這不會自動讓長時任務變成無伺服器函式。

針對分散在一天內數百次的圖片上傳，S3 事件可以直接隨需叫用 Lambda，應用程式完全不需要一台全天候輪詢的 EC2 伺服器。請將來源上傳與縮圖輸出分開存放，或套用輸入前綴篩選，以免函式自己的寫入動作再度觸發叫用。決定逾時時間時應採用實際的大檔案與慢速讀取，而非只看平均值。函式逾時會終止叫用，而前端的同步服務可能還有自己更短的回應逾時。若在短暫錯誤期間收到事件，請使用具冪等性的輸出命名與適當的重試或失敗處理機制，以免重播造成令人困惑的重複檔案。

在核准變更前，維運人員可以使用唯讀的 `describe` 指令驗證組態。針對既有群組，檢查所需、最小與最大容量、附加的目標群組與執行個體狀態；針對 ALB 目標群組，檢查目標健康狀態與原因代碼；針對圖片函式，檢查設定的逾時與記憶體，再與執行時間和錯誤指標比對。組態檢查通過並不代表上傳一定成功，因此請使用一張無害的測試圖片驗證輸出物件確實只產生一次，並將兩小時轉檔的證據與事件驅動圖片測試分開保存。

考試的區分重點在於責任歸屬與適用性，而非實作正式環境機群。EC2 賦予虛擬機器完整控制權，但也要求客戶自行管理客體作業系統與應用程式。容器用來封裝應用程式，由 ECS 或 EKS 協調工作或 Pod；Fargate 提供無伺服器容器運算而非協調功能。Lambda 針對事件執行程式碼，無須管理伺服器執行個體。Elastic Beanstalk 自動化常見的平台部署並保留底層 AWS 資源的可見性。Lightsail 提供簡化的搭售虛擬伺服器選項。AWS Batch 負責排程批次作業。請選擇最符合工作負載執行時間、事件模式、控制需求與預期閒置時間的最簡方案。

:::predict 檢查前先預測：某團隊想使用 **Amazon ECS** 執行容器化微服務，但不想自行佈建、修補或調整底層 EC2 主機執行個體的規模。他們應該將哪一項 AWS 運算引擎與 ECS 配對？
**AWS Fargate。** Fargate 是適用於 **Amazon ECS** 或 **Amazon EKS** 容器的**無伺服器運算引擎**：您只需為每個工作指定容器的 CPU 與記憶體，AWS 會自動管理所有底層主機基礎設施。
:::

:::warning 常見的運算服務考試陷阱
- **把兩小時的轉檔放進單一 Event Function 叫用中**：請改用批次作業，或將工作拆分成更短、可接續執行的單元。
- **混淆 Auto Scaling 與 Elastic Load Balancing**：**Auto Scaling** 負責新增、移除與替換執行個體；**ELB** 負責將連入流量分散至健康的執行個體。
- **把 Fargate 稱為協調工具**：**ECS** 與 **EKS** 才是容器協調工具；**Fargate** 是不需要管理 EC2 主機的無伺服器容器運算引擎。
:::

:::exam-lens CLF-C02 Domain 3 (clf-3.3) 檢查重點
- 配對全部**五種 EC2 執行個體系列**：General purpose、Compute optimized、Memory optimized、Storage optimized、Accelerated computing (GPUs)。
- 區分 **ECS**（容器協調）、**EKS**（受管 Kubernetes）、**Fargate**（無伺服器容器運算）、**ECR**（映像登錄檔）與 **Lambda**（事件驅動函式）。
- 區分 **Application Load Balancer**（L7 HTTP/HTTPS）、**Network Load Balancer**（L4 TCP/UDP、靜態 IP）與 **Gateway Load Balancer**（第三方檢測設備），以及 **Elastic Beanstalk**、**Lightsail** 與 **AWS Batch**。
:::
