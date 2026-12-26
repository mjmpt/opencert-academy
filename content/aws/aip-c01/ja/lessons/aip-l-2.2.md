---
id: aip-l-2.2
exam: aip-c01
exam_version: exam guide AIP-C01 (no version number or date shown on the guide pages read)
objective_ids:
- aip-2.2
lang: ja
title: 基盤モデルのデプロイオプションと Bedrock のサービス階層
summary: Amazon Bedrock のエンドポイント、オンデマンド推論、Provisioned Throughput、カスタムモデルのデプロイ、サービス階層、SageMaker AI のリアルタイムエンドポイントの中から選択する方法を解説します。
origin: ai-draft
sources:
- url: https://docs.aws.amazon.com/bedrock/latest/userguide/endpoints.html
  title: Inference endpoints supported by Amazon Bedrock
  checked: 2026-12-06
  expect:
  - underlying Mantle inference engine
  - Cross-region inference
- url: https://docs.aws.amazon.com/bedrock/latest/userguide/prov-throughput.html
  title: Increase model invocation capacity with Provisioned Throughput in Amazon Bedrock
  checked: 2026-12-06
  expect:
  - Model Units
  - commitment term
- url: https://docs.aws.amazon.com/bedrock/latest/userguide/deploy-custom-model-on-demand.html
  title: Deploy a custom model for on-demand inference
  checked: 2026-12-06
  expect:
  - CreateCustomModelDeployment API operation
  - custom model deployment
- url: https://docs.aws.amazon.com/sagemaker/latest/dg/realtime-endpoints.html
  title: Real-time inference
  checked: 2026-12-06
  expect:
  - interactive, low latency requirements
  - enhanced metrics for inference endpoints
- url: https://docs.aws.amazon.com/bedrock/latest/userguide/service-tiers-inference.html
  title: Service tiers for optimizing performance and cost
  checked: 2026-12-06
  expect:
  - Reserved, Priority, Standard, and Flex
  - Priority tier requests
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
ある企業のエンジニアリンググループは、同じ四半期に 3 つの生成 AI ワークロードを立ち上げます。1 つ目は、厳しいレイテンシー目標を持つ顧客向けのサポートアシスタントです。2 つ目は、ファインチューニングした Amazon Nova Pro モデルを使い、日中に急増する利用パターンを持つ社内のチケットルーティングシステムです。3 つ目は、カスタムの GPU パーティショニングとコンテナレベルの監視を必要とする、独自のオープンウェイトモデルです。すべてのワークロードを標準のオンデマンド呼び出しに載せると、午前のピーク時にスロットリングが発生します。一方、断続的なワークロードに固定容量を購入すると、予算が無駄になります。アーキテクトは、ワークロードごとに適切な Bedrock のエンドポイント、容量モデル、サービス階層、または SageMaker AI のホスティングオプションを選ばなければなりません。
:::

## 押さえておくべきこと

### bedrock-runtime と bedrock-mantle エンドポイントの選び方

Amazon Bedrock は 2 つの推論エンドポイントを公開しています。`bedrock-runtime.{region}.amazonaws.com` と `bedrock-mantle.{region}.api.aws` です。どちらも**基盤となる Mantle 推論エンジン**上で動作し、同じモデルに対してトークン単価も同一です。そのため、コストではなく、必要な API と運用機能に基づいて選択します。同じアプリケーションから、用途に応じて両方のエンドポイントを呼び出すことさえできます。

**`bedrock-runtime`**（ほとんどの新しいワークロードに推奨されるデフォルト）は、次の場合に使います。

- Bedrock ネイティブの `InvokeModel`、`Converse`、`ConverseStream` API、および（`/openai/v1` パス経由の）OpenAI 互換の Chat Completions と Responses API、Anthropic Messages API が必要な場合。
- このエンドポイントでのみ利用できる Amazon Bedrock の機能、たとえば Guardrails、インテリジェントなプロンプトルーティング、**クロスリージョン推論**（地域プロファイルとグローバルプロファイル）が必要な場合。
- IAM プリンシパル経由の利用量の帰属、リクエストごとのメタデータタグ付け、アプリケーション推論プロファイルを使い、アカウントごとに固定の RPM と TPM クォータを適用したい場合。

