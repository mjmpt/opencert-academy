---
id: aip-l-4.3
exam: aip-c01
exam_version: exam guide AIP-C01 (no version number or date shown on the guide pages read)
objective_ids:
- aip-4.3
lang: ja
title: 'GenAI アプリケーションの監視: CloudWatch メトリクス、呼び出しログ、異常検出'
summary: CloudWatch メトリクス、呼び出しログ、異常検出アラームを使って、Amazon Bedrock のランタイム推論、Knowledge Bases のインジェスト、Guardrails のフルスタックの可観測性を構築する方法を解説します。
origin: ai-draft
sources:
- url: https://docs.aws.amazon.com/bedrock/latest/userguide/monitoring-runtime-metrics.html
  title: Monitor bedrock-runtime inference using CloudWatch metrics
  checked: 2026-12-06
  expect:
  - upfront reservation of input tokens
  - Estimated Tokens Per Minute
- url: https://docs.aws.amazon.com/bedrock/latest/userguide/model-invocation-logging.html
  title: Monitor model invocation using CloudWatch Logs and Amazon S3
  checked: 2026-12-06
  expect:
  - invocation logging is disabled
  - Log entry format
- url: https://docs.aws.amazon.com/bedrock/latest/userguide/knowledge-bases-logging.html
  title: Monitor knowledge bases using CloudWatch Logs
  checked: 2026-12-06
  expect:
  - PutDeliverySource API
  - bedrock:AllowVendedLogDeliveryForResource permission
- url: https://docs.aws.amazon.com/bedrock/latest/userguide/monitoring-guardrails-cw-metrics.html
  title: Monitor Amazon Bedrock Guardrails using CloudWatch metrics
  checked: 2026-12-06
  expect:
  - guardrails intervened
  - ApplyGuardrail API
- url: https://docs.aws.amazon.com/AmazonCloudWatch/latest/monitoring/CloudWatch_Anomaly_Detection.html
  title: Using CloudWatch anomaly detection
  checked: 2026-12-06
  expect:
  - ANOMALY_DETECTION_BAND metric
  - two weeks of metric data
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
ある企業のサポートアプリケーションは、Knowledge Base と Guardrails を使い、`bedrock-runtime` 上で本番稼働しています。ここ 1 週間、ユーザーは朝のピーク時に断続的な障害を報告し、財務部門はトークン消費の予期しない急増を指摘し、いくつかの新しいコンプライアンス PDF が検索の回答に現れませんでした。運用ダッシュボードは `ModelId` で絞り込んだ `Invocations` を固定のしきい値のアラームでグラフ化しているだけであり、そのため、事前検証のエラーを見逃し、トークンの急増をどの IAM の呼び出し元が引き起こしたかを特定できず、インジェストの失敗がまったく見えていませんでした。ランタイムのメトリクス、モデル呼び出しログ、ナレッジベースの配信ログ、Guardrails のメトリクス、異常検出を網羅する監視アーキテクチャを設計する必要があります。
:::

## 押さえておくべきこと

### Bedrock のランタイムメトリクスとディメンションの細部

`bedrock-runtime.<region>.amazonaws.com` エンドポイントは、推論のメトリクスを `AWS/Bedrock` 名前空間の下で Amazon CloudWatch に公開します。中核となる運用メトリクスには、`Invocations`、`InvocationLatency`、`TimeToFirstToken`（`ConverseStream` と `InvokeModelWithResponseStream` 向け）、`InvocationClientErrors`、`InvocationServerErrors`、`InvocationThrottles`、`InputTokenCount`、`OutputTokenCount`、`OutputImageCount`、`LegacyModelInvocations`、`EstimatedTPMQuotaUsage`、`CacheReadInputTokenCount`、`CacheWriteInputTokenCount` が含まれます。

インシデントのトリアージと試験のシナリオに直接影響するカウントのルールがいくつかあります。

