---
id: clf-l-4.3
exam: clf-c02
exam_version: "exam guide revision 1.3 (2026-10-29), latest on the revisions page"
objective_ids: [clf-4.3]
lang: zh-hant
title: "AWS 支援與技術資源：選擇正確的升級管道"
summary: "將現行的 AWS Support 方案與技術升級需求配對、區分 Trusted Advisor 與 AWS Health，並找到正確的文件、合作夥伴、市集或濫用回報管道。"
origin: ai-draft
sources:
  - url: https://docs.aws.amazon.com/awssupport/latest/user/aws-support-plans.html
    title: "AWS Support plans (AWS Support User Guide)"
    checked: 2026-12-24
    expect: ["AWS Business Support+", "AWS Enterprise Support", "AWS Unified Operations", "24x7 phone, web, and chat"]
  - url: https://docs.aws.amazon.com/awssupport/latest/user/support-plans-eos.html
    title: "Developer, Business, and Enterprise On-Ramp end of support (AWS Support User Guide)"
    checked: 2026-12-24
    expect: ["January 1, 2027", "throughout 2026", "AWS GovCloud (US) Region"]
  - url: https://docs.aws.amazon.com/awssupport/latest/user/trusted-advisor.html
    title: "AWS Trusted Advisor (AWS Support User Guide)"
    checked: 2026-12-24
    expect: ["save money", "Service Limits category", "all Trusted Advisor checks"]
  - url: https://docs.aws.amazon.com/health/latest/ug/what-is-aws-health.html
    title: "What is AWS Health? (AWS documentation)"
    checked: 2026-12-24
    expect: ["AWS Health Dashboard", "Amazon EventBridge", "AWS Health API"]
  - url: https://docs.aws.amazon.com/health/latest/ug/cloud-watch-events-integration.html
    title: "Configuring Amazon EventBridge for AWS Health (AWS documentation)"
    checked: 2026-12-24
    expect: ["specific AWS Health events", "when events change"]
  - url: https://docs.aws.amazon.com/marketplace/latest/buyerguide/what-is-marketplace.html
    title: "What is AWS Marketplace? (AWS documentation)"
    checked: 2026-12-24
    expect: ["third-party software"]
  - url: https://docs.aws.amazon.com/aws-certification/latest/cloud-practitioner-02/cloud-practitioner-02-domain4.html
    title: "CLF-C02 exam guide, Domain 4: Billing, Pricing, and Support"
    checked: 2026-12-24
    expect: ["AWS Support plans", "AWS knowledge center", "AWS Trust and Safety team"]
  - url: https://docs.aws.amazon.com/cli/latest/reference/support/describe-services.html
    title: "AWS CLI reference: describe-services"
    checked: 2026-12-24
    expect: ["--service-code-list", "SubscriptionRequiredException"]
review:
  expert: { by: "", date: "" }
  second: { by: "", date: "" }
status: draft
---

:::brief 凌晨三點的結帳服務中斷
一家區域零售商的結帳 API 在假期促銷期間無法使用。值班工程師需要技術協助、專屬於該帳戶的 AWS 維護通知，以及關於潛在組態風險的證據。維運經理同時詢問目前的 Support 方案能否提供具名帳戶聯絡人進行架構審查。團隊必須將各項請求導向正確的服務與方案層級，而不是替所有問題開同一張含糊不清的工單。
:::

## 依據需求選擇 AWS Support 方案

| 現行方案 | 工單何時適用 | 必須記住的服務邊界 |
|---|---|---|
| **Basic Support** | 帳戶或帳單協助、服務配額提升申請、文件、論壇與基礎服務健康檢視。 | 不提供由 Cloud Support Engineers 處理的技術支援案例。Basic 僅包含部分精選的 Trusted Advisor 檢查。 |
| **AWS Business Support+** | 全天候 24x7 透過電話、網頁與聊天室聯繫 Cloud Support Engineers，外加超過 500 項 Trusted Advisor 檢查與 AWS Support API。 | 現行 AWS 指引指出，針對業務關鍵系統停擺案件，真人介入目標為 30 分鐘以內。請查看現行方案頁面以確認資格與確切案件類別。 |
| **AWS Enterprise Support** | 指派專屬 Technical Account Manager (TAM)、策略性審查，以及針對正式環境關鍵案件最長 15 分鐘內回應。 | 具名 TAM 與更深入的主動式協作是最核心的升級差異化能力。 |
| **AWS Unified Operations** | 為關鍵工作負載提供更深層的維運夥伴關係，包含指派的 TAM 與領域專家工程師、架構指引、事件管理與操作手冊。 | 這是最高層級的協作方案，而不只是標準支援案件的另一種名稱。 |

