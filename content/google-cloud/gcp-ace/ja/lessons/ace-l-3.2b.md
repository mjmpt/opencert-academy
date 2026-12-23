---
id: ace-l-3.2b
exam: gcp-ace
exam_version: "exam guide current on 2026-11-22 (PDF carries no date)"
objective_ids: [ace-3.2]
lang: ja
title: "データベースの管理: バックアップ、レプリカ、フェイルオーバー、BigQuery の運用"
summary: "Cloud SQL、Spanner、Firestore、BigQuery の運用として、バックアップ、ポイントインタイム リカバリ、レプリカ、メンテナンス、エクスポート、コスト管理を行います。"
origin: ai-draft
sources:
  - url: https://cloud.google.com/sql/docs/mysql/backup-recovery/backups
    title: "Cloud SQL backups overview (Google Cloud)"
    checked: 2026-11-23
    expect: ["backup"]
  - url: https://cloud.google.com/sql/docs/mysql/replication
    title: "Cloud SQL replication (Google Cloud)"
    checked: 2026-11-23
    expect: ["read replica"]
  - url: https://cloud.google.com/sql/docs/mysql/high-availability
    title: "Cloud SQL high availability (Google Cloud)"
    checked: 2026-11-23
    expect: ["high availability"]
  - url: https://cloud.google.com/bigquery/docs/introduction
    title: "BigQuery overview (Google Cloud)"
    checked: 2026-11-23
    expect: ["bigquery"]
review:
  expert: { by: "", date: "" }
  second: { by: "", date: "" }
status: draft
---

:::brief 運用シナリオ
アプリケーション開発者が 14:05 に注文データベースに対して `WHERE` 句のない不正な `UPDATE` を実行しました。その日の残りのデータを失うことなく、14:04 時点の状態にデータを復元する必要があります。同じ週の後半には、レポート チームの重いクエリによってアプリケーションの速度が低下し、ゾーン障害がシミュレートされ、さらに BigQuery の請求額が増加しました。バックアップ、レプリカ、フェイルオーバー テスト、クエリ制御を使用します。
:::

## DB バックアップ、レプリカ、BigQuery 運用

### Cloud SQL のバックアップとリカバリ

Cloud SQL には次の保護メカニズムがあります。

| メカニズム | 提供される機能 | メモ |
|---|---|---|
| **自動バックアップ** | 指定した時間枠での毎日のバックアップ (指定日数保持) | 同じインスタンスまたは新しいインスタンスへ復元できます |
| **オンデマンド バックアップ** | 任意のタイミングでのバックアップ | 削除するまで保持されます |
| **ポイントインタイム リカバリ (PITR)** | 保持期間内の任意の秒への復元 | バイナリ ログまたは先行書き込みログ (WAL) の有効化と自動バックアップが必要です |

復元では、既存のインスタンス上にデータを書き込む (上書きする) か、**新しいインスタンス**を作成します。誤った更新の場合は、PITR を使用して**新しいインスタンス** (クローン) に復元し、破損した行だけをコピーして戻すことで、その後の正常な書き込みを失わずに済みます。バックアップはエクスポートと同じではありません。**エクスポート**は SQL または CSV を Cloud Storage に書き出し、ポータブルですが、特定時点のコピーであり PITR は備えていません。

### 高可用性、レプリカ、フェイルオーバー

**高可用性 (HA)** は、同じリージョンの別のゾーンにスタンバイを配置し、同期的にレプリケートします。プライマリに障害が発生すると、Cloud SQL は自動的に**フェイルオーバー**し、接続 IP は維持されます。これはゾーン障害やメンテナンスから保護するものであり、不正なクエリからは保護しません。**リード レプリカ**はデータを非同期にコピーし、別のリージョンに配置することもでき、リージョン災害時には手動の**昇格 (promotion)** を行えます。レプリカは読み取りやレポート処理を処理し、プライマリの負荷を軽減します。

### メンテナンス

