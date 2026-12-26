---
id: az700-l-delivery-1b
exam: az-700
exam_version: Skills measured as of July 27, 2026
objective_ids:
- az700-delivery-1
lang: zh-hant
title: Traffic Manager 與 Gateway Load Balancer 適用於不同的流量傳遞路徑
summary: 為全球應用程式選擇 DNS 端點，並透過透明式設備串接進行內嵌檢查，接著規劃健康狀態與容錯移轉行為。
origin: ai-draft
sources:
- url: https://learn.microsoft.com/en-us/azure/traffic-manager/traffic-manager-routing-methods
  title: Traffic Manager routing methods (Microsoft Learn)
  checked: 2026-12-12
  expect:
  - Each Traffic Manager profile applies one routing method
  - determines which endpoint to return in the DNS response
  - Priority routing when you want to use
  - Weighted traffic-routing method allows you to distribute traffic evenly
- url: https://learn.microsoft.com/en-us/azure/load-balancer/gateway-overview
  title: Gateway Load Balancer (Microsoft Learn)
  checked: 2026-12-12
  expect:
  - designed for high performance and high availability scenarios
  - high availability scenarios with third-party Network Virtual Appliances
  - provides the bump-in-the-wire technology you need to
  - maintains flow stickiness to a specific instance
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
一家媒體公司營運兩個區域性 Web 平台，並希望有管控地從資料中心遷移至 Azure。另外，安全團隊必須透過廠商防火牆設備檢查流向公開應用程式的流量，同時不變更應用程式路由。這些需求聽起來像負載平衡，但實際上需要兩種不同機制：DNS 回應選擇與透明式網路設備串接。
:::

## 必須了解的內容

### Traffic Manager 傳回 DNS 答案

Azure Traffic Manager 是以 DNS 為基礎的流量分配服務。用戶端解析設定檔名稱，而 DNS 回應會指出一個端點。Traffic Manager 不會位於封包路徑中，也不會代理後續的 HTTP 或 TCP 工作階段。用戶端取得端點位址後，便會直接連線至該服務。這項差異會影響私人端點、TLS、快取及容錯移轉預期。DNS 決策可以影響新的連線，但無法將已建立的 TCP 工作階段移至另一個區域。

一個設定檔一次使用一種路由方法。優先順序方法會傳回優先順序最高且健康的端點，適合主動式被動容錯移轉。加權選取會依據設定的權重傳回端點，支援逐步推出或流量調整。效能方法會根據 DNS 查詢位置與設定的 Azure 區域選擇端點。地理位置方法會將查詢位置對應至端點，以符合在地化或資料落地需求。多值方法會傳回多個健康的 IP 端點，而子網路方法會將來源 IP 範圍對應至選取的端點。若單一方法無法滿足需求，可使用巢狀設定檔組合多種方法。

DNS 快取會影響觀察到的流量分配。遞迴解析器與用戶端裝置會依據 DNS TTL 行為快取答案。加權設定檔不代表每個 HTTP 要求都會獨立抽樣。因此，若少量用戶端位於同一個遞迴解析器之後，所看到的分配可能與設定的權重不同。規劃測量時，應同時考量 DNS 回應與實際用戶端行為；快取與長時間連線會影響結果，因此不要承諾精確的要求百分比。

端點監視會檢查設定的通訊協定、連接埠，以及 HTTP 或 HTTPS 的路徑。端點狀態降級時，該端點會從回應中排除，並依照設定檔的路由方法傳回可用的替代端點。HTTPS 監視會檢查是否存在憑證，但不會驗證其信任鏈或主機名稱。健康探查成功不代表完整的使用者工作流程一定成功。應選擇能代表服務就緒狀態的輕量端點，並確認防火牆規則允許監視來源。

### Gateway Load Balancer 串接設備

Gateway Load Balancer 可將受支援的第三方 Network Virtual Appliances 整合至流量路徑。常見用途包括防火牆檢查、入侵防禦、封包分析或流量鏡像。取用端資源會參照 Gateway Load Balancer 前端。此串接會讓流量經過設備層，而不需要應用程式團隊為 Gateway Load Balancer 本身新增使用者定義路由。

