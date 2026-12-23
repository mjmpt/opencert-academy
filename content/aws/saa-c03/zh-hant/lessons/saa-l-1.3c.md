---
id: saa-l-1.3c
exam: saa-c03
exam_version: "exam guide revision 1.1 (2026-10-29)"
objective_ids: [saa-1.3]
lang: zh-hant
title: "資料保護、治理與復原: S3 控制、Object Lock、Backup 與合規性"
summary: "套用資料存取、保留、分類、備份與複寫控制以符合合規與復原需求。"
origin: ai-draft
sources:
  - url: https://docs.aws.amazon.com/AmazonS3/latest/userguide/object-lock.html
    title: "Locking objects with Object Lock"
    checked: 2026-12-23
    expect: ["object lock", "compliance mode"]
  - url: https://docs.aws.amazon.com/AmazonS3/latest/userguide/Versioning.html
    title: "Retaining multiple versions of objects with S3 Versioning"
    checked: 2026-12-23
    expect: ["versioning"]
  - url: https://docs.aws.amazon.com/AmazonS3/latest/userguide/replication.html
    title: "Replicating objects within and across Regions"
    checked: 2026-12-23
    expect: ["replication"]
  - url: https://docs.aws.amazon.com/aws-backup/latest/devguide/whatisbackup.html
    title: "What is AWS Backup?"
    checked: 2026-12-23
    expect: ["backup plan", "vault"]
  - url: https://docs.aws.amazon.com/artifact/latest/ug/what-is-aws-artifact.html
    title: "What is AWS Artifact?"
    checked: 2026-12-23
    expect: ["compliance"]
  - url: https://docs.aws.amazon.com/cli/latest/reference/s3api/get-object-lock-configuration.html
    title: "Get the Object Lock configuration with AWS CLI"
    checked: 2026-12-23
    expect: ["get-object-lock-configuration", "defaultretention"]
  - url: https://docs.aws.amazon.com/AmazonS3/latest/userguide/object-lock-configure.html
    title: "Configuring S3 Object Lock"
    checked: 2026-12-23
    expect: ["existing s3 bucket", "object lock"]
  - url: https://docs.aws.amazon.com/aws-backup/latest/devguide/point-in-time-recovery.html
    title: "Continuous backups and point-in-time recovery"
    checked: 2026-12-23
    expect: ["snapshot backups", "point-in-time recovery"]
review:
  expert: { by: "", date: "" }
  second: { by: "", date: "" }
status: draft
---

## 情境

一家區域銀行必須將貸款記錄維持不變七年，證明包括管理員在內的任何人都未竄改，在錯誤更新後能將資料庫還原至過去 35 天內的任意時間點，並在第二個區域保留關鍵資料複本。它也需要 AWS 發布之關於自身控制的合規報告供銀行稽核人員檢視。設計必須連結保留規則、存取控制與復原。

## 核心知識

### 資料分類與治理

治理始於了解您擁有的資料。依敏感度（公開、內部、機密、受監管）分類資料，並以標籤標示讓原則得以跟隨標籤。Amazon Macie 可在 S3 中找出機敏資料。以標籤為基礎的存取控制（ABAC）讓 IAM 原則可比較主體標籤與資源標籤。AWS Lake Formation 為資料湖新增資料欄與資料列層級權限。AWS Organizations 標籤原則維持標籤一致。AWS Config 與 Security Hub 檢查儲存貯體與磁碟區是否已加密且非公開。

### 控制 S3 資料存取

S3 提供多層同時評估的控制：

- 帳戶與儲存貯體層級的 **Block Public Access** 會覆寫公開 ACL 與原則。除非儲存貯體必須公開，否則請在所有帳戶啟用。
- 用於跨帳戶與條件式存取的**儲存貯體原則**（`aws:SourceVpce`、`aws:PrincipalOrgID`、`aws:SecureTransport`）。
- 將 **Object Ownership** 設為 "bucket owner enforced" 可停用 ACL，使原則成為唯一的存取控制方式。
- **Access points** 為共用儲存貯體上的每個應用程式提供獨立名稱與原則。
- **預先簽署 URL** 為單一物件提供限時存取。
- **MFA Delete**（搭配版本控制）要求刪除版本或變更版本控制時使用 MFA。

### 保留與不可變性

**S3 Versioning** 會保留物件的每個版本，因此可以復原覆寫或刪除。刪除會新增刪除標記而不是移除資料。**S3 Object Lock** 在啟用版本控制的儲存貯體上提供 WORM（單次寫入多次讀取）保護，具有兩種保留模式：

| 模式 | 誰能在結束前移除保護 | 典型用途 |
|---|---|---|
| Governance | 擁有特殊權限（`s3:BypassGovernanceRetention`）的使用者 | 允許例外的內部保留規則 |
| Compliance | 包含根使用者在內的任何人都不能。保留期不可縮短。 | 要求不可變性的法規 |

**法律保留（legal hold）**與保留期間分開。在移除前會阻止刪除，且沒有到期日。**S3 Glacier Vault Lock** 為 S3 Glacier 保存庫提供類似鎖定。S3 **生命週期規則**可轉換物件並讓符合條件的版本過期。讓目前版本過期可能建立刪除標記。受保護版本在保留期與任何法律保留允許刪除前，仍可透過版本 ID 復原。

### 備份與複寫

