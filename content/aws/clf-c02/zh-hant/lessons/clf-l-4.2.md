---
id: clf-l-4.2
exam: clf-c02
exam_version: "exam guide revision 1.3 (2026-10-29), latest on the revisions page"
objective_ids: [clf-4.2]
lang: zh-hant
title: "AWS 帳單控制：估算、警報、分析與分攤"
summary: "了解如何選用 Pricing Calculator 進行規劃、Budgets 設定門檻警報、Cost Explorer 進行分析，以及啟用成本分攤標籤以進行跨帳戶成本分攤。"
origin: ai-draft
sources:
  - url: https://docs.aws.amazon.com/cost-management/latest/userguide/budgets-managing-costs.html
    title: "Managing your costs with AWS Budgets (AWS documentation)"
    checked: 2026-12-24
    expect: ["actual", "forecasted", "budgeted amount"]
  - url: https://docs.aws.amazon.com/cost-management/latest/userguide/ce-what-is.html
    title: "Analyzing your costs and usage with AWS Cost Explorer (AWS documentation)"
    checked: 2026-12-24
    expect: ["view and analyze your costs and usage", "forecasted costs"]
  - url: https://docs.aws.amazon.com/cost-management/latest/userguide/pricing-calculator.html
    title: "Generating estimates with Pricing Calculator (AWS documentation)"
    checked: 2026-12-24
    expect: ["estimate your planned cloud costs", "purchase commitments"]
  - url: https://docs.aws.amazon.com/cost-management/latest/userguide/budgets-controls.html
    title: "Configuring budget actions (AWS documentation)"
    checked: 2026-12-24
    expect: ["run an action on your behalf", "manual approval"]
  - url: https://docs.aws.amazon.com/awsaccountbilling/latest/aboutv2/activating-tags.html
    title: "Activating user-defined cost allocation tags (AWS documentation)"
    checked: 2026-12-24
    expect: ["management account", "up to 24 hours"]
  - url: https://docs.aws.amazon.com/awsaccountbilling/latest/aboutv2/consolidated-billing.html
    title: "Consolidated billing for AWS Organizations (AWS documentation)"
    checked: 2026-12-24
    expect: ["consolidated billing"]
  - url: https://docs.aws.amazon.com/hands-on/latest/control-your-costs-free-tier-budgets/control-your-costs-free-tier-budgets.html
    title: "Control Your AWS Costs (AWS tutorial)"
    checked: 2026-12-24
    expect: ["Monthly cost budget", "budgeted amount"]
  - url: https://aws.amazon.com/terms/
    title: "AWS Site Terms"
    checked: 2026-12-24
    expect: ["CC-BY-SA-4.0"]
  - url: https://docs.aws.amazon.com/aws-certification/latest/cloud-practitioner-02/cloud-practitioner-02-domain4.html
    title: "CLF-C02 exam guide, Domain 4: Billing, Pricing, and Support"
    checked: 2026-12-24
    expect: ["billing", "budget", "cost management"]
  - url: https://docs.aws.amazon.com/cli/latest/reference/budgets/describe-budget.html
    title: "AWS CLI reference: describe-budget"
    checked: 2026-12-24
    expect: ["--account-id", "--budget-name"]
review:
  expert: { by: "", date: "" }
  second: { by: "", date: "" }
status: draft
---

:::brief 研究補助計畫的費用驚喜
一所大學為各自的研究補助計畫設置了三十個 AWS 成員帳戶。某個連假過後，其中一個實驗室發現一項實驗性 GPU 工作跑得比預期久。財務單位需要估算擬議替換架構的成本、在超支前通知實驗室、在月底結帳後解釋帳單差異，並將支出分攤至各筆補助計畫。每一個問題都需要不同的工具。校方希望進行唯讀審查並提供安全的訓練導覽；本課程期間不應建立任何真實預算、附加自動化動作或變更帳戶帳單設定。
:::

## 在每個帳單階段選用正確工具

