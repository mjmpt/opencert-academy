---
id: saa-l-2.1d
exam: saa-c03
exam_version: "exam guide revision 1.1 (2026-10-29)"
objective_ids: [saa-2.1]
lang: zh-hant
title: "擴縮容與負載平衡: Auto Scaling、ELB 類型與擴縮策略"
summary: "選擇合適的擴縮容訊號與負載平衡器，並確認新容量能在售票開始前就緒。"
origin: ai-draft
sources:
  - url: https://docs.aws.amazon.com/autoscaling/ec2/userguide/what-is-amazon-ec2-auto-scaling.html
    title: "What is Amazon EC2 Auto Scaling?"
    checked: 2026-12-23
    expect: ["desired capacity", "auto scaling group"]
  - url: https://docs.aws.amazon.com/autoscaling/ec2/userguide/as-scaling-target-tracking.html
    title: "Target tracking scaling policies for Amazon EC2 Auto Scaling"
    checked: 2026-12-23
    expect: ["albrequestcountpertarget", "resourcelabel"]
  - url: https://docs.aws.amazon.com/autoscaling/ec2/userguide/examples-scaling-policies.html
    title: "Example scaling policies for the AWS CLI"
    checked: 2026-12-23
    expect: ["put-scaling-policy", "disablescalein"]
  - url: https://docs.aws.amazon.com/autoscaling/ec2/userguide/ec2-auto-scaling-default-instance-warmup.html
    title: "Set the default instance warmup for an Auto Scaling group"
    checked: 2026-12-23
    expect: ["health check grace period", "instance warmup"]
  - url: https://docs.aws.amazon.com/autoscaling/ec2/userguide/ec2-auto-scaling-scheduled-scaling.html
    title: "Scheduled scaling for Amazon EC2 Auto Scaling"
    checked: 2026-12-23
    expect: ["scheduled action", "desired capacity"]
  - url: https://docs.aws.amazon.com/elasticloadbalancing/latest/userguide/how-elastic-load-balancing-works.html
    title: "How Elastic Load Balancing works"
    checked: 2026-12-23
    expect: ["cross-zone load balancing", "availability zone"]
  - url: https://docs.aws.amazon.com/elasticloadbalancing/latest/network/introduction.html
    title: "What is a Network Load Balancer?"
    checked: 2026-12-23
    expect: ["static ip address", "elastic ip"]
review:
  expert: { by: "", date: "" }
  second: { by: "", date: "" }
status: draft
---

:::brief 售票需求在新伺服器就緒前湧入
一家演唱會票務網站在開賣時停止回應。其單台 EC2 執行個體已飽和。發行工單要求在客戶抵達前準備多台執行個體與足夠容量。同一家公司也維運需要固定位址的 TCP 遊戲服務。團隊必須為每個工作負載選擇合適的負載平衡器，並依抵達時間測試擴縮容行為。
:::

## 在新複本能承接工作的地方擴展

增大執行個體規格能給予單台伺服器更多 CPU 或記憶體，對需要單一程序或大記憶體空間的工作負載有效，但仍保留單一故障邊界。無狀態 Web 層可透過在不同 AZ 新增目標進行水平擴展。若使用者需要在目標間切換，請將工作階段或其他狀態保存在共用服務中。調高最大機群規模前先檢查下游系統。更多 Web 執行個體會帶來更多並行資料庫連線以及對票務庫存服務的呼叫。

EC2 Auto Scaling 群組在最小與最大容量之間管理執行個體數量，並嘗試使用所選子網路與啟動組態達成預期容量。使用啟動範本（launch template）定義 AMI、執行個體類型與組態。關聯目標群組以將執行個體登錄至負載平衡器，若群組需要替換未通過 ELB 健全狀態檢查的執行個體，請啟用合適的額外健全狀態檢查。將預期容量設為 12 是一項擴容請求。啟動與準備執行個體需要時間，AWS 也可能遇到容量、配額或子網路可用位址不足等限制。

| 需求 | 原則或動作 | 需衡量的指標 |
|---|---|---|
| 將每目標流量維持在測試水準附近 | Target tracking | 新目標上線時的每目標請求數與成功率 |
| 針對較大的警示違規增加更多容量 | Step scaling | 警示門檻、調整幅度與復原時間 |
| 在已知時間前開始為售票做準備 | Scheduled scaling | 客戶抵達前已就緒的目標數 |
| 依據歷史為週期性負載模式做準備 | Predictive scaling | 預測品質，並搭配動態控制因應突發需求 |

## 依流量類型搭配負載平衡器

對於依主機名稱或路徑路由請求的 HTTP 結帳，請使用 Application Load Balancer。它可將結帳與庫存請求轉送至不同目標群組。對於需要穩定位址的 TCP 遊戲流量，請使用 Network Load Balancer。網際網路對外 NLB 可在每個啟用的 AZ 使用一個 Elastic IP 位址。對於需要 Gateway Load Balancer 整合的虛擬網路設備，請獨立於應用程式與 TCP 服務之外評估 GWLB。Classic Load Balancer 是面向既有部署的舊版選項。

跨可用區域負載平衡（cross-zone load balancing）會改變單一負載平衡器節點可選取的目標範圍。停用時，該節點只選擇其所在 AZ 內的已登錄目標。ALB 在負載平衡器層級啟用跨可用區域負載平衡，適用目標群組可透過群組層級設定覆寫。對於 NLB，請檢查該設定並確保每個啟用 AZ 均有可用容量。在任一設計中，都應依剩餘目標需承載的流量水準測試單一 AZ 故障。測試時使用一般服務 DNS 名稱，以納入 DNS 與快取行為。

## 在訓練群組中套用請求計數原則

