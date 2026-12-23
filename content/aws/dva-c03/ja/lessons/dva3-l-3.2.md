---
id: dva3-l-3.2
exam: dva-c03
exam_version: DVA-C03, in use beginning 2026-12-01
objective_ids:
- dva3-3.2
- dva3-3.1
lang: ja
title: '開発環境でのテスト: SAM ローカル、Lambda のバージョンとエイリアス、API Gateway のステージ'
summary: 本番の前にコードをテストします。SAM CLI で Lambda 関数と API をローカルで実行し、テストイベントとモックを使い、Lambda のバージョン、エイリアス、API Gateway のステージとステージ変数によって環境を分けます。
sources:
- url: https://docs.aws.amazon.com/serverless-application-model/latest/developerguide/serverless-sam-cli-using-invoke.html
  title: Introduction to testing with sam local invoke
  checked: 2026-12-13
  expect:
  - sam local invoke
  - event
- url: https://docs.aws.amazon.com/serverless-application-model/latest/developerguide/using-sam-cli-local-start-api.html
  title: Introduction to testing with sam local start-api
  checked: 2026-12-13
  expect:
  - sam local start-api
- url: https://docs.aws.amazon.com/lambda/latest/dg/configuration-versions.html
  title: Manage Lambda function versions
  checked: 2026-12-13
  expect:
  - $latest
  - version
- url: https://docs.aws.amazon.com/lambda/latest/dg/configuration-aliases.html
  title: Create an alias for a Lambda function
  checked: 2026-12-13
  expect:
  - alias
  - weight
- url: https://docs.aws.amazon.com/apigateway/latest/developerguide/stage-variables.html
  title: Use stage variables for a REST API in API Gateway
  checked: 2026-12-13
  expect:
  - stage variable
---

:::brief ローカルテストがエイリアス経路を省き、不具合がステージングに混入
開発者が、注文関数の割引ロジックを変更しています。現在テストする唯一の方法は、共有の開発アカウントにデプロイして、アプリを手作業で操作することです。1 回の試行に 10 分かかります。さらに今月は 2 回、テストされていない変更が、本番のトラフィックが使っている関数に届きました。全員が `$LATEST` にデプロイしていたためです。チームリーダーはチケットを起票しました。開発者は現実的なイベントを使ってローカルでテストできなければならず、各環境はそれぞれ自分のバージョンのコードを呼び出さなければならず、API は、別々のコードを用意しなくても、開発、テスト、本番のトラフィックを対応する関数へ振り分けなければなりません。このレッスンでは、そのためのツールを紹介します。
:::

## SAM CLI、Lambda バージョン・エイリアス、API ステージで検証する

### サーバーレスのコードのテストの段階

- **ユニットテスト** は、モック化された AWS の呼び出しを使って、ハンドラーのロジックを実行します（たとえば、Python では `botocore.stub.Stubber` や `moto`、JavaScript では `aws-sdk-client-mock`）。高速で、コミットのたびに実行されます。
- **ローカルの統合テスト** は、SAM CLI を使い、Lambda に似たコンテナ内で関数を実行します。サンプルのイベントを使い、必要に応じて実際の開発用リソースに対して実行します。
- **クラウドの統合テスト** は、開発またはテストのステージにデプロイされた API や関数を呼び出します。一部の動作（IAM の権限、イベントソースマッピング、VPC へのアクセス、サービスのクォータ）は、AWS の中でなければ現れないからです。

試験では、どのツールがどの段階に適しているかを知っていることが求められます。また、ローカルでのエミュレーションでは IAM ポリシーをテストできないことも知っておいてください。

### SAM CLI によるローカルテスト

- `sam local invoke` は、Lambda ランタイムを模倣した Docker コンテナ内で、関数を 1 回実行します。イベントファイル（`-e event.json`）と、環境変数の上書き（`--env-vars env.json`）を指定できます。
- `sam local generate-event` は、多くのソース向けのサンプルイベントを作成します。たとえば `sam local generate-event s3 put` や `sam local generate-event apigateway aws-proxy` を実行すると、生成されたイベントを編集できます。
- `sam local start-api` は、ローカルの HTTP サーバーを実行します。このサーバーは、API Gateway と同じようにリクエストを関数へ振り分けるため、`curl` やブラウザーでテストできます。インタプリタ型のランタイムでは、サーバーを再起動しなくてもコードの変更が反映されます。
- `sam local start-lambda` は、SDK や AWS CLI が Lambda サービスであるかのように呼び出せるローカルのエンドポイントを公開します。自動テストに向いています。
- `sam sync --watch` は、コードの変更を数秒でクラウドの開発スタックへ送信します。実際のリソースに対してテストするための高速な方法です（開発スタック専用で、本番では使いません）。

