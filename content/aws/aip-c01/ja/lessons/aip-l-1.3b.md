---
id: aip-l-1.3b
exam: aip-c01
exam_version: exam guide AIP-C01 (no version number or date shown on the guide pages read)
objective_ids:
- aip-1.3
lang: ja
title: マルチモーダル入力の処理と Bedrock モデル向けのリクエストの整形
summary: Bedrock Data Automation、Amazon Transcribe、Amazon Comprehend で構造化されたシグナルを抽出し、Converse、InvokeModel、推論パラメータ、構造化出力で推論呼び出しを整形します。
origin: ai-draft
sources:
- url: https://docs.aws.amazon.com/bedrock/latest/userguide/bda.html
  title: Transform unstructured data into meaningful insights using Amazon Bedrock Data Automation
  checked: 2026-12-06
  expect:
  - Bedrock Data Automation
  - visual grounding
- url: https://docs.aws.amazon.com/bedrock/latest/userguide/bda-how-it-works.html
  title: How Bedrock Data Automation works
  checked: 2026-12-06
  expect:
  - InvokeDataAutomationAsync
  - Custom output
- url: https://docs.aws.amazon.com/transcribe/latest/dg/what-is.html
  title: What is Amazon Transcribe?
  checked: 2026-12-06
  expect:
  - automatic speech recognition
  - PII content redaction
- url: https://docs.aws.amazon.com/comprehend/latest/dg/how-entities.html
  title: Entities
  checked: 2026-12-06
  expect:
  - DetectEntities
  - StartEntitiesDetectionJob
- url: https://docs.aws.amazon.com/bedrock/latest/userguide/conversation-inference.html
  title: Inference using Converse API
  checked: 2026-12-06
  expect:
  - ConverseStream
  - additionalModelRequestFields
- url: https://docs.aws.amazon.com/bedrock/latest/userguide/inference-api.html
  title: Inference using Invoke API
  checked: 2026-12-06
  expect:
  - InvokeModelWithResponseStream
  - StartAsyncInvoke
- url: https://docs.aws.amazon.com/bedrock/latest/userguide/inference-parameters.html
  title: Influence response generation with inference parameters
  checked: 2026-12-06
  expect:
  - probability distribution
  - Stop sequences
- url: https://docs.aws.amazon.com/bedrock/latest/userguide/structured-output.html
  title: Get validated JSON results from models
  checked: 2026-12-06
  expect:
  - outputConfig.textFormat
  - additionalProperties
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
ある保険金請求プラットフォームは、スキャンされた PDF の請求書類、損害の写真、録音された顧客の電話、鑑定人が書いた自由記述のメモを取り込みます。以前は、エンジニアリングチームが個別の OCR スクリプト、カスタムの正規表現パーサー、モデル固有の JSON ラッパーを連結しており、基盤モデルを切り替えるたびに頻繁に解析例外が発生していました。新しいアーキテクチャレビューでは、推論の前にマネージドなマルチモーダル抽出を行うこと、モデルプロバイダーをまたいで動作する単一の会話 API、調整された生成の制御、そして下流の請求データベース向けの厳格な JSON スキーマの保証が義務付けられています。
:::

## 押さえておくべきこと

### Bedrock Data Automation、Transcribe、Comprehend によるマルチモーダル抽出

非構造化のエンタープライズ入力は、FM へのリクエストを組み立てる前に前処理が必要になることがよくあります。3 つの AWS サービスが、このパイプラインの異なる部分を担います。

