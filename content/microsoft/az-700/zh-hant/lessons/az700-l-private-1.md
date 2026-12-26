---
id: az700-l-private-1
exam: az-700
exam_version: Skills measured as of July 27, 2026
objective_ids:
- az700-private-1
lang: zh-hant
title: Azure Private Link service 服務發佈
summary: 在 Standard Load Balancer 後方建置提供者端的 Private Link service、管理核准，並規劃取用者端點連線。
origin: ai-draft
sources:
- url: https://learn.microsoft.com/en-us/azure/private-link/private-link-service-overview
  title: What is Azure Private Link service? (Microsoft Learn)
  checked: '2026-12-13'
  expect:
  - Azure Private Link service is the reference to your own service
  - Your service that is running behind Azure Standard Load Balancer
  - Consumers to your service can access it privately from their own VNets
- url: https://learn.microsoft.com/en-us/azure/private-link/private-endpoint-overview
  title: What is a private endpoint? (Microsoft Learn)
  checked: '2026-12-13'
  expect:
  - network interface that uses a private IP address
  - connections can be established in a single direction only
  - On-premises environments that use VPN or Express Route
- url: https://learn.microsoft.com/en-us/azure/private-link/private-link-overview
  title: What is Azure Private Link? (Microsoft Learn)
  checked: '2026-12-13'
  expect:
  - Azure Private Link enables you to access Azure PaaS Services
  - the service travels the Microsoft backbone network
  - Access services running in Azure from on-premises over ExpressRoute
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
某金融平台提供報表 API，供數個 Azure 訂用帳戶中的應用程式使用。服務團隊目前發佈公用端點，並向每位取用者分享存取金鑰。安全團隊要求每位取用者透過自己的虛擬網路連線，且提供者必須核准每個連線。你負責使用 Azure Private Link service 設計提供者端，並說明取用者的 private endpoint 工作流程。
:::

## 需要了解的事項

### 取用者與提供者角色

Azure Private Link 可在取用者虛擬網路與受支援的服務之間提供私人連線。Private endpoint 是取用者虛擬網路中的網路介面，具有私人 IP 位址。它代表該網路中的用戶端連線至服務。連線由取用者發起。提供者不會取得通往取用者網路的一般路由，連線方向是由取用者通往服務的單向連線。

對於 Azure 平台服務，取用者在建立端點時會選取受支援的資源與目標子資源。對於由你的組織或合作夥伴擁有的服務，提供者可以在 Standard Load Balancer 後方發佈 Private Link service。取用者使用服務資源 ID 或別名建立 private endpoint。此模式讓不同的取用者網路能連線至提供者，而無須與每個取用者 VNet 建立對等互連，也無須將應用程式公開為公用服務。

Private Link service 與 private endpoint 是不同的資源。提供者建立服務並控制是否接受連線。取用者建立端點，並控制其本機子網路位置與 DNS 整合。在架構圖與作業手冊中，請清楚區分這些責任。提供者必須透過帶外方式分享別名或資源 URI，並明確定義誰可以核准要求。取用者在要求存取前，必須確認目標確實可信。

### 建置提供者服務

標準的提供者架構會將應用程式放在 Azure Standard Load Balancer 後方。Private Link service 會參照該負載平衡器上的前端 IP 組態，並使用來自提供者子網路的 NAT IP 組態。取用者流量在服務端會顯示為來自 NAT 位址集區。因此，應用程式必須將這些來源位址視為 Private Link service 路徑，而不能假設後端可看到原始用戶端位址。

建立服務前，請規劃 NAT 子網路容量與位址使用權。Microsoft 建議標準部署在子網路中至少提供八個 NAT IP 位址。NAT 位址不是取用者端點位址，而是在提供者端用於轉換流量。請避免與其他設計重疊，也不要隨意重複使用。如果服務部署在多個前端組態上，或連線量很大，請依實際拓撲評估文件所列的擴充與子網路需求。

建立服務後，Azure 會產生全域唯一的別名。將該別名或資源 URI 分享給已核准的取用者。請謹慎設定可見性與自動核准權限。服務可以允許特定訂用帳戶檢視或要求連線，而核准則決定所要求的連線是否可供使用。每個租用戶都需要審查時，手動核准很有價值。對受信任的訂用帳戶集合啟用自動核准可減少作業工作，但範圍應限於預定的身分識別。

