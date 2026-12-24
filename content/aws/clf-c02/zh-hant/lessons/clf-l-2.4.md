---
id: clf-l-2.4
exam: clf-c02
exam_version: "exam guide revision 1.3 (2026-10-29), latest on the revisions page"
objective_ids: [clf-2.4]
lang: zh-hant
title: "安全服務：Shield、WAF、GuardDuty、Inspector、Security Hub 與求助資源"
summary: "了解哪項 AWS 服務負責阻擋攻擊、哪項偵測威脅、哪項尋找漏洞或敏感資料、網路控制如何搭配，以及安全建議與產品位於何處。"
origin: ai-draft
sources:
  - url: https://docs.aws.amazon.com/waf/latest/developerguide/shield-chapter.html
    title: "AWS Shield (AWS documentation)"
    checked: 2026-11-24
    expect: ["DDoS"]
  - url: https://docs.aws.amazon.com/waf/latest/developerguide/waf-chapter.html
    title: "AWS WAF (AWS documentation)"
    checked: 2026-11-24
    expect: ["web application firewall"]
  - url: https://docs.aws.amazon.com/guardduty/latest/ug/what-is-guardduty.html
    title: "What is Amazon GuardDuty? (AWS documentation)"
    checked: 2026-11-24
    expect: ["threat detection"]
  - url: https://docs.aws.amazon.com/inspector/latest/user/what-is-inspector.html
    title: "What is Amazon Inspector? (AWS documentation)"
    checked: 2026-11-24
    expect: ["vulnerability", "Amazon EC2 instances", "container images in Amazon ECR", "Lambda functions"]
  - url: https://docs.aws.amazon.com/securityhub/latest/userguide/what-is-securityhub.html
    title: "What is AWS Security Hub? (AWS documentation)"
    checked: 2026-11-24
    expect: ["security posture"]
  - url: https://docs.aws.amazon.com/awssupport/latest/user/trusted-advisor.html
    title: "AWS Trusted Advisor (AWS Support User Guide)"
    checked: 2026-11-24
    expect: ["close security gaps"]
  - url: https://docs.aws.amazon.com/securityhub/latest/userguide/what-are-securityhub-services.html
    title: "What are Security Hub and Security Hub CSPM?"
    checked: 2026-12-24
    expect: ["Security Hub CSPM", "Security Hub", "GuardDuty", "Inspector"]
  - url: https://docs.aws.amazon.com/macie/latest/user/what-is-macie.html
    title: "What is Amazon Macie?"
    checked: 2026-12-24
    expect: ["sensitive data", "Amazon S3"]
  - url: https://docs.aws.amazon.com/aws-certification/latest/cloud-practitioner-02/clf-02-revisions.html
    title: "CLF-C02 exam guide revisions"
    checked: 2026-12-24
    expect: ["1.3", "October 29, 2026"]
review:
  expert: { by: "", date: "" }
  second: { by: "", date: "" }
status: draft
---
:::brief 連續三日資安事件的應變計畫
一家線上售票平台連續三天遭遇衝擊：星期二在演唱會開賣期間遭到大量 DDoS 流量攻擊，星期三日誌顯示外洩的憑證正從惡意 IP 位址發出呼叫，星期四又在兩台 EC2 網頁伺服器上發現尚未修補的程式庫 CVE 漏洞。將每一種威脅精準對應至專屬的 **AWS 防護、偵測、掃描與彙整服務**，才能讓維運團隊建構一致的防禦體系。
:::

## AWS 安全服務如何從邊緣防護分層至集中可視性