| 工單中的問題 | 工具 | 提供什麼 | 不會做什麼 |
|---|---|---|---|
| 「這套規劃中的架構大概會花多少錢？」 | **AWS Pricing Calculator** | 依據所選服務、Region、用量、折扣與購買假設產生的模型估算。 | 不會顯示帳戶的實際發票，也不保證實際用量。 |
| 「實際或預測成本是否正在逼近門檻？」 | **AWS Budgets** | 成本、用量、預留與 Savings Plans 門檻，並提供警報與選用的預算動作。 | 預算不是硬性支出上限，通知可能發生在更多用量持續累積之後。 |
| 「上個月的金額變化是由哪個帳戶、服務、Region 或標籤帶動的？」 | **AWS Cost Explorer** | 用於成本與用量資料的互動式檢視、篩選、分組、趨勢與預測。 | 它不是用來發送預算門檻通知的工具。 |
| 「哪些明細資料可供內部成本分攤？」 | **AWS Cost and Usage Report (CUR) 或 Data Exports** | 交付可供報表與分析使用的詳細帳單與用量資料。 | 無法取代設定預算或選擇門檻。 |
| 「帳戶是如何分組並統一計費的？」 | **AWS Organizations** | 成員帳戶、組織單位（OU）、合併帳單與原則護欄。 | 合併帳單不會將成員帳戶的資源或權限合併在一起。 |
| 「這項資源的費用份額屬於哪筆補助計畫？」 | **成本分攤標籤或帳戶標籤** | 經過啟用的成本維度，用於將符合條件的帳單紀錄分組。 | 普通的資源標籤不會自動成為有效的帳單維度。 |

在提出變更申請前請使用 Pricing Calculator；在用量累積期間使用 Budgets；在帳單資料集更新後使用 Cost Explorer 調查；當財務部門需要詳細資料列自建報表時使用 CUR 或 Data Exports。組織可以同時使用以上所有工具，但各自服務於不同的決策。

## 佈建前先進行估算

該實驗室申請替換一組包含資料庫、儲存與對外資料傳遞的運算叢集。估算人員應記錄 Region、執行個體系列與數量、預期運作時數、儲存容量、資料傳輸量，以及任何規劃中的 Savings Plan 或 Reserved Instance 涵蓋率，再將估算連結與輸入假設附在架構工單中。第二位審查者須核對估算是否涵蓋每一項服務，以及合約期限或承諾假設是否符合提案內容。

估算是一種模型而非實際發票。實際用量可能與預測不同、價格與折扣可能調整，建模架構也可能遺漏資料搬移、支援或軟體授權費用。比較替代方案時，請一次只調整一個假設：例如改用較小執行個體、縮短執行時程、更換儲存層級或導入運算承諾。若某個方案看起來比較便宜，只因為估算時漏掉了資料庫 I/O 或網際網路傳出流量，該提案就不完整。請保留已儲存的連結與假設表，以便日後能在相同範圍下與 Cost Explorer 報表比對。

## 將預算設定為警報控制項

官方教學示範了 **Use a template (simplified)** 路徑與 **Monthly cost budget** 範本。學習者可以在不送出表單的前提下檢視下方的真實控制項。示範數值與電子郵件地址皆來自原始教學圖片，僅供說明用途，請勿直接複製到 AWS 帳戶中。畫面預設的 **\$100.00** 數值不是支出上限、不是補助額度，也不是核准支出的金額；此教學截圖顯示在實際花費 85%、實際花費 100% 以及預測花費 100% 時觸發警報。請特別區分：下方截圖的 **\$100.00** 範本僅為官方教學的圖示範例，與後文 CLI 範例中虛構的 **\$2,000**（`"Amount": "2000"`）預算資料毫無關聯。

這段訓練導覽一次只標示一個控制項：先檢視簡化範本路徑，接著檢視每月成本範本，再看預算金額欄位與警報摘要。說明僅止於閱讀表單。在真實組織中，經授權的帳單管理員必須在儲存前定義範圍、正確收件人、成本篩選條件、通知門檻與任何核准的自動化動作。財務警報可以鎖定單一帳戶、服務、標籤或其他受支援維度；訓練截圖展示的是涵蓋所有服務，因此真實的補助預算必須明確驗證其預期範圍是否正確。

