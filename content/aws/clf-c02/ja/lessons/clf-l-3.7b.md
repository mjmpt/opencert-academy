---
id: clf-l-3.7b
exam: clf-c02
exam_version: "exam guide revision 1.3 (2026-10-29), latest on the revisions page"
objective_ids: [clf-3.7]
lang: ja
title: "AWS analytics: Kinesis、Glue、Athena、Redshift、Quick Sight"
summary: "raw data ingestion、catalog/ETL、S3 SQL query、warehouse BI と Athena query metadata の read-only 確認を解説します。"
origin: ai-draft
sources:
  - url: https://docs.aws.amazon.com/aws-certification/latest/cloud-practitioner-02/cloud-practitioner-02-domain3.html
    title: "CLF-C02 exam guide, Domain 3: Cloud Technology and Services"
    checked: 2026-12-24
    expect: ["amazon athena, amazon kinesis, aws glue, amazon quick", "Amazon Quick"]
  - url: https://docs.aws.amazon.com/athena/latest/ug/what-is.html
    title: "What is Amazon Athena? (AWS documentation)"
    checked: 2026-12-24
    expect: ["SQL", "Amazon S3"]
  - url: https://docs.aws.amazon.com/glue/latest/dg/what-is-glue.html
    title: "What is AWS Glue? (AWS documentation)"
    checked: 2026-12-24
    expect: ["ETL"]
  - url: https://docs.aws.amazon.com/streams/latest/dev/introduction.html
    title: "What is Amazon Kinesis Data Streams? (AWS documentation)"
    checked: 2026-12-24
    expect: ["real time"]
  - url: https://docs.aws.amazon.com/quick/latest/userguide/what-is.html
    title: "What is AWS Quick? (AWS documentation)"
    checked: 2026-12-24
    expect: ["AWS Quick Sight", "business intelligence", "QuickSight APIs"]
  - url: https://docs.aws.amazon.com/cli/latest/reference/athena/get-query-execution.html
    title: "get-query-execution (AWS CLI Command Reference)"
    checked: 2026-12-24
    expect: ["query-execution-id"]
review:
  expert: { by: "", date: "" }
  second: { by: "", date: "" }
status: draft
---

:::brief 保険 data lake と telematics pipeline
保険会社は車両 telemetry と claim event を取り込み、分析担当が SQL で調べ、BI dashboard で確認できるようにします。取り込み、catalog、query、visualization の役割を分けます。
:::

先ほどの保険会社には、数年分の保険金請求データが CSV および Parquet ファイルとして Amazon S3 に保存されています。開発チーム以外の誰もクエリを実行できないため、マネージャーはレポートを 1 件受け取るのに 1 週間待っています。また、テレマティクスチームは 40,000 台の保険対象車両に搭載されたデバイスから数秒ごとに走行データを収集しており、1 分以内に危険運転を検知したいと考えています。財務チームは地域別の請求コストを示す月次ダッシュボードを求めています。分析リードに次のチケットが割り当てられました。「データセンターを購入せずに、S3 のデータを SQL でクエリ可能にし、車両データをリアルタイムで処理し、財務チームにダッシュボードを提供してください。」

## raw event から dashboard までの analytics chain