此服務會讓流量與特定設備執行個體保持關聯，以維持流量對稱性。這點很重要，因為許多具狀態的防火牆要求對話的兩個方向都經過同一個執行個體。Gateway Load Balancer 會在服務與設備集區之間使用 VXLAN 封裝。NVA 必須針對通道介面與受支援的流量行為進行設計。串接並非另一種前端負載平衡規則，也不會自行檢查應用程式內容。檢查功能由選取的 NVA 提供。

Gateway Load Balancer 不同於區域性或跨區域 Load Balancer，其用途是將 NVA 插入服務路徑。它也不同於 Application Gateway，後者是可依主機或路徑進行路由的 HTTP 感知反向 Proxy。不要選擇 Gateway Load Balancer 在多個區域間分配 Web 工作負載，也不要選擇 Traffic Manager 強制每個封包通過透明式內嵌設備。

### 比較各項服務

| 需求 | 服務 | 決策點 |
| --- | --- | --- |
| 為 DNS 用戶端選取區域端點 | Traffic Manager | 路由方法與端點健康狀態 |
| 將 TCP 或 UDP 流量分配至多個區域後端 | Load Balancer | 前端、規則、集區與探查 |
| 將受支援的第三方 NVA 插入內嵌路徑 | Gateway Load Balancer | 取用端串接與設備通道支援 |
| 依主機名稱或 URL 路徑路由 HTTPS | Application Gateway | 接聽程式與要求路由規則 |
| 區域故障時將新使用者導向其他區域 | Traffic Manager 或跨區域 LB | DNS 選取或第 4 層全域前端 |

## 實際運作方式

該公司有 `east.contoso.example` 和 `west.contoso.example` 兩個公開 Web 端點。遷移期間，公司希望 10 percent 的 DNS 回應將使用者導向 Azure 端點，其餘則導向現有資料中心。操作人員建立加權設定檔，啟用並驗證兩個端點，設定代表預期回應偏好的權重，並將健康檢查設為穩定的就緒路徑。接著，團隊會比較多個遞迴解析器實際傳回的 DNS 答案，再提高 Azure 的流量占比。

若是計畫性維護，團隊可以改用優先順序設定檔。生產端點設為最高優先順序，備援端點設為下一個優先順序。團隊會啟用端點監視，避免在新的 DNS 查詢中傳回狀態降級的主要端點。變更計畫會考量快取答案：在解析器重新整理記錄之前，使用者可能會繼續連線至先前傳回的端點。降低 TTL 有助於後續的轉換，但必須提早變更，讓現有快取值有時間過期。

安全平台團隊部署 NVA 擴展集與 Gateway Load Balancer。公開應用程式前端會設定為串接至 Gateway Load Balancer 前端。設備團隊會驗證其執行個體能處理所需的封裝流量、保留預期的來源資訊，並讓流量的兩個方向都通過同一個設備執行個體。受控測試會傳送已知流量、確認設備遙測中有檢查紀錄，並驗證應用程式回應會沿對稱路徑返回。

營運交接會明確指出各項健康訊號的負責人。應用程式負責人維護就緒端點。網路團隊管理 DNS 設定檔設定與端點監視。安全團隊管理設備容量、特徵碼更新，以及廠商產品中的失敗開放或失敗關閉原則決策。明確劃分責任，能避免將 DNS 健康檢查誤認為內嵌防火牆健康狀態的證明。

