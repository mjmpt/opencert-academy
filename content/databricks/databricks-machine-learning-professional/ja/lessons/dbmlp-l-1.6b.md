---
id: dbmlp-l-1.6b
exam: databricks-machine-learning-professional
exam_version: Exam published September 30, 2025; guide updated September 30, 2025
objective_ids:
- dbmlp-1.6
lang: ja
title: 特徴量計算とTraining Set作成を自動化する
summary: FeatureEngineeringClientと登録Feature Viewを使い、再利用可能特徴量を計算しポイントインタイムTraining Setを作成してモデルLineageを保ちます。
origin: ai-draft
sources:
- url: https://docs.databricks.com/aws/en/machine-learning/feature-store/train-with-declarative-features
  title: Train models with Feature Views
  checked: '2026-12-19'
  expect:
  - FeatureEngineeringClient
  - create_training_set
  - point-in-time
- url: https://docs.databricks.com/aws/en/machine-learning/feature-store/feature-views-api-reference
  title: Feature Views API reference
  checked: '2026-12-19'
  expect:
  - FeatureEngineeringClient
  - FeatureView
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
Digital Marketplaceでは学習Runの前にNotebookで顧客活動特徴量を毎回計算します。分析担当者ごとに集約期間が少し異なり、デプロイ済みモデルの特徴量Lineageも不完全です。データサイエンティストは、ExperimentごとにSQLをコピーせず、更新可能でTraining Set作成に再利用できる特徴量定義を求めています。
:::

## 知っておくべきこと

### 特徴量定義を再利用可能な資産にする

Unity CatalogのFeature Engineeringで、ガバナンスされたMetadataを使う特徴量を定義、管理できます。Feature Viewはテーブル、Stream、リクエスト入力などのソースから特徴量を計算する方法を記述します。定義を学習とサービングのワークフローで再利用でき、学習NotebookとServing経路で異なる特徴量計算をするリスクを減らします。

特徴量定義にはEntity Key、ソースデータ、計算、時間依存特徴量では時刻列を含めます。Entity Keyは顧客や商品など同一Entityに属するレコードを示します。時刻列はソース観測がいつ有効かを表します。これは保存形式だけでなくモデリング上のセマンティクスです。誤ったKeyは他顧客の特徴量を結合し、誤った時刻は未来情報を学習行へ漏えいさせます。

派生特徴量と上流依存関係をUnity Catalogに登録してから、それらが必要なモデルを記録します。現行Feature Engineering APIの`FeatureEngineeringClient`は、特徴量Metadata、Training Set、モデル記録、スコアリング用Methodを提供します。古いWorkspace Feature Storeコードをコピーする前にAPI世代と現行製品文書を確認してください。Legacy ClientとUnity Catalog Feature APIは異なります。

### `create_training_set`でTraining Setを作る

ラベル付きDataFrameにはEntity列、Label、時系列特徴量に必要なTimestampを含めます。`FeatureEngineeringClient.create_training_set`はDataSetと宣言済み特徴量を結合し、Training Set Objectを返します。`load_df`で学習用DataFrameを得ます。Point-in-timeロジックでは、Label行のTimestampより前に利用可能だったソース特徴量だけを使います。時間とともに特徴量が変化する場合、未来情報漏えいを防ぎます。

入力には特徴量定義で参照するEntity列が必要です。時刻対応Feature Viewには該当時刻列も必要です。リクエストソース列は存在し、宣言Schemaに一致させます。Training Set作成前に列名衝突と型不一致を解決します。明確なSchema検査でfit前の契約不良を可視化します。

Feature Clientを使って学習済みモデルを`TrainingSet`とともに記録します。モデルMetadataに特徴量Lineageを含め、推論時の自動Feature Lookupを支援できます。Model Signatureはサービング時にまだ必要なリクエスト入力に合わせます。リクエスト値から特徴量を計算する場合、Offline Lookupが作ると想定せず呼び出し側から値を受け取る必要があるかもしれません。

同じLineageは`score_batch`によるBatch Scoringも支援します。Clientはモデルと保存された特徴量Metadataを使い、入力EntityとTimestampの適切な特徴量値を取得できます。学習とBatch Inferenceの整合性を保ちます。ただしアクセス権、特徴量鮮度、ソース利用可能性、入力Schemaの確認は引き続き必要です。

### 上流Feature Pipelineを自動化する

