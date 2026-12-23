---
id: saa-l-3.1b
exam: saa-c03
exam_version: "exam guide revision 1.1 (2026-10-29)"
objective_ids: [saa-3.1]
lang: zh-hant
title: "S3 效能、混合儲存與資料搬移: Storage Gateway、DataSync 與 Transfer Family"
summary: "區分持續混合存取、合作夥伴傳輸與大量移轉，並驗證 Amazon S3 效能與傳輸輸送量。"
origin: ai-draft
sources:
  - url: https://docs.aws.amazon.com/AmazonS3/latest/userguide/optimizing-performance.html
    title: "Best practices for optimizing Amazon S3 performance"
    checked: 2026-12-23
    expect: ["partitioned prefix", "503"]
  - url: https://docs.aws.amazon.com/AmazonS3/latest/userguide/upload-objects.html
    title: "Uploading S3 objects"
    checked: 2026-12-23
    expect: ["50 tb", "5 gb"]
  - url: https://docs.aws.amazon.com/AmazonS3/latest/userguide/qfacts.html
    title: "Amazon S3 multipart upload limits"
    checked: 2026-12-23
    expect: ["48.8 tib", "10,000"]
  - url: https://docs.aws.amazon.com/AmazonS3/latest/userguide/transfer-acceleration-examples.html
    title: "Enabling and using S3 Transfer Acceleration"
    checked: 2026-12-23
    expect: ["use_accelerate_endpoint", "s3-accelerate.amazonaws.com"]
  - url: https://docs.aws.amazon.com/AmazonS3/latest/userguide/selecting-content-from-objects.html
    title: "Querying data in place with Amazon S3 Select"
    checked: 2026-12-23
    expect: ["no longer available to new customers"]
  - url: https://docs.aws.amazon.com/storagegateway/latest/userguide/WhatIsStorageGateway.html
    title: "What is AWS Storage Gateway?"
    checked: 2026-12-23
    expect: ["storage gateway", "file gateway"]
  - url: https://docs.aws.amazon.com/datasync/latest/userguide/choosing-task-mode.html
    title: "Choosing an AWS DataSync task mode"
    checked: 2026-12-23
    expect: ["enhanced mode", "basic mode"]
  - url: https://docs.aws.amazon.com/transfer/latest/userguide/what-is-aws-transfer-family.html
    title: "What is AWS Transfer Family?"
    checked: 2026-12-23
    expect: ["sftp", "as2"]
  - url: https://docs.aws.amazon.com/transfer/latest/userguide/create-as2-transfer-server.html
    title: "Create a Transfer Family AS2 server"
    checked: 2026-12-23
    expect: ["vpc hosted", "amazon s3"]
  - url: https://docs.aws.amazon.com/snowball/latest/developer-guide/snowball-edge-availability-change.html
    title: "AWS Snowball Edge availability change"
    checked: 2026-12-23
    expect: ["new customers", "data transfer terminal"]
  - url: https://docs.aws.amazon.com/datatransferterminal/latest/userguide/what-is-dtt.html
    title: "What is AWS Data Transfer Terminal?"
    checked: 2026-12-23
    expect: ["reservation", "enterprise support"]
review:
  expert: { by: "", date: "" }
  second: { by: "", date: "" }
status: draft
---

:::brief 一個工作室面臨四項資料搬移難題
一家電影工作室仍在地端檔案共用上剪輯素材。遠端團隊從其他大洲上傳片段，合作夥伴每天傳送 SFTP 封包，封存團隊需要移轉 10 PB 資料。維運工單要求每條路徑都有完成證據。最新素材必須在完整封存複製完成前可供算圖作業使用。
:::

## 確認每個用戶端要完成的任務

| 工作負載 | 候選方案 | 工作室需驗證的內容 |
|---|---|---|
| 剪輯人員繼續使用雲端支撐的本機共用 | S3 File Gateway | 快取行為、上傳完成與本機存取 |
| 遠端團隊向受支援通用儲存貯體上傳大物件 | S3 Transfer Acceleration 與分段上傳 | 相較標準路徑的耗時、完成率與成本 |
| 合作夥伴使用既有客戶端傳送 SFTP 封包 | AWS Transfer Family | 端點可連線性、身分對應與抵達指定位置 |
| 透過可用網路複製大型封存 | AWS DataSync | 有效輸送量、檔案數、權限與驗證結果 |
| 網路容量不足以符合期限 | 更高頻寬連線或符合條件的實體傳輸選項 | 可用性、實測擷取速率、搬運時間與驗證 |

