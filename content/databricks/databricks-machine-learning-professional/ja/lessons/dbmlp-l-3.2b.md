---
id: dbmlp-l-3.2b
exam: databricks-machine-learning-professional
exam_version: Exam published September 30, 2025; guide updated September 30, 2025
objective_ids:
- dbmlp-3.2
lang: ja
title: 再現可能な依存関係とともにCustom PyFuncモデルをパッケージ化する
summary: Custom Modelコード、依存関係、Signature、Artifactを保持し、一貫して検証、Servingします。
origin: ai-draft
sources:
- url: https://docs.databricks.com/aws/en/machine-learning/model-serving/model-serving-quickstart
  title: Model Serving quickstart
  checked: '2026-12-19'
  expect:
  - MLflow
  - Unity Catalog
- url: https://docs.databricks.com/aws/en/machine-learning/model-serving/deploy-custom-python-code
  title: Package your model for Model Serving
  checked: '2026-12-19'
  expect:
  - PythonModel
  - load_context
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
物流会社にはscikit-learn Estimatorと手書き正規化処理を組み合わせたRanking Modelがあります。EstimatorだけならNotebookで良好に動きますが、ServingチームはNotebookのPython環境を再現できず、必要な語彙ファイルも見つけられません。モデル所有者は予測コードと依存関係をMLflowでパッケージ化、記録し、追跡可能なソースを持つArtifactとしてUnity Catalogに登録します。
:::

## 知っておくべきこと

### PyFunc Modelで予測契約を定義する

MLflow Python Model FlavorではPython Model実装を使って独自推論ロジックを提供できます。ModelのLoad処理はContextからArtifactと依存情報を利用できます。Prediction Methodは入力Dataを受け取り、対応する形式で予測を返します。ServingシステムはEstimator内部実装を知らなくてもモデルArtifactをLoadできます。

契約はPython Classだけではありません。期待要求列、型、出力形状、前処理、Artifact、推論に必要なLibraryも含みます。Signatureで入出力Schemaを記述できます。Input Exampleは期待形状を説明し記録処理を検証する助けになります。どちらも実Serving Interfaceに対する統合テストの代わりではありません。

モデル挙動を定める変換処理をパッケージ推論経路内に置くか、別途Version管理したFeature計算契約にします。NotebookでEstimator呼び出し前にOne-hot Encoding、正規化、語彙Lookupをしている場合、そのコードを省略するとモデルが変わります。再現可能なArtifactには学習時と同じ変換を記録するか、Serving設計の一部として明示したガバナンスFeature Serviceを呼び出します。

### 依存関係とArtifactを明示する

PackageにはモデルLoad、実行に必要なLibraryを記述します。再現性が必要なら互換依存Versionを固定します。Interactive Clusterに入っている未宣言Libraryを使うと開発時は動き、Clean Serving環境で失敗する場合があります。Clean EnvironmentでLoadすると隠れた依存関係を発見できます。

ArtifactはLabel Mapping、Tokenizer Vocabulary、Calibration DataなどPythonコード以外のモデル入力です。消失または変更する可能性のあるWorkspace Pathに依存せず、モデルと一緒に記録します。Custom Python ModelではContext経由で記録済みArtifactをLoad処理から利用できます。Model Artifactへ秘密情報を置かないでください。CredentialはRuntimeの適切なSecretまたはIdentity機構に置きます。

Unity Catalog登録でガバナンスされたModel IDとVersion履歴を提供します。デプロイ済みModelをArtifact、権限境界に結び付けます。登録だけでは安全性、精度、本番Request互換性を証明しません。評価、承認、デプロイ制御は別の責任です。

### Load、Serialization、Serving挙動をテストする

学習Notebook稼働中だけでなく、記録、Load後もモデルが動く必要があります。保存済みArtifactをClean Processでテストします。LoaderがModelを再構築し、Artifactを解決し、期待行数と出力列の予測を返すか確認します。有効入力の場合、テストにNull、境界値、代表カテゴリを含めます。

Pythonや依存関係Version変更でSerializationに影響することがあります。対応Serialization機構を選び、記録環境を保持します。Custom Modelが非Python Runtimeまたは外部サービスを使う場合、依存関係を特定し、Networkアクセス、Identity、Timeout、障害処理を別途検証します。Package化しても利用不可の外部依存は信頼できません。

