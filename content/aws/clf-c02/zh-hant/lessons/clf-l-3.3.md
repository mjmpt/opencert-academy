---
id: clf-l-3.3
exam: clf-c02
lang: zh-hant
title: "AWS 上的運算服務：EC2、容器、Lambda、Auto Scaling 與負載平衡器"
summary: "EC2 執行個體系列、何時使用容器或無伺服器架構、Auto Scaling 與 Elastic Load Balancing 如何協同運作，以及較簡單的平台選項。"
---

## 情境

某家媒體公司在老舊伺服器上執行三種工作負載。網頁前端的流量每天午餐時段會增加為三倍，夜間則幾乎歸零。每晚的影片轉碼工作需要強大的 CPU，約持續兩小時。另有一小段程式碼負責調整編輯人員上傳的每張圖片大小，每天執行數百次。這些伺服器即將汰換，架構師收到一張工單：「為每個工作負載選出合適的 AWS 運算選項，並讓網頁前端在伺服器故障時仍能運作，而且不需要有人被叫醒處理。」

## 核心知識

### Amazon EC2

**Amazon Elastic Compute Cloud（Amazon EC2）**提供稱為**執行個體（instance）**的虛擬伺服器。您要選擇包含作業系統的**Amazon Machine Image（AMI）**、包含 CPU 與記憶體的**執行個體類型**、儲存空間、網路，以及安全群組。作業系統與其上的所有內容都由您自行管理。EC2 適用於需要完整控制權、特定作業系統，或需要伺服器環境的軟體。

### 執行個體系列

執行個體類型會依擅長的項目分成不同系列。

| 系列 | 優勢 | 典型工作負載 |
|---|---|---|
| **一般用途** | CPU、記憶體與網路的平衡 | 網頁伺服器、小型資料庫、開發環境 |
| **運算最佳化** | 高 CPU 效能 | 批次處理、影片編碼、遊戲伺服器、科學模擬 |
| **記憶體最佳化** | 大容量記憶體，用於保存在記憶體中的資料集 | 記憶體內資料庫、即時大數據分析 |
| **儲存最佳化** | 高速、高輸入輸出的本機磁碟 | 資料倉儲、日誌處理、大型交易型資料庫 |
| **加速運算** | GPU 或其他硬體加速器 | 機器學習、圖形轉譯、影片處理 |

轉碼工作適合運算最佳化的執行個體。網頁前端則適合一般用途的執行個體。

### 容器

容器會把應用程式與其函式庫一起打包，讓它在任何地方都以相同方式執行。AWS 提供以下服務：

- **Amazon Elastic Container Service（Amazon ECS）**：AWS 自家的容器編排服務。
- **Amazon Elastic Kubernetes Service（Amazon EKS）**：受管的 Kubernetes，適合已經在使用 Kubernetes，或想要其生態系統的團隊。
- **AWS Fargate**：適用於 ECS 與 EKS 的無伺服器容器運算引擎。您為每個任務定義 CPU 與記憶體，不需要管理底層的 EC2 執行個體。
- **Amazon Elastic Container Registry（Amazon ECR）**：儲存容器映像檔。

搭配 ECS 或 EKS 時，您可以在自己管理的 EC2 執行個體上執行容器，也可以在 Fargate 上執行，由 AWS 管理伺服器。

### 無伺服器運算：AWS Lambda

**AWS Lambda** 不需要佈建或管理伺服器，就能執行您的程式碼。當事件發生時函式就會啟動，例如上傳檔案到 S3、API 呼叫或排程。Lambda 會以平行執行更多副本來擴展，您只需為請求次數與實際使用的運算時間付費。隨需 Lambda Event Functions 單次呼叫最長 30 分鐘。Lambda Managed Instances 的非同步呼叫和符合條件的 event source mapping 最長支援 90 分鐘，Amazon MQ 和 Amazon DocumentDB 的映射不適用此延長上限。同步呼叫最長 30 分鐘。圖片縮放程式碼就是典型的 Lambda 案例：它每天執行數百次，此處隨需函式依請求量和執行時間計費。

### 比較運算選項

| 選項 | 由您管理的部分 | 擴展方式 | 最適合 |
|---|---|---|---|
| **EC2** | 作業系統、修補程式、執行環境、應用程式 | Auto Scaling 群組 | 完整控制、長時間運行的伺服器 |
| **EC2 上的 ECS 或 EKS** | 執行個體與容器 | 叢集與服務擴展 | 需要控制主機的容器 |
| **Fargate** | 僅容器 | 以任務為單位 | 不想管理伺服器的容器 |
| **Lambda** | 僅程式碼 | 自動，依請求擴展 | 短時間、由事件觸發的任務 |

### Amazon EC2 Auto Scaling

**Auto Scaling 群組**會維持固定數量的健康執行個體持續運行。您要設定最小值、最大值與期望容量。若某個執行個體未通過健康檢查，群組會將它替換掉。**擴展政策**會新增或移除執行個體，例如讓平均 CPU 維持在 50% 左右。**啟動範本**則告訴群組要使用哪個 AMI、執行個體類型與安全群組。

