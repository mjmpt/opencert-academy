---
id: az700-l-core-1b
exam: az-700
exam_version: Skills measured as of July 27, 2026
objective_ids:
- az700-core-1
lang: zh-hant
title: 規劃委派子網路與公用 IP 資源
summary: 讓子網路邊界符合 Azure 服務需求，區分共用與專用服務子網路，並規劃公用 IP 前綴與自訂位址前綴。
origin: ai-draft
sources:
- url: https://learn.microsoft.com/en-us/azure/virtual-network/subnet-delegation-overview
  title: Subnet delegation overview (Microsoft Learn)
  checked: 2026-12-12
  expect:
  - enables you to designate a specific subnet
- url: https://learn.microsoft.com/en-us/azure/virtual-network/ip-services/public-ip-address-prefix
  title: Public IP address prefixes (Microsoft Learn)
  checked: 2026-12-12
  expect:
  - is a reserved range of public IP addresses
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
某醫療照護供應商正在為新的 Azure 區域制定標準化子網路規劃。其平台團隊想將委派的應用程式服務、Private Endpoints、Azure Firewall 和 Application Gateway 放進同一個大型子網路，以簡化位址管理。安全架構師否決了這項提案，因為各服務的管理權責和原則需求不同，並要求提出修訂方案，同時支援穩定的輸出允許清單。
:::

## 你需要了解的事項

### IP 位址規劃的考試指南範圍

2026 年 7 月 27 日版 AZ-700 考試指南涵蓋網路區隔與位址空間、建立 VNet、閘道、Private Endpoints、服務端點、防火牆、Application Gateway、與 VNet 整合的平台服務及 Azure Bastion 的子網路規劃。指南也列出子網路委派、共用或專用子網路、公用 IP 前綴、自訂 IP 位址前綴、公用 IP 建立，以及將公用 IP 關聯至資源。這些決策彼此相關，但各有不同限制。不能只因 CIDR 範圍夠大，就把一個子網路當成另一種子網路使用。

建立位址規劃，記錄每個子網路的用途、負責團隊、前綴、網路安全性群組、路由表、委派設定，以及是否共用或專用。簡短的設計紀錄可避免後續團隊使用受控服務所需的位址，也能在服務規模改變時方便審查。

### 委派子網路

子網路委派會授予指定的 Azure 服務權限，讓該服務在子網路中建立專屬資源。這是子網路與服務委派命名空間之間的明確關聯。委派可讓平台服務套用所需的網路設定，也可能限制可放入其中的其他資源。實際支援的服務作業與限制取決於該服務。選擇前綴或新增其他資源之前，請查閱服務目前的網路文件。

委派與服務端點不同。服務端點會透過 Azure 骨幹網路，將子網路的身分延伸至受支援的 Azure 服務，並允許使用網路規則將該服務限制為指定的 VNet。委派則為部署至 VNet 的服務保留子網路關係。Private Endpoint 會在你的 VNet 中為特定服務執行個體建立私人 NIC。這些機制解決的是不同的網路放置與存取問題。

有些整合式服務需要專用的委派子網路。其他服務則支援共用子網路，或對共用設定特定條件。不要因為一般而言一個子網路可以放置多個資源，就推定該子網路可以共用。請閱讀服務專屬需求，並確認網路原則、路由表、NSG 或委派設定是否與預計共用該子網路的服務相容。

### 專用子網路邊界

專用子網路可將服務規則或變更權責不同的資源分開。Azure Firewall 使用名稱固定的特殊子網路 AzureFirewallSubnet，而 Application Gateway 部署需要一個供其執行個體使用的子網路。Azure Bastion 使用 AzureBastionSubnet。這些服務專屬的子網路名稱與最小大小，必須查閱服務目前的文件。它們並非可套用到任何可用位址範圍的普通標籤。

閘道子網路也與工作負載子網路不同。虛擬網路閘道會部署在名為 GatewaySubnet 的子網路中。不要在其中放置無關的工作負載。保留容量以因應閘道擴展及 SKU 變更，並遵循目前對網路安全性群組和路由表的要求。Private Endpoints 各自有網路介面位址，因此子網路大小應考量端點數量與成長需求。Private Endpoint 網路原則可在子網路範圍設定，這會影響 NSG 和路由表的套用方式。

