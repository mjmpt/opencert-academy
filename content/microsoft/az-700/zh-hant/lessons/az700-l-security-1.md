---
id: az700-l-security-1
exam: az-700
exam_version: Skills measured as of July 27, 2026
objective_ids:
- az700-security-1
lang: zh-hant
title: 套用並疑難排解 Azure 網路安全性控制項
summary: 使用 NSG 和 ASG 篩選工作負載流量，透過 IP 流量驗證診斷判斷結果，並適當選用 Bastion 和 VNet Manager 安全性功能。
origin: ai-draft
sources:
- url: https://learn.microsoft.com/en-us/azure/virtual-network/network-security-groups-overview
  title: Azure network security groups overview (Microsoft Learn)
  checked: 2026-12-13
  expect:
  - A network security group contains security rules
  - lower numbers have higher priority
  - Rules are processed in priority order
- url: https://learn.microsoft.com/en-us/azure/virtual-network/application-security-groups
  title: Application security groups (Microsoft Learn)
  checked: 2026-12-13
  expect:
  - network interfaces assigned to an application security group
  - group virtual machines and define network security policies based on those groups
- url: https://learn.microsoft.com/en-us/azure/network-watcher/diagnose-vm-network-traffic-filtering-problem
  title: Diagnose a virtual machine network traffic filtering problem (Microsoft Learn)
  checked: 2026-12-13
  expect:
  - Using the IP flow verify results, you determine the security rule
  - effective security rules for a network interface to determine
- url: https://learn.microsoft.com/en-us/azure/bastion/bastion-overview
  title: What is Azure Bastion? (Microsoft Learn)
  checked: 2026-12-13
  expect:
  - supports all VMs in the virtual network using private IP addresses
  - your virtual machines don't need a public IP address
- url: https://learn.microsoft.com/en-us/azure/network-watcher/vnet-flow-logs-manage
  title: Manage Virtual Network Flow Logs (Microsoft Learn)
  checked: 2026-12-13
  expect:
  - Create a flow log for your virtual network, subnet, or network interface
  - This flow log is saved in an Azure storage account
- url: https://learn.microsoft.com/en-us/azure/network-watcher/vnet-flow-logs-overview
  title: Virtual Network Flow Logs overview (Microsoft Learn)
  checked: 2026-12-13
  expect:
  - log information about IP traffic flowing through a virtual network
  - Virtual network flow logs are a feature of Azure Network Watcher
- url: https://learn.microsoft.com/en-us/azure/virtual-network-manager/concept-security-admins
  title: Security admin rules in Azure Virtual Network Manager (Microsoft Learn)
  checked: 2026-12-13
  expect:
  - security admin rules have a higher priority than NSGs
  - are evaluated before NSG rules
  - traffic evaluation terminates after the security admin rule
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
一家軟體公司在數個 Azure 虛擬網路中部署了三層應用程式。新的部署將 Web 和 API 虛擬機器放在不同子網路中；變更網路安全性群組後，API 健康狀態檢查失敗。安全團隊也希望管理員能連線至 Linux 和 Windows 機器，而不必對外開放公用管理連接埠。你需要找出封鎖規則、修正流量原則，並說明哪些控制項適用於本機和中央層級。
:::

## 必須了解的內容

### 網路安全性群組會篩選流量

網路安全性群組（NSG）包含輸入和輸出安全性規則。規則會比對流量屬性，例如來源、目的地、通訊協定、連接埠範圍、方向和存取動作。優先順序決定評估順序。數值較低的優先順序會先於數值較高的優先順序評估。符合規則並決定動作後，後續規則不會覆寫該動作。因此，若較狹窄的允許規則排在較廣泛的拒絕規則之後，可能永遠不會被評估。

Azure 會在 NSG 中提供預設規則。若自訂規則的優先順序較高，自訂規則可以優先於這些預設規則。請檢視有效規則集，不要只考慮資源中的自訂項目。NSG 可以與子網路和網路介面建立關聯。若兩個層級都適用，流量必須通過兩處相關的控制項。一個層級的允許規則不會取消另一層級的拒絕規則。

