---
id: clf-l-2.2
exam: clf-c02
lang: zh-hant
title: "安全、治理與合規：Artifact、加密、CloudTrail 與 Config"
summary: "在哪裡找到 AWS 合規報告、資料如何在傳輸中與靜態時以 AWS KMS 加密，以及哪些服務記錄活動、組態與稽核證據。"
---

## 情境

一家支付公司正在準備年度 PCI DSS 評估。評估人員寄來一份三項清單。第一，證明 AWS 本身對公司所使用的基礎架構符合 PCI DSS。第二，證明儲存的卡片資料已加密，且公司掌控金鑰。第三，記錄上個月 14 號是誰修改了支付 API 前方的安全群組，以及該群組修改前後的樣子。合規經理把清單轉給雲端團隊，並附註：「請告訴我每個答案由哪一項 AWS 服務提供，並把設定做好，讓明年只需要一個下午就能完成。」

## 核心知識

### 合規文件：AWS Artifact

**AWS Artifact** 可隨需下載 AWS 的安全與合規文件，例如 ISO 認證、PCI DSS 證明與 SOC 報告。這些是獨立稽核人員對 AWS 所運行控制項出具的報告。Artifact 也是您檢視並接受與 AWS 之間協議的地方，適用於您的帳戶或組織，例如健康資料的商業夥伴附錄。透過主控台即可存取，而且免費。

Artifact 證明的是 **AWS** 負責的部分。它不能證明您自己的設定符合合規要求。您必須以自己的證據展示您的那一部分，這又回到共同責任模型。

### 合規計畫因服務而異

AWS 參與許多合規計畫，而每個計畫都會列出其適用範圍內的服務。在把受監管的資料放入某項服務之前，請先確認該服務已列在該計畫中。一項適用於一般資料的服務，在您所在的 Region 中，可能尚未納入特定框架的範圍。

### 傳輸中與靜態加密

- **傳輸中**：用戶端與 AWS 端點之間移動的資料使用 TLS。您自己的元件之間也應使用 TLS，例如從應用程式到資料庫。
- **靜態**：大多數 AWS 儲存與資料庫服務都能加密磁碟上的資料。許多服務現在預設即會加密。例如，Amazon S3 會預設加密新物件。

### AWS Key Management Service

**AWS KMS** 讓您建立並掌控用來加密與簽署資料的金鑰。金鑰受硬體安全模組保護，且絕不會以明文形式離開 KMS。Amazon S3、Amazon EBS 與 Amazon RDS 等其他服務，會呼叫 KMS 來保護其資料金鑰。

| 金鑰類型 | 由誰管理 | 典型用途 |
|---|---|---|
| **AWS 擁有的金鑰** | AWS，跨多個帳戶使用 | 預設加密，適用於您不需要查看或管理金鑰的情況 |
| **AWS 管理的金鑰** | AWS，位於您的帳戶中，專供單一服務使用 | 使用您可在帳戶中查看並稽核的金鑰進行加密 |
| **客戶管理的金鑰** | 您 | 您自己的金鑰政策、輪替設定，以及停用金鑰的選項 |

**金鑰政策**決定誰可以使用與管理每個金鑰。對評估人員而言，客戶管理的金鑰能證明公司掌控對卡片資料金鑰的存取，而且每一次金鑰使用都會記錄在 CloudTrail 中。

### 記錄活動、組態與證據

多項服務分別回答不同的稽核問題。請把它們當成一組來學。

| 服務 | 回答的問題 | 範例 |
|---|---|---|
| **AWS CloudTrail** | 誰在何時、從何處做了什麼？ | 使用者 dana 在 22:41 呼叫的 `AuthorizeSecurityGroupIngress` |
| **AWS Config** | 這個資源隨時間的樣子是什麼，它是否符合我的規則？ | 安全群組修改前後的樣子，以及一條標示 22 埠對外開放的規則 |
| **Amazon CloudWatch** | 它的效能如何，是否應通知某人？ | 支付 API 的指標、日誌與警示 |
| **AWS Audit Manager** | 我如何收集證據並對應到框架？ | 持續蒐集的 PCI DSS 控制項證據 |
| **AWS Security Hub** | 我的安全發現在哪裡，以及我如何依標準評分？ | 跨帳戶的安全發現總覽 |

### 更深入的 CloudTrail

