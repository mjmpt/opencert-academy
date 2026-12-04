---
id: saa-l-1.2b
exam: saa-c03
lang: zh-hant
title: "在邊緣保護應用程式：WAF、Shield、CloudFront、Cognito 與 API 安全"
summary: "使用 AWS WAF、AWS Shield、CloudFront、Amazon Cognito 與 API Gateway 授權器，防禦公有應用程式免受 DDoS 與 Web 攻擊並控制使用者存取。"
---

## 情境

一家線上售票業者開放一場熱門演唱會的售票。在上次開賣期間，機器人猛烈攻擊登入頁面、搜尋端點遭到 SQL 插入（SQL injection）攻擊，且一場流量型攻擊短暫拖慢了網站速度。此外，行動應用程式將使用者密碼儲存在自己的資料庫中，安全團隊希望停止這種做法。您受託保護應用程式邊緣，並將使用者登入遷移至受管服務。

## 核心知識

### AWS 外部的威脅來源

考試指南列出了 DDoS 與 SQL 插入等威脅。它們對應到 OSI 模型的不同層級，而 AWS 為每一層都提供了對應的服務。

| 威脅 | 層級 | 常見防禦 |
|---|---|---|
| SYN 洪水攻擊、UDP 反射、流量型 DDoS | 第 3 層與第 4 層 | AWS Shield、CloudFront、Route 53、Global Accelerator |
| HTTP 洪水攻擊、機器人流量 | 第 7 層 | AWS WAF 速率型規則、Bot Control、CloudFront |
| SQL 插入、跨網站指令碼（XSS） | 第 7 層 | AWS WAF 受管規則群組 |
| 憑證填充（Credential stuffing）、帳戶接管 | 第 7 層 | WAF 帳戶接管防護、Cognito、MFA |
| 暴露的原始伺服器 | 網路層 | 限制原始伺服器僅接收來自 CloudFront 的流量、安全群組、私有子網路 |

### AWS Shield

**Shield Standard** 會為所有 AWS 客戶自動啟用且不另收費，可防禦常見的網路層與傳輸層（第 3 層與第 4 層）攻擊。**Shield Advanced** 是付費訂閱服務，為特定資源（CloudFront 分發、Route 53 託管區域、Global Accelerator 加速器、Elastic Load Balancers、彈性 IP 位址）增加防護、偵測與緩解更大型攻擊、提供 Shield 回應團隊（Shield Response Team）支援、針對攻擊導致的擴展費用提供成本保護，以及近乎即時的攻擊可視性。在考試中，當題目描述「內含基本防護」時，預設答案是 Shield Standard；當題目提到回應團隊、成本保護或進階攻擊診斷時，答案則是 Shield Advanced。

### AWS WAF

AWS WAF 是一種 Web 應用程式防火牆，用於檢查 HTTP 與 HTTPS 請求。您將 **web ACL** 附加到受支援的資源：CloudFront 分發、Application Load Balancer、API Gateway REST API、AppSync API、Cognito 使用者集區或 App Runner 服務。web ACL 包含規則與規則群組，每項規則都有對應動作：Allow、Block、Count 或 CAPTCHA/Challenge。規則類型包括：

- **受管規則群組（Managed rule groups）**：由 AWS 提供（核心規則集、SQL 資料庫、已知不良輸入、IP 信譽）或來自 Marketplace 賣家。它們是涵蓋 SQL 插入與跨網站指令碼的快速方式。
- **速率型規則（Rate-based rules）**：計算特定時間視窗內來自單一 IP（或其他彙總索引鍵）的請求數，並在超過限制時予以封鎖。它們可阻擋簡單的 HTTP 洪水攻擊與暴力破解。
- **自訂規則（Custom rules）**：比對 IP 集、地理位置、標頭、內文、查詢字串與規則運算式。

WAF 針對 ALB、API Gateway 等屬於區域性（regional）資源，而在保護 CloudFront 時則屬於全球性（global）資源。請先以 Count 模式啟動新規則，觀察日誌後再切換為 Block。

### 作為安全層的 CloudFront

透過 Amazon CloudFront 提供流量服務可隱藏原始伺服器（origin）並在邊緣吸收流量型攻擊。在檢視者與 CloudFront 之間，以及 CloudFront 與原始伺服器之間都應使用 HTTPS。對於 S3 原始伺服器，請使用**原始存取控制（origin access control, OAC）**，使儲存貯體僅接受來自該分發的請求，讓儲存貯體本身保持私有。對於 ALB 等自訂原始伺服器，請新增一個由原始伺服器驗證的秘密標頭，或將 ALB 安全群組限制為 CloudFront 受管字首清單（managed prefix list）。已簽章的 URL 與已簽章的 Cookie 可限制對付費或私有內容的存取。地理位置限制可封鎖或允許特定國家/地區。

### Amazon Cognito

Cognito 管理您應用程式客戶的登入。它包含兩個部分：

