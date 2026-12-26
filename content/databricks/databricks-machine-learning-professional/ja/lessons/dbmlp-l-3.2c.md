---
id: dbmlp-l-3.2c
exam: databricks-machine-learning-professional
exam_version: Exam published September 30, 2025; guide updated September 30, 2025
objective_ids:
- dbmlp-3.2
lang: ja
title: Model Serving要求、応答インターフェースを検証する
summary: 登録モデル向けの対応要求経路を選び、Interface障害とモデル障害を分けて検査します。
origin: ai-draft
sources:
- url: https://docs.databricks.com/aws/en/machine-learning/model-serving/model-serving-quickstart
  title: Model Serving quickstart
  checked: '2026-12-19'
  expect:
  - endpoint
  - REST API
- url: https://docs.databricks.com/aws/en/machine-learning/model-serving/score-foundation-models
  title: Query a model serving endpoint
  checked: '2026-12-19'
  expect:
  - input data
  - serving endpoint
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
製品グループが独自Ranking Modelを登録しServing Endpointへデプロイしました。Data Science Notebookはpandas DataFrameを送信しますが、アプリケーションはNested Objectを含むJSON Payloadを送ります。最初の要求はScoreを返しますが、本番要求はValidationで失敗します。所有者はモデルを変更する前に、原因がModel Logic、Request Encoding、権限、Endpoint利用可能性のどれかを判別する必要があります。
:::

## 知っておくべきこと

### 要求形状はデプロイモデルの一部

デプロイモデルには呼び出し側と予測コード間のInterfaceがあります。呼び出し側はEndpoint対応形式で要求を送り、宣言済みSchemaに一致させます。列名、値型、Null処理、行構造が重要です。有効なJSONでもModel Signatureに合わないと失敗します。

Databricks Model ServingにはREST Interface、Client統合などEndpoint Queryの対応方法があります。呼び出しアプリケーションとIdentity Modelで方式を選びます。Server ApplicationはService Principalなど対応CredentialでEndpointを呼び出せます。Personal Access TokenをソースコードやClient側アプリケーションに埋め込まないでください。組織承認済みSecret、Identity運用に従います。

表形式モデルではServing構成がSplit-oriented Data、Records、その他文書化形式のどれを期待するかを理解します。Encodingはモデルが期待する列、型を保持する必要があります。TextまたはCustom PyFuncでは独自Prediction CodeとSignatureで入力Objectの解釈方法が決まります。Notebook Cellだけから要求Schemaを推測しません。Model Signature、Serving文書、Endpoint Errorを合わせて調べます。

### Transport、Authorization、Prediction障害を分ける

HTTP Failureはモデル実行前に起こる場合があります。Network Timeout、Endpoint未準備、権限不足、不正CredentialはModel Exceptionとは異なります。Status Code、Response Body、利用可能ならRequest ID、時刻を記録します。Support TicketにAccess Tokenや機微Payload列を記録しないでください。

要求がモデルへ届いた後、Validation Errorから欠落列や想定外列が分かることがあります。Prediction Errorが依存Package、Artifact Load失敗、Code Exceptionによる場合もあります。失敗要求を正常Fixtureと比較します。Fixtureも失敗するならPackageまたはServing Environmentを調べます。Fixtureは成功し実要求だけ失敗するならSerializationとCaller Payload構築を検査します。

Response契約もRequest契約と同じくらい重要です。予測数、出力Field名、型、行順の前提を確認します。Client側で予測を誤った入力Recordに黙って関連付けてはいけません。Stable Request IDを含めるか、Interfaceが保証する場合は行順を維持します。Client統合テストでResponse Parseを検証します。

### 本番呼び出しを観測可能にし範囲を制限する

呼び出し側はEndpointの文書化された動作とアプリケーションRetry Policyに従い一時Failureを処理します。無条件Retryで下流操作が重複したりLoadが増えたりします。副作用のないScore要求なら制限付きRetryが適する場合があります。Payment判断やWorkflow操作ではApplication層で冪等性を保証します。

Timeoutは製品の使い勝手とService Latencyに合わせます。通常起動または実行時間より短いClient TimeoutだとEndpointが最終的に応答しても再失敗します。逆に無期限待機はApplication Resourceを占有します。現実的Payload量、同時実行、Endpoint Scaling条件でp50とTail Latencyを測定します。

| 障害層 | 典型的証拠 | 最初の確認 |
|---|---|---|
| Caller Encoding | Schema、Payload Validation Error | JSON列、型をSignatureと比較 |
| Identity、権限 | Authorization Response | Caller Identity、Endpoint権限 |
| Endpoint状態、Network | Timeout、Unavailable Response | Endpoint状態、Route、Network経路 |
| Model Loading | 起動、Dependency Error | 保存Artifact Load、Dependency Environment |
| Prediction Logic | Model Exception、不正出力 | 最小有効Fixtureで再現 |

## 実務での動作

Release所有者は統合テスト用に機微情報を除いたRequest Exampleを保存します。テストは登録Model Signatureを読み、文書化列でRequestを作ります。アプリケーションと同じIdentity経路で非本番Endpointへ送り、ResponseをParseし、各入力行の期待出力を検証します。欠落列ケースも含め、Errorが分かりやすいことを確認します。

