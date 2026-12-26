---
id: aip-l-3.1b
exam: aip-c01
exam_version: exam guide AIP-C01 (no version number or date shown on the guide pages read)
objective_ids:
- aip-3.1
lang: ja
title: グラウンディング、自動推論チェック、ApplyGuardrail、プロンプトインジェクションの防御
summary: Amazon Bedrock において、コンテキストグラウンディングチェック、自動推論による形式検証、分離された ApplyGuardrail API、入力タグ付け、プロンプトインジェクションの防御をどのように組み合わせるかを解説します。
origin: ai-draft
sources:
- url: https://docs.aws.amazon.com/bedrock/latest/userguide/guardrails-contextual-grounding-check.html
  title: Use contextual grounding check to filter hallucinations in responses
  checked: 2026-12-06
  expect:
  - contextual grounding checks
  - grounding threshold and relevance threshold
- url: https://docs.aws.amazon.com/bedrock/latest/userguide/guardrails-automated-reasoning-checks.html
  title: What are Automated Reasoning checks in Amazon Bedrock Guardrails?
  checked: 2026-12-06
  expect:
  - Automated Reasoning checks
  - operate in detect mode only
- url: https://docs.aws.amazon.com/bedrock/latest/userguide/guardrails-use-independent-api.html
  title: Use the ApplyGuardrail API in your application
  checked: 2026-12-06
  expect:
  - ApplyGuardrail API
  - decoupled from foundational models
- url: https://docs.aws.amazon.com/bedrock/latest/userguide/prompt-injection.html
  title: Prompt injection security
  checked: 2026-12-06
  expect:
  - application-level security concern
  - default pre-processing prompt
- url: https://docs.aws.amazon.com/bedrock/latest/userguide/guardrails-test.html
  title: Test your guardrail
  checked: 2026-12-06
  expect:
  - working draft
  - by using streamProcessingMode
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
ある個人向け銀行のチームは、手数料表と住宅ローンの適格性に関する文書を検索するパイプラインに支えられた、Amazon Bedrock 上の顧客アシスタントを運用しています。本番前のセキュリティレビューで、公開を阻む 3 つの指摘がありました。1 つ目は、モデルが、取得された文章に含まれていない手数料の免除を述べたり、顧客が国際送金の手数料について尋ねたのに、国内送金の正確な手数料を引用したりすることがあることです。2 つ目は、社内の住宅ローン適格性のマイクロサービスが、Amazon Bedrock の外にあるサードパーティのモデルを呼び出しており、Bedrock Guardrails を完全に迂回していることです。3 つ目は、レッドチームのテストで、ユーザーが提供したアカウントのメモの中に隠された、複数ターンにわたるプロンプトインジェクションの試みが見つかったことです。チームは、コンテキストグラウンディングチェックをどこに適用するか、自動推論チェックがより適している場合はいつか、`ApplyGuardrail` によって安全対策を独立に適用する方法、信頼できる参照の文章を信頼されていないユーザーのテキストと別々にタグ付けする方法、そしてガードレールのバージョンを本番に昇格させる前に変更をテストする方法を決める必要があります。
:::

## 押さえておくべきこと

### コンテキストグラウンディングチェックとセーフガードの階層

コンテキストグラウンディングチェックは、アプリケーションが参照ソースとユーザーのクエリの両方を提供する場合に、モデルの応答における幻覚を検出してフィルタリングします。Amazon Bedrock Guardrails は、すべての応答について 2 つの異なる側面を評価します。

- **グラウンディング**: 応答が、提供されたソースに基づいて事実として正確かどうかを確認します。ソースに存在しない新しい主張が応答に含まれている場合、グラウンディングのスコアが下がります。
- **関連性**: 応答が実際にユーザーのクエリに答えているかどうかを確認します。ソースから逐語的にコピーされた文でも、別の質問に対応している場合は、根拠があるにもかかわらず、関連性のスコアが低くなります。