```oca-walkthrough
{
  "id": "clf-l-4-2-monthly-budget-template",
  "mode": "screen",
  "platform": "AWS Billing and Cost Management: AWS Budgets",
  "title": "閱讀每月成本預算範本（不送出表單）",
  "trademark": "Screenshots originate in the AWS Control Your AWS Costs tutorial. Crops remove the console header and vendor marks and are adapted under CC BY-SA 4.0. Copyright Amazon Web Services. AWS and AWS Budgets are trademarks of Amazon.com, Inc. or its affiliates. OpenCert Academy is independent of AWS.",
  "steps": [
    {
      "label": "檢視簡化範本路徑",
      "img": "/static/course/clf-c02/budget-template-type.webp",
      "alt": "已選取 Use a template simplified 選項的預算設定畫面",
      "hotspots": [{"x": 2.31, "y": 13.55, "w": 47.06, "h": 17.29}],
      "note": "閱讀目前選取的 Use a template (simplified) 選項。此導覽僅供視覺檢視，不會建立或儲存任何預算。"
    },
    {
      "label": "找到 Monthly cost budget",
      "img": "/static/course/clf-c02/budget-template-type.webp",
      "alt": "在 AWS 預算範本中選取 Monthly cost budget 範本",
      "hotspots": [{"x": 50.63, "y": 58.64, "w": 47.06, "h": 17.52}],
      "note": "Monthly cost budget 範本適用於週期性的每月成本目標。在此圖片中選取它並不是真實帳戶操作。"
    },
    {
      "label": "閱讀金額欄位",
      "img": "/static/course/clf-c02/budget-template-alerts.webp",
      "alt": "顯示示範數值 100.00 的預算金額欄位",
      "hotspots": [{"x": 2.31, "y": 40.84, "w": 62.71, "h": 6.30}],
      "note": "畫面顯示的 100.00 只是來自教學的示範數值。它不是支出上限，也不構成授權消費。"
    },
    {
      "label": "檢視預設警報門檻",
      "img": "/static/course/clf-c02/budget-template-alerts.webp",
      "alt": "顯示實際與預測警報門檻的摘要資訊",
      "hotspots": [{"x": 2.42, "y": 82.63, "w": 95.06, "h": 13.74}],
      "note": "範本摘要顯示在實際花費達到 85% 與 100%，以及預測花費達到 100% 時觸發通知。通知並不是硬性停損。"
    }
  ]
}
```

### 設定警報並維持正式環境邊界明確

針對已核准的研究補助計畫，財務團隊可能會檢視在每月目標達到 70% 時發送實際成本警報，並在預測達到 90% 時發送預測警報。這些門檻屬於政策選擇而非 AWS 全域預設值。預測功能需要足夠的歷史用量資料，且會隨新用量持續變動。預算資料並非即時更新，因此通知前後仍可能繼續產生支出。專案雖然可以設定預算動作（budget action），但這需要專屬角色、明確目標與正式原則決策；部分動作可能會套用限制性 IAM 原則或鎖定特定 EC2／RDS 資源，絕不該隨意放進訓練範例。

核准之前，請驗證付款帳戶或目標帳戶範圍、補助篩選條件、電子郵件訂閱與門檻類型。正向驗收檢查是已儲存預算的範圍與收件人完全符合已簽核的變更工單，且主控台顯示預期的成本類型與週期。負向檢查則是在 Cost Explorer 中搜尋同一筆補助，確認尚未啟用的標籤不會被誤當成有效的成本分攤維度。如果收件人錯誤，或預算誤涵蓋了所有帳戶而非單一補助，請在儲存前立即停下來修正設計。

## 讀回已儲存的預算（獨立的 \$2,000 CLI 模擬範例）

在經授權的訓練帳戶中，下列唯讀查詢會檢查具名預算並回報其設定週期與金額。此處的帳戶 ID、回應內容與 **\$2,000**（`"Amount": "2000"`）上限皆為獨立的 CLI 模擬資料，與上方截圖中的 **\$100.00** 教學示範值並無關聯。此範例中的金額屬於已設定的門檻。請另行驗證篩選條件與通知設定，再將預算名稱與審查日期記錄在補助工單中。

```bash
aws budgets describe-budget \
  --account-id 111122223333 \
  --budget-name research-training-monthly \
  --query 'Budget.{Name:BudgetName,Limit:BudgetLimit,Period:TimeUnit}' \
  --output json
```

```json
{
  "Name": "research-training-monthly",
  "Limit": {"Amount": "2000", "Unit": "USD"},
  "Period": "MONTHLY"
}
```

## 分析支出並跨帳戶進行分攤

當月份資料更新後，校方會在 Cost Explorer 中依服務與關聯帳戶分組，並篩選該研究標籤。接著比較本月與前月差異、檢查日期粒度，確認 GPU 支出增加是來自規劃中的實驗還是被遺忘的工作節點。Cost Explorer 支援視覺化分析與預測；財務分析師則可透過 CUR 或 Data Exports 取得詳細資料列並搭配獨立的 Athena 報表。請保存報表篩選條件與日期範圍，讓其他審查者能夠重現結果。

