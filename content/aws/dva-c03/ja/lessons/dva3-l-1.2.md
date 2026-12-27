---
id: dva3-l-1.2
exam: dva-c03
exam_version: DVA-C03, in use beginning 2026-12-01
objective_ids:
- dva3-1.2
lang: ja
title: AWS Lambda 関数の構成
summary: ハンドラー、ランタイム、メモリ、タイムアウト、環境変数、レイヤー、バージョンとエイリアス、拡張機能、実行ロールを、ドキュメントに記載された上限とともに説明します。
sources:
- url: https://docs.aws.amazon.com/lambda/latest/dg/configuration-function-common.html
  title: Configuring Lambda function options
  checked: 2026-12-13
  expect:
  - memory
  - timeout
- url: https://docs.aws.amazon.com/lambda/latest/dg/gettingstarted-limits.html
  title: Lambda quotas
  checked: 2026-12-27
  expect:
  - 10,240
  - environment variables
- url: https://docs.aws.amazon.com/lambda/latest/dg/configuration-envvars.html
  title: Using Lambda environment variables
  checked: 2026-12-13
  expect:
  - environment variables
  - encryption
- url: https://docs.aws.amazon.com/lambda/latest/dg/configuration-layers.html
  title: Managing Lambda dependencies with layers
  checked: 2026-12-13
  expect:
  - layers
- url: https://docs.aws.amazon.com/lambda/latest/dg/configuration-aliases.html
  title: Lambda function aliases
  checked: 2026-12-13
  expect:
  - alias
  - weighted
- url: https://docs.aws.amazon.com/lambda/latest/dg/lambda-intro-execution-role.html
  title: Defining Lambda function permissions with an execution role
  checked: 2026-12-13
  expect:
  - execution role
---

:::brief ハンドラーとタイムアウト不一致で Lambda デプロイが失敗した
開発者が、新しい画像のリサイズ関数をデプロイします。3 MB のテスト画像では動きますが、40 MB の写真ではタイムアウトします。接続文字列がハードコードされているため、ステージング環境で誤ったデータベースを読みます。さらに、結果を S3 に書き込むときに「access denied」で失敗します。コードレビューでは、Lambda 関数が持つ各設定を順に確認し、それぞれがどの症状を解決するかを見ていきます。
:::

## ハンドラー、ランタイム、メモリ、タイムアウト、環境変数を設定する

### 関数の構成要素

AWS Lambda 関数は、あなたのコードとその構成から成ります。主な設定は次のとおりです。

- **ランタイム**: 言語の実行環境です。たとえば Python、Node.js、Java、.NET、Ruby、またはカスタムランタイムです。サポートされている最新のバージョンを選んでください。
- **ハンドラー**: Lambda が呼び出すエントリポイントです。ファイル名と関数名で書きます（例: `app.handler` は、ファイル `app.py` の関数 `handler`）。ハンドラーの文字列が誤っていると、「unable to import module」や「handler not found」のエラーになります。
- **アーキテクチャ**: `x86_64` または `arm64` です。依存関係が対応していれば、Arm (Graviton) の方が、一般に作業単位あたりのコストが安くなります。
- **メモリ**: 128 MB から 10,240 MB まで、1 MB 単位で設定します。Lambda はメモリに比例して CPU の能力を割り当てます。1,769 MB の関数は、1 つの vCPU 相当になります。メモリを増やすだけでは、ネットワーク帯域幅が増えるとは限りません。
- **タイムアウト**: 1 回の呼び出しが実行できる最長時間です。クォータのページによると、オンデマンドの Lambda Event Function の 1 回の呼び出しの上限は 1,800 秒（30 分）です。新しい関数の既定値は短く（コンソールでは 3 秒）、そのため長いジョブは、この値を増やすまで失敗します。必要な分だけ高く設定してください。上限を設けておくと、止まった呼び出しに対して料金を払い続けることを防げます。
- **一時ストレージ（`/tmp`）**: 既定では 512 MB で、最大 10,240 MB まで設定できます。1 つの実行環境にローカルなもので、共有されず、永続もしません。
- **実行ロール**: 関数が引き受ける IAM ロールです。AWS サービスを呼び出すための権限を関数に与えます。また、CloudWatch Logs にログを書き込む権限も必要です。基本の実行ポリシーがそれを提供します。
- **リソースベースのポリシー**: 関数を**誰が呼び出せるか**を制御します（たとえば S3 や API Gateway）。関数が**何をできるか**を制御する実行ロールとは混同しないでください。

