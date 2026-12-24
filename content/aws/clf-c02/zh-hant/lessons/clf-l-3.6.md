---
id: clf-l-3.6
exam: clf-c02
exam_version: "exam guide revision 1.3 (2026-10-29), latest on the revisions page"
objective_ids: [clf-3.6]
lang: zh-hant
title: "AWS 上的儲存服務：S3 儲存類別、EBS、EFS、FSx 與備份"
summary: "了解物件、區塊與檔案儲存，S3 儲存類別與生命週期規則如何在成本與存取速度間取得平衡，以及混合儲存與備份選項。"
origin: ai-draft
sources:
  - url: https://docs.aws.amazon.com/AmazonS3/latest/userguide/storage-class-intro.html
    title: "Understanding and managing Amazon S3 storage classes (AWS documentation)"
    checked: 2026-11-24
    expect: ["S3 Standard", "S3 Intelligent-Tiering", "S3 Glacier Deep Archive", "S3 One Zone-IA"]
  - url: https://docs.aws.amazon.com/AmazonS3/latest/userguide/object-lifecycle-mgmt.html
    title: "Managing the lifecycle of objects (AWS documentation)"
    checked: 2026-11-24
    expect: ["lifecycle"]
  - url: https://docs.aws.amazon.com/ebs/latest/userguide/what-is-ebs.html
    title: "What is Amazon EBS? (AWS documentation)"
    checked: 2026-11-24
    expect: ["block storage"]
  - url: https://docs.aws.amazon.com/ebs/latest/userguide/ebs-multi-az-volumes.html
    title: "Amazon EBS Multi-AZ volumes (AWS documentation)"
    checked: 2026-12-23
    expect: ["synchronously replicates", "standby replica"]
  - url: https://docs.aws.amazon.com/efs/latest/ug/whatisefs.html
    title: "What is Amazon Elastic File System? (AWS documentation)"
    checked: 2026-11-24
    expect: ["file system"]
  - url: https://docs.aws.amazon.com/fsx/latest/WindowsGuide/what-is.html
    title: "What is Amazon FSx for Windows File Server? (AWS documentation)"
    checked: 2026-11-24
    expect: ["Windows File Server"]
  - url: https://docs.aws.amazon.com/aws-backup/latest/devguide/whatisbackup.html
    title: "What is AWS Backup? (AWS documentation)"
    checked: 2026-11-24
    expect: ["centralize"]
  - url: https://docs.aws.amazon.com/filegateway/latest/files3/what-is-file-s3.html
    title: "What is Amazon S3 File Gateway? (AWS documentation)"
    checked: 2026-11-24
    expect: ["Storage Gateway"]
  - url: https://docs.aws.amazon.com/cli/latest/reference/s3api/get-bucket-versioning.html
    title: "get-bucket-versioning (AWS CLI Command Reference)"
    checked: 2026-12-24
    expect: ["Returns the versioning state of a bucket"]
  - url: https://docs.aws.amazon.com/cli/latest/reference/s3api/get-bucket-lifecycle-configuration.html
    title: "get-bucket-lifecycle-configuration (AWS CLI Command Reference)"
    checked: 2026-12-24
    expect: ["Returns the lifecycle configuration information set on the bucket"]
review:
  expert: { by: "", date: "" }
  second: { by: "", date: "" }
status: draft
---

:::brief 法律事務所退場機房與 10 年保留計畫
一家準備關閉機房的法律事務所需要四種儲存模式加上集中備份：（1）前 30 天經常開啟、第 2 至 12 個月很少存取、之後封存 10 年的掃描合約；（2）供 EC2 文件資料庫使用的持久性低延遲磁碟儲存；（3）保留 Active Directory SMB 權限的共用 Windows 磁碟機；以及（4）在較慢 WAN 線路上進行本地分支辦公室快取。妥善配對物件、區塊、檔案、混合與備份服務，才能兼顧儲存耐久性與經濟效益。
:::

## AWS 上的物件、區塊與檔案儲存

