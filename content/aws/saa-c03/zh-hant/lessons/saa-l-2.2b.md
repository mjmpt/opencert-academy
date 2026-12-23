---
id: saa-l-2.2b
exam: saa-c03
exam_version: "exam guide revision 1.1 (2026-10-29)"
objective_ids: [saa-2.2]
lang: zh-hant
title: "災難復原策略：RPO、RTO 與四種 DR 模式"
summary: "選擇復原策略，並在區域層級演練中驗證其復原點和服務復原時間。"
origin: ai-draft
sources:
  - url: https://docs.aws.amazon.com/whitepapers/latest/disaster-recovery-workloads-on-aws/disaster-recovery-options-in-the-cloud.html
    title: "Disaster recovery options in the cloud"
    checked: 2026-12-23
    expect: ["pilot light", "warm standby", "backup and restore"]
  - url: https://docs.aws.amazon.com/whitepapers/latest/disaster-recovery-workloads-on-aws/business-continuity-plan-bcp.html
    title: "Business continuity plan (BCP)"
    checked: 2026-12-23
    expect: ["recovery time objective", "recovery point objective"]
  - url: https://docs.aws.amazon.com/drs/latest/userguide/what-is-drs.html
    title: "What is AWS Elastic Disaster Recovery?"
    checked: 2026-12-23
    expect: ["disaster recovery", "recovery instances"]
  - url: https://docs.aws.amazon.com/aws-backup/latest/devguide/restore-testing.html
    title: "AWS Backup restore testing"
    checked: 2026-12-23
    expect: ["restore testing plan", "validation"]
  - url: https://docs.aws.amazon.com/cli/latest/reference/backup/describe-restore-job.html
    title: "AWS CLI reference: backup describe-restore-job"
    checked: 2026-12-23
    expect: ["--restore-job-id", "validationstatus"]
  - url: https://docs.aws.amazon.com/Route53/latest/DeveloperGuide/dns-failover.html
    title: "Configuring DNS failover"
    checked: 2026-12-23
    expect: ["health check", "failover"]
review:
  expert: { by: "", date: "" }
  second: { by: "", date: "" }
status: draft
---

:::brief 預約服務必須在一小時內復原
一家醫院集團在法蘭克福區域執行病患預約系統。對於區域層級中斷，業務部門將復原點目標設為五分鐘，將復原時間目標設為一小時。目前，系統每晚執行備份，並將備份保存在法蘭克福。復原負責人需要選擇一個策略，端到端驗證一次復原的預約，並通知櫃檯人員何時可以受理新預約。
:::

## 設計復原環境之前明確兩個時間目標

復原點目標 (RPO) 衡量業務可以接受的資料遺失量，以中斷之前的一段時間表示。如果模擬中斷開始於 14:00 UTC，五分鐘的目標要求至少能復原到 13:55 的資料變更。如果更早的交易也完整保留，復原資料庫中一條建立於 13:57 的記錄才有證明價值。在測試資料中按順序寫入標記紀錄，檢查最後一個可復原的時間點，並確認中間是否有缺漏。檢查範圍應包括預約詳細資料和完成預約所需的相關事件。

復原時間目標 (RTO) 是從中斷到復原約定服務水準所允許的時間。即使操作人員在 14:06 才看到警示，也要從 14:00 開始計時。這個時間包括偵測、決策、資源準備、應用程式檢查，以及客戶端重新獲得服務。記錄系統在復原區域以約定負載首次完成預約流程的時間。資料庫進入可用狀態是其中的一個步驟。

為各個目標明確適用範圍。預約服務可以將提醒郵件推遲半天，同時只允許一小時的預約中斷。在這種情況下，提醒佇列需要單獨的復原要求和重新處理步驟。為應對整個區域的中斷，應將基礎設施定義、應用程式映像檔、身分設定和操作手冊放在復原環境可以存取的位置。

## 確定哪些元件必須提前執行