### 環境変数

環境変数は、コードとは別の構成を保持します。テーブル名、ログレベル、ステージ名などです。すべての環境変数を合わせると、1 つの関数あたり 4 KB までです。Lambda は既定では AWS が管理するキーで保存時に暗号化し、さらに制御を強めたい場合は**カスタマー管理の KMS キー**を選べます。パスワードなどのシークレットを環境変数に入れるのは、最善とは言えません。構成を読める人は誰でもそれを見られるからです。シークレットは AWS Secrets Manager か SSM Parameter Store に保存し、起動時に取得してください（セキュリティのレッスンを参照）。環境から構成を読み込むと、同じパッケージを開発、テスト、本番で実行できます。

### デプロイパッケージ: ZIP かコンテナイメージ

コードは、**.zip アーカイブ**（直接アップロードする場合は圧縮後 50 MB、レイヤーを含めて解凍後 250 MB）か、Amazon ECR の**コンテナイメージ**（最大 10 GB）としてデプロイします。機械学習ライブラリのような大きな依存関係や、チームがすでにコンテナをビルドしている場合は、イメージを使います。より大きな zip ファイルは S3 経由になります。

### レイヤー

**レイヤー**は、関数に付加するライブラリ、カスタムランタイム、その他のファイルを含む zip アーカイブです。`/opt` に展開されます。1 つの関数は最大 5 つのレイヤーを使えます。レイヤーは関数のパッケージを小さく保ち、多くの関数が 1 つの依存関係を共有することを可能にし、ライブラリを 1 か所で更新できるようにします。各関数のバージョンは特定のレイヤー**バージョン**を指すため、新しいレイヤーのバージョンを付けるには、新しい関数の構成が必要です。

### バージョンとエイリアス

すべての関数には、編集可能な `$LATEST` があります。**バージョンの発行**は、コードと構成の変更不可能なスナップショットを、番号（1、2、3）付きで作成します。**エイリアス**は、`prod` や `staging` などの名前を付けてバージョンを指すポインターです。イベントソースや呼び出し側はエイリアスの ARN を使うため、呼び出し側を変更せずに、エイリアスを移動するだけでリリースを昇格できます。エイリアスは、**重み**によって 2 つのバージョンにトラフィックを分割できます。たとえば、バージョン 5 に 90%、バージョン 6 に 10% です。これがカナリアリリースになります。

### 拡張機能

**Lambda 拡張機能**は、同じ環境で関数と並行して動き、監視、セキュリティ、構成のツールと連携します。たとえば、テレメトリを送信する、またはシークレットをキャッシュするレイヤーです。拡張機能は初期化フェーズで起動し、呼び出しの間や呼び出しの後にも動くことができます。

### トリガーと送信先

**トリガー**は、関数を呼び出すものです。API Gateway、S3、SQS、EventBridge、ストリーム、その他多くのものがあります。**送信先**は、非同期呼び出しの結果（成功か失敗か）を、別のサービスに送ります（エラー処理のレッスンで扱います）。

**間違ったランタイムやアーキテクチャ向けに作成されたレイヤー。** x86_64 向けにコンパイルされたネイティブライブラリは、arm64 では失敗します。

