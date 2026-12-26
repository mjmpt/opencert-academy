---
id: aip-l-2.1b
exam: aip-c01
exam_version: exam guide AIP-C01 (no version number or date shown on the guide pages read)
objective_ids:
- aip-2.1
lang: ja
title: ツール利用、マルチエージェントの協働、Amazon Bedrock AgentCore
summary: Converse API のツール呼び出し、スーパーバイザーエージェントとコラボレーターエージェント、セッションをまたぐメモリ、Amazon Bedrock AgentCore を使って、AWS 上のエージェントワークフローを設計する方法を解説します。
origin: ai-draft
sources:
- url: https://docs.aws.amazon.com/bedrock/latest/userguide/tool-use.html
  title: Use a tool to complete an Amazon Bedrock model response
  checked: 2026-12-06
  expect:
  - Client-side tool use
  - Server-side tool use
- url: https://docs.aws.amazon.com/bedrock/latest/userguide/tool-use-client-side.html
  title: Client-side tool use
  checked: 2026-12-06
  expect:
  - accept a toolConfig field
  - corresponding toolResult block
- url: https://docs.aws.amazon.com/bedrock/latest/userguide/agents-multi-agent-collaboration.html
  title: Use multi-agent collaboration with Amazon Bedrock Agents
  checked: 2026-12-06
  expect:
  - hierarchical collaboration model
  - collaborator agent
- url: https://docs.aws.amazon.com/bedrock/latest/userguide/agents-memory.html
  title: Retain conversational context across multiple sessions using memory
  checked: 2026-12-06
  expect:
  - unique memory identifier
  - Memory summarization
- url: https://docs.aws.amazon.com/bedrock-agentcore/latest/devguide/what-is-bedrock-agentcore.html
  title: What is Amazon Bedrock AgentCore?
  checked: 2026-12-06
  expect:
  - AgentCore Runtime
  - isolated microVM
- url: https://docs.aws.amazon.com/bedrock-agentcore/latest/devguide/gateway.html
  title: 'Amazon Bedrock AgentCore Gateway: A secure AI gateway for agents, tools, and models'
  checked: 2026-12-06
  expect:
  - Semantic Tool Selection
  - Secure Credential Exchange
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
あるプラットフォームチームは、IT サービスのチケットを確認し、人事ポリシーを照会し、承認ワークフローを起動する社内アシスタントを開発しています。最初のプロトタイプでは、数十個の API スキーマを 1 つのシステムプロンプトに詰め込み、ユーザーの認証情報をアプリケーションコードに直接渡していました。従業員からは、アシスタントが前日の会話の文脈を忘れる、混み合ったツール一覧から間違ったツールを選ぶ、順番に実行されるバックエンド呼び出しを待つ間にタイムアウトする、といった不満が寄せられました。本番環境に出す前に、主任アーキテクトは 3 つの判断をしなければなりません。直接の Converse API ツール呼び出しを実装するタイミング、責務をスーパーバイザーエージェントとコラボレーターエージェントに分割し永続的なメモリを持たせるタイミング、そして AgentCore Gateway 経由の Model Context Protocol（MCP）ツールを使って Amazon Bedrock AgentCore を採用するタイミングです。
:::

## 押さえておくべきこと

### ツール利用のモードと Converse API のループ

Amazon Bedrock では、基盤モデルが単独で外部システムを呼び出すことはありません。ユーザーメッセージを送信するとき、リクエストへの回答に役立つ可能性のあるツールの定義を含めます。モデルはツールが必要かどうかを判断し、アクションを自ら実行するのではなく、構造化されたリクエストを返します。Amazon Bedrock は、API とモデルファミリーに応じて 3 つのツール利用モードをサポートしています。

