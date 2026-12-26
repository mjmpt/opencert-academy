---
id: aip-l-2.5
exam: aip-c01
exam_version: exam guide AIP-C01 (no version number or date shown on the guide pages read)
objective_ids:
- aip-2.5
lang: ja
title: アプリケーション統合のパターン：Step Functions、Bedrock Flows、セッション
summary: Step Functions の最適化された API で Bedrock を統合する方法、バージョンとエイリアスを使って Bedrock Flows を構築・デプロイする方法、セッションを使って複数ステップの状態を保存する方法について解説します。
origin: ai-draft
sources:
- url: https://docs.aws.amazon.com/step-functions/latest/dg/connect-bedrock.html
  title: Invoke and customize Amazon Bedrock models with Step Functions
  checked: 2026-12-06
  expect:
  - optimized integration
  - CreateModelCustomizationJob for Request Response
- url: https://docs.aws.amazon.com/bedrock/latest/userguide/flows.html
  title: Build an end-to-end generative AI workflow with Amazon Bedrock Flows
  checked: 2026-12-06
  expect:
  - immutable workflows
  - working draft of the flow
- url: https://docs.aws.amazon.com/bedrock/latest/userguide/sessions.html
  title: Store and retrieve conversation history and context with session management APIs
  checked: 2026-12-06
  expect:
  - session management APIs
  - BedrockSessionSaver class
- url: https://docs.aws.amazon.com/bedrock/latest/userguide/prompt-management-deploy.html
  title: Deploy a prompt to your application using versions in Prompt management
  checked: 2026-12-06
  expect:
  - draft version
  - snapshot of your prompt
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
ある金融オペレーションチームには、2 つの異なる生成 AI ワークフローが必要です。1 つ目は夜間のバッチパイプラインです。新しいラベル付きの届出書が届くとカスタムモデルをファインチューニングし、その後、入力と出力が 256 KiB を超える、数メガバイトのコンプライアンス PDF を要約します。2 つ目は、LangGraph で構築された対話型の顧客オンボーディングアシスタントです。これはプロンプトテンプレート、ナレッジベースの検索、カレンダーの招待をメールで送る Lambda 関数を連携させます。また、アドバイザーが数時間後に中断されたセッションを再開できるよう、会話のチェックポイントを保存します。あなたは、AWS Step Functions の最適化された統合をどこに当てはめるかを決め、Bedrock Flows と Prompt management のバージョンを安全にデプロイしてロールバックする方法を決め、さらに、Amazon Bedrock のセッション管理 API が、独自のデータベース基盤を構築せずに耐久性のあるワークフローの状態をどのように保存するかを決める必要があります。
:::

## 押さえておくべきこと

### Amazon Bedrock と AWS Step Functions の最適化された統合

AWS Step Functions は、2 つの Amazon Bedrock のオペレーション、`InvokeModel` と `CreateModelCustomizationJob` に対して、最適化されたサービス統合を提供します。これらの最適化された Task ステートを使うと、基本的な呼び出しのためにラッパーの Lambda 関数を書かなくても、ステートマシンがモデルの呼び出しとファインチューニングのジョブを直接オーケストレーションできます。

- **`InvokeModel`（`arn:aws:states:::bedrock:invokeModel`）。** テキスト、画像、エンベディングのモデルの推論を実行します。`ModelId` と、`Body`（最大 `256 KiB`）または `Input`（`{"S3Uri": "..."}`）のどちらか一方を必ず指定します。両方を指定することはできません。ペイロードが 256 KiB を超える場合は、`Input.S3Uri` 経由でプロンプトを渡します。`Input` を使うときに `ContentType` を省略すると、Step Functions は S3 オブジェクトのコンテンツタイプを採用します。同様に、`Output.S3Uri` を指定すると、モデルの応答が Amazon S3 に書き込まれ、インラインのステート出力はその S3 の場所への参照に置き換えられます。これにより、ステートの履歴を Step Functions のペイロード制限内に保てます。Step Functions は、`Body` のモデル固有の内容を検証しないことにも注意してください。
- **`CreateModelCustomizationJob` と `CreateModelCustomizationJob.sync`。** ベースモデルをカスタマイズするためのファインチューニングジョブを作成します。リクエスト・レスポンスのパターンには `CreateModelCustomizationJob` を、ジョブの実行（`.sync`）パターンには `CreateModelCustomizationJob.sync` を使います。後者は、学習が終わるまで Step Functions が自動的に待機します。

