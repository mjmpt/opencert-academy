---
id: az700-l-private-1b
exam: az-700
exam_version: Skills measured as of July 27, 2026
objective_ids:
- az700-private-1
lang: zh-hant
title: 使用私人端點整合 DNS 與混合式網路
summary: 規劃私人 DNS、解析器轉送、路由，以及內部部署系統對私人端點的存取，同時保留服務主機名稱。
origin: ai-draft
sources:
- url: https://learn.microsoft.com/en-us/azure/private-link/private-endpoint-dns
  title: Azure Private Endpoint DNS configuration (Microsoft Learn)
  checked: '2026-12-13'
  expect:
  - correctly configure your DNS settings to resolve the private endpoint IP address
  - A private DNS zone can be linked to your virtual network
  - DNS resolution and access control are independent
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
某製造商在生產 VNet 中，為 Azure Storage 帳戶設定了私人端點。內部部署的組建系統透過 ExpressRoute 私人對等互連連線至 Azure，但從組建網路解析儲存體主機名稱時，仍會取得公用位址。安全團隊封鎖了公用存取，因此即使 VNet 連線正常，組建仍會失敗。你必須修正 DNS 解析，並驗證完整的內部部署路徑，同時不變更應用程式連接字串。
:::

## 必須了解的事項

### 私人端點連線有兩個層面

端點會在子網路中建立私人 IP 介面，並連線至支援的 Azure 服務或 Private Link 服務。網路路徑會將封包傳送至該位址。DNS 則會告訴用戶端要使用哪個位址連線至服務主機名稱。兩者都必須正確。用戶端可能有通往私人 IP 的有效路由，但仍會因解析到公用服務位址而連線失敗。反過來說，即使 DNS 傳回私人位址，缺少路由或網路路徑遭封鎖也會導致無法連線。

對許多 Azure 服務而言，應用程式會繼續使用相同的公用服務 FQDN。公用 DNS 會傳回 CNAME 鏈結，而私人 DNS 區域會在已連結的虛擬網路內覆寫解析結果，使鏈結解析至私人端點位址。這能保留應用程式連接字串和 TLS 主機名稱驗證。請勿在應用程式組態中將服務主機名稱改成 IP。服務憑證是為主機名稱核發，而不是為私人位址核發。

私人 DNS 區域必須使用 Microsoft 文件所述的服務專用區域名稱。私人端點上的區域群組可讓端點與 DNS 記錄關聯保持一致。將區域連結至 VNet 後，使用該 VNet 的 Azure DNS 解析功能的用戶端便能取得私人記錄。端點 NIC 包含檢查記錄所需的 FQDN 和私人位址詳細資料。hosts 檔案項目適合用於範圍有限的測試，但不適合作為正式環境的 DNS 設計。

### 規劃混合式用戶端的 DNS

內部部署用戶端不會自動查詢 Azure 私人 DNS 區域。DNS 查詢必須抵達能從已連結 Azure 區域取得答案的解析器路徑。一種做法是在可透過 VPN 或 ExpressRoute 到達的 VNet 中，使用 Azure DNS Private Resolver 的輸入端點。內部部署 DNS 會將服務的私人 DNS 後綴以條件式轉送方式指向解析器的輸入 IP。另一種受支援的設計，是使用可解析私人區域的 Azure DNS 伺服器。架構必須同時納入查詢路徑和資料路徑。

請讓轉送規則保持明確。服務私人連結區域的條件式轉送規則，應指向能查看已連結區域的 Azure 解析器。除非 DNS 架構明確支援遞迴和公用解析，否則請勿將所有公用 DNS 查詢轉送至隔離的解析器。若仍有其他端點需要使用公用區域，請勿在沒有轉送那些記錄的計畫下取代該區域。範圍過廣的覆寫可能導致無關的用戶端無法正確解析服務。

DNS 解析與授權彼此獨立。公用查詢可能會顯示指向私人連結命名空間的 CNAME，但不會揭露私人端點位址，也不會授予服務存取權。若停用了公用網路存取、防火牆未包含呼叫端、私人端點尚未核准，或應用程式身分識別沒有權限，服務仍可能拒絕連線。請診斷失敗的層面，不要把 DNS 當成存取控制。

### 內部部署網路路徑

若要進行混合式存取，用戶端網路必須能透過已連線的 Azure VNet 路由至私人端點 IP。VPN 或 ExpressRoute 提供傳輸，而路由公告、使用者定義路由和防火牆原則則決定是否可連線。只有在設計支援的情況下，對等互連的 VNet 才能提供轉送功能。VNet 對等互連不會自動提供透過另一個 VNet 的任意轉送。請確認用戶端網路的有效路由，並確認安全性原則允許目的地和服務連接埠。

私人端點會使用其 VNet 子網路中的 IP。請規劃可路由的位址範圍，並確保不與內部部署網路重疊。如果有多個端點，請確保其位址位於公告的 VNet 前綴內，且路由不會將目的地傳送至其他站點。從相同 VNet 中的 Azure VM 執行連線測試，並不足以證明內部部署用戶端具有相同的路由或 DNS 答案。

必須了解目標子網路和服務所適用的私人端點原則與網路安全控制。端點提供私人連線，但服務的網路存取設定和端點連線核准仍然重要。停用公用端點後，只要私人端點、DNS、路由和應用程式授權設定正確，仍可成功進行私人存取。

### 分層疑難排解

先確認應用程式使用的確切服務 FQDN。在受影響的內部部署主機上查詢該名稱，並記錄完整的 CNAME 鏈結和最終位址。將答案與私人端點 NIC 位址比較。如果傳回公用位址，請檢查條件式轉送、解析器連線能力、私人區域連結狀態，以及區域群組記錄。不要一開始就新增靜態主機項目，掩蓋解析器的根本問題。