```oca-walkthrough
{
  "id": "clf-l-3-7b-analytics-flow",
  "mode": "flow",
  "platform": "AWS Serverless Analytics & Streaming Pipeline",
  "title": "リアルタイム車両 telemetry と S3 data lake から SQL query、AWS Quick Sight dashboard まで",
  "caption": "Kinesis と Data Firehose がリアルタイム stream を S3 に取り込み、AWS Glue が CSV を調査・変換して Parquet にし、Amazon Athena が S3 上で serverless SQL を実行し、AWS Quick Sight が経営 dashboard を表示します。",
  "trademark": "Original OpenCert Academy architectural diagram based on AWS documentation. Amazon Web Services and AWS are trademarks of Amazon.com, Inc. or its affiliates. OpenCert Academy is not affiliated with or endorsed by Amazon Web Services.",
  "nodes": [
    {
      "id": "kin",
      "role": "Real-Time Stream",
      "label": "Kinesis & Data Firehose"
    },
    {
      "id": "s3",
      "role": "Data Lake",
      "label": "Amazon S3"
    },
    {
      "id": "glue",
      "role": "Catalog & ETL",
      "label": "AWS Glue"
    },
    {
      "id": "ath",
      "role": "Serverless SQL",
      "label": "Amazon Athena"
    },
    {
      "id": "qs",
      "role": "BI Dashboards",
      "label": "AWS Quick Sight"
    }
  ],
  "edges": [
    {
      "from": "kin",
      "to": "s3",
      "label": "deliver stream"
    },
    {
      "from": "s3",
      "to": "glue",
      "label": "crawl & convert Parquet"
    },
    {
      "from": "glue",
      "to": "ath",
      "label": "Data Catalog tables"
    },
    {
      "from": "ath",
      "to": "qs",
      "label": "visual reports"
    }
  ],
  "steps": [
    {
      "label": "1. リアルタイム stream を収集して反応する (Kinesis + Data Firehose)",
      "note": "Amazon Kinesis Data Streams は 40,000 台の車両から live reading を取り込み、Lambda が急ブレーキを数秒以内に検出します。Amazon Data Firehose は raw stream を継続的に Amazon S3 へ送ります。",
      "activeNodes": [
        "kin",
        "s3"
      ],
      "activeEdge": "kin->s3",
      "states": {
        "kin": "1 分未満でアラートを出す想定",
        "s3": "Raw lake stored"
      },
      "badge": "到着したデータを即時に処理する必要がある場合は Kinesis を使う"
    },
    {
      "label": "2. schema を検出して Parquet に変換する (AWS Glue)",
      "note": "serverless AWS Glue Crawler が schema を推測して Glue Data Catalog に登録し、夜間の Glue ETL job が大きな CSV を圧縮・partition 化された Parquet file に変換します。",
      "activeNodes": [
        "s3",
        "glue"
      ],
      "activeEdge": "s3->glue",
      "states": {
        "glue": "CSV を Parquet に変換してパーティション分割"
      },
      "badge": "Parquet とパーティションを使い、後続の SQL が読み取るデータ量を減らす"
    },
    {
      "label": "3. Amazon S3 に対して SQL query を実行する (Amazon Athena)",
      "note": "Amazon Athena は Glue Data Catalog を使って S3 上で standard SQL を実行します。server 管理や data load は不要で、料金は scan した TB に基づきます。",
      "activeNodes": [
        "glue",
        "ath"
      ],
      "activeEdge": "glue->ath",
      "states": {
        "ath": "読み取ったデータ量に基づく SQL クエリの課金"
      },
      "badge": "同時実行の多い BI 分析に専用のデータウェアハウスが必要なら Amazon Redshift を検討"
    },
    {
      "label": "4. browser で BI dashboard を共有する (AWS Quick Sight)",
      "note": "AWS Quick Sight は Athena、Redshift、S3 に接続し、財務担当者が SQL を書いたり raw bucket に触れたりせずに地域別費用を確認できます。",
      "activeNodes": [
        "ath",
        "qs"
      ],
      "activeEdge": "ath->qs",
      "states": {
        "qs": "財務ダッシュボードに表示"
      },
      "badge": "元データをスプレッドシートに移さずに結果を可視化"
    }
  ]
}
```

## raw event から dashboard までの analytics chain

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

## AWS analytics と query service を選ぶ

次の AWS CLI v2 command は既存 `QueryExecutionId` の状態と処理量を読み取ります。新しい query を開始せず、query-scan charge も発生させません。

```bash
# Read metadata for an existing, completed training query. This does not execute SQL.
aws athena get-query-execution \
  --region us-east-1 \
  --query-execution-id 11111111-2222-3333-4444-555555555555 \
  --query 'QueryExecution.{State:Status.State,ScannedBytes:Statistics.DataScannedInBytes,OutputLocation:ResultConfiguration.OutputLocation,WorkGroup:WorkGroup}' \
  --output json
```

