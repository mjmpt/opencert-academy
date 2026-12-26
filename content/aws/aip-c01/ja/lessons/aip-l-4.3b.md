---
id: aip-l-4.3b
exam: aip-c01
exam_version: exam guide AIP-C01 (no version number or date shown on the guide pages read)
objective_ids:
- aip-4.3
lang: ja
title: 'エージェントの観測: CloudWatch メトリクス、AgentCore のテレメトリ、トレース、EventBridge'
summary: Amazon Bedrock Agents の CloudWatch メトリクス、InvokeAgent のトレース、Amazon Bedrock AgentCore の OpenTelemetry テレメトリ、EventBridge のジョブイベントを使って、エージェントを観測しデバッグする方法を解説します。
origin: ai-draft
sources:
- url: https://docs.aws.amazon.com/bedrock/latest/userguide/monitoring-agents-cw-metrics.html
  title: Monitor Amazon Bedrock Agents using CloudWatch Metrics
  checked: 2026-12-06
  expect:
  - Time-to-first-token metric
  - Amazon Bedrock Agents
- url: https://docs.aws.amazon.com/bedrock/latest/userguide/agents-test.html
  title: Test and troubleshoot agent behavior
  checked: 2026-12-06
  expect:
  - calling PrepareAgent
  - working draft
- url: https://docs.aws.amazon.com/bedrock-agentcore/latest/devguide/observability.html
  title: Observability, audit logging, and tracing for your agents
  checked: 2026-12-06
  expect:
  - AgentCore Observability
  - CloudTrail data event logging
- url: https://docs.aws.amazon.com/bedrock/latest/userguide/monitoring-eventbridge.html
  title: Monitor Amazon Bedrock job state changes using Amazon EventBridge
  checked: 2026-12-06
  expect:
  - Model customization jobs
  - Batch inference jobs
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
社内の IT サービスデスクは、ナレッジベースでチケットの履歴を検索し、アクショングループを通じて修復用の API を起動する、複数ステップのエージェントを運用しています。一部のリクエストが通常の 3 倍の時間がかかったり、ワークフローの途中で停止したりするとユーザーが報告していますが、チームは CloudWatch でエージェントのメトリクスを確認できていません。並行して、同じチームは夜間のバッチ推論とモデルカスタマイズのジョブを実行しており、オーケストレーションの Lambda は数秒ごとに `GetModelInvocationJob` をポーリングするため、API のレート制限に何度も達しています。欠けているエージェントのメトリクスを修正し、トレースでエージェントの推論を一歩ずつ確認し、AgentCore のワークロードの可観測性を揃え、ジョブのポーリングを EventBridge に置き換える必要があります。
:::

## 押さえておくべきこと

### Amazon Bedrock Agents の CloudWatch メトリクス

Amazon Bedrock Agents は、ランタイムのメトリクスを `AWS/Bedrock/Agents` 名前空間の下で公開します。主要なメトリクスは 2 つのグループに分かれます。

- **エージェントのリクエストメトリクス。** `InvocationCount`、`TotalTime`（サーバーの処理時間（ミリ秒））、`TTFT`（最初のトークンまでの時間（ミリ秒）。`invokeAgent` または `invokeInlineAgent` でストリーミングが有効な場合に発行されます）、`InvocationThrottles`、`InvocationClientErrors`、`InvocationServerErrors` です。
- **基盤となる FM のメトリクス。** `ModelLatency`、`ModelInvocationCount`、`ModelInvocationThrottles`、`ModelInvocationClientErrors`、`ModelInvocationServerErrors`、`InputTokenCount`、`outputTokenCount` です。`TotalTime` と `ModelLatency` を分けて見ることで、遅延が基盤モデルの内部で起きているのか、オーケストレーション、アクショングループ、ナレッジベースの呼び出しの内部で起きているのかが分かります。

これらのメトリクスは、3 つのディメンションの組み合わせで切り分けられます。`Operation`（`InvokeAgent`、`InvokeInlineAgent`）、`Operation, ModelId`、`Operation, AgentAliasArn, ModelId` です。メトリクスが CloudWatch に現れない場合は、エージェントの IAM サービスロールを確認してください。ロールには、`cloudwatch:namespace` を `AWS/Bedrock/Agents` に制限する文字列条件付きで、`cloudwatch:PutMetricData` の権限が必要です。また、スロットリングされたリクエストやその他の呼び出しエラーは、`InvocationCount` とエラーの系列では、呼び出しやエラーとして数えられないことにも注意してください。CloudWatch が収集したデータをサービス改善に使わないようにしたい組織は、AI サービスのオプトアウトポリシーを設定できます。

### エージェントのテストとオーケストレーションのトレースの読み方

