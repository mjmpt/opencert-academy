---
id: aip-l-3.3
exam: aip-c01
exam_version: exam guide AIP-C01 (no version number or date shown on the guide pages read)
objective_ids:
- aip-3.3
lang: ja
title: 'ガバナンスと監査: 呼び出しログ、CloudTrail、コンプライアンス、タグ付け、モデルカード'
summary: Bedrock のモデル呼び出しログ、CloudTrail の管理イベントとデータイベント、AWS Artifact のコンプライアンスレポート、リソースタグ付け、SageMaker Model Cards を使って、AWS 上で監査可能な生成 AI ガバナンス層を構築する方法を解説します。
origin: ai-draft
sources:
- url: https://docs.aws.amazon.com/bedrock/latest/userguide/model-invocation-logging.html
  title: Monitor model invocation using CloudWatch Logs and Amazon S3
  checked: 2026-12-06
  expect:
  - model invocation logging
  - CloudWatch Logs destinations
- url: https://docs.aws.amazon.com/bedrock/latest/userguide/logging-using-cloudtrail.html
  title: Monitor Amazon Bedrock API calls using CloudTrail
  checked: 2026-12-06
  expect:
  - management events
  - stream-completion event
- url: https://docs.aws.amazon.com/bedrock/latest/userguide/compliance-validation.html
  title: Compliance validation for Amazon Bedrock
  checked: 2026-12-06
  expect:
  - AWS Artifact
  - regulated workloads
- url: https://docs.aws.amazon.com/bedrock/latest/userguide/tagging.html
  title: Tagging Amazon Bedrock resources
  checked: 2026-12-06
  expect:
  - cost allocation tags
  - TagResource request
- url: https://docs.aws.amazon.com/sagemaker/latest/dg/model-cards.html
  title: Amazon SageMaker Model Cards
  checked: 2026-12-06
  expect:
  - Model Registry
  - risk rating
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
ある企業のヘルスケア分析部門が AWS 上で生成 AI ポータルを公開する前に、社内監査部門と FinOps チームが 4 つのガバナンス要件を提示しました。第一に、コンプライアンス部門は、監査と Athena によるクエリのために、`bedrock-runtime` 上のすべてのプロンプト、モデル出力、呼び出し元の ID、トークン数の完全な記録を保持する必要があります。第二に、セキュリティオペレーションは、コントロールプレーンの変更、ナレッジベースとガードレールのデータプレーン呼び出し、そしてトークン計測イベントを二重に数えずに正確なストリーミング呼び出し数を追跡する、API レベルの監査証跡を必要としています。第三に、外部監査人が Amazon Bedrock に関するサードパーティの SOC および ISO コンプライアンスレポートを要求しています。第四に、FinOps はエージェントとプロジェクトを横断したコスト配分タグを必要とし、モデルリスク管理は、カスタムモデルの想定用途、リスク評価、評価結果について標準化されたドキュメントを必要としています。
:::

## 押さえておくべきこと

### モデル呼び出しログ（CloudWatch Logs と Amazon S3）

**モデル呼び出しログ**はデフォルトで無効です。`PutModelInvocationLoggingConfiguration` で有効化すると（`GetModelInvocationLoggingConfiguration` で確認し、`DeleteModelInvocationLoggingConfiguration` で削除します）、`Converse`、`ConverseStream`、`InvokeModel`、`InvokeModelWithResponseStream` について、リクエスト本文、レスポンス本文、トークン数、メタデータを記録します。記録されるのは `bedrock-runtime` エンドポイントへの呼び出しのみです（`bedrock-runtime` 上の OpenAI 互換 Responses API と Chat Completions API を含みます）。`bedrock-mantle` への呼び出しは、呼び出しログでは記録されません。

保存先には重要なアーキテクチャ上の制約があります。

