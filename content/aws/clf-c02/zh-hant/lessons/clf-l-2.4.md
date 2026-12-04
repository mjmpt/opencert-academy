---
id: clf-l-2.4
exam: clf-c02
lang: zh-hant
title: "安全服務：Shield、WAF、GuardDuty、Inspector、Security Hub，以及去哪裡尋求協助"
summary: "哪一項 AWS 服務阻擋攻擊、哪一項偵測威脅、哪一項找出弱點或敏感資料，網路控制如何配合，以及安全建議與產品的所在位置。"
---

## 情境

一家線上售票業者度過了糟糕的一週。週二，一場大型演唱會開賣時，網站遭到大量流量湧入。週三，它的日誌顯示有來自已知攻擊來源 IP 範圍的 API 呼叫，使用的存取金鑰原本只應在辦公室使用。週四，掃描報告指出兩台 EC2 執行個體上有一個含已知弱點的過時程式庫。週五，CISO 要求維運主管提出計畫：每個問題由哪一項 AWS 服務處理、團隊如何在同一處看到所有發現，以及下次去哪裡尋求協助。

## 核心知識

### 防護、偵測、找出弱點、回應

AWS 的安全服務可分為幾個群組。先學會分群，就比較容易找出正確答案。

| 群組 | 問題 | 服務 |
|---|---|---|
| **防護** | 我們如何在攻擊到達應用程式之前就阻擋？ | AWS Shield、AWS WAF、AWS Firewall Manager、安全群組、網路 ACL |
| **偵測** | 現在是否有可疑的事情正在發生？ | Amazon GuardDuty |
| **找出弱點** | 我們的環境中哪些東西有弱點或暴露在外？ | Amazon Inspector、Amazon Macie、AWS Trusted Advisor |
| **彙整** | 我們在哪裡能一起看到所有東西？ | AWS Security Hub |
| **調查** | 是什麼造成了這項發現？ | Amazon Detective |

### AWS Shield

**AWS Shield** 防護分散式阻斷服務（DDoS）攻擊。**Shield Standard** 會自動啟用，所有 AWS 客戶都無需額外付費即可使用。它能防禦 Amazon CloudFront 與 Amazon Route 53 等服務上最常見的網路層與傳輸層攻擊。**Shield Advanced** 是付費服務，提供更多偵測與緩解能力、攻擊的可視性、存取 AWS Shield Response Team 的權利，以及針對攻擊造成的擴展費用提供成本保護。

### AWS WAF

**AWS WAF** 是一種網頁應用程式防火牆。您可以自行撰寫規則，或使用受管規則群組，來檢查 HTTP 與 HTTPS 請求，並加以允許、封鎖或計數。規則可以阻擋 SQL 注入與跨網站指令碼等常見攻擊、限制請求速率、封鎖惡意機器人，或依國家篩選。WAF 可運行於 Amazon CloudFront 發佈、Application Load Balancer 與 Amazon API Gateway API 等資源上。Shield 阻擋洪水式流量；WAF 則依內容篩選請求。

### Amazon GuardDuty

**Amazon GuardDuty** 是一種威脅偵測服務。它會分析 AWS CloudTrail 事件、VPC Flow Logs 與 DNS 日誌等資料來源，並運用威脅情報與機器學習產生發現。例如：來自已知惡意 IP 位址的 API 呼叫、執行個體與加密貨幣挖礦池通訊，或從異常位置使用的憑證。您可以按 Region 開啟它，核心資料來源不需要安裝任何代理程式。

### Amazon Inspector

**Amazon Inspector** 是一種自動化的弱點管理服務。它會掃描 Amazon EC2 執行個體、Amazon ECR 中的容器映像，以及 AWS Lambda 函式，尋找已知的軟體弱點與非預期的網路暴露，並為每項發現評分。當新的弱點公布時，它會重新掃描。

### Amazon Macie 與 Amazon Detective

- **Amazon Macie** 會在 Amazon S3 中探索敏感資料，例如個人資訊，並回報公開或未加密的儲存貯體。
- **Amazon Detective** 透過建立相關活動的關聯圖，協助調查發現的根本原因。

### AWS Security Hub

**AWS Security Hub** 讓您能跨帳戶檢視安全態勢。它會從 GuardDuty、Inspector、Macie 與合作夥伴工具收集發現，集中在一處，並依據安全標準與最佳實務執行自動化檢查。維運主管就是在這裡，把那糟糕一週的四天放在一起檢視。

