---
id: dva3-l-3.3
exam: dva-c03
exam_version: DVA-C03, in use beginning 2026-12-01
objective_ids:
- dva3-3.3
lang: ja
title: AWS CodePipeline、CodeBuild、CodeDeploy による CI/CD
summary: 承認済みのリリースパイプラインを使います。CodePipeline のステージとアクション、ソーストリガー、成果物のビルドとテスト、承認、CloudFormation または CodeDeploy による環境間デプロイを確認します。
sources:
- url: https://docs.aws.amazon.com/codepipeline/latest/userguide/welcome.html
  title: What is AWS CodePipeline?
  checked: 2026-12-13
  expect:
  - pipeline
  - stage
- url: https://docs.aws.amazon.com/codepipeline/latest/userguide/approvals.html
  title: Add a manual approval action to a stage (CodePipeline)
  checked: 2026-12-13
  expect:
  - manual approval
- url: https://docs.aws.amazon.com/codebuild/latest/userguide/build-spec-ref.html
  title: Build specification reference for CodeBuild
  checked: 2026-12-13
  expect:
  - buildspec
  - phases
- url: https://docs.aws.amazon.com/codedeploy/latest/userguide/deployments.html
  title: Working with deployments in CodeDeploy
  checked: 2026-12-13
  expect:
  - in-place
  - blue/green
- url: https://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/using-cfn-updating-stacks-changesets.html
  title: Update CloudFormation stacks using change sets
  checked: 2026-12-13
  expect:
  - change set
- url: https://docs.aws.amazon.com/aws-certification/latest/developer-associate-03/developer-associate-03-domain3.html
  title: 'Content Domain 3: Testing and Deployment (DVA-C03)'
  checked: 2026-12-13
  expect:
  - Deploy containerized applications by using AWS container orchestration services
  - Use AWS AI tools to support CI/CD workflows
- url: https://docs.aws.amazon.com/AmazonECS/latest/developerguide/task_definitions.html
  title: Amazon ECS task definitions
  checked: 2026-12-13
  expect:
  - task definition
  - The Docker image
- url: https://docs.aws.amazon.com/quick/latest/userguide/coding-agents.html
  title: Coding agents (AWS Quick)
  checked: 2026-12-13
  expect:
  - use Kiro to refactor a module
  - delegate tasks
- url: https://aws.amazon.com/documentation-overview/kiro/
  title: Kiro Documentation (AWS)
  checked: 2026-12-13
  expect:
  - generating code, tests
  - Spec-driven coding
---

:::brief コンソール手動デプロイでテスト環境と本番環境に差異が生じた
変更時間帯の開始時に、開発者は注文サービスのリリースチケットを受け取ります。組織では CodePipeline の承認済みパイプラインがすでに稼働しています。開発者は、アーティファクトがテストに合格したことを確認し、既存の承認アクションに従い、承認済みバージョンをデプロイしてロールアウトを確認します。別のサービスはコンテナで動作するため、同じリリース確認で、トラフィックを増やす前にタスク定義とヘルス状態も確認します。
:::

## CodePipeline で Source、Build、Test、Deploy を連携させる

### CodePipeline の概念

AWS CodePipeline は、リリースを **パイプライン** として表現します。パイプラインは **ステージ**（ソース、ビルド、テスト、開発へのデプロイ、承認、本番へのデプロイ）で構成されます。各ステージには、順番に実行される、または並列に実行される 1 つ以上の **アクション** があります。アクションのカテゴリは、**ソース**、**ビルド**、**テスト**、**デプロイ**、**承認**、**呼び出し**（たとえば Lambda 関数や Step Functions のステートマシン）です。アクションは、KMS キーで暗号化された S3 の成果物バケットを通じて **成果物** を互いに渡します。**パイプラインの実行** は 1 回の実行で、ソースの変更、スケジュール、手動の開始、または EventBridge のルールによってトリガーされます。ステージは一度に 1 つの実行しか保持できないため、実行モード（置き換え、キュー、並列）に応じて、新しい変更は待つか、古い変更を置き換えます。