既存の Amazon Bedrock Agents を保守する場合（AWS は、既存ユーザー向けの Amazon Bedrock Agents Classic をメンテナンスモードにし、新しいコードで定義するエージェントには Amazon Bedrock AgentCore と組み合わせた Strands Agents SDK を推奨しています）、変更は作業用ドラフト（`DRAFT` バージョン）に保存されます。コンソールまたは API から編集をテストする前に、`PrepareAgent` を呼び出して（またはコンソールで Prepare を選択して）作業用ドラフトをパッケージ化し、`GetAgent` で `preparedAt` を確認して、テストが最新の設定を反映していることを検証する必要があります。

プログラムからテストするには、AWS SDK 経由で `InvokeAgent` を呼び出します（AWS CLI は `InvokeAgent` をサポートしていません）。その際、`agentId`、`agentAliasId`（`DRAFT` バージョンを対象にするには `TSTALIASID` を使うか、静的なスナップショットのバージョンを指す本番のエイリアスを使います）、`sessionId`（英数字 2 から 100 文字）、`inputText` を渡します。`enableTrace` を `True` に設定すると、レスポンスのイベントストリームに、プロンプト、推論の設定、オーケストレーションの推論、アクショングループの呼び出し、ナレッジベースの検索を示す、ステップごとの `trace` オブジェクトが返されます。

デバッグを支援する `InvokeAgent` の仕組みは、さらに 2 つあります。

- **ストリーミングとガードレール。** `streamFinalResponse` を `True` に設定した `streamingConfigurations` を渡すと、`chunk` イベント（`bytes` と、ナレッジベースが検索された場合の `citations`）がストリーミングされます。ガードレールがアタッチされている場合、ストリーミングされた出力はガードレールの文字の区切り（デフォルトでは 50 文字）単位で届き、エージェントの実行ロールには `bedrock:InvokeModelWithResponseStream` が必要です。
- **Return of control とコンポーネントの分離。** アクショングループが Lambda のエグゼキューターの代わりに return of control を使う場合、`InvokeAgent` は `returnControl` の中に `ReturnControlPayload` を返します。これには `invocationId` と `invocationInputs`（`ApiInvocationInput` または `FunctionInvocationInput`）が含まれ、予測されたパラメーターを直接テストできます。作業用ドラフトでは、個々のアクショングループやナレッジベースを `Enabled` と `Disabled` の間で切り替え（その後に再度 prepare）、不具合のある連携を切り分けることもできます。

### Amazon Bedrock AgentCore の可観測性と監査ログ

Amazon Bedrock AgentCore 上で構築およびデプロイされたエージェントでは、可観測性は 3 つの柱にまたがります。

- **トレースとテレメトリ。** AgentCore Observability は、エージェントの実行経路のすべてのステップを可視化し、中間の出力を監査して、ボトルネックや障害を特定できるようにします。テレメトリは標準化された OpenTelemetry（OTEL）互換の形式で出力されるため、既存の可観測性のスタックときれいに統合できます。
- **メトリクスと監視。** AgentCore はデフォルトで、エージェント、ゲートウェイのリソース、メモリのリソースについて、組み込みのメトリクス（セッション数、レイテンシー、期間、トークン使用量、エラー率）を、メタデータのタグ付けとフィルタリングとともに出力します。メモリのリソースは、有効にするとスパンとログのデータも出力でき、エージェントのコードにはカスタムのスパンメトリクスとログを計装できます。すべてのメトリクス、スパン、ログは Amazon CloudWatch に保存され、AgentCore の可観測性ページ、CloudWatch コンソール（トレースの可視化とエラーの内訳を備えたエージェントランタイムの可観測性ダッシュボードを含む）、AWS CLI、または SDK から参照できます。
- **監査ログ。** AWS CloudTrail は、サポートされている AgentCore の機能、具体的には AgentCore Gateway（任意の CloudTrail データイベントのログを含む）と Agent Registry について、サービス API の活動を記録し、誰がいつ各アクションを呼び出したかを記録します。

### Amazon EventBridge によるイベント駆動の監視

CloudWatch のメトリクスとトレースは同期的なエージェントの呼び出しを対象とします。一方、**モデルカスタマイズジョブ**や**バッチ推論ジョブ**などの非同期の Bedrock ジョブは、ベストエフォートでほぼリアルタイムに、ステートの変更イベントを Amazon EventBridge に発行します。EventBridge を通じて AWS のサービスイベントを受信しても、イベントの料金は発生せず、`GetModelCustomizationJob` と `GetModelInvocationJob` に対するポーリングのループもなくなります。これにより、API のレート制限によるスロットリングを防ぎ、不要なコンピュートのオーバーヘッドを減らせます。EventBridge のルールは、ジョブの完了または失敗の通知を、アラート、評価のトリガー、後処理の関数などの後続のワークフローに直接ルーティングできます。

