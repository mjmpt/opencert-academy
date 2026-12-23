---
id: saa-l-3.4b
exam: saa-c03
lang: zh-hant
title: "邊緣與混合式網路：CloudFront、Global Accelerator、負載平衡器選擇、VPN 與 Direct Connect"
summary: "選擇邊緣服務、負載平衡器與混合式連線方案，以降低延遲並擴展網路存取。"
---

## 情境

一家多人遊戲工作室將伺服器託管於法蘭克福與維吉尼亞。亞洲玩家在公網際網路上會遇到 250 毫秒的延遲與偶發的封包遺失。工作室的行銷網站混合了靜態與動態內容，並從單一區域提供服務。此外，工作室的辦公室還需要一條穩定、快速且私密的連線至其 AWS VPC，以便每天傳輸數 TB 的建置成品。您必須挑選合適的邊緣服務、負載平衡器與混合式連線選項。

## 核心知識

### Amazon CloudFront

CloudFront 是擁有數百個邊緣節點的內容傳遞網路。它會快取 HTTP 與 HTTPS 內容，並透過在鄰近處終止檢視者連線以及使用 AWS 網路前往來源端，來加速動態請求。請將它用於網站、API、影片串流、軟體下載與 S3 靜態內容。功能包括：快取原則與來源請求原則、TTL、失效（invalidations）、簽章 URL 與 Cookie、欄位層級加密、用於容錯移轉的來源群組、WebSocket 支援、Lambda@Edge 與 CloudFront Functions、WAF 與 Shield 整合，以及用於 S3 的來源存取控制（OAC）。這是降低 HTTP 延遲與減輕來源端負載的理想方案。

### AWS Global Accelerator

Global Accelerator 提供兩個靜態 **Anycast** IP 位址作為您應用程式的前端。流量會在最近的邊緣節點進入 AWS 全球網路，並經由骨幹網路傳輸至健康的端點：位於一個或多個區域中的 ALB、NLB、EC2 執行個體或彈性 IP。它支援 TCP 與 UDP，因此適合遊戲、VoIP 與 IoT。健康檢查與**流量撥號（traffic dials）**可在數秒內於區域之間轉移流量，不會有 DNS 快取延遲。它能改善非 HTTP 流量以及需要靜態 IP 的 HTTP 流量的效能與快速容錯移轉。

| 需求 | CloudFront | Global Accelerator |
|---|---|---|
| 快取靜態與動態 HTTP 內容 | 是 | 無快取 |
| 通訊協定 | HTTP、HTTPS、WebSocket | TCP、UDP |
| 靜態 Anycast IP | 否（DNS 名稱） | 是，兩個 |
| 無 DNS TTL 限制的快速區域容錯移轉 | 來源群組 | 是，內建支援 |
| 典型用途 | 網站、媒體、API | 遊戲、VoIP、非 HTTP、靜態 IP 允許清單 |

### 選擇負載平衡器

對於行銷網站的後端，採用路徑型路由的 ALB 是正確選擇。對於需要靜態 IP 的遊戲伺服器 UDP 與 TCP 流量，請使用 NLB，並可選擇置於 Global Accelerator 之後。Gateway Load Balancer 適合檢查設備。面向網際網路的負載平衡器請置於公有子網路，內部使用的則置於私有子網路。請啟用多個可用區域、在適當情況下啟用跨區域負載平衡，並使用 ACM 憑證進行 TLS 卸載。使用加權目標群組進行藍綠部署與金絲雀發布。

### Site-to-Site VPN

AWS Site-to-Site VPN 會透過網際網路在您的網路與虛擬私有閘道或 Transit Gateway 之間建立 IPsec 通道。每個連線在不同可用區域中都有兩個通道以實現備援。它設定快速且成本低廉。每個通道的輸送量受限（標準通道最高約 1.25 Gbps），且連線品質取決於網際網路。搭配 Transit Gateway 時，**等價多路徑（ECMP）**可彙總多個通道以獲得更高頻寬。路由使用 BGP（動態）或靜態路由。**加速 VPN（Accelerated VPN）**會透過 Global Accelerator 邊緣節點傳送通道流量以獲得更佳效能。**AWS Client VPN** 則是面向個別使用者的受管 VPN。 連接到 Transit Gateway 或 AWS Cloud WAN 的受支援 Large Bandwidth Tunnel 最高可達 5 Gbps。請測量連線實際輸送量。

### AWS Direct Connect

Direct Connect 提供從您的站點（或合作夥伴據點）到 AWS 的專用私有網路連線，具備穩定的延遲與頻寬：專用連線提供 1、10 或 100 Gbps（及部分地區提供的更高速率），以及合作夥伴提供的較低速率託管連線。它使用虛擬介面：

