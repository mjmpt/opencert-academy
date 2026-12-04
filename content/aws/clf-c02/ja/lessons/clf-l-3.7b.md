---
id: clf-l-3.7b
exam: clf-c02
lang: ja
title: "AWS の分析サービス: Kinesis、Glue、Athena、Redshift、EMR、Amazon Quick"
summary: "ストリーミングデータの収集からカタログ化、クエリ、データウェアハウス、ダッシュボードまでの一連の分析フローと、Athena、Redshift、EMR、OpenSearch の使い分けを解説します。"
---

## シナリオ

先ほどの保険会社には、数年分の保険金請求データが CSV および Parquet ファイルとして Amazon S3 に保存されています。開発チーム以外の誰もクエリを実行できないため、マネージャーはレポートを 1 件受け取るのに 1 週間待っています。また、テレマティクスチームは 40,000 台の保険対象車両に搭載されたデバイスから数秒ごとに走行データを収集しており、1 分以内に危険運転を検知したいと考えています。財務チームは地域別の請求コストを示す月次ダッシュボードを求めています。分析リードに次のチケットが割り当てられました。「データセンターを購入せずに、S3 のデータを SQL でクエリ可能にし、車両データをリアルタイムで処理し、財務チームにダッシュボードを提供してください。」

## 押さえておくべきこと

### 分析のパイプライン

多くの分析設計は同じステップをたどります。各 AWS サービスはその 1 つまたは 2 つのステップを担います。

| ステップ | 検討事項 | サービス |
|---|---|---|
| **収集（Collect）** | データはバッチで届くか、ストリームで届くか | Amazon Kinesis、Amazon Data Firehose、AWS DataSync |
| **保存（Store）** | データをどこに保管するか | Amazon S3（データレイク）、Amazon Redshift |
| **カタログ化と変換（Catalog and transform）** | データに何が含まれ、どう整形するか | AWS Glue |
| **クエリと処理（Query and process）** | データに対してどのように問い合わせるか | Amazon Athena、Amazon Redshift、Amazon EMR、Amazon OpenSearch Service |
| **可視化（Visualize）** | 結果をどのように確認するか | Amazon Quick |

### Amazon Kinesis

**Amazon Kinesis Data Streams** は、大量のデータレコードのストリームをリアルタイムで収集および処理します。車両デバイスなどのプロデューサーがストリームへレコードを書き込み、Lambda 関数や分析アプリケーションなどのコンシューマーが数秒以内に読み取って処理します。**Amazon Data Firehose**（旧 Kinesis Data Firehose）は、最小限の設定でストリーミングデータを S3、Redshift、OpenSearch などの送信先へロードします。データが到着した数時間後ではなく、到着と同時に処理する必要がある場合に Kinesis を使用します。

### AWS Glue

**AWS Glue** はサーバーレスのデータ統合サービスです。主な構成要素は次のとおりです。

- **クローラー（Crawlers）**: S3 やその他のストア内のデータをスキャンし、スキーマを推測します。
- **AWS Glue Data Catalog**: テーブル定義を保存し、Athena や Redshift などの他サービスがファイル内容を把握できるようにします。
- **ETL ジョブ**: データの抽出、変換、ロードを実行します。たとえば CSV から Parquet への変換や、2 つのデータソースの結合を行います。

Glue は、データレイクを活用可能にする最初のステップとしてよく使われます。

### Amazon Athena

**Amazon Athena** は、Amazon S3 上のデータに対して標準 SQL を直接実行できるサーバーレスのインタラクティブクエリサービスです。事前のデータロードもサーバー管理も不要です。クエリがスキャンしたデータ量に対して課金されるため、Parquet のような圧縮された列指向形式やパーティショニングされたデータを使うことでコストを削減できます。Athena はデータレイクに対するアドホックな問い合わせに適しています。

### Amazon Redshift

**Amazon Redshift** は、ペタバイト規模のマネージドデータウェアハウスです。大規模データセットに対する複雑な分析クエリに最適化された列指向形式でデータを格納し、多数のユーザーが同時にレポートを実行できます。**Redshift Serverless** を使えばクラスターのサイズ設定も不要になります。構造化データに対して頻繁で複雑なレポートを実行し、高いパフォーマンスが求められる場合に Redshift を選びます。

### Amazon EMR と Amazon OpenSearch Service

- **Amazon EMR** は、Apache Spark や Apache Hadoop などのビッグデータフレームワークをマネージドサービスとして実行し、大規模処理や機械学習の前処理に利用されます。
- **Amazon OpenSearch Service** は検索とログ分析を提供し、アプリケーションログの分析や全文検索によく使われます。

### Amazon Quick

