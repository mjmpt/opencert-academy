---
id: az700-l-security-2
exam: az-700
exam_version: Skills measured as of July 27, 2026
objective_ids:
- az700-security-2
lang: zh-hant
title: 部署及管理 Azure Firewall 與安全中樞
summary: 選擇 Azure Firewall 規則類型、部署架構和原則範圍，然後透過 Firewall Manager 驗證路由與管理方式。
origin: ai-draft
sources:
- url: https://learn.microsoft.com/en-us/azure/firewall/overview
  title: Azure Firewall overview (Microsoft Learn)
  checked: '2026-12-13'
  expect:
  - Azure Firewall is a cloud-native, intelligent network firewall security service
  - It's a fully stateful firewall as a service
  - 'Azure Firewall is available in three SKUs: Basic, Standard, and Premium'
- url: https://learn.microsoft.com/en-us/azure/firewall/tutorial-firewall-deploy-portal
  title: Deploy and configure Azure Firewall using the Azure portal (Microsoft Learn)
  checked: '2026-12-13'
  expect:
  - create a simplified single virtual network with two subnets
  - Configure an application rule to allow access to www.google.com
  - The www.google.com request should succeed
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
一家區域性保險公司正將理賠應用程式移至 Azure。安全要求包括檢查輸出流量、控管輸入服務發布，以及採用一套可集中審查的原則模型。網路團隊有一個中樞 VNet 和數個工作負載輪輻，但目前規則分散在不同設備中，變更票單也很難稽核。本課程將選擇受支援的 Azure Firewall 設計，並在適當範圍套用原則。
:::

## 必須了解的內容

### Firewall 角色與流量路徑

Azure Firewall 是受管理的具狀態網路安全服務。它會依據已設定的網路、應用程式和威脅情報規則篩選流量。具狀態檢查表示，允許連線的回應封包會作為該流量的一部分受到追蹤。它不是主機防火牆，而且將其放在中樞中不會自動強制所有輪輻封包都經過它。路由必須將預期流量導向防火牆，且防火牆必須有允許該流量的規則。

選擇規則之前，先將需求分成不同的流量類別。網路規則會比對位址、通訊協定和連接埠條件。應用程式規則支援輸出 HTTP、HTTPS 及其他受支援的應用程式通訊協定，並可使用完整網域名稱等目的地。NAT 規則會轉譯輸入目的地。這些規則類型各自解決不同問題。目的地是固定私人位址和連接埠時，適合使用網路規則；需求指定核准的服務端點時，應用程式規則會更清楚。不要只因為撰寫快速，就使用寬泛的網路允許規則。

Azure Firewall 原則提供可重複使用的位置，用來管理規則集合和設定。原則可以與防火牆建立關聯，也可以繼承自父原則，以便建立中央基準和範圍較窄的區域原則。規則集合群組可建立管理上的組織架構並設定優先順序。在集合內，規則順序和動作會決定流量是允許還是拒絕。若本機編輯似乎未生效，請檢查有效原則及其繼承關係。Azure Firewall Manager 可協調多個防火牆和安全虛擬中樞的原則與部署。防火牆負責檢查流量；Manager 是用來組織部署和原則的管理平面。

### 選擇部署架構

中樞與輪輻設計通常會將防火牆放在中樞，並透過使用者定義路由，讓輪輻輸出流量經過防火牆。中樞需要文件指定的 AzureFirewallSubnet，其位址範圍必須符合所選防火牆設定的部署需求。工作負載子網路應與防火牆子網路分開。某些管理設定可能需要專用管理子網路。核准位址規劃之前，請在部署頁面確認目前的大小和 SKU 需求。

SKU 的選擇取決於所需功能和流量特性。請依據專案需求，比較可用功能、擴展行為、可用性需求和作業模式。不要假設每個 SKU 都具備所有防火牆功能，也不要假設變更功能選擇不會造成部署上的影響。正式環境選擇之前，請查看 Microsoft 目前的 SKU 比較資料。Firewall Manager 也可以將 Azure Firewall 部署到 Azure Virtual WAN 中樞，作為安全虛擬中樞。此架構透過 Virtual WAN 和 Manager 工作流程管理，不能將虛擬中樞視為一般 VNet 子網路。

### 原則範圍與作業控管

對於必須一致套用的控制措施，例如核准的輸出目的地或威脅情報設定，請使用父原則。若某個區域需要工作負載專用的額外規則，則附加子原則。記錄每個規則集合群組的負責人、優先順序，以及用來說明其合理性的票單或服務。中央原則可以減少設定偏差，但無法取代路由審查、診斷或變更控管。

防火牆記錄和計量是重要的作業證據。若調查和警示需要診斷資料，請將資料傳送至 Log Analytics 等受支援的目的地。確認已啟用診斷類別和目的地。部署成功本身並不能證明路由路徑會經過防火牆，也不能證明作業團隊看得到遭拒的流量。

### 比較常見選項

| 需求 | 適當的控制項 | 原因 |
| --- | --- | --- |
| 允許輪輻工作負載連線至一個私人服務連接埠 | 網路規則 | 目的地是位址和傳輸連接埠 |
| 允許輸出至指定的 Web 服務 | 應用程式規則 | 原則可以指定目的地應用程式名稱 |
| 透過轉譯後的輸入位址發布服務 | NAT 規則 | 目的地位址或連接埠會經過轉譯 |
| 將基準套用至多個受管理防火牆 | 搭配 Manager 使用 Firewall Policy | 集中管理原則有助於維持一致的管理方式 |
| 在 Virtual WAN 中樞檢查流量 | 安全虛擬中樞部署 | 防火牆已整合至 Virtual WAN 中樞架構 |

