---
id: saa-l-2.2c
exam: saa-c03
exam_version: "exam guide revision 1.1 (2026-10-29)"
objective_ids: [saa-2.2]
lang: zh-hant
title: "具韌性的資料層: RDS Multi-AZ、Aurora、DynamoDB、S3 耐久性與 RDS Proxy"
summary: "選擇資料保護與容錯移轉選項，並驗證應用程式能重新連線並保護已認可訂單。"
origin: ai-draft
sources:
  - url: https://docs.aws.amazon.com/AmazonRDS/latest/UserGuide/Concepts.MultiAZ.html
    title: "Configuring and managing a Multi-AZ deployment for Amazon RDS"
    checked: 2026-12-23
    expect: ["multi-az", "standby"]
  - url: https://docs.aws.amazon.com/AmazonRDS/latest/AuroraUserGuide/Concepts.AuroraHighAvailability.html
    title: "High availability for Amazon Aurora"
    checked: 2026-12-23
    expect: ["six storage nodes", "replica"]
  - url: https://docs.aws.amazon.com/AmazonRDS/latest/AuroraUserGuide/Aurora.Overview.Endpoints.html
    title: "Amazon Aurora endpoint connections"
    checked: 2026-12-23
    expect: ["reader endpoint", "describe-db-clusters"]
  - url: https://docs.aws.amazon.com/AmazonRDS/latest/AuroraUserGuide/aurora-global-database.html
    title: "Using Amazon Aurora Global Database"
    checked: 2026-12-23
    expect: ["global database", "switchover"]
  - url: https://docs.aws.amazon.com/amazondynamodb/latest/developerguide/GlobalTables.html
    title: "DynamoDB global tables"
    checked: 2026-12-23
    expect: ["multi-region eventual consistency", "multi-region strong consistency"]
  - url: https://docs.aws.amazon.com/amazondynamodb/latest/developerguide/PointInTimeRecovery_Howitworks.html
    title: "Enable point-in-time recovery in DynamoDB"
    checked: 2026-12-23
    expect: ["recoveryperiodindays", "35 days"]
  - url: https://docs.aws.amazon.com/AmazonRDS/latest/UserGuide/rds-proxy.html
    title: "Amazon RDS Proxy"
    checked: 2026-12-23
    expect: ["rds proxy", "pinning"]
  - url: https://docs.aws.amazon.com/AmazonS3/latest/userguide/DataDurability.html
    title: "Data protection in Amazon S3"
    checked: 2026-12-23
    expect: ["99.999999999%", "availability"]
  - url: https://docs.aws.amazon.com/ebs/latest/userguide/ebs-multi-az-volumes.html
    title: "Amazon EBS Multi-AZ volumes"
    checked: 2026-12-23
    expect: ["standby replica", "synchronously replicates"]
review:
  expert: { by: "", date: "" }
  second: { by: "", date: "" }
status: draft
---

:::brief 資料庫重新啟動後訂單服務持續離線
一家零售商擁有無狀態 Web 層與單一 RDS for MySQL 資料庫。維護期間資料庫重新啟動，Web 伺服器同時開啟大量連線，結帳服務中斷 20 分鐘。團隊必須在保護已認可訂單的前提下縮短資料庫執行個體故障復原時間，並證明後續還原能從誤執行的批次更新中復原。
:::

## 為每個資料存放區指定復原需求

訂單資料列代表必須在資料庫主機故障後存活的交易。若客戶可以重新登入，工作階段可有不同的復原需求。發票物件需要持久保留，以及在維運人員覆寫後能擷取舊版本。為每類資料分別定義遺失與復原預期，便於將儲存原則與業務預期進行比較。

耐久性關注已存位元組是否存活，可用性關注請求發出時是否成功。Amazon S3 Standard 設計為每年 99.999999999% 耐久性與 99.99% 可用性，可承受整個 AZ 遺失。S3 One Zone-IA 僅在單一 AZ 內備援儲存，適合該 AZ 遺失後可重建的資料。對於發票歷程，請選擇符合 AZ 需求的儲存類別，若覆寫後需找回舊版則啟用 S3 Versioning。

