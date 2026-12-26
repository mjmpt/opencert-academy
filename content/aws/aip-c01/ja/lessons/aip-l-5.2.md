---
id: aip-l-5.2
exam: aip-c01
exam_version: exam guide AIP-C01 (no version number or date shown on the guide pages read)
objective_ids:
- aip-5.2
lang: ja
title: API エラー、クォータ、エージェントのトレース、ファインチューニングジョブのトラブルシューティング
summary: Amazon Bedrock の API ステータスコード、クォータによるスロットリングと一時的な容量制限の違い、VPC のアイドル接続の切断、エージェントのオーケストレーションのトレース、ファインチューニングの失敗を診断する方法を解説します。
origin: ai-draft
sources:
- url: https://docs.aws.amazon.com/bedrock/latest/userguide/troubleshooting-api-error-codes.html
  title: Troubleshooting Amazon Bedrock API Error Codes
  checked: 2026-12-06
  expect:
  - transient capacity error
  - fixed idle connection timeout
- url: https://docs.aws.amazon.com/bedrock/latest/userguide/quotas.html
  title: Quotas for Amazon Bedrock
  checked: 2026-12-06
  expect:
  - throttled by requests per minute
  - per-model quota allocations
- url: https://docs.aws.amazon.com/bedrock/latest/userguide/agents-test.html
  title: Test and troubleshoot agent behavior
  checked: 2026-12-06
  expect:
  - PrepareAgent request
  - step-by-step reasoning process
- url: https://docs.aws.amazon.com/bedrock/latest/userguide/fine-tuning-troubleshooting.html
  title: Troubleshooting model customization issues
  checked: 2026-12-06
  expect:
  - conform to JSONL format
  - s3:PutObject permissions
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
Amazon Bedrock 上で稼働している本番のサポートアシスタントが、朝のピーク時のトラフィック中に失敗し始めました。NAT Gateway を経由して外部に出る Amazon EKS のポッドは、HTTP 429、503、529 のエラーを報告しており、アイドル状態の後の最初のリクエストでは 70 秒のコールドスタートの遅延も発生しています。同じ週に、ある開発者がエージェントの指示とアクショングループを作業用ドラフトで更新しましたが、テストの呼び出しは依然として以前の構成のように振る舞います。一方、夜間のモデルカスタマイズジョブは、トレーニングが始まる前の検証で失敗しています。アカウントのクォータの上限と一時的な容量エラーを切り分け、アイドル接続の切断を修正し、エージェントのオーケストレーションの手順をトレースし、ファインチューニングのエラーを特定する必要があります。
:::

## 押さえておくべきこと

### クォータによるスロットリングと一時的な容量エラーの区別

すべてのレートエラーや可用性エラーがアカウントのクォータの上限を示しているわけではありません。Amazon Bedrock は異なる HTTP ステータスコードを使うため、エラーハンドラーはアカウントの上限とサービス全体の需要の急増を区別できます。

- **ThrottlingException（HTTP 429）。** リクエストが、Amazon Bedrock に対するアカウントのクォータを超えました。Amazon Bedrock のサービスクォータのコンソールで、割り当てられた上限を確認してください。指数バックオフとランダムなジッターを使ってリトライします。予測可能で持続的なスループットが必要な場合は、モデルがサポートしている場合に Reserved 階層または Provisioned Throughput を検討するか、アカウントマネージャーまたは AWS Support を通じてクォータの引き上げをリクエストしてください。
- **ServiceUnavailable（HTTP 503）。** サービスが一時的に高い需要または容量の制約を経験しており、これはアカウントのクォータやレート制限が原因ではありません。指数バックオフとランダムなジッターを使ってリトライし、AWS Service Health Dashboard を確認し、問題が続く場合はリージョンを切り替え、クロスリージョン推論を有効にするか、安定した容量のために Reserved 階層または Provisioned Throughput を使ってください。
- **overloaded_error（HTTP 529）。** モデルに一時的に提供容量が不足しています。503 と同様に、これはアカウントのクォータによる拒否ではなく、一時的な容量エラーです。指数バックオフとランダムなジッターを使ってリトライし、存在する場合は `Retry-After` ヘッダーを尊重し、複数のクライアントからの同期したリトライを避け、サポートされている場合はクロスリージョン推論でトラフィックをルーティングしてください。