### Elastic Load Balancing

**Elastic Load Balancing（ELB）**會將進入的流量分散到多個可用區中健康的目標上。

| 負載平衡器 | 層級 | 用途 |
|---|---|---|
| **Application Load Balancer** | HTTP 與 HTTPS（第 7 層） | 網頁應用程式；依路徑或主機名稱路由 |
| **Network Load Balancer** | TCP 與 UDP（第 4 層） | 極高效能、靜態 IP、非 HTTP 通訊協定 |
| **Gateway Load Balancer** | 將網路流量導向設備 | 第三方防火牆與檢測工具 |

Auto Scaling 與 ELB 是一組搭配使用的服務：群組負責新增與替換執行個體，負載平衡器則只把流量送到健康的執行個體。

### 較簡單的平台選項

- **AWS Elastic Beanstalk**：您上傳應用程式碼，它會替您佈建並管理執行個體、負載平衡器與 Auto Scaling。您仍然可以查看並變更底層資源。
- **Amazon Lightsail**：以固定月費方案提供的簡易虛擬伺服器，適合小型網站與簡單應用程式。
- **AWS Batch**：以任何規模執行批次運算工作，並替您管理運算資源。

## 實務運作方式

架構師撰寫運算規劃。

```text
工作負載            選擇                                  原因
網頁前端            Auto Scaling 群組中的一般用途 EC2     午餐時段尖峰，必須能承受
                    執行個體，最小 2、最大 10，           單一執行個體或可用區故障，
                    位於 Application Load Balancer 後方
影片轉碼            EC2 運算最佳化，依排程啟動，          每晚兩小時的高 CPU 負載
                    工作完成後終止
圖片縮放            由 S3 上傳觸發的 AWS Lambda           短暫、事件驅動，大部分時間閒置
```

### 建置網頁層

1. 使用網頁 AMI、一般用途的執行個體類型與網頁安全群組，建立啟動範本。
2. 跨兩個可用區建立 Auto Scaling 群組，最小值為 2，期望值為 2，最大值為 10。
3. 新增目標追蹤政策：讓平均 CPU 維持在 50%。
4. 在公有子網路中建立 Application Load Balancer，並連接群組的目標群組。

```text
aws autoscaling create-auto-scaling-group --auto-scaling-group-name web-asg --launch-template LaunchTemplateName=web-lt --min-size 2 --max-size 10 --desired-capacity 2 --vpc-zone-identifier "subnet-0aa1,subnet-0bb2" --target-group-arns arn:aws:elasticloadbalancing:eu-west-1:111122223333:targetgroup/web-tg/0123456789abcdef
```

午餐時段 CPU 升高時，政策會新增執行個體，而每個新執行個體通過健康檢查後，負載平衡器就會開始把流量送過去。到了夜間，群組會縮減回兩個執行個體。若某個執行個體故障，群組會將它替換，而且不需要有人被叫醒處理。

### 圖片函式

Lambda 函式透過 S3 事件通知連接到上傳儲存貯體。每次上傳都會執行一次函式。沒有需要修補的伺服器，每月成本只是數百次短時間呼叫的費用。

## 常見誤區

- **在永遠開機的 EC2 執行個體上執行短時間、由事件觸發的程式碼。** AWS 管理 Lambda 伺服器。啟用 Provisioned Concurrency 會另外計費。
- **在單次呼叫中執行兩小時的視訊轉碼。** 改用 EC2、Fargate、AWS Batch，或把工作拆開。
- **混淆 Auto Scaling 與負載平衡。** Auto Scaling 會改變執行個體的數量，ELB 則把流量分散到這些執行個體上。
- **以為 Fargate 是獨立的容器編排工具。** Fargate 是 ECS 與 EKS 的無伺服器運算引擎。
- **把所有執行個體放在同一個可用區。** 為了高可用性，應將 Auto Scaling 群組分散到至少兩個可用區。

## 考試重點

- 將工作負載對應到適當的 EC2 執行個體系列。
- 針對描述的需求，在 EC2、EC2 上的 ECS 或 EKS 容器、Fargate 與 Lambda 之間做選擇。
- 說明 Auto Scaling 群組如何提供彈性，並替換故障的執行個體。
- 描述 Elastic Load Balancing 的功能，以及何時使用 Application Load Balancer 或 Network Load Balancer。
- 認出 Elastic Beanstalk 與 Lightsail 是執行應用程式較簡單的方式。

## 總結

- EC2 提供虛擬伺服器，並依系列分類：一般用途、運算、記憶體、儲存與加速運算。
- ECS 與 EKS 執行容器；Fargate 則在不需管理伺服器的情況下執行容器。
- Lambda 執行由事件觸發的程式碼。請確認所用呼叫類型的執行時間上限。
- Auto Scaling 調整並修復執行個體數量；ELB 則把流量分散到健康的目標上。
- 若不需要完整控制權，Elastic Beanstalk 與 Lightsail 可以簡化應用程式的執行。
