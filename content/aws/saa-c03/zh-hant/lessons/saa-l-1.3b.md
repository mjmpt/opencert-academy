---
id: saa-l-1.3b
exam: saa-c03
lang: zh-hant
title: "傳輸中資料加密：TLS、ACM、金鑰輪換與機密"
summary: "使用 TLS 與 AWS Certificate Manager 保護傳輸中的資料、強制執行 HTTPS，並管理憑證續訂與機密輪換。"
---

## 情境

一家 SaaS 廠商透過 Application Load Balancer 與 CloudFront 為客戶提供 HTTPS 服務。上一季，由於開發人員手動上傳的憑證過期，導致登入頁面中斷三個小時。此外，應用程式透過未加密的連線與 RDS 資料庫通訊，且資料庫密碼自系統上線以來從未變更過。團隊希望擁有自動續訂的憑證、每個躍點（hop）的加密以及自動輪換的機密。

## 核心知識

### 傳輸中加密

傳輸中的資料會跨越使用者與邊緣之間、各層之間以及您的站台與 AWS 之間的網路。TLS（傳輸層安全性）提供機密性、完整性與伺服器驗證。請規劃四條路徑的加密：

1. **用戶端到邊緣**：CloudFront、ALB、NLB（TLS 接聽程式）或 API Gateway 上的 HTTPS。
2. **邊緣到原始伺服器**：CloudFront 到 ALB 或 S3 之間使用 HTTPS。將原始伺服器通訊協定原則設為僅限 HTTPS。
3. **各層之間**：應用程式透過 TLS 連線資料庫，應用程式透過 HTTPS 端點連線 SQS 或 S3。
4. **混合式連線**：Site-to-Site VPN (IPsec) 會加密流量。Direct Connect 是私有的，但預設不加密，因此請在其上疊加 VPN，或在支援的專屬連線上使用 MACsec。

### AWS Certificate Manager

ACM 為與 AWS 服務搭配使用的 X.509 憑證進行佈建、儲存與續訂。主要有三種類型：

| 類型 | 來源 | 續訂 | 使用位置 |
|---|---|---|---|
| 由 ACM 核發的公有憑證 | Amazon 信任的 CA | 只要 DNS 或電子郵件驗證仍然有效即自動續訂 | CloudFront、ALB、NLB、API Gateway、App Runner 與其他整合服務 |
| 匯入的憑證 | 您自己的 CA 或廠商 | 您必須手動續訂並重新匯入 | 相同服務，但續訂需手動執行 |
| 私有憑證（AWS Private CA） | 您的私有 CA 階層 | ACM 核發的私有憑證提供受管續訂 | 內部工作負載、裝置、服務網格 |

來自 ACM 的公有憑證對整合服務免費。它們無法匯出以安裝在 EC2 執行個體上，這是考試中重要的一項限制：對於執行個體內部 Web 伺服器上的憑證，請使用可匯出的選項（在提供處使用付費的可匯出公有憑證、私有憑證或匯入的憑證），或改在負載平衡器上終止 TLS。建議優先使用 Route 53 中 CNAME 記錄的 **DNS 驗證**，因為這可讓 ACM 無需人工介入即可續訂。對於 CloudFront，憑證必須在美國東部（維吉尼亞北部）區域申請。對於區域性 ALB，憑證必須位於與負載平衡器相同的區域。

### 強制執行加密

- **S3**：包含 `"Condition": {"Bool": {"aws:SecureTransport": "false"}}` 與明確 Deny 的儲存貯體原則可封鎖純 HTTP 連線。
- **CloudFront**：檢視者通訊協定原則設為「將 HTTP 重新導向至 HTTPS」或「僅限 HTTPS」。
- **ALB**：在連接埠 80 上設定重新導向至 443 的 HTTP 接聽程式，以及停用舊版 TLS 版本的安全性原則。
- **RDS**：設定要求 SSL 的參數（PostgreSQL 為 `rds.force_ssl`，MySQL 為 `require_secure_transport`），並下載該區域的 CA 套件，讓用戶端能驗證伺服器。
- **API Gateway** 與 Lambda 函式 URL 僅接受 HTTPS。

### 金鑰與憑證的輪換

