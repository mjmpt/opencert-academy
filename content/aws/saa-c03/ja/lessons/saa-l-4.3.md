---
id: saa-l-4.3
exam: saa-c03
exam_version: "exam guide revision 1.1 (2026-10-29)"
objective_ids: [saa-4.3]
lang: ja
title: "コスト最適化database: capacity mode、serverless、commitment"
summary: "database utilizationとapplication latencyを測定し、on-demand容量、serverless pause、cache、料金commitmentを比較します。"
origin: ai-draft
sources:
  - url: https://docs.aws.amazon.com/AmazonCloudWatch/latest/monitoring/Database-Insights.html
    title: "CloudWatch Database Insights"
    checked: 2026-12-23
    expect: ["database insights", "performance"]
  - url: https://docs.aws.amazon.com/amazondynamodb/latest/developerguide/on-demand-capacity-mode.html
    title: "DynamoDB on-demand capacity mode"
    checked: 2026-12-23
    expect: ["previous peak", "read request units"]
  - url: https://docs.aws.amazon.com/amazondynamodb/latest/developerguide/capacity-mode.html
    title: "DynamoDB read/write capacity modes"
    checked: 2026-12-23
    expect: ["on-demand", "provisioned"]
  - url: https://docs.aws.amazon.com/amazondynamodb/latest/developerguide/TTL.html
    title: "Using Time To Live in DynamoDB"
    checked: 2026-12-23
    expect: ["few days", "unix epoch time"]
  - url: https://docs.aws.amazon.com/AmazonRDS/latest/AuroraUserGuide/aurora-serverless-v2-auto-pause.html
    title: "Scaling to zero ACUs with automatic pause and resume for Aurora serverless"
    checked: 2026-12-23
    expect: ["rds proxy", "zero acus"]
  - url: https://docs.aws.amazon.com/cli/latest/reference/rds/describe-db-clusters.html
    title: "AWS CLI reference: describe-db-clusters"
    checked: 2026-12-23
    expect: ["serverlessv2scalingconfiguration", "secondsuntilautopause"]
  - url: https://docs.aws.amazon.com/AmazonRDS/latest/AuroraUserGuide/Aurora.Overview.StorageReliability.html
    title: "Amazon Aurora storage"
    checked: 2026-12-23
    expect: ["i/o-optimized", "cluster volume"]
  - url: https://docs.aws.amazon.com/savingsplans/latest/userguide/plan-types.html
    title: "AWS Savings Plans types"
    checked: 2026-12-23
    expect: ["database savings plans", "dynamodb"]
review:
  expert: { by: "", date: "" }
  second: { by: "", date: "" }
status: draft
---

:::brief 3つのdatabaseのうち、継続して高負荷なのは1つだけ
software会社はRDS PostgreSQL production database、DynamoDB session table、開発用Aurora clusterを運用しています。月平均のproduction CPUは低い一方、月末にfinance reportで負荷が上がります。session tableには平日のpeakと長い静穏時間があります。開発者はAuroraを1日数時間使います。ticketでは、customer timeoutを増やさず月次締めを続けられるよう、費用を下げることが求められています。
:::

## workloadごとの費用要因を比較する

compute、request、storage、I/O、data movement、保持backupを調べます。replicaやcacheを追加する費用を、その分primaryを小さくできる削減額と相殺する前に評価します。代表的な稼働負荷でreportとfailoverに必要なbudgetを維持します。たとえば平均CPUが20%のdatabaseでも、重要reportの実行中に飽和近くまで使う、またはmemory pressureが本当の制約なら現状が適正の場合があります。CloudWatch Database Insightsとapplication metricでpeak時の処理を特定します。primaryを拡大するcommitmentを結ぶ前に、index付きqueryまたはreportの実行時刻変更を比較します。

| workloadの動き | 候補 | 比較すること |
|---|---|---|
| 予測可能で継続的なresource利用のtransaction workload | 適正サイズのprovisioned RDSまたはAuroraと対象料金option | report peak後のCPU、wait、storage I/O、utilization |
| DynamoDB tableで不確実または断続的なread/write | on-demand capacity | 実request構成、過去peak、実測throttlingの費用 |
| 日々peakがある予測可能なDynamoDB baseline | Auto Scaling付きprovisioned capacityまたは適切なschedule | provisioned unit、使用unit、peak開始後数分のcapacity |
| 数時間idleになる開発cluster | 対応Aurora Serverless v2 pause/resume | 実capacity、idle時間、再接続latency |
| 応答が多少古くてもよいreadがbusy primaryで繰り返される | 実測を伴うcache試験 | 追加cache費用、latency、hit rate、cold startの影響 |

reportによっては、非同期更新を許容できればreplicaで実行できます。別のanalytics path、たとえばwarehouseや整形済みS3 exportへ移す方法もあります。月末のrehearsalでは、report totalとapplication response timeの両方を確認します。reader追加でcomputeなどの費用が増えるため、前の構成との総額を比較します。Aurora clusterでは同じworkloadについてAurora Standard I/O料金と、Aurora I/O-Optimizedのinstance・storage費用合計を比較します。

