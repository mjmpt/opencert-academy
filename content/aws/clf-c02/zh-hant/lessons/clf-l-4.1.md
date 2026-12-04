---
id: clf-l-4.1
exam: clf-c02
lang: zh-hant
title: "AWS 定價模式：隨需、Savings Plans、預留、Spot 與專用選項"
summary: "哪種運算採購選項適合哪種工作負載，預付款與 AWS Organizations 中的共享如何運作，資料傳輸如何計費，以及儲存層級如何影響價格。"
---

## 情境

一家影片分析新創公司有四種運算工作負載，而帳單成長速度快過營收。一個網路 API 全年每小時都以穩定負載運作。夜間批次工作會處理影片，中斷後可以重新啟動，完成時間不固定。一套授權軟體需要實體伺服器，因為授權是依插槽數計算。公司每年會舉辦兩次大型客戶示範，並必須確保當天某個可用區有足夠容量。財務主管開了一張工單：「每個工作負載，最便宜又仍能正常運作的選項是什麼？我們要承諾什麼？」

## 核心知識

### 運算採購選項

| 選項 | 運作方式 | 承諾 | 適合情況 |
|---|---|---|---|
| **隨需執行個體** | 依實際執行的秒數或小時數付費 | 無 | 短期、不可預測或新的工作負載，測試 |
| **Savings Plans** | 承諾每小時使用一定金額的運算資源，為期一年或三年，以換取較低費率 | 1 年或 3 年 | 使用量穩定，但執行個體類型或服務可能改變 |
| **預留執行個體（RI）** | 承諾在某個區域或可用區使用特定執行個體組態，為期一年或三年 | 1 年或 3 年 | 已知執行個體類型的穩定使用量；RDS 與其他服務也提供此選項 |
| **Spot 執行個體** | 使用 EC2 的閒置容量，價格大幅折扣；AWS 可能提前兩分鐘通知後收回 | 無 | 具容錯能力且彈性高的工作：批次處理、CI 建置、算圖、分析 |
| **專用主機** | 完全專供您使用的實體伺服器，可看見插槽與核心數 | 隨需或預留 | 依插槽或核心計費的授權、合規需求 |
| **專用執行個體** | 在不與其他客戶共用的硬體上執行您的執行個體，但無法控制主機層級 | 隨需或預留 | 需要隔離，但不需要授權 |
| **隨需容量預留** | 在特定可用區預留容量，持續時間不限，以隨需費率計費 | 無；隨時可取消 | 為活動或復原計畫保證可用容量 |

### 更詳細的 Savings Plans

Savings Plans 有數種類型。對本考試最重要的是兩種：

- **Compute Savings Plans** 適用於 EC2 使用量，不論執行個體系列、大小、可用區、區域或作業系統，也適用於 AWS Fargate 與 AWS Lambda。它最具彈性。
- **EC2 Instance Savings Plans** 適用於單一區域中的單一執行個體系列，折扣較大，但彈性較低。

您承諾的是每小時的支出，例如每小時 10 美元的運算資源。在承諾金額內的使用量享有折扣費率；超過承諾金額的部分則以隨需費率計費。

### 預付款選項

Savings Plans 與預留執行個體提供**全額預付**、**部分預付**與**不預付**三種方式。預付金額越高，折扣越大。三年期的折扣也比一年期的大。

### AWS Organizations 中的折扣共享

在 AWS Organizations 的合併帳單下，某個帳戶購買的預留執行個體與 Savings Plans 折扣，可以套用到同一組織中其他帳戶的相符使用量。管理帳戶可以為特定帳戶關閉共享。這讓中央團隊能為整間公司購買承諾。

### 資料傳輸定價

| 流量 | 一般費用 |
|---|---|
| **從網際網路傳入 AWS** | 一般不收費 |
| **從 AWS 傳出到網際網路** | 依 GB 計費，用量越高，每 GB 費率越低 |
| **區域之間** | 依 GB 計費 |
| **區域內可用區之間** | 許多服務會收費 |
| **同一可用區內使用私有 IP** | 通常免費 |