若 Azure 服務明確支援共用，且安全性模型一致，共用子網路可以減少前綴數量。專用子網路則能簡化委派、路由控制、疑難排解與變更權限區隔。專用子網路也會消耗位址空間，並可能造成過多過小的範圍。請依據文件說明的服務限制與實際原則邊界來選擇，而非一律採用同一規則。

### 公用 IP 前綴

Public IP Prefix 是 Azure 區域中保留的一段連續公用位址範圍。此前綴讓你能從已知區塊配置靜態 Standard 公用 IP 資源。從此前綴建立的資源可指派給相同區域和訂用帳戶中受支援的 Azure 資源。若刪除從此前綴配置的個別公用 IP，它會返回保留範圍，以供日後重複使用。除非刪除前綴資源，否則此前綴會持續保留。

前綴大小以 CIDR 長度表示。Microsoft 文件列出的 IPv4 大小包括 /28（16 個位址）、/29（8 個）、/30（4 個）和 /31（2 個），並提供對應的 IPv6 大小。選擇能容納已知端點數量及近期規劃成長的最小範圍。即使尚未建立個別位址，完整的前綴大小仍會計入區域公用 IP 配額。建立後無法變更前綴大小，因此數量需求改變時，可能需要新增另一個前綴並規劃轉換方案。

若多個公用端點必須來自已知範圍，例如合作夥伴必須加入允許清單的一組虛擬機器位址，前綴就很有用。它不會自動為每個資源配置公用 IP。請從此前綴建立個別公用 IP 資源，並將它們關聯至相容的資源。實作前請確認 SKU、區域、可用性區域行為、資源類型及配額。

### 自訂 IP 位址前綴

Custom IP Prefix 通常稱為自備 IP（BYOIP），可讓組織將自己擁有的公用 IPv4 或 IPv6 範圍帶入 Azure。這與 Azure 所有的 Public IP Prefix 不同。BYOIP 有驗證與佈建步驟。Microsoft 必須先驗證該位址範圍的控制權，才能從 Azure 宣告此範圍。佈建不會立即完成，因此應納入遷移計畫，安排切換時段並準備回復方案。

自訂前綴可在工作負載移至 Azure 時保留位址信譽、現有客戶允許清單，或與服務供應商無關的位址範圍。使用自訂前綴不代表所有 Azure 服務都接受該範圍中的位址。請確認部署模型和支援的資源類型。規劃來源與宣告狀態，並確保外部路由及 DNS 計畫就緒後再移動位址。

### 比較子網路與公用位址選項

| 選項 | 主要用途 | 設計檢查 |
| --- | --- | --- |
| 委派子網路 | 依據委派設定，承載受支援的 Azure 平台服務 | 服務命名空間、前綴最小值、共用與原則限制 |
| 專用服務子網路 | 隔離閘道、防火牆、Bastion 或應用程式閘道 | 必要的子網路名稱、大小、路由和 NSG 限制 |
| 共用子網路 | 在同一原則邊界內放置相容的服務 | 明確支援共用，且權責清楚 |
| Azure Public IP Prefix | 保留 Azure 所有的連續公用位址範圍 | 配額依整個範圍計算，且前綴大小不可變更 |
| Custom IP Prefix | 從 Azure 宣告組織自有的公用範圍 | 所有權驗證、佈建狀態及服務相容性 |

## 實際運作方式

平台團隊獲准在該區域的 VNet 使用 /20。團隊為閘道、防火牆、Application Gateway、Azure Bastion 和 Private Endpoints 分別保留不同的前綴。服務負責人查閱 Microsoft 服務文件，確認目前所需的大小與名稱。只有在確認服務提供者命名空間及共用規則後，受控應用程式服務才會取得委派子網路。子網路紀錄會註明哪些團隊可以變更其 NSG 和路由表。