提供者可以檢查收到的 private endpoint 連線，並核准或拒絕要求。處於待處理或已拒絕狀態的端點無法傳送應用程式流量。核准不等同於應用程式授權。連線後，應用程式仍需執行自己的身分識別檢查、權杖、憑證或其他控制。私人網路位置不能證明呼叫者應該存取金融資料。

### 規劃取用者端點

部署前，請選擇端點網路介面所在的 VNet 與子網路。端點必須與其 VNet 位於相同區域及訂用帳戶。檢查子網路原則與位址容量。端點在其生命週期中會使用該子網路的一個私人位址。目標服務可能會公開多個子資源，例如特定的儲存體服務端點。選錯子資源可能會建立有效的網路介面，但無法連線至預期的應用程式元件。

取用者需提供資源 ID 或別名、目標子資源、連線方法，以及選填的要求訊息。如果取用者沒有權限核准提供者端的連線，請使用手動核准工作流程，並在訊息中附上環境、工作負載與聯絡方式的參照。檢查產生的連線狀態。只有已核准的連線才能用來傳送流量。

private endpoint 可從其 VNet、適當建立對等互連的 VNet，以及透過 VPN 或 ExpressRoute 連線的內部部署環境存取。網路路由與 DNS 都必須正常運作。只有私人位址並不能確保用戶端會將服務主機名稱解析至該位址。DNS 組態會在配套課程中介紹，但從一開始就應納入端點設計。

### 比較 service endpoint 與 Private Link service 模式

| 設計 | 提供者設定 | 取用者設定 | 網路結果 |
| --- | --- | --- | --- |
| Azure PaaS 私人存取 | 受支援的 Azure 資源 | 對資源與子資源建立 private endpoint | 取用者 VNet 中具有私人 IP 的介面 |
| 組織的共用服務 | Standard Load Balancer 與 Private Link service | 使用別名或資源 ID 建立 private endpoint | 取用者透過私人路徑連線至提供者服務 |
| Service endpoint | 在子網路上啟用 service endpoint，並更新服務防火牆 | 無需端點 NIC 或提供者核准 | VNet 身分識別透過 Azure 網路連線至服務公用端點 |
| VNet 對等互連 | VNet 位址空間與對等互連原則 | 在兩個網路中建立對等關係 | 對等互連 VNet 之間可進行網路層級連線 |

當提供者需要透過獨立連線，將自有服務私人地提供給許多取用者 VNet 時，請使用 Private Link service。若需求是存取受支援的 Azure 服務，並由子網路身分識別控制，且不需要私人 IP 端點，請使用 service endpoint。若需要廣泛的路由存取，請使用對等互連進行網路對網路連線。這些模式分別解決不同的信任與路由問題。

## 實際運作方式

金融服務提供者有 `vnet-provider`，並將應用程式放在 Standard Load Balancer `slb-reporting` 後方。應用程式會在負載平衡器後端連接埠接聽。提供者使用指定的負載平衡器前端與專用 NAT 子網路建立 Private Link service。團隊配置足夠的 NAT 位址，確認它們不會與提供者路由重疊，並設定服務要求新租用戶的連線一律經過手動核准。

服務負責人將產生的別名複製到取用者上線要求單。取用者工程師透過提供者核准的管道驗證別名，在 `vnet-finance-app` 中建立 private endpoint，選取文件中指定的目標子資源，並提供類似 `finance-prod reporting API change 1842` 的要求訊息。提供者會在核准前檢查訂用帳戶、要求者與預定環境。兩個團隊都會等候連線狀態變為已核准，且端點完成佈建。

提供者會驗證後端健康狀態與應用程式授權。取用者會驗證名稱解析，並使用一般服務主機名稱呼叫 API。他們不會將主機名稱改成硬編碼 IP，因為這會略過以 DNS 為基礎的容錯移轉與憑證名稱行為。取用者的測試必須從 VNet 或可路由至 private endpoint 的已連線網路發出。

良好的驗收紀錄應包含端點資源 ID、目標資源、子資源、私人 IP、DNS 結果、核准狀態、提供者 NAT 範圍，以及成功通過驗證的應用程式要求。紀錄也應包含一項負向測試，證明未核准的端點無法連線。提供者會監控連線要求，並拒絕過期或無法辨識的要求。取用者服務退役時，兩個團隊會協調移除端點與清除連線。

簡易網路示意如下：

```text
取用端應用程式 -> 取用端私人端點 IP -> Private Link 網路
             -> 提供者 NAT IP -> Standard Load Balancer -> 服務執行個體
```

