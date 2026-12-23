---
id: saa-l-3.4b
exam: saa-c03
exam_version: "exam guide revision 1.1 (2026-10-29)"
objective_ids: [saa-3.4]
lang: zh-hant
title: "邊緣與混合式網路：CloudFront、Global Accelerator、負載平衡器、VPN 與 Direct Connect"
summary: "分別選擇邊緣與混合式網路路徑，並驗證流量、就緒狀態與各路徑的容錯移轉。"
origin: ai-draft
sources:
  - url: https://docs.aws.amazon.com/AmazonCloudFront/latest/DeveloperGuide/Introduction.html
    title: "What is Amazon CloudFront?"
    checked: 2026-12-23
    expect: ["edge location", "origin"]
  - url: https://docs.aws.amazon.com/global-accelerator/latest/dg/what-is-global-accelerator.html
    title: "What is AWS Global Accelerator?"
    checked: 2026-12-23
    expect: ["static ip", "anycast"]
  - url: https://docs.aws.amazon.com/global-accelerator/latest/dg/about-endpoint-groups-traffic-dial.html
    title: "Use traffic dials to adjust traffic flow to Regions"
    checked: 2026-12-23
    expect: ["traffic dial", "new connections"]
  - url: https://docs.aws.amazon.com/vpn/latest/s2svpn/VPNTunnels.html
    title: "Tunnel options for AWS Site-to-Site VPN"
    checked: 2026-12-23
    expect: ["1.25 gbps", "5 gbps", "transit gateway"]
  - url: https://docs.aws.amazon.com/directconnect/latest/UserGuide/resiliency_toolkit.html
    title: "AWS Direct Connect Resiliency Toolkit"
    checked: 2026-12-23
    expect: ["maximum resiliency", "failover test"]
  - url: https://docs.aws.amazon.com/directconnect/latest/UserGuide/monitoring-cloudwatch.html
    title: "Monitor AWS Direct Connect with CloudWatch"
    checked: 2026-12-23
    expect: ["connectionstate", "connectionbpsingress"]
  - url: https://docs.aws.amazon.com/cli/latest/reference/directconnect/describe-connections.html
    title: "AWS CLI reference: directconnect describe-connections"
    checked: 2026-12-23
    expect: ["connectionstate", "bandwidth"]
  - url: https://docs.aws.amazon.com/vpc/latest/privatelink/concepts.html
    title: "AWS PrivateLink concepts"
    checked: 2026-12-23
    expect: ["endpoint network interfaces", "endpoint policies"]
review:
  expert: { by: "", date: "" }
  second: { by: "", date: "" }
status: draft
---

:::brief 三種流量路徑有三種不同的期限
一家零件供應商在全球發布網頁型錄，提供經銷商使用的 TCP 整合服務，並每天將五個十進位 TB 的倉儲記錄傳送到 AWS。客戶需要快速下載圖片。經銷商會將固定入口位址加入允許清單，並希望在某個 Region 故障時重新連線。倉儲團隊要求即使發生連線事故，資料仍須在早晨處理時段前送達。
:::

## 根據通訊協定與入口選擇邊緣服務

| 需求 | 選項 | 驗證內容 |
|---|---|---|
| 將可重複使用的 HTTP 物件送到靠近檢視者的位置 | Amazon CloudFront | Cache 行為、origin 請求與客戶端回應時間 |
| 為支援的應用程式提供固定的全球 IP 位址 | AWS Global Accelerator | 入口位址、endpoint 就緒狀態，以及容錯移轉後的新連線成功情形 |
| 在單一 Region 內依主機名稱或路徑轉送 HTTP 請求 | Application Load Balancer | 每個路徑的 listener 規則與 target 健康狀態 |
| 將 TCP 流量送到 Regional target，並滿足固定位址需求 | Network Load Balancer | Listener 通訊協定、位址與實際客戶端連線 |
| 將一項私有服務提供給另一個 VPC | 合適的 AWS PrivateLink endpoint | DNS 解析、適用時的 endpoint policy，以及允許的服務請求 |

CloudFront 會在靠近檢視者的位置快取符合條件的 HTTP 回應。URL 中帶有版本的產品圖片可以使用較長的快取期限。已登入使用者的訂單狀態回應則需要合適的行為與授權。請分別量測 cache hit 與 origin 負載；單一快取物件延遲低，不代表未快取請求的表現也相同。如果應用程式需要將 HTTP 流量路由到多個 target group，可在 edge 後方使用 ALB。

Global Accelerator 標準加速器提供靜態 anycast 入口位址。AWS 網路會依據 endpoint 健康狀態、客戶端位置與加速器設定，將相關流量導向 Regional endpoint。這可以符合經銷商對 TCP 固定全球位址的需求，但不會快取 HTTP 回應。請從具代表性的經銷商網路測試靜態位址與新的客戶端連線。若 endpoint 無法使用，長時間存在的 TCP 連線仍可能需要重新建立。量測時間時應納入客戶端重新連線行為。

