---
id: saa-l-1.2c
exam: saa-c03
exam_version: "exam guide revision 1.1 (2026-10-29)"
objective_ids: [saa-1.2]
lang: zh-hant
title: "威脅偵測與治理: GuardDuty、Macie、Inspector、Security Hub CSPM、Config 與 CloudTrail"
summary: "將各項 AWS 安全服務與其產生的證據對應起來，並使用訓練發現結果驗證從偵測到審查的工作流程。"
origin: ai-draft
sources:
  - url: https://docs.aws.amazon.com/guardduty/latest/ug/what-is-guardduty.html
    title: "What is Amazon GuardDuty?"
    checked: 2026-12-23
    expect: ["foundational data sources", "findings"]
  - url: https://docs.aws.amazon.com/cli/latest/userguide/cli_guardduty_code_examples.html
    title: "GuardDuty examples using AWS CLI"
    checked: 2026-12-23
    expect: ["get-findings", "detector-id"]
  - url: https://docs.aws.amazon.com/inspector/latest/user/what-is-inspector.html
    title: "What is Amazon Inspector?"
    checked: 2026-12-23
    expect: ["amazon ec2", "amazon ecr", "lambda"]
  - url: https://docs.aws.amazon.com/macie/latest/user/what-is-macie.html
    title: "What is Amazon Macie?"
    checked: 2026-12-23
    expect: ["sensitive data", "amazon s3"]
  - url: https://docs.aws.amazon.com/securityhub/latest/userguide/what-is-securityhub.html
    title: "Introduction to AWS Security Hub CSPM"
    checked: 2026-12-23
    expect: ["security hub cspm", "aggregation"]
  - url: https://docs.aws.amazon.com/config/latest/developerguide/WhatIsConfig.html
    title: "What is AWS Config?"
    checked: 2026-12-23
    expect: ["configuration", "compliance"]
  - url: https://docs.aws.amazon.com/awscloudtrail/latest/userguide/cloudtrail-user-guide.html
    title: "What is AWS CloudTrail?"
    checked: 2026-12-23
    expect: ["cloudtrail", "events"]
review:
  expert: { by: "", date: "" }
  second: { by: "", date: "" }
status: draft
---

:::brief 安全佇列中有多筆針對同一帳戶的發現結果
一家零售商收到一筆威脅偵測發現、一筆映像漏洞發現，以及一份指出某個 S3 儲存貯體包含機敏資料的報告。稽核人員也詢問是誰變更了 security group。回應工單必須指出每項訊號由哪個服務產生、受影響資源的擁有者是誰，以及團隊將如何驗證問題已解決。
:::

## 根據問題選擇證據來源

| 問題 | 服務 | 證據 |
|---|---|---|
| 是否有需要威脅調查的活動？ | Amazon GuardDuty | 包含服務、資源與事件內容的威脅偵測發現 |
| 哪個受支援的工作負載有軟體漏洞或意外暴露？ | Amazon Inspector | 針對受支援 EC2 執行個體、ECR 映像或 Lambda 函式的發現 |
| S3 資產中哪裡可能包含機敏資料？ | Amazon Macie | 探索結果或機敏資料發現 |
| 目前的資源組態是否符合已核准規則？ | AWS Config | 受支援已記錄資源的組態與合規歷程 |
| 是誰發出了已記錄的 API 或帳戶請求？ | AWS CloudTrail | 包含身分、時間與已記錄 API 詳情的事件 |
| 如何在單一位置檢視已設定的發現與安全控制？ | AWS Security Hub CSPM | 已設定帳戶與區域的集中發現與控制結果 |

GuardDuty 使用基礎資料來源，包括 CloudTrail 管理事件、與 EC2 關聯的 VPC 流程日誌以及 DNS 日誌。保護計畫可新增其他相關來源的涵蓋範圍。請確認團隊負責的帳戶與區域之啟用情形與涵蓋範圍。發現結果是供防禦人員審查的帶內容訊號，其本身無法證明業務影響或指出正確修正措施。在決定事件所需行動前，請將發現時間戳記與已核准變更、受影響帳戶及相關角色工作階段進行比對。

Inspector 掃描受支援的工作負載，並報告涵蓋範圍內的軟體問題或暴露情形。處理有漏洞的映像時，應核實實際部署的是哪個摘要（digest），從適當的更新基礎映像重建，並確認新的已部署摘要與重新掃描狀態。只修正登錄檔中的映像標籤不會取代已在執行舊映像層的任務。若已記錄的問題沒有實際可行的修正方式，請透過組織審查流程處理，並將受影響工作負載與回報服務分開記錄。

