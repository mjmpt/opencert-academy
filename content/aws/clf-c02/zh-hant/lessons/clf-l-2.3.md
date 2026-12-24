---
id: clf-l-2.3
exam: clf-c02
exam_version: "exam guide revision 1.3 (2026-10-29), latest on the revisions page"
objective_ids: [clf-2.3]
lang: zh-hant
title: "存取管理：IAM 使用者、角色、原則、根使用者與 IAM Identity Center"
summary: "了解誰可以在 AWS 帳戶中執行哪些操作、為何根使用者必須鎖定保管、原則與角色及最小權限如何運作，以及 IAM Identity Center 與 Secrets Manager 的適用場景。"
origin: ai-draft
sources:
  - url: https://docs.aws.amazon.com/IAM/latest/UserGuide/best-practices.html
    title: "Security best practices in IAM (AWS documentation)"
    checked: 2026-11-24
    expect: ["temporary credentials", "least-privilege", "MFA"]
  - url: https://docs.aws.amazon.com/IAM/latest/UserGuide/id_root-user.html
    title: "AWS account root user (AWS documentation)"
    checked: 2026-11-24
    expect: ["root user"]
  - url: https://docs.aws.amazon.com/singlesignon/latest/userguide/what-is.html
    title: "What is IAM Identity Center? (AWS documentation)"
    checked: 2026-11-24
    expect: ["IAM Identity Center"]
  - url: https://docs.aws.amazon.com/secretsmanager/latest/userguide/intro.html
    title: "What is AWS Secrets Manager? (AWS documentation)"
    checked: 2026-11-24
    expect: ["rotate"]
  - url: https://docs.aws.amazon.com/IAM/latest/UserGuide/reference_policies_evaluation-logic.html
    title: "IAM policy evaluation logic"
    checked: 2026-12-23
    expect: ["explicit deny", "identity-based policies"]
  - url: https://docs.aws.amazon.com/AmazonS3/latest/userguide/example-policies-s3.html
    title: "Identity-based policy examples for Amazon S3"
    checked: 2026-12-23
    expect: ["s3:getobject", "s3:putobject", "s3:listbucket"]
  - url: https://docs.aws.amazon.com/IAM/latest/UserGuide/id_credentials_getting-report.html
    title: "Generate credential reports for your AWS account"
    checked: 2026-12-23
    expect: ["credential report", "generated within the past four hours"]
  - url: https://docs.aws.amazon.com/cli/latest/reference/iam/get-credential-report.html
    title: "AWS CLI command reference: get-credential-report"
    checked: 2026-12-23
    expect: ["base64-encoded", "generatedtime"]
  - url: https://docs.aws.amazon.com/singlesignon/latest/userguide/revoke-user-permissions.html
    title: "Revoke user access in IAM Identity Center"
    checked: 2026-12-23
    expect: ["permission set assignments", "revoke user access"]
  - url: https://docs.aws.amazon.com/secretsmanager/latest/userguide/rotating-secrets.html
    title: "Rotate AWS Secrets Manager secrets"
    checked: 2026-12-23
    expect: ["automatic rotation", "rotation by lambda function"]
  - url: https://docs.aws.amazon.com/IAM/latest/UserGuide/access_policies_identity-vs-resource.html
    title: "Identity-based policies and resource-based policies"
    checked: 2026-12-24
    expect: ["Identity-based policies are attached", "Resource-based policies are attached", "both accounts"]
  - url: https://docs.aws.amazon.com/IAM/latest/UserGuide/reference_policies_evaluation-logic_policy-eval-basics.html
    title: "Policy evaluation for requests within a single account"
    checked: 2026-12-24
    expect: ["explicit deny in any", "same account"]
  - url: https://docs.aws.amazon.com/aws-certification/latest/cloud-practitioner-02/clf-02-revisions.html
    title: "CLF-C02 exam guide revisions"
    checked: 2026-12-24
    expect: ["1.3", "October 29, 2026"]
review:
  expert: { by: "", date: "" }
  second: { by: "", date: "" }
