---
id: saa-l-3.1
exam: saa-c03
exam_version: "exam guide revision 1.1 (2026-10-29)"
objective_ids: [saa-3.1]
lang: zh-hant
title: "高效能區塊與檔案儲存: EBS、instance store、EFS 與 FSx"
summary: "在選擇區塊儲存或檔案儲存前，先拆分 IOPS、輸送量、延遲、共用與故障需求。"
origin: ai-draft
sources:
  - url: https://docs.aws.amazon.com/ebs/latest/userguide/ebs-volume-types.html
    title: "Amazon EBS volume types"
    checked: 2026-12-23
    expect: ["80,000", "256,000", "st1", "sc1"]
  - url: https://docs.aws.amazon.com/ebs/latest/userguide/general-purpose.html
    title: "Amazon EBS General Purpose SSD volumes"
    checked: 2026-12-23
    expect: ["125 mib/s", "500 iops per gib"]
  - url: https://docs.aws.amazon.com/ebs/latest/userguide/provisioned-iops.html
    title: "Amazon EBS Provisioned IOPS SSD volumes"
    checked: 2026-12-23
    expect: ["block express", "april 30, 2025"]
  - url: https://docs.aws.amazon.com/ebs/latest/userguide/ebs-multi-az-volumes.html
    title: "Amazon EBS Multi-AZ volumes"
    checked: 2026-12-23
    expect: ["standby replica", "synchronously replicates"]
  - url: https://docs.aws.amazon.com/cli/latest/reference/ec2/describe-volumes.html
    title: "AWS CLI reference: ec2 describe-volumes"
    checked: 2026-12-23
    expect: ["volume-id", "throughput"]
  - url: https://docs.aws.amazon.com/AWSEC2/latest/UserGuide/InstanceStorage.html
    title: "Amazon EC2 instance store"
    checked: 2026-12-23
    expect: ["instance store", "temporary"]
  - url: https://docs.aws.amazon.com/efs/latest/ug/performance.html
    title: "Amazon EFS performance"
    checked: 2026-12-23
    expect: ["elastic", "provisioned", "bursting"]
  - url: https://docs.aws.amazon.com/fsx/latest/WindowsGuide/what-is.html
    title: "What is Amazon FSx for Windows File Server?"
    checked: 2026-12-23
    expect: ["smb", "active directory"]
  - url: https://docs.aws.amazon.com/fsx/latest/LustreGuide/what-is.html
    title: "What is Amazon FSx for Lustre?"
    checked: 2026-12-23
    expect: ["lustre", "amazon s3"]
review:
  expert: { by: "", date: "" }
  second: { by: "", date: "" }
status: draft
---

:::brief 團隊提出了四項不同的儲存需求
一家分析公司在 EC2 上執行 PostgreSQL 資料庫，其小隨機寫入要求在尖峰期保持穩定延遲。批次工作程序需要針對大型循序檔案的高輸送量。多個 AZ 中的 Linux 應用程式伺服器需要並行掛載一個報告目錄。Windows 團隊需要由 Active Directory 控制的 SMB 存取。採購單將四者統稱為高速儲存，但變更工單需要為每項工作負載定義獨立的效能與存取目標。
:::

## 定義效能單位與共用模型

IOPS 統計每秒操作數，輸送量衡量每秒位元組數，延遲衡量單次操作耗時。若應用程式以平均 16 KiB 大小發出每秒 18,000 次操作，在該簡化負載下頻寬約為 281 MiB/s。觸及任一上限都可能導致完成操作數低於預期，因此需同時核對兩者。請求大小不同時，相同操作數搬運的資料量也不同。請量測讀寫比例、佇列深度與百分位延遲。

區塊裝置向作業系統呈現一個磁碟區，檔案服務則透過 NFS 或 SMB 等通訊協定公開共用路徑。請判斷不同機器上的程序是否需要對同一目錄進行並行讀寫。掛載區塊磁碟區並不會產生共用檔案語意；即使支援共用區塊裝置的叢集系統也需要相應的協調機制。

| 工作負載 | 候選方案 | 團隊應測試的內容 |
|---|---|---|
| EC2 開機磁碟或通用區塊負載 | EBS gp3 | 磁碟區與執行個體的 IOPS 與輸送量上限 |
| 對延遲要求嚴格的持續交易 I/O | 相容執行個體上的 EBS io2 Block Express | 測試佇列深度下的寫入延遲與輸送量 |
| EBS 上的大型循序檔案 | 輸送特徵符合時的 EBS st1 | 包含突發餘額在內的全程效能 |
| 可重新產生的暫時工作空間 | EC2 instance store | 重建時間及節點消失時的行為 |
| 跨 AZ 並行存取 Linux 報告目錄 | Regional Amazon EFS | NFS 掛載、操作延遲與輸送模式 |
| 使用目錄身分共用檔案的 Windows 使用者 | Amazon FSx for Windows File Server | SMB 路徑、Active Directory 權限與可用性 |
| 帶 Lustre 介面與 S3 整合的分散式運算 | Amazon FSx for Lustre | 平行處理輸送量及輸出持久化方式 |

