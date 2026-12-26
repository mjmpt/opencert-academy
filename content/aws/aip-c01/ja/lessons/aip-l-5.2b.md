---
id: aip-l-5.2b
exam: aip-c01
exam_version: exam guide AIP-C01 (no version number or date shown on the guide pages read)
objective_ids:
- aip-5.2
lang: ja
title: ナレッジベースの検索、ガードレール、呼び出しログのトラブルシューティング
summary: 検索のチャンク分割の異常を診断し、ナレッジベースのクエリをテストし、ガードレールのトレース違反を確認し、モデル呼び出しログを使ってプロンプトを監査する方法を解説します。
origin: ai-draft
sources:
- url: https://docs.aws.amazon.com/bedrock/latest/userguide/knowledge-base-test.html
  title: Test your knowledge base with queries and responses
  checked: 2026-12-06
  expect:
  - AgenticRetrieveStream operation
  - optional metadata filters
- url: https://docs.aws.amazon.com/bedrock/latest/userguide/kb-chunking.html
  title: How content chunking works for knowledge bases
  checked: 2026-12-06
  expect:
  - child and parent chunks
  - Breakpoint percentile threshold
- url: https://docs.aws.amazon.com/bedrock/latest/userguide/guardrails-test.html
  title: Test your guardrail
  checked: 2026-12-06
  expect:
  - X-Amzn-Bedrock-Trace to ENABLED
  - returned only for the last chunk
- url: https://docs.aws.amazon.com/bedrock/latest/userguide/model-invocation-logging.html
  title: Monitor model invocation using CloudWatch Logs and Amazon S3
  checked: 2026-12-06
  expect:
  - CloudWatch Logs Insights
  - up to 100 KB in size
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
Amazon Bedrock 上で顧客向けのナレッジベースアシスタントを公開した後、本番環境で 3 つの品質の不具合が表面化しました。第一に、価格表を対象とするクエリが、要求された `numberOfResults` より少ないチャンクを返し、いくつかの PDF の引用にはページ番号がありません。第二に、請求の争いに関する無害な顧客の質問が、モデルに届く前に予期せずブロックされています。第三に、一部のユーザーのリクエストがトピック外の回答を引き起こしており、開発者はモデルに送られた正確なプロンプト本文を確認できません。チャンク分割が検索された一節を変える理由を説明し、ナレッジベースの検索を独立してテストし、誤検知を取り除くためにガードレールのトレースを確認し、問題のあるプロンプトを監査するためにモデル呼び出しログを有効にする必要があります。
:::

## 押さえておくべきこと

### 誤った、統合された、または欠落した検索チャンクの診断

チャンク分割とパースのルールは、`Retrieve` が返すものを直接形作ります。デフォルトのチャンク分割は、文の境界を保ちながら、テキストをおよそ 300 トークンに分割します。一方、固定サイズのチャンク分割では、最大トークン数と重なりの割合を指定できます。チャンク分割を行わないことを選ぶと、ドキュメント全体が 1 つのチャンクとして扱われます。これには、ファイルを自分で事前に分割する必要があり、引用でページ番号を確認したり、`x-amz-bedrock-kb-document-page-number` のメタデータフィールドでフィルタリングしたりする機能も失われます。

チャンクが欠落したり統合されたりしているのをデバッグするとき、チームが驚くことの多い、ドキュメントに記載された動作が 2 つあります。

