---
id: saa-l-1.1c
exam: saa-c03
lang: zh-hant
title: "多帳戶安全性：Organizations、SCP、Control Tower、Identity Center 與聯合身分"
summary: "使用 Organizations、服務控制原則、Control Tower、IAM Identity Center 與目錄聯合身分，為多個 AWS 帳戶設計安全策略。"
---

## 情境

一家金融科技公司在兩年內從 3 個 AWS 帳戶成長到 40 個。每個帳戶都有自己的 IAM 使用者。部分團隊為了省錢而關閉了 CloudTrail，有個帳戶在未經核准的區域中執行，而且稽核團隊無法取得誰能存取什麼的清單。資安長（CISO）要求建立一個架構，使新帳戶一建立就具備預設護欄、員工只需登入一次，並且特定動作對所有人（包括帳戶管理員）都會遭到封鎖。

## 核心知識

### 為什麼需要多個帳戶

AWS 帳戶是針對權限、配額、帳單與影響半徑（blast radius）最強力的隔離邊界。公司會依環境（正式環境、測試）、工作負載、團隊與功能（安全性、日誌記錄、共用服務）來拆分帳戶。一個帳戶中的入侵事件或失誤不會波及另一個帳戶。其代價是管理負擔，而 AWS Organizations、Control Tower 與 IAM Identity Center 正是為消除此負擔而設計。

### AWS Organizations

AWS Organizations 讓您建立帳戶或邀請帳戶加入單一**組織（organization）**，頂層為**管理帳戶（management account）**。帳戶位於可巢狀排列的**組織單位（organizational units, OUs）**中。您將原則附加到根目錄、OU 或帳戶，原則會向下繼承。Organizations 也提供合併帳單（consolidated billing），由單一付款帳戶接收合併帳單，並跨帳戶套用大量折扣。Organizations 支援數種原則類型，包括服務控制原則（SCP）、標籤原則、備份原則與 AI 服務退出原則。

常見的配置包含 Security、Infrastructure、Workloads（其下有 Prod 與 NonProd）、Sandbox 與 Suspended 等 OU。管理帳戶不應承載任何工作負載。請將其保留用於帳單與組織管理。

### 服務控制原則

SCP 是針對成員帳戶中 IAM 使用者與角色可用最大權限的護欄。重要特性如下：

- SCP 永遠不會授予權限。身分必須同時在其自身原則中有允許，且未被 SCP 阻擋。
- SCP 套用於成員帳戶中的每個主體，包括該帳戶的根使用者。它們不套用於管理帳戶。
- 它們不影響服務連結角色。
- 有效權限是從根目錄向下到該帳戶每一層 SCP 的交集。
- 存在兩種常見策略。**拒絕清單（deny list）**保留預設的 `FullAWSAccess` 原則並新增明確拒絕。**允許清單（allow list）**移除 `FullAWSAccess` 並僅列出允許的服務。拒絕清單較容易維護。

常見的 SCP 用途包括：封鎖離開組織、防止停用 CloudTrail、GuardDuty 或 Config、使用 `aws:RequestedRegion` 限制區域、要求加密，以及禁止建立帶有存取金鑰的 IAM 使用者。

### AWS Control Tower

Control Tower 使用最佳實務藍圖來設定與治理多帳戶環境，稱為**登陸區（landing zone）**。它會建立 OU 結構、日誌封存帳戶與稽核帳戶、跨帳戶啟用 CloudTrail 與 Config，並設定 IAM Identity Center。**控制項（Controls）**（舊稱護欄 guardrails）分為預防性（以 SCP 或資源控制原則實作）、偵測性（以 AWS Config 規則實作）或主動性（CloudFormation hooks）。**Account Factory** 可佈建符合基準的新帳戶。當您想要現成的受治理基準而不願自行建置時，請選擇 Control Tower；當您需要自訂結構並將以程式碼管理基準時，請單獨選擇 Organizations。

### IAM Identity Center

IAM Identity Center 是為您的員工提供 AWS 帳戶與應用程式單一登入（SSO）存取的建議方式。它建置在 Organizations 之上。您可以連線一個身分來源：內建的 Identity Center 目錄、Active Directory（透過 AWS Managed Microsoft AD 或 AD Connector），或支援 SAML 2.0 與 SCIM 佈建的外部身分識別提供者。接著您建立**權限集（permission sets）**（即原則範本），並使用權限集將使用者或群組指派給帳戶。Identity Center 會在每個目標帳戶中建立一個角色，使用者則透過存取入口網站或 CLI (`aws sso login`) 取得短期憑證。

### 聯合身分與目錄服務