Traffic dial 控制原本會被路由到某個 Regional endpoint group 的流量百分比，不是整個加速器收到的所有請求百分比。團隊變更設定後，該設定會套用到新連線，既有連線不會被終止並移往其他位置。在沙盒中比較新連線的去向與既有連線持續運作的位置。確認 endpoint 健康狀態與應用程式路徑一致。調整 traffic dial 無法修正不支援所需應用程式通訊協定的 endpoint。

## 以可用輸送量估算混合式連線

每天傳輸五個十進位 TB，若平均分布於 24 小時，僅 payload 平均約為 463 Mbps。若只能在六小時時段傳輸，未計入額外負載前平均約需 1.85 Gbps。第二個數字才是倉儲期限相關的最低需求。請觀察來源磁碟、通訊協定負載與重試情形。同一條連線可能還有其他應用程式在相同時段使用部分頻寬。要為中斷後的追趕傳輸預留容量，並使用實際資料集測試備援容量。

依延遲與容量需求，AWS Site-to-Site VPN 可作為備援或主要路徑。每個連線包含兩條 tunnel。請分別測試，若需求包含承受內部部署設備故障，也要確認設備或連線彼此獨立。[AWS VPN tunnel 指南](https://docs.aws.amazon.com/vpn/latest/s2svpn/VPNTunnels.html) 說明標準 tunnel 最高可達 1.25 Gbps；符合條件且連接至 Transit Gateway 或 Cloud WAN 的 Large Bandwidth Tunnel 最高可達 5 Gbps。公開的最高值與實際可用輸送率可能不同。附件拓撲、可用頻寬與路由政策會決定哪種備援設計能滿足六小時期限。

AWS Direct Connect 可依工作負載提供容量合適的專用連線。使用 [Resiliency Toolkit](https://docs.aws.amazon.com/directconnect/latest/UserGuide/resiliency_toolkit.html) 比較連線備援模型並演練容錯移轉。若兩條線路共用地點、設備或業者路徑，仍可能一起故障。檢查實體路徑、虛擬介面與路由狀態，再從倉儲客戶端測試備援路由。若以 Direct Connect 取代網際網路 VPN 作為一般資料路徑，請另外確認組織對流量保護的要求，不能只看實體容量。

## 在變更時段檢查連線中繼資料

[AWS CLI describe-connections 參考](https://docs.aws.amazon.com/cli/latest/reference/directconnect/describe-connections.html) 說明每個連線回傳的狀態、連接埠頻寬與地點。以下唯讀命令選取一個沙盒連線。請替換示意 ID，並使用該連線所屬的 Region。

```bash
aws directconnect describe-connections --region eu-west-1 \
  --connection-id dxcon-01234567 \
  --query 'connections[].{Id:connectionId,State:connectionState,PortBandwidth:bandwidth,Location:location}' \
  --output json
```

以下模擬投影顯示連線狀態與名目連接埠頻寬。地點是示意代碼。結果不會回報倉儲傳輸的可用頻寬，也不會顯示虛擬介面的狀態。

```json
[
  {"Id":"dxcon-01234567","State":"available","PortBandwidth":"10Gbps","Location":"example-dx-site"}
]
```

在核准的容錯移轉演練前比較兩條線路。就實體路徑而言，CloudWatch `ConnectionState` 指標為 1 代表連線正常，為 0 代表連線中斷。檢查虛擬介面健康狀態，以及內部部署路由器對 AWS 目的地送出與接收的 BGP 路由。接著傳送已知大小的倉儲記錄資料集，量測位元組數、耗時與完成驗證結果。在備援路徑重跑相同傳輸，或量測有代表性的樣本來估算追趕時間。記錄選用的路由，以及應用程式恢復可用的時間。

假設備援路由在兩分鐘後可用，但實際只有 700 Mbps。以此速率傳送完整的每日資料量將超過 15 小時。快速重新連線可能符合短時間的網路可用性目標，仍會錯過倉儲早晨期限。請測試先傳送關鍵記錄，再於容量允許時傳送其餘資料的備援方式。持續性計畫應分別記錄每組資料經驗證的完成時間。

## 不需要廣泛路由時使用私有服務存取

如果另一個 VPC 的工作負載只需要經銷商驗證服務，可透過適當的 PrivateLink 設定提供 interface endpoint，讓它存取服務而不開放完整的 VPC-to-VPC 連線。在所需子網路中配置 endpoint network interface，並檢查每個網路中應用程式會解析到的 DNS 名稱。確認誰能使用 endpoint，以及服務如何識別允許的呼叫端。私有 endpoint 的成功回應應能和經由 Transit Gateway attachment 等廣泛連線的回應區分。

邊緣與倉儲路徑可以各自故障。模擬 endpoint 無法使用，確認新的經銷商連線可抵達復原 Region，並將時間與合作夥伴要求比較。在混合式連線演練中，以預期流量量測備援傳輸。結案時記錄觀察到的應用程式行為，並分別量測路由、重新連線與傳輸時間。

:::exam-lens 找出每條路徑的瓶頸
CloudFront 快取 HTTP 內容。Global Accelerator 提供靜態入口點，並將新連線導向區域 endpoint。Site-to-Site VPN 與 Direct Connect 連接網路，PrivateLink 則提供對指定服務的存取。依賴備援連線滿足期限前，先驗證實際輸送量與路徑多樣性。
:::
