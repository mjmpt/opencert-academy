---
id: aip-l-1.3
exam: aip-c01
exam_version: exam guide AIP-C01 (no version number or date shown on the guide pages read)
objective_ids:
- aip-1.3
lang: ja
title: 'モデルに渡す前のデータ検証: Glue Data Quality、Data Wrangler、CloudWatch'
summary: AWS Glue Data Quality の DQDL ルール、SageMaker Data Wrangler のインサイト、カスタム Lambda チェック、CloudWatch のカスタムメトリクスを使って、取り込み前のデータ検証ワークフローを構築します。
origin: ai-draft
sources:
- url: https://docs.aws.amazon.com/glue/latest/dg/glue-data-quality.html
  title: AWS Glue Data Quality
  checked: 2026-12-06
  expect:
  - Data Quality Definition Language
  - AWS Glue Data Catalog
- url: https://docs.aws.amazon.com/sagemaker/latest/dg/data-wrangler.html
  title: Prepare ML Data with Amazon SageMaker Data Wrangler
  checked: 2026-12-06
  expect:
  - Data Insights and Quality Report
  - built-in data visualization tools
- url: https://docs.aws.amazon.com/AmazonCloudWatch/latest/monitoring/publishingMetrics.html
  title: Publish custom metrics (PutMetricData / EMF)
  checked: 2026-12-06
  expect:
  - PutMetricData API
  - High-resolution metrics
review:
  expert:
    by: ''
    date: ''
  second:
    by: ''
    date: ''
status: draft
---

:::brief シナリオ
ある小売分析チームは、毎日のパートナーの商品フィードと、カタログ化された Amazon S3 のテーブルを、Amazon Bedrock の検索および要約パイプラインに投入しています。先週、あるパートナーが価格の列をテキスト文字列に変更し、数千の空白行を含む重複した商品説明を送ってきました。取り込み前の検証ゲートが存在しなかったため、破損したレコードがパイプラインに入り、下流の要約を歪め、ゴミの入力に基盤モデルの推論トークンを浪費しました。設計レビューでは、保存時と転送時の自動チェック、新しいフィードの対話的なプロファイリング、そして不正なデータがモデルに届く前にオンコールのエンジニアに警告を出す運用メトリクスが求められています。
:::

## 押さえておくべきこと

### モデルが消費する前にデータを検証する理由

基盤モデルと検索パイプラインは、上流のデータの欠陥を増幅します。欠損値、予期しない null、古いパートナーのファイル、スキーマのドリフトは、プロンプトの出力を劣化させ、ベクトルインデックスを汚染します。AIP-C01 試験ガイドのタスク 1.3 では、データ検証は、マネージドなルールエンジン、視覚的なプロファイリングツール、カスタムの AWS Lambda チェック、Amazon CloudWatch のカスタムメトリクスを組み合わせ、埋め込みや推論が実行される前に欠陥を検出します。

信頼性の高い検証アーキテクチャは、2 つの関心事を分離します。第一に、ガバナンスチームは、カタログに登録済みのテーブルを定期的に継続して監視します。第二に、取り込みパイプラインは、転送中のレコードを検査し、curated ストレージに書き込む前に不正な行を隔離します。各段階に適したサービスを選ぶことで、独自の定型コードを避け、レイテンシーとコストを予測可能に保てます。

### AWS Glue Data Quality と DQDL

AWS Glue Data Quality は、オープンソースの DeeQu フレームワークをベースにした、マネージドでサーバーレスのサービスです。ルールは Data Quality Definition Language（DQDL）を使って作成します。DQDL は、完全性、鮮度、参照整合性などの特性を評価するドメイン固有言語です。各ルールは真偽値の結果を返し、AWS Glue は、ルールセット内で合格したルールの割合に等しい全体的なデータ品質スコアを計算します。1 つのルールセットには最大 2,000 個のルールと最大 65 KB のテキストを含めることができ、AWS Glue はアカウントごとに最大 100,000 件の統計を、最長 2 年間、追加のストレージ費用なしで保持します。

DQDL は、25 を超える組み込みのルールタイプと、本番のパイプライン向けに文書化されたいくつかの高度な機能をサポートします。

- **キーワードとフィルタリング。** DQDL は `NULL`、`BLANKS`、`WHITESPACES_ONLY`、`NOT` 演算子、ルールを評価する前に行をフィルタリングする `where` 句、大きな SQL 式で値を再利用するための定数、ステークホルダー向けのレポート用のルールラベルをサポートします。
- **ファイルの品質ルール。** `FileFreshness`、`FileSize`、`FileUniqueness`、`FileMatch` などのルールは、レコードの解析が実行される前に、受信ファイルを検証します。
- **動的ルールと ML による異常検出。** 動的ルールは、現在のメトリクスを過去のトレンドと比較します（例: `RowCount > avg(last(10))`）。アナライザーは時間をかけて統計を収集するため、機械学習アルゴリズムは、静的なしきい値なしに予期しない変化に関する観察を表示できます。