- **論理的な境界と表または図の拡張。** ドキュメントがマークダウン（`.md` ファイル、高度なモデルまたは基盤モデルのパーサーの出力、または変換された HTML）として処理される場合、チャンカーはページやセクションなどの論理的な境界を尊重し、トークンの上限を増やしても、それらをまたいで統合しません。パースされたページに表や図が含まれており、ページ全体または表全体が 10,000 文字以下の場合、Amazon Bedrock Knowledge Bases は、そのより広いコンテキストをページ上のすべてのチャンクに付与します。検索中には、一致した各チャンクがより広いコンテキストに置き換えられ、そのコンテキストを共有するチャンクは 1 つの結果にまとめられます。その結果、`numberOfResults` より少ない結果が返されます。10,000 文字を超えると、より広いコンテキストは付与されず、一致したチャンクだけが返されます。表のチャンク単位の結果を得るには、チャンク分割を行わないことを選び、カスタムの変換用 Lambda 関数でコンテンツを分割してください。
- **階層型、セマンティック、マルチモーダルのチャンク分割。** 階層型のチャンク分割は、定義された重なりのトークンを伴う子チャンクと親チャンクを入れ子にします。正確な子チャンクを検索し、それをより広い親チャンクに置き換えるため、要求より少ない結果を返すことがあります。S3 ベクトルバケットを使う場合、より広いコンテキストと親チャンクはベクトルのメタデータのサイズ上限にカウントされるため、合計 8,000 トークンを超える階層型のチャンク分割は避けてください。また、`AMAZON_BEDROCK_TEXT` と `AMAZON_BEDROCK_METADATA` をフィルタリング不可のメタデータキーとして定義してください。セマンティックチャンク分割は、基盤モデルのコストが追加で発生し、最大トークン数、バッファサイズ（一緒に埋め込まれる隣接する文）、**Breakpoint percentile threshold** で調整されます（しきい値を高くすると、分割にはより大きな非類似性が必要になり、チャンクの数は少なく、サイズは大きくなります）。マルチモーダルのファイルでは、Nova のマルチモーダル埋め込みは、モデルレベルで 1 秒から 30 秒の単位でチャンク分割します（デフォルトは 5 秒です。音声がある場合でも、動画ファイルでは動画の長さが優先されます）。一方、Bedrock Data Automation（BDA）のパーサーは、標準のテキストチャンク分割を適用する前に、メディアを書き起こしとシーンの要約に変換します。

### ナレッジベースの検索とクエリの挙動のテスト

システムプロンプトを書き直す前に、検索の品質をモデルの生成から切り離してください。`Retrieve` オペレーションを直接呼び出して返されたチャンクを確認するか、クエリと生成のテストを実行して、それらの検索された一節から作られた最終的な回答を検証することで、ナレッジベースをテストできます。テスト中は、任意のメタデータフィルターを付けて、どのソースドキュメントを対象にするかを制限し、より関連性の高いチャンクを上位に押し上げるリランキングモデルをテストしてください。

テストの選択肢は、お客様管理のナレッジベースを使うか、Amazon Bedrock マネージドのナレッジベースを使うかによっても変わります。マネージドのナレッジベースは、`AgenticRetrieveStream` オペレーションを通じてエージェント型の検索をサポートします。このオペレーションは、複雑なクエリをサブクエリに分解し、データソース全体で関連する一節を反復的に検索します。

### テストウィンドウとトレースによるガードレールの誤検知の調査

ガードレールが正当なトラフィックをブロックしている場合は、新しい不変のバージョンを公開する前に、作業用ドラフト（`DRAFT`）で反復してください。`DRAFT` への変更や新しく作成されたバージョンは、アプリケーションがそのバージョンの識別子を明示的に参照するまで、本番のアプリケーションには影響しません。コンソールでは、Guardrails のテストウィンドウ（または Text playground）を開き、`Working draft` または保存されたバージョンを選び、モデルを選択し、プロンプトを実行します。**Guardrail check** の下で違反の数を確認し、**View trace** を選んで **Prompt** タブと **Model response** タブを確認してください。

