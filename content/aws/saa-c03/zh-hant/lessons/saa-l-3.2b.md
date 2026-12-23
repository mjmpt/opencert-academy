---
id: saa-l-3.2b
exam: saa-c03
exam_version: "exam guide revision 1.1 (2026-10-29)"
objective_ids: [saa-3.2]
lang: zh-hant
title: "批次、大數據與事件驅動運算：Lambda 規模、AWS Batch、EMR 與 Fargate"
summary: "為事件處理、批次排程或分散式分析選擇 AWS 運算模型，並量測期限與輸送量。"
origin: ai-draft
sources:
  - url: https://docs.aws.amazon.com/lambda/latest/dg/gettingstarted-limits.html
    title: "Lambda quotas"
    checked: 2026-12-23
    expect: ["30 minutes", "90 minutes", "10,240 mb"]
  - url: https://docs.aws.amazon.com/lambda/latest/dg/lambda-managed-instances-best-practices.html
    title: "Best practices for Lambda Managed Instances"
    checked: 2026-12-23
    expect: ["90 minutes", "synchronous invocations"]
  - url: https://docs.aws.amazon.com/lambda/latest/dg/configuration-memory.html
    title: "Configuring Lambda function memory"
    checked: 2026-12-23
    expect: ["10,240", "128 mb"]
  - url: https://docs.aws.amazon.com/cli/latest/userguide/cli_lambda_code_examples.html
    title: "Lambda examples using AWS CLI"
    checked: 2026-12-23
    expect: ["get-function-configuration", "get-function-concurrency"]
  - url: https://docs.aws.amazon.com/batch/latest/userguide/what-is-batch.html
    title: "What is AWS Batch?"
    checked: 2026-12-23
    expect: ["batch", "fully managed"]
  - url: https://docs.aws.amazon.com/batch/latest/userguide/compute_environments.html
    title: "Compute environments for AWS Batch"
    checked: 2026-12-23
    expect: ["job queues", "compute environments"]
  - url: https://docs.aws.amazon.com/batch/latest/userguide/job_timeouts.html
    title: "AWS Batch job timeouts"
    checked: 2026-12-23
    expect: ["timeout", "fargate"]
  - url: https://docs.aws.amazon.com/emr/latest/EMR-Serverless-UserGuide/emr-serverless.html
    title: "What is Amazon EMR Serverless?"
    checked: 2026-12-23
    expect: ["spark", "hive"]
  - url: https://docs.aws.amazon.com/AmazonECS/latest/developerguide/AWS_Fargate.html
    title: "AWS Fargate for Amazon ECS"
    checked: 2026-12-23
    expect: ["fargate", "task definition"]
review:
  expert: { by: "", date: "" }
  second: { by: "", date: "" }
status: draft
---

:::brief 三種媒體工作都共用同一個期限
一家媒體公司整天接收片段，並在每天早晨發布品質報告。每個新片段都要執行輕量中繼資料檢查。每個輸入完整轉碼可能超過一小時，且必須在發布前完成。報表團隊使用 Spark 彙總數天的事件記錄。團隊希望減少基礎設施維護、知道哪個檔案失敗，並能重現交付承諾背後的容量假設。
:::

## 選擇運算前先衡量工作形狀

| 需求 | 運算選項 | 主要規模考量 |
|---|---|---|
| 事件抵達時驗證個別上傳的中繼資料 | AWS Lambda Event Functions | 呼叫執行時間、記憶體、並行數與事件來源行為 |
| 依重試與佇列政策排程多個相關容器工作 | AWS Batch | 佇列順序、運算環境容量、每項工作的 vCPU 與記憶體，以及期限 |
| 執行獨立的長時間容器工作 | Amazon ECS on AWS Fargate | Task CPU、記憶體、啟動時間、應用層狀態，以及是否需要外部排程器 |
| 執行既有的分散式 Spark 彙總 | Amazon EMR Serverless | Worker、平行工作、資料位置，以及啟動與 spill 成本 |

中繼資料檢查可使用事件來源符合需求的小型 Lambda 函式。將輸入物件 key 與 version 作為識別資料，讓取用者能辨識先前結果。若檔案格式錯誤，工作狀態應指出是哪個檔案。上傳突然增加仍可能產生事件積壓。非同步流程應監控佇列或事件路徑的資料年齡與錯誤，而不是用成功確認的上傳數量當成處理指標。

On-demand Lambda Event Function 每次呼叫最長可執行 30 分鐘。Lambda Managed Instances 的同步呼叫最多 30 分鐘，符合條件的非同步呼叫與 event source mapping 呼叫則最多 90 分鐘。Lambda Managed Instances 指南列出 Amazon MQ 與 Amazon DocumentDB event source mapping 的例外情形。同步呼叫端可能有較短的等待限制，因此函式 timeout 不會決定完整請求的 timeout。若持續轉碼工作要連續執行 100 分鐘，請選擇容器運算路徑。對於低於 90 分鐘且符合資格的工作，依工作期間、執行環境與事件處理需求，比較 Managed Instances 的成本與營運模式。

