---
id: clf-l-1.1
exam: clf-c02
exam_version: "exam guide revision 1.3 (2026-10-29), latest on the revisions page"
objective_ids: [clf-1.1]
lang: zh-hant
title: "企業遷往 AWS 的原因：雲端運算的六大優勢"
summary: "可變成本、規模經濟、停止猜測容量、速度與敏捷性、無需維護資料中心以及全球化部署，並說明高可用性、彈性與敏捷性如何對應真實業務決策。"
origin: ai-draft
sources:
  - url: https://docs.aws.amazon.com/whitepapers/latest/aws-overview/six-advantages-of-cloud-computing.html
    title: "Six advantages of cloud computing (Overview of Amazon Web Services whitepaper)"
    checked: 2026-11-24
    expect: ["Trade fixed expense for variable expense", "economies of scale", "Stop guessing capacity", "Go global in minutes"]
  - url: https://docs.aws.amazon.com/AWSEC2/latest/UserGuide/ec2-instance-lifecycle.html
    title: "Amazon EC2 instance state changes (Amazon EC2 User Guide)"
    checked: 2026-12-24
    expect: ["Billing by instance state", "Charges are incurred for the storage of any Amazon EBS volumes"]
  - url: https://docs.aws.amazon.com/AWSEC2/latest/UserGuide/using-regions-availability-zones.html
    title: "Regions and Zones (Amazon EC2 User Guide)"
    checked: 2026-11-24
    expect: ["Availability Zones"]
review:
  expert: { by: "", date: "" }
  second: { by: "", date: "" }
status: draft
---

:::brief 硬體更新決策簡報
一家區域性零售商在租用的代管機櫃中以六台老舊伺服器執行網路商店。每年十一月假日促銷期間，結帳頁面都會在尖峰流量下逾時；到了每年二月，同樣這幾台伺服器的 CPU 使用率卻只有 10%。在簽署一份為期四年的硬體更新報價前，財務長希望獲得關於 AWS **雲端運算六大優勢**的清楚說明，並以具體指標驗證遷往 AWS 是否能帶來真實的業務價值。
:::

## 將 AWS 雲端運算的六大優勢對應到真實決策

CLF-C02 考試經常測試您能否將簡短的業務情境對應到 *Overview of Amazon Web Services* 白皮書中的具體 AWS 優勢：

| AWS 雲端優勢 | 實際營運意義 | 對零售商決策的影響 |
|---|---|---|
| **1. 以可變費用取代固定費用** | 將前期採購伺服器（**CapEx**）改為隨用隨付（**OpEx**） | 以十一月和二月所有保留或按量計費資源的估算取代硬體採購報價 |
| **2. 受惠於龐大的規模經濟** | AWS 將採購與營運成本分攤給龐大的客戶群 | 將 AWS 報價費率與支援需求與零售商自身成本進行比較 |
| **3. 停止猜測容量** | 隨需求變化動態調整算力，而非針對單一尖峰預先採購 | 驗證擴容能否改善十一月結帳體驗，並確認縮容能否避免二月閒置費用 |
| **4. 提升速度與敏捷性** | 在數分鐘內建立測試與正式環境，無需等待數週採購簽核 | 當天下午即可建立預備環境，並以低成本移除失敗實驗 |
| **5. 停止花費金錢營運與維護資料中心** | 將上架、佈線、電力、冷卻與故障硬碟更換交給 AWS | 工程師可專注提升結帳轉換率，而非處理硬體維護 |
| **6. 在數分鐘內實現全球部署** | 點擊數下即可在全球 AWS Regions 部署工作負載，無需租用海外機房 | 以低延遲服務國際客戶，同時將資料留在所選 Region |

請留意考試常見的細微區別：**龐大的規模經濟**解釋了 AWS 為何能提供更低的單位價格，而 **right-sizing**（關閉閒置伺服器或縮小過度配置的執行個體）則是您自己的成本最佳化習慣。

## 區分高可用性、彈性、可擴展性與敏捷性

這四項雲端效益聽起來相近，但回答的是截然不同的架構問題：

| 效益 | 核心問題 | AWS 架構如何實現 |
|---|---|---|
| **高可用性（High availability）** | 單台伺服器或資料中心發生故障時，商店是否仍維持上線？ | 在負載平衡器後將多個執行個體分散到**兩個以上 Availability Zones**，搭配 Multi-AZ 資料庫待命節點 |
| **可擴展性（Scalability）** | 架構能否擴大以處理更大的工作負載？ | 隨業務成長縱向或橫向擴充資源（即使透過手動調整） |
| **彈性（Elasticity）** | 容量能否隨即時需求**自動**增加與縮減？ | **Amazon EC2 Auto Scaling** 在十一月尖峰新增執行個體，並於一月自動縮減 |
| **敏捷性（Agility）** | 團隊能多快測試、推出或捨棄新想法？ | 隨需自助服務、受管服務與可重複執行的 Infrastructure as Code |

