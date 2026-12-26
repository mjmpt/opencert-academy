---
id: aip-l-2.4
exam: aip-c01
exam_version: exam guide AIP-C01 (no version number or date shown on the guide pages read)
objective_ids:
- aip-2.4
lang: ja
title: 基盤モデル API の呼び出し：InvokeModel、Converse、ストリーミング、トークンのカウント
summary: InvokeModel と Converse の使い分け、レスポンスのストリーミング、推論パラメータの調整、構造化出力の強制、Amazon Bedrock でのトークンのカウントについて解説します。
origin: ai-draft
sources:
- url: https://docs.aws.amazon.com/bedrock/latest/userguide/inference-api.html
  title: Inference using Invoke API
  checked: 2026-12-06
  expect:
  - bedrock-runtime endpoint only
  - InvokeModel or InvokeModelWithResponseStream
- url: https://docs.aws.amazon.com/bedrock/latest/userguide/conversation-inference.html
  title: Inference using Converse API
  checked: 2026-12-06
  expect:
  - Using the Converse API
  - JSON Pointer paths
- url: https://docs.aws.amazon.com/bedrock/latest/userguide/inference-parameters.html
  title: Influence response generation with inference parameters
  checked: 2026-12-06
  expect:
  - Randomness and diversity
  - cumulative probability distribution
- url: https://docs.aws.amazon.com/bedrock/latest/userguide/structured-output.html
  title: Get validated JSON results from models
  checked: 2026-12-06
  expect:
  - JSON Schema output format
  - 12 optional properties
- url: https://docs.aws.amazon.com/bedrock/latest/userguide/count-tokens.html
  title: Monitor your token usage by counting tokens before running inference
  checked: 2026-12-06
  expect:
  - bedrock-mantle endpoint
  - CountTokens API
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
あなたのプラットフォームチームは、Amazon Bedrock 上で注文のトリアージを行うサービスを構築しています。初期のプロトタイプでは、プロバイダーごとに異なるペイロードで `InvokeModel` を直接呼び出し、`temperature` の設定をハードコードし、自由形式のモデルの応答から JSON のフィールドを取り出すために正規表現を使っていました。ステージングでは 2 つの問題が表面化しました。1 つ目は、2 つ目のモデルファミリーに切り替えたところ、リクエストのシリアライザーとレスポンスのパーサーが動かなくなったことです。2 つ目は、不正な JSON のせいで高コストな再試行が発生し、チームの毎分トークン数のクォータを圧迫したことです。プロダクトの関係者は、Web コンソールでのトークンのライブストリーミングも求めており、課金の前に大きすぎるチケットが素早く失敗するよう、事前のトークンチェックも求めています。あなたは、マルチモデル呼び出しを標準化し、差分を綺麗にストリーミングし、スキーマに適合した JSON を強制し、入力トークン数を事前に数えるために、Bedrock Runtime API を使って推論レイヤーを再設計する必要があります。
:::

## 押さえておくべきこと

### InvokeModel と Converse の比較

Invoke API と Converse API はどちらも、`bedrock-runtime` エンドポイントでのみ動作します。Invoke API は、同期の単一プロンプト呼び出し用の `InvokeModel`、ストリーミング応答用の `InvokeModelWithResponseStream`、非同期の動画生成用の `StartAsyncInvoke` を提供します。`InvokeModel` では、`modelId`（ベースモデル ID、推論プロファイル ID や ARN、Prompt management ARN、Provisioned Throughput ARN、またはカスタムモデルの Provisioned Throughput ID）と、対象モデル固有の JSON 構造でフォーマットされた `body` 文字列を渡します。プロバイダーごとにプロンプト、画像、パラメータのキーが異なるため、モデルを切り替えるには、シリアライザーとレスポンスのパーサーを書き直す必要があります。なお、`InvokeModel` の `modelId` に Prompt management ARN を指定した場合、渡した `body` のフィールドはすべて無視されます。