### 網路層控制

- **安全群組**是附加在執行個體與網路介面上的有狀態防火牆，只有允許規則。
- **網路 ACL** 是套用在子網路上的無狀態規則，同時包含允許與拒絕規則。
- **AWS Firewall Manager** 可在組織中的多個帳戶套用 WAF 規則、Shield Advanced 防護與安全群組政策。

### 去哪裡找安全協助

- **AWS Trusted Advisor** 會檢查您的環境，並建議節省成本、改善可用性與效能，或協助填補安全缺口的變更，例如開放的埠，或沒有 MFA 的根使用者。所有檢查都需要 Business Support+ 或更高等級；Basic 方案只提供核心檢查。
- **AWS Marketplace** 列出可在 AWS 上購買並部署的第三方安全產品，例如防火牆與端點防護。
- **AWS 文件**、**AWS Knowledge Center**、**AWS Security Center** 與 **AWS Security Blog** 提供官方指引與範例。

## 實務運作方式

維運主管把計畫寫成一張問題與控制項的表格，接著再列出設定步驟。

```text
問題                           服務                動作
週二：流量洪水                 Shield Standard     已開啟，自動運作
                               Shield Advanced     針對售票日進行評估
                               AWS WAF             在 CloudFront 上設定以速率為基礎的規則
週三：來自惡意 IP 的呼叫       GuardDuty           在所有使用中的 Region 開啟
                               IAM                 輪替金鑰，改用角色
週四：有弱點的程式庫           Inspector           開啟 EC2 與 ECR 掃描
                               Systems Manager     在下一個變更時段修補
週五：一個總覽                 Security Hub        啟用，加入 GuardDuty 與 Inspector
```

### 開啟偵測

團隊從 CLI 在主要 Region 中啟用 GuardDuty：

```text
aws guardduty create-detector --enable --region eu-west-1
```

發現會以嚴重程度、受影響資源與建議動作的形式，顯示在 GuardDuty 主控台中。Security Hub 接著會把它們與 Inspector 的發現一起顯示。

### AWS WAF 的速率規則

團隊在 CloudFront 發佈的 Web ACL 中加入一條以速率為基礎的規則：封鎖任何在五分鐘內送出超過設定請求數的單一 IP 位址。正常的粉絲分散在許多位址上，因此可以通過，而單一吵雜的來源則會被封鎖。

### 回應 GuardDuty 的發現

發現中的存取金鑰會立即停用，並檢查使用該金鑰進行的每一次呼叫（以 CloudTrail 為準）。使用該金鑰的腳本會改用 IAM 角色，因此不會留下可被竊取的長期金鑰。

## 常見誤區

- **用 WAF 處理容量型 DDoS。**Shield 負責 DDoS；WAF 則依內容與速率篩選請求。兩者會一起運作。
- **混淆 GuardDuty 與 Inspector。**GuardDuty 從日誌偵測進行中的威脅。Inspector 則找出軟體弱點與暴露。
- **以為 Shield Standard 需要額外付費。**它會自動啟用，並已包含在所有客戶的服務中。Shield Advanced 才是付費等級。
- **用 Macie 找弱點。**Macie 在 S3 中找出敏感資料；Inspector 才找弱點。
- **只在一個 Region 開啟服務。**GuardDuty 與 Security Hub 是區域性服務；應在您運行工作負載的地方開啟。

## 考試重點

- 把威脅對應到正確的服務：DDoS 對應 Shield，請求篩選對應 WAF，威脅偵測對應 GuardDuty，弱點對應 Inspector。
- 知道 Shield Standard 與 Shield Advanced 的差異。
- 認識 Security Hub 是發現與安全態勢檢查的中央檢視。
- 辨識安全資訊的來源：Trusted Advisor、Knowledge Center、Security Center、文件與 Marketplace。
- 把安全群組與網路 ACL 歸類為網路層控制。

## 總結

- Shield 防護 DDoS；Standard 免費且自動，Advanced 增加回應協助與成本保護。
- WAF 以規則在 CloudFront、負載平衡器與 API Gateway 上篩選網頁請求。
- GuardDuty 從日誌偵測威脅；Inspector 找出弱點；Macie 找出敏感資料。
- Security Hub 彙整發現，並依標準檢查安全態勢。
- Trusted Advisor、AWS 文件與 Marketplace 是安全協助與產品的主要來源。
