---
id: az700-l-delivery-3
exam: az-700
exam_version: Skills measured as of July 27, 2026
objective_ids:
- az700-delivery-3
lang: zh-hant
title: 設定 Front Door 路由、來源、TLS、快取與規則
summary: 從端點和網域建立 Front Door 要求路徑，經過路由和來源群組，再套用 TLS、快取、加速和 URL 規則。
origin: ai-draft
sources:
- url: https://learn.microsoft.com/en-us/azure/frontdoor/front-door-overview
  title: Azure Front Door overview (Microsoft Learn)
  checked: '2026-12-13'
  expect:
  - Azure Front Door is an advanced content delivery network
  - Azure Front Door provides efficient content delivery through global
  - Terminate SSL offload at the edge and use integrated certificate management
- url: https://learn.microsoft.com/en-us/azure/frontdoor/how-to-configure-endpoints
  title: Configure an Azure Front Door route (Microsoft Learn)
  checked: '2026-12-13'
  expect:
  - Configure all URL path patterns that this route accepts
  - Azure Front Door determines the traffic based on exact match first
  - Specify whether HTTPS is enforced for the incoming HTTP requests
- url: https://learn.microsoft.com/en-us/azure/frontdoor/how-to-configure-origin
  title: How to configure an origin for Azure Front Door (Microsoft Learn)
  checked: '2026-12-13'
  expect:
  - Before you can create an Azure Front Door origin
  - With this value you can set primary, secondary, and backup origins
  - Assign weights to your origins to determine how traffic gets distributed
- url: https://learn.microsoft.com/en-us/azure/frontdoor/standard-premium/how-to-configure-https-custom-domain
  title: Configure HTTPS on a custom domain (Microsoft Learn)
  checked: '2026-12-17'
  expect:
  - an Azure Front Door-managed certificate
  - customer-managed certificate (BYOC)
- url: https://learn.microsoft.com/en-us/azure/frontdoor/front-door-caching
  title: Caching with Azure Front Door (Microsoft Learn)
  checked: '2026-12-13'
  expect:
  - When caching is configured on your route, the edge site
  - Static assets such as images, CSS, and JavaScript files
  - Only requests that use the GET request method are cacheable
review:
  expert:
    by: ''
    date: ''
  second:
    by: ''
    date: ''
status: draft
---

:::brief 情境
一家區域媒體公司正將客戶入口網站移至 Azure Front Door 之後。變更工單要求使用一個全球主機名稱、位於不同區域的兩個 Web 來源、為客戶提供 HTTPS，並將舊主機名稱重新導向。發行經理也希望靜態資產能在靠近使用者的位置快取，同時讓 API 呼叫繼續送達應用程式。你必須從端點到路由，再到來源群組，建立要求路徑，接著設定 TLS 和規則，並避免混淆邊緣行為與應用程式行為。
:::

## 必須了解的內容

### Front Door 在要求路徑中的位置

Azure Front Door 是 HTTP 層級的全球應用程式傳遞服務。用戶端會解析 Front Door 端點，並連線至某個邊緣據點。Front Door 會根據已設定的網域、路由、規則和來源組態評估要求；若要求不是由快取提供，就會將要求轉送至來源。使用者看到的是公開主機名稱。後端收到的則是經由 Front Door 服務轉送的要求。這與區域第 4 層負載平衡器不同，後者分配 TCP 或 UDP 流量，不會評估 URL 路徑或 HTTP 主機名稱。

請將組態視為一條鏈。端點提供部署可從全球連線的名稱。自訂網域讓服務可以使用組織控制的主機名稱回應。路由會將一或多個網域和路徑模式繫結至來源群組，並定義通訊協定、轉送和快取行為。規則集可在路由行為之前或期間變更選定的要求。來源是實際的後端位址。來源群組會集合多個來源，並控制依據健康狀態進行的選取。鏈結中少了任何一環，都可能導致健康的後端無法透過預期的主機名稱連線。

Front Door 不是應用程式伺服器。它不會修復應用程式回應，不會憑空讓私人後端公開，也不會讓具狀態的服務變成無狀態。應用程式仍負責驗證、授權、工作階段設計和正確的回應碼。Front Door 可改善入口、全球分發、加速和邊緣原則。在繪製架構和偵錯失敗要求時，請清楚區分這些職責。

### 根據所需功能選擇層級

學習指南要求你根據需求選擇層級。請比較所需功能，而不是依照習慣選擇。Standard 適用於常見的內容傳遞和應用程式加速需求。Premium 增加安全性和私人連線功能，包括在支援的情況下透過 Private Link 存取來源。若來源不得接受直接的公開輸入流量，且要求路徑必須使用受管理的私人連線，Premium 層級便很重要。承諾特定私人來源組合可用之前，請確認來源類型和區域支援狀況。