- **同一アカウントおよび同一リージョン**: CloudWatch Logs のロググループまたは Amazon S3 バケットは、ログ設定と同じ AWS アカウント、同じ AWS リージョンに存在する必要があります。
- **権限と暗号化**: S3 バケットではバケット ACL を無効にし、`aws:SourceAccount` と `aws:SourceArn` の条件で範囲を絞ったうえで、`bedrock.amazonaws.com` に `s3:PutObject` を付与する必要があります（SSE-KMS を使用する場合は、KMS キーに対する `kms:GenerateDataKey` も必要です）。CloudWatch Logs では、`bedrock.amazonaws.com` を信頼する IAM ロールと、`logs:CreateLogStream` および `logs:PutLogEvents` の権限が必要です。
- **モダリティの選択と 100 KB のペイロード分割**: 記録するモダリティ（`Text`、`Image`、`Embedding`、`Video`）を選択します。CloudWatch Logs と S3 のどちらも、各 `ModelInvocationLog` エントリ内に最大 100 KB の JSON 本文をインラインで保存します。バイナリペイロード（画像など）と、100 KB を超える JSON 本文は、S3 の `data` プレフィックス配下に個別のオブジェクトとして保存されます（そのため、大きなデータやバイナリの画像出力には S3 の保存先が必要です）。

各ログエントリは `ModelInvocationLog` の JSON スキーマに従い、`timestamp`、`accountId`、`region`、`requestId`、`operation`、`modelId`、`identity.arn`（IAM または STS の呼び出し元 ARN が自動的に設定されます）、`input.inputBodyJson`、`input.inputTokenCount`、`output.outputBodyJson`、`output.outputTokenCount`、および任意で呼び出し側が指定する `requestMetadata` のキーと値のペアを記録します。ログは CloudWatch Logs Insights で直接クエリできます（`identity.arn` でグループ化できます）。また、gzip 圧縮された S3 の JSON バッチは、Amazon Athena や AWS Glue ETL を使ってクエリできます。

### CloudTrail の管理イベント、データイベント、ストリーム完了イベント

呼び出しログがプロンプトとコンプリーションのペイロードを記録する一方で、**AWS CloudTrail** は、誰が、いつ、どの IP アドレスから、どの Bedrock API を呼び出したかを記録します（`userIdentity`、`sourceIPAddress`、`tlsDetails`）。直近のイベント履歴については CloudTrail がデフォルトで有効です。マルチリージョンの証跡を作成すると、継続的なログが Amazon S3 に配信され、そこで **Amazon GuardDuty** がガードレールの削除や学習データバケットの変更などの不審な活動を自動的に分析します。

試験では、**管理イベント**と**データイベント**を慎重に区別してください。

- **管理イベント（デフォルトで記録）**: コントロールプレーン操作（`CreateAgent`、`StopModelCustomizationJob`）と、コア推論 API（`InvokeModel`、`InvokeModelWithResponseStream`、`Converse`、`ConverseStream`、`ListAsyncInvokes`）です。
- **データイベント（デフォルトでは記録されず、追加料金が発生）**: 量の多いデータプレーンの呼び出しは、特定の `resources.type` の値を対象とする**高度なイベントセレクター**（`eventCategory` が `Data` に等しい）を必要とします。対象となるのは、`AWS::Bedrock::AgentAlias`（`InvokeAgent`）、`AWS::Bedrock::InlineAgent`（`InvokeInlineAgent`）、`AWS::Bedrock::KnowledgeBase`（`Retrieve`、`RetrieveAndGenerate`）、`AWS::Bedrock::FlowAlias`（`InvokeFlow`）、`AWS::Bedrock::Prompt`（`RenderPrompt`）、`AWS::Bedrock::Guardrail`（`ApplyGuardrail`。モデル呼び出し中の評価を含みます）、そして `AWS::Bedrock::Model` / `AWS:Bedrock::AsyncInvoke`（`InvokeModelWithBidirectionalStream`、`GetAsyncInvoke`、`StartAsyncInvoke`）です。