Converse API（`Converse` と `ConverseStream`）は、メッセージをサポートするすべての Amazon Bedrock モデルに対して、一貫したインターフェースを提供します。そのため、アプリケーションコードを一度書けば、ペイロードのスキーマを変えずにモデルを切り替えられます。`Converse` の呼び出しには `bedrock:InvokeModel` の IAM 権限が必要で、`ConverseStream` の呼び出しには `bedrock:InvokeModelWithResponseStream` が必要です。Converse のリクエストは、`modelId`、`messages`、任意の `system` 指示（`SystemContentBlock`）、`inferenceConfig`、`additionalModelRequestFields`、`guardrailConfig`、`toolConfig`、`additionalModelResponseFieldPaths`、`requestMetadata`（呼び出しログに記録されるキーと値のタグ）、`serviceTier`（`reserved`、`priority`、`default`、`flex`）を受け取ります。`messages` の各項目は `role`（`user` または `assistant`）と、`ContentBlock` オブジェクトの `content` 配列を持ちます。その要素は、`text`、`image`、`document`、`video`、`cachePoint`、`guardContent`、`reasoningContent`、`toolUse`、`toolResult` をサポートします。

マルチモーダルの `Converse` リクエストでは、AWS SDK が生の `bytes` の base64 エンコードを自動的に処理します。一方、Amazon Nova モデルは `s3Location` の URI も受け付けます（`s3:GetObject` の権限が必要で、クロスアカウントのバケットでは `bucketOwner` も必要です）。`document` ブロックを送信する場合は、Bedrock が `name` や S3 URI の拡張子からフォーマットを推測することは決してないため、`format` を明示的に指定しなければなりません。また、付随する `text` ブロックも含める必要があります。ファイル名を経由するプロンプトインジェクションを防ぐには、ドキュメントの `name` を中立的なものにしてください。また、`Converse` は応答を `output`、`stopReason`、`usage`、`metrics` に正規化することにも注意してください。Anthropic Claude の `stop_sequence` のような、プロバイダー固有のネイティブフィールドが引き続き必要な場合は、`additionalModelResponseFieldPaths` に JSON Pointer のパス（RFC 6901）を渡します。すると Bedrock はそれらを `additionalModelResponseFields` で返します。

### ConverseStream と InvokeModelWithResponseStream によるストリーミング

対話型のチャットやコパイロットのインターフェースは、補完が完全に終わるまでブロックするのではなく、トークンをストリーミングすべきです。Python SDK（Boto3）では、`invoke_model_with_response_stream` は、内部スキーマがプロバイダーごとに異なる生の JSON チャンクを返します。一方、`converse_stream` は、型付けされたイベントの統一された並びを発行します。AWS CLI はストリーミングのオペレーションをサポートしていないことにも注意してください。

`ConverseStream` では、`stream` フィールドが予測可能な順序でイベントを発行します。

1. `messageStart` が、アシスタントの `role` とともに、最初に一度だけ到着します。
2. 各コンテンツブロックについて、`contentBlockIndex` でグループ化されて、ストリームは `contentBlockStart`（ツール利用に使われる）、増分の `text`、`reasoningContent`、または部分的な `toolUse` の JSON を運ぶ 1 つ以上の `contentBlockDelta` イベント、そして終了の `contentBlockStop` を発行します。
3. `messageStop` が、`stopReason`（たとえば `end_turn` や `max_tokens`）とともに一度だけ到着します。
4. `metadata` が最後に到着します。最終的な `usage`（`inputTokens`、`outputTokens`、`totalTokens`、およびプロンプトキャッシュが有効な場合のキャッシュの読み取りと書き込みの数）と、`metrics`（`latencyMs`）を含みます。

`reasoningContent` をストリーミングする場合は、返された `signature` を保持し、マルチターンの会話では、変更していない過去のメッセージすべてとともに送り返すことを忘れないでください。以前のメッセージを変更すると、後続の `Converse` の呼び出しがエラーになるためです。

### 推論パラメータとモデル固有のフィールド

推論パラメータは、次のトークンの確率分布を形作り、出力の長さを制限します。`Converse` では、一般的なパラメータは `inferenceConfig` に含まれます。`temperature`、`topP`、`maxTokens`、`stopSequences` です。`temperature` を下げると確率質量関数が急になり、モデルは確率の高い、より決定論的なトークンを選びやすくなります。`temperature` を上げると分布が平坦になり、多様性が増します。`topP` は、累積確率分布が P パーセント（たとえば `0.8` の場合は上位 80%）に達するまでの、上位候補の最小の集合にサンプリングを制限します。そのため、候補プールのサイズは各ステップで変化します。