每個具備彈性的系統都具備可擴展性，但每年手動調整一次容量的系統僅具備可擴展性，並不具備彈性。同理，只在單一 Availability Zone 執行一台 EC2 執行個體，並不會因為位於 AWS 上就自動具備高可用性。

## 驗證彈性，切勿與全球覆蓋混淆

零售商可以讓十一月的目標變得可測試。假設平日每分鐘處理 1,200 次結帳請求，兩台 Web 執行個體將第 95 百分位回應時間維持在 450 毫秒以下。假日促銷預期在三小時內需求上升至每分鐘 4,800 次請求。工程團隊可透過負載測試與受控擴容演練，驗證服務能否在回應時間超標前新增容量，並在流量回落後釋放容量。四倍請求成長只是情境輸入，並不保證四倍執行個體數永遠足夠。CPU、記憶體、資料庫連線數與快取命中率都可能在 Web 層之前成為瓶頸。

請記錄起始與最終執行個體數量、從需求訊號出現到健康容量就緒的時間、失敗結帳次數以及第 95 百分位延遲。例如，測試可接受在八分鐘內由兩台擴充至六台健康執行個體，並將失敗結帳率控制在 0.2% 以下。這些是零售商自行定義的服務目標，而非 AWS 預設值。若 CPU 上升但資料庫連線池已經飽和，繼續增加 Web 執行個體反而可能惡化事故。團隊應逐層驗證並設定回溯觸發條件，例如付款錯誤超過上限時立即暫停測試。

同一組證據也能清楚區分六大優勢。可變費用代表帳單跟隨實際佈建的資源變動；規模經濟描述供應商層級的採購與營運規模。停止猜測容量表示團隊可依據實測數據佈建資源。速度與敏捷性體現在開發人員能快速建立暫時測試堆疊並在實驗後刪除。無需維護資料中心將硬體工作移交給 AWS，但並未免除應用維運責任。全球化部署意味著團隊能依業務需求選擇另一個 Region，並不表示服務或資料會自動複製過去。

可攜性同樣需要結合業務進行驗證。零售商應先盤點所有相依性：資料庫擴充套件、作業系統套件、付款供應商白名單、DNS TTL 與備份都會影響回遷計畫。容器映像或 Infrastructure as Code 可提升部署一致性，但不能保證資料格式或受管服務功能在其他平台完全相同。建議先以小型非正式工作負載試點，再與現有維運手冊比對部署步驟、復原時間與資料匯出結果。

## 將優勢轉化為首年可衡量的指標

```text
零售商 AWS 方案（單一 Region，2 個 Availability Zones）：
- 基礎 Web 層：  Elastic Load Balancing 後部署 2 台 EC2 執行個體（每個 AZ 1 台）
- 十一月尖峰：   Auto Scaling 自動擴容至最多 8 台 -> 一月自動縮回 2 台
- 資料庫：       受管 RDS Multi-AZ，自動待命容錯移轉
- 可衡量 KPI：   每筆訂單月度成本 | 結帳停機分鐘數 | 建立預備環境耗時 | 硬體維護工時 = 0
```

使用簡短的 CLI 查詢確認所選 Region 中可用的故障網域：

```bash
aws ec2 describe-availability-zones --region eu-west-1 --query "AvailabilityZones[].ZoneName"
```

:::predict 先預測再查看：一家新創公司宣稱將單台 Web 伺服器遷往 AWS 後，應用程式就自動具備高可用性，而且資料會自動複製到全球。這句話存在哪兩個誤解？
**1. 高可用性需要跨多個 Availability Zones 進行設計**（單一 AZ 中的單台 EC2 執行個體仍是單點故障）。**2.「在數分鐘內實現全球部署」是可選能力，而非自動複製**；除非您主動設定跨 Region 複製，否則資料始終嚴格留在所選的 **AWS Region** 中。
:::

:::warning 雲端運算概念常見考試陷阱
- **將規模經濟與 right-sizing 混淆**：AWS 透過規模降低單價；您需要透過檢視使用率並在核准後移除閒置容量來減少浪費。
- **將彈性與高可用性混淆**：彈性自動對應需求變化；高可用性抵禦硬體或 AZ 故障。
- **假設雲端一定更便宜**：若全年 24x7 執行按尖峰配置的執行個體，費用可能高於地端硬體。
:::

:::exam-lens CLF-C02 第 1 域（clf-1.1）檢查點
- 將業務線索準確對應至 **AWS 六大優勢**：可變費用（CapEx -> OpEx）、龐大規模經濟、停止猜測容量、速度與敏捷性、停止營運資料中心以及在數分鐘內實現全球部署。
- 區分**高可用性**（跨 AZ 抵禦故障）、**彈性**（隨需求自動擴縮容）、**可擴展性**（成長能力）與**敏捷性**（快速低成本實驗）。
- 牢記客戶資料絕不會自動離開所選的 **AWS Region**。
:::
