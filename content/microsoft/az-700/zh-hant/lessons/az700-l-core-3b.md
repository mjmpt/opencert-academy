---
id: az700-l-core-3b
exam: az-700
exam_version: Skills measured as of July 27, 2026
objective_ids:
- az700-core-3
lang: zh-hant
title: Azure Route Server 與 NAT Gateway 適用於不同的網路需求
summary: 與支援的 NVA 動態交換路由，並為選定子網提供受管理的輸出來源位址轉譯。
origin: ai-draft
sources:
- url: https://learn.microsoft.com/en-us/azure/route-server/overview
  title: Azure Route Server overview (Microsoft Learn)
  checked: 2026-12-12
  expect:
  - Azure Route Server is a fully managed Azure service
- url: https://learn.microsoft.com/en-us/azure/virtual-network/nat-gateway/nat-overview
  title: Azure NAT Gateway overview (Microsoft Learn)
  checked: 2026-12-12
  expect:
  - A NAT gateway doesn't permit unsolicited inbound connections from the internet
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
一家媒體公司在中心網路中執行兩個虛擬網路設備（NVA），並與 Azure 工作負載交換路由。維護時段即將到來，網路團隊希望停止在每個設備上維護靜態路由。另一個應用程式子網需要可預測的輸出來源位址，以符合廠商允許清單的要求。你必須判斷 Azure Route Server 適用於何處，以及 NAT Gateway 是否能滿足第二項需求。
:::

## 你需要了解的事項

### Azure Route Server 會交換路由

Azure Route Server 是一項受管理服務，可在虛擬網路設備與 Azure 虛擬網路之間啟用動態路由。它使用邊界閘道協定（BGP）與支援的虛擬網路設備交換路由。設備會向 Route Server 宣告前綴，而 Route Server 可以向設備宣告 Azure 虛擬網路路由。當已連線網路的前綴變更時，這可減少手動維護設備路由清單的需求。

Route Server 是控制平面的路由交換服務。它不會檢查封包、篩選流量、提供網際網路輸出轉譯，也不會取代防火牆。NVA 仍負責轉送流量及套用任何安全性原則。BGP 學習到的路由可以影響路由集合，但資料平面仍需要有效的下一個躍點、設備轉送能力，以及相容的子網路由選取。

常見的設計是在中心 VNet 中放置 Route Server 和 NVA。設備使用 BGP 與 Route Server 建立對等互連。設計必須考量設備廠商支援的 BGP 設定，以及 Azure Route Server 的部署需求。部署時需要專用子網，名稱為 AzureRouteServerSubnet，並符合必要的位址大小和服務限制。不要在該子網中放置無關的工作負載。配置中心網路範圍前，請先確認目前的部署需求。

當 NVA 必須動態學習 Azure VNet 路由，或 Azure 必須學習 NVA 宣告的路由時，Route Server 就很有用。並非每種中心與輪輻設計都必然需要它。若拓撲小且固定，使用 UDR 可能更簡單。若拓撲中的前綴或設備會變動，且 NVA 支援所需的 BGP 行為，動態拓撲便可受益於路由交換。

### NAT Gateway 提供輸出來源位址轉譯

Azure NAT Gateway 是子網的受管理輸出連線服務。它會為輸出流量提供來源網路位址轉譯，並使用相關聯的公用 IP 位址或公用 IP 前綴作為外部來源位址。當外部服務要求使用穩定的來源位址集合進行允許清單控管時，這項功能就很有用。子網關聯會決定哪些工作負載流量使用 NAT Gateway。

NAT Gateway 不接受未經請求的輸入連線。它不是負載平衡器、輸入防火牆，也不能取代 VPN 閘道。它也不會透過 NVA 選取任意路由。路由和輸出轉譯彼此相關，但屬於不同的決策：路由會決定下一個躍點，而 NAT Gateway 則為其相關聯子網中支援的流量提供輸出轉譯。

NAT Gateway 可以使用多個公用 IP 位址或一個前綴，以提供輸出 SNAT 容量。這會明確指定外部來源位址集合，但使用該服務的合作夥伴必須允許所有已指派的位址。如果位址穩定性很重要，請避免依賴團隊日後可能解除關聯的位址。變更相關聯的公用 IP 資源前，請記錄其負責人，並更新合作夥伴的允許清單。

