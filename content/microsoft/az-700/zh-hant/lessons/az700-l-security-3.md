---
id: az700-l-security-3
exam: az-700
exam_version: Skills measured as of July 27, 2026
objective_ids:
- az700-security-3
lang: zh-hant
title: 設計並設定 Azure WAF 原則
summary: 將 WAF 原則部署在正確的 HTTP 強制執行點，調整受控規則與自訂規則，並根據記錄證據從偵測模式切換至防護模式。
origin: ai-draft
sources:
- url: https://learn.microsoft.com/en-us/azure/networking/design-guide/web-application-firewall
  title: Web Application Firewall for Azure networks (Microsoft Learn)
  checked: '2026-12-13'
  expect:
  - A WAF policy is a standalone Azure resource that contains
  - Deploy WAF as a policy attached to either Azure Application Gateway
  - WAF operates only at Layer 7 and understands HTTP semantics
- url: https://learn.microsoft.com/en-us/azure/web-application-firewall/afds/waf-front-door-policy-settings
  title: Policy settings for Web Application Firewall in Azure Front Door (Microsoft Learn)
  checked: '2026-12-13'
  expect:
  - A web application firewall (WAF) policy allows you to control access
  - the WAF doesn't take any actions other than to monitor and log
  - the WAF takes the specified action if a request matches a rule
- url: https://learn.microsoft.com/en-us/azure/web-application-firewall/ag/create-waf-policy-ag
  title: Create Web Application Firewall policies for Application Gateway (Microsoft Learn)
  checked: '2026-12-13'
  expect:
  - All new Web Application Firewall's WAF settings
  - In Detection mode, WAF doesn't block any requests
  - matching rules defined in the Microsoft Managed Rulesets you selected are blocked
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
一家零售公司透過 Azure Front Door 提供公開商店，並在 Application Gateway 後方執行區域訂購應用程式。安全性審查要求啟用針對常見 Web 攻擊的受控防護，但應用程式團隊使用的自訂查詢參數可能觸發誤判。團隊必須選擇適當的 WAF 部署位置、安全地調整原則行為，並將原則繫結至預定的接聽程式或端點。
:::

## 需要了解的內容

### WAF 評估的內容

Web 應用程式防火牆會檢查 HTTP 要求，找出與應用程式層攻擊相關的模式。Azure WAF 原則包含作業模式、受控規則集、自訂規則與排除項目。受控規則提供由廠商維護、用於偵測常見威脅的邏輯。自訂規則用來表達應用程式特定條件，例如來源 IP 限制或要求屬性。當已確認的誤判影響合法流量時，排除項目可讓特定受控規則不檢查選定的要求元件。

排除項目是範圍狹窄的例外，不是全域停用防護的方法。找出造成誤判的確切規則、比對變數與選取器。確認應用程式確實需要被排除的輸入。將例外限定在最小的適用原則範圍，並記錄其存在原因。範圍過廣的排除項目，可能會讓仍需檢查的欄位中的惡意內容逃過偵測。

### Front Door 與 Application Gateway 的部署位置

Azure Front Door 是全球邊緣服務，適合需要全球 HTTP 入口與邊緣傳遞的網際網路應用程式。其 WAF 原則會依原則範圍，與網域或路由端點等 Front Door 資源建立關聯。Application Gateway 是區域應用程式傳遞服務，其 WAF 會保護通過該閘道的流量。其 WAF 原則可在閘道、接聽程式或以路徑為基礎的規則範圍建立關聯。範圍會決定哪些要求套用該原則。

選擇符合實際要求路徑的 WAF 位置。如果使用者先經由 Front Door，再抵達作為來源的 Application Gateway，兩項服務都可能位於該路徑上，但每個原則都只會在自身的強制執行點保護流量。不要把 WAF 原則視為獨立的網路篩選器，並假設它能保護使用者可透過其他未受保護路徑存取的後端。若架構要求檢查流量，請限制替代路徑。

### 偵測與防護模式

偵測模式會評估要求並記錄符合項目，但不會封鎖要求。初始調整原則或調查疑似誤判時，請使用此模式。它不提供主動防護。防護模式會對符合的要求執行設定的動作，通常包括封鎖與記錄。請規劃受控的切換流程：觀察實際流量、檢閱記錄、只調整有充分理由的排除項目或規則設定，然後啟用防護模式並持續監控，且備妥復原計畫。

不要因為原則存在，就推斷它正在保護流量。原則必須已啟用、與正確的資源範圍建立關聯，並位於流量路徑上。確認診斷設定，並檢閱正確的 WAF 記錄目的地。處於偵測模式的原則可以回報類似攻擊的符合項目，同時仍允許要求抵達應用程式。這種行為適合調整原則期間使用，但無法滿足封鎖這些要求的需求。

### 受控規則集與自訂規則