特徴量計算を大きなLakeflow PipelineまたはスケジュールJobの一部にできます。ソースPipelineはRawレコードを取り込み、整形し、再利用可能特徴量を計算してガバナンス対象テーブルへ書きます。下流の学習JobはTraining Set作成、候補fit、評価、モデルArtifact記録を行います。Feature更新が完了してから既知Snapshotまたは期間を使って学習が始まるよう依存関係を定義します。

Incremental Pipelineでは遅延、訂正ソースイベントのポリシーを明示します。Streaming Sourceが特徴量計算に使う取り込みテーブルへ書き込むことがあります。Backfillで履歴特徴量が更新され、後のTraining Setが変わる場合があります。Runにはソースバージョンまたは学習期間を記録します。オンライン用途では、Event TimeをUnderlying Event発生時刻だけでなく、システムで利用可能になった時刻と整合させます。

Feature PipelineにもData Quality検査が必要です。学習前に必須Entity、Null率、Timestamp範囲、一意性、妥当な値範囲を確認します。Pipelineが正常終了しても入力が業務上の前提に違反すると無効なFeature Tableを作ることがあります。特徴量欠落時にデータを拒否する、Nullとして表す、文書化Fallbackを適用するかを選びます。可能な限り推論時も同じポリシーを使います。

### 権限とライフサイクル境界を明確にする

Feature定義は保護されたUnity Catalog Tableを参照する場合があります。Pipelineを実行するユーザーまたはサービスはソースとDestinationに適切な権限が必要です。モデル学習IDとServing IDは異なる可能性があります。Notebook所有者はJobまたはEndpoint IDより広いアクセス権を持つことがあるため、リリース前に本番IDでテストします。

ワークフローで隔離が必要なら開発、ステージング、本番のFeature Assetを分けます。ステージングPipelineで一時Model、TableをステージングCatalogに登録してテストし、検証後に削除できます。本番は承認済みコードと既知ソース定義を使います。Catalogガバナンスを回避するため、個人Pathへ本番データをコピーしないでください。

| 段階 | Feature Engineeringの責任 | 検証証拠 |
|---|---|---|
| 特徴量定義 | Entity、ソース、計算、時間の意味を宣言 | Schema、Key検査 |
| Training Set作成 | Labelと登録Feature定義を結合 | Point-in-time挙動、行数 |
| 学習、モデル記録 | Training Set Lineageをモデルと保存 | Run Parameter、Metric、Artifact URI |
| Batch Score | LookupでFeature Metadataを再利用 | 入力Key、Timestamp、出力件数 |
| ソースPipeline更新 | 現行特徴量値を公開 | 鮮度、Null、分布検査 |

## 実務での動作

Marketplaceは`customer_id`、`label_time`、`churned`を持つラベルDataFrameを保存します。Feature Viewは顧客KeyとEvent Timestampでキー指定した30日間の購入数を定義します。チームはTraining Setを作成、ロードし、モデルをfitして、同じTraining Set Objectとともにモデルを記録します。

```python
from databricks.feature_engineering import FeatureEngineeringClient

fe = FeatureEngineeringClient()
training_set = fe.create_training_set(
    df=labels,
    features=[purchase_count_30d],
    label="churned",
    exclude_columns=["customer_id", "label_time"],
)
training_df = training_set.load_df()
model = fit_classifier(training_df)

fe.log_model(
    model=model,
    artifact_path="churn_model",
    flavor=mlflow.sklearn,
    training_set=training_set,
    registered_model_name="ml.churn.customer_churn",
)
```

本番実行前にチームはLabel DataFrameのEntityと時刻の一意性、登録Feature定義、Serving IDのオンライン値読取権限を確認します。結合した特徴量値の小サンプルを既知の履歴Snapshotと比較します。後のレビューでモデルが参照した特徴量状態を説明できるよう、MLflowにデータ期間とソースPipeline Versionを記録します。

:::predict 学習セットは再利用可能な特徴量定義を使いますが、自動ジョブがモデル検索で想定するものと異なるキー構造で新しい特徴量テーブルを書き込みます。再学習前にどの契約を確認すべきですか？
特徴量定義のエンティティキー、出力列、型、時刻の意味を、学習セットと検索契約に照らして比較します。管理対象の定義またはパイプラインで不一致を解決し、候補を再構築する前に生成レコードを検証します。
:::

### ケースレビュー: 定義から利用箇所まで特徴量を追跡する

ジョブ自体は正常でも、特徴量パイプラインがモデル契約を壊すことがあります。特徴量定義、上流入力、マテリアライズされた出力、学習セット検索を一つの系譜として追跡します。タスク成功は実行完了を示すだけで、出力キーやスキーマが利用側の期待と一致する証明ではありません。高コストの学習を始める前に、出力列と型を特徴量定義と比べ、少数のエンティティレコードを調べます。