層級選擇影響的不只是價格，也決定哪些功能可供設定，以及可強制執行哪些安全邊界。公開來源可以使用支援的來源保護控制，限制其只接受 Front Door 流量，但這不等同於私人端點。Private Link 可為支援的來源提供私人網路路徑。如果原則要求服務不得暴露於任何公開網路，請明確記錄此要求，並選擇受支援的 Premium 設計。如果來源已位於內部負載平衡器或支援的平台服務之後，請先確認具體的來源整合方式，再建立路由。

### 來源與來源群組

來源是 Front Door 要連線的目的地。視支援的來源類型而定，它可能是應用程式服務、儲存體端點或其他後端的主機名稱或位址。來源主機名稱、憑證名稱、HTTP 主機標頭和後端接聽程式名稱彼此相關，但用途各異。使用 HTTPS 時，來源提供的憑證必須對 Front Door 用來驗證後端連線的名稱有效。傳送至應用程式的主機標頭也必須符合應用程式的要求路由方式。即使 DNS 和網路都可連線，名稱不符仍可能造成 TLS 失敗、顯示預設網站或發生應用程式錯誤。

來源群組是一組邏輯後端。它可以設定健康探查和負載平衡設定。健康檢查有助於 Front Door 避免將新要求送至不健康的來源，但無法證明每筆客戶交易都正常。探查 `/health` 可能成功，但依賴資料庫的結帳路由仍可能失敗。請選擇能反映實際就緒狀態的輕量路徑，同時避免單一暫時性相依項目故障就導致所有來源退出。請審慎設定探查通訊協定、路徑、間隔和預期回應，並在受控測試期間觀察後端記錄。

優先順序和權重解決不同的流量分配問題。優先順序表示容錯移轉次序。權重則影響相同優先順序下符合資格來源之間的流量分配。如果兩個來源預期要共同承擔一般負載，請為它們設定預期的優先順序和相對權重。如果其中一個來源是待命來源，請使用支援的優先順序組態降低其優先程度。來源是否符合資格仍取決於健康狀態。不要指望權重能讓不健康的主要來源收到流量。

### 路由比對要求

路由會將網域與路徑模式及來源群組關聯起來。要求必須符合已設定的網域和路徑行為，才能依預期轉送。`/images/*` 路由可將圖片要求導向儲存體來源群組，而 `/api/*` 可指定應用程式群組。應檢查路由順序和重疊模式，因為廣泛比對可能攔截原本預期採用更特定行為的要求。請測試具代表性的 URL，包括根路徑、巢狀路徑、查詢字串和未知路徑。

路由也會控制通訊協定處理方式。請決定 HTTP 要求要重新導向至 HTTPS 還是予以接受，並決定與來源之間使用的轉送通訊協定。邊緣 HTTPS 終止表示用戶端到 Front Door 的連線已加密。端對端 TLS 還會加密 Front Door 到來源的連線。若涉及客戶憑證或敏感資料，請啟用兩段連線的 HTTPS。在邊緣終止 TLS，不代表後端連線會自動加密。

自訂網域需要網域控制權證明和 DNS 組態。公開 DNS 記錄會使用支援的記錄設定，將自訂名稱指向 Front Door 端點。網域必須與相關端點和路由建立關聯。憑證佈建和網域驗證各有其狀態。DNS 變更可能需要一段時間才會透過快取傳播，因此請檢查權威記錄和 Front Door 網域狀態，不要反覆修改無關的路由設定。

### 規則、快取與加速

規則集會根據條件處理要求或回應轉換。常見用途包括重新導向、URL 重寫、標頭變更，以及選擇性變更路由行為。重新導向會要求用戶端對另一個 URL 發出新要求。重寫會變更用於來源路由的 URL，同時讓用戶端看到的 URL 維持不變。請根據瀏覽器是否應顯示並要求新的位址來選擇。重新導向可能影響書籤和用戶端快取。當後端路徑不同於公開路徑時，重寫便很有用。

若回應可安全地供後續要求重複使用，就適合快取。靜態圖片、版本化指令碼和公開下載項目都是常見候選內容。個人化帳戶回應和快速變動的交易資料，通常不應在缺乏妥善設計的快取索引鍵和回應原則時快取。快取行為會與來源回應標頭及路由設定互相影響。測試時，快取命中可能掩蓋來源部署或組態問題。驗證變更後的回應時，請使用唯一的測試物件或受控清除快取；切勿假設成功的邊緣回應就表示已從來源擷取最新內容。

