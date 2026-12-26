---
id: az700-l-connectivity-1b
exam: az-700
exam_version: Skills measured as of July 27, 2026
objective_ids:
- az700-connectivity-1
lang: zh-hant
title: 排查站點對站點 VPN 路由與原則
summary: 隔離站點對站點通道交涉、IPsec 原則、路由、回程路徑與 Azure Extended Network 設計問題。
origin: ai-draft
sources:
- url: https://learn.microsoft.com/en-us/credentials/certifications/resources/study-guides/az-700
  title: AZ-700 study guide (Microsoft Learn)
  checked: '2026-12-12'
  expect:
  - Create and configure an IPsec/Internet Key Exchange (IKE) policy
  - Diagnose and resolve virtual network gateway connectivity issues
  - Implement Azure Extended Network Design, implement, and manage
- url: https://learn.microsoft.com/en-us/azure/vpn-gateway/vpn-gateway-about-vpn-gateway-settings
  title: VPN Gateway configuration settings (Microsoft Learn)
  checked: '2026-12-12'
  expect:
  - The gateway VMs contain routing tables and run specific gateway services
  - Route-based VPN gateways are built on a different platform
  - The gateway type determines how the virtual network gateway is used
- url: https://learn.microsoft.com/en-us/windows-server/manage/windows-admin-center/azure/azure-extended-network
  title: Extend your on-premises subnets into Azure using extended network for Azure (Microsoft Learn)
  checked: '2026-12-12'
  expect:
  - stretch an on-premises subnet into Azure
  - keep their original on-premises private IP addresses
  - a bidirectional VXLAN tunnel between two Windows Server 2019 VMs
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
某製造商的 Azure VPN 通道穩定，但使用者回報有一個子網無法連線到資料中心的新應用程式。封包擷取顯示流量進入通道，卻沒有回應。網路團隊也計畫更換防火牆，並且必須在變更期間維持服務。你負責依層隔離故障、確認 IPsec 原則，並讓容錯移轉計畫可衡量。
:::

## 必須了解的內容

### 依序驗證通道狀態

VPN 連線有數個彼此獨立的條件。閘道必須完成佈建、對等端點必須可連線、IKE 交涉必須完成、IPsec 安全關聯必須安裝完成，而且流量必須符合交涉出的選取器或路由。僅有控制平面狀態，無法證明工作負載路徑正常。記錄每項測試的狀態與時間，才能分辨暫時性交涉失敗與持續性的路由缺陷。

先查看 Azure 連線狀態與診斷事件。檢查客戶裝置上相應的 IKE 與 IPsec 安全關聯狀態。如果 Azure 端回報已中斷，請比對對等端位址、共用金鑰、IKE 版本、提案，以及預先共用金鑰輪替日期。如果回報已連線，請在變更加密設定前檢查路由與封包計數器。確認客戶裝置的公用位址沒有變更，且中間的防火牆允許所需的 IPsec 流量。

進行資料平面檢查時，從已知來源測試已知目的地，並記錄來源位址、目的地位址、通訊協定與時間。檢查 VM 的有效路由，確認資料中心前綴選取虛擬網路閘道。檢查遠端裝置路由表，確認 Azure 前綴選取 VPN。接著檢查 NSG、Azure Firewall、客戶防火牆規則，以及目的地主機防火牆。回程流量必須遵循有效路由；即使正向路徑正確，非對稱路由也可能使具狀態檢查失效。

### 比對 IPsec 與 IKE 參數

網際網路金鑰交換 (IKE) 會交涉 IPsec 使用的安全關聯。兩端的 IKE 版本、加密與完整性演算法、Diffie-Hellman 群組及存留期值都必須相容。確切支援的值取決於閘道 SKU 與設定。請使用 Azure 目前支援的原則表，以及客戶裝置廠商的指示。不要複製無關通道的加密原則，並假設該原則受到支援。

合作夥伴要求指定演算法或計時器時，自訂 IPsec/IKE 原則很有用。此原則必須一致套用到 Azure 連線與客戶裝置。設定不相符可能完全無法交涉。如果不需要自訂原則，預設原則可減少設定偏差。變更原則時，請協調兩端，並在套用前擷取回復設定。

以原則為基礎的流量選取器也是常見混淆來源。選取器會定義通道保護的本機與遠端位址範圍。以路由為基礎的閘道通常依據路由衍生流量處理方式，而以原則為基礎的設計則使用明確的選取器配對。如果只有部分前綴失敗，請比對選取器、公告或設定的路由，以及實際位址配置。如果所有流量都在交涉階段失敗，請先調查 IKE 與對等端可連線性。

### 疑難排解路由與前綴

