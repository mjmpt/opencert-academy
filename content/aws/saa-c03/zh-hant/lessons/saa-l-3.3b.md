---
id: saa-l-3.3b
exam: saa-c03
exam_version: "exam guide revision 1.1 (2026-10-29)"
objective_ids: [saa-3.3]
lang: zh-hant
title: "資料庫效能：唯讀複本、快取、連線管理與移轉"
summary: "使用查詢與連線證據診斷資料庫壓力，再驗證讀取路徑與移轉切換。"
origin: ai-draft
sources:
  - url: https://docs.aws.amazon.com/AmazonCloudWatch/latest/monitoring/Database-Insights.html
    title: "CloudWatch Database Insights"
    checked: 2026-12-23
    expect: ["database insights", "performance"]
  - url: https://docs.aws.amazon.com/AmazonRDS/latest/UserGuide/USER_ReadRepl.html
    title: "Working with Amazon RDS DB instance read replicas"
    checked: 2026-12-23
    expect: ["read replica", "asynchronous"]
  - url: https://docs.aws.amazon.com/AmazonElastiCache/latest/dg/Strategies.html
    title: "Caching strategies for Memcached"
    checked: 2026-12-23
    expect: ["lazy loading", "write-through"]
  - url: https://docs.aws.amazon.com/amazondynamodb/latest/developerguide/DAX.consistency.html
    title: "DAX and DynamoDB consistency models"
    checked: 2026-12-23
    expect: ["strongly consistent", "negative caching"]
  - url: https://docs.aws.amazon.com/AmazonRDS/latest/UserGuide/rds-proxy.html
    title: "Amazon RDS Proxy"
    checked: 2026-12-23
    expect: ["connection", "pinning"]
  - url: https://docs.aws.amazon.com/AmazonRDS/latest/UserGuide/rds-proxy.troubleshooting.html
    title: "Troubleshooting for Amazon RDS Proxy"
    checked: 2026-12-23
    expect: ["describe-db-proxy-targets", "targethealth", "available"]
  - url: https://docs.aws.amazon.com/dms/latest/userguide/CHAP_Tasks.Creating.html
    title: "Creating an AWS DMS task"
    checked: 2026-12-23
    expect: ["ongoing replication", "schema conversion"]
  - url: https://docs.aws.amazon.com/dms/latest/userguide/CHAP_Validating.html
    title: "AWS DMS data validation"
    checked: 2026-12-23
    expect: ["validation", "source", "target"]
review:
  expert: { by: "", date: "" }
  second: { by: "", date: "" }
status: draft
---

:::brief 假期促銷開始時票價搜尋停滯
一家旅遊網站在促銷開始時流量是平常的十倍。搜尋請求不斷擷取相同航線，應用程式也開啟大量新資料庫連線。付款團隊還觀察到，成功購買後，訂單摘要有時會短暫顯示先前狀態。另一個報表資料庫即將從 Oracle 移轉到 Aurora PostgreSQL。變更單要求提供效能調整與移轉的證據。
:::

## 分開診斷查詢、讀取路徑與連線集區

對支援的資料庫使用 CloudWatch Database Insights，檢查負載何時增加，以及哪些操作造成負載。將資料庫負載與等待情況和應用程式延遲、錯誤率比較。如果單一 SQL 陳述式占資料庫工作比例過高，檢查其 query plan 與資料存取。如果重複票價搜尋造成負載，可為允許過期的航線測試有界快取。如果查詢讀取許多不同資料列且能容忍複寫延遲，將適當工作交給 reader。如果連線增加但資料庫幾乎沒有執行有效工作，先量測取得與重複使用連線的情況，再考慮調整運算規模。