流量加速會透過全球邊緣網路，減少使用者與應用程式之間的距離或網路成本。加速不會縮短應用程式本身的處理時間，也無法修復緩慢的資料庫查詢。請測量完整路徑，包括用戶端 DNS、邊緣回應、來源處理時間和應用程式相依項目。不要宣稱加速保證每位使用者或每個要求都能降低延遲。

### 比較各項決策

| 需求 | 組態選擇 | 原因 |
| --- | --- | --- |
| 跨區域使用單一公開應用程式入口 | Front Door 端點與路由 | 提供全球 HTTP 入口並選取來源 |
| 依 URL 路徑將要求傳送至不同後端 | 分開的路由或規則行為 | Front Door 可評估 HTTP 要求屬性 |
| 瀏覽器位址應變更為替代 URL | 重新導向規則 | 用戶端會收到重新導向回應 |
| 後端路徑變更，但公開 URL 維持不變 | 重寫規則 | 用戶端繼續使用原始 URL |
| 來源不得暴露公開輸入流量 | 支援的 Premium Private Link 來源 | 為支援的來源類型使用私人連線 |
| 可重複使用不可變的公開指令碼 | 為該內容設定路由快取 | 重複要求可能由邊緣提供 |
| 個別客戶的 API 回應 | 停用或嚴格控制快取 | 避免將某位使用者的回應提供給其他人 |

## 實際運作方式

假設 `portal.contoso.example` 提供客戶介面。應用程式有兩個來源：`portal-east.azurewebsites.net` 和 `portal-west.azurewebsites.net`。儲存體來源會提供 `/assets/` 下的版本化資產。公開路由會將 `/assets/*` 傳送至儲存體來源群組，其他路徑則傳送至應用程式來源群組。兩個應用程式來源都使用 HTTPS。東部來源是主要來源，西部來源則預定用於容錯移轉。

首先，請在符合來源安全性和傳遞需求的層級建立 Front Door 設定檔。建立端點，接著定義兩個來源群組。加入各個應用程式來源，並設定正確的來源主機名稱和後端主機標頭。將來源通訊協定設為 HTTPS，並驗證憑證名稱。設定東部和西部來源的優先順序，以表示主要來源和容錯移轉來源。只有在應用程式團隊確認 `/ready` 等探查路徑能反映客戶流量就緒狀態後，才將其設定為健康探查路徑。

接著加入自訂網域。完成服務要求的網域驗證，使用端點值建立 DNS 記錄，並等候網域獲得接受。將網域繫結至適當的路由。不要一開始就切換正式環境的 DNS。請使用產生的端點或預備環境主機名稱進行測試，檢查 Front Door 網域和路由狀態，再使用用戶端要求根路徑和巢狀 API 路徑。

將路由行為建立為可供審查的對應關係。應用程式路由包含自訂網域、應用程式來源群組和預期的路徑模式。資產路由包含 `/assets/*`、儲存體來源群組，以及適用於不可變版本化檔案的快取行為。如果純 HTTP 應一律移至安全 URL，請啟用 HTTPS 重新導向。為舊主機名稱重新導向建立獨立的規則集，並確認目標 URL 是絕對 URL，且使用 HTTPS。

驗證時，應檢查回應標頭、狀態和後端記錄，而不要只依賴頁面曾成功顯示一次：

```text
curl -I https://portal.contoso.example/
curl -I https://portal.contoso.example/api/status
curl -I https://portal.contoso.example/assets/app.8f31.js
```

第一個回應應送達應用程式路由。API 回應不應意外遭到快取。重複要求後，版本化資產可能會顯示快取相關標頭，實際情況取決於已設定的快取行為和回應。在應用程式記錄中，檢查轉送的主機和路徑。在 Front Door 監視中，比較來源健康狀態和要求結果。如果來源傳回憑證錯誤，請檢查來源主機名稱、TLS 憑證主體和後端主機標頭。如果流量送達錯誤的來源，請先檢查路由比對和來源群組優先順序，再變更 DNS。

請分開測試舊主機名稱的重新導向。瀏覽器可能會記住永久重新導向，因此請先使用暫時測試網域，或使用不會保留重新導向狀態的用戶端。確認 `Location` 值，然後驗證目的地路由。如果使用重寫，請確認瀏覽器位址維持不變，而且來源收到應用程式預期的重寫路徑。