CloudTrail の 2 つの細かい点を理解しておくと、監査でのミスを防げます。第一に、1 回の呼び出しで複数のガードレールが評価される場合、`ApplyGuardrail` データイベントの `assessments` 配列には、評価ごとの識別子がなく、順序も予測できません。そのため、配列のインデックスを `resources` リストに対応付けてはいけません。リクエストにガードレールがなく、適用中のガードレールが強制されている場合は、`guardrailIdentifier` と `guardrailVersion` に `ENFORCED` というマーカーが入ります。帰属の特定には、代わりにガードレールのトレースを使用してください。第二に、すべてのストリーミング呼び出し（`InvokeModelWithResponseStream` または `ConverseStream`）は、2 つ目の**ストリーム完了イベント**を発行します。このイベントの `eventType` は `AwsServiceEvent` で、`serviceEventDetails.AdditionalEventData` の下に `inputTokens`、`outputTokens`、`inferenceRegion` を含みます（`serviceEventDetails.parentRequestId` によって API 呼び出しと結び付けられます）。`AwsServiceEvent` は認可された API 呼び出しではないため、呼び出し回数を数える場合や、IAM や SCP によってリクエストがブロックされたかを確認する場合は、必ず `eventType = "AwsApiCall"` で CloudTrail のクエリをフィルタリングしてください。

### コンプライアンス検証と AWS Artifact

規制対象のワークロードでは、正式なサードパーティ監査ドキュメントが必要です。新しい AWS のサインアップ体験は規制対象のワークロード向けには設計されていないことに注意してください。規制対象のワークロードを実行する組織は、AWS (advanced) にサインアップするか、高度な機能を有効にする必要があります。Amazon Bedrock が SOC、ISO、HIPAA などの特定の基準を満たしているかを確認するには、**AWS Services in Scope by Compliance Program** を参照し、**AWS Artifact** からサードパーティの監査レポートを直接ダウンロードしてください。全体的なコンプライアンスの状況は、引き続きデータの機密性、企業の目標、適用される法律によって決まります。

### コストとアクセスのガバナンスのためのリソースタグ付け

タグ付けは、Bedrock リソースにキーと値のメタデータを割り当てます。これはリソースの整理、AWS Billing and Cost Management での**コスト配分タグ**、およびタグベースの IAM アクセス制御に使用されます。タグ付けの仕組みはエンドポイントによって異なります。

- **`bedrock-runtime`、`bedrock-agent`、および Bedrock Data Automation のコントロールプレーン**: 作成時に `tags` を指定するか、対応するサービスクライアント（`bedrock`、`bedrock-agent`、または Data Automation）を使い、リソース ARN に対して `TagResource`、`UntagResource`、`ListTagsForResource` を使用します。
- **`bedrock-mantle` エンドポイント**: 個別の `TagResource` エンドポイントは公開されていません。代わりに、プロジェクト、カスタマイズ済みモデル、予約を作成する際に `tags` を渡し、`add_tags` と `remove_tag_keys` を使ってインラインで更新します。IAM は引き続き、`aws:RequestTag`、`aws:TagKeys`、`aws:ResourceTag` の条件を使って `bedrock-mantle:TagResource`、`bedrock-mantle:UntagResource`、`bedrock-mantle:ListTagsForResource` を評価します。

### モデル文書化のための SageMaker Model Cards

カスタマイズ済みモデルやファインチューニング済みモデルでは、**Amazon SageMaker Model Cards**（**SageMaker Model Registry** と統合）が、モデルのライフサイクル全体を通じた構造化されたガバナンス記録を提供します。モデルカードは検証済みの JSON スキーマを使用し、`model_overview`、`intended_uses`（目的、想定される用途と想定外の用途、`factors_affecting_model_efficiency`、および `Unknown`、`Low`、`Medium`、`High` のいずれかの `risk_rating`）、`business_details`、`training_details`、`evaluation_details`（SageMaker Clarify または SageMaker AI Model Monitor の S3 JSON レポートを解析できます）、`additional_information`（倫理的な考慮事項と注意点）を扱います。承認ステータスの変更以外の編集はすべて、新しい不変のモデルカードのバージョンを作成し、カードは監査人向けに PDF としてエクスポートできます。