S3 File Gateway 透過 NFS 或 SMB 公開共用並搭配本機快取使用 S3。需規劃誰修改檔案以及雲端取用者何時讀取完整物件。Gateway 共用不會使直接寫入 S3 與本機檔案伺服器並行編輯完全等價。其他介面包含 iSCSI 的 Volume Gateway 與虛擬磁帶庫的 Tape Gateway。

AWS Transfer Family 處理合作夥伴的 SFTP 連線。確認通訊協定、端點類型、身分提供者與儲存服務相容。例如 AS2 伺服器使用 S3 與 VPC 託管端點。上線前以暫時身分測試遭拒的目的路徑。

## 調整 S3 效能以符合請求模式

設計金鑰字首讓工作程序可平行讀取不同物件群組。文件列出每個分割字首至少 3,500 次寫入/秒或 11,000 次 GET/HEAD/秒的基準速率。新流量可能快於初始擴縮容而傳回 HTTP 503 Slow Down。請逐步增加並行度並使用帶抖動的退避重試。

分段上傳（multipart upload）允許大物件各分段獨立平行上傳，中斷時只重傳失敗分段。目前 AWS 文件列出單次 PUT 上限 5 GB、分段上傳最大物件 48.8 TiB。設定生命週期規則以中止未完成的分段上傳。

位元組範圍 GET 可只取所需位元組。對於結構化分析資料可評估 Athena 等查詢引擎。Amazon S3 Select 仍可供既有客戶使用，但不再提供給新客戶。需要共用 POSIX 或 SMB 檔案系統時請測試對應服務。

## 比較標準與加速上傳路徑

[AWS S3 Transfer Acceleration 指南](https://docs.aws.amazon.com/AmazonS3/latest/userguide/transfer-acceleration-examples.html) 展示了如何使用 `use_accelerate_endpoint` 選取加速端點。在已啟用加速的沙盒中用獨立設定檔比較，替換示範儲存貯體並提供相同區域內的測試樣本。

```bash
aws configure set s3.use_accelerate_endpoint false --profile studio-standard
aws configure set s3.use_accelerate_endpoint true --profile studio-accelerated

time aws --profile studio-standard s3 cp sample-clip.mov \
  s3://studio-uploads-training/benchmarks/standard.mov
time aws --profile studio-accelerated s3 cp sample-clip.mov \
  s3://studio-uploads-training/benchmarks/accelerated.mov
```

從回報緩慢的遠端站點執行，保持檔案、儲存貯體、用戶端與連線不變並多次交替順序。核實兩個物件的大小與完整性，保留實測時間與費用估算。

## 依有效輸送量估算封存移轉

DataSync 可在受支援位置間依排程搬移資料。確認是否需要代理程式並選擇任務模式。Enhanced mode 可重疊列出、準備、傳輸與驗證；Basic mode 循序執行且有項目配額。先以代表性樣本測速並預留最終增量同步時間。

十進位 10 PB 在有效 800 Mbps 連線下約需一億秒（連續 3.17 年），在有效 25 Gbps 下光有效負載也約需 37 天。另加列出、小檔案開銷、驗證與期間新增增量時間，並優先移轉未算圖素材。

依 AWS 可用性變更，AWS Snowball Edge 僅限既有客戶使用。新客戶可評估更高輸送連線、合作夥伴方案或可用的 AWS Data Transfer Terminal。文件將直接可用性限於 AWS Enterprise Support 客戶，其他客戶需聯繫 AWS Support。計畫中應計入運輸與暫存時間。

:::exam-lens 匹配介面、傳輸模式與期限
Storage Gateway 解決持續混合存取，DataSync 負責受支援位置間的資料集移轉，Transfer Family 處理合作夥伴傳輸通訊協定。分段上傳與 Transfer Acceleration 改善單一上傳效能。依據有效傳輸速率與產品目前可用性選擇移轉路徑。
:::