```oca-walkthrough
{
  "id": "clf-l-2-4-security-pipeline",
  "mode": "flow",
  "platform": "AWS Layered Security Architecture",
  "title": "將 DDoS、網頁攻擊、作用中威脅與 CVE 對應至正確的 AWS 安全服務",
  "caption": "Shield 吸收 DDoS 洪水攻擊，WAF 過濾惡意 HTTP 流量，GuardDuty 從日誌偵測作用中威脅，Inspector 掃描軟體漏洞，Security Hub 則彙整所有安全發現。",
  "trademark": "Original OpenCert Academy architectural diagram based on AWS documentation. Amazon Web Services and AWS are trademarks of Amazon.com, Inc. or its affiliates. OpenCert Academy is not affiliated with or endorsed by Amazon Web Services.",
  "nodes": [
    { "id": "sh", "role": "DDoS 防護", "label": "AWS Shield" },
    { "id": "waf", "role": "L7 HTTP 過濾", "label": "AWS WAF" },
    { "id": "gd", "role": "威脅偵測", "label": "Amazon GuardDuty" },
    { "id": "insp", "role": "CVE 掃描", "label": "Amazon Inspector" },
    { "id": "hub", "role": "單一檢視介面", "label": "AWS Security Hub" }
  ],
  "edges": [
    { "from": "sh", "to": "waf", "label": "乾淨的 L3/L4 流量" },
    { "from": "waf", "to": "gd", "label": "執行時期日誌" },
    { "from": "gd", "to": "hub", "label": "威脅發現" },
    { "from": "insp", "to": "hub", "label": "CVE 發現" }
  ],
  "steps": [
    {
      "label": "1. 在邊緣吸收大量 DDoS 攻擊（AWS Shield）",
      "note": "Shield Standard 會為所有 AWS 帳戶自動免費啟用（於 CloudFront/Route 53 提供 L3/L4 防護）。付費的 Shield Advanced 額外提供強化緩解、Shield Response Team (SRT) 支援與 DDoS 擴展費用保護。",
      "activeNodes": ["sh"],
      "states": { "sh": "已緩解 DDoS" },
      "badge": "Shield 阻擋洪水流量；WAF 檢查 HTTP 內容"
    },
    {
      "label": "2. 過濾惡意 HTTP 請求與機器人（AWS WAF）",
      "note": "附加在 CloudFront、Application Load Balancers 或 API Gateway 上，AWS WAF 可阻擋 SQL injection、XSS、惡意機器人、地理封鎖流量以及高頻率爬蟲 IP。",
      "activeNodes": ["sh", "waf"],
      "activeEdge": "sh->waf",
      "states": { "waf": "SQLi / 速率規則" },
      "badge": "使用 AWS Firewall Manager 跨 Organizations 強制套用 WAF/Shield 規則"
    },
    {
      "label": "3. 從日誌偵測作用中入侵行為（Amazon GuardDuty）",
      "note": "GuardDuty 透過威脅情報與機器學習分析 CloudTrail、VPC Flow Logs 與 DNS 日誌，完全不需安裝代理程式即可標記遭竊金鑰、挖礦行為或惡意 IP。",
      "activeNodes": ["gd"],
      "states": { "gd": "已標記遭竊金鑰" },
      "badge": "區域型服務：請在每個作用中的 Region 啟用 GuardDuty"
    },
    {
      "label": "4. 掃描 EC2、ECR 映像與 Lambda 的 CVE（Amazon Inspector）",
      "note": "Inspector 持續掃描 EC2 執行個體、ECR 容器映像與 Lambda 函式以尋找已知軟體漏洞與非預期網路暴露，並在每次新 CVE 公布時重新掃描。",
      "activeNodes": ["insp"],
      "states": { "insp": "過期程式庫 CVE" },
      "badge": "需要探索 S3 中的敏感 PII 資料？請搭配 Amazon Macie"
    },
    {
      "label": "5. 彙整所有發現與安全態勢分數（AWS Security Hub）",
      "note": "Security Hub 將 GuardDuty、Inspector、Macie 與合作夥伴工具的發現收集至單一跨帳戶儀表板並比對安全標準（Amazon Detective 則用於調查根本原因）。",
      "activeNodes": ["gd", "insp", "hub"],
      "activeEdge": "insp->hub",
      "states": { "hub": "統一態勢檢視" },
      "badge": "將分散的警報轉化為排定優先順序的行動佇列"
    }
  ]
}
```

## AWS 安全與指引服務快速參考矩陣

