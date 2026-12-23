---
id: dva3-l-3.1
exam: dva-c03
exam_version: DVA-C03, in use beginning 2026-12-01
objective_ids:
- dva3-3.1
- dva3-3.3
lang: ja
title: 'デプロイ成果物の準備: パッケージング、AWS SAM、CloudFormation テンプレート'
summary: Lambda の zip パッケージとコンテナイメージを作成し、AWS SAM と CloudFormation でインフラストラクチャを記述し、パラメーター、出力、組み込み関数を使い、依存関係と環境ごとの設定を管理する方法を説明します。
sources:
- url: https://docs.aws.amazon.com/cli/latest/reference/cloudformation/describe-stacks.html
  title: "AWS CLI describe-stacks command reference"
  checked: 2026-12-23
  expect: ["describe-stacks", "OutputValue"]
- url: https://docs.aws.amazon.com/lambda/latest/dg/configuration-function-zip.html
  title: Deploying Lambda functions as .zip file archives
  checked: 2026-12-13
  expect:
  - deployment package
  - zip
- url: https://docs.aws.amazon.com/lambda/latest/dg/images-create.html
  title: Create a Lambda function using a container image
  checked: 2026-12-13
  expect:
  - container image
- url: https://docs.aws.amazon.com/serverless-application-model/latest/developerguide/what-is-sam.html
  title: What is the AWS Serverless Application Model (AWS SAM)?
  checked: 2026-12-13
  expect:
  - serverless application model
  - transform
- url: https://docs.aws.amazon.com/serverless-application-model/latest/developerguide/sam-cli-command-reference-sam-build.html
  title: sam build
  checked: 2026-12-13
  expect:
  - sam build
- url: https://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/template-anatomy.html
  title: CloudFormation template sections
  checked: 2026-12-13
  expect:
  - parameters
  - outputs
- url: https://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/intrinsic-function-reference.html
  title: Intrinsic function reference (CloudFormation)
  checked: 2026-12-13
  expect:
  - fn::getatt
  - ref
- url: https://docs.aws.amazon.com/AmazonECR/latest/userguide/what-is-ecr.html
  title: What is Amazon Elastic Container Registry?
  checked: 2026-12-13
  expect:
  - repository
- url: https://docs.aws.amazon.com/aws-certification/latest/developer-associate-03/developer-associate-03-domain3.html
  title: 'Content Domain 3: Testing and Deployment (DVA-C03)'
  checked: 2026-12-13
  expect:
  - Build and manage container images for deployment
  - Use API Gateway features and resources
- url: https://docs.aws.amazon.com/aws-certification/latest/developer-associate-03/dva-03-comparison.html
  title: Comparison of DVA-C02 and DVA-C03
  checked: 2026-12-13
  expect:
  - Amazon API Gateway stages and custom domains
  - Amazon API Gateway stages and custom domains
- url: https://docs.aws.amazon.com/AmazonECR/latest/userguide/image-tag-mutability.html
  title: Image tag mutability (Amazon ECR)
  checked: 2026-12-13
  expect:
  - tag mutability
  - Image tag mutability

---

:::brief テンプレートが未パッケージのコードを参照しデプロイが失敗した
あるチームは、注文サービスを 3 つの Lambda 関数、1 つの API Gateway API、1 つの DynamoDB テーブルとしてリリースしています。現在、開発者はノートパソコン上でコードを zip に圧縮し、コンソールからアップロードしています。先週は、ノートパソコンにあるライブラリの新しいバージョンが、テストされたものと異なっていたため、本番のデプロイが失敗しました。誰も、どのコードが実行されているかを説明できませんでした。変更チケットは、再現可能な成果物を求めています。同じパッケージを 1 回だけビルドして、バージョン付きで保存し、テンプレートを使って開発、テスト、本番へデプロイします。異なるのは設定だけです。このレッスンでは、その成果物を準備する方法と、それをデプロイするテンプレートについて扱います。
:::

