---
id: clf-l-1.4
exam: clf-c02
exam_version: "exam guide revision 1.3 (2026-10-29), latest on the revisions page"
objective_ids: [clf-1.4]
lang: zh-hant
title: "雲端經濟學：固定與可變成本、授權與 right-sizing"
summary: "遷往 AWS 後預算會有哪些變化、哪些成本會消失、授權選擇如何影響帳單，以及為何 right-sizing、自動化與受管服務能夠節省費用。"
origin: ai-draft
sources:
  - url: https://docs.aws.amazon.com/whitepapers/latest/how-aws-pricing-works/key-principles.html
    title: "Key principles (How AWS Pricing Works whitepaper)"
    checked: 2026-11-24
    expect: ["three fundamental drivers of cost with aws: compute, storage, and outbound data transfer"]
  - url: https://docs.aws.amazon.com/whitepapers/latest/aws-overview/six-advantages-of-cloud-computing.html
    title: "Six advantages of cloud computing (Overview of Amazon Web Services whitepaper)"
    checked: 2026-11-24
    expect: ["Trade fixed expense for variable expense"]
  - url: https://docs.aws.amazon.com/AWSEC2/latest/UserGuide/instance-purchasing-options.html
    title: "Amazon EC2 billing and purchasing options (Amazon EC2 User Guide)"
    checked: 2026-11-24
    expect: ["Dedicated Hosts"]
  - url: https://docs.aws.amazon.com/pricing-calculator/latest/userguide/what-is-pricing-calculator.html
    title: "What is AWS Pricing Calculator? (AWS Pricing Calculator User Guide)"
    checked: 2026-12-24
    expect: ["cost estimates"]
  - url: https://docs.aws.amazon.com/AWSEC2/latest/UserGuide/dedicated-hosts-overview.html
    title: "Amazon EC2 Dedicated Hosts and license eligibility (AWS documentation)"
    checked: 2026-12-24
    expect: ["per-socket, per-core, or per-VM", "subject to your license terms"]
review:
  expert: { by: "", date: "" }
  second: { by: "", date: "" }
status: draft
---

:::brief CFO 提出的五年期 TCO 挑戰
一家製造業將五年期地端硬體預算與 AWS Pricing Calculator 估算並排放置。CFO 懷疑雲端估算遺漏了隱藏項目，並詢問既有的按核心資料庫授權能否遷往 AWS。要給出誠實的財務答覆，必須比較完整的 **Total Cost of Ownership (TCO)**，理解 AWS 的**三大基本成本驅動因素**，在 **BYOL** 與 **License Included** 之間做出正確選擇，並套用 **right-sizing** 與**自動化**。
:::

## AWS 成本的三大基本驅動因素與 TCO

根據 *How AWS Pricing Works* 白皮書，**AWS 成本的三大基本驅動因素**主導了幾乎每份帳單：**運算（compute）**、**儲存（storage）**與**出站資料傳輸（outbound data transfer）**（來自網際網路的入站資料傳輸通常免費）。

比較地端 IT（**固定成本 / CapEx**）與 AWS（**可變成本 / OpEx**）時，請對比完整的 **Total Cost of Ownership (TCO)**，而非將單純的伺服器發票直接對比完整雲端帳單：

| 成本項目 | 地端環境（常隱藏於硬體報價之外） | 在 AWS 上 |
|---|---|---|
| **伺服器與儲存陣列** | 前期 CapEx 採購 + 每 4 年更新週期 | 包含於隨用隨付的運算與儲存單價 |
| **電力、冷卻、機櫃空間與實體安全** | 持續電費、代管租金、門禁與保全費用 | 包含於 AWS 基礎設施定價 |
| **硬體維護與人力支出** | 維護合約與團隊維護實體設備的工時 | AWS 營運實體基礎設施；客戶仍負責工作負載維運與支援 |
| **OS/DB 修補程式與備份** | 取決於內部團隊與支援合約 | EC2 由客戶管理客體 OS；受管服務邊界依產品而異；RDS 仍需選擇備份保留並測試還原 |
| **出站資料傳輸** | 取決於電信商與專線合約 | 出站至網際網路或跨 Region 流量依服務、路徑與免費額度計費 |

## 授權策略：BYOL 對比 License Included 與 Dedicated Hosts

| 授權選項 | 運作方式 | 適用時機 |
|---|---|---|
| **Bring Your Own License (BYOL)** | 在 AWS 重複使用符合條件的既有軟體授權；**Amazon EC2 Dedicated Hosts** 暴露實體插槽與核心以滿足按插槽或核心授權條款 | 擁有支援雲端遷移或 Dedicated Host 條款的既有企業授權 |
| **License Included** | 符合條件的軟體授權（如特定 EC2 AMI 上的 Windows Server）直接併入服務費用 | 適合工作負載時選用，並確認計費單位與另行授權的產品 |