OpenAI 互換の Responses API を `bedrock-runtime` で使う場合の注意点は 3 つあります。呼び出しは厳密に同期的です（`background=true` は 400 エラーで失敗します）。サポートされているモデル向けの Web 検索を除き、サーバー側およびあらかじめ設定されたツールは利用できません。アプリケーション推論プロファイルをターゲットとして指定すると 400 エラーが返されます（システム定義の地域およびグローバルのクロスリージョンプロファイルは通常どおり動作します）。

**`bedrock-mantle`**（`bedrock-mantle:CreateInference` で認可）は、次の場合に使います。サーバー側またはあらかじめ設定されたツールが必要な場合、`background=true` を使った非同期で長時間実行される Responses リクエストが必要な場合、ワークロードを分離し、アプリケーションレベルでコストを帰属させるための Projects と Workspaces が必要な場合、あるいは `bedrock-mantle` でのみ利用できるモデルを使う場合です。`bedrock-mantle` は固定のアカウントごとのクォータではなく、高度なスケジューリングとワークキューイングを使うため、初期のスループット上限が高くなります。ただし、実行中のワークロードが完了するまで、リクエストが短時間キューに入ることがあります。どちらのエンドポイントも AWS SigV4 と Bedrock API キーをサポートします。また、PrivateLink のインターフェースエンドポイントを使って VPC 内から呼び出すと、NAT ゲートウェイとインターネットゲートウェイのデータ送信料金を避けられます。

### オンデマンド推論とカスタムモデルのデプロイ

標準のオンデマンド推論は、入力と出力のトークンごとに課金され、予約済みのコンピュートは不要です。以前は、ファインチューニングしたモデルやインポートしたカスタムモデルを呼び出すには、事前に Provisioned Throughput が必要でした。現在は、2025 年 7 月 16 日以降にカスタマイズされたカスタムモデル、またはインポートされた SageMaker AI で学習させたカスタム Amazon Nova モデルについて、Amazon Bedrock はオンデマンド推論向けの**カスタムモデルのデプロイ**もサポートしています。

現在文書化されているリージョンとベースモデルのサポートは、次のとおり限定的です。

- **米国東部（バージニア北部）:** Amazon Nova Lite、Amazon Nova 2 Lite、Amazon Nova Micro、Amazon Nova Pro。
- **米国西部（オレゴン）:** Meta Llama 3.3 70B Instruct。

カスタムモデルのデプロイは、**`CreateCustomModelDeployment` API オペレーション**（または CLI の `aws bedrock create-custom-model-deployment`）を使って行います。このとき、一意のデプロイ名、カスタムモデルの ARN、任意の説明とタグ、冪等性のための `clientRequestToken` を渡します。ステータスが `Active` になったら、返された `customModelDeploymentArn` を推論呼び出しの `modelId` パラメータとして渡します。デプロイを削除（`DeleteCustomModelDeployment`）すると元に戻せず、そのエンドポイントでのオンデマンド推論は停止します。ただし、基になるカスタムモデル自体は削除されません。

### Model Units を使った Provisioned Throughput

ワークロードに固定の時間単位料金で保証されたスループットが必要な場合、またはカスタムモデルがオンデマンドデプロイの対象外の場合は、**Provisioned Throughput** を購入します。料金は次の 3 つの要素によって決まります。

1. **選択したモデル。** カスタムモデルの時間単位の料金は、そのモデルのカスタマイズ元であるベースモデルと同じです。
2. **Model Units（MU）の数。** 各 MU は、そのモデルに対して 1 分あたりに処理される入力トークンと、1 分あたりに生成される出力トークンの固定の容量を提供します。
3. **コミットメント期間。** コミットメントなし（いつでも削除可能）、1 か月、または 6 か月から選べます。期間が長いほど時間単位の割引率が大きくなりますが、コミットメント期間が終わる前に Provisioned Throughput を削除することはできません。削除するまで課金は続きます。

### Bedrock のサービス階層：Reserved、Priority、Standard、Flex

Amazon Bedrock でのベースモデルの推論には、コスト、レイテンシー、可用性を最適化する 4 つのサービス階層があります。オプションの `"service_tier"` パラメータ（`"reserved"`、`"priority"`、`"default"`、`"flex"`）を使って、リクエストごとに階層を選択します。

