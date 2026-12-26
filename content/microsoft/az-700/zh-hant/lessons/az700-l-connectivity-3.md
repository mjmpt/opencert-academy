---
id: az700-l-connectivity-3
exam: az-700
exam_version: Skills measured as of July 27, 2026
objective_ids:
- az700-connectivity-3
lang: zh-hant
title: ExpressRoute 電路模型、容量規劃與韌性設計
summary: 將私人連線需求對應至 ExpressRoute 模型、電路層級與韌性設計。
origin: ai-draft
sources:
- url: https://learn.microsoft.com/en-us/credentials/certifications/resources/study-guides/az-700
  title: AZ-700 study guide
  checked: '2026-12-12'
  expect:
  - Design and implement ExpressRoute to meet requirements
- url: https://learn.microsoft.com/en-us/azure/expressroute/expressroute-introduction
  title: Azure ExpressRoute overview
  checked: '2026-12-12'
  expect:
  - extend your on-premises networks into the Microsoft cloud
  - Each ExpressRoute circuit consists of two connections
  - Microsoft recommends that you establish connection to two ExpressRoute circuits
- url: https://learn.microsoft.com/en-us/azure/expressroute/expressroute-circuit-peerings
  title: ExpressRoute circuits and routing domains
  checked: '2026-12-12'
  expect:
  - ExpressRoute circuits connect your on-premises infrastructure to Microsoft
  - Each circuit has a fixed bandwidth
  - New ExpressRoute circuits can include two independent peerings
- url: https://learn.microsoft.com/en-us/cli/azure/network/express-route?view=azure-cli-latest
  title: Azure CLI ExpressRoute reference
  checked: '2026-12-12'
  expect:
  - List all ExpressRoute circuits for the current subscription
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
某區域醫院正將病患排程系統移至 Azure。網路團隊需要從兩個資料中心建立可預測的私人連線，在另一個地緣政治區域存取 Azure 以供復原使用，並設計能承受服務提供者或對等互連位置中斷的架構。採購團隊已收到 ExpressRoute Local、Standard、Premium 和 ExpressRoute Direct 的報價，但這些名稱代表不同的選擇。
:::

## 你需要了解的內容

### 連線模型說明服務提供者交接方式

ExpressRoute 電路是客戶網路與 Microsoft 之間的邏輯第 3 層連線，透過連線服務提供者或受支援的直接連線模型建立。電路不是 Azure 安裝在資料中心內的實體纜線。你應根據客戶邊界設備如何連接 Microsoft 網路，以及由哪一方提供交叉連接，選擇連線模型。

常見的服務提供者安排包括任意對任意 IP VPN、點對點乙太網路，以及透過主機代管設施中的交換中心建立虛擬交叉連接。無論採用哪種方式，服務提供者都必須支援所需的 ExpressRoute 位置和電路頻寬。服務提供者會佈建其一側，而 Azure 會公開電路資源及其服務金鑰。服務金鑰用於識別待佈建的電路。它不是密碼，不應視為安全性憑證。

ExpressRoute Direct 是不同的交接模型。客戶透過專用連接埠，在受支援的對等互連位置連接至 Microsoft。Direct 可支援較大的總容量，並讓客戶更能掌控在連接埠上建立電路。它也讓客戶承擔更多營運責任，包括實體連線、連接埠使用率和備援規劃。Direct 連接埠不能取代對區域可用性或目前文件中確切頻寬選項的確認。

### 區分電路層級與電路頻寬

電路頻寬是該電路上已啟用對等互連共用的設定容量。這不代表每個對等互連都能各自獲得全部容量。由於通訊協定額外負荷、閘道容量、內部部署限制、服務提供者流量限制或共用電路繁忙，應用程式的輸送量可能較低。

SKU 層級會控制地理可達範圍及相關功能。Local 適用於連線至與附近 ExpressRoute 位置相關聯的 Azure 區域。Standard 可在與對等互連位置相關聯的地緣政治區域內提供連線。Premium 可將可達範圍延伸至跨地緣政治邊界，並支援較大的路由數量上限。這些選擇不會建立額外的實體電路。如果架構需要跨區域可達性，請選擇適當的層級，並在實作前確認目的地區域和服務支援情況。