### ソースアクションとトリガー

ソースのプロバイダーには、**AWS CodeConnections**（以前の AWS CodeStar Connections）を通じた GitHub、GitLab、Bitbucket の Git リポジトリ、Amazon S3 のオブジェクト、Amazon ECR のイメージがあります。パイプラインのトリガーは、ブランチ、タグ、ファイルパスでフィルタリングできます。そのため、`docs/` の変更でリリースが始まることはありません。

### CodeBuild のプロジェクト

CodeBuild のプロジェクトは、ビルド環境（マネージドイメージ、または ECR のカスタムイメージ、コンピューティングのサイズ、ビルドがプライベートなリソースに到達する必要がある場合の VPC へのアクセス）、サービスロール、環境変数、そして `buildspec.yml` の場所を定義します。ビルドは分単位で課金されます。依存関係のダウンロードを速くするには、**ローカルキャッシュ** または S3 キャッシュを使ってください。

### デプロイアクション

- **CloudFormation**: スタックを作成または更新します。または、**変更セット** を作成し、後のアクションで実行します。変更セットは、実行される前に何が追加、変更、置き換えられるかを示すため、レビュー済みの本番デプロイに向いています。テンプレートのパラメーターは、環境ごとの設定ファイルから取得できます。
- **CodeDeploy**: EC2 とオンプレミスのインスタンス、Lambda のエイリアス、ECS のサービスに、デプロイ設定（一括、カナリア、線形、ブルー/グリーン）を使ってデプロイします。
- **ECS** の標準デプロイアクション、**Elastic Beanstalk**、**S3**（静的サイト）などもあります。

サーバーレスアプリケーションでの一般的なパターンは次のとおりです。CodeBuild が `sam build` と `sam package` を実行し、その後 CloudFormation のデプロイアクションが変更セットを作成して実行します。SAM の `DeploymentPreference` によって、CloudFormation が Lambda のトラフィック切り替えを CodeDeploy に委ねます。

### CodeDeploy のデプロイの種類

| プラットフォーム | 種類 | 補足 |
|---|---|---|
| EC2 / オンプレミス | インプレースまたはブルー/グリーン | インスタンス上の CodeDeploy エージェント、`BeforeInstall`、`AfterInstall`、`ApplicationStart`、`ValidateService` などのフックを持つ `appspec.yml` |
| AWS Lambda | エイリアス上のトラフィック切り替え: カナリア、線形、一括 | `BeforeAllowTraffic`、`AfterAllowTraffic` のフック |
| Amazon ECS | ロードバランサーの背後にある 2 つのターゲットグループを使うブルー/グリーン | 任意のテストリスナー。`AfterAllowTestTraffic` などのフック |

### 手動承認

**承認アクション** は、認可された人がコンソールまたは CLI で承認または拒否するまで、パイプラインを一時停止します。承認アクションは、レビュー用の URL（変更セットやテストレポートなど）とコメントを含む SNS の通知を送信できます。誰が承認できるかは、IAM の権限 `codepipeline:PutApprovalResult` で制御されます。誰も対応しなければ、承認は 7 日後にタイムアウトします。すべての承認または拒否は、ユーザーとコメントとともに記録されるため、監査の質問に答えられます。

### クロスアカウントとマルチリージョンのパイプライン

多くの企業は、ツール、開発、本番をそれぞれ別の AWS アカウントに分けています。ツールのアカウントにあるパイプラインは、各対象アカウントの **クロスアカウントロール** を引き受けることで、他のアカウントにデプロイします。成果物バケットの KMS キーは **カスタマー管理キー** でなければならず、そのキーポリシーによって、それらのロールが復号できるようにしなければなりません。AWS 管理の S3 キーは、アカウントをまたいで共有できないからです。アクションは、他のリージョンで実行することもでき、その場合はリージョンごとに成果物ストアを持ちます。

### コンテナのデプロイと AI 支援によるリリース作業

