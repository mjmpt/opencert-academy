---
id: clf-l-1.2
exam: clf-c02
exam_version: "exam guide revision 1.3 (2026-10-29), latest on the revisions page"
objective_ids: [clf-1.2]
lang: zh-hant
title: "在 AWS 上做好架構設計：Well-Architected Framework 的六大支柱"
summary: "卓越營運、安全性、可靠性、效能效率、成本最佳化與永續發展，以及背後的設計原則與 Well-Architected 審查如何將發現轉化為改善項目。"
origin: ai-draft
sources:
  - url: https://docs.aws.amazon.com/wellarchitected/latest/framework/welcome.html
    title: "AWS Well-Architected Framework (AWS documentation)"
    checked: 2026-11-24
    expect: ["secure, reliable, efficient, cost-effective, and sustainable"]
  - url: https://docs.aws.amazon.com/aws-certification/latest/cloud-practitioner-02/cloud-practitioner-02-domain1.html
    title: "CLF-C02 exam guide, Domain 1: Cloud Concepts"
    checked: 2026-11-24
    expect: ["Well-Architected"]
  - url: https://docs.aws.amazon.com/cli/latest/reference/wellarchitected/get-workload.html
    title: "get-workload (AWS CLI Command Reference)"
    checked: 2026-12-24
    expect: ["Get an existing workload", "ReviewOwner"]
  - url: https://docs.aws.amazon.com/wellarchitected/latest/APIReference/API_ListAnswers.html
    title: "ListAnswers API and error responses (AWS documentation)"
    checked: 2026-12-24
    expect: ["ResourceNotFoundException", "The requested resource was not found"]
  - url: https://docs.aws.amazon.com/cli/latest/reference/wellarchitected/list-answers.html
    title: "list-answers (AWS CLI Command Reference)"
    checked: 2026-12-24
    expect: ["List of answers for a particular workload and lens", "PillarId"]
review:
  expert: { by: "", date: "" }
  second: { by: "", date: "" }
status: draft
---

:::brief 牙醫診所預約平台故障復盤
一個面向牙科診所的 SaaS 預約平台在單季內發生了兩起重大事故：一名疲勞的工程師在凌晨 02:00 手動點擊主控台導致負載平衡器異常，另一台沒有待命節點的單機資料庫故障，造成耗時五小時的備份還原。同時，儘管流量持平，每月 AWS 帳單卻上漲了 40%。執行一次 **AWS Well-Architected Framework** 審查可將每個缺口歸類到**六大支柱**，並將架構權衡轉化為有優先順序的修復項目。
:::

## AWS Well-Architected Framework 的六大支柱

**AWS Well-Architected Framework** 引導團隊建構**安全、可靠、高效、經濟且永續**的雲端系統。請熟記全部六大支柱，並能判斷每項失誤或最佳實務所屬支柱：

| 支柱 | 核心關注點 | 典型設計原則與實務 | 牙科預約平台發現 |
|---|---|---|---|
| **1. Operational Excellence（卓越營運）** | 執行與監視系統；持續改進流程 | 維運即程式碼、**頻繁、小型且可逆的變更**、完善維運手冊、從不責怪的事故檢討中學習 | 凌晨 02:00 於主控台手動變更正式負載平衡器 |
| **2. Security（安全性）** | 保護資料、身分與系統 | 穩固的身分基礎（最小權限、MFA）、透過日誌確保可追蹤性、多層防護、傳輸與靜態加密 | 三名工程師共用同一組管理員登入帳號 |
| **3. Reliability（可靠性）** | 從故障中自動復原並滿足需求 | 測試復原程序、**自動從故障中復原**、跨多 AZ 水平擴展、停止猜測容量 | 單機資料庫無 Multi-AZ 待命節點；從未測試備份還原 |
| **4. Performance Efficiency（效能效率）** | 隨需求演進高效運用運算資源 | 普及先進技術（受管/無伺服器）、在數分鐘內全球部署、測試合適的資源類型 | 為降低延遲選擇最適運算與儲存層級 |
| **5. Cost Optimization（成本最佳化）** | 避免不必要支出並交付業務價值 | 落實雲端財務管理、採用消費模式、衡量整體效率、right-sizing 並停止閒置資源 | 開發/測試執行個體 24x7 運作；流量持平但帳單上漲 40% |
| **6. Sustainability（永續發展）** | 降低雲端工作負載對環境與能源的衝擊 | 最大化資源利用率、採用受管/共用服務、選擇高能效硬體、刪除無用資料與日誌 | 將原始日誌無限期保留於熱儲存中 |

