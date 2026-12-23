---
id: saa-l-2.2d
exam: saa-c03
exam_version: "exam guide revision 1.1 (2026-10-29)"
objective_ids: [saa-2.2]
lang: zh-hant
title: "面向可靠性的不可變基礎架構、自動化、配額與監控"
summary: "發佈可重現的機群，並驗證替換流程、待命區域容量與應用程式健全狀態。"
origin: ai-draft
sources:
  - url: https://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/using-cfn-updating-stacks-changesets.html
    title: "Update CloudFormation stacks using change sets"
    checked: 2026-12-23
    expect: ["change set", "update"]
  - url: https://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/using-cfn-stack-drift.html
    title: "Detect unmanaged configuration changes with drift detection"
    checked: 2026-12-23
    expect: ["not_checked", "drift detection"]
  - url: https://docs.aws.amazon.com/autoscaling/ec2/userguide/start-instance-refresh.html
    title: "Start an instance refresh"
    checked: 2026-12-23
    expect: ["instance warmup", "cloudwatch alarms"]
  - url: https://docs.aws.amazon.com/cli/latest/userguide/cli_service-quotas_code_examples.html
    title: "Service Quotas examples using AWS CLI"
    checked: 2026-12-23
    expect: ["get-service-quota", "l-1216c47a"]
  - url: https://docs.aws.amazon.com/AmazonCloudWatch/latest/monitoring/WhatIsCloudWatch.html
    title: "What is Amazon CloudWatch?"
    checked: 2026-12-23
    expect: ["alarm", "metrics"]
  - url: https://docs.aws.amazon.com/xray/latest/devguide/xray-sdk-daemon-timeline.html
    title: "X-Ray SDK and Daemon Support timeline"
    checked: 2026-12-23
    expect: ["maintenance mode", "opentelemetry"]
  - url: https://docs.aws.amazon.com/health/latest/ug/what-is-aws-health.html
    title: "What is AWS Health?"
    checked: 2026-12-23
    expect: ["health dashboard", "events"]
  - url: https://docs.aws.amazon.com/AWSEC2/latest/UserGuide/ec2-instance-recover.html
    title: "Automatic instance recovery"
    checked: 2026-12-23
    expect: ["simplified automatic recovery", "cloudwatch"]
review:
  expert: { by: "", date: "" }
  second: { by: "", date: "" }
status: draft
---

:::brief 沒有人能重現正式環境結帳機群
工程師分別修補了三台結帳伺服器，導致執行不同版本的程式庫。一次發行因需重建舊套件版本而在兩小時後才完成回復。在另一場演練中，待命區域無法啟動計畫中的替換機群。下次變更必須證明部署可重複、待命容量可達成，且結帳警示能偵測客戶影響。
:::

## 讓執行個體可替換並記錄變更

從版本化配方建置 Amazon Machine Image（AMI），測試後記錄其映像 ID 與建置資訊清單。可用 EC2 Image Builder 管理建置。對於 Auto Scaling 群組，將帶編號的啟動範本版本指向該 AMI。將應用程式組態與持久資料和執行個體映像分開。替換執行個體應能取得正確環境設定而不會繼承遺忘的本機編輯。保留先前健康的啟動範本與 AMI 即可重建該版本。資料庫結構描述變更需要獨立回復計畫，因為替換應用程式執行個體不會回復交易或結構描述。

將網路、負載平衡器、群組與警示放進 CloudFormation，方便審查者比對宣告堆疊與變更請求。執行更新前使用變更集（change set）檢視資源是新增、修改、刪除或需要替換。資料庫或網路元件的替換需另外檢查停機與資料處理影響。變更集只做預覽，執行期間仍需關注堆疊事件與應用程式健全狀態。

使用偏移偵測（drift detection）找出與預期值不同的受支援資源屬性。明確設定關鍵屬性並核實涵蓋範圍。`NOT_CHECKED` 表示檢查未能確立該資源目前的組態。作業系統套件屬於另一層，請將其實際版本或資訊清單與已核准映像比對。緊急手動修復後，請更新來源定義並建置替換映像以保留變更。

## 為替換設定停止條件