- **Amazon Bedrock Data Automation（BDA）。** BDA は、1 つの API 駆動のインターフェイスを通じて、非構造化のドキュメント、画像、動画、音声を構造化データに変換します。個別の抽出モデルをオーケストレーションする必要はありません。信頼性を高めるため、組み込みのビジュアルグラウンディングと信頼度スコアを提供します。BDA は **標準出力**（デフォルトの要約、音声の文字起こし、プロジェクトで調整された動画のシーン要約）と **カスタム出力**（ドキュメント、音声、画像のみ。事前定義のカタログ・ブループリント、または抽出する正確なフィールドを定義したカスタムブループリントを使用）をサポートします。構成は BDA の**プロジェクト**にまとめ、`InvokeDataAutomationAsync` API 呼び出しでそのプロジェクトを参照します。
- **Amazon Transcribe。** ワークロードが自動音声認識を中心とする場合、Amazon Transcribe は、音声をリアルタイム（ストリーミング）またはAmazon S3 から（バッチ）テキストに変換します。カスタム言語モデル、マルチチャネルの音声、話者の分離、PII のコンテンツの編集をサポートします（編集とカスタムモデルには追加料金がかかります）。課金は 1 秒単位で、最低時間はありません。また、すべての稼働リージョンで追加料金なしの自動 PHI 識別を伴う HIPAA の対象となりますが、バッチとストリーミングの提供状況はリージョンによって異なります。
- **Amazon Comprehend のエンティティ。** プロンプトの前にテキストや文字起こしを構造化メタデータで強化するために、Amazon Comprehend は、`DetectEntities`、`BatchDetectEntities`、または非同期の `StartEntitiesDetectionJob` を使って、定義済みのエンティティ（`COMMERCIAL_ITEM`、`DATE`、`EVENT`、`LOCATION`、`ORGANIZATION`、`OTHER`、`PERSON`、`QUANTITY`、`TITLE`）を検出します。各エンティティには信頼度の `Score`、`Type`、`BeginOffset`、`EndOffset` が含まれるため、パイプラインは信頼度の低い一致を除外できます。定義済みエンティティの呼び出しでは、バッチ内のすべてのドキュメントが同じ主要言語である必要があります。

### Converse と InvokeModel によるリクエストの整形

単一ターンおよび会話型のすべてのランタイム推論は、`bedrock-runtime` エンドポイントで実行されます。`GetFoundationModel`（`inputModalities`、`outputModalities`、`responseStreamingSupported`）でモデルの入出力のモダリティとストリーミングのサポートを確認し、`modelId` にベースモデル ID、推論プロファイル ID または ARN、Prompt management の ARN、または Provisioned Throughput の ARN を渡します。

**Converse API**（`Converse` と `ConverseStream`。`bedrock:InvokeModel` と `bedrock:InvokeModelWithResponseStream` の IAM 権限が必要）は、メッセージをサポートするすべての Bedrock モデルで一貫したスキーマを提供します。そのため、ペイロードの構造を書き直さずにプロバイダーを切り替えられます。Converse のリクエストには次のものが含まれます。

- **`messages` と `system`。** `messages` には、`role`（`user` または `assistant`）を交互に持つ `Message` オブジェクトの配列と、`ContentBlock` 項目の配列が入ります。ContentBlock 項目は `text`、`image`、`document`、`video`、`cachePoint`、`guardContent`、`reasoningContent`、`toolUse`、`toolResult` です。`system` はタスクの指示やペルソナを設定します。Amazon Nova モデルは、画像、ドキュメント、動画のブロックで Amazon S3 の URI（クロスアカウントのバケット用に任意の `bucketOwner` を伴う `s3Location`）を受け付けますが、他のモデルは生の `bytes`（AWS SDK が自動で base64 エンコード）を必要とし、`s3Location` は検証エラーで拒否される点に注意してください。`document` ブロックでは、必ず付随する `text` ブロックを含め、`format` を指定してください（指定しないと Bedrock は `ValidationException` を返します）。また、`name` フィールドはプロンプトインジェクションに弱いため、中立的な `name` を選んでください。
- **共通のフィールドとモデル固有のフィールド。** 基本パラメータは `inferenceConfig`（`maxTokens`、`stopSequences`、`temperature`、`topP`）に置かれ、`top_k` などのプロバイダー固有のオプションは `additionalModelRequestFields` に入ります。`guardrailConfig`、`toolConfig`、`serviceTier`、呼び出しログのフィルタリング用の `requestMetadata`、JSON ポインターとしての `additionalModelResponseFieldPaths`、`promptVariables` も付与できます（`modelId` が Prompt management のプロンプトを参照する場合、`system`、`inferenceConfig`、`toolConfig`、`additionalModelRequestFields` はリクエストで指定できません）。

**Invoke API**（`InvokeModel`、`InvokeModelWithResponseStream`、および非同期の動画生成のための `StartAsyncInvoke`）では、モデルファミリーごとにネイティブの `body` を組み立てる必要があります。たとえば、Amazon Titan Text Premier では `inputText` と `textGenerationConfig`（`maxTokenCount`、`temperature`）、OpenAI の GPT モデルでは `messages` と `max_tokens`、Amazon Titan Image Generator では `taskType` と `imageGenerationConfig`、Amazon Titan Text Embeddings V2 では `inputText` と `embeddingTypes` です。移植可能なマルチターンやマルチモーダルのチャットアプリケーションには Converse を選び、画像生成、埋め込み、非同期の動画など、非会話型のモダリティを対象とする場合は InvokeModel を選びます。