Macie 可透過自動探索或已設定的探索作業來尋找 S3 中的機敏資料。請確認搜尋範圍以及是否套用取樣。訓練請使用合成資料，並檢查發現是否送達受存取控制的審查佇列。避免在調查備註中加入真實個人資料。探索發現可引導檢查哪些主體擁有存取權限，以及儲存貯體、分類與保留擁有者能否安全定位物件，但不會自動決定每個相關資料集應由哪個業務群組檢視。

## 從來源帳戶與區域擷取訓練發現結果

[AWS CLI GuardDuty 範例](https://docs.aws.amazon.com/cli/latest/userguide/cli_guardduty_code_examples.html)可擷取既有發現的詳情。以下調整版本只顯示其 ID、類別、嚴重性與最後更新時間。它假設沙盒中已存在偵測器與已核准的訓練發現。請在正確區域替換該沙盒的偵測器 ID 與發現 ID。此命令只讀取發現，不改變其狀態。

```bash
detector_id='11111111111111111111111111111111'
finding_id='22222222222222222222222222222222'
aws guardduty get-findings --region eu-west-1 \
  --detector-id "$detector_id" --finding-ids "$finding_id" \
  --query 'Findings[].{Id:Id,Type:Type,Severity:Severity,UpdatedAt:UpdatedAt}' \
  --output json
```

記錄來源服務、發現 ID、擁有帳戶、區域與時間戳記。如果已啟用集中整合，請與中央系統中的複本進行比對。驗證審查工作流程會為預期發現建立一個事件，並在再次收到該發現時於同一事件上記錄更新。重複事件可能是既有發現的後續狀態。請依需要使用來源識別碼去除重複，並保留足夠內容以區分影響同一資源的不同事件。

測試工單如何獲得擁有者。例如，ECR 發現會交給應用程式部署擁有者，而資料分類發現會交給資料擁有者與雲端安全團隊。共用的嚴重發現應及時送達已約定的事件流程。寫下擁有者在解決時必須擷取的證據，例如新的部署識別碼與有效的重新掃描，或已修正的存取原則與來自預期用戶端的驗證。指派工單與證明復原是兩個不同的步驟。

## 比較變更、目前狀態與原則預期

使用 CloudTrail 找出修改了 security group 的已記錄活動並確認身分與時間。使用 AWS Config 檢視受支援資源在變更前後的已記錄組態，以及對照預期規則的合規狀態。檢查記錄與傳遞設定。部分物件層級操作需要資料事件收集，因此在假設追蹤應包含某次資料存取前，請先核實相關事件涵蓋範圍。如果事件不存在，請利用記錄設定與傳遞狀態評估可用證據。

Security Hub CSPM 評估已設定的安全標準，並可彙整來自受支援服務以及已啟用帳戶與區域的發現。集中審查簡化了指派擁有者的作業，但原始偵測服務在檢視細節時仍然有用。在回報全組織涵蓋範圍前，請將成員帳戶與區域和預期清冊進行比對，並評估來源服務遭停用或未設定的情形。在每個重要涵蓋區段取樣一筆合成發現，驗證其透過已設定整合的傳播情形。也要確認通知與事件標題中不含機敏個人資料。

:::exam-lens 依所需證據選擇服務
威脅偵測使用 GuardDuty，受支援工作負載發現使用 Inspector，S3 機敏資料使用 Macie，已記錄組態使用 Config，已記錄活動使用 CloudTrail。使用 Security Hub CSPM 檢視已設定控制與彙整發現。請核實是哪個帳戶、區域與保護計畫產生了證據。
:::

## 攜帶證據與擁有權交接發現結果

回應人員應記錄發現 ARN、偵測器區域、來源帳戶、類型、資源與事件視窗。將原始工作負載識別碼保留在受限事件記錄中。演練請使用已核准的測試發現。指派一位負責人保存遙測資料，以及一位應用程式擁有者驗證預期的工作負載行為。他們可以比較發現視窗與部署時間軸，判斷資源活動是否符合預期。

假設相鄰工作負載在同一小時內發生了排程的 security group 變更。從 CloudTrail 擷取相關 API 事件，並將其資源 ID 與時間戳記和 GuardDuty 資源進行比對。接著查詢 AWS Config 歷程以檢視當時該 security group 的狀態。這可以確認變更是否涉及同一工作負載。如果無法建立關聯，請將這項低信心觀察保留在時間軸中，避免只憑該證據關閉案例。

在安全團隊佇列與受影響帳戶兩邊同時審查結案。已完成的工單應包含修正狀態、後續檢查證據，以及負責調查任何剩餘警示的明確擁有者。
