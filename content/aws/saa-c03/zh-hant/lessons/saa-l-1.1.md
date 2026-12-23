---
id: saa-l-1.1
exam: saa-c03
exam_version: "exam guide revision 1.1 (2026-10-29)"
objective_ids: [saa-1.1]
lang: zh-hant
title: "安全存取 AWS 資源: IAM 身分、原則與評估邏輯"
summary: "設計最小權限的 AWS 角色，驗證其身分原則，並核實允許與拒絕的操作。"
origin: ai-draft
sources:
  - url: https://docs.aws.amazon.com/IAM/latest/UserGuide/best-practices.html
    title: "Security best practices in IAM"
    checked: 2026-12-23
    expect: ["temporary credentials", "least-privilege"]
  - url: https://docs.aws.amazon.com/IAM/latest/UserGuide/reference_policies_evaluation-logic.html
    title: "IAM policy evaluation logic"
    checked: 2026-12-23
    expect: ["explicit deny", "permissions boundary"]
  - url: https://docs.aws.amazon.com/IAM/latest/UserGuide/access_policies_testing-policies.html
    title: "IAM policy testing with the IAM policy simulator"
    checked: 2026-12-23
    expect: ["policy simulator", "live aws environment"]
  - url: https://docs.aws.amazon.com/AmazonS3/latest/userguide/example-policies-s3.html
    title: "Identity-based policy examples for Amazon S3"
    checked: 2026-12-23
    expect: ["s3:getobject", "s3:listbucket"]
  - url: https://docs.aws.amazon.com/cli/latest/userguide/cli_accessanalyzer_code_examples.html
    title: "IAM Access Analyzer examples using AWS CLI"
    checked: 2026-12-23
    expect: ["validate-policy", "policy-document"]
review:
  expert: { by: "", date: "" }
  second: { by: "", date: "" }
status: draft
---

:::brief 稽核詢問誰可以下載財務報告
一家媒體公司在開發人員筆記型電腦上發現了永久性的 AWS 憑證，且舊版存取沒有明確的擁有者。財務部門要求團隊為對帳作業執行器授予已核准報告的讀取權限，並將其他資料保持受限。它還需要證明員工使用暫時工作階段，且新工作負載僅獲得其支援工單中記載的權限。
:::

## 在撰寫權限之前先選擇身分

僅在需要帳戶層級任務時使用 AWS 帳戶根使用者。保護其登入安全，強制要求 MFA，並移除所有根存取金鑰。為帳戶保留經授權的復原程序。在集中管理成員帳戶根存取的組織中，檢視組織對成員根憑證與特權任務的處理方式。日常管理應交由另外指派、具有可識別工作階段與日誌記錄的管理角色負責。

對於存取 AWS 的員工，請使用 IAM Identity Center 等聯合身分驗證。員工透過已設定的身分提供者登入，並取得具有已核准存取權限的暫時工作階段。將 MFA 關聯到已設定的登入流程，並使用專用測試身分進行測試。IAM 使用者是一種持久身分，某些有文件記錄的舊版工具可能需要它，但對其所需的任何憑證都應採用最小權限與經擁有者審查的計畫。IAM 群組用來集合 IAM 使用者以指派權限。群組本身不能成為資源原則中的主體。

工作負載透過其運算服務支援的 IAM 角色取得權限。角色包含決定誰或什麼可以擔任它的信任原則，以及決定所產生工作階段可以執行哪些動作的權限原則。將應用程式角色與部署人員分開，讓各自只擁有必要權限。在財務工單中，對帳作業需要讀取已儲存的報告。部署者可能需要獨立的建置與部署權限，而不必同時保留讀取報告的權限。

## 將原則評估套用於具體請求

| 原則 | 目的 | 需核實的問題 |
|---|---|---|
| Identity-based policy | 向使用者、群組或角色授予選取的權限 | 所請求的動作是否允許用於精確的資源？ |
| Resource-based policy | 控制哪些主體可以存取受支援的資源 | 資源是否信任預期的身分或帳戶？ |
| Permissions boundary | 限制使用者或角色可獲得的身分型權限 | 被委派的身分是否受限於已核准的權限集合？ |
| Service control policy | 為組織內涵蓋的帳戶設定最大權限邊界 | 防護欄是否允許該成員帳戶中的活動？ |
| Resource control policy | 為組織內涵蓋的資源設定可用權限 | 資源端防護欄是否允許所請求的資源操作？ |
| Session policy | 限制暫時工作階段的權限 | 該動作是否符合目前的工作階段範圍？ |

