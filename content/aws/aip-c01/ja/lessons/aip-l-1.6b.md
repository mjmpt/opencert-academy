---
id: aip-l-1.6b
exam: aip-c01
exam_version: exam guide AIP-C01 (no version number or date shown on the guide pages read)
objective_ids:
- aip-1.6
lang: ja
title: プロンプト管理、バージョン管理、ガードレール、CloudTrail による監査
summary: バリアントを持つパラメータ化されたプロンプトを作成し、Converse と Flows でテストし、バージョンで変更不可のスナップショットをデプロイし、CloudTrail で利用状況とガードレールを監査します。
origin: ai-draft
sources:
- url: https://docs.aws.amazon.com/bedrock/latest/userguide/prompt-management.html
  title: Construct and store reusable prompts with Prompt management in Amazon Bedrock
  checked: 2026-12-06
  expect:
  - Prompt variant
  - Prompt builder
- url: https://docs.aws.amazon.com/bedrock/latest/userguide/prompt-management-test.html
  title: Test a prompt using Prompt management
  checked: 2026-12-06
  expect:
  - promptVariables field
  - guardrailConfig field
- url: https://docs.aws.amazon.com/bedrock/latest/userguide/prompt-management-deploy.html
  title: Deploy a prompt to your application using versions in Prompt management
  checked: 2026-12-06
  expect:
  - draft version
  - snapshot of your prompt
- url: https://docs.aws.amazon.com/bedrock/latest/userguide/logging-using-cloudtrail.html
  title: Monitor Amazon Bedrock API calls using CloudTrail
  checked: 2026-12-06
  expect:
  - advanced event selectors
  - stream-completion event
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
ソフトウェアプラットフォームチームは現在、6 つのマイクロサービスのリポジトリ内にシステム指示とモデルの設定をハードコードしています。プロダクトマネージャーがトーンの調整、新しいモデルへの切り替え、安全フィルタリングの強化を求めるたびに、エンジニアはコードを編集し、コンテナを再ビルドし、6 つすべてのサービスを再デプロイしなければなりません。一方、セキュリティ監査人は、本番環境でどのプロンプトのバージョンが実行されたか、どの IAM プリンシパルが呼び出したか、そしてストリーミング呼び出しの間に Amazon Bedrock Guardrails が介入したかどうかの証拠を求めています。Amazon Bedrock Prompt management を使ってプロンプトを一元化し、下書きのテストとバージョン管理された本番リリースを分離し、ガードレールを一貫して適用し、監査人が正確な呼び出しとガードレールの記録を得られるよう AWS CloudTrail のログ記録を構成する必要があります。
:::

## 押さえておくべきこと

### プロンプトの一元化、変数、バリアント

Amazon Bedrock の **Prompt management** により、チームはアプリケーションコードにプロンプトのテキストを埋め込まずに、ワークフロー全体でプロンプトを作成、編集、保存、再利用できます。**Prompt builder** のビジュアルインターフェイス（または API 経由）でプロンプトを作成するときは、モデル、推論プロファイル、またはエージェントを選択し、推論パラメータを構成し、実行時のプレースホルダーとして**変数**を挿入します。

Prompt management の主な構成要素は次のとおりです。

- **変数。** プロンプトのテンプレートに埋め込まれたプレースホルダーです。テンプレートを複製せずに、呼び出し側がユースケースごとに異なる実行時の値を渡せます。
- **プロンプトのバリアント。** 同じプロンプトの代替の構成で、メッセージのテキスト、対象のモデル、または推論の構成が異なります。テスト中に複数のバリアントを並べて実行し、最も良い結果を出したバリアントを保存できます。
- **統合の経路。** 保存後は、`modelId` に ARN を渡すことで、モデル推論中に管理対象のプロンプトを直接呼び出せます（`InvokeModel`、`InvokeModelWithResponseStream`、`Converse`、または `ConverseStream`）。または、`PromptNode` を使って Amazon Bedrock Flow の中に組み込むこともできます。

### プロンプトのテストとガードレールの付与

開発中は、Configurations ペインでモデルを選び、Test variables ペインに一時的な値を入力し、Run をクリックして、Prompt builder でプロンプトを繰り返し改良します。コンソールで入力したテスト変数の値は一時的なもので、プロンプトを保存しても保存されないことに注意してください。