### ガバナンスと監査の管理策の比較

| ガバナンスツール | 記録される内容 | デフォルトで有効か | 主な対象者と用途 |
|---|---|---|---|
| モデル呼び出しログ | プロンプト、レスポンス、トークン、`identity.arn`、`requestMetadata` | いいえ（リージョンごとに明示的な設定が必要） | コンプライアンス用のアーカイブ、プロンプトのデバッグ、トークンの按分請求 |
| CloudTrail 管理イベント | コントロールプレーン API に加え、`InvokeModel` と `Converse` の呼び出し | はい（イベント履歴 90 日間、S3 向けの証跡） | セキュリティのフォレンジック、GuardDuty による脅威検出 |
| CloudTrail データイベント | `InvokeAgent`、`Retrieve`、`InvokeFlow`、`ApplyGuardrail`、非同期ステータス | いいえ（高度なイベントセレクターが必要） | きめ細かな RAG、エージェント、ガードレールの監査証跡 |
| リソースタグ付け | リソースと `bedrock-mantle` プロジェクトのキーと値のメタデータ | 任意 | コスト配分レポートと ABAC の IAM ポリシー |
| SageMaker Model Cards | 想定用途、想定外の用途、`risk_rating`、トレーニングと Clarify のメトリクス | 任意（Model Registry と統合） | モデルリスク委員会、外部監査用の PDF エクスポート |

## 実際の仕組み

まず、AWS CLI で高度なイベントセレクターを使って CloudTrail の証跡を設定し、ナレッジベース（`Retrieve`、`RetrieveAndGenerate`）とガードレール（`ApplyGuardrail`）のデータイベントを記録します。

```bash
aws cloudtrail put-event-selectors \
  --trail-name bedrock-governance-trail \
  --advanced-event-selectors '[
    {
      "Name": "Log all data events on a knowledge base in Amazon Bedrock.",
      "FieldSelectors": [
        { "Field": "eventCategory", "Equals": ["Data"] },
        { "Field": "resources.type", "Equals": ["AWS::Bedrock::KnowledgeBase"] }
      ]
    },
    {
      "Name": "Log all data events on a guardrail in Amazon Bedrock.",
      "FieldSelectors": [
        { "Field": "eventCategory", "Equals": ["Data"] },
        { "Field": "resources.type", "Equals": ["AWS::Bedrock::Guardrail"] }
      ]
    }
  ]'
```

次に、Python の `boto3` を使って、既存の Amazon Bedrock エージェントに FinOps 用のコスト配分タグを付与します。

```python
import boto3

bedrock_agent = boto3.client("bedrock-agent", region_name="us-east-1")
agent_arn = "arn:aws:bedrock:us-east-1:111122223333:agent/AGENT12345"

bedrock_agent.tag_resource(
    resourceArn=agent_arn,
    tags={
        "department": "clinical-analytics",
        "environment": "production",
    },
)

current_tags = bedrock_agent.list_tags_for_resource(resourceArn=agent_arn)
print(current_tags["tags"])
```

`PutModelInvocationLoggingConfiguration` によって暗号化された S3 バケットに gzip 圧縮ログを配信する設定と組み合わせると、監査人はエンドツーエンドの可視性を得られます。CloudTrail は誰が `RetrieveAndGenerate` と `ApplyGuardrail` を呼び出したかを証明し、呼び出しログは `identity.arn` ごとに正確なテキストとトークン数を保持し、タグは部門ごとに支出を割り当て、Model Cards は承認されたリスク評価を文書化します。

:::predict 証拠: finance 部門は Bedrock の支出を部門別に集計できず、監査担当者は retrieval 応答と呼び出し元を結び付けられません。チームはどの記録を整備すべきですか。
department cost allocation タグを必須にし、billing レポートで有効化します。また、該当する retrieval とガードレール API call の CloudTrail record を保持し、監査利用のアクセスを制御します。タグは費用の分類に役立ち、CloudTrail は呼び出し元とアクションの証跡になります。
:::