| 儲存類別 | AWS 服務 | 通訊協定／掛載方式 | 持久性與 Multi-AZ 範圍 | 法律事務所適用情境 |
|---|---|---|---|---|
| **物件（Object）** | **Amazon S3** | HTTPS API（扁平儲存貯體與物件鍵值） | 跨多個 AZ 的超高耐久性（One Zone 類別除外） | 掃描合約、備份、資料湖、靜態網站 |
| **區塊（持久性）** | **Amazon EBS** | 單一 AZ 磁碟區掛載至同一 AZ 內的 EC2 | 跨越 EC2 停止／啟動仍保留資料。時間點快照可複製至其他 Region。 | EC2 文件資料庫磁碟（`gp3` SSD） |
| **區塊（暫時性）** | **EC2 Instance Store** | 實體連接於主機的 NVMe/SSD | **暫時性**：停止或終止執行個體時資料即遺失 | 僅限暫存空間與可拋棄快取 |
| **檔案（Linux NFS）** | **Amazon EFS** | 無伺服器彈性 **NFS** 檔案系統 | 可同時被跨多個 AZ 的眾多 Linux 執行個體掛載 | 共用的 Linux 網頁／應用程式內容 |
| **檔案（Windows／專用）** | **Amazon FSx** | **FSx for Windows File Server (SMB + AD)**、FSx for Lustre (HPC)、NetApp ONTAP、OpenZFS | 受管 Multi-AZ 檔案系統 | 保留原生 AD NTFS 權限的 Windows 共用磁碟機 |
| **混合快取** | **AWS Storage Gateway** | **Amazon S3 File Gateway** 將 S3 儲存貯體呈現為具熱門檔案快取的本機 SMB/NFS 共用 | 銜接地端辦公室與 S3 | 頻寬受限的分支辦公室 |
| **集中備份** | **AWS Backup** | 跨 EBS、EFS、FSx、RDS、DynamoDB、S3 的統一標籤驅動**備份計畫**與保存庫 | 自動化跨 Region／跨帳戶復原點 | 依 `backup=daily` 標籤執行的每日備份原則 |