```python
import requests

response = requests.post(
    endpoint_url,
    headers={"Authorization": f"Bearer {token}"},
    json={"dataframe_records": [
        {"income": 72000.0, "region": "north"},
        {"income": 51000.0, "region": "west"},
    ]},
    timeout=30,
)
response.raise_for_status()
payload = response.json()
assert len(payload["predictions"]) == 2
```

正確なRequest Envelopeはデプロイモデルの対応Interfaceによります。これは例示であり、現行Endpoint文書とModel Signatureに一致させます。本番コードは承認済みRuntime IdentityまたはSecret StoreからCredentialを取得します。Tokenを表示またはNotebook保存しません。

テスト失敗時、エンジニアはRequestがEndpointに到達したか記録します。PayloadとSignatureを比較し、テストDeploymentへ加工済みRequestを再送します。Serving LogとEndpoint MetricからLatency、Errorを調べます。Fixtureへ有効Responseを返せるならClient Serializerを直します。Fixture、Client両方が失敗するならPackage、Model Code、Dependency Loadを調べます。

デプロイゲートはEndpoint構成変更後にSmoke Testを実行します。有効要求、無効要求、出力Parse、呼び出しIdentityを確認します。Endpoint健全性とモデル出力正確性を別々に評価します。Rollbackでアプリケーション契約と互換性を戻せるよう、Release所有者はModel VersionとInterface Versionを記録します。

:::predict クライアントが 2 レコードを送ります。応答には有効な数値が 2 つありますが、クライアントが誤ったアカウントにスコアを割り当てます。不具合を検出するテストは何ですか？
期待スコアを区別できる 2 つのフィクスチャを選びます。個別と組み合わせの両方で、さらに 2 通りの順序で実行します。合意済み応答契約に従って各結果と入力の対応を確認します。件数と型だけの検査では、どちらの順序でも通ります。
:::

```oca-lab
{
  "id": "dbmlp-3.2c-review",
  "type": "branch",
  "title": "バッチ応答処理をテストする",
  "start": "first",
  "nodes": {
    "first": {
      "prompt": "A の単独要求は 0.12、B は 0.91 を返します。インターフェースは入力順の結果を約束します。B、A の順で要求したら何が返るべきですか？",
      "choices": [
        {
          "label": "0.91 の後に 0.12 が続くことを確認する。",
          "verdict": "best",
          "outcome": "アサーションで両方の位置を検査できます。",
          "explain": "この契約では先頭のスコアが先頭の送信レコードに対応します。",
          "next": "second"
        },
        {
          "label": "比較前に 2 つのスコアを並べ替える。",
          "verdict": "avoid",
          "outcome": "入れ替わった応答でも通過します。",
          "explain": "並べ替えるとクライアントが依存する対応関係が失われます。"
        }
      ]
    },
    "second": {
      "prompt": "生の応答は正しいのに、アプリケーションは A に 0.91 を表示します。次のテストはどこで実行すべきですか？",
      "choices": [
        {
          "label": "2 件の例を使ってモデルを再学習する。",
          "verdict": "avoid",
          "outcome": "割り当ての不具合は未テストのままです。",
          "explain": "アプリケーションが処理する前の予測はどちらも個別参照値に一致しています。"
        },
        {
          "label": "取得した応答をクライアントのマッピングコードに再生する。",
          "verdict": "best",
          "outcome": "割り当て段階だけに絞って検査できます。",
          "explain": "既知の応答ならモデルを変えずにマッピングを再現できます。"
        }
      ]
    }
  }
}
```

:::warning よくある落とし穴
- **すべての要求失敗をモデル欠陥と扱う。** Transport、Authorization、Validation、Predictionのどこか特定します。
- **Notebook入力とEndpoint JSONが同じだと思う。** Clientの実Wire Formatをテストします。
- **Output Shapeを無視する。** 予測数、名前、型、行対応を検証します。
- **CredentialをClient CodeまたはLogへ含める。** 承認済みRuntime IdentityでTokenを保護します。
- **制限せずすべてRetryする。** Bounded RetryとApplication冪等性を使います。
- **Endpoint健全性だけをテストする。** Ready Endpointでも要求不正や誤出力は起こります。
:::

:::exam-lens 試験での着眼点
- Model Signatureを入出力構造の契約として認識します。
- Serving、Authorization、Serialization、Model Execution障害を区別します。
- 呼び出し側とIdentityに合う対応API、Interfaceを選択します。
- Rollout前に本番相当RequestとResponse Parseをテストします。
- CredentialとRequest Dataを保護しながらLatency、Errorを監視します。
:::

## まとめ

- Request EncodingとModel Signatureを一致させます。
- Prediction Code実行前にServing Errorが起きる場合があります。
- 実Client Interfaceで有効、無効Payloadをテストします。
- HTTP成功だけでなくResponse Schema、行対応を確認します。
- CredentialをNotebook、ソース管理、Logへ残しません。
