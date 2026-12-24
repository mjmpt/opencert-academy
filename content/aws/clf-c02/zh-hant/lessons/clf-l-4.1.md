---
id: clf-l-4.1
exam: clf-c02
exam_version: "exam guide revision 1.3 (2026-10-29), latest on the revisions page"
objective_ids: [clf-4.1]
lang: zh-hant
title: "AWS 運算定價：承諾、中斷容忍度、容量與授權"
summary: "依據工作負載穩定性、中斷容忍度、容量需求與授權規範選擇購買模式，並以實際用量驗證承諾方案。"
origin: ai-draft
sources:
  - url: https://docs.aws.amazon.com/AWSEC2/latest/UserGuide/instance-purchasing-options.html
    title: "Amazon EC2 billing and purchasing options (AWS documentation)"
    checked: 2026-12-24
    expect: ["On-Demand Instances", "Spot Instances", "Dedicated Hosts", "Reserved Instances", "Savings Plans", "Capacity Reservations"]
  - url: https://docs.aws.amazon.com/savingsplans/latest/userguide/what-is-savings-plans.html
    title: "What are Savings Plans? (AWS documentation)"
    checked: 2026-12-24
    expect: ["one or three year period", "All upfront", "Partial upfront", "No upfront"]
  - url: https://docs.aws.amazon.com/AWSEC2/latest/UserGuide/concepts-reserved-instances-application.html
    title: "How billing works with Reserved Instances (AWS documentation)"
    checked: 2026-12-24
    expect: ["pay for the entire term", "upfront, partially upfront, or monthly"]
  - url: https://docs.aws.amazon.com/aws-certification/latest/cloud-practitioner-02/cloud-practitioner-02-domain4.html
    title: "CLF-C02 exam guide, Domain 4: Billing, Pricing, and Support"
    checked: 2026-12-24
    expect: ["capacity reservations", "pricing models"]
  - url: https://docs.aws.amazon.com/AWSEC2/latest/UserGuide/spot-instance-termination-notices.html
    title: "EC2 Spot Instance interruption notices (AWS documentation)"
    checked: 2026-12-24
    expect: ["two-minute warning", "hibernation"]
review:
  expert: { by: "", date: "" }
  second: { by: "", date: "" }
status: draft
---

:::brief 影片分析平台運算續約評估
一家小型影片分析公司在年度雲端預算續約前需要檢視四項運算成本：客戶 API 全天候運作、夜間編碼佇列可從檢查點暫停並接續執行、一套資料庫授權綁定在實體插槽數上，以及一場排定於特定 Availability Zone 舉辦的客戶展示。財務部門希望壓低帳單，但平台負責人必須證明 API 維持可用且批次工作能承受中斷。決策的起點永遠是工作負載證據，而不是廣告上最高的折扣數字。
:::

## 依據工作負載證據配對購買選項

| 選項 | 承諾與計費概念 | 適合情境 | 選擇前應收集的證據 |
|---|---|---|---|
| **On-Demand Instances** | 無長期承諾，依服務計費規則為實際使用的運算付費。 | 新工作負載、短期測試與波動尖峰。 | 短期基準未知或變化劇烈，不足以支撐承諾。 |
| **Compute Savings Plans** | 承諾一年或三年的固定每小時支出金額。 | 可能在 EC2、AWS Fargate 與 AWS Lambda 之間移動的穩定運算基準。 | Cost Explorer 建議，以及橫跨預期服務的保守每小時基準用量。 |
| **EC2 Instance Savings Plans** | 承諾一年或三年於單一 Region 內單一 EC2 執行個體系列的每小時金額。 | 可預期的 EC2 系列與 Region，但在規格大小、作業系統或租期上保有彈性。 | 穩定的系列與 Region，且實測用量高於擬議的每小時承諾額。 |
| **Reserved Instances** | 承諾一年或三年的相符組態以換取帳單折扣。 | 已知的 EC2 組態，或有提供預留方案的受支援資料庫與快取服務。 | 相符屬性、合約期限、付款方式，以及整個期限內的預期使用量。 |
| **Spot Instances** | 以浮動折扣使用閒置 EC2 容量，但 AWS 可隨時中斷該執行個體。 | 可設檢查點的批次工作、建置任務或其他可容忍中斷的作業。 | 作業可建立檢查點、安全重啟，且能使用多種合適容量選項。 |
| **Dedicated Hosts** | 支付專屬於該帳戶的實體主機費用，並提供主機與實體插槽可視性。 | 綁定伺服器的按插槽、按核心或按 VM 授權與隔離需求。 | 授權條款、主機利用率計畫，以及針對較大配置單位的核准。 |
| **Dedicated Instances** | 在單一租戶硬體上執行執行個體。 | 需要專用硬體租用隔離，但不需要主機層級控制權的工作負載。 | 明確接受 Dedicated Instances 的原則或隔離規範。 |
| **On-Demand Capacity Reservations** | 以 On-Demand 費率在指定 Availability Zone 預留 EC2 容量。 | 必須於特定 AZ 啟動相符執行個體的已知活動。 | 執行個體屬性、AZ、時間視窗，以及活動後的取消計畫。 |

