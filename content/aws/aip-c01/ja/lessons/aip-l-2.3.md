---
id: aip-l-2.3
exam: aip-c01
exam_version: exam guide AIP-C01 (no version number or date shown on the guide pages read)
objective_ids:
- aip-2.3
lang: ja
title: API Gateway、EventBridge、VPC エンドポイントによるエンタープライズ統合
summary: Amazon API Gateway、Amazon EventBridge のジョブ状態イベント、AWS PrivateLink のインターフェース VPC エンドポイントを使って、プライベートでイベント駆動のエンタープライズ向け生成 AI アーキテクチャを設計する方法を解説します。
origin: ai-draft
sources:
- url: https://docs.aws.amazon.com/apigateway/latest/developerguide/welcome.html
  title: What is Amazon API Gateway?
  checked: 2026-12-06
  expect:
  - stateless client-server communication
  - Amazon Cognito user pools
- url: https://docs.aws.amazon.com/bedrock/latest/userguide/monitoring-eventbridge.html
  title: Monitor Amazon Bedrock job state changes using Amazon EventBridge
  checked: 2026-12-06
  expect:
  - GetModelCustomizationJob
  - GetModelInvocationJob
- url: https://docs.aws.amazon.com/bedrock/latest/userguide/usingVPC.html
  title: Protect your data using Amazon VPC and AWS PrivateLink
  checked: 2026-12-06
  expect:
  - VPC Flow Logs
  - default DNS settings
- url: https://docs.aws.amazon.com/bedrock/latest/userguide/vpc-interface-endpoints.html
  title: Use interface VPC endpoints (AWS PrivateLink) to create a private connection between your VPC and Amazon Bedrock
  checked: 2026-12-06
  expect:
  - Enable Private DNS Name
  - bedrock-agent-runtime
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
ある企業の医療グループは、院内の臨床医向けポータルと夜間のドキュメント処理パイプラインに、生成 AI の機能を組み込んでいます。セキュリティアーキテクトは、推論とナレッジベースへの呼び出しが公開インターネットを完全に経由しないことを求めています。Web クライアントは既存の Amazon Cognito ユーザープールで認証され、AWS WAF による検査を受けます。そして、バックオフィスのバッチワークフローは、Bedrock のジョブが完了したときに、後続の通知を自動的に発行しなければなりません。あなたは、Amazon API Gateway、Amazon EventBridge、AWS PrivateLink のインターフェース VPC エンドポイントを使って、統合レイヤーを設計する必要があります。
:::

## 押さえておくべきこと

### フロントドアとしての Amazon API Gateway

Amazon API Gateway は、AWS Lambda、Amazon EC2、または Web バックエンド上で動作するバックエンドサービスにアクセスするアプリケーションのための、マネージド型のフロントドアとして機能します。トラフィック管理、認可、監視、バージョン管理にわたって、数十万件の同時呼び出しを処理します。AWS Lambda のプロキシ統合とともに、API Gateway は AWS のサーバーレスインフラストラクチャのうち、アプリケーションに面した階層を形成します。

クライアントのやり取りのパターンに合わせて、API の種類を選択します。

- **REST API と HTTP API。** HTTP 上に構築され、標準の HTTP メソッド（`GET`、`POST`、`PUT`、`PATCH`、`DELETE`）を使った**ステートレスなクライアントとサーバーの通信**を行います。
- **WebSocket API。** ステートフルで全二重の通信を実装し、メッセージの内容に基づいて受信メッセージをルーティングします。対話型のストリーミングや永続的なチャット接続に適しています。

エンタープライズのガバナンスとセキュリティのために、API Gateway は IAM ポリシー、Lambda オーソライザー関数、**Amazon Cognito ユーザープール**、**AWS WAF**（Web の脆弱性攻撃からの保護）、**AWS X-Ray**（レイテンシーのトレース）、**AWS CloudTrail**（API の利用と変更の監査）、**Amazon CloudWatch**（アクセスと実行のログ、アラーム）、カスタムドメイン名、カナリアリリースのデプロイ、AWS CloudFormation テンプレートとネイティブに統合されています。

### Amazon EventBridge によるイベント駆動のワークフロー

長時間実行される Bedrock のオペレーションを、密なポーリングループに頼るべきではありません。`GetModelCustomizationJob` や `GetModelInvocationJob` を繰り返し呼び出すと、コンピュートを無駄にし、API のレート制限エラーを招くおそれがあります。代わりに、Amazon Bedrock はジョブの状態変化のイベントを、ベストエフォートでほぼリアルタイムに **Amazon EventBridge** へ発行します。また、EventBridge で AWS サービスのイベントを受信しても料金はかかりません。