## 讓雲端帳單保持精簡的三大營運槓桿

1. **Right-sizing**：量測真實 CPU 與記憶體使用率，而非 1:1 照搬過大的地端伺服器規格。運用 **AWS Compute Optimizer** 與 **AWS Cost Explorer** 建議平滑縮小未充分利用的執行個體。
2. **排程與自動化**：在夜間與週末自動停止非正式開發/測試執行個體（約可減半執行時間），並以 **AWS CloudFormation** 在專案閒置時徹底移除暫時環境。
3. **受管與無伺服器服務**：綜合比較 AWS 帳單與客戶投入工時。Amazon RDS 可降低資料庫管理負擔，AWS Fargate 與 AWS Lambda 可免去維護底層客體主機，但團隊仍須驗證復原能力並計入保留資源費用。

```text
製造業五年期 TCO 彙總（規劃單位）：
- 地端總計（硬體 + 儲存 + 電力/空間 + 維護合約 + 硬體人力）：1,200
- AWS 經 right-sizing 總計（穩態運算 + 夜間停機開發 + 儲存 + 出站 + RDS）：850
- 關鍵行動：4 週利用率分析、BYOL 與 RDS License Included 比較、每月檢視 Compute Optimizer
```

## 依據明確假設建立估算

CFO 應能重現估算過程，而非只收到一個孤立的月度總額。以下練習費率僅為本課虛構規劃數值，並非 AWS 官方牌價或區域報價。真實估算應於 AWS Pricing Calculator 中填入所選 Region、作業系統、執行個體系列、儲存設定、傳輸目的地、支援方案與適用折扣。

假設 Web 層有 2 台基礎執行個體每月運作 730 小時，並在計畫尖峰時段增加 6 台執行個體運作 90 小時。若以每執行個體小時 0.10 規劃美元計算，運算費用為 (2 × 730 + 6 × 90) × 0.10 = 200 規劃美元。若團隊誤讓全部 8 台全天候運作，同樣單價下則為 8 × 730 × 0.10 = 584 規劃美元，僅此單行便相差 384 規劃美元。再加上 2,000 GB-月儲存（40 規劃美元）與 500 GB 出站傳輸（25 規劃美元），簡化小計為 265 規劃美元。五年期比較切勿只把淡季單月乘以 60 當作 TCO，而應建立包含成長、季節尖峰、非正式環境排程、資料保留與出站流量的完整模型。

## 將運算購買承諾與工作負載風險匹配

購買選項改變符合條件運算用量的單價，本身不會提高應用可靠性。需求不明時可由 On-Demand 起步；待 Cost Explorer 呈現穩定小時基準且可承擔一年或三年承諾時，再評估 Savings Plans。Compute Savings Plan 跨 EC2、Fargate 與 Lambda 具備彈性；EC2 Instance Savings Plan 綁定單一系列與 Region；Reserved Instances 綁定一致的 EC2 配置與期限。Spot 容量僅適合可容忍中斷的任務（如支援檢查點的轉碼批次）。

:::predict 先預測再查看：一家公司擁有嚴格綁定在**實體伺服器插槽與核心**上的舊版資料庫授權。哪一種 Amazon EC2 購買選項可讓其合法於 AWS 套用 **Bring Your Own License (BYOL)**？
**Amazon EC2 Dedicated Hosts。** 專用主機為您的帳戶提供實體伺服器的獨占使用權及插槽與核心可見性，可滿足伺服器綁定型 BYOL 的技術要求。請務必由授權負責人確認實際條款允許計畫用法。
:::

:::warning 雲端經濟學常見陷阱
- **1:1 照搬地端伺服器規格**：實體伺服器按多年尖峰採購，應先量測真實負載再執行 right-sizing。
- **遺漏出站資料傳輸**：向網際網路傳送大型檔案或影片是 AWS 三大核心成本驅動因素之一。
- **在 TCO 中漏計硬體人力時間**：兩名工程師每週花一半時間維護硬體，等同於在地端基準中隱藏了一份全職薪資。
:::

:::exam-lens CLF-C02 第 1 域（clf-1.4）檢查點
- 熟記 **AWS 成本三大基本驅動因素**：**運算（compute）**、**儲存（storage）**與**出站資料傳輸（outbound data transfer）**（入站通常免費）。
- 比較地端 CapEx 與 AWS OpEx 時必須計算完整 **TCO**（電力、冷卻、空間、維護合約、硬體人員工時）。
- 將綁定實體插槽/核心的 **BYOL** 直接對應至 **Amazon EC2 Dedicated Hosts**，並與 **License Included** 區分。
- 記住 **AWS Compute Optimizer**、**right-sizing**、夜間停機排程、**CloudFormation** 移除暫時環境與受管服務皆為核心降本槓桿。
:::