- **クライアント側のツール利用。** Responses、Chat Completions、Converse、InvokeModel の各 API で利用できます。アプリケーションコードがツールをローカルで実行するか、外部 API、データベース、AWS Lambda 関数を呼び出し、その結果をモデルに返して最終回答を得ます。
- **サーバー側のツール利用。** 現在は Responses API で利用できます（サーバー側およびあらかじめ設定されたツールについては `bedrock-mantle` エンドポイントでも文書化されています）。AWS Lambda 関数または AgentCore Gateway を登録すると、Amazon Bedrock がモデルの代わりにツールを呼び出すため、アプリケーション側で独自のオーケストレーションループを作る必要はありません。
- **Anthropic Claude のツール利用。** Anthropic が定義したツールタイプ（`computer_*`、`bash_*`、`text_editor_*`、`memory_*`）を、`bedrock-runtime` または `bedrock-mantle` 上の Anthropic Messages API 形式で使用します。コンピューターの利用、コード実行、ファイル編集、永続メモリ、きめ細かなツールのストリーミングに使われます。

検証済みの JSON 結果が必要な場合、構造化出力をツール利用と組み合わせられることに注意してください。

`Converse` API では、`toolConfig` の中に `toolSpec` 定義のリストとしてツールスキーマを渡します。各定義には `name`、`description`、`inputSchema`（`json` スキーマオブジェクトを含む）が含まれます。任意の `toolChoice` フィールドで、モデルがツールを必ず選択しなければならないかを制御します。`auto`（デフォルト。ツールに対応するすべてのモデルでサポート）、`any`（少なくとも 1 回のツール呼び出しを強制）、または `tool`（名前を指定した特定のツールを強制）です。すべてのモデルが `any` や `tool` をサポートするわけではありません。サポートされていない `toolChoice` を送信すると、`auto` にフォールバックせず、`ValidationException` で失敗します。

ストリーミング対応とツール利用対応は互いに独立しています。ほとんどのツール対応モデルは `ConverseStream` で `toolConfig` を受け付けますが、いくつかのモデルはツールを非ストリーミングの `Converse` オペレーションでのみ受け付け、`toolConfig` を含むストリーミングリクエストを拒否します。文書化されている例として、Llama 3.1（8B、70B）、Llama 3.3 70B、Llama 4 Scout および Maverick 17B Instruct、Mistral Large 1 および 2、Pixtral Large、Writer Palmyra X4 および X5 があります。

モデルがツールを要求すると、`stopReason` は `tool_use` になり、`output.message.content` には `name`、`toolUseId`、`input` を持つ 1 つ以上の `toolUse` ブロックが含まれます。アプリケーションはツールを実行し、一致する `toolUseId` を持つ `toolResult` ブロックを含む `user` ロールのメッセージを送信します。そこには `content`（`json` または `text`）と、実行に失敗した場合のオプションの `"status": "error"` フィールドを含めます。コンプライアンスのため、`toolUseId` がどのように生成されるかを確認してください。Amazon Bedrock は `tooluse_` に続く 22 文字を生成します（`toolConfig` のツールではランダムに、サーバー側および MCP ツールでは決定論的に生成されます）。一方、一部のモデルプロバイダーは独自の識別子を `tooluse_` 接頭辞なしで渡すことがあり、その識別子にはツール名などリクエストに由来するテキストが含まれる場合があります。

### Amazon Bedrock Agents におけるマルチエージェントの協働

最初に、AWS のドキュメントに基づくサービスの提供状況を確認します。Amazon Bedrock Agents（現在は Amazon Bedrock Agents Classic と呼ばれる）の新規登録は受け付けていませんが、既存のユーザーは引き続き運用できます。Strands Agents SDK などのフレームワークでコードとして構築する新しいエージェントには、AWS は Amazon Bedrock AgentCore を推奨しています。

Amazon Bedrock Agents のマルチエージェント協働を維持、または設計する際は、専門化されたエージェントを**階層型の協働モデル**に編成します。1 つのエージェントを**スーパーバイザーエージェント**として指定し、1 つ以上の**コラボレーターエージェント**を関連付けます。マルチエージェント協働を有効にしてコラボレーターを追加する前に、まずスーパーバイザーエージェントを保存しておく必要があります。