fixture output で `SUCCEEDED` と scanned bytes を確認します。失敗 status は query 自体を再実行する承認ではありません。実際に query を実行すれば対象データの scan に応じた料金があり得るため、cost owner と workgroup output location を先に確認します。

## query を起動せず Athena の実行情報を確認する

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

```sql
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

### よくある落とし穴

- **S3 ファイルに対する少数のアドホッククエリに Redshift を使うこと。** その用途には Athena の方がシンプルで安価です。
- **リアルタイムアラートに Athena を使うこと。** Athena は保存済みデータをクエリします。到着するストリームの処理には Kinesis を使ってください。
- **Data Catalog を忘れること。** Athena にはテーブル定義が必要であり、Glue クローラーがそれを作成します。
- **毎回生の CSV をスキャンすること。** Parquet に変換してパーティション分割することで、クエリコストと実行時間を削減できます。
- **Amazon Quick をデータベースと混同すること。** データソースの情報を可視化するサービスであり、データウェアハウスの代わりではありません。

### 試験のポイント

- 要件に応じて Kinesis、Glue、Athena、Redshift、EMR、OpenSearch Service、Amazon Quick を使い分ける。
- Athena は S3 データに対して直接 SQL を実行し、クエリ単位で課金されることを把握する。
- Glue をサーバーレスの ETL およびデータカタログサービスとして識別する。
- リアルタイムストリーミング（Kinesis）とバッチ分析（Athena、Redshift）を区別する。
- Amazon Quick（旧 QuickSight）をビジネスインテリジェンスおよびダッシュボードサービスとして識別する。

### まとめ

- AWS の分析は「収集、保存、カタログ化、クエリ、可視化」の流れで構成されます。
- Kinesis はストリーミングデータをリアルタイムに収集・処理し、Firehose はストリームをストレージへ配信します。
- Glue はデータのクロール、カタログ化、変換を行い、Athena はロード不要で S3 に対して SQL クエリを実行します。
- Redshift は高負荷な分析レポート向けのデータウェアハウスであり、EMR は Spark や Hadoop を実行します。
- Amazon Quick はクエリ結果を共有ダッシュボードに変換します。

:::predict 確認前に予測する: S3 上の Parquet file に週 10 回 ad-hoc SQL を実行する team と、50 TB の structured warehouse table に毎日重い同時 BI report を実行する team にはどの service が適しますか。
**Amazon Athena** は S3 data を serverless SQL で調べる用途、**Amazon Redshift** は大規模・高並行の warehouse analytics に適します。
:::
:::warning analytics の混同
- Athena は S3 data を query し、Glue Data Catalog は schema/metadata を管理します。
- Amazon Quick は広い analytics umbrella、Amazon Quick Sight は BI visualization で、namespace `quicksight` は維持されます。
- Athena の query execution metadata を読むことと、新しい query を実行して data scan を起こすことは別です。
:::
:::exam-lens CLF-C02 Domain 3 (clf-3.7 Analytics) の確認点
- raw ingest は Kinesis、catalog/ETL は Glue、S3 の ad-hoc SQL は Athena、warehouse BI は Redshift の役割を見ます。
- Athena execution status は `get-query-execution` で読み取り、query を実行することとは区別します。
- Quick Sight は BI visualization service です。
:::

:::predict 実行済み Athena クエリのスキャン量を確認する
実行済みのクエリの状態と読み取ったデータ量を、SQL を再実行せずに確認するコマンドは何ですか。
`aws athena get-query-execution` で実行 ID を指定し、状態と `DataScannedInBytes` を確認します。データを実際にスキャンするのはクエリを実行したときです。
:::

:::warning クエリの履歴と現在の動作を区別する
`SUCCEEDED` は対象の実行が成功したことを示します。テーブルの定義やパーティションが変わった後の性能を確認するには、承認済みの検証を別途実行します。
:::

:::exam-lens clf-3.7 の分析サービス
S3 上のデータに対する随時の SQL には Athena を選びます。同時実行の多いデータウェアハウスでは Redshift を検討し、ダッシュボードで結果を共有する場合は Amazon Quick を使います。
:::
