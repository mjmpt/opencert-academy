---
id: az700-l-delivery-2b
exam: az-700
exam_version: Skills measured as of July 27, 2026
objective_ids:
- az700-delivery-2
lang: zh-hant
title: 設定 Application Gateway TLS 與改寫行為
summary: 選擇 TLS 終止的位置，在需要時保留安全的後端加密，並在要求處理流程的正確階段套用改寫規則。
origin: ai-draft
sources:
- url: https://learn.microsoft.com/en-us/azure/application-gateway/configuration-http-settings
  title: Azure Application Gateway HTTP settings configuration (Microsoft Learn)
  checked: 2026-12-12
  expect:
  - for layer 7 proxy configurations that support HTTP and HTTPS protocols
  - for layer 4 proxy (preview) configurations that support TLS
  - host name application gateway allows for the connection
  - pick host name from backend address
- url: https://learn.microsoft.com/en-us/azure/application-gateway/rewrite-http-headers-url
  title: Rewrite HTTP headers and URL on your application gateway (Microsoft Learn)
  checked: 2026-12-12
  expect:
  - add, remove, or update HTTP request and response headers
  - rewrite the host name, path, and query string of the request URL
  - routing rule can have only one rewrite associated with it
  - application gateway evaluates the contents of the http(s) requests and responses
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
某醫療照護入口網站已將其公開 TLS 端點移至 Application Gateway。合規性審查發現，從閘道到病患記錄服務的流量仍使用 HTTP，而一個舊版應用程式也需要新增回應標頭，並將舊 URL 路徑對應至新路由。網路工程師必須修正傳輸安全性，同時將改寫範圍限制得夠精確，以免變更不相關的要求。
:::

## 需要了解的事項

### TLS 在閘道的兩側分別設定

HTTPS 接聽程式接受加密的用戶端流量，並使用憑證在 Application Gateway 終止 TLS。終止 TLS 後，閘道即可檢查 HTTP 要求屬性，以進行路由和原則決策。後端連線則在後端設定中獨立設定。如果後端也使用 HTTPS，加密會從閘道延續至伺服器。這是在兩個獨立 TLS 工作階段上的端對端 TLS，而不是從用戶端到後端的一次不中斷交握。

接聽程式憑證必須符合公開主機名稱，並且有效且受用戶端信任。後端 HTTPS 要求 Application Gateway 能依其設定和平台需求建立並驗證後端連線。主機名稱處理很重要，因為後端可能會根據 TLS SNI 或 HTTP Host 標頭選取網站。如果集區位址是 IP 或與公開網站名稱不同的內部名稱，請明確設定後端主機名稱。若憑證不相符，切勿在沒有核准的安全設計下停用驗證來解決問題。

HTTP 設定也會定義後端連接埠、要求逾時、黏性工作階段、連線排空及其他連線行為。前端連接埠和後端連接埠不必相同。例如，只要服務和網路安全性規則允許，公開接聽程式可以接受 443，並連線至使用 8443 的後端。請分別記錄這兩段連線，避免誤以為接聽程式 TLS 會自動加密後端流量。

### 改寫集會變更 HTTP 資料

改寫規則可以新增、移除或更新要求與回應標頭，也可以改寫 URL 路徑或查詢字串值。改寫規則集會與路由規則建立關聯。條件會檢查要求或回應資料，並決定是否執行動作。這適用於新增關聯標頭、移除可識別伺服器的標頭，或將舊版路徑對應至後端路由，而不變更用戶端看到的 URL。

請勿混淆改寫與重新導向。改寫會變更 Application Gateway 在要求流程中傳送的內容。重新導向會傳回一個回應，指示用戶端對不同 URL 發出新要求。這會影響瀏覽器網址列、快取、相對連結和應用程式行為。URL 改寫運算式和條件必須使用編碼路徑、查詢字串以及可能不存在的標頭進行測試。避免使用範圍過廣的模式，以免意外改寫靜態檔案或健康狀態探查。

作業順序會影響結果。條件應評估預期的原始值或目前值，且目的地後端必須接受改寫後的路徑。回應標頭改寫無法修復後端 TLS 交握，因為只有在後端回應存在後才會執行。同樣地，URL 改寫不會變更 DNS 解析，也不會建立端點。請讓每項轉換都對應至特定路由規則，並使用測試矩陣驗證符合與不符合條件的要求。

### 比較 TLS 與 URL 動作

| 需求 | 設定 | 效果 |
| --- | --- | --- |
| 加密瀏覽器至閘道的流量 | 使用憑證的 HTTPS 接聽程式 | TLS 在閘道終止 |
| 加密閘道至後端的流量 | HTTPS 後端設定 | 獨立的 TLS 連線保護後端這一段 |
| 後端網站需要特定主機 | 後端主機名稱行為 | 使連線身分識別與應用程式主機處理方式一致 |
| 轉送前變更標頭 | 要求標頭改寫 | 後端會收到修改後的標頭 |
| 變更傳送給用戶端的標頭 | 回應標頭改寫 | 用戶端會看到修改後的回應標頭 |
| 變更後端 URL，但不導覽瀏覽器 | URL 改寫 | 閘道會轉送變更後的路徑或查詢 |
| 將瀏覽器導向另一個 URL | 重新導向動作 | 用戶端會對目的地發出新要求 |

