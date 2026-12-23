---
id: saa-l-3.1
exam: saa-c03
lang: zh-hant
title: "高效能區塊與檔案儲存：EBS、執行個體儲存體、EFS 與 FSx"
summary: "依據效能需求搭配區塊與檔案儲存：EBS 磁碟區類型、執行個體儲存體、EFS 吞吐量模式與 FSx 系列。"
---

## 情境

某交易分析公司在 EC2 上執行 PostgreSQL 資料庫，需要穩定且極低延遲的磁碟 I/O。其批次作業會循序寫入大型日誌檔。位於三個 AZ 的 20 台應用程式伺服器需要一個共用目錄來存放報表，而 Windows 團隊則需要一個具備 Active Directory 權限的 SMB 檔案共用。單一的「快速磁碟」答案無法滿足這四項需求，您必須為每一項選擇合適的儲存類型。

## 核心知識

### 決定選擇的效能特徵

儲存效能包含幾個維度：**IOPS**（每秒操作次數，對資料庫等小型隨機讀寫至關重要）、**吞吐量**（MB/s，對日誌與分析等大型循序傳輸非常重要）、**延遲**（每次操作的時間）與**擴展性**（容量可達多大以及可支援多少用戶端）。存取類型也很關鍵：區塊（單一主機、原始磁碟區）、檔案（共用、POSIX 或 SMB 語意）與物件（HTTP，將在下一課說明）。

### Amazon EBS

單一 AZ EBS 磁碟區在該 AZ 內複寫資料。支援的 gp3 和 io2 Multi-AZ 磁碟區會將資料同步複寫到待命 AZ。待命複本在容錯移轉後才能讀寫。

| 類型 | 介質 | 優勢 | 用途 |
|---|---|---|---|
| gp3 | SSD | 基準 3,000 IOPS 與 125 MiB/s，IOPS 與吞吐量可獨立於容量外進行設定。 在 AWS 區域，符合磁碟區容量和佈建條件時最高可達 80,000 IOPS 和 2,000 MiB/s。Outposts 有個別限制。 | 大多數工作負載的預設選擇、開機磁碟區 |
| gp2 | SSD | IOPS 與容量掛鉤（高載點數），較舊世代 | 舊版磁碟區，建議遷移至 gp3 |
| io2 Block Express | SSD | 相容的 Nitro 執行個體可依設定支援最高 256,000 IOPS 和 4,000 MiB/s | 需要持續高 IOPS 的關鍵資料庫 |
| io1 | SSD | 佈建 IOPS，較舊世代 | 舊版磁碟區 |
| st1 | HDD | 低成本、針對吞吐量最佳化 | 大數據、日誌處理、循序存取 |
| sc1 | HDD | 最低成本的冷儲存 HDD | 不常存取、大型循序資料 |

經驗法則：除非您能明確證明需要超過 gp3 的最大 IOPS 或需要 Multi-Attach，否則請選擇 gp3，有上述需求時再選擇 io2。串流循序工作負載請選擇 st1，而 sc1 僅用於冷資料。HDD 磁碟區無法作為開機磁碟區。效能同時也受限於**執行個體**：EC2 執行個體本身有其 EBS 頻寬與 IOPS 上限，因此在小型執行個體上配置高速磁碟區會造成浪費。**EBS 最佳化**執行個體提供專屬頻寬。您可以在執行中的磁碟區上直接修改類型、大小與 IOPS（Elastic Volumes）。io1 與 io2 上的**Multi-Attach** 可讓同一 AZ 內的多個 Nitro 執行個體連結同一個磁碟區，適用於叢集應用程式。快照為增量備份，而**快速快照還原**可消除從快照建立磁碟區時的首次存取延遲。

### EC2 執行個體儲存體

執行個體儲存體是實體連接至主機的磁碟。它免費提供極高的 IOPS 與吞吐量（在儲存最佳化執行個體上為 NVMe SSD），但資料屬於**暫時性**：若執行個體停止、休眠或硬體故障，資料將會遺失。請將其用於快取、緩衝區、暫存空間，以及像 Cassandra 或 Kafka 這類應用程式本身能容忍節點遺失的複寫資料存放區。切勿將其作為重要資料的唯一複本。

### Amazon EFS

Amazon EFS 是一種適用於 Linux 的全受管彈性 NFS 檔案系統，可由跨多個 AZ 的數千個用戶端共用。它會自動擴展與縮減容量。主要選項包括：

- **吞吐量模式**：**Elastic**（隨工作負載自動擴展吞吐量，建議作為尖峰或不可預測模式的預設選項）、**Provisioned**（獨立於資料大小之外設定固定吞吐量）與 **Bursting**（吞吐量隨儲存的資料量擴展）。
- **效能模式**：General Purpose（最低延遲，建議使用）與 Max I/O（適用於高度平行工作負載，見於較舊的組態）。
- **儲存類別**：Standard、Standard-IA、Archive 與 One Zone 變體，並可搭配生命週期管理搬移冷檔案。
- 在每個 AZ 建立掛載目標並設定安全群組後，透過 TLS 使用 `efs` 掛載協助程式進行掛載。

