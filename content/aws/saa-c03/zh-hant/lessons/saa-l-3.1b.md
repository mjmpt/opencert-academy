---
id: saa-l-3.1b
exam: saa-c03
lang: zh-hant
title: "S3 效能、混合儲存與資料傳輸：Storage Gateway、DataSync 與 Transfer Family"
summary: "充分發揮 Amazon S3 的效能，並透過 AWS Storage Gateway、DataSync 與 Transfer Family 連接內部部署環境。"
---

## 情境

某電影工作室將原始素材保存在內部部署環境，並在 AWS 中進行算圖。剪輯師需要從背後由雲端儲存支撐的本機檔案共用中開啟檔案；位於其他洲的遠端攝影團隊上傳速度緩慢；而合作夥伴每天透過 SFTP 將批次檔案傳送至工作室不想再維護修補的伺服器。此外，未來幾個月內還必須將 10 PB 的封存素材遷移至 S3。您必須為每個資料流選擇合適的服務。

## 核心知識

### S3 的擴展方式

Amazon S3 在儲存貯體中儲存物件（每個最高 5 TB）。它依據**前綴**（物件名稱之前的鍵部分）來擴展請求速率。應用程式每個前綴每秒可達成數千個請求，並可將請求分散至多個前綴以提高總量，因此擁有大量前綴的資料湖能達到極高的聚合速率。S3 對於寫入後讀取以及列出操作皆提供強一致性。您不再需要為了效能而使用隨機的鍵前綴，但合理的分區（依日期或租戶）仍有助於平行存取。

效能最佳化技術：

- **分段上傳**會將大型物件分割（建議超過 100 MB 使用，超過 5 GB 則必須使用）並平行上傳各個分段，且僅需重試失敗的分段。
- **位元組範圍擷取**可平行下載物件的多個部分，或僅下載所需的標頭。
- **S3 Transfer Acceleration** 會將上傳流量導向最近的 CloudFront 邊緣節點，再經由 AWS 骨幹網路傳輸，有助於長距離傳輸至單一儲存貯體。此功能需額外收費，並依儲存貯體個別啟用。
- **平行處理與基於 AWS CRT 的用戶端**會使用多個連線來打滿網路頻寬。
- **S3 Select 與 Athena** 僅從物件中擷取所需的資料。
- **CloudFront** 可將物件快取在距離讀取者較近的位置。
- **S3 Express One Zone** 是針對延遲敏感工作負載設計的高效能單一 AZ 儲存類別，使用目錄儲存貯體提供個位數毫秒級的存取。
- **Mountpoint for Amazon S3** 可將儲存貯體呈現為本機檔案系統，適用於 Linux 上的大量讀取工作負載。

### 使用 AWS Storage Gateway 的混合儲存

Storage Gateway 透過本機設備（虛擬機器、硬體設備）或 EC2 上的執行個體，將內部部署應用程式連接至雲端儲存。閘道類型如下：

| 閘道類型 | 呈現介面 | 背後儲存 | 用途 |
|---|---|---|---|
| S3 File Gateway | NFS 或 SMB 共用 | S3 物件，搭配本機快取 | 檔案共用、備份、資料湖擷取 |
| Volume Gateway | iSCSI 磁碟區 | 快取磁碟區或預存磁碟區，並於 S3 儲存 EBS 快照 | 區塊儲存備份、災難復原 |
| Tape Gateway | 虛擬磁帶櫃 | S3 與 Glacier | 取代實體磁帶備份 |

本機快取會將最近使用的資料保留在內部部署端，以實現低延遲。當應用程式持續在內部部署端執行，且需要與 AWS 儲存維持持續連線時，請使用 Storage Gateway。

### AWS DataSync

DataSync 是一項受管資料傳輸服務，用於在內部部署儲存（NFS、SMB、HDFS、物件儲存）、其他雲端與 AWS 儲存（S3、EFS、FSx）之間移動大量資料。位於來源端的軟體**代理程式**會讀取資料，而 DataSync 則負責處理排程、平行傳輸、傳輸中加密、完整性檢查與頻寬節流。它比臨時手動複製工具更快，適用於一次性遷移與定期複寫。它也能在 AWS 儲存服務之間進行傳輸。

### AWS Transfer Family

Transfer Family 提供受管的 **SFTP、FTPS、FTP 與 AS2** 端點，將資料直接儲存在 S3 或 EFS 中。合作夥伴可繼續使用現有的用戶端，而工作室也能移除原本的伺服器。驗證可使用服務受管使用者、Active Directory，或透過 API Gateway 與 Lambda 整合的自訂身分識別提供者。它支援 VPC 端點以及搭配 Elastic IP 的固定 IP 位址。