クォータがどのように適用されるかを理解しておくと、見当違いのクォータ引き上げリクエストを防げます。モデルの推論はトークン使用量のクォータによって管理されており、一部のモデルでは、より高いレートでトークンを消費します。埋め込みモデルは例外です。これらは、1 分あたりのトークン数（TPM）ではなく、1 分あたりのリクエスト数（RPM）によってスロットリングされるため、埋め込みの容量計画と引き上げリクエストは RPM を対象にする必要があります。さらに、`bedrock-runtime` と `bedrock-mantle` のエンドポイントは、モデルごとのクォータの割り当てを別々に管理します。そのため、同じ基盤のモデルであっても、一方のエンドポイントへのトラフィックが、もう一方のエンドポイントのクォータを消費することはありません。最後に、アカウントに割り当てられるデフォルトのクォータは、リージョンの要因、アカウントの年数、利用履歴、支払い履歴、不正利用、承認された引き上げによって、AWS General Reference に記載されている値より低いことがあります。クォータの引き上げは自動的には付与されないため、まず Service Quotas で有効なアカウントの上限を確認してください。

### 認証、検証、モデルアクセスのエラーコード

クライアント側と構成のエラーは、通常 HTTP 400、403、404 を返し、リトライだけでは解決しません。

- **IAM と署名の失敗。** `AccessDeniedException`（HTTP 403）は、IAM の権限が不足しているか、一時的なセキュリティ認証情報が期限切れであることを示します。`NotAuthorized`（HTTP 400）は、権限の欠如、壊れたロールの信頼関係、または制限的な組織のポリシーやサービスコントロールポリシーを示します。`InvalidClientTokenId`（HTTP 403）は、X.509 証明書またはアクセスキー ID が AWS の記録に存在しないことを意味します。多くの場合、キーをローテーションした後に起こります。`IncompleteSignature`（HTTP 400）は、古い AWS SDK、誤って構成された認証情報、または手動の署名の誤りを示します。`RequestExpired`（HTTP 400）は、タイムスタンプがずれたときに起こり、タイムゾーンをまたいだ時刻の同期が必要です。
- **モデルアクセスと Marketplace のエラー。** `FTUFormNotFilled`（HTTP 404）は、アカウントに対して Anthropic のユースケースの詳細フォームが提出されていない場合に起こります。`MPAgreementBeingCreated`（HTTP 403）は、AWS Marketplace のサブスクリプションがまだ処理中であることを意味し、15 分後にリトライすべきです。`AWS Marketplace Agreement Pending after 15 minutes`（HTTP 403）の場合は、15 分ごとにリトライするか、AWS Support Center に問い合わせる必要があります。`AWS Marketplace Agreement Failed within 15 minutes`（HTTP 403）は、根本的な原因を修正する必要があります。一般的な原因は、無効な支払い手段または地理的な位置の制限です。
- **リクエストとリソースのエラー。** `InvalidAction`（HTTP 400）は、操作名のスペルミス、または古い SDK や CLI を示します。`ValidationError`（HTTP 400）は、必須のパラメーターがないか、値が許可されたルールの範囲外であることを意味します。`ResourceNotFound`（HTTP 404）は、無効なモデル ID またはエンドポイント名を示します。`ListFoundationModels` でローカルのカタログを維持し、代替モデルへのフォールバックの経路を構築してください。`InternalFailure`（HTTP 500）はサーバーエラーを反映しており、指数バックオフとランダムなジッターで処理します。

### アイドル状態または長時間実行される呼び出しでの接続タイムアウトの解決

