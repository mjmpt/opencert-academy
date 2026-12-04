---
id: saa-l-4.2
exam: saa-c03
lang: zh-hant
title: "成本最佳化運算：購買選項、Spot、Savings Plans 與適當規模調整"
summary: "如何透過在隨需、Savings Plans、保留執行個體與 Spot 之間做選擇、使用 Compute Optimizer 進行適當規模調整、採用 Graviton 與無伺服器架構，以及排程關閉非正式環境資源來降低 EC2 與容器運算成本。"
---

## 情境

一家線上零售商執行 120 台 EC2 執行個體，全數採用隨需（On-Demand）計費。正式環境的網頁伺服器全年無休地以大型執行個體類型執行，CPU 使用率約為 15%。夜間影像處理在一組每天閒置 20 小時的機群上執行。開發與測試環境在整個週末都持續運作。財務長要求架構團隊在本季將運算支出削減三分之一，同時不影響客戶網站的效能。

## 核心知識

### 購買選項

| 選項 | 承諾 | 折扣 | 最適合 |
|---|---|---|---|
| 隨需執行個體（On-Demand） | 無 | 無 | 短期、不可預測或新的工作負載 |
| Savings Plans (Compute) | 1 年或 3 年的每小時美元支出 | 顯著 | 跨 EC2、Fargate 與 Lambda 的穩定使用量，不限系列或區域 |
| Savings Plans (EC2 Instance) | 1 年或 3 年，單一區域內的單一執行個體系列 | 更高 | 特定系列的穩定使用量 |
| 保留執行個體（Standard、Convertible） | 1 年或 3 年，針對特定屬性 | 顯著 | 穩定的 EC2 與部分受管服務（例如 RDS） |
| Spot 執行個體 | 無 | 最高可達大幅折扣 | 可容錯、彈性且可中斷的工作 |
| 專用主機 / 專用執行個體 | 視方案而定 | 無（額外費用） | 授權或合規性需求 |

**Savings Plans** 會自動套用至符合條件的使用量，直到達到承諾的每小時金額為止。**Compute Savings Plans** 最具彈性：可跨執行個體系列、大小、作業系統與區域套用，並涵蓋 Fargate 與 Lambda。**保留執行個體（Reserved Instances，RI）**綁定執行個體屬性；**可轉換（Convertible）**RI 可進行交換。**容量保留（Capacity Reservations）**可保證特定可用區域中的容量，但本身不提供折扣；請將其與 Savings Plans 或 RI 搭配使用。

### Spot 執行個體

Spot 以大幅折扣使用閒置的 EC2 容量。AWS 可提前**兩分鐘發送中斷通知**來回收容量。Spot 適合批次作業、CI 建置、算圖、大數據與無狀態容器。請針對中斷進行設計：建立工作檢查點（checkpoint）、使用**混合執行個體的 Auto Scaling 群組**（隨需基礎容量加上 Spot）、分散在多個執行個體類型與可用區域，並使用容量最佳化（capacity-optimized）配置策略以降低中斷率。

### 適當規模調整

**AWS Compute Optimizer** 會分析 CloudWatch 指標，並為 EC2、Auto Scaling 群組、EBS、Lambda 與 ECS on Fargate 推薦更合適的執行個體類型與大小。請先進行適當規模調整再購買承諾方案，否則您會為浪費的資源做出承諾。安裝 CloudWatch 代理程式以收集記憶體指標，有助於改善建議準確度。

### 降低成本的架構選擇

- **Graviton**（Arm 架構）執行個體通常能為相容的工作負載提供更佳的性價比。
- **Auto Scaling** 依據需求匹配容量，而不是整天都以尖峰規模佈建。
- **無伺服器**服務（例如 Lambda 與 Fargate）依實際使用量計費；適合尖峰起伏大或低流量的工作負載。
- **容器**可在每台執行個體上打包更多工作負載。
- **排程**：使用 Instance Scheduler 或 EventBridge 規則，在非工作時間停止開發與測試執行個體。

### 費用可視性

使用 **Cost Explorer** 依服務、帳戶與標籤檢視使用情況、使用 **Savings Plans 建議**評估承諾規模、使用 **AWS Budgets** 設定警示，並啟用**成本配置標籤（cost allocation tags）**，讓每個團隊都能看到自己的成本。

## 實務運作方式

零售商的計畫：