モデルによっては、`inferenceConfig` に含まれない追加のパラメータを公開しています。たとえば、確率分布に関係なく候補プールを上位 K 個のトークンに固定する `top_k`、長さや繰り返しに対するペナルティ、最小のトークン数などです。このようなモデル固有の設定は、`Converse` では `additionalModelRequestFields` を通じて渡します（たとえば `{"top_k": 200}`）。`InvokeModel` を使う場合は、ネイティブの `body` の中に含めます。`Converse` または `ConverseStream` で Prompt management ARN を参照する場合、それらの設定は保存されたプロンプトのバージョンに属するため、呼び出しで `inferenceConfig`、`additionalModelRequestFields`、`system`、`toolConfig` を渡すことはできません。代わりに、プレースホルダーを埋めるために `promptVariables` を渡します。

### 検証済みの JSON を得るための構造化出力

構造化出力は、モデルの応答が JSON Schema Draft 2020-12 のサブセット、または厳密なツール定義に適合することを保証します。これにより、脆い正規表現による後処理と再試行のループが不要になります。JSON Schema の出力形式を有効にするには、`Converse` と `ConverseStream` では `outputConfig.textFormat` を、Anthropic Claude の `InvokeModel` では `output_config.format` を（非推奨の `output_format` フィールドに置き換わります）、オープンウェイトモデルの `InvokeModel` では `response_format` を使います。関数呼び出しでは、各ツールの定義に `strict: true` を追加して、ツール名と入力の引数がスキーマに従うようにします。構造化出力は、クロスリージョン推論とバッチ推論でも直接動作し、`bedrock-mantle` エンドポイント上の Anthropic Claude でも動作します。

本番の実装では、構造化出力に関する 4 つの文書化された制約を守らなければなりません。

- **厳密なオブジェクトの閉鎖。** スキーマ内のすべてのオブジェクトは、`"additionalProperties": false` を設定しなければなりません。省略したり、他の値を設定したりすると、即座に HTTP 400 の `ValidationException` が発生します。
- **サポートされるサブセットと正規表現のルール。** 基本型（`object`、`array`、`string`、`integer`、`number`、`boolean`、`null`）、`enum`、`const`、`anyOf`、`allOf`（制限付き）、内部の `$ref` と `$defs`、文字列のフォーマット（`date-time`、`email`、`uuid` など）、`minItems`（0 または 1）、`pattern`（先読みや後方参照を含まないもの）がサポートされます。再帰的なスキーマ、外部の `$ref`、`minimum` と `maximum`、`minLength` と `maxLength`、強制される `default` 値はサポートされません。
- **複雑さの制限とコンパイルの遅延。** スキーマでは、任意のプロパティ（`required` に列挙されていないプロパティで、ネストされたすべてのオブジェクトを通じて数えます）は最大 12 個、ユニオン型のプロパティ（`["string", "null"]` のような `type` の配列や `anyOf`）は最大 16 個までです。12 を超える nullable フィールドをモデル化するには、それらを nullable な型の配列とともに `required` に入れます（最大 16 個）。新しいスキーマを使う最初のリクエストでは、制約付きデコードの文法をコンパイルします。これには最大約 90 秒かかることがあり、その後 24 時間キャッシュされます（AWS マネージドキーで暗号化されます）。初回のコンパイルでタイムアウトしないように、SDK クライアントの読み取りタイムアウトを最低 120 秒に設定してください。
- **トークンの予算と機能の競合。** ペイロード全体に十分な `maxTokens`（または `max_tokens`）を設定します。生成が `max_tokens` で止まった場合、JSON は途中で切れてしまいます。Anthropic のモデルでは、構造化出力と citations を組み合わせないでください。その場合は 400 エラーが返されます。

### 推論の前のトークンカウント

`bedrock-runtime` の `CountTokens` は、リクエストを送信する前に、`InvokeModel` または `Converse` のリクエストが消費する入力トークンの正確な数を、料金をかけずに計算します。トークン化の方法はモデルファミリーごとに異なるため、対象の `modelId` と、`invokeModel.body`（JSON 文字列）または `converse`（`messages` と任意の `system` ブロックを含む JSON オブジェクト）の形式で書かれた `input` ペイロードを必ず渡してください。呼び出し元には、`bedrock:CountTokens` と `bedrock:InvokeModel` の両方の IAM 権限が必要です。`CountTokens` は、リクエストのコストを見積もる、コンテキストやクォータの上限に近いプロンプトを削る、TPM の容量を計画する、といった用途に使います。