[AWS 災難復原白皮書](https://docs.aws.amazon.com/whitepapers/latest/disaster-recovery-workloads-on-aws/disaster-recovery-options-in-the-cloud.html) 對比了四種模式。實際的 RTO 和 RPO 因工作負載而異。透過演練測量實作方案是否滿足目標。

| 策略 | 中斷前準備的內容 | 復原使用者服務所需的操作 |
|---|---|---|
| 備份與復原 | 可復原的資料，以及重建環境的方式 | 復原資料，部署環境，並在引導使用者存取之前測試應用程式 |
| Pilot light | 複製的資料和接收資料所需的核心基礎設施 | 部署或啟動應用程式元件，啟用復原的資料並擴充容量 |
| Warm standby | 以較低容量執行的完整環境 | 根據復原情境調整資料存取，並擴展到正式環境的需求所需的容量 |
| 多站點雙活 | 多個站點已處理正式環境的流量 | 按現有寫入和一致性設計調整容量及流量 |

Pilot light 在站點可以處理請求之前需要啟動應用程式元件。Warm standby 已經可以在較低容量下處理請求。在單 writer 資料庫設計中，只要 writer 仍在主區域，備用環境就可能執行讀取與健康狀態檢查。分類時還要確認工作負載需要的寫入路徑如何復原。如果必須將複本提升為 writer才能接收預約，這一步也需要計時。多站點雙活架構需要明確管理寫入的站點或提供支援應用程式並行模式的資料層。把流量發往兩個區域本身無法解決同一條預約被並行修改的問題。

比較低容量備用系統的成本與 pilot light 的演練結果。假設已經複製了資料，準備計算資源需要二十分鐘，還要計入其餘步驟。十分鐘用於決策、十分鐘用於復原資料、二十分鐘用於客戶端檢查，合計正好一小時。將這些時間寫進操作手冊，並明確每一步的負責人。如果 pilot light 在多次演練中的啟動時間過長或不穩定，可以保留一個以較低容量執行的備用環境。

AWS Elastic Disaster Recovery 持續將來源伺服器資料複製到暫存區域，並可視需要啟動復原執行個體。以伺服器為復原單位時，可以使用該服務。測量復原後伺服器使用的依賴項，包括對共用服務的存取和流量進入系統的方式。AWS Backup 可以自動執行排定的備份，以及支援的複本複製或復原操作。複製讓複本保持較新，同時也可能傳播誤刪操作。復原點提供可供檢查和復原的歷史資料狀態。

## 查閱復原測試記錄並檢查應用程式

[AWS Backup 復原測試](https://docs.aws.amazon.com/aws-backup/latest/devguide/restore-testing.html) 支援按排程將適用資源從復原點還原，並記錄復原工作和完成時間。可選的獨立驗證可以記錄復原資料是否通過檢查。如果測試環境中已經有復原測試工作，請在工作所在的區域進行查詢。以下唯讀命令從 [AWS CLI 參考](https://docs.aws.amazon.com/cli/latest/reference/backup/describe-restore-job.html) 定義的回應中選取部分欄位。將範例工作 ID 替換為實際值。

```bash
restore_job_id='11111111-2222-4333-8444-555555555555'
aws backup describe-restore-job --region eu-west-1 \
  --restore-job-id "$restore_job_id" \
  --query '{Status:Status,ValidationStatus:ValidationStatus,CreationDate:CreationDate,CompletionDate:CompletionDate}' \
  --output json
```

記錄工作建立和完成的時間。驗證結果存在時，將它與實際的資料檢查一起查看。在驗證期間結束、測試資源可被清除之前，在隔離的復原資源上進行檢查。使用合成的預約資料。確認已知的標記紀錄都存在，預約程式可以開啟記錄，而且在測試資源支援的情況下能夠建立並讀取一條可丟棄的預約。保留復原資料的時間和成功預約的時間。

如果工作成功但驗證失敗，請檢查資料選擇、缺少的依賴項和應用程式設定。如果復原工作在驗證應用程式之前就失敗了，請取得工作錯誤。再次測試之前，比對資源要求和復原點。

## 計算區域層級演練的結果

這個模擬演練將 AWS 災難復原模式應用到醫院的需求。時間戳記是虛構的練習觀測值。要瞭解自己的復原時間，需要在適用的環境中測量。

```oca-walkthrough
{
  "id": "saa-l-2-2b-dr-exercise",
  "mode": "flow",
  "platform": "AWS",
  "title": "測量兩個復原目標",
  "caption": "根據 AWS 災難復原白皮書改編的醫院模擬演練。",
  "trademark": "AWS 是 Amazon.com, Inc. 或其關係企業的商標。OpenCert Academy 與 AWS 無隸屬關係。",
  "nodes": [
    {
      "id": "outage",
      "label": "中斷",
      "sub": "14:00 UTC"
    },
    {
      "id": "data",
      "label": "驗證復原點",
      "sub": "13:56 UTC"
    },
    {
      "id": "ready",
      "label": "啟用復原端點",
      "sub": "14:46 UTC"
    },
    {
      "id": "client",
      "label": "通過客戶端完成預約",
      "sub": "14:52 UTC"
    }
  ],
  "steps": [
    {
      "label": "開始計算 RTO",
      "note": "中斷於 14:00 UTC 開始。將偵測和批准所需的時間計入測量。",
      "activeNodes": [
        "outage"
      ]
    },
    {
      "label": "測量復原的資料",
      "note": "驗證的復原點為 13:56 UTC。相差四分鐘，滿足五分鐘的 RPO。",
      "activeNodes": [
        "data"
      ]
    },
    {
      "label": "驗證復原端點",
      "note": "團隊於 14:46 UTC 驗證在復原區域寫入資料，並啟用流量切換。",
      "activeNodes": [
        "ready"
      ]
    },
    {
      "label": "測量服務復原時間",
      "note": "外部探測端於 14:52 UTC 以約定的服務水準完成預約。52 分鐘的 RTO 滿足一小時的目標。",
      "activeNodes": [
        "client"
      ]
    }
  ]
}
```

切換使用者流量前，檢查選定的時間點、可寫入的端點以及仍可用的依賴項。透過使用平常 DNS 解析器的客戶端演練 Route 53 變更。一些客戶端可能仍快取之前的 DNS 回應。還要檢查操作人員如何阻止向原主區域寫入，以及在復原原有流量前如何比對已經接受的寫入。確認復原環境中的應用程式容量、相關區域服務配額，以及合作夥伴存取控制。

如果之後的一次演練在 43 分鐘內復原服務，卻只能復原到 13:52，就滿足了一小時的 RTO，但超出五分鐘的 RPO 三分鐘。團隊應該調查最新可用複本和中斷之間的差距。增加 Web 層容量可以縮短復原服務的時間。減少資料遺失則要改進資料擷取與復原過程。

:::exam-lens 根據要求衡量成本和復原工作
如果題目允許用幾小時重新部署環境，請檢查定期建立的復原點能否滿足資料遺失目標。如果服務要更快復原，請確認哪些元件已在復原站點執行，哪些仍需啟動或擴充容量。分別對照目標測量資料復原點和完成客戶端操作所需的時間。
:::