傳出資料傳輸是三大主要成本來源之一，另外兩項是運算與儲存。Amazon CloudFront 可以降低向使用者提供內容的成本。

### 儲存定價

儲存費用主要依每 GB 每月計算。較便宜的儲存類別，是以較低的儲存價格換取擷取費用、最短儲存期間或較慢的存取速度。S3 Standard 每 GB 的價格比 S3 Glacier Deep Archive 高，但沒有擷取費用。EBS 磁碟區類型因效能不同而有不同價格，佈建的 IOPS 會增加成本。S3 的 PUT 與 GET 等請求也會計費。

## 實務運作方式

財務主管與架構師逐一檢視各項工作負載。

```text
Workload                 Pattern                       Choice
Web API                  24x7, steady, may move to     Compute Savings Plan, 1 year,
                         containers next year          no upfront, sized to the baseline
Nightly batch            Interruptible, flexible       Spot Instances, several instance
                         start and finish              types, job checkpoints progress
Licensed database        Per-socket license            Dedicated Host
Demo days                Must have capacity in one AZ  On-Demand Capacity Reservation for
                         two days a year               the demo window, then cancel
Anything above baseline  Peaks, tests                  On-Demand
```

### 規劃 Savings Plan 的規模

架構師在帳單與成本管理主控台中開啟 Savings Plans 建議。系統依據過去 30 天的資料，建議每小時承諾金額，並顯示預估節省金額。團隊承諾的金額略低於穩定基準，確保每一塊承諾的錢都被實際使用，尖峰時段則以隨需費率執行。

### 讓 Spot 更安全

批次工作會在每個影片檔案處理完成後儲存進度。如果 AWS 收回 Spot 執行個體，兩分鐘的通知讓工作能完成目前的檔案，而下一個執行個體會從最後一個檢查點繼續。使用多種執行個體類型，可以提高取得閒置容量的機會。

### 比較帳單

```text
Monthly compute, planning units
                     Before (all On-Demand)   After
Web API                      100                 72   (Savings Plan)
Nightly batch                 60                 18   (Spot)
Licensed database             40                 40   (Dedicated Host, needed)
Demo capacity                  0                  3   (reservation, 2 days)
Total                        200                133
```

## 常見誤區

- **以隨需費率執行可中斷的批次工作。** Spot 正是為這類工作設計，並提供大幅折扣。
- **把無法停止的正式環境資料庫放在 Spot 上。** Spot 容量可能在兩分鐘通知後被收回。
- **購買的承諾超過穩定使用量。** 未使用的承諾仍會被收費；規模應以基準為準。
- **把專用主機與專用執行個體混為一談。** 只有專用主機能提供插槽與核心的可見性，以符合授權計費需求。
- **以為容量預留就是折扣。** 它只是以隨需費率保證容量；若要享有折扣，請搭配 Savings Plan。

## 考試重點

- 針對描述的工作負載，選擇隨需、Savings Plans、預留執行個體、Spot、專用主機、專用執行個體或容量預留。
- 了解一年與三年期限，以及預付款選項。
- 說明 AWS Organizations 中，折扣如何在帳戶之間共享。
- 描述資料傳輸費用：傳入通常免費，傳出與跨區域傳輸則會收費。
- 了解儲存類別是以儲存價格換取擷取成本與速度。

## 總結

- 隨需沒有承諾；Savings Plans 與預留執行個體以 1 年或 3 年的承諾換取較低費率。
- Compute Savings Plans 最具彈性，也涵蓋 Fargate 與 Lambda。
- Spot 最適合可中斷的工作，AWS 在收回前會提供兩分鐘警告。
- 專用主機支援依插槽計費的授權；容量預留可保證某個可用區的容量。
- 傳入資料一般免費，傳出與跨區域傳輸會收費，儲存價格依類別而不同。
