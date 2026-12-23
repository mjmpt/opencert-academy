---
id: pca-l-1.3b
exam: gcp-pca
exam_version: "standard exam guide current on 2026-11-24 (case studies: Altostrat Media, Cymbal Retail, EHR Healthcare, KnightMotives Automotive)"
objective_ids: [pca-1.3]
lang: ja
title: "Google Cloudでのストレージとデータベースの選択"
summary: "オブジェクト、ファイル、ブロック、データベースのサービスを選ぶ方法を説明します。Cloud Storageのクラスとロケーション、Filestore、永続ディスク、Cloud SQL、AlloyDB、Spanner、Firestore、Bigtable、Memorystore、BigQueryを、アクセスパターンと規模で使い分けます。"
origin: ai-draft
sources:
  - url: https://cloud.google.com/storage/docs/storage-classes
    title: "Cloud Storage storage classes"
    checked: 2026-11-24
    expect: ["nearline", "coldline"]
  - url: https://cloud.google.com/spanner/docs/overview
    title: "Spanner overview"
    checked: 2026-11-24
    expect: ["spanner"]
  - url: https://cloud.google.com/bigtable/docs/overview
    title: "Bigtable overview"
    checked: 2026-11-24
    expect: ["bigtable"]
  - url: https://cloud.google.com/firestore/docs/overview
    title: "Firestore overview"
    checked: 2026-11-24
    expect: ["firestore"]
  - url: https://cloud.google.com/alloydb/docs/overview
    title: "AlloyDB overview"
    checked: 2026-11-24
    expect: ["alloydb"]
  - url: https://cloud.google.com/filestore/docs/overview
    title: "Filestore overview"
    checked: 2026-11-24
    expect: ["filestore"]
review:
  expert: { by: "", date: "" }
  second: { by: "", date: "" }
status: draft
---

:::brief グローバル決済サービスでSpanner、Cloud SQL、Bigtableを比較する
コネクテッドカーの会社は、200万台の車両から10秒ごとにテレメトリを収集しています。顧客アカウントとサブスクリプションを管理し、無線で配信するソフトウェアのイメージを保存し、グローバルな部品発注システムを運用し、データサイエンティストが5年分の運転データを分析できるようにしています。現在のプラットフォームは、すべてを1つの大きなPostgreSQLデータベースに入れており、負荷がかかると障害を起こします。アーキテクトは、データの種類ごとに適切なストレージサービスを選ばなければなりません。
:::

## オブジェクト、リレーショナル、分析、NoSQLストレージを使い分ける

### ストレージの種類

- **オブジェクトストレージ（Cloud Storage）**: 任意の大きさのファイルやBLOBを、APIを通じてキーでアクセスします。耐久性が非常に高く、無制限にスケールします。クラスは、**Standard**（頻繁なアクセス）、**Nearline**（約1か月に1回、最低保存期間30日）、**Coldline**（約3か月に1回、最低保存期間90日）、**Archive**（約1年に1回、最低保存期間365日）です。ロケーションは、リージョナル、**デュアルリージョン**、または**マルチリージョン**です。
- **ファイルストレージ（Filestore）**: POSIXファイルシステムを必要とするアプリケーション（コンテンツ管理、レンダリング、リフトアンドシフトのアプリ）向けのマネージドNFS共有です。
- **ブロックストレージ（Persistent DiskとHyperdisk）**: VM向けのディスクです。ゾーナルまたはリージョナルで、性能の階層があります。

### データベース

| サービス | モデル | 強み | 典型的な用途 |
|---|---|---|---|
| Cloud SQL | リレーショナル（MySQL、PostgreSQL、SQL Server） | マネージドで、慣れ親しんでいて、リージョン内で高可用性 | 業務アプリ、Webアプリ |
| PostgreSQL向けAlloyDB | リレーショナル、PostgreSQL互換 | 高性能、分析の高速化 | 負荷の大きいPostgreSQLのワークロード |
| Spanner | リレーショナル、水平にスケール、強い一貫性、マルチリージョン | グローバルなトランザクション、非常に高い可用性 | グローバルな在庫、財務元帳 |
| Firestore | ドキュメントデータベース、サーバーレス | モバイルとWebのアプリ、リアルタイム同期、オフライン | ユーザープロファイル、アプリのデータ |
| Bigtable | ワイドカラムのNoSQL | 非常に高いスループット、巨大な規模での低レイテンシ | 時系列データ、IoT、アドテク |
| Memorystore | インメモリ（Redis、Valkey、Memcached） | ミリ秒未満の読み取り | キャッシュ、セッション、ランキング |
| BigQuery | サーバーレスのデータウェアハウス | ペタバイト規模のSQL分析 | レポート、BI、データ上のML |

