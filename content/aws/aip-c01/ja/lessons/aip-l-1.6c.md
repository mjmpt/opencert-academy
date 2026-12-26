---
id: aip-l-1.6c
exam: aip-c01
exam_version: exam guide AIP-C01 (no version number or date shown on the guide pages read)
objective_ids:
- aip-1.6
lang: ja
title: プロンプトチェーン、Amazon Bedrock Flows、セッション、Step Functions
summary: Amazon Bedrock Flows と AWS Step Functions で多段の生成 AI ワークフローをオーケストレーションし、Bedrock のセッション管理 API で会話のチェックポイントを永続化します。
origin: ai-draft
sources:
- url: https://docs.aws.amazon.com/bedrock/latest/userguide/flows.html
  title: Build an end-to-end generative AI workflow with Amazon Bedrock Flows
  checked: 2026-12-06
  expect:
  - working draft of the flow
  - routing configuration of the alias
- url: https://docs.aws.amazon.com/bedrock/latest/userguide/flows-how-it-works.html
  title: How Amazon Bedrock Flows works
  checked: 2026-12-06
  expect:
  - connecting nodes
  - Node types for your flow
- url: https://docs.aws.amazon.com/bedrock/latest/userguide/sessions.html
  title: Store and retrieve conversation history and context with session management APIs
  checked: 2026-12-06
  expect:
  - PutInvocationStep API operations
  - BedrockSessionSaver class
- url: https://docs.aws.amazon.com/step-functions/latest/dg/connect-bedrock.html
  title: Invoke and customize Amazon Bedrock models with Step Functions
  checked: 2026-12-06
  expect:
  - Amazon Bedrock optimized integration
  - Task state definition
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
ある旅行テクノロジー企業は、単一ターンのプロンプトから、2 つの複雑なワークフローへ移行しています。1 つ目のワークフローは、プロンプトの生成、承認済みの旅程のためのナレッジベースの検索、確認メールを送信する AWS Lambda 関数を連結し、クライアントコードを変更せずに、安全なバージョンのロールアウトとロールバックを必要とします。2 つ目のワークフローは、LangGraph で構築された複数ターンの旅程ビルダーを動かします。このビルダーは、会話の途中で一時停止でき、切断を乗り越え、各ステップでテキストと画像の入力をチェックポイントに保存し、旅行者に好みを繰り返させずに再開できます。同時に、AWS Step Functions 上に既に構築された運用のバッチパイプラインは、256 KiB を超える大きな JSON ペイロードで Amazon Bedrock を呼び出す必要があります。アーキテクチャの各部分について、Amazon Bedrock Flows、AWS Step Functions、Amazon Bedrock のセッション管理 API の中から選択する必要があります。
:::

## 押さえておくべきこと

### Amazon Bedrock Flows によるプロンプトチェーンのオーケストレーション

**Amazon Bedrock Flows** を使うと、コンソールのビジュアルビルダー、または API（`CreateFlow`、`UpdateFlow`、`InvokeFlow`）を使って、基盤モデル、プロンプト、ナレッジベース、AWS Lambda などの AWS サービスを、エンドツーエンドの生成 AI ワークフローに連結できます。フローの各ステップは**ノード**であり、1 つのノードの出力を次のノードの入力にルーティングしてノードを接続します。このとき**式**を使って、入力全体のうち関連する部分を抽出します。

標準的なフローのライフサイクルは、3 つの段階に従います。

1. **作成と接続。** IAM のアクセス許可を定義し、Lambda 関数、ナレッジベース、プロンプトなどの支援リソースを準備し、ノード（プロンプトノード、ナレッジベースノード、Lambda 関数ノードなど）を追加し、ノードの出力を入力に配線します。
2. **作業中の下書きをテストする。** 最近の編集がフローの**作業中の下書き**に適用されるようにフローを準備し、サンプル入力で呼び出して出力を検証します。
3. **変更不可のバージョンを公開し、エイリアスをデプロイする。** **バージョン**を公開してフローの定義の変更不可のスナップショットを固定し、そのバージョンを指す**エイリアス**を作成します。アプリケーションはエイリアスに対して `InvokeFlow` を呼び出します。アップグレードやロールバックは、アプリケーションコードを再デプロイするのではなく、**エイリアスのルーティング構成**を更新して行います。

フローは、同期呼び出しと非同期のフロー実行、アカウントをまたいだ Lambda の呼び出し、ガードレール、会話型のフローの両方をサポートします。料金は、各ノードが呼び出す基盤となるリソースに依存します（プロンプトノードでの基盤モデルの使用など）。

### AWS Step Functions の最適化された統合によるオーケストレーション

