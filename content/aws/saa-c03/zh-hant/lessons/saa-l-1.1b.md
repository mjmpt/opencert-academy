---
id: saa-l-1.1b
exam: saa-c03
exam_version: "exam guide revision 1.1 (2026-10-29)"
objective_ids: [saa-1.1]
lang: zh-hant
title: "角色、STS 與跨帳戶存取: 以角色為基礎的存取控制"
summary: "設定跨帳戶角色信任，限定所產生暫時工作階段的範圍，並使用經授權的測試角色驗證存取權限。"
origin: ai-draft
sources:
  - url: https://docs.aws.amazon.com/IAM/latest/UserGuide/tutorial_cross-account-with-roles.html
    title: "Delegate access across AWS accounts using IAM roles"
    checked: 2026-12-23
    expect: ["destination account", "originating account"]
  - url: https://docs.aws.amazon.com/IAM/latest/UserGuide/id_roles_common-scenarios_third-party.html
    title: "Access to AWS accounts owned by third parties"
    checked: 2026-12-23
    expect: ["external id", "confused deputy"]
  - url: https://docs.aws.amazon.com/IAM/latest/UserGuide/id_roles_use_passrole.html
    title: "Grant a user permissions to pass a role to an AWS service"
    checked: 2026-12-23
    expect: ["iam:passrole", "iam:passedtoservice"]
  - url: https://docs.aws.amazon.com/cli/latest/reference/sts/assume-role.html
    title: "AWS CLI reference: sts assume-role"
    checked: 2026-12-23
    expect: ["assumedroleuser", "role chaining", "durationseconds"]
  - url: https://docs.aws.amazon.com/cli/latest/reference/sts/get-caller-identity.html
    title: "AWS CLI reference: sts get-caller-identity"
    checked: 2026-12-23
    expect: ["account", "arn"]
review:
  expert: { by: "", date: "" }
  second: { by: "", date: "" }
status: draft
---

:::brief 報告執行器需要跨兩個帳戶存取
一家媒體公司在維運帳戶中使用工作負載角色執行報告。整理後的月度報告存放在另一個財務帳戶中。團隊需要讓執行器讀取已核准的報告，並將原始資料與上傳操作排除在授權之外。安全團隊也詢問如何區分執行器的活動與維運帳戶中持有無關角色的員工活動。
:::

## 分別定義進入角色與後續存取

IAM 角色具有定義誰或什麼可以擔任它的信任原則。其權限原則用來決定所產生工作階段可以執行的操作。AWS Security Token Service 核發的暫時憑證代表所擔任的角色工作階段。底層應用程式應使用受支援的憑證提供者來取得並續期暫時憑證。員工可透過身分聯合取得暫時角色工作階段。工作負載則從執行它們的服務取得適當角色，例如 EC2 執行個體設定檔、ECS 任務角色或 Lambda 執行角色。

對於透過角色進行的跨帳戶存取，來源帳戶會授權呼叫方對預期的目的角色呼叫 `sts:AssumeRole`。目的角色的信任原則允許來源主體在符合條件的情況下擔任它。呼叫成功後，AWS 會評估使用該目的角色工作階段發起的存取嘗試。信任原則本身不會授予資料存取權限。請檢視角色權限、資源原則、服務需求以及適用的帳戶控制。

| 問題 | 需要檢查的組態 | 演練觀察結果 |
|---|---|---|
| 維運執行器能否啟動財務角色工作階段？ | 允許擔任特定財務角色的來源權限與目的端信任 | 呼叫傳回預期的角色工作階段身分 |
| 該財務工作階段能否讀取已核准的 S3 物件？ | 目的角色請求的動作與資源範圍，以及適用的資源規則 | 已知的訓練報告可成功開啟 |
| 工作階段能否讀取未核准的訓練報告或上傳報告？ | 最小權限限制與資源端控制 | 服務拒絕超出範圍的請求 |
| 不在已核准執行者群組中的員工能否使用相同路徑？ | 員工實際角色對應的來源端與目的端組態 | 擔任角色的嘗試遭拒絕 |

STS 會隨暫時存取憑證傳回工作階段權杖與到期時間。應用程式需要所有必要項目以及到期前的續期計畫。請勿將暫時憑證留在支援日誌與螢幕截圖中。如果角色工作階段再擔任另一個角色，CLI 與 API 的角色鏈會將下一個工作階段限制為一小時。可能持續更久的工作需要經核准的重新整理機制或另一條指定的憑證路徑。

## 調整廠商的受信任角色範例