## 跨支柱的核心雲端設計原則

- **為故障而設計**：假設磁碟、執行個體與 AZ 都會故障，並在架構中加入自動容錯移轉。
- **解耦元件**：在各層之間置入佇列（例如 Amazon SQS），防止慢速消費者拖垮前端。
- **落實彈性並平行思考**：使用多台尺寸合適的執行個體水平擴展，而非購買單一大型伺服器。
- **自動化**：透過 Infrastructure as Code 與 CI/CD 流水線部署，讓每次變更皆可重複且可回復。

## 使用免費的 AWS Well-Architected Tool 進行審查

AWS Management Console 中的 **AWS Well-Architected Tool** 為**免費**工具，支援專門的 **Lenses**（例如 Serverless、SaaS 或 Generative AI）。審查屬於建設性的架構對話，而非通過/不通過的稽核，能識別**高風險問題（HRIs）**、記錄有意的支柱權衡，並透過儲存的 **milestones** 追蹤進度。

```text
預約應用程式 Well-Architected 審查前三項修復：
1. Reliability:            啟用 Multi-AZ 待命資料庫並每季進行還原演練（權衡：接受較高的資料庫成本）
2. Operational Excellence: 以經審查的 Infrastructure as Code 流水線取代主控台手動變更
3. Cost Optimization:      於非工作時間自動停止開發/測試環境
下一個衝刺（Security）：    停用共用管理員登入 -> 個人 IAM Identity Center 帳號 + MFA
```

## 在排序修復項目前先確認診所審查紀錄

Well-Architected Tool 會為指定工作負載記錄審查答案。唯讀檢查可先確認團隊正在檢視正確的工作負載，再僅列出 Reliability 支柱的答案摘要。以下 fixture 使用虛構 ID 與本地模擬輸出，不會更新工作負載、修改答案、建立 milestone 或向 AWS 傳送任何請求。

