---
id: saa-l-1.2c
exam: saa-c03
lang: zh-hant
title: "威脅偵測與治理服務：GuardDuty、Macie、Inspector、Security Hub、Config 與 CloudTrail"
summary: "選擇能偵測威脅、尋找敏感資料、掃描弱點與記錄活動的 AWS 安全服務。"
---

## 情境

一家物流公司收到客戶的警示：其帳戶中的一台 EC2 執行個體正在連線到已知的加密貨幣挖礦池，整整一週都無人察覺。安全主管還發現一個 S3 儲存貯體中存有包含身分證字號的客戶試算表、多個 AMI 執行著有弱點的套件，而且沒人能說出上個月是誰刪除了某個安全群組。團隊有預算使用受管服務，但沒有人力自行建置偵測管線。

## 核心知識

考試會依使用案例來描述許多安全服務。區分它們的可靠方法是問自己每項服務回答了什麼問題。

| 問題 | 服務 |
|---|---|
| 現在是否有人正在攻擊或濫用我的帳戶或工作負載？ | Amazon GuardDuty |
| 敏感資料儲存在 S3 的哪裡？ | Amazon Macie |
| 我的執行個體、容器映像與 Lambda 函式是否有弱點？ | Amazon Inspector |
| 跨帳戶與跨服務的整體安全態勢為何？ | AWS Security Hub |
| 誰在何時從何處呼叫了哪個 API？ | AWS CloudTrail |
| 我的資源組態為何？是否已偏離規則？ | AWS Config |
| 是什麼導致了調查結果？其擴散範圍有多大？ | Amazon Detective |

### Amazon GuardDuty

GuardDuty 是一項受管威脅偵測服務。它會分析 CloudTrail 管理與資料事件、VPC Flow Logs、DNS 查詢日誌，以及在啟用選用保護方案後分析 S3 資料事件、EKS 稽核日誌與執行期活動、RDS 登入活動、Lambda 網路活動，以及 EBS 磁碟區或 S3 物件中的惡意軟體。它使用威脅情資摘要與機器學習，並產生帶有嚴重性的調查結果（findings）。您不需要為基本資料來源安裝代理程式，也不需要自行啟用日誌。在組織中，一個委派管理員帳戶可以為所有成員帳戶啟用 GuardDuty。調查結果可以觸發 EventBridge 規則，進而叫用 Lambda 或 Systems Manager 來隔離執行個體。

### Amazon Macie

Macie 負責探索並保護 Amazon S3 中的敏感資料。它會清點儲存貯體、標記公開或未加密的儲存貯體，並執行使用受管資料識別碼（例如信用卡號碼與身分證字號）及自訂識別碼的探索工作。結果會成為傳送至 Security Hub 與 EventBridge 的調查結果。當需求為「在 S3 中尋找個人識別資訊（PII）」時，請使用 Macie。

### Amazon Inspector

Inspector 掃描 Amazon EC2 執行個體、Amazon ECR 中的容器映像以及 AWS Lambda 函式中的軟體弱點與非預期的網路暴露。它會持續執行，並在發佈新弱點或工作負載變更時重新掃描。調查結果包含根據可利用性與暴露程度計算的風險分數。EC2 掃描使用 Systems Manager 代理程式，或對沒有代理程式的執行個體採用無代理程式（agentless）方式。

### AWS Security Hub

Security Hub 收集來自 GuardDuty、Inspector、Macie、Firewall Manager、IAM Access Analyzer 與合作夥伴產品的調查結果，將其標準化為統一格式，並根據 AWS Foundational Security Best Practices 與 CIS AWS Foundations Benchmark 等標準執行自動化檢查。它提供評分與單一介面，方便檢視跨帳戶與跨區域的趨勢。

### AWS CloudTrail

CloudTrail 將 API 呼叫與主控台動作記錄為事件。**管理事件（Management events）**（控制平面，例如 `CreateBucket`）預設會記錄到 90 天事件歷史紀錄中。**資料事件（Data events）**（例如 S3 `GetObject` 與 Lambda `Invoke`）需額外付費且必須手動啟用。**追蹤（trail）**會將事件傳遞至 S3，並可選擇傳遞至 CloudWatch Logs，且可涵蓋所有區域與整個組織。請開啟日誌檔案驗證以偵測竄改、使用 KMS 加密，並將日誌傳送至存取受限的獨立日誌封存帳戶。CloudTrail Lake 提供對事件的 SQL 查詢功能。