どちらのチェックも数値のスコアを生成します。グラウンディングのしきい値と関連性のしきい値を `0` から `0.99` の間で設定します。しきい値を `1` にすると、すべてのコンテンツがブロックされてしまうため無効です。設定されたどちらかのしきい値を下回るスコアの応答は、幻覚として検出されます。`action` が `BLOCK` に設定されている場合はブロックされ、`action` が `NONE` に設定されている場合はブロックせずにフラグが立てられます。しきい値を上げると、幻覚を含む出力がユーザーに届く可能性は下がりますが、その代わりに、より境界線上の表現もフィルタリングされるようになります。

`contextualGroundingPolicyConfig` の中の `tierConfig` で、2 つのセーフガード階層から選択します。

- **Classic 階層**（`tierConfig` を省略した場合の既定）: 英語、フランス語、スペイン語での厳密なグラウンディングを評価します。ソースに明示されていない表現は、妥当な推論や会話の中の繋ぎの言葉も含めて、すべてグラウンディングのスコアを下げます。厳密な要約、言い換え、質問応答に適しています。
- **Standard 階層**: 推論や会話の表現を含む応答をサポートし、同等の答えが異なる言い回しで書かれた場合でも、より一貫したスコアを生成します。Standard 階層は、Standard 階層のコンテンツフィルターと同じ言語をサポートし、`crossRegionConfig`（`guardrailProfileIdentifier`）によるクロスリージョン推論を必要とし、一部のリージョンでのみ利用できます（サポートされていないリージョンで呼び出すと `ValidationException` が返されます）。会話型や推論型のワークロードでは、Standard 階層で、グラウンディングと関連性の初期しきい値として `0.7` が適しています。

Standard と Classic の階層は同じテキストを異なるように採点するため、階層を切り替える場合は、必ずデータセットに対してしきい値を再テストしてください。API の注意点として、`UpdateGuardrail` はポリシーの設定全体を置き換えるため、更新時に `tierConfig` を省略すると、Standard 階層のガードレールが、黙って `CLASSIC` にリセットされます。

コンテキストグラウンディングを設計する際には、3 つの運用上の制限に注意してください。最大入力長は、グラウンディングのソースが 100,000 文字、クエリが 1,000 文字、応答が 5,000 文字です。1 つのリクエストに複数の `grounding_source` ブロック（または複数の `query` ブロック）がある場合、それらはチャンクごとではなく、結合されてまとめて評価されます。関連性については、いずれか 1 つのチャンクが関連していれば、応答全体が関連していると見なされます。したがって、ストリーミング API では、関連性のない応答が呼び出し元にストリーミングされ、応答の全体がストリーミングされ終わってから初めて、関連性がないとマークされることがあります。

### policy の検証のための自動推論チェック

コンテキストグラウンディングチェックは、テキストが取得された文章に沿っているかを検証します。一方、**自動推論チェック**は、数理論理学の形式的な論理を使い、構造化された文書から抽出した明示的なポリシーのルールに対して、自然言語の文を検証します。自動推論チェックは、コンテンツフィルターや拒否トピックのような二値のパターンマッチングのゲートとして動作するのではありません。検出モードのみで動作します。構造化された検出結果を返し、結論を正当化する正確なポリシーのルールと変数の割り当てを引用し、応答が不完全な場合に明示されていない前提を強調し、あるいは、文がルールと数学的に矛盾することを証明します。アプリケーションは、これらの検出結果を検査して、回答を提供するか、フィードバックを使ってモデルに書き直させるか、ユーザーに説明を求めるかを決めます。

自動推論の実装は、4 段階のライフサイクルに従います。