[AWS 跨帳戶委派教學](https://docs.aws.amazon.com/IAM/latest/UserGuide/tutorial_cross-account-with-roles.html)說明來源執行者如何擔任目的帳戶中的角色以存取 S3。此範例只信任來源帳戶中一個具名工作負載角色。帳戶 ID 與角色名稱均為預留位置。信任原則屬於目的角色。必須由另一個目的權限原則允許特定的已核准物件讀取。

```json
{
  "Version": "2012-10-17",
  "Statement": [
    {
      "Effect": "Allow",
      "Principal": {
        "AWS": "arn:aws:iam::111122223333:role/ReportRunnerTraining"
      },
      "Action": "sts:AssumeRole"
    }
  ]
}
```

請要求擁有帳戶的團隊為其 `ReportRunnerTraining` 角色授予對預期目的角色 ARN 呼叫 `sts:AssumeRole` 的權限。將目的帳戶中的權限繫結到合成報告，接著依任務設定角色的最大工作階段持續時間。當請求只指定單一自動化角色時，避免給予整個團隊廣泛信任。為了便於追蹤，請在 CloudTrail 中檢視來源事件與目的工作階段身分。使用一致的工作階段名稱或受支援的來源身分配置，協助維運人員將活動與觸發作業連結起來。

在經授權的雙帳戶沙盒中，使用來源設定檔執行 [STS assume-role 命令](https://docs.aws.amazon.com/cli/latest/reference/sts/assume-role.html)。此範例請求一個短工作階段並只印出其角色識別碼。這只是擔任角色檢查，獨立於資源動作測試。如果角色已在經核准的 AWS CLI 憑證設定檔中設定，請使用該設定檔執行資源檢查，而不要顯示或手動複製暫時憑證。

```bash
aws sts assume-role --profile operations-training \
  --role-arn arn:aws:iam::444455556666:role/ApprovedReportReaderTraining \
  --role-session-name reconciliation-test \
  --duration-seconds 900 \
  --query 'AssumedRoleUser.Arn' --output text
```

測試資源前，請使用目的角色設定檔執行 `aws sts get-caller-identity`，確認帳戶與角色工作階段 ARN。接著使用同一設定檔讀取一個已核准的訓練物件，並嘗試範圍外的讀取或寫入。只成功擔任角色並不能證明物件讀取已獲授權。即使原則正確，憑證續期問題也可能導致作業停止。請包含一次第一個短工作階段結束後的測試，確認工作負載遵循預期的續期路徑。

## 將第三方存取與角色傳遞限定在任務範圍內

當第三方服務代表多位客戶擔任客戶角色時，請使用 AWS external ID 設計，並為每段客戶關係指派唯一值。針對提供者預期的信任主體與 external ID 設定信任原則。該值用於信任檢查中識別關係。請將 IAM 驗證與範圍受限的角色權限視為保護資料的控制措施。要求提供者使用指派的 ID 完成一次成功的訓練測試，並在沙盒中確認缺少必要 ID 時存取遭拒絕。退場時，移除信任項目並檢查任何獨立的資源權限。

向 AWS 服務傳遞角色是另一項操作。部署角色可能需要 `iam:PassRole` 權限來為 Lambda 函式選擇執行角色。在受支援的情況下，將該權限限定於已核准的角色 ARN 與目的 AWS 服務。Lambda 服務會依其信任原則擔任執行角色。部署函式的人員不需要在自己的工作階段中擁有函式執行權限。請在部署審查中包含已核准的執行角色 ARN 與接收服務。

:::exam-lens 追蹤每次交接中的主體
檢查誰可以擔任角色、AWS 建立了哪個工作階段以及該工作階段可以做什麼。對於第三方委派，在信任端確認預期的 external ID。對於服務部署，找出部署者可傳遞的角色以及將使用該角色的服務。
:::

## 一起審查呼叫方與目的端

在演練期間，來源帳戶維運人員會在嘗試切換角色前檢查作用中的身分。目的團隊擁有信任原則並確認呼叫方 ARN。記錄擔任角色呼叫傳回的 ARN，接著使用已設定為擔任該角色的已核准訓練設定檔進行另一個唯讀目的檢查。傳回的角色 ARN 證明信任路徑有效。物件讀取證明隨後針對該物件的 AWS API 授權有效。請獨立審查這兩項結果。

使用目的帳戶從未核准的角色安排第二次演練。預期結果是擔任角色失敗。將預期的拒絕與成功的測試和部署決策一併保留。如果外部廠商輪換至新的 AWS 角色，請透過核准流程更新信任條件並重複兩項測試。合約結束時，移除信任項目並同時檢視授予該廠商的任何既有資源原則權限。只變更角色信任會讓其他已核准的存取路徑留在未審查狀態。
