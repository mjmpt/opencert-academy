---
id: saa-l-4.1
exam: saa-c03
exam_version: "exam guide revision 1.1 (2026-10-29)"
objective_ids: [saa-4.1]
lang: zh-hant
title: "成本最佳化儲存：S3 storage class、Lifecycle 政策與適當規模的 EBS"
summary: "依存取模式、保留需求與樣本還原時間估算儲存節省。"
origin: ai-draft
sources:
  - url: https://docs.aws.amazon.com/AmazonS3/latest/userguide/storage-class-intro.html
    title: "Understanding and managing Amazon S3 storage classes"
    checked: 2026-12-23
    expect: ["intelligent-tiering", "glacier", "minimum storage duration"]
  - url: https://docs.aws.amazon.com/AmazonS3/latest/userguide/lifecycle-transition-general-considerations.html
    title: "Transitioning objects using Amazon S3 Lifecycle"
    checked: 2026-12-23
    expect: ["128 kb", "transition request"]
  - url: https://docs.aws.amazon.com/AmazonS3/latest/userguide/lifecycle-configuration-examples.html
    title: "Examples of S3 Lifecycle configurations"
    checked: 2026-12-23
    expect: ["abortincompletemultipartupload", "noncurrent"]
  - url: https://docs.aws.amazon.com/cli/latest/reference/s3api/get-bucket-lifecycle-configuration.html
    title: "AWS CLI reference: get-bucket-lifecycle-configuration"
    checked: 2026-12-23
    expect: ["lifecycle configuration", "rules"]
  - url: https://docs.aws.amazon.com/ebs/latest/userguide/ebs-volume-types.html
    title: "Amazon EBS volume types"
    checked: 2026-12-23
    expect: ["gp3", "io2"]
  - url: https://docs.aws.amazon.com/ebs/latest/userguide/ebs-modify-volume.html
    title: "Modify a volume with Elastic Volumes"
    checked: 2026-12-23
    expect: ["can't decrease", "volume size"]
  - url: https://docs.aws.amazon.com/ebs/latest/userguide/snapshot-archive.html
    title: "Archive Amazon EBS snapshots"
    checked: 2026-12-23
    expect: ["full snapshot", "archive tier"]
review:
  expert: { by: "", date: "" }
  second: { by: "", date: "" }
status: draft
---

:::brief 舊素材成本高昂，但剪輯人員仍會取用
一家媒體公司將近期剪輯素材與長期原始檔放在同一個 S3 bucket。大多數存放超過六個月的物件很少被存取，儲存費用卻持續增加。剪輯人員需要立即取用最近兩個月的素材。較舊專案可以等待封存還原，但延遲必須記錄。相同帳戶中有些 EBS 磁碟區原本為資料庫工作負載佈建，現在需求已改變。團隊必須比較總成本，並在移動封存資料前測試還原。
:::

## 依預期讀取量與還原期限分組物件

| 存取模式 | 可評估的 S3 storage class | 價格或時間考量 |
|---|---|---|
| 新專案頻繁剪輯，存取模式難以預測 | S3 Standard | 可立即存取，沒有每 GB 擷取費 |
| 發布後存取模式會改變 | S3 Intelligent-Tiering | 符合條件的物件會產生監控與自動化費用；選用封存層有還原延遲 |
| 較舊專案偶爾存取時仍須立即可用 | S3 Standard-IA | 每 GB 擷取費、最低儲存期間或物件大小費用 |
| 可重建且很少使用的資料集 | S3 One Zone-IA | 儲存成本較低，但資料只位於單一 AZ |
| 封存物件偶爾需要立即取回 | S3 Glacier Instant Retrieval | 最低期間、最低計費物件大小與擷取費 |
| 原始素材可等待還原 | S3 Glacier Flexible Retrieval 或 S3 Glacier Deep Archive | 納入還原時間、擷取選項與最低儲存期間 |

詢問法務或記錄管理負責人，哪些物件必須保留以及期限多長。詢問剪輯人員，最舊素材可接受的還原時間為何。這些答案決定哪些資料可轉換、到期刪除或還原。不要只為整個 bucket 套用一種儲存價格，應分組計算成本。分別計入儲存位元組數、物件數、匯入與轉換請求、擷取量、最低期間，以及保留的非目前版本。每 GB 儲存單價較低，若物件很小、常被存取，或在最低期間前刪除，總成本仍可能較高。

例如，兩種政策可能為舊素材帶來相近的月儲存費下降。若其中一種將素材放入 S3 Glacier Flexible Retrieval，剪輯人員必須先完成還原才能讀取原始檔。如果剪輯人員每週數次都要立即載入舊檔，即時存取層可能更符合營運需求。使用前期記錄的存取情況，並納入特別繁忙的還原月份比較。在隔離的演練中量測素材匯入、尋找、還原與開啟所需時間。

## 針對一個符合條件的 prefix 改寫 Lifecycle 規則