當身分已存在於企業目錄中時，請使用聯合身分。有兩條主要路徑與幾種常見選擇：

| 需求 | 選擇 |
|---|---|
| 員工存取多個帳戶與應用程式 | IAM Identity Center 搭配企業 IdP 或 AD |
| 單一帳戶、現有的 SAML IdP、無 Identity Center | IAM SAML 身分識別提供者與每個群組對應的角色 |
| Windows 工作負載需要在 AWS 中使用 Active Directory | AWS Managed Microsoft AD，必要時與內部部署 AD 建立信任 |
| 代理登入至現有的內部部署 AD 而不複製資料 | AD Connector |
| 您應用程式的客戶登入 | Amazon Cognito（與員工存取是不同的問題） |

### 跨帳戶共用資源

AWS Resource Access Manager (RAM) 可與其他帳戶或 OU 共用資源，例如 VPC 子網路、Transit Gateway 連接、Route 53 Resolver 規則與 License Manager 組態，而無需複製它們。組織內的共用只需啟用一次，不需要邀請。共用服務帳戶擁有一座 VPC 並將其子網路共用給工作負載帳戶，讓每個團隊在自己未擁有的子網路中啟動資源。

## 實務運作方式

以下 SCP 範例會封鎖在兩個核准區域之外的動作（全球服務除外），並保護安全服務不被關閉。它附加到 Workloads OU。

```json
{
  "Version": "2012-10-17",
  "Statement": [
    {
      "Sid": "DenyOutsideApprovedRegions",
      "Effect": "Deny",
      "NotAction": ["iam:*", "organizations:*", "route53:*", "cloudfront:*", "support:*", "sts:*"],
      "Resource": "*",
      "Condition": {
        "StringNotEquals": { "aws:RequestedRegion": ["eu-west-1", "eu-central-1"] }
      }
    },
    {
      "Sid": "ProtectSecurityServices",
      "Effect": "Deny",
      "Action": ["cloudtrail:StopLogging", "cloudtrail:DeleteTrail", "guardduty:DeleteDetector", "config:StopConfigurationRecorder"],
      "Resource": "*"
    }
  ]
}
```

導入步驟：

1. 在管理帳戶中啟用 Control Tower，並選擇主要區域（home Region）與受治理區域（governed Regions）。
2. 將現有帳戶移入新的 OU（註冊納管它們），使其接收基準設定。
3. 將企業身分識別提供者連線至 IAM Identity Center，並啟用 SCIM 以同步群組。
4. 建立權限集（ReadOnly、Developer、Admin），並將群組指派給帳戶。
5. 在 Sandbox OU 上測試 SCP 後，將其附加到 Workloads OU。錯誤的 SCP 可能會鎖住整個帳戶。
6. 確認 SSO 存取正常後，刪除舊的 IAM 使用者。

## 常見誤區

- **期待 SCP 授予存取權限。** 它只會限制權限。如果 IAM 中沒有允許，什麼都無法運作。
- **一開始就將嚴格的 SCP 附加到根目錄。** 請先在沙盒 OU 中測試。不良的拒絕原則會阻擋其下的所有項目。
- **忘記 SCP 會略過管理帳戶。** 請勿在管理帳戶中執行工作負載。
- **在每個帳戶中使用 IAM 使用者，而非 Identity Center。** 這會成倍增加憑證與稽核工作。
- **混淆 Cognito 與 Identity Center。** Cognito 用於您應用程式的客戶，Identity Center 用於您的員工。
- **允許清單 SCP 未包含足夠服務。** 這會無聲無息地導致新服務失效。除非合規制度明確要求允許清單，否則請優先使用拒絕清單。

## 考試重點

- 建議使用搭配 OU 與 SCP 的 Organizations 來實現組織層級的護欄。
- 選擇 Control Tower 來建立受治理的登陸區，並使用 Account Factory 建立新帳戶。
- 選擇 IAM Identity Center 進行員工 SSO，以及正確的目錄選項（Managed AD、AD Connector、外部 IdP）。
- 將有效權限預測為 IAM 原則與 SCP 的交集。
- 選擇 RAM 來共用子網路等資源而不進行複製。

## 總結

- 多帳戶提供隔離性。Organizations 增加結構、合併帳單與原則管理。
- SCP 限制成員帳戶中所有主體（包括根使用者）的權限，但永遠不授予權限。
- Control Tower 使用預防性、偵測性與主動性控制項來建置與治理登陸區。
- IAM Identity Center 透過權限集提供跨帳戶的員工 SSO。
- 選擇符合現有身分系統的目錄選項。
- RAM 跨帳戶共用資源而無需重複建立。