判讀流量時，具狀態的行為也很重要。若允許輸入連線，該連線的回應流量會視為已建立流量的一部分處理。不要推斷每個反向方向都需要相符的廣泛輸入規則。若反向的新連線是由另一端發起，請另外評估該方向的規則。

### 應用程式安全性群組讓規則依角色套用

應用程式安全性群組（ASG）可讓你在 NSG 規則中依應用程式角色參照虛擬機器網路介面。你不必在多個規則中重複列出會變動的私人 IP 位址，可以將介面加入 `asg-web` 和 `asg-api` 等群組，再在支援的規則中將這些群組設為來源或目的地。規則可以表示 Web 工作負載可透過應用程式連接埠存取 API 工作負載，同時拒絕其他輸入流量。

ASG 本身不是防火牆。它是 NSG 規則使用的群組參照。ASG 可簡化會變動或擴增的工作負載原則，但網路介面和規則仍須正確設定。請確認介面已與預定的 ASG 建立關聯，而且規則使用正確的方向和目的地連接埠。

部署時，先建立 NSG、加入核准的輸入或輸出規則，再將 NSG 與預定的子網路或網路介面建立關聯。只有在網路介面與群組中現有的介面位於相同虛擬網路時，才將介面加入 ASG。接著在 NSG 規則中參照該群組。請同時檢查規則關聯和介面成員資格。正確撰寫的規則，對於超出其適用範圍或不屬於所參照 ASG 的 VM 不會產生作用。

### 變更規則前先診斷

Network Watcher 中的 IP 流量驗證會依據虛擬機器的有效網路安全性設定，評估特定的五元組類型流量。你需要提供方向、通訊協定、本機和遠端位址，以及連接埠。結果會指出受測流量是允許還是拒絕，並識別負責的規則。這是針對指定 VM 和流量，在某一時間點進行的診斷。它無法證明應用程式健康、名稱解析成功，或有處於接聽狀態的處理序。

有效安全性規則會顯示 Azure 結合相關 NSG 關聯和預設規則後，套用至網路介面的規則。需要檢查完整規則集時，請使用這項功能。Network Watcher 的連線疑難排解可協助診斷更廣泛的連線能力。若要持續記錄流量，請使用虛擬網路流量記錄。你可以指定虛擬網路、子網路或網路介面作為目標，並選擇用於儲存記錄的儲存體帳戶。記錄前必須先註冊 Microsoft.Insights 資源提供者。流量記錄會提供網路流量事實和評估資訊，協助找出異常或遭拒的流量。請一併判讀時間、來源和目的地位址、連接埠、通訊協定、方向及判斷情境。使用記錄調查趨勢或確認觀察到的流量，不要以此取代使用 IP 流量驗證測試目前 NSG 判斷結果。

入口網站操作路徑為 Network Watcher、Logs、Flow logs、Create。選取 Virtual network 作為記錄類型，選擇目標和 Storage account，在可用時設定保留期間，檢閱後建立。NSG 流量記錄預定於 2027 年 9 月 30 日退役。Microsoft 提供遷移至虛擬網路流量記錄的文件，因此新設計在符合監視需求時應使用目前的 VNet 流量記錄功能。

### Bastion 會變更管理存取路徑

Azure Bastion 可透過虛擬機器的私人 IP 位址，使用瀏覽器或原生用戶端進行存取。管理員連線至 Bastion 服務，由該服務在虛擬網路內連線至目標 VM。這樣可避免為每部 VM 指派公用 IP，也可避免將 SSH 或 RDP 直接暴露於網際網路。VM 的 NSG 和路由仍須允許預定的 Bastion 至 VM 管理流量。Bastion 不會免除最低權限身分識別、適當授權或安全工作負載設定的必要性。