- **Reserved 階層（`"reserved"`）。** ミッションクリティカルなアプリケーション向けに、99.5% の稼働率を目標とします。1 か月または 3 か月のコミットメントを使い、1K TPM あたりの料金が毎月請求されます。入力 TPM（最小 100,000）と出力 TPM（最小 10,000）を個別に割り当てます。超過したトラフィックは自動的に Standard 階層にオーバーフローします。Reserved の容量はオンデマンドのクォータとは別のものです。プロンプトキャッシングを使う場合、TPM のサイズ設定では、CloudWatch の `InputTokenCount` と `CacheWriteInputTokens` を合計する必要があります。利用するには AWS アカウントチームと連携する必要があり、削除されるまで、アカウントマネージャーの支援を受けて課金が続きます。
- **Priority 階層（`"priority"`）。** 事前の予約なしに、Standard より割高な料金で最も速い応答時間を提供します。**Priority 階層のリクエスト**は Standard および Flex のリクエストより優先されるため、24 時間体制の容量予約を正当化するほどではない顧客向けのワークフローに適しています。
- **Standard 階層（`"default"`、または省略時）。** 日常的な生成、分析、ドキュメント処理に一貫したパフォーマンスを提供するデフォルトの階層です。
- **Flex 階層（`"flex"`）。** 処理時間が長くなっても問題ないワークロード（モデルの評価、要約、エージェントのバックグラウンドタスクなど）向けに、割引価格を提供します。

Priority、Standard、Flex はオンデマンドのモデルクォータを共有します。どの階層がリクエストを処理したかは、API レスポンス、AWS CloudTrail イベント、CloudWatch メトリクスの `ModelId`、`ServiceTier`、`ResolvedServiceTier` で確認できます。この値には、Reserved からの Standard オーバーフローなど、実際にリクエストを処理した階層が記録されます。

### カスタムホスティング向けの SageMaker AI リアルタイムエンドポイント

マネージドな Bedrock のホスティングを超えて、インフラストラクチャとコンテナを完全に制御する必要がある場合は、**Amazon SageMaker AI リアルタイムエンドポイント**が、**対話型で低レイテンシーの要件**を持つワークロードに対応します。モデルは、自動スケーリング、複数インスタンスのプール、GPU パーティショニング、アダプター推論コンポーネント、SageMaker Clarify によるオンライン説明可能性、OpenAI 互換 API、インスタンスとコンテナごとの**推論エンドポイント向けの拡張メトリクス**をサポートする、完全マネージド型のホスティングインスタンスにデプロイします。

## 実際の仕組み

`us-east-1` にある、ファインチューニングした Amazon Nova Pro のチケットルーティングモデルについて、チームは 24 時間の Provisioned Throughput を支払うのではなく、`CreateCustomModelDeployment` でオンデマンドにデプロイします。そして、呼び出し元の緊急度に応じて、標準のランタイムリクエストに `"service_tier": "priority"` または `"flex"` を設定します。以下の Python `boto3` の例は、カスタムモデルをオンデマンド推論用にデプロイし、`bedrock-runtime` で呼び出す方法を示しています。

```python
import uuid
import boto3

REGION = "us-east-1"
CUSTOM_MODEL_ARN = "arn:aws:bedrock:us-east-1:111122223333:custom-model/nova-pro-tickets"

control_client = boto3.client("bedrock", region_name=REGION)
runtime_client = boto3.client("bedrock-runtime", region_name=REGION)

deployment = control_client.create_custom_model_deployment(
    modelDeploymentName="ticket-router-prod",
    modelArn=CUSTOM_MODEL_ARN,
    description="On-demand deployment for ticket classification",
    tags=[
        {"key": "Environment", "value": "Production"},
        {"key": "Project", "value": "TicketRouter"},
    ],
    clientRequestToken=f"deployment-{uuid.uuid4()}",
)

deployment_arn = deployment["customModelDeploymentArn"]
print(f"Created deployment: {deployment_arn}")

# Once status becomes Active, pass deployment_arn as modelId
response = runtime_client.converse(
    modelId=deployment_arn,
    messages=[
        {
            "role": "user",
            "content": [{"text": "Classify ticket: VPN drops every 10 minutes."}],
        }
    ],
)
print(response["output"]["message"]["content"][0]["text"])
```

