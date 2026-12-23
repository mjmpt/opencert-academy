---
id: saa-l-1.2b
exam: saa-c03
exam_version: "exam guide revision 1.1 (2026-10-29)"
objective_ids: [saa-1.2]
lang: zh-hant
title: "邊緣應用程式保護: AWS WAF、Shield、CloudFront 與 API 授權"
summary: "選擇合適的邊緣控制，驗證分階段 AWS WAF 上線，並讓應用程式授權與呼叫方權限保持連結。"
origin: ai-draft
sources:
  - url: https://docs.aws.amazon.com/waf/latest/developerguide/web-acl-testing.html
    title: "Testing and tuning AWS WAF protections"
    checked: 2026-12-23
    expect: ["count mode", "web acl"]
  - url: https://docs.aws.amazon.com/waf/latest/developerguide/waf-rule-statement-type-rate-based.html
    title: "Using rate-based rule statements in AWS WAF"
    checked: 2026-12-23
    expect: ["evaluation window", "aggregate"]
  - url: https://docs.aws.amazon.com/cli/latest/reference/wafv2/get-web-acl.html
    title: "AWS CLI reference: wafv2 get-web-acl"
    checked: 2026-12-23
    expect: ["cloudfront", "us-east-1", "webacl"]
  - url: https://aws.amazon.com/shield/faqs/
    title: "AWS Shield frequently asked questions"
    checked: 2026-12-23
    expect: ["shield standard", "shield advanced"]
  - url: https://docs.aws.amazon.com/apigateway/latest/developerguide/http-api-jwt-authorizer.html
    title: "Control access to HTTP APIs with JWT authorizers"
    checked: 2026-12-23
    expect: ["issuer", "audience", "scope"]
  - url: https://docs.aws.amazon.com/AmazonCloudFront/latest/DeveloperGuide/restrict-access-to-load-balancer.html
    title: "Restrict access to an Application Load Balancer"
    checked: 2026-12-23
    expect: ["cloudfront", "origin"]
review:
  expert: { by: "", date: "" }
  second: { by: "", date: "" }
status: draft
---

:::brief 結帳保護變更阻擋了合法客戶
一家票務公司在下次售票前新增了 AWS WAF 規則群組。預備環境測試標記了一筆合法的結帳請求。公有 CloudFront 進入點應繼續路由有效請求，而私有訂單詳情必須只對正確的已登入客戶開放。變更工單需要分別為篩選、來源路徑與客戶授權提供證據。
:::

## 決定由哪個控制處理哪類請求

| 需求 | 服務或控制 | 驗證 |
|---|---|---|
| 檢查 HTTP 請求並套用原則 | AWS WAF 保護套件，也稱為 web ACL | 觀察到的規則、範圍、優先順序、動作與預期關聯資源 |
| 緩解分散式阻斷服務事件 | AWS Shield | 受保護端點的涵蓋範圍以及選取的任何 Advanced 保護範圍 |
| 快取可重複使用的內容並路由來源請求 | CloudFront | 行為、來源存取限制與用戶端回應 |
| 驗證使用者身分並核發應用程式權杖 | Amazon Cognito user pool 或其他相容身分提供者 | 登入、簽發者、對象與預期的權杖範圍 |
| 針對特定訂單執行呼叫方權限 | API Gateway 授權方與應用程式授權 | 受保護操作的正向與反向測試 |

AWS WAF 評估傳送至關聯受支援資源的 Web 請求。保護套件可包含 AWS Managed Rules、自訂規則與速率型規則。規則優先順序與動作會影響結果。如果團隊同時擁有 CloudFront 發佈與另一個區域端點，請確認哪個資源關聯至預期的保護套件。測試實際請求路徑。CloudFront 來源存取限制與邊緣 WAF 規則處理不同的控制。請設定來源只接受預期的連線路徑，並在上線期間加以驗證。對於 ALB 來源，請使用適合該架構的 AWS 文件化來源限制，而不要假設用戶端永遠會使用 CloudFront 位址。

AWS Shield Standard 為受支援的 AWS 服務提供自動基準保護。AWS Shield Advanced 在適當設定時滿足受涵蓋資源的額外 DDoS 保護需求。在依賴任何特定保護或回應能力之前，請確認服務條件與實際受保護資產。分散式流量事件與設定錯誤的 API 授權規則需要不同的證據與負責人。

## 分階段導入篩選