- **`Invocations` が数えるもの。** `Invocations` には、`bedrock-runtime` 上の `Converse`、`ConverseStream`、`InvokeModel`、`InvokeModelWithResponseStream`、および OpenAI 互換の Responses と Chat Completions API への、Bedrock が処理のために受け付けたリクエストが含まれます。その後にクライアントエラーまたはサーバーエラーで失敗したリクエストも含みます。スロットリングされたリクエストと、処理が始まる前の入力検証で拒否されたリクエストは除外されます。
- **エラーとスロットリングの違い。** `InvocationClientErrors` は、サービスのクォータを超えたために拒否されたリクエストを含む、クライアント側の失敗を数えます。これらのクォータによる拒否はスロットリングとしては数えられません。`InvocationThrottles` は、システムによってスロットリングされたリクエストを別に追跡します（`Invocations`、`InvocationClientErrors`、`InvocationServerErrors` のどれにも決して数えられません）。その数は、SDK のリトライの挙動によって変わります。
- **クォータの推定と実際のスロットリング。** `EstimatedTPMQuotaUsage` は近似値です。スロットリングの判断は、入力トークンと `max_tokens` の事前の予約に依存するため、クォータの容量計画の唯一のシグナルとして `EstimatedTPMQuotaUsage` を使ってはいけません。また、`CacheReadInputTokenCount` のトークンは割引されたレートで課金され、TPM のクォータにはカウントされません。一方、`CacheWriteInputTokenCount` のトークンは TPM のクォータにカウントされることにも注意してください。
- **ディメンションの落とし穴。** Bedrock は、`ModelId` ありとなしの両方でメトリクスを公開します。Bedrock が対象のモデルを特定する前に失敗したリクエストは、`ModelId` なしのメトリクスを発行します。そのため、`ModelId` で絞り込むとエラーが少なく数えられます。同様に、長いコンテキストのレートで課金されるリクエストは、`ModelId` の部分集合として `ModelId + ContextWindow`（ディメンションの値 `1M`）の下に発行されます。これは加算的な系列ではありません。標準のコンテキストの使用量を分離するには、`ModelId` から `ModelId + ContextWindow` を差し引いてください。

モデル呼び出しログが有効な場合、Bedrock は `AWS/Bedrock`（`Across all model IDs`）の下で、配信の健全性のメトリクスも発行します。`ModelInvocationLogsCloudWatchDeliverySuccess`、`ModelInvocationLogsCloudWatchDeliveryFailure`、`ModelInvocationLogsS3DeliverySuccess`、`ModelInvocationLogsS3DeliveryFailure`、`ModelInvocationLargeDataS3DeliverySuccess`、`ModelInvocationLargeDataS3DeliveryFailure` です。

### CloudWatch Logs と Amazon S3 へのモデル呼び出しログ

モデル呼び出しログは、`bedrock-runtime` 上の `Converse`、`ConverseStream`、`InvokeModel`、`InvokeModelWithResponseStream` の呼び出しについて、リクエスト本文、レスポンス本文、メタデータの全体を記録します（`bedrock-mantle` のような他のエンドポイントへの呼び出しは記録されません）。ログ記録はデフォルトで無効です。コンソールまたは `PutModelInvocationLoggingConfiguration` で有効化すると、設定が削除されるまでログが継続されます。設定の確認には `GetModelInvocationLoggingConfiguration`、削除には `DeleteModelInvocationLoggingConfiguration` を使います。

保存先が同じ AWS アカウントと同じリージョンにあれば、ログを Amazon S3 のみ、CloudWatch Logs のみ、または両方に配信できます。モダリティ（`Text`、`Image`、`Embedding`、`Video`）で絞り込めますが、あるモダリティを選択すると、そのモダリティに対応するすべてのモデルが、入力、出力、またはその両方としてログに記録される点に注意してください。ペイロードのサイズの上限に注意してください。CloudWatch Logs のイベントと S3 の gzip 圧縮された JSON のバッチは、最大 100 KB の JSON のリクエスト本文とレスポンス本文をインラインで保持します。100 KB を超える JSON 本文や、画像などのバイナリデータは、S3 の data プレフィックスの下に別個のオブジェクトとしてアップロードされます。そのため、大きなペイロードやバイナリの出力には S3 の保存先が必要です。

