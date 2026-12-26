---
id: az700-l-connectivity-4
exam: az-700
exam_version: Skills measured as of July 27, 2026
objective_ids:
- az700-connectivity-4
lang: zh-hant
title: 虛擬 WAN 架構、SKU 與中樞服務
summary: 選擇符合分支機構與雲端連線需求的虛擬 WAN 架構，並大規模部署中樞閘道。
origin: ai-draft
sources:
- url: https://learn.microsoft.com/en-us/credentials/certifications/resources/study-guides/az-700
  title: AZ-700 study guide
  checked: '2026-12-12'
  expect:
  - Design and implement an Azure Virtual WAN architecture
- url: https://learn.microsoft.com/en-us/azure/virtual-wan/virtual-wan-about
  title: What is Azure Virtual WAN?
  checked: '2026-12-12'
  expect:
  - Azure Virtual WAN is a networking service that brings many networking
  - Connectivity automation from Virtual WAN Partner devices
- url: https://learn.microsoft.com/en-us/azure/virtual-wan/virtual-wan-site-to-site-portal
  title: Create a site-to-site connection using Virtual WAN
  checked: '2026-12-12'
  expect:
  - use Virtual WAN to connect to your resources
  - Create a virtual WAN Configure virtual hub Basic settings
- url: https://learn.microsoft.com/en-us/cli/azure/network/vhub?view=azure-cli-latest
  title: Azure CLI virtual hub reference
  checked: '2026-12-12'
  expect:
  - az network vhub list List virtual hubs. Extension GA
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
某零售商營運 140 間門市、一支遠端工作團隊，以及分布於多個 Azure 區域的工作負載。每間門市都有一台受管理的 SD-WAN 設備，安全團隊希望集中檢查特定流量。目前的設計使用個別設定的 VPN 閘道和許多手動維護的路由。平台團隊正在評估虛擬 WAN，必須決定哪個 SKU、中樞配置和閘道規模符合服務需求。
:::

## 你需要了解的事項

### 虛擬 WAN 是一種協調與中轉架構

Azure 虛擬 WAN 將分支機構連線、遠端使用者 VPN、ExpressRoute、VNet 中轉、路由和安全服務整合到以中樞為基礎的架構中。虛擬 WAN 資源是全域控制平面容器。虛擬中樞是由 Microsoft 管理的區域網路構造，可託管閘道和中樞路由器。虛擬網路和分支站台會作為輻射端連線至中樞。

當組織需要跨多個分支機構、使用者和 Azure 網路集中管理連線時，虛擬 WAN 很有用。它會自動化部分連線模型，但不會免除路由設計、位址規劃、提供者相依性或營運測試。中樞不同於客戶管理的 VNet。必須規劃中樞位址空間，避免與已連線的網路衝突。

### Basic 與 Standard 適用於不同的架構

Basic 適用於有限的站台對站台 VPN 架構。Standard 支援更廣泛的虛擬 WAN 功能，可用於生產環境中轉設計，包括多種閘道類型、VNet 連線和進階中樞路由。選擇 SKU 前，請確認目前的功能矩陣，因為個別服務的可用性可能會變動。

虛擬 WAN 類型是生命週期決策。需要 VNet 傳遞連線、ExpressRoute 整合、遠端使用者存取或進階中樞路由的設計，通常需要 Standard。不要假設 Basic WAN 日後無須移轉就能提供所有 Standard 功能。應根據所需服務和連線模式做決定，而非只看站台數量。

### 中樞是區域性的，閘道容量需要明確規劃

在組織需要網路中轉的 Azure 區域建立中樞。將所需的閘道類型部署到每個中樞，例如站台對站台 VPN、點對站台 VPN 或 ExpressRoute。中樞可託管多種閘道類型。每個閘道都有自己的規模單位設定和容量行為。規模單位不是所有閘道類型共用的通用衡量方式，因此請依據特定服務的相關大小調整指引進行規劃。

估算分支機構數量、遠端使用者同時連線數、輸送量、路由數量和預期的容錯移轉負載。只依平均使用率調整大小的閘道，在區域性事件期間可能不敷使用。請將 VPN 通道數量和已連線分支設備的功能納入考量。中樞中有閘道，不代表每個輻射端都能連線，還必須設定關聯、傳播和路由意圖。

### 謹慎選擇架構類型與服務