| 症狀 | 測試變更 | 證據 |
|---|---|---|
| 大量相同讀取 | ElastiCache 等應用程式快取 | 讀取負載降低且過期結果仍可接受 |
| 大量可容忍延遲的不同讀取 | Read replica 或 Aurora reader endpoint | 報表輸送量與複寫延遲符合需求 |
| 每個請求都建立新的資料庫 session | RDS Proxy 或應用程式端連線集區 | 同等應用程式輸送量下，資料庫 session 減少 |
| 提交後讀取摘要時回應緩慢 | 從 authoritative writer 讀取結果 | 確認資料反映已儲存的訂單 |
| 引擎移轉期間需要複製異動 | 搭配相容 schema conversion 與 CDC 的 DMS | 切換前完成目標核對並量測延遲 |

RDS DB instance read replica 會非同步接收更新。它可卸載讀取工作，但繁忙時也可能落後。Aurora reader endpoint 會將連線分配到合格的 reader。檢查 client pool 行為，避免少數長連線把許多查詢集中到單一 reader。Reader endpoint 不保證訂單確認能讀到剛寫入資料庫的結果。請從 writer 讀取已提交訂單，或由原始交易回傳權威值。新鮮度需求能容忍實際觀察延遲的搜尋與報表可使用 reader。

## 限制快取舊結果的影響

若業務允許票價資料過期 120 秒，可依決定結果的請求輸入快取回應。航線 cache entry 可能需要區分艙等、幣別與旅行日期。快取中的舊結果尚未到期時若票價已改變，搜尋仍可能回傳舊金額。購買時須確認目前票價，並在收款前向旅客說明變更。量測命中率，以及冷啟動後來源讀取數。如果所有熱門項目同時到期，來源可能遭遇讀取尖峰。

DynamoDB Accelerator（DAX）使用記憶體快取重複的 DynamoDB 存取。最終一致性請求命中快取時可降低延遲。DAX 會將強一致性讀取轉送到 DynamoDB，且不快取該回應。它也可快取空回應。如果項目尚未寫入前 reader 先查詢不存在項目，請測試後續請求何時可看到新項目。依一致性需求、暖與冷存取模式選擇快取，並量測端到端回應。

假設訂位網站每分鐘處理 1,000 次可快取航線搜尋。穩定期間中，八百次搜尋重用票價回應。在加入重新載入與未快取操作前，底層資料儲存約需處理 200 次查詢。促銷開始時，冷快取在填入項目之前可能將大多數搜尋送到資料儲存。在測試中預熱具代表性的航線，並比較項目到期時的負載。訂單確認要與票價搜尋結果分開檢查，讓團隊看出哪些改善來自快取搜尋，哪些影響訂位。

## 使用文件化的 CLI 範例核實 RDS Proxy 目標

