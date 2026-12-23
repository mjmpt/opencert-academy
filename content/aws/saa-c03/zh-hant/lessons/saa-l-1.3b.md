---
id: saa-l-1.3b
exam: saa-c03
exam_version: "exam guide revision 1.1 (2026-10-29)"
objective_ids: [saa-1.3]
lang: zh-hant
title: "傳輸中資料加密: TLS、ACM、金鑰輪換與機密管理"
summary: "使用 TLS 與 AWS Certificate Manager 保護傳輸中資料，強制執行 HTTPS，並管理憑證續約與機密輪換。"
origin: ai-draft
sources:
  - url: https://docs.aws.amazon.com/acm/latest/userguide/acm-overview.html
    title: "What is AWS Certificate Manager?"
    checked: 2026-12-23
    expect: ["certificate"]
  - url: https://docs.aws.amazon.com/kms/latest/developerguide/rotate-keys.html
    title: "Rotate AWS KMS keys"
    checked: 2026-12-23
    expect: ["rotat"]
  - url: https://docs.aws.amazon.com/secretsmanager/latest/userguide/intro.html
    title: "What is AWS Secrets Manager?"
    checked: 2026-12-23
    expect: ["secrets manager", "rotation"]
  - url: https://docs.aws.amazon.com/AmazonS3/latest/userguide/access-control-block-public-access.html
    title: "Blocking public access to your Amazon S3 storage"
    checked: 2026-12-23
    expect: ["block public access"]
  - url: https://docs.aws.amazon.com/cli/latest/reference/acm/describe-certificate.html
    title: "Describe an ACM certificate with AWS CLI"
    checked: 2026-12-23
    expect: ["describe-certificate", "renewaleligibility"]
  - url: https://docs.aws.amazon.com/acm/latest/userguide/managed-renewal.html
    title: "Managed certificate renewal in AWS Certificate Manager"
    checked: 2026-12-23
    expect: ["managed renewal", "imported"]
  - url: https://docs.aws.amazon.com/acm/latest/userguide/export-public-certificate.html
    title: "Export an AWS Certificate Manager public certificate"
    checked: 2026-12-23
    expect: ["public certificate", "export"]
  - url: https://docs.aws.amazon.com/AmazonCloudFront/latest/DeveloperGuide/cnames-and-https-requirements.html
    title: "TLS certificate requirements for CloudFront"
    checked: 2026-12-23
    expect: ["us-east-1", "certificate"]
review:
  expert: { by: "", date: "" }
  second: { by: "", date: "" }
status: draft
---

## 情境

一家 SaaS 廠商透過 Application Load Balancer 與 CloudFront 以 HTTPS 服務客戶。上季因開發人員手動上傳的憑證過期，導致登入頁面中斷三小時。應用程式也透過未加密連線與 RDS 資料庫通訊，而且資料庫密碼自系統上線以來從未變更。團隊希望憑證能自動續約、每一躍點都加密，以及機密能自動輪換。

## 核心知識

### 傳輸中資料加密

傳輸中資料會跨越使用者與邊緣之間、各層之間以及地端站點與 AWS 之間的網路。TLS（Transport Layer Security）提供機密性、完整性與伺服器驗證。請在四條路徑上規劃加密：

1. **用戶端到邊緣**：在 CloudFront、ALB、NLB（TLS 接聽程式）或 API Gateway 上使用 HTTPS。
2. **邊緣到來源**：CloudFront 到 ALB 或 S3 使用 HTTPS。將來源通訊協定原則設為僅 HTTPS。
3. **各層之間**：應用程式到資料庫使用 TLS，應用程式到 SQS 或 S3 透過 HTTPS 端點連線。
4. **混合連結**：Site-to-Site VPN（IPsec）會加密流量。Direct Connect 是私有的但預設不加密，因此請在其上加上 VPN，或在受支援的專用連線上使用 MACsec。

### AWS Certificate Manager

ACM 為 AWS 服務佈建、儲存並續約 X.509 憑證。憑證選項包含以下幾種。

| 類型 | 來源 | 續約方式 | 使用位置 |
|---|---|---|---|
| ACM 核發的公有憑證 | Amazon 信任的 CA | 符合條件的 DNS 驗證憑證自動續約 | CloudFront、ALB、NLB、API Gateway、App Runner 與其他整合服務 |
| 匯入的憑證 | 自有 CA 或廠商 | 自行續約並重新匯入 | 相同服務，但須手動續約 |
| 私有憑證（AWS Private CA） | 自有私有 CA 階層 | ACM 核發的私有憑證支援受管續約 | 內部工作負載、裝置、服務網格 |

ACM 公有憑證對整合服務免費。若憑證必須安裝於客戶受管基礎架構上，請在請求時選擇付費的可匯出公有憑證選項。ACM 可續約符合條件的 DNS 驗證可匯出憑證，但部署管線仍需將續約後的憑證安裝到伺服器上。匯入的憑證需要另外的續約與重新匯入流程。建議採用搭配 Route 53 CNAME 記錄的 **DNS 驗證**，讓 ACM 無需人工介入即可續約。對於 CloudFront，必須在 US East (N. Virginia) 請求憑證。對於區域 ALB，憑證必須與負載平衡器位於同一區域。

### 強制執行加密

- **S3**：使用包含 `"Condition": {"Bool": {"aws:SecureTransport": "false"}}` 與明確 Deny 的儲存貯體原則阻擋明文 HTTP。
- **CloudFront**：檢視者通訊協定原則設為 "Redirect HTTP to HTTPS" 或 "HTTPS only"。
- **ALB**：在連接埠 80 上設定重導向至 443 的 HTTP 接聽程式，並使用停用舊版 TLS 的安全原則。
- **RDS**：設定強制 SSL 的參數（PostgreSQL 為 `rds.force_ssl`，MySQL 為 `require_secure_transport`），並下載區域 CA 憑證套件讓用戶端驗證伺服器。
- **API Gateway** 與 Lambda 函式 URL 只接受 HTTPS。

