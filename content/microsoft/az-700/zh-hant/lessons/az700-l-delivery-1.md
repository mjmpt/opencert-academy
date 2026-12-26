---
id: az700-l-delivery-1
exam: az-700
exam_version: Skills measured as of July 27, 2026
objective_ids:
- az700-delivery-1
lang: zh-hant
title: 選擇並設定 Azure Load Balancer 處理區域流量
summary: 讓 Load Balancer 的範圍與 SKU 符合工作負載，再有意識地建構前端、後端、探查、負載平衡與輸出行為。
origin: ai-draft
sources:
- url: https://learn.microsoft.com/en-us/azure/load-balancer/load-balancer-overview
  title: What is Azure Load Balancer? (Microsoft Learn)
  checked: 2026-12-12
  expect:
  - distribute Layer 4 TCP or UDP traffic
  - single point of contact for clients
  - flows are distributed according to configured
  - backend pool instances can be Azure virtual machines
- url: https://learn.microsoft.com/en-us/azure/load-balancer/load-balancer-custom-probe-overview
  title: Health probes in Azure Load Balancer (Microsoft Learn)
  checked: 2026-12-12
  expect:
  - detects the health status of your application instances
  - sends a request to the instances to check
  - health probes support multiple protocols
  - the interval value determines how frequently the health probe checks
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
某區域性票務平台在 Virtual Machine Scale Set 上執行 API。部署期間必須在替換執行個體時維持服務可連線，營運團隊也需要穩定的輸出位址，供付款合作夥伴加入允許清單。網路工程師必須選擇適當的負載平衡範圍，並分別定義健康狀態、輸入流量分配與輸出轉譯。
:::

## 必須了解的內容

### 服務邊界

Azure Load Balancer 在第 4 層分配 TCP 或 UDP 流量。它不會檢查 HTTP 路徑、不會終止 TLS，也不會依主機名稱做出判斷。用戶端會連線到前端 IP 與連接埠。負載平衡規則會將該前端組合映射至後端集區及後端連接埠。服務會使用健康探查，判斷哪些集區成員應接收新流量。既有流量的行為和連線持續性，與應用程式工作階段管理是不同事項。因此，需要路徑路由或 Cookie 親和性的設計，應使用 Application Gateway 等應用程式 Proxy。

資料路徑包含四個部分：前端 IP 組態、後端集區、健康探查與規則。若沒有健康的後端，規則便無法提供流量服務。沒有規則的後端集區，則不會透過該前端接收用戶端流量。在變更紀錄中明確記載接聽程式連接埠與後端連接埠。TCP 443 上的前端可以映射到不同的後端連接埠，前提是服務確實在該連接埠接聽，但 Load Balancer 本身不會解密或重新加密 TLS。

### 範圍與 SKU 選擇

若後端執行個體位於同一個 Azure 區域，且該區域需要第 4 層虛擬 IP，請使用區域 Load Balancer。跨區域 Load Balancer 提供全域前端，將流量分配至各區域的 Load Balancer。它不會取代區域資料平面：每個參與的區域仍須有合適的區域部署與健康容量。跨區域分配適用於區域復原能力或第 4 層全域入口。若用戶端必須依地理位置或效能原則解析到不同端點，它不能取代以 DNS 為基礎的端點選擇。

Public 與 internal 描述前端的可連線範圍。Public 前端會接受來自公用網路的流量，並受設計中其他控制措施限制。Internal 前端使用虛擬網路中的私人位址，供具備私人連線能力的呼叫端使用。Internal 不代表不需要路由或存取控制。子網路、對等互連、路由與網路安全規則仍會決定呼叫端能否連線到前端。

Standard SKU 是新設計的合適預設選擇。它支援現代功能集，且預設採取安全設定。Basic SKU 公用 IP 與 Load Balancer 資源已於 2025 年退役，因此新部署不應以 Basic 為規劃基礎。SKU 選擇也會影響支援的功能、後端類型、可用區行為與組態相容性。變更生產環境前端之前，請確認目前的區域與服務限制，因為 SKU 遷移可能需要取代資源，而不能直接切換。

### 規則、探查與流量行為