可用的受控規則集與版本會因 WAF 產品和層級而異。選擇規則集前，請查閱目前的產品文件。較新的規則集可能提升涵蓋範圍，但也可能改變符合結果並增加誤判。請先在偵測模式中測試規則集變更，檢查記錄，並測試具代表性的應用程式行為，再切換至防護模式。

受控規則與自訂規則的用途不同。受控規則會偵測要求元件中的已知攻擊模式。自訂規則用來編碼本機原則，例如允許已知合作夥伴的 IP 範圍，或封鎖不允許的方法。其評估順序與動作都很重要。視產品與規則語意而定，自訂允許規則可能影響後續檢查是否套用。請查閱 Front Door 或 Application Gateway 的個別規則文件，不要假設兩項產品中標籤相同的規則會有相同的行為。

### 比較原則決策

| 需求 | Front Door WAF | Application Gateway WAF |
| --- | --- | --- |
| 保護全球 HTTP 入口點 | 將原則與接收該網域或路由的 Front Door 範圍建立關聯 | 不是全球邊緣強制執行點 |
| 保護區域閘道接聽程式 | 可在邊緣較早檢查流量，但不能取代閘道範圍 | 依需求將原則與閘道、接聽程式或路徑範圍建立關聯 |
| 觀察可能的誤判 | 偵測模式會記錄符合項目並允許要求 | 偵測模式會記錄符合項目並允許要求 |
| 封鎖符合的要求 | 防護模式會套用設定的動作 | 防護模式會套用設定的動作 |
| 排除已確認的要求欄位 | 在原則中設定範圍狹窄的排除項目 | 在原則中設定範圍狹窄的排除項目 |

## 實際運作方式

商店團隊先建立處於偵測模式的 Front Door WAF 原則。Application Gateway 後方的訂購 API 也有自己的原則，因為區域接聽程式同時是核准合作夥伴流量的直接入口點。安全團隊找出名為 `searchText` 的查詢引數，它會因一種有文件記載的舊式查詢格式而觸發受控規則。

使用入口網站為正確的產品建立原則，選取部署層級所支援的適當受控規則集，並從偵測模式開始。將 Front Door 原則與預定的 Front Door 網域或路由建立關聯。對於 Application Gateway，請選擇實際處理該要求的閘道、接聽程式或路徑規則。如果不同主機的需求不同，請避免將接聽程式層級的原則套用至無關的主機。

安全的調整流程如下：

1. 將一般商店與 API 流量送經 WAF 強制執行點。確認無法透過非預期的公開路徑直接存取來源。
2. 啟用診斷記錄，並記錄每個回報事件的時間、要求路徑、符合的規則、動作與原則範圍。
3. 在測試環境重現合法要求，確認觸發符合項目的確切要求元件。
4. 只有在應用程式需要時，才針對確切的變數與選取器新增範圍狹窄的排除項目。不要為了消除一筆符合項目而排除整個查詢字串。
5. 重新測試合法要求，以及具代表性的類似攻擊要求。若測試只確認商務要求正常，可能會漏掉範圍擴大的繞過方式。
6. 在負責人接受記錄證據與排除項目後，切換至防護模式。監控遭封鎖的要求，並保留復原程序。

Application Gateway 原則可透過入口網站或 ARM/Bicep 資源建立。以下簡化的資源宣告示範關聯概念。實際部署值，例如規則集類型與版本，必須符合目前部署閘道所支援的值。

```bicep
resource wafPolicy 'Microsoft.Network/ApplicationGatewayWebApplicationFirewallPolicies@2023-09-01' = {
  name: 'storefront-waf'
  location: resourceGroup().location
  properties: {
    policySettings: {
      state: 'Enabled'
      mode: 'Detection'
    }
  }
}
```

此原則資源仍需要受控規則設定，並與預定的 Application Gateway 範圍建立關聯。部署前，請查閱 Microsoft 目前文件中的 API 版本與結構描述。不完整的原則宣告並非可供正式環境使用的 WAF 設定。

切換至防護模式後，若要求遭到封鎖，請將用戶端要求與 WAF 記錄及符合的規則互相比對。如果事件屬於合法流量，請找出範圍最窄且安全的調整方式。如果屬於惡意流量，請維持封鎖，並將記錄作為事件證據。請另外檢查應用程式回應，因為 403 也可能來自應用程式授權或其他 Proxy。

### WAF 微調檢視案例

保留精確的請求證據：產品、接聽程式或路由、來源、時間戳記、請求路徑、相符規則、動作，以及記錄中指出的元件。Front Door 和 Application 閘道可能都會檢查請求，因此要確認是哪個執行點產生事件。邊緣成功回應不代表區域閘道接受相同請求；某項原則的排除設定也不會自動套用到另一項原則。

