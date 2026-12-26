---
id: az700-l-core-2b
exam: az-700
exam_version: Skills measured as of July 27, 2026
objective_ids:
- az700-core-2
lang: zh-hant
title: 設計 Azure DNS Private Resolver 以進行混合式名稱解析
summary: 使用輸入和輸出端點、轉送規則集及 VNet 連結，在混合式網路中解析 Azure 與內部部署命名空間。
origin: ai-draft
sources:
- url: https://learn.microsoft.com/en-us/azure/dns/dns-private-resolver-overview
  title: Azure DNS Private Resolver overview (Microsoft Learn)
  checked: 2026-12-12
  expect:
  - Azure DNS Private Resolver is a fully managed, highly available service
- url: https://learn.microsoft.com/en-us/azure/dns/dns-private-resolver-get-started-portal
  title: Create an Azure DNS Private Resolver (Microsoft Learn)
  checked: 2026-12-12
  expect:
  - walks you through the steps to create an Azure DNS Private Resolver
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
某製造商透過 ExpressRoute 將 Azure 中樞連線至兩個資料中心。Azure 應用程式團隊使用私人 DNS 區域，而資料中心則代管製造與目錄區域。管理員一直在各區域維護 DNS 轉送器虛擬機器，但一次伺服器修補導致間歇性解析失敗。網路團隊希望採用受控 DNS 轉送，並清楚界定兩個方向的路徑。
:::

## 必須了解的內容

### 混合式 DNS 的兩個方向

混合式名稱解析有兩種不同的查詢方向。Azure 用戶端可能需要解析代管於內部部署的名稱。內部部署用戶端可能需要解析代管於 Azure Private DNS 區域的名稱。單一端點不會自動解決兩個方向的需求。Azure DNS Private Resolver 提供受控端點和規則集，讓 DNS 查詢能跨越 Azure 與內部部署的邊界，而不必部署 DNS 轉送器虛擬機器。

輸入端點會提供一個可連線的位址，讓其虛擬網路外部的 DNS 用戶端能向它傳送查詢，以進行 Azure DNS 解析。內部部署解析器可以將選定 Azure 私人命名空間的查詢轉送至此端點。端點位於已委派給解析器服務的子網路中，並使用該子網路的 IP 位址。用戶端仍需要網路連線，且防火牆規則必須允許 DNS 流量到達此端點。

輸出端點會提供來源，讓 Azure 根據轉送規則將查詢傳送至外部 DNS 伺服器。DNS 轉送規則集包含特定網域的規則和目標 DNS 伺服器 IP 位址。規則集會與 VNet 建立關聯，讓其中的工作負載能使用轉送行為。這是 Azure 用戶端解析由內部部署 DNS 代管的企業區域時所使用的路徑。

### 解析器 VNet 與端點位置

解析器與 VNet 建立關聯，其端點則部署於已委派的子網路中。依據目前的部署需求，為輸入和輸出端點規劃專用子網路。不要重複使用承載無關工作負載的子網路。部署前，請在目前的 Azure DNS Private Resolver 文件中確認所需的委派、可用位址和子網路限制。

解析器 VNet 必須有網路路徑連至目標 DNS 伺服器，以及使用其端點的用戶端網路。這可能透過 VNet 對等互連、VPN、ExpressRoute 或受支援的中樞設計來實現。規則集可以指定 DNS 目標，但不會建立路由或防火牆權限。請沿實際路徑驗證位址可達性，以及 UDP 和 TCP DNS 流量處理情況。

解析器的輸入端點位址應視為用戶端使用的受控 DNS 目標。若中央內部部署解析器能轉送相關區域，請避免在大量個別 VM 組態中硬式編碼該位址。集中轉送可簡化用戶端組態，並讓查詢路徑更容易稽核。

### 規則與規則集連結

轉送規則會將網域後綴對應到一或多個 DNS 伺服器 IP 位址。例如，`corp.example` 的規則可以將該後綴下名稱的查詢傳送至組織的內部部署 DNS 伺服器。此規則屬於與輸出端點建立關聯的轉送規則集。接著，規則集會連結到應套用轉送行為的一或多個 VNet。