Amazon EKS、Amazon ECS、Amazon EC2 上で、NAT Gateway、インターフェース VPC エンドポイント、または Network Load Balancer の背後で稼働するアプリケーションは、アイドル期間の後に、接続のリセットや 70 秒を超えるコールドスタートの遅延に悩まされることがよくあります。これらのネットワークの経路は、350 秒の固定のアイドル接続タイムアウトを強制し、クライアントに通知することなく、アイドル状態の TCP 接続を黙って切断します。プールされた接続が再利用されると、クライアントはソケットを再確立する前に、OS レベルの TCP のリトライを待って停止します。

この問題を解決するには、2 つの設定を一緒に機能させる必要があります。どちらか一方だけでは失敗するためです。

1. `bedrock-runtime` クライアントを構築するときに、`botocore.config` の `Config(tcp_keepalive=True)` を渡して、SDK クライアントで TCP のキープアライブを有効にします。
2. Linux カーネルのキープアライブのタイマー（`net.ipv4.tcp_keepalive_time`）を、デフォルトの 7200 秒（2 時間）から、350 秒より十分に短い値（例えば 45 秒）に下げます。設定には `sysctl -w net.ipv4.tcp_keepalive_time=45` を使います。

`sysctl` の設定は、EKS と ECS では、ポッドまたはタスクの `securityContext`、init コンテナ、またはカスタムのノード AMI に適用します。EC2 では `/etc/sysctl.d/` の下に永続化してください。

### エージェントのテストとオーケストレーションのトレースの確認

Amazon Bedrock Agents（現在の Amazon Bedrock Agents Classic）は、新規のサインアップを受け付けなくなりました。既存のユーザーは引き続き利用できますが、コードで定義するエージェントには、Amazon Bedrock AgentCore と組み合わせた Strands Agents SDK が使われています。Agents Classic では、編集は作業用ドラフト（`DRAFT` バージョン）に適用されます。作業用ドラフトを変更するたびに、テストの前に、コンソールで **Prepare** を選択するか、ビルド時のエンドポイントで `PrepareAgent` を呼び出して、変更をパッケージ化する必要があります。テストが古いパッケージではなく最新のドラフトを対象にしていることを検証するには、常にコンソールの `Last prepared time` または `GetAgent` が返す `preparedAt` のタイムスタンプを確認してください。

AWS CLI は `InvokeAgent` をサポートしていない点に注意してください。`agentId`、`agentAliasId`（`DRAFT` には `TSTALIASID`、または静的なバージョンのエイリアス）、`sessionId`（英数字 2 から 100 文字）、`inputText` を指定して、コンソールのテストウィンドウか、SDK の呼び出しを使ってください。2025 年 3 月 31 日以降にコンソールで作成されたエージェントでは、ストリーミングがデフォルトで有効になっているため、エージェントの実行ロールには `bedrock:InvokeModelWithResponseStream` が必要です。

動作の問題をデバッグするには、`InvokeAgent` で `enableTrace=True` を渡すか、コンソールで **Show trace** を選択します。トレースは、エージェントのステップごとの推論のプロセス、プロンプト、推論の設定、ナレッジベースの引用、アクショングループの呼び出しをストリーミングします。個々のアクショングループやナレッジベースを `Enabled` と `Disabled` の間で切り替え、エージェントを再度 prepare し、テストを再実行することで、障害を切り分けられます。アクショングループが Lambda 関数ではなく return of control を使う場合、`InvokeAgent` は、`invocationId` と `invocationInputs`（`ApiInvocationInput` または `FunctionInvocationInput`）を含む `ReturnControlPayload` を返すため、テスト中にモックの出力を提供できます。

### モデルカスタマイズとファインチューニングの失敗の診断

ファインチューニングのジョブは、トレーニングが実行される前の S3 へのアクセスの確認やデータセットの解析の段階で、よく失敗します。まず、権限とリージョンの整合性を確認してください。S3 バケットはカスタマイズジョブと同じリージョンにある必要があり、サービスロールの信頼ポリシーは `bedrock.amazonaws.com` を許可する必要があります。`Could not validate GetObject permissions` のようなエラーは、トレーニングまたは検証の URI に `s3:GetObject` または `s3:ListBucket` の権限が欠けていることを示します。一方、`Amazon S3 perms missing (PutObject)` は、出力の URI に `s3:PutObject` が欠けていることを示します。バケットがお客様管理の KMS キーを使っている場合は、ロールに `kms:Decrypt` を付与してください。

