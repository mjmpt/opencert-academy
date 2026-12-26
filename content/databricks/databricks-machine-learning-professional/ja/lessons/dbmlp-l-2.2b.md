---
id: dbmlp-l-2.2b
exam: databricks-machine-learning-professional
exam_version: Exam published September 30, 2025; guide updated September 30, 2025
objective_ids:
- dbmlp-2.2
lang: ja
title: 特徴量、モデル、Servingインターフェースをまとめてテストする
summary: Schema、Feature Lookup、Model Signature、Prediction Endpointの契約テストとステージング統合検査を追加します。
origin: ai-draft
sources:
- url: https://docs.databricks.com/aws/en/machine-learning/mlops/mlops-workflow
  title: MLOps workflows on Databricks
  checked: '2026-12-19'
  expect:
  - Integration tests run all pipelines
  - temporary endpoint
- url: https://docs.databricks.com/aws/en/machine-learning/model-serving/model-serving-pre-deployment-validation
  title: Validate a model before deploying it to Model Serving
  checked: '2026-12-19'
  expect:
  - clean environment
  - sample request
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
医療分析チームは1つのPull Requestで特徴量変換とCustom Model Wrapperを変更しました。変換の単体テストは合格しますが、列名と型がModel Signatureと違うためステージングEndpointは要求を拒否します。Releaseエンジニアは、本番トラフィックに影響する前に契約違反を検出するテストを必要としています。
:::

## 知っておくべきこと

### テスト対象を境界に合わせる

単体テストは小さく分離した関数を検査します。高速であり、Null、不正カテゴリ、空入力、しきい値計算など境界ケースを確認できます。単体テストでは入力と期待出力を明示します。稼働本番テーブル、Endpoint、共有可変環境に依存させません。決定的な変換なら、小さなFixtureでSchemaまたは業務規則の退行を検出できます。

統合テストでは複数部品の接続を検査します。ML Pipelineは特徴量計算、学習、モデル記録、推論、監視、Servingを接続します。1行の期待特徴量値を返すことを単体テストで確認できますが、登録Feature LookupがEntity Keyを解決することや、モデルEndpointが要求Schemaを受け取ることまでは証明しません。

End-to-endテストではデプロイ済みインターフェースを通じてWorkflowを実行します。処理が遅く、一時Endpoint、Catalog権限、コンピュート起動、代表データが必要な場合があります。資産を隔離したステージングで実行します。過去の障害境界を省かずにコストを抑えられるよう、小規模データや少ない学習Iterationを使う段階を決めます。

### テストデータとSchema契約

Schemaテストでは必須列、型、関係する場合Null許容性、安定出力名をアサートします。Feature Pipelineが期待値をすべて返しても、列名変更や`DOUBLE`から`STRING`への型変更で下流コードが壊れることがあります。有効データと起こり得る不正データを表すFixtureを使います。モデル経路に影響する場合は、重複Key、欠損値、未知カテゴリ、Timestamp境界、観測数の少ないグループを含めます。

処理が順序を保証しない限り、正確な行順を要求しないでください。分散変換は順序を保たない場合があります。安定Keyでの比較、集約、必要ならSort、Set一致を使います。Float結果には脆い完全一致でなく数値処理に妥当な許容差を定めます。

Feature Lookupにも契約検査が必要です。Training SetまたはInference要求で使うEntity KeyとTimestampを渡します。既知ソースレコードとFeature値を比較します。観測時刻後の最新ソース値を使うケースを含め、未来情報漏えい退行を検出します。オンラインLookupでは既存Keyと、文書化Fallbackまたは失敗挙動下の欠落Keyを試します。

### Endpoint作成前にモデルパッケージを検証する

Serving環境は学習Notebookと同じPython環境とは限りません。Clean Environmentで検証すれば不足Package、依存競合、モデルDeserialization失敗、要求Payloadと入力の不一致を見つけられます。Model Signatureはモデルが期待する入出力を記述します。必須列がない、型が変わる、形式が違う場合、Notebook上で予測できてもServing要求は失敗することがあります。