### 推論パラメータによる生成の制御

推論パラメータは、次のトークンの確率分布を形作るか、出力の長さを制限します。

- **Temperature。** 確率分布を調整します。値を下げると分布が急になり、より決定的な回答になります。値を上げると分布が平らになり、確率の低いトークンが選ばれやすくなります。
- **Top K。** 確率の広がりに関係なく、候補プールを最も確率の高い `K` 個のトークンに固定します（`additionalModelRequestFields` またはネイティブの `body` を介して、一部のモデルでサポートされます）。
- **Top P。** 累積確率が `P`% に達する、上位トークンの最小のセットから動的に選択します（たとえば `0.8` は上位 80% をカバーします）。
- **長さの制御。** 応答の長さ（Converse では `maxTokens`、ネイティブのペイロードでは `max_tokens` または `maxTokenCount`）、トークンのペナルティ、そして**停止シーケンス**です。停止シーケンスは、一致する文字が現れた直後に生成を停止させます。

### 構造化出力による有効な JSON の強制

プロンプトベースの JSON 形式指定では、モデルが文章を追加したり必須のキーを省略したりすると、再試行のループが発生することがよくあります。Bedrock の**構造化出力**は、`Converse`、`ConverseStream`、`InvokeModel`、`InvokeModelWithResponseStream`、クロスリージョン推論、バッチ推論、および `bedrock-mantle` の Anthropic Messages API において、デコードを制約してスキーマへの準拠を保証します。これは、JSON Schema の出力（Converse では `outputConfig.textFormat`、`output_format` が非推奨になった後の InvokeModel 上の Anthropic Claude では `output_config.format`、オープンウェイトモデルでは `response_format`）、または厳格なツール利用（ツール定義内の `strict: true`）によって有効にします。

Bedrock はスキーマを JSON Schema Draft 2020-12 のサブセットに対して検証し、サポートされていない機能は HTTP 400 で即座に拒否します。主要なルールと制限は次のとおりです。

- **必須のオブジェクト制約。** スキーマ内のすべてのオブジェクトには `"additionalProperties": false` を設定する必要があります。設定しないと、Bedrock は 400 の `ValidationException` を返します。再帰的なスキーマ、外部の `$ref` リンク、数値の範囲（`minimum`、`maximum`）、文字列の長さの範囲（`minLength`、`maxLength`）、正規表現の先読みや後方参照は、サポートされていません。
- **複雑さの制限。** スキーマで許可されるオプションのプロパティは合計で**最大 12 個**（`required` から省略されたプロパティ）で、ユニオン型のプロパティ（`["string", "null"]` や `anyOf` など）は**最大 16 個**です。存在しない可能性のあるフィールドが 12 個を超える必要がある場合は、それらを `required` に指定し、最大 16 個を null 許容にしてください。
- **文法のコンパイルとトークンの予算。** 新しいスキーマを使う最初のリクエストでは、制約付き文法のコンパイルに最大約 90 秒かかるため、クライアントの読み取りタイムアウトは少なくとも 120 秒に設定してください。コンパイル済みの文法は、暗号化されて 24 時間キャッシュされます。構造化出力が有効であっても、トークンの上限に達すると JSON が途中で切れるため、`maxTokens` または `max_tokens` は、ペイロード全体に十分な大きさを必ず設定してください。また、構造化出力は Anthropic モデルの引用とは互換性がありません。

## 実際の仕組み

請求チームは、スキャンされた請求書類の束には BDA プロジェクトを、録音された通話には Amazon Transcribe と Comprehend を使用します。その後、`outputConfig.textFormat` を指定して Bedrock の Converse API を呼び出し、保証された JSON の請求レコードを作成します。