Cloud SQL は、選択した**メンテナンス ウィンドウ**内に更新を適用し、忙しい時期を保護する拒否期間もオプションで設定できます。HA によって影響が軽減されない限り、メンテナンスでは短い再起動が発生します。ピーク時間帯を避けてウィンドウを計画します。

### Spanner、Firestore、Bigtable の運用

**Spanner** はバックアップ、古い読み取り (stale reads) によるポイントインタイム リカバリ、およびオンラインでのコンピュート容量の追加・削除をサポートしています。**Firestore** はスケジュールされたバックアップ、保持期間付き PITR、Cloud Storage へのエクスポートをサポートしています。**Bigtable** はテーブル単位のバックアップとクラスタ間のレプリケーションをサポートしており、マルチクラスタ ルーティングによって高可用性を実現します。

### BigQuery の運用

BigQuery には**タイム トラベル** (デフォルトで過去 7 日以内の任意の時点としてテーブルをクエリ可能、調整可) と、その後の Google 主導の復旧用フェイルセーフ期間があります。コストを制御するには、**パーティション**列と**クラスタ**列を使用し、必要な列のみを選択し、`LIMIT` を慎重に使い (非クラスタ化テーブルではスキャン バイト数は減りません)、クエリごとの**最大請求バイト数**を設定し、**ドライ ラン**で見積もりを行い、オンデマンドまたはキャパシティ (スロット) 料金を選択します。データセットにはアクセス制御と、古いデータを自動削除する**テーブルの有効期限**設定があります。

## 状態保護とクエリコスト調整

注文データを復元します。ミスの直前の時点にインスタンスのクローンを作成します。

```bash
gcloud sql instances clone orders-db orders-db-recovered \
  --point-in-time='2026-11-20T14:04:00.000Z'
```

クローン内のデータを確認し、SQL で破損した行をコピーして戻すか、テーブルをエクスポートしてインポートします。

```bash
gcloud sql export sql orders-db-recovered gs://retail-db-exports/orders-1404.sql.gz \
  --database=orders --offload
```

元のインスタンスに、毎日のバックアップ、PITR、HA を一度に設定します。

```bash
gcloud sql instances patch orders-db \
  --backup-start-time=02:00 --retained-backups-count=14 \
  --enable-point-in-time-recovery --retained-transaction-log-days=7 \
  --availability-type=REGIONAL \
  --maintenance-window-day=SUN --maintenance-window-hour=3
```

レポートと災害復旧のために別リージョンにリード レプリカを追加し、フェイルオーバーをテストします。

```bash
gcloud sql instances create orders-db-replica --master-instance-name=orders-db --region=europe-west1
gcloud sql instances failover orders-db
```

`failover` コマンドはスタンバイをプライマリに切り替え、ゾーン障害をシミュレートします。アプリケーションがエラーなく再接続することを確認したうえで、メンテナンス ウィンドウ内で実行します。

BigQuery については、実行前にコストを見積もり、上限を設定してテーブルを復元します。

```bash
bq query --use_legacy_sql=false --dry_run \
  'SELECT user_id, COUNT(*) FROM `ecom-data-dev-4823.clickstream.events` WHERE event_date = "2026-11-20" GROUP BY user_id'

bq query --use_legacy_sql=false --maximum_bytes_billed=50000000000 \
  'SELECT user_id, COUNT(*) FROM `ecom-data-dev-4823.clickstream.events` WHERE event_date = "2026-11-20" GROUP BY user_id'

bq cp ecom-data-dev-4823:clickstream.events@-3600000 ecom-data-dev-4823:clickstream.events_restored
bq update --time_partitioning_expiration 7776000 ecom-data-dev-4823:clickstream.events
```

`@-3600000` デコレーターは 1 時間前 (ミリ秒単位) の状態のテーブルを読み取り、タイム トラベル復元を行います。最後のコマンドは 90 日より古いパーティションを自動的に削除します。

### 復旧オプションの比較

