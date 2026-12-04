---
id: saa-l-3.4
exam: saa-c03
lang: zh-hant
title: "網路架構設計：VPC 配置、IP 位址規劃、路由、對等互連與 Transit Gateway"
summary: "規劃 VPC CIDR 範圍與子網路層級，並透過對等互連、Transit Gateway 與共用服務連接多個 VPC。"
---

## 情境

一家零售商從一個 AWS 帳戶擴展到十二個帳戶，且每個團隊都使用相同的 10.0.0.0/16 範圍建立了自己的 VPC。現在共用服務團隊無法連接這些 VPC，因為重疊的位址無法進行路由。同時，內部部署網路必須能夠連線至所有 VPC，而快速建立對等互連網狀架構（peering mesh）將需要數十個連線。您受託設計一個位址規劃與拓撲，使其能擴展至五十個 VPC。

## 核心知識

### VPC 位址規劃

VPC 擁有介於 /16 與 /28 之間的 IPv4 CIDR 區塊（並可擁有次要 CIDR 區塊），外加一個選用的 IPv6 區塊。子網路取用 VPC 範圍的一部分，並位於單一可用區域（AZ）中。AWS 會在每個子網路中保留五個 IP 位址（前四個與最後一個），因此 /24 擁有 251 個可用位址。規劃規則如下：

- **切勿重疊**將要連接的 VPC 之間或與內部部署網路之間的範圍。請使用 RFC 1918 的私有範圍：10.0.0.0/8、172.16.0.0/12 與 192.168.0.0/16。
- 為成長預作規劃：配置比目前所需更大的區塊（每個 VPC 使用 /16，每個子網路使用 /20 或 /24），並在集中式 IP 位址管理計畫中為每個帳戶與區域保留範圍。**Amazon VPC IP Address Manager (IPAM)** 可跨帳戶與區域追蹤並配置 CIDR。
- 為每個層級與可用區域使用**獨立的子網路**：公有、應用程式、資料，有時還包括端點與管理子網路。請依 ENI 數量調整子網路大小，因為 VPC 中的 Lambda、EKS Pod 與介面端點等服務都會消耗位址。
- 考慮 IPv6：雙堆疊（dual-stack）VPC 可透過僅輸出網際網路閘道（egress-only internet gateway）避免對輸出 IPv6 流量使用 NAT。

### 路由

每個子網路都與一個路由表相關聯。`local` 路由是自動建立的。您可新增前往網際網路閘道、NAT 閘道、VPC 對等互連連線、傳輸閘道（transit gateway）、虛擬私有閘道、VPC 端點或網路介面的路由。**最長前綴比對（longest prefix match）**會勝出。對等互連的路由不具備遞移性：如果 A 與 B 對等互連，且 B 與 C 對等互連，A 無法透過 B 連線至 C。邊緣關聯與閘道路由表允許將檢查設備置於流量路徑中。

### VPC 對等互連

**VPC 對等互連連線（VPC peering connection）**是兩個 VPC 之間的一對一私有連結，可位於相同或不同的帳戶與區域。流量會保留在 AWS 網路內，沒有閘道或頻寬瓶頸，且同區域對等互連不收取每小時費用（跨可用區域與區域仍會產生資料傳輸費用）。限制包括：不能有重疊的 CIDR、不支援遞移路由、不能透過對等端的 VPN 或網際網路閘道進行邊緣對邊緣路由，且雙方都需要設定路由與安全群組規則。對等互連適合少量 VPC。若有 N 個 VPC，全網狀架構需要 N(N-1)/2 個連線，這將變得難以管理（50 個 VPC 將需要 1,225 個連線）。

### AWS Transit Gateway

**Transit Gateway** 是一個區域性中樞，採用中樞輻射（hub-and-spoke）模型連接 VPC、VPN 連線與 Direct Connect 閘道。每個 VPC 會建立一個**連接（attachment）**。路由透過 **Transit Gateway 路由表**控制，這可實現網路分段，例如將正式環境與開發環境隔離，或強制流量通過檢查 VPC。其特性如下：

- 若路由表允許，各連接之間支援遞移路由。
- 支援 Transit Gateway 之間的**跨區域對等互連**以及多點傳送（multicast）。
- 可透過 AWS RAM 跨帳戶共用。
- 依連接小時數與處理的 GB 數計費。
- 可擴展至數千個 VPC，每個 VPC 連接具備高頻寬（受個別連接上限限制）。