1. **ポリシーを作成する**: 構造化されたソース文書をアップロードします（最大 5 MB、50,000 文字。それより大きいポリシーは分割して結合する必要があります）。自動推論は、`StartAutomatedReasoningPolicyBuildWorkflow` を通じて形式論理のルールと変数を抽出し、カバレッジと正確性のスコアを、ソースの記述にリンクしたフィデリティレポートとして構築します。
2. **テストして洗練させる**: 生成されたシナリオや質疑応答のテストを使ってルールを検証します。これは `StartAutomatedReasoningPolicyTestWorkflow` を通じて行われ、複数の基盤モデルを使って自然言語を論理表現に変換します。
3. **デプロイする**: 不変のポリシーのバージョンを保存し、それをガードレールにアタッチします（CloudFormation や CI/CD で自動化できます）。
4. **統合する**: ランタイムに、`Converse`、`InvokeModel`、または `ApplyGuardrail` の応答から検出結果を取り込みます。

本番で自動推論チェックに頼る前に、その境界を理解してください。現在サポートされているのは英語（米国）のみで、ストリーミング API はサポートされておらず、プロンプトインジェクションの防御と、トピック外の検出は提供されません。そのため、コンテンツフィルターやトピックのポリシーと組み合わせる必要があります。自動推論はプレーンテキストの自然言語を必要とします。送信内容のどこかに Base64、16 進数のエスケープ、パーセントエンコーディングが含まれている場合、ペイロード全体が評価されない可能性があります。検証のレイテンシーは、ポリシーの変数の数とともに増加し、過度に複雑なルールや非線形の演算（指数や無理数など）は、タイムアウトするか、`TOO_COMPLEX` を返すことがあります。`VALID` という検出結果は、定義したポリシーの変数によって捉えられた事実についてのみ、妥当性を保証します。

自動推論のオペレーション（`StartAutomatedReasoningPolicyBuildWorkflow`、`StartAutomatedReasoningPolicyTestWorkflow`、およびランタイムの検証）は、追加の設定なしに、発生元の地理的な境界（米国、EU、オーストラリア）の内側で、自動的にクロスリージョン推論を使います。これにより、顧客データはその居住の境界の内側にとどまります。

### グラウンディングとガードレールの仕組みの比較

| 仕組み | 評価の方法 | ストリーミングのサポート | 既定のアクション | 主な用途 |
|---|---|---|---|---|
| コンテキストグラウンディングチェック | ソースとクエリに対するグラウンディングと関連性のスコア | あり（関連性は最後にチェック） | `BLOCK` または `NONE` | 取得したチャンクに対する RAG の幻覚のフィルタリング |
| 自動推論チェック | 抽出されたポリシーのルールに対する形式的な数理論理 | なし（完全なテキストのみ） | 検出モードのみ（構造化された検出結果） | 金融、人事、医療における監査可能なルール遵守 |
| `ApplyGuardrail` API | モデルの呼び出しなしに、設定されたガードレールのポリシーを実行 | 該当なし（直接のチェック） | `GUARDRAIL_INTERVENED` または `NONE` を返す | 取得前の入力チェックと、Bedrock 以外の外部モデル |
| 入力タグと修飾子 | `grounding_source`、`query`、`guard_content` のセグメントにラベルを付ける | あり（`Invoke*` と `Converse*`） | 各ブロックを検査するポリシーの範囲を決める | 信頼できる RAG の文脈に対する誤検知の防止 |

### ApplyGuardrail API による検証の分離

`ApplyGuardrail` API は、基盤モデルを呼び出さずに、事前に設定された Amazon Bedrock Guardrails に対して任意のテキストを評価します。基盤モデルから分離されているため、2 つのアーキテクチャ上の問題を解決します。1 つ目は、RAG パイプラインにおいて、`source` を `INPUT` に設定して `ApplyGuardrail` を呼び出し、ベクトル検索や FM の生成にレイテンシーとコストをかける前に、許可されていないトピック、プロンプト攻撃、PII をブロックできることです。2 つ目は、Amazon Bedrock の外でホストされているモデルの出力に対して、`source` を `OUTPUT` に設定して、組織全体で統一されたガードレールを適用できることです。