### AWS Snow Family

面對極大型資料集或網路連線品質不佳的情況，系統會將 AWS Snowball Edge 裝置寄送給您，由您載入資料後再寄回。這項決策取決於計算：比較資料集大小與可用頻寬。透過 1 Gbps 連線傳輸 10 PB 需要數年時間，而使用 Snowball Edge 裝置或 Direct Connect 連線則可在數個月內完成。

### 選型指南

| 需求 | 服務 |
|---|---|
| 背後由雲端儲存支撐且具快取的本機共用 | Storage Gateway（S3 File Gateway） |
| 一次性或排程批次複製至 S3、EFS 或 FSx | DataSync |
| 使用 SFTP 或 FTP 的合作夥伴 | Transfer Family |
| 網路頻寬不足下的 PB 級資料 | Snowball Edge |
| 更快速的長距離上傳至單一儲存貯體 | S3 Transfer Acceleration |
| 需要低延遲的即時應用程式存取 | S3 Express One Zone、EBS 或 FSx |

## 實務運作方式

針對該工作室的設計如下：

1. 在內部部署環境部署具備 2 TB 快取磁碟的 S3 File Gateway 虛擬機器。剪輯師掛載 SMB 共用，檔案即會作為物件出現在 S3 中供算圖叢集使用。
2. 在上傳儲存貯體上啟用 Transfer Acceleration，並讓遠端攝影團隊使用加速端點搭配分段上傳。
3. 建立配備 VPC 端點、Elastic IP 與服務受管使用者的 Transfer Family SFTP 伺服器，並將該使用者對應至 S3 中供合作夥伴使用的資料夾。
4. 訂購 Snowball Edge 裝置處理前 6 PB 資料，並透過 Direct Connect 使用 DataSync 傳輸剩餘資料與後續的增量變更。

```bash
aws s3 cp footage.mov s3://studio-uploads/ --endpoint-url https://studio-uploads.s3-accelerate.amazonaws.com
aws datasync create-task --source-location-arn arn:aws:datasync:eu-west-1:111122223333:location/loc-0src \
  --destination-location-arn arn:aws:datasync:eu-west-1:111122223333:location/loc-0dst \
  --name archive-to-s3 --options VerifyMode=ONLY_FILES_TRANSFERRED,BytesPerSecond=-1
```

在訂購裝置之前請先進行計算：以有效頻寬 800 Mbps 傳輸 10 PB，約為 10 x 10^15 x 8 位元除以每秒 8 x 10^8 位元，大約需要 1 x 10^8 秒，相當於三年以上。這就是為什麼大量資料會選擇實體傳輸的原因。

## 常見誤區

- **對大型檔案使用單執行緒上傳。** 請改用分段上傳與平行處理。
- **為同一區域的用戶端啟用 Transfer Acceleration。** 它僅在長距離傳輸時有效，且會產生額外費用。
- **將 Storage Gateway 用於一次性遷移。** DataSync 或 Snowball 才是遷移工具。
- **將 S3 當作具備 POSIX 鎖定機制的檔案系統使用。** 需要此功能時請使用 EFS 或 FSx。
- **自行維護 SFTP 伺服器。** Transfer Family 可免除修補作業並支援自動擴展。
- **忽略網路數學計算。** 資料集大小除以實際頻寬，決定了是否需要實體傳輸。

## 考試重點

- 依據情境選擇 Storage Gateway、DataSync、Transfer Family、Snowball 或 Transfer Acceleration。
- 應用 S3 效能最佳化技術：分段上傳、平行請求、位元組範圍擷取、前綴設計。
- 為檔案、區塊與磁帶用途挑選混合儲存解決方案。
- 判斷能隨未來需求擴展的 S3 儲存架構。
- 計算傳輸時間，以決定採用網路傳輸或實體傳輸。

## 總結

- S3 透過前綴與平行處理進行擴展。分段上傳與 Transfer Acceleration 可加速大型與遠距離上傳。
- Storage Gateway 透過本機快取維持內部部署端對雲端儲存的存取。
- DataSync 透過平行處理、完整性檢查與排程來搬移大型資料集。
- Transfer Family 提供受管的 SFTP、FTPS、FTP 與 AS2 服務至 S3 或 EFS。
- Snowball Edge 適合在網路頻寬受限時處理大量資料。
- 務必根據資料大小與實際頻寬進行估算。
