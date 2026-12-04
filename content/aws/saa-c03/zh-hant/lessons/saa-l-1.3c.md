---
id: saa-l-1.3c
exam: saa-c03
lang: zh-hant
title: "資料保護、治理與復原：S3 控制項、Object Lock、Backup 與合規"
summary: "套用資料存取、保留、分類、備份與複寫控制項，以滿足法規遵循與復原需求。"
---

## 情境

一家區域性銀行必須將貸款記錄維持七年不變，證明包含管理員在內的任何人都無法竄改這些記錄，在發生錯誤更新後能將資料庫還原至過去 35 天內的任意時間點，並在第二個區域保存關鍵資料的副本。該銀行還需要 AWS 針對其自身控制項所發布的合規報告，以提供給銀行自身的稽核人員。架構設計必須將保留規則、存取控制與復原機制連結起來。

## 核心知識

### 資料分類與治理

治理始於了解您持有哪些資料。依據敏感度（公開、內部、機密、受管制）分類資料，並加上標籤（tag），讓政策能夠跟隨標籤套用。Amazon Macie 可在 S3 中探索敏感資料。標籤型存取控制（ABAC）讓 IAM 政策能比較主體標籤與資源標籤。AWS Lake Formation 為資料湖新增了資料行與資料列層級的權限。AWS Organizations 標籤政策可維持標籤的一致性。AWS Config 與 Security Hub 會檢查儲存貯體與磁碟區是否已加密且未公開。

### 控制對 S3 資料的存取

S3 提供多個共同評估的控制層級：

- 帳戶與儲存貯體層級的 **Block Public Access** 會覆寫公開 ACL 與政策。除非儲存貯體必須公開，否則請為所有帳戶啟用此功能。
- 用於跨帳戶與條件式存取的**儲存貯體政策**（`aws:SourceVpce`、`aws:PrincipalOrgID`、`aws:SecureTransport`）。
- 將 **Object Ownership** 設為「bucket owner enforced」（強制儲存貯體擁有者）會停用 ACL，使政策成為唯一的存取控制機制。
- **存取點（Access points）**為共用儲存貯體上的每個應用程式提供各自的名稱與政策。
- **預先簽章 URL（Presigned URLs）**提供單一物件的限時存取權。
- **MFA Delete**（搭配版本控制）要求必須通過 MFA 才能刪除版本或變更版本控制設定。

### 保留與不可變性

**S3 版本控制（Versioning）**會保留物件的每個版本，因此覆寫或刪除操作都可以復原。刪除操作會新增刪除標記，而不是移除資料。**S3 Object Lock** 提供單寫多讀（WORM）保護，並於啟用版本控制的儲存貯體上運作。它有兩種保留模式：

| 模式 | 誰能在到期前移除保護 | 典型用途 |
|---|---|---|
| 控管模式（Governance） | 擁有特殊權限（`s3:BypassGovernanceRetention`）的使用者 | 保留彈性退出機制的內部保留規則 |
| 合規模式（Compliance） | 沒有人，包含根使用者在內。保留期間無法縮短。 | 要求不可變性的法規 |

**法律保留（Legal hold）**獨立於保留期間之外。它會防止物件遭到刪除直到解除為止，且沒有到期日。**S3 Glacier Vault Lock** 為 S3 Glacier 保存庫提供類似的鎖定功能。S3 **生命週期規則**會移動並讓物件過期，確保資料在保留期間結束時遭到刪除。

### 備份與複寫

**AWS Backup** 是跨多種服務的集中式備份政策服務，涵蓋 EC2 與 EBS、RDS 與 Aurora、DynamoDB、EFS、FSx、S3、DocumentDB、Neptune、Storage Gateway 等服務。**備份計畫（backup plan）**定義排程、時間窗口、生命週期（移轉至冷儲存與到期）以及複製規則。備份會存入**備份保存庫（backup vault）**，保存庫可透過 **Vault Lock**（WORM）鎖定，並可進行跨區域與跨帳戶複製。AWS Backup 透過 **Backup Audit Manager** 支援組織層級的政策與稽核架構。

服務原生的選項同樣重要：