上流定義が変わったら、どの後続テーブルやモデルが利用するか特定します。それが意図した契約なら、再利用可能な定義とテストを同じレビュー済み変更で更新します。次に承認済みターゲットへ特徴量パイプラインを実行し、生成レコードを調べます。学習セット構築ではサポート対象の feature client を使い、系譜に必要な特徴量メタデータを保持します。特徴量アセットを読み書きする必要のあるチームとジョブに権限を限定します。以前のモデルが旧定義に依存する場合は、ライフサイクル所有者が廃止を承認するまで互換経路を維持します。リリース記録には定義、パイプライン実行、生成テーブル、利用モデルバージョンを記載します。これにより、ノートブックや成功バッジだけをデータ契約全体とみなさず、変更を追跡できます。

```oca-lab
{
  "id": "dbmlp-16b-feature-contract",
  "type": "branch",
  "title": "再学習前に特徴量契約を追跡する",
  "start": "contract",
  "nodes": {
    "contract": {
      "prompt": "学習セット定義ではキー `customer_id` を使い、数値の `account_age_days` を出力します。自動テーブルでは `account_key` を使い、文字列として保存されるようになりました。所有者はまず何を確認すべきですか？",
      "choices": [
        {
          "label": "登録済み定義、テーブルスキーマ、エンティティキー、モデル検索契約を比較し、意図した変換を特定する。",
          "verdict": "best",
          "outcome": "新しい学習セットを作る前に互換性のないフィールドを切り分けられます。",
          "explain": "キーの同一性と型は、学習と推論で使われる特徴量契約の一部です。",
          "next": "lineage"
        },
        {
          "label": "最新テーブルに合わせて再学習し、モデルに更新後スキーマを推測させる。",
          "verdict": "avoid",
          "outcome": "再学習で不一致を学習しても、サービング側の値検索方法は解決しません。",
          "explain": "新しいモデルを作っても、異なるキーや型が同じになるわけではありません。"
        }
      ]
    },
    "lineage": {
      "prompt": "スキーマは修正されましたが、下流モデルには旧特徴量定義が記録されています。新しいモデルを公開する前に、最も明確な証拠となる確認は何ですか？",
      "choices": [
        {
          "label": "新しいテーブルの更新時刻だけを確認する。",
          "verdict": "avoid",
          "outcome": "鮮度は分かりますが、系譜や実際のモデル依存は不明なままです。",
          "explain": "新しいテーブルでも、ソースや契約が正しいとは限りません。"
        },
        {
          "label": "特徴量定義から学習セット作成、モデルメタデータまで追跡し、既知のエンティティキーをテストする。",
          "verdict": "best",
          "outcome": "記録された依存関係と修正後契約の検索挙動を両方検証できます。",
          "explain": "系譜と代表的な検索を合わせることで、管理対象定義と実際の利用を結び付けます。"
        }
      ]
    }
  }
}
```

:::warning よくある落とし穴
- **Notebookごとに特徴量を異なる方法で計算する。** 再利用定義をガバナンス対象Feature Assetにまとめます。
- **時間変化特徴量にLabel Timestampを渡さない。** Point-in-time結合には観測時刻が必要です。
- **Training Set Metadataなしでモデルを記録する。** 適切な場合Feature Engineeringモデル記録経路を使います。
- **必須Entity列やリクエストソース列を忘れる。** Training Set作成前にSchemaを検証します。
- **開発者権限を本番アクセスの証拠にする。** Pipeline IDとServing IDを別々にテストします。
- **Backfillと遅延データを無視する。** ソース期間を記録し学習行への訂正影響を評価します。
:::

:::exam-lens 試験での着眼点
- Feature Viewが再利用特徴量と依存関係をどう定義するか説明します。
- ラベル付きデータに`FeatureEngineeringClient.create_training_set`を使います。
- Point-in-time結合で必要なEntity、時間列を特定します。
- Training Setとモデルを記録し特徴量Lineageを保持します。
- 自動Feature更新、学習、検証、デプロイを制御ワークフローにつなげます。
:::

## まとめ

- 登録Feature定義で計算とLineageを再利用できます。
- Label DataFrameに特徴量が必要とするEntity、Timestampを含めます。
- `create_training_set`でfit前にPoint-in-timeロジックを適用します。
- Training Setとともにモデルを記録すると後続Score用Feature Metadataを保持します。
- ソース更新、検証、学習、評価を依存するWorkflow Stageとして自動化します。
- 各環境でCatalog権限とData Quality検査を適用します。
