---
id: az700-l-connectivity-4b
exam: az-700
exam_version: Skills measured as of July 27, 2026
objective_ids:
- az700-connectivity-4
lang: zh-hant
title: 虛擬中樞路由與網路虛擬設備
summary: 控制 Virtual WAN 路由表、傳播設定與第三方 NVA 路徑，讓雲端流量傳輸更可預測。
origin: ai-draft
sources:
- url: https://learn.microsoft.com/en-us/credentials/certifications/resources/study-guides/az-700
  title: AZ-700 study guide
  checked: '2026-12-12'
  expect:
  - Design and implement an Azure Virtual WAN architecture
- url: https://learn.microsoft.com/en-us/azure/virtual-wan/about-virtual-hub-routing
  title: About virtual hub routing
  checked: '2026-12-12'
  expect:
  - The routing capabilities in a virtual hub are provided by a router
  - A virtual hub can contain multiple gateways
  - A route includes its name, a label, a destination type
- url: https://learn.microsoft.com/en-us/azure/virtual-wan/about-nva-hub
  title: About NVAs in a Virtual WAN hub
  checked: '2026-12-12'
  expect:
  - Customers can deploy select Network Virtual Appliances
  - Not all Network Virtual Appliances in Azure Marketplace
- url: https://learn.microsoft.com/en-us/cli/azure/network/vhub/route-table?view=azure-cli-latest
  title: Azure CLI virtual hub route table reference
  checked: '2026-12-12'
  expect:
  - List all route tables in the virtual hub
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
一家軟體公司將開發、正式環境與共用服務 VNet 連接至 Virtual WAN 中樞。第三方防火牆 NVA 會檢查選定應用程式層之間，以及與 ExpressRoute 連線資料中心之間的流量。更新路由後，一個輻射網路可以連到資料中心，卻無法讓流量返回。網路工程師必須檢查路由關聯、傳播與下一個躍點行為，且不應將每個前綴都導向 NVA。
:::

## 必須了解的內容

### 中樞路由器提供傳輸

虛擬中樞包含由 Microsoft 管理的路由器，可處理已連線閘道與虛擬網路之間的路由。它可在已連線的 VNet 與閘道之間提供傳輸。中樞路由表代表中樞連線資源使用的目的地與下一個躍點。它不能取代對輻射網路 NIC、NVA、內部部署路由器及應用程式子網路路由的檢查。

虛擬中樞路由會使用路由表與路由標籤，決定哪些路由與連線相關聯，以及連線會傳播哪些路由。關聯會控制透過連線進入的流量所使用的路由表。傳播會控制哪些路由表會學習該連線的前綴。這是兩種不同的操作。連線可以使用一個路由表，同時將其路由傳播至其他路由表。

### 路由關聯與傳播共同建立原則

先釐清流量需求。決定哪些 VNet、分支與閘道應直接通訊，哪些流量應經過檢查，以及哪些資源應隔離。接著定義路由表與標籤來表達這些群組。避免只因為預設設定最容易，就讓所有連線共用同一個預設路由表。

路由包含目的地前綴與下一個躍點資訊。若多個路由符合條件，選取的路由取決於前綴特定性與路由行為。若預期的路由表中沒有傳播而來的路由，流量就無法通過。即使路由指向 NVA，若 NVA 缺少返回路由、安全性原則封鎖流量，或設備未依所選整合模型設定，仍可能無法通訊。

有狀態檢查存在時，應規劃對稱路徑。若正向流量經過 NVA，但回應流量繞過 NVA，防火牆可能會丟棄工作階段。針對每個必要流量，追蹤來源、目的地、正向下一個躍點與返回下一個躍點。確認兩端路由都符合檢查原則。

### 為選定的雲端路徑整合 NVA

Virtual WAN 支援在虛擬中樞整合第三方 NVA，以實現連線與安全性模式。部署模型與支援的產品會決定設備如何佈建、擴充及管理。請依照所選產品供應商目前的整合指示與 Microsoft 支援矩陣操作。不要假設放置在中樞中的一般 VM，具有與受支援 NVA 方案相同的受管理路由整合功能。

視架構與設定而定，NVA 路徑可用來檢查分支至 VNet、VNet 至 VNet，或其他核准的流量。變更傳播設定前，先定義流量類別。只將相關目的地路由經過設備。確保管理與健康狀態流量仍可連線，並提供明確的返回路徑。若 NVA 執行來源 NAT，請記錄這對記錄檔、允許清單與疑難排解的影響。

### 從路由狀態開始診斷

當輻射網路無法連線至目的地時，先確認 VNet 連線已佈建，且已與預期的路由表建立關聯。檢查該表中是否有目的地前綴，以及選取的下一個躍點是否符合設計。接著檢查 NVA 路由與原則、下游閘道或內部部署路由器，以及返回路由。VM NIC 上的有效路由有助於判斷子網路路由、系統路由或 UDR 是否改變了預期路徑。

