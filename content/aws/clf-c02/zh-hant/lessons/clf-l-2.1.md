---
id: clf-l-2.1
exam: clf-c02
exam_version: "exam guide revision 1.3 (2026-10-29), latest on the revisions page"
objective_ids: [clf-2.1]
lang: zh-hant
title: "AWS 責任共擔模型：雲端本身的安全性與雲端中的安全性"
summary: "AWS 負責保護什麼、客戶負責保護什麼、責任邊界如何在 Amazon EC2、Amazon RDS、AWS Lambda 與 Amazon S3 間移動，以及哪些控制項屬於共擔控制。"
origin: ai-draft
sources:
  - url: https://docs.aws.amazon.com/whitepapers/latest/aws-risk-and-compliance/shared-responsibility-model.html
    title: "Shared responsibility model (AWS Risk and Compliance whitepaper)"
    checked: 2026-11-24
    expect: ["security of the cloud", "security in the cloud"]
  - url: https://aws.amazon.com/compliance/shared-responsibility-model/
    title: "Shared Responsibility Model (AWS compliance page)"
    checked: 2026-11-24
    expect: ["Security in the Cloud"]
  - url: https://docs.aws.amazon.com/wellarchitected/latest/framework/sec-shared-responsibility.html
    title: "The shared responsibility model for security (AWS Well-Architected)"
    checked: 2026-12-24
    expect: ["guest operating system", "database engine", "Customers are responsible for managing their data"]
  - url: https://docs.aws.amazon.com/lambda/latest/dg/runtime-management-configure-settings.html
    title: "Managing Lambda runtime updates (AWS Lambda Developer Guide)"
    checked: 2026-12-24
    expect: ["Auto runtime update mode", "publishing updated base images"]
  - url: https://docs.aws.amazon.com/AmazonRDS/latest/UserGuide/USER_WorkingWithAutomatedBackups.BackupRetention.html
    title: "Backup retention period (Amazon RDS User Guide)"
    checked: 2026-12-24
    expect: ["backup retention period", "can't disable automated backups"]
  - url: https://docs.aws.amazon.com/AmazonS3/latest/userguide/default-bucket-encryption.html
    title: "Configuring default encryption (Amazon S3 User Guide)"
    checked: 2026-12-24
    expect: ["new objects are automatically encrypted", "AWS Key Management Service"]
  - url: https://docs.aws.amazon.com/aws-certification/latest/cloud-practitioner-02/clf-02-revisions.html
    title: "CLF-C02 exam guide revisions"
    checked: 2026-12-24
    expect: ["1.3", "October 29, 2026"]
review:
  expert: { by: "", date: "" }
  second: { by: "", date: "" }
status: draft
---
:::brief 金融科技資安稽核啟動
外部稽核員向一家金融科技新創提出三個尖銳問題：*誰負責為 Amazon EC2 Web 伺服器上的 Linux 作業系統安裝修補程式？誰負責更新 Amazon RDS 上的 PostgreSQL 引擎？誰控制存放客戶對帳單的 Amazon S3 儲存貯體是否公開？* 回答「AWS 負責安全」會立刻失敗；每個答案都直接源自 **AWS Shared Responsibility Model（責任共擔模型）**。
:::

## 雲端本身的安全性（AWS）與雲端中的安全性（客戶）

AWS 將雲端安全性清楚劃分為兩半：
- **AWS 負責雲端本身的安全性（Security OF the Cloud）**：實體資料中心門禁與環境控制、伺服器/磁碟/路由器硬體、全球基礎設施（Regions、AZs、Edge locations）、虛擬化 hypervisor 以及受管服務軟體層。
- **客戶負責雲端中的安全性（Security IN the Cloud）**：客戶資料分類與加密選擇、**IAM** 使用者/角色/MFA、網路防火牆規則（Security Groups 與 Network ACLs）、EC2 客體作業系統、應用程式碼與公開存取設定。