評估容錯移轉時，請區分單一 AZ 的 EBS 與 [EBS Multi-AZ 磁碟區](https://docs.aws.amazon.com/ebs/latest/userguide/ebs-multi-az-volumes.html)。受支援的 `gp3` 與 `io2` Multi-AZ 磁碟區會同步複寫至同一個 Region 內第二個 Availability Zone 中的待命複本；在發生容錯移轉前，該待命複本不會服務讀取或寫入。若應用程式需要跨區域的多台 Linux 用戶端同時使用同一份檔案，請評估區域型的 Amazon EFS 作為共用檔案系統。

## 選擇合適的 Amazon S3 儲存類別

| S3 儲存類別 | 存取模式 | 擷取速度 | 關鍵考試區別 |
|---|---|---|---|
| **S3 Standard** | 經常存取的作用中資料 | 毫秒級（無擷取費用） | 熱門掃描檔預設選項（第 0 至 30 天） |
| **S3 Intelligent-Tiering** | **未知或變化不定**的存取模式 | 毫秒級（自動搬移層級） | 少量監控費；零擷取費；自動最佳化成本 |
| **S3 Standard-IA** | 不常存取，但需立即取得 | 毫秒級（依 GB 計擷取費） | Multi-AZ 不常存取資料（第 30 至 365 天） |
| **S3 One Zone-IA** | 不常存取且**可重新產生**的資料 | 毫秒級 | 僅儲存於**單一 AZ**（成本較低，但 AZ 故障時資料會遺失） |
| **S3 Express One Zone** | 單一 AZ 內的超低延遲熱門資料 | 個位數毫秒 | 最高效能的 S3 儲存類別 |
| **S3 Glacier Instant Retrieval** | 每季約讀取一次、需**即時取得**的封存 | 毫秒級 | 兼具封存成本與即時擷取能力 |
| **S3 Glacier Flexible Retrieval** | 極少讀取的封存資料 | **數分鐘至數小時** | 成本與取回速度平衡的封存選項 |
| **S3 Glacier Deep Archive** | 7 至 10 年長期合規封存 | **數小時**（標準擷取通常約 12 小時） | **成本最低的 S3 儲存類別** |

## 使用 S3 生命週期規則自動化合約分層

**S3 Lifecycle** 規則可依據設定的篩選條件與物件年齡，自動轉換儲存類別或將物件標記為過期。以下訓練範例針對 `scans/` 前綴設定轉換時程。在新增過期刪除規則前，請先與紀錄負責人確認保存起算事件與釋放條件。若需要強制性的防刪除保護，請評估搭配 [S3 Object Lock](https://docs.aws.amazon.com/AmazonS3/latest/userguide/object-lock.html) 的版本層級保留或法律保留（legal hold）。

```json
{
  "Rules": [
    {
      "ID": "contracts-storage-tiers",
      "Filter": { "Prefix": "scans/" },
      "Status": "Enabled",
      "Transitions": [
        { "Days": 30,  "StorageClass": "STANDARD_IA" },
        { "Days": 365, "StorageClass": "DEEP_ARCHIVE" }
      ]
    }
  ]
}
```

```bash
aws s3api get-bucket-versioning \
  --bucket oca-training-archive-example \
  --query '{Status:Status}' \
  --region eu-west-1 \
  --output json
```

## 在不變更儲存貯體的前提下讀取儲存控制項

這張法律紀錄工單需要證明版本控制與生命週期規則皆已設定，但審查一律應從唯讀請求開始。以下兩步驟本機練習使用讀取狀態的 AWS CLI v2 指令。儲存貯體名稱與輸出皆為模擬訓練資料，並非真實客戶儲存貯體。第一個讀取動作會確認是否已啟用版本控制；第二個動作則僅讀取生命週期規則 ID、狀態、前綴與轉換設定，方便團隊將實際規則與保留工單比對。

```oca-lab
{
  "id": "clf-l-3-6-s3-retention-readonly-terminal",
  "type": "terminal",
  "title": "檢查版本控制與生命週期證據",
  "prompt": "先檢查訓練封存儲存貯體的版本控制狀態，接著檢視其生命週期轉換設定。請勿寫入、刪除或修改儲存貯體組態。",
  "trademark": "Illustrative local AWS CLI fixture based on AWS CLI documentation. Amazon Web Services and AWS are trademarks of Amazon.com, Inc. or its affiliates. OpenCert Academy is not affiliated with or endorsed by Amazon Web Services.",
  "promptText": "aws-cloudshell$",
  "hostTitle": "AWS CloudShell 唯讀儲存檢查",
  "envBadge": "本機模擬資料",
  "welcome": "訓練封存模擬環境。儲存貯體：oca-training-archive-example。此模擬不會發送任何 AWS 請求，也不會變更儲存貯體狀態。",
  "helpText": "里程碑 1 讀取版本控制。里程碑 2 讀取生命週期規則。轉換規則並不能證明已完成備份或還原測試。",
  "tasks": [
    {
      "id": "read-versioning-state",
      "prompt": "里程碑 1：擷取該確切訓練儲存貯體的版本控制 Status。",
      "hint": "aws s3api get-bucket-versioning --bucket oca-training-archive-example --query '{Status:Status}' --region eu-west-1 --output json",
      "accept": [
        "^aws s3api get-bucket-versioning --bucket oca-training-archive-example --query '\\{Status:Status\\}' --region eu-west-1 --output json$"
      ],
      "output": "{\n  \"Status\": \"Enabled\"\n}",
      "success": "模擬回應中顯示已啟用版本控制。這可以在覆寫後保留較舊的物件版本，但並不能證明已測試還原或存在獨立備份。",
      "diagnostics": [
        {
          "match": "^aws s3api put-bucket-versioning",
          "why": "這張工單要求的是唯讀證據，請勿修改儲存貯體的版本控制組態。"
        },
        {
          "match": "^aws s3api get-bucket-versioning",
          "why": "請保留提示中的確切訓練儲存貯體、狀態篩選與 Region。"
        },
        {
          "match": "^aws s3api get-bucket-lifecycle-configuration",
          "why": "目前進行中的是里程碑 1 版本控制檢查，請在檢視生命週期規則前先讀取版本控制狀態。"
        }
      ]
    },
    {
      "id": "read-lifecycle-rule",
      "prompt": "里程碑 2：確認版本控制後，列出同一儲存貯體已設定的生命週期規則 ID、狀態、前綴與轉換條件。",
      "hint": "aws s3api get-bucket-lifecycle-configuration --bucket oca-training-archive-example --query 'Rules[].{Id:ID,State:Status,Prefix:Filter.Prefix,Transitions:Transitions}' --region eu-west-1 --output json",
      "accept": [
        "^aws s3api get-bucket-lifecycle-configuration --bucket oca-training-archive-example --query 'Rules\\[\\]\\.\\{Id:ID,State:Status,Prefix:Filter\\.Prefix,Transitions:Transitions\\}' --region eu-west-1 --output json$"
      ],
      "output": "[\n  {\n    \"Id\": \"archive-compliance-logs\",\n    \"State\": \"Enabled\",\n    \"Prefix\": \"logs/\",\n    \"Transitions\": [\n      {\n        \"Days\": 90,\n        \"StorageClass\": \"GLACIER\"\n      }\n    ]\n  }\n]",
      "success": "模擬規則套用於 logs/ 前綴，並在 90 天後將符合條件的物件轉換儲存類別。在進行任何變更前，請先確認前綴與時間是否符合核准的保留原則。",
      "diagnostics": [
        {
          "match": "^aws s3api get-bucket-versioning",
          "why": "版本控制讀取已完成，請繼續對同一個訓練儲存貯體執行生命週期規則讀取。"
        },
        {
          "match": "^aws s3api put-bucket-lifecycle-configuration",
          "why": "本練習屬於檢查作業而非變更組態，請使用 get 操作讀取現行規則。"
        },
        {
          "match": "^aws s3api get-bucket-lifecycle-configuration",
          "why": "請保留確切的儲存貯體、前綴投射與輸出格式，以便將規則與工單核對。"
        }
      ]
    }
  ]
}
```

已啟用的 `GLACIER` 轉換規則並不等於已完成備份工作。Lifecycle 負責管理物件儲存類別轉換與過期動作；AWS Backup 則管理受支援資源的備份計畫與復原點。版本控制雖可在鍵值被覆寫時保留舊版本，但管理員仍須清楚版本保留期限、權限與生命週期動作。還原演練應挑選經核准的復原點、還原到隔離位置、驗證預期物件與存取控制並記錄耗時，切勿直接覆寫正式合約儲存貯體來測試。

對法律事務所而言，應在最佳化價格之前，先將原始法規需求對應到適當的儲存類別與擷取時間預期。經常開啟的掃描檔可從 S3 Standard 起步；若存取模式變得不確定，則可考慮 S3 Intelligent-Tiering（留意其監控與封存層級選項）。需要在數秒內取回的文件，絕不該放在還原耗時數分鐘甚至數小時的類別中；即使單價較低，若無法滿足法務請求的短時限，依然是錯誤選擇。One Zone-IA 僅適用於可重新產生且能承受單一 AZ 風險的資料，不適合存放簽署合約的唯一保留副本。

生命週期範例同樣需要經過原則核對。模擬資料會在 90 天後轉換 `logs/` 底下的物件，這並未表達十年期合約保留規則。正式環境的轉換規則應鎖定正確的前綴或標籤，並套用經過核准的確切時程。啟用過期刪除前，請務必與紀錄負責人確認法律保留與保存規範。在已啟用版本控制的儲存貯體中，也應檢視目前版本過期與非目前版本保留之間的互動，以免舊版本無限期堆積或過早消失。請清楚記錄核准人、轉換時機以及變更後的抽樣還原驗證方式。

最後，請依據用戶端使用資料的方式配對儲存介面。EBS 是附加於運算資源供資料庫磁碟使用的區塊儲存，不是共用的 Windows 磁碟機。EFS 為 Linux 用戶端提供共用 NFS。FSx for Windows File Server 在需要 Windows ACL 與熟悉檔案共用的場景中提供 SMB 與 Active Directory 整合。S3 是物件 API，預設並非掛載的 POSIX 磁碟。Storage Gateway 可以為分支辦公室快取以 S3 為後端的檔案，但團隊仍須測試 WAN 中斷行為與快取容量。AWS Backup 雖可集中管理受支援的備份計畫，但各服務支援度、保留期限、保存庫控制與還原權限仍須逐一審查。

:::predict 檢查前先預測：某團隊需要一個能讓 15 台 **Windows** EC2 執行個體同時透過 **SMB** 與 **Active Directory 權限**掛載的共用檔案系統，同時還需要一種適合**完全無法預測**存取模式的 S3 儲存類別。請說出這兩項確切的 AWS 服務。
**1. Amazon FSx for Windows File Server**（具原生 Active Directory 整合的受管 SMB 檔案共用；**Amazon EFS** 僅限 Linux NFS）。**2. Amazon S3 Intelligent-Tiering**（隨存取模式變化自動於層級間移動物件）。
:::

:::warning 常見的 AWS 儲存考試陷阱
- **把持久資料放在 EC2 Instance Store**：Instance Store 屬於暫時性儲存，執行個體停止或終止時資料就會消失；持久性區塊磁碟請改用 **Amazon EBS**。
- **為 Windows SMB 共用選擇 EFS**：EFS 使用適用於 Linux 的 NFS；Windows SMB/AD 共用請改用 **Amazon FSx for Windows File Server**。
- **把不可替代的資料放在 S3 One Zone-IA**：One Zone-IA 僅存放在單一 Availability Zone；請僅用於容易重新產生的資料（例如縮圖）。
- **期待從 Glacier Deep Archive 獲得毫秒級讀取**：Deep Archive 需要數小時才能還原；若封存物件必須立即讀取，請選擇 **S3 Glacier Instant Retrieval**。
:::

:::exam-lens CLF-C02 Domain 3 (clf-3.6) 檢查重點
- 區分 S3 物件儲存、EBS 持久性區塊儲存、EC2 Instance Store 暫時性儲存，以及 Amazon EFS 與 Amazon FSx for Windows File Server 等共用檔案系統。
- 掌握 **S3 儲存類別**：**Intelligent-Tiering**（未知／變化不定）、**One Zone-IA**（可重新產生）、**Glacier Instant**（毫秒級封存）、**Glacier Flexible**（數分鐘至數小時）、**Glacier Deep Archive**（最低成本、數小時）。
- 了解 **S3 Lifecycle**（轉換與過期）、**AWS Storage Gateway / S3 File Gateway**（通往 S3 的地端混合快取）與 **AWS Backup**（集中式跨服務備份計畫）。
:::
