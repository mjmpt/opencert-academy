---
id: saa-l-4.1
exam: saa-c03
lang: zh-hant
title: "成本最佳化儲存體：S3 儲存類別、生命週期原則與適當規模的 EBS"
summary: "如何透過將 S3 儲存類別對應至存取模式、使用生命週期規則自動化轉換、選擇 EBS 磁碟區類型，以及控制備份與快照成長來降低 AWS 儲存成本。"
---

## 情境

一家媒體公司的 AWS 帳單顯示儲存費用現在已高於運算費用。儘管分析顯示有 80% 的物件已超過六個月未被讀取，該公司仍在 S3 Standard 中保留了 900 TB 的影片。每台 EC2 執行個體「因為速度快」而使用 io1 磁碟區，但大多數僅使用不到佈建 IOPS 的 10%，且每晚的 EBS 快照被永久保留。財務總監要求架構師提出計畫，在不遺失資料或不中斷剪輯工作流程的前提下降低儲存支出。

## 核心知識

### S3 儲存類別

Amazon S3 提供多種儲存類別，針對儲存空間、擷取與最短儲存天數有不同的計費方式。為每種存取模式選擇正確的類別是最大的省錢關鍵。

| 類別 | 典型存取模式 | 備註 |
|---|---|---|
| S3 Standard | 頻繁存取 | 低延遲，無擷取費用 |
| S3 Intelligent-Tiering | 未知或變動的存取模式 | 以小額監控費自動在存取層之間移動物件；無擷取費用 |
| S3 Standard-IA | 不頻繁存取，但需要時須快速取得 | 較低儲存價格，有擷取費、最短儲存天數與最小物件大小計費 |
| S3 One Zone-IA | 不頻繁存取、可重建的資料 | 儲存於單一可用區域；成本更低，韌性較低 |
| S3 Glacier Instant Retrieval | 極少存取，但需要毫秒級讀取 | 封存定價搭配即時讀取 |
| S3 Glacier Flexible Retrieval | 封存；數分鐘至數小時 | 較低儲存成本；提供不同速度的擷取選項 |
| S3 Glacier Deep Archive | 長期封存；數小時 | 最低儲存成本 |
| S3 Express One Zone | 極低延遲、單一可用區域 | 效能型類別，非節省成本類別 |

不頻繁存取與封存類別會收取擷取費用並設有**最短儲存天數**。將小型或短生命週期的物件移至這些類別，成本可能會比留在 Standard 更高。Intelligent-Tiering 適合您無法預測存取模式的資料。

### 生命週期原則

**S3 生命週期（Lifecycle）**規則會依據存留天數、前綴或標籤自動對物件套用動作：

- **轉換動作（Transition actions）**在經過特定天數後將物件移至更便宜的類別。
- **過期動作（Expiration actions）**刪除物件、舊版本或未完成的多段上傳。

在啟用**版本控制（versioning）**時，舊版本會持續累積成本；請新增規則在設定的時間後使**非目前版本（noncurrent versions）**過期。同時刪除**未完成的多段上傳（incomplete multipart uploads）**，它們在一般清單中不可見但仍會計費。**S3 Storage Lens** 與 **Storage Class Analysis** 會顯示存取模式，協助決定何時進行轉換。

### 區塊儲存：EBS 磁碟區類型

| 類型 | 用途 | 成本備註 |
|---|---|---|
| gp3 (General Purpose SSD) | 大多數工作負載 | 內含基準效能；IOPS 與輸送量可獨立於容量大小調高 |
| gp2 | 較舊的一般用途類型 | 效能與容量大小綁定；gp3 通常更便宜 |
| io2 / io1 (Provisioned IOPS SSD) | 需要高且穩定 IOPS 的資料庫 | 無論是否使用，皆須為佈建的 IOPS 付費 |
| st1 (Throughput Optimized HDD) | 大型循序工作負載，例如日誌 | 每 GB 成本低 |
| sc1 (Cold HDD) | 極少存取的資料 | 最低 EBS 成本 |

適當規模調整（Right-sizing）意味著選擇符合實測需求的類型與大小。`VolumeReadOps`、`VolumeWriteOps` 與輸送量等 CloudWatch 指標可顯示實際使用情況。在 IOPS 需求適中的情況下，從 io1 轉為 gp3 通常能大幅降低成本。**Elastic Volumes** 讓您無須卸離磁碟區即可變更類型與大小。

