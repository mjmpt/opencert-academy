---
id: saa-l-1.1c
exam: saa-c03
exam_version: "exam guide revision 1.1 (2026-10-29)"
objective_ids: [saa-1.1]
lang: zh-hant
title: "多帳戶安全: Organizations、SCP、Control Tower、Identity Center 與聯合身分"
summary: "將帳戶防護欄與使用者存取分開，並沿著 AWS Organizations 階層驗證繼承的控制。"
origin: ai-draft
sources:
  - url: https://docs.aws.amazon.com/organizations/latest/userguide/orgs_manage_policies_scps.html
    title: "AWS Organizations service control policies"
    checked: 2026-12-23
    expect: ["management account", "service control policies"]
  - url: https://docs.aws.amazon.com/organizations/latest/userguide/orgs_manage_policies_rcps.html
    title: "AWS Organizations resource control policies"
    checked: 2026-12-23
    expect: ["maximum available permissions", "never grants permissions"]
  - url: https://docs.aws.amazon.com/controltower/latest/userguide/how-controls-work.html
    title: "How AWS Control Tower controls work"
    checked: 2026-12-23
    expect: ["detective", "proactive", "cloudformation hooks"]
  - url: https://docs.aws.amazon.com/singlesignon/latest/userguide/permissionsetsconcept.html
    title: "Manage AWS accounts with IAM Identity Center permission sets"
    checked: 2026-12-23
    expect: ["permission set", "collection"]
  - url: https://docs.aws.amazon.com/cli/latest/reference/organizations/list-policies-for-target.html
    title: "AWS CLI reference: list-policies-for-target"
    checked: 2026-12-23
    expect: ["attached directly", "service_control_policy"]
review:
  expert: { by: "", date: "" }
  second: { by: "", date: "" }
status: draft
---

:::brief 兩個併購而來的 AWS 帳戶必須遵循正式環境防護欄
一家公司併購了一項使用兩個 AWS 帳戶的服務。正式環境資源必須納入既有的日誌記錄與存取設計。開發人員需要在專用沙盒中擁有較寬的實驗權限。稽核人員詢問如何判斷某項限制是否繼承自組織單位、正確的工程師是否擁有帳戶存取權限，以及某次部署是被阻擋還是僅被標記。
:::

## 定義帳戶邊界與責任

AWS Organizations 將帳戶分組到組織單位（OU）中。先依共用需求分組，例如正式環境與沙盒。帳戶分隔資源擁有權，並為許多服務配額與權限建立邊界。OU 將帳戶分組以進行共同原則管理。當組織需要不同的維運人員與更強隔離時，請為日誌封存與稽核等責任保留個別帳戶。決定帳戶建立、原則變更與委派管理在何處執行。

當團隊需要受管的 landing zone 設定與可重複的帳戶納入流程時，請使用 AWS Control Tower。Account Factory 支援標準化帳戶佈建。在團隊接收帳戶前，定義必須存在哪些基準資源、授權角色與日誌設定。納入既有帳戶時，將其現有資源與組態和 landing zone 需求進行比對並確認相容性。在移動前記錄精確的 OU 與防護欄。某些應用程式仰賴在某個 OU 中允許但在另一個 OU 中受限的權限，因此請先測試其有文件記錄的路徑。

| 問題 | 機制 | 證據 |
|---|---|---|
| 此成員帳戶中受涵蓋的主體最多可以嘗試什麼操作？ | Service control policy | 直接與繼承的 SCP 以及使用預期主體驗證的請求 |
| 受涵蓋的組織資源上仍可能擁有什麼權限？ | Resource control policy | 支援的服務範圍與資源端防護欄 |
| 哪些員工可以使用指派的角色啟動帳戶工作階段？ | IAM Identity Center permission set 與指派 | 群組成員資格、帳戶指派與預期的成功登入 |
| 透過範本佈建的受支援資源能否在建立前通過基準？ | Control Tower 主動控制 | 受測範本的 CloudFormation 佈建結果 |
| 已部署的資源是否符合規則？ | 偵測控制 | 附有已記錄回應負責人的發現或合規結果 |

## 將防護欄與實際授權分開

SCP 限制成員帳戶中受影響主體的最大可能權限。它本身不會授予這些權限。例如，Identity Center permission set 可以提供描述 EC2 執行個體的權限，而 OU 原則可以約束超出已核准部署設計的動作。Organizations 管理帳戶中的使用者與角色不受 SCP 影響。請使用成員帳戶中審慎限定範圍的練習身分來測試防護欄，並將管理帳戶保留給必要的組織工作。