`ApplyGuardrail` のリクエストはすべて、`guardrailIdentifier`、`guardrailVersion`、`source`（`INPUT` または `OUTPUT`）、`content` ブロックを指定します。応答は、`action`（`GUARDRAIL_INTERVENED` または `NONE`）、`outputs`（`NONE` の場合は空、匿名化された場合はマスクされたテキスト、ブロックされた場合は設定されたブロックメッセージ）、`assessments`、`usage` の単位を返します。コンテキストグラウンディングチェックには基盤モデルの応答が必要なため、`INPUT` のプロンプトではなく、`OUTPUT` のチェックでのみ評価される点に注意してください。既定では、`ApplyGuardrail`（および `Invoke*` や `Converse*` のトレース）は、違反をトリガーしたポリシーのみを報告します。`ApplyGuardrail` で `outputScope` を `FULL` に設定する（または `Invoke*` と `Converse*` で `trace` を有効な完全なオプションに設定する）と、単語フィルターと正規表現のルールを除き、検出されなかったポリシーのスコアもデバッグ用に含まれます。

### 入力タグ付けとコンテンツの修飾子

RAG のアプリケーションでは、取得された文書には、機密性の高い用語や指示が含まれていることがよくあります。これらは、ユーザーの入力を対象とした単語フィルターやコンテンツフィルターに引っかからずに、参照資料として扱われるべきです。Amazon Bedrock は、API のファミリーに応じて、2 つの仕組みを提供します。

- **Invoke API（`InvokeModel`、`InvokeModelWithResponseStream`）**: `amazon-bedrock-guardrailConfig` の中で、一致する `tagSuffix` を持つ XML スタイルのタグでセグメントを囲みます。`xyz` を `tagSuffix` に置き換えて、`<amazon-bedrock-guardrails-groundingSource_xyz>`、`<amazon-bedrock-guardrails-query_xyz>`、`<amazon-bedrock-guardrails-guardContent_xyz>` を使います。`guardContent` のタグがない場合、他のポリシーはシステムプロンプトをスキップし、メッセージを評価します。`guardContent` のタグがある場合、他のポリシーは `guardContent` の中にあるものだけを評価し、タグのないテキスト、`groundingSource`、`query` は、`guardContent` の中にネストされていない限りスキップします。
- **Converse API と `ApplyGuardrail`**: `guardContent`（`Converse` の場合）または `content`（`ApplyGuardrail` の場合）の中の各テキストブロックに `qualifiers` を割り当てます。`["grounding_source"]` または `["query"]` とタグ付けされたブロックは、コンテキストグラウンディングチェックでのみ評価され、コンテンツ、トピック、単語、機密情報、プロンプト攻撃のフィルターではスキップされます。`["guard_content"]` を持つブロック、または修飾子のないブロックは、コンテキストグラウンディング（応答として）と、その他のすべてのポリシーの両方で評価されます。グラウンディングのソースやクエリを、他のポリシーでも評価したい場合は、`["grounding_source", "guard_content"]` のように両方の修飾子を指定します。

### プロンプトインジェクションの防御とガードレールのテスト

責任共有モデルの下で、AWS は Bedrock のサービスとインフラストラクチャを保護し、プロンプトインジェクションの防止を含むアプリケーションレベルのセキュリティは、顧客が責任を持ちます。AWS は、プロンプトインジェクションをデータベースワークロードにおける SQL インジェクションになぞらえ、4 つのアプリケーションの実践を推奨しています。Bedrock API に送る前にユーザーの入力を検証してサニタイズすること、生の文字列の連結を避けて、構造化されたパラメータ化と最小権限を使うこと、定期的なペネトレーションテストと DAST を実施すること、そして Bedrock SDK を最新に保つことです。

Amazon Bedrock Guardrails と Agents で構築する場合は、3 つの追加の制御を重ねてください。ガードレールでプロンプト攻撃のコンテンツフィルターを有効にすること、エージェントの既定の前処理プロンプト（軽量の FM による分類ステップで、カスタムの AWS Lambda 応答パーサーでカスタマイズまたは拡張できます）を有効にすること、そして、システムとユーザーの役割を区別する新しいモデル向けに、システムプロンプトで許可されるスコープを明確に定義することです。

