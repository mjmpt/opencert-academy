---
id: saa-l-4.2
exam: saa-c03
exam_version: "exam guide revision 1.1 (2026-10-29)"
objective_ids: [saa-4.2]
lang: zh-hant
title: "成本最佳化運算：購買選項、Spot、Savings Plans 與適當規模調整"
summary: "依量測的需求概況選擇 EC2 購買方式，並區分價格承諾與容量保證。"
origin: ai-draft
sources:
  - url: https://docs.aws.amazon.com/savingsplans/latest/userguide/plan-types.html
    title: "AWS Savings Plans types"
    checked: 2026-12-23
    expect: ["compute savings plans", "ec2 instance savings plans", "fargate"]
  - url: https://docs.aws.amazon.com/savingsplans/latest/userguide/ce-sp-usingPR.html
    title: "Using the Savings Plans utilization report"
    checked: 2026-12-23
    expect: ["utilization", "commitment"]
  - url: https://docs.aws.amazon.com/cli/latest/reference/ce/get-savings-plans-utilization.html
    title: "AWS CLI reference: get-savings-plans-utilization"
    checked: 2026-12-23
    expect: ["--time-period", "usedcommitment"]
  - url: https://docs.aws.amazon.com/AWSEC2/latest/UserGuide/spot-instance-termination-notices.html
    title: "Spot Instance interruption notices"
    checked: 2026-12-23
    expect: ["two minutes", "hibernation"]
  - url: https://docs.aws.amazon.com/AWSEC2/latest/UserGuide/ec2-reserved-instances.html
    title: "Reserved Instances for Amazon EC2 overview"
    checked: 2026-12-23
    expect: ["billing discount", "reserved instances"]
  - url: https://docs.aws.amazon.com/AWSEC2/latest/UserGuide/ec2-capacity-reservations.html
    title: "Amazon EC2 On-Demand Capacity Reservations"
    checked: 2026-12-23
    expect: ["availability zone", "capacity reservation"]
  - url: https://docs.aws.amazon.com/compute-optimizer/latest/ug/what-is-compute-optimizer.html
    title: "What is AWS Compute Optimizer?"
    checked: 2026-12-23
    expect: ["recommendations", "utilization metrics"]
review:
  expert: { by: "", date: "" }
  second: { by: "", date: "" }
status: draft
---

:::brief 三種運算工作負載出現在同一張帳單
一家出版商整週都執行 EC2 網頁機群，推出新書時會增加工作程序，並執行可從 checkpoint 重新開始的轉碼工作。它的 staging 機群在沒有人使用的夜間也持續運作。財務部詢問哪些支出適合承諾，哪些成本可以隨需求下降。營運工單要求證明，任何變更後，上線流量與轉碼期限仍可維持。
:::

## 改變購買方式前先量測基準需求

依工作負載列出每小時與每月使用量。將穩定且符合條件的運算需求與可變用量分開。使用 AWS Compute Optimizer 建議與 CloudWatch 資料找出規模過大的資源。務必檢查指標與觀察期間。執行個體的月平均利用率低，不代表規模錯誤，因為它可能必須服務每小時一次、僅持續一小時的尖峰。用實際請求組合收集尖峰期間的延遲、輸送量與資源壓力。先調整工作負載規模，再提出涵蓋團隊預期持續保留資源的承諾。

如果 staging 機群只在排定的工作時段提供服務，請檢查自動啟停時間，並指定例外狀況的負責人。停止 EC2 執行個體可以暫停執行個體運算費用，但 EBS volume 等其他資源仍會計費。Staging 可能仍須執行夜間批次或測試。確認排程允許這些工作，記錄時區，並驗證關鍵測試可準時執行。另行檢查孤立儲存與其他資源。

| 需求或限制 | 選項 | 驗證內容 |
|---|---|---|
| 不確定或短期運算 | On-Demand | 實際每小時使用量，以及是否形成固定基準 |
| 使用量可預測，但可能更換執行個體系列或 Region | Compute Savings Plans | 符合條件的支出，以及每小時承諾的使用率 |
| 同一 Region 內穩定使用某個 EC2 family | EC2 Instance Savings Plans | 執行個體範圍是否吻合，以及預定遷移是否會改變基準 |
| 既有 EC2 承諾可涵蓋相符組態 | 適用的 EC2 Reserved Instance | 帳務屬性，以及是 Regional 還是 zonal |
| 可容忍中斷的工作程序 | EC2 Spot Instances | Checkpoint 復原與容量多樣性 |
| 需要在單一 AZ 保證特定 EC2 屬性的可用容量 | 相符的 On-Demand Capacity Reservation | 可用容量、放置位置與復原需求 |

## 區分折扣與容量預留