如果名稱解析至私人位址，請測試路由和傳輸。確認內部部署路由表包含透過 Azure 連線通往私人端點子網路的路由。在適用的情況下檢查防火牆和 NSG。接著測試目標服務連接埠，並檢查端點連線狀態。最後，使用一般主機名稱測試驗證和服務授權。這個順序可區分 DNS、路由、端點核准、服務網路原則和身分識別問題。

| 徵兆 | 可能的層面 | 首要檢查項目 |
| --- | --- | --- |
| 主機解析至公用 IP | DNS 轉送或區域連結 | 從受影響的用戶端查詢，並檢查條件式轉送規則 |
| 主機解析至私人 IP，但連線逾時 | 路由或網路篩選 | 有效路由、VPN 或 ExpressRoute 路徑，以及防火牆原則 |
| TCP 已連線，但服務拒絕要求 | 端點核准、服務原則或身分識別 | 連線狀態、服務防火牆和應用程式權限 |
| TLS 主機名稱不符 | 應用程式使用 IP 或錯誤主機名稱 | 還原服務 FQDN，並確認憑證名稱 |
| Azure VM 可運作，但內部部署失敗 | 混合式 DNS 或路由 | 比較內部部署的解析器答案和路由 |

## 實際運作方式

組建系統連線至 `stbuild01.blob.core.windows.net`。私人端點位於 `vnet-prod` 中的 `snet-private` 子網路。端點在 `10.50.8.0/24` 中有一個私人位址。服務專用的私人 DNS 區域已連結至 `vnet-prod`，而端點的 DNS 區域群組會建立預期的記錄。該 VNet 中的 Azure VM 會將儲存體主機名稱解析至私人端點位址。

DNS 團隊在可連線的解析器子網路中部署 Azure DNS Private Resolver 輸入端點。團隊記錄其私人 IP，並確認可從內部部署透過 ExpressRoute 私人對等互連連線至該 IP。內部部署 DNS 會新增一條將相關私人連結後綴轉送至該輸入端點的條件式轉送規則。團隊不會將所有網際網路名稱都轉送至該端點。複寫完成後，組建主機會查詢其設定的 DNS 伺服器，並確認結果是端點的私人 IP。

網路團隊會檢查私人端點子網路前綴是否已公告至資料中心，或透過其他方式路由至資料中心，並確認該前綴不會與其他內部部署範圍重疊。防火牆允許組建子網路透過文件所述的通訊協定和連接埠連線至儲存體服務。私人端點連線已核准，且儲存體帳戶網路原則已設定為支援預期的私人存取。組建工具繼續使用原本的儲存體主機名稱，以保留 TLS 驗證。

驗證程序會記錄每個階段：

```text
nslookup stbuild01.blob.core.windows.net
# 確認最後回傳的位址是私人端點位址。

tracert 10.50.8.12
# 確認路徑進入預期的 Azure 私有路由。

curl -I https://stbuild01.blob.core.windows.net/
# 確認服務透過主機名稱和原則回應。
```

這些命令是診斷範例。即使 DNS 和傳輸正常，Storage API 仍可能對未經驗證的要求傳回授權回應。這與逾時或名稱解析錯誤不同。請在變更單中記錄解析器、傳回的位址、TCP 結果、端點核准狀態和應用程式身分識別結果。如果 DNS 正確但路由失敗，請聯絡負責網路路徑的人員。如果傳輸正常但服務拒絕存取，請檢查服務防火牆、端點連線狀態和身分識別權限。

:::predict 混合式用戶端可路由到私人端點子網路，但從內部部署解析器執行 `nslookup`，儲存體服務仍回傳公用位址。網路團隊接下來應驗證什麼？
追蹤內部部署用戶端經過設定解析器和轉送規則到 Azure 私人 DNS 資料的 DNS 路徑。確認私人區域記錄和解析器連結對該用戶端可見，再與連線 VNet 中的查詢答案比較。通往私人端點的路由不會強制服務主機名稱以私人方式解析。不要硬編碼端點 IP 來取代支援的名稱解析設計。
:::

:::warning 常見陷阱
- 以為內部部署 DNS 會自動看見 VNet 私人 DNS 區域。請設定可連線的解析器和條件式轉送。
- 在應用程式中將私人 IP 寫死。請保留服務主機名稱，以供 TLS 和服務路由使用。
- 將公用 CNAME 視為流量使用公用服務路徑的證明。請追蹤完整解析鏈結並檢查最終答案。
- 將 DNS 解析成功視為已取得授權。請分別檢查端點核准、服務網路原則和身分識別。
- 只從 Azure VM 測試。請從實際的內部部署用戶端網路重複 DNS 和路由測試。
- 取代現有的公用 DNS 區域，卻未考量其他記錄和用戶端。
:::

:::exam-lens 考試重點
- 規劃私人 DNS 區域連結和區域群組，以解析端點名稱。
- 透過受支援的解析器和條件式轉送，將內部部署 DNS 連線至 Azure 私人區域。
- 追蹤混合式用戶端透過 VPN 或 ExpressRoute 通往私人端點位址的路由。
- 區分 DNS 失敗、路由失敗、端點核准、服務防火牆和身分識別拒絕。
- 保留服務 FQDN，確保 TLS 和應用程式連線行為維持有效。
:::

## 摘要

- 私人端點同時需要私人網路路由和正確的 DNS 答案。
- 私人 DNS 區域會提供私人位址，同時讓用戶端保留一般服務 FQDN。
- 內部部署用戶端需要透過 DNS 轉送至能查看已連結區域的 Azure 解析器。
- VPN 或 ExpressRoute、路由和防火牆原則會將流量傳送至端點子網路。
- 名稱解析不會核准端點，也不會授權資料存取。