### 選び方

次の順に問います。

1. **大量の過去データに対する分析か？** BigQuery。
2. **ファイルやBLOBか？** Cloud Storage（ファイルシステムが必要ならFilestore）。
3. **リレーショナルなトランザクションが必要か？** リージョン規模ならCloud SQL。高性能なPostgreSQLならAlloyDB。水平スケールまたはマルチリージョンの強い一貫性ならSpanner。
4. **大量のキーアクセスを低レイテンシで行うか（時系列、IoT）？** Bigtable。
5. **リアルタイム同期を伴う、アプリ向けのドキュメントデータか？** Firestore。
6. **キャッシュか？** Memorystore。

あわせて、一貫性（強い一貫性か結果整合性か）、レイテンシの目標、データのサイズと成長、クエリのパターン（キー検索、範囲、結合、全件スキャン）、可用性の要件、コストモデルも考慮します。

### ロケーションとデータの所在地

データの所在地と、1つのリージョンのコンピュートへの最低レイテンシが必要ならリージョナルのストレージを選びます。2つのリージョンを管理しながら可用性を高めたい場合はデュアルリージョンを選びます。グローバルなコンテンツにはマルチリージョンを選びます。Spannerのようなデータベースは、リージョナル、デュアルリージョン、マルチリージョンの構成を提供し、それぞれ可用性のSLAが異なります。

### 一貫性、レイテンシ、コストをまとめて考える

もっともらしい2つのストアの間で決め手になることが多い、3つの性質があります。

- **一貫性**: SpannerとCloud SQLは、強いトランザクション一貫性を提供します。Bigtableは、クラスタ内では強い一貫性、複製されたクラスタ間では結果整合性を提供します。Firestoreは、読み取りとクエリに対して強い一貫性を提供します。シナリオに「利用者は古い在庫数を決して見てはならない」とあれば、そのデータについて結果整合性の設計は除外されます。
- **レイテンシ**: Memorystoreは1ミリ秒未満で応答します。Bigtableは非常に高いスループットでも1桁ミリ秒で応答します。リレーショナルデータベースは、インデックスを使ったクエリをミリ秒で処理します。BigQueryは、分析のスキャンを秒で処理します。ストアを、利用者やプロセスが必要とするレイテンシに合わせてください。
- **コストモデル**: Cloud SQL、AlloyDB、Spanner、Bigtableは、プロビジョニングされたキャパシティに課金します（オートスケーリングの選択肢もあります）。FirestoreとオンデマンドのBigQueryは、主に操作数や処理したバイト数に課金します。Cloud Storageは、保存量に加え、コールドなクラスでは操作数と取得に課金します。急激に変動し、平均の利用量が少ないワークロードは、サーバーレスモデルの方が安いことがあります。安定して負荷が高いワークロードは、確約を伴うプロビジョニングされたキャパシティの方が安いことがよくあります。

設計の中で、各データセットの横に3つの性質を書いてください。製品名だけよりも、選択の理由をよく説明できます。

```oca-lab
{
  "id": "pca-l-1-3b-storage-choice",
  "type": "branch",
  "title": "最適なGoogle Cloudストレージ/DBを選ぶ",
  "prompt": "アクセスパターンに最適なマネージドデータサービスを選んでください。",
  "trademark": "Google Cloud Professional Cloud Architect 試験ガイドに基づくブラウザシミュレーションラボです。Google Cloud および gcloud は Google LLC の商標です。OpenCert Academy は Google LLC と提携していません。",
  "start": "kind",
  "nodes": {
    "kind": {
      "prompt": "追記型イベントログへのペタバイト級SQL分析をサーバーレスで拡張したい場合、どれが適切ですか。",
      "choices": [
        {
          "label": "BigQuery",
          "next": "oltp",
          "verdict": "best",
          "outcome": "サーバーレスSQL分析がペタバイト規模へスムーズに拡張",
          "explain": "BigQueryはサーバーレスのエンタープライズDWHです。"
        },
        {
          "label": "Cloud SQL (MySQL)",
          "verdict": "avoid",
          "outcome": "単一インスタンス上限でペタバイト分析が詰まる",
          "explain": "Cloud SQLはOLTP向けです。"
        }
      ]
    },
    "oltp": {
      "prompt": "次に高スループットな低遅延時系列書き込みが必要な場合、どれが適切ですか。",
      "choices": [
        {
          "label": "Cloud Bigtable",
          "verdict": "best",
          "outcome": "大規模ワイドカラムで数msの低遅延を実現",
          "explain": "Bigtableは時系列・IoT向け高スループットNoSQLです。"
        },
        {
          "label": "Cloud Storage Archive",
          "verdict": "avoid",
          "outcome": "低遅延の更新DB読み書きには不向き",
          "explain": "Archiveは長期規制保管向けです。"
        }
      ]
    }
  }
}
```