過時的區域網路閘道前綴可能會使 Azure 流量走錯方向。請將其與客戶路由表及正式核准的站點前綴清單比對。檢查是否與 Azure VNet 範圍、對等互連網路及其他 VPN 站點重疊。在 Azure VM 上，請檢查有效路由，而不只查看子網路由表資源。比預期路由更具體的路由，或透過 BGP 學習到的路由，可能會優先於較廣泛的預期路由。

如果使用 BGP，請檢查兩端的對等狀態、公告前綴與已選取路由。BGP 已建立不代表公告了正確的網路。檢查客戶裝置是否篩除 Azure 前綴，或容錯移轉期間是否撤回路由。如果未使用 BGP，請透過變更管制更新區域網路閘道與客戶路由。每次變更後都要驗證兩個方向。

### 將 Azure Extended Network 規劃為明確的延伸方案

Azure Extended Network 是學習指南中的一項目標子技能，但它是具有先決條件與支援部署模式的獨立解決方案。不要將它視為每個 VPN 連線都有的通用功能，也不要以此合理化未經規劃的位址空間重疊。提出方案前，請查閱目前的 Azure Extended Network 文件，了解支援的情境、元件與作業限制。說明它要滿足的實際需求，例如延伸現有網路設計，然後確認該方案是否適用於組織的拓撲與變更計畫。

記錄責任範圍。Azure VPN 閘道與客戶 VPN 端點仍須分別監視。Microsoft Learn 設計說明如何將內部部署子網延伸至 Azure，讓選定的虛擬機器在移轉期間保留原本的私人位址。此設計使用一對 Windows Server 虛擬設備，一台位於內部部署環境，一台位於 Azure，兩者透過雙向 VXLAN 通道連線。每個延伸子網都需要自己的設備配對。Microsoft 文件指出，最多支援 250 個 IP 位址，彙總輸送量約為 700 Mbps，實際輸送量會因設備 CPU 而異。同一個 Learn 頁面指出，Windows Admin Center 擴充功能目前無法從 2410 版的擴充功能摘要取得。規劃部署前，請確認目前的擴充功能是否可用，並將此解決方案視為受限的移轉橋接方案，而非通用網路設計。請驗證所選架構中的路由、名稱解析與故障復原行為。為計畫性維護及遠端端點中斷建立測試。設計標籤不能取代經過測試的路徑圖。

## 實際運作方式

倉庫子網 `10.51.12.0/24` 無法連線到資料中心服務 `10.20.44.18`。VPN 狀態顯示已連線。工程師首先擷取前往 `10.20.44.18` 的 VM 有效路由；該路由指向虛擬網路閘道。遠端管理員確認資料中心路由表中沒有 `10.51.0.0/16`。修正方式是在客戶裝置上公告或新增 Azure 前綴，然後驗證回程路徑。無須變更 IKE 原則。

另一個間歇性問題發生時，防火牆變更後兩端都顯示 IKE 交涉反覆失敗。變更紀錄顯示遠端公用端點已更新，但區域網路閘道仍包含舊位址。透過核准的變更更新該端點，確認可連線性，並比對兩端的 IKE 原則值。交涉成功後，擷取連線狀態與資料平面測試結果。

在維護時段，可以用結構化文字記錄實際測試：

```text
測試：倉庫到庫存系統
來源：10.51.12.25
目的地：10.20.44.18:443
Azure 有效路由：虛擬網路閘道
客戶端前往 10.51.0.0/16 的路由：VPN 介面
IKE/IPsec 狀態：已建立
應用程式結果：TCP 交握成功
回程路徑：經由 VPN 對稱返回
```

這份記錄可將「VPN 已連線」轉化為可測試的描述。如果服務之後失敗，請將有效路由、對等狀態與封包計數器和此基準資料比對。避免在工單中包含機密或完整封包內容。封包擷取應限制於必要中繼資料，並依照組織的資料處理規則加以保護。

更換防火牆時，如果設計允許，請平行設定新裝置，驗證其公用端點與相符的 IPsec 原則，並協調 Azure 設定中的通道變更。如果新裝置變更公用 IP 或支援的提案，請在維護時段更新 Azure 區域網路閘道或連線原則。保留舊設定，直到輸入與輸出應用程式測試都通過。確認在受控測試中刻意停用主要路徑時，監視警示會觸發。

### 比對症狀與可能故障層

| 症狀 | 首先收集的證據 | 可能區域 |
| --- | --- | --- |
| 連線中斷 | 對等端可連線性與 IKE 記錄 | 端點、金鑰或 IKE 交涉 |
| 已連線，但所有子網都無法運作 | 有效路由與兩端路由表 | 前綴或回程路徑 |
| 單一前綴失敗 | 選取器、BGP 公告、特定路由 | 前綴篩選或過時設定 |
| 單一應用程式連接埠失敗 | NSG、防火牆與主機規則 | 安全性原則或服務接聽程式 |
| 容錯移轉期間流量失敗 | 兩個通道狀態與路由收斂 | 備援設定或遠端邊緣 |