```oca-lab
{
  "id": "clf-l-1-2-wellarchitected-terminal",
  "type": "terminal",
  "title": "檢視診所的 Well-Architected 審查紀錄",
  "prompt": "確認 us-east-1 中的 Dental Booking Platform 工作負載與負責人。隨後僅列出 Well-Architected lens 下 Reliability 支柱的答案摘要。",
  "trademark": "基於 AWS CLI 文件的本地模擬 AWS CLI fixture。Amazon Web Services 與 AWS 是 Amazon.com, Inc. 或其關係企業的商標。OpenCert Academy 與 Amazon Web Services 無關，亦未獲其背書。",
  "promptText": "aws-cloudshell$",
  "hostTitle": "AWS CloudShell 唯讀審查",
  "envBadge": "本地模擬 fixture",
  "welcome": "診所審查快照。預期工作負載：Dental Booking Platform，負責人 Clinic Cloud Team，Region 為 us-east-1。不會傳送任何 AWS 請求。",
  "helpText": "任務 1 確認工作負載名稱、負責人與部署 Region。任務 2 讀取目前審查中的 Reliability 答案。兩項任務皆不會建立 milestone 或變更 AWS。",
  "commands": {
    "aws wellarchitected list-answers --region us-west-2 --workload-id a1b2c3d4e5f678901234567890abcdef --lens-alias wellarchitected --pillar-id reliability --query '{WorkloadId:WorkloadId,LensAlias:LensAlias,AnswerSummaries:AnswerSummaries[].{PillarId:PillarId,QuestionId:QuestionId,QuestionTitle:QuestionTitle,IsApplicable:IsApplicable,Risk:Risk}}' --output json": "An error occurred (ResourceNotFoundException) when calling the ListAnswers operation: Workload not found in us-west-2.",
    "aws wellarchitected list-answers --region us-east-1 --workload-id a1b2c3d4e5f678901234567890abcdef --lens-alias wellarchitected --pillar-id security --query '{WorkloadId:WorkloadId,LensAlias:LensAlias,AnswerSummaries:AnswerSummaries[].{PillarId:PillarId,QuestionId:QuestionId,QuestionTitle:QuestionTitle,IsApplicable:IsApplicable,Risk:Risk}}' --output json": "{\n  \"WorkloadId\": \"a1b2c3d4e5f678901234567890abcdef\",\n  \"LensAlias\": \"wellarchitected\",\n  \"AnswerSummaries\": [\n    {\n      \"PillarId\": \"security\",\n      \"QuestionId\": \"clinic-access-review-01\",\n      \"QuestionTitle\": \"Review workload access\",\n      \"IsApplicable\": true,\n      \"Risk\": \"MEDIUM\"\n    }\n  ]\n}"
  },
  "tasks": [
    {
      "id": "verify-clinic-workload",
      "prompt": "任務 1：識別診所工作負載。確認 WorkloadId 為 fixture ID，WorkloadName 為 Dental Booking Platform，ReviewOwner 為 Clinic Cloud Team，且 AwsRegions 包含 us-east-1。",
      "hint": "aws wellarchitected get-workload --region us-east-1 --workload-id a1b2c3d4e5f678901234567890abcdef --query 'Workload.{WorkloadId:WorkloadId,WorkloadName:WorkloadName,ReviewOwner:ReviewOwner,AwsRegions:AwsRegions,Environment:Environment}' --output json",
      "accept": [
        "^aws wellarchitected get-workload --region us-east-1 --workload-id a1b2c3d4e5f678901234567890abcdef --query 'Workload\\.\\{WorkloadId:WorkloadId,WorkloadName:WorkloadName,ReviewOwner:ReviewOwner,AwsRegions:AwsRegions,Environment:Environment\\}' --output json$"
      ],
      "output": "{\n  \"WorkloadId\": \"a1b2c3d4e5f678901234567890abcdef\",\n  \"WorkloadName\": \"Dental Booking Platform\",\n  \"ReviewOwner\": \"Clinic Cloud Team\",\n  \"AwsRegions\": [\n    \"us-east-1\"\n  ],\n  \"Environment\": \"PRODUCTION\"\n}",
      "success": "工作負載名稱、負責人、ID 與 Region 與診所工單一致。這確認了查詢對象，但並不證明架構已符合該支柱的最佳實務。",
      "diagnostics": [
        {
          "match": "^aws wellarchitected list-answers",
          "why": "請先驗證工作負載名稱與審查負責人，再檢視該 ID 與 Region 下的支柱答案。"
        },
        {
          "match": "^aws wellarchitected get-workload",
          "why": "請維持準確的工作負載 ID、us-east-1 Region 與查詢欄位，以便核對名稱、負責人與範圍。"
        }
      ]
    },
    {
      "id": "inspect-reliability-answers",
      "prompt": "任務 2：完成身分核對後，列出該工作負載於 Well-Architected lens 下 Reliability 支柱的答案並檢視回傳的風險值。",
      "hint": "aws wellarchitected list-answers --region us-east-1 --workload-id a1b2c3d4e5f678901234567890abcdef --lens-alias wellarchitected --pillar-id reliability --query '{WorkloadId:WorkloadId,LensAlias:LensAlias,AnswerSummaries:AnswerSummaries[].{PillarId:PillarId,QuestionId:QuestionId,QuestionTitle:QuestionTitle,IsApplicable:IsApplicable,Risk:Risk}}' --output json",
      "accept": [
        "^aws wellarchitected list-answers --region us-east-1 --workload-id a1b2c3d4e5f678901234567890abcdef --lens-alias wellarchitected --pillar-id reliability --query '\\{WorkloadId:WorkloadId,LensAlias:LensAlias,AnswerSummaries:AnswerSummaries\\[\\]\\.\\{PillarId:PillarId,QuestionId:QuestionId,QuestionTitle:QuestionTitle,IsApplicable:IsApplicable,Risk:Risk\\}\\}' --output json$"
      ],
      "output": "{\n  \"WorkloadId\": \"a1b2c3d4e5f678901234567890abcdef\",\n  \"LensAlias\": \"wellarchitected\",\n  \"AnswerSummaries\": [\n    {\n      \"PillarId\": \"reliability\",\n      \"QuestionId\": \"clinic-recovery-review-01\",\n      \"QuestionTitle\": \"Test recovery procedures\",\n      \"IsApplicable\": true,\n      \"Risk\": \"HIGH\"\n    },\n    {\n      \"PillarId\": \"reliability\",\n      \"QuestionId\": \"clinic-change-review-02\",\n      \"QuestionTitle\": \"Manage change automation\",\n      \"IsApplicable\": true,\n      \"Risk\": \"MEDIUM\"\n    }\n  ]\n}",
      "success": "查詢範圍已限定在 Reliability 並回傳兩筆模擬答案摘要。HIGH 與 MEDIUM 為審查風險評級，並非停機機率、測試結果或控制有效性的證明。設定修復優先順序前請先閱讀完整答案與佐證資料。",
      "diagnostics": [
        {
          "match": "^aws wellarchitected list-answers --region us-west-2",
          "why": "該工作負載 ID 屬於 us-east-1。us-west-2 的 ResourceNotFoundException 無法說明正確 Region 中的 Reliability 答案。"
        },
        {
          "match": "^aws wellarchitected list-answers --region us-east-1 --workload-id a1b2c3d4e5f678901234567890abcdef --lens-alias wellarchitected --pillar-id security",
          "why": "Security 是另一個支柱。本任務需要 Reliability 證據，請使用 --pillar-id reliability。"
        },
        {
          "match": "^aws wellarchitected list-answers",
          "why": "請保留已驗證的工作負載 ID、Region、官方 wellarchitected lens 別名、reliability 支柱與五個所需摘要欄位。"
        }
      ]
    }
  ]
}
```