AWS Glue Data Quality は、異なるトレードオフを持つ 2 つのエントリポイントを提供します。

- **AWS Glue Data Catalog 用のデータ品質。** Amazon S3、Amazon Redshift、互換性のある JDBC ソース、Apache Iceberg、Apache Hudi、Delta Lake、S3 Tables、Amazon Athena のビューを評価します。ルールの推奨（サンプリングされた行とメタデータを使用して Amazon Bedrock を利用する BASIC モードと ADVANCED モードを含む）と、新しく追加されたテーブルを自動的にカバーするカタログレベルまたはデータベースレベルの評価構成をサポートします。ただし、自動スケーリング、AWS Glue Flex、チェックに失敗した個々のレコードの特定はサポートしていません。
- **AWS Glue ETL ジョブ用のデータ品質。** 不正なデータが curated ストレージに届く前に、AWS Glue Studio のビジュアルパイプラインや ETL スクリプト内で能動的に実行されます。自動スケーリング、AWS Glue Flex、増分チェックのための AWS Glue ブックマーク、行レベルの障害の特定をサポートし、パイプラインが失敗したレコードを隔離できるようにします。

どちらのエントリポイントも、Amazon EventBridge、Amazon CloudWatch、Amazon S3 と統合でき、ルール、プロファイリング、分布、行レベル、観測の結果を、Data Catalog の Apache Iceberg テーブルに書き込めます。両方に共通する構造上の制約が 1 つあります。データ品質のルールは、ネストされた構造やリスト型の構造を直接評価できないため、先にネストされた struct を平坦化する必要があります。

### Amazon SageMaker Data Wrangler

AWS Glue Data Quality がデータレイクや ETL ジョブで繰り返し可能なルールを強制する一方、データサイエンティストや ML エンジニアは、新しいデータセットを取り込む際、対話的な探索を必要とすることがよくあります。Amazon SageMaker Data Wrangler（JupyterLab 3 を備えた Amazon SageMaker Studio Classic バージョン 1.3.0 以降で利用可能で、自然言語インターフェイスを備えた Amazon SageMaker Canvas に統合されています）は、表形式とテキストのデータセットをインポート、変換、特徴量化、分析するための、エンドツーエンドのビジュアルかつ Python で拡張可能なフローを提供します。

Data Wrangler は、Amazon S3、Amazon Athena、Amazon Redshift、Snowflake、Databricks に接続します。データフロー内で、文字列、ベクトル、数値の標準的な変換を適用したり、テキストや日付と時刻のフィールドを特徴量化したりできます。**Generate Data Insights** 機能は、データの品質を検証し異常を検出する Data Insights and Quality Report を自動的に作成します。散布図やヒストグラムを含む組み込みのデータ可視化ツールは、ターゲットリークの分析や簡易モデリングと併せて機能し、トレーニングやファインチューニングの前に、相関した、または破損した特徴量を発見できます。完成したフローは、Amazon S3 バケット、Amazon SageMaker Pipelines、Amazon SageMaker Feature Store、またはスタンドアロンの Python スクリプトにエクスポートできます。

### カスタム Lambda チェックと CloudWatch のカスタムメトリクス

マネージドのカタログと ETL のチェックでは、アプリケーション固有の制約はすべてカバーできません。たとえば、上流の Webhook の JSON ペイロードの構造を検証したり、Bedrock を呼び出す前にプロンプトテンプレートのプレースホルダーを確認したりすることです。試験ガイドのスキル 1.3.1 で述べられているとおり、チームは、カスタムの AWS Lambda 検証関数を、`PutMetricData` API または AWS CLI を通じて公開される Amazon CloudWatch のカスタムメトリクスと組み合わせます（新しい実装では、AWS は OpenTelemetry の評価も推奨しています）。

CloudWatch のカスタムメトリクスは、名前空間、メトリクス名、最大 30 個のキーと値のディメンションによって測定値を整理します。解像度は 2 つから選択します。

- **標準解像度。** 1 分の粒度で、AWS サービスのデフォルトのメトリクスと一致します。
- **高解像度メトリクス。** 1 秒の粒度で、1、5、10、30、または 60 秒の倍数の期間で取得できます。オプションで 10 秒または 30 秒の高解像度アラームを設定できます。すべての `PutMetricData` 呼び出しは課金されるため、高解像度の公開と高解像度アラームはコストを増加させます。