チームの各エージェントは、Amazon Bedrock Agents の機能をすべて保持します。これには、独自のツール、アクショングループ、ナレッジベース、ガードレールが含まれます（それぞれは個別にレッスン `aip-l-2.1` で扱います）。同期的に呼び出されると、スーパーバイザーは各メンバーの役割を説明する自然言語の指示を読み取り、チーム全体で計画を立て、適切な場合にはサブタスクをコラボレーターエージェントに並列で振り分け、後続のリクエストを適切な専門エージェントにルーティングします。スーパーバイザーが誤ったコラボレーターにリクエストを送らないよう、自然言語の指示における責務の境界を明確にし、重複させないことが極めて重要です。

### セッションをまたぐエージェントのメモリ

デフォルトでは、Amazon Bedrock Agent は会話の文脈を 1 つの `sessionId` の中だけで保持します。メモリを有効にすると、エージェントは複数のセッションをまたいで文脈を保持し、過去のアクションや振る舞いを、設定可能な 1 日から 365 日の保持期間にわたって想起できるようになります。

セッションは、次の 2 つのイベントのいずれかが発生すると、**一意のメモリ識別子**（`memoryId`）に紐付けられます。アクティブな `sessionId` を指定し、`endSession` を `true` に設定してエージェントを呼び出した場合、または設定された `idleSessionTimeout` が期限切れになった場合です。マルチユーザーのアプリケーションでは、ユーザーごとに一貫した `memoryId` を渡すことで、後続のやり取りでエージェントがそのユーザーの過去のセッション要約を保存・読み込みできるようにします。

セッションが終了すると、**メモリ要約**が非同期に実行されます。これは、会話を要約するためのガイドラインを添えて基盤モデルを呼び出すことで行われます。デフォルトのプロンプトテンプレートを上書きしたり、カスタムパーサーを指定したりできます。また、ログ配信を有効にすると、カスタムのテンプレートやパーサーに起因する非同期の要約の失敗を確認できます。保存されたセッション要約はいつでも表示でき、メモリ内のすべてのセッションを消去することもできます。

### Amazon Bedrock AgentCore のランタイムとモジュール式サービス

**Amazon Bedrock AgentCore** は、従量課金制で前払いや最低料金のない、完全マネージド型のサーバーレスなエージェント基盤です。単一のオーケストレーションパターンに縛られたマネージドコンソールのエージェントとは異なり、AgentCore は任意のオープンソースフレームワーク（Strands Agents、LangGraph、CrewAI、LlamaIndex、Google ADK、OpenAI Agents SDK を含む）と、Amazon Bedrock の内外にある任意の基盤モデル（Amazon Nova、Anthropic Claude、Meta Llama、Mistral、OpenAI、Google Gemini を含む）で動作します。

AgentCore は、独立して、あるいは組み合わせて採用できるモジュール式のサービスを提供します。

- **AgentCore Runtime。** 動的なエージェントとツール向けに特別に構築されたサーバーレスのランタイムです。リアルタイムのやり取りに向けた高速なコールドスタート、非同期エージェント向けの長時間実行、真のセッション分離、組み込みの ID、MCP と Agent-to-Agent（A2A）プロトコルのサポートを提供します。
- **AgentCore Harness。** インラインのモデル、システムプロンプト、ツールを指定して単一の API 呼び出しで実行される、マネージドのエージェントループです。各セッションは、ファイルシステムとシェルへのアクセスを備えた**分離された microVM**、またはカスタムのコンテナイメージで実行されます。
- **AgentCore Memory。** 短期的な複数ターンの文脈と、長期的なセッションをまたぐメモリの両方をサポートします。後者は LangGraph、LangChain、Strands、LlamaIndex などのフレームワークやエージェント間で共有できます。
- **AgentCore Identity。** Amazon Cognito、Okta、Microsoft Azure Entra ID、Auth0 などの既存の ID プロバイダーと統合します。ユーザーを移行させることはありません。
- **AgentCore Code Interpreter と Browser。** 分離された Python、JavaScript、TypeScript の実行サンドボックスと、Playwright や BrowserUse などのフレームワーク向けのマネージドなクラウドブラウザーを提供します。
- **AgentCore Policy、Registry、Evaluations、Optimization、Observability。** Policy は、自然言語または Cedar 互換の Dogwood 言語を使って Gateway のツール呼び出しを遮断します。Registry は承認済みのエージェント、スキル、MCP サーバーをハイブリッド検索付きでカタログ化します。Evaluations はトレースとスパンを採点します。Optimization は、Gateway の A/B トラフィック分割で検証された、プロンプトとツール説明の改善を推奨します。Observability は OpenTelemetry データを CloudWatch に出力します（レッスン `aip-l-4.3b` で扱います）。