負載平衡規則會定義前端通訊協定與連接埠、後端連接埠、後端集區、探查與分配行為。分配設定會控制新流量如何指派。五元組雜湊會使用來源 IP、來源連接埠、目的地 IP、目的地連接埠與通訊協定。來源 IP 親和性模式使用較少欄位，可讓用戶端持續導向同一個後端，但許多用戶端共用來源位址時，可能造成分配不均。兩種模式都不保證應用程式層級的工作階段狀態。若應用程式需要工作階段狀態，請將其儲存在共用服務中，或使用應用程式層功能。

健康探查是可用性訊號，不是完整的合成測試。TCP 探查會檢查能否建立連線。HTTP 或 HTTPS 探查會要求某個路徑並評估回應。應用程式應提供能反映此流量就緒狀態的路徑。如果探查只確認程序能接受 TCP 連線，即使執行個體的相依服務無法使用，它仍可能被判定為健康。反過來說，若相依性檢查過於嚴格，共用下游服務發生中斷時，可能會移除所有後端。請選擇符合服務復原行為的探查通訊協定、連接埠、路徑、間隔與不健康門檻。

輸入 NAT 規則與負載平衡規則不同。NAT 規則會將特定前端連接埠映射到特定後端執行個體與連接埠。它適用於直接管理或疑難排解路徑，不過管理存取通常應使用 Bastion 等受控服務。NAT 規則不會將要求分散到集區。避免讓互相衝突的規則使用相同的前端通訊協定與連接埠。

輸出連線能力也需要獨立設計。明確的輸出規則會定義後端執行個體如何使用公用前端進行 SNAT。相較於依賴隱含行為，這種方式能更明確預測輸出來源位址與連接埠容量。請估算並行輸出連線數與 SNAT 連接埠需求。如果工作負載需要大規模且可預測的輸出連線能力，請比較 NAT Gateway 與 Load Balancer 輸出規則，不要假設輸入規則也會提供輸出連線能力。

### 比較各項決策

| 需求 | Load Balancer 選擇 | 適用原因 |
| --- | --- | --- |
| 私人用戶端需要區域 TCP 端點 | Internal 區域前端 | 可透過私人路由連線到前端 |
| 網際網路用戶端需要區域 TCP 端點 | Public 區域前端 | 前端可透過公用位址連線 |
| 單一第 4 層入口點涵蓋多個區域 | Cross-region Load Balancer | 區域 Load Balancer 仍是各區域的後端 |
| 用戶端要求需要 URL 或主機路由 | Application Gateway | Load Balancer 不會檢查 HTTP 應用程式資料 |
| 單一後端需要固定的輸入連接埠映射 | 輸入 NAT 規則 | NAT 會將前端連接埠映射到特定執行個體 |
| 後端需要穩定且明確的 SNAT 行為 | 明確的輸出規則或 NAT Gateway | 輸出連線會與輸入流量分配分開設定 |

## 實際運作方式

這個票務平台在 East US 的擴展集上有兩個 API 執行個體。API 透過 TCP 8443 接聽，而用戶端則透過 TCP 443 連線。只有在程序載入組態並能處理要求後，就緒端點才會傳回 HTTP 200。客戶流量需要 Standard public 前端，付款合作夥伴則要求已知的輸出來源位址。

操作人員先從擴展集建立後端集區，再以 API 實際接聽的連接埠與就緒路徑建立探查。規則會將前端 TCP 443 連接到後端 TCP 8443。明確的映射很有用，可避免審查者誤以為 VM 在 443 接聽。在入口網站中，對應的操作順序是 Load balancers、所選資源、Backend pools、Health probes 與 Load balancing rules。前端則在 Frontend IP configuration 下建立。名稱應標示環境與用途，例如 `fe-public-prod` 和 `probe-api-ready`。

規則的 Azure CLI 組態範例如下：

```bash
az network lb rule create \
  --resource-group rg-ticketing-prod \
  --lb-name lb-ticketing-east \
  --name rule-https-api \
  --protocol Tcp \
  --frontend-port 443 \
  --backend-port 8443 \
  --frontend-ip-name fe-public-prod \
  --backend-pool-name pool-api \
  --probe-name probe-api-ready \
  --idle-timeout 15
```