すべてのログレコードは、一貫した `ModelInvocationLog` の JSON スキーマ（`schemaVersion`、`timestamp`、`accountId`、`region`、`requestId`、`operation`、`modelId`、`identity.arn`、任意の `requestMetadata`、`input.inputBodyJson`、`input.inputTokenCount`、`output.outputBodyJson`、`output.outputTokenCount`）を共有します。`requestMetadata` 以外のすべてのフィールドは自動的に設定されます。requestMetadata は、呼び出し元が指定した場合にのみ現れます。カスタムタグがなくても、CloudWatch Logs Insights で `identity.arn` によってグループ化すれば、`input.inputTokenCount` と `output.outputTokenCount` を、特定の IAM ロールやセッションに帰属させることができます。

### ナレッジベースのインジェストログと Guardrails のメトリクス

特定のドキュメントのインデックス作成が失敗した理由をデバッグするには、Amazon Bedrock Knowledge Bases の配信ログ（`APPLICATION_LOGS`）を有効にします。モデル呼び出しログとは異なり、Knowledge Base のログは CloudWatch の配信 API（`PutDeliverySource`、`PutDeliveryDestination`、`CreateDelivery`、または CloudFormation の `DeliverySource`、`DeliveryDestination`、`Delivery`）を使い、`bedrock:AllowVendedLogDeliveryForResource` の権限が必要です。サポートされる保存先は、CloudWatch Logs、Amazon S3、Amazon Data Firehose で、出力形式は `json`、`plain`、`w3c`、`raw`、`parquet` のいずれかです。構造化データストアまたは Kendra GenAI Index をバックエンドとするナレッジベースでは、ログの配信はサポートされていません。

Knowledge Base のログは 2 種類のイベントを出力します。ジョブレベルの `StartIngestionJob.StatusChanged`（`ingestion_job_status` と `resource_statistics` を報告）と、ドキュメントレベルの `StartIngestionJob.ResourceStatusChanged`（`document_location`、`status`、`status_reasons`、`chunk_statistics` を報告）です。`RESOURCE_IGNORED`、`EMBEDDING_FAILED`、`INDEXING_FAILED`、`PARTIALLY_INDEXED` のようなリソースのステータスにより、CloudWatch Logs Insights のクエリで、失敗した S3 の URI を即座に特定できます。

Amazon Bedrock Guardrails は、`AWS/Bedrock/Guardrails` 名前空間の下で、別個のランタイムメトリクスを公開します。`Invocations`（`ApplyGuardrail` 向け）、`InvocationLatency`、`InvocationClientErrors`、`InvocationServerErrors`、`InvocationThrottles`、`TextUnitCount`、`InvocationsIntervened` が含まれ、さらに Automated Reasoning のメトリクス（`InvokeAutomatedReasoningCheck` 向けの `FindingCounts`、`TotalFindings`、`Invocations`、`Latency`）があります。ディメンションにより、介入を `Operation`、`GuardrailContentSource`（`Input` または `Output`）、`GuardrailPolicyType`（`ContentPolicy`、`TopicPolicy`、`WordPolicy`、`SensitiveInformationPolicy`、`ContextualGroundingPolicy`）、そして `GuardrailArn` と `GuardrailVersion` で切り分けられます。

### CloudWatch の異常検出による事前のアラート

静的なしきい値は、営業時間中に増加し、夜間に減少する GenAI のトラフィックには対応しにくいものです。CloudWatch の異常検出は、統計的および機械学習のアルゴリズムを過去のメトリクスデータに適用し、トレンドに加えて、時間単位、日単位、週単位の季節性を考慮した期待値のモデルを構築します。アルゴリズムは最大 2 週間のデータで学習します（ただし、それより短いデータでも有効にできます）。モデルは特定のメトリクスと統計値（例えば `AVG`）に紐付けられ、トラフィックの変化に応じて継続的に再学習されます。大規模なデプロイのような異常な時間帯は、学習から除外して、ベースラインを歪めないようにできます。