次に、データセットのファイルを検証してください。`Unable to parse Amazon S3 file` は、ファイルが JSONL の形式に準拠していないことを意味します。すべての行は、文字列の `"input"` と `"output"` のキーを含む有効な JSON でなければならず、空行や余分な改行があってはいけません。サイズの上限を超えるレコードは、`Input size exceeded`（文字数のクォータ）、またはトークンの上限に関するメッセージ（`Maximum input token count`、`Maximum output token count`、または `Max sum of input and output token length`）を引き起こします。最後に、`Fine-tuning materials inconsistent with third-party's license terms` は、Anthropic の利用ポリシーに抵触するトレーニングのレコードを示します。一方、`Encountered an unexpected error` は内部エラーを示し、リトライするか、Support にエスカレーションすべきです。

## 実際の仕組み

アイドルの VPC 接続の切断を解消し、エージェントの作業用ドラフトを検査するために、キープアライブのランタイムクライアントと、`prepare_agent`、`get_agent`、`invoke_agent` のトレースを組み合わせます。Linux ホストや EKS のポッドでは、まずカーネルのタイマーを下げます。

```bash
sysctl -w net.ipv4.tcp_keepalive_time=45
```

次に、Python で SDK クライアントを構成し、プールされたソケットを維持して、`TSTALIASID` のエイリアスからエージェントのトレースをストリーミングします。

```python
import boto3
from botocore.config import Config

runtime_config = Config(tcp_keepalive=True)
bedrock_runtime = boto3.client("bedrock-runtime", region_name="us-east-1", config=runtime_config)

agent_build = boto3.client("bedrock-agent", region_name="us-east-1")
agent_runtime = boto3.client("bedrock-agent-runtime", region_name="us-east-1")

agent_id = "MYAGENTID1"
agent_build.prepare_agent(agentId=agent_id)
agent_info = agent_build.get_agent(agentId=agent_id)
print("Prepared at:", agent_info["agent"].get("preparedAt"))

response = agent_runtime.invoke_agent(
    agentId=agent_id,
    agentAliasId="TSTALIASID",
    sessionId="debugSession01",
    inputText="Check order status for account 1042.",
    enableTrace=True,
)

for event in response["completion"]:
    if "trace" in event:
        print("TRACE:", event["trace"])
    if "chunk" in event:
        print("CHUNK:", event["chunk"]["bytes"].decode("utf-8"))
```

`invoke_agent` を呼び出す前に `preparedAt` を検証すると、`TSTALIASID` が最新のドラフトを実行することが保証されます。一方、`enableTrace=True` は、すべてのオーケストレーションのステップをリアルタイムで明らかにします。

### 容量、スロットリング、タイムアウトの失敗の比較

| 失敗の症状 | 根本原因 | 診断のチェック | 主な対処 |
|---|---|---|---|
| HTTP 429 `ThrottlingException` | アカウントの RPM または TPM のクォータ超過 | `bedrock-runtime` または `bedrock-mantle` の Service Quotas を確認 | ジッター付きのバックオフ、Reserved 階層または Provisioned Throughput、またはクォータのリクエスト |
| HTTP 503 `ServiceUnavailable` | サービスの一時的な高い需要または容量の上限 | AWS Service Health Dashboard を確認 | ジッター付きのバックオフ、クロスリージョン推論、またはリージョンの切り替え |
| HTTP 529 `overloaded_error` | モデルの提供容量の一時的な不足 | `Retry-After` レスポンスヘッダーを確認 | ジッター付きのバックオフ、クライアントのリトライの時間差、クロスリージョン推論 |
| 70 秒以上の停止またはリセット | NAT、VPC エンドポイント、NLB での 350 秒のアイドル TCP の切断 | VPC におけるアイドル接続プールの挙動を確認 | `tcp_keepalive=True` と `net.ipv4.tcp_keepalive_time=45` を一緒に設定 |

