---
id: saa-l-1.3
exam: saa-c03
exam_version: "exam guide revision 1.1 (2026-10-29)"
objective_ids: [saa-1.3]
lang: zh-hant
title: "靜態資料加密: AWS KMS、金鑰原則與儲存加密"
summary: "選擇 AWS 受管的加密組態，驗證應用程式與金鑰權限，並演練資料復原。"
origin: ai-draft
sources:
  - url: https://docs.aws.amazon.com/kms/latest/developerguide/key-policies.html
    title: "Key policies in AWS KMS"
    checked: 2026-12-23
    expect: ["key policy", "iam policies", "grants"]
  - url: https://docs.aws.amazon.com/kms/latest/developerguide/rotate-keys.html
    title: "Rotate AWS KMS keys"
    checked: 2026-12-23
    expect: ["key material", "logical resource"]
  - url: https://docs.aws.amazon.com/AmazonS3/latest/userguide/default-bucket-encryption.html
    title: "Configuring S3 default encryption"
    checked: 2026-12-23
    expect: ["existing objects", "sse-kms"]
  - url: https://docs.aws.amazon.com/AmazonS3/latest/userguide/UsingKMSEncryption.html
    title: "Using server-side encryption with AWS KMS keys in Amazon S3"
    checked: 2026-12-23
    expect: ["kms:generatedatakey", "kms:decrypt", "same region"]
  - url: https://docs.aws.amazon.com/cli/latest/reference/s3api/get-bucket-encryption.html
    title: "AWS CLI reference: get-bucket-encryption"
    checked: 2026-12-23
    expect: ["bucketkeyenabled", "kmsmasterkeyid"]
  - url: https://docs.aws.amazon.com/ebs/latest/userguide/ebs-encryption.html
    title: "Amazon EBS encryption"
    checked: 2026-12-23
    expect: ["snapshot", "aws kms"]
  - url: https://docs.aws.amazon.com/AmazonRDS/latest/UserGuide/Overview.Encryption.html
    title: "Encrypting Amazon RDS resources"
    checked: 2026-12-23
    expect: ["snapshot", "kms key"]
review:
  expert: { by: "", date: "" }
  second: { by: "", date: "" }
status: draft
---

:::brief 團隊看得到儲存貯體卻無法開啟訓練報告
某財務團隊將傳入報告物件的預設加密變更為已核准的客戶受管 KMS 金鑰。其唯讀對帳作業仍能列出物件名稱，但開啟新報告時會收到存取錯誤。上週的物件仍可開啟。工單要求提供新舊物件所使用加密方式的證據、作業權限，以及在復原帳戶中還原複本的能力。
:::

## 定義團隊需要控制的內容

使用伺服器端加密時，AWS 儲存服務會在正常服務作業中加密與解密資料。除非套用其他受支援組態，否則 Amazon S3 預設使用由 S3 受管的金鑰對新上傳項目進行伺服器端加密。若需求要求控制誰能使用特定 KMS 金鑰以及記錄哪些使用情形，請考慮使用客戶受管金鑰的 SSE-KMS 組態。若應用程式必須在上傳前自行加密，那屬於另一種用戶端設計，應用程式必須承擔金鑰管理與復原責任。請依原則需求與維運流程選擇受支援的儲存組態。

KMS 金鑰原則是決定誰可以管理與使用 KMS 金鑰的主要控制手段。當金鑰原則啟用其使用時，IAM 原則可提供存取權限。AWS 服務可針對受支援作業使用 KMS 授權（grants）。為金鑰管理員、儲存管理員與應用程式身分設計不同責任。讀取方只需要工作流程所需的資源與動作，不需要對金鑰生命週期擁有廣泛控制權。請記錄已核准的金鑰 ARN、區域以及必須能夠使用它的復原帳戶或角色。

| 儲存操作 | 需檢查的組態 | 證據 |
|---|---|---|
| 使用 SSE-KMS 接收新上傳的 S3 報告 | 儲存貯體預設值與任何請求層級加密設定 | 合成新上傳物件的實際加密中繼資料 |
| 讀取 SSE-KMS 物件 | S3 物件存取權限與所用金鑰的 KMS 解密權限 | 已授權用戶端成功開啟物件 |
| 建立加密 EBS 快照並復原磁碟區 | 磁碟區與快照的金鑰設定及預期復原權限 | 在已核准環境中還原並掛載測試磁碟區 |
| 復原加密 RDS 備份 | 快照加密與受支援的目的帳戶及區域工作流程 | 使用合成記錄驗證已還原的資料庫 |

## 分開調查儲存權限與金鑰權限