## 調整記憶體前先檢查已部署版本

[AWS CLI get-function-configuration 範例](https://docs.aws.amazon.com/cli/latest/userguide/cli_lambda_code_examples.html) 會在函式名稱後附加版本號，檢查已發布版本。以下唯讀命令將範例改寫為媒體中繼資料函式，只選取執行環境、記憶體與 timeout 設定。請使用已設定的沙盒 profile，並替換已發布的訓練函式版本與 Region。此投影不會顯示函式的 environment 設定。

```bash
aws lambda get-function-configuration --region eu-west-1 \
  --function-name 'clip-metadata-training:2' \
  --query '{Version:Version,Runtime:Runtime,MemoryMB:MemorySize,TimeoutSeconds:Timeout}' \
  --output json
```

版本很重要，因為候選組態可能在新發布版本中，但 production event source 仍呼叫舊版本或指向 alias。演練時記錄事件來源目標與實際執行的版本。已設定的 timeout 是上限。應依觀察到的執行時間評估記憶體配置效果。

On-demand Lambda 的 CPU 會隨記憶體按比例配置。假設同一組訓練輸入在 512 MB 設定下需 1.2 秒，在 1,024 MB 設定下需 0.5 秒。以簡化的記憶體乘執行時間單位計算，第一種組態約消耗 0.6 GB-seconds，第二種約消耗 0.5 GB-seconds。實際費用可能還有其他因素。使用具代表性的檔案比較已設定記憶體與計費執行時間。納入最大輸入的測試案例與慢速相依服務錯誤。對等待下游 API 的工作負載調整記憶體，速度提升可能小於調整 CPU 密集轉換。

可用並行數估算起始值。若函式每秒收到 200 個請求，且平均每次執行半秒，在這些假設下穩定負載約需要 100 個並行執行。為變異留出餘裕，並驗證下游中繼資料儲存能承受流量。若 reserved concurrency 將函式限制為 80，依呼叫與佇列設定不同，部分工作可能遭節流或緩衝。除了並行數，也要量測佇列資料年齡與完成率。

## 定義批次佇列與完成證據

AWS Batch 負責排程工作。Job definition 會描述容器映像檔與資源等需求。Job queue 將提交的工作送到相關聯的運算環境。依工作類型、營運預算及執行個體選項控制需求，選擇相容容量，例如 EC2 或 Fargate。若發布工作與低優先度重處理的排程優先順序不同，請使用不同佇列。檢查容量上限，確保狹小配置的工作也能使用可用運算資源。

將等待容量的時間與處理時間分開量測。即使運算函式正常，啟動或排隊占去大部分時間，工作仍可能錯過期限。假設最後一個上傳在 03:00 抵達，06:00 發布。等待 15 分鐘、處理 100 分鐘、驗證 20 分鐘，總共 135 分鐘，只剩 45 分鐘復原。完整重跑可能來不及。若編碼器支援，儲存可復原 checkpoint 或將工作分割。成功重試必須避免發布不完整或重複資產。

若每個編碼器需要 4 個 vCPU，佇列必須同時執行 12 個編碼器，運算計畫至少要有 48 個 vCPU 可供這些工作使用。此估算也假設所選 worker 能滿足每個工作記憶體需求，且輸出儲存能承受並行寫入。監控排隊與執行中的編碼器數量，以及最舊工作的等待時間。利用這些觀察分辨容量限制與單一大型輸入特別慢的情況。

依照文件所述行為設定工作 timeout 與重試。[AWS Batch timeout 指南](https://docs.aws.amazon.com/batch/latest/userguide/job_timeouts.html) 區分依政策可重試的失敗嘗試，與 AWS Batch 因超過 timeout 而結束的工作；後者不會重試。執行於 Fargate 的工作不應預期執行超過 14 天。媒體工作時間較短，但團隊仍需明確量測取消、重試與中間輸出清理。

## 獨立於運算就緒驗證 Spark 結果

EMR Serverless 為 Spark 與 Hive 等支援的框架提供執行環境，團隊不必自行操作叢集。對品質報告，將 Spark application 對應到 S3 輸入、執行權限與輸出格式。依日期分割輸入可在工作只讀取最近幾天時減少處理量。效能仍可能受到資料配置與偏斜影響。工作狀態成功只能表示查詢順利結束。使用小型受控資料集檢查列數與參考彙總，驗證結果。

接著記錄中繼資料檢查的執行時間分布、Batch 最長及最舊的工作，以及 Spark 工作輸出與完成時間。進行一次包含遲到輸入與容量壓力的演練。確認設計仍可準時發布，或應套用已同意的截止時間。依每種工作負載量測到的限制因素討論運算選項。

:::exam-lens 依執行時間、封裝方式與排程選擇
符合呼叫與呼叫端限制的事件驅動處理適合 Lambda。Fargate 提供容器運算，Batch 則增加工作排程與佇列。EMR Serverless 適用於支援的分散式分析框架。依佇列等待、啟動、處理與驗證時間確認期限。
:::