當子網有多種輸出機制時，請判斷哪一種機制會控制該流量。Azure 文件指出，NAT Gateway 與子網建立關聯時，是優先採用的輸出方法。不要只憑網路圖推斷實際路徑。請檢查路由表、子網關聯、防火牆需求，以及目的地觀察到的來源位址。如果原則要求集中式檢查，請透過預定的防火牆架構傳送流量，並確認 NAT Gateway 應位於工作負載子網或其他輸出位置。

### 根據轉送問題選擇服務

Route Server 用於處理 Azure 與 NVA 之間的動態路由交換。NAT Gateway 用於處理輸出來源位址轉譯和可擴展的 SNAT。防火牆用於檢查與篩選原則。VPN 或 ExpressRoute 閘道則提供與外部網路的私人連線。這些服務可以並存，但不應只因需求中出現「網路」一詞就選用某項服務。

| 需求 | 適用的服務或功能 | 不提供的功能 |
| --- | --- | --- |
| 與 NVA 動態交換路由 | 使用 BGP 的 Azure Route Server | 不會檢查封包或轉譯來源位址 |
| 為子網提供可預測的輸出公用來源位址 | 搭配公用 IP 資源的 NAT Gateway | 不接受新的輸入流量，也不會篩選應用程式流量 |
| 檢查流量並允許或拒絕流量 | 防火牆或已設定的 NVA | 未經路由設定，不會自動宣告所有路由 |
| 私下連線至站台網路 | VPN 或 ExpressRoute 閘道 | 不會提供一般的網際網路存取輸出 SNAT 集區 |

## 實際運作方式

這家媒體公司在其中心網路和工作負載網路中使用 10.50.0.0/16。NVA 廠商支援 BGP，並會宣告分支摘要路由。工程師會在中心網路的專用 Route Server 子網中部署 Route Server，設定設備的 BGP 對等互連，並確認預期的 Azure 和分支前綴會出現在兩端。接著，他們會檢查測試工作負載 NIC 上的有效路由，以確認前往分支目的地時選取的下一個躍點。

輸出應用程式有不同的需求。廠商只接受來自核准公用來源位址的流量。團隊會建立 Standard 公用 IP 或公用 IP 前綴、建立 NAT Gateway、建立位址資源關聯，並將 NAT Gateway 與應用程式子網建立關聯。團隊會從應用程式進行受控測試，確認廠商所見的公用來源位址。在移轉正式環境工作負載前，團隊會將該位址記錄在允許清單工作單中。

CLI 工作流程可以建立 NAT Gateway 資源。名稱和區域必須符合部署計畫：

```bash
az network public-ip create \
  --resource-group rg-edge-prod \
  --name pip-egress-prod \
  --location eastus \
  --sku Standard \
  --allocation-method Static

az network nat gateway create \
  --resource-group rg-edge-prod \
  --name nat-app-prod \
  --location eastus \
  --public-ip-addresses pip-egress-prod

az network vnet subnet update \
  --resource-group rg-app-prod \
  --vnet-name vnet-app-east \
  --name snet-workers \
  --nat-gateway nat-app-prod
```

工程師會在入口網站中驗證資源關聯，並測試實際的輸出連線。建立 NAT Gateway 並不能證明正確的子網正在使用它、防火牆原則允許該連線，或第三方允許清單已更新。每一項都需要個別的驗收檢查。

對於 Route Server，請驗證 NVA 上的 BGP 對等互連狀態及已宣告的路由。然後檢查 Azure 學習到的路由，以及預定子網中 VM 的有效路由。如果路由存在但流量失敗，請檢查 NVA 轉送和防火牆原則，不要反覆變更 BGP。如果靜態 UDR 覆寫了預期的學習路由，請審慎調整路由設計，並重新測試回程方向。

變更記錄應區分控制平面證據與資料平面證據。BGP 工作階段處於已建立狀態，只能證明路由鄰接關係，不能證明應用程式可連線。NAT Gateway 關聯只能證明子網設定，不能證明應用程式連線成功。在變更時段擷取路由輸出、設備記錄和觀察到的輸出位址，讓復原時有明確的基準可供比對。

