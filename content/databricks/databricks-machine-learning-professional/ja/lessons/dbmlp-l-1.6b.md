---
id: dbmlp-l-1.6b
exam: databricks-machine-learning-professional
lang: ja
title: 特徴量計算とTraining Set作成を自動化する
summary: FeatureEngineeringClientと登録Feature Viewを使い、再利用可能特徴量を計算しポイントインタイムTraining Setを作成してモデルLineageを保ちます。
---

## シナリオ

Digital Marketplaceでは学習Runの前にNotebookで顧客活動特徴量を毎回計算します。分析担当者ごとに集約期間が少し異なり、デプロイ済みモデルの特徴量Lineageも不完全です。データサイエンティストは、ExperimentごとにSQLをコピーせず、更新可能でTraining Set作成に再利用できる特徴量定義を求めています。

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

## よくある落とし穴

- **Notebookごとに特徴量を異なる方法で計算する。** 再利用定義をガバナンス対象Feature Assetにまとめます。
- **時間変化特徴量にLabel Timestampを渡さない。** Point-in-time結合には観測時刻が必要です。
- **Training Set Metadataなしでモデルを記録する。** 適切な場合Feature Engineeringモデル記録経路を使います。
- **必須Entity列やリクエストソース列を忘れる。** Training Set作成前にSchemaを検証します。
- **開発者権限を本番アクセスの証拠にする。** Pipeline IDとServing IDを別々にテストします。
- **Backfillと遅延データを無視する。** ソース期間を記録し学習行への訂正影響を評価します。

## 試験での着眼点

- Feature Viewが再利用特徴量と依存関係をどう定義するか説明します。
- ラベル付きデータに`FeatureEngineeringClient.create_training_set`を使います。
- Point-in-time結合で必要なEntity、時間列を特定します。
- Training Setとモデルを記録し特徴量Lineageを保持します。
- 自動Feature更新、学習、検証、デプロイを制御ワークフローにつなげます。

## まとめ

- 登録Feature定義で計算とLineageを再利用できます。
- Label DataFrameに特徴量が必要とするEntity、Timestampを含めます。
- `create_training_set`でfit前にPoint-in-timeロジックを適用します。
- Training Setとともにモデルを記録すると後続Score用Feature Metadataを保持します。
- ソース更新、検証、学習、評価を依存するWorkflow Stageとして自動化します。
- 各環境でCatalog権限とData Quality検査を適用します。
