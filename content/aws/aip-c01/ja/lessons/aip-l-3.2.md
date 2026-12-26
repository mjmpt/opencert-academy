---
id: aip-l-3.2
exam: aip-c01
exam_version: exam guide AIP-C01 (no version number or date shown on the guide pages read)
objective_ids:
- aip-3.2
lang: ja
title: Amazon Bedrock におけるデータセキュリティ：分離、暗号化、VPC、IAM
summary: Amazon Bedrock が、Model Deployment Account、AWS KMS による暗号化、Amazon VPC と AWS PrivateLink のエンドポイント、最小権限の IAM ポリシーを使って顧客データをどのように保護するかを解説します。
origin: ai-draft
sources:
- url: https://docs.aws.amazon.com/bedrock/latest/userguide/data-protection.html
  title: Data protection
  checked: 2026-12-06
  expect:
  - Model Deployment Account
  - recommend TLS 1.3
- url: https://docs.aws.amazon.com/bedrock/latest/userguide/data-encryption.html
  title: Data encryption
  checked: 2026-12-06
  expect:
  - customModelKmsKeyId field
  - customerEncryptionKeyArn field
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
  - VPC endpoint policy
- url: https://docs.aws.amazon.com/bedrock/latest/userguide/security_iam_id-based-policy-examples.html
  title: Identity-based policy examples for Amazon Bedrock
  checked: 2026-12-06
  expect:
  - least-privilege permissions
  - IAM Access Analyzer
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
ある医療テクノロジーのチームは、臨床メモの要約サービスを、概念実証の段階から、Amazon Bedrock 上の本番環境へ移行しています。アーキテクチャのセキュリティレビューの中で、3 つの必須の管理策が浮かび上がりました。1 つ目は、サードパーティの基盤モデルプロバイダーが、患者のプロンプト、補完、Bedrock のログを読めないことを文書で保証すること、そして通信には FIPS 140-3 で検証された暗号が使われていることです。法務部門がこれを求めています。2 つ目は、カスタムモデル、エージェント、ナレッジベースの取り込み、評価ジョブに対して、顧客管理の AWS KMS キーによる保管時の暗号化を行うこと、そしてプライベートなアプリケーションのサブネットからのインターネットへの送信をゼロにすることです。セキュリティエンジニアリングチームがこれを求めています。3 つ目は、IAM の監査で、アプリケーションの Lambda 実行ロールに、承認済みのプロビジョニング済みモデルに限定されたスコープ付きのポリシーではなく、`AmazonBedrockFullAccess` のマネージドポリシーがアタッチされていたことが判明したことです。あなたは、これらの制御をアーキテクチャに組み込まなければなりません。
:::

## 押さえておくべきこと

### 責任共有モデルと Model Deployment Account

Amazon Bedrock のデータ保護は、AWS の責任共有モデルに従います。AWS はグローバルなインフラストラクチャと Bedrock サービスを保護し、お客様は、コンテンツを管理し、AWS リソース全体でセキュリティ設定を構成します。Bedrock における中核的なアーキテクチャ上の保証は **Model Deployment Account** です。Amazon Bedrock が稼働している各 AWS リージョンでは、Amazon Bedrock のサービスチームが、モデルプロバイダーごとに 1 つの分離された Model Deployment Account を所有し、運用します。プロバイダーが AWS にモデルを提供すると、Bedrock はプロバイダーの推論およびトレーニングのソフトウェアを、そのアカウントに深いコピーとして作成します。モデルプロバイダーは Model Deployment Account にアクセスできないため、Bedrock のログ、顧客のプロンプト、補完を読むことはできません。