ワークフローがすでに **AWS Step Functions** のステートマシンに依存している場合、または推論と一緒に細かいオーケストレーションが必要な場合、Step Functions は 2 つの API に対して **Amazon Bedrock の最適化された統合**を提供します。

- **`InvokeModel`（`arn:aws:states:::bedrock:invokeModel`）。** テキスト、画像、埋め込みモデルの推論を実行します。`ModelId` と、`Body`（最大 256 KiB。Step Functions の検証を経ずに直接渡される）または `Input`（`S3Uri`）のいずれかを渡す必要があります。`Input` と `Output`（`S3Uri`）は、ネイティブの Bedrock API にはない Step Functions の統合フィールドです。ペイロードが 256 KiB を超える場合は、`S3Uri` を伴う `Input` を使ってください（`ContentType` を省略すると、Step Functions は S3 の入力から推測します）。また、大きなモデルの応答を S3 に書き出し、ステートの出力のボディを S3 の参照に置き換えるには、`S3Uri` を伴う `Output` を指定します。
- **`CreateModelCustomizationJob` と `CreateModelCustomizationJob.sync`。** 同一の API フィールドを使い、リクエストとレスポンス、またはジョブの実行（`.sync`）の統合パターンのいずれかを使って、ファインチューニングのジョブを開始します。

セキュリティのため、Step Functions はコンソールで最小権限の IAM 実行ロールを生成し、ワイルドカードを使わずに、IAM ポリシーを特定の基盤モデル、カスタムモデル、またはプロビジョニング済みモデルの ARN にスコープすることを推奨します。また、カスタマイズジョブを起動する際には `iam:PassRole` も推奨します。

| 機能 | Amazon Bedrock Flows | AWS Step Functions + Bedrock | Bedrock のセッション管理 API |
|---|---|---|---|
| 主な目的 | プロンプト、KB、FM、Lambda のビジュアルおよび API ベースの連結 | `InvokeModel` やカスタマイズジョブを呼び出す汎用の AWS ワークフローのオーケストレーション | オープンソースのフレームワークのための、永続的な状態と会話のチェックポイント |
| 主な抽象化 | ノード、式、作業中の下書き、変更不可のバージョン、エイリアス | ステートマシンの `Task` 状態、`Body` または `S3Uri` の `Input`/`Output`、`.sync` ジョブ | `CreateSession`、`CreateInvocation`、`PutInvocationStep`、`BedrockSessionSaver` |
| ペイロードとスケールの制限 | 接続されたノードのサービスとフローのクォータに依存 | `Body` は最大 256 KiB。より大きなペイロードは `S3Uri` の `Input` と `Output` で | セッションごとに 1,000 のインボケーションステップ、ステップごとに 50 MB、1 時間のアイドルタイムアウト、30 日の保持 |
| 組み込みのバージョン管理 | 変更不可のバージョンと、`InvokeFlow` のエイリアスによるルーティング | ステートマシンのバージョンとエイリアス | 管理されたセッションのライフサイクル（`EndSession`、`DeleteSession`） |

### セッション管理 API による会話の状態の管理

**LangGraph** や **LlamaIndex** などのオープンソースのフレームワークで構築された生成 AI アプリケーションは、複数ステップの会話のために、独自のデータベースへの永続化に苦労することがよくあります。Amazon Bedrock の**セッション管理 API**（プレビュー）は、チェックポイントを Bedrock に直接保存することで、独自の状態のバックエンドを構築したり拡張したりする必要をなくします。

セッション管理 API を使うと、アプリケーションは次のことができます。

- 反復的なテストや、人間が介入するワークフローのために、ワークフローの段階をチェックポイントに保存する。
- 中断された、または失敗した複数ステップの会話（テキストと画像の両方を含む）を、利用者にコンテキストを再入力させずに再開する。
- ワークフローの失敗をデバッグするために、セッションのログを調べる。

API のライフサイクルは、6 つのコア操作を使います（API と SDK のみ。AWS マネジメントコンソールでは管理されません）。

1. **`CreateSession`** は、会話が始まるときにセッション ID を初期化します。
2. **`CreateInvocation`** は、セッション内の関連するやり取りをまとめ、**`PutInvocationStep`** はステップごとに、細かいチェックポイント（テキストと画像）を保存します。
3. **`GetSession`**、**`ListInvocations`**、**`GetInvocationStep`** は、再開またはデバッグのために、メタデータとチェックポイントの詳細を取得します。
4. **`EndSession`** は、会話が完了したことを示し、データは読み取り可能なまま、新しいステップを追加できなくします。一方、**`DeleteSession`** はセッションとそのすべてのデータを削除します。