RCP 為組織內受支援的資源設定最大可用權限。RCP 是用於存取資源端的另一種原則類型。在依賴 RCP 之前，請檢查目前支援的服務清單。RCP 本身不會授予工程師存取權限。請將資源授權變更與授予權限的 IAM 原則以及適用的帳戶層級控制一起審查。從寬鬆資源範圍複製的原則可能會影響原變更工單未列出的應用程式。先從沙盒 OU 開始，測試已核准的應用程式路徑與被拒絕的請求。

IAM Identity Center permission set 是用於存取已指派 AWS 帳戶的可重複使用原則集合。使用相關的 permission set 將特定業務群組指派到目標帳戶。針對此次併購，應將維運團隊預期的正式環境讀取權限與沙盒部署權限分開指派。成功的單一登入只證明身分提供者允許該使用者通過。請確認指派的工作階段可用於目標帳戶，且另一個帳戶不在指派範圍內。對照已核准的登入程序檢查身分提供者的群組同步與 MFA 狀態。

## 移動期間檢查直接與繼承的原則

[Organizations AWS CLI 參考](https://docs.aws.amazon.com/cli/latest/reference/organizations/list-policies-for-target.html#examples)包含一個擷取直接附加到帳戶之 SCP 的範例。以下唯讀版本使用示範用成員帳戶 ID，並選取識別碼與名稱。請在沙盒中透過經授權的組織管理工作階段執行。

```bash
aws organizations list-policies-for-target \
  --target-id 111122223333 --filter SERVICE_CONTROL_POLICY \
  --query 'Policies[].{PolicyId:Id,Name:Name}' --output json
```

直接清單可能為空或只包含基準原則，而更多限制是透過繼承生效。請檢查帳戶的父 OU 以及直到組織根目錄的每一層上層。使用 OU 或根目錄 ID 執行相同命令以檢查這些層級上的直接附加。閱讀每份原則中的適用規則與條件。單靠附加的原則名稱無法證明它允許哪些操作。請在變更記錄中保留階層、直接原則 ID 以及經核實的精確操作。

例如，正式環境 OU 允許在已核准區域執行唯讀稽核工作流程，而沙盒 OU 具有不同基準。移動併購帳戶時，請檢查哪些父原則會變更，接著在該帳戶內使用經核准的合成部署或讀取驗證結果。將使用者使用的 permission set 與請求記錄中的角色工作階段身分進行比較。如果操作遭拒絕，請在審查中同時保留 IAM 權限陳述式與適用的組織原則參考。不要依賴從管理帳戶重現來判斷成員帳戶 SCP 是否適用。

## 依據保證需求選擇 Control Tower 行為

預防性控制限制選定的操作。偵測控制可識別組態違反規則的已部署資源，並提供團隊調查證據。主動控制可在透過 CloudFormation 佈建前檢查受支援的資源宣告。請確認所選特定控制的實作方式及其涵蓋的帳戶與區域。如果工程師透過另一條路徑建立資源，針對 CloudFormation 的主動控制本身不會驗證該部署路徑。

記錄帳戶的首次正式環境部署，並核實預期的集中日誌目的地收到其記錄。指派一位負責人處理偵測結果，以及一位負責人核准暫時例外。演練當納入或 OU 移動意外變更所需權限時，團隊如何將帳戶恢復為先前已核准的狀態。標籤正確的帳戶仍可能出現偏差或缺少群組指派。以觀察到的應用程式行為與帳戶控制關閉工單。

:::exam-lens 找出權限授予與組織限制
Organizations 提供階層。SCP 與 RCP 在支援範圍內設定限制，Identity Center 將使用者與群組指派到 permission set，Control Tower 提供 landing zone 控制。在判斷最終存取結果之前，請先檢查繼承的原則路徑與實際的帳戶工作階段。
:::

## 將移動記錄為一項變更

移動前擷取帳戶清冊，並記錄兩條 OU 路徑上的原則附加情形。請工作負載擁有者執行一次唯讀正式環境檢查，並在適當的測試帳戶中執行一般測試部署。應用程式擁有者可在其他帳戶跟進相同路徑之前找出新防護欄造成的失敗。