```json
{
  "system": [
    {
      "text": "Extract structured claim details from the adjuster note and attached PDF."
    }
  ],
  "messages": [
    {
      "role": "user",
      "content": [
        {
          "text": "Extract the claim summary and next action from this document."
        },
        {
          "document": {
            "format": "pdf",
            "name": "claim_packet_01",
            "source": {
              "s3Location": {
                "uri": "s3://amzn-s3-demo-bucket/claim.pdf",
                "bucketOwner": "111122223333"
              }
            }
          }
        }
      ]
    }
  ],
  "inferenceConfig": {
    "temperature": 0.2,
    "topP": 0.9,
    "maxTokens": 1500
  },
  "outputConfig": {
    "textFormat": {
      "type": "json_schema",
      "structure": {
        "jsonSchema": {
          "name": "claim_extraction",
          "description": "Extract validated claim fields",
          "schema": "{\"type\":\"object\",\"properties\":{\"claim_id\":{\"type\":\"string\"},\"summary\":{\"type\":\"string\"},\"next_steps\":{\"type\":\"string\"}},\"required\":[\"claim_id\",\"summary\",\"next_steps\"],\"additionalProperties\":false}"
        }
      }
    }
  }
}
```

`document` の `s3Location` は Amazon Nova モデルで動作することに注意してください。他のモデルを対象とする場合は、代わりに生の `bytes` を渡します。

### マルチモーダルと推論オプションの比較

| 機能 | 主な API またはフィールド | 最適なユースケース | 主な制約 |
|---|---|---|---|
| Bedrock Data Automation | プロジェクトを使った `InvokeDataAutomationAsync` | マルチモーダルのドキュメント、画像、動画、音声の抽出 | カスタムブループリントはドキュメント、音声、画像のみに適用 |
| Amazon Transcribe + Comprehend | ストリーミング/バッチの ASR + `DetectEntities` | 専用の音声の文字起こし、PII の編集、エンティティのオフセット | Comprehend のバッチ呼び出しは、バッチごとに 1 言語が必要 |
| Converse API | `Converse`、`ConverseStream` | FM をまたぐ移植可能なマルチターンおよびマルチモーダルのチャット | `additionalModelResponseFieldPaths` に記載されない限り、ネイティブのフィールドは削除される |
| Invoke API | `InvokeModel`、`StartAsyncInvoke` | 埋め込み、画像生成、非同期の動画、ネイティブのペイロード | リクエストの `body` スキーマはモデルプロバイダーごとに異なる |

:::predict 請求書の抽出結果は有効なJSONですが、合計欄の金額が元のページに表示された金額と一致しません。ワークフローで支払い済みにしてもよいですか？
いいえ。有効なJSONで分かるのは、回答の形式が正しいことだけです。支払い処理を保留し、元の情報源への参照を保持して、金額の不一致を確認に回してから財務状態を変更します。
:::

次の段階に必要な情報に応じて処理手順を選びます。録音された顧客との通話なら、Transcribeでテキストを生成し、後続の分析で調べられます。Comprehendはテキストからサポート対象の言語的特徴を識別できます。また、Bedrock Data Automationは、サポート対象のマルチモーダル文書から構造化情報を抽出できます。抽出結果と一緒に元データへの参照と変換状態を保管し、項目が不明確な場合にレビュアーが原本を確認できるようにします。抽出時の信頼度や整った回答形式だけでは、その値が業務上の判断に正しいとは保証できません。

推論時には、サポート対象モデル間で一貫した会話インターフェースが必要ならConverseを使い、プロバイダー固有のリクエスト形式が必要ならInvokeModelを使います。送信前に入力を検証し、保存または処理する前に構造化出力を検証します。スキーマ検査で必須項目の欠落や型の誤りは検出できますが、事実の正確さは確認できません。形式が不正な出力はレビュー可能な失敗として扱い、安全な再試行ポリシーを維持します。アプリケーションで業務上の検証を済ませるまで、後続処理による変更を実行しないでください。モデルパラメーターをタスクに合わせ、同じ代表入力セットを使って変更を比較します。