- **Private VIF**：透過虛擬私有閘道或 Direct Connect 閘道連線至 VPC。
- **Transit VIF**：透過 Direct Connect 閘道連線至 Transit Gateway。
- **Public VIF**：連線至具有公有 IP 的 AWS 公有服務（例如 S3）。

**Direct Connect 閘道**可跨多個區域連接 VPC。Direct Connect **預設未加密**。若需加密，請在其上執行 VPN，或在支援的專用連線上使用 MACsec。為確保韌性，AWS 建議在不同地點建立備援連線，並使用 VPN 作為備份。新建連線的前置時間可能需要數週。

| 選項 | 設定時間 | 頻寬 | 穩定性 | 加密 |
|---|---|---|---|---|
| Site-to-Site VPN | 數分鐘至數小時 | 標準通道最高 1.25 Gbps，受支援的 Large Bandwidth Tunnel 最高 5 Gbps | 變動（網際網路） | IPsec |
| Direct Connect | 數週 | 每個連線 1 至 100 Gbps | 穩定 | 選用（MACsec 或 VPN） |
| 透過 Direct Connect 的 VPN | 數週 | 受個別通道上限限制 | 穩定 | IPsec |

### AWS PrivateLink 與端點

PrivateLink 透過介面端點從 VPC 提供對 AWS 服務、您自己的服務與 SaaS 的私有存取，流量不會經過網際網路，且除了端點之外無須變更路由表。在提供者 VPC 中搭配 NLB（或 GWLB）作為服務前端。

## 實務運作方式

針對遊戲工作室的設計：

1. 建立一個具有兩個接聽程式（UDP 7777 與 TCP 443）的 Global Accelerator，在法蘭克福與維吉尼亞設定指向 NLB 的端點群組，並將兩者的流量撥號皆設為 100%。玩家使用這兩個靜態 IP。
2. 將 CloudFront 置於行銷網站前端，搭配用於靜態資產的 S3 來源與用於動態頁面的 ALB 來源。新增 WAF Web ACL。
3. 針對辦公室，在鄰近據點訂購一條 10 Gbps 的 Direct Connect 專用連線，並建立 Transit VIF 連接至與 Transit Gateway 關聯的 Direct Connect 閘道。
4. 建立一條連線至相同 Transit Gateway 的 Site-to-Site VPN 作為搭配 BGP 的備份路徑，並在 Direct Connect 路徑上設定較高的本機偏好設定（local preference）。
5. 在 CloudWatch 中監控 `ConnectionState` 與通道狀態。

```bash
aws globalaccelerator create-accelerator --name game-accel --ip-address-type IPV4 --enabled
aws ec2 create-vpn-connection --type ipsec.1 --customer-gateway-id cgw-0abc --transit-gateway-id tgw-0abc
```

估算傳輸量：每天 5 TB 等於 40 x 10^12 位元，除以 86,400 秒，約為持續 460 Mbps。單一條 1 Gbps Direct Connect 連結在平均值上雖已足夠，但幾乎沒有餘裕，因此請使用 10 Gbps。

## 常見誤區

- **對 UDP 遊戲流量使用 CloudFront。** 它僅處理 HTTP 與 HTTPS。請使用 Global Accelerator 與 NLB。
- **假設 Direct Connect 已加密。** 如有需要，請加上 MACsec 或 VPN。
- **單一 Direct Connect 連結。** 請在不同地點建立備援，並搭配 VPN 備份。
- **依賴 DNS 容錯移轉進行快速切換。** 解析器會進行快取。Global Accelerator 可直接切換而無須等待。
- **對數 Gbps 的穩定輸送量使用 VPN。** 請使用 Direct Connect，或最多透過 ECMP 跨多個通道彙總。
- **忘記設定 BGP 路由偏好。** 兩條路徑會通告相同的前綴，因此流量可能會走錯路徑。

## 考試重點

- 依據通訊協定、快取與靜態 IP 需求選擇 CloudFront 或 Global Accelerator。
- 針對第 7 層路由、第 4 層與靜態 IP 選擇合適的負載平衡器。
- 依據速度、成本、設定時間與加密需求，選擇 VPN、Direct Connect 或兩者併用。
- 使用 PrivateLink 進行私有服務存取。
- 設計能隨著使用者與頻寬成長而擴展的架構。

## 總結

- CloudFront 從邊緣節點快取並加速 HTTP 內容。
- Global Accelerator 為 TCP 與 UDP 提供靜態 Anycast IP 與快速容錯移轉。
- ALB 用於第 7 層，NLB 用於第 4 層與靜態 IP，GWLB 用於檢查設備。
- Site-to-Site VPN 快速且已加密。Direct Connect 私密且穩定，但預設未加密。
- 將 Direct Connect 與 VPN 結合使用以作為備份或加密。
- PrivateLink 可私密公開服務，而不必建立整個網路的連線。