:::predict クライアントが埋め込みモデルから HTTP 429 応答を受け取っていますが、トークン使用量は少ない状態です。オペレーターはどのクォータを確認すべきですか？
埋め込みモデルの requests per minute クォータを確認してください。このトラブルシューティング事例では埋め込みモデルが RPM によって制限されるため、トークン使用量が少なくてもリクエスト率のスロットリングは起こり得ます。
:::

:::warning よくある落とし穴
- **埋め込みモデルに TPM の引き上げをリクエストすること。** 埋め込みモデルは、1 分あたりのトークン数（TPM）ではなく、1 分あたりのリクエスト数（RPM）によってスロットリングされるため、RPM のクォータに対して容量をリクエストしてください。
- **Linux カーネルを調整せずに SDK のキープアライブを有効にすること。** Linux のデフォルトは `net.ipv4.tcp_keepalive_time=7200` のため、`tcp_keepalive=True` だけでは、350 秒の NAT または VPC エンドポイントのタイムアウトより前に、決して発動しません。
- **`PrepareAgent` を呼び出さずにエージェントのドラフトをテストすること。** 作業用ドラフトへの編集は、エージェントを prepare して `preparedAt` を検証するまで有効になりません。
- **AWS CLI から `InvokeAgent` をテストしようとすること。** AWS CLI は `InvokeAgent` をサポートしていません。コンソールのテストウィンドウか、AWS SDK を使ってください。
- **ファインチューニングのデータセットに空行や KMS の不足を残すこと。** 空行は JSONL の解析を壊します。また、お客様管理の KMS を使うバケットでは、`s3:GetObject`、`s3:ListBucket`、`s3:PutObject` と一緒に `kms:Decrypt` が必要です。
:::

:::exam-lens 試験のポイント
- HTTP 429 の `ThrottlingException`（アカウントのクォータ）と、HTTP 503 の `ServiceUnavailable` または HTTP 529 の `overloaded_error`（一時的なサービスまたはモデルの容量）の正確な違いを把握してください。また、`bedrock-runtime` と `bedrock-mantle` がクォータを別々に追跡することも把握してください。
- 埋め込みモデルは TPM のクォータではなく RPM のクォータを使うこと、そしてクォータの引き上げは自動では行われないことを覚えてください。
- VPC のアイドル接続のタイムアウトの修正の両方（`tcp_keepalive=True` と、350 秒より短い OS の `net.ipv4.tcp_keepalive_time`）を把握してください。
- エージェントのテストのライフサイクル（`DRAFT`、`PrepareAgent`、`GetAgent` の `preparedAt`、`TSTALIASID`、`enableTrace=True`、アクショングループやナレッジベースの切り替え）と、ファインチューニングの失敗に対する S3、KMS、JSONL、トークン上限のチェックを把握してください。
:::

## まとめ

- アカウントのスロットリング（429）と一時的な容量エラー（503 と 529）を区別し、引き上げをリクエストする前に、Service Quotas で有効な RPM または TPM の上限を確認してください。
- 400、403、404 のクライアントエラーは、IAM のポリシー、信頼関係、システムの時刻、Anthropic の FTU や Marketplace の契約、モデル ID を修正して解決します。
- NAT Gateway、VPC エンドポイント、NLB での 350 秒のアイドルリセットは、`Config(tcp_keepalive=True)` と `net.ipv4.tcp_keepalive_time=45` を組み合わせることで防げます。
- エージェントの動作をデバッグするときは、必ず `PrepareAgent` を呼び出し、`preparedAt` を検証し、`enableTrace=True` を指定して `TSTALIASID` を呼び出してください。
- 失敗したカスタマイズジョブを再実行する前に、同じリージョンの S3 と KMS の権限、厳密な JSONL の `"input"` と `"output"` の形式、トークンの上限を検証してください。