## 實際運作方式

入口網站的接聽程式會在連接埠 443 上，為 `records.fabrikam.example` 接受 HTTPS。憑證會繫結至接聽程式。後端服務會在 HTTPS 8443 上接聽，並提供適用於 `records.internal.fabrikam.example` 的憑證。操作人員會在連接埠 8443 設定後端 HTTPS，並將後端主機行為設為該服務預期的內部主機名稱。網路安全性群組允許閘道子網路連線至連接埠 8443，而探查會使用相同的通訊協定和主機需求。

不能只因為 VM 回應 ping，就認定閘道狀態良好。工程師會驗證後端憑證鏈和名稱、檢查已設定的主機值，並確認健康狀態探查能連至預期的就緒端點。如果服務使用私人憑證授權單位，團隊會遵循其閘道世代和 SKU 所支援的信任設定。團隊不會為了讓探查顯示正常而悄悄退回未加密的 HTTP。

舊版應用程式會從舊用戶端收到 `/member/records/v1?id=42`，但後端現在提供 `/records?id=42`。URL 改寫條件會比對舊路徑前置詞，並只變更路徑元件。查詢字串會予以保留。路由規則仍會與相同的後端集區和後端設定建立關聯。工程師會測試舊路徑、現代路徑、含多個參數的查詢字串，以及不含選用參數的要求。

系統會新增一個回應標頭，以支援下游監視系統。規則會在設定標頭之前檢查回應狀態或其他相關條件。團隊會確認此動作不會意外覆寫現有的安全性標頭。依據 HTTP 語意，標頭名稱不區分大小寫，但設定的規則仍應使用一致的拼法，方便審查。入口網站的改寫規則集編輯器會提供條件和動作，部署範本也能編碼相同的資源關係，以便重複部署。

驗證矩陣包含外部 TLS 交握、憑證主機名稱和到期日檢查、後端探查狀態、一個符合條件的改寫、一個不符合條件的要求，以及顯示最終後端路徑的應用程式存取記錄。推出期間，某個 canary 主機名稱會使用新的規則集。如果改寫將有效流量送至不存在的路由，請移除改寫關聯或還原先前的規則集，同時保留接聽程式和後端集區。如此可將復原範圍限制在已變更的行為。

:::predict `records.fabrikam.example` 接聽程式已完成用戶端 TLS，但閘道到後端的連線改成連接埠 8443 上的 HTTPS 後，記錄服務請求失敗。後端憑證名稱是 `records.internal.fabrikam.example`。哪些檢查可以區分 TLS 身分問題與 URL 重寫問題？
先檢查後端 TLS 證據：確認後端設定使用 8443 上的 HTTPS、設定的後端主機行為符合憑證與服務要求，且探查使用必要的主機和就緒路徑。確認閘道子網路可以連到該連接埠。接著檢查應用程式記錄中的後端路徑，並比較舊式請求與不符合條件的請求。重寫只會影響符合其條件的請求，而回應標頭動作無法修復後端回應尚未存在時就失敗的交握。若規則只修改路徑，請保留查詢字串。此順序可判斷失敗發生在後端連線建立時，還是請求到達應用程式後。
:::

:::warning 常見陷阱
- 誤以為 HTTPS 接聽程式會自動加密閘道至後端這一段流量。
- 設定後端 HTTPS 時，未讓主機名稱、憑證、連接埠和探查需求相符。
- 需求是讓用戶端前往新位址時，卻使用 URL 改寫。
- 試圖變更回應標頭，以處理後端回應尚不存在前就發生的失敗。
- 改寫過於寬泛的路徑模式，導致健康狀態探查或靜態資產也被涵蓋。
- URL 改寫期間忘記保留或刻意轉換查詢參數。
:::

:::exam-lens 考試重點
- 將接聽程式 TLS 和後端 TLS 視為獨立的設定決策。
- 讓後端主機名稱和連接埠行為符合後端憑證與應用程式需求。
- 區分內部 URL 改寫和用戶端可見的重新導向。
- 辨識要求和回應標頭改寫的使用情境與條件。
- 同時使用符合與不符合條件的流量驗證改寫。
:::

## 摘要

- HTTPS 接聽程式會在 Application Gateway 終止用戶端 TLS 工作階段。
- HTTPS 後端設定會建立另一條從閘道至伺服器的加密連線。
- 主機名稱、憑證、連接埠和探查設定必須一致，TLS 後端才能維持健康狀態。
- 改寫集可在路由規則中修改標頭和 URL 元件。
- 重新導向會要求用戶端發出新要求，改寫則不會。
- 精確的條件和聚焦的測試矩陣可減少非預期的轉換。