status: draft
---
:::brief 稽核前的存取控制整改
一家行銷代理公司在兩年前使用創辦人的電子郵件建立了 AWS 帳戶，至今所有人仍然共用同一個**根使用者（root user）**密碼。每日執行的報表指令碼把靜態存取金鑰直接貼在共用文件中，而且一位已離職的約聘人員仍然知道登入資訊。為了在下個月的客戶審查之前鎖定 AWS 存取權限，團隊必須保護根使用者、將員工遷移至 **AWS IAM Identity Center**、改用 **IAM Roles（暫時憑證）**取代靜態金鑰，並將其餘必要憑證存放在 **AWS Secrets Manager** 中。
:::

## 核心 AWS IAM 元件與根使用者衛生

- **AWS 帳戶根使用者（Root User）**：隨帳戶一同建立的身分，其存取權限並非來自使用者原則或角色原則。請妥善保護根使用者憑證，在需要登入時強制要求 MFA，且僅將根使用者保留給必須使用它的任務。AWS Organizations 可以集中管理成員帳戶的根使用者存取權限。
- **IAM Identity Center**（推薦用於員工團隊）：透過您的身分識別提供者（例如 Microsoft Entra ID 或 Okta），讓員工能以單一登入（SSO）存取多個 AWS 帳戶，並透過 **permission sets** 對應 AWS 帳戶角色來定義權限。人員離職時，請移除其指派；若必須在工作階段到期前立即終止存取，請遵循工作階段撤銷程序。
- **IAM Roles**（推薦用於工作負載與跨帳戶存取）：自動向 EC2 執行個體、Lambda 函式或同盟使用者核發**暫時憑證**，消除伺服器或程式碼中長期有效的存取金鑰。
- **IAM Users 與 Groups**：單一帳戶內的長期身分；應將原則指派給 **IAM Groups**，而非直接附加到個別使用者。只要能使用同盟登入或角色，就應避免建立 IAM 使用者。
- **IAM 原則（Policies）**：用來描述允許或拒絕請求的 JSON 文件。陳述式可指定 `Effect`、`Action`、`Resource` 與 `Condition`。存取判斷預設為隱含拒絕（implicit deny）。在相關原則邊界內，適用的允許陳述式可授予存取權限；但只要存在相符的明確拒絕（explicit deny），就一律會覆寫允許。
- **AWS Secrets Manager 與 Systems Manager Parameter Store**：**Secrets Manager** 用於儲存資料庫憑證等機密資訊，並支援設定自動輪換；**Parameter Store** 則適合儲存應用程式組態值與較簡單的機密資料。

## 互動實驗：強制執行 AWS IAM 最小權限評估

切換 `reporting_lambda_role` 的規則。初始狀態已啟用一條舊版規則，允許刪除行銷活動物件。練習結束時，該角色必須能夠讀取已知的輸入物件並寫入已知的輸出物件，同時不能刪除輸入物件，也不能列出（list）來源儲存貯體。此實驗僅測試單一角色上相符的陳述式，不會評估條件（conditions）、權限邊界（permissions boundaries）、組織原則或儲存貯體原則。

