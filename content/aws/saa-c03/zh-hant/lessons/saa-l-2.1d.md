---
id: saa-l-2.1d
exam: saa-c03
lang: zh-hant
title: "擴展與負載平衡：Auto Scaling、ELB 類型與擴展策略"
summary: "選擇水平或垂直擴展、設定 Auto Scaling 政策，並挑選合適的 Elastic Load Balancing 類型。"
---

## 情境

一個售票應用程式執行在單一大型 EC2 執行個體上。在開賣期間 CPU 使用率會飆升至 100%，導致網站停擺。一名工程師提議購買更大的執行個體。架構師則建議在負載平衡器後方配置多個較小的執行個體，當負載上升時自動增加執行個體、下降時自動移除，且讓顧客完全不會看到錯誤頁面。第二項需求是：同一平台上的即時遊戲服務需要一個能處理數百萬個 TCP 連線並具備靜態 IP 位址的負載平衡器。

## 核心知識

### 垂直擴展與水平擴展

**垂直擴展（Vertical scaling，向上擴展）**意味著換成規格更大的執行個體：更多的 CPU、記憶體或儲存空間。它很單純，但有規格上限，多數變更都需要停止並重新啟動執行個體，且仍存在單點故障風險。**水平擴展（Horizontal scaling，向外擴展）**則是在負載平衡器後方增加更多元件複本。它幾乎沒有上限、能跨可用區域提升可用性，且最適合無狀態層。資料庫通常是例外：它們往往先向上擴展，再透過讀取複本、分片（sharding）或分散式引擎向外擴展。

### Amazon EC2 Auto Scaling

**Auto Scaling 群組（ASG）**會在最小值與最大值之間，依據期望容量維持一組 EC2 執行個體。它會替換不健康的執行個體、將它們分散到您選擇的子網路（可用區域）中，並將其註冊至負載平衡器目標群組。它從**啟動範本（launch template）**啟動執行個體，該範本定義了 AMI、執行個體類型、安全群組與使用者資料。混合執行個體政策（mixed instances policy）可結合 On-Demand 與 Spot 容量以及多種執行個體類型。

擴展政策：

| 政策 | 運作方式 | 用途 |
|---|---|---|
| 目標追蹤（Target tracking） | 將指標維持在目標值附近，例如 50% 平均 CPU 使用率或每個目標 1,000 個請求 | 預設首選，維運最簡單 |
| 步驟擴展（Step scaling） | 依據警示超越門檻的幅度，分步驟增減容量 | 精細控制回應動作 |
| 簡易擴展（Simple scaling） | 每次警示觸發單次調整，並附帶冷卻時間 | 舊版模式，建議改用其他政策 |
| 排程擴展（Scheduled scaling） | 在指定時間變更容量 | 可預測的尖峰，例如週一早晨 |
| 預測性擴展（Predictive scaling） | 使用機器學習分析歷史資料，在需求出現前預先擴展 | 規律的每日或每週週期 |

實用設定包含：**健康檢查**（預設為 EC2 狀態檢查；若群組位於負載平衡器後方則應使用 ELB 健康檢查）、**暖機時間（warm-up）**讓新執行個體在就緒前不計入指標、**冷卻時間（cooldown）**、用於在 AMI 變更後滾動替換的**執行個體重新整理（instance refresh）**、在啟動或終止時執行動作的**生命週期掛鉤（lifecycle hooks）**，以及預先初始化執行個體以加快向外擴展速度的**暖池（warm pools）**。良好的擴展指標包含 CPU 使用率、每個目標的請求數（`ALBRequestCountPerTarget`），對於佇列工作程式則可依據 SQS 佇列深度計算每個執行個體的待辦工作量。

其他服務使用 **Application Auto Scaling** 進行擴展：ECS 服務、DynamoDB 容量、Aurora 複本、Lambda 佈建並行等。

### Elastic Load Balancing

Elastic Load Balancing 將流量分散至多個可用區域的目標並檢查其健康狀態。共有四種類型。

| 類型 | 層級 | 優勢 | 典型用途 |
|---|---|---|---|
| Application Load Balancer (ALB) | 第 7 層（HTTP、HTTPS、gRPC） | 路徑與主機路由、標頭與查詢規則、重新導向、透過 Cognito 或 OIDC 進行身分驗證、WebSockets、Lambda 目標、WAF | Web 應用程式、微服務、容器 |
| Network Load Balancer (NLB) | 第 4 層（TCP、UDP、TLS） | 極高輸送量與低延遲、每個可用區域一個靜態 IP 或 Elastic IP、保留用戶端 IP、PrivateLink | 遊戲、物聯網（IoT）、非 HTTP 通訊協定、固定 IP |
| Gateway Load Balancer (GWLB) | 第 3 層（IP 封包、GENEVE） | 透明插入第三方虛擬設備，例如防火牆與深度封包檢查 | 安全設備 |
| Classic Load Balancer | 第 4 與第 7 層 | 舊版服務 | 僅限既有工作負載 |