[AWS CLI 擴縮容原則指南](https://docs.aws.amazon.com/autoscaling/ec2/userguide/examples-scaling-policies.html) 的範例 3 使用了 `ALBRequestCountPerTarget` 並為該原則停用縮容（scale-in）。此調整版本使用每目標每分鐘 500 請求的訓練目標。請透過負載測試決定實際應用程式的合適值。將 JSON 儲存為 `ticket-target-tracking.json`，並以相同既有 ALB 關聯對應的 ARN 後綴替換 `ResourceLabel` 中的示範部分。

```json
{
  "TargetValue": 500.0,
  "PredefinedMetricSpecification": {
    "PredefinedMetricType": "ALBRequestCountPerTarget",
    "ResourceLabel": "app/ticket-training/778d41231b141a0f/targetgroup/ticket-web/943f017f100becff"
  },
  "DisableScaleIn": true
}
```

以下命令在沙盒中建立或更新該原則。請使用已關聯目標群組的群組。若該群組與其他練習共用，請保留清理或回復記錄。

```bash
aws autoscaling put-scaling-policy --region eu-west-1 \
  --auto-scaling-group-name tickets-training \
  --policy-name ticket-requests-scale-out \
  --policy-type TargetTrackingScaling \
  --target-tracking-configuration file://ticket-target-tracking.json
```

`ResourceLabel` 識別負載平衡器與其目標群組。總請求數不會因為群組放大一倍就下降。而在總需求不變時新增目標，每目標請求數會下降，因此當單一請求開銷相對均勻時，該指標適合用於 target tracking。若少數請求開銷極高（例如複雜選位搜尋），請先比對指標與延遲的相關性再選擇。對於佇列工作程序，最舊作業年齡衡量使用者等待時間，而每執行中工作程序積壓量可反映擴容壓力。

將目標值與容量估算比較。當穩定抵達速率為每分鐘 6,000 請求且有 12 個負載均勻的健康目標時，平均每目標每分鐘 500 請求。在相同簡化假設下，若 3 個目標無法使用，剩餘 9 個平均每目標需承接約 667 請求/分鐘。因此 12 只涵蓋正常平均情況。若需同時承受 3 個目標故障並保持存活目標接近 500，請在故障前至少佈建 15 個目標。以觀察到的 AZ 分佈及最繁忙端點延遲核對該估算。

## 在尖峰前後衡量就緒狀態

以下演練是基於 EC2 Auto Scaling target tracking 與 scheduled scaling 的售票彩排示範，展示開賣前的容量變更及隨後對實際需求的回應。

```oca-walkthrough
{
  "id": "saa-l-2-1d-sale-capacity",
  "mode": "flow",
  "platform": "Amazon EC2 Auto Scaling",
  "title": "帶著已就緒的目標迎接開賣時間",
  "caption": "基於 AWS Auto Scaling scheduled scaling 與 target tracking 指南的模擬時間軸。",
  "trademark": "Amazon EC2 與 AWS 是 Amazon.com, Inc. 或其關係企業的商標。OpenCert Academy 與 AWS 無關。",
  "nodes": [
    {"id": "schedule", "label": "排程", "sub": "08:30 UTC"},
    {"id": "ready", "label": "驗證健康目標", "sub": "08:37 UTC"},
    {"id": "sale", "label": "門票開賣", "sub": "09:00 UTC"},
    {"id": "drain", "label": "售票後排空", "sub": "11:00 UTC"}
  ],
  "steps": [
    {"label": "提高計畫容量", "note": "排程動作會在已知高峰前提高最小容量與預期容量。", "activeNodes": ["schedule"]},
    {"label": "核實流量就緒度", "note": "團隊確認預熱目標能完成合成結帳，並檢查各 AZ 容量。", "activeNodes": ["ready"]},
    {"label": "追蹤實際需求", "note": "請求指標可在群組上限內觸發額外向外擴容。", "activeNodes": ["sale"]},
    {"label": "謹慎恢復基準", "note": "示範原則只執行擴容。需求回落後調降排程下限並執行計畫縮容。", "activeNodes": ["drain"]}
  ]
}
```

目標可能在完成所有啟動活動前就通過健全狀態檢查。請量測從啟動到效能穩定所需時間，並據此設定 default instance warmup。寬限期與預熱期處理不同問題。健全狀態檢查寬限期防止新執行個體剛投入服務就遭過早替換；預熱期影響動態擴縮容如何納入新執行個體，並可防止過早縮容。確認過渡期間目標保持健康且結帳延遲在預算內。

尖峰結束後，確認縮容計畫是否保護作用中工作。目標群組取消登錄延遲可讓進行中的流量有時間完成。檢查長連線與伺服器承擔的背景操作。由於示範原則停用了 scale-in，團隊在活動後需要獨立的縮容計畫。之後調低最小值只允許縮容，不會自動將目前機群縮回該最小值。記錄由誰或什麼設定新的預期容量並參加售票後檢查。

在演練記錄中包含請求的預期容量、已登錄健康目標數以及一筆已完成票務交易的結果。這些觀察可區分執行個體啟動延遲、應用程式目標異常與下游庫存服務飽和。在擴容期間及計畫縮容後以相同時間戳記記錄。每次只變更一項擴縮容設定，讓下次執行明確顯示就緒區間或客戶回應是否獲得改善。

:::exam-lens 選擇擴縮容訊號、時機模型與通訊協定
排程計畫用來因應已知事件，target tracking 依每單位容量的實測需求進行調整。HTTP 路由選 ALB，明確的固定位址 TCP 需求選 NLB。在認定設計已解決事件前，先核實可用目標、存活 AZ 容量與一筆已完成的客戶請求。
:::
