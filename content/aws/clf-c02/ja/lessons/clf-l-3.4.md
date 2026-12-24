---
id: clf-l-3.4
exam: clf-c02
exam_version: "exam guide revision 1.3 (2026-10-29), latest on the revisions page"
objective_ids: [clf-3.4]
lang: ja
title: "AWS database: RDS、Aurora、DynamoDB、purpose-built engine"
summary: "managed と self-managed database、relational と NoSQL、read replica と Multi-AZ failover、AWS DMS migration を使い分けます。"
origin: ai-draft
sources:
  - url: https://docs.aws.amazon.com/AmazonRDS/latest/UserGuide/Welcome.html
    title: "What is Amazon RDS? (AWS documentation)"
    checked: 2026-11-24
    expect: ["relational database", "Db2"]
  - url: https://docs.aws.amazon.com/AmazonRDS/latest/AuroraUserGuide/CHAP_AuroraOverview.html
    title: "What is Amazon Aurora? (AWS documentation)"
    checked: 2026-11-24
    expect: ["MySQL", "PostgreSQL"]
  - url: https://docs.aws.amazon.com/amazondynamodb/latest/developerguide/Introduction.html
    title: "What is Amazon DynamoDB? (AWS documentation)"
    checked: 2026-11-24
    expect: ["serverless", "NoSQL"]
  - url: https://docs.aws.amazon.com/AmazonElastiCache/latest/dg/WhatIs.html
    title: "What is Amazon ElastiCache? (AWS documentation)"
    checked: 2026-11-24
    expect: ["cache", "Valkey"]
  - url: https://docs.aws.amazon.com/neptune/latest/userguide/intro.html
    title: "What Is Amazon Neptune? (AWS documentation)"
    checked: 2026-11-24
    expect: ["graph"]
  - url: https://docs.aws.amazon.com/documentdb/latest/developerguide/what-is.html
    title: "What is Amazon DocumentDB? (AWS documentation)"
    checked: 2026-11-24
    expect: ["MongoDB"]
  - url: https://docs.aws.amazon.com/dms/latest/userguide/Welcome.html
    title: "What is AWS Database Migration Service? (AWS documentation)"
    checked: 2026-11-24
    expect: ["migrate"]
  - url: https://docs.aws.amazon.com/AmazonRDS/latest/UserGuide/Concepts.MultiAZSingleStandby.html
    title: "Multi-AZ DB instance deployments for Amazon RDS (AWS documentation)"
    checked: 2026-12-24
    expect: ["standby DB instance", "can't use a standby replica to serve read traffic"]
  - url: https://docs.aws.amazon.com/cli/latest/reference/rds/describe-db-instances.html
    title: "describe-db-instances (AWS CLI Command Reference)"
    checked: 2026-12-24
    expect: ["Describes provisioned RDS instances", "DBInstanceIdentifier"]
review:
  expert: { by: "", date: "" }
  second: { by: "", date: "" }
status: draft
---

:::brief 旅行予約 database の modernize
旅行予約 platform は on-premises の Oracle を運用し、DBA が四半期ごとに patch と backup test に 2 日を使っています。昨年は drive 障害で 6 時間停止しました。mobile team は flash-sale cart に single-digit millisecond latency を求め、fraud analyst は共有 credit card と device のつながりを調査したいと考えています。workload に合う managed database と AWS DMS を選びます。
:::

ある旅行予約会社が、自社データセンターの 2 台のサーバーで Oracle を運用しています。データベースチームは四半期ごとに 2 日間をパッチ適用とバックアップ確認に費やしており、昨年はディスク障害により 6 時間の停止が発生しました。新しいモバイルアプリでは、フラッシュセール時を含めあらゆる規模で数ミリ秒以内に応答するショッピングカート用ストアが必要です。不正対策チームは、カード、デバイス、住所を共有する関連アカウントの不正グループを見つけ出したいと考えています。データリードに次のチケットが割り当てられました。「各要件に適したデータベースを提案し、1 時間未満のダウンタイムで Oracle を移行する方法を示してください。」

## Self-managed EC2 database と AWS managed database service を比較する

### 自己管理型かマネージド型か

AWS でデータベースを運用する方法は 2 つあります。

