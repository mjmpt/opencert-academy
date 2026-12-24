---
id: clf-l-3.2
exam: clf-c02
exam_version: "exam guide revision 1.3 (2026-10-29), latest on the revisions page"
objective_ids: [clf-3.2]
lang: zh-hant
title: "AWS 全球基礎設施：Regions、Availability Zones 與邊緣據點"
summary: "了解 AWS 如何於全球布局、如何挑選 Region、Availability Zones 如何提供高可用性，以及邊緣據點、Local Zones、Wavelength 與 Outposts 的適用時機。"
origin: ai-draft
sources:
  - url: https://docs.aws.amazon.com/AWSEC2/latest/UserGuide/using-regions-availability-zones.html
    title: "Regions and Zones (Amazon EC2 User Guide)"
    checked: 2026-11-24
    expect: ["Availability Zones", "Local Zones", "Wavelength"]
  - url: https://docs.aws.amazon.com/global-infrastructure/latest/regions/aws-regions.html
    title: "AWS Regions (AWS documentation)"
    checked: 2026-11-24
    expect: ["Region"]
  - url: https://docs.aws.amazon.com/AmazonCloudFront/latest/DeveloperGuide/Introduction.html
    title: "What is Amazon CloudFront? (AWS documentation)"
    checked: 2026-11-24
    expect: ["edge locations"]
  - url: https://docs.aws.amazon.com/global-infrastructure/latest/regions/az-ids.html
    title: "AZ IDs (AWS Regions and Availability Zones documentation)"
    checked: 2026-12-24
    expect: ["accounts created before November 2025", "All other Regions use a uniform mapping", "use1-az1"]
  - url: https://docs.aws.amazon.com/local-zones/latest/ug/how-local-zones-work.html
    title: "How AWS Local Zones work (AWS documentation)"
    checked: 2026-12-24
    expect: ["extension of an AWS Region in geographic proximity to your users", "Local Zones"]
  - url: https://docs.aws.amazon.com/outposts/latest/userguide/what-is-outposts.html
    title: "What is AWS Outposts? (AWS documentation)"
    checked: 2026-12-24
    expect: ["on premises", "Availability Zone"]
  - url: https://docs.aws.amazon.com/aws-certification/latest/cloud-practitioner-02/clf-02-revisions.html
    title: "CLF-C02 exam guide revisions (AWS certification documentation)"
    checked: 2026-12-24
    expect: ["1.3", "October 29, 2026"]
review:
  expert: { by: "", date: "" }
  second: { by: "", date: "" }
status: draft
---
:::brief 德國網路銀行的基礎設施決策
一家德國數位銀行正在 AWS 上部署客戶入口網站，並須滿足三項嚴格要求：客戶紀錄必須留在歐盟境內、入口網站必須在單一資料中心發生火災時無須人工介入即能存活，且巴西客戶不應再花數秒鐘等待靜態圖片與公開手冊載入。選擇正確的 **Region**、**Multi-AZ** 架構與 **Edge Location** 內容傳遞，即可在不違反歐盟資料落地規範的前提下同時達成這三個目標。
:::

## 依優先順序選擇 AWS Region

**AWS Region**（例如歐洲法蘭克福 `eu-central-1`）是一組在地理位置上相互隔離的資料中心叢集。Region 對多數資源而言是一道地理邊界，但切勿假設每一項 AWS 服務或控制平面都具備完全相同的資料落地行為，請務必確認設計中處理資料的各項服務、功能與複寫設定。請依以下四個確切步驟評估候選 Region：

1. **合規與資料落地（第一道篩選）**：法律或監管要求（例如歐盟資料落地）會立即排除不符合資格的 Region。
2. **距離／延遲**：在合規的 Region 中，選擇最接近大多數使用者的區域。
3. **服務與功能可用性**：確認所有需要的 AWS 服務與 EC2 執行個體系列均已在該 Region 上線。
4. **定價**：在合規、延遲與服務皆符合條件後，再比較各區域的單位費率。

## Availability Zones 與 Edge Locations、Local Zones、Wavelength 及 Outposts 的比較