```oca-walkthrough
{
  "id": "clf-l-2-1-shared-resp-flow",
  "mode": "flow",
  "platform": "AWS Shared Responsibility Model",
  "title": "雲端本身的安全性與雲端中的安全性如何隨 AWS 服務移動",
  "caption": "從 Amazon EC2 到 RDS、Lambda 再到 S3，AWS 接管的底層堆疊越多，但客戶資料、IAM 存取控制與加密選擇始終由客戶負責。",
  "trademark": "OpenCert Academy 依據 AWS 文件繪製的原創架構圖。Amazon Web Services 與 AWS 是 Amazon.com, Inc. 或其關係企業的商標。OpenCert Academy 與 Amazon Web Services 無關，亦未獲其背書。",
  "nodes": [
    { "id": "ec2", "role": "基礎設施（IaaS）", "label": "Amazon EC2" },
    { "id": "rds", "role": "受管資料庫", "label": "Amazon RDS" },
    { "id": "lam", "role": "無伺服器", "label": "AWS Lambda" },
    { "id": "s3", "role": "抽象儲存", "label": "Amazon S3" }
  ],
  "edges": [
    { "from": "ec2", "to": "rds", "label": "AWS 接管 OS 與 DB 引擎" },
    { "from": "rds", "to": "lam", "label": "AWS 接管執行期與擴縮" },
    { "from": "lam", "to": "s3", "label": "AWS 接管儲存層" }
  ],
  "steps": [
    {
      "label": "1. Amazon EC2：客戶負責客體 OS 修補與 Security Groups 設定",
      "note": "AWS 保護實體資料中心、主機硬體與 hypervisor。客戶負責更新 Linux/Windows 客體作業系統、設定 Security Groups、管理 IAM 並加密資料。",
      "activeNodes": ["ec2"],
      "states": { "ec2": "客體 OS = 客戶" },
      "badge": "彈性最高，客戶承擔的維運比例也最大"
    },
    {
      "label": "2. Amazon RDS：AWS 於您選定的時窗內更新主機 OS 與 DB 引擎",
      "note": "AWS 負責引擎更新與啟用中的自動備份。客戶須檢查維護時窗與備份保留期、測試還原，並管理資料庫使用者、Security Groups、加密設定與資料。",
      "activeNodes": ["ec2", "rds"],
      "activeEdge": "ec2->rds",
      "states": { "rds": "DB 引擎 = AWS" },
      "badge": "資料庫防火牆規則、加密與使用者仍歸客戶負責"
    },
    {
      "label": "3. AWS Lambda：AWS 維護平台與受管執行期",
      "note": "AWS 維運底層主機。此函式採用 Auto 模式的受管執行期；若為容器函式，負責人需以更新映像重建並重新部署。程式碼、相依套件、IAM 與資料仍歸客戶負責。",
      "activeNodes": ["rds", "lam"],
      "activeEdge": "rds->lam",
      "states": { "lam": "程式碼與 IAM = 客戶" },
      "badge": "無需修補伺服器，但程式碼與 IAM 權限仍屬於您"
    },
    {
      "label": "4. Amazon S3：客戶負責 Bucket Policies、Block Public Access 與資料",
      "note": "AWS 維運儲存基礎設施並對新物件執行預設靜態加密。客戶負責檢視 S3 Block Public Access 與 bucket policies、選擇所需 AWS KMS 金鑰並分類資料。",
      "activeNodes": ["lam", "s3"],
      "activeEdge": "lam->s3",
      "states": { "s3": "資料與存取 = 永遠歸客戶" },
      "badge": "資料、存取控制（IAM）與加密選擇永遠不會移交給 AWS"
    }
  ]
}
```

## 繼承控制、共擔控制與客戶專屬控制

| 控制類別 | 意義 | AWS 考試典型範例 |
|---|---|---|
| **繼承控制（Inherited controls）** | 客戶 100% 自 AWS 繼承的控制項（透過 **AWS Artifact** 報告佐證） | 實體資料中心門禁識別證、保全人員、空調系統、實體媒體銷毀 |
| **共擔控制（Shared controls）** | AWS 與客戶各自於其負責層級落實的控制項 | **修補程式管理**（AWS 修補主機；您修補 EC2 客體 OS）、**組態管理**、**資安意識與培訓** |
| **客戶專屬控制（Customer-specific controls）** | 完全由客戶於自身應用與帳戶內負責的控制項 | 資料分類、S3 Block Public Access、IAM 原則、應用程式碼安全性 |