```oca-lab
{
  "id": "clf-l-2-3-iam-policy",
  "type": "policy",
  "title": "AWS IAM 最小權限與明確拒絕評估",
  "prompt": "啟用最少必要的規則，使 Lambda 角色能讀取 campaigns/q4.csv、寫入 reports/q4.csv，且既不能刪除輸入物件，也不能列出來源儲存貯體。",
  "trademark": "Simulated AWS IAM policy exercise. Amazon Web Services and AWS are trademarks of Amazon.com, Inc. or its affiliates. OpenCert Academy is not affiliated with or endorsed by Amazon Web Services.",
  "rules": [
    {
      "id": "iam-lambda-read-campaign",
      "effect": "ALLOW",
      "subject": "reporting_lambda_role",
      "action": "s3:GetObject",
      "resource": "arn:aws:s3:::agency-campaign-data/campaigns/q4.csv",
      "enabled": true
    },
    {
      "id": "iam-lambda-write-reports",
      "effect": "ALLOW",
      "subject": "reporting_lambda_role",
      "action": "s3:PutObject",
      "resource": "arn:aws:s3:::agency-reports/reports/q4.csv",
      "enabled": false
    },
    {
      "id": "iam-lambda-broad-delete-legacy",
      "effect": "ALLOW",
      "subject": "reporting_lambda_role",
      "action": "s3:DeleteObject",
      "resource": "arn:aws:s3:::agency-campaign-data/campaigns/q4.csv",
      "enabled": true
    },
    {
      "id": "iam-explicit-deny-delete-campaign",
      "effect": "DENY",
      "subject": "reporting_lambda_role",
      "action": "s3:DeleteObject",
      "resource": "arn:aws:s3:::agency-campaign-data/campaigns/q4.csv",
      "enabled": false
    }
  ],
  "requests": [
    {
      "label": "Lambda 角色讀取 agency-campaign-data",
      "subject": "reporting_lambda_role",
      "action": "s3:GetObject",
      "resource": "arn:aws:s3:::agency-campaign-data/campaigns/q4.csv",
      "expect": "ALLOW",
      "explain": "明確允許（Explicit Allow）會授予來源行銷活動儲存貯體中該物件的讀取權限。"
    },
    {
      "label": "Lambda 角色寫入 agency-reports",
      "subject": "reporting_lambda_role",
      "action": "s3:PutObject",
      "resource": "arn:aws:s3:::agency-reports/reports/q4.csv",
      "expect": "ALLOW",
      "explain": "啟用 iam-lambda-write-reports，讓角色可以寫入產出的報表物件。"
    },
    {
      "label": "Lambda 角色嘗試對 agency-campaign-data 執行 s3:DeleteObject",
      "subject": "reporting_lambda_role",
      "action": "s3:DeleteObject",
      "resource": "arn:aws:s3:::agency-campaign-data/campaigns/q4.csv",
      "expect": "DENY",
      "explain": "啟用 iam-explicit-deny-delete-campaign（或停用舊版 Allow）：明確拒絕（Explicit Deny）永遠會覆寫任何 Allow。"
    },
    {
      "label": "Lambda 角色嘗試列出來源儲存貯體",
      "subject": "reporting_lambda_role",
      "action": "s3:ListBucket",
      "resource": "arn:aws:s3:::agency-campaign-data",
      "expect": "DENY",
      "explain": "該背景工作讀取的是已知物件鍵值，沒有任何規則授予儲存貯體層級的 ListBucket 動作。"
    }
  ]
}
```

## 撰寫限縮範圍的 S3 身分原則

