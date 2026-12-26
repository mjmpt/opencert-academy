---
id: dbmlp-l-1.7b
exam: databricks-machine-learning-professional
exam_version: Exam published September 30, 2025; guide updated September 30, 2025
objective_ids:
- dbmlp-1.7
lang: ja
title: Serving用オンライン特徴量を公開し更新する
summary: オンライン特徴量Serving経路を選び、同期、鮮度を考慮してリクエスト時ワークロードのLookupを検証します。
origin: ai-draft
sources:
- url: https://docs.databricks.com/aws/en/machine-learning/feature-store/online-workflows
  title: Use features in online workflows
  checked: '2026-12-19'
  expect:
  - Online Feature Store
  - feature serving endpoint
- url: https://docs.databricks.com/aws/en/machine-learning/feature-store/materialized-features
  title: Materialize Feature Views
  checked: '2026-12-19'
  expect:
  - Expiry advances only on a trigger
  - online value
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
小売Personalizationモデルは各Page要求で顧客の最近の活動情報を必要としています。ソーステーブルは日中に更新され、アプリケーションには低レイテンシーが必要です。現行Endpointは要求ごとに大きな履歴テーブルをQueryします。オンライン特徴量の公開方法と「十分に新しい」の定義が必要です。
:::

## 知っておくべきこと

### Model ServingとFeature Servingを区別する

Online Feature Storeで現行特徴量値を低レイテンシーLookupに利用できます。DatabricksモデルEndpointを呼び出さず、外部アプリケーションやルールエンジンが特徴量を必要とする場合、Feature Serving Endpointが適します。Feature Engineering Client経由で記録したモデルでは、Model Serving Endpointが自動Feature Lookupを含められます。利用者が必要とするのがモデル予測か、別判断システム向け特徴量値かでインターフェースを選びます。

Online Feature ViewまたはFeature TableをOnline Feature Storeへ同期できます。実体化表現はリクエスト時アクセス用です。Feature Engineering Clientでモデルを記録すると、特徴量Lineageを保存し、Servingで宣言特徴量を自動Lookupできます。Metadataを保存していない場合、呼び出し側またはアプリケーションが必要な値を明示する場合があります。

このLookup経路でOnlineとOfflineソースのタイミングが同じになるわけではありません。Batch Training Setは履歴ソースからPoint-in-time値を使えます。Online実体化は設定Triggerの実行時のみ更新する場合があります。アプリケーションは使用ソース、最終更新時刻、特徴量欠落または期限切れ時の動作を把握する必要があります。

### 鮮度を運用契約として定義する

鮮度は、アプリケーション判断時点に対する特徴量値の経過時間です。不正検出モデルは数秒以内の更新が必要かもしれませんが、メール推薦は日次更新で足りる場合があります。ユースケースとレイテンシー予算から許容最大年齢を決め、その要件を満たせる実体化またはRefresh Triggerを選びます。Endpointがリアルタイム要求を受け付けるというだけで「リアルタイム」と約束しません。

実体化特徴量の動作はTriggerに依存します。ソーステーブルCommitで実体化RefreshがTriggerされるとオンライン値と有効期限が進みます。時間経過だけではRefreshを強制しません。ソース公開が止まると、次のCommitまで古い値がオンラインに残る可能性があります。鮮度監視ではEndpoint要求数だけでなく、ソース到着時刻と実体化状態も確認します。

Serving時に特徴量が利用可能になったことを示すTimestampを使います。ソースEvent Timestampが公開時刻より古い場合、OfflineとOnline Joinが異なる可能性があります。その場合、学習時とServing時に別の状態をモデルへ渡します。データ契約でEvent Time、Ingestion Time、Feature Availability Timeを区別します。Point-in-time評価で各経路が履歴値をどう再構成するか確認します。

### Key、ペイロード、欠落値を計画する

Feature Lookupには`customer_id`など行を識別するEntity Keyが必要です。学習とServingで型と正規化を一致させます。過去学習では整数ID、本番アプリケーションが空白付き文字列を送ると、人間には同じ値に見えてもLookupが欠落する場合があります。

一部のオンライン特徴量はリクエスト値から計算します。アプリケーションが現在のCart Totalや配送先を渡す場合です。このリクエスト時特徴量はFeature Tableに保存されません。Model Signatureは必須入力として記述し、呼び出し側が値を渡します。リクエスト入力とLookup特徴量を分け、欠落がCallerとFeature Storeのどちらで起きたか監視できるようにします。

値が欠落または古い場合のEndpoint挙動を定めます。要求を拒否する、文書化済み既定値を使う、Fallbackモデルを適用する方法があります。業務リスクで選びます。既定値を使うと同期障害を隠す場合があるため使用回数を測ります。Regulated DecisionではFail-closedの方が安全かもしれませんが可用性が下がる可能性があります。欠落KeyとOnline RecordがないEntityで動作をテストします。

### 本番経路とアクセス問題から守る

EndpointまたはアプリケーションにはOnline Feature Sourceを読む権限が必要です。Notebook作者のアクセス権はServing IDの権限を証明しません。本番で使うIDでテストします。Feature Table所有者、Online Store構成、Endpoint権限、ソース資格情報をデプロイワークフローで可視化します。