## AWS SAM と CloudFormation テンプレートでアーティファクトを準備する

### 成果物とは何か

**成果物** は、デプロイが使用するビルドの出力です。Lambda の `.zip` ファイル、Amazon ECR のコンテナイメージ、Elastic Beanstalk 用の JAR、静的サイトのバンドルなどに加えて、インフラストラクチャを記述するテンプレートも含まれます。優れた成果物は、**不変**（次の環境のために再ビルドされない）、**バージョン管理されている**（名前またはタグにコミットハッシュやビルド番号を含む）、**自己完結している**（依存関係が含まれ、実行時にダウンロードされない）という特徴を持ちます。

### Lambda のデプロイパッケージ

Lambda は 2 種類のパッケージを受け付けます。

- **.zip ファイルアーカイブ**: コードと依存関係です。直接アップロードするか、大きなパッケージの場合は Amazon S3 を経由してアップロードできます。共有の依存関係は **Lambda レイヤー** に入れられます。これは、バージョン付きの zip アーカイブで、`/opt` にマウントされ、複数の関数で再利用されます。依存関係は、Lambda ランタイムのオペレーティングシステムとアーキテクチャ（`x86_64` または `arm64`）向けにビルドしてください。Mac でコンパイルされたネイティブライブラリは、Lambda では動作しません。
- **コンテナイメージ**: zip パッケージよりはるかに大きなサイズまで対応し、Amazon ECR に保存されます。AWS のベースイメージ、または Lambda Runtime API を実装した任意のイメージからビルドされます。すでにコンテナをビルドしている場合、大きな依存関係が必要な場合、または会社の他の部分と同じイメージのツールを使いたい場合に使います。コンテナイメージの関数ではレイヤーを使えません。代わりに、内容をイメージに追加してください。

### Amazon ECR

Amazon ECR は、マネージド型のコンテナレジストリです。リポジトリは、タグとダイジェストによってイメージを保持します。便利な設定は次のとおりです。**タグの不変性**（`1.4.2` のようなタグを上書きできない）、既知の脆弱性を対象とした **イメージスキャン**、古いタグなしイメージを削除する **ライフサイクルポリシー**、そしてアカウントをまたぐプルのためのリポジトリポリシーです。何が実行されているかを正確に把握するため、ダイジェストまたは不変のタグでデプロイし、`latest` ではデプロイしないでください。

### AWS CloudFormation の基本

CloudFormation の **テンプレート**（JSON または YAML）はリソースを宣言し、**スタック** は、そのテンプレートを 1 回デプロイしたインスタンスです。開発者として使うテンプレートのセクションは次のとおりです。

- `Parameters`: `Stage` や `MemorySize` などの入力です。型、許可される値、既定値を指定できます。
- `Mappings`: 参照用のテーブルです。たとえば、リージョンごとの AMI ID などです。
- `Conditions`: たとえば、本番環境でだけリソースを作成します。
- `Resources`: 唯一の必須セクションです。
- `Outputs`: API の URL など、表示またはエクスポートする値です。`Export` を指定すると、その出力を `Fn::ImportValue` を使って他のスタックから取り込めるようになります。

**組み込み関数** は、リソースを接続します。`Ref` はパラメーターの値またはリソースの主な識別子を返し、`Fn::GetAtt` は属性（テーブルのストリーム ARN など）を返し、`Fn::Sub` は変数を使って文字列を組み立て、`Fn::Join` は文字列を結合し、`Fn::If` は条件分岐を行い、`Fn::FindInMap` はマッピングを参照します。

### AWS SAM

**AWS Serverless Application Model** は、サーバーレスアプリケーション向けに CloudFormation を拡張したものです。`Transform: AWS::Serverless-2016-10-31` を指定したテンプレートでは、`AWS::Serverless::Function`、`AWS::Serverless::Api`、`AWS::Serverless::SimpleTable` などの短いリソースタイプを使えます。SAM はこれらを、完全な CloudFormation のリソース（関数、ロール、権限、イベントソースマッピング）に展開します。**SAM CLI** は、ビルド、ローカルでのテスト、デプロイを行います。