| 基礎設施層級 | 實體本質 | 主要用途 | 銀行／企業使用案例 |
|---|---|---|---|
| **Availability Zone (AZ)** | Region 內的一座或多座獨立資料中心，擁有獨立電力、冷卻與低延遲私有網路 | 在單一 Region 內跨**兩個以上 AZ** 部署以達成**高可用性** | 在 `eu-central-1a/1b/1c` 執行 EC2 Auto Scaling + RDS Multi-AZ，以承受資料中心火災 |
| **Edge Location** | 分布於全球眾多城市的快取與邊緣站點，數量遠多於 Region | 驅動 **Amazon CloudFront** (CDN)、**Route 53** 與 **AWS Global Accelerator** | 在巴西使用者附近快取公開圖片與指令碼，而未快取的歐盟帳戶資料仍留在法蘭克福 |
| **AWS Local Zones** | 直接部署在大型都會區內的 AWS 運算與儲存資源 | 為都會區媒體、遊戲或即時工作負載提供個位數毫秒級延遲 | 特定都會城市的低延遲交易或圖形算繪 |
| **AWS Wavelength** | 內嵌於**電信商 5G 網路**內的 AWS 基礎設施 | 為行動裝置與 5G 連網設備提供超低延遲 | 即時 5G 連網車輛或行動擴增實境 |
| **AWS Outposts** | 安裝於**您自有地端資料中心內**的 AWS 受管硬體機櫃與伺服器 | 使用原生 AWS API 與服務在地端執行資料處理與資料落地 | 必須實體留存在地端的工廠產線或醫院系統 |

AZ 名稱與 AZ ID 有不同的用途。在部分舊版 Region 與帳戶情境中，邏輯名稱（例如 `us-east-1a`）在不同帳戶中可能對應到不同的實體區域；而 AZ ID（例如 `use1-az1`）則在所有帳戶中都指向同一個實體區域。目前的對應規則取決於 Region 與帳戶建立日期，說明如下：

```bash
aws ec2 describe-availability-zones \
  --region eu-central-1 \
  --query "AvailabilityZones[].[ZoneName,ZoneId]" \
  --output table
```

## 比較 Single-AZ、Multi-AZ 與 Multi-Region 韌性

| 架構模式 | 可承受的故障 | 典型適用場景 |
|---|---|---|
| **Single-AZ** | 僅單一處理程序重啟 | 低成本的開發／測試環境 |
| **Multi-AZ** | 整個資料中心或 AZ 火災／斷電 | **正式環境預設標準**（Auto Scaling + RDS Multi-AZ） |
| **Multi-Region** | 罕見的整個 Region 災害；同時降低全球使用者延遲 | 願意負擔跨 Region 複寫與容錯移轉成本的關鍵全球應用程式 |

:::predict 檢查前先預測：某家醫院必須將敏感病患遙測資料實體保存在自家建築物內，同時仍想使用標準 AWS API 佈建 EC2 與 EBS。另外，一家電信新創公司需要在行動電信業者的 5G 網路內獲得超低延遲。哪兩種 AWS 基礎設施延伸方案最適合？
**1. AWS Outposts**（直接安裝在醫院自有資料中心內的 AWS 受管硬體）。**2. AWS Wavelength**（內嵌於電信業者 5G 網路中的 AWS 運算與儲存資源）。
:::

:::warning 全球基礎設施考試陷阱
- **檢查合規之前就先依最低價格挑選 Region**：**合規與資料落地**永遠排第一。
- **將 Availability Zones 與 Edge Locations 混淆**：工作負載執行在 Region 內的 **AZ** 中；**Edge Locations** 則用於快取與加速流量（CloudFront、Route 53、Global Accelerator）。
- **混淆 Local Zones、Wavelength 與 Outposts**：**Local Zones** = 大型都會區；**Wavelength** = 5G 電信網路邊緣；**Outposts** = 安裝於您自有資料中心內的機櫃。
:::

:::exam-lens CLF-C02 Domain 3 (clf-3.2) 檢查重點
- 熟記四項 **Region 選擇因素**的排序：**合規／資料落地 -> 延遲 -> 服務可用性 -> 定價**。
- 了解 **Multi-AZ**（兩個以上擁有獨立電力與網路的 Availability Zones）是單一 Region 內高可用性的標準設計。
- 清楚配對邊緣／混合基礎設施：**CloudFront Edge Locations**（CDN 快取）、**Local Zones**（都會區個位數毫秒）、**Wavelength**（5G 電信網路）、**Outposts**（自有資料中心內的 AWS 機櫃）。
:::

## 將位置需求轉化為具體證據

對銀行入口網站而言，決策始於客戶資料的落地要求。請先僅從法務負責人核准的 Region 中建立簡短的候選清單，接著逐一檢查所需的 EC2 系列、資料庫選項、安全服務與支援功能是否均已在該 Region 提供。只有在符合資格的 Region 之間，才進行實際客群的延遲比較。價格只是最後的權衡因素，絕不能用來繞過資料落地規定。Region 在地理上離得近，並不保證該服務功能或所需執行個體容量一定可用。