ExpressRoute Direct 並非單純的較高層級。Direct 說明實體連線模型。Local、Standard 和 Premium 說明電路的可達範圍。不要只因工作負載需要跨地理區域連線就選擇 Direct，也不要假設 Premium 能提供實體路徑多樣性。

### 區分內建備援與站點韌性

ExpressRoute 電路在其對等互連位置連接至 Microsoft 邊界路由器時，具有備援連線。這可防範單一 Microsoft 邊界裝置故障，但無法防範服務提供者中斷、客戶路由器故障、建築物問題或對等互連位置中斷。因此，單一電路不等同於端對端災難復原設計。

對於有高可用性需求的工作負載，請評估在不同 ExpressRoute 位置設置第二條電路、採用不同的服務提供者路徑、配置多樣化的客戶邊界設備，以及使用獨立的電力或建築物路徑。Microsoft 建議在兩個對等互連位置設置兩條電路，以達到最高韌性。獨立 VPN 路徑也可提供備援路由，但復原計畫必須納入其容量和路由行為。若備援電路共用同一條管道或服務提供者彙總點，可能無法達到預期的實體獨立性。

### Global Reach、FastPath 和 Direct 解決不同問題

Global Reach 會透過 ExpressRoute 電路連接客戶內部部署站點，讓流量能在 Microsoft 網路上於各站點之間傳輸。這不代表每個 Azure 虛擬網路都會自動連線，也不會自行增加電路頻寬。

FastPath 是適用於特定 ExpressRoute 閘道連線的選項。它讓符合資格的流量在不經過虛擬網路閘道資料路徑的情況下抵達虛擬網路資源。依賴此功能前，請確認支援的閘道 SKU、電路設定和功能限制。它不會免除閘道連線需求，也不會讓所有路由都符合資格。

ExpressRoute Direct 會提供客戶連入 Microsoft 的專用連接埠。它不是用來連接兩個內部部署網路的功能，該用途對應的是 Global Reach。跨地理區域可達性應評估 Premium 層級，而分別位於不同位置的備援電路則可處理位置韌性需求。

| 需求 | 可評估的設計選擇 | 無法保證的事項 |
| --- | --- | --- |
| 鄰近的 Azure 區域與本地資料傳輸模型 | 在受支援的位置採用 Local 電路層級 | 能承受位置故障 |
| 可連線至同一地緣政治區域內的不同區域 | Standard 層級 | 可跨越地緣政治邊界 |
| 可連線至跨地緣政治邊界的位置 | Premium 層級及路由數量上限需求 | 增加實體路徑多樣性 |
| 透過 Microsoft 連接兩個客戶站點 | 在符合資格的電路上使用 Global Reach | 單靠此功能即可連線 Azure VNet |
| 繞過符合資格的閘道資料路徑 | FastPath 支援與必要條件 | 所有連線都不需要閘道 |
| 專用高容量連接埠交接 | ExpressRoute Direct | 自動具備災難復原能力 |
| 能承受對等互連位置中斷 | 在不同位置設置獨立電路 | 若服務提供者路徑匯流，仍能保持獨立 |

### 依據路由與服務可達性規劃

ExpressRoute 使用邊界閘道通訊協定動態交換路由。私人對等互連路徑用於 Azure 虛擬網路位址空間。Microsoft 對等互連則用於受支援的 Microsoft 公用服務，並需要單獨規劃路由和位址。只選擇符合需求的對等互連。啟用 Microsoft 對等互連，不會讓私人 VNet 路由透過該對等互連變得可用。

服務提供者、電路層級和對等互連位置會限制流量可到達的範圍。架構文件應列出來源前置詞、目的地前置詞、路由公告和預期的容錯移轉路徑。確認位址空間不會與已連線網路重疊。BGP 無法讓不明確的重疊前置詞變得安全。對於復原設計，請記錄電路故障時會撤回哪些路由，以及預期由哪條替代路徑接手。

## 實際運作方式

這家醫院的主要資料中心位於受支援的 ExpressRoute 位置附近，復原資料中心則位於另一個都會區。Azure 工作負載在兩個區域執行。審查從需求開始，而不是先猜測 SKU。

