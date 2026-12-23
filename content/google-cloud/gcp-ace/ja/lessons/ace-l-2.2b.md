---
id: ace-l-2.2b
exam: gcp-ace
exam_version: "exam guide current on 2026-11-22 (PDF carries no date)"
objective_ids: [ace-2.2]
lang: ja
title: "データベースの選択: Cloud SQL、Spanner、Firestore、Bigtable、BigQuery"
summary: "データ要件を適切なマネージド データベースまたは分析サービスと照合し、最初のインスタンスを作成します。"
origin: ai-draft
sources:
  - url: https://cloud.google.com/sql/docs/mysql/high-availability
    title: "Cloud SQL high availability (Google Cloud)"
    checked: 2026-11-23
    expect: ["high availability"]
  - url: https://cloud.google.com/spanner/docs/overview
    title: "Spanner overview (Google Cloud)"
    checked: 2026-11-23
    expect: ["spanner"]
  - url: https://cloud.google.com/firestore/docs/overview
    title: "Firestore overview (Google Cloud)"
    checked: 2026-11-23
    expect: ["firestore"]
  - url: https://cloud.google.com/bigtable/docs/overview
    title: "Bigtable overview (Google Cloud)"
    checked: 2026-11-23
    expect: ["bigtable"]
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
4 つのチームが同じ週にデータベースを要求します。Orders には、1 つの地域で実行される Web ショップのトランザクションを含むリレーショナル データベースが必要です。グローバル台帳には、大陸間での強い一貫性が必要です。モバイル アプリには、オフライン同期を備えた柔軟なドキュメントが必要です。分析グループは SQL を使用して 20 TB のクリックストリーム ログをクエリしたいと考えています。また、IoT チームは 1 秒あたり数百万のセンサー書き込みを取り込み、それらをキーで読み取る必要があります。それぞれにサービスを選択する必要があります。
:::

## Google Cloud データベースサービスの比較

### 1 つの表による選定基準

| サービス | タイプ | スケーリング | 適した用途 | 適さない用途 |
|---|---|---|---|---|
| Cloud SQL | リレーショナル (MySQL、PostgreSQL、SQL Server) | 垂直方向、リード レプリカ | 一般的な Web アプリ、リフト アンド シフト | グローバル規模の書き込み |
| AlloyDB for PostgreSQL | リレーショナル、PostgreSQL 互換 | 垂直方向、読み取りプール | 要求の厳しい PostgreSQL や分析負荷の高いワークロード | ごく小規模なアプリ |
| Spanner | リレーショナル、水平スケーリング | 水平方向、グローバル | グローバルで一貫性のあるトランザクション、超大規模 | 小さくシンプルなアプリ |
| Firestore | ドキュメント (NoSQL) | 自動 | モバイル/Web アプリ、柔軟なスキーマ、オフライン同期 | 複雑なリレーショナル結合 |
| Bigtable | ワイドカラム NoSQL | ノード単位で水平方向 | 時系列、IoT、行キーによる超高速スループット | アドホック SQL、複数行トランザクション |
| BigQuery | サーバーレス データ ウェアハウス | 自動 | 大規模データセットに対する SQL 分析 | 低レイテンシの行単位トランザクション |

最初の切り分けとして、ワークロードが **トランザクション (OLTP)** か **分析 (OLAP)** かを考えます。トランザクション システムは小さなレコードを高速に読み書きし、一貫性を必要とします。分析システムは大量のデータをスキャンして集計や分析に答えます。BigQuery は分析向けで、Cloud SQL、Spanner、Firestore はトランザクション向け、Bigtable は高スループットの Key-Value 型ストアです。

### Cloud SQL

**Cloud SQL** はマネージドの MySQL、PostgreSQL、または SQL Server です。Google がパッチ適用、バックアップ、フェイルオーバーを処理し、ユーザーがスキーマとクエリを管理します。高可用性を実現するには **高可用性 (HA)** オプションを有効にします。これにより、同じリージョン内の別ゾーンに同期レプリケーションと自動フェイルオーバーを備えたスタンバイが配置されます。**リード レプリカ**は読み取り負荷を分散でき、別リージョンにも配置できますが、プライマリの自動フェイルオーバー先にはなりません。ストレージは自動拡張できますが、コンピューティングはマシン サイズを変更してスケールアップ/ダウンするため、短時間の再起動が発生します。

### Spanner

**Spanner** は水平方向にスケーリングし、SQL とスキーマを備えつつリージョン間を含む強い一貫性を提供するリレーショナル データベースです。処理ユニットまたはノード単位でサイズを決め、リージョン構成またはマルチリージョン構成を選択します。1 つの Cloud SQL プライマリで処理できる範囲を超えてリレーショナル モデルをスケールする必要がある場合や、複数の大陸のユーザーから一貫した書き込みが必要な場合に選択します。

### Firestore