輸出團隊有三部虛擬機器需要穩定的公用位址，以加入合作夥伴的允許清單。團隊預計之後還會增加兩部。確認區域配額，以及所選資源類型支援使用前綴中的位址後，團隊選擇 /29 Public IP Prefix，可提供八個位址。接著，團隊從此前綴建立靜態公用 IP 資源，並將它們連結至預定的 NIC。即使目前只有三個個別公用 IP，整個八個位址的前綴範圍仍會占用配額。

Azure CLI 建立前綴的範例如下：

```bash
az network public-ip prefix create \
  --resource-group rg-network-prod \
  --name pip-prefix-partner-egress \
  --location eastus \
  --length 29 \
  --sku Standard \
  --version IPv4
```

此命令會建立前綴，不會建立個別的 VM 公用 IP 資源。操作人員會檢查命令傳回的佈建狀態，接著使用已安裝 Azure CLI 版本所支援且有文件說明的 `public-ip create` 參數，從此前綴建立所需的靜態公用 IP 資源。完成安全性審查後，操作人員才會將每個位址關聯至預定的 VM NIC。前綴本身並不是輸出 NAT 設計；對於需要受控輸出 SNAT 的服務，執行個體層級的公用位址可能不是最合適的選擇。

對於 BYOIP，團隊不會將現有位址範圍直接代入 VNet 的私人位址空間。團隊會確認公用前綴的所有權，並遵循 Custom IP Prefix 的上線流程。團隊等待驗證與佈建完成後，才會從 Azure 宣告該範圍。接著，團隊才部署相容的公用 IP 資源，並安排外部 DNS 與防火牆變更。如此可避免位址已從一個供應商撤回，卻尚未能從另一個供應商連線的情況。

:::predict 區域 VNet 已核准 `/20`；三台 VM 需要穩定且列入合作夥伴允許清單的出口位址，另有兩台正在規劃。選擇公用 IP prefix 前，負責人應確認什麼？

確認 `/29` 公用 IP Prefix 提供八個位址，查證區域配額，以及所選資源類型是否支援由 prefix 衍生的位址，然後保留用途已記錄的獨立委派子網路與服務子網路。記錄哪個團隊負責子網路原則變更，並只關聯核准的輸出資源。
:::

:::warning 常見陷阱
- 將委派、服務端點與 Private Endpoints 當成同義詞。請將每項需求對應至適當的網路機制。
- 將無關資源放入保留給具名 Azure 服務的子網路。部署前請確認服務是否要求使用專用子網路。
- 假設所有服務都允許共用子網路。請確認確切的服務需求與預定的原則邊界。
- 只依今天所需的位址數量決定 Public IP Prefix 大小。前綴大小固定，且完整大小都會計入配額。
- 假設 Public IP Prefix 會建立個別公用 IP 資源。請分別建立並關聯個別位址。
- 將 BYOIP 當成可立即移動位址的方式。變更外部宣告前，請完成所有權驗證與 Azure 佈建。
:::

:::exam-lens 考試重點
- 依情境判斷服務的子網路、委派，以及專用或共用需求。
- 區分子網路委派、服務端點與 Private Endpoint。
- 判斷何時需要連續且已知的公用範圍，並依前綴大小計算配額。
- 根據公用範圍的所有權，選擇 Azure 所有的 Public IP Prefix 或 Custom IP Prefix。
- 確認建立前綴後，仍須將個別公用 IP 資源關聯至受支援的資源。
:::

## 摘要

- 2026 年 7 月的考試目標涵蓋服務專屬的子網路規劃與公用 IP 資源生命週期。
- 委派是服務專屬的子網路關係，並受服務提供者定義的限制約束。
- 專用子網路可簡化原則管理並符合服務需求；共用則須符合條件。
- Azure Public IP Prefix 會保留固定範圍，並依完整範圍大小計入配額。
- Custom IP Prefix 可在完成驗證與佈建後，將自有公用範圍帶入 Azure。
- 建立前綴、建立個別公用 IP，以及將其關聯至資源，是彼此分開的操作。
