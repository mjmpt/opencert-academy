---
id: az700-l-delivery-3b
exam: az-700
exam_version: Skills measured as of July 27, 2026
objective_ids:
- az700-delivery-3
lang: zh-hant
title: Front Door 來源的 Private Link 保護
summary: 使用 Front Door Premium Private Link 連接支援的來源，完成核准、驗證 TLS 與健康狀態，並防止直接繞過來源。
origin: ai-draft
sources:
- url: https://learn.microsoft.com/en-us/azure/frontdoor/private-link
  title: Secure your origin with Private Link in Azure Front Door Premium (Microsoft Learn)
  checked: '2026-12-13'
  expect:
  - Azure Front Door Premium can connect to your origin using Private Link
  - You must approve the private endpoint connection before traffic can pass
  - After you enable an origin for Private Link and approve
- url: https://learn.microsoft.com/en-us/azure/frontdoor/how-to-configure-origin
  title: How to configure an origin for Azure Front Door (Microsoft Learn)
  checked: '2026-12-13'
  expect:
  - Before you can create an Azure Front Door origin
  - With this value you can set primary, secondary, and backup origins
  - Assign weights to your origins to determine how traffic gets distributed
- url: https://learn.microsoft.com/en-us/azure/frontdoor/front-door-overview
  title: Azure Front Door overview (Microsoft Learn)
  checked: '2026-12-13'
  expect:
  - Azure Front Door is an advanced content delivery network
  - Azure Front Door provides efficient content delivery through global
  - Terminate SSL offload at the edge and use integrated certificate management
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
安全團隊只在 Web 應用程式沒有公開入口路徑時，才核准 Front Door 用於客戶入口網站。目前的 App Service 主機名稱接受直接要求，呼叫端因此可以繞過 Front Door 原則。團隊已選擇 Front Door Premium，並要求你使用 Private Link 連接來源，接著證明私人連線已獲核准，而且無法透過公開主機名稱規避邊緣防護。
:::

## 必須了解的事項

### 私人來源會改變信任邊界

公開的 Front Door 端點與私人來源服務於連線的不同側。用戶端仍透過公開邊緣連線至 Front Door。Front Door Premium 會透過 Azure Private Link，與支援的來源建立私人連線。Front Door 路徑不需要來源接受任意公開應用程式流量。這可以減少暴露的攻擊面，並讓來源流量留在 Microsoft 骨幹網路上，但不能取代應用程式驗證或授權。

來源整合採用提供者與取用者工作流程。Front Door 會為來源要求 Private Link 連線。目標資源會收到私人端點連線要求，且該要求必須達到已核准狀態。在核准與佈建完成前，即使設定檔與路由設定看似正確，路由仍可能回報來源錯誤。核准是一項明確的安全決策。服務擁有者應在接受非預期要求前，確認要求的設定檔與資源。

Private Link 支援情況取決於來源類型與區域可用性。來源群組設定會指出支援整合所需的 Private Link 位置與目標資源詳細資料。不要將不相關資源類型的設定照搬過來。請確認目前的 Front Door 文件，了解確切支援的 App Service、Storage 或其他目標及其區域限制。連接到不同情境中服務的私人端點，不會自動等同於 Front Door 管理的來源連線。

### 謹慎設定來源

Front Door 來源有後端主機名稱與來源主機標頭。主機名稱指定 Front Door 要在哪裡建立連線。主機標頭則告知應用程式應由哪個網站或租用戶處理要求。TLS 主體名稱驗證會檢查來源憑證是否符合預期主機。這些值通常相同，但自訂應用程式路由可能需要不同的主機標頭。請在變更計畫中記錄這兩個值，並與應用程式擁有者一同測試。

為來源啟用 Private Link 時，請選取支援的目標與區域、儲存設定，並等待目標上出現相應的連線要求。具備所需資源權限的管理員會審查並核准要求。接著 Front Door 會佈建受管理的私人路徑。請將此流程視為非同步作業。儲存來源設定不代表連線已核准，而連線已核准也不代表應用程式能正常回應。

來源健康探查必須透過已設定的來源路徑連至後端。如果探查使用應用程式會拒絕的主機標頭或路徑，來源可能會被標記為不健康。相反地，預設頁面的通用回應可能造成錯誤的健康判定。請建立一個就緒路徑，只有在執行個體能服務預期工作負載時才回傳明確的成功狀態。如果應用程式有區域相依性，除非這就是預期的容錯移轉訊號，否則不要讓單一區域相依性故障導致所有來源都被標記為不健康。

### 防止繞過

Private Link 會保護 Front Door 到來源的路徑，但來源的公開網路存取設定仍是整體設計的一部分。若來源是 App Service，請設定其存取限制或支援的網路控制，讓呼叫端無法將公開應用程式主機名稱當作替代路徑。請從不屬於 Front Door 的網路發出要求來驗證。預期結果應符合原則，通常是拒絕直接連線。在 Front Door 受管理的連線核准前，不要透過停用所有來源存取來測試，否則可能在設定期間造成錯誤的服務中斷。

請釐清 DNS 的用途。客戶主機名稱的公開 DNS 會指向 Front Door。即使 App Service 的應用程式存取受到限制，其主機名稱仍可能公開解析。名稱解析不代表獲得存取權。安全性驗證必須同時測試解析與連線嘗試。對私人來源，請透過客戶主機名稱驗證 Front Door 健康狀態與應用程式行為，然後從外部用戶端測試直接存取來源。

請分階段推出。先在非生產環境建立 Front Door 設定檔與來源，發起並核准連線、確認來源健康狀態，再測試公開路由。接著強制執行來源限制，並重做正向與負向測試。正式環境切換期間，請監看連線核准、健康狀態、TLS 狀態與應用程式記錄。保留回復計畫，以便還原先前的路由或來源原則，同時避免長時間讓來源維持廣泛的公開存取。