從代表結帳、登入、目錄搜尋與預期合作夥伴請求的一般有效預備流量開始。檢視 [AWS WAF 測試指南](https://docs.aws.amazon.com/waf/latest/developerguide/web-acl-testing.html)，在強制執行前先以計數（count）模式檢查新規則。了解預備行為後，納入 AWS 建議的正式環境上線審查。count 模式會顯示相符項目，但不會套用該規則的阻擋動作。另一條終止規則仍可能決定該請求。啟用阻擋動作前，請審查相符數、狀態碼、延遲與變更的精確影響。

速率型規則依設定的準則、評估視窗、請求上限與動作聚合請求。請決定聚合對該網站代表什麼。例如，許多真實客戶可能共用企業網際網路位址，因此在單一瀏覽器測試中看似可接受的僅依位址門檻，可能會影響企業客戶。依已核准樣本計算典型購買視窗的請求數，檢視是否超過擬議門檻。選擇符合部署需求的保護組合並記錄原因。

保留受控回復至上一個已核准規則集的能力，並核實回復後仍應套用的既有規則。只檢查預期狀態碼的測試可能會遺漏來源傳回的重導向或失敗。記錄回應來自邊緣控制、API 授權方或業務服務。將客戶端結果與其對應的可觀測性訊號進行比對。

## 使用文件化的 AWS CLI 檢查分階段組態

[AWS CLI get-web-acl 參考](https://docs.aws.amazon.com/cli/latest/reference/wafv2/get-web-acl.html)使用名稱、ID、範圍與區域來找出 WAF 保護套件。對於 CloudFront 範圍的套件，請在 CLI 呼叫中使用 `CLOUDFRONT` 與 `us-east-1`。對於區域關聯，請使用其區域與 `REGIONAL`。此唯讀版本假設已存在訓練保護套件，請替換示範名稱與 ID。

```bash
aws wafv2 get-web-acl --scope CLOUDFRONT --region us-east-1 \
  --name checkout-training --id 11111111-2222-4333-8444-555555555555 \
  --query 'WebACL.{Name:Name,DefaultAction:DefaultAction,Rules:Rules[].{Name:Name,Priority:Priority,Action:Action,Override:OverrideAction}}' \
  --output json
```

記錄目標規則使用的是 count 動作還是強制動作。檢查受管規則群組時，請在完整組態中同時檢查群組覆寫與個別規則動作覆寫。上述投影顯示群組層級設定。確認哪個發佈或區域資源使用所檢查的套件。如果套件正確但目標關聯指向另一個套件，則預期上線階段在受測路徑上並未生效。使用 WAF 指標與受保護服務相符的時間戳記來比較變更。

## 將客戶授權與請求篩選分開處理

對於 API Gateway HTTP API，JWT 授權方可檢查身分提供者的簽發者、對象與相關權杖宣告。在適用處為受保護路由設定必要的授權範圍。對於訂單詳情 API，即使客戶正確驗證身分，也只能擷取自己的訂單。應用程式必須強制執行這項特定資源的擁有權決定。請測試有效客戶擷取自己的合成訂單、已登入測試客戶請求不屬於自己的訂單，以及缺少必要驗證的請求。儲存測試結果時不要記錄權杖或機敏訂單資料。

明確區分結帳、目錄與受保護帳戶行為。在合適處快取具版本的公有資產，並設定私有回應以避免共用特定客戶資料。當涉及快取行為與來源請求選項時，測試預期的授權狀態是否送達應用程式。正向測試是在更新後控制下的真實合成購買與帳戶檢視。反向測試則確認範圍外的測試身分無法檢視資料。在啟用阻擋規則前與下次組態調整後，都在受控發行演練中執行這兩項測試。

:::exam-lens 選擇做出所需決策的控制
WAF 篩選 Web 請求，Shield 處理 DDoS 保護，CloudFront 負責邊緣與來源路徑。權杖授權方檢查對 API 路由的存取權限，而應用程式仍決定已驗證客戶可存取哪些記錄。
:::

## 選擇升級門檻與回復觸發條件

導入新 WAF 規則前，先擷取每條路由的允許請求數、回應狀態與 WAF 相符數。在觀察與強制階段維持相同的區域或 CloudFront 範圍。分別在繁忙時段與安靜時段審查相符項目。納入瀏覽器結帳請求與使用已核准用戶端的服務間請求。即使整體錯誤率維持穩定，訂單確認路徑上的誤報仍可能成為嚴重業務事件。

交給變更擁有者一份簡短檢查清單。確認規則名稱與優先順序，在落實機敏資料處理的前提下審查抽樣請求，記錄發行時間，並確認誰能還原已審查的 count 行為。升級後，將 WAF 計數與邊緣回應和應用程式日誌進行比對。如果有效請求開始失敗，先確認是哪一層拒絕了它。在訓練環境中重現後縮小規則範圍，並重複允許請求測試後再重新升級。