規則是以後綴為依據。最具體的相符規則應代表預期的命名空間路徑。除非已明確了解並測試優先順序行為，否則請避免重疊規則將相同名稱傳送至不同目的地。請記錄網域、目標解析器、負責團隊和已連結的 VNet。若在資料中心遷移期間變更目標伺服器，這份記錄有助於明確呈現規則集變更的影響。

規則集連結有其範圍。未與規則集建立關聯的 VNet，不會只因為與已連結的 VNet 對等互連，就使用該規則集。在符合服務限制的前提下，請將規則集連結到每個需要使用已設定轉送行為的 Azure DNS 用戶端 VNet。請從每個已連結的 VNet 中，透過 VM 進行驗證。

### 將輸入解析連接至私人區域

若要讓內部部署用戶端解析 Azure 私人記錄，其 DNS 伺服器會將相關後綴轉送至解析器的輸入端點 IP。接著，解析器可以使用 Azure DNS 解析名稱，其中包括依據區域連結設計，對其 VNet 可見的 Private DNS 區域記錄。Private DNS 區域仍須有正確的記錄和適當的 VNet 連結。輸入端點不會建立私人區域，也不會填入缺少的記錄。

若要讓 Azure 用戶端解析內部部署記錄，請將轉送規則集與 VNet 建立關聯，並為企業後綴設定一條規則，將查詢導向可連線的內部部署 DNS 伺服器。這兩種查詢路徑互為補充。常見模式是在中樞使用輸入端點處理內部部署至 Azure 的查詢，並使用輸出端點和規則集處理 Azure 至內部部署的查詢。

### 復原能力與作業

DNS 通常是應用程式啟動、服務探索和身分識別的相依項目。部署解析器時，請提供所需的端點容量和韌性連線。若有多個資料中心，請將 DNS 伺服器設為目標，並確保它們可透過規劃的網路拓撲連線。避免只依賴一個只能透過單一故障線路或單一路徑防火牆連線的解析器位址。

作業檢查應區分不同的故障類型。若用戶端無法連線至端點 IP，請檢查路由和防火牆原則。若用戶端已連線至端點，但收到未解析的回應，請檢查區域連結、記錄、規則後綴和 DNS 目標。若只有一個支線 VNet 發生故障，請將其規則集關聯和路由路徑與正常的支線 VNet 比較。請從具代表性的用戶端使用 `nslookup` 或 `dig`，並檢查輸出中顯示的伺服器位址。

Azure DNS Private Resolver 是受控服務，但其相依項目仍由網路團隊負責：端點子網路、VNet 連結、路由傳播、對等互連、到 DNS 目標的連線，以及目標伺服器健康狀態。監視應同時涵蓋查詢結果和底層網路路徑狀態。

### 比較轉送方式

| 模式 | 查詢方向 | 組態位置 | 常見用途 |
| --- | --- | --- | --- |
| 輸入端點 | 內部部署至 Azure DNS | 內部部署條件式轉送器以輸入 IP 為目標 | 從分公司或資料中心用戶端解析 Azure 私人區域 |
| 輸出端點和規則集 | Azure 至內部部署 DNS | 規則集網域規則以企業 DNS 伺服器為目標；VNet 連結規則集 | 從 Azure 工作負載解析目錄或資料中心名稱 |
| DNS 轉送器 VM | 取決於 VM 組態 | 作業系統和 DNS 軟體 | 既有的自訂解析器設計，或受控服務未涵蓋的功能 |

## 實際運作方式

這家製造商將 DNS Private Resolver 部署到中樞 VNet。在確認目前的最低需求後，保留一個已委派的輸入子網路，以及另一個獨立的已委派輸出子網路。中樞已有通往兩個資料中心 DNS 伺服器的 ExpressRoute 路由。網路安全性原則允許 DNS 流量從輸出端點前往這些目標伺服器，也允許從資料中心前往輸入端點。

團隊建立輸出端點，接著建立與它關聯的轉送規則集。他們新增一條以兩個資料中心 DNS 伺服器位址為目標的 `corp.example` 規則。規則集會連結至應用程式支線 VNet。VNet 連結不可或缺：僅有對等互連並不會將 DNS 轉送規則套用至支線 VNet 的 Azure DNS 用戶端。