Compute Savings Plans 會在合約期間依每小時支出承諾，涵蓋符合條件的 EC2、Fargate 與 Lambda 用量。EC2 Instance Savings Plans 的適用範圍是選定的執行個體 family 與 Region。使用量符合條款時，方案可套用折扣費率。如果符合條件的使用量下降，承諾中未使用的部分仍會產生費用。先以出版商在低需求時段預期維持的基準進行試算，再比較新書上市期間以 On-Demand 費率計費的部分。也要將可能跨執行個體 family 或 Region 的遷移納入預測。

Savings Plans 會將費率套用到符合條件的用量。如果出版商在復原情境中必須於特定 EC2 組態啟動，請另外預留實際 AZ 容量。On-Demand Capacity Reservation 是具有特定執行個體屬性的容量機制。EC2 Zonal Reserved Instance 可為相符範圍包含容量預留，而 Regional Reserved Instance 提供帳務優惠，但不會在特定 AZ 預留容量。採用某機制來滿足另一機制的目標前，先確認目前帳戶承諾、可用性需求與執行個體比對規則。

在訓練試算中，假設團隊考慮每小時承諾 10 個貨幣單位，某小時按 Savings Plans 費率使用 9.8。使用率是 98%，但這不表示符合條件的總用量中有多少比例獲得折扣。Coverage 才回答後者。承諾使用率高，仍可能同時有大量符合條件的用量按 On-Demand 費率計費。追蹤兩種報表，並將依工作負載分類的用量假設與估算一併保存。團隊可以選擇較小的基準，並刻意接受未涵蓋的尖峰用量。

## 讀取實際報告期間的使用率

[Savings Plans 使用率指南](https://docs.aws.amazon.com/savingsplans/latest/userguide/ce-sp-usingPR.html) 說明百分比的計算方式。[AWS CLI 使用率參考](https://docs.aws.amazon.com/cli/latest/reference/ce/get-savings-plans-utilization.html) 定義時間範圍與回應欄位。以下唯讀查詢會投影訓練報告期間的彙總值。請使用成本報告帳戶與已獲 Cost Explorer 授權的 profile。將日期範圍更新為 API 支援回溯範圍內已完成的期間。開始日期包含在內，結束日期不包含在內。

```bash
aws ce get-savings-plans-utilization \
  --time-period Start=2026-12-01,End=2026-12-08 \
  --query 'Total.Utilization.{Used:UsedCommitment,Unused:UnusedCommitment,Percent:UtilizationPercentage}' \
  --output json
```

記錄所選帳戶資料是否包含其他團隊與所有適用 AWS 服務。即使彙總數字看起來健康，網頁工作負載也可能已縮小，另有服務支出使用了剩餘承諾。審查時確認承諾實際涵蓋的內容，以及其用量是否預期會持續。用相同報表範圍比較連續期間。此實驗室查詢只讀取數據，不會建立、購買或修改價格承諾。

## 演練 Spot 中斷並量測每項結果成本

對可停止並恢復的轉碼工作使用 Spot。將 checkpoint 儲存在耐久儲存，並驗證替代執行個體可以讀取。排程允許時，優先選取多種相容執行個體類型與容量集區，避免某個集區中斷就讓整個佇列停擺。EC2 通常會在停止或終止 Spot 執行個體前兩分鐘發出通知。若選擇該中斷行為，休眠會立即開始。Checkpoint 政策不應仰賴警告能及時送達。

在訓練執行中，模擬轉碼工作進行到一半時失去一個工作程序。確認下一個工作程序從最後一個 checkpoint 恢復，並產生與未中斷工作相同的完成輸出。量測重做工作的時間，以及工作等待另一個工作程序的時間。單位費率較低，但若反覆重啟使工作無法符合期限，仍不是好選擇。對無法容忍中斷的請求或工作，保留適當的穩定容量。

遷移至 AWS Graviton 前，先測試應用程式架構與建置相依性，再估算節省。遷移至 Lambda 或 Fargate 時，使用相同工作負載比較實際時間或執行期間、資源、請求數與容量需求。把服務目標與變更時段納入比較。若估算能與已完成的代表性工作負載及其用量核對，成本預測才有參考價值。

:::exam-lens 比對可預測使用量、中斷容忍度與容量需求
將實際穩定使用量與商業承諾比較。工作可重啟時使用 Spot，並實際量測中斷後的行為。若情境需要特定 AZ 的 AWS 容量，請明確檢查適用的容量保證機制。
:::

## 依合約日期檢查採購決策

記錄目前應用程式的退場日期、任何預定遷移，以及財務團隊預期核准的日期。預測重疊期間的涵蓋用量。舊環境退場後，重新計算預期使用率，避免暫時的遷移尖峰左右多年期承諾。即使財務承諾有所調整，仍要記下需要容量預留的需求。