記録済みSignatureまたは入力例からサンプル要求を作ります。通常要求と、最小値、対応する場合Null、未知カテゴリなどサービスで重要な境界値をテストします。合成または承認済みデータを使います。文書化された必要性とアクセス規則なしに、本番個人情報をTest Artifactへ含めません。

Endpoint統合テストではHTTP成功だけでなく応答形状、期待型を検査します。成功レスポンスでもモデルVersionや出力列が違う場合があります。テストしたEndpoint構成とモデルVersionを記録します。後続デプロイでモデルVersion、コンピュート、Package環境、入力Schemaを変えたら関連統合テストを再実行します。

### CI失敗を対応可能にする

各Pull Requestで高速単体チェックを実行し、その後ステージング資産を使った統合テストに進むよう整理します。単体失敗は変更を止めます。統合結果をPull RequestまたはRelease記録に添付します。テスト後に一時EndpointとTableを削除し、ログと簡潔な証拠は保持します。外部サービス停止によるテスト失敗は、コードアサーション失敗と分けて報告します。

テストは再現可能にします。関連Library Versionを固定または記録し、対応時はSeedを固定し、一時Pathを隔離します。共有Tableを使うテストは専用SchemaとCleanup Policyを使います。Production Assetに破壊的統合テストを実行しないでください。テストJobが互いに干渉せず、曖昧なレコードを残さない場合のみステージングCatalogを共有します。

| テスト層 | アサーション例 | 典型コスト |
|---|---|---|
| 単体 | 変換の期待Schemaと値 | 低 |
| 契約 | Feature Key、Model Signature、要求列が一致 | 低から中 |
| 統合 | Feature、学習、推論、監視が接続 | 中 |
| Endpoint | 一時Serving Endpointが要求を受け期待形状を返す | 中から高 |

## 実務での動作

医療チームは3つの確認を追加します。1つ目は通常、Null、範囲外値で変更した正規化関数を検証する単体テストです。2つ目は変換済みDataFrame SchemaとModel Signatureを比較する契約テストです。3つ目はステージングでClean Environmentにモデルをロードし、一時Endpointへ合成要求を送ります。

```python
def test_request_columns_match_signature(signature, request):
    expected = [field.name for field in signature.inputs]
    actual = list(request.keys())
    assert actual == expected

def test_normalization_handles_null():
    result = normalize_features(make_fixture(value=None))
    assert result.schema["normalized_value"].dataType.simpleString() == "double"
    assert result.count() == 1
```

EndpointテストはModel Version、要求Schema、Response Status、Response列を記録します。予測型と行数を確認します。Model StateとRuntimeを固定しない限り、非決定モデルの予測完全一致は要求しません。ただしテスト対象ArtifactがEndpointで稼働し、互換性のある応答を返すことは確認します。

:::predict パッケージテストはローカルフィクスチャで合格しましたが、ステージングでは null 特徴量を含む要求への応答から prediction フィールドが欠落しました。モデルを変更する前にチームはどの証拠を取得すべきですか？
テスト済みモデルバージョン、要求と応答のスキーマ、特徴量検索結果、エンドポイント状態、実行時パッケージ詳細を取得します。null ケースを合成入力でステージング再現し、入力契約、検索、デシリアライズ、応答形状の失敗を区別します。
:::

### ケースレビュー: テスト証拠をサービング契約に結び付ける

ローカルパッケージテストで、モデルが読み込まれフィクスチャから結果を生成することは確認できます。しかし、エンドポイントが同じスキーマを受け取り、同じ特徴量キーを検索し、利用側の期待どおりに結果をシリアライズすることまでは示しません。エンドポイントが使うバージョンとモデル URI、要求フィールドと型、応答フィールドと型を記録します。null 特徴量を試す合成要求と、比較用の通常要求を 1 つずつ使います。個人データを露出せず、観測可能な境界をレビュー担当者に示せます。