LangGraph のアプリケーションでは、`langgraph_checkpoint_aws.saver` の **`BedrockSessionSaver`** クラス（LangGraph の `CheckpointSaver` のカスタム実装）を使ってください。**Amazon Bedrock Agents** との設計上の違いに注意してください。Bedrock Agents を使う場合、サービスが `InvokeAgent` の `sessionId` パラメータを使って会話の履歴を自動的に管理するため、独立したセッション管理 API は呼び出しません。

### セッションのセキュリティ、暗号化、クォータ

セッションは Amazon Bedrock のリソースであるため、アクセスは IAM ポリシーで制御されます。既定では、Amazon Bedrock は AWS が管理するキーを使ってセッションのデータとメタデータを暗号化します。または、セッションの作成時に**カスタマーマネージドの AWS KMS キー**を指定できます（セッションを作成する IAM ユーザーまたはロールは、その KMS キーを使用する権限を持つ必要があります）。長期間にわたるワークフローを設計するときは、文書化されたクォータに留意してください。

- **すべてのインボケーションにわたるセッションあたりの最大インボケーションステップ数:** 1,000 ステップ。
- **インボケーションステップあたりの最大サイズ:** 50 MB。
- **IdleSession Timeout（アイドルセッションのタイムアウト）:** 1 時間。
- **保持期間:** セッションのデータは 30 日後に自動的に削除されます。

## 実際の仕組み

256 KiB を超えるペイロードで AWS Step Functions から Amazon Bedrock を呼び出す運用のバッチパイプラインでは、ステートマシンは、インラインの `Body` の代わりに、`Input` と `Output` の `S3Uri` フィールドを持つ Amazon Bedrock の最適化された統合の `Task` 状態を使います。より小さいインラインのプロンプトでは、`Task` 状態が `Body` を直接渡します。以下は、最適化された統合について文書化された `Input` と `Output` の S3 の拡張を使う、有効な Step Functions の `Task` 状態の定義です。

```json
{
  "Type": "Task",
  "Resource": "arn:aws:states:::bedrock:invokeModel",
  "Arguments": {
    "ModelId": "cohere.command-text-v14",
    "Input": {
      "S3Uri": "s3://travel-ops-prompts-111122223333/requests/large-prompt.json"
    },
    "Output": {
      "S3Uri": "s3://travel-ops-prompts-111122223333/responses/large-output.json"
    },
    "Accept": "application/json"
  },
  "End": true
}
```

一方、LangGraph で構築された対話型の旅程ワークフローは、目的地を更新するたびに、テキストと画像のチェックポイントを保存するために `BedrockSessionSaver`（`CreateSession`、`CreateInvocation`、`PutInvocationStep` を基盤とする）を使います。また、メールによる確認のパイプラインは、プロンプトノード、ナレッジベースノード、Lambda 関数ノードを接続する Amazon Bedrock Flow として、エイリアスの背後で実行されるため、バージョンのアップグレードはエイリアスのルーティング構成を調整するだけで済みます。

:::predict Step Functions のリクエスト本文が 256 KiB を超えています。一方、LangGraph の会話は画像チェックポイントの途中で中断した後に再開する必要があります。どのストレージとオーケストレーションの選択が適切ですか？
サイズ超過のモデルリクエストと応答には、最適化された Bedrock 統合の `Input` および `Output` `S3Uri` フィールドを使います。LangGraph のチェックポイントには、フレームワークの `BedrockSessionSaver` と Bedrock Session Management APIs を使います。最初の要件は、Step Functions タスクを介したペイロード転送に関するもので、インラインの `Body` には 256 KiB の上限があります。二つ目は、単一の推論ペイロードではなく、画像チェックポイントを含む永続的な会話状態に関するものです。この二つの役割を分けます。セッションを永続記録として扱う前に、保持期間とクォータを確認します。カスタマー管理の暗号化を設定する場合は、作成ロールに選択した KMS key の権限を付与します。Flow alias でワークフローのバージョンは管理できますが、セッションのチェックポイント保存の代わりにはなりません。
:::