AWS 提供[Lifecycle 設定範例](https://docs.aws.amazon.com/AmazonS3/latest/userguide/lifecycle-configuration-examples.html)，示範物件轉換與中止未完成 multipart upload。以下 JSON 將範例改寫為訓練 prefix，並分別表達兩種動作。請將它作為審查資料。天數是訓練用選擇，變更前應先檢查既有 bucket 的完整設定。

```json
{
  "Rules": [
    {
      "ID": "training-footage-transition",
      "Filter": {"Prefix": "training/footage/"},
      "Status": "Enabled",
      "Transitions": [
        {"Days": 60, "StorageClass": "STANDARD_IA"},
        {"Days": 180, "StorageClass": "GLACIER"}
      ]
    },
    {
      "ID": "training-abort-incomplete-upload",
      "Filter": {"Prefix": "training/footage/"},
      "Status": "Enabled",
      "AbortIncompleteMultipartUpload": {"DaysAfterInitiation": 7}
    }
  ]
}
```

轉換天數從物件建立時起算。到第 180 天時，符合條件且在第 60 天進入 Standard-IA 的物件，已在該層儲存約 120 天。請確認所選類別允許的轉換路徑與提前刪除費用，包括可能在保留目標前刪除目前物件的規則。中止動作會在指定期限後移除未完成的上傳部分，不會移除已完成的素材。設定七天前先檢查仍在進行的上傳時間。AWS 文件也指出，中止動作不能使用以 tag 為條件的篩選器。

S3 會為新建或修改的 Lifecycle transition 設定套用預設最低物件大小。小於 128 KB 的物件預設不會轉換。較舊設定可能採用不同預設值，明確的大小篩選器也會依文件規則改變行為。請將小型物件另外計算。一百萬個極小的 sidecar 檔案，帶來的節省可能遠低於相同數量的大型素材檔。若已啟用 versioning，請分開檢查目前與非目前資料。依業務政策定義非目前版本保留期限，並確認變更後仍有可復原版本。

[AWS CLI get-bucket-lifecycle-configuration 參考](https://docs.aws.amazon.com/cli/latest/reference/s3api/get-bucket-lifecycle-configuration.html) 列出檢查已安裝設定的讀取操作。請使用已設定的沙盒 profile 與既有訓練 bucket。

```bash
aws s3api get-bucket-lifecycle-configuration --bucket studio-archive-training \
  --query 'Rules[].{ID:ID,Status:Status,Prefix:Filter.Prefix,Transitions:Transitions,Abort:AbortIncompleteMultipartUpload}' \
  --output json
```

確認目標 prefix 不包含正在使用的素材，且團隊想保留的資料都受保留規則涵蓋。符合轉換條件後，從訓練 bucket 檢查範例物件的 storage class。有效設定只能證明規則存在，不代表預期物件已經處理。比較之後的帳單前，請在工單記錄預期的日期界線與觀察到的變化。

## 根據實際使用量調整區塊與檔案儲存

對候選 EBS 磁碟區，收集尖峰與一般 IOPS、輸送量、延遲，以及所連接執行個體的限制。在降低 io2 佈建效能前，先確認 gp3 是否符合量測需求。磁碟區類型變更可能影響延遲，應先在測試環境確認工作負載表現。符合支援條件時，Elastic Volumes 可在不更換執行個體的情況下修改磁碟區類型、容量或效能。它不能直接縮小 EBS 磁碟區。若有未使用的已佈建空間，請規劃遷移到較小磁碟區，或依目前規格評估相容的自適應磁碟區類型。

將備份和線上儲存分開計算。標準 EBS snapshot 是增量式。封存 snapshot 會在封存層轉換為完整 snapshot，且一般使用前必須還原到標準層。比較很少還原的長期 snapshot 與原本會保留的增量 snapshot，並納入適用的最低封存期間。使用代表性還原測試量測等待時間，並從還原的 snapshot 建立可丟棄磁碟區。只有在操作人員能找到正確 snapshot 並驗證資料後，才關閉復原政策工單。

:::exam-lens 在符合存取需求的前提下選擇最低成本
納入請求與擷取費、最低期間及復原期限。讓 Lifecycle 規則只套用到符合條件的資料集，並驗證轉換與保留版本。依實際需求調整線上 EBS 效能，並另外測試備份復原路徑。
:::

## 依存取模式量測實際節省

第一個檢視月份先挑選具代表性的物件群組，記錄原始物件數、位元組大小、已轉換物件、擷取請求與擷取位元組數。以保留位元組與服務請求數正規化，讓前後期間可比較。將較低儲存費率視為最終結果前，先檢查帳單中的轉換與擷取費。

資料有版本時，分別抽查舊版本與目前版本。若沒有非目前版本動作，符合目前物件 key 的篩選器仍可能讓先前的非目前版本持續累積。保留版本成為非目前版本的日期，讓審查者能預測符合條件的時間。改變到期設定前，先與資料負責人同意可接受的存留時間。如果擷取測試超過期限，將對時間敏感的資料群留在合適層級，並為其他物件重新計算。
