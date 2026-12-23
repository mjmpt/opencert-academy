---
id: clf-l-3.6
exam: clf-c02
lang: zh-hant
title: "AWS 上的儲存：S3 儲存類別、EBS、EFS、FSx 與備份"
summary: "物件、區塊與檔案儲存的差異，S3 儲存類別與生命週期規則如何在成本與存取速度之間取捨，以及混合式儲存與備份選項。"
---

## 情境

一家律師事務所正在關閉機房。它儲存的掃描合約，律師在第一個月常常開啟，之後很少開啟，過了一年幾乎不再開啟，但事務所必須保存十年。它的文件管理應用程式會在 EC2 上執行，並需要快速的磁碟作為資料庫儲存空間。Windows 使用者希望有一個共用磁碟機，並保留目前的資料夾權限。兩間網路速度較慢的分公司，則希望能在本地存取最近的檔案。IT 主管收到一張工單：「每項需求各選一種儲存服務、為合約擬定成本計畫，並擬定能涵蓋所有資料的備份計畫。」

## 核心知識

### 三種儲存類型

| 類型 | 資料儲存方式 | AWS 服務 | 存取方式 |
|---|---|---|---|
| **物件** | 以扁平的儲存貯體儲存完整物件與中繼資料 | **Amazon S3** | HTTP API，只要有權限就能從任何地方存取 |
| **區塊** | 以固定大小的區塊儲存在磁碟區上，類似硬碟 | **Amazon EBS**、執行個體儲存 | 附加到 EC2 執行個體 |
| **檔案** | 以檔案與資料夾儲存在共用的檔案系統中 | **Amazon EFS**、**Amazon FSx** | 由多台伺服器透過 NFS 或 SMB 掛載 |

### Amazon S3

**Amazon Simple Storage Service（Amazon S3）**將物件儲存在**儲存貯體**中。每個物件都有一個鍵值（即它的名稱）、資料本體與中繼資料。S3 的擴展不需要您事先規劃容量上限，而且它會將資料冗餘儲存，設計上具有極高的持久性。它常用於備份、資料湖、靜態網站、媒體與應用程式檔案。存取權限由 IAM 政策、儲存貯體政策與「封鎖公開存取」設定來控制。

### S3 儲存類別

| 類別 | 最適合 | 說明 |
|---|---|---|
| **S3 Standard** | 經常存取的資料 | 不收取取回費用 |
| **S3 Intelligent-Tiering** | 存取模式未知或會變動的資料 | 自動在存取層級之間移動物件 |
| **S3 Standard-IA** | 不常存取，但必須能快速讀取的資料 | 儲存價格較低，需支付取回費用 |
| **S3 One Zone-IA** | 不常存取、且可重新建立的資料 | 僅儲存在一個可用區中 |
| **S3 Express One Zone** | 在單一可用區中，對經常使用的資料提供極低延遲 | 高效能類別 |
| **S3 Glacier Instant Retrieval** | 大約每季讀取一次的封存資料，需要毫秒級回應 | 封存價格，可立即存取 |
| **S3 Glacier Flexible Retrieval** | 很少讀取的封存資料，可接受數分鐘到數小時的取回時間 | 低成本 |
| **S3 Glacier Deep Archive** | 每年讀取一到兩次的長期保留資料，可接受數小時的取回時間 | 最低成本 |

### S3 生命週期

**S3 生命週期**規則會隨著物件存在的時間，把它們移到較便宜的類別（**轉換動作**），並在不再需要時刪除（**到期動作**）。規則可以套用到整個儲存貯體、某個字首，或帶有特定標籤的物件。合約方案就是靠這個機制運作，不需要有人手動搬移檔案。

### Amazon EBS 與執行個體儲存

**Amazon Elastic Block Store（Amazon EBS）**為 EC2 執行個體提供區塊儲存磁碟區。Single-AZ 磁碟區會附加到相同可用區的 EC2 執行個體。EBS Multi-AZ 會將支援的 gp3 和 io2 磁碟區同步複寫至同一區域內的第二個可用區。待命複本在容錯移轉後才能處理讀取與寫入。執行個體停止時，資料仍會保留。**快照**是由 AWS 儲存的磁碟區時間點備份，您可以把它複製到其他區域。磁碟區類型在效能與價格上各不相同，從一般用途 SSD 到適合高需求資料庫的佈建 IOPS SSD。

**執行個體儲存**是實體連接在主機上的暫時性磁碟。執行個體停止或終止時，資料就會遺失。它只適合用於快取與暫存資料。

### 檔案儲存：Amazon EFS 與 Amazon FSx