在架構工單中請記錄確切的 Region 代碼（例如 `eu-central-1`），而非只寫城市通稱。務必確認備份、日誌、支援匯出檔與跨 Region 複本會儲存在何處。把主資料庫放在法蘭克福、卻把備份複寫到其他 Region 的設計，可能違反原本的合規限制。服務文件與實際設定的目的地都同樣重要。Region 決策紀錄應包含資料擁有者、允許的目的地、必要服務、延遲數據與費用預估。

## 當帳戶必須共用實體位置時使用 AZ ID

Availability Zone 名稱對應存在一項重要的 Region 與帳戶年齡例外。在舊版採獨立對應的 Region 中，於 2025 年 11 月前建立的帳戶，其邏輯名稱（例如 `us-east-1a`）所對應的實體區域可能與其他帳戶不同。但在這些相同的 Region 中，2025 年 11 月起建立的新帳戶會採用統一的名稱對應。至於其他所有 Region，則一律採用統一對應。因此，銀行情境中的 `eu-central-1a` 範例並不代表該 Region 使用舊版逐帳戶對應機制。

在進行跨帳戶部署且必須確認位於同一實體區域時，請優先使用 AZ ID。例如 `use1-az1` 在所有使用 `us-east-1` 的帳戶中都指向同一座實體區域，即使舊版帳戶的字母名稱不同亦然。官方清單列出了採獨立對應的 Region，包括美國東部（維吉尼亞北部）、美國西部（加利福尼亞北部與奧勒岡）、歐洲（愛爾蘭）、東京、新加坡、雪梨、聖保羅與 AWS GovCloud（美國西部）。解讀字母名稱前，請先確認 Region 與帳戶建立日期。本課中的 CLI 查詢會同時回傳帳戶可見的 ZoneName 與穩定的 ZoneId，讓審查者得以明確記錄對應關係而非憑空推測。

擁有兩個 AZ 只為工作負載提供了設計機會，並不會自動帶來高可用性。應用程式必須在每個區域執行獨立容量，資料層必須支援預期的故障行為，健康檢查也必須能將無法使用的目標移出流量範圍。即使某個 Region 有三個區域，位於單一子網路中的單一 EC2 執行個體依然是 Single-AZ 相依點。Multi-AZ 資料庫與 EC2 Auto Scaling 群組解決的是設計中不同層面的問題，且兩者都需要經過實測的復原路徑。

## 選擇符合實際延遲邊界的邊緣延伸方案

巴西的支援工單反映公開圖片載入緩慢，但帳戶資料必須留在歐盟境內。CloudFront Edge Locations 可以在靠近檢視者的位置快取公開的靜態物件，同時讓原始伺服器留在經核准的 Region。切勿為了加快圖片傳遞速度，就將敏感紀錄複製到邊緣快取。如果遊戲算繪器需要在特定城市附近提供運算資源，請評估 Local Zone 並驗證其服務清單與網路路徑。如果行動應用程式需要從 5G 裝置獲得極低延遲且讓流量留在電信網路內，Wavelength 可能非常合適。如果醫院因本地處理或資料落地需求而要求 AWS 受管硬體實體位於自家設施內，Outposts 便是對應的延伸方案。每一種選項在服務支援、連線方式、可用性與成本上都有所不同。

## 驗證網路路徑，而不只看選定的位置

對於混合雲倉庫而言，Site-to-Site VPN 往往是較快的初始路徑，因為它透過既有網際網路連線建立 IPsec 通道。如果需求是可預期的私有頻寬，Direct Connect 則需要佈建專線與交接位置。只要拓撲與路由經過設計並實測容錯移轉，既有 VPN 就能保留作為備援。不過，VPN 無法在承載它的唯一 ISP 線路中斷時存活。請完整記錄雙向路由、閘道器與客戶設備，以及必須可達的應用程式連接埠。對於遠端個人員工而言，Client VPN 屬於使用者存取模式，不能用來取代整座倉庫網路的互連。

唯有當證據符合需求時，Region 或區域決策才能視為通過：核准的資料落地邊界、服務可用性、延遲量測、AZ 配置與復原測試缺一不可。若規劃的 Region 缺少必要服務，請回到核准候選清單重新評估，而非悄悄將敏感資料搬移到他處。如果單一區域發生故障，請量測應用程式是否仍可連線以及資料層是否繼續接受寫入。如果站點連線中斷，請確認備援路徑是否確實承載了應用程式流量。架構紀錄應清楚載明每項測試的負責人，以及會阻擋上線的判定標準。