驗證帳戶層級 S3 阻擋公開存取設定以作為稽核證據：

```bash
aws s3control get-public-access-block --account-id 111122223333
```

:::predict 先預測再查看：工程師部署了一台執行 Ubuntu 的 **Amazon EC2** 執行個體與一個執行 PostgreSQL 的 **Amazon RDS** 執行個體。誰負責安裝 EC2 的 Linux 安全修補程式？誰負責安裝 RDS 的 PostgreSQL 引擎修補程式？
**1. 客戶**負責修補 **Amazon EC2** 上的 Ubuntu 客體作業系統（雲端*中*的安全性）。**2. AWS** 負責於客戶選定的維護時窗內為 **Amazon RDS** 安裝 PostgreSQL 引擎修補程式（雲端*本身*的安全性）。
:::

:::warning 責任共擔模型常見考試陷阱
- **以為 AWS 會修補 EC2 客體作業系統**：在 EC2 上 AWS 的職責止於 hypervisor；客體 OS 修補始終歸客戶負責。
- **將 S3 公開存取風險推給 AWS**：bucket policy 與 Block Public Access 完全屬於客戶組態。
- **遺忘三大共擔控制**：**修補程式管理**、**組態管理**與**資安意識與培訓**始終橫跨 AWS 與客戶雙方。
:::

:::exam-lens CLF-C02 第 2 域（clf-2.1）檢查點
- 牢記精準用語：**AWS = 雲端本身的安全性（Security OF the Cloud）**（實體設施、硬體、全球基礎設施、hypervisor、受管服務層）；**客戶 = 雲端中的安全性（Security IN the Cloud）**（資料、IAM、客體 OS、Security Groups/NACLs、加密選擇）。
- 熟記**三大共擔控制**：**修補程式管理**、**組態管理**與**資安意識與培訓**。
- 牢記在所有 AWS 服務中，**客戶資料**、**IAM 存取控制**與**加密選擇**始終由客戶負責。
:::


## 將責任邊界套用至四項具體服務

請依工作負載與服務類型定位責任邊界，服務名稱本身無法免除客戶責任。

| 稽核項目 | AWS 責任 | 客戶責任 | 有效驗收證據 |
|---|---|---|---|
| Amazon EC2 | 實體設施、主機硬體、網路與虛擬化 | Linux/Windows 客體修補、應用套件、Security Group、IAM 存取與資料 | 最新修補清單、核准入站規則、工作負載角色與資料加密設定 |
| Amazon RDS | 底層基礎設施、主機作業系統與受管資料庫引擎維護 | 資料庫使用者與授權、資料、網路規則、加密選擇與維護時窗設定 | 引擎版本與維護時窗、資料庫主體審查、安全群組範圍與加密狀態 |
| AWS Lambda | 底層伺服器、作業系統與受管執行平台 | 函式程式碼、觸發條件設定、執行角色權限、應用資料與相關設定 | 觸發範圍、角色原則、程式碼發布紀錄與輸入輸出測試 |
| Amazon S3 | 儲存服務基礎設施與持久性機制 | 資料分類、物件存取、bucket policy、Block Public Access 與加密設定 | bucket policy 與公開存取審查、加密狀態與核准存取路徑 |

唯讀檢查也有範圍限制：`get-public-access-block` 僅回傳帳戶層級設定，不代表每個儲存貯體原則或存取點皆安全無虞。請為每項證據記錄帳戶、Region、資源 ID、觀察時間與複核人，並由 AWS Artifact 佐證 AWS 側實體與虛擬化控制。

### 在不超出證據範圍的前提下審查變更

在每季控制審查中，各負責人匯出核准資源清單並各取一樣本：基礎設施團隊簽核 EC2 客體修補紀錄；資料庫負責人確認 RDS 引擎版本、維護時窗與使用者權限；應用負責人核對 Lambda 版本、觸發器與執行角色；資料負責人檢視 S3 bucket policy 與 Block Public Access。發現缺口時，請先定位對應層級的負責人並於同一範圍內閉環。