:::predict 通道已連線且流量進入通道，但新的資料中心子網路沒有回應；此外已排定更換防火牆。工程師應檢查並證明哪些事項？
檢查新子網路公告及學習到的前綴、有效路由與回程路徑，再確認 IKE/IPsec 設定和防火牆原則一致。記錄基準連線能力，並在更換期間測試兩條通道路徑，以實測容錯移轉，而非預設它會成功。
:::
```oca-lab
{
  "id": "az700-connectivity-1b-route-failover",
  "type": "branch",
  "title": "追查缺少的資料中心子網路，並演練防火牆維護",
  "start": "route",
  "nodes": {
    "route": {
      "prompt": "VPN 已建立且封包進入其中，但新的資料中心子網路沒有回應。工程師首先應驗證什麼？",
      "choices": [
        {
          "label": "比較 Azure 學習到的路由中是否包含新前綴，以及資料中心公告的回程路由，然後檢查有效路由。",
          "verdict": "best",
          "outcome": "這項調查會確認這個特定子網路的雙向路由是否有效。",
          "explain": "通道已連線只證明控制平面連線，無法證明每個新前綴都已公告或具備回程路由。應檢查兩端的路由證據。",
          "next": "maintenance"
        },
        {
          "label": "由於通道已建立，立即重建 VPN 閘道。",
          "verdict": "avoid",
          "outcome": "大範圍變更閘道可能中斷正常運作的通道，卻仍未找出缺少子網路的路徑。",
          "explain": "症狀只影響一個前綴，通道仍維持連線。更換閘道前，先追查路由公告與有效路由。"
        }
      ]
    },
    "maintenance": {
      "prompt": "修正後路由已可運作，而且一台邊界防火牆即將更換。變更紀錄應要求什麼？",
      "choices": [
        {
          "label": "因為設定中看得到替代通道，就假設它正常，然後關閉變更。",
          "verdict": "avoid",
          "outcome": "計畫沒有實際證據證明主要邊界停用時，流量能成功轉移。",
          "explain": "設定中存在某項路徑，不能證明路由已收斂或應用程式可連線。應在計畫的維護期間量測該路徑。"
        },
        {
          "label": "記錄基準連線能力，並在核准的維護時段測試替代通道、回程路由及應用程式路徑。",
          "verdict": "best",
          "outcome": "團隊已驗證實際容錯移轉行為；若替代路徑不完整，也能還原服務。",
          "explain": "設定了第二條路徑，不等於容錯移轉已可運作。在受控變更期間，透過仍可用的邊界測試雙向路由和應用程式。"
        }
      ]
    }
  }
}
```

:::warning 常見陷阱
- **把已連線狀態當成應用程式可連線的證明。** 請驗證實際來源、目的地、連接埠與反向路徑。
- **尚未檢查路由就變更加密設定。** 先確認 IKE 是否已建立，以及是否選取正確路由。
- **只更新 Azure 端。** 對等端點、原則參數與路由必須符合兩端管理員的變更計畫。
- **忽略回程路由。** 即使要求已到達遠端網路，具狀態防火牆仍可能丟棄非對稱流量。
- **假設 Azure Extended Network 是通用的位址重疊解決方法。** 請依據目前的 Learn 文件，確認確切的支援情境與設計邊界。
- **未測試待命路徑。** 備援拓撲圖不能證明容錯移轉、路由收斂與應用程式復原都能正常運作。
:::

:::exam-lens 考試重點
- 依序檢查通道交涉、路由選擇、安全性篩選與應用程式回應。
- 判斷何時可能是 IPsec/IKE 原則不相符，以及何時路由證據指向其他問題。
- 區分過時前綴、選取器問題與回程路徑失敗。
- 將 Azure Extended Network 視為範圍明確的子技能，並須另行查閱目前文件。
- 選擇能區分控制平面連線狀態與實際資料平面健康狀況的診斷方法。
:::

## 摘要

- S2S 疑難排解須分別檢查對等端可連線性、IKE/IPsec 交涉、路由、篩選與應用程式健康狀況。
- 通道已連線仍可能因路由公告或缺少回程路由而失敗。
- 自訂 IPsec/IKE 原則值必須受到支援，並且與對等端設定相符。
- 變更加密設定前，請比對有效路由與遠端路由表。
- 請依據目前的官方文件驗證 Azure Extended Network 的先決條件與拓撲。
- 計畫性容錯移轉測試應證明應用程式路徑正常，而不只是第二個通道處於連線狀態。