```oca-lab
{
  "id": "dva3-l-1-2-lambda-sam-yaml",
  "type": "code",
  "lang": "yaml",
  "file": "template.yaml",
  "title": "AWS SAM で AWS Lambda 関数を設定する",
  "prompt": "OrderFunction に Handler: app.lambda_handler、MemorySize: 512、Timeout: 30 を設定して template.yaml を更新してください。",
  "trademark": "AWS 公式ドキュメントに基づくブラウザーシミュレーションです。Amazon Web Services および AWS は Amazon.com, Inc. またはその関連会社の商標です。OpenCert Academy は AWS と提携していません。",
  "starter": "AWSTemplateFormatVersion: '2010-09-09'\nTransform: AWS::Serverless-2016-10-31\nResources:\n  OrderFunction:\n    Type: AWS::Serverless::Function\n    Properties:\n      CodeUri: src/\n      Runtime: python3.12\n      Handler: TODO\n      MemorySize: TODO\n      Timeout: TODO\n",
  "hint": "3 つの TODO を Handler: app.lambda_handler、MemorySize: 512、Timeout: 30 に置き換えてください。",
  "diagnostics": [
    {
      "match": "TODO",
      "why": "すべての TODO を必要な SAM プロパティ値に置き換えてください。"
    }
  ],
  "tests": [
    {
      "name": "Handler を app.lambda_handler に設定",
      "mustMatch": "^ {6}Handler: +(?:app\\.lambda_handler|\"app\\.lambda_handler\"|\\x27app\\.lambda_handler\\x27)(?: +#.*)? *\\r?$",
      "okMsg": "Python モジュールとエントリー関数に一致しました。",
      "failMsg": "Handler: app.lambda_handler を設定してください。"
    },
    {
      "name": "メモリ 512 MB を割り当て",
      "mustMatch": "^ {6}MemorySize: +512(?: +#.*)? *\\r?$",
      "okMsg": "CPU とコストのバランスを取った 512 MB に設定されました。",
      "failMsg": "MemorySize: 512 を設定してください。"
    },
    {
      "name": "Timeout を 30 秒に設定",
      "mustMatch": "^ {6}Timeout: +30(?: +#.*)? *\\r?$",
      "okMsg": "Timeout が 30 秒に設定されました。",
      "failMsg": "Timeout: 30 を設定してください。"
    }
  ]
}
```

## 再利用可能な SDK クライアントをハンドラー外で初期化する

シナリオの 3 つの症状を修正します。

1. **タイムアウトとメモリ。** 大きな写真には CPU と時間が必要です。メモリ（CPU も増える）とタイムアウトを増やし、測定します。最初の試みとしては、2,048 MB とタイムアウト 60 秒を設定するのが典型的です。
2. **環境ごとの構成。** ハードコードされたデータベース名を、環境変数に置き換えます。
3. **権限。** 出力バケットのプレフィックスに対する `s3:PutObject` を許可する文を、**実行ロール**に追加します。

AWS CLI v2 を使うと、次のようになります。

```bash
aws lambda update-function-configuration \
  --function-name image-resize \
  --memory-size 2048 --timeout 60 \
  --environment 'Variables={TABLE_NAME=thumbs-staging,LOG_LEVEL=INFO}'

aws lambda publish-version --function-name image-resize --description "resize v6"

aws lambda create-alias --function-name image-resize \
  --name prod --function-version 5

# send 10 percent of prod traffic to version 6
aws lambda update-alias --function-name image-resize --name prod \
  --function-version 5 \
  --routing-config 'AdditionalVersionWeights={"6"=0.1}'
```

ロールに追加されるポリシーは次のとおりです。

```json
{
  "Version": "2012-10-17",
  "Statement": [{
    "Effect": "Allow",
    "Action": ["s3:GetObject"],
    "Resource": "arn:aws:s3:::photo-uploads/*"
  },{
    "Effect": "Allow",
    "Action": ["s3:PutObject"],
    "Resource": "arn:aws:s3:::photo-thumbs/*"
  }]
}
```

コードでは、環境変数を一度だけ、ハンドラーの外で読み込みます。そうすると、ウォームな環境でその値を再利用できます。

```python
import os, boto3

TABLE = os.environ["TABLE_NAME"]           # read once per environment
dynamodb = boto3.resource("dynamodb")      # clients created outside the handler
table = dynamodb.Table(TABLE)

def handler(event, context):
    # per-invocation work only
    return {"remaining_ms": context.get_remaining_time_in_millis()}
```