請明確區分各項角色：Bastion 是管理連線服務，不是一般應用程式負載平衡器，也不是 NSG 的替代品。它為管理員提供受控的存取路徑。使用 NSG 管理網路流量，並使用身分識別控制項決定誰可以啟動 Bastion 工作階段。

### VNet Manager 安全性管理員規則提供中央原則

Azure Virtual Network Manager 可在選取的網路群組中套用安全性管理員規則。這些規則會先於 NSG 規則評估，並支援 Allow、Always Allow 和 Deny 動作。Deny 會在 NSG 評估前停止流量。Always Allow 會允許流量並停止後續 NSG 評估。Allow 會將流量交由 NSG 評估，NSG 仍可拒絕流量。這些規則的作用是在受管理的網路範圍內執行中央原則。NSG 仍適合用來篩選工作負載專屬流量。若中央規則拒絕流量，本機 NSG 的允許規則無法讓該流量成功。

| 需求 | 主要控制項 | 評估或提供的內容 | 診斷線索 |
| --- | --- | --- | --- |
| 允許工作負載層之間的連接埠 | NSG，可選擇搭配 ASG | 流量屬性和應用程式角色群組 | IP 流量驗證會識別符合的規則 |
| 避免在層級規則中維護 VM IP 清單 | NSG 規則參照的 ASG | 網路介面在應用程式群組中的成員資格 | 檢查 ASG 成員資格和有效規則 |
| 在受管理的虛擬網路中進行中央拒絕 | VNet Manager 安全性管理員規則 | NSG 評估前的中央原則 | 檢查管理員規則的範圍和動作 |
| 安全地管理員存取 VM | Azure Bastion 加上 VM 網路控制項 | 通往 VM 私人位址的工作階段路徑 | 檢查 Bastion 設定和 VM 端規則 |
| 檢查 VM 介面上套用的規則 | 有效安全性規則 | 來自適用 NSG 的合併規則 | 比較有效規則清單與預期關聯 |

## 實際運作方式

假設 `vm-web-01` 的位址為 `10.20.1.4`，必須透過 TCP 8443 呼叫位址為 `10.20.2.5` 的 `vm-api-01`。NSG 原則應允許這項特定流量，並拒絕無關的輸入流量。編輯前，先確認 NSG 是套用在 API 子網路、API NIC，還是兩者皆有。檢查 API NIC 的有效規則，並記錄涵蓋其網路群組的任何 VNet Manager 安全性管理員規則。

在入口網站中，開啟 Network Watcher，選擇 IP flow verify，選取 API 虛擬機器及其網路介面，然後輸入輸入方向、TCP、本機 IP `10.20.2.5`、本機連接埠 `8443`、遠端 IP `10.20.1.4`，以及測試所用的用戶端來源連接埠。結果會列出允許或拒絕流量的規則。若結果指出拒絕規則，請比較該規則的優先順序和範圍，以及已核准的 Web 至 API 需求。不要只為了讓探測結果顯示成功，就新增來自 `VirtualNetwork` 或 `Internet` 的廣泛允許規則。

NSG 規則可以使用 ASG 表示層級關係。例如，API 端的輸入規則可以將來源設為 `asg-web`、目的地設為 `asg-api`，並指定 TCP 和目的地連接埠 8443。介面必須是這些群組的成員。若規則使用明確位址，請記錄如何維護位址變更。依據組織原則，對所有其他來源維持獨立的拒絕措施。

完成核准的規則變更後，使用相同的連線五元組重新執行 IP 流量驗證。接著測試實際的應用程式路徑。確認 DNS 會將 API 名稱解析至預定位址、API 處理序正在接聽 8443，而且主機防火牆和應用程式授權允許此要求。IP 流量驗證只會回答其輸入資料所對應的 Azure 網路安全性評估，不會判定服務是否健康。