### Amazon Bedrock AgentCore Gateway と MCP ツール

**Amazon Bedrock AgentCore Gateway** は、エージェントのトラフィックに対する単一の安全な AI ゲートウェイとして機能します。エージェントを、ツール、他のエージェント（A2A の HTTP パススルーのターゲットを含む）、複数の LLM プロバイダーに、1 つの統一されたエンドポイントの背後で接続します。OpenAPI 仕様、Smithy モデル、AWS Lambda 関数を Model Context Protocol（MCP）ツールに変換し、既存の MCP サーバーに接続します。また、Salesforce、Slack、Jira、Asana、Zendesk などのツール向けに、ワンクリックの連携を提供します。

エンタープライズ規模とセキュリティに直接関係する Gateway の機能は 2 つあります。第一に、**Semantic Tool Selection** は、タスクの文脈を使って数千の登録済みツールをエージェントが検索できるようにし、関連するツールの定義だけをプロンプトに注入します。これによりトークン数とレイテンシーを削減します。第二に、**Security Guard** と **Secure Credential Exchange** は、受信側の OAuth 認可（エージェントや呼び出し元の検証）と、送信側の認証（下流のサードパーティ API のトークン更新と認証情報の注入）の両方を扱います。これにより、機密性の高い認証情報がモデルのプロンプト内に置かれることはありません。

## 実際の仕組み

Bedrock モデルでアプリケーションを直接制御するため、以下の Python `boto3` の例では、クライアント側の Converse API ツールループを実装しています。`toolConfig` でツールを定義し、`stopReason == "tool_use"` を処理し、一致する `toolUseId` を持つ `toolResult` ブロックで構造化された JSON またはエラーステータスを返し、サポートされていない `toolChoice` のエラーも適切に処理します。

```python
import json
import boto3
from botocore.exceptions import ClientError

MODEL_ID = "MODEL_ID"


def lookup_ticket(ticket_id: str) -> dict:
    tickets = {
        "INC-1042": {"status": "Open", "owner": "NetworkOps"},
        "INC-1088": {"status": "Resolved", "owner": "IAMTeam"},
    }
    if ticket_id not in tickets:
        raise KeyError(f"Ticket {ticket_id} not found")
    return tickets[ticket_id]


def run_tool_conversation(user_prompt: str) -> str:
    client = boto3.client("bedrock-runtime", region_name="us-east-1")
    tool_config = {
        "tools": [
            {
                "toolSpec": {
                    "name": "lookup_ticket",
                    "description": "Look up IT incident status by ticket ID.",
                    "inputSchema": {
                        "json": {
                            "type": "object",
                            "properties": {
                                "ticket_id": {
                                    "type": "string",
                                    "description": "Ticket identifier such as INC-1042",
                                }
                            },
                            "required": ["ticket_id"],
                        }
                    },
                }
            }
        ],
        "toolChoice": {"auto": {}},
    }

    messages = [{"role": "user", "content": [{"text": user_prompt}]}]
    response = client.converse(
        modelId=MODEL_ID,
        messages=messages,
        toolConfig=tool_config,
    )
    output_message = response["output"]["message"]
    messages.append(output_message)

    if response["stopReason"] == "tool_use":
        tool_results = []
        for block in output_message["content"]:
            if "toolUse" in block:
                tool = block["toolUse"]
                try:
                    data = lookup_ticket(tool["input"]["ticket_id"])
                    result_payload = {
                        "toolUseId": tool["toolUseId"],
                        "content": [{"json": data}],
                    }
                except KeyError as err:
                    result_payload = {
                        "toolUseId": tool["toolUseId"],
                        "content": [{"text": str(err)}],
                        "status": "error",
                    }
                tool_results.append({"toolResult": result_payload})

        messages.append({"role": "user", "content": tool_results})
        final_response = client.converse(
            modelId=MODEL_ID,
            messages=messages,
            toolConfig=tool_config,
        )
        return json.dumps(final_response["output"]["message"]["content"])

    return json.dumps(output_message["content"])


if __name__ == "__main__":
    try:
        print(run_tool_conversation("What is the status of ticket INC-1042?"))
    except ClientError as exc:
        print(f"Bedrock API error: {exc.response['Error']['Message']}")
```