| アプローチ | 顧客の管理範囲 | AWS の管理範囲 | 選ぶべき場面 |
|---|---|---|---|
| **Amazon EC2 上のデータベース** | エンジン導入、パッチ適用、バックアップ、レプリケーション、フェイルオーバー、OS | ハードウェア、ハイパーバイザー | 特殊なエンジンやバージョン、OS レベルのアクセスが必要な場合 |
| **マネージドデータベースサービス** | スキーマ、データ、ユーザー、チューニング、選択した設定 | プロビジョニング、パッチ適用、バックアップ、フェイルオーバー、ハードウェア | ほとんどのワークロード。定型作業を削減したい場合 |

四半期ごとのパッチ適用やバックアップ作業の週末対応こそ、マネージドサービスによって削減できる業務です。

### リレーショナルデータベース: Amazon RDS

**リレーショナルデータベース**は行と列から成るテーブルにデータを格納し、リレーションシップを強制し、SQL でクエリを実行します。**Amazon Relational Database Service (Amazon RDS)** は、リレーショナルエンジンをマネージドサービスとして実行します。対応エンジンには MySQL、PostgreSQL、MariaDB、Oracle、Microsoft SQL Server、IBM Db2 があります。RDS は次を自動で処理します。

- **自動バックアップ**（ポイントインタイムリカバリ対応）および手動スナップショット。
- 選択したメンテナンスウィンドウ内での**パッチ適用**。
- **マルチ AZ 配置**: 別のアベイラビリティゾーンにスタンバイを配置し、自動フェイルオーバーを実現します。
- **リードレプリカ**: 読み取りトラフィックを処理し、プライマリの負荷を軽減するコピーです。

### Amazon Aurora

**Amazon Aurora** は、AWS がクラウド向けに構築したリレーショナルデータベースエンジンで、**MySQL** および **PostgreSQL** と互換性があります。ストレージ層は複数のアベイラビリティゾーンに分散されており、自動的に拡張します。**Aurora Serverless** は需要に応じてキャパシティを調整します。MySQL または PostgreSQL の互換性を保ちながら、標準の RDS エンジンよりも高いパフォーマンスと可用性が必要な場合に Aurora を選びます。

### NoSQL: Amazon DynamoDB

**NoSQL** データベースは、キーバリューペアやドキュメントなどの柔軟な形式でデータを格納し、水平方向にスケールします。**Amazon DynamoDB** は、キーバリューおよびドキュメントデータ向けの**サーバーレス NoSQL** データベースです。テーブルを作成してプライマリキーを選ぶだけで、サーバーやインスタンスサイズを意識する必要はありません。あらゆる規模で 1 桁ミリ秒のパフォーマンスを提供します。**オンデマンド**キャパシティはリクエスト単位で課金され、**グローバルテーブル**は複数リージョン間でデータをレプリケートします。ショッピングカートには DynamoDB が適しています。

### 専用データベース（Purpose-built databases）

| 要件 | サービス | 特徴 |
|---|---|---|
| インメモリキャッシュ、セッションストア | **Amazon ElastiCache** | Valkey、Redis OSS、Memcached に対応。データベースの前段でマイクロ秒単位の読み取りを提供 |
| 耐久性のあるインメモリデータベース | **Amazon MemoryDB** | Valkey および Redis OSS と互換性があり、耐久性を備える |
| グラフ構造の関係性 | **Amazon Neptune** | 不正グループ検出、ソーシャルネットワーク、レコメンデーショングラフ |
| MongoDB 互換の JSON ドキュメント | **Amazon DocumentDB** | MongoDB ドライバーを使用するドキュメントワークロード |
| 分析用データウェアハウス | **Amazon Redshift** | 大規模な分析クエリ（分析レッスンで詳述） |

### リレーショナルと NoSQL の比較

| 観点 | リレーショナル（RDS、Aurora） | NoSQL（DynamoDB） |
|---|---|---|
| データ構造 | 固定スキーマ、関連するテーブル | 柔軟な項目、キーベースのアクセス |
| クエリ | 複雑な結合（JOIN）やアドホック SQL | キーによる既知のアクセスパターン |
| スケーリング | 主に垂直スケールとリードレプリカ | 水平スケール、事実上無制限 |
| 主な用途 | 注文管理、会計、ERP | カート、セッション、ユーザープロファイル、ゲーム状態 |

### データベースの移行: AWS DMS