現在、EventBridge に配信される Bedrock のイベントは、次の 2 種類のジョブを対象としています。

- **モデルのカスタマイズジョブ**（コンソールまたは `GetModelCustomizationJob` で表示される状態と一致）。
- **バッチ推論ジョブ**（コンソールまたは `GetModelInvocationJob` で表示される状態と一致）。

状態変化のパターンに一致する EventBridge のルールを定義することで、後続のワークフローは API をポーリングすることなく、完了通知を送信したり、後処理の Lambda 関数を起動したり、失敗の通知をルーティングしたりできます。

### Amazon VPC と AWS PrivateLink によるデータの保護

Amazon VPC の中でワークロードを分離すると、公開インターネット上へのデータの露出を防げます。また、セキュリティチームは **VPC フローログ**を使って、ジョブのコンテナに出入りするネットワークトラフィックを監査できます。Amazon Bedrock は、モデルのカスタマイズジョブ、バッチ推論ジョブ、Amazon Bedrock ナレッジベース（インターフェースエンドポイント経由で Amazon OpenSearch Serverless に接続）に対する VPC による保護をサポートします。Bedrock ジョブ向けに VPC を構成する際は、エンドポイントのルートテーブルで**デフォルトの DNS 設定**を維持してください。これにより、標準の Amazon S3 の URL が正しく解決されます。

インターネットゲートウェイ、NAT デバイス、VPN、AWS Direct Connect を使わずに、VPC 内でホストされるアプリケーション（パブリック IP アドレスを持たないプライベートな Lambda 関数や EC2 サービスなど）を Bedrock に接続するには、**AWS PrivateLink** を利用した**インターフェース VPC エンドポイント**を作成します。PrivateLink は、選択したサブネット内の複数のアベイラビリティーゾーンに、リクエスター管理のエンドポイントのネットワークインターフェースをプロビジョニングします。分離するだけでなく、VPC インターフェースエンドポイントを使ってトラフィックを AWS のネットワーク内にとどめることで、NAT ゲートウェイとインターネットゲートウェイのデータ送信料金を避けられます。

### Bedrock のインターフェースエンドポイントのサービス名、DNS、ポリシー

Amazon Bedrock は、API のサーフェスごとに個別の PrivateLink サービス名を提供します（複数のアベイラビリティーゾーンにまたがって利用可能）。また、`us-east-1`、`us-east-2`、`us-west-2`、`ca-central-1`、`us-gov-east-1`、`us-gov-west-1` では FIPS 版も提供しています。

- `com.amazonaws.{region}.bedrock`（コントロールプレーン）
- `com.amazonaws.{region}.bedrock-runtime`（ランタイムの推論）
- `com.amazonaws.{region}.bedrock-mantle`（Mantle エンドポイント API）
- `com.amazonaws.{region}.bedrock-agent`（Agents のビルド時 API）
- `com.amazonaws.{region}.bedrock-agent-runtime`（**`bedrock-agent-runtime`** 経由の Agents とナレッジベースのランタイム）
- `com.amazonaws.{region}.bedrock-fips` と `com.amazonaws.{region}.bedrock-runtime-fips`（FIPS 準拠）

DNS の構成によって、既存のアプリケーションコードを変更する必要があるかどうかが決まります。

- **プライベート DNS が有効。** VPC エンドポイントで **Enable Private DNS Name** を選択すると、標準のリージョン DNS 名（`bedrock-runtime.{region}.amazonaws.com` や `bedrock-mantle.{region}.api.aws` など）が、コードを変更することなく自動的にプライベートなインターフェースエンドポイントを経由するようになります。
- **プライベート DNS が無効。** CLI や SDK の呼び出しでは、宛先を明示的に上書きしなければなりません。AWS CLI では `--endpoint-url`、`boto3` では `endpoint_url` を使い、`https://{vpce-id}.bedrock-runtime.{region}.vpce.amazonaws.com` を指定します。

最後に、許容的なデフォルトのポリシーを置き換えるために、カスタムの **VPC エンドポイントポリシー**（インターフェースエンドポイントに付与するリソースベースの IAM ポリシー）を付与します。エンドポイントポリシーは、そのエンドポイントを通過できるプリンシパル（AWS アカウント、IAM ユーザー、IAM ロール）、アクション（`bedrock:InvokeModel`、`bedrock:InvokeModelWithResponseStream`、`bedrock-mantle:CreateInference` など）、リソースを制限します。

## 実際の仕組み

プライベートな `bedrock-runtime` インターフェースエンドポイントで最小権限を強制するため、デフォルトのフルアクセスポリシーではなく、推論アクションだけを許可するカスタムの VPC エンドポイントポリシーを付与します。