箭頭表示連線方向，不代表提供者可以向取用者 VNet 發起工作階段。如果安全審查人員要求後端顯示原始取用者來源位址，請說明提供者端的 NAT 行為，並使用應用程式身分識別或另有支援的用戶端身分識別訊號進行歸屬追蹤。

:::predict 取用者私人端點有私人 IP，且用戶端會將服務名稱解析到該位址，但提供者連線狀態仍為 Pending。應用程式團隊應先排查服務接聽程式嗎？
先由雙方負責人確認提供者端核准和端點佈建。Pending 核准代表連線尚不可用，即使用戶端已有網路介面和 DNS 回覆也一樣。透過核准管道確認要求的資源、訂用帳戶和預定環境。核准後測試已驗證的應用程式請求，並保留連線狀態作為驗收證據。
:::

```oca-lab
{
  "id": "az700-private-link-provider-approval",
  "type": "branch",
  "title": "驗證提供者核准與取用者授權",
  "start": "first",
  "nodes": {
    "first": {
      "prompt": "取用者端點有私人 IP 且 DNS 可解析，但提供者狀態為 Pending。上線負責人首先應驗證什麼？",
      "choices": [
        {
          "label": "向提供者確認目標資源與訂用帳戶，取得核准，並等候連線進入已佈建狀態。",
          "verdict": "best",
          "outcome": "應先經過提供者預定的核准邊界，再開始應用程式測試。",
          "explain": "服務發布和連線接受由提供者控制。取用者網路介面和 DNS 回覆無法證明服務連線可用。",
          "next": "second"
        },
        {
          "label": "改用公用路由取代端點，讓應用程式立即連上服務。",
          "verdict": "avoid",
          "outcome": "取用者會在提供者要求尚未解決時繞過預定的私人服務連線。",
          "explain": "Pending 要求不等於核准的連線。透過核准管道確認目標資源和要求者，再等候提供者核准及佈建。"
        }
      ]
    },
    "second": {
      "prompt": "連線狀態已是 Approved，API 請求也到達服務，但收到授權錯誤。雙方接下來應檢查什麼？",
      "choices": [
        {
          "label": "因私人 IP 連線代表用戶端可信任，所以核准所有待處理的取用者要求。",
          "verdict": "avoid",
          "outcome": "未經驗證的取用者可能取得路徑，而應用程式授權錯誤仍未解決。",
          "explain": "私人網路位置不能證明呼叫者身分或權利。只核准預定連線，並另外強制執行應用程式授權。"
        },
        {
          "label": "檢查該請求的應用程式身分與授權判斷；維持私人端點路徑不變。",
          "verdict": "best",
          "outcome": "雙方將網路連線與服務的應用程式存取決策分開處理。",
          "explain": "Private Link 提供私人連線，不提供應用程式授權。應驗證呼叫者身分和服務權限，不要擴大網路存取。"
        }
      ]
    }
  }
}
```

:::warning 常見陷阱
- 將提供者資源稱為 private endpoint。提供者發佈的是 Private Link service，取用者建立的是 private endpoint。
- 在標準 Private Link service 架構中使用 Basic Load Balancer。文件指定的服務路徑需要 Standard Load Balancer。
- 將 NAT IP 視為取用者端點位址。這些是提供者端經過轉換的來源位址。
- 忘記待處理核准會阻擋流量。請在兩端確認連線狀態。
- 假設提供者可以向取用者發起連線。單向連線由取用者發起。
- 將私人連線視為唯一的授權控制。也要強制執行應用程式身分識別與最低權限。
:::

:::exam-lens 考試重點
- 區分提供者端的 Private Link service 與取用者端的 private endpoint。
- 辨識標準服務架構中的 Standard Load Balancer 與提供者 NAT 子網路。
- 取用者連線時使用別名或資源 ID，以及正確的目標子資源。
- 判讀待處理、已核准、已拒絕與已中斷連線等連線狀態。
- 根據所需範圍與信任邊界，選擇 Private Link service、service endpoint 或 VNet 對等互連。
:::

## 摘要

- Private Link service 讓提供者可將自有服務以私人方式提供給取用者 VNet。
- 標準部署使用 Standard Load Balancer 與提供者端 NAT IP 組態。
- 取用者使用資源 ID 或別名建立 private endpoint 並發起連線。
- 提供者控制要求核准，應用程式仍負責控制使用者授權。
- 正式部署前，請規劃位址容量、目標子資源、路由與 DNS。