Network Watcher 與連線疑難排解工具可協助找出 Azure 路徑問題，但無法證明第三方設備原則允許該流量。請在核准的情況下，將路由證據與設備工作階段記錄及封包擷取資料相互比對。記錄時間戳記與五元組詳細資料，讓 Azure 與服務供應商團隊能比對證據。

| 設定概念 | 作用 | 診斷問題 |
| --- | --- | --- |
| 路由表關聯 | 選取連線使用的路由表 | 此來源使用哪些路由？ |
| 路由傳播 | 將連線的路由公告至路由表 | 哪些路由表學習了目的地前綴？ |
| 路由標籤 | 為連線的傳播行為分組 | 預期的連線是否位於此傳播群組中？ |
| NVA 下一個躍點 | 將選定流量送經設備 | 設備是否具有正向與返回路由？ |
| 安全性原則 | 允許或拒絕設備上的流量 | 記錄檔是否顯示預期的規則與工作階段？ |

## 實際運作方式

工程師選擇開發 VNet 中的特定來源 VM，以及資料中心中的服務位址。他們檢查 VNet 連線所關聯的路由表，並確認其中有資料中心前綴。針對此流量類別，選取的路由應指向 NVA。接著，他們檢查 NVA 自身的路由表，確認有一條路由指向 ExpressRoute 連線路徑。

針對返回方向，工程師確認資料中心路由器具有一條路由，可透過預期的中樞路徑前往開發前綴。他們檢查回應是否會經過相同的有狀態檢查路徑。若否，則使用核准的拓撲修正傳播或路由原則。他們透過受控的 TCP 連線進行驗證，並將流量與 NVA 工作階段記錄相互比對。

疑難排解記錄應記錄具體路徑：

```text
流量：10.30.4.12:ephemeral -> 10.90.8.25:443
輻射網路關聯：rt-app-inspection
目的地路由：10.90.0.0/16 經由中樞 NVA
NVA 輸出路由：10.90.0.0/16 經由 ExpressRoute 路徑
回程路由：10.30.0.0/16 經由相同的中樞檢查路徑
證據：VM 有效路由、中樞路由表、NVA 工作階段記錄
```

這些值僅供範例使用。請使用核准的位址，並避免在票證中放入敏感封包內容。變更後，測試兩個方向與另一個應用程式流量。確認不相關的前綴仍使用預期路徑。儲存變更前後的路由表，以便回復時還原先前的關聯或傳播設定。

### 使用 Azure CLI 列出路由表

使用中樞路由表命令檢查可用的原則表。這是唯讀查詢。

```bash
az network vhub route-table list \
  --resource-group rg-network \
  --vhub-name hub-neu \
  --output table
```

接著檢查相關路由表，並將其中的前綴與下一個躍點和預期流量路徑進行比對。CLI 查詢不會驗證 NVA 自身的安全性原則或返回路由。

:::predict 流量 `10.30.4.12:ephemeral -> 10.90.8.25:443` 選取 `rt-app-inspection`，目的地下一個躍點經由中樞 NVA，但輪輻沒有收到回覆。操作人員接下來應比較哪些路徑證據？

檢查 NVA 朝向 `10.90.0.0/16` 的出口路由、設備工作階段證據，以及經過相同具狀態檢查路徑返回 `10.30.0.0/16` 的路由。變更傳播或關聯前，比較中樞路由表和 VM 有效路由是否符合預期流量。僅看正向路由無法證明回程封包走過相容路徑。
:::

:::warning 常見陷阱
- 混淆關聯與傳播。前者選取連線使用的路由表，後者控制路由會在哪些表中被學習。
- 未檢查容量或返回路由，就將每個前綴都導向 NVA。檢查範圍應限於必要流量。
- 假設 Azure 中看得到路由，就能證明封包已通過設備。請檢查 NVA 原則與工作階段證據。
- 忽略經過有狀態防火牆的非對稱路由。請追蹤兩個方向。
- 部署不受支援的一般設備模型，卻預期能與中樞受管理整合。請確認受支援的產品與部署方式。
- 只從來源 VM 進行疑難排解。也要檢查中樞、NVA 與目的地端的返回路由。
:::

:::exam-lens 考試重點
- 說明如何使用路由表、關聯、傳播與標籤進行虛擬中樞路由。
- 判斷應由哪個路由表與下一個躍點處理流量。
- 整合受支援的第三方 NVA，以提供雲端連線。
- 診斷路由缺失與非對稱返回路徑。
- 保留選擇性檢查，並驗證其對不相關路由的影響。
:::

## 摘要

- 中樞路由器在已連線的閘道與 VNet 之間提供傳輸。
- 關聯與傳播會控制路由行為的不同部分。
- NVA 整合取決於受支援的部署模型。
- 有狀態檢查需要分析正向與返回路徑。
- 應搭配使用路由表、有效路由與設備記錄。
- 以雙向方式驗證範圍明確的變更，並保留回復證據。