此命令假設 Load Balancer、前端、集區與探查都已存在。套用前，工程師會確認前端為 Standard、集區包含預期的擴展集，而且 Load Balancer 能連線到探查路徑。後端子網路的網路安全規則必須允許探查與應用程式流量。規則即使語法有效，如果探查遭到封鎖或應用程式傳回非預期狀態，仍可能沒有任何健康成員。

對於合作夥伴的輸出流量，工程師會記錄相同的公用位址是否適合用於 SNAT，以及連接埠容量是否符合連線需求。如果使用輸出規則，其後端集區必須是預期的集區，且前端公用位址必須是合作夥伴核准的位址。如果改用 NAT Gateway，則會在子網路層級建立關聯，並檢查其位址容量與路由影響。合作夥伴應將輸出路徑實際使用的位址加入允許清單，而不是直接假設輸入客戶流量的前端位址也會用於輸出。

部署會分階段進行。首先部署健康端點，並從允許的網路確認其回應。接著新增一個後端並確認探查狀態。然後新增規則，測試公用接聽程式與合作夥伴輸出流量。最後擴展集區並觀察健康狀態與連線分配。回復時，先移除或停用新規則，再變更現有前端；若共用公用 IP 仍由其他服務使用，請勿刪除。

:::predict 票務 API 在前端 TCP 443 接受客戶流量，後端監聽 TCP 8443；新增探查後，集區中的所有成員都顯示不健康。變更負載平衡規則前，哪些檢查最能隔離可能原因？
先從 Load Balancer 子網路檢查探查通訊協定、後端連接埠、就緒路徑、預期回應和網路安全規則。即使前端到後端的連接埠對應正確，探查若指向錯誤連接埠或路徑，仍可能將每個執行個體標示為不可用。確認應用程式在設定路徑回傳其文件所述的健康回應，且後端集區包含預期的擴展集。接著檢查探查狀態和規則關聯。不要依 VM 電源狀態推定後端已就緒，也不要變更輸出 SNAT 來處理輸入健康結果。成員恢復健康後，將客戶接聽程式與合作夥伴輸出路徑分開測試，因為輸入流量分配和輸出來源位址轉譯使用不同設定。
:::

:::warning 常見陷阱
- 用 Load Balancer 執行 URL 路由。它只能查看傳輸組合，因此依主機或路徑路由時，應使用可處理 HTTP 的服務。
- 把探查當成完整的使用者交易。探查應指出後端是否就緒，但不應因外部相依服務中斷而移除所有執行個體。
- 假設輸入規則會讓執行個體能連線輸出。請另外設定並驗證 SNAT。
- 把來源 IP 親和性當成共用工作階段狀態的替代方案。NAT、Proxy 或電信業者網路可能讓許多使用者集中在同一個位址後方。
- 設定跨區域前端，卻未在其後方部署區域 Load Balancer 與健康的區域容量。
- 在輸入 NAT 規則中重用生產前端連接埠。部署前請檢查通訊協定與連接埠是否唯一。
:::

:::exam-lens 考試重點
- 將第 4 層 TCP 或 UDP 分配需求，對應到合適的 Load Balancer 範圍。
- 區分 public 與 internal 前端，以及區域與跨區域設計。
- 說明後端集區、規則、前端與健康探查的用途。
- 區分負載平衡、輸入 NAT 與輸出 SNAT 需求。
- 辨識需要 Application Gateway 等 HTTP 感知路由的情況。
:::

## 摘要

- Load Balancer 在第 4 層分配 TCP 與 UDP 流量。
- 前端、後端集區、探查與規則必須使用一致的連接埠與通訊協定。
- Public、internal、區域與跨區域選項分別滿足不同的可連線範圍與復原能力需求。
- 探查會決定後端是否符合資格；探查應衡量實際就緒狀態，避免過度依賴相依服務。
- 輸入 NAT 會將連接埠映射到單一執行個體；輸出 SNAT 則需要獨立設計。
- Standard 是新 Load Balancer 部署目前應採用的選擇。
