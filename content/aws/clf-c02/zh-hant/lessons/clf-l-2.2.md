---
id: clf-l-2.2
exam: clf-c02
exam_version: "exam guide revision 1.3 (2026-10-29), latest on the revisions page"
objective_ids: [clf-2.2]
lang: zh-hant
title: "安全性、治理與合規性：Artifact、加密、CloudTrail 與 Config"
summary: "從何處取得 AWS 合規報告、如何使用 AWS KMS 保護傳輸中與靜態資料，以及哪些服務會記錄活動、組態變更與稽核證據。"
origin: ai-draft
sources:
  - url: https://docs.aws.amazon.com/artifact/latest/ug/what-is-aws-artifact.html
    title: "What is AWS Artifact? (AWS documentation)"
    checked: 2026-11-24
    expect: ["on-demand downloads of aws security and compliance documents"]
  - url: https://docs.aws.amazon.com/kms/latest/developerguide/overview.html
    title: "AWS Key Management Service (AWS documentation)"
    checked: 2026-11-24
    expect: ["create and control the keys used to encrypt and sign your data"]
  - url: https://docs.aws.amazon.com/awscloudtrail/latest/userguide/cloudtrail-user-guide.html
    title: "What Is AWS CloudTrail? (AWS documentation)"
    checked: 2026-11-24
    expect: ["auditing"]
  - url: https://docs.aws.amazon.com/config/latest/developerguide/WhatIsConfig.html
    title: "What Is AWS Config? (AWS documentation)"
    checked: 2026-11-24
    expect: ["configuration"]
  - url: https://docs.aws.amazon.com/audit-manager/latest/userguide/what-is.html
    title: "What is AWS Audit Manager? (AWS documentation)"
    checked: 2026-11-24
    expect: ["evidence"]
  - url: https://docs.aws.amazon.com/awscloudtrail/latest/userguide/view-cloudtrail-events.html
    title: "Working with CloudTrail event history"
    checked: 2026-12-24
    expect: ["past 90 days", "management events", "data events"]
  - url: https://docs.aws.amazon.com/config/latest/developerguide/config-concepts.html
    title: "AWS Config terminology and concepts"
    checked: 2026-12-24
    expect: ["configuration history", "AWS Config rule", "COMPLIANT"]
  - url: https://docs.aws.amazon.com/kms/latest/developerguide/data-protection.html
    title: "Data protection in AWS KMS"
    checked: 2026-12-24
    expect: ["Encryption at rest", "Encryption in transit"]
  - url: https://docs.aws.amazon.com/aws-certification/latest/cloud-practitioner-02/clf-02-revisions.html
    title: "CLF-C02 exam guide revisions"
    checked: 2026-12-24
    expect: ["1.3", "October 29, 2026"]
  - url: https://docs.aws.amazon.com/cli/latest/reference/cloudtrail/lookup-events.html
    title: "lookup-events (AWS CLI command reference)"
    checked: 2026-12-24
    expect: ["within the last 90 days", "--lookup-attributes", "--region"]
  - url: https://docs.aws.amazon.com/cli/latest/reference/configservice/get-resource-config-history.html
    title: "get-resource-config-history (AWS CLI command reference)"
    checked: 2026-12-24
    expect: ["--resource-type", "--resource-id", "configurationItems"]
review:
  expert: { by: "", date: "" }
  second: { by: "", date: "" }
status: draft
---
:::brief 年度 PCI DSS 評估清單
一家準備進行 PCI DSS 稽核的支付處理商必須迅速交付三項證據：（1）AWS 底層基礎設施符合 PCI DSS 的獨立證明，（2）已儲存卡片資料由客戶受控金鑰加密的證明，以及（3）顯示上月 14 日*誰*開啟了 Security Group 連接埠以及該安全群組前後組態變化的時間軸。每個問題都精準對應一項專用的 AWS 治理服務。
:::

## 將合規、加密與稽核服務對應至正確問題

| 稽核或治理問題 | AWS 服務 | 核心考試要點 |
|---|---|---|
| *「我在哪裡下載 AWS 的 SOC、ISO 或 PCI DSS 稽核報告並簽署 BAA？」* | **AWS Artifact** | **免費**自助隨需下載 AWS 安全與合規文件及協議（僅證明 **AWS 側**責任） |
| *「如何建立並控制用於加密 S3、EBS 與 RDS 靜態資料的金鑰？」* | **AWS KMS** | 硬體支援的金鑰管理（**AWS owned**、**AWS managed** 或 **Customer managed keys**，支援自訂金鑰原則與輪換；明文金鑰永不離開 KMS） |
| *「誰在何時、從哪個 IP 發起了 `AuthorizeSecurityGroupIngress` API 呼叫？」* | **AWS CloudTrail** | 記錄 API/主控台/CLI/SDK 活動；**Event History** 免費保留 **90 天**；建立寫入 S3 的 **organization trail**（或 CloudTrail Lake）供長期保留 |
| *「Security Group `sg-0a1b` 修改前後長什麼樣？是否違反我們的規則？」* | **AWS Config** | 記錄資源**組態歷史**；**Config rules** 與 **Conformance Packs** 持續評估合規狀態 |
| *「API 目前效能如何？是否需要通知維運人員？」* | **Amazon CloudWatch** | 維運**指標、日誌與警示**（並非 API 稽核歷史） |
| *「如何持續蒐集證據並對應至 PCI DSS 或 HIPAA 框架？」* | **AWS Audit Manager** | 自動化持續蒐集稽核證據並直接對應至合規框架 |
| *「如何在單一儀表板中彙總跨帳戶安全發現？」* | **AWS Security Hub** | 彙總 GuardDuty、Inspector、Macie 與標準檢查的統一安全態勢檢視 |