### 檔案儲存

**Amazon EFS** 提供標準與不頻繁存取（以及封存）儲存類別，並透過生命週期管理移動在設定期間內未被存取的檔案。**Amazon FSx** 提供受管檔案系統（Windows File Server、Lustre、NetApp ONTAP、OpenZFS），並具備資料重複刪除與容量集區等專屬的成本最佳化選項。

### 備份與快照成本

EBS 快照是增量式的，但永久保留每日快照仍會累積可觀費用。請使用 **Amazon Data Lifecycle Manager** 或 **AWS Backup** 計畫設定保留期間，並在還原時間允許的情況下，將長期快照移至 **EBS Snapshots Archive** 層。刪除已刪除磁碟區的快照以及不再使用的 AMI。

## 實務運作方式

媒體公司的計畫：

```text
1. 分析：在影片儲存貯體上啟用 S3 Storage Class Analysis 與 Storage Lens
   -> 80% 的物件在 180 天內未被讀取；剪輯作業僅使用最近 60 天的檔案
2. 對前綴 raw/ 設定生命週期規則：
   - 第 60 天：轉換至 S3 Standard-IA
   - 第 180 天：轉換至 S3 Glacier Flexible Retrieval
   - 非目前版本：30 天後過期
   - 未完成的多段上傳：7 天後中止
3. 存取模式未知的儲存貯體（行銷資產）：S3 Intelligent-Tiering
4. EBS：檢視 CloudWatch IOPS；將低於 3,000 IOPS 的 io1 磁碟區轉換為 gp3
5. 快照：建立 AWS Backup 計畫，每日快照保留 35 天，每月複本進行封存
6. 衡量：比較一個月與三個月後 Cost Explorer 中的儲存支出
```

生命週期組態片段：

```text
{
  "Rules": [{
    "ID": "raw-video-tiering",
    "Filter": { "Prefix": "raw/" },
    "Status": "Enabled",
    "Transitions": [
      { "Days": 60,  "StorageClass": "STANDARD_IA" },
      { "Days": 180, "StorageClass": "GLACIER" }
    ],
    "NoncurrentVersionExpiration": { "NoncurrentDays": 30 },
    "AbortIncompleteMultipartUpload": { "DaysAfterInitiation": 7 }
  }]
}
```

使用 AWS CLI 變更磁碟區類型：

```text
aws ec2 modify-volume --volume-id vol-0abc123 --volume-type gp3 --iops 3000 --throughput 125
```

在封存之前，請先與剪輯師確認他們需要多快取回舊素材。Glacier Flexible Retrieval 的還原需要數分鐘至數小時；若剪輯師偶爾需要即時存取，儘管儲存單價較高，Glacier Instant Retrieval 會是更合適的選擇。

### 以總成本思考

最便宜的儲存類別未必是最省錢的選擇。請將儲存單價、擷取費用、請求成本、最短儲存天數與提早刪除費用加總，並與預期的存取模式比較。一個極少使用但在年度稽核期間被大量讀取的類別，成本可能高於 Standard-IA。在變更大型資料集前，請先在 AWS Pricing Calculator 中模擬幾個情境。

## 常見誤區

- **將小型物件轉換至 IA 或 Glacier 類別。** 最小物件大小與個別物件費用可能會抵銷節省的成本。
- **忘記啟用版本控制儲存貯體中的非目前版本**；它們會默默推高帳單費用。
- **忽略未完成的多段上傳。**
- **為未使用的佈建 IOPS 付費。** 先進行衡量，再適當調整為 gp3。
- **在沒有保留原則的情況下永久保留快照。**
- **封存需要快速存取的資料**，結果反而支付昂貴的加急擷取費用。

## 考試重點

- 依據存取模式與耐久性需求選擇 S3 儲存類別。
- 設計涵蓋轉換、過期、非目前版本與多段上傳的生命週期規則。
- 依據指標選擇 EBS 磁碟區類型並進行適當規模調整。
- 使用保留原則與封存層控制備份與快照成本。

## 總結

- 將 S3 類別對應至存取模式；不確定時請使用 Intelligent-Tiering。
- 生命週期規則可自動化轉換與刪除，包括舊版本。
- gp3 是具成本效益的預設 EBS 類型；僅在需要時才為佈建 IOPS 付費。
- 為快照與備份設定保留期間，並將長期複本封存。
- 比較總成本，包含擷取與最短儲存天數費用。