折扣與容量保證解決的是兩件完全不同的問題。Savings Plan 或 Reserved Instance 可以降低符合條件用量的帳單金額；On-Demand Capacity Reservation 則是以 On-Demand 費率在指定 Availability Zone 預留容量，它本身不會產生折扣。工作負載可以同時使用符合條件的 Savings Plan 優惠並對應一筆容量預留，但那屬於兩個獨立決策：一個影響計費費率，另一個保障可用容量。

## 估算承諾額而不掩蓋剩餘成本

該 API 過去 90 天的數據顯示平日低點約為每小時 \$7，上班時段持續尖峰約為 \$13，假期發布期間曾短暫達到 \$19。一份擬議的每小時 \$12 Compute Savings Plan 可以涵蓋穩定比例的合格用量，包含未來遷移至 Fargate 或 Lambda 的部分。但這不代表每小時承諾的 \$12 都會被完全消耗。若合格用量低於承諾額，未用完的部分不會變成下一小時的折抵額；若用量超過承諾額，多出來的合格用量則依適用費率另外計費。

一份有價值的審查應至少涵蓋一個完整的營運週期。請標記每週與季節性尖峰、區分暫時性測試資源，並將運算與儲存、網路、授權及支援費用分開計算。比較每小時承諾額時，應同時對照一般低需求週與尖峰期。若未來很可能遷移至其他服務，Compute Savings Plan 涵蓋 EC2、Fargate 與 Lambda 的範圍通常比 EC2 Instance Savings Plan 更廣；若機群預期會留在指定的 EC2 系列與 Region 內，則可考慮範圍較窄的 EC2 Instance 方案。無論何種情況，承諾方案都只是財務合約，並不會自動啟動或維持資源運作。

對於 Reserved Instances，請確認實際運作中的工作負載與預留屬性完全相符，且組織預期在整個合約期間都會使用到該折扣。即使對應的執行個體處於停止狀態或不存在，AWS 仍會依整段期限收費。預留方案也不是會在到期時自動關閉執行個體的開關；到期後，除非維運人員手動變更或停止，執行個體仍會以適用費率繼續運作。因此，續約工單應清楚記錄到期日、負責人、替換決策以及所採用的 Cost Explorer 證據。

Savings Plans 提供 **All Upfront**、**Partial Upfront** 與 **No Upfront** 三種付款選項。這些選項決定的是付款時機，而不是每小時承諾是否為選填。Reserved Instance 的付款方式則視方案而定，可包含預付或月付。請比較總合約義務與現金流時間點，切勿假設「No Upfront」代表「沒有承諾」。實際折扣取決於合格用量、所選類型與付款選項，在尚未核對確切工作負載的現行價格前，切勿直接將公開宣傳的最高折扣數字貼進商業提案。

## 將 Spot 視為一項中斷處理原則

編碼佇列在每個短片段完成後都會寫入檢查點，並將輸入清單保存在工作節點之外。在啟用 Spot 之前，負責人會先測試工作節點能否在片段中途被中止、重啟後不毀損已完成輸出，且不會重複處理同一個客戶項目。任何無法承受中斷的工作，都不該只因價格誘人而交給 Spot。在混合機群中，團隊可以透過合適的協調服務採用容量最佳化或分散配置選項，但 Cloud Practitioner 層級的決策核心不變：唯有在應用程式能處理容量中斷時，才使用 Spot。