虛擬 WAN 拓撲可採用單一中樞或多個區域中樞。單一中樞可減少構造數量，但會形成較大的故障與距離範圍。多個中樞可讓中轉更靠近工作負載和分支機構，但需要明確的中樞間與路由原則決策。

服務組合可能包含 VPN 連線、ExpressRoute、VNet 中轉、Azure Firewall 和第三方網路虛擬設備。請根據流量流程選擇服務。例如，門市可透過 SD-WAN 連線至 VPN 中樞，而 Azure 應用程式 VNet 可連線至同一中樞進行中轉。如果必須進行檢查，請將相關流量導向所選的防火牆或 NVA 路徑，並驗證回程路由。

| 需求 | 虛擬 WAN 設計元素 | 設計問題 |
| --- | --- | --- |
| 分支機構至 Azure 的連線 | 站台對站台 VPN 閘道或合作夥伴自動化 | 必須支援多少個站台和通道？ |
| 遠端員工存取 | 點對站台閘道 | 需要哪些驗證方式和用戶端規模？ |
| 私有線路存取 | ExpressRoute 閘道 | 需要哪些線路、區域和路由？ |
| VNet 中轉 | Standard 中樞和 VNet 連線 | 哪些輻射端可以通訊，應透過哪條路徑？ |
| 集中檢查 | Azure Firewall 或受支援的 NVA 整合 | 哪些路由前綴必須經過檢查？ |
| 區域復原 | 多個中樞和經過測試的替代路徑 | 中樞或區域無法使用時會如何處理？ |

## 實務運作方式

這家零售商先在主要 Azure 區域附近建立兩個 Standard 虛擬 WAN 中樞。網路團隊盤點門市位置、分支設備類型、使用者同時連線數、應用程式前綴和區域相依性。團隊確認哪些門市使用合作夥伴自動化，哪些需要手動設定站台對站台通道。

平台團隊建立虛擬 WAN 資源和具有不重疊位址空間的區域中樞。團隊部署所需的 VPN 和 ExpressRoute 閘道，並根據目前容量指引和測得的尖峰負載選擇規模單位。每個 VNet 都連線至指定的中樞。接著，團隊定義路由關聯和傳播，確保門市、VNet 和遠端使用者路由只會在必要處可見。

營運工作表可記錄設計：

```text
WAN SKU：Standard
中樞區域：North Europe，中樞首碼：10.250.0.0/23
分支連線：合作夥伴 SD-WAN 連至站對站 VPN 閘道
Azure 連線：輻射 VNet 連至區域中樞
檢查：所選網際網路與東西向首碼經 NVA 傳送
驗證：分支路由、VNet 有效路由、回程路徑、容錯移轉
```

這些位址和服務選項僅供示例，並非部署命令。建立資源前，團隊會確認區域可用性、中樞前綴容量、閘道規模選項、權限、配額和提供者準備情況。團隊先建置一個試點分支和一個測試輻射端，驗證雙向流量，再分批逐步擴展。監控項目應包含通道狀態、路由變更、閘道指標和應用程式層級的連線狀況。

### 使用 Azure CLI 檢視中樞清單

虛擬 WAN 命令群組由 virtual-wan CLI 擴充功能提供。比較中樞清單與區域設計前，先列出所選資源群組中的中樞：

```bash
az network vhub list --resource-group rg-network --output table
```

此清單命令僅供讀取。請將每個中樞的區域和位址前綴與容量工作表及 IPAM 記錄核對。

### 案例演練：將門市需求轉成中樞測試

零售商有 140 間門市，這個數字本身不足以回答容量需求。應蒐集同時連線數、預期頻寬、流量方向、區域工作負載位置，以及哪些流量必須經過集中檢查。將門市到 Azure 的傳輸需求與遠端使用者存取分開，因為兩者可能使用不同閘道服務與原則。定義哪些中樞路由表接收門市前綴，以及可學習哪些工作負載前綴；對不得轉送到其他區段的流量設定明確邊界。將各區域工作負載對應到預定中樞，並確認某區域或電信業者路徑不可用時的路由行為。平台團隊應以具代表性的門市與受控工作負載進行試行、檢查有效路由，並在擴大設計前記錄輸送量與容錯移轉觀察。以核准的測試流量驗證檢查路徑，並確認未選取的流量依文件所述路由傳送。閘道規模和 SKU 應根據這些量測與服務功能決定，而非從門市數量猜測一對一對應。如此可讓採購決策有依據，也讓維運團隊有可重複的遷移檢查表。