:::predict 媒體入口網站的路由將 `/assets/*` 提供給儲存體來源群組，並將 `/api/*` 提供給兩個區域應用程式來源。部署後使用者回報資產過期，但 API 回應仍是最新的。團隊應先檢查什麼？
檢查資產路由的快取行為和該特定版本資產的回應標頭，再確認測試是否命中邊緣快取。Front Door 可以在不重新向來源擷取的情況下提供快取回應，因此成功回應本身無法證明儲存體來源已有新物件。比較唯一版本的資產，或使用團隊受控的快取清除程序，並確認路由將 `/assets/*` 傳送到預期的儲存體來源群組。API 行為要分開檢查，因為這些回應不應套用靜態資產快取假設。若直接受控檢查時來源本身回傳舊內容，請調查部署；若只有邊緣回應過期，則先檢查快取能力和路由設定，再考慮變更來源優先順序或 DNS。
:::
```oca-lab
{
  "id": "az700-delivery3-frontdoor-cache-v1",
  "type": "branch",
  "title": "追蹤過期的資產回應",
  "start": "asset",
  "nodes": {
    "asset": {
      "prompt": "入口網站部署後，Front Door 端點上的 `/assets/app.js` 看起來是舊版。儲存體來源已有新版本。工程師應先檢查什麼？",
      "choices": [
        {
          "label": "尚未檢查資產路由前就變更來源優先順序。",
          "verdict": "avoid",
          "outcome": "沒有來源健康問題的證據，卻先變更容錯移轉偏好。",
          "explain": "症狀涉及快取中的資產內容，而非來源是否符合資格。"
        },
        {
          "label": "檢查路由快取行為、回應標頭，以及測試是否命中邊緣快取。",
          "verdict": "best",
          "outcome": "團隊可以區分快取交付問題與來源部署問題。",
          "explain": "快取命中可以不重新向來源擷取內容就回傳資料。",
          "next": "api"
        }
      ]
    },
    "api": {
      "prompt": "同一版本的 API 回應仍是最新的。調查資產快取時，團隊應如何驗證 API 路由？",
      "choices": [
        {
          "label": "測試 API 路徑，並分別檢查其路由、回應標頭和後端記錄。",
          "verdict": "best",
          "outcome": "檢查 API 路由時不會假設它沿用靜態資產的快取行為。",
          "explain": "不同路由和回應語意可能使用不同的快取設定。"
        },
        {
          "label": "假設 API 回應證明資產請求剛從儲存體取得內容。",
          "verdict": "avoid",
          "outcome": "將一條路由的證據套用到另一條路由。",
          "explain": "資產與 API 路徑使用不同的路由與快取行為。"
        }
      ]
    }
  }
}
```

:::warning 常見陷阱
- 將 Front Door 當成第 4 層負載平衡器。HTTP 層級路由請使用 Front Door；若需求是原始 TCP 或 UDP 分配，請使用第 4 層服務。
- 尚未記錄所需來源安全性就選擇層級。請確認是否需要 Private Link，以及所選來源類型是否受支援。
- 設定來源主機名稱，卻未讓應用程式主機標頭保持一致。請分別驗證 TLS 名稱驗證和應用程式虛擬主機路由。
- 使用只回報處理程序存在、卻無法確認應用程式能處理要求的淺層健康探查。請與應用程式負責人一起選擇並測試就緒端點。
- 快取個人化或交易回應。請根據回應語意定義可快取性，並驗證標頭和快取索引鍵行為。
- 混淆重新導向和重寫。重新導向會變更用戶端要求的目的地；重寫會變更 Front Door 傳送至來源的內容。
:::

:::exam-lens 考試重點
- 將全球 HTTP 傳遞需求對應至 Front Door，並區分它與區域第 4 層負載平衡。
- 根據所需安全性和傳遞功能選擇層級，包括受支援的私人來源連線。
- 將端點、自訂網域、路由、來源群組和來源視為不同的組態物件，並追蹤其關係。
- 選擇來源健康狀態、優先順序和權重行為，以符合一般流量分配和容錯移轉需求。
- 區分邊緣 TLS 與端對端 TLS，並根據用戶端可見的行為選擇重新導向或重寫。
- 判斷哪些回應可以快取，並了解加速無法修復緩慢的應用程式處理。
:::

## 摘要

- Front Door 透過端點、網域、路由、來源群組和來源提供全球 HTTP 應用程式傳遞。
- 路由會比對要求並選取來源群組；來源群組定義後端健康狀態和選取行為。
- 優先順序表示容錯移轉偏好，而權重則控制符合資格來源之間的相對流量分配。
- 用戶端到邊緣的 HTTPS 本身不會加密邊緣到來源的連線。
- 重新導向會變更用戶端目的地；重寫會變更來源要求路徑。
- 只快取對應用程式使用者和回應語意而言可安全重複使用的內容。
