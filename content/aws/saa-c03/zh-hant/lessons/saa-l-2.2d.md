---
id: saa-l-2.2d
exam: saa-c03
lang: zh-hant
title: "不可變基礎架構、自動化、配額與可靠性監控"
summary: "透過程式碼與自動化保持基礎架構一致性、管理服務配額，並利用監控與追蹤提早偵測故障，範圍亦涵蓋傳統應用程式。"
---

## 情境

某軟體公司的生產環境機群發生了組態飄移：有三台伺服器執行著略微不同的程式庫版本，因為工程師曾手動修補過它們。上週一次失敗的部署導致應用程式停機，復原耗時兩個小時，而且監控警示在客戶打電話進來之後才觸發。在一次演練中，待命區域無法啟動其執行個體，因為該執行個體系列的帳戶配額只有 5。您受邀將此平台打造為可重複建置、具可觀測性，並能在緊急狀況下順利擴展的架構。

## 核心知識

### 不可變基礎架構

在**可變**基礎架構中，您會就地修改伺服器：修補、編輯、重新啟動。隨著時間推移，這些伺服器會發生組態飄移，變成獨一無二的「雪花伺服器」。在**不可變**基礎架構中，您絕對不會修改正在執行的伺服器。您會建置新的映像檔、從該映像檔啟動新的執行個體，然後刪除舊的執行個體。優點包括：一致的環境、輕鬆復原（保留先前的映像檔即可）、沒有組態飄移，以及經過測試的構件。在 AWS 上，這代表使用 EC2 Image Builder 建置黃金 AMI、將容器映像檔存放在 ECR，以及讓 Auto Scaling 群組參照啟動範本。新版本會透過 ASG **執行個體重新整理**、藍綠部署（CodeDeploy、Elastic Beanstalk、ECS），或加權 DNS 搭配金絲雀發布來推出。復原即代表切換回較早期的映像檔。

### 基礎架構即程式碼與自動化

**AWS CloudFormation** 會從 JSON 或 YAML 格式的範本建立、更新與刪除**堆疊**。它能處理相依性、支援透過變更集預覽更新、在失敗時自動復原，並提供**飄移偵測**以找出手動變更。**StackSets** 可跨帳戶與跨區域部署堆疊。AWS CDK 則能以程式語言產生範本。其他自動化工具包括：AWS Systems Manager（Automation Runbook、Patch Manager、State Manager、Session Manager）、AWS Config 自動修復，以及 Auto Scaling 自我修復。將基礎架構的建置與復原自動化可確保完整性：主要區域與災難復原區域的環境均來自同一份範本，因此完全一致。

### 服務配額與節流

每個 AWS 服務在每個帳戶與區域都有**配額**（先前稱為限制），部分可調整，部分則是固定的。範例包括：依執行個體系列群組區分的 EC2 vCPU 配額、每個區域的 VPC 數量、Elastic IP、Lambda 並行數。**Service Quotas** 可讓您檢視並請求提高配額，以及針對使用量設定 CloudWatch 警示。服務也會對 API 呼叫與請求進行**節流**，並回傳如 HTTP 429 或 `ThrottlingException` 等錯誤。可靠的設計會提前請求配額，特別是在預期僅於災難發生時才需擴展的待命區域；同時採用具備指數退避與抖動的重試機制，並利用佇列或快取來平滑流量尖峰。AWS SDK 預設會自動進行退避重試。

### 監控與工作負載可視性

可靠性需要測量指標與警示機制。

- **Amazon CloudWatch** 可收集指標、日誌與事件並觸發**警示**。請使用複合警示減少雜訊、使用儀表板檢視維運狀態、使用 Logs Insights 進行查詢，並透過指標篩選器將日誌模式轉換為指標。Synthetics **金絲雀**可針對端點執行腳本化檢查，而 RUM 與 Application Signals 則提供真實使用者與服務層級的視角。
- **AWS X-Ray** 可跨服務追蹤請求，顯示服務地圖、每個區段的延遲以及錯誤。它能找出哪一個下游呼叫速度緩慢。系統亦支援基於 OpenTelemetry 的追蹤。
- **AWS CloudTrail** 記錄 API 活動。**AWS Config** 追蹤組態變更。
- **AWS Health** 與 Health Dashboard 會顯示影響您資源的事件，例如排程維護。Trusted Advisor 則提供各項檢查，包括服務配額與容錯建議。
- **基於業務目標的指標**：選擇符合業務關注重點的指標，例如訂單成功率、p99 延遲、佇列存留時間或錯誤預算消耗率，而不僅僅只看 CPU。