:::predict 加權 Traffic Manager 設定檔預計將少量 DNS 回應導向新的 Azure 端點，但測試辦公室仍連到舊資料中心。端點健康正常。變更權重前，操作人員應驗證什麼？
檢查多個遞迴解析器傳回的 DNS 回應，以及辦公室用戶端觀察到的 TTL 和快取狀態。Traffic Manager 會在 DNS 中回傳端點資訊；它不會代理每個請求，也不會重新分配既有工作階段。服務多名用戶端的單一解析器可能保留較早的回應，因此端點健康且權重已設定，不代表每個請求或每間辦公室都會立即看到預期比例。確認設定檔方法、端點狀態和監視設定正確，再將新的 DNS 回應與實際用戶端連線比較。區域維護時，在變更時段納入快取回應和既有連線的考量。只有在團隊理解差異來自 DNS 快取、解析器位置或端點選擇後，才變更權重。
:::
```oca-lab
{
  "id": "az700-delivery1b-dns-routing-v1",
  "type": "branch",
  "title": "檢查 DNS 流量選擇",
  "start": "answers",
  "nodes": {
    "answers": {
      "prompt": "加權 Traffic Manager 設定檔健康正常，但數個辦公室用戶端仍連到舊端點。操作人員應先比較什麼？",
      "choices": [
        {
          "label": "比較辦公室解析器收到的 DNS 回應與 TTL 行為。",
          "verdict": "best",
          "outcome": "團隊可找出快取回應或解析器回應不均的情況。",
          "explain": "Traffic Manager 回傳 DNS 回應，解析器快取會影響觀察到的分配結果。",
          "next": "failover"
        },
        {
          "label": "變更後端 Load Balancer 規則，強制每個請求都到 Azure。",
          "verdict": "avoid",
          "outcome": "這會改動封包路徑設定，卻沒有處理 DNS 選擇。",
          "explain": "Traffic Manager 不會代理後續連線。"
        }
      ]
    },
    "failover": {
      "prompt": "主要端點現在回報劣化。變更負責人應如何向使用者說明容錯移轉時間？",
      "choices": [
        {
          "label": "新的 DNS 回應可能偏好健康的替代端點，但快取回應和既有工作階段可能持續使用。",
          "verdict": "best",
          "outcome": "維護計畫已考量解析器快取和作用中連線。",
          "explain": "DNS 選擇會影響後續解析與連線，不會改變已建立的工作階段。"
        },
        {
          "label": "每個作用中的 TCP 工作階段都會立即移至備援端點。",
          "verdict": "avoid",
          "outcome": "此計畫承諾 DNS 無法執行的封包遷移。",
          "explain": "Traffic Manager 不在封包路徑中。"
        }
      ]
    }
  }
}
```

:::warning 常見陷阱
- 將 Traffic Manager 誤認為反向 Proxy。它會傳回 DNS 答案；用戶端會直接連線至端點。
- 期待加權路由控制每個要求。DNS 快取與持續連線會影響觀察到的流量占比。
- 將 HTTPS 監視當作憑證驗證。Microsoft 說明探查會檢查憑證是否存在，而非憑證是否有效。
- 認為 DNS 容錯移轉會移動作用中的連線。它會影響後續 DNS 查詢與連線的端點選取。
- 選用 Gateway Load Balancer 進行一般區域流量分配，而非透明式 NVA 插入。
- 讓其中一個方向的流量繞過具狀態的設備。正式環境進行串接前，應驗證流量對稱處理與設備健康狀態。
:::

:::exam-lens 考試重點
- 區分以 DNS 為基礎的端點選取、封包 Proxy 與第 4 層流量分配。
- 根據需求選用優先順序、加權、效能、地理位置、多值與子網路路由。
- 說明容錯移轉時，將端點監視與 DNS 快取納入考量。
- 辨識 Gateway Load Balancer 是用來透明插入第三方 NVA 的服務。
- 了解 Gateway Load Balancer 設計中的設備流量對稱性與 VXLAN 通道考量。
:::

## 摘要

- Traffic Manager 會選擇在 DNS 回應中顯示的端點。
- 設定檔一次使用一種路由方法，也可透過巢狀設定檔組合多種行為。
- 健康監視與 DNS 快取會影響容錯移轉時間與觀察到的流量分配。
- Gateway Load Balancer 會將受支援的設備串接至流量路徑。
- 有狀態的檢查需要對稱流量，並需依設備需求設定通道。
- 根據決策發生的位置選擇服務：DNS、第 4 層、HTTP 或內嵌設備路徑。