Lambda の検証機能が高頻度のバッチをチェックする際の API 料金を減らすには、データポイントをローカルで集計し、`--statistic-values`（`Sum`、`Minimum`、`Maximum`、`SampleCount`）を使って統計セットを 1 回の呼び出しで送信します。`SampleCount` が 1 の場合、または `Minimum` が `Maximum` と等しい場合を除き、CloudWatch はパーセンタイルを計算するために生のデータポイントを必要とすることに注意してください。アラームで監視される散発的なパイプラインでは、アイドル期間中に `0` を公開し、アラームが、正常な欠陥ゼロの区間と壊れたジョブを区別できるようにします。最後に、伝播の遅延に注意してください。新しいメトリクスが `get-metric-statistics` に表示されるまで最大 2 分、`list-metrics` に表示されるまで最大 15 分かかります。また、CloudWatch がカスタムメトリクスの受信を止めるのは、コードが `PutMetricData` の呼び出しを止めたときだけです。

## 実際の仕組み

小売分析チームは、DQDL ルールを使った AWS Glue ETL ジョブを実行して、不正なパートナーの行を隔離します。また、ストリーミングの Webhook レコードには Lambda の検証機能を使い、欠陥の数を CloudWatch に公開します。AWS CLI でディメンションを公開したりクエリしたりする際には、`put-metric-data`（`MyName=MyValue` を使用）と `get-metric-statistics`（`Name=MyName,Value=MyValue` を使用）で構文が異なることに注意してください。

```bash
# Publish a single validation defect count with two dimensions
aws cloudwatch put-metric-data \
  --namespace RetailGenAI/DataQuality \
  --metric-name RejectedRecords \
  --unit Count \
  --value 4 \
  --dimensions Pipeline=PartnerFeed,Dataset=Products

# Publish an aggregated 1-minute statistic set to reduce PutMetricData API calls
aws cloudwatch put-metric-data \
  --namespace RetailGenAI/DataQuality \
  --metric-name DataQualityScore \
  --statistic-values Sum=380,Minimum=92,Maximum=98,SampleCount=4 \
  --timestamp 2026-10-14T12:00:00.000Z

# Query aggregated statistics back from CloudWatch
aws cloudwatch get-metric-statistics \
  --namespace RetailGenAI/DataQuality \
  --metric-name RejectedRecords \
  --dimensions Name=Pipeline,Value=PartnerFeed Name=Dataset,Value=Products \
  --start-time 2026-10-14T11:00:00Z \
  --end-time 2026-10-14T13:00:00Z \
  --statistics Sum Maximum Average SampleCount \
  --period 60
```

この設計では、Glue ETL ジョブがバッチファイルを処理し、失敗したレコードを隔離プレフィックスにルーティングします。Data Wrangler は、新しいパートナーのスキーマをオンボーディングする前にプロファイリングを行います。そして Lambda と CloudWatch が、欠陥の数が急増したりハートビートが途切れたりした場合に、数分以内にチームに警告します。

### データ検証ツールの選択

| ツールまたはパターン | 最適な用途 | 主な強み | 主な制限 |
|---|---|---|---|
| Glue Data Quality（Data Catalog） | カタログ化されたテーブルと Athena ビューの継続的なガバナンス | ルールの推奨、カタログ/データベースの監視、EventBridge のアラート | 自動スケーリングなし、Glue Flex なし、失敗した行を特定できない |
| Glue Data Quality（ETL ジョブ） | ストレージへの保存前のデータパイプラインでの能動的な検証 | 失敗したレコードの特定、自動スケーリング、Glue Flex、Glue ブックマーク | ルールの推奨なし、カタログレベルの構成なし |
| SageMaker Data Wrangler | 新しいデータセットの対話的なプロファイリングと特徴量の準備 | Data Insights and Quality Report、可視化、ターゲットリーク分析 | 対話型のワークフロー、Studio Classic 1.3.0 以降または Canvas が必要 |
| カスタム Lambda + CloudWatch `PutMetricData` | アプリ固有のチェックと 1 分未満の運用アラート | カスタムロジック、最大 30 のディメンション、1 秒の高解像度メトリクス | 保守するカスタムコード、呼び出しごとの `PutMetricData` の課金 |