### 提升傳統應用程式的可靠性

當您無法修改應用程式本身時，請使用 AWS 服務將其包裝起來：

| 問題 | 選項 |
|---|---|
| 單一伺服器無法水平擴展 | 建立容量為 1 且搭配啟動範本的 Auto Scaling 群組以實現自我修復，並加上 EBS 快照 |
| 需要固定 IP | 搭配 Elastic IP 的 Network Load Balancer，或在容錯移轉時重新關聯 Elastic IP |
| 需要共用檔案 | EFS 或 FSx |
| 容錯移轉時資料庫連線失敗 | RDS Proxy |
| 沒有內建高可用性 | Elastic Disaster Recovery、EC2 自動復原，或在跨 AZ 的 FSx 或 EC2 上使用 Windows Server 容錯移轉叢集 |
| 寫死的內部部署相依性 | VPN 或 Direct Connect、Storage Gateway、Route 53 Resolver |

EC2 **自動復原**會在其他硬體上重新啟動受損的執行個體，並保留相同的執行個體 ID、IP 位址與附加的 EBS 磁碟區。此功能透過系統狀態檢查上的 CloudWatch 警示動作來設定。

## 實務運作方式

讓平台具備可重複建置性與可觀測性的做法如下：

1. 在儲存於 Git 的 CloudFormation 範本中定義 VPC、ASG、ALB 與警示。透過管線中的變更集審查變更。
2. 每週使用 EC2 Image Builder 建置黃金 AMI。更新啟動範本版本，然後啟動最小健康百分比為 90 的 ASG 執行個體重新整理。
3. 為應用程式採用 CodeDeploy 藍綠部署。若新環境未通過健康檢查，流量就不會切換過去。
4. 開啟飄移偵測與一項 Config 規則，標記在 ASG 之外啟動的執行個體。
5. 在待命區域中，請求增加您將需要的 vCPU 系列配額，並在 Service Quotas 使用率達 80% 時新增警示。
6. 在業務指標（結帳成功率）與 ALB 5xx 上新增 CloudWatch 警示，並在 API 層啟用 X-Ray 追蹤。

```bash
aws autoscaling start-instance-refresh --auto-scaling-group-name web-asg \
  --preferences '{"MinHealthyPercentage":90,"InstanceWarmup":120}'

aws service-quotas request-service-quota-increase --service-code ec2 \
  --quota-code L-1216C47A --desired-value 256
```

最後一個指令會提高 Running On-Demand Standard instances 的配額（請在主控台或使用 `list-service-quotas` 確認配額代碼）。

## 常見誤區

- **手動修補伺服器。** 它們會發生組態飄移。請烘焙映像檔並替換伺服器。
- **忘記災難復原區域的配額。** 無法啟動執行個體的復原形同沒有復原。
- **僅針對基礎架構設定警示。** 客戶感受得到錯誤與延遲，請一併對這些指標設定警示。
- **沒有退避機制的重試。** 這會加劇服務中斷的嚴重程度。請使用指數退避與抖動。
- **未使用變更集就直接部署範本。** 更新操作可能會替換掉資料庫。請務必預覽變更。
- **微服務中缺乏追蹤機制。** 沒有追蹤，找出緩慢的相依服務可能要花上數小時。

## 考試重點

- 選擇不可變部署（新的 AMI 或映像檔、藍綠部署），而非就地修改。
- 使用 CloudFormation、Systems Manager 與 Config 維持基礎架構的一致性。
- 為待命環境提前規劃配額與節流處理機制。
- 選擇 CloudWatch、X-Ray、CloudTrail 與 Health 來取得可視性，並依據業務需求定義指標。
- 使用規模為 1 的 Auto Scaling、自動復原、EFS、NLB 與 RDS Proxy 來改善傳統應用程式。

## 總結

- 不可變基礎架構以替換伺服器取代就地修改，進而實現可重複建置性與快速復原。
- CloudFormation 與 Systems Manager 可自動化建置、修補與飄移偵測。
- 必須預先規劃配額與節流，特別是針對復原區域。
- CloudWatch 警示、X-Ray 追蹤與 AWS Health 能提供早期預警。
- 根據業務目標定義可靠性指標。
- 傳統應用程式無須修改程式碼，即可透過外圍包裝服務獲得可靠性。