:::predict 兩台中樞 NVA 透過 BGP 與 Azure 交換路由，而某個工作負載子網路需要穩定的出口位址供廠商列入允許清單。哪些服務分別滿足這些需求？

使用 Azure 路由 Server 與支援 BGP 的 NVA 動態交換路由，接著驗證學習到的路由和有效路由。使用 NAT 閘道搭配核准的公用 IP 資源，作為工作負載子網路的出口來源位址。路由 Server 不是封包轉送設備，NAT 閘道不提供輸入連線，也不能取代防火牆原則。
:::

```oca-lab
{
  "id": "az700-core3b-route-egress-v1",
  "type": "branch",
  "title": "依需求配對路由交換與輸出身分",
  "start": "routes",
  "nodes": {
    "routes": {
      "prompt": "中樞 NVA 支援 BGP，團隊希望停止在每台設備上維護靜態路由。應評估什麼？",
      "choices": [
        {
          "label": "在專用子網路部署 Azure 路由 Server，設定 BGP 對等端，並驗證公告與學習到的前綴。",
          "verdict": "best",
          "outcome": "可根據設備與 Azure 的路由證據檢視路由交換情況。",
          "explain": "路由 Server 會交換路由；NVA 仍負責轉送封包並套用自身原則。",
          "next": "egress"
        },
        {
          "label": "使用 NAT 閘道將 NVA 的 BGP 路由散布給 Azure 工作負載。",
          "verdict": "avoid",
          "outcome": "路由交換需求仍未獲得解決。",
          "explain": "NAT 閘道提供輸出來源位址轉譯，不是 BGP 路由交換服務。"
        }
      ]
    },
    "egress": {
      "prompt": "另一個子網路需要可預測的公用來源位址，供廠商列入允許清單。負責人應驗證哪項設定？",
      "choices": [
        {
          "label": "將 NAT 閘道及核准的 Standard 公用 IP 或 prefix 關聯至應用程式子網路，然後確認實際觀察到的出口位址。",
          "verdict": "best",
          "outcome": "廠商可將子網路實際使用的來源位址加入允許清單。",
          "explain": "資源關聯與受控的輸出檢查可驗證設定的出口身分。"
        },
        {
          "label": "依靠路由 Server 讓子網路的輸出來源位址保持穩定。",
          "verdict": "avoid",
          "outcome": "單靠路由交換無法滿足出口位址需求。",
          "explain": "路由 Server 會交換路由，不會提供 NAT 來源位址轉譯。"
        }
      ]
    }
  }
}
```

:::warning 常見陷阱
- 把 Route Server 當成封包轉送設備。NVA 仍負責轉送流量並套用自己的原則。
- 未確認專用子網需求就部署 Route Server。在中心網路變得擁擠前，先保留適當的位址空間。
- 為可由 UDR 清楚管理的少量靜態路由選擇 Route Server。應根據路由變動頻率和作業負責範圍選擇服務。
- 期待 NAT Gateway 提供輸入連線能力。它用於輸出流量和來源位址轉譯。
- 假設 NAT Gateway 會取代防火牆，或強制流量經過檢查。請分別確認所選的路由和原則路徑。
- NAT Gateway 可使用一組位址，卻只在合作夥伴允許清單中更新一個位址。請協調所有已關聯的公用位址。
:::

:::exam-lens 考試重點
- 識別 NVA 與 Azure 之間的 BGP 路由交換是 Route Server 的適用情境。
- 區分動態路由交換與封包檢查和轉送。
- 當子網需要受管理的輸出連線和已知公用來源位址時，選擇 NAT Gateway。
- 若需求是未經請求的輸入存取或防火牆篩選，排除 NAT Gateway。
- 將路由學習、有效路由、子網關聯和回程路徑視為不同項目分別驗證。
:::

## 摘要

- Route Server 使用 BGP 與支援的 NVA 交換路由。
- NVA 仍會轉送封包並執行自己的原則。
- NAT Gateway 為相關聯的子網提供受管理的輸出來源位址轉譯。
- NAT Gateway 不提供輸入存取，也不會取代流量檢查控制。
- 分別驗證控制平面設定和實際流量行為。