セキュリティのため、モデル ID が設計時に分かっている場合は、ステートマシンの IAM 実行ロールを、ワイルドカードではなく特定のモデル ARN に限定してください。`InvokeModel` のステートには、対象の `foundation-model` または `provisioned-model` の ARN に対する `bedrock:InvokeModel` が必要です。一方、`CreateModelCustomizationJob.sync` には、カスタマイズのサービスロールに対する `bedrock:GetModelCustomizationJob`、`bedrock:StopModelCustomizationJob`、`iam:PassRole` も必要です。

### Amazon Bedrock Flows と不変のデプロイ

Amazon Bedrock Flows を使うと、開発者はプロンプト、基盤モデル、ナレッジベース、AWS Lambda 関数を、視覚的またはプログラムによって連結し、エンドツーエンドの生成 AI ワークフローにできます。ノード間でデータを受け渡します。AWS のガイダンスに記載されている例には、ナレッジベースでチームの住所を照会し、Lambda ノードで招待を送信すること、ドキュメントやログからエラーをトラブルシュートすること、売上の指標をレポートに集計すること、データセットの取り込み失敗を要約することが含まれます。Flows は、非同期実行（`flow executions`）、ガードレール、対話型のやり取り、クロスアカウントの Lambda 呼び出しをサポートします。

Flows は、安全なロールアウトとロールバックのために設計された、厳格な 3 段階のデプロイのライフサイクルに従います。

1. **作成して準備する。** フロー名、説明、IAM の権限、基盤となるノードのリソース（Lambda 関数など）を定義し、ノードの出力を後続の入力に接続します。そして、反復テストで変更が反映されるように、作業用ドラフトを準備します。
2. **不変のバージョンを発行する。** テストが終わったら、バージョンを発行します。バージョンは、作成時点でのフロー定義の不変のスナップショットを保持します。
3. **エイリアス経由でデプロイする。** テスト済みのバージョンを指すエイリアスを作成し、そのエイリアスに対して `InvokeFlow` を呼び出すようにアプリケーションを構成します。新しいバージョンにアップグレードする場合や、前のバージョンに戻す場合は、アプリケーションコードを再デプロイせずに、エイリアスのルーティング設定を更新します。

Prompt management は、補完的なバージョン管理のモデルを使います。編集を保存すると、変更可能なドラフトバージョンが更新されます。発行すると、不変のバージョンのスナップショットが作成されるため、アプリケーションは設定を比較し、プロンプトのバージョンを安全に切り替えられます。

### Amazon Bedrock のセッション管理 API による状態の保存

Bedrock Agents は、`InvokeAgent` のエージェント固有の `sessionId` を通じて会話の文脈を自動的に追跡します。一方、LangGraph や LlamaIndex などのオープンソースフレームワークで構築されたアプリケーションでは、人間が介在する一時停止、複数ステップのワークフロー、障害をまたぐ耐久性のあるチェックポイントが必要になることがよくあります。Amazon Bedrock のセッション管理 API（プレビュー版）は、独自のデータベース層を構築したり拡張したりすることなく、マネージドな状態と文脈の永続化を提供します。セッションは、AWS マネジメントコンソールではなく、Bedrock API と AWS SDK を通じてのみ管理される点に注意してください。

セッションのライフサイクルには、4 つのオペレーションがあります。