- `sam build` は、各関数の依存関係（`requirements.txt`、`package.json` などから）を、適切なランタイムで解決します。必要に応じて、Lambda と同じ環境のコンテナ内で行えます（`--use-container`）。
- `sam package`（または、自動でパッケージ化する `sam deploy`）は、成果物を S3 または ECR にアップロードし、テンプレートをそれらを指すように書き換えます。
- `sam deploy` は変更セットを作成し、スタックをデプロイします。`samconfig.toml` は環境ごとの設定を保存します。

### 環境ごとの設定

同じ成果物がすべての環境を移動するため、環境によって異なるものは、すべてパッケージの外から与えなければなりません。テンプレートのパラメーター、テンプレートが設定する環境変数、Parameter Store や AppConfig の値、Lambda のエイリアス（`dev`、`prod`）、API Gateway のステージなどです。コードに `prod` の URL を埋め込んだビルドは、再利用できません。

### パッケージングの選択肢の比較

| 選択肢 | 適した用途 | 注意点 |
|---|---|---|
| Lambda の .zip | ほとんどの関数。小さなパッケージでは、コールドスタートが速い | パッケージサイズの上限。正しいアーキテクチャ向けにビルドすること |
| Lambda レイヤー | 関数間で共有するライブラリ | バージョンの固定。コンテナイメージの関数では使えない |
| ECR のコンテナイメージ | 大きな依存関係、既存の Docker のツール | イメージサイズがプルに影響する。AWS のベースイメージまたは Runtime API を使う |
| Elastic Beanstalk のソースバンドル | マネージド EC2 プラットフォーム上の Web アプリ | プラットフォームのバージョンを一致させる必要がある |
| ECR のイメージを使う ECS タスク | 長時間実行されるコンテナ | リリースごとのタスク定義のリビジョン |

### コンテナイメージ、設定、API ステージ

DVA-C03 では、デプロイ用コンテナイメージの管理が明示的に含まれます。レビュー済みの Dockerfile からイメージをビルドし、実行時の依存関係だけを含めます。マルチステージビルドが適する場合は、ビルドツールを最終イメージから除外します。イメージを Amazon ECR リポジトリにプッシュします。ビルドを識別するリリースタグを付け、変更されない参照としてイメージダイジェストを記録し、リリース手順に合わせてタグの可変性とリポジトリのライフサイクルルールを設定します。`latest` のような可変タグは、更新され続ける開発用チャネルに使えます。本番デプロイでは、テストに合格した正確なイメージを指定します。

環境ごとの値はアーティファクトの外で管理します。AWS AppConfig はアプリケーション設定を配信できます。Systems Manager Parameter Store または Secrets Manager は、保護されたアクセスが必要な値を保存できます。API Gateway のステージは、REST API のステージごとの呼び出し URL を提供します。ステージ変数を使って、対応する Lambda エイリアスや統合設定を選択できます。カスタムドメインは公開パスを API ステージにマッピングできます。これらの設定により、1 つの API 定義で dev と prod を扱いながら、エンドポイントと設定を分けられます。リリース前に、各ステージが意図したエイリアス、ドメインマッピング、アカウント内リソースを参照していることを確認します。

