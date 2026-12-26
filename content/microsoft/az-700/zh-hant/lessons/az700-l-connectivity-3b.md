---
id: az700-l-connectivity-3b
exam: az-700
exam_version: Skills measured as of July 27, 2026
objective_ids:
- az700-connectivity-3
lang: zh-hant
title: ExpressRoute 對等互連、閘道與路由作業
summary: 設定電路對等互連和閘道連線，接著分析路由、加密與故障偵測。
origin: ai-draft
sources:
- url: https://learn.microsoft.com/en-us/credentials/certifications/resources/study-guides/az-700
  title: AZ-700 study guide
  checked: '2026-12-12'
  expect:
  - Create and configure an ExpressRoute gateway
- url: https://learn.microsoft.com/en-us/azure/expressroute/expressroute-circuit-peerings
  title: ExpressRoute circuits and routing domains
  checked: '2026-12-12'
  expect:
  - Each peering consists of a pair of independent BGP sessions
  - An ExpressRoute circuit can have one or both peerings enabled
  - Each circuit has a fixed bandwidth
- url: https://learn.microsoft.com/en-us/azure/expressroute/expressroute-howto-linkvnet-portal-resource-manager
  title: Connect a VNet to an ExpressRoute circuit
  checked: '2026-12-12'
  expect:
  - Ensure that Azure private peering gets configured
  - link a virtual network to Azure ExpressRoute circuits
- url: https://learn.microsoft.com/en-us/cli/azure/network/express-route?view=azure-cli-latest
  title: Azure CLI ExpressRoute reference
  checked: '2026-12-12'
  expect:
  - Get the details of an express route peering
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
一家製造公司有一條作用中的 ExpressRoute 電路，但其新 Azure VNet 無法連線至廠區網路。電路狀態顯示已佈建，而服務提供者回報私人對等互連已啟用。工程師必須分層檢查路徑、確認 VNet 閘道連線，並修正路由公告，同時不變更無關的 Microsoft 公用服務路由。
:::

## 必須了解的內容

### 對等互連是獨立的路由網域

ExpressRoute 電路可以啟用 Azure 私人對等互連、Microsoft 對等互連，或兩者皆啟用。私人對等互連承載透過 ExpressRoute 閘道連線的私人 Azure 虛擬網路路由。Microsoft 對等互連適用於受支援的 Microsoft 公用服務。每個對等互連都有備援 BGP 工作階段。電路資源正常運作，並不能證明已設定正確的對等互連，或路由正在交換。

請將對等互連視為不同的設計範疇。對於私人對等互連，規劃對等互連設定所需的客戶端與 Azure 端子網路、ASN 值、服務提供者提供的 VLAN 資訊，以及 BGP 位址。對於 Microsoft 對等互連，請依據最新的 Microsoft 指引，確認支援的服務、公用前置詞需求和路由篩選器。避免將大量內部路由公告至 Microsoft 公用服務對等互連。

### 閘道會將 VNet 連接至私人對等互連

VNet 需要 ExpressRoute 虛擬網路閘道，以及一個將該閘道連結至電路的連線物件。只要具備所需權限並完成設定，電路與 VNet 可以位於不同訂用帳戶。連線服務提供者必須啟用電路，且必須先設定私人對等互連，該連線才有作用。

閘道選擇涉及容量與功能考量。請查閱最新的閘道 SKU 指引，確認輸送量、擴展能力和 FastPath 適用條件。較大的電路不會自動讓小型閘道承載相同的流量速率。端對端上限會受電路、閘道、服務提供者、客戶邊緣設備和工作負載模式影響。請依據測量結果和已發布的 SKU 指引，不要將電路頻寬等同於應用程式輸送量。

### 路由公告會決定可連線性

BGP 會動態交換前置詞。客戶邊緣設備會向 Microsoft 公告內部部署路由，而 Azure 會向客戶公告符合資格的 VNet 前置詞。路由可能缺失，原因包括未公告網路、VNet 未連線、位址空間重疊，或中間路由篩選器拒絕路由。路由也可能存在，但因更具體或優先順序更高的路由而未被選用。

請在建立連線前規劃公告的前置詞。路由集合應足以滿足業務需求，同時保持精簡。在可用的情況下，檢查兩端的有效路由和已學習路由。如果路由缺失，請比對預期前置詞、實際 BGP 表格和 Azure 連線狀態。如果路由從未公告，請勿一開始就變更閘道 SKU。

### 加密和 BFD 是額外的控制措施

ExpressRoute 提供私人連線，但私人傳輸本身不代表流量已端對端加密。如果原則要求加密，請設計 IPsec over private connection 等覆疊網路，並確認兩端均支援相關設定。覆疊網路會消耗資源，也可能改變有效 MTU，因此請測試大型封包和應用程式行為。不要僅因電路避開了公用網際網路，就宣稱電路已加密。

雙向轉送偵測 (BFD) 可協助支援的對等端更快速地偵測轉送路徑故障，不必等待一般 BGP 保持計時器逾時。相關路徑上的所有部分都必須支援並設定 BFD。BFD 無法修復故障電路，偵測協定也無法保證應用程式復原。仍需測試路由收斂、替代容量和工作負載重試行為。

### 依序診斷連線

請分層檢查：服務提供者電路佈建、Azure 電路狀態、預期的對等互連狀態、BGP 工作階段狀態、路由交換、閘道佈建、VNet 連線狀態、有效路由，最後檢查安全控制和應用程式的接聽行為。依此順序檢查，可區分控制平面問題與資料平面或應用程式問題。