`bedrock-runtime` で、クロスリージョン推論（CRIS）のみを通じて提供される Anthropic Claude モデルには、重要なエッジケースがあります。これらのモデルは `CountTokens` 用の `bedrock-runtime` にリージョン固有のエンドポイントがないため、AWS SDK の `count_tokens` の呼び出しは検証エラーを返します。代わりに、`https://bedrock-mantle.<region>.api.aws/anthropic/v1/messages/count_tokens` に対して、SigV4 で署名した HTTP POST、または API キーのリクエスト（`x-api-key` ヘッダー）を送信してください。これには、Amazon Bedrock プロジェクトのリソース（`arn:aws:bedrock-mantle:<region>:<account-id>:project/<project-name>`）にスコープされた `bedrock-mantle:CountTokens` の IAM アクションが必要です。

## 実際の仕組み

注文のトリアージサービスを標準化するため、初回の文法コンパイルに耐えられるように、読み取りタイムアウトを 120 秒に設定した `bedrock-runtime` の Boto3 クライアントを構成します。モデルを呼び出す前に、`Converse` のメッセージとシステムプロンプトを `count_tokens` に渡し、チケットがトークンの予算に収まることを確認します。そのうえで、決定論的な抽出のために `inferenceConfig` を設定し、`additionalProperties: false` を強制する `outputConfig` を指定して `converse` を呼び出します。

```python
import json
import boto3
from botocore.config import Config
from botocore.exceptions import ClientError

MODEL_ID = "MODEL_ID"

client_config = Config(read_timeout=120)
bedrock_runtime = boto3.client(
    "bedrock-runtime",
    region_name="us-east-1",
    config=client_config,
)

schema = {
    "type": "object",
    "properties": {
        "order_id": {"type": "string"},
        "priority": {"type": "string", "enum": ["low", "normal", "urgent"]},
        "summary": {"type": "string"},
    },
    "required": ["order_id", "priority", "summary"],
    "additionalProperties": False,
}

system_prompts = [
    {"text": "Extract structured triage fields from customer order tickets."}
]
messages = [
    {
        "role": "user",
        "content": [{"text": "Order ORD-4821 arrived damaged. Need replacement today."}],
    }
]

token_count = bedrock_runtime.count_tokens(
    modelId=MODEL_ID,
    input={"converse": {"messages": messages, "system": system_prompts}},
)
print(f"Estimated input tokens: {token_count['inputTokens']}")

try:
    response = bedrock_runtime.converse(
        modelId=MODEL_ID,
        system=system_prompts,
        messages=messages,
        inferenceConfig={"temperature": 0.0, "maxTokens": 512},
        outputConfig={
            "textFormat": {
                "type": "json_schema",
                "structure": {
                    "jsonSchema": {
                        "name": "order_triage",
                        "description": "Order triage extraction payload",
                        "schema": json.dumps(schema),
                    }
                },
            }
        },
    )
    print(response["output"]["message"]["content"][0]["text"])
    print("Stop reason:", response["stopReason"])
except ClientError as err:
    print("Bedrock error:", err.response["Error"]["Message"])
```

後でチームが `MODEL_ID` を別のサポートされたモデルに切り替えても、リクエストやレスポンスのパースのコードを変更する必要はありません。対話型の UI の応答には、`converse` を `converse_stream` に置き換え、`contentBlockDelta` のテキストのチャンクが届くたびに描画します。

### 適切な Bedrock の推論 API の選び方

| オペレーション | エンドポイント | ペイロードの形式 | 最適な用途 |
|---|---|---|---|
| `InvokeModel` | `bedrock-runtime` | モデルネイティブの JSON の `body` | エンベディング、画像生成、またはモデル固有の機能 |
| `InvokeModelWithResponseStream` | `bedrock-runtime` | モデルネイティブの JSON の `body` | プロバイダーネイティブのチャンク構造でのストリーミング |
| `Converse` | `bedrock-runtime` | 統一された `messages` と `system` | 移植性のある複数ターンのテキスト、マルチモーダル、ツール利用、JSON スキーマ |
| `ConverseStream` | `bedrock-runtime` | 統一された `messages` と `system` | 複数のモデルプロバイダーにまたがるリアルタイムのストリーミング UI |
| `StartAsyncInvoke` | `bedrock-runtime` | モデルネイティブの非同期ペイロード | 後で取得する非同期の動画生成 |
| `CountTokens` | `bedrock-runtime` または `bedrock-mantle` | `invokeModel.body` または `converse` | 無料の事前の入力トークンのカウントとプロンプトのサイズ見積もり |