`InvokeModel`、`InvokeModelWithResponseStream`、`Converse` に対する自動化された API テストでは、`X-Amzn-Bedrock-GuardrailIdentifier` と `X-Amzn-Bedrock-GuardrailVersion` とあわせて `X-Amzn-Bedrock-Trace` を `ENABLED` に設定し、JSON のリクエストボディに `"amazon-bedrock-guardrailConfig"` を含めます。このオブジェクトは、入力のタグ付けのための `tagSuffix` と、`InvokeModelWithResponseStream` のための `streamProcessingMode`（`SYNCHRONOUS` または `ASYNCHRONOUS`）を受け付けます。Amazon Bedrock は、`amazon-bedrock-guardrailConfig` なしでガードレールを有効にするリクエスト、`amazon-bedrock-guardrailConfig` を送信しながらガードレールを無効にするリクエスト、または `application/json` 以外の `Content-Type` を使うリクエストを拒否します。また、Cohere Command モデルは、ガードレールを使う場合、`num_generations` を 1 にすることだけを許可する点にも注意してください。

レスポンスでは、`amazon-bedrock-guardrailAction` が `INTERVENED` または `NONE` を報告し、`amazon-bedrock-trace.guardrail` が `modelOutput`、`input`、`outputs` の詳細を示します。各評価は、`topicPolicy.topics`、`contentPolicy.filters`（`type`、`confidence`、`filterStrength`、`action`）、`wordPolicy`（`customWords` と、`PROFANITY` などの `managedWordLists`）、`sensitiveInformationPolicy`（`BLOCKED` または `ANONYMIZED` を示す `piiEntities` と `regexes`）、`invocationMetrics`（`guardrailProcessingLatency`、`usage`、`guardrailCoverage`）に分解されます。`InvokeModelWithResponseStream` では、ガードレールのトレースは最後のチャンクでのみ返されます。

### モデル呼び出しログを使ったプロンプトとレスポンスの監査

モデル呼び出しログは、デフォルトで無効になっています。コンソールまたは `PutModelInvocationLoggingConfiguration` で有効にすると（`GetModelInvocationLoggingConfiguration` と `DeleteModelInvocationLoggingConfiguration` とあわせて管理されます）、`bedrock-runtime` エンドポイント上の `Converse`、`ConverseStream`、`InvokeModel`、`InvokeModelWithResponseStream` について、リクエスト、レスポンス、メタデータの全体を記録します。`bedrock-mantle` に送信された呼び出しは、呼び出しログでは記録されません。Text、Image、Embedding、Video のモダリティは、任意の組み合わせでログに記録できます。

ログは、保存先が同じアカウントと同じリージョンにあれば、CloudWatch Logs、Amazon S3、またはその両方に発行できます。CloudWatch Logs のイベントと S3 の gzip 圧縮された JSON のバッチは、最大 100 KB の JSON 本文をインラインで保存します。画像などのバイナリのペイロードや、100 KB を超える JSON 本文は、S3 の data プレフィックスの下に個別のオブジェクトとしてアップロードされ、ログのエントリにその参照が記録されます。S3 バケットでは、`bedrock.amazonaws.com` 向けのバケットポリシー（`s3:PutObject`、および SSE-KMS を使う場合は `kms:GenerateDataKey`）が有効になるように、ACL を無効にする必要があります。一方、CloudWatch Logs では、`logs:CreateLogStream` と `logs:PutLogEvents` を付与するサービスロールが必要です。

すべての `ModelInvocationLog` のレコード（`schemaVersion` は `"1.0"`）には、`timestamp`、`requestId`、`operation`、`modelId`、`identity.arn`、呼び出し側が指定する任意の `requestMetadata`、`input.inputBodyJson`、`input.inputTokenCount`、`output.outputBodyJson`、`output.outputTokenCount` が含まれます。CloudWatch Logs Insights でクエリを実行（`identity.arn` でグループ化する、またはトークン数でフィルタリングする）するか、Amazon Athena で S3 のオブジェクトを分析すると、不正な形式のプロンプト、欠けているコンテキスト、想定外の呼び出し元のトラフィックが明らかになります。

## 実際の仕組み

