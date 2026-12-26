---
id: aip-l-2.5b
exam: aip-c01
exam_version: exam guide AIP-C01 (no version number or date shown on the guide pages read)
objective_ids:
- aip-2.5
lang: ja
title: Bedrock の開発者ツール：Q Developer、API キー、CloudFormation、プレイグラウンド
summary: Amazon Q Developer、Bedrock のプレイグラウンド、AWS SDK、短期と長期の API キー、再現可能な Bedrock のデプロイのための CloudFormation テンプレートの使い方を解説します。
origin: ai-draft
sources:
- url: https://docs.aws.amazon.com/amazonq/latest/qdeveloper-ug/what-is.html
  title: What is Amazon Q Developer?
  checked: 2026-12-06
  expect:
  - inline code completions
  - AWS Builder ID
- url: https://docs.aws.amazon.com/bedrock/latest/userguide/creating-resources-with-cloudformation.html
  title: Create Amazon Bedrock resources with AWS CloudFormation
  checked: 2026-12-06
  expect:
  - CloudFormation namespaces
  - control-plane resources
- url: https://docs.aws.amazon.com/bedrock/latest/userguide/playgrounds.html
  title: Generate responses in the console using playgrounds
  checked: 2026-12-06
  expect:
  - console playgrounds
  - provisioned throughput
- url: https://docs.aws.amazon.com/bedrock/latest/userguide/getting-started-api.html
  title: Get started with the API
  checked: 2026-12-06
  expect:
  - Cryptographically sign
  - IAM Identity Center
- url: https://docs.aws.amazon.com/bedrock/latest/userguide/api-keys.html
  title: API keys
  checked: 2026-12-06
  expect:
  - Amazon Bedrock API keys
  - bearer token instead of AWS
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
新しく結成されたエンジニアリングチームは、Amazon Bedrock で最初の生成 AI アプリケーションを構築しています。開発者はコンソールで素早くプロンプトを反復したいと考えています。Python のサービスを書く間は IDE でコードの支援を受けたいと考えています。初日から IAM Identity Center のプロファイルを完全に設定しなくても、ローカルで素早く API をテストしたいと考えています。さらに、エージェント、ナレッジベース、フロー、ガードレールを開発環境から本番へ昇格させるための、再現可能な Infrastructure as Code のパイプラインも必要としています。アーキテクチャレビューの最中に、ある開発者が、ファインチューニングしたモデルがコンソールのプレイグラウンドに表示されない理由を尋ねました。また、セキュリティチームは、IAM ユーザーのアクセスキーがハードコードされたドラフトのスクリプトにフラグを立てました。あなたは、各フェーズに適した開発者ツールを選び、安全な認証情報とインフラストラクチャの運用方法を確立しなければなりません。
:::

## 押さえておくべきこと

### IDE の Amazon Q Developer

Amazon Q Developer は、Amazon Bedrock 上に構築された（Bedrock の自動的な悪用検知を含む）生成 AI の対話アシスタントです。AWS のアーキテクチャ、ドキュメント、リソース、ベストプラクティスに関する知識で拡張されています。サポートされている IDE（Visual Studio Code、JetBrains の IDE、AWS Toolkit 経由の Visual Studio、およびプレビュー版の Eclipse）の中で、開発者はコードについて会話したり、インラインのコード補完を受け取ったり、新しいコードを生成したり、セキュリティの脆弱性をスキャンしたり、コードのアップグレード、デバッグ、最適化を実行したりできます。個人の開発者は、AWS アカウントがなくても AWS Builder ID を使って無料でサインインできます。また、組織は Amazon Q Developer Pro のサブスクリプションを利用できます。AWS が文書化している 2 つの製品の更新にも注意してください。AWS マネジメントコンソールで以前は Q Developer と表示されていたコンソールのチャット機能は、現在は AWS アシスタントになっています。また、AWS は 2027 年 4 月 30 日をもって Amazon Q Developer の IDE プラグインのサポートを終了する予定で、エージェント型のコーディング、チャット、MCP のサポートには Kiro を推奨しています。

