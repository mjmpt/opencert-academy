---
id: az700-l-core-2
exam: az-700
exam_version: Skills measured as of July 27, 2026
objective_ids:
- az700-core-2
lang: zh-hant
title: 設定 VNet 名稱解析與 DNS 區域
summary: 為 VNet 選擇 Azure 提供的 DNS 或自訂 DNS，設定名稱解析行為，並依適當的命名空間使用公用和私人 DNS 區域。
origin: ai-draft
sources:
- url: https://learn.microsoft.com/en-us/azure/virtual-network/virtual-networks-name-resolution-for-vms-and-role-instances
  title: Azure Virtual Network name resolution (Microsoft Learn)
  checked: 2026-12-12
  expect:
  - Azure virtual networks support multiple name resolution methods
- url: https://learn.microsoft.com/en-us/azure/dns/private-dns-overview
  title: Azure Private DNS overview (Microsoft Learn)
  checked: 2026-12-12
  expect:
  - Azure Private DNS manages and resolves domain names in the virtual network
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
某零售組織將 Web 層和資料庫移至新的輪輻 VNet。Web 伺服器可以解析公用網站，但無法解析資料庫的私人名稱，而分支使用者仍依賴內部名稱的內部部署 DNS 伺服器。您需要設計一套能在 Azure 內部以及跨越混合式邊界運作的名稱解析方案。
:::

## 您需要了解的事項

### DNS 是與 IP 可達性分開的相依項目

路由成功不代表應用程式就能找到目的地。名稱解析會將 `orders-db.internal.example` 這類名稱轉換為位址。用戶端即使具有網路連線能力，也可能因為向錯誤的解析程式發出查詢、沒有區域連結，或收到錯誤端點的記錄而失敗。

Azure 虛擬機器預設使用 Azure 提供的 DNS 進行名稱解析。Azure 提供的 DNS 可以解析 VNet 內的主機名稱和公用名稱。Azure 平台解析程式使用特殊位址 168.63.129.16。該位址是平台虛擬 IP，不是可放入子網路的普通 VM 位址。Azure 提供的名稱解析適用於基本 VNet 情境，但不會自動讓 Azure 工作負載看見任意的內部部署私人區域。

VNet 可以使用 Azure 提供的 DNS，也可以使用自訂 DNS 伺服器 IP 位址。DNS 伺服器設定會套用至 VNet 中的 VM。變更 VNet DNS 設定時，現有 VM 可能需要更新 DHCP 租用或重新啟動，才會使用新的解析程式設定。新 VM 會在網路設定期間取得該設定。請將此設定變更規劃為會影響用戶端的更新，而不只是入口網站中的屬性編輯。

### 選擇 Azure 提供的 DNS 或自訂 DNS

如果工作負載只需要簡單的 VNet 主機名稱解析和公用名稱解析，且不需要查詢中央企業 DNS 平台，請使用 Azure 提供的 DNS。如果組織需要特定的條件式轉送、整合式目錄命名空間、篩選或集中式解析程式原則，請使用自訂 DNS。自訂解析程式可以是 DNS 伺服器 VM、透過連線能力可到達的內部部署伺服器，或 Azure DNS Private Resolver。

VNet 使用自訂 DNS 伺服器時，這些伺服器必須可連線，並設定為解析所有必要的命名空間。只了解企業區域的伺服器若未將未知區域轉送至適當的遞迴解析程式，可能會導致公用查詢失敗。同樣地，了解公用名稱但不了解 Azure 私人區域的解析程式，會讓應用程式無法找到私人服務位址。請記錄每個命名空間的查詢路徑。

### 公用 DNS 區域

Azure DNS 公用區域會託管發佈至公用 DNS 系統的權威記錄。在 Azure 建立公用區域本身不會將網域委派給 Azure。網域註冊商或父 DNS 區域必須將其名稱伺服器記錄指向 Azure DNS 區域所指派的名稱伺服器。完成該委派前，外部解析程式可能仍會查詢先前的權威 DNS 提供者。

公用記錄應將用戶端指向預期的公用端點。對於具有穩定公用前端的服務，A 或 AAAA 記錄可以參照位址。在支援的情況下，別名記錄集可以參照受支援的 Azure 資源，避免使用硬式編碼位址。DNS 記錄不會建立目標資源，也不會授予網路存取權。端點必須存在、接受流量，並在使用 TLS 時使用符合要求主機名稱的憑證。

### 私人 DNS 區域和 VNet 連結