```json
{
  "Version": "2012-10-17",
  "Statement": [
    {
      "Principal": "*",
      "Effect": "Allow",
      "Action": [
        "bedrock:InvokeModel",
        "bedrock:InvokeModelWithResponseStream"
      ],
      "Resource": "*"
    }
  ]
}
```

セグメント化された VPC で Private DNS が無効になっている場合、プライベートサブネット内の AWS Lambda 関数は、`endpoint_url` を使ってインターフェースエンドポイントを明示的に指定します。

```python
import boto3

MODEL_ID = "MODEL_ID"

client = boto3.client(
    "bedrock-runtime",
    region_name="us-east-1",
    endpoint_url="https://vpce-029dea71225152fde.bedrock-runtime.us-east-1.vpce.amazonaws.com",
)

response = client.converse(
    modelId=MODEL_ID,
    messages=[{"role": "user", "content": [{"text": "Summarize discharge instructions."}]}],
)
print(response["output"]["message"]["content"][0]["text"])
```

臨床医向けとバッチのアーキテクチャでは、各部品が次のように連携します。

1. **入口と認証:** 臨床医向けポータルは、AWS WAF、Amazon Cognito ユーザープール、CloudWatch のログ、X-Ray のトレースで保護された、Amazon API Gateway の REST API または WebSocket API を呼び出します。
2. **プライベートな「コンピュートから Bedrock へ」の経路:** プライベートな VPC サブネット内の Lambda プロキシ統合が、AWS PrivateLink のインターフェースエンドポイント経由で `bedrock-runtime` と `bedrock-agent-runtime` を呼び出します。これにより、公開インターネットの経由と NAT の送信料金を避けられます。
3. **非同期ジョブのオーケストレーション:** 夜間のバッチ推論ジョブとモデルのカスタマイズジョブは、状態変化を Amazon EventBridge に発行します。これにより、`GetModelInvocationJob` や `GetModelCustomizationJob` をポーリングすることなく、後続の通知がトリガーされます。

### エンタープライズ統合コンポーネントの比較

| コンポーネント | 主な役割 | セキュリティと可観測性 | 運用上の利点 |
|---|---|---|---|
| API Gateway（REST/HTTP） | Web と Lambda プロキシ向けのステートレスなフロントドア | Cognito、IAM、Lambda オーソライザー、WAF、CloudTrail、X-Ray | トラフィック管理、スロットリング、カナリアロールアウト |
| API Gateway（WebSocket） | ステートフルで全二重のクライアントメッセージング | IAM、Lambda オーソライザー、CloudWatch の実行ログ | リアルタイムのやり取りに向けたコンテンツベースのルーティング |
| Amazon EventBridge | ほぼリアルタイムのジョブ状態イベントのルーティング | IAM のリソースルール。AWS のイベントは無料 | ポーリングループとレート制限のスパイクを排除する |
| PrivateLink VPC エンドポイント | VPC から Bedrock へのプライベートなネットワーク経路 | エンドポイントの IAM ポリシー、VPC フローログ、任意の FIPS | インターネットや NAT ゲートウェイが不要。データ送信料金を削減する |

:::predict サービスチームはチケットアシスタント用の公開 HTTPS エントリーポイントを必要としています。一方、モデル呼び出しはプライベートな AWS 接続に限定する必要があります。この二つの境界はどのコンポーネントで処理すべきですか？
アプリケーションの入口に API Gateway を置き、モデル API のプライベートな通信には PrivateLink 経由の Bedrock interface VPC エンドポイントを使います。意図したアクセスに合わせてエンドポイント DNS とポリシーを設定し、リクエスト経路の外で継続すべき処理に限ってイベント駆動型ワークフローを使います。これにより、クライアントの入口とサービスへのプライベートアクセスを明確に分けられます。
:::
```oca-lab
{
  "id": "aip23-private-integration-v1",
  "type": "branch",
  "title": "プライベートなモデルリクエストを経路制御する",
  "start": "first",
  "nodes": {
    "first": {
      "prompt": "ブラウザー上のチケットアシスタントは、バックエンドサービスに届く前に HTTPS のアプリケーション入口を必要としています。この入口を担当すべきコンポーネントはどれですか？",
      "choices": [
        {
          "label": "アプリケーションの入口に API Gateway を配置する。",
          "verdict": "best",
          "outcome": "クライアントのリクエストに、管理された HTTPS の入口を設けられます。",
          "explain": "API Gateway がアプリケーション向け API の境界を担います。",
          "next": "second"
        },
        {
          "label": "モデルエンドポイントをブラウザーアプリケーションの API として直接公開する。",
          "verdict": "avoid",
          "outcome": "設計が想定されたアプリケーションの入口を経由しません。",
          "explain": "このレッスンでは、アプリケーションの入口の役割を API Gateway に割り当てています。"
        }
      ]
    },
    "second": {
      "prompt": "バックエンドのモデル呼び出しでは VPC からプライベート接続を使う必要があります。チームはどのネットワーク経路を設定すべきですか？",
      "choices": [
        {
          "label": "バックエンドの認証だけに頼り、公開インターネット経由で呼び出す。",
          "verdict": "avoid",
          "outcome": "モデルの通信が、要求されたプライベート経路を使いません。",
          "explain": "アプリケーション認証だけではプライベートなネットワーク接続は作られません。"
        },
        {
          "label": "AWS PrivateLink 経由で Bedrock interface VPC エンドポイントを使い、その DNS とポリシーを設定する。",
          "verdict": "best",
          "outcome": "バックエンドからのモデル通信がプライベートエンドポイントの経路を通ります。",
          "explain": "interface エンドポイントがサービスへのプライベートアクセスを提供し、DNS とエンドポイントポリシーで利用方法を制御します。"
        }
      ]
    }
  }
}
```