### Bedrock コンソールのプレイグラウンド

Amazon Bedrock コンソールには、アプリケーションコードを書く前に、サポートされている基盤モデルに対してプロンプトを素早く試し、応答をテストするための、組み込みのプレイグラウンドが含まれています。ただし、プレイグラウンドには明示的な制限があります。**カスタムモデル**（ファインチューニングした画像生成モデルなど）は、コンソールのプレイグラウンドではサポートされていません。モデルをカスタマイズし、そのために Provisioned Throughput を購入した後は、コンソールのプレイグラウンドではなく、Bedrock API を通じてプログラムでテストして呼び出す必要があります。

### AWS SDK、CLI、プログラムによる認証情報の衛生管理

コンソールでのテストからアプリケーションコードに移るため、AWS は AWS Command Line Interface（AWS CLI）、言語ごとの AWS SDK、および Amazon SageMaker AI のノートブックを提供しています。AWS SDK は、すべてのリクエストで次の 3 つの中核的な作業を自動的に処理することで、定型コードを不要にします。

1. **サービスのリクエストに暗号学的な署名を行う**（SigV4）。
2. **設定された再試行モードとバックオフのルールに従って、失敗したリクエストを再試行する**。
3. **エラーの応答を、各言語のネイティブな例外の型で処理する**。

プログラムによるアクセスでは、厳格な認証情報の衛生管理に従う必要があります。開発やアプリケーションの呼び出しには、AWS アカウントのルートユーザーの認証情報を決して使わないでください。ルートには MFA を有効にし、ルートが必要なタスクにのみ使ってください。アクセスキーや認証情報ファイルを、アプリケーションのリポジトリに直接埋め込まないでください。一時的な認証情報は、IAM ロールを通じて（コンピューティング環境向け）、または AWS IAM Identity Center によるワークフォースの ID を通じて（CLI や SDK を使う開発者向け）利用してください。IAM ユーザーのアクセスキーが一時的に避けられない場合は、`aws:CurrentTime` を条件とするインラインの拒否ポリシーで、その有効期間を制限してください（IAM は、キーを 12 時間に制限することを推奨しています）。そして、一時的な認証情報が用意できたら、その IAM ユーザーを削除します。開発者のロールまたはユーザーが、Bedrock の呼び出しに加えて Marketplace を経由するモデルにサブスクライブできるようにするには、`AmazonBedrockFullAccess` などの Bedrock の権限、または最小権限にスコープされたポリシーと一緒に、`aws-marketplace:ViewSubscriptions`、`aws-marketplace:Subscribe`、`aws-marketplace:Unsubscribe` の権限をアタッチします。

### 素早いテストと本番向けの Bedrock API キー

Amazon Bedrock API キーを使うと、クライアントに SigV4 の IAM 認証情報を構成しなくても、HTTP リクエストや SDK のリクエストがベアラートークン（`AWS_BEARER_TOKEN_BEDROCK` 環境変数または `Authorization: Bearer` ヘッダー）で認証できます。API キーのドキュメントで説明されているとおり、**長期 API キー**は、`iam:CreateServiceSpecificCredential`（`ServiceName="bedrock.amazonaws.com"`）によって IAM ユーザーに紐付けられ、素早い探索のためだけに意図されたものです。本番では決して使いません。**短期 API キー**は、呼び出し元の IAM プリンシパルから権限を継承し、最長 12 時間（またはセッションの終了）で期限切れになり、1 つの AWS リージョンにスコープされたままです。また、`aws-bedrock-token-generator`（`provide_token()`）によって自動的に更新されます。そのため、本番環境でベアラートークン認証が必要な場合に適しています。

### AWS CloudFormation による Infrastructure as Code

手動のコンソールでの設定は、1 つのプロトタイプには有効ですが、生成 AI のスタックをアカウントとリージョンをまたいで確実に昇格させるには、AWS CloudFormation が必要です。CloudFormation テンプレートでリソースを一度記述すると、開発、ステージング、本番の各アカウントで、同一の構成を何度も再現してプロビジョニングできます。Amazon Bedrock は、2 つの CloudFormation のリソースの名前空間を公開しています。