応答フィールドが欠けたときは、すぐモデルを変更せず全経路を調べます。特徴量検索とフォールバック動作を確認し、入力検証に合格したか、モデルパッケージが期待依存関係を読み込んだかを確認します。最後に生の予測オブジェクトをエンドポイント応答形状と比較します。統合テストでは、非決定的推論の完全一致出力を避けながら、キーの存在、型、行数を検査できます。レポートをテスト対象バージョンと環境とともに保存します。確認後に一時ステージングリソースを片付けます。この証拠で失敗を対応可能にし、ノートブックまたはローカルテストの合格をエンドポイント準備完了の証明と取り違えないようにします。

```oca-lab
{
  "id": "dbmlp-22b-serving-test-boundary",
  "type": "branch",
  "title": "合成証拠でサービング境界全体をテストする",
  "start": "load",
  "nodes": {
    "load": {
      "prompt": "パッケージテストではローカルフィクスチャでモデルを読み込みました。ステージングでは null 特徴量を含む合成要求に prediction フィールドがありません。まずどのテストを追加すべきですか？",
      "choices": [
        {
          "label": "要求スキーマ、検索結果、応答スキーマ、モデルバージョンを記録する分離エンドポイントテストを追加する。",
          "verdict": "best",
          "outcome": "テスト済み成果物に証拠を結び付け、サービング境界全体で失敗を実行できます。",
          "explain": "ローカルパッケージテストではエンドポイント検索やシリアライズを検証できません。",
          "next": "request"
        },
        {
          "label": "より大きなローカルフィクスチャでパッケージ読み込みテストを繰り返す。",
          "verdict": "avoid",
          "outcome": "ステージング障害が未解明のまま、同じローカル境界を再度テストします。",
          "explain": "大きなフィクスチャでも特徴量検索やエンドポイント応答経路は実行されません。"
        }
      ]
    },
    "request": {
      "prompt": "エンドポイントテストでは、モデルパッケージは正常に読み込まれましたが、指定キーの特徴量検索が行なしで返りました。チームが次に調べるべきことは何ですか？",
      "choices": [
        {
          "label": "検索失敗を記録せず、モデル出力フィールドを既定値に変える。",
          "verdict": "avoid",
          "outcome": "応答がキーや鮮度の障害を監視から隠すおそれがあります。",
          "explain": "フォールバックには明示的な契約と観測可能な利用記録が必要です。"
        },
        {
          "label": "合成データを使い、キー正規化、ステージング特徴量行の有無、サービング ID の読み取り権限を確認する。",
          "verdict": "best",
          "outcome": "不正なキー、テスト行の欠落、認可問題を区別できます。",
          "explain": "これらの確認は観測された検索欠落を対象にし、本番データをテストから除外します。"
        }
      ]
    }
  }
}
```

:::warning よくある落とし穴
- **単体テスト合格がEnd-to-endを保証すると考える。** Feature、Serving境界に統合検査を加えます。
- **成功経路だけをテストする。** Null、Schema変更、欠落Key、境界値を含めます。
- **順序なし分散出力を行番号で比較する。** 安定KeyでJoinするかSort結果を比べます。
- **学習Notebook環境だけでServingをテストする。** Clean Model Environmentで検証します。
- **要求Fixtureに実個人情報を送る。** 合成または承認済みテストデータを使います。
- **本番TableまたはEndpointをテスト間で共有する。** 隔離ステージング資産とCleanupを使います。
:::

:::exam-lens 試験での着眼点
- 単体、契約、統合、Endpointテストを区別します。
- Feature、推論の境界ケースに代表Fixtureを選びます。
- Schema、Feature Lookup Key、Model Signature、Response Shapeを検証します。
- Clean EnvironmentでPackage、Deserialization問題を検出します。
- 本番リソースへ触れず統合失敗を検出するステージングテストを設計します。
:::

## まとめ

- 単体テストは分離関数を、統合テストは接続済みPipeline部品を検証します。
- SchemaとFeature Keyを明示的な契約としてテストします。
- Model SignatureとPackage環境はServing準備状況の一部です。
- ステージングEndpointは合成要求を使い、テストVersionを記録します。
- テストデータを隔離し、失敗を行動可能にし、一時資産をCleanupします。