支援權益與方案名稱已經有所調整。截至 **2026 年 12 月 24 日**查核，AWS 列出的現行方案陣容為 Basic、AWS Business Support+、AWS Enterprise Support 與 AWS Unified Operations。既有使用 Developer Support 與傳統 Business Support 的客戶可在 2027 年 1 月 1 日前繼續使用或選擇升級。Enterprise On-Ramp 客戶則會在續約期間或於 2026 年間分批移轉至 Enterprise Support，並會事先收到電子郵件通知。AWS 另外列出 GovCloud (US) 例外，當地仍提供舊版 Developer、Business 與 Enterprise On-Ramp 方案。在一般商業 Region 中，切勿再將舊版方案名稱視為可新購的選項。

已公布的方案頁面會依案件嚴重性與方案層級列出回應目標。這些數字是「首次真人介入回應」的目標，並非保證事件能在該時間內完全修復。若主管需要指派的 TAM，就應選擇 Enterprise Support 或更高層級；從 Basic 升級到 Business Support+ 雖可開啟技術案件，但本身並不會指派 TAM。若是即時遷移切換或重大上線活動，請另外確認事件規劃需求。任何支援方案都不會自動讓變更變得安全，也無法取代經過實測的回復計畫。

## 將事件導向精準的證據來源

結帳服務中斷時，首先應區分應用程式症狀與 AWS 端事件。工程師可以檢查 AWS Health Dashboard，查詢專屬於帳戶的排程變更與受影響資源。AWS Health 事件也可以搭配 Amazon EventBridge 路由，讓維運團隊在相符事件發生時自動通知事故頻道。儀表板與 EventBridge 事件傳遞均對所有 AWS 客戶開放；至於存取 AWS Health API 則取決於所訂閱的方案以及該方案在當地的區域可用性。公開的服務健康事件並不等於零售商自己的資源一定受影響，調整流量前請務必確認事件範圍與受影響資源。

AWS Trusted Advisor 回答的是另一個問題：「我們的 AWS 組態是否有問題或最佳化機會？」其建議涵蓋成本最佳化、效能、安全性、容錯能力、服務限制與營運卓越。Basic Support 具備所有服務限制檢查以及部分安全性與容錯能力檢查，且部分項目須手動重新整理。Business Support+、Enterprise Support 與 Unified Operations 則提供全部 Trusted Advisor 檢查與 API 存取權。Trusted Advisor 是建議服務，它不會自動實作所有修復，也不是 AWS 服務中斷的事件摘要來源。

事件應變團隊可遵循簡單的證據順序：記錄受影響帳戶、Region、資源識別碼、首次觀察時間、錯誤訊息與近期變更視窗；檢查 AWS Health 是否有相符的帳戶專屬事件；檢查服務儀表板確認獨立的公開事件；若問題可能源自組態設定，則進一步檢視可信的維運遙測數據與 Trusted Advisor 發現。如果 AWS Health 通知列出某項資源的維護動作，請記下建議日期與負責人；如果 Trusted Advisor 發現建議調整網路或安全設定，請先在相關服務與變更流程中驗證後再套用。切勿將任何一項發現當作直接執行未經審查正式變更的指令。

## 找到符合工作需求的求助資源

AWS Prescriptive Guidance 提供遷移、現代化與維運模式。AWS Knowledge Center 收錄常見錯誤與服務問題的解答。AWS re:Post 則是 AWS 社群問答網站，由 AWS 人員與社群成員共同貢獻。即使團隊沒有付費技術支援方案，依然可以查閱所有官方文件與最佳實務白皮書。實務上建議的順序是：先搜尋確切的服務文件與錯誤訊息；檢視相關的 Knowledge Center 文章；當需要更廣泛的架構模式時參考 Prescriptive Guidance；再透過 re:Post 參與社群討論。若正式環境問題需要 AWS 工程師協助，則必須透過允許開啟技術支援案件的方案進行。

