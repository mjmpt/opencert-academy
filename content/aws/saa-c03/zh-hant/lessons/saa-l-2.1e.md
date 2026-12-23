---
id: saa-l-2.1e
exam: saa-c03
exam_version: "exam guide revision 1.1 (2026-10-29)"
objective_ids: [saa-2.1]
lang: zh-hant
title: "多層設計、快取、邊緣加速與唯讀複本"
summary: "依據延遲、新鮮度與共用錯誤回應的風險，選擇合適的邊緣、應用程式或資料庫讀取路徑。"
origin: ai-draft
sources:
  - url: https://docs.aws.amazon.com/AmazonCloudFront/latest/DeveloperGuide/understanding-the-cache-key.html
    title: "Understand the CloudFront cache key"
    checked: 2026-12-23
    expect: ["cache key", "query strings"]
  - url: https://docs.aws.amazon.com/AmazonCloudFront/latest/DeveloperGuide/using-managed-cache-policies.html
    title: "Use managed CloudFront cache policies"
    checked: 2026-12-23
    expect: ["cachingdisabled", "4135ea2d-6df8-44a3-9df3-4b5a84be39ad"]
  - url: https://docs.aws.amazon.com/AmazonCloudFront/latest/DeveloperGuide/understanding-how-origin-request-policies-and-cache-policies-work-together.html
    title: "How CloudFront origin request policies and cache policies work together"
    checked: 2026-12-23
    expect: ["origin request policy", "cache key"]
  - url: https://docs.aws.amazon.com/cli/latest/reference/cloudfront/get-cache-policy.html
    title: "AWS CLI reference: cloudfront get-cache-policy"
    checked: 2026-12-23
    expect: ["cachepolicyconfig", "minTTL"]
  - url: https://docs.aws.amazon.com/AmazonElastiCache/latest/dg/Strategies.html
    title: "Caching strategies for Memcached"
    checked: 2026-12-23
    expect: ["lazy loading", "write-through"]
  - url: https://docs.aws.amazon.com/AmazonRDS/latest/UserGuide/USER_ReadRepl.html
    title: "Working with Amazon RDS DB instance read replicas"
    checked: 2026-12-23
    expect: ["asynchronous", "read replica"]
review:
  expert: { by: "", date: "" }
  second: { by: "", date: "" }
status: draft
---

:::brief 新產品發表使商店讀取路徑過載
一家零售商透過單一應用程式層提供商品圖片、庫存估算與已登入訂單頁面。國際發表增加了延遲並佔滿資料庫連線集區。變更工單要求加速公開目錄讀取，同時在結帳時保留最新庫存並確保每個訂單頁面只限對應客戶存取。
:::

## 選擇重複請求可共用工作的位置

邊緣快取可在靠近使用者處傳回物件而不需回源。將公開且具版本的目錄圖片放在設定合適快取原則與來源的 CloudFront 行為中。應用程式快取（如 Amazon ElastiCache）可在重複後端請求間重複使用資料庫結果或昂貴運算。RDS 資料庫執行個體唯讀複本可在資料庫複本上執行查詢。這些機制從來源卸下不同類型的工作。請問清楚是要重複使用公開 HTTP 回應、運算物件還是完整查詢。

| 請求 | 讀取路徑 | 新鮮度或共用決策 |
|---|---|---|
| 路徑包含版本的目錄圖片 | 使用 S3 來源的 CloudFront | 新版本發佈前，用戶端可共用完全相同的位元組 |
| 可容忍短暫陳舊的公開商品詳情 | ElastiCache 應用程式快取 | 目錄變更後失效或等待設定 TTL 過期 |
| 掃描大量訂單的內部報表 | RDS 唯讀複本 | 為報表標註時間戳記並確認複本延遲可接受 |
| 確認庫存並建立訂單 | 主要交易資料存放區 | 使用目前庫存並以原子方式記錄保留 |
| 檢視已登入客戶的訂單 | 經驗證的應用程式請求 | 在應用程式層保留授權並使用停用快取的行為 |

獨立層級可各自擴縮容。CloudFront 快取圖片後，小型應用程式工作程序機群即可處理較少請求。內部報表可在唯讀複本上執行而不佔用寫入節點的查詢運算能力。庫存保留請求仍走交易路徑。如果最後一件商品被保留後舊值仍可能顯示可用，那麼快取讀取不適合作為銷售依據。

## 協同設計 CloudFront 快取金鑰與來源請求

CloudFront 快取原則定義哪些請求值參與快取金鑰以及允許的物件存留時間。來源請求原則可將額外值轉送至來源而不作為區分快取回應的依據。若國家查詢參數會改變目錄回應，請將其納入快取金鑰或改用分國家路徑。若行銷活動參數不改變頁面，將其排除可避免儲存大量相同複本。核對查詢字串、標頭與 Cookie 選擇與來源實際回應是否一致。