通信と運用の衛生管理については、AWS は、AWS リソースとのすべての通信に TLS 1.2 を要求し、TLS 1.3 を推奨しています。規制によって、CLI や API の呼び出しに FIPS 140-3 で検証された暗号モジュールが義務付けられている場合は、FIPS エンドポイントを経由して接続します（`us-east-1`、`us-east-2`、`us-west-2`、`ca-central-1`、`us-gov-east-1`、`us-gov-west-1` などのサポートされているリージョンの `bedrock-fips` と `bedrock-runtime-fips`）。AWS はまた、アカウントで MFA を有効にすること、AWS CloudTrail でアクティビティを監査すること、Amazon Macie で機密性の高い S3 データを発見すること、そして、機密の値（顧客のメールアドレスなど）をリソースタグや自由形式の `Name` フィールドに決して入れないことを推奨しています。これらのフィールドは、請求ログや診断ログに表示されることがあるためです。同様に、外部サーバーに送信される URL の中に認証情報を埋め込んではいけません。

### AWS KMS による転送中と保管時の暗号化

AWS 内のすべてのネットワーク間の転送中のデータは、TLS 1.2 の暗号化をサポートし、API とコンソールのリクエストは SSL/TLS で実行されます。Bedrock がトレーニングやデプロイの間にお客様のリソースにアクセスするときは、お客様がサービスに渡した IAM ロールを引き受けます。

保管時の暗号化については、AWS Key Management Service（AWS KMS）が Bedrock のリソースとそれを支えるデータストアを保護します。コンソールではなく API を通じてリソースを作成する場合、操作によって、顧客管理の KMS キーに対するパラメータ名が異なります。

- **モデルのカスタマイズジョブとカスタムモデル**: `CreateModelCustomizationJob` で `customModelKmsKeyId` を指定します（後で `GetModelCustomizationJob` で確認します）。
- **エージェント**: `CreateAgent` で `customerEncryptionKeyArn` を指定します（`GetAgent` で確認します）。
- **ナレッジベースのデータソースの取り込み**: `CreateDataSource` または `UpdateDataSource` で `kmsKeyArn` を指定します（`GetIngestionJob` で確認します）。
- **モデルの評価ジョブ**: `CreateEvaluationJob` で `customerEncryptionKeyId` を指定します。
- **支援するストレージ**: コレクションの作成時に、Amazon OpenSearch Service のベクトルコレクションを保管時に暗号化します。モデルのカスタマイズのデータセットとナレッジベースのデータソースには S3 の SSE-KMS を使います。サードパーティのベクトルストアの認証情報には AWS Secrets Manager を使います。

### Amazon VPC と AWS PrivateLink によるプライベート接続

トラフィックを公開インターネットから遠ざけ、VPC フローログを使ってネットワークのフローを監視するために、Bedrock のワークロードを Amazon VPC の内部にデプロイし、**AWS PrivateLink** のインターフェース VPC エンドポイント経由で接続します。VPC を使うと、モデルのカスタマイズジョブ、バッチ推論ジョブ、Amazon OpenSearch Serverless に接続するナレッジベースを保護できます。Bedrock 向けに VPC を構成する際は、標準の Amazon S3 の URL が正しく解決されるように、エンドポイントのルートテーブルで既定の DNS 設定を維持してください。

インターフェース VPC エンドポイントは、選択した各サブネットにリクエスター管理のネットワークインターフェースを配置します。これにより、パブリック IP アドレス、インターネットゲートウェイ、NAT デバイス、VPN、Direct Connect を持たないプライベートサブネット内のインスタンスや Lambda 関数が、プライベートに Bedrock に到達できます。Bedrock は、API のカテゴリごとに、個別のインターフェースエンドポイントのサービス名を提供します。

- `com.amazonaws.<region>.bedrock`（コントロールプレーンの API オペレーション）
- `com.amazonaws.<region>.bedrock-runtime`（ランタイムの推論オペレーション）
- `com.amazonaws.<region>.bedrock-mantle`（Bedrock Mantle の API オペレーション）
- `com.amazonaws.<region>.bedrock-agent`（Agents のビルド時のオペレーション）
- `com.amazonaws.<region>.bedrock-agent-runtime`（Agents のランタイムのオペレーション）
- `com.amazonaws.<region>.bedrock-fips` と `com.amazonaws.<region>.bedrock-runtime-fips`（FIPS エンドポイント）