從精確的請求開始。記錄主體、動作、資源以及原則使用的任何條件值。請求預設沒有權限。適用的明確拒絕會覆蓋允許。對於透過身分原則獲得允許的身分，除該原則外，也請評估其 permissions boundary 與適用的組織控制。在實際組態中，資源原則、跨帳戶信任以及特定服務的授權要求也可能影響結果。請參閱評估文件以確認哪些原則適用於該主體與資源，而不要將小型練習視為完整的 AWS 原則模擬器。

在委派角色建立時，應在適用處要求使用已核准的 permissions boundary，並限制誰可以變更邊界或信任關係。Permissions boundary 本身不會授予任何權限。如果角色需要新的資料路徑，請對照預期工作負載審查權限請求，並保留先前正常運作的原則版本。在將寬鬆的受管原則安裝到整個群組前，先評估客戶受管原則的重複使用性與範圍。

## 調整廠商的 S3 原則範例

[Amazon S3 身分型原則範例](https://docs.aws.amazon.com/AmazonS3/latest/userguide/example-policies-s3.html)展示了限制於某個字首的物件權限。此調整版本適用於在已核准訓練字首中擷取已知金鑰物件的作業執行器。請將它儲存於練習目錄中的 `reports-read.json`。儲存貯體名稱僅為示範。列出 S3 儲存貯體使用儲存貯體 ARN 與 `s3:ListBucket` 動作。讀取已知物件則使用 `s3:GetObject` 與物件 ARN。執行器的工單要求讀取物件，而不包含另外的列出操作。

```json
{
  "Version": "2012-10-17",
  "Statement": [
    {
      "Sid": "ReadApprovedReports",
      "Effect": "Allow",
      "Action": "s3:GetObject",
      "Resource": "arn:aws:s3:::finance-training/approved/*"
    }
  ]
}
```

[AWS CLI 原則驗證範例](https://docs.aws.amazon.com/cli/latest/userguide/cli_accessanalyzer_code_examples.html)使用 IAM Access Analyzer 的 `validate-policy` 命令。由於此範例用於角色權限，因此明確選擇 `IDENTITY_POLICY`。請在沙盒中使用已授權的 AWS CLI v2 身分執行。此命令只分析本機文件，不會附加原則或授予權限。

```bash
aws accessanalyzer validate-policy --region eu-west-1 \
  --policy-type IDENTITY_POLICY --policy-document file://reports-read.json
```

檢視驗證結果，並將允許的動作與 ARN 和作業工單進行比對。驗證會依 IAM 原則語法與最佳實務檢查文件。由於結果無法代表已部署帳戶中的所有原則與存取條件，請另外核實實際存取。在含有合成報告的沙盒中，擔任訓練角色並讀取 `approved/` 中的已知物件。嘗試另一個測試字首中的已知物件，確認存取被拒絕。也要確認寫入操作不在允許的動作範圍內。如果已核准的讀取失敗，請檢查精確的主體與請求內容、角色權限以及儲存貯體控制。記錄觀察結果時不要暴露報告內容。

讓作業的權限證據保持最新。角色擁有者會審查已核准的動作清單，並在作業變更時移除多餘權限。IAM Access Analyzer 發現結果、CloudTrail 活動與最後存取資料可協助審查。某些操作不常發生，例如定期復原。在決定是否可安全移除看似未使用的權限前，請先與負責團隊核實這些使用情境。審查會區分日常營運所需的存取與由另一套工作流程管理的緊急存取。

:::exam-lens 將原則類型與存取決策對應起來
確認執行者與精確的請求。信任原則控制誰可以擔任角色。身分原則或資源原則提供權限，邊界與組織控制在適用處限制範圍。經過驗證的最小權限設計會同時包含預期的成功存取，以及範圍外動作遭拒絕的證據。
:::

## 工作負載或路徑變更時重新測試

使用工作負載實際將使用的同一角色執行原則檢查。使用管理設定檔執行命令的開發人員行使的是不同的權限集合，無法驗證部署。在同一個訓練儲存貯體中準備兩個物件。一個放在已核准字首內，另一個放在旁邊。允許的讀取應該會傳回已核准的物件。相鄰讀取應該會傳回授權錯誤。為每次測試記錄角色 ARN、儲存貯體與物件金鑰。不要將物件內容寫入工單。

變更擁有者接著可以審查常見的後續需求。工作負載需要使用日期字首尋找報告。在已核准的儲存貯體上新增 `s3:ListBucket`，與在物件 ARN 上新增 `s3:GetObject` 是不同的變更。請評估預期的字首篩選條件，並在下一次測試中加入對相鄰字首的列出嘗試。在整個測試期間保留先前已部署讀取路徑的權限。
