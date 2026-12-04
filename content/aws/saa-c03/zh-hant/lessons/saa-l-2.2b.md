---
id: saa-l-2.2b
exam: saa-c03
lang: zh-hant
title: "災難復原策略：RPO、RTO 與四種 DR 模式"
summary: "依據復原時間與復原點目標選擇災難復原策略，並設計備份與還原、導航燈、溫備援與主動-主動架構。"
---

## 情境

一家醫院集團在法蘭克福區域執行病患排程系統。在一次桌上推演後，董事會提出了三個問題：我們能承受遺失多少資料、排程系統最長能停機多久，以及每個保護等級的成本為何。IT 總監給出了目標：資料遺失不得超過五分鐘，且必須在一小時內恢復運作。目前的計畫僅是每日夜間備份並複製到同一個區域中。

## 核心知識

### RPO 與 RTO

**復原點目標（Recovery point objective，RPO）**是以時間衡量的最大可接受資料遺失量。它決定了資料必須多久備份或複寫一次。五分鐘的 RPO 意味著最新的副本最多只能落後五分鐘。**復原時間目標（Recovery time objective，RTO）**是從中斷發生到服務恢復之間的最大可接受時間。它決定了復原流程需要多高程度的自動化，以及平時必須預先執行多少容量。RPO 與 RTO 屬於業務決策。數值越低，成本越高。同一個工作負載中的不同元件可能會有不同的目標。

災難包含自然災害、大規模電力或網路故障、人為疏失（例如錯誤的部署或資料遭到刪除）、惡意活動（如勒索軟體）以及區域層級的服務異常。多可用區域設計可防範可用區域故障；跨區域災難復原則可防範區域性事件；具備不可變性的備份則能防範刪除與勒索軟體。

### 四種 DR 策略

AWS 災難復原白皮書依據成本由低到高、復原時間由長到短的順序，描述了四種模式。

| 策略 | 在 DR 區域執行的內容 | 典型 RPO 與 RTO | 成本 |
|---|---|---|---|
| 備份與還原（Backup and restore） | 僅有備份（以及基礎設施即程式碼） | RPO 數小時、RTO 24 小時或更長 | 最低 |
| 導航燈（Pilot light） | 資料持續複寫，且資料庫等核心服務保持執行；應用程式伺服器處於關閉或未部署狀態 | RPO 數分鐘、RTO 數十分鐘至數小時 | 低 |
| 溫備援（Warm standby） | 隨時保持一個縮小規模但功能完整的副本在執行 | RPO 數秒至數分鐘、RTO 數分鐘 | 中 |
| 多站點主動-主動（Multi-site active-active） | 兩個區域皆具備完整容量並同時服務流量 | RPO 趨近於零、RTO 趨近於零 | 最高 |

在進行容錯移轉時，導航燈模式需要啟動（或向上/向外擴展）應用程式伺服器；溫備援只需向外擴展容量；主動-主動模式只需將流量從故障區域轉移出去。

### DR 的建置區塊

- **資料複寫**：S3 跨區域複寫（CRR）、RDS 跨區域讀取複本、Aurora Global Database（典型複製延遲低於一秒且具備受管區域容錯移轉）、DynamoDB 全域資料表（多主動複寫）、EBS 快照複製、EFS 複寫、FSx 複寫。
- **備份**：具備跨區域與跨帳戶複製功能以及鎖定保存庫的 AWS Backup。
- **伺服器複寫**：**AWS Elastic Disaster Recovery (DRS)** 會持續將伺服器（實體機、虛擬機或 EC2）複寫至低成本的暫存區，並依需求啟動復原執行個體，RPO 達秒級、RTO 達分鐘級。它支援地端到 AWS 以及區域到區域的複寫。
- **基礎設施即程式碼（IaC）**：使用 CloudFormation 或 Terraform 快速重建環境。StackSets 可將堆疊部署至多個帳戶與區域。
- **流量管理**：結合健康檢查的 Route 53 容錯移轉、加權或延遲路由。Global Accelerator 可跨區域轉移流量，無需等待 DNS TTL 過期。Route 53 Application Recovery Controller 負責協調容錯移轉。
- **組態與機密**：複寫 AMI、參數、機密（Secrets Manager 多區域複本）與 KMS 金鑰（多區域金鑰）。