### 金鑰與憑證輪換

對於 KMS 客戶受管金鑰，自動輪換會依排程建立新的金鑰材料（預設每年一次，可選擇 90 天到 2,560 天）。金鑰 ID 與 ARN 保持不變，舊材料仍保留用於解密舊資料。自動輪換適用於具有 KMS 產生材料的對稱金鑰。非對稱金鑰需透過建立新金鑰並更新呼叫方或別名進行手動輪換。帶有匯入材料且符合條件的對稱金鑰，在匯入新材料後支援隨選輪換。AWS 受管金鑰每年自動輪換，AWS 擁有的金鑰依 AWS 排程輪換。

### 機密：Secrets Manager 與 Parameter Store

密碼與 API 金鑰不應放在程式碼、AMI 或環境檔案中。**AWS Secrets Manager** 使用 KMS 加密儲存機密，以 IAM 與資源原則控制存取，支援跨區域複寫，並可使用受支援的受管輪換或 Lambda 函式依排程輪換。它為 Amazon RDS、Aurora、Redshift 與 DocumentDB 提供內建輪換範本。**Systems Manager Parameter Store** 將組態與機密存為 String、StringList 或 SecureString（KMS），提供免費標準層，但沒有原生輪換功能。重視輪換與跨區域複寫時選擇 Secrets Manager，低成本簡單組態則選擇 Parameter Store。

## 實務運作方式

針對該 SaaS 廠商的修正方式：

1. 使用 DNS 驗證在 ACM 中為 `app.example.com` 請求公有憑證。在 Route 53 選擇 "Create records in Route 53"，讓驗證記錄永久存在。
2. 將憑證附加至 ALB HTTPS 接聽程式（並在 `us-east-1` 為 CloudFront 附加第二張憑證）。
3. 將 CloudFront 檢視者原則設為重導向至 HTTPS，來源原則設為僅 HTTPS。
4. 在 RDS 參數群組啟用 SSL 強制，並更新應用程式連線字串以驗證伺服器憑證。
5. 將資料庫密碼移至 Secrets Manager。使用 RDS 範本啟用每 30 天輪換一次，並讓應用程式在憑證變更時重新整理機密。
6. 為匯入的憑證新增使用 ACM `DaysToExpiry` 指標的 CloudWatch 警示。在關閉變更視窗前指派後續負責人。

改編自 AWS CLI `describe-certificate` 範例。請替換為您訓練帳戶中的憑證 ARN，並使用對該 ARN 擁有 `acm:DescribeCertificate` 權限的唯讀角色。查詢只會傳回憑證中繼資料。

```bash
aws acm describe-certificate \
  --region us-east-1 \
  --certificate-arn arn:aws:acm:us-east-1:111122223333:certificate/11111111-2222-4333-8444-555555555555 \
  --query 'Certificate.{Domain:DomainName,Type:Type,Status:Status,Expires:NotAfter,Renewal:RenewalEligibility}' \
  --output json
```

記錄到期日期，並將該憑證 ARN 與實際附加至 CloudFront 發佈的 ARN 比對。請在來源接聽程式所在區域另外檢查該接聽程式。來自其他簽發者的公有憑證在 ACM 中仍可能顯示 `ISSUED`，但不符合 ACM 受管續約資格。憑證清冊與到期警示對這兩種情況都有幫助。

在訓練演練中，公有檢視者檢查可能通過，但服務至資料庫的探測回報無法驗證伺服器名稱。請保留既有接聽程式，並使用正確的 RDS 端點與信任套件調整資料庫用戶端。接著在對整個應用程式機群啟用強制 TLS 前，從應用程式子網路重複探測。

## 常見陷阱

- **手動上傳憑證。** 它們會過期。請使用搭配 DNS 驗證的 ACM 公有憑證。
- **在錯誤區域請求 CloudFront 憑證。** 必須位於 US East (N. Virginia)。
- **核發時忽略匯出選項。** 自管伺服器應提前選擇可匯出憑證，或使用 ACM 整合接聽程式。
- **假設 Direct Connect 已加密。** 它是私有的，但不加密。
- **將資料庫密碼寫死在程式碼中。** 不重新部署就無法輪換。請使用 Secrets Manager。
- **忘記在輪換後更新用戶端。** 應用程式必須重新擷取機密，而不能永久快取。

## 考試重點

- 選擇 ACM 管理憑證並記住 CloudFront 的區域規則。
- 在邊緣、S3 原則與資料庫連線中強制執行 HTTPS。
- 為混合連結加上加密（Direct Connect 上疊加 VPN）。
- 自動輪換選 Secrets Manager，簡單組態選 Parameter Store。
- 區分 KMS 的自動與手動輪換。

## 總結

- 加密每一躍點：用戶端到邊緣、邊緣到來源、各層之間以及混合連結。
- ACM 為整合服務核發與續約憑證，DNS 驗證讓續約維持自動化。
- 透過接聽程式規則、檢視者原則、`aws:SecureTransport` 與資料庫參數強制執行 TLS。
- KMS 客戶受管金鑰可自動輪換。非對稱金鑰需要手動替換。符合條件的匯入對稱材料支援隨選輪換。
- Secrets Manager 會輪換與複寫機密，Parameter Store 較輕量且無原生輪換。
- 若需要加密，Direct Connect 需要額外加密層。