## 實際運作方式

一張變更票單要求理賠輪輻透過 HTTPS 連線至廠商 API，並要求中央基準持續生效。網路團隊先確認輪輻路由會將預設網際網路流量傳送至中樞防火牆。接著建立或選取原則、加入範圍明確的應用程式規則、建立原則關聯，並測試實際路徑。

下列 Azure CLI 範例示範如何建立原則和規則集合群組。應依照變更環境中安裝的 Azure CLI 模組版本，核對資源名稱和命令參數。此範例使用應用程式規則指定 HTTPS 目的地，而不是開放任意輸出 TCP 流量。

```bash
az network firewall policy create \
  --resource-group rg-network \
  --name claims-policy \
  --location eastus

az network firewall policy rule-collection-group create \
  --resource-group rg-network \
  --policy-name claims-policy \
  --name claims-egress \
  --priority 300
```

在入口網站或版本相符的部署範本中，將應用程式規則集合加入群組，設定允許動作、來源位址為理賠子網路、通訊協定為 HTTPS 且連接埠為 443，並指定廠商 API FQDN。將建立的原則與防火牆建立關聯。此範例刻意不臆測廠商主機名稱。票單負責人必須提供確切端點，而應用程式團隊必須確認是否會使用重新導向或次要端點。

依序進行以下驗證：

1. 檢查理賠工作負載介面上的有效路由表。確認預設路由或所需的更特定前綴指向防火牆私人 IP。
2. 確認防火牆原則與預期的防火牆建立關聯，且規則位於預期的集合群組中。
3. 確認來源子網路與實際工作負載位址相符，且目的地主機名稱與應用程式請求相符。
4. 檢查測試時段的防火牆診斷資料。記錄到拒絕事件可能表示原則不符；若沒有記錄，可能表示路由繞過了防火牆，或尚未設定診斷。
5. 分別測試應用程式名稱解析和 TLS。防火牆允許流量，不代表 DNS、憑證或遠端服務正常運作。

安全 Virtual WAN 中樞的工作流程有所不同。建立或選取虛擬中樞，透過 Firewall Manager 啟用安全中樞功能，選擇防火牆部署設定，建立原則關聯，然後設定路由意圖或中樞路由，讓所需的流量類別經過檢查。確認哪些流量會經過安全中樞，哪些流量會留在本機。這可避免誤以為只要附加原則就會變更所有路由。

### 防火牆證據檢視案例

通往防火牆的路由只是證據的一部分。針對確切目的地，檢查工作負載 NIC 的有效路由，確認下一個躍點指向預定防火牆。接著驗證防火牆已關聯預期原則，而且規則集合群組和優先順序已生效。草稿原則中的規則若未關聯至接收流量的防火牆，就不會產生作用。確認應用程式請求的來源位址和目的地 FQDN，包括文件記載的重新導向或次要主機名稱。

使用短暫且受控的測試時段，將工作負載請求時間與防火牆診斷資料比較。若出現 deny，先記錄規則和確切流量，再要求範圍有限的變更。若沒有事件，檢查診斷資料是否涵蓋相關類別，以及路由是否真的經過防火牆。任何核准變更後，重新測試相同主機名稱，並檢查網路事件與應用程式回應。防火牆允許事件不代表 DNS、TLS 或廠商服務已成功。
:::predict Claims 子網路有通往中樞 firewall 的路由，但對廠商 API 的 HTTPS 請求逾時，防火牆記錄中也沒有 deny 事件。擴大規則前，變更負責人應檢查什麼？
確認來源的有效路由、防火牆原則關聯、診斷設定，以及應用程式規則所需的確切目的地主機名稱和通訊協定。沒有 deny 記錄可能表示流量繞過防火牆，或診斷範圍未涵蓋測試時段。變更原則前，將定時請求與防火牆及應用程式記錄比較。不要以廣泛輸出 TCP 存取取代具名目的地需求。
:::

:::warning 常見陷阱
- **把防火牆部署視為自動插入流量。** 請針對每種預期流量檢查有效路由和中樞路由設定。
- **對所有 Web 目的地都使用網路規則。** 若原則針對指定的 Web 服務且通訊協定受支援，請優先使用應用程式規則。
- **將工作負載資源放在防火牆子網路中。** 將必要的防火牆子網路保留為專用子網路，並依照目前的部署指引確認位址大小。
- **編輯子原則時未檢查繼承關係。** 變更規則之前，請檢查父原則和子原則的鏈結，以及有效的優先順序。
- **混淆 Manager 與資料平面。** Firewall Manager 負責組織和管理部署；Azure Firewall 負責評估流量。
- **假設連線成功就代表流量經過檢查。** 請驗證路由和記錄。工作負載可能透過繞過路徑連線至目的地。
:::

:::exam-lens 考試重點
- 將流量需求對應至網路、應用程式或 NAT 規則。
- 根據文件所述功能和部署需求，選擇受支援的防火牆 SKU。
- 區分防火牆原則和 Firewall Manager 的職責。
- 說明會將流量傳送至 Azure Firewall 的中樞與輪輻路由路徑。
- 了解安全 Virtual WAN 中樞需要適當的部署和路由設定。
:::

## 摘要

- Azure Firewall 是具狀態的受管理網路安全服務。
- 路由決定流量是否會到達防火牆接受檢查。
- 網路、應用程式和 NAT 規則分別處理不同的比對與轉譯需求。
- Firewall Policy 儲存規則和設定；Firewall Manager 負責協調管理。
- 安全 Virtual WAN 中樞需要正確的防火牆原則和路由設定。
- 分別驗證有效路由、原則範圍、診斷資料和應用程式行為。