インターフェースエンドポイントを作成するときは、**Enable Private DNS Name** を選択するかどうかを決めます。プライベート DNS を有効にすると、標準のリージョン DNS 名（`bedrock-runtime.<region>.amazonaws.com` や `bedrock-mantle.<region>.api.aws` など）がプライベートエンドポイントの ENI に直接解決されるため、既存の SDK や CLI のコードは変更せずに動作します。プライベート DNS を有効にしない場合、呼び出し元は、AWS CLI では `--endpoint-url`、`boto3` では `endpoint_url` を使って、接続先を明示的に上書きしなければなりません。

また、インターフェースエンドポイントにリソースベースの **VPC エンドポイントポリシー**をアタッチして、そのエンドポイントを通過できるプリンシパル、アクション、リソースを制御できます。既定のエンドポイントポリシーは、Amazon Bedrock へのフルアクセスを許可しています。これをスコープ付きのポリシーに置き換えると（たとえば `bedrock:InvokeModel` と `bedrock:InvokeModelWithResponseStream` のみを許可する）、VPC 内のアイデンティティが広範な IAM の権限を持っていても、ネットワークレベルの境界が提供されます。

### 階層をまたぐセキュリティの制御

| セキュリティの階層 | 主な AWS の仕組み | 制限する対象 | 重要な運用上の詳細 |
|---|---|---|---|
| プロバイダーの分離 | Model Deployment Account | モデルプロバイダーによるプロンプト、補完、ログへのアクセス | プロバイダーとリージョンごとに Amazon Bedrock チームが所有し、運用する |
| ネットワークの転送 | PrivateLink インターフェース VPC エンドポイント | VPC と Bedrock API の間のトラフィックの経路 | `bedrock`、`bedrock-runtime`、`bedrock-mantle`、`bedrock-agent`、`bedrock-agent-runtime` をサポートする |
| ネットワークの境界 | VPC エンドポイントポリシー | エンドポイントを通過できるプリンシパル、アクション、リソース | インターフェースエンドポイントにアタッチされるリソースベースのポリシー。既定ではフルアクセス |
| ID の権限 | IAM のアイデンティティベースのポリシー | ユーザーやロールが特定のモデル ARN に対して実行できるアクション | `InvokeModel` を拒否すると、`Converse` と `StartAsyncInvoke` もブロックされる |
| 保管時のデータ | 顧客管理の AWS KMS キー | モデル、エージェント、取り込み、評価、S3 の暗号化 | パラメータ名は API によって異なる（`customModelKmsKeyId`、`customerEncryptionKeyArn`、`kmsKeyArn`） |

### 最小権限の IAM のアイデンティティベースのポリシー

既定では、IAM ユーザーとロールには、Bedrock のリソースを呼び出したり管理したりする権限がありません。`AmazonBedrockFullAccess` や `AmazonBedrockReadOnly` などの AWS マネージドポリシーは、初期設定を速くしますが、本番のワークロードでは、最小権限の原則に従ったお客様管理のポリシーに移行しなければなりません。

人間のコンソールユーザーと、プログラムによるワークロードを分けてください。コンソールユーザーには、読み取りと一覧表示のアクションが必要です（Playground のチャットのために `bedrock:ListFoundationModels`、`bedrock:ListInferenceProfiles`、`bedrock:ListGuardrails`、`sagemaker:ListHubContents` や、`aws:CalledViaLast` が `bedrock.amazonaws.com` と等しいという条件付きの `aws-marketplace:ViewSubscriptions` と `aws-marketplace:Subscribe` など）。そうでないと、コンソールが正しく表示されません。CLI と SDK のアプリケーションロールは、コンソールの探索用のアクションを省略し、特定のモデルまたはプロビジョニング済みモデルの ARN に対して必要な、正確な推論のアクションだけを付与します（たとえば `arn:aws:bedrock:us-east-1:111122223333:provisioned-model/my-provisioned-model`）。

