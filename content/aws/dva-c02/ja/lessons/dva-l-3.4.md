---
id: dva-l-3.4
exam: dva-c02
lang: ja
title: "AWS CodePipeline、CodeBuild、CodeDeploy による CI/CD"
summary: "リリースパイプラインを構築します。CodePipeline のステージとアクション、ソースのトリガー、CodeBuild のプロジェクト、手動承認、CloudFormation と CodeDeploy のデプロイアクション、成果物、クロスアカウントのデプロイを扱います。"
---

## シナリオ

6 人のチームが、注文サービスのリポジトリに 1 日に約 10 件のプルリクエストをマージしています。リリースは週に 1 回、木曜日の夕方に行われます。理由は、1 人がノートパソコンからスクリプトを実行しており、ほかの人は手順を知らないからです。CTO は、`main` へのすべてのマージが自動的にテスト環境に届くことを望んでいます。また、本番へのリリースは、プロダクトオーナーのワンクリックを必要とし、誰が何を承認したかの記録が残ることを求めています。このレッスンでは、AWS CodePipeline、CodeBuild、CodeDeploy がどのように組み合わさって、それを実現するかを扱います。

## 押さえておくべきこと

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

## 実際の仕組み

チームのパイプラインは次のとおりです。

```
Source (CodeConnections 経由の GitHub main)
  -> Build (CodeBuild: 単体テスト、sam build、sam package)
  -> Deploy-Dev (CloudFormation: 変更セットの作成と実行、スタック orders-dev)
  -> Test (CodeBuild: orders-dev に対する統合テスト)
  -> Approve (手動承認、プロダクトオーナーへの SNS 通知、変更セットへのリンク)
  -> Deploy-Prod (CloudFormation: 変更セットの作成と実行、CodeDeploy による Lambda トラフィックの切り替え)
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
aws codepipeline get-pipeline-state --name orders-pipeline \
  --query "stageStates[].{stage:stageName,status:latestExecution.status}"
aws codepipeline put-approval-result --pipeline-name orders-pipeline \
  --stage-name Approve --action-name ProductOwner \
  --result summary="Release 2026-11-24 approved",status=Approved \
  --token <token-from-get-pipeline-state>
```

## よくある落とし穴

- **ステージごとに再ビルドすること。** 一度だけビルドして、成果物を渡してください。本番での再ビルドは、テストされたものと一致しないかもしれません。
- **成果物へのアクセスが拒否されて、クロスアカウントのデプロイが失敗すること。** 成果物のキーはカスタマー管理でなければならず、そのキーポリシーが対象アカウントのロールを許可している必要があります。バケットポリシーも同様です。
- **承認の記録がないこと。** チャットのメッセージではなく、承認者を限定した手動承認アクションを使ってください。
- **変更セットを使わずに、本番で CloudFormation を直接実行すること。** 置き換えられたリソース（たとえば名前を変更した DynamoDB テーブル）は、データを削除することがあります。本番では変更セットをレビューしてください。
- **CodeBuild がプライベートなデータベースに到達できないこと。** サブネットとセキュリティグループを指定して、プロジェクトを VPC 内で実行するように設定してください。
- **パイプラインに長期間有効なアクセスキーを使うこと。** サービスロールと接続を使ってください。ビルドの変数に IAM ユーザーのキーを入れてはいけません。

## 試験のポイント

- CodePipeline、CodeBuild、CodeDeploy を使って、ソース、ビルド、テスト、承認、デプロイのステージを持つパイプラインを設計できるようにしてください。
- レビュー済みの本番変更には、CloudFormation の変更セットを選べるようにしてください。
- プラットフォームごとの CodeDeploy のデプロイの種類と、その AppSpec のフックを知っておいてください。
- SNS の通知と IAM の制御を伴う手動承認アクションを使ってください。
- クロスアカウントのデプロイに必要なもの（引き受けるロールと、成果物のためのカスタマー管理の KMS キー）を知っておいてください。

## まとめ

- CodePipeline は、暗号化された S3 バケットを通じて成果物を渡しながら、ステージとアクションを調整します。
- CodeBuild は buildspec からビルドとテストを実行します。CodeDeploy は EC2、Lambda、ECS にデプロイします。
- CloudFormation のアクションは変更セットを作成して実行します。SAM は Lambda のトラフィック切り替えを CodeDeploy に委ねます。
- 手動承認は、記録され、権限で制御された本番のゲートになります。
- クロスアカウントのパイプラインは、対象アカウントのロールを引き受け、成果物のためにカスタマー管理キーを使います。