**Firestore** はサーバーレスのドキュメント データベースです。データは柔軟なフィールドを持つドキュメントのコレクションとして保存されます。リアルタイム リスナー、クライアント SDK でのオフライン サポート、自動スケーリングを備えています。クエリはインデックスを使用し、利用可能なインデックスと一致する必要があります。モバイル アプリケーションやユーザー プロファイル データに非常に適しています。

### Bigtable

**Bigtable** は非常に低いレイテンシと非常に高いスループットを備えたスパースなワイドカラム NoSQL ストアです。センサー ID と反転タイムスタンプの組み合わせなど、負荷を分散し読み取りパターンに合った **行キー** を設計します。SQL 結合や複数行トランザクションはありません。

### BigQuery

**BigQuery** はストレージとコンピューティングを分離しており、保存データ量とクエリ処理量 (処理バイト数に応じたオンデマンドまたは予約スロット容量) に対して課金され、標準 SQL を実行します。データをバッチ読み込みしたり、ストリーミングしたり、外部テーブルを使って Cloud Storage 上のままクエリしたりできます。**パーティショニング** (通常は日付単位) と **クラスタリング** によりスキャンされるデータ量を削減でき、これが主なコスト管理手段になります。

## 要件に合うデータベースを選ぶ

プライベート IP を使用して、高可用性構成の Cloud SQL for PostgreSQL インスタンスとして注文データベースを作成します。

```bash
gcloud sql instances create orders-db \
  --database-version=POSTGRES_16 \
  --region=europe-west4 \
  --tier=db-custom-4-16384 \
  --availability-type=REGIONAL \
  --network=projects/net-hub-prod/global/networks/retail-vpc \
  --no-assign-ip \
  --backup-start-time=02:00 --enable-point-in-time-recovery

gcloud sql databases create orders --instance=orders-db
gcloud sql users create app --instance=orders-db --password="$(openssl rand -base64 24)"
```

`--availability-type=REGIONAL` は高可用性スタンバイを有効にします。生成されたパスワードはスクリプト内に残さず、Secret Manager に保存してください。

Firestore データベースと、パーティション分割テーブルを備えた BigQuery データセットを作成します。

```bash
gcloud firestore databases create --location=eur3 --type=firestore-native

bq --location=EU mk --dataset ecom-data-dev-4823:clickstream
bq mk --table --time_partitioning_field=event_date --clustering_fields=user_id \
  ecom-data-dev-4823:clickstream.events event_date:DATE,user_id:STRING,page:STRING
```

センサー向けの Bigtable インスタンスとテーブルを作成します。

```bash
gcloud bigtable instances create iot-sensors --display-name="IoT sensors" \
  --cluster-config=id=iot-c1,zone=europe-west4-a,nodes=3
cbt -instance=iot-sensors createtable readings
cbt -instance=iot-sensors createfamily readings m
```

### 5 つのチームのマッピング

| チーム | 選択 | 理由 |
|---|---|---|
| 注文 Web ショップ | Cloud SQL (リージョン HA) | 標準的なリレーショナル、単一リージョン |
| グローバル台帳 | Spanner マルチリージョン | 大陸間での強い一貫性 |
| モバイル アプリ | Firestore | ドキュメント モデル、オフライン同期 |
| クリックストリーム分析 | BigQuery | 数十 TB に対するサーバーレス SQL |
| IoT センサー | Bigtable | 高い書き込みスループット、キーベースの読み取り |

既存データベースの移行は MySQL や PostgreSQL などのエンジンに対応した **Database Migration Service** が担い、継続的レプリケーションを用いて切り替え時のダウンタイムを抑えます。

### 選定後の運用: 接続性、スケーリング、移行

サービスを選ぶことは作業の半分にすぎません。Cloud SQL では、パブリック IP 範囲を許可リストに登録する代わりに、IAM ベースの認可とトラフィック暗号化を行う **Cloud SQL Auth Proxy** または各言語向けコネクタ経由でアプリケーションを接続します。プライベート IP を使用するにはプライベート サービス アクセスが必要であり、VPC 内に Google マネージド サービス用の IP 範囲を予約します。インスタンスのメンテナンス ウィンドウとメンテナンス拒否期間を設定して、繁忙日に再起動が起きないようにできます。

スケーリングの仕組みはサービスごとに異なります。Cloud SQL はマシン ティアを変更してスケールアップ (短時間の再起動を伴う) し、読み取りはレプリカでスケールアウトします。Spanner はオンラインのままノードや処理ユニットを追加します。Firestore は操作なしでスケールしますが、ホット ドキュメントへの 1 秒あたりの書き込み数には上限があります。Bigtable はオンラインでノードを追加して自動的にリバランスします。BigQuery は裏側でコンピューティングをスケールし、予測可能なコストにする場合はスキャンした TB あたりではなくエディション付きの予約スロットを購入できます。

