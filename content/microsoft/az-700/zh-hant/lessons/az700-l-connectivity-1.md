---
id: az700-l-connectivity-1
exam: az-700
exam_version: Skills measured as of July 27, 2026
objective_ids:
- az700-connectivity-1
lang: zh-hant
title: 設計 Azure 站對站 VPN 閘道
summary: 選擇站對站 VPN 模型、閘道設定與可用性設計，接著疑難排解其路由與通道路徑。
origin: ai-draft
sources:
- url: https://learn.microsoft.com/en-us/credentials/certifications/resources/study-guides/az-700
  title: AZ-700 study guide (Microsoft Learn)
  checked: '2026-12-12'
  expect:
  - Design a site-to-site VPN connection
  - Select an appropriate virtual network gateway stock-keeping unit
  - Diagnose and resolve virtual network gateway connectivity issues
- url: https://learn.microsoft.com/en-us/azure/vpn-gateway/vpn-gateway-about-vpn-gateway-settings
  title: About VPN Gateway (Microsoft Learn)
  checked: '2026-12-12'
  expect:
  - A virtual network gateway is composed of two or more Azure-managed VMs
  - The gateway type determines how the virtual network gateway is used
  - Route-based VPN gateways are built on a different platform
- url: https://learn.microsoft.com/en-us/azure/vpn-gateway/tutorial-site-to-site-portal
  title: Create a site-to-site VPN connection (Microsoft Learn)
  checked: '2026-12-12'
  expect:
  - Create a local network gateway
  - Azure VPN gateway and your on-premises VPN device
  - In this tutorial, you use the Azure portal
- url: https://learn.microsoft.com/en-us/azure/vpn-gateway/about-gateway-skus
  title: About gateway SKUs (Microsoft Learn)
  checked: '2026-12-12'
  expect:
  - SKU that satisfies your requirements based on the types of workloads
  - They have zone-redundant options and are recommended for all new deployments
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
一家區域零件經銷商正將庫存與派送系統遷移至 Azure。其資料中心有兩條網際網路線路和一對邊界防火牆，而 Azure 應用程式必須在任一邊界設備進行計畫性維護期間仍可連線。設計審查發現，提議的單一 VPN 閘道連線會留下隱藏的單點故障。你需要選擇閘道架構、挑選合適的 SKU，並建立 Azure 端的站對站 (S2S) 連線，同時避免將閘道備援誤認為完整的應用程式可用性。
:::

## 你需要了解的事項

### 選擇資源前先追蹤連線路徑

S2S VPN 會透過公用網際網路，在 Azure 虛擬網路閘道與客戶端邊緣 VPN 裝置之間建立 IPsec 通道。Azure 閘道會部署在專用的 `GatewaySubnet` 中；客戶端裝置則以 Azure 中的區域網路閘道表示。區域網路閘道是設定物件，記錄遠端 VPN 裝置的公用 IP 位址，以及該裝置後方可連線的私人位址前綴。它不是虛擬設備，也不會自行建立通道。

Azure 虛擬網路閘道是受管理的 VPN 端點。它屬於一個虛擬網路，並與該網路的閘道子網建立關聯。VPN 裝置必須有 Azure 可連線的公用端點，以及相容的 IPsec/IKE 設定。兩端需要相符的提案、共用金鑰或其他已設定的驗證資料，以及一致的流量選取器或路由交換行為。即使通道顯示已連線，應用程式流量仍可能失敗，因為公告的前綴、有效路由、安全性規則或主機防火牆設定錯誤。

將路徑視為一連串環節：應用程式子網、有效路由、Azure VPN 閘道、加密的網際網路路徑、客戶端閘道、遠端路由，以及目的地。逐一測試每個環節。這能避免常見的支援錯誤：實際故障是前綴重疊或缺少回程路由，卻一再修改加密設定。

### 區分閘道執行個體韌性與站點韌性

VPN 閘道 SKU 會決定功能與規模特性。請依據目前 Azure 文件所列的必要輸送量、通道數量、功能支援與可用性設計來選擇。不要只看名稱就做選擇。SKU 系列與功能會變動，部分閘道功能需要特定世代或部署模型。正式部署前請確認目前的功能表，並驗證預定 SKU 同時支援所需的 VPN 類型與備援模式。

設計可用性時，請區分主動待命與主動主動。主動待命模式中，Azure 會運作一個主要執行個體和一個待命執行個體。計畫性或非計畫性容錯移轉會改變處理流量的執行個體。主動主動模式中，兩個閘道執行個體都能建立通道，客戶端裝置必須分別與每個 Azure 執行個體建立通道。如果設計宣稱端對端可用性，客戶端邊界也應有備援裝置或介面。兩個 Azure 執行個體連到一台未供電的客戶端防火牆，無法保護遠端端點。

