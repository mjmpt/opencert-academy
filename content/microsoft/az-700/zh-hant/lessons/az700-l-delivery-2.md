---
id: az700-l-delivery-2
exam: az-700
exam_version: Skills measured as of July 27, 2026
objective_ids:
- az700-delivery-2
lang: zh-hant
title: 建立 Application Gateway 接聽程式、集區、探查與路由規則
summary: 透過基本或路徑型規則，將面向用戶端的接聽程式連接至 HTTP 設定和健康的後端集區，並審慎設計擴縮與探查。
origin: ai-draft
sources:
- url: https://learn.microsoft.com/en-us/azure/application-gateway/how-application-gateway-works
  title: How an application gateway works (Microsoft Learn)
  checked: 2026-12-12
  expect:
  - application gateway accepts incoming traffic on one or more listeners
  - request routing rule that's associated with the listener
  - route requests to different backend pools based on the URL path
  - health of the server is determined by a health probe
- url: https://learn.microsoft.com/en-us/azure/application-gateway/application-gateway-probe-overview
  title: Health monitoring overview for Azure Application Gateway (Microsoft Learn)
  checked: 2026-12-12
  expect:
  - monitors the health of all the servers
  - automatically stops sending traffic to any server
  - default probe uses the port number
  - Custom Probes to configure them your way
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
某區域保險入口網站正將客戶網站和理賠 API 移至單一 Application Gateway 之後。公用主機名稱應提供網站服務，`/claims/*` 應導向獨立的 API 集區，而不健康的執行個體必須停止接收新要求。容量審查也要求評估：應手動設定固定執行個體數量，還是讓閘道隨理賠流量變化自動調整規模。
:::

## 必須了解的內容

### Application Gateway 是具備 HTTP 感知能力的入口點

Application Gateway 在應用程式層運作，處理 HTTP 和 HTTPS 流量。它會在前端 IP 和接聽程式上接受用戶端連線、評估要求路由規則，並使用後端設定將要求轉送至後端集區。它可以只根據接聽程式選取集區，也可以在路徑型路由中，根據要求 URL 路徑選取集區。與 Azure Load Balancer 不同，閘道會辨識 HTTP 主機和路徑資訊。它的範圍是區域，因此全球多區域架構需要額外的全域路由層。

要求路徑可描述為：用戶端、前端 IP、接聽程式、路由規則、後端集區、後端設定和後端伺服器。健康探查會判斷哪些伺服器符合接收流量的條件。任何環節不相符，都可能呈現為一般閘道錯誤。例如，接聽程式可能接受預期的主機名稱，但後端設定傳送了不同的主機標頭，導致應用程式拒絕要求。請逐一診斷每個環節，不要盲目變更後端集區。

### 接聽程式與規則

接聽程式會繫結前端 IP、連接埠、通訊協定，以及主機型接聽程式所需的主機名稱。基本接聽程式接受流量時不會比對特定主機名稱。多網站接聽程式支援在共用的前端位址和連接埠上提供以主機為基礎的網站。HTTPS 接聽程式也會繫結用於 TLS 終止的憑證。請確認 DNS 將預期的主機名稱解析至閘道前端，且憑證名稱涵蓋用戶端提供的主機名稱。

基本路由規則會將與其接聽程式相關的所有要求傳送至單一後端集區。路徑型規則會將 URL 路徑模式對應至不同集區，例如將 `/claims/*` 導向 API，並將 `/` 導向 Web 層。路徑比對使用 URL 路徑，而非查詢參數。規劃規則優先順序和接聽程式比對時，應避免範圍較廣的接聽程式或路徑攔截原本要送往更特定路由的流量。重新導向和重寫是各自獨立的動作，具有各自的設定。

### 後端集區、設定與探查

後端集區會指定目標，例如虛擬機器、擴展集或受支援的服務端點。後端設定會描述 Application Gateway 如何連線至這些目標，包括通訊協定、連接埠、Cookie 型親和性行為、連線排空、要求逾時和主機名稱行為。後端在傳輸層可能健康，但應用程式仍會傳回錯誤，因此若預設檢查無法代表就緒狀態，請使用自訂探查。

預設探查會使用與後端設定相關的連接埠和預設行為。自訂探查可讓你指定通訊協定、路徑、主機、間隔、逾時、不健康閾值和接受的狀態碼範圍。路徑應傳回能代表伺服器已就緒、可處理所路由工作負載的回應。如果應用程式代管多個網站，應設定探查主機，讓預期的網站回應。Application Gateway 會停止將流量傳送至其判定為不健康的伺服器，並在探查再次判定伺服器健康後恢復傳送流量。

### 容量選擇

手動容量使用所選的執行個體數量。這能提供固定的規劃規模，但團隊必須預估尖峰需求，並在流量增加前擴充。自動調整會在設定的最小值和最大值之間調整執行個體容量。這可減少預測每次流量尖峰的需求，但子網路仍須具備足夠的位址容量，而且擴充需要時間。必須一併檢查區域支援、區域可用性、閘道 SKU 和容量設定。自動調整並不能免除容量規劃或後端擴充的需求。