此系列服務的共通功能包含：**跨區域負載平衡（cross-zone load balancing）**（ALB 預設開啟，NLB 為選用且可能產生資料傳輸費用）、用於完成進行中請求的**連線排空（connection draining / deregistration delay）**、使用 Cookie 的**工作階段黏性（sticky sessions）**（僅在無法外部化狀態時使用）、搭配 ACM 憑證的 TLS 終止，以及目標群組層級的**健康檢查**。

### 讓擴展順利運作的原則

- 保持應用程式伺服器**無狀態（stateless）**。將工作階段存入 ElastiCache 或 DynamoDB，檔案存入 S3 或 EFS。
- 依據能反映真實瓶頸的指標進行擴展。
- 至少跨兩個可用區域分散部署。設定 ASG 使用每個可用區域中的子網路。
- 像測試向外擴展一樣仔細測試向內縮減（scale-in）。終止程序必須平順完成。
- 留意下游限制：資料庫與第三方 API 同樣需要受到保護，避免被擴展後的伺服器群壓垮。

## 實務運作方式

針對該售票應用程式：

1. 從黃金 AMI（golden AMI）建立啟動範本，其中已預先安裝應用程式並附帶啟動應用程式的使用者資料指令碼。
2. 跨三個公有子網路建立一個 ALB，配置 HTTPS 接聽程式、ACM 憑證，以及健康檢查路徑設為 `/health` 的目標群組。
3. 跨三個私有子網路建立一個 ASG：最小值 3、期望值 3、最大值 30，附加至該目標群組，並採用 ELB 健康檢查。
4. 新增一項以平均 CPU 50% 為目標的目標追蹤政策，以及另一項以 `ALBRequestCountPerTarget` 為 500 的目標追蹤政策。
5. 新增一項排程動作，在已知開賣時間前 30 分鐘將最小值提高至 12。
6. 為遊戲服務建立搭配 Elastic IP 的 NLB，在遊戲連接埠上設定 TCP 接聽程式與遊戲伺服器目標群組。

```bash
aws autoscaling put-scaling-policy --auto-scaling-group-name tickets-asg \
  --policy-name cpu50 --policy-type TargetTrackingScaling \
  --target-tracking-configuration '{"PredefinedMetricSpecification":{"PredefinedMetricType":"ASGAverageCPUUtilization"},"TargetValue":50.0}'

aws autoscaling put-scheduled-update-group-action --auto-scaling-group-name tickets-asg \
  --scheduled-action-name onsale --start-time 2026-12-01T08:30:00Z --min-size 12
```

在流量暴增期間，ALB 請求數會上升，目標追蹤機制會增加執行個體；執行個體在經過暖機並通過健康檢查後便開始接收流量。當高峰結束時，向內縮減會在取消註冊延遲（deregistration delay）結束後移除執行個體。

## 常見誤區

- **依據錯誤的指標進行擴展。** 對於受限於 I/O 或佇列的層級，CPU 使用率沒有意義。請改用請求數或佇列待辦量。
- **將工作階段黏性當作狀態管理策略。** 一旦執行個體故障，工作階段就會遺失，且會造成負載不均。
- **在需要靜態 IP 時使用 ALB。** ALB 的 IP 位址會變動。請改用 NLB（或在前方加上 Global Accelerator）。
- **ASG 僅配置單一可用區域。** 單一可用區域故障就會讓所有容量消失。
- **過於激進的向內縮減。** 過短的冷卻時間會導致容量反覆震盪（flapping）。請使用目標追蹤與合理的暖機時間。
- **未設定執行個體暖機時間或健康檢查寬限期。** 新執行個體會被標記為不健康並陷入不斷被替換的迴圈。

## 考試重點

- 為無狀態層選擇水平擴展，並了解垂直擴展仍適用的情境。
- 選擇正確的擴展政策：目標追蹤、步驟、排程或預測性擴展。
- 根據需求配對負載平衡器類型：第 7 層路由、具備靜態 IP 的 TCP、或安全設備插入。
- 結合 ASG、ELB 健康檢查與多可用區域以實現高可用性。
- 依據佇列深度擴展工作程式，並保持各層無狀態。

## 總結

- 針對無狀態層採用向外擴展，針對資料庫則先向上擴展直到需要複本或分片。
- Auto Scaling 群組依據啟動範本，跨可用區域將容量維持在最小值與最大值之間。
- 目標追蹤是預設首選政策。排程與預測性擴展用於處理已知的流量模式。
- ALB 負責第 7 層路由，NLB 負責第 4 層並提供靜態 IP，GWLB 用於插入虛擬設備。
- 請使用 ELB 健康檢查、暖機時間與連線排空機制。
- 挑選能真實反映瓶頸的擴展指標。