EFS 可搭配 EC2、ECS 與 EKS 上的容器以及 Lambda 使用。由於其單次操作延遲高於 EBS，在 EFS 上執行資料庫引擎通常不是好選擇。

### Amazon FSx

FSx 提供基於熱門技術建構的全受管檔案系統：

| 服務 | 通訊協定與功能 | 適用時機 |
|---|---|---|
| FSx for Windows File Server | SMB、Active Directory、DFS、Windows ACL、Multi-AZ | Windows 應用程式、使用者檔案共用、SQL Server 共用儲存 |
| FSx for Lustre | 平行檔案系統、亞毫秒級延遲、每秒數百 GB 吞吐量、連結至 S3 | HPC、機器學習、媒體算圖 |
| FSx for NetApp ONTAP | NFS、SMB、iSCSI、快照、複製、分層 | 遷移 NetApp 工作負載、多通訊協定需求 |
| FSx for OpenZFS | NFS、快照、複製、低延遲 | 遷移 ZFS 或 Linux 檔案伺服器 |

### 選型指南

| 需求 | 選擇 |
|---|---|
| 開機磁碟區、一般資料庫 | EBS gp3 |
| 最高持續 IOPS、關鍵任務資料庫 | EBS io2 |
| 低成本的大型循序吞吐量 | EBS st1 |
| 極快速的臨時暫存空間 | 執行個體儲存體 |
| 跨 AZ 的共用 Linux 檔案系統 | EFS |
| 搭配 AD 的 Windows SMB | FSx for Windows File Server |
| 與 S3 連結的 HPC 暫存空間 | FSx for Lustre |
| 來自 NetApp 的混合式 NFS、SMB 與 iSCSI | FSx for ONTAP |

## 實務運作方式

針對該分析公司的設計如下：

1. 將 PostgreSQL 資料放在依工作集大小調整的 io2 磁碟區上，佈建 20,000 IOPS，並搭配 EBS 上限高於該數值的 EBS 最佳化執行個體。將 WAL 放在獨立的 gp3 磁碟區上。
2. 由於批次日誌屬於大型循序寫入，將其放在附加至批次處理執行個體的 st1 磁碟區上。
3. 建立具備 Elastic 吞吐量的 EFS 檔案系統，並在三個 AZ 中建立掛載目標。將其掛載至所有 20 台伺服器以共用報表。
4. 建立已加入公司 Active Directory 的 FSx for Windows File Server Multi-AZ 檔案系統，以提供 SMB 共用。
5. 在快取節點上使用執行個體儲存體存放臨時查詢結果，發生故障時再從資料庫重建即可。

```bash
aws ec2 create-volume --availability-zone eu-west-1a --volume-type io2 --size 500 --iops 20000 --encrypted
aws ec2 modify-volume --volume-id vol-0abc1234 --volume-type gp3 --iops 6000 --throughput 250
sudo mount -t efs -o tls fs-0123456789abcdef0:/ /mnt/reports
```

使用符合應用程式區塊大小與佇列深度的工具（例如 `fio`）進行基準測試，並觀察 CloudWatch 指標 `VolumeQueueLength` 與 `BurstBalance`（適用於 gp2 與 HDD）以掌握飽和狀態。

## 常見誤區

- **購買超出執行個體負荷能力的 IOPS。** 請務必檢查執行個體的 EBS 上限。
- **將 EFS 用於交易型資料庫。** 每次操作的延遲過高。
- **將重要資料存放在執行個體儲存體上。** 資料會隨執行個體消失。
- **將 HDD 用於隨機 I/O。** st1 與 sc1 是專為循序吞吐量設計的。
- **出於習慣繼續使用 gp2。** gp3 通常更便宜且效能更可預測。
- **單一 AZ 的思維。** 單一 AZ EBS 磁碟區在該 AZ 內複寫資料。支援的 gp3 和 io2 Multi-AZ 磁碟區會將資料同步複寫到待命 AZ。待命複本在容錯移轉後才能讀寫。 若需要跨 AZ 同時共用檔案，請評估 EFS 或 FSx。

## 考試重點

- 根據 IOPS、吞吐量、延遲與成本需求選擇 EBS 磁碟區類型。
- 判斷何時適合使用執行個體儲存體、EFS、FSx for Windows 或 FSx for Lustre。
- 了解 EBS 只能附加至單一 AZ 的限制，以及執行個體的效能上限。
- 為突發性工作負載選擇適當的 EFS 吞吐量模式（Elastic）。
- 辨識能夠擴展以滿足未來需求的儲存服務。

## 總結

- gp3 是預設的 SSD，io2 適用於持續的高 IOPS，st1 與 sc1 則適用於循序與冷資料。
- 執行個體儲存體速度極快但屬於暫時性。
- EFS 是共用的彈性 NFS 系統。FSx 則涵蓋 Windows、Lustre、ONTAP 與 OpenZFS 需求。
- 執行個體上限會限制 EBS 的實際效能。
- 若需要跨 AZ 同時共用檔案，請評估 EFS 或 FSx。
- 根據存取模式選擇合適的儲存類型，然後進行量測。