| 症狀 | 優先檢查的證據 | 可能的層級 |
| --- | --- | --- |
| 電路尚未佈建 | 服務提供者佈建狀態和服務金鑰對應 | 服務提供者交接 |
| 對等互連中斷 | VLAN、ASN、BGP 位址和工作階段狀態 | 對等互連設定 |
| BGP 已啟用，但子網路無法連線 | 已公告的前置詞和有效路由 | 路由 |
| 電路和路由看似正常，但 VNet 未連線 | 閘道和連線佈建狀態 | Azure 閘道連線 |
| 少量流量正常，大型傳輸停滯 | MTU、分割和覆疊網路行為 | 封包轉送 |
| 容錯移轉時間超出目標 | BFD 支援、路由收斂和替代路徑 | 復原能力作業 |

## 實際運作方式

針對廠區中斷，工程師記錄發生故障的 VNet 前置詞和可連線的內部部署目的地。他們檢查電路資源，並確認服務提供者已完成佈建。接著檢查私人對等互連，確認兩個 BGP 工作階段都已建立。客戶路由器的已公告前置詞表必須包含廠區範圍，而 Azure 端必須學習到預期路由。

接下來，工程師確認 VNet 具有 ExpressRoute 閘道，且其連線參照正確的電路。他們確認 VNet 位址空間未與廠區前置詞重疊。在測試 VM 上，有效路由會顯示預期的內部部署前置詞是否指向虛擬網路閘道。確認路由後，才檢查網路安全性規則和主機防火牆設定。

變更要求應指定修正前後預期的路由：

```text
目的地：10.80.0.0/16
Azure 預期下一個躍點：虛擬網路閘道
預期公告：客戶端邊界路由器至私人對等互連
驗證：BGP 學得的路由、VM 有效路由、應用程式 TCP 檢查
回復：還原先前核准的首碼篩選器，並重新檢查 BGP 資料表
```

以上前置詞僅為範例，必須符合組織已指派的位址規劃。如果需要加密，網路團隊應另行記錄通道端點、演算法、金鑰輪替和 MTU 測試，並採用 Microsoft 支援的設計。操作人員應在規劃好的維護時段測試 BFD 和電路容錯移轉，測量路由中斷和應用程式復原情形，不應假設 BGP 指示燈顯示綠色就代表成功。

### 使用 Azure CLI 檢查私人對等互連

選取正確的訂用帳戶後，查詢對等互連狀態，但不變更設定：

```bash
az network express-route peering show \
  --circuit-name er-primary \
  --name AzurePrivatePeering \
  --resource-group rg-network \
  --output json
```

請將傳回的狀態和前置詞詳細資料與兩端網路邊緣的 BGP 證據一併檢視。此查詢無法證明應用程式流量具有有效的返回路徑。

### 案例演練：讓故障路由留在私人對等互連路徑中

電信業者報告確認 circuit 和私人對等互連正常，但 VNet 仍需要自己的閘道連線與正確的路由交換。先檢查 VNet 連線狀態、閘道部署，以及通往工廠前綴的有效路由。比較資料中心公告的前綴與 Azure 學習到的內容，再檢查 VNet 範圍的回程公告。路由可能不存在、比預期更具體，或在某個邊界遭到篩除。變更設定前，記錄確切的來源與目的地前綴及下一個躍點。由於受影響路徑是私人路徑，診斷時不要變更 Microsoft 公用對等互連；那不會修復缺少的 VNet 閘道或私人路由，還可能干擾無關服務。進行範圍明確的修正後，從具代表性的端點驗證雙向連線，並確認無關的公用服務路由未受影響。工單應記錄學習到的路由和測試結果，供之後加入 VNet 時重複使用相同檢查。

:::predict ExpressRoute 已佈建且私人對等互連啟用，但新的 VNet 無法連到工廠；不得變更無關的 Microsoft 公用服務路由。工程師應追查什麼？
驗證 VNet 的 ExpressRoute 閘道連線、閘道 subnet 和私人對等互連路由公告，接著檢查雙向有效路由。只修正缺少的私人前綴路徑並重新測試工廠目的地；此私人連線問題不應變更 Microsoft 對等互連。
:::

:::warning 常見陷阱
- 將私人對等互連和 Microsoft 對等互連視為可互換。請確認需求指定的流量類別。
- 假設電路作用中就表示 VNet 已連線。請確認閘道和連線物件。
- 公告錯誤或重疊的前置詞。請依據 IPAM 比對 BGP 表格和有效路由。
- 僅依據電路頻寬選擇閘道。請分別評估閘道容量和 FastPath 前置條件。
- 宣稱 ExpressRoute 預設會加密承載資料。如果原則要求加密，請加入並驗證加密設計。
- 將 BFD 本身視為復原能力解決方案。BFD 負責偵測故障，仍需替代路由和應用程式復原機制。
:::

:::exam-lens 考試重點
- 根據工作負載需求選擇私人對等互連、Microsoft 對等互連，或兩者皆選。
- 透過 ExpressRoute 閘道和連線連接 VNet。
- 建議路由公告方式，並診斷路徑缺失。
- 判斷何時需要加密或 BFD，以及各自的作用。
- 區分服務提供者、電路、對等互連、閘道、路由和安全性故障。
:::

## 摘要

- 對等互連是具有各自設定的獨立 BGP 路由網域。
- 私人 VNet 存取需要私人對等互連和閘道連線。
- 路由必須沿著整條路徑公告、學習並選用。
- 如有要求，必須採用明確且受支援的加密設計。
- BFD 可改善故障偵測，但無法提供替代路徑。
- 依序從服務提供者狀態檢查到應用程式行為。