1. **セッションを作成する**（`CreateSession`）。会話が始まったときに、セッション ID を受け取るか指定します。
2. **やり取りとチェックポイントを保存する**。`CreateInvocation` で関連するターンをグループ化し、`PutInvocationStep` で細かい粒度の状態のスナップショット（テキストと画像の両方に対応）を保存します。
3. **文脈を取得し、障害を調べる**。`GetSession`、`ListInvocations`、`GetInvocationStep` を使います。
4. **終了または削除する**。`EndSession`（コンテンツの読み取りは可能なまま、書き込みを凍結する）、または `DeleteSession`（セッションと保存されたすべてのデータを削除する）を使います。

LangGraph のアプリケーションでは、`BedrockSessionSaver` クラス（`langchain-aws` の `langgraph_checkpoint_aws.saver` から）が、これらの API の上に、LangGraph の `CheckpointSaver` を直接実装しています。アクセスは IAM で制御されます。データとメタデータは、既定では AWS マネージドキーによって暗号化されます。また、任意でカスタマー管理の AWS KMS キーによって暗号化することもできます（呼び出し元に KMS の権限が必要です）。次の 4 つのサービスクォータに注意してください。1 つのセッション内のすべてのインボケーションにまたがる最大 1,000 のインボケーションステップ、1 つのインボケーションステップあたり最大 50 MB、1 時間のアイドルセッションタイムアウト（`IdleSession Timeout`）、30 日の保持期間後の自動削除です。

### Flows、Step Functions、Lambda ノードの組み合わせ

Step Functions と Bedrock Flows のどちらを選ぶかは、統合の範囲によって決まります。Step Functions は、生成 AI のステップが、より広い AWS のインフラストラクチャのパイプラインの中にあるときに優れています。たとえば、学習後の検証の前に `CreateModelCustomizationJob.sync` を実行する場合や、256 KiB を超える S3 のペイロードを `InvokeModel` に渡す場合です。Bedrock Flows は、バージョン管理されエイリアスでルーティングされる `InvokeFlow` のエンドポイントの背後で、プロンプト、ナレッジベース、ガードレール、軽量の Lambda の接着ノード（たとえば、CRM のレコードの取得、招待の送信、リソースの更新など）を連鎖させるときに優れています。

## 実際の仕組み

夜間のバッチのコンプライアンスパイプラインでは、Step Functions の `Task` ステートを使い、Bedrock の最適化された `invokeModel` 統合で、`Input` と `Output` の両方を Amazon S3 の URI に向けます。これにより、256 KiB を超えるペイロードがステートの履歴を通過することはありません。

```json
{
  "Comment": "Batch compliance summarization via Bedrock S3 integration",
  "StartAt": "SummarizeFiling",
  "States": {
    "SummarizeFiling": {
      "Type": "Task",
      "Resource": "arn:aws:states:::bedrock:invokeModel",
      "Arguments": {
        "ModelId": "amazon.titan-text-express-v1",
        "ContentType": "application/json",
        "Accept": "application/json",
        "Input": {
          "S3Uri": "{% 's3://compliance-inputs-111122223333/' & $states.input.fileKey %}"
        },
        "Output": {
          "S3Uri": "{% 's3://compliance-outputs-111122223333/' & $states.input.outputKey %}"
        }
      },
      "End": true
    }
  }
}
```

このステートマシンには、スコープが限定された IAM ポリシーを組み合わせます。このポリシーは、`arn:aws:bedrock:us-east-1::foundation-model/amazon.titan-text-express-v1` に対する `bedrock:InvokeModel`（ワイルドカードを使わない）と、その 2 つのバケットに対する S3 の読み取りと書き込みの権限を付与します。LangGraph のオンボーディングアシスタントでは、`BedrockSessionSaver` をインスタンス化して、各ステップでチェックポイントを保存します。また、ナレッジベースと Lambda によるメール招待のステップには Bedrock Flow のエイリアスを呼び出します。これにより、プロンプトやフローの更新は、コードのデプロイではなく、エイリアスのルーティングの変更によってロールアウトされます。