代表性的 Azure CLI 工作流程會使用特定資源的命令。確切的參數集合可能隨 CLI 演進而變更，因此操作人員會先查閱已安裝版本的 `az dns-resolver --help`，並使用文件中記載的建立命令。簡化的規則集建立形式如下：

```bash
az dns-resolver forwarding-ruleset create \
  --resource-group rg-network-hub \
  --name ruleset-corporate \
  --location eastus \
  --outbound-endpoints "[{id:/subscriptions/<subscription-id>/resourceGroups/rg-network-hub/providers/Microsoft.Network/dnsResolvers/dnsr-hub-east/outboundEndpoints/outbound-east}]"
```

接著，團隊會為企業後綴建立轉送規則，將規則集連結至支線 VNet，並檢查每個資源的佈建狀態。由於此服務有多個互相連結的資源，僅成功部署解析器並不能證明完整查詢路徑正常運作。

對於反向路徑，內部部署 DNS 管理員會設定 Azure 私人區域後綴的條件式轉送器，並以輸入端點 IP 為目標。Azure Private DNS 區域會依據解析器設計連結至解析器 VNet。管理員從內部部署用戶端測試一筆私人記錄。Azure 應用程式工程師則從已連結支線 VNet 中的 VM，另外測試一筆企業記錄。這兩項測試都會驗證傳回的位址以及回應的伺服器。

在受控變更時段內，團隊會比較已知正常查詢和刻意使用不存在名稱的查詢結果。預期的負面回應有助於區分轉送失敗和記錄不存在。團隊會記錄延遲、目標伺服器和 VNet。當次要資料中心 DNS 伺服器在計畫中的測試期間無法使用時，團隊會確認解析器能否使用另一個可連線的目標，以及應用程式名稱查詢是否持續運作。

:::predict 區域 DNS 轉送 VM 曾造成間歇性解析失敗；Azure 工作負載與兩個資料中心需要雙向私人名稱解析。網路團隊應驗證哪種受管理設計？

在中樞中驗證 Azure DNS 私人 Resolver，使用分開委派的輸入和輸出子網路、輸出端點，以及將 `corp.example` 轉送至兩台資料中心 DNS 伺服器的 forwarding ruleset。將 ruleset 連結至應用程式輪輻，並確認路由與 DNS 安全規則允許預期流量。僅有對等互連不會將 forwarding ruleset 套用至輪輻。
:::

:::warning 常見陷阱
- 使用輸入端點進行 Azure 至內部部署的轉送。Azure 用戶端需要輸出端點和轉送規則集。
- 建立輸出規則，卻未將其規則集連結至用戶端 VNet。對等關係不等同於規則集關聯。
- 將企業後綴轉送至 Azure 輸入端點，但權威記錄只存在於內部部署。請選擇代管該區域的目標伺服器。
- 假設輸入端點會建立或公開每一筆 Private DNS 記錄。區域連結和記錄仍必須正確。
- 忘記新增通往 DNS 目標伺服器的路由或防火牆規則。解析器組態不會提供網路連線。
- 只從中樞進行測試。請從每個使用該規則集的 VNet 和用戶端群體驗證解析結果。
:::

:::exam-lens 考試重點
- 根據查詢方向選擇輸入或輸出端點。
- 追蹤端點、轉送規則集、規則、VNet 關聯和 DNS 目標之間的關係。
- 區分規則集關聯、VNet 對等互連和私人區域連結。
- 使用用戶端、端點、路由、規則集和目標伺服器診斷解析失敗與連線失敗。
- 當需求要求雙向解析時，設計 Azure 至內部部署及內部部署至 Azure 的查詢路徑。
:::

## 摘要

- 混合式 DNS 需要分別規劃每個查詢方向。
- 輸入端點接收外部用戶端查詢，以進行 Azure DNS 解析。
- 輸出端點和轉送規則會將選定的 Azure 查詢傳送至外部 DNS 伺服器。
- 每個需要使用轉送行為的 VNet 都必須與轉送規則集建立關聯。
- Azure 私人名稱仍需要 Private DNS 區域連結和記錄。
- 解析器端點仰賴可連線的網路、目標 DNS 伺服器，以及允許的 DNS 流量。