本番用の不変の数値のガードレールのバージョンを作成する前に、コンソールのテストウィンドウまたは Text プレイグラウンドで、変更可能な `DRAFT` の作業用ドラフトを使って、変更を反復的にテストしてください。`InvokeModel` または `InvokeModelWithResponseStream` では、JSON のボディにある `amazon-bedrock-guardrailConfig` と一緒に、`X-Amzn-Bedrock-GuardrailIdentifier`、`X-Amzn-Bedrock-GuardrailVersion`、`X-Amzn-Bedrock-Trace: ENABLED` のヘッダーを渡します（`Content-Type: application/json`）。ヘッダーがガードレールを有効にしているのに `amazon-bedrock-guardrailConfig` を省略する、または無効にしているのに含めると、検証エラーになります。`InvokeModelWithResponseStream` では、`streamProcessingMode` が、ガードレールの評価を `SYNCHRONOUS` にするか `ASYNCHRONOUS` にするかを選択します。トレースは最後のチャンクにだけ現れます。

## 実際の仕組み

以下の Python の `boto3` の例では、`ApplyGuardrail` を使い、外部のマイクロサービスのモデルが生成した応答を、Standard 階層のコンテキストグラウンディングのガードレールに照らしてチェックします。取得した手数料表、ユーザーの質問、候補の応答を `qualifiers` を使って分離し、`outputScope="FULL"` を有効にして、応答が通過した場合でもグラウンディングと関連性のスコアを検査できるようにします。そして、評価結果を出力します。

```python
import boto3

client = boto3.client("bedrock-runtime", region_name="us-east-1")

source_text = (
    "Checking account monthly maintenance fee is $10. "
    "Domestic transfers have no charge. "
    "International wire transfers carry a 1% transaction fee."
)
user_query = "What is the fee for an international wire transfer?"
candidate_response = "International wire transfers carry a 1% transaction fee."

response = client.apply_guardrail(
    guardrailIdentifier="my-guardrail-id",
    guardrailVersion="1",
    source="OUTPUT",
    outputScope="FULL",
    content=[
        {
            "text": {
                "text": source_text,
                "qualifiers": ["grounding_source"],
            }
        },
        {
            "text": {
                "text": user_query,
                "qualifiers": ["query"],
            }
        },
        {
            "text": {
                "text": candidate_response,
                "qualifiers": ["guard_content"],
            }
        },
    ],
)

print("Action:", response["action"])
for assessment in response.get("assessments", []):
    cg = assessment.get("contextualGroundingPolicy", {})
    for f in cg.get("filters", []):
        print(f["type"], "score=", f["score"], "threshold=", f["threshold"], "action=", f["action"])
```

もし `candidate_response` が代わりに `"Domestic transfers have no charge"` と述べていた場合、その事実は `source_text` の中にあるため、グラウンディングのスコアは高いままです。しかし、関連性のスコアがしきい値を下回り、`action` は `GUARDRAIL_INTERVENED` を返します。`outputScope` が `FULL` に設定されているため、アプリケーションは通過した応答についても正確なスコアを受け取れます。これにより、本番で `0.7` を厳しくする前に、オフラインでしきい値を調整できます。

:::predict 証拠: grounding relevance が低すぎる場合に自動応答を拒否する必要があり、レビュー担当者はしきい値の調整に使うスコアデータを必要としています。この判断に適した評価設定はどれですか。
relevance しきい値を使った contextual grounding check を設定し、分析に必要なスコア情報を返すよう output scope を設定します。grounding が強い例と弱い例でテストし、介入動作を確認します。記録されたスコアを使ってしきい値を調整してから、本番での enforcement を強化します。
:::