`InvokeModel` を通じてガードレールの誤検知を再現し、取得された呼び出しログのペイロードを検査するには、`X-Amzn-Bedrock-Trace: ENABLED` とあわせて `amazon-bedrock-guardrailConfig` を含む JSON のリクエストボディを送信し、その後、トレースとログのフィールドを Python で解析します。

```json
{
  "prompt": "Explain why my billing invoice shows two charges.",
  "amazon-bedrock-guardrailConfig": {
    "tagSuffix": "support-turn",
    "streamProcessingMode": "SYNCHRONOUS"
  }
}
```

トレースまたは `ModelInvocationLog` のレコードが届いたら、軽量な診断スクリプトが、どのガードレールのポリシーが介入したかを特定し、ログのレコードから正確なプロンプト本文と呼び出し元の ID を抽出します。

```python
import json

trace_payload = {
    "amazon-bedrock-guardrailAction": "INTERVENED",
    "amazon-bedrock-trace": {
        "guardrail": {
            "input": {
                "gr-111122223333": {
                    "topicPolicy": {
                        "topics": [{"name": "billing-disputes", "type": "DENY", "action": "BLOCKED"}]
                    },
                    "contentPolicy": {"filters": []},
                    "invocationMetrics": {"guardrailProcessingLatency": 42},
                }
            }
        }
    },
}

log_entry = {
    "schemaType": "ModelInvocationLog",
    "schemaVersion": "1.0",
    "operation": "Converse",
    "modelId": "MODEL_ID",
    "identity": {"arn": "arn:aws:sts::111122223333:assumed-role/SupportApp/session-1"},
    "requestMetadata": {"environment": "production"},
    "input": {"inputContentType": "application/json", "inputBodyJson": {"messages": []}, "inputTokenCount": 25},
    "output": {"outputContentType": "application/json", "outputBodyJson": {}, "outputTokenCount": 150},
}

if trace_payload["amazon-bedrock-guardrailAction"] == "INTERVENED":
    guardrail_data = trace_payload["amazon-bedrock-trace"]["guardrail"]["input"]["gr-111122223333"]
    print("Blocked topics:", guardrail_data["topicPolicy"]["topics"])
    print("Latency ms:", guardrail_data["invocationMetrics"]["guardrailProcessingLatency"])

print("Caller:", log_entry["identity"]["arn"], "Input tokens:", log_entry["input"]["inputTokenCount"])
```

### 検索、ガードレール、ログの症状のトラブルシューティング

| 観測される症状 | 考えられる原因 | 確認方法 | 推奨される修正 |
|---|---|---|---|
| `numberOfResults` より少ないチャンクが返される | パースされた表のより広いコンテキスト、または階層型チャンク分割における親の置き換え | チャンクの長さ、マークダウンまたはパーサーの設定を確認する | 表のチャンク単位のために、チャンク分割なしとカスタムの変換用 Lambda を使う |
| 引用にページ番号がない | チャンク分割が選択されておらず、`x-amz-bedrock-kb-document-page-number` が無効 | データソースのチャンク分割の構成を確認する | デフォルト、固定サイズ、階層型、またはセマンティックのチャンク分割に切り替える |
| ガードレールの誤検知によるブロック | 禁止されたトピックが広すぎる、コンテンツフィルターの強度、またはマネージドの単語リスト | `X-Amzn-Bedrock-Trace` を `ENABLED` に設定し、`amazon-bedrock-trace` を確認する | トピックの定義を絞り込み、フィルターの強度を下げ、`DRAFT` でテストする |
| `ModelInvocationLog` のペイロードが欠けている | 呼び出しが `bedrock-mantle` に届いた、または S3 への配信なしで本文が 100 KB を超えた | エンドポイント名と `GetModelInvocationLoggingConfiguration` を確認する | `bedrock-runtime` の呼び出しをログに記録し、同じリージョンに S3 の保存先を追加する |