## 將 EBS 組態與真實執行個體上限比較

[EBS gp3 參考](https://docs.aws.amazon.com/ebs/latest/userguide/general-purpose.html) 列出 3,000 基準 IOPS 與 125 MiB/s 基準輸送量。在磁碟區大小充足且符合佈建比例時，目前 AWS 區域上限可達 80,000 IOPS 與 2,000 MiB/s。AWS Outposts 適用單獨上限。提高佈建效能獨立於擴大邏輯磁碟（受上述上限約束）。例如按每 GiB 500 IOPS 計算，要達到 80,000 IOPS 上限至少需要 160 GiB 容量。

AWS 文件說明所有 io2 磁碟區（含較早建立的磁碟區）皆使用 Block Express 架構。在相容的 Nitro 執行個體上，io2 在文件條件下最高可支援 256,000 IOPS 與 4,000 MiB/s。[EBS 磁碟區類型表](https://docs.aws.amazon.com/ebs/latest/userguide/ebs-volume-types.html) 也區分了較舊的 gp2 與 io1 上限。設計時請納入執行個體頻寬與 IOPS 上限，只提高磁碟區佈建無法讓小執行個體突破其 EBS 上限。

單 AZ 磁碟區在其 AZ 內備援儲存。在受支援處，gp3 與 io2 Multi-AZ 磁碟區可同步複寫至獨立的待命 AZ。容錯移轉前待命複本不可讀寫。請在待命 AZ 佈建並演練應用程式與執行個體復原路徑，同時量測跨 AZ 複寫帶來的寫入延遲。

## 檢查測試所用的 EBS 組態

參照 [AWS CLI describe-volumes 範例](https://docs.aws.amazon.com/cli/latest/reference/ec2/describe-volumes.html#examples)，此唯讀命令直接使用磁碟區 ID 檢視佈建的 IOPS、輸送量與掛載可用區域。請替換為沙盒資源 ID 與區域。

```bash
aws ec2 describe-volumes --region eu-west-1 \
  --volume-ids vol-0123456789abcdef0 \
  --query 'Volumes[0].{Type:VolumeType,SizeGiB:Size,IOPS:Iops,ThroughputMiBs:Throughput,AZ:AvailabilityZone}' \
  --output json
```

以下模擬 gp3 組態展示了一個刻意佈建不足的例子：若應用程式需要 18,000 IOPS 與約 281 MiB/s，實際負載已同時超出兩項佈建值。

```json
{"Type": "gp3", "SizeGiB": 256, "IOPS": 12000, "ThroughputMiBs": 250, "AZ": "eu-west-1a"}
```

為 io2 付費前，請用相同代表性測試比對合理規格的 gp3 與 io2。在暫時磁碟區上使用真實讀寫比例測試，記錄百分位延遲、操作數、頻寬與 EC2 執行個體類型，並同時啟用其他掛載磁碟區以觀察執行個體層級爭用。

對於串流讀寫大區塊的批次處理，請記錄整個輸入的持續輸送而非尖峰那一分鐘。一小時讀取 1,024 GiB 光讀取就需平均約 291 MiB/s。若讀寫共用同一路徑，還需疊加寫入量並為應用程式處理留出時間。同時比對預熱檔案快取後以及資料規模足夠大時顯露的較慢儲存表現。

## 驗證檔案路徑與故障行為

對於 Linux 報告目錄，請在每個有用戶端的 AZ 放置 Regional Amazon EFS 掛載目標。活動波動且希望輸送量隨需求變化時選擇 Elastic 輸送模式，或依維運模型評估 Provisioned 或 Bursting。從兩個不同子網路掛載目錄，使用應用程式身分驗證讀寫。若用戶端為 Windows 且使用 Active Directory，請透過 FSx for Windows File Server 測試預期 SMB 存取。

記錄開啟報告與讀取內容的時間。大檔案傳輸衡量輸送量，而列出並開啟大量小報告同樣考驗中繼資料操作。

instance store 是掛接在主機上的暫時區塊裝置。當應用程式能從持久輸入重建輸出時適合作為暫存空間；若節點可能提前消失且業務需要中間狀態，只在任務結束時定時複製並不夠，請使用持久儲存上的應用程式層級檢查點。對於需要高輸送平行檔案系統並關聯 S3 資料的分散式作業，請依預期用戶端數量評估 FSx for Lustre。

:::exam-lens 將 I/O 與存取需求對應至儲存類型
分別核對磁碟區與執行個體上的 IOPS、輸送量與延遲。區塊裝置選區塊儲存，用戶端需並行存取共用檔案時選 EFS 或合適的 FSx 服務。將 AZ 韌性與並行存取及時間點復原分開驗證。
:::