對於 KMS 客戶受管金鑰，自動輪換會依排程建立新的金鑰材料（預設為每年一次，您可以選擇 90 天到 2,560 天的週期）。金鑰 ID 與 ARN 保持不變，且舊材料仍可用於解密較舊的資料。自動輪換適用於使用 KMS 產生之材料的對稱式金鑰。對於匯入的金鑰材料與非對稱式金鑰，輪換必須手動執行：您建立新金鑰並將別名指向它。AWS 受管金鑰每年自動輪換，AWS 擁有的金鑰則依 AWS 的排程輪換。

### 機密：Secrets Manager 與 Parameter Store

密碼與 API 金鑰不應存放在程式碼、AMI 或環境檔案中。**AWS Secrets Manager** 使用 KMS 加密儲存機密、以 IAM 與資源原則控制存取、跨區域複寫機密，並透過 Lambda 函式依排程輪換機密。它內建適用於 Amazon RDS、Aurora、Redshift 與 DocumentDB 的輪換範本。**Systems Manager Parameter Store** 以 String、StringList 或 SecureString（KMS）儲存組態與機密，並提供免費的標準層，但它沒有原生輪換功能。當輪換與跨區域複寫很重要時請選擇 Secrets Manager；對於較低成本的簡單組態請選擇 Parameter Store。

## 實務運作方式

SaaS 廠商的修正方案：

1. 在 ACM 中使用 DNS 驗證為 `app.example.com` 申請公有憑證。在 Route 53 中選擇「在 Route 53 中建立記錄」，使驗證記錄永久存在。
2. 將憑證附加到 ALB HTTPS 接聽程式（並在 `us-east-1` 中為 CloudFront 申請第二張憑證）。
3. 將 CloudFront 檢視者原則設為重新導向至 HTTPS，並將原始伺服器原則設為僅限 HTTPS。
4. 在 RDS 參數群組中開啟 SSL 強制執行，並更新應用程式的連線字串以驗證伺服器憑證。
5. 將資料庫密碼移入 Secrets Manager。使用 RDS 範本啟用每 30 天輪換一次，並讓應用程式在啟動時擷取機密。
6. 針對匯入的憑證，在 ACM `DaysToExpiry` 指標上新增 Amazon EventBridge 或 CloudWatch 警示。

```bash
aws acm request-certificate --domain-name app.example.com --validation-method DNS
aws secretsmanager rotate-secret --secret-id prod/app/db --rotation-lambda-arn arn:aws:lambda:eu-west-1:111122223333:function:SecretsManagerRDSRotation --rotation-rules AutomaticallyAfterDays=30
```

應用程式碼擷取目前的值，使其在每次輪換後仍能正常運作：

```python
import boto3, json
secret = boto3.client("secretsmanager").get_secret_value(SecretId="prod/app/db")
creds = json.loads(secret["SecretString"])
```

## 常見誤區

- **手動上傳憑證。** 它們會過期。請使用搭配 DNS 驗證的 ACM 公有憑證。
- **在錯誤的區域申請 CloudFront 憑證。** 它必須位於美國東部（維吉尼亞北部）。
- **試圖匯出 ACM 公有憑證用於 EC2 伺服器。** 請在負載平衡器上終止 TLS，或使用您能安裝的憑證。
- **以為 Direct Connect 是加密的。** 它是私有的，並非加密的。
- **將資料庫密碼寫死在程式中。** 這樣無法在不重新部署的情況下輪換。請使用 Secrets Manager。
- **忘記在輪換後更新用戶端。** 應用程式必須重新擷取機密，而非永久快取它。

## 考試重點

- 選擇 ACM 管理憑證，並了解 CloudFront 的區域規則。
- 在邊緣、S3 原則與資料庫連線中強制執行 HTTPS。
- 為混合式連線新增加密（在 Direct Connect 上使用 VPN）。
- 需要自動輪換時選擇 Secrets Manager，純組態儲存時選擇 Parameter Store。
- 區分自動與手動 KMS 輪換。

## 總結

- 加密每個躍點：用戶端到邊緣、邊緣到原始伺服器、各層之間以及混合式連線。
- ACM 為整合服務核發並續訂憑證。DNS 驗證可維持自動續訂。
- 使用接聽程式規則、檢視者原則、`aws:SecureTransport` 與資料庫參數強制執行 TLS。
- KMS 客戶受管金鑰可自動輪換。匯入的與非對稱式金鑰需手動輪換。
- Secrets Manager 會輪換並複寫機密。Parameter Store 較輕量且無原生輪換功能。
- 若需要加密，Direct Connect 需要額外的加密層。