## request履歴からsession capacityを決める

DynamoDB on-demandはread/write request unitに基づいて課金します。table class、item size、Region構成に適用される最新条件と料金を使います。session itemが大きくなったりindexがwriteを増やしたりすると、同じevent rateでもrequest unit消費が変わることがあります。provisioned modeでは設定したthroughput capacityが課金対象です。Auto Scalingはtarget utilizationに合わせられますが、毎営業日の定時に始まるburstを即時には把握できません。traffic履歴から必要capacityの時間帯を設計し、実際のthrottlingとlatencyに照らして比較します。on-demandはtrafficに応じて調整されますが、scaling動作とservice limitもあります。

古くなってよいsessionにはDynamoDB Time To Live (TTL)を有効にします。expirationをUnix epoch secondsのDynamoDB Numberとして保存します。期限到来と物理削除は別のeventです。TTL削除には数日かかることがあるため、read時にapplication自身でもsession有効期限を判定します。cleanupが終わるまで残るstorageも見積もります。tableが別Regionへreplicateされるなら、選択したglobal table modeでのTTL対応とreplicated deleteの料金を確認します。

## 開発clusterのpause設定を調べる

対応するengine構成でAuroraを0 ACUまでscaleできると[AWSが説明しています](https://docs.aws.amazon.com/AmazonRDS/latest/AuroraUserGuide/aurora-serverless-v2-auto-pause.html)。workloadがresume時間を許容する対応clusterではminimumを0にします。minimum capacityが0.5 ACUなら非ゼロの下限が残ります。接続を開いたまま保つ関連RDS Proxyなど、一部の接続や構成はautomatic pauseを妨げます。開発用途ならcomputeがpauseすると思い込まず、実際のcluster設定とactivityを確認します。

[AWS CLI describe-db-clusters reference](https://docs.aws.amazon.com/cli/latest/reference/rds/describe-db-clusters.html)には`ServerlessV2ScalingConfiguration`内の値が記載されています。以下の読み取り専用例では、training clusterは作成済みとします。例示cluster名とRegionをsandboxの値へ置き換えます。

```bash
aws rds describe-db-clusters --region eu-west-1 \
  --db-cluster-identifier dev-training \
  --query 'DBClusters[0].{Cluster:DBClusterIdentifier,Minimum:ServerlessV2ScalingConfiguration.MinCapacity,Maximum:ServerlessV2ScalingConfiguration.MaxCapacity,PauseAfterSeconds:ServerlessV2ScalingConfiguration.SecondsUntilAutoPause}' \
  --output json
```

対応するzero minimumとidle intervalを設定した上で、本当にpauseする時刻を試験します。Database Insightsとcluster capacity metricを確認し、resume後に最初の接続からquery成功までの時間を記録します。storage、backupなど継続費用も比較に残します。毎分再接続するprobeがあれば、通常はidleな開発databaseのpause動作を変えることがあります。idle computeの節約額を決める前に、本番相当の接続patternで試験します。

## workloadが安定してからcommitmentを見直す

Reserved DB Instanceは条件に合うRDS利用にbilling discountを提供します。AWSは、記載されたdatabase serviceと現行instance generationにまたがる対象利用向けDatabase Savings Plansも提供しています。plan rateのcoverageと、組織の変更計画に対するeligible usageを比較します。commitmentでdatabase請求の他の項目がなくなるわけではありません。現在の利用が対象か確認し、object storage、snapshot、transferの費用をcommit baselineへ含めないようにします。見積もりと前提を承認記録に残します。

pilot後に月末query response、end-user latency、DynamoDB消費、開発capacityを確認します。workloadとretention期間が比較可能な費用を比べます。1つの請求項目が安くなっても、別serviceへ処理を移したことで総額が上がる場合があります。削減と記録する前にcache、data transfer、analytics scan、保持snapshotを加算します。残すbackupから復旧できることも確認します。

:::exam-lens 使われていないresourceを特定して費用を下げる
DynamoDB capacity modeは実測request需要から選びます。workloadとclusterが対応する場合にAurora Serverless v2 scalingとpauseを使います。安価なread方式やreplicaは実query patternに合わせます。必要capacityを確認した後に料金commitmentを検討します。
:::

## 保守時間帯と復旧訓練の費用を含める

翌月のdatabase費用を比べる前に、training clusterをworkload別にtagし、replay、snapshot restore、schema migration、replica試験があった期間を記録します。検証中のclusterは普通の夜間より多くread処理する場合があります。そのactivityを通常trafficに合わせて月額費用を予測します。利用者増加を見込んだ別の予測も残します。

開発clusterでは、静穏時間後の最初の接続試行からquery成功までを測定します。application response timeには別の受け入れ基準を設定します。pauseでcompute費用を減らせても、retryにより最初のrequestが遅れることがあります。開発作業が遅延を許容するなら、その環境で構成を維持し、静穏時間が続いているか定期的に確認します。
:::