| 設計選項 | 適用情況 | 作業注意事項 |
| --- | --- | --- |
| 基本接聽程式和規則 | 單一網站和單一後端行為 | 所有要求都使用相關聯的集區和設定 |
| 多網站接聽程式 | 多個主機名稱共用一個前端 | 主機比對和憑證名稱必須一致 |
| 路徑型路由 | 單一主機名稱提供多個應用程式層 | 模式不可意外重疊 |
| 預設探查 | 後端使用預期的預設回應 | 可能無法代表應用程式的就緒狀態 |
| 自訂探查 | 需要控制主機、路徑或回應行為 | 網路規則必須允許探查流量 |
| 手動容量 | 需求穩定且刻意固定 | 操作人員負責調整規模並保留餘裕 |
| 自動調整 | 需求會變動且需要有界限的彈性 | 子網路空間和擴充限制仍會限制成長 |

## 實際運作方式

入口網站使用 `portal.fabrikam.example` 提供客戶網站，並使用 `api.fabrikam.example` 提供理賠服務。兩者都解析至公用前端，但由於憑證和要求行為不同，團隊選擇以主機為基礎的接聽程式。入口網站接聽程式會將 `/claims/*` 路由至 `pool-claims`，其他入口網站路徑則導向 `pool-web`。API 主機名稱使用獨立接聽程式和基本規則，導向 `pool-claims`。

理賠服務在 HTTPS 443 上接聽，並要求保留原始主機名稱。後端設定使用 HTTPS，並設定正確的主機行為。團隊安裝後端預期的憑證鏈，並確認閘道能解析集區目標。自訂探查會以理賠主機名稱要求 `/ready`。它只接受服務文件所述的健康回應範圍，而後端子網路規則允許來自 Application Gateway 子網路的流量。

設定模型如下：

```text
前端：公用 IP，TCP 443
接聽程式：HTTPS，主機 api.fabrikam.example，憑證 api-cert
規則：basic，接聽程式 api-listener
後端集區：pool-claims，理賠服務執行個體
後端：HTTPS 443，主機 api.fabrikam.example
探查：HTTPS /ready，主機 api.fabrikam.example
```

這是一張審查用示意圖，不是可部署的 CLI 操作紀錄。在變更線上閘道前，工程師會在入口網站或部署範本中確認接聽程式主機名稱、前端連接埠、憑證繫結、後端通訊協定、探查主機和集區成員。工程師會從外部用戶端進行測試，並在閘道的監視檢視中檢查後端健康狀態。TLS 交握失敗通常指向接聽程式憑證或通訊協定設定。接聽程式健康但所有後端都不健康，通常指向探查路徑、主機、連接埠、憑證、名稱解析或網路存取問題。

Web 層的平日需求可預測，而理賠流量會在重大天氣事件後急遽攀升。團隊選擇在經過審查的最小值和最大值之間自動調整，而非根據平均流量指定固定數量。團隊會為閘道最大規模預留子網路容量，並確認後端能以相容的速度擴充。負載測試會驗證完整路由，並記錄延遲、健康後端數量和擴充行為。

部署時，團隊會新增接聽程式和規則，並與現有路由並行運作。新主機名稱通過憑證和健康檢查後，團隊會在核准的時段變更 DNS。回復時會將 DNS 指回現有端點，並在檢查連線和記錄後才移除新規則。切換期間會避免變更新舊規則共用的後端設定，因為這可能同時改變兩條路徑。

:::predict 新的 `api.fabrikam.example` 接聽程式具有有效憑證並接受外部 HTTPS，但理賠後端標示不健康，儘管 VM 正在執行。工程師在擴增閘道前應比較哪些設定？
比較後端設定與自訂探查的通訊協定、連接埠、主機名稱、路徑和預期回應，接著確認 Application Gateway 子網路的名稱解析與網路存取。後端使用 HTTPS 443，且需要 API 主機名稱，因此即使處理程序正在執行，使用預設主機或不相關根路徑的探查仍可能失敗。檢查後端憑證與服務在 `/ready` 的回應，並確認子網路規則允許探查流量。擴增只增加閘道容量，無法修正主機、憑證或就緒測試不相符。修正特定不符後，先驗證後端健康狀態和經接聽程式的實際請求，再調整容量限制。
:::

:::warning 常見陷阱
- 需求取決於 HTTP 主機或 URL 路徑，卻使用 Load Balancer。
- 建立接聽程式時，未確認 DNS 和憑證主機名稱是否相符。
- 假設後端集區成員的 VM 正在執行，就代表該成員健康。
- 後端需要主機標頭或就緒路徑，卻只探查根頁面。
- 讓範圍較廣的路徑模式遮蔽更特定的應用程式路由。
- 啟用自動調整時，子網路位址空間或後端容量不足。
:::

:::exam-lens 考試重點
- 說明前端、接聽程式、路由規則、後端設定、集區和探查之間的關係。
- 選擇基本或多網站接聽程式，以及基本或路徑型路由。
- 診斷不健康的後端時，檢查探查通訊協定、主機、連接埠、路徑和網路存取。
- 在容量和子網路限制下，比較手動執行個體數量與自動調整。
- 區分區域 Application Gateway 的職責與全域流量選擇。
:::

## 摘要

- Application Gateway 使用接聽程式和路由規則路由 HTTP 和 HTTPS 要求。
- 接聽程式會比對前端流量，而規則會選取後端行為。
- 路徑型規則根據 URL 路徑選取集區，而非查詢字串。
- 後端設定和探查必須符合應用程式的實際回應方式。
- 手動和自動調整的選擇都需要預留餘裕並規劃子網路。
- 逐一檢查要求鏈中的元件以進行疑難排解。