在支援的情況下，區域備援閘道部署可因應可用性區域故障。這與配置兩個客戶端邊界裝置是不同的設計面向。韌性設計應記錄預期可承受的故障類型：執行個體維護、Azure 區域中斷、客戶端裝置故障，或網際網路線路中斷。接著將每種故障對應到經過測試的替代路徑。未確認路由收斂與應用程式本身的重試行為前，請勿承諾可不間斷地容錯移轉。

### 謹慎選擇原則式或路由式 VPN

路由式 VPN 使用 IP 轉送與路由，決定哪些流量進入通道。這是 Azure VPN 閘道的一般模型，並支援多種拓撲與功能，包括動態路由，以及在所選設定允許時建立多個連線。原則式 VPN 使用流量選取器，有時也稱為加密網域，來指定通道所保護的本機和遠端位址範圍。它適用於某些舊型裝置和受限的互通情境，但功能支援範圍較窄。

如果合作夥伴防火牆支援路由式 VPN，除非有文件明確記載的需求，否則請使用路由式 VPN。如果合作夥伴要求使用原則式選取器，請先檢查 Azure 支援的原則式設定及其限制，再決定採用。不要以為「原則」一詞指的是 Azure Firewall 原則。兩者無關：前者描述 IPsec 流量選取，後者管理防火牆規則。

### 位址規劃與路由先決條件

Azure VNet、遠端站點和所有傳輸網路的位址空間都必須互不重疊，才能進行一般路由。區域網路閘道的位址前綴描述通道遠端的網路。前綴錯誤可能導致 Azure 將流量送入通道，而遠端裝置卻將回覆送往其他位置。請維護經審查的遠端前綴與公用端點權威資料來源，並在站點網路變更時透過變更管制更新。

如果 Azure 閘道設定和客戶端裝置都支援邊界閘道協定 (BGP)，路由式連線就能使用 BGP。BGP 會交換路由並減少手動維護前綴的工作，但無法修正錯誤的位址規劃，也不能免除檢查路由公告、對等互連狀態和路由選擇的必要性。若未使用 BGP，請準確設定區域網路閘道前綴，並在遠端網路變更時維護這些設定。

## 實際運作方式

這家經銷商的 Azure VNet `vnet-hub` 使用位址範圍 `10.80.0.0/16`。資料中心使用 `10.20.0.0/16`，其邊界防火牆的公用位址為 `198.51.100.24`。IPAM 確認這些位址與其他已連線網路沒有重疊。網路團隊選擇路由式設計，以及目前功能表中符合輸送量和主動主動需求的閘道 SKU。以下 Azure CLI 範例說明 Azure 端的資源建立順序。請將範例值換成已核准的部署參數，並在變更時段使用前查閱目前的 CLI 參考文件。

首先建立專用的閘道子網。閘道資源需要使用指定的保留名稱建立子網：

```bash
az network vnet subnet create \
  --resource-group rg-network \
  --vnet-name vnet-hub \
  --name GatewaySubnet \
  --address-prefixes 10.80.255.0/27
```

建立公用 IP 資源和虛擬網路閘道。範例使用 VpnGw2AZ，這是 Microsoft 在目前的路由式閘道 CLI 操作指南中記載的 SKU。部署前，請依據目前的 SKU 表確認區域可用性與容量。

```bash
az network public-ip create \
  --resource-group rg-network \
  --name pip-vpngw-hub \
  --sku Standard \
  --allocation-method Static

az network vnet-gateway create \
  --resource-group rg-network \
  --name vpngw-hub \
  --vnet vnet-hub \
  --gateway-type Vpn \
  --vpn-type RouteBased \
  --sku VpnGw2AZ \
  --public-ip-addresses pip-vpngw-hub
```

使用遠端公用端點及其後方的前綴建立區域網路閘道。此處的位址前綴是遠端資料中心網路，而非防火牆的公用位址：

```bash
az network local-gateway create \
  --resource-group rg-network \
  --name lng-datacenter \
  --gateway-ip-address 198.51.100.24 \
  --local-address-prefixes 10.20.0.0/16
```

接著建立連線，並透過核准的祕密管理方式提供受保護的共用金鑰。請勿將正式環境金鑰放在 Shell 歷程記錄或已簽入的檔案中。安全的作業部署應使用組織的祕密存放區或安全的互動式工作流程。以下命令形式會在提示時使用變數，而不是直接嵌入範例祕密：