若要建立管理工作階段，請在目標虛擬網路設計中部署或使用 Azure Bastion。使用者選取 VM，並透過 Bastion 使用 VM 的私人位址連線。只有在確認 Bastion 路徑和作業存取需求後，才移除不必要的公用 IP 和直接連往網際網路的管理規則。若 VNet Manager 對管理流量套用 always-deny 規則，請先檢查該中央原則，再調整 VM 的 NSG。由於中央拒絕會先行評估，本機 NSG 變更無法覆寫它。

### 有條理的疑難排解順序

1. 根據失敗的應用程式流量，確認來源和目的地位址、通訊協定、連接埠及方向。
2. 對目標 VM 執行 IP 流量驗證，並記錄顯示的規則名稱和動作。
3. 檢查有效安全性規則，以及子網路和 NIC 的 NSG 關聯。
4. 確認是否有 VNet Manager 安全性管理員規則在 NSG 規則前套用。
5. 只變更與已核准通訊需求相衝突的規則。
6. 重新測試確切的流量，然後驗證 DNS、路由、主機防火牆、接聽程式和應用程式授權。

這個順序能讓診斷對應到實際連線，也可避免為無關流量新增規則，或將網路允許判斷誤認為應用程式健康。

:::predict IP flow verify 回報 API 流量已獲 NSG 允許，但封包仍未抵達服務。VNet 屬於由中央管理安全規則的 network group。工程師修改 NSG 前應檢查什麼？
檢查適用的 VNet Manager security admin rule 範圍與動作，並比較 API 介面的有效安全規則和預期流量。中央 deny 會先於 NSG 規則評估，因此本機 allow 無法覆寫它。如果安全評估允許流量，再檢查路由、主機防火牆、接聽程式和應用程式。保留確切的流量 tuple 和結果，不要加入廣泛 NSG 規則。
:::

:::warning 常見陷阱
- **把優先順序看反。** 數值較低的 NSG 優先順序會先行評估。插入新規則前，請檢查有效規則的順序。
- **只查看一個 NSG。** 子網路和 NIC 關聯都可能影響流量。請檢查目標介面上的有效規則。
- **把 ASG 當成獨立防火牆使用。** ASG 只為規則提供應用程式群組參照。請建立或更新使用這些群組的 NSG 規則。
- **假設 IP 流量驗證會測試應用程式。** 它只會檢查指定流量的 Azure 安全性判斷。請另外驗證 DNS、路由、主機防火牆和服務健康狀態。
- **為了方便而向網際網路開放 SSH 或 RDP。** 優先使用 Bastion 或核准的私人管理路徑，並只保留必要流量。
- **試圖以 NSG 允許規則覆寫中央原則。** VNet Manager 安全性管理員規則會先於 NSG 評估。請檢查其範圍和動作。
- **以即將退役的 NSG 流量記錄設計新的遙測方案。** 請留意已公布的 2027 年 9 月 30 日退役日期，並為新設計評估 VNet 流量記錄。
:::

:::exam-lens 考試重點
- 依據方向、位址、通訊協定、連接埠和優先順序，判定哪項 NSG 規則符合流量。
- 使用 ASG 表達工作負載關係，避免將每部 VM 的位址逐一寫死。
- 解讀 IP 流量驗證和有效安全性規則時，不要將其視為應用程式健康狀態測試。
- 選用 Bastion 提供管理員存取，避免 VM 管理介面直接暴露於公用網路。
- 確認 VNet Manager 安全性管理員規則會先於 NSG 規則評估。
- 選擇監視功能時，考量 NSG 流量記錄的退役安排。
:::

## 摘要

- NSG 透過具優先順序的規則篩選輸入和輸出網路流量。
- ASG 讓 NSG 規則能依應用程式角色參照網路介面。
- IP 流量驗證會識別受測流量符合的允許或拒絕規則。
- 有效規則會顯示網路介面上套用的 NSG 原則。
- Bastion 提供連線至 VM 私人位址的管理員連線能力。
- VNet Manager 安全性管理員規則會在 NSG 前套用中央原則。
- NSG 流量記錄的已公布退役日期為 2027 年 9 月 30 日。
