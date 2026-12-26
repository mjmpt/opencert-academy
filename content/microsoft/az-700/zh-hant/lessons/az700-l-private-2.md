---
id: az700-l-private-2
exam: az-700
exam_version: Skills measured as of July 27, 2026
objective_ids:
- az700-private-2
lang: zh-hant
title: 以服務端點與端點原則控管 Azure 服務存取
summary: 使用子網路服務端點識別受信任的虛擬網路流量，再透過服務端點原則限制對受支援 Azure Storage 資源的存取。
origin: ai-draft
sources:
- url: https://learn.microsoft.com/en-us/azure/virtual-network/virtual-network-service-endpoints-overview
  title: Azure virtual network service endpoints overview (Microsoft Learn)
  checked: 2026-12-13
  expect:
  - secure and direct connectivity to Azure services over an optimized route
  - secure critical Azure service resources exclusively to your virtual networks
- url: https://learn.microsoft.com/en-us/azure/virtual-network/virtual-network-service-endpoint-policies-overview
  title: Virtual network service endpoint policies for Azure Storage (Microsoft Learn)
  checked: 2026-12-13
  expect:
  - Endpoint policies allow you to specify the Azure Storage accounts
  - restricts access to all the other storage accounts
- url: https://learn.microsoft.com/en-us/azure/virtual-network/virtual-network-service-endpoint-policies
  title: Create and associate service endpoint policies (Microsoft Learn)
  checked: 2026-12-13
  expect:
  - enable service endpoint for Azure Storage
  - Create a service endpoint policy to allow access only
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
某區域分析團隊在子網路中執行批次工作者，並將報告寫入 Azure Storage。工作者也需要讀取共用組態帳戶。安全性審查發現，該子網路可以連線到同一區域內的其他 Storage 帳戶，形成可避免的資料外洩途徑。網路變更必須限制子網路只能存取核准的帳戶，且不變更應用程式使用的私人端點位址。
:::

## 必須了解的內容

### 服務端點會向 Azure 服務識別子網路

服務端點是在虛擬網路子網路上為某項服務啟用的功能。它會透過 Azure 骨幹網路，將子網路的身分延伸至受支援的 Azure 服務。當工作負載連線到服務的公用端點時，Azure 可以將流量與來源虛擬網路及子網路建立關聯。服務資源接著可以使用自己的網路防火牆，允許該子網路並拒絕其他網路來源。

這會變更服務防火牆所使用的網路身分，但不會在虛擬網路中放置 Storage 帳戶的私人 IP 位址。應用程式仍使用一般服務主機名稱和公用端點位址。流量離開虛擬網路後會留在 Microsoft 網路上，但不應將服務端點設計描述為私人端點或位址轉譯機制。

服務端點是依子網路和服務設定的。為 Microsoft.Storage 啟用端點不會自動授予對所有 Storage 帳戶的存取權。它會讓子網路身分可供受支援的網路存取規則使用。Storage 帳戶防火牆仍須設定規則，允許預期的虛擬網路或子網路。一個子網路可以為不同 Azure 服務設定多個服務端點。

服務端點原則為 Azure Storage 增加第二層、更精細的控制。附加至子網路的原則可以指定允許的 Storage 資源 ID。若沒有這層篩選，服務端點搭配範圍設為虛擬網路的 Storage 防火牆規則，仍可能依帳戶端網路規則允許存取核准清單以外的 Storage 帳戶。原則會限制子網路流出至已設定 Storage 資源的流量。請將其視為輸出邊界，並讓 Storage 帳戶防火牆與相同的核准網路設計保持一致。

### 依套用位置區分控制項

子網路承載端點設定和服務端點原則。目的地 Storage 帳戶有自己的網路存取設定。這些控制項回答不同問題。子網路原則規定來自該子網路的流量可以連線到哪些受支援的 Storage 資源。目的地防火牆則規定哪些網路可以連線到該帳戶。兩端都必須允許預期的流量。

端點原則依服務而異。文件所述的原則功能適用於 Azure Storage。不要假設相同的原則物件也會篩選 Key Vault、SQL Database 或任意網際網路流量。若目的地需要私人定址或私人 DNS 行為，請另外評估 Private Link 和私人端點。對於一般子網路流量，請使用網路安全性群組、路由及其他適當的輸出控制項。

| 控制項 | 套用位置 | 主要判斷 | 應用程式使用的定址方式 |
| --- | --- | --- | --- |
| 服務端點 | 子網路和目的地服務防火牆 | 此子網路是否為允許的網路來源？ | 服務公用端點和主機名稱 |
| 服務端點原則 | 子網路 | 此子網路可以連線到哪些受支援的 Storage 資源？ | 服務公用端點和主機名稱 |
| 私人端點 | 虛擬網路子網路和 Private Link 資源 | 用戶端是否可以透過服務的私人端點連線？ | 透過端點 DNS 設計使用私人 IP |
| 網路安全性群組 | 子網路或網路介面 | 允許哪些 IP、通訊協定和連接埠流量？ | 不提供依服務資源設定的允許清單 |