| Package構成要素 | 目的 | 検証する問い |
|---|---|---|
| Python Modelコード | Load、Predictionを実装 | 学習時の前処理と出力を再現するか |
| Dependency指定 | Runtime Libraryを宣言 | Clean環境で互換Versionを導入できるか |
| 記録Artifact | 補助推論データを提供 | 参照Fileをすべて含みVersion管理したか |
| Signature、Example | 要求、応答形状を記述 | 実Client Payloadが契約を満たすか |
| Unity Catalog Model Version | ガバナンスID、Lineageを提供 | デプロイIDが承認Versionを読めるか |

## 実務での動作

モデル作成者は記録ArtifactからEstimatorとVocabularyをLoadするWrapperを作ります。Wrapperは期待列を検証し、安定名の予測列を返します。Model Logging時にInput Example、Signature、Dependency Environmentを記録します。正確なLogging APIはWorkspace対応MLflow Versionによるため、ProjectでVersionを固定して対応API Referenceを使います。

```python
import mlflow
import pandas as pd
from mlflow.pyfunc import PythonModel

class RiskModel(PythonModel):
    def load_context(self, context):
        self.vocabulary = pd.read_parquet(context.artifacts["vocabulary"])

    def predict(self, context, model_input, params=None):
        required = {"income", "region"}
        missing = required.difference(model_input.columns)
        if missing:
            raise ValueError(f"Missing input columns: {sorted(missing)}")
        # Apply the same versioned preprocessing and estimator logic used in training.
        return pd.DataFrame({"risk_score": score_rows(model_input, self.vocabulary)})
```

登録前に、元のMemory内Objectでなく記録済みModelに代表入力を送信してテストします。既知Fixtureと予測を比べ、出力行が入力に対応することを確認します。Fixtureは期待動作を記録し、非公開学習Dataのコピーは含みません。その後、制御された書込み権限で検証済みArtifactを意図したUnity Catalog Catalog、Schemaへ登録します。

Release Pipelineは登録Model名とVersionを記録します。別のDeployment IDには承認Versionの読取権限を与え、Target Serving Endpointにデプロイします。文書化されたEndpoint入力形式で要求を送り、Response Schemaを検証します。必須列欠落で誤ったスコアを返さず、制御されたErrorになることも確認します。

:::predict パッケージには正しいライブラリバージョンが記載されています。作成者のマシンでは読み込みに成功しますが、クリーンな worker では語彙ファイルがなく失敗します。別途何を含める必要がありますか？
語彙をモデルアーティファクトに含め、読み込み済みモデルコンテキストから参照します。依存関係一覧が示すのはインストール可能ソフトウェアです。学習時に得た正確なトークン順序は再構築できません。このバージョンに対応する語彙を記録し、作成者のホームディレクトリがない環境でパッケージを読み込みます。既知の句にスコアを付け、記録済み結果と比較します。同じ名前でトークン順序が違うファイルは、単純な存在確認を通過してもすべての特徴量インデックスを変える可能性があります。
:::

:::warning よくある落とし穴
- **Estimatorだけをパッケージ化する。** 予測に影響する前処理と補助Fileも含めます。
- **Cluster導入Libraryに依存する。** Dependency Environmentを宣言、検証します。
- **Model ArtifactにWorkspace Pathを使う。** 必須Artifactをモデルと記録するかガバナンスServiceを使います。
- **Signatureだけで正しさが保証されると思う。** 意味的挙動と代表Payloadもテストします。
- **Unity Catalog登録が承認だと思う。** 評価、Releaseゲートを別に適用します。
- **学習Notebookだけでテストする。** デプロイ前に保存ArtifactをClean ProcessでLoadします。
:::

:::exam-lens 試験での着眼点
- Custom PyFuncに必要なコード、依存関係、Artifact、Signatureを特定します。
- 学習前処理が推論時にも必要な理由を説明します。
- Model Registration、Governanceと評価を区別します。
- Clean Environment、Serving契約で記録Artifactを検証します。
- Runtime権限とPackage内ファイルを分けます。
:::

## まとめ

- PyFuncはCustom Load、Predictionを共通Model Interfaceの背後でパッケージ化します。
- 再現推論には明示的Dependencyと補助Artifactが必要です。
- Signatureは要求、応答形状を記述しますがテストを置き換えません。
- Unity Catalog VersionはGovernance、Lineageを支援しますが品質承認ではありません。
- Release前に保存ArtifactとEndpoint要求経路をテストします。