在大規模多帳戶治理中，可將這些工具搭配 **AWS Organizations**（以 **Service Control Policies / SCPs** 設定最大權限護欄）與 **AWS Control Tower**（內建預設護欄的自動化 landing zone）。

## 傳輸中加密、靜態加密與 AWS KMS 金鑰類型

- **傳輸中加密（In transit）**：在用戶端、負載平衡器、AWS 端點與內部資料庫之間強制使用 **TLS**。
- **靜態加密（At rest）**：Amazon S3 預設加密新物件；將 EBS、RDS 與 S3 搭配 **AWS KMS** 實現集中金鑰治理：
  - **AWS owned keys**：由 AWS 跨帳戶透明管理（無可見性與額外費用）。
  - **AWS managed keys**：在您的帳戶中為特定 AWS 服務建立（可檢視可稽核，原則由 AWS 管理）。
  - **Customer managed keys**：客戶完全掌控**金鑰原則**、輪換排程、啟用/停用與 CloudTrail 使用日誌（適合 PCI DSS 證據）。

## 於稽核調查期間查詢 API 變更

稽核需要兩份獨立紀錄：CloudTrail 顯示 API 動作與呼叫者（完整紀錄亦可能含來源 IP）；AWS Config 顯示已記錄的資源組態與適用規則評估結果。歸因變更前請於同一 Region 與時間視窗內交叉比對。

:::predict 先預測再查看：稽核員需要過去六個月內某個 EC2 Security Group 的組態歷史紀錄，並評估 EBS 磁碟區是否符合帳戶加密規則。哪一項 AWS 服務能同時滿足這兩項需求？
**AWS Config。** 其記錄器須已涵蓋相關資源、Region 與時間段。組態歷史展示擷取的資源狀態，已設定規則則評估 EBS 加密狀態。若還需確認是誰呼叫了 API，請使用 CloudTrail。
:::

:::warning 合規與稽核考試陷阱
- **將 AWS Artifact 當作自有應用合規的證明**：Artifact 僅涵蓋 **AWS 受管基礎設施**；同時請檢查各合規計畫的 *Services in Scope* 清單。
- **混淆 CloudTrail、Config 與 CloudWatch**：**CloudTrail = 誰做了什麼（API 稽核）**；**Config = 當時長什麼樣與規則合規**；**CloudWatch = 效能指標、日誌與警示**。
- **僅靠 CloudTrail Event History 進行一年期稽核**：Event History 僅保留 **90 天**；必須設定寫入 S3 的 **trail** 才能支援多年保留。
:::

:::exam-lens CLF-C02 第 2 域（clf-2.2）檢查點
- 牢記 **AWS Artifact**（免費隨需合規報告與協議）與 **AWS Audit Manager**（持續合規框架證據蒐集）。
- 區分 **CloudTrail**（API 活動稽核、90 天 Event History 對比 S3 trail）、**AWS Config**（組態時間軸與合規規則）與 **CloudWatch**（維運指標/日誌/警示）。
- 牢記以 **AWS KMS** 建立與控制加密金鑰（**AWS owned**、**AWS managed**、**Customer managed**），並以 TLS 實現傳輸中加密。
:::


## 將稽核活動證據與組態評估分開

稽核員針對 Security Group `sg-0a1b` 提出兩個不同問題：誰呼叫了變更 API，以及變更前後資源組態為何。CloudTrail 是活動紀錄；AWS Config 負責組態歷史與規則評估，可標記 `COMPLIANT` 或 `NON_COMPLIANT`，但本身不會直接指認變更者。請對齊時間、資源 ID 與 Region。

CloudTrail Event history 無需建立 trail 即可檢視單一 Region 內最多 90 天的管理事件，但不會記錄 S3 物件級資料事件；因此六個月稽核必須事前設定長期保留的 trail 或 event data store，日誌不會回溯補收。AWS Config 同樣要求記錄器已覆蓋目標資源類型與 Region。另外，建立 KMS 金鑰不會自動套用至每個資源，必須個別核查資源實際加密設定與金鑰原則。

### 僅讀取工單所需的證據

以下指令擷取單一 Security Group 最近的 CloudTrail 管理活動與 Config 組態歷史，不會變更任何 AWS 資源。

```bash
aws cloudtrail lookup-events \
  --lookup-attributes AttributeKey=EventName,AttributeValue=AuthorizeSecurityGroupIngress \
  --start-time 2026-11-14T00:00:00Z --end-time 2026-11-14T23:59:59Z \
  --region eu-west-1 --max-items 20 \
  --query 'Events[].{Time:EventTime,User:Username,Event:EventName,Resources:Resources}' \
  --output table

aws configservice get-resource-config-history \
  --resource-type AWS::EC2::SecurityGroup --resource-id sg-0123456789abcdef0 \
  --region eu-west-1 --max-items 20 \
  --query 'configurationItems[].{CapturedAt:configurationItemCaptureTime,Status:configurationItemStatus}' \
  --output table
```

範例日期為虛構稽核視窗，請在核准帳戶中替換為真實範圍與資源 ID。若事件查詢為空，先核對 Region、事件名稱、時間範圍與 90 天限制；若 Config 顯示未被記錄，切勿宣稱歷史無誤。