**Amazon Quick**（旧 Amazon QuickSight）は、ビジネスインテリジェンス（BI）ダッシュボードと AI による分析を提供します。ユーザーは Athena、Redshift、S3 などのデータソースに接続し、ビジュアルを作成してブラウザー上でダッシュボードを共有できます。財務チームが SQL を書かずに請求コストを確認できるのはこの仕組みによるものです。

### クエリサービスの選び方

| 要件 | 選択するサービス | 理由 |
|---|---|---|
| S3 上のファイルに対する不定期な SQL | Athena | サーバーレス、クエリ課金、ロード不要 |
| 大規模な構造化データに対する頻繁で複雑なレポート | Redshift | 分析パフォーマンスに特化したデータウェアハウス |
| カスタムの Spark または Hadoop 処理 | EMR | マネージドなオープンソースフレームワーク |
| 検索およびログ分析 | OpenSearch Service | 全文検索とログダッシュボード |
| 数秒以内にデータへ反応する処理 | Kinesis Data Streams | リアルタイムストリーミング |

## 実際の仕組み

分析リードは設計図を作成します。

```text
バッチ経路（請求ファイル）
  S3 バケット claims-lake/raw/     CSV および Parquet、6 年分
  Glue クローラー                  Data Catalog にテーブルを作成
  Glue ETL ジョブ（夜間）          CSV を Parquet に変換、year/month でパーティション分割
  Athena                           アナリストやマネージャー向け SQL
  Amazon Quick                     財務ダッシュボード、日次更新

ストリーミング経路（車両テレマティクス）
  デバイス                         Kinesis Data Streams へ計測値を書き込み
  Lambda コンシューマー            数秒以内に急ブレーキを検知
  Amazon Data Firehose             履歴保存のため全計測値を S3 へ配信
```

### Athena での最初のクエリ

クローラーの実行後、Data Catalog に `claims` テーブルが作成されます。アナリストは Athena コンソールを開いて次を実行します。

```text
SELECT region, count(*) AS claims, sum(amount) AS total_cost
FROM claims
WHERE year = 2026
GROUP BY region
ORDER BY total_cost DESC;
```

Athena は 2026 年のパーティションだけを読み取るため、スキャンするデータ量が少なく低コストで済みます。マネージャーはその日のうちに回答を得られるようになります。

### 初日から Redshift を導入しない理由

多数のユーザーによる高負荷な日次レポートであれば Redshift が適しています。しかし現時点では 1 日数十回のクエリにとどまるため、Athena のクエリ課金モデルの方が安価でキャパシティ計画も不要です。リードは見直しの基準を文書化しておきます。クエリ量や複雑さが増えてパフォーマンスが低下した場合に、整形済みデータを Redshift Serverless へロードする方針です。

### 財務ダッシュボード

財務アナリストは Amazon Quick でデータソースとして Athena に接続し、整形済みの請求テーブルを選んで地域別コストのマップと月次推移グラフを作成します。ダッシュボードは財務マネージャーと共有され、生データへのアクセス権限を与えずにブラウザーで閲覧できるようにします。

## よくある落とし穴

- **S3 ファイルに対する少数のアドホッククエリに Redshift を使うこと。** その用途には Athena の方がシンプルで安価です。
- **リアルタイムアラートに Athena を使うこと。** Athena は保存済みデータをクエリします。到着するストリームの処理には Kinesis を使ってください。
- **Data Catalog を忘れること。** Athena にはテーブル定義が必要であり、Glue クローラーがそれを作成します。
- **毎回生の CSV をスキャンすること。** Parquet に変換してパーティション分割することで、クエリコストと実行時間を削減できます。
- **Amazon Quick をデータベースと混同すること。** データソースの情報を可視化するサービスであり、データウェアハウスの代わりではありません。

## 試験のポイント

- 要件に応じて Kinesis、Glue、Athena、Redshift、EMR、OpenSearch Service、Amazon Quick を使い分ける。
- Athena は S3 データに対して直接 SQL を実行し、クエリ単位で課金されることを把握する。
- Glue をサーバーレスの ETL およびデータカタログサービスとして識別する。
- リアルタイムストリーミング（Kinesis）とバッチ分析（Athena、Redshift）を区別する。
- Amazon Quick（旧 QuickSight）をビジネスインテリジェンスおよびダッシュボードサービスとして識別する。

## まとめ

- AWS の分析は「収集、保存、カタログ化、クエリ、可視化」の流れで構成されます。
- Kinesis はストリーミングデータをリアルタイムに収集・処理し、Firehose はストリームをストレージへ配信します。
- Glue はデータのクロール、カタログ化、変換を行い、Athena はロード不要で S3 に対して SQL クエリを実行します。
- Redshift は高負荷な分析レポート向けのデータウェアハウスであり、EMR は Spark や Hadoop を実行します。
- Amazon Quick はクエリ結果を共有ダッシュボードに変換します。