:::predict ステージングの変更中に、チームが対応モデルファミリーを別のものに切り替えたところ、応答パーサーが失敗しました。同じサービスでは、コンソールにテキストを逐次表示し、トリアージ用の機械可読フィールドも必要です。どの API と出力方式が要件に対応しますか？
対応モデル間で共通のメッセージインターフェースを使うには Converse を使用し、コンソールでイベントを逐次表示するには ConverseStream を使用します。オブジェクトを additionalProperties を false にして閉じるスキーマを指定し、構造化 JSON を要求します。また、ペイロード全体が入るよう maxTokens に十分な値を設定します。推論前に予算を確認する必要がある場合は、入力トークン数を数えます。
:::

:::warning よくある落とし穴
- **構造化出力で `additionalProperties: false` を省略すること。** `outputConfig.textFormat` または `output_config.format` にあるすべての JSON オブジェクトは、`additionalProperties` を明示的に `false` に設定しなければなりません。さもないと、Bedrock はリクエストを 400 の `ValidationException` で拒否します。
- **新しいスキーマに対して、SDK の既定の読み取りタイムアウトを使うこと。** 初回の文法コンパイルには、24 時間キャッシュされる前に最大で約 90 秒かかることがあるため、短い HTTP の読み取りタイムアウトでは最初のリクエストが失敗します。
- **スキーマで制約された呼び出しで `maxTokens` を低すぎるように設定すること。** 生成がまず `maxTokens` に到達すると、応答は `max_tokens` で停止し、構造化出力を有効にしていても、切り詰められた解析不能な JSON が返されます。
- **Prompt management ARN を指定して `inferenceConfig` を渡すこと。** `Converse` または `ConverseStream` の `modelId` が保存されたプロンプトを指している場合、`inferenceConfig`、`system`、`toolConfig`、`additionalModelRequestFields` は許可されません。
- **CRIS のみの Claude モデルに対して、`bedrock-runtime` の `CountTokens` を呼び出すこと。** `bedrock-runtime` でクロスリージョン推論のみを通じて提供されるモデルは、`count_tokens` の検証で失敗します。代わりに `bedrock-mantle` のトークンカウントのエンドポイントを使ってください。
- **推論モデルを使うときに、会話の履歴を変更すること。** 以前のメッセージを変更すると、`reasoningText.signature` のハッシュが無効になり、後続の `Converse` のリクエストが失敗します。
:::

:::exam-lens 試験のポイント
- マルチモデルの移植性、統一された `usage` と `metrics`、`additionalModelResponseFieldPaths` の JSON Pointer のために、`InvokeModel` よりも `Converse` と `ConverseStream` を選ぶべき場合を理解する。
- `ConverseStream` のイベントの並び（`messageStart`、`contentBlockStart`、`contentBlockDelta`、`contentBlockStop`、`messageStop`、`metadata`）と、AWS CLI がストリーミングをサポートしていないことを理解する。
- `temperature`、`topP`、`topK`（`additionalModelRequestFields` 経由）、`maxTokens`、`stopSequences` が、次のトークンのサンプリングと出力の長さをどのように変えるかを理解する。
- 構造化出力のパラメータ（`outputConfig.textFormat`、`output_config.format`、`response_format`、`strict: true`）、スキーマの制限（任意のプロパティ 12 個、ユニオン型 16 個、`additionalProperties: false`）、90 秒の初回コンパイルの時間を理解する。
- `CountTokens` が無料であること、`bedrock:CountTokens` と `bedrock:InvokeModel` の両方の権限が必要であること、CRIS のみの Claude モデルでは `bedrock-mantle` にフォールバックすることを理解する。
:::

## まとめ

- `InvokeModel` はモデル固有のペイロードを使うのに対し、`Converse` と `ConverseStream` は、プロバイダーをまたいでメッセージ、システムプロンプト、推論パラメータ、ツール、ガードレールを標準化します。
- `ConverseStream` は、`messageStop` で終わる順序付きのイベントを発行し、最後の `metadata` でトークンの使用量と `latencyMs` を伝えます。
- モデル間で共通のパラメータ（`temperature`、`topP`、`maxTokens`、`stopSequences`）には `inferenceConfig` を使い、`top_k` のようなプロバイダー固有の制御には `additionalModelRequestFields` を使います。
- 構造化出力は、スキーマが任意のプロパティ 12 個、ユニオン型のフィールド 16 個、`additionalProperties: false` の範囲内にある限り、JSON Schema Draft 2020-12 への適合と厳密なツール引数を保証します。
- `CountTokens` は、`bedrock-runtime` で推論のコストなしに正確な入力トークン数を見積もります。CRIS のみの Anthropic Claude モデルの場合は、`bedrock-mantle` で見積もります。