**AWS Database Migration Service (AWS DMS)** は、ソースデータベースから AWS 上のターゲットへデータを移行します。移行中もソースデータベースは稼働し続け、切り替え（カットオーバー）まで DMS が変更を継続的にレプリケートできるため、ダウンタイムを短く抑えられます。**同種移行**（Oracle から Oracle）と**異種移行**（Oracle から Aurora PostgreSQL）の両方に対応しています。異種移行では、**AWS Schema Conversion Tool** や DMS Schema Conversion がスキーマとコードオブジェクトを変換します。

## Purpose-built AWS database decision matrix

DMS は source が online で traffic を受けている間に full load と ongoing change data capture (CDC) を行います。homogeneous migration は Oracle から RDS Oracle のように同一 engine 間で移行します。heterogeneous migration は Oracle から Aurora PostgreSQL などへ移り、schema conversion と application test が必要です。

```bash
# Read the verified configuration of one training DB instance. This is a read-only request.
aws rds describe-db-instances \
  --db-instance-identifier ledger-train \
  --query 'DBInstances[0].{Status:DBInstanceStatus,MultiAZ:MultiAZ,Endpoint:Endpoint.Address,Public:PubliclyAccessible}' \
  --region eu-west-1 \
  --output json
```

```json
{
  "Status": "available",
  "MultiAZ": true,
  "Endpoint": "ledger-train.abcexample.eu-west-1.rds.amazonaws.com",
  "Public": false
}
```

## AWS Database Migration Service (AWS DMS) で downtime を抑える

標準的な RDS Multi-AZ DB instance は別 AZ に同期 standby を保持し、可用性と managed failover を提供します。standby は reporting read endpoint ではありません。read replica は非同期複製で read-only query を受けられるため writer 負荷を下げますが、replica lag が起きます。RDS Multi-AZ DB cluster は writer と 2 reader instance を持つ別 deployment type です。すべての Multi-AZ 表記が同じ read behavior とは限らないため、実際の deployment type を確認します。

この fixture の `Status: available`、`MultiAZ: true`、`Public: false` は現在の設定を示しますが、実 failover、復旧時間、client reachability、query latency を証明しません。identifier と endpoint は架空です。5 倍の同時 reporting query で p95 latency と writer CPU を測定し、非 production で failover と再接続時間を試験します。threshold を超えた場合は app connection を以前の writer endpoint に戻す rollback を準備します。

## failover 保護と read capacity を分ける

DMS task が動作するだけでは target schema や application の準備ができた証明ではありません。heterogeneous migration では stored procedure、data type、sequence、SQL function、vendor-specific syntax を個別に確認し、conversion output を必要に応じて修正します。full load 中は task status と table statistics を確認し、CDC が追いついた後に代表 table の row count、application read、test write を比較します。cutover 前に最大 replication lag と write-freeze window を service owner と合意します。

受け入れに失敗したら cutover を止め、source を authoritative writer のまま維持します。source と target に同時 write させず、production write 後に DNS を戻すだけで安全に rollback できると思わないでください。change plan に write 停止、log 保全、authoritative database の判断、target-only change の reconciliation を明記します。移行後は backup、monitoring、owner sign-off を確認してから旧 database を廃止します。

## engine migration を copy ではなく change として計画する

データリードは提案書をまとめます。

```text
要件                          サービス                      理由
予約データベース（Oracle）    Amazon RDS for Oracle、       同じエンジン、パッチとバックアップを
                              マルチ AZ                     自動化、第 2 AZ にスタンバイを配置
ショッピングカート            Amazon DynamoDB、オンデマンド あらゆる規模で数ミリ秒応答、
                                                            サーバー不要、リクエスト課金
セッション・検索キャッシュ    Amazon ElastiCache (Valkey)   ホットデータのマイクロ秒読み取り
不正グループ検出              Amazon Neptune                共有カード、デバイス、住所をまたぐ
                                                            グラフクエリ
移行                          AWS DMS（フルロードと         ソースを稼働させたまま移行し、
                              継続レプリケーション）        短い変更ウィンドウで切り替え
```

### Oracle の切り替え計画

1. マルチ AZ、バックアップ保持期間、および予約ピーク時間帯外のメンテナンスウィンドウを設定して RDS for Oracle インスタンスを作成します。
2. DMS レプリケーションインスタンス、ソースおよびターゲットのエンドポイント、そして**フルロードと変更データキャプチャ（CDC）**を行うタスクを作成します。
3. 古いサーバーで予約処理を受け付けながらフルロードを完了させます。その後、DMS が継続的な変更を適用します。
4. 変更ウィンドウ内でソースへの書き込みを停止し、DMS に最後の変更を適用させた後、アプリケーションの接続先を RDS エンドポイントに切り替えてテストします。
5. フォールバック用として、古いサーバーを 1 週間読み取り専用で残しておきます。