- **`AWS::Bedrock`**。エージェント、ナレッジベース、フロー、ガードレール、プロンプトを含むコントロールプレーンのリソースです。
- **`AWS::BedrockMantle`**。`bedrock-mantle` エンドポイント上のプロジェクトを管理します。

CloudFormation テンプレートを、バージョン管理された Prompt management、Bedrock Flows、ガードレールと組み合わせると、コンソールでのずれがない、再現可能で監査可能なデプロイが保証されます。

## 実際の仕組み

チームのローカルでのクイックスタートのフェーズでは、開発者に IAM Identity Center への一時的なアクセスを与えるか、IAM ユーザーのアクセスキーを埋め込む代わりに、アクティブな IAM セッションから生成した短期トークンでベアラー認証を安全にテストさせます。一方、レガシーな IAM のテスト用ユーザーには、時間で期限が切れる安全策を適用します。あるいは、IAM の JSON を通じて Marketplace のサブスクリプション権限をすっきり付与します。

```json
{
  "Version": "2012-10-17",
  "Statement": [
    {
      "Sid": "MarketplaceBedrock",
      "Effect": "Allow",
      "Action": [
        "aws-marketplace:ViewSubscriptions",
        "aws-marketplace:Unsubscribe",
        "aws-marketplace:Subscribe"
      ],
      "Resource": "*"
    }
  ]
}
```

開発者が Git に認証情報をコミットせずに、Python でベアラートークンによる素早い呼び出しをテストする必要がある場合は、アクティブなセッションから短期キーを生成し、`AWS_BEARER_TOKEN_BEDROCK` またはトークンジェネレーターのヘルパーを通じて渡します。

```python
import os
import boto3
from aws_bedrock_token_generator import provide_token

MODEL_ID = "MODEL_ID"

os.environ["AWS_BEARER_TOKEN_BEDROCK"] = provide_token()

client = boto3.client("bedrock-runtime", region_name="us-east-1")
response = client.converse(
    modelId=MODEL_ID,
    messages=[{"role": "user", "content": [{"text": "List three Bedrock developer tools."}]}],
)
print(response["output"]["message"]["content"][0]["text"])
```

プロンプトとガードレールがテストに合格したら、`AWS::Bedrock`（およびエージェントの Mantle プロジェクトのリソースは `AWS::BedrockMantle`）のコントロールプレーンのコンポーネントを CloudFormation テンプレートに落とし込みます。これにより、ステージングと本番のスタックが、リージョンとアカウントをまたいで同一にデプロイされます。

### 適切な Bedrock の開発者ツールの選び方

| ツール | 段階 | 主な機能 | 主な制限またはルール |
|---|---|---|---|
| Bedrock プレイグラウンド | 初期のプロトタイプ作成 | コンソールでの対話型のプロンプトテスト | カスタムモデルはサポートしない |
| Amazon Q Developer（IDE） | 実装とリファクタリング | コード補完、チャット、セキュリティスキャン、アップグレード | IDE プラグインのサポート終了は 2027 年 4 月 30 日 |
| 短期 API キー | 素早い API のテストやベアラー認証 | 最長 12 時間で自動更新されるベアラートークン | 生成したリージョンにスコープされる |
| 長期 API キー | 個人での探索のみ | IAM ユーザーのサービス固有の認証情報 | 本番のワークロードには推奨しない |
| AWS SDK と CLI | アプリケーションの統合 | リクエストの自動署名、再試行、エラー処理 | IAM ロールや Identity Center の認証情報を優先する |
| AWS CloudFormation | ステージングと本番のロールアウト | 再現可能なテンプレート（`AWS::Bedrock`、`AWS::BedrockMantle`） | コントロールプレーンと Mantle プロジェクトのリソースを対象とする |