アーキテクトは 3 つのワークロードを次のように対応させます。

1. **顧客向けのサポートチャット:** Guardrails とクロスリージョン推論のために `bedrock-runtime` を使います。低レイテンシーのピーク時には Priority 階層（`"service_tier": "priority"`）を選び、99.5% の可用性目標と安定した高い TPM が 1 か月または 3 か月の予約を正当化する場合は Reserved 階層を選びます。
2. **ファインチューニングした Nova Pro のチケット分類器:** `us-east-1` で `CreateCustomModelDeployment` を使ってデプロイします。これにより、日中のスパイク時だけトークン単位で支払い、アイドル時の時間単位の Model Unit 料金を避けられます。
3. **GPU チューニングを行う独自のオープンウェイトモデル:** インスタンスの自動スケーリング、GPU パーティション、拡張されたコンテナメトリクスを備えた SageMaker AI リアルタイムエンドポイントにデプロイします。

### モデルのデプロイオプションの比較

| オプション | 課金単位 | 最適な用途 | 主な制約または注意点 |
|---|---|---|---|
| Bedrock オンデマンド + サービス階層 | トークンごと（Standard、Priority の割増、Flex の割引） | 変動するトラフィックや、混在するレイテンシー SLA | Priority、Standard、Flex はオンデマンドのクォータを共有する |
| Bedrock Reserved 階層 | 1K TPM あたりの月額（1 か月または 3 か月） | 99.5% の稼働率を目標とするミッションクリティカルなアプリ | 最小 100K の入力 TPM と 10K の出力 TPM。Standard にオーバーフローする |
| カスタムモデルのオンデマンドデプロイ | トークンごと（コンピュートの予約なし） | 断続的なカスタム Nova または Llama 3.3 70B のワークロード | `us-east-1` と `us-west-2`、および対象となるモデルに限定される |
| Bedrock Provisioned Throughput | Model Unit あたりの時間単位（0、1、6 か月） | 安定した高ボリュームや、対象外のカスタムモデル | コミットメント期間が終わる前には削除できない。削除するまで課金される |
| SageMaker AI リアルタイムエンドポイント | インスタンス時間 | カスタムコンテナ、GPU パーティション、Clarify、アダプター | インスタンスの選択とスケーリングポリシーは自分で管理する |

:::predict 夜間の文書処理は数分で完了しますが、開発用エンドポイントは終日割り当てられたままで、チームは営業時間中に時折負荷が急増すると予想しています。アーキテクトはどのデプロイ方式を比較すべきですか？
想定稼働率、必要容量、レイテンシー目標、サービス階層を基に、on-demand 課金と Provisioned Throughput を比較します。常時割り当てはアイドル時の費用が高くなる一方、一定の速度で継続する容量が必要な場合は on-demand が適さないことがあります。本番トラフィックを移行する前に、実際のリクエストパターンと必要なエンドポイントの動作に照らして判断を検証します。
:::
```oca-lab
{
  "id": "aip22-capacity-choice-v1",
  "type": "branch",
  "title": "推論容量の計画を選ぶ",
  "start": "first",
  "nodes": {
    "first": {
      "prompt": "サポート分類器は短時間のバーストで動き、長いアイドル期間があります。固定のスループット契約はありません。このパターンに合う初期プランはどれですか？",
      "choices": [
        {
          "label": "需要を測定する前に固定容量を購入する。",
          "verdict": "avoid",
          "outcome": "使われない容量に料金を払う可能性があります。",
          "explain": "継続的な需要もスループット目標も決まっていません。"
        },
        {
          "label": "まず on-demand 推論を使い、リクエストパターンを測定する。",
          "verdict": "best",
          "outcome": "アイドル容量を予約せずに基準値を得られます。",
          "explain": "ワークロードは断続的なので、使用量を測ることで次の容量判断に役立ちます。",
          "next": "second"
        }
      ]
    },
    "second": {
      "prompt": "測定の結果、使用量が高く安定しており、予測可能な容量が必要だと分かりました。チームは次に何を評価すべきですか？",
      "choices": [
        {
          "label": "容量の選択肢を比較せず、最初のプランを続ける。",
          "verdict": "avoid",
          "outcome": "そのプランでは新たに必要となった予測可能性を満たせない可能性があります。",
          "explain": "測定されたワークロードとサービス目標が変わっています。"
        },
        {
          "label": "測定された需要と適用可能なサービス階層に照らして Provisioned Throughput を比較する。",
          "verdict": "best",
          "outcome": "観測された負荷と必要なサービス動作に基づいて判断できます。",
          "explain": "容量の契約と階層は、継続的な使用量およびレイテンシー要件と照らして評価します。"
        }
      ]
    }
  }
}
```

