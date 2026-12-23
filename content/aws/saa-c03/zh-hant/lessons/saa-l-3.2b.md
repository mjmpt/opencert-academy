---
id: saa-l-3.2b
exam: saa-c03
lang: zh-hant
title: "批次處理、大數據與事件驅動運算：Lambda 規格調整、AWS Batch、EMR 與 Fargate"
summary: "為批次、分析與事件工作負載選擇受管運算服務，並調整 Lambda 與容器規格以達成效能目標。"
---

## 情境

某行銷分析公司有四種工作負載：每晚使用自訂容器處理 40,000 個影像檔案、對數 TB 的點擊流資料執行 Spark 作業、在上傳時於一秒內調整影像大小的函式，以及長期執行的 API 服務。團隊目前 24 小時全年無休地執行一個大型 EC2 叢集來處理所有作業，為大量閒置時間付費。您必須為每項工作負載匹配合適的受管運算服務並設定適當規格。

## 核心知識

### 選擇運算模型

| 工作負載型態 | 服務 | 原因 |
|---|---|---|
| 短時間、事件觸發、具突發性、隨需 Event Functions 最長 30 分鐘 | AWS Lambda | 無伺服器、依請求自動擴展 |
| 長期執行的容器服務 | ECS 或 EKS on Fargate | 免管理節點、無執行時間限制 |
| 由許多獨立作業、容器或腳本組成的佇列，需要批次排程器 | AWS Batch | 作業佇列、排程與容量管理 |
| 大數據框架（Spark、Hive、Presto、Hadoop） | Amazon EMR | 受管叢集、EMR Serverless、EMR on EKS |
| 穩定負載、完整控制權、特殊硬體 | EC2 | 最高彈性 |
| 跨服務的步驟編排 | Step Functions | 具備重試機制的狀態機 |

### 調整 AWS Lambda 規格

Lambda 有一個主要的效能調整旋鈕：**記憶體**，範圍從 128 MB 到 10,240 MB。CPU 運算能力、網路頻寬以及（超過特定門檻後的）vCPU 數量都會隨記憶體等比例增加。受限於 CPU 的函式在較高記憶體設定下通常執行得更快，而由於計費方式為記憶體乘以執行時間，總成本往往持平甚至下降。您可以透過測試多種設定，或使用 AWS Lambda Power Tuning 與 Compute Optimizer for Lambda 來找出最佳配置點。其他調校手段包括：

- **佈建並行**可保持環境預先初始化，消除延遲敏感路徑的冷啟動。
- **保留並行**可為函式保留容量並設定上限，藉此保護下游系統。
- **SnapStart** 透過從快照恢復執行，加速支援執行時期的冷啟動。
- **架構**：arm64（Graviton）通常更便宜且速度更快。
- **在處理函式外部進行初始化**：每個執行環境僅建立一次 SDK 用戶端與資料庫連線。
- **逾時與重試**：將逾時設定略高於預期執行時間。針對非同步叫用，請設定重試次數以及 DLQ 或失敗目的地。
- **事件來源對應批次大小**：對於 SQS 與 Kinesis，較大的批次有助於提升吞吐量。

### Fargate 與容器效能

Fargate 工作大小將 vCPU 與記憶體成對搭配（例如 1 vCPU 搭配 2 至 8 GB）。請選擇符合量測需求的最小規格。針對 CPU、記憶體或 ALB 請求數啟用服務自動擴展。對於可中斷的工作，Fargate Spot 可提供更低價格。若需使用 GPU 或特定執行個體類型，請使用基於 EC2 容量的 ECS。

### AWS Batch

Batch 在受管的 EC2、Spot 或 Fargate 容量上以容器形式執行批次運算作業。您需要定義**作業定義**（容器映像檔、vCPU、記憶體、指令）、具備優先順序的**作業佇列**以及**運算環境**。Batch 會自動啟動適當數量的執行個體來處理佇列中的工作，並在完成後縮減回零。**陣列作業**可利用索引同時執行數千個作業複本。搭配作業相依性與 Step Functions 整合即可建構處理管線。這非常適合夜間影像處理：將 40,000 個項目提交為陣列作業，並使用 Spot 執行個體以節省成本。

### Amazon EMR