- **使用者集區（User pools）**是使用者目錄。它們處理註冊、登入、密碼原則、MFA、帳戶復原、社交以及 SAML 或 OIDC 聯合身分，並核發 JSON Web Tokens（ID、存取與重新整理權杖）。
- **身分集區（Identity pools）**將來自使用者集區、社交提供者或其他身分識別提供者的權杖交換為暫時性 AWS 憑證，讓行動應用程式能以受限權限直接呼叫 S3 或 DynamoDB。身分集區也支援具備受限角色的未驗證訪客。

API Gateway REST API 可以使用 **Cognito 授權器（Cognito authorizer）**，無需撰寫程式碼即可驗證使用者集區權杖。**Lambda 授權器（Lambda authorizer）**則為來自其他系統的權杖執行自訂邏輯。IAM 授權（SigV4）適合服務對服務的呼叫。API 金鑰與使用計畫用於計量與節流，並非驗證機制。

### 應用程式的其他防護

使用 **AWS Firewall Manager** 跨組織中的帳戶部署 WAF、Shield Advanced 與安全群組原則。**AWS Network Firewall** 在 VPC 內部新增具狀態檢查與網域篩選。**ACM** 提供 TLS 憑證。**Amazon Route 53** 能抵禦 DNS 層攻擊，並支援受保護端點的別名記錄（alias records）。

## 實務運作方式

強化售票網站的步驟：

1. 在 ALB 前方放置 CloudFront 分發。將 DNS（別名記錄）指向該分發。
2. 使 ALB 僅可從 CloudFront 存取：在其安全群組中允許 CloudFront 受管字首清單，並新增自訂標頭檢查。
3. 建立附加至該分發的全球 web ACL，包含 AWS 受管核心規則集、SQL 資料庫規則群組與 IP 信譽清單。
4. 新增速率型規則，限制每個 IP 在五分鐘內對 `/login` 路徑最多發送 500 個請求。先使用 Count 模式並檢視範例請求。
5. 啟用 WAF 日誌記錄至 Amazon Data Firehose 或 S3，並檢視遭封鎖的請求。
6. 將登入遷移至已啟用 MFA 的 Cognito 使用者集區。為 API Gateway 路由新增 Cognito 授權器。
7. 若業務需要回應團隊與成本保護，請為關鍵資源訂閱 Shield Advanced。

WAFv2 JSON 中的速率型規則片段：

```json
{
  "Name": "LoginRateLimit",
  "Priority": 1,
  "Action": { "Block": {} },
  "Statement": {
    "RateBasedStatement": {
      "Limit": 500,
      "AggregateKeyType": "IP",
      "ScopeDownStatement": {
        "ByteMatchStatement": {
          "SearchString": "/login",
          "FieldToMatch": { "UriPath": {} },
          "TextTransformations": [{ "Priority": 0, "Type": "NONE" }],
          "PositionalConstraint": "STARTS_WITH"
        }
      }
    }
  },
  "VisibilityConfig": { "SampledRequestsEnabled": true, "CloudWatchMetricsEnabled": true, "MetricName": "LoginRateLimit" }
}
```

## 常見誤區

- **期待安全群組能阻擋 SQL 插入。** 安全群組運作於第 3 層與第 4 層。請使用 WAF 檢查應用程式承載（payload）。
- **讓原始伺服器保持公開。** 如果攻擊者找到 ALB 或儲存貯體位址，他們就能繞過 CloudFront 與 WAF。請鎖定原始伺服器。
- **未經測試就進行封鎖。** 處於 Block 模式的新規則可能會阻斷合法使用者。請先以 Count 模式執行。
- **混淆使用者集區與身分集區。** 使用者集區負責驗證身分。身分集區透過 AWS 憑證授權存取。
- **將 API 金鑰視為安全機制。** 它們用於識別用戶端以進行節流。請使用授權器進行存取控制。
- **忽略 web ACL 的區域規則。** CloudFront 的 web ACL 必須建立在全球範圍（global scope），而 ALB 的 ACL 則必須建立在與 ALB 相同的區域中。

## 考試重點

- 將威脅（DDoS、插入攻擊、機器人）與 Shield、WAF、CloudFront 或速率限制對應起來。
- 區分 Shield Standard 與 Shield Advanced。
- 選擇 Cognito 使用者集區處理登入，選擇身分集區取得暫時性 AWS 憑證。
- 為使用者、自訂權杖與服務選擇正確的 API 授權方法。
- 使用 OAC 或字首清單保護原始伺服器，使邊緣防護無法被繞過。

## 總結

- Shield Standard 自動啟用。Shield Advanced 新增回應團隊、成本保護與更豐富的偵測功能。
- WAF 在 web ACL 上透過受管規則、速率型規則與自訂規則過濾第 7 層流量。
- CloudFront 吸收流量並隱藏原始伺服器，而 OAC 可保持 S3 私有。
- Cognito 使用者集區處理客戶登入。身分集區提供暫時性 AWS 憑證。
- API Gateway 提供 Cognito、Lambda 與 IAM 授權器。
- Firewall Manager 跨組織套用防護措施。