S3 物件列出與擷取是不同動作。某個身分可能擁有列出名稱的權限，但仍無法讀取物件。對於 SSE-KMS 物件，請檢查精確的物件 ARN 與其金鑰 ARN。下載需要擷取物件權限以及對應金鑰的 `kms:Decrypt` 權限。使用 SSE-KMS 上傳需要 `kms:GenerateDataKey`。分段 SSE-KMS 上傳同時涉及文件化的資料金鑰與解密需求。請檢查發出請求的主體，並核實其原則與 KMS 金鑰原則。從實際工作流程所需的最小權限開始。

Amazon S3 使用與儲存貯體位於同一區域的 KMS 金鑰。設定預設金鑰不會變更已用於加密舊物件的金鑰。如果團隊只複製或重新加密部分物件，同一儲存貯體中的兩份文件可能具有不同的金鑰或加密中繼資料。請比較變更前的已知物件與新的合成上傳。若復原團隊也需要舊物件，請將其加密組態與金鑰納入存取審查。

## 使用廠商範例檢查加密設定

[AWS CLI get-bucket-encryption 範例](https://docs.aws.amazon.com/cli/latest/reference/s3api/get-bucket-encryption.html#examples)可讀取儲存貯體的伺服器端加密組態。此調整版本只輸出加密設定與儲存貯體金鑰旗標。請將示範儲存貯體與區域替換為您的沙盒值。測試呼叫方必須擁有讀取加密組態的權限。

```bash
aws s3api get-bucket-encryption --region eu-west-1 \
  --bucket finance-reports-training \
  --query 'ServerSideEncryptionConfiguration.Rules[].{Algorithm:ApplyServerSideEncryptionByDefault.SSEAlgorithm,Key:ApplyServerSideEncryptionByDefault.KMSMasterKeyID,BucketKey:BucketKeyEnabled}' \
  --output json
```

以下模擬輸出投影了 SSE-KMS 儲存貯體預設值。ARN 識別示範 KMS 金鑰，不含秘密金鑰材料。S3 物件中繼資料是另一項檢查。對於測試物件，請使用經授權的 S3 物件中繼資料操作或物件屬性檢視，以核實該已儲存物件使用的加密與金鑰。

```json
[
  {
    "Algorithm": "aws:kms",
    "Key": "arn:aws:kms:eu-west-1:111122223333:key/11111111-2222-4333-8444-555555555555",
    "BucketKey": true
  }
]
```

當傳輸程序需要重新加密既有資料時，請使用受支援的複製或重新加密工作流程，並在變更前評估物件版本、大小、中繼資料與保留期間。核實新版本並保留復原或保留原則要求的任何版本。使用合成物件與預期讀取角色重複測試。將誰能讀取儲存測試資料的驗證與加密組態驗證分開進行。

## 證明復原與輪換路徑

金鑰輪換會變更受支援 KMS 金鑰的金鑰材料，同時保留邏輯金鑰。AWS KMS 會保留解密先前版本所加密資料所需的金鑰材料。將別名改指向另一把金鑰是不同操作。已經與舊金鑰關聯的舊物件仍需要該金鑰。在任何刪除或原則變更前，請記錄保留物件或快照仍需哪些金鑰 ID。若舊金鑰無法再使用，即使備份存在，已核准的復原角色也無法讀取它。

對於跨帳戶還原，請核實儲存服務是否需要共用、複製來源快照或物件或以目的金鑰重新加密，以及接收方在兩把金鑰上各自需要什麼權限。請依特定儲存服務與金鑰類型遵循廠商步驟。復原團隊應使用其預期的短效期工作階段還原隔離的合成樣本以證明存取能力。確認其能掛載測試磁碟區或查詢預期資料列，而另一個角色仍被排除在授權之外。將應用程式逾時與復原時間戳記隨結果一併保存。

:::exam-lens 沿著儲存原則與金鑰原則追蹤所需資料
檢查每個已儲存物件適用哪把金鑰、誰能使用它，以及適用哪種受支援復原程序。儲存貯體預設值依文件化規則約束新操作。輪換與變更選取的金鑰對既有密文具有不同影響。
:::

## 驗證目的複本上的加密

在復原演練中，選擇一個以主金鑰加密的訓練物件並追蹤至目的儲存貯體。記錄已核准的復原角色、預期金鑰 ARN 與物件版本。儲存貯體層級設定證明新接受的上傳預設會如何加密。請另外檢查所選物件的中繼資料以確認該版本如何加密，再使用預期復原角色讀取它。

測試第二個缺乏資料存取權限的角色。部署管理員成功讀取並不能證明復原角色擁有全部必要權限。無關角色讀取遭拒則有助於支持職責分離。將這些結果與測試環境及時間一併保存，讓下一次金鑰或儲存貯體原則變更可對照相同復原證據進行檢查。