請參考 AWS 的 [Amazon S3 身分原則範例](https://docs.aws.amazon.com/AmazonS3/latest/userguide/example-policies-s3.html)，確認每個動作所對應的資源類型。官方範例同時授予儲存貯體層級與物件層級的權限。在這張報表工單中，Lambda 函式會從工作組態直接取得兩個物件鍵值，不會瀏覽任何儲存貯體內容；因此只需授予指定物件的存取權限，並省略儲存貯體層級的動作。以下範例假設資源位於同一個 AWS 帳戶內，使用示範用儲存貯體名稱與一般物件，且不需要額外的 KMS 權限。

```json
{
  "Version": "2012-10-17",
  "Statement": [
    {
      "Effect": "Allow",
      "Action": "s3:GetObject",
      "Resource": "arn:aws:s3:::agency-campaign-data/campaigns/q4.csv"
    },
    {
      "Effect": "Allow",
      "Action": "s3:PutObject",
      "Resource": "arn:aws:s3:::agency-reports/reports/q4.csv"
    }
  ]
}
```

將這類權限附加到執行角色（execution role）上。另外，該角色的信任原則（trust policy）會允許 Lambda 服務擔任（assume）它。信任關係回答的是「誰能取得這個角色的憑證」，而權限原則回答的是「角色能用這些憑證執行哪些操作」。若舊有的刪除授權已不再需要，應直接移除。在過渡期間，針對輸入物件的 `s3:DeleteObject` 請求加上範圍限縮的明確拒絕，可覆寫相符的允許規則。部署後請測試列出儲存貯體或讀取無關物件的請求，以證明所授予的存取權限已足夠限縮。

## 分開處理員工存取權限與作用中工作階段

請依照工單中的實際工作內容，為分析師與維運人員分配不同的 permission sets。例如，報表分析師可能需要檢視報表，但無須參與部署 Lambda 函式。當約聘人員離職時，請移除允許其擔任角色的指派。若發生即時資安事件，請遵循 IAM Identity Center 的[作用中工作階段撤銷程序](https://docs.aws.amazon.com/singlesignon/latest/userguide/revoke-user-permissions.html)。僅在身分識別提供者中停用該帳號，並不會立即移除已核發的 AWS 角色工作階段所擁有的權限。請確認該約聘人員無法取得新的工作階段，且受影響的作用中工作階段已妥善處理。

開發人員不可能透過寫著虛構登入動作的身分原則，而變成帳戶的根使用者。要解決日常濫用根使用者的問題，正確作法是將作業轉移到指定角色，並保護根使用者的登入與復原流程。根使用者的復原程序由 AWS 帳戶負責團隊管理。一般管理員應透過自己的身分完成工作，讓每一筆 CloudTrail 活動都能歸因至具體的主體（principal）。

## 使用 IAM Credential Report 稽核帳戶憑證

完成報表指令碼遷移後，請按照 AWS 的[憑證報告程序](https://docs.aws.amazon.com/IAM/latest/UserGuide/id_credentials_getting-report.html)檢查舊有 IAM 使用者與金鑰的狀態。如果近期尚未產生報告，請授權維運人員產生一份新報告。以下範例使用 `GetCredentialReport` 擷取既有報告，請於經核准的稽核目錄中執行。

```bash
aws iam get-credential-report --query Content --output text | base64 --decode > credential-report.csv
```

`get-credential-report` 會回傳經過 Base64 編碼的 CSV 內容。報告涵蓋由 IAM 管理的憑證，例如密碼狀態、MFA 狀態，以及每位 IAM 使用者前兩組存取金鑰的資訊。AWS 可能會重複使用過去四小時內產生的報告；在將報告視為憑證變更證據之前，請先比對報告產生時間與變更時間。至於憑證報告涵蓋範圍外的清冊（例如特定服務的憑證與存取金鑰），請另行檢查。IAM Identity Center 的指派與工作階段，也應獨立於帳戶的 IAM 憑證報告之外進行審查。

如果某個密碼仍必須存在，請明確記錄使用它的服務，以及誰有權讀取或輪換它。舉例來說，使用資料庫密碼的應用程式可以透過角色從 Secrets Manager 取得密碼，再設定受支援的輪換機制，並驗證應用程式在輪換完成後能正常重新連線。單純把密碼存進 Secrets Manager，並不會自動在資料庫端輪換憑證。

:::predict 檢查前先預測：某位 IAM 使用者同時屬於兩個 IAM 群組。群組 A 附加了對所有儲存貯體執行 `Allow s3:*` 的原則，群組 B 則附加了對 `arn:aws:s3:::agency-campaign-data/*` 執行 `Deny s3:DeleteObject` 的原則。這位使用者能否刪除 `agency-campaign-data` 中的物件？
**不能。** 在 AWS IAM 原則評估邏輯中，無論是哪個原則或群組授予 Allow，**明確拒絕（Explicit Deny）永遠會覆寫任何明確允許（Explicit Allow）**。
:::

:::warning 常見的 IAM 考試陷阱
- **將存取金鑰放在 EC2 執行個體上或寫進應用程式程式碼中**：請附加 **IAM Role**，讓 AWS 自動提供短效的暫時憑證。
- **在每個 AWS 帳戶中為每位員工建立重複的 IAM 使用者**：請使用 **AWS IAM Identity Center**，以實現跨帳戶的集中式員工 SSO。
- **將 Secrets Manager 與 KMS 混淆**：**AWS KMS** 負責管理加密金鑰；**AWS Secrets Manager** 負責儲存機密並支援設定憑證的自動輪換。
:::

:::exam-lens CLF-C02 Domain 2 (clf-2.3) 檢查重點
- 鎖定保管**根使用者（root user）**（啟用 MFA、零組存取金鑰、僅用於根使用者專屬任務）。
- 優先採用**暫時憑證**（EC2/Lambda/跨帳戶使用 **IAM Roles**；員工團隊 SSO 使用 **IAM Identity Center**）。
- 牢記原則評估順序：**預設隱含拒絕 -> 明確允許 -> 明確拒絕永遠勝出**。
- 當題目提到儲存並**自動輪換**資料庫憑證或 API 機密時，選擇 **AWS Secrets Manager**。
:::

## 比較身分原則、資源原則與角色信任原則

身分型原則（identity-based policy）附加在 IAM 使用者、群組或角色上，用來描述該身分可以提出哪些請求。資源型原則（resource-based policy）則附加在資源上（例如 S3 儲存貯體），用來描述哪個主體能對該資源執行哪些動作。IAM 角色還有一份信任原則（trust policy），它屬於資源型原則，規定哪個主體可以呼叫 `sts:AssumeRole`。信任原則並不是角色的權限原則。角色必須先有一條受允許的信任路徑才能取得暫時憑證，接著還需要權限來執行目標服務動作。

儲存貯體原則是附加在儲存貯體上的資源型原則。以下這份虛構的同帳戶原則，允許該角色讀取指定的輸入物件，並拒絕所有對該儲存貯體與其物件的非 TLS S3 請求。此讀取授權不會移除其他適用原則所授予的權限；而相符的明確拒絕一律會覆寫允許。

```json
{
  "Version": "2012-10-17",
  "Statement": [
    {
      "Sid": "DenyRequestsWithoutTLS",
      "Effect": "Deny",
      "Principal": "*",
      "Action": "s3:*",
      "Resource": [
        "arn:aws:s3:::agency-campaign-data",
        "arn:aws:s3:::agency-campaign-data/*"
      ],
      "Condition": { "Bool": { "aws:SecureTransport": "false" } }
    },
    {
      "Sid": "AllowReportRoleReadInput",
      "Effect": "Allow",
      "Principal": { "AWS": "arn:aws:iam::111122223333:role/reporting_lambda_role" },
      "Action": "s3:GetObject",
      "Resource": "arn:aws:s3:::agency-campaign-data/campaigns/q4.csv"
    }
  ]
}
```

報表函式與這兩個範例儲存貯體位於同一個帳戶中。其角色的身分原則僅允許對單一輸入鍵值執行 `s3:GetObject`，以及對單一報表鍵值執行 `s3:PutObject`，不包含 `s3:ListBucket`、刪除權限或萬用字元存取。儲存貯體原則可以額外加上資源端限制或明確拒絕；但如果其他適用原則授予了更寬廣的權限，光在儲存貯體原則新增允許並不會讓整體設計符合最小權限原則。在跨帳戶設計中，身分所屬帳戶必須授權其主體，資源所屬帳戶也必須在資源原則中授權該主體，兩邊缺一不可。在所有情況下，相符的明確拒絕都會覆寫允許。

此函式的代表性信任原則僅列出 Lambda 服務主體，不含任何存取金鑰或密碼：

```json
{
  "Version": "2012-10-17",
  "Statement": [
    {
      "Effect": "Allow",
      "Principal": { "Service": "lambda.amazonaws.com" },
      "Action": "sts:AssumeRole"
    }
  ]
}
```

角色的權限原則仍是前文所示那份獨立的雙物件身分原則。信任陳述式回答的是「誰可以取得這個角色」，而 `s3:GetObject` 與 `s3:PutObject` 陳述式回答的是「取得角色後可以做什麼」。部署負責人應在檢視 S3 權限之前，先確認函式所設定的執行角色與信任主體；若角色本身無法被擔任，早在 S3 權限派上用場之前就會失敗。

在進行唯讀稽核時，應分別檢視角色、其附加的受管原則與資源原則。角色文件會顯示其信任關係；檢查附加原則與內嵌原則可看出角色擁有的權限；S3 儲存貯體原則則提供資源端視角。請仔細比對確切的動作與 ARN：`s3:ListBucket` 適用於儲存貯體 ARN，而 `s3:GetObject`、`s3:PutObject` 與 `s3:DeleteObject` 則適用於物件 ARN。一份原則即使 JSON 語法完全合法，仍可能權限過大或指向錯誤的 ARN。

對於人類員工，IAM Identity Center permission sets 透過角色指派 AWS 帳戶存取權限並支援集中同盟。permission set 與工作負載執行角色並不是同一件事：請依照人員的職務選擇 permission set，並為需要暫時憑證的 EC2、Lambda 或其他 AWS 服務建立工作負載角色。約聘人員離職時，請移除其指派並依照文件化的撤銷程序處理已作用中的工作階段。切勿單憑上游身分已停用，就認定已核發的工作階段必然終止。

憑證報告很適合盤點 IAM 使用者密碼與存取金鑰，但它無法取代 IAM Identity Center 指派審查、角色信任審查或 S3 儲存貯體原則審查。經授權後，可使用讀取導向的 IAM 報告 API 產生並下載報告；但由於最近產生的報告可能會被重複使用，將它當作近期變更證據前請務必確認時間戳記。因為報告包含帳戶憑證狀態資訊，請僅將其儲存在核准的稽核位置，且絕對不要將機密數值或真實金鑰放進課程、終端機模擬資料或工單中。