| 功能 | VPC 對等互連 | Transit Gateway |
|---|---|---|
| 拓撲 | 一對一 | 中樞輻射 |
| 遞移性 | 否 | 是，透過路由表控制 |
| 規模 | 少數 VPC | 數百或數千個 VPC |
| 成本 | 僅資料傳輸費（同區域） | 每小時連接費加上資料處理費 |
| 集中檢查 | 困難 | 自然支援 |
| 頻寬 | 無閘道上限 | 受個別連接上限限制 |

### 其他連線模式

**AWS PrivateLink** 將一個 VPC 中的服務以介面端點的形式公開給其他 VPC，而不必公開整個網路，也無須擔心 CIDR 重疊問題。它適合由多個帳戶取用的 SaaS 與共用服務。**AWS Cloud WAN** 透過原則跨區域管理全球網路。**共用 VPC**（透過 RAM 共用子網路）讓多個帳戶使用同一個 VPC，避免帳戶之間的路由需求。**Network Firewall** 與 **Gateway Load Balancer** 可將檢查功能插入集中式 VPC 中。

### 資源配置位置

將資源置於符合延遲、合規性與成本目標的位置：靠近使用者、位於符合資料駐留要求的區域、位於正確層級的子網路中，並在韌性允許的情況下，與頻繁通訊的夥伴置於相同的可用區域以減少跨可用區域傳輸。

## 實務運作方式

修復零售商的網路：

1. 採用 10.0.0.0/8 的 IPAM 集區，為每個 VPC 配置 /16。規劃：正式環境 10.16.0.0/12、開發環境 10.32.0.0/12、內部部署 10.0.0.0/16。
2. 重新編址重疊的 VPC（需要重建，因為主要 CIDR 無法變更）。次要 CIDR 僅用於擴充成長。
3. 在主要區域建立 Transit Gateway，並透過 RAM 與組織共用。
4. 連接每個 VPC 以及 Site-to-Site VPN 或 Direct Connect 閘道。建立兩個路由表：`prod` 與 `dev`。關聯連接並傳播路由，使正式環境能連線至共用服務與內部部署，但無法連線至開發環境。
5. 在每個 VPC 中，於每個私有子網路路由表中新增前往 Transit Gateway 的 10.0.0.0/8 路由。

```bash
aws ec2 create-transit-gateway --description "org-hub" --options AmazonSideAsn=64512,DefaultRouteTableAssociation=disable,DefaultRouteTablePropagation=disable
aws ec2 create-transit-gateway-vpc-attachment --transit-gateway-id tgw-0abc --vpc-id vpc-0111 --subnet-ids subnet-0a subnet-0b
aws ec2 create-route --route-table-id rtb-0app1 --destination-cidr-block 10.0.0.0/8 --transit-gateway-id tgw-0abc
```

子網路計算：/24 提供 256 個位址，減去 5 個保留位址，因此有 251 個可用。/20 提供 4,096 個位址，因此有 4,091 個可用。

## 常見誤區

- **重疊的 CIDR。** 它們會阻礙對等互連、VPN 與 Transit Gateway 連線。請集中規劃。
- **預期對等互連具有遞移性。** 請改用 Transit Gateway 或直接建立對等互連。
- **忘記在雙方設定路由。** 若沒有路由與安全群組規則，單靠對等互連或連接無法發揮作用。
- **子網路空間過小。** Pod、端點與 Lambda ENI 都會消耗位址。
- **所有流量共用單一扁平路由表。** 請使用獨立的 Transit Gateway 路由表來強制分段隔離。
- **忽略 Transit Gateway 的資料處理費用。** 大量的東西向流量透過對等互連可能會更省錢。

## 考試重點

- 建立避免重疊並預留成長空間的 CIDR 規劃。
- 少數 VPC 選擇 VPC 對等互連；多數 VPC、混合雲與分段網路選擇 Transit Gateway。
- 使用 PrivateLink 共用服務，而不必建立完整網路連線。
- 依據延遲與合規性決定子網路層級與資源配置位置。
- 設計能隨著 VPC 數量增加而擴展的路由架構。

## 總結

- 集中規劃不重疊的 CIDR。AWS 會在每個子網路保留五個位址。
- 路由表決定流量路徑。最長前綴會勝出。
- 對等互連簡單、一對一且不具遞移性。
- Transit Gateway 是可擴展、具遞移性的中樞，並支援路由表分段。
- PrivateLink 僅公開服務，而非整個網路。
- 共用 VPC 與 Cloud WAN 可簡化多帳戶與全球網路管理。