1. 列出每個站點必須連線的 Azure 區域和 Microsoft 服務。標示流量是否必須跨越地緣政治邊界。
2. 詢問服務提供者可從各站點提供哪些對等互連位置和實體路徑。要求提供路徑多樣性的佐證，而不只是兩個 BGP 工作階段。
3. 預估雙向尖峰流量。納入複寫突增、備份、容錯移轉負載和成長需求。將預估值與電路容量和閘道輸送量比較。
4. 根據地理可達性需求選擇 Local、Standard 或 Premium。只有在交接和營運模型需要專用連接埠時，才評估 Direct。
5. 對高關鍵性路徑，在不同對等互連位置設置兩條電路。在可行的情況下，採用不同的服務提供者和客戶邊界路徑。
6. 與兩個網路團隊定義私人對等互連、BGP 公告、驗證和路由篩選。確認兩端只公告預期的前置詞。
7. 在規劃的變更時段測試撤回電路。記錄收斂時間、應用程式影響，以及容錯移轉後承載流量的路由。

精簡的設計記錄可以如下所示：

```text
主要：位置 A 的 ER 線路，Premium，私人對等互連
備援：位置 B 的 ER 線路，Premium，私人對等互連
供應商路徑：實體多樣化，已由供應商驗證
Azure 區域：West Europe 和 East US
內部部署首碼：10.40.0.0/16、10.52.0.0/16
容錯移轉測試：撤回主要客戶端 BGP 工作階段，觀察復原路由
```

前置詞清單僅供說明。請以企業 IP 規劃核准且彼此不重疊的前置詞取代。設計必須等到負責人就路由公告、電路容量、閘道選擇、服務提供者責任和容錯移轉驗收標準達成一致後，才算完整。

### 使用 Azure CLI 檢視電路清單

使用唯讀的 CLI 清單作業，比較規劃中的電路與訂用帳戶清單。此命令不會建立或變更資源。

```bash
az network express-route list --resource-group rg-network --output table
```

將資源群組替換為核准的環境。將電路名稱、位置、層級和服務提供者狀態與設計記錄比較。此檢查只是審查依據之一，無法證明服務提供者路徑在實體上具有多樣性。

:::predict 醫院需要從兩個資料中心進行私人連線、存取另一地緣區域的 Azure，並承受電信業者或對等互連位置故障；哪些 ExpressRoute 決策應分開評估？
依服務涵蓋範圍與容量選擇 circuit 層級及頻寬；只有專用連接埠模式符合需求時才評估 ExpressRoute Direct；並針對所述故障設計個別 circuit 與站點備援。確認跨區域連線需求並測試路由；單一 circuit 的備援無法保護每個電信業者站點。
:::

:::warning 常見陷阱
- 將單一電路內連接 Microsoft 的兩條邊界連線視為能防範服務提供者或站點中斷。如果需求涵蓋這些故障，請採用不同位置和多樣化路徑。
- 混淆 Premium 和 ExpressRoute Direct。Premium 是可達範圍層級；Direct 是實體連線模型。
- 假設每個對等互連都能獨立使用全部電路頻寬。頻寬由電路共用，端對端輸送量也受其他因素限制。
- 只根據區域名稱選擇層級。請在目前文件中確認對等互連位置、相關聯的 Azure 區域和地理邊界。
- 當實際需求是存取 VNet 時啟用 Global Reach。Global Reach 連接客戶站點；VNet 存取則使用電路對等互連和閘道連線。
- 僅因電路有備援 BGP 工作階段就認定它具備韌性。請驗證服務提供者、客戶邊界設備和站點路徑是否彼此獨立。
:::

:::exam-lens 考試重點
- 根據交接需求，在服務提供者連線模型與 ExpressRoute Direct 之間做選擇。
- 區分 Local、Standard 和 Premium 的可達範圍。
- 將 Global Reach 和 FastPath 配對至其預期用途。
- 透過不同電路和對等互連位置設計韌性。
- 考量共用電路頻寬、BGP 路由和前置詞規劃。
:::

## 摘要

- ExpressRoute 是透過服務提供者或 Direct 交接提供的私人第 3 層連線。
- 電路層級定義可達範圍；電路頻寬定義共用容量。
- 內建的邊界備援無法涵蓋所有故障範圍。
- 不同位置和獨立路徑是達到最高韌性的關鍵。
- Global Reach、FastPath 和 Direct 分別滿足不同的架構需求。
- 記錄公告的前置詞，並在受控條件下測試容錯移轉。