Lookupレイテンシー、特徴量年齢、欠落Key率、ソースRefresh完了、予測エラーを測定します。これらは異なる問いに答えます。Endpoint遅延が低くてもデータ鮮度は保証されません。Feature Refreshが成功してもモデルServingに別問題がある場合があります。機微値を不要に公開せず不正判断を調査できるよう、承認済み保持ポリシーに従い要求Metadataとモデルバージョンを記録します。

| 利用者の要件 | 適した経路 | 主な運用確認 |
|---|---|---|
| アプリが予測を必要とする | Metadataがある場合、自動Feature Lookup付きModel Serving | Model Signature、Lookup成功、Endpoint健全性 |
| 外部ルールエンジンが特徴量値を必要とする | Feature Serving Endpoint | Key Schema、オンライン鮮度、認証 |
| Offline学習またはBatch Score | 履歴ソースデータを使うFeature Engineering Client | Point-in-time整合性とソースバージョン |
| 一時的な値をリクエストが提供する | Model Signature内のRequest Feature | Callerペイロード検証、欠落挙動 |

## 実務での動作

小売業者は日次購入合計をFeature Viewで計算し、ソーステーブル更新時にオンラインStoreへ実体化します。モデルはFeature Metadataとともに記録します。要求は顧客KeyとOn-demand Cart Valueを送ります。Serving経路は保存済み購入合計をLookupし、Caller提供Cart Valueを使います。

```python
from databricks.feature_engineering import FeatureEngineeringClient

fe = FeatureEngineeringClient()

# The model is logged with registered features and its training set.
fe.log_model(
    model=model,
    artifact_path="personalization_model",
    flavor=mlflow.sklearn,
    training_set=training_set,
    registered_model_name="prod.retail.personalization",
)

# At inference, callers provide the entity key and request-only values.
request = {
    "customer_id": "C-1042",
    "cart_total": 78.50,
}
```

公開前にチームはFeature View登録、ソース更新後の実体化成功、既存顧客Keyを解決するOnline Endpointを検証します。Feature Rowがない新規顧客を調べ、合意済みFallback挙動を確認します。ソースCommitが止まった場合の特徴量年齢も確認します。予測を返したEndpoint要求だけでは値が古い場合に十分な証拠ではありません。

:::predict 特徴量サービングエンドポイントは `customer_id=C-1042` の値を返しますが、モデルサービングは segment フィールドが空の予測を返します。ソース更新は学習スナップショットより後に完了しました。所有者が最初に比較すべき証拠は何ですか？
モデルが記録した特徴量メタデータと要求契約を、特徴量サービング検索と比較します。キー正規化、特徴量の経過時間、欠損値処理、応答スキーマを含めて確認します。検索成功だけでは、モデルが期待値を受け取った証拠にはなりません。
:::

### ケースレビュー: 検索成功と利用可能な推論を区別する

サポートチームは特徴量サービングとモデルエンドポイントの両方から HTTP 成功応答を得ていますが、下流レポートでは segment 値が空です。通信成功を 1 つの指標として扱います。正確なエンティティキーを使った合成要求を調べ、特徴量検索結果からモデル入力へ、モデル出力から応答契約へ追跡します。これでキー不一致、特徴量欠落、応答のシリアライズ問題を切り分けられます。

レビューには特徴量定義、想定型、ソース時刻の意味、保存行がないエンティティへの動作を明記します。検索キー形式が学習セットと異なる場合は、文書化した境界で正規化し、両方の形式をテストします。値が古い場合は、モデルコードを変更する前にソース活動とマテリアライズ時刻を調べます。フォールバックは要求を継続させる一方でデータ品質障害を隠すことがあるため、利用頻度を記録し、要求を拒否する条件を定めます。最後に応答スキーマを利用側の必須フィールドと比較します。ヘルスチェック成功で不正な特徴量値や不完全な応答が隠れないよう、各確認を分けます。

:::warning よくある落とし穴
- **利用者が特徴量だけ必要なのにモデルEndpointを使う。** 適切な場合はFeature Servingでオンライン特徴量を公開します。
- **時間経過で実体化特徴量がRefreshすると仮定する。** 設定TriggerとソースCommitを確認します。
- **Event TimeとAvailability Timeを混同する。** 学習とオンライン鮮度の意味を合わせます。
- **Entity Key正規化を暗黙のままにする。** 要求境界で名前、型、形式を検証します。
- **欠落値に黙って既定値を入れる。** Fallback使用を測定し要求拒否条件を定めます。
- **Endpointレイテンシーだけを見る。** Feature Age、Lookup欠落、ソースRefreshも監視します。
:::

:::exam-lens 試験での着眼点
- 利用者に応じてFeature ServingまたはModel Servingを選びます。
- Feature Engineering Metadataとともに記録したモデルの自動Lookupを説明します。
- 実体化Trigger、古い値、有効期限を考えます。
- Endpointで必要なEntity KeyとRequest Source値を特定します。
- データ鮮度をEndpoint健全性、モデル品質から分けて監視します。
:::

## まとめ

- Online Featureは低レイテンシーLookup用で、Batch Tableとは実行経路が異なります。
- Model Endpointは依存Metadataを保存した場合に自動Feature Lookupを行えます。
- Feature Serving Endpointは直接特徴量を必要とする外部利用者へ値を公開します。
- 実体化値は設定Trigger時に更新されるため、年齢とソース活動を監視します。
- 公開前にKey、要求入力、欠落値対応、アクセスIDを定義します。
- Lookup成功だけでなく古さや欠落レコードもテストします。