承認されていないモデルをブロックするには、`bedrock:InvokeModel`、`bedrock:InvokeModelWithResponseStream`、`bedrock:CreateModelInvocationJob` を対象とする明示的な `Deny` のステートメントを追加します。`InvokeModel` を拒否すると、`Converse` と `StartAsyncInvoke` も自動的にブロックされます。あるいは、`bedrock:InvokeModel*` を使い、`bedrock:Converse` と `bedrock:ConverseStream` を明示的に含めることもできます。IAM の変更をデプロイする前に、**IAM Access Analyzer** の 100 を超えるチェックで、JSON の構文とベストプラクティスを検証してください。また、必要な場合は、IAM の条件を使って SSL/TLS や MFA を強制してください。

## 実際の仕組み

臨床の要約を行う Lambda のロールをロックダウンするため、承認されたプロビジョニング済みモデルの ARN に対してのみ推論を許可し、承認されていないオンデマンドの基盤モデルへの直接の呼び出しを明示的に拒否する、最小権限の IAM のアイデンティティベースのポリシーをアタッチします。

```json
{
  "Version": "2012-10-17",
  "Statement": [
    {
      "Sid": "ProvisionedThroughputModelInvocation",
      "Effect": "Allow",
      "Action": [
        "bedrock:InvokeModel",
        "bedrock:InvokeModelWithResponseStream"
      ],
      "Resource": "arn:aws:bedrock:us-east-1:111122223333:provisioned-model/my-provisioned-model"
    },
    {
      "Sid": "DenyUnapprovedFoundationModels",
      "Effect": "Deny",
      "Action": [
        "bedrock:InvokeModel",
        "bedrock:InvokeModelWithResponseStream",
        "bedrock:CreateModelInvocationJob"
      ],
      "Resource": "arn:aws:bedrock:*::foundation-model/*"
    }
  ]
}
```

VPC の `com.amazonaws.us-east-1.bedrock-runtime` インターフェースエンドポイントでプライベート DNS が無効になっている場合は、Lambda 関数内の `boto3` クライアントに明示的な `endpoint_url` を設定し、NAT やインターネットゲートウェイを必要とせずに、トラフィックが VPC の内部にとどまるようにします。

```python
import boto3

MODEL_ID = "arn:aws:bedrock:us-east-1:111122223333:provisioned-model/my-provisioned-model"

client = boto3.client(
    "bedrock-runtime",
    region_name="us-east-1",
    endpoint_url="https://vpce-029dea71225152fde.bedrock-runtime.us-east-1.vpce.amazonaws.com",
)

response = client.converse(
    modelId=MODEL_ID,
    messages=[{"role": "user", "content": [{"text": "Summarize the discharge note."}]}],
)
```

両方の制御が互いを補完している点に注目してください。VPC エンドポイントは、ネットワークのパケットが決して公開インターネットを通らないことを保証します。一方、IAM ポリシーは、アプリケーションコードが別の `modelId` を渡したとしても、承認されていない基盤モデルへのアクセスを Bedrock が拒否することを保証します。

:::predict 証拠: private application が VPC エンドポイント経由で Bedrock に接続する必要がありますが、アプリケーションの変更によって未承認のモデル ID が指定される可能性もあります。この別々のリスクに対応する control を二つ挙げてください。
VPC エンドポイントを使ってサービス経路を private に保ち、IAM condition を適用して許可するモデルリソースを制限します。両方の control を検証します。リクエストがエンドポイントを通ることと、未承認モデルへのリクエストが拒否されることを確認します。network routing と認可はリクエストの異なる部分を制御します。
:::