`context` オブジェクトは、関数名、バージョン、リクエスト ID、そして `get_remaining_time_in_millis()` を公開します。タイムアウトに達する前に、長いループを止めるのに役立ちます。バージョン 6 をエイリアスの 100% に昇格させた後で、ロールバックするには、エイリアスを 1 行で更新するだけです。呼び出し側は一度も変更されません。

### 設定の一覧

| 設定 | 覚えておくべき上限または既定値 | 効果 |
|---|---|---|
| メモリ | 128 から 10,240 MB | メモリに比例して CPU が増える |
| タイムアウト | 最大 1,800 秒 | オンデマンドの呼び出し |
| 環境変数 | 合計 4 KB | 構成であり、シークレットの保管場所ではない |
| レイヤー | 関数あたり最大 5 | `/opt` の共有依存関係 |
| `/tmp` | 512 から 10,240 MB | 永続せず、共有もされない |
| zip パッケージ | 圧縮後 50 MB、解凍後 250 MB | 大きな ZIP は S3 経由でアップロード。解凍後の上限は変わらない |
| コンテナイメージ | 最大 10 GB | ECR にプッシュする |

:::predict AWS Lambda で設定メモリを増やすと比例してスケールする別のリソースは何ですか。
割り当て CPU 性能がメモリに比例して増え、計算負荷の高い処理の実行時間が短くなる場合があります。
:::

:::warning 一時ファイル領域 /tmp に永続データを保存しない
- **実行ロールとリソースベースのポリシーを混同すること。** 関数から S3 を呼び出すときの「Access denied」は、実行ロールの問題です。S3 や API Gateway が関数を呼び出すときの「Access denied」は、リソースベースのポリシーの問題です。
- **シークレットを平文の環境変数に入れること。** 構成にアクセスできる人は誰でも読めます。シークレットストアを使ってください。
- **タイムアウトだけを設定すること。** CPU に依存する関数は、メモリが少ないと遅いままです。メモリを増やすと速くなり、実行時間が短くなるため、コストも下がることがあります。
- **トリガーを `$LATEST` に向けること。** それは、あなたの知らないうちに変わります。発行済みのバージョンかエイリアスを使ってください。
- **ハンドラーの中で SDK クライアントを作成すること。** 呼び出しのたびに、その設定コストを払うことになります。グローバルスコープで作成してください。
- **`/tmp` を保存領域として扱うこと。** 環境とともに消えます。永続データには S3、EFS、DynamoDB を使ってください。
:::

:::exam-lens メモリ割り当てと CPU 割り当て・実行上限の関係を押さえる
- どの設定が、どの症状を解決するかを選べるようにしてください。CPU に依存する遅さにはメモリ、長いジョブにはタイムアウト、インポートのエラーにはハンドラー、外部への権限には実行ロールです。
- 構成には環境変数を使い、そのサイズ上限と KMS のオプションを理解してください。認証情報にはシークレットストアを使ってください。
- リリースとロールバックには、（重み付きルーティングを使った）バージョンとエイリアスを使ってください。
- パッケージの選択肢を理解してください。zip、レイヤー、コンテナイメージと、それらの選択を決める上限です。
- Lambda の各設定の上限はクォータのページに由来すること、そして CPU はメモリに比例してスケールすることを理解してください。

重要なポイント:

- 関数は、コード、ランタイム、ハンドラー、アーキテクチャ、メモリ、タイムアウト、ロール、ストレージ、環境変数から成ります。
- メモリが CPU を決めます。タイムアウトには上限があります。環境変数は合計 4 KB で、カスタマー管理の KMS キーを使えます。
- レイヤーは依存関係を共有し、関数あたり最大 5 つまで、`/opt` にマウントされます。
- バージョンは変更できません。エイリアスはバージョンを指し、重みによってトラフィックを分割できます。
- 実行ロールは関数ができることを定義し、リソースベースのポリシーは誰が関数を呼び出せるかを定義します。
:::