當子網路需要服務端點連線能力，但不應廣泛連線到 Storage 帳戶時，端點原則就很有用。如果設計要求透過私人 IP 路徑連線到特定服務資源，私人端點則是另一種選擇。不要只根據需求中的「私人」一詞做選擇。請先判斷需求涉及子網路身分、允許的目的地資源，還是私人定址。

### 原則定義與資源範圍

服務端點原則包含定義，用來識別服務以及原則允許的服務資源。對於 Storage，資源項目使用 Azure 資源 ID。這比 NSG 服務標籤，例如區域 Storage 標籤，更精確。服務標籤可以歸類大量服務位址，但無法識別單一帳戶。原則定義則可以列出核准的帳戶資源。

原則不會取代身分識別和資料授權。允許網路路徑不代表受控識別或使用者獲得 Blob 存取權。反過來說，正確的 RBAC 權限也無法讓遭封鎖的網路路徑恢復運作。網路可連線性和資料平面授權仍是不同的檢查項目。排查收到授權或連線錯誤的應用程式時，兩者都必須納入規劃。

## 實際運作方式

假設 `vnet-data-east` 中的 `analytics` 子網路有兩個核准的 Storage 帳戶：`streporting` 和 `stconfig`。變更範圍僅限此子網路。首先記錄子網路目前的端點和原則設定，確認兩個 Storage 帳戶都位於預期環境，並找出現有的應用程式目的地。網路存取變更可能中斷工作負載，因此請安排變更時段並保留先前的設定以供復原。

在子網路上啟用 Microsoft.Storage 服務端點。在 Azure 入口網站中，開啟虛擬網路，選擇 Subnets，開啟 `analytics`，然後在服務端點下選取 Microsoft.Storage。儲存子網路。接著建立服務端點原則，並建立包含核准 Storage 資源 ID 的定義。將該原則與 `analytics` 建立關聯。隨著介面更新，入口網站中的確切操作順序可能有所不同，因此請確認最終子網路設定，不要只依賴儲存成功通知。

Azure CLI 操作範例：

```bash
az network vnet subnet update \\
  --resource-group rg-network \\
  --vnet-name vnet-data-east \\
  --name analytics \\
  --service-endpoints Microsoft.Storage \\
  --service-endpoint-policy endpoint-policy-storage
```

原則及其定義必須在建立關聯之前存在。定義使用資源 ID，而非帳戶顯示名稱。資源 ID 範例如下：

```text
/subscriptions/11111111-2222-3333-4444-555555555555/resourceGroups/rg-data/providers/Microsoft.Storage/storageAccounts/streporting
```

上述識別碼僅供示範。請代入部署中的實際訂用帳戶、資源群組和帳戶值。確認原則定義的服務為 Microsoft.Storage，且每個資源 ID 都指向核准的帳戶。不要將範例識別碼直接複製到正式環境。

接著，依設計需求設定每個 Storage 帳戶的網路存取規則，允許該虛擬網路或子網路。端點原則本身並不是目的地防火牆規則。請確認工作負載的受控識別或其他核准身分具有必要的資料權限。測試從 `stconfig` 讀取，以及寫入 `streporting`，再對未核准的帳戶發出受控要求，並確認網路原則會封鎖該要求。

驗證時應同時觀察預期的允許路徑和遭拒絕的路徑。檢查子網路端點和原則關聯、Storage 網路設定以及應用程式記錄。如果對有效帳戶的要求失敗，請分別調查 DNS 解析、路由選擇、Storage 防火牆規則、原則關聯和身分授權。診斷期間避免加入範圍過廣的暫時允許規則。如果經核准的變更流程要求使用這類規則，請在結束變更前移除。

### 範例判斷順序

1. 需求指出子網路必須透過服務端點路徑存取 Storage 帳戶。在該子網路上啟用 Microsoft.Storage。
2. 需求列出核准的帳戶清單。將這些資源 ID 加入端點原則定義。
3. Storage 帳戶必須允許該子網路。依此設定帳戶網路規則。
4. 工作負載仍需要資料平面權限。指派並確認其 Storage 資料角色或其他核准的授權。
5. 從同一個子網路測試允許的帳戶和未列入清單的帳戶。

此順序讓各項控制保持明確。成功連線到一個核准帳戶，不能證明未核准的目的地已遭封鎖。要求遭封鎖，也不能證明預期帳戶已正確授權。