:::warning よくある落とし穴
- **リソースタグや `Name` フィールドに PII や認証情報を入れること**: タグや自由形式の `Name` フィールドの値は、請求ログや診断ログに伝播する可能性があり、機密性の高い顧客データが漏えいします。
- **Agents やコントロールプレーンの API を使うときに、`bedrock-runtime` の VPC エンドポイントだけを作成すること**: 各 API のサーフェスは個別のインターフェースエンドポイント（`bedrock`、`bedrock-runtime`、`bedrock-mantle`、`bedrock-agent`、`bedrock-agent-runtime`）を使うため、エンドポイントが欠けていると、プライベートサブネットでタイムアウトが発生します。
- **プライベート DNS が無効な場合に `endpoint_url` を指定し忘れること**: VPC エンドポイントでプライベート DNS を有効にしないと、`endpoint_url` を明示的に設定しない限り、標準のリージョンのホスト名は公開 DNS での解決を試み、分離されたサブネットの中で失敗します。
- **`InvokeModel` だけを拒否し、`Converse` の動作を認識せず、バッチジョブを見落とすこと**: `InvokeModel` を拒否すると `Converse` と `StartAsyncInvoke` はブロックされますが、バッチ推論の経路を塞ぐために、`bedrock:CreateModelInvocationJob` を含めてください（明確さのために `bedrock:Converse`/`ConverseStream` も含めます）。
- **コンソールのユーザーに API 専用の最小限のポリシーをアタッチすること**: Bedrock のコンソールや Playground を使う開発者には、読み取りと一覧表示の権限と、Marketplace のサブスクリプションの権限（`aws:CalledViaLast`）が必要です。そうでないと、コンソールのページが読み込まれません。
:::

:::exam-lens 試験のポイント
- **Model Deployment Account** を理解する。リージョンとモデルプロバイダーごとに Amazon Bedrock チームが所有する分離されたアカウントで、モデルプロバイダーがプロンプト、補完、ログにアクセスすることを防ぎます。
- どの **AWS KMS のパラメータ**がどの API に属するかを知る（`CreateModelCustomizationJob` の `customModelKmsKeyId`、`CreateAgent` の `customerEncryptionKeyArn`、`CreateDataSource` と `UpdateDataSource` の `kmsKeyArn`、`CreateEvaluationJob` の `customerEncryptionKeyId`）。また、S3 の SSE-KMS と Secrets Manager も理解する。
- **PrivateLink のインターフェース VPC エンドポイント**（インターネットゲートウェイや NAT を使わないプライベートな接続、FIPS 版の `bedrock-fips` と `bedrock-runtime-fips`、プライベート DNS と `endpoint_url` の違い）と、**VPC エンドポイントポリシー**（エンドポイントの境界でのリソースベースのアクセス制御）を区別する。
- **最小権限の IAM** のパターンを知る。`Resource` を特定のモデルまたは `provisioned-model` の ARN に限定し、承認されていないモデルには明示的な `Deny` のステートメントを使い、**IAM Access Analyzer** でポリシーを検証する。
- 通信の標準を覚える。**TLS 1.2 は必須、TLS 1.3 は推奨**であり、規制対象の CLI や API のトラフィックには FIPS 140-3 のエンドポイントを使います。
:::

## まとめ

- モデルプロバイダーは Model Deployment Account にアクセスできないため、お客様のプロンプト、補完、ログは、プロバイダーから見えないように保護されます。
- Bedrock は転送中に TLS 1.2 以上を強制し（TLS 1.3 を推奨）、サポートされているリージョンで FIPS エンドポイントを提供し、カスタマイズ、エージェント、ナレッジベースの取り込み、評価、S3 にわたって顧客管理の AWS KMS キーと統合されています。
- AWS PrivateLink を利用したインターフェース VPC エンドポイントは、Bedrock の API 呼び出しを公開インターネットから分離し、カスタムの VPC エンドポイントポリシーをサポートします。
- プライベート DNS を有効にすると、標準のリージョンの SDK エンドポイントが、コードを変更せずに VPC エンドポイント経由でルーティングされます。一方、プライベート DNS を無効にすると、`endpoint_url` を渡す必要があります。
- 最小権限の IAM ポリシーは、推論のアクションを承認されたモデルまたはプロビジョニング済みモデルの ARN にスコープし、明示的な `Deny` のステートメントで承認されていないモデルをブロックし、IAM Access Analyzer で検証します。