### 統合と状態の選択肢の比較

| 仕組み | 主な用途 | 状態またはペイロードの扱い | デプロイとライフサイクル |
|---|---|---|---|
| Step Functions の `bedrock:invokeModel` | インフラストラクチャのワークフローと大規模なバッチのペイロード | `Body` は最大 256 KiB。または `Input`/`Output` の `S3Uri` 経由の S3 | ステートマシンのバージョンと IAM の実行ロール |
| Step Functions の `CreateModelCustomizationJob.sync` | 自動化されたモデルのファインチューニングパイプライン | 次のステートに進む前に、ジョブの完了を待つ | `GetModelCustomizationJob`、`StopModelCustomizationJob`、`iam:PassRole` が必要 |
| Amazon Bedrock Flows | プロンプト、ナレッジベース、基盤モデル、Lambda ノードの連鎖 | 連結されたグラフのノード間でデータを受け渡す | 作業用ドラフト → 不変のバージョン → エイリアスによるルーティング（`InvokeFlow`） |
| Prompt management のバージョン | プロンプトテンプレートの再利用と管理 | 変更可能なドラフトと、不変のバージョンのスナップショット | アプリや Flows からプロンプトの ARN とバージョンを参照する |
| Bedrock のセッション管理 API | LangGraph や LlamaIndex の永続的な状態 | 最大 1,000 ステップ（各 50 MB）、1 時間のアイドル、30 日の保持 | API と SDK のみ（コンソールなし）。`EndSession` は書き込みを凍結する |

:::predict 証拠: チームには再現可能なプロンプト作成手順が必要ですが、現在のプロンプトはコンソールで直接編集され、アプリケーションのリリースなしに本番の動作が変わりました。チームは何を変更すべきですか。
プロンプトをバージョン control で管理し、アプリケーションが承認済みのプロンプトバージョンを参照するようにします。変更したバージョンを代表的な入力でテストしてから昇格し、ロールバック用に以前のバージョンも保持します。これにより、レビュー担当者が変更範囲を把握でき、プロンプトの反復作業を記録のないコンソール編集から切り離せます。
:::

```oca-lab
{
  "id": "prompt-release",
  "type": "branch",
  "title": "プロンプトの変更をレビューする",
  "start": "first",
  "nodes": {
    "first": {
      "prompt": "サポートチームがコンソールで Bedrock プロンプトを変更しました。本番で使う前に、どのリリース手順を実施すべきですか。",
      "choices": [
        {
          "label": "バージョン管理された候補を代表的なサポート依頼と比較し、承認されたバージョンを昇格します。",
          "verdict": "best",
          "outcome": "レビュー担当者は昇格前に変更内容と結果を確認できます。",
          "explain": "バージョン管理された候補により、レビューとロールバックの基準点が明確になります。",
          "next": "second"
        },
        {
          "label": "下書きをすぐ本番に適用し、顧客の反応を見ます。",
          "verdict": "avoid",
          "outcome": "未レビューの動作が先に顧客へ届きます。",
          "explain": "下書きは管理されたリリース判断なしに変更される可能性があります。"
        }
      ]
    },
    "second": {
      "prompt": "プロンプト候補が初回レビューに合格しました。リリース責任者は次に何をすべきですか。",
      "choices": [
        {
          "label": "レビュー済みバージョンを昇格し、ロールバック用に以前のバージョンを保持します。",
          "verdict": "best",
          "outcome": "リリースには承認済みの適用先と復旧手段があります。",
          "explain": "昇格はレビュー後に行い、以前のバージョンは復旧に役立ちます。",
          "next": ""
        },
        {
          "label": "展開前に以前のバージョンを削除します。",
          "verdict": "avoid",
          "outcome": "ロールバックの適用先が利用できなくなります。",
          "explain": "既知のバージョンを保持すれば、本番での regression から復旧しやすくなります。"
        }
      ]
    }
  }
}
```