- **RDS 自動備份**提供保留期間內（1 至 35 天）的時間點復原，而**手動快照**會持續保留直到被刪除。
- **EBS 快照**為增量備份，並在幕後儲存於 S3。Amazon Data Lifecycle Manager 可自動化管理這些快照。
- **DynamoDB** 提供隨需備份與過去 35 天的時間點復原。
- **S3 複寫（Replication）**：跨區域複寫（CRR）與同區域複寫（SRR）會非同步複製新物件，且來源與目的地儲存貯體皆需啟用版本控制。現有物件需使用 Batch Replication 進行複製。Replication Time Control 為大多數物件提供 15 分鐘的複寫目標時間。

### 滿足法規遵循需求

AWS 採用責任共擔模式：AWS 負責驗證基礎設施，您必須設定自己的工作負載。**AWS Artifact** 是存取 AWS 合規報告（SOC、PCI、ISO）與協議的入口網站。**AWS Audit Manager** 為您自身的控制項蒐集證據。**AWS Config 合規性套件（conformance packs）**與 Security Hub 標準會檢查組態設定。區域選擇以及限制區域的服務控制政策（SCP）有助於滿足資料落地（data residency）需求。

## 實務運作方式

銀行的架構設計：

1. 建立儲存貯體時同時啟用版本控制與 Object Lock。在合規模式（Compliance mode）下設定七年的預設保留期間。
2. 開啟 Block Public Access、強制儲存貯體擁有者（bucket-owner-enforced）擁有權，以及使用客戶受管金鑰的 SSE-KMS 加密。
3. 設定 CRR 至第二個區域中的儲存貯體，並在該區域設定複本金鑰。
4. 新增生命週期規則，在 90 天後將物件移至 S3 Glacier Flexible Retrieval，並在保留期間結束後讓目前版本過期。
5. 為 RDS 資料庫建立 AWS Backup 計畫：每日備份並保留 35 天，複製到另一個區域的保存庫並鎖定該保存庫。
6. 從 AWS Artifact 下載 AWS SOC 與 PCI 報告提供給稽核人員，並在 Audit Manager 中對應銀行自身的控制項。

可透過 CLI 設定預設保留期間：

```bash
aws s3api put-object-lock-configuration --bucket loan-records-prod \
  --object-lock-configuration '{"ObjectLockEnabled":"Enabled","Rule":{"DefaultRetention":{"Mode":"COMPLIANCE","Years":7}}}'
```

針對錯誤更新執行時間點還原：

```bash
aws rds restore-db-instance-to-point-in-time --source-db-instance-identifier loans-db \
  --target-db-instance-identifier loans-db-restore --restore-time 2026-11-20T09:15:00Z
```

## 常見誤區

- **在監管機構要求不可變性時選擇控管模式（Governance mode）。** 合規模式（Compliance mode）才是任何人都無法略過的模式。
- **未經規劃就在儲存貯體建立後才啟用 Object Lock。** 這需要啟用版本控制，且您應該在載入資料前先規劃好。
- **預期複寫會自動複製刪除操作或現有物件。** 現有物件需要使用 Batch Replication，且刪除標記預設不會被複寫。
- **僅將備份保留在相同的帳戶與區域中。** 帳戶遭入侵或區域性事件也會同時影響備份。請進行跨帳戶與跨區域複製。
- **混淆 Artifact 與 Audit Manager。** Artifact 提供的是 AWS 的報告。Audit Manager 則是蒐集您自己的證據。
- **依賴 ACL。** 請使用強制儲存貯體擁有者設定來停用 ACL，並改用政策。

## 考試重點

- 根據保留需求選擇 Object Lock 模式、法律保留與 Vault Lock。
- 結合版本控制、MFA Delete 與複寫以防範刪除操作。
- 針對集中式、政策驅動的備份選擇 AWS Backup，針對時間點復原則使用原生功能。
- 使用 Artifact 取得 AWS 合規文件，並使用 Macie、Config 與 Lake Formation 進行治理。
- 設計跨區域與跨帳戶複製以進行災難復原。

## 總結

- 分類並標記資料，接著透過政策、Block Public Access 與標籤強制執行存取控制。
- 版本控制可防範覆寫與刪除。Object Lock 在控管模式或合規模式下提供 WORM 保留保護。
- AWS Backup 集中管理備份計畫、保存庫、跨區域複製與 Vault Lock。
- S3 複寫需要啟用版本控制，且預設僅涵蓋新物件。
- RDS 與 DynamoDB 提供最長 35 天的時間點復原。
- Artifact 提供 AWS 合規報告，Audit Manager 為您的控制項蒐集證據。