掛載單 AZ EBS 磁碟區的 EC2 執行個體受該磁碟區所在 AZ 邊界限制。快照提供用於建立新磁碟區的復原點，但不會重播該時間點之後的訂單。受支援的 gp3 與 io2 Multi-AZ 磁碟區可同步複寫至待命 AZ。[EBS Multi-AZ 磁碟區指南](https://docs.aws.amazon.com/ebs/latest/userguide/ebs-multi-az-volumes.html) 說明如何容錯移轉磁碟區、掛載至待命執行個體並重新啟動應用程式。容錯移轉前待命複本不可讀寫。若多台執行個體需跨 AZ 即時共用檔案，請評估 Regional Amazon EFS 或與通訊協定相符的 Multi-AZ Amazon FSx 部署。

## 選擇資料庫配置與端點

RDS Multi-AZ 資料庫執行個體部署在另一 AZ 擁有一個同步待命執行個體，RDS 可容錯移轉至該執行個體。由於待命執行個體僅用於容錯移轉，應用程式讀取走主資料庫。若需從待命執行個體提供讀取，受支援引擎的 RDS Multi-AZ 資料庫叢集在三個 AZ 中提供一個寫入節點與兩個可讀取待命節點。選擇前請檢查引擎、版本與區域。非同步唯讀複本是另一種讀取卸載方式，具有自身的複寫延遲與升級行為。

即使 Aurora 叢集只有一個資料庫執行個體，也會跨多個 AZ 的儲存節點複寫叢集磁碟區。對於運算容錯移轉，請在與寫入節點不同的 AZ 放置 Aurora Replica。Aurora 可直接升級既有複本；若無複本則需新建替換執行個體，耗時較長。訂單寫入請使用叢集端點，它在升級後仍指向新寫入節點。容忍延遲的報表請使用讀取器端點。它將連線均衡至複本，因此保持單一持久連線的用戶端不應預期每筆查詢都切換至不同複本。

Aurora Global Database 為讀取與災難復原新增次要區域。從主要區域的複寫是非同步的。計畫性切換（switchover）與非計畫容錯移轉是不同操作。演練中請確認所選區域中最新復原的交易與恢復寫入所需時間。

## 測試容錯移轉前先檢查連線組態

[Aurora 端點指南](https://docs.aws.amazon.com/AmazonRDS/latest/AuroraUserGuide/Aurora.Overview.Endpoints.html#Aurora.Endpoints.Viewing) 展示了如何使用 `describe-db-clusters` 取得端點屬性。此唯讀版本只檢查一個沙盒叢集並投影其端點與成員。請替換 `orders-training` 與區域。

```bash
aws rds describe-db-clusters --region eu-west-1 \
  --db-cluster-identifier orders-training \
  --query 'DBClusters[0].{Endpoint:Endpoint,ReaderEndpoint:ReaderEndpoint,Members:DBClusterMembers[].{Instance:DBInstanceIdentifier,Writer:IsClusterWriter}}' \
  --output json
```

演練前記錄標記為寫入節點的成員與端點。在沙盒完成經核准的容錯移轉後再次檢查輸出，確認所選成員已承擔寫入角色且應用程式仍使用叢集端點或預期代理。記錄各成員所在的執行個體與 AZ。單靠成員清單無法證明執行個體位於不同 AZ 或客戶結帳已復原。

RDS Proxy 可集區化並重複使用資料庫連線，防止大量短連線耗盡資料庫，並在連線需切換至新寫入節點時減少中斷。某些應用程式行為會將用戶端工作階段釘選（pinning）到連線上。在假設小連線集區足夠前，請使用真實驅動程式與查詢模式量測連線數與 pinning 行為。中斷的交易仍可能報錯。結果不確定時，重試前先以穩定的用戶端提交 ID 查詢訂單是否存在，並在資料庫加唯一條件約束防止重複訂單。

若結帳記錄訂單後在收到認可確認前遺失連線，使用同一提交 ID 重試即可確認訂單是否已存在。檢查結果時請使用寫入節點端點，以免滯後的報表複本漏掉新訂單。分別監控連線取得與交易執行錯誤，以區分延遲來自連線集區、節點升級還是慢查詢。

## 分離容錯移轉、複寫與時間點復原

對於需要多區域存取的 DynamoDB 工作階段，請在建立全域資料表時決定一致性模式。Multi-Region eventual consistency（MREC）非同步複寫並以最後寫入者優先解決衝突。Multi-Region strong consistency（MRSC）是另一選項，對複本配置與區域有要求。核實支援區域及延遲預算是否相符。單區域資料表仍可使用 1 至 35 天的 DynamoDB PITR。還原至新資料表時，先測試應用程式接入方式及所需設定再承載流量。

錯誤的 SQL 更新幾乎會立即反映到備援複本上。請在隔離資料庫中演練還原至刻意錯誤更新前的已知時間點，並比對訂單 ID 與總額樣本。在獨立的容錯移轉演練中，記錄最後成功認可訂單時間、首次重新連線時間、故障後首次成功寫入時間及重複提交數。

:::exam-lens 為所描述的故障選擇機制
自動容錯移轉用待命部署，讀取流量用可讀複本或讀取器端點，邏輯資料遺失用復原點。連線壓力是故障一部分時新增 RDS Proxy。選擇資料庫模式前先確認所需韌性是跨 AZ 還是跨整個區域。
:::
