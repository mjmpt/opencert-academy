---
id: saa-l-2.1c
exam: saa-c03
lang: zh-hant
title: "AWS 上的容器：ECS、EKS、Fargate、ECR 與將應用程式遷移至容器"
summary: "決定何時使用容器、使用 ECS 或 EKS 進行協調編排，以及規劃將現有應用程式遷移至容器。"
---

## 情境

一家銀行在兩部大型 EC2 執行個體上執行 Java 應用程式。每次發佈需要花上一個週末，執行個體有 70% 的時間處於閒置狀態，且曾有一次因測試與正式環境伺服器的相依套件版本不同而導致正式環境中斷。架構團隊希望將應用程式封裝為容器，並排執行多項服務、分別擴展每項服務，同時避免管理整群伺服器。部分開發人員已經熟悉 Kubernetes。

## 核心知識

### 為何使用容器

容器將應用程式及其程式庫打包在一起，並在共用的作業系統核心上作為隔離的程序執行。容器能在數秒內啟動、比虛擬機器耗用更少額外資源、在任何環境的執行行為一致，並讓您在一台主機上密集部署多項服務。它們非常適合微服務架構：小型、可獨立部署的服務，各自擁有獨立的擴展與發佈週期。容器映像是不可變的（immutable）。部署意味著以新映像替換正在執行的容器，這正是**不可變基礎設施（immutable infrastructure）**的基礎。

### Amazon ECR

Amazon Elastic Container Registry 負責儲存、掃描並管理容器映像。它支援私有與公開儲存庫、映像掃描（搭配 Inspector）、用於讓舊映像過期的生命週期政策、不可變標籤，以及跨區域與跨帳戶複寫。ECS、EKS、Fargate 與 Lambda 容器映像皆可從中提取映像。

### Amazon ECS

Amazon Elastic Container Service 是 AWS 原生的容器協調編排服務。核心概念如下：

- **任務定義（Task definition）**：應用程式藍圖（包含映像、CPU、記憶體、連接埠、環境變數、IAM 角色、記錄設定）。
- **任務（Task）**：任務定義的執行個體。**服務（service）**會維持期望數量的任務持續執行、替換故障的任務，並與負載平衡器及 Application Auto Scaling 整合。
- **叢集（Cluster）**：任務與服務的邏輯群組。
- **啟動類型與容量**：**Fargate**（無伺服器，無需管理執行個體）、**EC2**（由您管理容器執行個體，可控制執行個體類型、GPU、Spot 與 Reserved 定價），以及用於地端伺服器的 ECS Anywhere。
- **任務角色（Task role）**賦予容器存取 AWS 服務的權限。**任務執行角色（task execution role）**則讓 ECS 能夠提取映像並寫入日誌。
- `awsvpc` 網路模式會為每個任務配置專屬的網路介面與安全群組。

### Amazon EKS

Amazon Elastic Kubernetes Service 執行受管的 Kubernetes 控制平面。您可以將工作負載作為 Pod 執行於受管節點群組（EC2）、Fargate 或會為您管理節點的 EKS Auto Mode 上。當您需要 Kubernetes API、現有的資訊清單（manifests）與 Helm Charts、跨雲或地端叢集的可攜性，或是 Kubernetes 生態系統時，請選擇 EKS。EKS Distro 與 EKS Anywhere 可在 AWS 以外的環境執行相同的發行版本。IAM roles for service accounts 或 EKS Pod Identity 可為個別 Pod 賦予獨立的 AWS 權限。

### ECS 與 EKS、Fargate 與 EC2 的比較

| 需求情境 | 建議選擇 |
|---|---|
| 最簡路徑、純 AWS 環境、小型團隊 | ECS |
| 具備 Kubernetes 技能、多雲或混合雲可攜性 | EKS |
| 無需管理伺服器、負載變動大 | Fargate（搭配 ECS 或 EKS） |
| 穩定高使用率、需要 GPU、Spot 定價或特定執行個體類型 | EC2 容量 |
| 設定極簡的單一小型容器 Web 應用程式 | AWS App Runner |

### 將應用程式遷移至容器

實務上的遷移路徑如下：