若需要外部協助，AWS Partner Network 涵蓋顧問／受管服務合作夥伴與軟體供應商。系統整合商（SI）可協助盤點、遷移或受管維運；獨立軟體供應商（ISV）則提供可執行於 AWS 或與之整合的產品。AWS Marketplace 是一個型錄，讓客戶能探索、購買並部署第三方軟體、資料與服務。Marketplace 產品雖然可以合併出現在 AWS 帳單上，但仍適用供應商自己的支援條款。AWS Professional Services 則是 AWS 自家的專家顧問團隊，並非第三方市集上架項目。

若懷疑有來自 AWS 資源的濫用行為，請透過濫用回報管道向 **AWS Trust and Safety 團隊**通報，例如未經請求的垃圾郵件、連接埠掃描、惡意內容或阻斷服務攻擊。帳單疑問或一般服務中斷則屬於其他管道。回報濫用時請保留觀察到的來源位址、時間範圍、目的位址與相關日誌，並避免與可疑行為者互動。切勿用一般技術支援案件來取代 Trust and Safety 濫用回報。

若採行 CLI 升級流程，請先擷取現行的服務與類別代碼。以下唯讀查詢需要具備 Support API 權限。建立案件前，請確認受影響服務並挑選適用的類別與嚴重性代碼。

```bash
aws support describe-services \
  --region us-east-1 \
  --query 'services[].{Name:name,Code:code,Categories:categories[].code}' \
  --output json
```

## 將升級路徑套用到結帳中斷案例

假設零售商確認自己的 RDS 端點無法連線，且應用程式任務健康檢查持續失敗。值班工程師應記錄資料庫識別碼、Region、開始時間、應用程式錯誤、最後一次已知成功請求與近期部署。如果 AWS Health Dashboard 列出了受影響的 RDS 資源或排程變更，工程師便將該事件連結至事故紀錄。若沒有相符事件，也不代表應用程式組態一定正確，仍須繼續進行常規的健康與網路檢查。唯有在訂閱方案包含技術案件時，團隊才能開立技術支援案例；案例摘要應清楚說明業務影響與觀察到的證據，而非只寫「資料庫掛了」。

如果團隊需要 24x7 工程師協助，Business Support+ 是對應的現行方案能力。如果需求包含指派專屬技術帳戶聯絡人以進行年度架構審查，Enterprise Support 則是清楚符合該需求的最低層級方案。當關鍵工作負載需要更深入的持續維運關係、專業領域工程師、事件管理與預先準備的操作手冊時，則可評估 Unified Operations。採購者應比較已公布的成本、範圍與所需協作深度，切勿只看方案名稱做決定。無論訂閱哪一種支援方案，都不能免除團隊保留事故負責權、測試復原並遵循組織變更控制的義務。

:::predict 某位主管要求兩項控制：在 AWS 排程變更影響 RDS 資源時發出警報，以及定期掃描未加密儲存空間或其他組態建議。各自適合哪項服務？若團隊想開立技術支援案件，哪一項方案事實至關重要？
針對影響帳戶或資源的 AWS 端事件，請使用 AWS Health（可選用整合 Amazon EventBridge）。針對組態建議，請使用 AWS Trusted Advisor。Basic Support 不提供由 Cloud Support Engineers 處理的技術支援案例；現行付費技術支援方案（例如 AWS Business Support+）才提供。指派專屬 TAM 則是 Enterprise Support 以上層級的能力。
:::

:::warning 切勿混淆事件、組態發現與工程師回應
AWS Health 負責回報 AWS 事件與受影響資源資訊。Trusted Advisor 負責依檢查項目分析組態並提供建議。Support 案件則為符合權限的客戶提供聯繫 AWS 技術人員的管道。這三者角色截然不同。請先確認事件是否確實點名該帳戶或資源、以現行組態證據驗證發現內容，並依據有據可查的影響來設定案件嚴重性，而非為了插隊而隨意標記「緊急」。
:::

:::exam-lens CLF-C02 目標 clf-4.3：辨識技術資源與 Support 選項
Basic 處理帳戶與帳單協助及配額提升。Business Support+ 提供 24x7 技術案件與全部 Trusted Advisor 檢查。Enterprise Support 新增指派的 TAM 與更快的正式環境關鍵案件回應。Unified Operations 提供更深層的維運指引。Trusted Advisor 審查組態，而 AWS Health 回報服務與帳戶事件。AWS Prescriptive Guidance、Knowledge Center 與 re:Post 分別服務不同的自助需求。AWS Marketplace 提供第三方產品，AWS Trust and Safety 則接收濫用回報。
:::