| 可観測性のツール | 対象のワークロード | 取得されるデータ | 主な利点 |
|---|---|---|---|
| `AWS/Bedrock/Agents` のメトリクス | Bedrock Agents（`InvokeAgent`、`InvokeInlineAgent`） | `InvocationCount`、`TotalTime`、`TTFT`、`ModelLatency`、トークン数 | FM のレイテンシーとエージェントのオーケストレーションのオーバーヘッドを分ける |
| `InvokeAgent` のトレースストリーム | Bedrock Agents のテストとデバッグ | ステップごとの `trace` イベント、`citations`、`returnControl` のペイロード | 不適切な推論、プロンプト、アクショングループの入力を特定する |
| AgentCore Observability | AgentCore のエージェント、ゲートウェイ、メモリ | OpenTelemetry のスパン、組み込みのメトリクス、ログ、ランタイムのダッシュボード | 標準化された OTEL のトレースと、豊富なメタデータによるフィルタリング |
| AWS CloudTrail（AgentCore） | AgentCore Gateway と Agent Registry | 管理およびゲートウェイのデータイベントの API 監査ログ | 誰がいつゲートウェイまたはレジストリの API を呼び出したかを追跡する |
| Amazon EventBridge | モデルカスタマイズジョブとバッチ推論ジョブ | ほぼリアルタイムのジョブのステート変更イベント | `Get*` のポーリングを取り除き、API のレート制限を防ぐ |

## 実際の仕組み

チームはまず、欠けていた `cloudwatch:PutMetricData` の権限（条件 `"cloudwatch:namespace": "AWS/Bedrock/Agents"` で範囲を限定）をエージェントの IAM サービスロールに追加し、`InvocationCount`、`TotalTime`、`ModelLatency` が CloudWatch に現れ始めるようにします。次に、作業用ドラフトを prepare し、`preparedAt` を検証し、`enableTrace=True` とストリーミングを有効にした状態で `TSTALIASID` に対して `invoke_agent` を呼び出し、すべての推論ステップとツールの呼び出しを検査する、自動化された診断スクリプトを実行します。

```python
import time
import boto3

agent_mgmt = boto3.client("bedrock-agent", region_name="us-east-1")
agent_rt = boto3.client("bedrock-agent-runtime", region_name="us-east-1")

agent_id = "my-agent-id"
prep = agent_mgmt.prepare_agent(agentId=agent_id)
agent_info = agent_mgmt.get_agent(agentId=agent_id)
print("Prepared at:", agent_info["agent"]["preparedAt"])

time.sleep(2)

response = agent_rt.invoke_agent(
    agentId=agent_id,
    agentAliasId="TSTALIASID",
    sessionId="diagSession001",
    inputText="Check open tickets for order 1042 and explain next steps.",
    enableTrace=True,
    streamingConfigurations={"streamFinalResponse": True},
)

for event in response["completion"]:
    if "trace" in event:
        print("TRACE:", event["trace"])
    if "chunk" in event:
        text = event["chunk"]["bytes"].decode("utf-8")
        print("CHUNK:", text)
    if "returnControl" in event:
        print("RETURN_CONTROL:", event["returnControl"])
```

トレースの出力から、エージェントは修復のアクショングループを呼び出す前に、ナレッジベースを 2 回呼び出していることが分かり、それが `TotalTime` が `ModelLatency` を上回る理由を説明します。最後に、夜間のバッチ推論ジョブのポーリングのループを取り除くため、チームは Bedrock のバッチ推論ジョブのステート変更を監視する EventBridge のルールを構成し、ジョブが終了したときに後続の通知が自動的に発火するようにします。

:::predict エージェントのリクエストでは `TotalTime` が長く、`ModelLatency` はかなり短い値です。トレースには、アクショングループの前にナレッジベース呼び出しが二回記録されています。オペレーターはまずどこを調べるべきですか？
トレースでナレッジベース呼び出しと、その間に行われたオーケストレーションの各処理を調べてください。`TotalTime` と `ModelLatency` の差はモデル推論以外にかかった時間を示しており、記録された呼び出しから遅延の測定箇所を具体的に絞り込めます。
:::