既存データベースの移行について相談を受けた場合は、別の判断として扱います。Database Migration Service は、継続的レプリケーションと制御されたプロモーションによって Cloud SQL や AlloyDB への同種データベース移行を処理します。Oracle から PostgreSQL のような異種データベース移行ではスキーマ変換やアプリケーション変更が必要になるため、テストの工数を見込んでおきます。ファイルや SaaS のデータを分析基盤に取り込むには `bq load` または BigQuery Data Transfer Service を使用し、運用データベースに分析クエリを直接当てず、BigQuery へ複製またはエクスポートして分離します。

最後に、ライセンスとコンプライアンスにも注意してください。Cloud SQL 上の SQL Server は料金にライセンスが含まれていますが、Compute Engine に既存ライセンスを持ち込む場合、規約によってはソールテナント ノードの使用が必要になります。ポリシーで鍵の制御が必要な場合は、Cloud SQL、Spanner、Bigtable、Firestore、BigQuery のいずれでも顧客管理の暗号鍵 (CMEK) で保存データを保護できます。

```oca-lab
{
  "id": "ace-l-2-2b-db-choice",
  "type": "branch",
  "title": "適切な Google Cloud データベース・分析サービスを選択する",
  "prompt": "各ワークロード要件に合致するマネージドデータサービスを選んでください。",
  "trademark": "Google Cloud ドキュメントに基づくシミュレーションです。Google Cloud、gcloud、Compute Engine、GKE、Cloud Storage、Cloud IAM は Google LLC の商標です。OpenCert Academy は Google と提携または推奨されていません。",
  "start": "q1",
  "nodes": {
    "q1": {
      "prompt": "複数大陸にまたがる決済台帳で、リレーショナル SQL、強い ACID 一貫性、水平方向の書き込みスケールが必要です。どれが適しますか。",
      "choices": [
        {
          "label": "Cloud Spanner",
          "next": "q2",
          "verdict": "best",
          "outcome": "強いグローバル一貫性",
          "explain": "Spanner はリレーショナル SQL と外部一貫性・マルチリージョン水平スケールを両立します。"
        },
        {
          "label": "Cloud SQL",
          "verdict": "avoid",
          "outcome": "リージョン単位の書込上限",
          "explain": "Cloud SQL はリージョン型でありグローバルな水平書き込みシャーディングを持ちません。"
        }
      ]
    },
    "q2": {
      "prompt": "分析チームがペタバイト規模の Parquet 出力に対し、クエリ課金のサーバーレス SQL を実行したい場合、どれが適しますか。",
      "choices": [
        {
          "label": "BigQuery",
          "next": "q3",
          "verdict": "best",
          "outcome": "サーバーレス分析基盤",
          "explain": "BigQuery はストレージとコンピュートを分離した大規模 OLAP SQL 基盤です。"
        },
        {
          "label": "Cloud Bigtable",
          "verdict": "avoid",
          "outcome": "低レイテンシ NoSQL 向け",
          "explain": "Bigtable は高スループット時系列/KV 向けであり、アドホック SQL BI 向けではありません。"
        }
      ]
    },
    "q3": {
      "prompt": "IoT 機器群が毎秒 200,000 件のセンサー値を送信し、デバイス ID と時刻で数ミリ秒の参照が必要です。どれが適しますか。",
      "choices": [
        {
          "label": "Cloud Bigtable",
          "verdict": "best",
          "outcome": "低レイテンシのワイドカラム規模",
          "explain": "Bigtable は大規模時系列・IoT 取り込みで数ミリ秒の応答性能を発揮します。"
        },
        {
          "label": "Firestore",
          "verdict": "avoid",
          "outcome": "アプリ文書同期向け",
          "explain": "Firestore は Web/モバイルのドキュメントデータ向けです。"
        }
      ]
    }
  }
}
```

## 運用上の注意点

- **グローバル スケールが必須要件なのに Cloud SQL を選ぶこと。** 単一プライマリには限界があります。水平スケーリングできるリレーショナルの選択肢は Spanner です。
- **BigQuery をアプリケーション データベースとして使うこと。** BigQuery は分析用であり、1 秒あたり数千回の単一行更新向けには作られていません。
- **リード レプリカを高可用性として扱うこと。** フェイルオーバーには HA オプションを有効にし、レプリカは読み取りスケーリングに使用してください。
- **不適切な Bigtable 行キーを設計すること。** タイムスタンプなどの連番キーはホットスポットを引き起こします。書き込みを分散するプレフィックスを追加してください。
- **パーティション分割されていない BigQuery テーブルを使うこと。** フルスキャンになりコストも処理時間も増大します。
- **データベースにパブリック IP を付与すること。** プライベート IP と Cloud SQL Auth Proxy またはコネクタを優先してください。

:::exam-lens 試験で問われるポイント
- ワークロードの種類、規模、一貫性要件、クエリ形式から適切なデータベースを選択します。
- HA オプションでできることと、リード レプリカではできないことを把握します。
- パーティショニング、クラスタリング、クエリ上限設定で BigQuery のコストを抑える方法を理解します。
- Bigtable のパフォーマンスの鍵が行キー設計であることを認識します。
- 基本的な gcloud、bq、cbt コマンドでインスタンスを作成できるようにします。
:::