EMR 提供受管的大數據框架，例如 Apache Spark、Hive、Presto/Trino、Flink 與 HBase。部署選項包括：EMR on EC2 叢集（長期執行或暫時性）、**EMR Serverless**（直接提交作業，無須管理叢集）與 EMR on EKS。資料通常存放在 S3（透過 EMR 檔案系統 EMRFS 存取），因此叢集可以是暫時性的：啟動、處理、寫回結果後隨即終止。任務節點可使用 Spot 執行個體。與 AWS Glue 相比：Glue 是具備資料目錄的無伺服器 ETL 服務，而 EMR 則提供對框架與叢集更高的控制權。

### 邊緣分散式運算

CloudFront Functions 與 Lambda@Edge 在邊緣節點執行程式碼，以極低延遲處理標頭改寫、重新導向與授權檢查。**AWS Local Zones**、**Wavelength** 與 **Outposts** 將運算資源部署在更靠近使用者或內部部署資料的位置。AWS IoT Greengrass 則在裝置端執行函式。當對使用者的低延遲或資料在地性是核心需求時，請選擇這些服務。

### 透過解耦實現獨立擴展

在生產者與這些運算服務之間放置佇列，使雙方得以各自獨立擴展。將 Lambda 作為消費者的 SQS 佇列會依積壓數量自動擴展函式。將 Auto Scaling 群組作為消費者的 SQS 佇列則會依據每個執行個體的積壓工作量來擴展 EC2。

## 實務運作方式

針對該分析公司的設計如下：

1. 影像批次處理：將影像處理程式打包為容器，註冊 Batch 作業定義（2 vCPU、4 GB），建立基於 Spot 的運算環境，並提交包含 40,000 個子項目的陣列作業。
2. 點擊流分析：執行暫時性 EMR 叢集（或 EMR Serverless），從 S3 讀取資料、執行 Spark 並將 Parquet 寫回 S3。
3. 上傳時調整影像大小：設定 S3 事件觸發 1,024 MB 且採用 arm64 架構的 Lambda 函式，並設定保留並行以保護下游 API。
4. API 服務：在 Fargate 上執行 ECS 服務，搭配 ALB 並依據請求數進行目標追蹤擴展。

```bash
aws batch submit-job --job-name resize-nightly --job-queue spot-queue \
  --job-definition resize:3 --array-properties size=40000
aws lambda update-function-configuration --function-name resizer --memory-size 1024 --architectures arm64
aws emr-serverless start-job-run --application-id 00abc123 --execution-role-arn arn:aws:iam::111122223333:role/emr-job \
  --job-driver '{"sparkSubmit":{"entryPoint":"s3://jobs/clicks.py"}}'
```

分別在 512、1,024、2,048 與 3,008 MB 設定下量測 Lambda 函式效能。如果在 2,048 MB 下的執行時間不到 1,024 MB 時的一半，那麼較高的記憶體設定不僅更快，而且更便宜。

## 常見誤區

- **在 Lambda 上執行長時間作業。** 隨需 Lambda Event Functions 每次呼叫最多執行 30 分鐘。在 Lambda Managed Instances 上，符合條件的非同步呼叫和事件來源對應呼叫最多執行 90 分鐘。需要更長連續執行時間的工作，可以比較 Batch、Fargate 和 EMR。
- **保留預設的 128 MB 記憶體。** 這同時會限制 CPU 效能。請測試較大的規格。
- **為夜間作業維持常駐的 EMR 叢集。** 請使用暫時性叢集或 EMR Serverless。
- **忽略並行限制。** 突發的大量事件可能會耗盡帳戶並行額度，導致其他函式遭到節流。
- **忽略 Spot 中斷處理。** Batch 會自動重試，但作業本身應具備等冪性。
- **每次叫用都開啟新的資料庫連線。** 請重複使用連線或搭配 RDS Proxy。

## 考試重點

- 根據描述的工作負載在 Lambda、Fargate、Batch、EMR 與 EC2 之間做出選擇。
- 調整 Lambda 記憶體以達成效能目標，並理解其與 CPU 之間的連動關係。
- 正確使用佈建並行與保留並行。
- Spark 與 Hadoop 選擇 EMR，無伺服器 ETL 選擇 Glue。
- 使用佇列將生產者與消費者解耦，使雙方各自獨立擴展。

## 總結

- Lambda 適合短時間、事件驅動的工作。記憶體決定 CPU 效能，配置較多記憶體有時每筆作業反而更便宜。
- Fargate 無須管理伺服器即可執行長期運作的容器。
- Batch 在受管或 Spot 容量上排隊並執行容器化作業。
- EMR 執行大數據框架，理想上採用暫時性叢集或無伺服器模式。
- 邊緣運算可降低對使用者與本地資料的存取延遲。
- 佇列讓生產者與運算端得以獨立擴展。