```oca-lab
{
  "id": "aip-c01-agent-trace-review-001",
  "type": "branch",
  "title": "エージェントのリクエストで遅延箇所を特定する",
  "start": "first",
  "nodes": {
    "first": {
      "prompt": "CloudWatch では TotalTime が急増していますが、ModelLatency は安定しています。モデルを変更する前に、オペレーターはどの証拠を集めるべきですか？",
      "choices": [
        {
          "label": "合計時間だけを根拠に、より高速なモデルを選ぶ。",
          "verdict": "avoid",
          "outcome": "変更後も遅延が続く可能性がある。",
          "explain": "推論メトリクスは安定しています。合計時間にはモデルの外で行われる処理も含まれます。"
        },
        {
          "label": "影響を受けた時間帯について、遅いリクエストと通常のリクエストのトレースを比較する。",
          "verdict": "best",
          "outcome": "推論の前後にある処理の所要時間を測定できる。",
          "explain": "差には検索やアクショングループの処理が含まれることがあります。トレースを使うと、どの処理が変化したかを切り分けられます。",
          "next": "second"
        }
      ]
    },
    "second": {
      "prompt": "遅いトレースでは、ほとんどの時間を在庫アクショングループの待機に費やしています。原因を絞るには何を確認すべきですか？",
      "choices": [
        {
          "label": "影響を受けたアクション呼び出しを在庫サービスのログと照合し、通常の呼び出しと所要時間を比較する。",
          "verdict": "best",
          "outcome": "依存サービスの担当者は、調査すべき具体的な時間帯と処理を把握できる。",
          "explain": "同じリクエストを照合すると、在庫処理の遅さとオーケストレーション内の別の遅延を区別できます。"
        },
        {
          "label": "ナレッジベースから取得するパッセージ数を増やす。",
          "verdict": "avoid",
          "outcome": "在庫の待機時間を調査できないままである。",
          "explain": "これらのトレースでは検索は速やかに完了しています。パッセージを増やしても、関係のない処理が変わるだけです。"
        }
      ]
    }
  }
}
```

:::warning よくある落とし穴
- **`PrepareAgent` を呼び出さずにエージェントのドラフトをテストすること。** 指示、アクショングループ、ナレッジベースへの編集は、エージェントを prepare して `preparedAt` を検証するまで、`TSTALIASID` で有効になりません。
- **AWS CLI から `InvokeAgent` を実行しようとすること。** AWS CLI は `InvokeAgent` をサポートしていません。AWS SDK（`boto3` など）または Amazon Bedrock コンソールのテストウィンドウを使ってください。
- **エージェントのサービスロールで `cloudwatch:PutMetricData` を省略すること。** `AWS/Bedrock/Agents` で条件付けされたこの権限がないと、エージェントのランタイムのメトリクスが CloudWatch に表示されません。
- **ストリーミングを有効にするときに `bedrock:InvokeModelWithResponseStream` を見落とすこと。** ストリーミングを有効にして作成されたエージェントは、エージェントの実行ロールにストリーム呼び出しの権限が必要です。
- **`GetModelInvocationJob` や `GetModelCustomizationJob` をタイトなループでポーリングすること。** ポーリングはコンピュートを浪費し、API のレート制限を引き起こします。代わりに EventBridge のステート変更ルールを使ってください。
:::

:::exam-lens 試験のポイント
- `AWS/Bedrock/Agents` で `TotalTime` と `ModelLatency` を比較し、ストリーミングが有効なときの `TTFT` を確認することで、エージェントのボトルネックを切り分ける方法を把握してください。
- `PrepareAgent` + `GetAgent`（`preparedAt`）+ `InvokeAgent`（`TSTALIASID`、`enableTrace`、`returnControl`）のワークフローと、AWS CLI の制限を覚えてください。
- AgentCore Observability の 3 つの柱（OTEL 互換のトレース、エージェント、ゲートウェイ、メモリ向けの CloudWatch のメトリクスとダッシュボード、AgentCore Gateway と Agent Registry 向けの CloudTrail による監査）を理解してください。
- EventBridge が、`Get*` のポーリングなしで、Amazon Bedrock のモデルカスタマイズジョブとバッチ推論ジョブをほぼリアルタイムに監視することを把握してください。
:::

## まとめ

- `AWS/Bedrock/Agents` のメトリクスは、`Operation`、`ModelId`、`AgentAliasArn` のディメンションにわたって、エージェントの呼び出し、`TotalTime`、`TTFT`、`ModelLatency`、スロットリング、トークン数を追跡します。
- `enableTrace=True` を指定した `InvokeAgent` によるテストは、`PrepareAgent` が `DRAFT` をパッケージ化した後に、ステップごとのオーケストレーションのトレース、ナレッジベースの引用、`ReturnControlPayload` の予測を明らかにします。
- Amazon Bedrock AgentCore は、OpenTelemetry 互換のトレース、CloudWatch のメトリクスとランタイムのダッシュボード、そして Gateway と Registry の API 向けの CloudTrail の監査ログを出力します。
- Amazon EventBridge は、モデルカスタマイズジョブとバッチ推論ジョブのほぼリアルタイムのステート変更イベントを配信し、レート制限のあるポーリングを取り除きます。