### 選擇策略

從 RPO 與 RTO 出發，再檢視成本。若 RTO 為數小時且 RPO 為一天，備份與還原便已足夠。若 RPO 為數分鐘且 RTO 在一小時內，搭配資料庫複寫的導航燈或溫備援會非常合適。若業務連數分鐘的中斷都無法容忍，請採用主動-主動模式，並接受資料一致性的複雜度（例如 DynamoDB 全域資料表或具備寫入轉送功能的 Aurora Global Database）。同時也要考量 DR 區域的**服務配額（service quotas）**：您必須擁有足夠的配額與容量，這也是部分團隊會在 DR 區域使用 On-Demand Capacity Reservations 的原因。

### 測試

未經測試的計畫只是空想。定期執行容錯移轉演練、測試從備份還原、量測實際的 RTO 與 RPO，並將執行手冊存放在主要區域中斷時仍可存取的位置。自動化故障回復（failback）流程。

## 實務運作方式

針對該醫院集團（RPO 5 分鐘、RTO 1 小時），請選擇**導航燈或溫備援**。合理的設計如下：

1. 在主要區域（法蘭克福）維持三個可用區域的架構。
2. 在第二個區域（愛爾蘭）建立 Aurora Global Database 次要叢集、透過 CRR 複寫的 S3 儲存貯體副本、AMI 副本，以及以 CloudFormation 定義的堆疊。
3. 維持最小規模的溫備援：在愛爾蘭保留一個小型應用程式執行個體與 ALB，將 Auto Scaling 群組的最小值設為 1，並準備好啟動範本。
4. 在 Route 53 建立容錯移轉記錄並對主要 ALB 設定健康檢查，同時撰寫升級資料庫的執行手冊。
5. 發生故障時：升級次要 Aurora 叢集、將 ASG 擴展至正式環境規模（提高最小值），並讓 Route 53 將流量導向愛爾蘭。

```bash
# promote the Aurora secondary Region during a disaster
aws rds failover-global-cluster --global-cluster-identifier scheduling-global \
  --target-db-cluster-identifier arn:aws:rds:eu-west-1:111122223333:cluster:scheduling-ie \
  --allow-data-loss

# scale up the standby application tier
aws autoscaling update-auto-scaling-group --auto-scaling-group-name sched-ie \
  --min-size 6 --desired-capacity 6
```

此外，請將備份複製到獨立帳戶中已鎖定的保存庫，因為複寫機制會忠實地連同正常資料一起複製錯誤與勒索軟體。每季執行一次演練日，並記錄實測的 RTO。

## 常見誤區

- **將複寫當成備份。** 遭到刪除或加密的記錄同樣會被複寫過去。請保留時間點備份。
- **忽略 DR 區域的配額。** 若配額只有 20，您就無法啟動 200 個執行個體。
- **在災難發生時依賴主控台手動步驟。** 請將執行手冊自動化並進行測試。
- **未制定資料策略就選擇主動-主動模式。** 寫入衝突需要明確的解決規則。
- **憑感覺設定 RPO 與 RTO。** 請依據成本權衡從業務單位取得明確目標。
- **忘記其他相依元件。** DNS、身分驗證、機密與憑證也必須同時存在於 DR 區域。

## 考試重點

- 根據給定的 RPO、RTO 與預算計算應採用的 DR 策略。
- 辨識各模式使用的服務：AWS Backup、Elastic Disaster Recovery、Aurora Global Database、DynamoDB 全域資料表、S3 CRR、Route 53。
- 區分備份、複寫與高可用性。
- 在復原區域規劃配額、容量與測試作業。
- 理解導航燈僅維持資料與核心服務運作，而溫備援則維持縮小規模的完整副本運作。

## 總結

- RPO 衡量可容忍的資料遺失量。RTO 衡量可容忍的停機時間。
- 四種模式分別為備份與還原、導航燈、溫備援與主動-主動。
- 較低的 RPO 與 RTO 需要更持續的複寫與執行中容量，成本也更高。
- Elastic Disaster Recovery 持續複寫伺服器以實現快速復原。
- 位於獨立帳戶與區域的備份可防範刪除與勒索軟體。
- 定期測試容錯移轉與故障回復。