低風險試點會連續一週量測已完成的片段數、重試次數與恢復耗時。如果模擬中斷造成輸出遺漏或重複計費任務，就必須在擴大部署前先修正檢查點設計。成功的試點應證明佇列會回到預期的項目數量，且所有完成物件都有一致的驗證總和檢查碼。維運負責人同時應設定中斷警報，並為有時限壓力的執行作業準備備援路徑。

## 區分專用硬體租用與授權控制

資料庫廠商係依據實體插槽數授權軟體。Dedicated Hosts 會揭露主機層級的配置與實體插槽或核心資訊，能支援符合條件的伺服器綁定授權。採購前，授權團隊必須確認合約條款與 AWS License Manager 組態。Dedicated Instances 雖提供單一租戶硬體，但不提供本案例所需的同等實體主機與插槽控制權。選錯模型可能會讓帳面上的運算節省毫無意義，因為授權依然必須付費或陷入不合規風險。

在年度展示中，發布協調人員需要在 `eu-west-1a` 內準備二十台相符執行個體供兩天使用。協調人員僅針對所需的規格與時段建立 On-Demand Capacity Reservation，並在活動前驗證預留狀態與相符屬性，活動結束後立即移除預留。請注意，容量預留無法保證應用程式健康或配額足夠；驗收紀錄應包含 AZ、執行個體類型、目標日期、啟動測試與清理確認。即使未實際使用預留容量，容量預留費用仍可能持續產生，因此開著的預留並不是免費的備用資源池。

Spot 中斷通知屬於盡力而為（best-effort）。停止與終止通知通常會提前兩分鐘發出，而休眠（hibernation）則會在發出通知時立即啟動。請在作業過程中持續建立檢查點，即使通知來不及在檔案完成前抵達，也能順利接續處理。

:::predict 財務主管提議為二十台 On-Demand Capacity Reservation 估算 40% 折扣，並詢問 Dedicated Instances 是否符合按插槽授權的資料庫規範。平台負責人應該如何更正？
On-Demand Capacity Reservation 是以 On-Demand 費率在指定 AZ 預留相符容量，本身並非折扣；Savings Plan 才可能另外降低合格運算費用。針對按插槽或按核心的伺服器綁定授權，應評估的是提供實體主機可視性的 Dedicated Hosts；Dedicated Instances 僅提供單一租戶硬體而不具備相同的主機層級控制權。
:::

## 用小型證據集驗證購買變更

針對 API，請附上用量圖表、所選 Savings Plan 類型、每小時金額、期限、付款選項，以及呈現承諾額之外剩餘用量的預測。針對批次佇列，請附上檢查點測試與中斷模擬結果。針對資料庫，請附上核准的授權解讀與主機配置估算。針對展示活動，請附上 AZ 容量測試與清理負責人。這組證據能讓財務團隊同時比對節省金額與合約義務，也讓維運團隊確認服務維持可用。

如果某項提案的預測假設容量預留等於折扣、把每小時承諾當作每月支出上限、忽略合約期限，或讓沒有檢查點的工作依賴 Spot，請予以駁回。較安全的替代作法是在收集用量數據期間先將不確定的工作負載留在 On-Demand，等取得實測基準後再重新評估購買方案。變更紀錄也應列出購買選項未涵蓋的非運算費用，例如 EBS 磁碟區、資料傳輸、軟體授權與支援方案。

:::warning 承諾方案不會替帳單設定上限
Savings Plans 與 Reserved Instances 並不會限制 AWS 總支出上限。它們會依資格規則套用計費優惠，但額外用量與未涵蓋的服務仍會持續產生費用。不論執行個體是否使用已預留容量，On-Demand Capacity Reservation 都可能產生費用。將任何方案視為成本控制上限之前，請務必同時檢視用量與承諾報告。
:::

:::exam-lens CLF-C02 目標 clf-4.1：比較定價模型
閱讀情境時請鎖定四項訊號：**穩定性**指向承諾方案；**可中斷性**可能指向 Spot；**特定 AZ 內的必要容量**指向 Capacity Reservation；**伺服器綁定授權或主機可視性**指向 Dedicated Hosts。On-Demand 保留彈性而無合約期限。Savings Plans 承諾一年或三年的每小時用量；Compute Savings Plans 橫跨 EC2、Fargate 與 Lambda，而 EC2 Instance Savings Plans 綁定單一執行個體系列與 Region。Reserved Instances 屬於以組態為基礎的承諾。付款選擇改變的是現金流時機，而非承諾本身的事實。
:::