在 AWS Organizations 中，管理帳戶負責控制合併帳單並檢視成員帳戶成本。即使帳單合併結算，各帳戶依然是獨立的安全與資源邊界。組織可以將帳戶放入組織單位（OU）並使用 Service Control Policies (SCP) 作為最大權限護欄，但 SCP 既不是發票也不是標籤。切勿宣稱對 OU 貼標籤就會自動把個別資源費用依專案分攤。

若要使用使用者自訂的成本分攤標籤，各團隊必須先在受支援的資源上套用一致的鍵值（例如 `grant-id` 與 `project`），再由組織的管理帳戶於 Billing and Cost Management 中啟用確切的標籤鍵。獨立帳戶可以自行執行啟用；但組織中的成員帳戶無法從自己的帳單檢視啟用整個組織的資源成本分攤標籤。貼上標籤後可能需要一段時間才會出現，啟用後也須等待後續成本資料更新才會反映在報表中。請注意大小寫差異：`GrantId` 與 `grantid` 屬於不同的鍵。帳戶標籤則是另一項獨立的成本分攤維度，可涵蓋不易對應到單一資源標籤的帳戶層級費用。

啟用標籤並不會重寫過去的發票。如果實驗室在星期一貼上 `grant-id=marine-2026`、稍後才啟用並在星期二查詢報表，在帳單檢視更新之前仍可能看不到近期費用。負責人應確認標籤已處於啟用狀態，並等待下一次成本資料更新；下一份報表便會將符合條件的用量依確切值分組。對於更早之前的月份，請改用文件化的對照表或帳戶維度，切勿暗示啟用標籤會自動回填所有歷史資料列。

## 預測並驗證正確的成本工具

:::predict 某團隊提出三項請求：估算規劃中的 Aurora 部署費用、在實際或預測支出超過補助門檻時通知財務部門，以及解釋是哪個帳戶與服務導致上個月費用增加。這三項請求各自適合哪一項 AWS 工具？
使用 AWS Pricing Calculator 進行規劃架構估算、使用 AWS Budgets 發送實際或預測門檻通知，並使用 Cost Explorer 分析歷史成本與用量。當財務部門需要獨立報表時，CUR 或 Data Exports 可提供詳細帳單資料列。預算通知不會自動停止消費，而 Cost Explorer 也不是門檻警報工具。
:::

:::warning 預算警報不是硬性支出上限
AWS Budgets 可以發送通知，也可搭配受支援的預算動作，但通知發出後 AWS 用量與費用仍可能持續累積。教學截圖中的 \$100 示範門檻不會預留資金也不會阻擋服務使用。請將預算視為監控控制項，任何自動化動作都應獨立審查其範圍、目標、所需角色、核准與回復機制。
:::

:::exam-lens CLF-C02 目標 clf-4.2：區分帳單與成本工具
Pricing Calculator 用於部署前估算規劃用量。Budgets 用於比較實際或預測值與門檻，並支援設定預算動作。Cost Explorer 用於分析歷史用量與趨勢。CUR 或 Data Exports 提供詳細紀錄。Organizations 負責群組帳戶並提供合併帳單；成本分攤標籤必須在適當的帳單範圍內啟用，普通的資源標籤本身並不足以作為成本分攤報表維度。
:::

### 截圖來源與授權說明

本課截圖裁切自官方 [AWS Control Your AWS Costs 教學](https://docs.aws.amazon.com/hands-on/latest/control-your-costs-free-tier-budgets/control-your-costs-free-tier-budgets.html)，原始圖片為 [name-cost-budget.png](https://docs.aws.amazon.com/images/hands-on/latest/control-your-costs-free-tier-budgets/images/name-cost-budget.png)。裁切作業移除了主控台標題列與廠商標誌，未修改任何控制項內容。著作權屬 Amazon Web Services。依據 [AWS 網站條款](https://aws.amazon.com/terms/)以 [Creative Commons Attribution-ShareAlike 4.0 International 授權](https://creativecommons.org/licenses/by-sa/4.0/)改編使用。AWS 與 AWS Budgets 為 Amazon.com, Inc. 或其關係企業之商標。OpenCert Academy 獨立於 AWS 運作。