Amazon Bedrock のランタイム API（`Converse`、`ConverseStream`、`InvokeModel`、または `InvokeModelWithResponseStream`）を通じて管理対象のプロンプトをテストまたは呼び出す場合は、`modelId` パラメータにプロンプトの ARN（バージョンを含む）を渡し、`promptVariables` に変数の値を指定します。テンプレートがすでにシステム指示と基本的なメッセージを定義しているため、管理対象のプロンプトで `Converse` または `ConverseStream` を呼び出す際には、特定の制限が適用されます。

- ランタイムの呼び出しで `additionalModelRequestFields`、`inferenceConfig`、`system`、または `toolConfig` を渡すことはできません。これらは管理対象のプロンプトの構成に属するためです。
- リクエストに `messages` フィールドを含めると、それらのメッセージは、管理対象のプロンプトに保存されたメッセージの後ろに追加されます。
- `guardrailConfig` フィールドを含めると、ガードレールはプロンプト全体を評価します。代わりに `ContentBlock` の内側に `guardContent` ブロックを含めると、ガードレールはマークされたブロックだけを評価します。

フローの内部でプロンプトをテストすることもできます（`promptArn` を指定した `PromptNode` を含む `CreateFlow` または `UpdateFlow`、続けて `InvokeFlow`）。または、エージェントをテストするときにプロンプトをインポートすることもできます（`inputText` を伴う `InvokeAgent`）。

### バージョン管理とデプロイのライフサイクル

プロンプトを保存すると、作成者がプロンプトのメッセージ、バリアント、推論の設定を自由に変更できる**下書きのバージョン**（作業中の下書き）が作成または更新されます。構成が品質基準を満たしたら、**バージョン**を作成します。これは、その時点でのプロンプトの変更不可のスナップショットを捉えます。

| アーティファクト | 変更可能性 | 典型的な用途 | 運用上の利点 |
|---|---|---|---|
| 下書きのバージョン | 変更可能な作業用のコピー | プロンプトの作成、バリアントの比較、一時的な変数のテスト | ライブのアプリケーションに影響を与えずに安全に反復できる |
| プロンプトのバージョン | 変更不可のスナップショット | バージョン付き ARN を使った本番の `Converse` または `InvokeModel` 呼び出し | 再現可能な挙動と、スナップショット間の迅速な切り替え |
| プロンプトのバリアント | プロンプト内の代替の構成 | テキスト、モデル、またはパラメータの並列比較 | バージョンを公開する前の、データに基づいた選択 |

番号付きのバージョンを作成すると、バージョンを並べて比較したり、異なるアプリケーション環境を特定のバージョンの ARN に向けたり、既知の良好な構成の間を素早く切り替えたり、アクティブな下書きに触れずに古いバージョンを削除したりできます。

### CloudTrail による利用状況とガードレールの監査

AWS CloudTrail は、コンソールと SDK の両方からの Amazon Bedrock の API のアクティビティを記録し、誰が各呼び出しを行ったか（`userIdentity`。ルート、IAM ユーザー、一時的なロールの認証情報、または AWS サービスを含む）、送信元 IP、タイムスタンプ、リクエストパラメータ、リージョンを示します。既定では、CloudTrail は**管理イベント**（コントロールプレーンのアクションと、`InvokeModel`、`InvokeModelWithResponseStream`、`Converse`、`ConverseStream`、`ListAsyncInvokes`）を記録し、最近のアクティビティを Event history に保持します。証跡を作成すると、リージョンをまたいで Amazon S3 に継続的なログが配信されます。

**データイベント**は大量のデータプレーンの呼び出しであるため、CloudTrail は既定ではそれらを記録しません。特定の `resources.type` の値について、**高度なイベントセレクター**（`eventCategory` が `Data`）を有効にする必要があります（追加料金が発生します）。