| 問題 | 解決策 |
|---|---|
| 既知の時刻における不正な更新 | クローンに PITR 復元し、行をコピーして戻す |
| ゾーン障害 | HA 自動フェイルオーバー |
| リージョン障害 | クロスリージョン レプリカを昇格する |
| 削除された BigQuery テーブル | タイム トラベルまたはテーブル スナップショット |
| ポータブルなコピーが必要 | Cloud Storage へのエクスポート |

### 復旧目標の選択

すべての復旧計画は 2 つの数値から始まります。**目標復旧時点 (RPO)** は許容できるデータ損失量であり、**目標復旧時間 (RTO)** は許容できるダウンタイムです。夜間のバックアップのみの場合、RPO は 24 時間近くになります。PITR を使用すると数秒から数分に短縮されます。HA フェイルオーバーの RTO はリージョン内で 1 ～ 2 分程度です。クロスリージョン レプリカの昇格では、RTO は数分から数時間、RPO はレプリケーション ラグ (Monitoring でレプリカ ラグとして確認可能) と等しくなります。これらの目標を Runbook に記載し、少なくとも年 1 回テストします。

セキュリティは運用の一部です。IAM でバックアップやインスタンスを削除できるユーザーを制限し、本番インスタンスで**削除保護**を有効にして誤削除が必ず失敗するようにし、ポリシーで求められる場合は顧客管理の暗号鍵を使用します。監査ログには `cloudsql.instances.delete` や `cloudsql.instances.restoreBackup` などの管理アクションが記録されます。本番環境でこれらにアラートを設定しておけば、ユーザーからの苦情で気づくのではなく数分で危険な操作を検知できます。

## 運用上の注意点

- **本番インスタンスに上書き復元する。** エラー後の正常な書き込みまで失われます。まずクローンを作成します。
- **PITR がない。** 毎日のバックアップだけでは最大 1 日分のデータが失われます。
- **レプリカを HA として使う。** レプリカは自動フェイルオーバーしません。
- **プライマリでレポートを実行する。** 重いクエリはアプリケーションを遅くするため、レプリカに送ります。
- **無制限の BigQuery クエリ。** パーティション フィルターと最大請求バイト数を設定します。
- **障害発生時に初めてフェイルオーバーを試す。** メンテナンス ウィンドウ内で事前に練習します。

:::warning BigQuery on-demand料金はscanしたbyte数で決まる
幅広いcolumnを持つpetabyte規模tableに`SELECT *`を実行すると、全columnがscanされ、予想外の料金がすぐに発生します。date/timestampで**partition**し、**cluster**したtableを使います。必要なcolumnだけを選び、ad-hoc query前にquery validatorのbyte見積もりまたは`--dry_run`を確認します。
:::

:::predict production **Cloud SQL** instanceが`us-central1`の1つのzoneにあり、そのzone障害時に自動failoverが必要です。regional high availabilityを提供する構成変更は何ですか。
**Cloud SQL High Availability (HA)**を有効にし、同じregionの別zoneに同期する**standby instance**を用意します。**read replica**はread trafficを非同期に分散するもので、自動HA failoverの代わりにはなりません。
:::

production Cloud SQL databaseで**automated backup**と**point-in-time recovery (PITR)**が有効か確認します。少なくとも四半期に1回は使い捨てtest instanceへrestoreをrehearseし、想定ではなく実際の復旧手順を確認します。

BigQueryのslot使用量、reservation commitment、scheduled query失敗を中央のobservability画面で監視します。繁忙時間に重いBI dashboardが緊急運用queryを圧迫しないようにします。

障害前にnon-production datasetでCloud SQL PITR timestampとBigQuery time-travel queryを試験します。on-call engineerが緊急時にも落ち着いて復旧を実行できます。

:::exam-lens 試験で問われるポイント
- 想定される障害に応じて、バックアップ、PITR、HA、またはレプリカを選択します。
- 正常なデータを上書きせずに特定時点へ復元します。
- メンテナンス ウィンドウを設定し、どの操作で再起動が発生するかを把握します。
- パーティション、ドライ ラン、バイト上限で BigQuery のコストを制御します。
- タイム トラベルとテーブルの有効期限を理解します。
:::