:::warning よくある落とし穴
- **他のポリシーなしで `Automated Reasoning` だけを使うこと**: 自動推論チェックは、プロンプトインジェクションやトピック外の応答を検出せず、Base64 や 16 進数でエンコードされた難読化を無視します。必ずコンテンツフィルターとトピックのポリシーと組み合わせてください。
- **自動推論がブロックしたり、ストリーミングしたりすることを期待すること**: 自動推論チェックは検出モードのみで動作し、ストリーミング API をサポートしません。そのため、アプリケーションは完全な応答に対して検出結果を検査し、書き直しやブロックを自分で処理しなければなりません。
- **`UpdateGuardrail` の際に `tierConfig` を省略すること**: Standard 階層のコンテキストグラウンディングのガードレールを、`tierConfig` を再送信せずに更新すると、ガードレールが `CLASSIC` にリセットされ、会話型の応答に対する採点の動作が変わります。
- **ストリーミングのコンテキストグラウンディングの関連性で驚くこと**: 関連性は、いずれかのチャンクがクエリに答えていれば満たされます。そのため、ストリーミングのエンドポイントでは、最終チェックが関連性のない応答を検出する前に、その応答がユーザーへのストリーミングを終えてしまうことがあります。
- **`InvokeModel` のヘッダーで `amazon-bedrock-guardrailConfig` を忘れること**: `X-Amzn-Bedrock-GuardrailIdentifier` でガードレールを有効にしても、JSON のボディに一致する `amazon-bedrock-guardrailConfig` がない場合（または `application/json` 以外のコンテンツタイプを送信した場合）は、エラーになります。
:::

:::exam-lens 試験のポイント
- **グラウンディング**（`grounding_source` によって事実的に裏付けられているか）と**関連性**（`query` に答えているか）の違い、`0` から `0.99` のしきい値の範囲、そして Classic と Standard の階層のトレードオフ（Standard は会話型や推論型のコンテンツをサポートし、`crossRegionConfig` を必要とする）を理解する。
- コンテキストグラウンディングではなく**自動推論チェック**を選ぶべき場合を理解する。明示的なドメインのルールに対する、監査可能な検出結果を伴う形式論理の検証であり、検出モードのみで、英語（米国）のみで、ストリーミングはなく、プロンプトインジェクションやエンコードされたテキストに対する保護はない。
- **`ApplyGuardrail`** が、ガードレールの適用を Bedrock の FM の呼び出しから分離する仕組みを理解する（`source` の `INPUT` と `OUTPUT`、デバッグのための `outputScope="FULL"`）。
- **`qualifiers`**（`grounding_source`、`query`、`guard_content`）と、**`tagSuffix`** の XML タグが、各ブロックをどのポリシーが評価するかを制御する仕組みを理解する。
- プロンプトインジェクションが、責任共有モデルの下で顧客のアプリケーションレベルの責任であり、入力の検証、パラメータ化されたプロンプト、ガードレールのプロンプト攻撃フィルター、エージェントの前処理プロンプトによって軽減されることを理解する。
:::

## まとめ

- コンテキストグラウンディングチェックは、参照ソースとユーザーのクエリに対して、応答をグラウンディングと関連性（`0` から `0.99`）でスコア化します。
- Standard 階層は、会話型と推論型の回答をサポートし、クロスリージョン推論を必要とします。一方、Classic 階層はデフォルトで厳密なグラウンディングを適用します。
- 自動推論チェックは、検出モードのみで、バージョン管理された形式論理のポリシーに対して、プレーンテキストの英語（米国）の応答を数学的に検証します。
- `ApplyGuardrail` は、Bedrock の FM を呼び出さずにガードレールのチェックを実行します。取得前の入力検証とサードパーティのモデルをサポートします。
- 入力タグ（`tagSuffix`）と `qualifiers` は、`guard_content` も含めない限り、グラウンディングのソースとクエリを、無関係なフィルターから分離します。
- 入力のサニタイズ、スコープを限定したシステムプロンプト、エージェントの前処理プロンプト、テスト済みのガードレールのバージョンを組み合わせて、プロンプトインジェクションを多層的に防御します。