:::warning よくある落とし穴
- **Step Functions の `InvokeModel` に `Body` と `Input` の両方を渡すこと。** 最適化された統合では、どちらか一方しか許可されず、両方は許可されません。ペイロードが 256 KiB を超える場合は、必ず `Input.S3Uri` を使ってください。
- **Step Functions が `Body` の内容を検証することを期待すること。** Step Functions は、モデル固有のパラメータを検証せずに `Body` を Bedrock にそのまま渡すため、不正な形式のペイロードは呼び出し時に失敗します。
- **本番で Bedrock Flow の作業用ドラフトを呼び出すこと。** 必ず不変のバージョンを発行し、エイリアスをそのバージョンに向けてください。そうすれば、エイリアスのルーティング設定を切り替えることで、アップグレードやロールバックができます。
- **Bedrock のセッションを AWS マネジメントコンソールで探すこと。** セッション管理 API は、Bedrock API と AWS SDK（または `BedrockSessionSaver`）を通じてのみ利用できます。コンソールでは利用できません。
- **`EndSession` と `DeleteSession` を混同すること。** `EndSession` は、監査やデバッグのために履歴を読めるまま、新しい書き込みを防ぎます。一方、`DeleteSession` は、セッションとそのすべてのデータを削除します。
- **Step Functions のワイルドカードを含むポリシーで `bedrock-runtime` を見落とすこと。** コンソールが自動生成するポリシーは便利ですが、本番のステートマシンでは、`bedrock:InvokeModel` を明示的なモデル ARN にスコープするべきです。
:::

:::exam-lens 試験のポイント
- Step Functions の 2 つの最適化された Bedrock 統合（`InvokeModel` の、256 KiB の `Body` 版と `Input`/`Output` の `S3Uri` 版、および `CreateModelCustomizationJob` と `.sync`）と、それぞれに必要な IAM アクションを理解する。
- Bedrock Flows と Prompt management のライフサイクルを理解する。変更可能な作業用ドラフト、不変の発行済みバージョンのスナップショット、そして `InvokeFlow` のアップグレードとロールバックのためのエイリアスによるルーティングです。
- セッション管理 API のワークフロー（`CreateSession`、`CreateInvocation`、`PutInvocationStep`、`GetSession`、`ListInvocations`、`GetInvocationStep`、`EndSession`、`DeleteSession`）と、そのクォータ（1,000 ステップ、ステップごと 50 MB、1 時間のアイドルタイムアウト、30 日の保持）を理解する。
- LangGraph 向けの `BedrockSessionSaver` と、Bedrock Agents（`InvokeAgent`）内での自動的な `sessionId` の管理の違いを理解する。
:::

## まとめ

- Step Functions の最適化された Bedrock 統合を使うと、より広い AWS のパイプラインの中で、`InvokeModel`（256 KiB を超える場合は S3 にオフロード）と `.sync` のファインチューニングジョブをオーケストレーションできます。
- Bedrock Flows を使うと、プロンプト、FM、ナレッジベース、Lambda ノードを接続できます。不変のバージョンをエイリアスの背後にデプロイすることで、コードの変更なしにロールバックできます。
- Prompt management のドラフトは反復作業に、不変のバージョンのスナップショットは本番の安定性に使います。
- Bedrock のセッション管理 API（または LangGraph の `BedrockSessionSaver`）を使うと、IAM によるアクセス制御と KMS による暗号化の下で、複数ステップのテキストと画像のチェックポイントを保存できます。
- セッションの制限を守ってください。1,000 ステップ、ステップごと 50 MB、1 時間のアイドルタイムアウト、30 日後の自動削除です。
