---
id: dbmlp-l-3.2
exam: databricks-machine-learning-professional
exam_version: Exam published September 30, 2025; guide updated September 30, 2025
objective_ids:
- dbmlp-3.2
lang: ja
title: カスタムPyFuncモデルをパッケージ化しQueryする
summary: 独自推論ロジックとArtifactsをMLflow PyFuncモデルにまとめ、Unity Catalogに登録してServing EndpointにQueryします。
origin: ai-draft
sources:
- url: https://docs.databricks.com/aws/en/machine-learning/model-serving/deploy-custom-python-code
  title: Package your model for Model Serving
  checked: '2026-12-19'
  expect:
  - custom Python model
  - load_context
  - Unity Catalog
- url: https://docs.databricks.com/aws/en/machine-learning/model-serving/glossary
  title: Model Serving overview
  checked: '2026-12-19'
  expect:
  - REST API endpoints
  - MLflow Deployments SDK
- url: https://docs.databricks.com/aws/en/machine-learning/feature-store/feature-function-serving
  title: Feature Serving endpoints
  checked: '2026-12-19'
  expect:
  - predict() API
  - machine-to-machine OAuth tokens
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
不正対策チームは、必要な前処理を含む形ではMLflowがパッケージ化できないフレームワークの分類器を使用しています。各要求で対数変換を行い、キャリブレーションArtifactを読み込み、確率とレビューラベルを返します。エンジニアは、推論に必要なコードとファイルを保持し、Unity Catalogに登録でき、対応ServingインターフェースからQuery可能なデプロイモデルを1つ作る必要があります。
:::

## 知っておくべきこと

### 独自動作が必要な場合にカスタムPyFuncを選ぶ

MLflowの`pyfunc` Flavorはモデル共通の予測インターフェースを提供します。カスタムPyFuncは、前処理や後処理が必要な対応Estimator、Native MLflow Flavorがないフレームワーク、またはリクエスト固有ロジックを包む場合に利用できます。適切なNative MLflow Flavorがあり独自処理も不要なら可能な限りそれを使います。Custom Wrapperを使うと、チームがテスト、保守するコードと依存関係が増えます。

カスタムPythonモデルは`predict`を実装します。このMethodは推論要求ごとに実行され、リクエスト固有処理を担当します。入力列を検証し、変換し、内部Estimatorを呼び出し、出力を整形できます。重みやLookup Artifactを読み込む必要がある場合、モデル初期化時に一度ロードする`load_context`を実装します。毎要求で同じファイルを読み込むと不要な遅延とI/Oが発生します。

必要なコードとArtifactsをモデルと一緒にパッケージ化します。Artifactには重み、Tokenizer、キャリブレーションファイル、予測時に必要な入力などを含められます。MLflowはArtifactを記録し、Model Contextを通じてパッケージ内Pathを提供します。推論実装に必要なら共有コードも含められます。開発者Notebook内のファイルシステムや、モデル記録済み依存関係に含まれない変更可能なリモートファイルに依存しないでください。

### Unity Catalogでモデルを登録し統制する

モデルをUnity Catalogへ登録すると、ガバナンスされたモデルIDとバージョンが作られます。モデル名はCatalog、Schema、モデル名を使います。登録によってWorkspace間のアクセス制御、リネージ、検索を支援します。登録IDにはCatalog、Schema、モデル作成の必要権限が必要です。EndpointをQueryできる利用者がモデルRegistryへの広い書き込み権限も必要とは限りません。

適切な場合、記録モデルに入力例と署名を含めます。署名は期待する入力、出力構造を明確にし、非互換要求の検出に役立ちます。Endpoint作成前にNotebookなどでモデルをロード、予測テストします。次にServing依存関係を使う環境で検証します。学習NotebookでImportできるモデルでも、パッケージ、Artifact、Pythonバージョンが不足するとServingで失敗する可能性があります。

### 対応インターフェースからデプロイしてQueryする

Model Servingは登録モデルバージョンをEndpointの背後でデプロイします。Serving UI、Databricks CLI、REST API、MLflow Deployments SDKを使ってEndpointを作成、管理できます。Endpoint準備完了後、アプリケーションは文書化されたJSONペイロードを送信し、予測を受け取ります。ペイロードはモデル入力署名とEndpointインターフェースに従う必要があります。下流システムと統合する前に、代表値、必須値欠落、出力形状をテストします。

MLflow Deployments SDKはEndpoint Query用Pythonクライアントです。Feature Servingの文書例では`predict` APIがExperimentalとされるため、選択時はAPI変更を考慮します。既存連携がHTTPならREST要求が代替になります。開発時にはUIでEndpointをQueryし、生成要求例を確認できます。クライアントと運用要件に合う対応方式を選択します。

自動化アプリケーションでは承認済み認証を使用します。Databricksは本番自動化にMachine-to-machine OAuth Tokenを推奨しています。アクセストークンをQuery文字列、Notebook、モデル入力、コミット済み構成に含めないでください。資格情報は対応Runtimeまたはサービス構成に保持し、Endpoint権限を制限し、組織の手順に従って認証情報を更新します。これらの制御でServingインターフェースとモデルデータを守ります。

### リクエストとレスポンスの動作を設計する

モデルの`predict`実装では、すべてのリクエストを未検証入力として扱います。必須列と型を検証し、文書化した任意値だけを処理し、予測可能な形式を返します。これは防御的入力検証であり、脆弱性発見作業ではありません。内部Stack TraceやファイルPathを呼び出し側に返さないでください。機微ペイロードを不要に保持せず、障害診断に必要な運用情報を記録します。