1. **評估（Assess）**應用程式。它是否為無狀態？工作階段資料（session data）、檔案與組態存放在哪裡？有狀態的部分必須移出容器：工作階段移至 ElastiCache 或 DynamoDB，檔案移至 S3 或 EFS，組態則移至 Parameter Store 或 Secrets Manager。
2. **容器化（Containerize）**：撰寫 Dockerfile、建置映像並推送至 ECR。AWS App2Container 可分析伺服器上的 Java 與 .NET 應用程式，並產生容器映像與部署成品（artifacts）。
3. **部署（Deploy）**：在 Application Load Balancer 後方的 ECS 或 EKS 上部署，採用滾動式部署或藍綠部署（CodeDeploy 支援 ECS 的藍綠部署）。
4. **擴展（Scale）**：依據 CPU、記憶體或每個目標的請求數設定服務自動擴展。
5. **觀測（Observe）**：使用 CloudWatch Container Insights 與 X-Ray 進行監控與追蹤。

有狀態的工作負載同樣可行：EFS 磁碟區可掛載至 ECS 與 EKS（包含 Fargate）以供共用檔案，而 EBS 磁碟區可掛載至 ECS 任務與 EKS Pod。資料庫通常仍保留在 RDS 等受管服務上。

### 微服務設計原則

每個服務都擁有自己的資料，並對外公開 API 或事件。服務應盡可能維持**無狀態（stateless）**，以便任何複本都能處理任何請求，且替換成本低廉。服務之間透過負載平衡器、佇列或事件進行通訊（如前幾課所述）。它們會獨立部署與擴展。需要服務探索時可使用服務網格（service mesh）或 AWS Cloud Map，而 ECS 內部的簡易探索可使用 ECS Service Connect。

## 實務運作方式

將該銀行的應用程式容器化：

1. 撰寫 Dockerfile 將 JAR 建置至精簡的執行時期映像中。建置並推送：

```bash
aws ecr create-repository --repository-name bank/payments
aws ecr get-login-password | docker login --username AWS --password-stdin 111122223333.dkr.ecr.eu-west-1.amazonaws.com
docker build -t bank/payments .
docker tag bank/payments:latest 111122223333.dkr.ecr.eu-west-1.amazonaws.com/bank/payments:1.0.0
docker push 111122223333.dkr.ecr.eu-west-1.amazonaws.com/bank/payments:1.0.0
```

2. 註冊包含 1 vCPU 與 2 GB 記憶體的任務定義，配置允許讀取單一機密的任務角色，以及 CloudWatch Logs 的日誌驅動程式。
3. 在 Fargate 上建立 ECS 服務，於三個可用區域的私有子網路中執行三個任務，並置於具備健康檢查的 ALB 目標群組後方。
4. 依據 ALB 每個目標的請求數掛載目標追蹤擴展（target tracking scaling）。
5. 將工作階段儲存移至 ElastiCache，並將上傳檔案移至 S3，使任務保持無狀態。
6. 使用 CodeDeploy 藍綠部署，讓異常的版本能自動回復。

偏好 Kubernetes 的團隊可以在 EKS 上搭配 Fargate 設定檔執行相同步驟，並以 Deployment 資訊清單取代任務定義。

## 常見誤區

- **將狀態儲存在容器內部。** 當任務被替換時，這些狀態就會消失。
- **將多個程序塞入單一龐大容器。** 請依職責拆分，讓各部分能獨立擴展與隔離失敗。
- **團隊沒有 Kubernetes 技能卻選擇 EKS。** 若不要求跨環境可攜性，ECS 會簡單許多。
- **混淆或遺漏角色設定。** 任務角色是給應用程式使用的；執行角色則是給 ECS 本身使用的。
- **將任務放在公有子網路並配置公有 IP。** 請改用私有子網路搭配 ALB。
- **以 root 身分執行容器並使用可變的 `latest` 標籤。** 請固定版本並使用不可變標籤。

## 考試重點

- 判斷工作負載是否適合使用容器，並比較 ECS 與 EKS。
- 若無需管理伺服器請選用 Fargate；若需特定控制或針對穩定負載最佳化成本，請選用 EC2。
- 說明如何遷移應用程式：將狀態外部化、建置映像至 ECR，並部署於負載平衡器後方。
- 套用任務角色與私有網路設定以確保安全性。
- 透過佇列、事件與負載平衡器連接容器以實現鬆散耦合。

## 總結

- 容器將應用程式封裝以實現一致、快速且高密度的部署，並適合微服務架構。
- ECR 儲存映像。ECS 是 AWS 原生的協調編排工具。EKS 執行受管 Kubernetes。
- Fargate 免除了節點管理作業。EC2 容量則提供控制權與成本選項。
- 遷移意味著在容器化之前先將狀態與組態外部化。
- 任務角色與私有子網路可保護容器安全。
- 不可變映像支援安全的版本推出與回復。