**AWS Backup** 是跨多項服務的集中備份原則服務：EC2 與 EBS、RDS 與 Aurora、DynamoDB、EFS、FSx、S3、DocumentDB、Neptune、Storage Gateway 等。**備份計畫**定義排程、視窗、生命週期（轉換至冷儲存與過期）與複製規則。備份進入**備份保存庫（backup vault）**，可用 **Vault Lock**（WORM）鎖定並跨區域與跨帳戶複製。透過 **Backup Audit Manager** 支援全組織原則與稽核架構。

服務原生選項同樣重要：

- **RDS 自動備份**在保留期間（1 至 35 天）內提供時間點復原，**手動快照**則會保留至被刪除。
- **EBS 快照**為增量方式並在背景存於 S3。Amazon Data Lifecycle Manager 可自動化它們。
- **DynamoDB** 提供隨選備份與可設定的 1 至 35 天時間點復原。
- **S3 複寫**：CRR（Cross-Region Replication）與 SRR（Same-Region Replication）非同步複製新物件，需要兩個儲存貯體皆啟用版本控制。既有物件需使用 Batch Replication 複製。Replication Time Control 為大多數物件新增 15 分鐘複寫目標。

### 符合合規需求

AWS 採用共同責任模型：AWS 認證基礎架構，您負責設定工作負載。**AWS Artifact** 是取得 AWS 合規報告（SOC、PCI、ISO）與協議的入口網站。**AWS Audit Manager** 為您自身的控制收集證據。**Config 符合性套件**與 Security Hub 標準檢查組態。區域選擇與限制區域的 SCP 有助於符合資料落地需求。

## 實務運作方式

針對該銀行的設計：

1. 在新的通用儲存貯體上啟用版本控制與 Object Lock，或評估既有儲存貯體的文件化步驟。在 Compliance 模式下設定七年預設保留期。
2. 啟用 Block Public Access、bucket-owner-enforced 擁有權以及使用客戶受管金鑰的 SSE-KMS。
3. 設定前往第二個區域儲存貯體的 CRR，並在該區域準備複本金鑰。
4. 設定 90 天後的生命週期轉換，並另外定義非目前版本過期規則。驗證保留版本與法律保留能存留於生命週期原則下。
5. 對受支援的來源資料庫使用保留 35 天的連續備份。新增每日快照備份規則並複製到復原區域的已鎖定保存庫。將該複本視為獨立復原點。
6. 為稽核人員從 AWS Artifact 下載 AWS SOC 與 PCI 報告，並在 Audit Manager 中對應銀行自身的控制。

改編自 AWS CLI `get-object-lock-configuration` 範例。請使用已啟用 Object Lock 且啟用版本控制的通用訓練儲存貯體，並提供實際帳戶 ID。此命令只顯示儲存貯體預設值，不會變更保留期或存取個別物件。

```bash
aws s3api get-object-lock-configuration \
  --bucket amzn-s3-demo-bucket \
  --expected-bucket-owner 111122223333 \
  --query 'ObjectLockConfiguration.{Enabled:ObjectLockEnabled,Mode:Rule.DefaultRetention.Mode,Years:Rule.DefaultRetention.Years}' \
  --output json
```

對於銀行組態，預期為 `Enabled`、`COMPLIANCE` 與 `7`。若缺少預設欄位，審查者必須調查儲存貯體規則。由於明確的版本層級設定可能優先，請另外檢查個別物件版本。僅在核實法規、以短期資料完成測試並確認整個保留期間由誰控制複本加密金鑰後，才核准強制變更。

在復原演練中，記錄所選時間戳記、實際完成時間與第一筆已知正常交易。如果複製的快照來自 01:00 而錯誤更新發生在 14:00，當來源可用時使用來源連續備份還原至 14:00 前的有效時間點。如果來源區域無法使用，01:00 的複本對應不同的復原點。請測試兩條復原路徑並分別記錄實測結果。

## 常見陷阱

- **法規要求不可變性時卻選了 Governance 模式。** 沒有人能繞過的是 Compliance 模式。
- **未規劃便在儲存貯體建立後啟用 Object Lock。** 它需要版本控制，應在載入資料前規劃。
- **預期複寫會自動複製刪除或既有物件。** 既有物件需要 Batch Replication，且刪除標記預設不會複寫。
- **只在相同帳戶與區域保存備份。** 帳戶遭入侵或區域事件也會影響備份。請執行跨帳戶與跨區域複製。
- **混淆 Artifact 與 Audit Manager。** Artifact 提供 AWS 的報告，Audit Manager 收集您的證據。
- **依賴 ACL。** 使用 bucket owner enforced 停用它們並改用原則。

## 考試重點

- 依保留需求選擇 Object Lock 模式、法律保留與 Vault Lock。
- 結合版本控制、MFA Delete 與複寫防止刪除。
- 集中原則備份選 AWS Backup，時間點復原選原生功能。
- AWS 合規文件用 Artifact，治理用 Macie、Config 與 Lake Formation。
- 為復原設計跨區域與跨帳戶複本。

## 總結

- 分類並標記資料，再透過原則、Block Public Access 與標籤強制存取。
- 版本控制防止覆寫與刪除，Object Lock 在 Governance 或 Compliance 模式下提供 WORM 保留。
- AWS Backup 集中管理備份計畫、保存庫、跨區域複製與 Vault Lock。
- S3 複寫需要版本控制，預設只涵蓋新物件。
- RDS 與 DynamoDB 提供最長 35 天的時間點復原。
- Artifact 提供 AWS 合規報告，Audit Manager 收集您自身控制的證據。