### AWS Config

Config 記錄受支援資源的組態變更並保存歷史紀錄。**Config 規則**會根據預期設定評估資源（例如「S3 儲存貯體必須啟用加密」或「安全群組不得允許連接埠 22 來自 0.0.0.0/0」）。**補救動作（Remediation actions）**使用 Systems Manager Automation 文件來修正不合規項目。**合規套件（Conformance packs）**將多個規則打包在一起。彙總器（Aggregators）則從多個帳戶收集資料。

### 同系列的其他服務

- **Amazon Detective** 從 CloudTrail、VPC Flow Logs 與 GuardDuty 調查結果建立關聯圖，以調查根本原因。
- **IAM Access Analyzer** 找出共用至信任區域外部的資源以及未使用的存取權限。
- **AWS Systems Manager Patch Manager** 套用修補程式。Inspector 找出弱點，Patch Manager 進行修補。
- **Amazon Security Lake** 在您的帳戶中以標準格式（OCSF）集中儲存安全資料。

## 實務運作方式

針對挖礦事件，以受管服務建置的回應計畫：

1. 透過組織的委派管理員在所有帳戶與區域啟用 GuardDuty。主控台中會出現例如 `CryptoCurrency:EC2/BitcoinTool.B!DNS` 的調查結果。
2. 建立符合高嚴重性 GuardDuty 調查結果的 EventBridge 規則。
3. 指定目標為 Lambda 函式（或 SSM Automation），將該執行個體的安全群組替換為隔離群組、為磁碟區建立快照，並為執行個體加上標籤。
4. 在包含試算表的儲存貯體上啟用 Macie 並執行探索工作。透過加密與更嚴格的原則修正該儲存貯體。
5. 為 EC2 與 ECR 啟用 Inspector。利用調查結果排列修補優先順序並建置新的黃金 AMI（golden AMI）。
6. 在 CloudTrail 事件歷史紀錄中查詢 `DeleteSecurityGroup`，並讀取 `userIdentity` 以找出執行者。
7. 使用 Config 查看該安全群組變更前的狀態，並新增規則以針對開放的 SSH 發出警示。

針對嚴重性 7 或更高之 GuardDuty 調查結果的 EventBridge 事件模式：

```json
{
  "source": ["aws.guardduty"],
  "detail-type": ["GuardDuty Finding"],
  "detail": { "severity": [{ "numeric": [">=", 7] }] }
}
```

從 CLI 查詢事件：

```bash
aws cloudtrail lookup-events \
  --lookup-attributes AttributeKey=EventName,AttributeValue=DeleteSecurityGroup \
  --max-results 5
```

## 常見誤區

- **使用 GuardDuty 尋找敏感資料。** 那是 Macie 的工作。GuardDuty 偵測威脅。
- **期待 CloudTrail 發出警示。** 它只負責記錄。請將其與 CloudWatch 指標篩選器、EventBridge 或 GuardDuty 搭配使用。
- **關閉資料事件。** 管理事件不會顯示誰讀取了 S3 物件。
- **將追蹤日誌保留在攻擊者可觸及的同一帳戶中。** 請將日誌傳送至鎖定的日誌封存帳戶。
- **混淆 Config 與 CloudTrail。** CloudTrail 記錄誰做了什麼。Config 記錄資源目前的組態以及是否合規。
- **僅在單一區域啟用服務。** 威脅也可能出現在未使用的區域中。

## 考試重點

- 將需求對應到 GuardDuty、Macie、Inspector、Security Hub、Detective、Config 或 CloudTrail。
- 使用 EventBridge、Lambda 與 Systems Manager 設計自動化補救。
- 利用組織層級的功能跨帳戶集中管理日誌與調查結果。
- 透過日誌驗證、KMS 加密與獨立帳戶保護稽核日誌。
- 選擇 Config 規則來處理合規漂移，選擇 CloudTrail 來進行 API 稽核。

## 總結

- GuardDuty 從日誌與摘要中偵測威脅，Macie 尋找 S3 中的敏感資料，Inspector 找出弱點。
- Security Hub 彙總調查結果並檢查合規標準。Detective 協助調查原因。
- CloudTrail 記錄 API 活動。事件歷史紀錄預設記錄管理事件，資料事件則需選擇性啟用。
- Config 追蹤資源狀態並評估規則，並提供選用的自動補救。
- EventBridge 將調查結果連接至自動化回應。
- 透過組織在所有帳戶與區域中啟用這些服務。
