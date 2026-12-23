---
id: saa-l-3.2
exam: saa-c03
exam_version: "exam guide revision 1.1 (2026-10-29)"
objective_ids: [saa-3.2]
lang: zh-hant
title: "高效能運算: EC2 執行個體類型、置放群組與彈性擴縮容"
summary: "識別瓶頸資源，比較 EC2 執行個體類型，並依據實測效能驗證置放策略與擴縮容。"
origin: ai-draft
sources:
  - url: https://docs.aws.amazon.com/AWSEC2/latest/UserGuide/instance-types.html
    title: "Amazon EC2 instance types"
    checked: 2026-12-23
    expect: ["compute optimized", "memory optimized"]
  - url: https://aws.amazon.com/ec2/instance-types/r7i/
    title: "Amazon EC2 R7i instances"
    checked: 2026-12-23
    expect: ["r7i.8xlarge", "r7i.24xlarge"]
  - url: https://docs.aws.amazon.com/cli/latest/reference/ec2/describe-instance-types.html
    title: "AWS CLI reference: ec2 describe-instance-types"
    checked: 2026-12-23
    expect: ["--instance-types", "sizeinmib"]
  - url: https://docs.aws.amazon.com/AWSEC2/latest/UserGuide/placement-strategies.html
    title: "Placement strategies for EC2 placement groups"
    checked: 2026-12-23
    expect: ["seven running instances", "high-bisection"]
  - url: https://docs.aws.amazon.com/AWSEC2/latest/UserGuide/efa.html
    title: "Elastic Fabric Adapter for AI/ML and HPC workloads"
    checked: 2026-12-23
    expect: ["os-bypass", "availability zone"]
  - url: https://docs.aws.amazon.com/AWSEC2/latest/UserGuide/burstable-credits-baseline-concepts.html
    title: "Key concepts for burstable performance instances"
    checked: 2026-12-23
    expect: ["cpucreditbalance", "baseline utilization"]
  - url: https://docs.aws.amazon.com/compute-optimizer/latest/ug/view-ec2-recommendations.html
    title: "Viewing EC2 instance recommendations"
    checked: 2026-12-23
    expect: ["under-provisioned", "memory"]
  - url: https://aws.amazon.com/ec2/instance-types/inf2/
    title: "Amazon EC2 Inf2 instances"
    checked: 2026-12-23
    expect: ["inferentia2", "text summarization"]
review:
  expert: { by: "", date: "" }
  second: { by: "", date: "" }
status: draft
---

:::brief 三個團隊回報了不同的 EC2 瓶頸
一家研究實驗室在三個作業中使用同一通用執行個體系列：記憶體比對尖峰達 600 GiB，64 節點模擬大量時間花在節點間資料交換，狀態入口網站夜間安靜但在辦公時間突發高流量。容量工單要求為每個工作負載提供候選執行個體與可重複比較方案。
:::

## 透過代表性執行分類瓶頸

對於記憶體受限分析，追蹤尖峰記憶體、交換（swap）與執行時間，並為作業系統、平行程序與成長留出餘量。只增加 vCPU 無法保證資料裝得下。對於模擬，分別量測運算耗時與通訊等待耗時。

對於入口網站，量測突發期 p95 回應延遲與請求率，比較間歇高 CPU 與可能耗盡 CPU 積分的持續負載。若緩慢源自重連資料庫或等待下游 API，擴展 Web 機群只會增大相依壓力。

| 實測瓶頸 | 待評估類別 | 決策前檢查 |
|---|---|---|
| CPU 密集型編碼或分析 | 運算最佳化（C 系列） | 相同輸入耗時與可用 vCPU |
| 大型記憶體工作集 | 記憶體最佳化（R 或 X 系列） | 常駐記憶體、swap 與系統餘量 |
| 暫時高輸送本機工作區 | 支援 instance store 的儲存最佳化 | 本機資料消失時的復原方式 |
| GPU 或加速器推論 | 加速運算型（如 Inf2） | 模型與執行時期相容性、輸送與延遲 |
| 平均低 CPU 伴隨短突發 | 突發效能型（T 系列） | 積分餘額、基準與超額費用 |
| 緊耦合平行模擬 | 帶合適網路支援的 HPC EC2 | 節點間通訊耗時與置放可用性 |

EC2 執行個體類型反映系列、世代、屬性與規格。不要假設 x86 二進位檔案能原樣執行在基於 Arm 的 AWS Graviton 上，請測試建置與基準效能。例如 [AWS Inf2 執行個體頁面](https://aws.amazon.com/ec2/instance-types/inf2/) 介紹了面向文字摘要等推論負載的 AWS Inferentia2。

## 檢查文件記錄的執行個體容量

參照 [AWS CLI describe-instance-types 範例 1](https://docs.aws.amazon.com/cli/latest/reference/ec2/describe-instance-types.html#examples)，此唯讀命令為實驗室比較兩個 R7i 規格。

```bash
aws ec2 describe-instance-types --region eu-west-1 \
  --instance-types r7i.8xlarge r7i.24xlarge \
  --query 'InstanceTypes[].{Type:InstanceType,VCPUs:VCpuInfo.DefaultVCpus,MemoryMiB:MemoryInfo.SizeInMiB}' \
  --output json
```

輸出投影了文件容量。[R7i 規格](https://aws.amazon.com/ec2/instance-types/r7i/) 以 GiB 列出記憶體，乘以 1,024 即可與 CLI 的 MiB 比較。

```json
[
  {"Type": "r7i.8xlarge", "VCPUs": 32, "MemoryMiB": 262144},
  {"Type": "r7i.24xlarge", "VCPUs": 96, "MemoryMiB": 786432}
]
```

256 GiB 選項裝不下實測 600 GiB。768 GiB 選項在尖峰時留有 168 GiB 餘量。請核實正式環境並行尖峰、單次執行成本、目標 AZ 供給與配額。

## 依通訊與故障邊界選擇置放策略

叢集置放群組將緊耦合節點放在單一 AZ 內的高頻寬網路區段。Elastic Fabric Adapter（EFA）為受支援的 HPC 應用程式提供低延遲傳輸。請將檢查點保存在該 AZ 之外。

若模擬從 32 節點 80 分鐘縮短到 64 節點 50 分鐘，加速比為 1.6 倍，但消耗 3,200 節點分鐘對比 2,560 節點分鐘。將 EFA 帶來的通訊縮減另外記錄。

分散（spread）置放群組在區域內機架層級分佈下，每 AZ 每群組最多可將 7 台執行中執行個體放在不同機架。分割（partition）置放群組在分割間隔離機架，適合分散式資料系統。若需承受整個 AZ 遺失，請使用多 AZ。

## 測試入口網站對尖峰的回應

突發執行個體在高於基準時消耗 CPU 積分。Standard 模式下積分耗盡後效能受限於基準；Unlimited 模式下持續超基準可能產生超額費用。請在完整需求週期內觀察積分與延遲。

對於可預測的辦公時間尖峰，可提前排程擴容並搭配 target tracking。AWS Compute Optimizer 可作參考，但若觀測期漏掉季節性尖峰或缺少記憶體指標，請拒絕縮容建議。

在發行記錄中保留新舊類型、CPU 架構、軟體版本、映像、輸入大小與尖峰負載，並在兩套組態上重跑相同查詢。

:::exam-lens 區分規格、置放與彈性
依實測瓶頸選擇執行個體類別，針對通訊或隔離約束選擇置放與合適網路介面，針對波動需求使用彈性容量。變更後在目標區域使用相同測試資料驗證效能。
:::