:::warning よくある落とし穴
- **ワークロードが Agents やナレッジベースも呼び出す場合に、`bedrock-runtime` だけを作成すること。** Agents とナレッジベースのランタイム呼び出しには `com.amazonaws.{region}.bedrock-agent-runtime` が必要です（ビルド時の呼び出しには `bedrock-agent` が必要です）。また、`bedrock-mantle` には独自の `bedrock-mantle` インターフェースエンドポイントが必要です。
- **`endpoint_url` を更新せずにプライベート DNS を無効のままにすること。** **Enable Private DNS Name** を有効にしないと、標準の SDK 呼び出しは依然として公開のリージョンエンドポイントを解決しようとし、分離されたサブネットで失敗します。
- **`bedrock-mantle` の VPC エンドポイントポリシーで間違った IAM アクションを使うこと。** Mantle エンドポイントでは `bedrock:InvokeModel` ではなく `bedrock-mantle:CreateInference` が必要です。
- **VPC のデフォルトのルートテーブルの DNS 設定を上書きすること。** デフォルトの DNS 設定を変更すると、Bedrock の VPC ジョブ実行中に標準の Amazon S3 の URL が解決されなくなります。
- **`GetModelInvocationJob` や `GetModelCustomizationJob` を密なループでポーリングすること。** EventBridge が状態変化を自動的に配信するのに、ポーリングを行うとスロットリングのリスクがあり、Lambda の実行時間を無駄にします。
:::

:::exam-lens 試験のポイント
- API Gateway のフロントドアの機能を理解する（REST/HTTP はステートレス、WebSocket はステートフル、Cognito、IAM、Lambda オーソライザー、WAF、X-Ray、CloudTrail、カナリアデプロイ、Lambda プロキシ統合）。
- EventBridge が、Bedrock のモデルカスタマイズジョブとバッチ推論ジョブについて、ほぼリアルタイムでベストエフォートの状態変化を受け取ること（AWS のイベントは無料）を理解する。
- Bedrock の 5 つの PrivateLink エンドポイントのサービス接尾辞（`bedrock`、`bedrock-runtime`、`bedrock-mantle`、`bedrock-agent`、`bedrock-agent-runtime`）、FIPS 版、`Enable Private DNS Name` と `endpoint_url` の違い、VPC フローログ、カスタムのエンドポイントポリシーを理解する。
- PrivateLink のインターフェースエンドポイント経由で Bedrock のトラフィックを流すと、NAT ゲートウェイとインターネットゲートウェイの送信料金がかからなくなることを理解する。
:::

## まとめ

- Amazon API Gateway は、Cognito、IAM、Lambda による認可、WAF による保護、カナリアデプロイ、X-Ray のトレースを備えた、スケーラブルなフロントドアを生成 AI アプリに提供します。
- Amazon EventBridge は、ほぼリアルタイムの Bedrock のジョブ状態変化でワークフローをトリガーすることにより、`GetModelCustomizationJob` と `GetModelInvocationJob` のポーリングを不要にします。
- AWS PrivateLink のインターフェースエンドポイントは、コントロールプレーン、ランタイム、Mantle、Agents のトラフィックを、複数のアベイラビリティーゾーンにまたがって公開インターネットから遠ざけます。
- Private DNS を有効にすると、標準の Bedrock のホスト名が透過的にルーティングされます。一方、カスタムの VPC エンドポイントポリシーは、どのプリンシパルとアクションがプライベートエンドポイントを通過できるかを強制します。