對於已登入訂單狀態，請使用停用快取的行為並設定驗證所需的來源請求轉送。只停用快取並不會自動設定轉送。檢查來源請求原則並確認應用程式確實收到所需驗證資訊。同時核實路徑比對，讓受保護路由使用預期行為。若來源傳回私有回應，確保路徑上其他共用快取不得跨使用者重複使用。正的最小 TTL 可能會讓 CloudFront 在來源要求不快取時仍進行快取。

AWS 文件記錄了受管 [CachingDisabled 原則](https://docs.aws.amazon.com/AmazonCloudFront/latest/DeveloperGuide/using-managed-cache-policies.html#managed-cache-policy-caching-disabled) 的 ID。使用唯讀 [get-cache-policy 命令](https://docs.aws.amazon.com/cli/latest/reference/cloudfront/get-cache-policy.html) 檢查該真實廠商原則。請使用具備原則讀取權限的 AWS CLI v2 憑證。

```bash
aws cloudfront get-cache-policy --id 4135ea2d-6df8-44a3-9df3-4b5a84be39ad \
  --query 'CachePolicy.CachePolicyConfig.{Name:Name,MinimumTTL:MinTTL,DefaultTTL:DefaultTTL,MaximumTTL:MaxTTL}' \
  --output json
```

此原則的三個 TTL 值皆為零。請另外檢查發佈的行為組態以確認實際原則 ID 與目標來源。在沙盒中透過同一 CloudFront 發佈重複請求具版本的目錄資產，比對邊緣快取狀態與來源請求數。請求經過不同節點時，來源日誌或指標可提供第二項觀測。用兩個合成使用者檢查訂單頁面：確認各自只收到自己的記錄，請求他人訂單時遭拒。不要在共用練習日誌中保留驗證標頭或 Cookie 值。

## 限制冷應用程式快取的成本

[ElastiCache Memcached 快取指南](https://docs.aws.amazon.com/AmazonElastiCache/latest/dg/Strategies.html) 提供了延遲載入（lazy loading）虛擬碼範例。此調整版本依市場與 ID 查詢公開商品文字。快取存留時間是可依公開目錄新鮮度要求調整的訓練值，假設應用程式已決定哪些項目可公開共用。

```text
key = "catalog:" + market + ":" + product_id
record = cache.get(key)
if record is missing:
    record = catalog_database.read_public_product(market, product_id)
    if record exists:
        cache.set(key, record, ttl_seconds=120)
return record
```

快取未命中會同時產生快取查詢與資料庫查詢開銷，並可能加上快取寫入。若商品在 TTL 內很少被請求兩次，重複使用效益有限。替換節點或發佈新金鑰版本時，冷快取會引發大量未命中。請限制並行資料庫讀取，並避免整個熱門目錄在同一瞬間過期。商品說明變更時更新或失效快取記錄，並定義短暫更新失敗的影響。加入計時器與可觀測未命中率，不要假設失效永遠不會失敗。

測試一個常見商品與一個冷門商品。先以空的訓練快取各讀一次，再重複讀取並比對資料庫查詢次數。接著在來源端修改常見商品說明，檢查快取剩餘存留時間及更新或失效後的回應。若業務接受兩分鐘目錄延遲，可評估設定 TTL 與其餘回應路徑是否符合該視窗。失效時需檢查兩個市場，因為各市場可能有獨立金鑰。

## 卸載資料庫查詢時保持新鮮度可見

RDS 資料庫執行個體唯讀複本非同步接收變更。請將其用於報表及其他可容忍延遲的讀取。剛送出訂單的客戶可能需要從寫入節點讀取以立即看到確認，即使其他讀取送往複本。請追蹤複本延遲與使用者可見記錄的年齡。對於儀表板，顯示重新整理時間戳記並定義最大允許延遲，超出時選擇延遲報表或顯示附時間戳記的上次完成結果。

成功的效能變更應同時回報延遲與正確性。記錄沙盒上線前後的來源請求數、應用程式快取命中率、資料庫寫入延遲與唯讀複本延遲。接著更新一個商品並建立合成訂單，同時觀察公開目錄、已登入訂單頁與報表，藉此解釋每層處理了哪類請求以及變更何時可見。

:::exam-lens 將新鮮度需求對應至應答層
CloudFront 為可重複使用 HTTP 回應減少回源次數。ElastiCache 避免應用程式內重複運算或查詢。RDS 唯讀複本從非同步複寫複本提供查詢。目前庫存決策請走寫入路徑，並將個人化行為與公開快取分開驗證。
:::