- **`AWS::Bedrock::Prompt`** は `RenderPrompt` を記録します。これは、`InvokeModel`、`InvokeModelWithResponseStream`、`Converse`、または `ConverseStream` のために管理対象のプロンプトがレンダリングされたときに発生する、権限のみのアクションです。
- **`AWS::Bedrock::FlowAlias`** は、フローの内部にデプロイされたプロンプトの `InvokeFlow` の呼び出しを記録します。
- **`AWS::Bedrock::Guardrail`** は、モデル呼び出し中に実行されたガードレールの評価を含む `ApplyGuardrail` イベントを記録します。組織がガードレールを強制していて、呼び出し元がガードレールを指定しなかった場合、`guardrailIdentifier` と `guardrailVersion` はマーカー `ENFORCED` として表示されます。
- **`AWS::Bedrock::AgentAlias`** と **`AWS::Bedrock::KnowledgeBase`** は、エージェントと検索のデータイベントを記録します。

監査とダッシュボードにとって重要な CloudTrail の細かい点が 2 つあります。

1. **複数ガードレールの帰属。** 1 回の呼び出しを複数のガードレールが評価する場合、`assessments` には、ガードレールごとに 1 つのエントリが、保証されていない順序で含まれます。評価ごとの識別子はありません。一方、`action` は統合された結果を報告し、`resources` にはスコープ内のすべてのガードレールが一覧されます。ガードレール固有の評価の帰属が必要な場合は、ガードレールのトレースの出力を使ってください。
2. **ストリーミングの完了イベント。** `ConverseStream` または `InvokeModelWithResponseStream` を呼び出すと、`AwsApiCall` イベントが生成されます。さらにストリームが完了すると、2 つ目の **`AwsServiceEvent`** のストリーム完了イベントが（`serviceEventDetails.parentRequestId` を介してリンクされて）生成され、`serviceEventDetails.AdditionalEventData.additionalEntries` の内側に `inputTokens`、`outputTokens`、`inferenceRegion` を含みます。呼び出しを数える場合や IAM/SCP の強制を確認する場合は、必ず `eventType = "AwsApiCall"` でフィルタリングしてください。`AwsServiceEvent` は認可された API 呼び出しではなく、ストリーミングのトラフィックを二重に数えてしまうためです。

Amazon GuardDuty も、有効化されている場合は CloudTrail のログを自動的に監視し、見慣れない場所からのガードレールの無効化などの、不審な Bedrock のアクションについてアラートを出します。

## 実際の仕組み

トリアージのプロンプトのバージョン `1` を Prompt management で公開した後、マイクロサービスは、`converse` を使って `bedrock-runtime` を通じてそれを呼び出します。`modelId` にバージョン付きのプロンプトの ARN を渡し、`promptVariables` に実行時の入力を、`guardrailConfig` に安全性のガードレールを渡します。

```python
import boto3

bedrock_runtime = boto3.client("bedrock-runtime", region_name="us-east-1")

response = bedrock_runtime.converse(
    modelId="arn:aws:bedrock:us-east-1:111122223333:prompt/PROMPT_ID:1",
    promptVariables={
        "ticket_text": {"text": "Customer requests refund for duplicate invoice 9041."}
    },
    guardrailConfig={
        "guardrailIdentifier": "abcd1234efgh",
        "guardrailVersion": "1"
    }
)

print(response)
```

Prompt management で管理対象のプロンプトのすべてのレンダリング、フローの実行、ガードレールの評価を CloudTrail で監査するため、セキュリティチームは AWS CLI（`aws cloudtrail put-event-selectors`）を使って高度なデータイベントセレクターを構成します。`eventCategory` を `Data` に設定し、リソースタイプ `AWS::Bedrock::Prompt`、`AWS::Bedrock::FlowAlias`、`AWS::Bedrock::Guardrail` を選択します。CloudTrail のクエリでは、正確な呼び出し数を得るために `eventType = "AwsApiCall"` でフィルタリングし、ストリーミングの `inputTokens` と `outputTokens` を照合するために、`serviceEventDetails.parentRequestId` で `AwsServiceEvent` のレコードを結合します。

:::predict インシデント対応チームは builder で管理対象のトリアージプロンプトを編集しましたが、本番環境は以前の文言を返し続けています。また、CloudTrail ではストリーム完了記録が別々の呼び出しとして数えられています。担当者は何を確認すべきですか？
本番環境が新しく公開された不変のプロンプトバージョンを参照していることを確認し、変更が承認済みなら、本番構成をそのバージョン付き ARN に更新します。可変のドラフトを変更しても、サービスがすでに使用しているバージョンは変わりません。呼び出し総数を集計する際は `AwsApiCall` レコードを数え、関連する `AwsServiceEvent` は、トークン使用量の照合時に `serviceEventDetails.parentRequestId` で紐付けます。完了レコードは監査の根拠として有用ですが、承認された API 呼び出しがもう一度あったことを意味しません。プロンプトのレンダリングとガードレールの監査詳細も必要な場合は、該当する高度なデータイベントセレクターが有効か確認します。こうした確認により、プロンプトの内容を根拠なく変更せずに、デプロイ先の選択と監査クエリのロジックを切り分けられます。
:::