コンテナワークロードでは、既存アプリケーションに合うデプロイ先を選びます。Amazon ECS のタスク定義には、コンテナイメージ、実行設定、タスクリソースを記述します。Amazon EKS では Deployment や Service などの Kubernetes マニフェストを使います。AWS Fargate は、基盤サーバーを管理せずに、対応する ECS タスクまたは EKS Pod を実行する起動タイプを提供します。ローリング更新では、制御されたバッチでタスクや Pod を置き換えます。トラフィックを増やす前に、ヘルスチェック、キャパシティ、ロールバック動作を確認します。イメージタグとダイジェストで、テストから本番へ昇格する正確なアーティファクトを識別します。

DVA-C03 には CI/CD 作業を支援する AWS AI ツールも含まれます。失敗したビルドの説明、検証スクリプトの案、デプロイ後チェックの提案に利用できます。提案は既存の承認済みパイプライン内で使用します。デプロイ済みのバージョンに対してチェックを実行し、結果をリリース記録とともに保存します。昇格は、設定済みの承認アクションとサービスロールで制御します。試験ガイドは、開発者が CI/CD サービスを使ってコードをデプロイすることを求めています。パイプライン自体の設計や作成は対象職務から除外されています。

AWS Quick デスクトップアプリはコーディングタスクを Kiro に委任できます。このワークフローでリリース検証スクリプトを作成し、レビュー後に既存パイプラインで実行できます。

```oca-walkthrough
{
  "id": "dva3-l-3-3-cicd-pipeline",
  "mode": "flow",
  "platform": "AWS CI/CD Services",
  "title": "CodePipeline、CodeBuild、CodeDeploy による自動 CI/CD 配信",
  "caption": "各段階が不変アーティファクトを生成し、自動チェックで昇格をゲートします。",
  "trademark": "AWS 公式ドキュメントに基づく説明図です。Amazon Web Services および AWS は Amazon.com, Inc. またはその関連会社の商標です。OpenCert Academy は AWS と提携していません。",
  "nodes": [
    {
      "id": "src",
      "label": "Source",
      "sub": "コミットが実行開始"
    },
    {
      "id": "build",
      "label": "CodeBuild",
      "sub": "buildspec.yml テスト"
    },
    {
      "id": "deploy",
      "label": "CodeDeploy",
      "sub": "appspec.yml ロールアウト"
    },
    {
      "id": "verify",
      "label": "Verify & Monitor",
      "sub": "アラームとロールバック"
    }
  ],
  "steps": [
    {
      "label": "1. ソース変更で起動",
      "note": "CodePipeline がコミットを検知しソースアーティファクトを梱包します。",
      "activeNodes": [
        "src"
      ]
    },
    {
      "label": "2. ビルドと自動テスト",
      "note": "CodeBuild がビルド・テストしバージョン付きアーティファクトを出力します。",
      "activeNodes": [
        "build"
      ]
    },
    {
      "label": "3. フック付きデプロイ",
      "note": "CodeDeploy がトラフィック前検証と段階的移行を実行します。",
      "activeNodes": [
        "deploy"
      ]
    },
    {
      "label": "4. 監視と自動ロールバック",
      "note": "エラー率上昇時に CloudWatch アラームが自動ロールバックを起動します。",
      "activeNodes": [
        "verify"
      ]
    }
  ]
}
```

## buildspec.yml と appspec.yml を各段階できれいに接続する

チームのパイプラインは次のとおりです。

```
Source (GitHub main via CodeConnections)
  -> Build (CodeBuild: unit tests, sam build, sam package)
  -> Deploy-Dev (CloudFormation: create + execute change set, stack orders-dev)
  -> Test (CodeBuild: integration tests against orders-dev)
  -> Approve (manual approval, SNS to product owner, link to the change set)
  -> Deploy-Prod (CloudFormation: create change set, execute; CodeDeploy shifts Lambda traffic)
```

デプロイアクションに成果物を渡す、buildspec の一部です。

```yaml
version: 0.2
phases:
  build:
    commands:
      - sam build
      - sam package --s3-bucket "$ARTIFACT_BUCKET" --output-template-file packaged.yaml
artifacts:
  files:
    - packaged.yaml
    - config/dev.json
    - config/prod.json
```