:::predict 証拠: managed runtime から Bedrock にアクセスするサービスがありますが、デプロイレビューでは container の環境変数に長期間有効な API key を保存する方法が却下されました。どの credential 方式が適切ですか。
runtime に割り当てられた IAM ロールを使い、サービスが必要とする Bedrock のアクションとリソースだけを許可します。AWS SDK に一時的なロール credential を取得させます。これにより、長期有効な bearer key の配布を避け、通常の IAM ポリシーの手順でアクセスレビューを行えます。
:::

:::warning よくある落とし穴
- **コンソールのプレイグラウンドでカスタムモデルをテストしようとすること。** Provisioned Throughput を持つファインチューニングモデルやカスタムモデルは、プレイグラウンドではサポートされておらず、API を通じてプログラムで呼び出す必要があります。
- **IAM ユーザーのアクセスキーや長期 Bedrock API キーをコードにハードコードすること。** ソースファイルや共有のプレーンテキストの認証情報ファイルにある認証情報は、漏えいのリスクがあります。IAM ロール、IAM Identity Center、または短期の自動更新トークンを使ってください。
- **サードパーティのモデルに必要な AWS Marketplace の権限を忘れること。** `AmazonBedrockFullAccess` があっても、モデルにサブスクライブするには `aws-marketplace:ViewSubscriptions`、`aws-marketplace:Subscribe`、`aws-marketplace:Unsubscribe` が必要です。
- **本番で Bedrock のリソースを手動で作成すること。** コンソールでクリックして設定すると、環境間でずれが生じます。エージェント、ナレッジベース、フロー、ガードレール、プロンプトは、`AWS::Bedrock` の CloudFormation テンプレートで定義してください。
- **短期 API キーを AWS リージョンをまたいで再利用すること。** 短期キーは、生成されたリージョンでのみ動作します。リージョンを切り替えるときは、新しいトークンを生成してください。
:::

:::exam-lens 試験のポイント
- AWS SDK が自動的に処理する内容（暗号署名、再試行、エラー処理）と、推奨される認証情報の階層（IAM ユーザーのキーより IAM ロールと IAM Identity Center を優先し、ルートは決して使わない）を理解する。
- コンソールのプレイグラウンドはカスタムモデルを除外しており、カスタムモデルには Provisioned Throughput を使ってプログラムによる API 呼び出しが必要であることを理解する。
- IDE における Amazon Q Developer の役割を理解する（Bedrock を基盤とし、Builder ID でサインインでき、セキュリティスキャン、コードのアップグレード、そして 2027 年 4 月 30 日の IDE プラグインのサポート終了に伴う Kiro への移行）。
- Bedrock の 2 つの CloudFormation の名前空間を理解する（エージェント、ナレッジベース、フロー、ガードレール、プロンプト向けの `AWS::Bedrock` と、Mantle プロジェクト向けの `AWS::BedrockMantle`）。
- 短期と長期の Bedrock API キーの違い、および Marketplace のサブスクリプション権限が IAM とどのように連携するかを理解する。
:::

## まとめ

- コンソールのプレイグラウンドは、基盤モデルの素早いプロトタイプ作成に使います。カスタムモデルを評価するときは、プログラムによる API 呼び出しに切り替えます。
- IDE では Amazon Q Developer を、コード生成、セキュリティスキャン、デバッグ、アップグレードに使います。コンソールの体験は現在 AWS アシスタントになっている点に注意してください。
- AWS SDK は、リクエストの自動署名、再試行、エラー処理のために利用します。認証は、静的なキーではなく、IAM ロール、IAM Identity Center、または短期のベアラートークンで行います。
- 長期の Bedrock API キーは、厳格に探索用のツールとして扱います。共有環境では、短期トークンか IAM ロールによる認証を強制します。
- コントロールプレーンの Bedrock リソース（`AWS::Bedrock`）と Mantle プロジェクト（`AWS::BedrockMantle`）は、AWS CloudFormation でプロビジョニングし、アカウントとリージョンをまたいで一貫したデプロイを行います。