異常検出のしきい値を設定して、期待される灰色の帯域を広げたり狭めたりできます。また、生のメトリクスまたはメトリクス演算式に対して、帯域の上、下、または外側で発報するアラームを作成できます（`PutAnomalyDetector`）。さらに、`ANOMALY_DETECTION_BAND` を指定した `GetMetricData` を使って、帯域の境界をプログラムから取得できます。

| テレメトリのソース | CloudWatch の名前空間または保存先 | 取得される主なシグナル | 主な診断用途 |
|---|---|---|---|
| Bedrock のランタイムメトリクス | `AWS/Bedrock` | `Invocations`、`InvocationLatency`、`TimeToFirstToken`、`InvocationThrottles`、トークン数 | リアルタイムの健全性、レイテンシー、クォータの圧迫 |
| モデル呼び出しログ | CloudWatch Logs と / または Amazon S3 | プロンプトとレスポンスの完全な JSON（インラインで 100 KB 以下）、`identity.arn`、`requestMetadata` | 呼び出し元のトークンの帰属とプロンプトの検査 |
| ナレッジベースのログ | CloudWatch Logs、S3、または Firehose（`APPLICATION_LOGS`） | `StartIngestionJob.StatusChanged` と `ResourceStatusChanged`（`status_reasons`） | 無視された、または失敗したインジェストのファイルの特定 |
| Guardrails のメトリクス | `AWS/Bedrock/Guardrails` | `InvocationsIntervened`、`TextUnitCount`、`FindingCounts`、`GuardrailPolicyType` | ポリシーによるブロックと安全性のユニット量の追跡 |

## 実際の仕組み

失敗しているコンプライアンス PDF の可視性を回復するため、運用エンジニアは、正確な CloudWatch Logs の配信 API（`PutDeliverySource`、`PutDeliveryDestination`、`CreateDelivery`）を使って、ナレッジベースの配信ログを CloudWatch Logs に配信するように構成します。エンジニアはまず、自分の IAM ID に `bedrock:AllowVendedLogDeliveryForResource` と `logs:CreateDelivery` があることを確認します。

```python
import boto3

logs = boto3.client("logs", region_name="us-east-1")
kb_arn = "arn:aws:bedrock:us-east-1:111122223333:knowledge-base/my-kb-id"
log_group_arn = "arn:aws:logs:us-east-1:111122223333:log-group:/aws/bedrock/kb-ingestion"

source_resp = logs.put_delivery_source(
    name="my-knowledge-base-delivery-source",
    resourceArn=kb_arn,
    logType="APPLICATION_LOGS",
)

dest_resp = logs.put_delivery_destination(
    name="my-knowledge-base-delivery-dest",
    outputFormat="json",
    deliveryDestinationConfiguration={
        "destinationResourceArn": log_group_arn
    },
)

delivery_resp = logs.create_delivery(
    deliverySourceName=source_resp["deliverySource"]["name"],
    deliveryDestinationArn=dest_resp["deliveryDestination"]["arn"],
)
print(delivery_resp["delivery"]["id"])
```

`APPLICATION_LOGS` が CloudWatch Logs に流れ込んだら、エンジニアは `level = "ERROR" or level = "WARN"` と `event.status = "RESOURCE_IGNORED"` で絞り込んだ Logs Insights のクエリを実行し、スキップされた PDF の `status_reasons` を読み取ります。同時に、モデル呼び出しログを CloudWatch Logs と暗号化された S3 バケットの両方に有効にします（100 KB を超えるペイロードも成功するように）。さらに、`identity.arn` ごとに `input.inputTokenCount` をグループ化する Logs Insights のクエリを実行し、トークンの急増の背後にあるロールを特定します。エラーアラームから `ModelId` のフィルターを削除して、ルーティングの前の失敗も捕捉されるようにし、将来の急増を動的に検出するために、`InputTokenCount` に異常検出アラームを設定します。