## Choose consistency, latency, and scale characteristics accurately

The architect's storage map for the connected-car platform:

| Data | Volume and pattern | Choice | Reason |
|---|---|---|---|
| Vehicle telemetry | 200,000 writes per second, read by vehicle and time range | Bigtable, row key `vehicleId#reverseTimestamp` | Huge write throughput, fast range scans |
| Accounts and subscriptions | Relational, moderate volume, one region | Cloud SQL for PostgreSQL with HA | Familiar, managed, transactional |
| Global parts ordering | Transactions from three continents, strong consistency on stock | Spanner multi-region | Global consistent transactions |
| Software images | Large files, downloaded worldwide | Cloud Storage multi-region with Cloud CDN | Durable, global distribution |
| Five years of driving data | Petabytes, analytical SQL | BigQuery, partitioned by date, clustered by vehicle model | Serverless analytics |
| Mobile app user settings | Documents, offline sync | Firestore | Mobile SDKs, real-time updates |
| API cache | Hot reads | Memorystore | Sub-millisecond latency |

Telemetry also streams to BigQuery through Pub/Sub and Dataflow for analytics. A Bigtable table with a garbage collection rule keeps raw telemetry for 90 days:

```bash
cbt -instance=telemetry createtable vehicle_metrics families=m:maxage=90d
```

移行後、古いPostgreSQLデータベースには、アカウントとサブスクリプションだけが残ります。

構造化/非構造化、OLTP/分析、リージョン/グローバル強一貫性、目標遅延の4軸で最初に分類してください。

:::predict リレーショナルSQLでグローバル強一貫性と水平書き込み拡張を提供するマネージドDBはどれですか。
Cloud SpannerがリレーショナルSQL・ACIDトランザクションとグローバル規模の外部一貫性を両立します。
:::

:::warning 高頻度OLTP更新ワークロードをBigQueryに置かない
- **すべてのワークロードに1つのデータベースを使うこと。** 異なるアクセスパターンには、異なるエンジンが必要です。
- **小さなリージョナルのアプリにSpannerを使うこと。** 規模の大きいワークロードには優れていますが、単純な要件ではCloud SQLより高くつきます。
- **連番の行キーをBigtableで使うこと。** タイムスタンプを先頭に置くと、ホットスポットが生まれます。書き込みを分散させるキーを設計してください。
- **価格だけでCloud Storageのクラスを選ぶこと。** コールドなクラスには、取得コストと最低保存期間が適用されます。
- **OLTPデータベースで分析を実行すること。** 重いクエリがトランザクションを遅くします。BigQueryを使ってください。
- **データの所在地を無視すること。** マルチリージョンのロケーションは、必要な国の外にデータを保存することがあります。
- **移行の道筋のないデータベースを選ぶこと。** 後からエンジンを変えるのは高くつきます。データが3〜5年でどのように増えるかを確認し、それに合わせてスケールするストアを選ぶか、移行の時点を前もって計画してください。
:::

:::exam-lens アクセスパターンごとに最適なGoogle Cloudストレージ/DBを選ぶ
- オブジェクト、ファイル、ブロックのストレージ、そしてCloud Storageのクラスとロケーションの中から選ぶ。
- アクセスパターン、規模、一貫性から、Cloud SQL、AlloyDB、Spanner、Firestore、Bigtable、Memorystore、BigQueryを選ぶ。
- ストレージの選択で、レイテンシ、可用性、所在地、コストを考慮する。
- Bigtableの行キーとBigQueryのパーティション分割を、基本レベルで設計する。

主なポイント:

- ストレージをアクセスパターンに合わせる。オブジェクト、ファイル、ブロック、リレーショナル、ドキュメント、ワイドカラム、キャッシュ、分析。
- Cloud Storageのクラスは、保存料金と、アクセスのコストおよび最低保存期間のトレードオフになる。
- リージョナルなリレーショナルの要件にはCloud SQLとAlloyDB。グローバルな規模と一貫性にはSpanner。
- 大量のキーによるスループットにはBigtable。アプリのドキュメントにはFirestore。分析にはBigQuery。
- ロケーションの選択は、可用性、レイテンシ、所在地のバランスをとる。
:::
