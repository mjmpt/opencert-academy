---
id: dbmlp-l-2.2b
exam: databricks-machine-learning-professional
lang: ja
title: 特徴量、モデル、Servingインターフェースをまとめてテストする
summary: Schema、Feature Lookup、Model Signature、Prediction Endpointの契約テストとステージング統合検査を追加します。
---

## シナリオ

医療分析チームは1つのPull Requestで特徴量変換とCustom Model Wrapperを変更しました。変換の単体テストは合格しますが、列名と型がModel Signatureと違うためステージングEndpointは要求を拒否します。Releaseエンジニアは、本番トラフィックに影響する前に契約違反を検出するテストを必要としています。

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

## よくある落とし穴

- **単体テスト合格がEnd-to-endを保証すると考える。** Feature、Serving境界に統合検査を加えます。
- **成功経路だけをテストする。** Null、Schema変更、欠落Key、境界値を含めます。
- **順序なし分散出力を行番号で比較する。** 安定KeyでJoinするかSort結果を比べます。
- **学習Notebook環境だけでServingをテストする。** Clean Model Environmentで検証します。
- **要求Fixtureに実個人情報を送る。** 合成または承認済みテストデータを使います。
- **本番TableまたはEndpointをテスト間で共有する。** 隔離ステージング資産とCleanupを使います。

## 試験での着眼点

- 単体、契約、統合、Endpointテストを区別します。
- Feature、推論の境界ケースに代表Fixtureを選びます。
- Schema、Feature Lookup Key、Model Signature、Response Shapeを検証します。
- Clean EnvironmentでPackage、Deserialization問題を検出します。
- 本番リソースへ触れず統合失敗を検出するステージングテストを設計します。

## まとめ

- 単体テストは分離関数を、統合テストは接続済みPipeline部品を検証します。
- SchemaとFeature Keyを明示的な契約としてテストします。
- Model SignatureとPackage環境はServing準備状況の一部です。
- ステージングEndpointは合成要求を使い、テストVersionを記録します。
- テストデータを隔離し、失敗を行動可能にし、一時資産をCleanupします。