```oca-lab
{
  "id": "dva3-l-3-1-cfn-output-yaml",
  "type": "code",
  "lang": "yaml",
  "file": "artifact.yaml",
  "title": "CloudFormation スタックの出力にバケット名を表示する",
  "prompt": "ArtifactsBucket に Type: AWS::S3::Bucket を設定し、Outputs の BucketName に !Ref ArtifactsBucket を指定して artifact.yaml を更新してください。",
  "trademark": "AWS 公式ドキュメントに基づくブラウザーシミュレーションです。Amazon Web Services および AWS は Amazon.com, Inc. またはその関連会社の商標です。OpenCert Academy は AWS と提携していません。",
  "starter": "AWSTemplateFormatVersion: '2010-09-09'\nDescription: Build artifact bucket\nResources:\n  ArtifactsBucket:\n    Type: TODO\nOutputs:\n  BucketName:\n    Value: TODO\n",
  "hint": "Type: AWS::S3::Bucket と Value: !Ref ArtifactsBucket を設定してください。",
  "diagnostics": [
    {
      "match": "TODO",
      "why": "すべての TODO を有効な CloudFormation リソース型または組み込み参照に置き換えてください。"
    }
  ],
  "tests": [
    {
      "name": "AWS::S3::Bucket リソースを宣言",
      "mustMatch": "^ {4}Type: +(?:AWS::S3::Bucket|\"AWS::S3::Bucket\"|\\x27AWS::S3::Bucket\\x27)(?: +#.*)? *\\r?$",
      "okMsg": "S3 バケットリソースが正しく宣言されました。",
      "failMsg": "ArtifactsBucket に Type: AWS::S3::Bucket を設定してください。"
    },
    {
      "name": "!Ref ArtifactsBucket で BucketName を出力",
      "mustMatch": "^ {4}Value: +!Ref +(?:ArtifactsBucket|\"ArtifactsBucket\"|\\x27ArtifactsBucket\\x27)(?: +#.*)? *\\r?$",
      "okMsg": "作成されたバケット名を動的に解決します。",
      "failMsg": "Outputs.BucketName に Value: !Ref ArtifactsBucket を設定してください。"
    }
  ]
}
```

スタックのデプロイが完了したら、CloudFormation コンソールで **Outputs** タブを開くか、以下の読み取り専用 AWS CLI コマンドを実行します。`artifact-store-dev` とリージョンは対象スタックに合わせて変更します。

```bash
aws cloudformation describe-stacks \
  --stack-name artifact-store-dev --region us-east-1 \
  --query 'Stacks[0].Outputs[?OutputKey==`BucketName`].OutputValue | [0]' \
  --output text
```

出力例は `artifact-store-dev-artifactsbucket-ht4tvjc7w9` です。既存のスタックを指定してもバケット名が返らない場合は、`Outputs` の一覧を調べ、デプロイ済みテンプレートのキーが `BucketName` と完全に一致するか確認します。

## パラメーター、出力、再現可能なアーティファクトパスを管理する

チームは、SAM テンプレートをリポジトリに追加します。

```yaml
AWSTemplateFormatVersion: "2010-09-09"
Transform: AWS::Serverless-2016-10-31
Parameters:
  Stage:
    Type: String
    AllowedValues: [dev, test, prod]
Globals:
  Function:
    Runtime: python3.13
    Architectures: [arm64]
    Timeout: 10
    Environment:
      Variables:
        TABLE_NAME: !Ref OrdersTable
        STAGE: !Ref Stage
Resources:
  OrdersTable:
    Type: AWS::Serverless::SimpleTable
  CreateOrderFunction:
    Type: AWS::Serverless::Function
    Properties:
      CodeUri: src/create_order/
      Handler: app.handler
      AutoPublishAlias: live
      Policies:
        - DynamoDBCrudPolicy:
            TableName: !Ref OrdersTable
      Events:
        Create:
          Type: Api
          Properties:
            Path: /orders
            Method: post
Outputs:
  ApiUrl:
    Value: !Sub "https://${ServerlessRestApi}.execute-api.${AWS::Region}.amazonaws.com/Prod/orders"
```

ビルドとデプロイの手順は、ノートパソコンではなく、パイプラインが実行します。

```bash
sam build --use-container          # dependencies built in a Lambda-like container
sam deploy --stack-name orders-dev \
  --parameter-overrides Stage=dev \
  --resolve-s3 --capabilities CAPABILITY_IAM --no-confirm-changeset
```