### 比較來源保護選項

| 需求 | 選項 | 建立的防護 |
| --- | --- | --- |
| 來源可維持公開，但只應接受 Front Door 流量 | 支援的來源限制控制 | 使用文件記載的 Front Door 方法篩除直接要求 |
| 來源應與 Front Door 建立私人網路連線 | Premium Private Link 來源 | 為支援的來源類型使用已核准的私人連線 |
| 後端 TLS 必須驗證服務身分 | HTTPS 來源通訊協定與憑證驗證 | 保護並驗證來源連線 |
| 應用程式有多個區域 | 具備探查與優先順序或權重的來源群組 | 控制健康資格，以及流量分配或容錯移轉 |
| 應用程式必須拒絕直接要求 | 來源網路存取控制加上負向測試 | 防止透過公開主機名稱繞過預期入口 |

## 實際運作方式

變更單涵蓋位於 West Europe 的 `app-prod`。該應用程式透過 Front Door 提供 `portal.contoso.example`。由於安全需求指定必須私人存取來源，因此 Front Door 設定檔採用 Premium。工程師建立來源群組，並使用文件記載的 Private Link 目標與支援的 Private Link 區域設定 App Service 來源。工程師啟用通往後端的 HTTPS，並記錄應用程式使用的來源主機標頭。

設定檔擁有者儲存來源設定。App Service 擁有者會在目標資源中檢查待處理的私人端點連線，確認要求符合已核准的 Front Door 設定檔與環境，然後核准要求。網路工程師等待連線與來源佈建狀態穩定，再檢查來源群組的健康狀態。如果健康檢查失敗，工程師會比較已設定的探查通訊協定、路徑、主機標頭與回應，並進行直接的應用程式就緒測試。他們不會先放寬存取限制來排除問題。

接著，工程師設定客戶路由，並關聯已驗證的自訂網域。公開 DNS 記錄會將客戶流量導向 Front Door。用戶端到 Front Door，以及 Front Door 到來源的連線都必須使用 HTTPS。工程師測試正常路徑，並從受控的外部網路刻意嘗試直接連線來源。直接要求必須遭到拒絕，而 Front Door 要求則會傳回預期頁面，並在應用程式記錄中留下轉送要求的紀錄。

簡短的要求測試矩陣有助於避免簽核結果不明確：

```text
測試 1：經由 Front Door 存取 https://portal.contoso.example/ -> 預期 200
測試 2：從外部用戶端存取 App Service 公用主機名稱 -> 預期遭拒
測試 3：Front Door 來源健康探查 -> 預期健康
測試 4：對客戶主機名稱送出 HTTP 請求 -> 預期重新導向至 HTTPS
```

測試報告包含時間戳記、來源網路、主機名稱、狀態與 Front Door 健康狀態。如果品牌錯誤頁面掩蓋了來源故障，單看狀態碼並不足夠。請比較回應標頭與應用程式記錄。如果測試 1 失敗，且測試 3 顯示不健康，請調查來源連線、核准、探查設定與 TLS。如果測試 3 顯示健康，但測試 1 傳回錯誤網站，請調查主機標頭與路由網域關聯。如果測試 2 意外成功，即使主要客戶路徑正常運作，來源限制仍不完整。

發生中斷時，請先檢查連線是否仍處於已核准與已佈建狀態，再重建資源。重建來源可能會產生不同的待處理連線，並留下過時的核准紀錄。請在變更記錄中保留已核准的來源身分，並以服務的連線狀態作為證據。除非事件應變計畫要求，否則避免在事故處理期間刪除正常運作的連線。

:::predict Front Door Private Link 連線已核准且來源健康探查正常，但外部測試存取 App 服務公用主機名稱時仍收到應用程式頁面。來源是否如預期受到保護？
沒有。Front Door 路徑健康不代表直接存取來源已遭封鎖。檢查 App 服務存取限制或支援的網路控制，接著從外部網路重新執行正向請求至客戶主機名稱及負向請求。保存兩種結果及來源、時間、主機和來源健康狀態。保留應用程式驗證，因為私人來源路徑不是使用者授權控制。
:::

:::warning 常見陷阱
- 假設 Front Door 來源設定儲存後就已連線。請等待目標連線核准並完成佈建。
- 把 Private Link 當成應用程式防火牆。請持續使用應用程式身分與授權控制。
- 私人路由正常運作後，仍讓公開來源路徑保持開放。請從 Front Door 路徑以外測試直接存取。
- 混淆來源主機名稱、憑證名稱與 HTTP 主機標頭。請分別驗證 TLS 與應用程式路由。
- 選擇應用程式無法透過實際主機標頭提供的健康檢查路徑。請依照已設定方式測試探查要求。
- 未確認目前支援情況就選用區域或來源類型。請在變更時段前確認文件記載的整合方式。
:::

:::exam-lens 考試重點
- 認識到 Front Door Premium 是支援的 Private Link 來源情境所需的層級。
- 掌握私人來源的非同步要求、核准與佈建流程。
- 區分來源主機名稱、主機標頭、探查行為與 TLS 憑證驗證。
- 在保留 Front Door 路徑的同時，保護來源以防直接繞過。
- 透過檢查連線核准、健康探查、路由關聯與後端 TLS，診斷不健康的來源。
:::

## 摘要

- Front Door Private Link 提供從邊緣到支援來源的私人路徑。
- 目標資源必須先核准連線，路由才能依賴該連線。
- 私人連線能力不會取代應用程式驗證或來源存取限制。
- 分別驗證來源主機名稱、主機標頭、探查與 TLS 設定。
- 測試預期的 Front Door 路由，以及未授權的直接來源要求。