:::warning よくある落とし穴
- **CloudTrail でストリーミング呼び出しを二重計上すること**: `AwsApiCall` と `AwsServiceEvent` のストリーム完了イベントの両方を数えると、報告される呼び出し量が 2 倍になります。呼び出し回数と認可の確認には、必ず `eventType = "AwsApiCall"` でフィルタリングしてください。
- **呼び出しログが `bedrock-mantle` やリージョンをまたぐバケットを記録すると期待すること**: モデル呼び出しログは `bedrock-runtime` の呼び出しのみを記録し、CloudWatch のロググループまたは S3 バケットが完全に同じアカウントと同じリージョンにあることを必要とします。
- **呼び出しログのバケットで S3 ACL を有効のままにすること**: `bedrock.amazonaws.com` に `s3:PutObject` を付与するバケットポリシーは、バケット ACL を無効にしない限り有効になりません。
- **`InvokeAgent` や `Retrieve` がデフォルトで CloudTrail に表示されると想定すること**: `InvokeModel` や `Converse` と異なり、エージェント、フロー、プロンプト、ガードレール、ナレッジベースのランタイム操作はデータイベントであり、明示的な高度なイベントセレクターが必要です。
- **CloudTrail の `assessments` 配列の位置を特定のガードレールに対応付けること**: 複数のガードレールが適用される場合、CloudTrail は評価の順序を保証せず、評価ごとのガードレール ID も含みません。
:::

:::exam-lens 試験のポイント
- **モデル呼び出しログ**が記録する内容（`bedrock-runtime` 上の `Converse`、`ConverseStream`、`InvokeModel`、`InvokeModelWithResponseStream`）、100 KB のインライン JSON のしきい値（これを超える JSON やバイナリは S3 に保存されます）、そして自動的に設定される `identity.arn` と呼び出し側が指定する `requestMetadata` の違いを把握してください。
- **CloudTrail** のイベント分類を把握してください。`InvokeModel` と `Converse` は管理イベント（デフォルトで記録）であり、`InvokeAgent`、`Retrieve`、`RetrieveAndGenerate`、`InvokeFlow`、`RenderPrompt`、`ApplyGuardrail` は、高度なイベントセレクターを必要とするデータイベントです。
- **ストリーム完了の `AwsServiceEvent`** のパターン（`serviceEventDetails.parentRequestId`、`AdditionalEventData` のトークン数、`AwsApiCall` によるフィルタリング）を把握してください。
- サードパーティの監査レポートについては **AWS Artifact** と **AWS Services in Scope by Compliance Program** を把握してください。
- **SageMaker Model Cards** のスキーマのセクション、`risk_rating` の値（`Unknown`、`Low`、`Medium`、`High`）、内容編集時の不変のバージョン管理、そして Model Registry との統合を把握してください。
:::

## まとめ

- モデル呼び出しログは、完全なプロンプト、レスポンス、トークン数、`identity.arn` を、同じアカウント・同じリージョンの S3 または CloudWatch Logs に記録します（100 KB を超えるペイロードやバイナリ画像は S3 に退避されます）。
- CloudTrail は、デフォルトで `InvokeModel` と `Converse` を管理イベントとして記録しますが、エージェント、ナレッジベース、フロー、プロンプト、ガードレールのランタイム呼び出しには、データイベントのセレクターが必要です。
- ストリーミング呼び出しは、トークン数を含むフォローアップの `AwsServiceEvent` を生成します。呼び出し回数と認可の監査は `AwsApiCall` に限定してください。
- AWS Artifact はサードパーティのコンプライアンス監査レポートを提供し、リソースタグ付け（`TagResource` またはインラインの `bedrock-mantle` タグ）はコスト配分とタグベースの IAM ポリシーを可能にします。
- SageMaker Model Cards は Model Registry と統合され、想定用途、リスク評価、トレーニング、評価メトリクスについて、バージョン管理された PDF エクスポート可能なドキュメントを維持します。