```text
1. 可視性：啟用成本配置標籤（team、env）；依標籤檢視 Cost Explorer
2. 適當規模調整：Compute Optimizer -> 網頁層 m5.2xlarge（CPU 15%）-> 經負載測試後改為 m7g.large (Graviton)；
   Auto Scaling 最小 4、最大 16、目標追蹤 50% CPU
3. 承諾方案：適當規模調整後，為穩定基準購買 1 年期 Compute Savings Plan
   （約為調整規模後隨需支出的 70%）
4. Spot：影像處理機群改為採混合執行個體原則的 Auto Scaling 群組，
   OnDemandBaseCapacity 0、Spot 橫跨 6 種執行個體類型、capacity-optimized；作業檢查點存至 S3
5. 排程：開發/測試執行個體於平日 19:00 停止、07:00 啟動；週末關閉
6. 追蹤：每月在 Cost Explorer 檢視節省成效；Budgets 於達到目標 80% 時發出警示
```

批次機群的混合執行個體原則片段：

```text
"MixedInstancesPolicy": {
  "InstancesDistribution": {
    "OnDemandBaseCapacity": 0,
    "OnDemandPercentageAboveBaseCapacity": 0,
    "SpotAllocationStrategy": "capacity-optimized"
  },
  "LaunchTemplate": {
    "Overrides": [ {"InstanceType":"c6i.xlarge"}, {"InstanceType":"c6a.xlarge"},
                   {"InstanceType":"c7g.xlarge"}, {"InstanceType":"m6i.xlarge"} ]
  }
}
```

### 粗略節省計算

如果網頁層的隨需費用為每月 40,000 美元，且適當規模調整將其減半至 20,000 美元，接著購買涵蓋其中 70%（14,000 美元）的 Savings Plan，假設折扣為 30%，即可再節省約 4,200 美元。為批次機群使用 Spot 以及排程關閉開發/測試環境還能帶來更多節省。順序很重要：先適當規模調整，再做出承諾，接著最佳化剩餘部分。

### 監控承諾使用情況

承諾方案唯有被實際使用才能省錢。請監控 **Savings Plans 使用率（utilization）**與**涵蓋率（coverage）**報表。使用率低代表您承諾過多；涵蓋率低代表您可以增加承諾。每季檢視一次，並將新的承諾與計畫中的遷移對齊，以免對即將淘汰的執行個體系列做出承諾。

### 容器與無伺服器成本

對於容器而言，**ECS 與 EKS on EC2** 讓您可以使用 Savings Plans、Spot 容量提供者以及裝箱（bin packing）以填滿執行個體；**Fargate** 免除了執行個體管理，並支援用於可中斷任務的 **Fargate Spot**，且 Compute Savings Plans 也涵蓋 Fargate。對於 Lambda，成本取決於請求次數、執行時間與記憶體大小；增加記憶體有時能更快完成執行並降低總成本，因此請以實際測量結果進行微調。若 Lambda 函式以高流量持續執行，改用容器可能會更便宜。請依據使用模式選擇模型：穩定高負載適合搭配承諾方案的執行個體，尖峰起伏大或低負載則適合無伺服器架構。

### 維持節省成效的治理

當沒有人負責時，節省成效就會逐漸流失。請每月依標籤向每個團隊提供成本報表、為每個帳戶設定 AWS Budgets 並向擁有者發送警示，並使用 AWS Organizations 服務控制原則或標籤原則，要求新資源必須加上成本配置標籤。每月簡短檢視前十大成本變動，能及早發現新的浪費，例如被遺忘的負載測試機群或為展示而啟動的過大執行個體。

## 常見誤區

- **在適當規模調整前就購買保留執行個體或 Savings Plans。**
- **在沒有備援的情況下於 Spot 上執行具狀態、對中斷敏感的工作負載。**
- **使用單一 Spot 執行個體類型**，這會增加中斷風險。
- **讓非正式環境全天候 24/7 運作。**
- **對相容的工作負載忽略 Graviton。**
- **沒有設定標籤**，導致沒有團隊為自己的成本負責。

## 考試重點

- 為工作負載選擇隨需、Savings Plans、保留執行個體、Spot 或專用選項。
- 設計可容忍中斷的 Spot 架構。
- 使用 Compute Optimizer 進行適當規模調整並搭配 Auto Scaling。
- 使用無伺服器、容器、Graviton 與排程來降低運算成本。

## 總結

- 先適當規模調整，再針對穩定使用量透過 Savings Plans 或 RI 做出承諾。
- Spot 為可中斷且具彈性的工作負載提供大幅折扣。
- Compute Savings Plans 在跨服務與區域方面提供最高的彈性。
- 排程關閉非正式環境資源，並對變動負載使用 Auto Scaling。
- 追蹤承諾方案的使用率與涵蓋率。