`sam build` は、ビルドされた関数を `.aws-sam/build` に書き出します。`sam deploy` は、各関数の zip を、キーにコンテンツのハッシュを含めて S3 バケットにアップロードし、`CodeUri` をその S3 の場所を指すように書き換え、スタックをデプロイします。`Stage=test` と `Stage=prod` を指定すると、同じビルド結果がテストと本番にデプロイされます。`AutoPublishAlias: live` は、変更のたびに新しい Lambda のバージョンを公開し、`live` エイリアスをそれに向けます。このエイリアスは、後のレッスンでトラフィックの切り替えに使います。

大きなデータライブラリが必要なレポート関数には、代わりにコンテナイメージを使います。

```bash
aws ecr create-repository --repository-name orders-report \
  --image-tag-mutability IMMUTABLE --image-scanning-configuration scanOnPush=true
docker build -t orders-report:1.4.2 .
docker tag orders-report:1.4.2 111122223333.dkr.ecr.eu-west-1.amazonaws.com/orders-report:1.4.2
docker push 111122223333.dkr.ecr.eu-west-1.amazonaws.com/orders-report:1.4.2
```

SAM テンプレートでは、その関数は `PackageType: Image` を使い、不変のタグを指す `ImageUri` を設定します。

:::predict CloudFormation スタックをデプロイする前に `sam package`（S3 へのアップロード）を行う目的は何ですか。
ローカルコードを S3 へアップロードし、再現可能なデプロイのためにテンプレート内の参照を S3 URI へ書き換えるためです。
:::

:::warning アカウント ID やローカルパスをテンプレートに固定しない
- **環境ごとに成果物を再ビルドすること。** テストするビルドと、出荷するビルドが別になります。1 回だけビルドし、同じ成果物を昇格させてください。
- **間違ったプラットフォーム向けにビルドされたネイティブ依存関係。** `sam build --use-container` を使うか、関数と同じアーキテクチャ（`arm64` または `x86_64`）でビルドしてください。
- **コード内にハードコードされた環境の値。** パラメーター、テンプレートからの環境変数、または Parameter Store を使ってください。
- **`latest` のイメージをデプロイすること。** 何が実行されているかを把握できなくなり、ロールバックは推測になります。不変のタグまたはダイジェストを使ってください。
- **`CAPABILITY_IAM` または `CAPABILITY_NAMED_IAM` を忘れること。** IAM ロールを作成するテンプレートは、この承認がなければデプロイに失敗します。
- **コンテナイメージの関数でレイヤーを使うこと。** これはサポートされていません。ファイルはイメージの中に入れてください。
:::

:::exam-lens sam build、package、deploy の順序を正しく押さえる
- Lambda 関数について、zip パッケージ、レイヤー、コンテナイメージを選べるようにしてください。
- SAM と CloudFormation のテンプレートを読み書きできるようにしてください。パラメーター、出力、`Ref`、`Fn::GetAtt`、`Fn::Sub`、エクスポートを含みます。
- `sam build`、`sam package`、`sam deploy` が何をするのか、また成果物がどこに保存されるのかを知っておいてください。
- 環境固有の設定は、成果物の外に置いてください。
- コンテナ成果物を管理するために、ECR の設定（不変のタグ、スキャン、ライフサイクル）を使えるようにしてください。

重要なポイント:

- 成果物は 1 回だけビルドされ、バージョン管理され、不変であり、環境をまたいで昇格されます。
- Lambda は、zip パッケージ（任意でレイヤーを含む）か、ECR のコンテナイメージを受け付けます。
- CloudFormation のテンプレートはリソースを宣言します。パラメーター、条件、出力によって、テンプレートを再利用できるようになります。
- SAM はサーバーレスのテンプレートを簡潔にし、SAM CLI がそれらのビルド、パッケージング、デプロイを行います。
- 環境の設定は、コードからではなく、パラメーター、変数、Parameter Store、エイリアス、ステージから与えます。
- ECR の不変のタグとスキャンによって、コンテナ成果物は追跡可能になり、より安全になります。
:::