- **Amazon EFS** 是無伺服器、可彈性擴展的檔案系統，透過 NFS 供 Linux 工作負載使用。多個可用區中的許多執行個體可以同時掛載它，而且它會自動擴大與縮小。
- **Amazon FSx** 提供建立在常見檔案系統之上的完全受管檔案系統：**FSx for Windows File Server**（SMB、與 Active Directory 整合、Windows 權限）、**FSx for Lustre**（高效能運算）、**FSx for NetApp ONTAP** 與 **FSx for OpenZFS**。

### 混合式儲存：AWS Storage Gateway

**AWS Storage Gateway** 讓地端應用程式能存取雲端儲存。**Amazon S3 File Gateway** 會把 S3 儲存貯體呈現為辦公室中的 NFS 或 SMB 檔案分享，並為最近的檔案提供本地快取。其他閘道類型則用於磁碟區與虛擬磁帶備份。

### 備份：AWS Backup

**AWS Backup** 能集中並自動化跨 EBS、EFS、FSx、RDS、DynamoDB 與 S3 等服務的備份。**備份計畫**會設定排程、保留期間與複製規則，您可以依標籤指派資源。備份保存庫用來存放還原點，而且可以把它們複製到其他區域或帳戶。

## 實務運作方式

IT 主管撰寫儲存計畫。

```text
需求                          服務                            設定
掃描的合約                    Amazon S3 儲存貯體 contracts-prod  下方的生命週期規則
應用程式的資料庫磁碟          Amazon EBS gp3 磁碟區           已加密，每日快照
Windows 共用磁碟機            FSx for Windows File Server     加入公司的 AD，
                                                              Multi-AZ 部署
分公司                        Amazon S3 File Gateway          SMB 共用，本機快取
備份                          AWS Backup                      依標籤 backup=daily 的計畫
```

### 合約生命週期規則

```text
{
  "Rules": [
    {
      "ID": "contracts-10-years",
      "Filter": { "Prefix": "scans/" },
      "Status": "Enabled",
      "Transitions": [
        { "Days": 30,  "StorageClass": "STANDARD_IA" },
        { "Days": 365, "StorageClass": "DEEP_ARCHIVE" }
      ],
      "Expiration": { "Days": 3650 }
    }
  ]
}
```

```text
aws s3api put-bucket-lifecycle-configuration --bucket contracts-prod --lifecycle-configuration file://lifecycle.json
```

新掃描的檔案會先存放在 S3 Standard 中，供律師使用。30 天後，它們會移到 Standard-IA，仍可在毫秒內讀取。一年後，它們會移到成本最低的 Glacier Deep Archive，取回需要數小時。十年後，它們會到期刪除。事務所會提醒律師，超過一年的合約需要提出取回要求。

### 備份計畫

AWS Backup 計畫每天 01:00 執行，每日備份保留 35 天，每月備份保留七年，並把每月的還原點複製到第二個區域。每個 EBS 磁碟區與 FSx 檔案系統都帶有標籤 `backup=daily`，因此新資源會自動納入備份。

## 常見誤區

- **把需要保留的資料存放在執行個體儲存中。** 執行個體停止時，資料就會遺失。
- **期待一個 EBS 磁碟區能附加到多個執行個體或另一個可用區。** 共用檔案請使用 EFS 或 FSx；若要搬移磁碟區，請使用快照。
- **為 Windows 檔案分享選擇 EFS。** EFS 是供 Linux 使用的 NFS；Windows 的 SMB 分享應使用 FSx for Windows File Server。
- **把人們需要在數分鐘內取得的資料封存到 Deep Archive。** 取回需要數小時；應改用 Glacier Instant Retrieval 或 Standard-IA。
- **把重要資料的唯一副本放在 One Zone-IA。** 它只存在一個可用區中；只應用於可以重新建立的資料。

## 考試重點

- 區分物件、區塊與檔案儲存，並將它們對應到 S3、EBS 與 EFS 或 FSx。
- 依存取頻率與取回時間選擇 S3 儲存類別。
- 說明 S3 生命週期規則如何移動與到期刪除物件。
- 知道執行個體儲存是暫時性的，而 EBS 的資料獨立於執行個體而保留。
- 認出 Storage Gateway 用於混合式存取，AWS Backup 用於集中管理備份。

## 總結

- S3 是儲存貯體中的物件儲存；EBS 是供單一執行個體使用的區塊儲存；EFS 與 FSx 則是共用檔案系統。
- S3 類別從適合頻繁存取的 Standard，到成本最低的 Glacier Deep Archive。
- 生命週期規則會依物件存在的時間、字首或標籤，自動轉換並到期刪除物件。
- FSx for Windows File Server 以 Windows 權限提供 SMB 分享；EFS 則以 NFS 供 Linux 使用。
- Storage Gateway 把地端據點連到雲端儲存；AWS Backup 則集中管理備份計畫。