```bash
read -s -p 'VPN shared key: ' VPN_SHARED_KEY
az network vpn-connection create \
  --resource-group rg-network \
  --name conn-hub-datacenter \
  --vnet-gateway1 vpngw-hub \
  --local-gateway2 lng-datacenter \
  --shared-key "$VPN_SHARED_KEY"
unset VPN_SHARED_KEY
```

若採用主動主動模式，請規劃兩個 Azure 公用端點，並依照裝置廠商的 Azure 設定指引，從客戶端裝置分別對每個端點建立通道。兩端都要設定相符的 IPsec/IKE 參數。驗證通道狀態與雙向流量。在 Azure VM 上，檢查資料中心目的地的有效路由，接著測試應用程式連接埠。在客戶端裝置上，檢查對應路由、安全性原則計數器和回程路徑。記錄每項測試使用的通道。

### 比較部署選項

| 選項 | 適用情境 | 作業檢查 |
| --- | --- | --- |
| 路由式 VPN | 裝置支援新式路由 IPsec 設計，或需要動態路由 | 確認 SKU、BGP 支援和路由公告 |
| 原則式 VPN | 互通需求依賴特定流量選取器 | 確認 Azure 限制和選取器完全對稱 |
| 主動待命 | 可接受較簡單的客戶端設定，且已測試容錯移轉 | 確認待命行為和應用程式重試容忍度 |
| 主動主動 | 兩個 Azure 執行個體都應同時承載通道 | 設定兩個 Azure 端點和備援客戶端路徑 |
| 靜態前綴 | 遠端範圍很少變更，並透過變更管制管理 | 每次核准的變更後更新區域網路閘道前綴 |
| BGP | 支援路由交換，且能減少手動路由維護 | 驗證對等互連狀態、公告路由和選定路徑 |

:::predict 經銷商提議的 S2S 設計使用一個 VPN 閘道連線，而且任一邊界防火牆都可能進行維護；應驗證哪種閘道與連線設計？
使用區域備援的 active-active VPN 閘道，將兩個內部部署邊界都配置為受支援的連線，接著驗證每條路徑的路由與容錯移轉。閘道執行個體的韌性本身不能證明應用程式可用，因此應在受控的邊界維護時段測試完整服務。
:::

:::warning 常見陷阱
- **把區域網路閘道當成遠端裝置。**它是 Azure 中記錄遠端端點和前綴的中繼資料。實體或虛擬 VPN 裝置仍須自行設定。
- **依照舊圖表選擇閘道 SKU。**重新確認目前的區域和功能矩陣，並一併驗證輸送量、通道數量、BGP 和備援需求。
- **宣稱單一通道具有高可用性。**找出 Azure 端和客戶端的故障範圍，並在受控時段測試替代路徑。
- **需要路由式功能時卻使用原則式選取器。**選擇模式前，先確認合作夥伴的需求和 Azure 限制。
- **未更新區域網路閘道中的舊遠端前綴。**通道建立不代表路由正確。每次網路變更後，比對 Azure 和遠端路由表。
- **尚未檢查連線能力就修改 IKE 設定。**調整提案前，先確認公用端點連線能力、UDP/IPsec 處理、位址重疊和路由。
:::

:::exam-lens 考試重點
- 將虛擬網路閘道對應到 Azure 端，將區域網路閘道對應到遠端端點描述。
- 比較原則式選取器與路由式轉送，並了解兩者在功能上的取捨。
- 只有在比對所需功能和規模後，才選擇目前受支援的 VPN 閘道 SKU。
- 區分主動主動、主動待命和區域韌性，並了解客戶端邊界的需求。
- 將通道、路由交換、有效路由、安全性原則和回程路徑分開檢查，以進行疑難排解。
- 將 Azure Extended Network 納入 S2S 目標範圍，並了解何時適用有文件記載的延伸情境。
:::

## 摘要

- Azure S2S VPN 透過 IPsec 將受管理的虛擬網路閘道連接至客戶端 VPN 裝置。
- 區域網路閘道會記錄遠端公用位址與可連線的私人前綴。
- 閘道 SKU、通道模式、路由方法和可用性設計必須一併選擇。
- 路由式 VPN 是一般模型；原則式 VPN 適用於較受限的互通需求。
- 主動主動模式需要在兩個 Azure 執行個體上設定相符的通道，且客戶端邊界必須具備相應能力。
- 通道即使已連線，路由、前綴或回程路徑錯誤時，應用程式流量仍可能無法通過。