Detection mode 可協助負責人觀察相符項目以進行微調，但不會阻擋它們。Prevention mode 可能會在受管理規則將應用程式專用欄位視為可疑時，阻擋合法請求。在測試環境重現請求，判斷應用程式是否需要此欄位，並將任何例外限縮到最小選取條件和原則。接著測試正常業務請求與具代表性的類攻擊請求。將結果與應用程式和安全負責人審查後，再提升原則變更。如果證據無法證明這是誤判，應保留防護並調查應用程式行為。
:::predict Application 閘道 WAF 原則處於 prevention mode 時阻擋合作夥伴 webhook，但 Front Door 的商店請求仍成功。WAF 記錄指出受管理規則和特定請求欄位。變更原則前，操作人員應驗證什麼？
確認請求經由預期的 Application 閘道 listener 進入，檢查相符規則與欄位，並在受控環境重現合法 webhook。如果應用程式需要該欄位，只考慮針對已確認變數和 selector 的狹窄排除設定，再重新測試合法與類攻擊請求。Front Door 證據應分開處理，因為兩項原則保護不同執行點。不要為恢復一個請求而全域停用受管理規則集。
:::

```oca-lab
{
  "id": "az700-waf-false-positive-scope",
  "type": "branch",
  "title": "微調一項 WAF 誤判，不削弱原則",
  "start": "first",
  "nodes": {
    "first": {
      "prompt": "在 detection mode 中，Application 閘道 WAF 記錄顯示有效合作夥伴 webhook 的 `searchText` 符合受管理規則。原則負責人在啟用 prevention 前應怎麼做？",
      "choices": [
        {
          "label": "重現合法請求、確認必要欄位，並測試狹窄排除設定及類攻擊請求。",
          "verdict": "best",
          "outcome": "負責人可調整已確認的應用程式衝突，同時檢查惡意模式仍可被偵測。",
          "explain": "排除設定應鎖定最小且已確認的變數和 selector。變更強制模式前，驗證業務流量與具代表性的類攻擊輸入。",
          "next": "second"
        },
        {
          "label": "因為一個有效請求符合規則，所以停用受管理規則集。",
          "verdict": "avoid",
          "outcome": "這項變更會移除更多防護，卻未證明所有相符流量都是安全的。",
          "explain": "單一誤判不足以合理化停用無關的受管理偵測。先重現請求並找出確切規則和變數。"
        }
      ]
    },
    "second": {
      "prompt": "排除設定已測試完成。宣稱 WAF 能保護商店和合作夥伴路徑前，必須檢查什麼？",
      "choices": [
        {
          "label": "依靠原則資源名稱和一次成功的商店回應，證明兩條路徑都受到保護。",
          "verdict": "avoid",
          "outcome": "即使商店請求成功，合作夥伴路徑仍可能未受保護。",
          "explain": "原則存在不代表所有路徑都已關聯或受到強制執行。應驗證每個產品範圍及其請求證據。"
        },
        {
          "label": "驗證 Front Door 與 Application 閘道實際範圍中的原則關聯，並確認沒有未預期的直接路徑繞過檢查。",
          "verdict": "best",
          "outcome": "此審查可確認每條請求路徑都抵達其執行點預定使用的原則。",
          "explain": "WAF 原則只保護抵達其關聯範圍的流量。檢查實際路由和 listener，並測試任何替代來源路徑。"
        }
      ]
    }
  }
}
```

:::warning 常見陷阱
- **讓正式環境原則維持在偵測模式。** 偵測模式會回報符合項目，但仍允許要求。調整完成且有啟用封鎖的需求時，請切換至防護模式。
- **建立原則後未與資源建立關聯。** 請確認原則範圍套用在實際的 Front Door 端點或 Application Gateway 接聽程式與路由上。
- **假設邊緣原則會保護直接存取來源的流量。** 請檢查替代公開路徑，並關閉會繞過預定強制執行點的路徑。
- **為單一誤判新增範圍過廣的排除項目。** 只排除已驗證的確切要求元件與規則。
- **未確認支援情況就將一項產品的規則集選擇複製到另一項產品。** 請確認層級、產品與目前的規則集版本。
- **將要求遭封鎖視為 WAF 導致封鎖的證據。** 變更設定前，請比對時間戳記、原則、規則與診斷記錄。
:::

:::exam-lens 考試重點
- 根據流量架構選擇 Front Door 或 Application Gateway WAF 部署位置。
- 區分偵測模式與防護模式，並說明它們對要求的影響。
- 設定含有受控規則、自訂規則與範圍狹窄排除項目的原則。
- 為網域、閘道、接聽程式或路徑選擇適當的原則關聯範圍。
- 調整原則前，先使用 WAF 記錄診斷誤判。
:::

## 摘要

- WAF 原則包含模式、規則與排除項目。
- 偵測模式會觀察並記錄。防護模式會執行設定的動作。
- Front Door 與 Application Gateway 會保護 HTTP 路徑上的不同位置。
- 原則關聯範圍決定哪些要求會受到保護。
- 根據證據調整誤判，並使用範圍狹窄的排除項目。
- 確認直接通往來源的路徑不會繞過預定的 WAF.