ローカルの実行では、コードが AWS を呼び出すときに、あなたのプロファイルの認証情報を使います。そのため、関数は実際のリソースに触れる可能性があります。ローカルのテストは開発用のリソースに向けてください。

### Lambda のバージョン

**バージョンを公開** すると、Lambda は関数のコードと設定のスナップショットを取り、番号（1、2、3）を付けます。公開されたバージョンは不変です。`$LATEST` は、編集可能な、公開前のコピーです。バージョンには独自の ARN（`arn:aws:lambda:region:account:function:orders:7`）があるため、バージョン 7 を呼び出すクライアントは、常に同じコードを取得します。

### Lambda のエイリアス

**エイリアス** は、バージョンへの名前付きのポインターです。たとえば `dev`、`test`、`prod` があり、それぞれ独自の ARN（`arn:aws:lambda:region:account:function:orders:prod`）を持ちます。イベントソース、API Gateway の統合、その他のサービスは、`$LATEST` ではなくエイリアスを呼び出すべきです。リリースを昇格させるには、エイリアスを新しいバージョンに更新します。ロールバックするには、エイリアスを前のバージョンに戻します。エイリアスは **加重ルーティング設定** も持てます。たとえば、呼び出しの 90 パーセントをバージョン 7 に、10 パーセントをバージョン 8 に送ることができます。これはカナリアデプロイの基礎です（CI/CD のレッスンで扱います）。エイリアスの権限は別々に管理されます。API Gateway が `orders:prod` を呼び出せるようにするリソースポリシーがあっても、`orders:dev` を呼び出せるわけではありません。

### API Gateway のステージとステージ変数

REST API の **デプロイ** は API の設定のスナップショットであり、**ステージ**（`dev`、`test`、`prod`）は、独自の URL、設定、ログ記録、スロットリング、キャッシュを持つデプロイへの名前付きの参照です。**ステージ変数** は、ステージに付けられた名前と値のペアです。API にとっての環境変数のようなものです。Lambda の統合では、関数の ARN にステージ変数を使えます。たとえば `arn:aws:lambda:eu-west-1:111122223333:function:orders:${stageVariables.lambdaAlias}` です。これにより、1 つの API 定義で、`dev` ステージは `dev` エイリアスを呼び出し、`prod` ステージは `prod` エイリアスを呼び出します。API Gateway は、呼び出す各エイリアスに対して権限を必要とします。

### 各要素の対応関係

| 環境の関心事 | Lambda | API Gateway |
|---|---|---|
| 不変のスナップショット | 公開されたバージョン | デプロイ |
| 環境ごとの名前付きポインター | エイリアス（`dev`、`prod`） | ステージ（`dev`、`prod`） |
| 環境ごとの設定 | バージョンごとの環境変数 | ステージ変数、ステージの設定 |
| 段階的なトラフィックの切り替え | 加重エイリアス | ステージでのカナリアリリース |
| ロールバック | エイリアスを前のバージョンに向ける | ステージを前のデプロイに向ける |

### テストデータとモック

API Gateway は、**モックの統合**（バックエンドなしの応答）を返せます。バックエンドができる前のフロントエンドのチームにとって便利です。データには、環境ごとに別々のテーブルやバケットを使います（テンプレートの `Stage` パラメーターで名前を付けます）。そこには合成されたレコードを投入し、本番の個人データのコピーは決して使わないでください。

## $LATEST ではなく不変バージョンを指すエイリアスを昇格する

開発者は、割引の変更をローカルでテストします。

```bash
sam build
sam local generate-event apigateway aws-proxy --method POST --path /orders \
  --body '{"items":[{"sku":"A1","qty":3}],"coupon":"WINTER10"}' > events/create.json
sam local invoke CreateOrderFunction -e events/create.json --env-vars env.dev.json
```

`env.dev.json` は、関数を開発用のテーブルに向けます。