予測出力は下流利用者契約に一致させます。Risk Scoring APIは確率と判断ラベルを返す場合があります。バッチ処理では入力行ごとのDataFrame出力が必要かもしれません。安定したフィールド名と型でクライアント統合の信頼性を高めます。1入力から複数出力を返す場合、その順序またはキーを明確に定義します。

| コンポーネント | 責任 | 検証項目 |
|---|---|---|
| `predict` | 入力検証、変換、推論、出力整形 | 既知入力で期待列と型が返る |
| `load_context` | モデル初期化時にArtifactを一度読み込む | Serving環境で必須ファイルが利用可能 |
| MLflowモデル署名 | 入出力スキーマの記述 | Endpoint要求が署名に合う |
| Unity Catalogモデル | モデルIDとバージョンの統制 | Catalog、Schema、権限、リネージが正しい |
| Model Serving Endpoint | 推論用デプロイバージョンの公開 | Endpoint準備済みでサービス要件内に応答 |
| ClientまたはREST連携 | 有効ペイロード送信と応答処理 | 認証、ペイロード、応答、エラーを処理 |

## 実務での動作

不正モデルWrapperはシリアル化済み分類器をパッケージ済みArtifactから読み込み、入力列を変換し、確率とラベルを返します。PyFuncモデルとして記録し、チームのUnity Catalogモデル名に登録します。入力例で要求構造を定めます。Endpoint作成前に登録バージョンをロードし、予測を確認します。

```python
import mlflow
import numpy as np
import pandas as pd


class FraudScorer(mlflow.pyfunc.PythonModel):
    def load_context(self, context):
        import joblib
        self.classifier = joblib.load(context.artifacts["classifier"])

    def predict(self, context, model_input):
        required = {"amount", "miles_from_home"}
        missing = required.difference(model_input.columns)
        if missing:
            raise ValueError(f"Missing required input columns: {sorted(missing)}")
        features = np.log1p(model_input[["amount", "miles_from_home"]])
        score = self.classifier.predict_proba(features)[:, 1]
        return pd.DataFrame({"fraud_score": score})
```

実際の記録呼び出しには、モデルオブジェクト、パッケージ済み分類器Artifact、入力例、依存関係、Unity Catalog登録モデル名を渡します。チームはDatabricks Runtimeに対応する現行MLflow APIを使い、生成された登録モデルバージョンを検証します。そのバージョン用Model Serving Endpointを作り、準備完了状態になるまで待ちます。

Pythonアプリケーションは構成済みWorkspace資格情報でDatabricks Deployments Clientを作り、文書化された予測操作にEndpoint名とペイロードを渡します。承認済みOAuth構成から資格情報を取得します。Timeoutとサービスエラーを処理し、秘密情報や不要な顧客データをログに含めず要求Correlation IDを記録します。Endpoint応答を宣言出力契約と照合します。

```python
import mlflow.deployments

client = mlflow.deployments.get_deploy_client("databricks")
response = client.predict(
    endpoint="fraud-scoring",
    inputs={
        "dataframe_records": [
            {"amount": 125.0, "miles_from_home": 3.4}
        ]
    },
)
```

Endpointでは少数の有効要求、必須列欠落要求、代表的境界値をテストします。デプロイ後にEndpoint指標とInferenceログを確認します。Artifactや前処理規則の更新が必要なら、現在のバージョンの背後のファイルを変更するのではなく、新バージョンを記録、登録し、リリースワークフローでデプロイします。

:::predict カスタムモデルはノートブックでは確率を返しますが、パッケージ化された prediction メソッドではクラス名を返します。統合テストではどの出力を確認すべきですか？
パッケージ済みモデルを PyFunc インターフェースで読み込み、代表的入力で prediction メソッドを呼び出します。返された名前、形状、型をクライアント契約と比較します。ノートブック内の確率計算は別経路です。
:::

:::warning よくある落とし穴
- **十分なNative Flavorがあるのに独自コードを書く。** 独自挙動またはフレームワーク制約が必要な場合だけCustom PyFuncを使います。
- **予測呼び出しごとにArtifactを読む。** 再利用ファイルは`load_context`で読み、モデルと一緒にパッケージ化します。
- **Notebook内ファイルや未宣言パッケージに依存する。** コードとArtifactを含めServing環境で検証します。
- **明確な入力契約なしで登録する。** 入力例とモデル署名を用意しテストします。
- **準備完了前からEndpointをQueryできると思う。** 状態を確認しデプロイ後に代表リクエストを送ります。
- **ソースまたは要求データに資格情報を入れる。** 承認済みMachine認証を使い保護Runtime構成に保持します。
:::

:::exam-lens 試験での着眼点
- 前処理、後処理、未対応Framework、要求ロジックに必要な場合Custom PyFuncを選びます。
- 要求ごとに実行する`predict`と初期化時に一度実行する`load_context`を区別します。
- パッケージArtifactとUnity Catalog登録がデプロイ、ガバナンスを支える方法を説明します。
- UI、REST API、対応SDKを通じてModel Serving EndpointをQueryします。
- モデルスキーマ、Endpoint準備、認証、レスポンス挙動を検証します。
:::

## まとめ

- Custom PyFuncはMLflow共通モデルインターフェースでPython推論動作をパッケージ化します。
- `predict`は要求を処理し、`load_context`は初期化時にArtifactを読み込めます。
- MLflow Artifactと依存関係をServing環境で利用可能にします。
- Unity CatalogでガバナンスされたモデルIDとバージョンを記録します。
- Model Serving Endpointは対応UI、CLI、REST、SDK経由の要求を受け付けます。
- 安全な認証、スキーマ検査、Endpoint監視も本番デプロイの一部です。