シナリオのエンタープライズアシスタントについて、チームは各要件を適切なレイヤーに対応させます。

1. **ツールインターフェースを標準化する。** 既存の REST API と Lambda 関数を、すべてのプロンプトに生の OpenAPI ドキュメントを詰め込むのではなく、AgentCore Gateway を通じて MCP ツールとして公開します。そのうえで Semantic Tool Selection を有効にし、タスクごとに関連するツールだけが読み込まれるようにします。
2. **認証情報を分離し、ポリシーを適用する。** 受信側の認証には Cognito または Okta と組み合わせた AgentCore Identity を、下流の ERP トークンには Secure Credential Exchange を使います。また、Gateway 上の Dogwood ポリシールールで、実行前に不正なアクションを遮断します。
3. **カスタムのエージェントロジックをホストする。** 分離されたセッションと長時間実行されるタスクのために、オープンソースの Strands Agents や LangGraph のワークフローを AgentCore Runtime にデプロイします。単一呼び出しで分離された microVM のループが最適な場合は、AgentCore Harness を使います。
4. **ユーザーの継続性を維持する。** `memoryId` によってセッションをまたぐメモリを紐付けることで、戻ってきた従業員が以前の好みやトラブルシューティングの履歴を繰り返し伝えずに済むようにします。

### エージェントとツールのパターンの比較

| アプローチ | ツールを実行する主体 | 最適なワークロード | 主な運用上のトレードオフ |
|---|---|---|---|
| Converse のクライアント側ツール利用 | アプリケーションコード | 完全なローカル制御を持つ単純なアプリのループ | 実行とリトライのループを自分でホストする必要がある |
| Responses API のサーバー側ツール利用 | Amazon Bedrock | オーケストレーションコードなしの、中央集権的な Lambda や Gateway の呼び出し | Responses API と `bedrock-mantle` でサポート |
| Agents Classic のマルチエージェント | Bedrock のアクショングループと Lambda | 役割を分割する既存の Agents Classic ユーザー | 新規登録は締め切られており、明確な指示に依存する |
| AgentCore Runtime と Gateway | マネージドのランタイムと MCP ターゲット | オープンソースのフレームワーク、数千のツール、エンタープライズ認証 | アーキテクチャ上の構成要素が多いモジュール式のプラットフォーム |

:::predict チケット INC-2041 ではポリシーの検索が必要で、別の依頼では承認を要するサービス変更が求められています。アシスタントには大まかなツール一覧が一つあり、memory はセッション ID で共有されています。両方の問題に対処する設計変更は何ですか？
ポリシー確認と変更審査に、それぞれ説明が明確な collaborator ロールを設け、memory をユーザーごとの安定した memoryId に紐付けます。supervisor は依頼を適切な専門担当へ振り分けられ、安定した識別子によって、再訪した従業員はセッションをまたいで自分の要約を取得できます。実際のサービス変更は承認ワークフローの背後に置き、ツールの結果は対応する toolUseId とともに返します。
:::