`config/prod.json` には、CloudFormation アクションのテンプレート設定の形式で、本番用のスタックのパラメーターを入れます。

```json
{ "Parameters": { "Stage": "prod" }, "Tags": { "app": "orders" } }
```

本番ステージの 2 つの CloudFormation アクションは、モード `CHANGE_SET_REPLACE` と、その後の `CHANGE_SET_EXECUTE` を使います。その間にある承認アクションによって、プロダクトオーナーは変更セットを読めます。実行されると、テンプレートの `DeploymentPreference` が、`live` エイリアスに対する CodeDeploy のカナリアを開始します。

CLI から実行の状態を確認するには、次のようにします。

```bash
APPROVAL_TOKEN=$(aws codepipeline get-pipeline-state --name orders-pipeline \
  --query 'stageStates[?stageName==`Approve`].actionStates[?actionName==`ProductOwner`].latestExecution.token | [0][0]' \
  --output text)
aws codepipeline put-approval-result --pipeline-name orders-pipeline \
  --stage-name Approve --action-name ProductOwner \
  --result 'status=Approved,summary=Release reviewed' \
  --token "$APPROVAL_TOKEN"
```

:::predict AWS CodeBuild のフェーズ、コマンド、出力アーティファクトを定義するファイルは何ですか。
`buildspec.yml` ファイルが CodeBuild のフェーズ、コマンド、レポート、出力アーティファクトを定義します。
:::

:::warning ソース管理から外れる手動ホットフィックスを避ける
- **ステージごとに再ビルドすること。** 一度だけビルドして、成果物を渡してください。本番での再ビルドは、テストされたものと一致しないかもしれません。
- **成果物へのアクセスが拒否されて、クロスアカウントのデプロイが失敗すること。** 成果物のキーはカスタマー管理でなければならず、そのキーポリシーが対象アカウントのロールを許可している必要があります。バケットポリシーも同様です。
- **承認の記録がないこと。** チャットのメッセージではなく、承認者を限定した手動承認アクションを使ってください。
- **変更セットを使わずに、本番で CloudFormation を直接実行すること。** 置き換えられたリソース（たとえば名前を変更した DynamoDB テーブル）は、データを削除することがあります。本番では変更セットをレビューしてください。
- **CodeBuild がプライベートなデータベースに到達できないこと。** サブネットとセキュリティグループを指定して、プロジェクトを VPC 内で実行するように設定してください。
- **パイプラインに長期間有効なアクセスキーを使うこと。** サービスロールと接続を使ってください。ビルドの変数に IAM ユーザーのキーを入れてはいけません。
:::

:::exam-lens CodePipeline、CodeBuild、CodeDeploy の役割を整理する
- 既存パイプラインで CodePipeline、CodeBuild、CodeDeploy のソース、ビルド、テスト、承認、デプロイアクションを確認して使います。
- レビュー済みの本番変更には、CloudFormation の変更セットを選べるようにしてください。
- プラットフォームごとの CodeDeploy のデプロイの種類と、その AppSpec のフックを知っておいてください。
- SNS の通知と IAM の制御を伴う手動承認アクションを使ってください。
- クロスアカウントのデプロイに必要なもの（引き受けるロールと、成果物のためのカスタマー管理の KMS キー）を知っておいてください。

重要なポイント:

- CodePipeline は、暗号化された S3 バケットを通じて成果物を渡しながら、ステージとアクションを調整します。
- CodeBuild は buildspec からビルドとテストを実行します。CodeDeploy は EC2、Lambda、ECS にデプロイします。
- CloudFormation のアクションは変更セットを作成して実行します。SAM は Lambda のトラフィック切り替えを CodeDeploy に委ねます。
- 手動承認は、記録され、権限で制御された本番のゲートになります。
- クロスアカウントのパイプラインは、対象アカウントのロールを引き受け、成果物のためにカスタマー管理キーを使います。
:::