:::predict `ModelId` でフィルターした CloudWatch エラーアラームが反応しない一方で、呼び出し元からは検証エラーが報告されています。メトリクスには `ModelId` ディメンションがありません。オペレーターが最初に確認すべきことは何ですか？
エラーアラームから `ModelId` フィルターを外し、フィルターなしのエラー系列を調べてください。Bedrock が対象モデルを解決する前にリクエストが拒否されると、そのディメンションが付かないことがあります。そのため、アプリケーションでエラーが発生していても、フィルター付きアラームでは検知できない場合があります。
:::

:::warning よくある落とし穴
- **エラーアラームを `ModelId` だけで絞り込むこと。** Bedrock が対象のモデルを解決する前に失敗したリクエストは、`ModelId` なしのメトリクスを発行するため、ダッシュボードではクライアントエラーと検証エラーが少なく数えられてしまいます。
- **`EstimatedTPMQuotaUsage` を正確なクォータの容量とみなすこと。** スロットリングは、入力トークンと `max_tokens` の事前の予約によって駆動されるため、推定の使用量メトリクスだけに頼ると、予期しない `InvocationThrottles` が発生することがあります。
- **S3 を使わずに、大きなペイロードや画像を CloudWatch Logs に送ること。** CloudWatch Logs は、最大 100 KB の JSON 本文をインラインで保存するだけです。より大きな本文やバイナリの画像には、data プレフィックスの下の S3 の保存先が必要です。
- **`ModelId + ContextWindow` を `ModelId` の合計に加算すること。** `ContextWindow`（`1M`）の系列は、加算すべき別個のカウントではなく、`ModelId` の部分集合です。両方を加算すると、長いコンテキストの使用量が二重に数えられます。
- **サポートされていないストアの種類でナレッジベースのログ配信を試みること。** 構造化データストアまたは Kendra GenAI Index で構成されたナレッジベースでは、`APPLICATION_LOGS` の配信はサポートされていません。
:::

:::exam-lens 試験のポイント
- `Invocations`、`InvocationClientErrors`、`InvocationThrottles` でどのリクエストが数えられるかを把握してください。また、`ModelId` で絞り込むと、早い段階の失敗が隠れてしまう理由を理解してください。
- モデル呼び出しログの 100 KB のインライン JSON の境界、より大きなペイロードやバイナリ画像に S3 が必須である理由、そして `requestMetadata` がなくても `identity.arn` によって呼び出し元の帰属ができることを覚えてください。
- ナレッジベースの配信ログ（`PutDeliverySource`、`PutDeliveryDestination`、`CreateDelivery` による `APPLICATION_LOGS`）と、モデル呼び出しログ（`PutModelInvocationLoggingConfiguration`）を区別してください。
- `AWS/Bedrock/Guardrails` のディメンション（`GuardrailContentSource`、`GuardrailPolicyType`）と、CloudWatch の異常検出が GenAI の季節性のあるトラフィックのパターンにどう適応するかを把握してください。
:::

## まとめ

- `bedrock-runtime` は、`AWS/Bedrock` に運用メトリクスを公開します。`Invocations`、クォータのエラー、`InvocationThrottles`、プロンプトキャッシュの読み取りと書き込み、`ContextWindow` の部分集合は、それぞれ異なるカウントのルールを持ちます。
- モデル呼び出しログは、完全なプロンプト、レスポンス、トークン数、`identity.arn`、任意の `requestMetadata` を、CloudWatch Logs と / または Amazon S3 に記録します。
- ナレッジベースの配信ログ（`APPLICATION_LOGS`）は、`RESOURCE_IGNORED`、`EMBEDDING_FAILED`、`INDEXING_FAILED` などの、ジョブレベルとドキュメントレベルのインジェストのステータスを明らかにします。
- Guardrails は、`AWS/Bedrock/Guardrails` の下で、介入、テキストユニット、レイテンシー、Automated Reasoning の検出結果のメトリクスを出力します。
- CloudWatch の異常検出は、最大 2 週間のデータにわたる時間単位、日単位、週単位のトレンドを学習し、脆い静的しきい値を使わずに、予期しないトークンやレイテンシーの変化を検知します。