:::warning よくある落とし穴
- **トークン単価が下がることを期待して `bedrock-mantle` を選ぶこと。** トークン単価は `bedrock-runtime` と `bedrock-mantle` で同じです。Guardrails やサーバー側ツールと、`background=true` のような機能に基づいて選んでください。
- **Reserved 階層のサイズを決める際に `CacheWriteInputTokens` を無視すること。** プロンプトキャッシュの書き込みトークンは、`InputTokenCount` と並んで Reserved の TPM 予約にカウントされます。これを含めないと、予期しない Standard 階層へのオーバーフローが発生します。
- **アプリケーション推論プロファイルの ARN を `bedrock-runtime` の Responses API に送ること。** そのエンドポイントは、Responses API の呼び出しでアプリケーション推論プロファイルを 400 エラーで拒否します。
- **サポートされていないリージョンにカスタムモデルをオンデマンドでデプロイすること。** カスタムモデルのオンデマンドデプロイは、`us-east-1`（Nova モデル）と `us-west-2`（Llama 3.3 70B Instruct）に制限されています。
- **トラフィックを測定する前に、コミット型の Provisioned Throughput を購入すること。** 1 か月または 6 か月のコミットメントは早期に削除できず、削除するまで課金が続きます。
- **CloudWatch で `ResolvedServiceTier` を見落とすこと。** `ServiceTier` だけを監視すると、Reserved のトラフィックがいつ Standard 階層にオーバーフローしているかがわかりません。
:::

:::exam-lens 試験のポイント
- `bedrock-runtime`（InvokeModel、Converse、Guardrails、インテリジェントなプロンプトルーティング、クロスリージョンプロファイル）と `bedrock-mantle`（サーバー側ツール、`background=true` の非同期 Responses、Projects と Workspaces、ワークキューイング）を区別する。
- 4 つの Bedrock サービス階層（`reserved`、`priority`、`default`、`flex`）、Reserved の最小値（入力 100K TPM、出力 10K TPM、99.5% の稼働率目標、Standard へのオーバーフロー）、共有クォータと個別クォータの違いを理解する。
- カスタムモデルがオンデマンドデプロイの対象となる条件（`CreateCustomModelDeployment`、`modelId` としての `customModelDeploymentArn`）と、Provisioned Throughput の対象となる条件（Model Units、0、1、6 か月のコミットメント）を理解する。
- SageMaker AI リアルタイムエンドポイントが Bedrock のマネージドホスティングより優れる場面（GPU パーティション、カスタムコンテナ、アダプター推論コンポーネント、Clarify による説明可能性、インスタンス単位の自動スケーリング）を理解する。
:::

## まとめ

- `bedrock-runtime` と `bedrock-mantle` はどちらも Mantle エンジンとトークン料金を共有します。API、Guardrails、クロスリージョンのルーティング、非同期またはサーバー側ツールの要件によってエンドポイントを選んでください。
- サービス階層により、リクエストごとにコストとレイテンシーを調整できます（`priority` は速度、`default` は日常的な作業、`flex` はバッチ的な処理を許容する場合の割引）。また、`reserved` で専用の TPM を予約することもできます。
- カスタムモデルのオンデマンドデプロイは、`us-east-1` と `us-west-2` で対象となる Nova および Llama 3.3 70B モデルについて、固定の時間単位料金を不要にします。
- Provisioned Throughput は、1 か月または 6 か月のオプションのコミットメントを伴う時間単位の料金で、Model Unit の容量を保証します。
- カスタムコンテナ、GPU パーティショニング、インスタンス単位の自動スケーリングの制御が必要な場合は、SageMaker AI リアルタイムエンドポイントが引き続き適切な選択肢です。