:::predict ナレッジベースのクエリでは結果を十件要求していますが、返された件数はそれより少なく、チャンクには解析済みテーブルからの広い範囲のコンテキストが含まれています。検索失敗と判断する前に、オペレーターは何を確認すべきですか？
チャンクの内容と解析動作を調べ、広い範囲で共有されるコンテキストがないか確認してください。解析済みテーブルや図では、重複する内容を組み合わせたコンテキストが返されることがあります。その場合、要求した結果上限が高くても、異なる結果の件数は少なくなることがあります。
:::

:::warning よくある落とし穴
- **`Retrieve` が常に `numberOfResults` 件の項目を返すと想定すること。** パースされた表や図に共有されるより広いコンテキスト、および階層型チャンク分割における親チャンクの置き換えは、重複するコンテキストを 1 つの結果にまとめてしまいます。
- **S3 ベクトルバケットで、トークン数の多い階層型チャンク分割を使うこと。** サイズを小さく保ち、`AMAZON_BEDROCK_TEXT` と `AMAZON_BEDROCK_METADATA` をフィルタリング不可のキーとして設定しない限り、合計 8,000 トークンを超える結合されたチャンクは、ベクトルのメタデータの上限に達することがあります。
- **ガードレールが無効なときに `amazon-bedrock-guardrailConfig` を送信すること。** アクティブなガードレールがないのに構成フィールドを渡すこと、有効なときにそれを省略すること、または JSON 以外の `Content-Type` を使うことは、リクエストのエラーを引き起こします。
- **ストリーミングのガードレールのトレースが早期のチャンクに現れると期待すること。** `InvokeModelWithResponseStream` では、`amazon-bedrock-trace` は最後のチャンクにだけ現れます。
- **`bedrock-mantle` に送信された呼び出しや 100 KB を超える画像を CloudWatch Logs でクエリすること。** 呼び出しログは `bedrock-runtime` の操作だけを記録し、100 KB を超えるペイロードやバイナリの画像には S3 の保存先が必要です。
:::

:::exam-lens 試験のポイント
- パースされたマークダウンの表や図（最大 10,000 文字）と、階層型の子から親への置き換えが、返される結果の件数をどのように減らすか、そしてチャンク分割なしが `x-amz-bedrock-kb-document-page-number` を取り除く理由を把握してください。
- `Retrieve`、リランキング、メタデータフィルター、そしてマネージドのナレッジベースに対する `AgenticRetrieveStream` を使って、検索を独立してテストする方法を把握してください。
- ガードレールのトレースのヘッダー（`X-Amzn-Bedrock-Trace: ENABLED`）、`amazon-bedrock-guardrailConfig` のルール、そして `amazon-bedrock-trace` の構造（`topicPolicy`、`contentPolicy`、`wordPolicy`、`sensitiveInformationPolicy`、`invocationMetrics`）を把握してください。
- `bedrock-runtime` の対象範囲、CloudWatch Logs のインライン 100 KB の上限、S3 の ACL と KMS の要件、そして `ModelInvocationLog` のフィールド（`identity.arn`、`requestMetadata`、`inputBodyJson`、`inputTokenCount`）を把握してください。
:::

## まとめ

- プロンプトのシステムを調整する前に、`Retrieve`、メタデータフィルター、リランカーを使って検索を直接テストするか、マネージドのナレッジベースでは `AgenticRetrieveStream` を使ってテストしてください。
- チャンクが欠けているように見えるときは、マークダウンの表のコンテキストの付与（最大 10,000 文字）、階層型の親の置き換え、そして `no chunking` のメタデータのトレードオフを考慮してください。
- `X-Amzn-Bedrock-Trace: ENABLED` を使って `DRAFT` でガードレールの変更をテストし、`amazon-bedrock-trace` のポリシーと `invocationMetrics` を確認して誤検知を解決してください。
- `bedrock-runtime` のモデル呼び出しログを CloudWatch Logs と同じリージョンの S3 に有効にし、その後 `ModelInvocationLog` のレコードをクエリして、プロンプトとトークンの使用量を監査してください。