:::warning よくある落とし穴
- **`toolChoice` が `auto` にフォールバックすると想定すること。** `any` や `tool` を拒否するモデルは、`auto` にダウングレードする代わりに `ValidationException` を発生させます。
- **非ストリーミングのツール対応モデルに対して、`toolConfig` を `ConverseStream` に送ること。** いくつかのモデルは `Converse` でのみツールをサポートし、`ConverseStream` ではストリーミング非対応のエラーで失敗します。
- **マルチエージェント構成でコラボレーターの説明が重複すること。** 曖昧な指示により、スーパーバイザーエージェントがリクエストを誤って振り分けたり、冗長なコラボレーターの呼び出しを引き起こしたりします。
- **マルチユーザーのエージェントで `memoryId` を指定し忘れること。** ユーザーごとに一貫した `memoryId` がないと、セッションをまたぐメモリの文脈が読み込まれないか、あるユーザーのセッション要約が別のユーザーの文脈に混入します。
- **`toolUseId` が常に Bedrock によって生成されると想定すること。** 一部のモデルプロバイダーは、`tooluse_` 接頭辞のない生の ID を渡します。その ID にはツール名やリクエストのテキストが含まれることがあり、マスクされていない場合はコンプライアンス上のリスクになります。
- **サードパーティ API のシークレットをプロンプトやエージェントのコードに入れること。** トークンをモデルの文脈を通して渡す代わりに、AgentCore Gateway の Secure Credential Exchange と AgentCore Identity を使ってください。
:::

:::exam-lens 試験のポイント
- 3 つのツール利用モード（クライアント側、Responses API によるサーバー側、Anthropic Claude のツール）と、Converse の `toolConfig`、`toolUse`、`toolResult`、`toolUseId` の正確な流れを理解する。
- 階層型のマルチエージェント協働が、保存済みのスーパーバイザーエージェントから専門のコラボレーターエージェントへタスクをどのように振り分けるか、また Amazon Bedrock Agents Classic が新規登録を締め切っていることを理解する。
- エージェントのメモリのトリガー（`endSession` を `true` に設定、または `idleSessionTimeout`）、ユーザーごとの `memoryId`、1 日から 365 日の保持期間、非同期のメモリ要約を理解する。
- Amazon Bedrock AgentCore のモジュール式サービス、特に Runtime（サーバーレス、分離されたセッション、MCP と A2A）、Harness（分離された microVM）、Identity、Policy（Dogwood と Cedar）、Gateway（OpenAPI、Smithy、Lambda を、Semantic Tool Selection と Secure Credential Exchange を備えた MCP ツールに変換）を理解する。
:::

## まとめ

- モデルはツールを直接実行しません。Bedrock がツールのリクエスト（`stopReason` が `tool_use`）を返し、アプリケーションまたは（サーバー側の Responses モードでは）Bedrock がそれを実行します。
- `Converse` では、すべての `toolResult` を対応する `toolUseId` と一致させ、サポートされない `toolChoice` の値には `ValidationException` を処理します。また、サポートされないモデルで `toolConfig` 付きの `ConverseStream` を使わないようにします。
- マルチエージェント協働は、保存済みのスーパーバイザーエージェントとドメインごとのコラボレーターエージェントを組み合わせます。一方、セッションをまたぐメモリは、`memoryId` ごとに最大 365 日間、非同期の要約を保存します。
- Amazon Bedrock AgentCore は、フレームワークに依存しないエージェントを、サーバーレスで分離されたセッション（`Runtime` と `Harness`）で実行します。OpenTelemetry による可観測性と、Cedar 互換の `Policy` を備えます。
- AgentCore Gateway は、Lambda 関数、OpenAPI/Smithy API、SaaS 連携を、Semantic Tool Selection と受信・送信の OAuth 認証情報処理を備えた MCP ツールとして公開します。