```oca-lab
{
  "id": "aip13b-branch-01",
  "type": "branch",
  "title": "運用上の判断を見直す",
  "start": "first",
  "nodes": {
    "first": {
      "prompt": "文書の抽出結果はスキーマ検証に合格しましたが、金額が元画像と異なります。アプリケーションはどうすべきですか？",
      "choices": [
        {
          "label": "後続処理を保留し、食い違いを原本のレビューに回します。",
          "verdict": "best",
          "outcome": "検証が済むまでは原本を正しい情報源として扱います。",
          "explain": "形式が正しくても、抽出された値が正しいとは限りません。",
          "next": "second"
        },
        {
          "label": "JSON検証に合格したので、その項目を受け入れる。",
          "verdict": "avoid",
          "outcome": "誤った値が業務上の処理を引き起こすおそれがあります。",
          "explain": "スキーマ検査で確認できるのは形式であり、事実の正確さではありません。"
        }
      ]
    },
    "second": {
      "prompt": "抽出結果を修正し、推論に使う準備ができました。複数モデルに共通する会話インターフェースを使うには、どのリクエスト経路が適していますか？",
      "choices": [
        {
          "label": "モデル呼び出しが成功したので、応答の検査を省く。",
          "verdict": "avoid",
          "outcome": "不正または不完全な内容を見落とすおそれがあります。",
          "explain": "呼び出しの成功は、業務データが有効であることを保証しません。"
        },
        {
          "label": "Converseを使い、構造化応答を保存前に検証します。",
          "verdict": "best",
          "outcome": "アプリケーションで一貫したリクエスト経路を使い、結果を検査できます。",
          "explain": "Converseは、サポート対象のプロバイダー間で統一されたインターフェースを提供します。"
        }
      ]
    }
  }
}
```

:::warning よくある落とし穴
- **Converse で Nova 以外のモデルに `s3Location` を渡すこと。** Amazon Nova モデルだけが `image`、`document`、`video` のコンテンツブロックで S3 URI を受け付けます。他のモデルは、検証エラーでそれらを拒否します。
- **`document` ブロックで `format` を省略する、または信頼できないファイル名を使うこと。** Bedrock は `name` や S3 の拡張子から形式を推測しません。また、モデルは `name` の文字列をプロンプトの指示として扱うことがあります。
- **構造化出力で `"additionalProperties": false` を忘れること。** いずれかの入れ子のオブジェクトで省略すると 400 の `ValidationException` が発生し、オプションのプロパティが 12 個を超えると文法のコンパイル中に失敗します。
- **構造化出力の最初の呼び出しで、SDK の既定の読み取りタイムアウトのままにすること。** 初回の文法のコンパイルには約 90 秒かかることがあるため、クライアントの読み取りタイムアウトは少なくとも 120 秒に設定してください。
- **動画にカスタムの BDA ブループリントを使うこと。** 標準出力はドキュメント、画像、動画、音声をサポートしますが、カスタム出力のブループリントはドキュメント、音声、画像のみをサポートします。
:::

:::exam-lens 試験のポイント
- BDA の標準出力とカスタム出力（ブループリント、プロジェクト、`InvokeDataAutomationAsync`、ビジュアルグラウンディング）、Amazon Transcribe のバッチとストリーミング、および PII/PHI の機能、そして Amazon Comprehend のエンティティ検出 API と信頼度スコアを知る。
- `Converse`/`ConverseStream`（統一された `messages`、`ContentBlock`、`inferenceConfig`、`additionalModelRequestFields`）と `InvokeModel`/`StartAsyncInvoke` の構造上の違いを知る。
- `temperature`、`Top K`、`Top P`、`stopSequences` がトークンの選択と出力の長さにどう影響するかを知る。
- 構造化出力の設定（`outputConfig.textFormat`、`output_config.format`、`response_format`、`strict: true`）、Draft 2020-12 のルール（`additionalProperties: false`、オプション 12 個 / ユニオン 16 個の制限）、そして 90 秒のコンパイルと 24 時間のキャッシュの挙動を知る。
:::

## まとめ

- Bedrock Data Automation は、`InvokeDataAutomationAsync` を介して、マルチモーダルのファイルから標準またはブループリント駆動のカスタム出力として構造化データを抽出します。一方、Transcribe と Comprehend は、専門的な ASR、編集、エンティティのオフセット抽出を担います。
- Converse API は、Bedrock モデル全体で会話型とマルチモーダルのリクエストを標準化します。一方、`InvokeModel` はモデル固有のペイロード、埋め込み、画像、非同期の動画（`StartAsyncInvoke`）を対象とします。
- 推論パラメータ（`temperature`、`Top K`、`Top P`、`maxTokens`、`stopSequences`）は、決定性と多様性のバランスを取り、出力の境界を制御します。
- 構造化出力は、スキーマが `additionalProperties: false` を強制し、複雑さの制限内に収まり、十分なコンパイルのタイムアウトと `maxTokens` が確保されている場合に、スキーマに準拠した JSON と厳格なツールの引数を保証します。
