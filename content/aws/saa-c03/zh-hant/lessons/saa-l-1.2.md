---
id: saa-l-1.2
exam: saa-c03
exam_version: "exam guide revision 1.1 (2026-10-29)"
objective_ids: [saa-1.2]
lang: zh-hant
title: "安全 VPC 設計: 子網路、安全群組、網路 ACL、NAT 與端點"
summary: "設計三層 VPC，並將已核准的通訊路徑與應保持阻擋的網路路徑分開驗證。"
origin: ai-draft
sources:
  - url: https://docs.aws.amazon.com/vpc/latest/userguide/route-table-options.html
    title: "Example VPC routing options"
    checked: 2026-12-23
    expect: ["internet gateway", "private subnet"]
  - url: https://docs.aws.amazon.com/vpc/latest/userguide/vpc-security-groups.html
    title: "Control AWS resource traffic using security groups"
    checked: 2026-12-23
    expect: ["stateful", "security group"]
  - url: https://docs.aws.amazon.com/vpc/latest/userguide/vpc-network-acls.html
    title: "Control subnet traffic with network ACLs"
    checked: 2026-12-23
    expect: ["stateless", "lowest numbered"]
  - url: https://docs.aws.amazon.com/vpc/latest/userguide/nat-gateways-regional.html
    title: "Regional NAT gateways for automatic multi-AZ expansion"
    checked: 2026-12-23
    expect: ["regional nat gateway", "availability zone"]
  - url: https://docs.aws.amazon.com/vpc/latest/privatelink/gateway-endpoints.html
    title: "Gateway endpoints"
    checked: 2026-12-23
    expect: ["gateway endpoint", "dynamodb"]
  - url: https://docs.aws.amazon.com/vpc/latest/reachability/what-is-reachability-analyzer.html
    title: "What is Reachability Analyzer?"
    checked: 2026-12-23
    expect: ["reachability analyzer", "configuration analysis tool"]
  - url: https://docs.aws.amazon.com/cli/latest/reference/ec2/describe-network-insights-analyses.html
    title: "AWS CLI reference: describe-network-insights-analyses"
    checked: 2026-12-23
    expect: ["networkpathfound", "eni_sg_rules_mismatch"]
review:
  expert: { by: "", date: "" }
  second: { by: "", date: "" }
status: draft
---

:::brief 報告應用程式移入私有子網路
一家零售商正在將單一伺服器替換為公有 Application Load Balancer、私有應用程式目標與隔離的 PostgreSQL 層。變更工單只允許客戶存取負載平衡器。應用程式目標必須能夠存取資料庫與 S3。維運人員必須證明已核准的工作流程運作正常，且對私有應用程式與資料庫資源的直接存取仍受到限制。
:::

## 在撰寫規則前先定義預期網路路徑

在符合可用性目標所需的 AZ 之間，分別為負載平衡器、應用程式與資料庫層建立獨立子網路。公有子網路具有指向 internet gateway 的路由以處理網際網路流量。網際網路存取也取決於定址與網路規則。只將需要該公有路徑的資源放在其中。應用程式目標可在 ALB 後方使用私有 IP 位址。當資料庫子網路只需要內部 VPC 連線且不需要一般網際網路路徑時，可使用隔離路由表。

| 來源 | 目的地 | 設計允許的內容 |
|---|---|---|
| 客戶用戶端 | 公有 ALB 接聽程式 | HTTPS 應用程式進入點 |
| ALB | 應用程式目標 | 預期的應用程式與健康檢查流量 |
| 應用程式目標 | PostgreSQL 端點 | 來自已核准應用程式層的資料庫接聽程式存取 |
| 應用程式目標 | S3 | 透過預期端點並使用受限角色執行的必要物件操作 |
| 報告維運人員 | 管理介面 | 使用短效期且可稽核權限的已核准存取方式 |

使用 security group 描述各層之間的預期流量。資料庫 security group 可以允許來自應用程式 security group 的必要 PostgreSQL 接聽程式。這樣一來，私有子網路中的執行個體變更時就不必每次更新資料庫規則。新增規則前，請先在工單中檢查服務通訊協定與連接埠。也請檢視來源端的傳出規則。當流量獲得允許時，security group 連線追蹤會允許對應的回應流量。對於子網路 network ACL，由於它是無狀態的，傳回流量仍需在適當方向設定規則。

## 保持子網路與資源執行角色各自獨立

network ACL 在子網路邊界依序評估規則。對需要較早評估的情況使用較小的規則編號，並在兩個方向檢查第一條相符規則。對用戶端連線的回應使用的連接埠與服務接聽連接埠不同。如果使用自訂 ACL，請考量用戶端預期的回應路徑。security group 會合併資源適用的允許規則並追蹤相符流量。設計可同時使用兩者，結合一致的子網路原則與群組間精確的資源權限。