:::predict 夜間のカタログ一括処理はジョブ状態の確認に合格しましたが、必須の商品識別子ルールで行の7%が失敗しました。このバッチを公開すべきですか？
いいえ。識別子ルールに失敗したレコードは、商品と確実に関連付けられません。バッチを保留し、ルールの結果を調べ、データ責任者に修正を割り当てます。修正後のバッチが合意済みの契約条件を満たしてから公開してください。
:::

検証ワークフローでは、不正なバッチと、測定自体の不具合を区別できるようにします。まず、必須列、許容範囲、nullを認める条件、ルール失敗時の対応を定めたデータ契約を用意します。Glue Data Qualityのルールで検査を定義して結果を生成でき、Data Wranglerのインサイトで分布を調べ、予期しない傾向を見つけられます。意図する修正方法が不明な値を、どちらの手順でも黙って修正してはいけません。例外を責任者に回し、判断を再現できるだけの情報を残します。

本番データ取り込みのスケジュールでは、業務への影響に合ったしきい値を選びます。識別子が欠けていると後続レコードを照合できない場合は、バッチを止めることがあります。数値分布の小さな変化なら、全体を止めずにレビューを求めるのが適切かもしれません。拒否されたレコードや到着遅延など、運用担当者が確認すべき条件についてカスタムCloudWatchメトリクスを公開し、アラーム発生時の対応を定めます。ジョブ状態が正常でも、データ品質の結果確認の代わりにはなりません。後日の調査で、どのレコードをどの理由で受け入れたかを確認できるよう、入力バッチとコードの版と一緒に検証レポートを保管します。

:::warning よくある落とし穴
- **ネストされた JSON に対して Glue Data Quality を直接実行すること。** DQDL のルールは、ネストされた構造やリスト型のフィールドを評価できないため、ルールをチェックする前に ETL でネストされた struct を平坦化してください。
- **行レベルの隔離が必要なときに Data Catalog のチェックを使うこと。** 個々の失敗したレコードを特定できるのは Glue ETL のデータ品質だけです。Data Catalog のチェックはテーブルにスコアを付けますが、不正な行を分離することはありません。
- **パーセンタイルのアラームが必要なときに統計セットを公開すること。** `--statistic-values` で集計すると API 呼び出しを節約できますが、`SampleCount` が 1 であるか `Minimum` が `Maximum` と等しい場合を除き、CloudWatch はパーセンタイルを計算できません。
- **定期的な健全性メトリクスでゼロ値を省略すること。** 検証機能がクリーンな実行中にメトリクスを出力しない場合、欠損データを確認するアラームは誤って発火します。`0` を明示的に公開してください。
- **CLI コマンド間でディメンションの構文を誤ること。** `put-metric-data` は `Key=Value` を要求しますが、`get-metric-statistics` と `put-metric-alarm` は `Name=Key,Value=Value` を要求します。また、クエリにはメトリクスで定義されたすべてのディメンションを指定する必要があります。
:::

:::exam-lens 試験のポイント
- Data Catalog 向けの Glue Data Quality（ガバナンス、ルールの推奨、カタログ全体の監視）と、Glue ETL ジョブ（能動的なフィルタリング、失敗したレコードの特定、自動スケーリング、Glue Flex）のどちらを選ぶかを知る。
- DQDL の機能を知る。`RowCount > avg(last(10))` などの動的ルール、ML ベースの異常検出、ファイルルール（`FileFreshness`、`FileSize`）、`where` 句、そして 2,000 ルール / 65 KB のルールセットの上限。
- SageMaker Data Wrangler が Data Insights and Quality Report を生成すること、ターゲットリークを検出すること、フローを S3、SageMaker Pipelines、Feature Store、Python スクリプトにエクスポートすることにおける役割を知る。
- CloudWatch のカスタムメトリクスのトレードオフを知る。標準（1 分）と高解像度（1 秒）の粒度、パーセンタイルに対する統計セットと生のデータポイント、そして最大 30 のディメンション。
:::

## まとめ

- 基盤モデルに届く前にデータを検証し、ハルシネーション、無駄なトークンの消費、ベクトルインデックスの汚染を防ぐ。
- AWS Glue Data Quality は、Data Catalog 内の保存時、または Glue ETL ジョブ内の転送時に、DQDL ルールをサーバーレスで評価する。ETL モードでは行レベルの障害の特定が追加される。
- SageMaker Data Wrangler（および Canvas との統合）は、データセットの準備中に、対話的な Data Insights and Quality Report、可視化、ターゲットリークのチェックを提供する。
- カスタムの Lambda 検証機能は、`PutMetricData`（または OpenTelemetry）を使って CloudWatch に運用メトリクスを公開し、メトリクスの解像度と統計セットの集計を API のコストと釣り合わせる。