Azure Private DNS 區域可在已連結的虛擬網路內提供名稱解析，而不會將記錄公開至公用 DNS 階層。私人區域適合用於私人工作負載之間的服務探索，以及將私人服務名稱對應至私人端點位址。必須先將私人 DNS 區域連結至 VNet，該 VNet 中的 VM 才能透過 Azure 提供的 DNS 解析該區域中的記錄。

私人 DNS 區域可以連結至多個 VNet，包括在權限和設定允許時連結至不同訂用帳戶中的 VNet。VNet 連結會建立解析範圍，但不會對等互連 VNet、不會建立路由，也不會授權應用程式連線。VM 可以解析私人名稱，但如果沒有網路路徑或防火牆權限，仍可能無法連線至該位址。

自動註冊是私人區域連結的一項屬性，可讓受支援的 VM 記錄自動註冊。它不是適用於每個 Azure 資源的一般註冊機制。用於 Private Endpoint DNS 的私人區域有自己的整合模式，不要只因為區域是私人區域就啟用自動註冊。請遵循服務文件所述的區域名稱和連結模式，以避免記錄衝突。

### 了解解析路徑

對於使用 Azure 提供之 DNS 的 Azure VM，若相關區域已連結至 VNet 且記錄存在，私人區域名稱查詢就會得到回覆。如果 VNet 使用自訂 DNS，用戶端會改為將查詢傳送至該伺服器。自訂伺服器接著需要有轉送或託管路徑，才能解析 Azure 私人命名空間。連結私人區域不會自動重新導向任意自訂 DNS 伺服器收到的查詢。

DNS 架構通常需要多個命名空間：供客戶使用的公用記錄、供內部服務端點使用的私人記錄，以及由內部部署管理的企業記錄。請決定每個區域由哪個解析程式負責，並決定解析程式要轉送至何處。避免在多處各自建立相同的私人區域，卻使用不一致的記錄。權威記錄副本互相衝突時，會因用戶端路徑不同而產生不同的查詢結果。

### 比較區域類型和解析程式選項

| 選項 | 可見範圍和用途 | 常見適用情境 |
| --- | --- | --- |
| Azure 提供的 DNS | 用於 VNet 和公用名稱查詢的 Azure 平台解析程式 | 不需要自訂原則的基本 Azure 工作負載 |
| 自訂 DNS 伺服器 | 由組織選擇並在 VNet 上設定的解析程式 | 企業區域、條件式轉送或集中式控制 |
| Azure DNS 公用區域 | 設定委派後提供的公用權威記錄 | 面向網際網路的網域記錄 |
| Azure Private DNS 區域 | 可透過已連結 VNet 查看之私人記錄 | 內部名稱和私人端點記錄 |
| DNS Private Resolver | 受控的輸入和輸出 DNS 轉送端點 | 不需操作 DNS VM 的混合式名稱解析 |

## 實際運作方式

零售團隊為工作負載記錄選擇名為 `internal.example` 的私人區域，並將它連結至應用程式 VNet。VNet 仍設定為使用 Azure 提供的 DNS。團隊建立指向資料庫私人位址的 `orders-db.internal.example` A 記錄，接著從已連結 VNet 中的 VM 驗證解析結果。團隊也會另外確認路由和網路安全性規則允許應用程式連線至該位址。

可以使用 Azure CLI 建立 VNet 連結。此範例假設兩項資源都已存在，而且操作人員具有將 VNet 連結至區域的權限。

```bash
az network private-dns link vnet create \
  --resource-group rg-dns-prod \
  --zone-name internal.example \
  --name link-app-east \
  --virtual-network vnet-app-east \
  --registration-enabled false
```

`registration-enabled` 的選擇是刻意的。此區域用於應用程式記錄和私人端點記錄，不用於自動註冊 VM 主機名稱。DNS 管理員接著會依照文件所述的區域工作流程建立或管理必要的記錄集。Azure VM 上的測試會使用 `nslookup orders-db.internal.example`，並檢查傳回的記錄以及提供回覆的解析程式。

對於分支使用者，組織不能假設將私人區域連結至 Azure VNet 就會改變內部部署 DNS 的行為。設計必須提供轉送路徑，下一課會介紹 Azure DNS Private Resolver。推出期間，請在每一類用戶端上測試：使用 Azure 提供之 DNS 的 Azure VM、使用目前自訂 DNS 設定的 VM，以及內部部署工作站。某一用戶端成功解析，不代表其他查詢路徑也已設定完成。

對於公用客戶網域，團隊會先協調權威名稱伺服器委派，再於 Azure DNS 託管公用區域。團隊會透過外部解析程式驗證公用記錄，並確認目標端點和 TLS 憑證都已就緒。私人和公用記錄可以使用相關名稱，但團隊會將其權威區域和用戶端可見範圍視為不同的設計決策。