```oca-lab
{
  "id": "aip16c-branch-01",
  "type": "branch",
  "title": "大きなワークフローリクエストを適切に経路制御する",
  "start": "payload",
  "nodes": {
    "payload": {
      "prompt": "Step Functions の Bedrock タスクが 300 KiB のプロンプトを受け取り、大きな応答を書き込む必要があります。タスクはデータをどう渡すべきですか？",
      "choices": [
        {
          "label": "リクエストと応答を S3 に置き、Input と Output の S3Uri フィールドを使う。",
          "verdict": "best",
          "outcome": "タスクが文書化された大容量ペイロード経路を使います。",
          "explain": "インライン Body の上限は 256 KiB です。",
          "next": "state"
        },
        {
          "label": "リクエスト全体をインライン Body フィールドに入れる。",
          "verdict": "avoid",
          "outcome": "タスクがインラインのペイロード上限を超えます。",
          "explain": "リクエストは 256 KiB を超えています。"
        }
      ]
    },
    "state": {
      "prompt": "その後、画像レビュー中に LangGraph の会話が停止し、後で再開する必要があります。アプリケーションは会話のチェックポイントに何を使うべきですか？",
      "choices": [
        {
          "label": "別の Flow バージョンを公開し、会話状態が保持されることを期待する。",
          "verdict": "avoid",
          "outcome": "ワークフローのバージョンは必要なチェックポイントを提供しません。",
          "explain": "Flow のバージョン管理とセッションの永続化は異なる役割を担います。"
        },
        {
          "label": "Session Management APIs と BedrockSessionSaver を使う。",
          "verdict": "best",
          "outcome": "フレームワークでチェックポイント状態を永続化し、再開できます。",
          "explain": "セッションのステップにはテキストと画像を含められます。"
        }
      ]
    }
  }
}
```

:::warning よくある落とし穴
- **Step Functions の `Body` で 256 KiB を超えるペイロードを渡すこと。** 最適化された `InvokeModel` の `Body` パラメータは、ペイロードを 256 KiB に制限します。大きな入力には `Input` の `S3Uri` フィールドを使い、応答を S3 に逃がすには `Output` の `S3Uri` を使ってください。
- **AWS マネジメントコンソールで Bedrock のセッションを管理しようとすること。** セッション管理 API は、Amazon Bedrock の API と AWS SDK からのみアクセスでき、コンソールからはアクセスできません。
- **`EndSession` の後に `PutInvocationStep` を呼び出すこと。** セッションを終了すると、読み取り専用の検査とデバッグのために凍結されます。終了後は、インボケーションやステップを追加できません。
- **Amazon Bedrock Agents のために、独自のセッション管理の呼び出しを構築すること。** Bedrock Agents は、`InvokeAgent` の `sessionId` を介して会話のコンテキストを自動的に保存します。独立したセッション管理 API は、LangGraph や LlamaIndex などのオープンソースのフレームワーク向けです。
- **暗号化されたセッションの KMS のアクセス許可を見落とすこと。** `CreateSession` でカスタマーマネージドの AWS KMS キーを指定すると、呼び出し元の IAM ID がそのキーを使用する権限を持っていない限り失敗します。
:::

:::exam-lens 試験のポイント
- **Amazon Bedrock Flows**（式を使ってプロンプト、ナレッジベース、FM、Lambda を連結する。作業中の下書き、変更不可のバージョン、`InvokeFlow` のエイリアスによるルーティング）と、**AWS Step Functions** の最適化された統合（`Body` が 256 KiB 以下の `InvokeModel`、または `S3Uri` の `Input`/`Output`、加えて `CreateModelCustomizationJob.sync`）のどちらをいつ使うかを区別する。
- セッション管理 API のワークフロー（`CreateSession`、`CreateInvocation`、`PutInvocationStep`、`GetSession`/`ListInvocations`/`GetInvocationStep`、`EndSession`、`DeleteSession`）と、LangGraph 向けの `BedrockSessionSaver` を知る。
- セッションのクォータと挙動を覚えておく。セッションあたり 1,000 ステップ、最大ステップサイズ 50 MB、1 時間のアイドルタイムアウト、30 日の自動保持、AWS 管理またはカスタマーマネージドの KMS 暗号化。
- Step Functions は `Body` 内のモデル固有のペイロードを検証しないこと、そして最小権限の IAM ポリシーは、ワイルドカードではなく、正確な基盤モデルまたはプロビジョニング済みモデルの ARN を指定すべきであることを覚えておく。
:::

## まとめ

- Amazon Bedrock Flows は、式を使ってプロンプト、ナレッジベース、Lambda のノードを接続し、`InvokeFlow` を介した安全なロールアウトのために、変更不可のバージョンとエイリアスを提供します。
- Step Functions は、`InvokeModel`（インラインの `Body` は最大 256 KiB、または S3 の `Input`/`Output`）と、`.sync` をサポートする `CreateModelCustomizationJob` を通じて Bedrock と統合します。
- セッション管理 API は、LangGraph（`BedrockSessionSaver`）や LlamaIndex などのオープンソースのエージェントフレームワーク向けに、複数ステップのテキストと画像のチェックポイントを永続化します。
- セッションは、IAM によるアクセス制御、任意のカスタマーマネージド KMS 暗号化、1,000 ステップと 50 MB の上限、1 時間のアイドルタイムアウト、30 日の保持を強制します。
- Amazon Bedrock Agents は、`InvokeAgent` の `sessionId` を介して会話の状態を自動的に処理します。これは、独立したセッション管理 API とは別のものです。
