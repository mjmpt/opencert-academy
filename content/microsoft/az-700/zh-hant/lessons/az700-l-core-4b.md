---
id: az700-l-core-4b
exam: az-700
exam_version: Skills measured as of July 27, 2026
objective_ids:
- az700-core-4
lang: zh-hant
title: 套用 DDoS 保護並評估網路安全發現
summary: 確認 DDoS 保護範圍，並區分攻擊遙測資料與 Defender for Cloud 安全態勢建議及模擬攻擊路徑。
origin: ai-draft
sources:
- url: https://learn.microsoft.com/en-us/azure/ddos-protection/ddos-protection-overview
  title: Azure DDoS Protection overview (Microsoft Learn)
  checked: 2026-12-12
  expect:
  - provides enhanced DDoS mitigation features to defend against DDoS attacks
- url: https://learn.microsoft.com/en-us/azure/defender-for-cloud/secure-score-security-controls
  title: Secure score and security controls (Microsoft Learn)
  checked: 2026-12-12
  expect:
  - The secure score aggregates security findings into a single score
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
某公開售票服務在預定活動期間遭遇大量輸入流量。網路團隊需要確認是否已設定 DDoS 保護、到哪裡查看攻擊遙測資料，以及如何排列 Defender for Cloud 中不同網路資源暴露問題的處理優先順序。安全經理希望取得能區分攻擊緩解與安全態勢建議的證據。
:::

## 需要了解的事項

### DDoS 保護是可用性控制

Azure DDoS Protection 可協助保護虛擬網路中面向公用網際網路的資源，免受分散式阻斷服務攻擊。DDoS Network Protection 與虛擬網路相關聯，並保護該網路中符合資格的公用 IP 資源。保護方案及其與網路的關聯必須納入設計。僅有公用端點，並不能證明預期的保護已啟用。

DDoS 保護著重於網路層攻擊期間的可用性。它不是應用程式防火牆、身分識別控制，也不能取代安全的應用程式設計。Web 應用程式防火牆透過自己的原則和規則處理 HTTP 應用程式層威脅。網路安全性群組會依據已設定的規則篩選流量。這些服務處理不同的威脅層，且可以搭配使用。

啟用保護後，Azure 會監控流量模式，並在偵測到攻擊時套用緩解措施。操作人員應了解涵蓋範圍內的虛擬網路和公用 IP 資源、如何查看攻擊遙測資料和緩解報告，以及哪些人會收到警示。桌上演練應驗證事件聯絡人和應用程式團隊的回應步驟。不要把已設定的方案等同於已測試的事件處理流程。

### 將 Defender for Cloud 發現視為安全態勢證據

Microsoft Defender for Cloud 提供跨雲端資源的建議和安全態勢資訊。Secure Score 會彙整安全建議和安全性控制的態勢狀況。網路相關建議指出設定缺口或改善機會。這不代表目前正發生 DDoS 攻擊。應依據暴露程度、業務重要性、可利用性和修復影響來安排建議的優先順序，接著指派負責人和到期日。

攻擊路徑分析會結合相關安全條件，找出攻擊者可能藉以抵達高價值資源的路徑。這些路徑可協助團隊了解設定問題如何增加風險。請檢視節點和邊、確認資源及其關係仍是最新狀態，並找出能中斷該路徑的具體修復措施。攻擊路徑是風險分析結果，並非攻擊者已沿著該路徑行動的證據。

Cloud Security Explorer 可讓安全團隊查詢並調查雲端安全態勢和資源關係。可用它找出符合風險問題條件的資源，例如與敏感資料相連的公開暴露資產。它透過支援資源探索和調查，補充安全建議與攻擊路徑分析。將空白結果解讀為沒有資源暴露的證明之前，請先確認範圍、訂用帳戶選取項目和權限。

### 將作業訊號分開處理

DDoS 遙測資料可回答保護機制是否偵測或緩解攻擊，以及受保護資源的狀況。Defender 建議可回答資源設定是否符合安全性控制或最佳做法。攻擊路徑則顯示可能增加風險的條件所構成的模擬路徑。Cloud Security Explorer 支援查詢安全態勢關係。這些安全檢視彼此相關，但證據和回應措施各不相同。

完善的作業流程會將每項發現交由控制項負責人處理。網路作業團隊負責保護範圍、遙測資料和可用性事件回應。雲端安全團隊負責安全態勢初步分類和風險排序。應用程式負責人則驗證使用者影響和復原狀況。各團隊應使用時間戳記、資源識別碼和事件參照來比對證據，避免把分數變化當成中斷警示。

## 實際運作方式

在售票活動啟動前，公司會盤點應用程式前端的公用 IP 資源。網路工程師會確認相關 VNet 已關聯到預定的 DDoS Network Protection 設定，且公用 IP 資源都在保護範圍內。團隊會確認可存取監控檢視，並透過非生產環境通知測試警示路由。活動執行手冊會列出負責檢視攻擊遙測資料並與應用程式團隊溝通的人員。

流量事件期間，操作人員會檢查 DDoS 監控資料和受保護資源的服務健康訊號。如果有緩解紀錄，事件記錄會記載受影響的公用 IP、開始和結束時間、觀察到的影響及緩解詳細資料。應用程式記錄和 WAF 自身的遙測資料有助於判斷合法要求是否也受到影響。網路 DDoS 保護無法解釋每個 5xx 回應或應用程式速度變慢的情況。