| 安全需求 | 對應 AWS 服務 | 考試區辨關鍵字 |
|---|---|---|
| **DDoS 防護** | **AWS Shield**（**Standard** = 免費自動啟用；**Advanced** = 付費 + SRT + 費用保護） | DDoS flood、L3/L4、Shield Response Team |
| **網頁請求過濾** | **AWS WAF**（位於 CloudFront、ALB、API Gateway） | SQL injection、XSS、速率型 IP 封鎖、機器人控制 |
| **多帳戶防火牆規則** | **AWS Firewall Manager** | 跨 AWS Organizations 集中管理 WAF、Shield Advanced、Security Groups |
| **作用中威脅偵測** | **Amazon GuardDuty** | 利用 ML 與威脅情報分析 CloudTrail、VPC Flow Logs、DNS 日誌 |
| **軟體漏洞掃描** | **Amazon Inspector** | 針對 **EC2、ECR、Lambda** 自動執行 CVE 與網路暴露掃描 |
| **S3 敏感資料探索** | **Amazon Macie** | 在 **Amazon S3** 中探索 PII、信用卡號與暴露的儲存貯體 |
| **根本原因調查** | **Amazon Detective** | 透過視覺化活動圖表調查安全發現發生之*原因* |
| **集中發現與態勢** | **AWS Security Hub** | 彙整 GuardDuty、Inspector、Macie 發現並比對安全標準 |
| **執行個體與子網路防火牆** | **Security Groups**（具狀態，僅允許規則）與 **Network ACLs**（無狀態，允許與拒絕規則） | VPC 網路控制 |
| **組態指引與第三方工具** | **AWS Trusted Advisor**（安全檢查）、**AWS Marketplace**（第三方防火牆）、**AWS Knowledge Center / Security Center / Docs** | 關閉開放連接埠、補上根使用者 MFA；採購合作夥伴安全設備 |

在您作用中的 Region 快速啟用 GuardDuty：

```bash
aws guardduty create-detector --enable --region eu-west-1
```

:::predict 檢查前先預測：某位工程師想要（1）自動找出 EC2 與 ECR 容器映像上含有已知 CVE 的過期軟體程式庫，以及（2）自動偵測 Amazon S3 中包含客戶身分敏感編號的暴露儲存貯體。哪兩項不同的 AWS 服務能解決這兩個需求？
**1. Amazon Inspector** 負責掃描 EC2、ECR 與 Lambda 的軟體漏洞（CVE）與非預期網路暴露。**2. Amazon Macie** 負責探索 **Amazon S3** 中的敏感資料（PII）以及設定不當的公開或未加密儲存貯體。
:::

:::warning 常見的 AWS 安全服務混淆
- **針對大量 DDoS 流量誤選 WAF 而非 Shield**：**Shield** 負責緩解 DDoS 洪水攻擊；**WAF** 負責過濾 HTTP/HTTPS 請求內容（SQLi、XSS、速率限制）。
- **將 GuardDuty 與 Inspector 混淆**：**GuardDuty** 從日誌中偵測*作用中威脅*（惡意 IP、遭竊金鑰）；**Inspector** 掃描*軟體漏洞（CVE）*。
- **誤以為 Shield Standard 需要付費訂閱**：Shield Standard 對所有 AWS 帳戶都是**免費且自動啟用**的；**Shield Advanced** 才是付費方案。
:::

:::exam-lens CLF-C02 Domain 2 (clf-2.4) 檢查重點
- 快速配對威脅：DDoS -> **Shield**（Standard 免費 vs Advanced 付費與 SRT）；SQLi/XSS/速率限制 -> **WAF**；日誌作用中威脅偵測 -> **GuardDuty**；EC2/ECR/Lambda CVE -> **Inspector**；S3 敏感資料 -> **Macie**；根本原因圖表 -> **Detective**；集中儀表板 -> **Security Hub**。
- 請記住 **Trusted Advisor** 會建議如何填補安全缺口（開放連接埠、缺少根使用者 MFA），而 **AWS Marketplace** 提供第三方合作夥伴安全設備。
:::

## 依據證據要回答的問題進行事件分流