:::predict 零售商有 140 間 SD-WAN 門市、多區域工作負載，並要求集中檢查特定流量；許多手動維護的 VPN 路由越來越難管理。團隊應驗證哪種 Virtual WAN 設計？
評估採用區域中樞的 Standard Virtual WAN 與合適的 VPN/SD-WAN 連線方式，接著為特定流量定義路由表和安全檢查路徑。依需求調整閘道規模，並在遷移手動設定的閘道前測試門市到工作負載的連線及檢查行為。
:::
```oca-lab
{
  "id": "az700-connectivity-4-vwan-hub-review",
  "type": "branch",
  "title": "為分散式門市規劃 Virtual WAN 中樞",
  "start": "requirements",
  "nodes": {
    "requirements": {
      "prompt": "零售商有 140 間 SD-WAN 門市、數個 Azure 區域，且特定流量必須集中檢查。應先進行哪項設計工作？",
      "choices": [
        {
          "label": "建立一個大型中樞，並將所有路由傳播到各處，以減少管理工作。",
          "verdict": "avoid",
          "outcome": "廣泛傳播可能讓區段間流量互通，違反安全需求中的隔離要求。",
          "explain": "集中化仍須明確的路由邊界。應定義路由表與允許路徑，不要假設全面傳播必然安全。"
        },
        {
          "label": "盤點門市與工作負載前綴、區域附加需求、同時流量，以及需要檢查的流量。",
          "verdict": "best",
          "outcome": "中樞計畫以連線需求、區隔方式和可量測的容量要求為依據。",
          "explain": "只看門市數量無法決定中樞規模或路由原則。選擇 SKU 與容量前，先盤點路徑和檢查需求。",
          "next": "pilot"
        }
      ]
    },
    "pilot": {
      "prompt": "中樞版面已草擬完成。全面遷移門市前應展示什麼？",
      "choices": [
        {
          "label": "先遷移所有門市，再靠支援工單找出錯誤路由或檢查缺口。",
          "verdict": "avoid",
          "outcome": "團隊尚未驗證設計前，路由或檢查錯誤就可能影響整個環境。",
          "explain": "大規模遷移前，平台需要受控且具代表性的測試。應在試行中驗證連線、區隔和容錯移轉。"
        },
        {
          "label": "試行具代表性的門市路徑，並驗證有效路由、指定檢查、輸送量及移轉到預定區域的行為。",
          "verdict": "best",
          "outcome": "在全面遷移前，維運團隊已取得服務路徑和復原行為的觀察證據。",
          "explain": "試行可驗證設定是否符合實際路由和安全需求。應依照既定工作負載與容錯移轉目標記錄結果。"
        }
      ]
    }
  }
}
```

:::warning 常見陷阱
- 因為 Basic 支援一個初始站台就選擇它，之後才發現需要 Standard 功能。部署前先列出近期所需的所有服務。
- 把虛擬 WAN 當成自動路由原則。請設定並驗證關聯、傳播和路由意圖。
- 為中樞重複使用 VNet 或內部部署範圍。請在 IPAM 中保留唯一的中樞前綴。
- 只根據站台數量調整閘道大小。請納入輸送量、通道數、同時連線數和容錯移轉需求。
- 假設每個區域或 SKU 都提供所有虛擬 WAN 功能。請確認目前的支援矩陣。
- 建置一個大型中樞，卻未測試其區域性故障影響。請定義復原路徑並實際演練。
:::

:::exam-lens 考試重點
- 根據連線和路由需求選擇 Basic 或 Standard。
- 將分支機構、遠端使用者、私有線路和 VNet 需求對應至中樞服務。
- 根據拓撲選擇區域中樞和閘道類型。
- 根據服務專屬的容量需求評估閘道規模。
- 識別位址規劃、路由設計和區域韌性方面的考量。
:::

## 摘要

- 虛擬 WAN 以全域資源和區域中樞集中管理連線。
- 與 Basic 相比，Standard 支援更廣泛的生產環境中轉和路由功能。
- 中樞託管閘道服務，並連接分支機構和 Azure 網路。
- 閘道規模取決於閘道類型和實際流量特徵。
- 位址、路由、流量檢查和容錯移轉仍是明確的設計工作。
- 擴大部署前，先試行連線並驗證回程路徑。