[RDS Proxy 疑難排解指南](https://docs.aws.amazon.com/AmazonRDS/latest/UserGuide/rds-proxy.troubleshooting.html) 使用 `describe-db-proxy-targets` 檢查 proxy 與資料庫的連線。以下唯讀改寫會選取目標識別碼、角色與健康狀態。請替換沙盒中既有 proxy 的名稱與 Region。

```bash
aws rds describe-db-proxy-targets --region eu-west-1 \
  --db-proxy-name fares-training \
  --query 'Targets[].{Resource:RdsResourceId,Role:Role,State:TargetHealth.State,Reason:TargetHealth.Reason}' \
  --output json
```

以下模擬投影顯示已註冊 writer 可供 proxy 使用。健康狀態本身不能證明訂位 client 可連接 proxy，也不能證明 writer 可符合查詢延遲需求。

```json
[
  {"Resource":"fares-training-writer","Role":"READ_WRITE","State":"AVAILABLE","Reason":null}
]
```

RDS Proxy 會維護可重複使用的資料庫連線。某些應用程式行為會將 session 固定到資料庫連線。依賴連線集區吸收尖峰前，請使用實際 driver 與 query pattern 量測資料庫連線數與應用程式連線等待。在沙盒中以相同尖峰比較直接連線與預定使用的 proxy endpoint。接著執行具代表性的訂位結帳，並在核准的 failover 後驗證資料庫 endpoint 變更時仍能完成。

假設資料庫有 300 個 session，proxy 比較後減少到 100 個，而網站完成相同數量的訂位，請檢查連線等待與錯誤，確認改善在整場演練中持續有效。上游等待變久可能讓資料庫看起來較閒，但 client 仍會逾時。連線中斷後完成訂位時，先使用穩定識別碼檢查交易是否已提交，再重播 checkout。這項讀取會決定應用程式如何回覆 client，以及是否需要重試。

```oca-walkthrough
{
  "id": "saa-l-3-3b-proxy-check",
  "mode": "flow",
  "platform": "Amazon RDS Proxy",
  "title": "追蹤訂位請求經過 Proxy 的路徑",
  "caption": "依 AWS RDS Proxy 疑難排解指南改寫的模擬調查。",
  "trademark": "Amazon RDS 與 AWS 是 Amazon.com, Inc. 或其關係企業的商標。OpenCert Academy 與 AWS 無隸屬關係。",
  "nodes": [
    {
      "id": "app",
      "label": "應用程式",
      "sub": "連線到 proxy endpoint"
    },
    {
      "id": "pool",
      "label": "連線集區",
      "sub": "檢查等待與 pinning"
    },
    {
      "id": "writer",
      "label": "資料庫 writer",
      "sub": "檢查 TargetHealth"
    },
    {
      "id": "booking",
      "label": "訂位結果",
      "sub": "確認已提交訂單"
    }
  ],
  "steps": [
    {
      "label": "檢查 client endpoint",
      "note": "連線設定必須使用預定的 proxy endpoint。即使 target 有效，這條 client 路徑仍可能無法連線。",
      "activeNodes": [
        "app"
      ]
    },
    {
      "label": "在負載下量測連線集區",
      "note": "比較資料庫連線數與應用程式連線等待。被 pinning 的 session 越多，可重複使用的連線就越少。",
      "activeNodes": [
        "pool"
      ]
    },
    {
      "label": "讀取 target 狀態",
      "note": "檢查 writer 的 TargetHealth。AVAILABLE 表示 proxy 可連接 target。",
      "activeNodes": [
        "writer"
      ]
    },
    {
      "label": "驗證交易",
      "note": "使用訂位唯一識別碼，確認應用程式只提交了預期的購買。",
      "activeNodes": [
        "booking"
      ]
    }
  ]
}
```

## 停止來源資料庫前先驗證移轉

Oracle 移轉到 Aurora PostgreSQL 前，先評估 schema 與 stored procedure 相容性。AWS DMS Schema Conversion 可協助轉換支援的物件，並回報需要手動修改的項目。對支援的引擎與設定，full load 加上 change data capture（CDC）可在初始傳輸後繼續套用來源異動。量測來源與目標延遲。目標 schema 與資料通過切換檢查前，既有應用程式流量應維持在來源端。

在適用情況使用 [AWS DMS data validation](https://docs.aws.amazon.com/dms/latest/userguide/CHAP_Validating.html)，並獨立驗證業務總額與代表性資料列。切換時依約定程序暫停寫入、確認異動已抵達目標，並以已知結果測試報表。記錄延遲、不相符資料列，以及是否繼續的決策。若測試失敗，依演練過的復原計畫處理來源端，並確認團隊如何處理切換期間寫入目的端的資料。已設定的複寫工作可協助縮短停機時間，但切換期間仍取決於驗證與應用程式重新連線所需工作。

對此報表資料庫，依日期與幣別比較售出票券數與已確認購買總額。來源測試資料集中加入一筆遲到訂位與一筆取消訂位。檢查轉換後查詢使用等效條件，並在相同來源 cutoff 時間比較結果。即使 replica 已追上，計數差異仍可能指出 schema conversion 改變了來源篩選或時區行為。

:::exam-lens 選擇能解決已觀察瓶頸的變更
使用查詢證據調整資料庫、使用快取處理重複讀取、使用 reader 承接適合的讀取負載，並用 proxy 處理連線壓力。移轉時要區分 schema 轉換、記錄移動、異動套用，以及新讀寫路徑驗證。
:::