### チームが引き続き管理する設定

```text
aws rds create-db-instance --db-instance-identifier bookings-prod --engine oracle-se2 --db-instance-class db.m6i.xlarge --allocated-storage 500 --multi-az --backup-retention-period 14 --storage-encrypted --master-username admin --manage-master-user-password
```

このコマンドは、マネージドサービスであっても顧客が決めるべき項目を示しています。エンジン、サイズ、ストレージ、マルチ AZ、バックアップ保持期間、暗号化です。マスターパスワードはコマンドラインに直接書かず、AWS Secrets Manager に保存されます。

### よくある落とし穴

- **人件費を考慮せずに節約目的で EC2 上にデータベースを構築すること。** パッチ適用、バックアップ、フェイルオーバーは大きな作業負荷であり、RDS なら自動化できます。
- **マルチ AZ とリードレプリカを混同すること。** マルチ AZ は自動フェイルオーバーによる可用性のための機能です。リードレプリカは読み取り性能をスケールするための機能です。
- **複雑な結合やアドホックレポートに DynamoDB を選ぶこと。** NoSQL は既知のアクセスパターンに適しており、複雑なクエリにはリレーショナルが適しています。
- **Aurora を独自の SQL 方言だと思い込むこと。** MySQL および PostgreSQL と互換性があります。
- **ElastiCache を唯一の信頼できるデータソース（System of Record）として扱うこと。** キャッシュであるため、正本データはデータベースに保持してください。

### 試験のポイント

- EC2 上のデータベースとマネージドデータベースサービスの違いを説明する。
- リレーショナル要件には RDS または Aurora を、サーバーレス NoSQL 要件には DynamoDB を選ぶ。
- 専用データベースの要件を ElastiCache、MemoryDB、Neptune、DocumentDB に対応づける。
- マルチ AZ とリードレプリカがそれぞれ何を提供するかを把握する。
- 異種エンジン間を含め、最小限のダウンタイムでデータベースを移行するサービスとして AWS DMS を識別する。

### まとめ

- マネージドデータベースは、プロビジョニング、パッチ適用、バックアップ、フェイルオーバーの作業をチームから取り除きます。
- RDS は MySQL、PostgreSQL、MariaDB、Oracle、SQL Server、Db2 を実行し、Aurora は AWS の MySQL および PostgreSQL 互換エンジンです。
- DynamoDB はあらゆる規模で 1 桁ミリ秒のパフォーマンスを提供するサーバーレス NoSQL です。
- ElastiCache はキャッシュ、Neptune はグラフ、DocumentDB は MongoDB 互換ドキュメントを扱います。
- AWS DMS はソースを稼働させたままデータベースを移行します。

:::predict 確認前に予測する: Amazon RDS application に (1) AZ 障害時の自動 failover と、(2) primary を過負荷にせず read-only reporting query を 5 倍処理する capacity が必要です。どの 2 機能を使いますか。
**1. RDS Multi-AZ** は別 AZ の synchronous standby によって高可用性と自動 failover を提供します。**2. RDS Read Replica** は非同期複製で read-heavy traffic を分散します。
:::
:::warning database の混同
- Multi-AZ は可用性/failover、Read Replica は read scaling です。standby を reporting 用 reader と決めつけないでください。
- ad-hoc SQL join は relational RDS/Aurora に向き、DynamoDB は大規模 key-based access に向きます。
- ElastiCache は cache であり durable primary database ではありません。durable Valkey/Redis-compatible database が必要なら MemoryDB を検討します。
:::
:::exam-lens CLF-C02 Domain 3 (clf-3.4) の確認点
- RDS は relational、Aurora は MySQL/PostgreSQL-compatible、DynamoDB は serverless NoSQL、ElastiCache は cache、MemoryDB は durable in-memory、Neptune は graph、DocumentDB は MongoDB-compatible JSON です。
- Multi-AZ failover と Read Replica read scaling を区別します。
- downtime を抑える migration には AWS DMS を選び、engine 変更時は schema conversion と application test を計画します。
:::