EC2 Auto Scaling instance refresh 會依序替換執行個體。預期組態可鎖定新的啟動範本版本。最小與最大健康百分比控制重新整理期間保留或新增多少容量。執行個體預熱期（instance warmup）讓新目標有時間在繼續前穩定下來，應依據登錄、啟動與快取載入實測設定。關聯有意義的 CloudWatch 警示並確認收到最新資料。自動回復需要相容的預期組態與受支援的啟動範本版本。[instance refresh 程序](https://docs.aws.amazon.com/autoscaling/ec2/userguide/start-instance-refresh.html) 說明了組態與前提條件。

例如，十個目標在全部預熱時九個即可承載尖峰，則最小健康百分比 90 代表九個。若變更期間另一執行個體故障，將無富餘容量。請選擇低風險視窗或提前佈建餘量。檢查最大健康百分比對額外啟動與子網路可用 IP 的影響，並先在小批執行個體上驗證代表性結帳請求。

將 ALB 目標健全狀態與業務警示分開。目標健全狀態決定某個目標是否接收新請求。結帳金絲雀檢查外部用戶端能否登入、加入訓練商品並記錄訂單。健全狀態檢查通過但結帳失敗表示存在冒煙測試未涵蓋的相依問題。使用專用測試身分與沙盒資料以免產生真實訂單。

## 讀取待命區域的已套用配額

[AWS CLI Service Quotas 範例](https://docs.aws.amazon.com/cli/latest/userguide/cli_service-quotas_code_examples.html) 使用了 EC2 Standard On-Demand 配額代碼與 `get-service-quota`。在復原帳戶與復原區域（訓練為愛爾蘭）執行此唯讀版本。若使用其他執行個體類別或購買選項，先尋找對應配額代碼。

```bash
aws service-quotas get-service-quota --region eu-west-1 \
  --service-code ec2 --quota-code L-1216C47A \
  --query 'Quota.{Name:QuotaName,AppliedLimit:Value,UsageResource:UsageMetric.MetricDimensions.Resource,Adjustable:Adjustable}' \
  --output json
```

以下展示沙盒投影範例。配額以 vCPU 計算，`Value` 為已套用配額，目前用量需另外量測。

```json
{
  "Name": "Running On-Demand Standard (A, C, D, H, I, M, R, T, Z) instances",
  "AppliedLimit": 64.0,
  "UsageResource": "vCPU",
  "Adjustable": true
}
```

假設既有執行個體已佔用 40 vCPU，演練需在該類別額外啟動 8 台 4 vCPU 執行個體（32 vCPU）。剩餘配額僅 24，因此缺口為 8 vCPU，並應為重新整理尖峰或第二工作負載預留餘量。經核准的配額提升可增加允許用量。若需在特定 AZ 獲得有保障的 EC2 容量，請評估容量預留，並一併檢查空閒子網路 IP、負載平衡器配額與相依容量。

演練前夕使用同一帳戶與區域重複檢查配額。主要環境可能累積了新復原環境尚未具備的配額提升。若發行期間新舊目標並行運作，請將兩者都計入尖峰計算。追蹤配額提升請求 ID 直至驗證已套用值。

## 從警示追查到相依項目

* 使用 Amazon CloudWatch 指標與警示偵測結帳錯誤上升、延遲增加或成功交易缺失，並包含區分正式環境服務與區域的維度。
* 使用 CloudWatch Logs Insights 與分散式追蹤找出造成延遲的操作。新檢測可使用 OpenTelemetry 將追蹤傳送至 AWS X-Ray。X-Ray SDK 與常駐程式已於 2026 年 2 月進入維護模式，因此新檢測應採用 AWS 文件說明的受支援移轉路徑。
* 使用 AWS CloudTrail API 活動與 CloudFormation 堆疊事件找出警示前後的變更，使用 AWS Health 事件檢查相關服務事件或帳戶排程變更。
* 對於一般流量下的配額節流，使用帶抖動的退避策略並將重試時間限制在業務期限內。可非同步處理的獨立工作請求應透過佇列分散。

只允許單台作用中伺服器的舊版應用程式仍可用大小為 1 的 Auto Scaling 群組從已知映像啟動替換。受支援的 EC2 執行個體也可使用針對底層硬體故障的自動復原。AWS 區分了簡化自動復原與設定為 CloudWatch 動作的復原，兩者皆針對執行個體層級故障；AZ 遺失仍需他處的容量與資料。演練中分別量測警示時間、替換時間與首次成功結帳時間。

在發行記錄中保存映像 ID、啟動範本版本、時間戳記與合成訂單 ID，並憑該記錄測試回復。

:::exam-lens 將每種工具與其產生的證據對應起來
用變更集檢查計畫中的 CloudFormation 變更，用偏移偵測比對受支援的已部署屬性，用可重複映像替換應用程式節點。復原演練前檢查目標區域的已套用配額與實際用量。用客戶工作流程指標證明復原，用追蹤或事件證據解釋耗時。
:::