這兩個指令回答的問題不同。`get-workload` 確認工作負載紀錄（名稱、負責人與關聯 Regions）；`list-answers` 回傳所選 lens 的摘要（含 `PillarId`、`QuestionTitle`、適用性及 `HIGH` 或 `MEDIUM` 風險值）。模擬輸出中的 `QuestionId` 為虛構診所 fixture ID，而非 AWS 官方最佳實務 ID。`HIGH` 評級代表需要調查，不能取代受控的資料庫還原演練。

## 將六大支柱發現轉化為有序變更計畫

診所團隊應依客戶影響、發生機率與降低風險所需時間排序改善項目，並為每項指定負責人與驗收證據。第一衝刺優先解決可靠性（在隔離環境測試資料庫還原並記錄復原時間，再規劃 Multi-AZ）；第二優先為卓越營運（將負載平衡器變更移入經審查的 Infrastructure as Code 流水線並支援回復）；第三優先為調查流量持平卻上漲 40% 的帳單（利用 Cost Explorer 按服務、帳戶或標籤排查閒置資源）。安全性與永續發展同樣納入追蹤：替換共用管理員帳號並驗證 CloudTrail，以及為原始日誌制定保留期限。

:::predict 先預測再查看：團隊新增了一台 Multi-AZ 待命資料庫以提高執行個體或可用區故障後的復原能力，同時接受估算成本倍增。這是哪兩個支柱之間的有意權衡？哪個免費 AWS 主控台工具可追蹤該決策與後續 milestones？
**Reliability（提升）**與 **Cost Optimization（權衡取捨）**，可透過免費的 **AWS Well-Architected Tool** 進行記錄與里程碑追蹤。
:::

:::warning Well-Architected 常見考試陷阱
- **將加密或 IAM 歸入 Reliability**：身分、日誌與加密屬於 **Security**；容錯移轉、備份與復原屬於 **Reliability**。
- **遺忘 Sustainability**：它是第六大支柱，常出現在提升利用率、刪除過期資料或選擇高能效執行個體的題目中。
- **混淆 Performance Efficiency 與 Cost Optimization**：為降低延遲選擇更快或更合適的運算/無伺服器資源屬於 **Performance Efficiency**；在相同業務產出下降低支出屬於 **Cost Optimization**。
:::

:::exam-lens CLF-C02 第 1 域（clf-1.2）檢查點
- 熟記全部**六大支柱**：**Operational Excellence**、**Security**、**Reliability**、**Performance Efficiency**、**Cost Optimization** 與 **Sustainability**。
- 準確對應實務：維運即程式碼/小型可逆變更 -> **Operational Excellence**；經過測試的容錯移轉與 Multi-AZ -> **Reliability**；最小權限與加密 -> **Security**；提升利用率與清理無用資料 -> **Sustainability**。
- 牢記 **AWS Well-Architected Tool** **免費**，支援 **Lenses**，可識別高/中風險問題並記錄權衡與 milestones。
:::