CloudTrail 記錄您帳戶中的 API 活動：主控台操作、CLI 與 SDK 呼叫，以及 AWS 服務代表您發出的呼叫。主控台中的**事件歷史記錄**會免費顯示過去 90 天的管理事件。若需要更長的保留期，您可以建立**追蹤（trail）**，把日誌檔案傳送到 S3 儲存貯體，或使用 CloudTrail Lake 查詢事件。

### 更深入的 Config

AWS Config 會記錄支援的資源其組態，並保存變更歷史。**Config 規則**會依據期望的設定評估資源，例如「所有 EBS 磁碟區都已加密」或「沒有安全群組允許從任何地方使用 SSH」，並將每個資源標示為合規或不合規。**一致性套件（conformance packs）**會把某個框架的規則集中在一起。

### 大規模治理

大型公司還會使用搭配服務控制政策的 **AWS Organizations**，在所有成員帳戶中阻止特定動作；也會使用 **AWS Control Tower**，以護欄建立受治理的多帳戶環境。這些內容會在存取與帳單的課程中再次出現。

## 實務運作方式

雲端團隊逐項回答評估人員的問題，並把明年的工作自動化。

```text
第 1 項：AWS PCI DSS 證據
  主控台：AWS Artifact -> Reports -> 搜尋 "PCI"
  下載目前的證明，存入稽核資料夾

第 2 項：已儲存卡片資料的加密
  S3 儲存貯體 card-vault：預設加密 SSE-KMS，客戶管理的金鑰
  RDS 資料庫 payments：儲存體以同一金鑰系列加密
  金鑰政策：只有 payments-app 角色可以解密
  證據：金鑰政策 JSON、Config 規則結果、CloudTrail Decrypt 事件

第 3 項：14 號的安全群組變更
  CloudTrail：事件 AuthorizeSecurityGroupIngress、使用者、來源 IP、時間
  Config：sg-0a1b2c3d 的組態時間軸，變更前後
```

### 在 CloudTrail 中找出變更

工程師從 CLI 依事件名稱查詢：

```text
aws cloudtrail lookup-events --lookup-attributes AttributeKey=EventName,AttributeValue=AuthorizeSecurityGroupIngress --max-results 20
```

結果會顯示使用者、時間、來源 IP，以及請求參數，其中包括新增的埠與 CIDR 範圍。

### 讓明年更輕鬆

1. 建立**組織追蹤（organization trail）**，讓每個帳戶的 CloudTrail 日誌都傳送到一個受保護、保留期較長的 S3 儲存貯體。
2. 在每個使用中的帳戶與 Region 開啟 **AWS Config**，並為支付環境設定一致性套件。
3. 以 PCI DSS 框架建立 **AWS Audit Manager** 評估，讓證據持續蒐集。
4. 把 Artifact 下載步驟保留在稽核操作手冊中，因為證明每年都會更新。

## 常見誤區

- **用 CloudTrail 回答「它當時長什麼樣子」。**CloudTrail 記錄 API 呼叫。Config 記錄由此產生的組態與合規狀態。
- **以為 Artifact 能證明您的合規。**它只涵蓋 AWS 的控制項。您自己的控制項需要您自己的證據。
- **依賴 90 天的事件歷史記錄。**稽核通常需要一年或更長；應建立追蹤並寫入 S3。
- **假設每項服務都在每個計畫的範圍內。**請查看該框架的適用服務清單。
- **把 CloudWatch 當成稽核日誌。**CloudWatch 用於指標、日誌與警示；CloudTrail 才是 API 動作的記錄。

## 考試重點

- 知道 AWS Artifact 可隨需提供 AWS 合規報告與協議。
- 分辨 CloudTrail（誰做了什麼）、Config（資源狀態與規則）與 CloudWatch（效能與警示）。
- 說明傳輸中與靜態加密，以及 AWS KMS 在管理金鑰上的角色。
- 認識 AWS Audit Manager 可依框架持續蒐集證據。
- 理解合規要求會因服務與計畫而不同。

## 總結

- AWS Artifact 免費提供 AWS 稽核報告的下載，並讓您接受協議。
- AWS KMS 建立並掌控加密金鑰；金鑰政策控制其使用方式。
- CloudTrail 記錄 API 活動；事件歷史記錄保存 90 天，追蹤可保留更長的日誌。
- AWS Config 記錄組態歷史，並依規則進行檢查。
- Audit Manager 為框架蒐集證據；Security Hub 則在一個檢視中彙整安全發現。