:::predict Web 層可解析公用名稱，但新輪輻中的 VM 無法解析 `orders-db.internal.example`；資料庫的私人位址為 `10.22.4.10`。DNS 負責人首先應驗證什麼？

確認私人 DNS 區域 `internal.example` 含有預期的 A record，並已連結至應用程式 VNet。從該連結 VNet 中的 VM 解析名稱；如果回傳的私人位址無法連線，再分開檢查路由和網路安全。公用名稱解析成功，不能證明私人區域記錄或 VNet link 已存在。
:::

```oca-lab
{
  "id": "az700-core2-private-dns-v1",
  "type": "branch",
  "title": "區分私人名稱解析與連線能力",
  "start": "record",
  "nodes": {
    "record": {
      "prompt": "輪輻可解析公用名稱，但無法解析 `orders-db.internal.example`。最佳的第一項 DNS 檢查是什麼？",
      "choices": [
        {
          "label": "驗證 `internal.example` 中的 A record，確認區域已連結至應用程式 VNet，並在該處測試解析。",
          "verdict": "best",
          "outcome": "結果可顯示 VM 是否取得預期的私人資料庫位址。",
          "explain": "私人區域記錄會透過適當的 link 提供給 VNet；公用 DNS 成功不代表私人設定已存在。",
          "next": "path"
        },
        {
          "label": "將 VNet DNS 設計改為私人資料庫使用公用記錄。",
          "verdict": "avoid",
          "outcome": "此變更會暴露錯誤的名稱解析設計，仍無法建立私人區域的可見性。",
          "explain": "情境需要解析私人資料庫位址的私人名稱。"
        }
      ]
    },
    "path": {
      "prompt": "連結的 VM 現在將名稱解析為 `10.22.4.10`，但應用程式連線仍然失敗。團隊接下來應檢查什麼證據？",
      "choices": [
        {
          "label": "檢查網路路徑前，先再新增一份相同的 A record。",
          "verdict": "avoid",
          "outcome": "重複記錄無法解決連往已解析位址的連線失敗。",
          "explain": "預期位址已成功解析後，剩下的問題是網路連線能力，而不是重複 DNS 資料。"
        },
        {
          "label": "檢查應用程式到資料庫流量的有效路由及適用網路安全規則。",
          "verdict": "best",
          "outcome": "團隊可以區分 DNS 成功與獨立的連線故障。",
          "explain": "私人 DNS 回覆正確，不代表路由或 TCP 連線已獲允許。"
        }
      ]
    }
  }
}
```

:::warning 常見陷阱
- 假設 DNS 設定會建立路由。名稱解析會傳回位址，路由和防火牆規則仍會控制用戶端能否連線至該位址。
- 變更 VNet 的 DNS 伺服器設定後，預期所有執行中的 VM 都會立即變更。請視情況規劃更新 DHCP 租用或重新啟動 VM。
- 連結私人 DNS 區域後，預期自訂 DNS 伺服器就會自動查詢該區域。使用自訂解析程式的用戶端需要設定轉送路徑。
- 建立公用區域，卻未更新父區域或註冊商的委派設定。完成委派之前，該區域對網際網路並非權威區域。
- 為需要明確服務記錄的用途啟用私人區域自動註冊。請依照區域用途設定所需的註冊行為。
- 假設 Azure 提供的 DNS 會解析所有企業私人命名空間。請為這些區域提供自訂或受控的轉送設計。
:::

:::exam-lens 考試重點
- 根據名稱來源和原則需求選擇 Azure 提供的 DNS 或自訂 DNS。
- 區分公用權威區域與連結至 VNet 的私人區域。
- 說明 VNet 連結的作用和不會執行的事項。
- 僅在受支援的 VM 註冊情境中選用自動註冊。
- 當 Azure 和內部部署用戶端需要解析相同的私人名稱時，追蹤解析程式路徑。
:::

## 摘要

- 名稱解析是獨立於網路路由之外的相依項目。
- Azure 提供的 DNS 是預設的 VNet 解析程式；自訂 DNS 需要完整的查詢路徑。
- 公用 DNS 區域必須完成網域委派，才能成為外部權威區域。
- 私人 DNS 區域會透過已連結的 VNet 解析，且與公用 DNS 分開。
- 區域連結不會建立連線能力，也不會重新設定任意自訂 DNS 伺服器。
- 任何 DNS 變更後，請從每條用戶端路徑測試名稱解析。