在另一場安全態勢檢視中，Defender for Cloud 顯示某管理端點的網路建議，指出其暴露範圍超出需求。審查人員會確認其範圍、負責人和修復途徑。攻擊路徑透過身分識別或網路關係，將該端點連結至敏感工作負載。團隊會移除不必要的暴露、確認該路徑不再出現，並記錄建議的狀態。正式部署前應測試修復措施對作業的影響。

若要進行更廣泛的搜尋，安全分析師會在 Cloud Security Explorer 中查詢符合特定暴露條件的資源。分析師會記錄查詢條件和訂用帳戶範圍，接著抽查查詢結果，並比對資源設定。這可避免因查詢遺漏訂用帳戶或條件過於狹窄而誇大結論。

| 證據來源 | 可確認的事項 | 負責回應的團隊 |
| --- | --- | --- |
| DDoS 監控和緩解報告 | 事件期間的保護活動和受影響公用資源 | 網路作業 |
| Defender for Cloud Secure Score | 安全態勢建議和安全性控制狀態 | 雲端安全團隊與資源負責人 |
| 攻擊路徑分析 | 增加資源風險的模擬路徑 | 安全架構團隊及路徑上的負責人 |
| Cloud Security Explorer | 符合調查查詢條件的資源和關係 | 雲端安全分析師 |
| WAF 記錄 | 應用程式層要求檢查和規則結果 | 應用程式安全團隊 |

:::predict 公用應用程式 IP 屬於已關聯 DDoS Network Protection 的 VNet，但 Defender for Cloud 也顯示一項建議與通往敏感工作負載的攻擊路徑。這是否證明正在遭受攻擊？各團隊應檢查什麼？
不會。DDoS 監視與緩解遙測資料才是即時網路層事件的證據。建議描述安全態勢缺口，攻擊路徑則呈現可能提高風險的關聯條件。網路維運應確認受保護 VNet 與公用資源範圍，並檢查事件時間範圍內的遙測資料。雲端安全團隊應驗證建議、路徑節點、資源關係和訂用帳戶範圍，再指派針對性的修復工作。應用程式負責人應將服務影響與應用程式及 WAF 記錄交叉比對。即使沒有正在發生的攻擊，安全態勢發現也可能需要迅速修復，但不應報告為遭入侵的證明。完成受控的設定變更後，檢視模型中的路徑是否已消失，以及服務行為是否仍正常。
:::
```oca-lab
{
  "id": "az700-core4b-risk-triage-v1",
  "type": "branch",
  "title": "分流網路風險證據",
  "start": "scope",
  "nodes": {
    "scope": {
      "prompt": "Defender for Cloud 的攻擊路徑列出公用管理端點和敏感工作負載。將此稱為事件之前，應先驗證什麼？",
      "choices": [
        {
          "label": "僅憑路徑結果就宣告遭到入侵。",
          "verdict": "avoid",
          "outcome": "沒有執行階段證據支持事件主張。",
          "explain": "模型中的關係不能證明攻擊者曾利用該路徑。"
        },
        {
          "label": "驗證目前的資源、關係與訂用帳戶範圍。",
          "verdict": "best",
          "outcome": "團隊便能確認模型中的路徑目前是否仍適用。",
          "explain": "攻擊路徑分析呈現風險條件模型，並非攻擊者通過路徑的證據。",
          "next": "signal"
        }
      ]
    },
    "signal": {
      "prompt": "路徑已確認，而且服務回報流量激增。網路維運應使用哪項證據評估 DDoS 緩解活動？",
      "choices": [
        {
          "label": "檢視受保護公用 IP 與相關時間範圍的 DDoS 監視和緩解遙測資料。",
          "verdict": "best",
          "outcome": "團隊可評估防護活動與資源影響。",
          "explain": "DDoS 遙測會回報範圍內資源的網路層偵測與緩解情形。"
        },
        {
          "label": "將 Secure Score 當作即時攻擊訊號。",
          "verdict": "avoid",
          "outcome": "這會把安全態勢證據誤認為執行階段遙測資料。",
          "explain": "Secure Score 彙整建議與控制項狀態。"
        }
      ]
    }
  }
}
```

:::warning 常見陷阱
- 把 DDoS 保護當成 Web 應用程式防火牆。兩者處理不同的流量層和訊號。
- 假設訂用帳戶中的每個公用 IP 都受到保護。請確認 VNet 關聯和資源範圍。
- 將 Defender 建議解讀為正在發生攻擊的證據。它反映安全態勢，不是即時攻擊流量。
- 把攻擊路徑當成已遭入侵的證明。它模擬風險關係，並指出需要驗證和修復的事項。
- 將較高的 Secure Score 視為服務健康的證明。安全態勢和執行階段可用性是不同的衡量項目。
- 未確認查詢範圍和權限，就相信 Cloud Security Explorer 的空白結果。
:::

:::exam-lens 考試重點
- 選用 DDoS Network Protection，保護範圍內的公用資源免受網路層攻擊，維持其可用性。
- 區分 DDoS 緩解、WAF 檢查和 NSG 篩選。
- 將 Secure Score 和安全建議解讀為安全態勢證據。
- 使用攻擊路徑分析了解彼此關聯的風險條件，不要據此宣稱資源已遭入侵。
- 使用 Cloud Security Explorer 查詢資源關係，並確認搜尋範圍。
:::

## 摘要

- DDoS 保護可保護範圍內的資源，免受網路層可用性攻擊。
- WAF、NSG 和 DDoS 保護涵蓋不同控制項和證據。
- Defender for Cloud 建議和 Secure Score 描述安全態勢。
- 攻擊路徑會模擬風險關係，並協助制定具體修復措施。
- Cloud Security Explorer 支援依範圍調查資源及其關係。