```json
{ "CreateOrderFunction": { "TABLE_NAME": "orders-dev", "STAGE": "dev" } }
```

その後、手動で素早くテストするために、API 全体をローカルで実行します。

```bash
sam local start-api --env-vars env.dev.json
curl -X POST http://127.0.0.1:3000/orders -d '{"items":[{"sku":"A1","qty":3}],"coupon":"WINTER10"}'
```

ユニットテストでは DynamoDB をモック化するため、パイプラインの中でもミリ秒単位で実行されます。マージのあと、パイプラインがデプロイしてバージョンを公開し、その後エイリアスを移動します。

```bash
aws lambda publish-version --function-name orders --description "discount fix"
# returns "Version": "8"
aws lambda update-alias --function-name orders --name dev --function-version 8
# after tests pass in dev and test:
aws lambda update-alias --function-name orders --name prod --function-version 8
```

API 側では、`dev` ステージにステージ変数 `lambdaAlias=dev` があり、`prod` ステージには `lambdaAlias=prod` があります。統合の URI は `${stageVariables.lambdaAlias}` を使い、チームは API Gateway に各エイリアスを呼び出す権限を与えます。

```bash
aws lambda add-permission --function-name "orders:prod" \
  --statement-id apigw-prod --action lambda:InvokeFunction \
  --principal apigateway.amazonaws.com \
  --source-arn "arn:aws:execute-api:eu-west-1:111122223333:a1b2c3d4e5/prod/POST/orders"
```

本番でバージョン 8 に問題があれば、`update-alias --function-version 7` を実行すると、新たなビルドなしで数秒のうちにロールバックできます。

:::predict 本番 API Gateway ステージが `$LATEST` ではなく公開済みバージョンを指すエイリアスを呼ぶべき理由は何ですか。
公開バージョンは不変であり、エイリアスにより予測可能なルーティングと即座のロールバックができるためです。
:::

:::warning リリース検証中に $LATEST を直接編集しない
- **統合を `$LATEST` に向けること。** どのデプロイも本番の動作を変えてしまいます。エイリアスを使ってください。
- **ローカルのテストで IAM の問題を見つけられると想定すること。** ローカルの実行は、あなた自身の認証情報を使います。権限は、デプロイされた開発ステージでテストしてください。
- **エイリアスごとの権限を付け忘れること。** ステージ変数が、呼び出す権限のないエイリアスを指すと、API Gateway は 500 エラー（「invalid permissions」）を返します。
- **公開済みのバージョンを編集すること。** バージョンは不変です。`$LATEST` を変更し、新しいバージョンを公開してください。
- **開発環境で本番のデータを使うこと。** 合成されたデータを使い、ステージごとに別々のリソースを用意してください。
- **API を再デプロイしても、ステージを更新しないこと。** REST API の変更は、そのステージに対して新しいデプロイを作成するまで反映されません。
:::

:::exam-lens 不変の Lambda バージョンと可変のエイリアスを区別する
- 関数のローカルテストには `sam local invoke`、API のローカルテストには `sam local start-api` を選べるようにし、イベントの生成方法も知っておいてください。
- Lambda のバージョンとエイリアスの違いを説明し、環境とロールバックにエイリアスを使えるようにしてください。
- API Gateway のステージとステージ変数を使い、各ステージを Lambda のエイリアスに振り分けられるようにしてください。
- モックを使うべき場面（ユニットテスト、API のモック統合）と、デプロイされたテスト環境が必要な場面を知っておいてください。
- 加重エイリアスを、新しいバージョンに一部のトラフィックを送ってテストする方法として認識してください。

重要なポイント:

- テストは段階的に行います。モックを使ったユニットテスト、SAM CLI によるローカル実行、そしてデプロイされた開発とテストのステージです。
- `sam local invoke`、`generate-event`、`start-api`、`start-lambda` がローカルテストを扱います。
- Lambda のバージョンは不変のスナップショットです。エイリアスは、1 つまたは 2 つのバージョンを指す、移動可能で権限が範囲付けられたポインターです。
- API Gateway のステージはデプロイを指し、ステージ変数によって、1 つの API がステージごとに異なるエイリアスを呼び出せます。
- 昇格とロールバックは、再ビルドではなく、エイリアスとステージの更新で行います。
:::