假設應用程式可從某個 AZ 開啟資料庫連線，卻無法從另一個 AZ 開啟。請比較兩個 AZ 的來源 security group、子網路 ACL 與路由關聯。檢查誰擁有資料庫端點以及目前寫入器位於哪個子網路。如果拒絕源自有文件記錄的資料庫允許清單，請只更新預期的應用程式群組或子網路原則。放寬所有傳入規則可能會讓請求成功，同時暴露無關的服務。請清楚記錄需要修正的特定路徑。

## 選擇私有服務路徑或受控傳出

gateway endpoint 可將 VPC 流量路由至 S3 與 DynamoDB 等受支援服務，而無需為該流量使用 NAT gateway。請將其關聯至相關子網路路由表，並確認工作程序使用適用的區域與服務端點。工作負載仍需要 IAM 與資源權限。當其他服務的受支援私有存取方式是 interface endpoint 時，請使用它。確認端點的網路介面、DNS 行為、允許的呼叫方以及任何適用的端點原則。連線的網路並不能證明擁有讀取物件的權限。

對於前往網際網路的傳出 IPv4 連線，請評估可用區域級 NAT gateway 設計或符合條件的 Regional NAT gateway。確保故障時存活的 AZ 仍保留已核准的傳出路徑。私有執行個體即可向已核准的外部服務發起流量，而不需要公有傳入位址。對於只需要傳出專用 IPv6 存取的工作負載，請檢視其 IPv6 子網路的 egress-only internet gateway 路由與網路規則。不依賴網際網路的資料庫可維持隔離。只為每個應用程式層提供必要的特定傳出路徑並驗證相依服務，而不要自動新增寬鬆的預設路由。

## 檢查已核准的 Reachability Analyzer 結果

[AWS CLI Reachability Analyzer 範例](https://docs.aws.amazon.com/cli/latest/reference/ec2/describe-network-insights-analyses.html#examples)區分了已成功完成的分析與可到達的路徑。當所選 security group 規則不允許指定連接埠時，其範例結果使用 `ENI_SG_RULES_MISMATCH`。以下唯讀版本查詢一條沙盒路徑的分析，例如測試應用程式介面至訓練資料庫介面。請替換示範用分析 ID，並使用執行分析所在的區域。

```bash
aws ec2 describe-network-insights-analyses --region eu-west-1 \
  --network-insights-analysis-ids nia-02207aa13eb480c7a \
  --query 'NetworkInsightsAnalyses[0].{Status:Status,PathFound:NetworkPathFound,Explanations:Explanations[].ExplanationCode}' \
  --output json
```

此示範輸出顯示分析已完成且其模型化路徑遭阻擋。它不顯示資料庫接聽程式的狀態或已驗證 SQL 查詢的結果。

```json
{"Status":"succeeded","PathFound":false,"Explanations":["ENI_SG_RULES_MISMATCH"]}
```

接著檢查受影響的 security group 並與工單比較。Reachability Analyzer 模型化的是已設定的路徑。原則變更後，請從已核准的測試目標執行另一個應用程式驗證。成功連線同時需要網路路徑以及正常且已授權的服務。記錄分析的來源與目的地、選擇的通訊協定與一般應用程式連線的結果。使用第二次已核准的反向測試確認公有子網路無法直接開啟資料庫工作階段。測試兩者時請保留預期的故障邊界。

:::exam-lens 區分路由、流量篩選與應用程式存取
路由表選擇下一個躍點。security group 與 network ACL 在不同範圍控制流量，並以不同方式處理傳回流量。端點路徑與 IAM 原則則分別處理如何到達服務，以及主體到達後可執行什麼操作。
:::

## 在演練中測試傳回路徑

為每次正向測試記錄來源、目的地、通訊協定與目的連接埠。審查無狀態子網路控制時請包含用戶端回應路徑。去程健康但回應被捨棄時，在用戶端看來就像服務無法連線。私有端點與執行中的應用程式可能同時存在，而子網路控制仍會阻止預期請求成功。

組態分析後，從所選應用程式執行個體測試連線。核實與預期服務主機名稱的 TLS 交握成功，且應用程式收到來自受允許訓練請求的預期回應。如果應用程式看到授權錯誤，請檢查身分與端點原則。如果發生逾時，請檢視該來源的 DNS 解析與記錄的網路路徑。在變更記錄中保留邊緣到資料庫遭阻擋路由的測試。

部署時一次只變更一層，並保留先前已審查的規則。每次變更後檢查請求與負載平衡器目標健全狀態。在某個 AZ 中可運作的組態，當請求由具有不同子網路關聯的另一個 AZ 處理時仍可能失敗。