:::predict 儲存體子網路使用服務端點，NSG 也允許此工作負載，但測試可連到超出此應用程式核准清單的另外兩個儲存體帳戶。負責人還應驗證什麼控制？
檢查套用於子網路的 Azure Storage 服務端點 policy，確認只列出核准資源。服務端點會向服務識別子網路，本身不會限制該子網路只能連到兩個帳戶。測試核准及未核准帳戶的存取，並記錄兩種結果。分開保留 DNS、路由、NSG 與服務原則證據，避免把路徑成功誤當成資源授權。
:::

```oca-lab
{
  "id": "az700-storage-endpoint-policy-scope",
  "type": "branch",
  "title": "將服務端點存取限制在核准的儲存體",
  "start": "first",
  "nodes": {
    "first": {
      "prompt": "應用程式子網路已啟用 Azure Storage 服務端點，但測試可連到超出此工作負載核准清單的儲存體帳戶。負責人應變更什麼？",
      "choices": [
        {
          "label": "對核准帳戶新增更廣泛的 NSG 允許規則，並假設它會限制儲存體服務目的地。",
          "verdict": "avoid",
          "outcome": "NSG 變更沒有表達所需的 Azure Storage 資源允許清單。",
          "explain": "NSG 會篩選網路流量。應使用支援的服務端點 policy 限定資源範圍，並將 NSG 保留為獨立流量控制。"
        },
        {
          "label": "對子網路套用服務端點 policy，只允許核准的儲存體資源，接著測試允許和拒絕的目的地。",
          "verdict": "best",
          "outcome": "服務可識別該子網路，原則則縮小其可存取的儲存體資源範圍。",
          "explain": "單靠服務端點不會將子網路限制到選定帳戶。端點 policy 提供額外的資源邊界；應驗證正向與負向存取結果。",
          "next": "second"
        }
      ]
    },
    "second": {
      "prompt": "關聯原則後，核准的批次仍失敗，但無關帳戶遭拒。變更允許清單前應先驗證什麼？",
      "choices": [
        {
          "label": "暫時加入所有儲存體帳戶讓批次完成，稍後再檢查原則。",
          "verdict": "avoid",
          "outcome": "暫時變更會移除目前調查的邊界，而且可能被遺留。",
          "explain": "不要以擴大存取來掩蓋設定不一致。保留核准集合，同時檢查來源子網路和原則關聯。"
        },
        {
          "label": "確認工作負載使用已設定端點和原則的子網路，並驗證核准的資源識別碼。",
          "verdict": "best",
          "outcome": "負責人可找到位置或識別碼不一致之處，而不需擴大至其他帳戶的存取權。",
          "explain": "原則適用於其設定的子網路和資源範圍。修改允許清單前，先檢查實際來源路徑與核准識別碼。"
        }
      ]
    }
  }
}
```

:::warning 常見陷阱
- **把服務端點當成私人端點。** 應用程式仍連線到服務主機名稱和公用端點。若需求要求使用私人端點定址，請選擇 Private Link。
- **假設端點本身就能鎖定帳戶。** 請設定目的地服務防火牆。端點會提供子網路身分供該控制項使用。
- **使用區域服務標籤作為帳戶允許清單。** 區域標籤可能代表許多服務位址。請使用受支援的端點原則資源定義，建立 Storage 資源允許清單。
- **將原則附加到錯誤的子網路。** 原則會篩選來自其關聯子網路的流量。部署後請確認正確的虛擬網路和子網路。
- **假設網路權限會授予資料存取權。** 網路控制和 Storage 授權是分開的。請檢查這兩層。
- **類比套用 Storage 原則功能到其他服務。** 在以端點原則功能為設計依據前，請確認該服務是否受支援。
:::

:::exam-lens 考試重點
- 認識到服務端點會將子網路身分與受支援的 Azure 服務流量建立關聯。
- 根據定址和連線模式，區分服務端點與私人端點。
- 當 Azure Storage 的輸出存取必須限制為指定資源時，選用服務端點原則。
- 識別子網路關聯和目的地防火牆是不同的設定位置。
- 將網路篩選與以身分為基礎的資料授權分開處理。
:::

## 摘要

- 服務端點會透過 Azure 骨幹網路，將子網路身分延伸至受支援的 Azure 服務。
- 使用服務端點時，仍會使用服務主機名稱和公用端點。
- 服務端點原則可以限制子網路輸出至指定 Azure Storage 資源。
- 請同時設定子網路端和 Storage 帳戶網路規則。
- 驗證允許的目的地和未列入清單的目的地。
- 網路存取不會取代 Storage 資料授權。