:::warning よくある落とし穴
- **`Converse` で管理対象のプロンプトの ARN と一緒に `system` や `inferenceConfig` を渡すこと。** `modelId` が管理対象のプロンプトを参照している場合、Amazon Bedrock は `additionalModelRequestFields`、`inferenceConfig`、`system`、`toolConfig` を拒否します。これらの設定はプロンプトのバージョン自体によって管理されるためです。
- **本番のワークロードを下書きのバージョンに向けること。** Prompt builder で誰かが編集するたびに下書きは変わります。必ず変更不可のバージョンのスナップショットを公開し、本番ではそのバージョン付きの ARN を参照してください。
- **コンソールのテスト変数が保持されると期待すること。** Prompt builder の Test variables ペインに入力された値は一時的なもので、プロンプトと一緒には保存されません。
- **CloudTrail でストリーミング呼び出しを二重に数えること。** `ConverseStream` と `InvokeModelWithResponseStream` は、`AwsApiCall` と `AwsServiceEvent` の両方を生成します。両方を数えると、呼び出しの量が過大になり、ポリシーの強制を誤って読んでしまいます。
- **CloudTrail の `assessments` の順序が `resources` の順序と一致すると想定すること。** 複数のガードレールが呼び出しを評価する場合、CloudTrail は、どのガードレールが `assessments` のどのエントリを生成したかを特定しません。代わりに、ガードレールのトレースの詳細を確認してください。
:::

:::exam-lens 試験のポイント
- Prompt management が、プロンプトのテンプレート、`promptVariables`、プロンプトのバリアント（複数のモデルやパラメータのテスト）、変更可能な下書き、変更不可のスナップショット（バージョン）をどのように分離するかを知る。
- 管理対象のプロンプトを使う際の `Converse` / `ConverseStream` の制限を覚えておく。`system`、`inferenceConfig`、`toolConfig`、`additionalModelRequestFields` は許可されない。`messages` はプロンプトのメッセージの後ろに追加される。`guardrailConfig` は、`guardContent` ブロックで範囲を絞らない限り、プロンプト全体に適用される。
- どの CloudTrail イベントが既定の管理イベント（`InvokeModel`、`Converse`、コントロールプレーンの API）で、どれが高度なイベントセレクターを必要とするデータイベント（`AWS::Bedrock::Prompt` の `RenderPrompt`、`AWS::Bedrock::FlowAlias` の `InvokeFlow`、`AWS::Bedrock::Guardrail` の `ApplyGuardrail`）かを知る。
- `AwsServiceEvent` のストリーム完了イベントの仕組み（`serviceEventDetails.parentRequestId`、`AdditionalEventData` の大文字小文字、`inputTokens`、`outputTokens`、`inferenceRegion`）と、呼び出し数や IAM/SCP のチェックにはクエリで `eventType = "AwsApiCall"` をフィルタリングする必要がある理由を覚えておく。
:::

## まとめ

- Prompt management は、テンプレート、モデルの選択、推論の設定、変数を、アプリケーションコードの外で一元化します。
- プロンプトのバリアントにより、バージョンのスナップショットを確定する前に、代替のメッセージ、モデル、パラメータをテストして比較できます。
- `Converse` または `InvokeModel` で管理対象のプロンプトを呼び出すと、`modelId` にプロンプトの ARN を、`promptVariables` に実行時の入力を渡し、任意で `guardrailConfig` による保護を付けられます。
- 変更不可のプロンプトのバージョンにより、安全な本番デプロイ、並列比較、構成間のクリーンな切り替えが可能になります。
- CloudTrail は既定で管理イベントを記録し、データイベントセレクターを有効にすると `RenderPrompt`、`InvokeFlow`、`ApplyGuardrail` を記録します。一方、`AwsServiceEvent` のレコードは、ストリーム完了後のトークンの利用状況を提供します。