面對星期二的高流量異常，首先要把可用性防護與網頁請求規則分開考量。AWS Shield Standard 提供自動化的 DDoS 防護；AWS WAF 則是可設定的 Web ACL，能比對 HTTP 與 HTTPS 請求特徵並套用允許、封鎖、計數或速率型規則。WAF 規則無法取代網路層與傳輸層的 DDoS 緩解。若需求涉及付費的 Shield Advanced 功能或應變團隊，應確認現行合約與資源資格，而非假設它已包含在 Standard 內。維運人員需要的證據是受保護的資源、目前的服務涵蓋範圍以及對應的儀表板或事件紀錄，而不是刻意對正式環境發出洪水測試。

星期三的外洩憑證警報屬於偵測與應變工單。Amazon GuardDuty 分析安全訊號並產生可疑活動的發現；它不會自行修補使用該憑證的應用程式，也不會自動證明是哪位員工持有該金鑰。請保留發現 ID、帳戶、Region、受影響主體或資源、首次出現時間與嚴重性，再透過核准的應變程序確認主體並控管存取權限。切勿把憑證貼進工單或重現可疑活動。如果問題改成某個套件是否有已知軟體漏洞，Amazon Inspector 才是更合適的掃描工具。

星期四的過期程式庫報告同樣對應到 Inspector。Inspector 會持續探索受支援的 EC2 執行個體、ECR 容器映像與 Lambda 函式，並回報漏洞或非預期網路暴露發現。團隊必須確認受影響資產是否在範圍內、找出已安裝套件與負責修補的對象，並在核准修補後確認發現狀態。Inspector 並不是以日誌為基礎的威脅偵測器，「無發現」也不代表每個套件、不支援的資產或應用程式相依性都已完成評估。

關於 S3 中客戶識別碼的隱私問題，對應到 Amazon Macie。Macie 協助探索 S3 中的敏感資料，並評估儲存貯體的安全與存取態勢。每一項發現都需要經過授權的資料擁有者評估該物件、預期用途與存取路徑。敏感資料分類並不等同於漏洞掃描或封鎖規則。請勿將真實客戶資料複製到訓練練習中，而應使用包含儲存貯體名稱、Region、探索時間與負責人的虛構發現紀錄。

在最新的 AWS 文件中，AWS Security Hub 與 AWS Security Hub CSPM 扮演相關但有所區隔的角色。Security Hub 為團隊提供統一體驗，以排定發現的優先順序並進行應變；Security Hub CSPM 則依據安全標準與最佳實務評估安全態勢。GuardDuty 與 Inspector 的發現可以匯入更廣泛的 Security Hub 體驗中。基礎級考試可能會沿用熟悉的 AWS Security Hub 來指稱集中式發現檢視，但實務維運工單應標明實際產生該發現的具體主控台服務或功能。切勿將集中發現檢視誤認為偵測威脅、掃描軟體或檢查組態的原始工具。

一份簡潔的分流紀錄應清楚說明：發生了什麼事、哪項服務提供第一手證據、該證據能證明什麼，以及它不能證明什麼。面對 DDoS 症狀時，先記錄資源與可用性，再決定檢視 Shield 或 WAF 證據。面對 IAM 異常時，保留 GuardDuty 發現脈絡與 CloudTrail 活動。面對 CVE 時，檢查 Inspector 的資產與套件證據。面對敏感 S3 資料時，將 Macie 發現派送給資料擁有者。Security Hub 可以協助跨這些紀錄排列優先順序；Trusted Advisor 提供帳戶建議，AWS Marketplace 則列出合作夥伴產品。它們都無法取代對原始發現的調查。

本課程聚焦於防禦與服務選擇。對警報的正確回應是保留經授權的證據、遵循事件應變計畫，並請服務負責人核准控管措施。課堂範例不應包含攻擊流量、漏洞利用程式碼、憑證竊取步驟或探測真實端點的指示。一筆具名發現、一段無害的日誌節錄，以及修正前後的狀態對照，就足以學會如何選擇服務並評估權責歸屬。
