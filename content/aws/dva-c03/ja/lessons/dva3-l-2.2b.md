---
id: dva3-l-2.2b
exam: dva-c03
exam_version: DVA-C03, in use beginning 2026-12-01
objective_ids:
- dva3-2.2
lang: ja
title: 'コード内の機密データを管理する: Secrets Manager、Parameter Store、AppConfig'
summary: パスワード、API キー、設定をソースコードの外に置く方法を説明します。ローテーションを行う AWS Secrets Manager、Systems Manager Parameter Store の SecureString、AWS AppConfig、そして Lambda でのシークレットのキャッシュを扱います。
sources:
- url: https://docs.aws.amazon.com/secretsmanager/latest/userguide/intro.html
  title: What is AWS Secrets Manager?
  checked: 2026-12-13
  expect:
  - secret
  - rotation
- url: https://docs.aws.amazon.com/secretsmanager/latest/userguide/rotating-secrets.html
  title: Rotate AWS Secrets Manager secrets
  checked: 2026-12-13
  expect:
  - rotation
  - lambda
- url: https://docs.aws.amazon.com/systems-manager/latest/userguide/systems-manager-parameter-store.html
  title: AWS Systems Manager Parameter Store
  checked: 2026-12-13
  expect:
  - securestring
  - parameter
- url: https://docs.aws.amazon.com/systems-manager/latest/userguide/parameter-store-advanced-parameters.html
  title: Managing parameter tiers (Parameter Store)
  checked: 2026-12-13
  expect:
  - advanced
- url: https://docs.aws.amazon.com/secretsmanager/latest/userguide/retrieving-secrets_lambda.html
  title: Use AWS Secrets Manager secrets in AWS Lambda functions
  checked: 2026-12-13
  expect:
  - extension
  - cache
- url: https://docs.aws.amazon.com/appconfig/latest/userguide/what-is-appconfig.html
  title: What is AWS AppConfig?
  checked: 2026-12-13
  expect:
  - feature flag
  - rollback
- url: https://docs.aws.amazon.com/AmazonCloudWatch/latest/logs/mask-sensitive-log-data.html
  title: Help protect sensitive log data with masking (CloudWatch Logs)
  checked: 2026-12-13
  expect:
  - audit and mask sensitive data
  - logs:Unmask
  - not masked
---

:::brief DB パスワードのローテーションで古いシークレットを保持するワーカーが停止
決済サービスのセキュリティレビューで、3 つの問題が見つかりました。データベースのパスワードがリポジトリ内の `config.py` ファイルに書かれています。あるサードパーティー API のキーが、Lambda の環境変数に平文で入っていて、2 年間変更されていません。新しいチェックアウトフローを有効にする機能のスイッチは、ハードコードされた `if` 文であるため、インシデントの最中に無効にするには完全なデプロイが必要です。チケットは、シークレットをコードから移すこと、データベースのパスワードを自動的にローテーションすること、そしてリリースなしで機能スイッチを変更できるようにすることを求めています。このレッスンでは、これら 3 つの指摘を解決する AWS の 3 つのサービスと、開発者がそれらから安全に読み取る方法を扱います。
:::

## Secrets Manager、Parameter Store、AppConfig を比較する

### 機密データとみなされるもの

アプリケーションコード内の機密データには、データベースの認証情報、API キーと OAuth のクライアントシークレット、署名キー、パスワードを埋め込んだ接続文字列、そしてアプリが扱う個人データ（名前、メールアドレス、カード情報）が含まれます。開発者の目標には 3 つの部分があります。シークレットをソースコードとビルド成果物から遠ざけること、実行時に最小権限で取得すること、そして機密の値をログや出力で保護すること（マスキングやサニタイズ）です。Git の履歴にあるシークレットは、後のコミットで削除されても残ります。そのため、漏えいしたシークレットへの対処は、削除だけでなく、常に **ローテーション** でなければなりません。

### AWS Secrets Manager

Secrets Manager は、シークレット（テキストまたは JSON のキーと値のペア）を保存し、AWS KMS キーで暗号化し、IAM とリソースポリシーでアクセスを制御し、すべての取得を AWS CloudTrail に記録します。開発者向けの主な機能は次のとおりです。

- **ローテーション**: Secrets Manager は、スケジュールに従ってシークレットをローテーションできます。Amazon RDS、Aurora、Redshift、DocumentDB の認証情報には、マネージドのローテーションオプションがあります。その他のシークレットでは、ローテーションは **Lambda のローテーション関数** を実行します。この関数は、あなたが書くか、AWS のテンプレートから取得したものです。関数は 4 つのステップに従います。シークレットの新しいバージョンを作成し、それをデータベースまたはサービスに設定し、テストし、最後に `AWSCURRENT` ラベルを新しいバージョンへ移動させます。
- **バージョンとステージングラベル**: 各シークレットにはバージョンがあります。`AWSCURRENT` はクライアントが使うべきバージョンを、`AWSPREVIOUS` はその 1 つ前のバージョンを、`AWSPENDING` はローテーション中のバージョンを示します。常に `AWSCURRENT` を要求するクライアントは、コードを変更せずに新しい値を取得します。
- **クロスアカウントアクセス** は、シークレットのリソースポリシーと、別のアカウントを許可するキーポリシーを持つカスタマー管理の KMS キーを組み合わせて機能します（AWS 管理キーは共有できません）。
- **取得**: SDK から `GetSecretValue` を呼び出します。リクエストごとに API 呼び出しを 1 回行うことを避けるため、値をキャッシュします。AWS SDK のキャッシュライブラリ、または **AWS Parameters and Secrets Lambda Extension** を使います。この拡張機能は Lambda の実行環境の内部で動作し、ローカルの HTTP エンドポイント経由でキャッシュされた値を提供します。

### Systems Manager Parameter Store

Parameter Store は、`/payments/prod/db/host` のような階層で設定値を保持します。パラメーターのタイプは `String`、`StringList`、`SecureString` です。**SecureString** の値は KMS キーで暗号化されます。`GetParameter --with-decryption` で復号した値を読み取りますが、この操作には `ssm:GetParameter` と `kms:Decrypt` の両方の権限が必要です。パラメーターには 2 つの層があります。**Standard**（追加料金なし、値は小さい）と **Advanced**（値が大きく、有効期限などのパラメーターポリシーを使え、パラメーターごとに料金がかかる）です。Parameter Store には、組み込みのローテーションはありません。チームは、機密ではない設定を Parameter Store に、ローテーションが必要なシークレットを Secrets Manager に保存することがよくあります。CloudFormation のテンプレートは、動的参照（`{{resolve:ssm:<parameter-name>}}` と `{{resolve:secretsmanager:<secret-name>}}`）によって両方を参照でき、値をテンプレートのテキストに含めずに済みます。

### AWS AppConfig

AWS AppConfig は Systems Manager の機能の 1 つで、コードのデプロイなしに、**アプリケーションの設定と機能フラグ** を実行中のアプリケーションへ配信します。アプリケーション、環境（たとえば `prod`）、設定プロファイル（機能フラグ、または自由形式の JSON や YAML）を作成します。**デプロイ戦略** は、新しい設定がクライアントに届く速度を制御します（たとえば、ベイク時間を置いて 10 分かけて直線的に展開する）。デプロイ中に CloudWatch アラームが発生すると、AppConfig は自動的にロールバックできます。バリデーター（JSON スキーマまたは Lambda 関数）は、不正な設定を配信前に拒否します。アプリケーションは、AppConfig のデータ API を通じて設定を取得します。Lambda では、設定をキャッシュする AppConfig Lambda 拡張機能を通じて取得します。

### 使い分け

| 必要なもの | 最適なサービス | 理由 |
|---|---|---|
| ローテーションが必要なデータベースのパスワード | Secrets Manager | Lambda による組み込みのローテーションと、ステージングラベル |
| 複数のサービスで共有するサードパーティー API キー | Secrets Manager | リソースポリシー、クロスアカウント、監査証跡 |
| 機密ではない設定（ホスト名、テーブル名） | Parameter Store の String | 階層構造。Standard 層では追加料金なし |
| ローテーションは不要で、コストを抑えたいシークレットの値 | Parameter Store の SecureString | KMS による暗号化、IAM による制御 |
| 機能フラグと実行時のスイッチ | AWS AppConfig | 段階的なロールアウト、検証、アラームによるロールバック |
| テンプレート内でデプロイ時にだけ必要な値 | CloudFormation の動的参照 | 値がテンプレートに保存されない |

### 環境変数とその限界

Lambda の環境変数は、KMS キーによって保存時に暗号化されます。しかし、関数の設定を表示する権限を持つ人なら誰でも値を読めますし、関数の設定をダンプするツールにも表示されます。テーブル名のような、機密ではない設定には問題ありません。シークレットの場合は、環境変数に **参照**（シークレットの名前または ARN）を保存し、実行時に値を取得してください。

### ログから機密データを遠ざける

構造化ログはデバッグに役立ちますが、リクエスト全体を出力するログの 1 行は、トークン、パスワード、個人データを漏えいさせることがあります。ログに出力する前にフィールドをマスクしてください（たとえば、カード番号の末尾 4 桁だけを残す）。`Authorization` ヘッダーは決してログに出力しないでください。CloudWatch Logs の **データ保護ポリシー** を使うと、ロググループ内の機密データのパターンを検出してマスクできます。シークレットを含むスタックトレースを API クライアントに返してはいけません。

### ログ内の機密データをマスキングする

ログもデータストアとして扱います。不要な個人情報や医療情報は記録前に削除します。CloudWatch Logs のデータ保護ポリシーは、取り込まれたイベント内の選択済み管理データ識別子またはカスタム識別子を監査し、マスキングできます。マスキングは対応する出力先に適用され、`logs:Unmask` 権限を持つプリンシパルは元の値を確認できます。ポリシー設定前に取り込んだイベントはさかのぼってマスキングされません。検出結果は選択した識別子とパターンに左右されるため、アプリケーション側のデータ最小化とアクセス制御も維持します。

- アプリケーション: ログ記録前に不要なフィールドを省略または編集
- CloudWatch Logs: 取り込み時に選択した識別子を監査してマスキング
- IAM: logs:Unmask を承認済みの対応者に限定

## シークレットを適切にキャッシュし認証失敗時に更新する

チームは、指摘事項を 1 つずつ修正します。

**1. データベースのパスワードを、ローテーション付きで Secrets Manager に移す。**

```bash
aws secretsmanager create-secret \
  --name payments/prod/db \
  --secret-string '{"username":"app","password":"<generated>","host":"payments.cluster-abc.eu-west-1.rds.amazonaws.com"}'

aws secretsmanager rotate-secret \
  --secret-id payments/prod/db \
  --rotation-lambda-arn arn:aws:lambda:eu-west-1:111122223333:function:rds-rotation \
  --rotation-rules '{"ScheduleExpression":"rate(30 days)"}'
```

関数の実行ロールには、この権限だけを与えます（カスタマー管理キーの場合は、そのキーに対する `kms:Decrypt` も加えます）。

```json
{
  "Effect": "Allow",
  "Action": "secretsmanager:GetSecretValue",
  "Resource": "arn:aws:secretsmanager:eu-west-1:111122223333:secret:payments/prod/db-*"
}
```

**2. キャッシュを使って Lambda から読み取る。** AWS Parameters and Secrets Lambda Extension をレイヤーとして追加すると、関数はローカルのエンドポイントから読み取ります。拡張機能は、有効期間（TTL）に従ってキャッシュを更新します。

```python
import json, os, urllib.request

PORT = os.environ.get("PARAMETERS_SECRETS_EXTENSION_HTTP_PORT", "2773")
URL = f"http://localhost:{PORT}/secretsmanager/get?secretId=payments/prod/db"

def get_db_secret():
    req = urllib.request.Request(URL)
    req.add_header("X-Aws-Parameters-Secrets-Token", os.environ["AWS_SESSION_TOKEN"])
    with urllib.request.urlopen(req) as r:
        return json.loads(json.loads(r.read())["SecretString"])
```

拡張機能を使わない場合も、同じ考え方を SDK で実現できます。ハンドラーの外で `get_secret_value` を 1 回呼び出し、認証の失敗時に再取得します。こうすると、ローテーションによって実行中の関数が壊れることはありません。

**3. 平文の API キーの変数を置き換える。** キーを Secrets Manager に移します。Lambda の環境変数には、`API_KEY_SECRET=payments/prod/partner-key` だけを入れます。古いキーは、漏えいしていたため、パートナー側で失効させます。

**4. 機能スイッチを AppConfig に移す。** 機能フラグのプロファイル `checkout` には、`{"newFlow": {"enabled": false}}` を入れます。チームは、直線的な戦略と、チェックアウトのエラー率に対する CloudWatch アラームを使って、値を `true` に変える変更をデプロイします。アラームが発生すると、AppConfig はコードのリリースなしでフラグをロールバックします。

**5. 機密ではない設定。** テーブル名とパートナー API のベース URL は、`/payments/prod/` の下で Parameter Store に保存します。コールドスタート時に `get_parameters_by_path` を使って 1 回だけ読み取ります。

:::predict 組み込みの自動シークレットローテーションとクロスアカウント管理を提供する AWS サービスはどれですか。
AWS Secrets Manager が Lambda 経由の自動ローテーション、KMS 暗号化、リソースポリシーを提供します。
:::

:::warning レビューなしで平文シークレットを Lambda 環境変数に入れない
- **漏えいしたシークレットを、ローテーションせずにコードから削除すること。** シークレットはリポジトリの履歴と古いビルド成果物に残ります。先にローテーションし、そのあとで後始末をしてください。
- **リクエストごとにシークレットを取得すること。** 遅延、コスト、スロットリングのリスクが増えます。SDK のキャッシュや Lambda 拡張機能でキャッシュし、失敗時に再取得してください。
- **`*` に対して `secretsmanager:*` を付与すること。** ロールの範囲は、シークレットの ARN と `GetSecretValue` に限定してください。`kms:Decrypt` は、そのシークレットを保護するキーに対してだけ追加してください。
- **AWS 管理キーを使ったままアカウント間でシークレットを共有すること。** クロスアカウントアクセスには、カスタマー管理の KMS キーが必要です。
- **復号せずに SecureString を読み取ること。** `WithDecryption` を指定しないと、呼び出しは暗号文を返します。また、ロールには `kms:Decrypt` も必要です。
- **イベント全体をログに出力すること。** トークンや個人データが CloudWatch Logs に入ってしまいます。フィールドをマスクし、データ保護ポリシーを使ってください。
:::

:::exam-lens Secrets Manager、Parameter Store、AppConfig を使い分ける
- シナリオにローテーション、RDS の認証情報、クロスアカウントのシークレットが出てきたら Secrets Manager を選んでください。階層化された設定と低コストの SecureString の値には Parameter Store を選んでください。
- 機能フラグや、再デプロイなしの設定変更で、段階的なロールアウトとロールバックが必要なら AppConfig を選んでください。
- Lambda 関数がシークレットを効率よく読み取る方法（キャッシュ、拡張機能）と、必要な IAM と KMS の権限を知っておいてください。
- 環境変数は機密ではない設定に向いていること、また、コードや変数に入っているシークレットは移動してローテーションしなければならないことを認識してください。
- 機密データをログやレスポンスに含めないようにする方法を知っておいてください。

重要なポイント:

- シークレットは、Secrets Manager か Parameter Store の SecureString に置くべきで、コード、テンプレート、平文の環境変数には置いてはいけません。
- Secrets Manager は、Lambda のローテーション関数、ステージングラベル、カスタマー管理キーによるクロスアカウント共有を提供します。
- Parameter Store は、Standard 層または Advanced 層で階層化された設定を保持します。SecureString は KMS を使います。
- AppConfig は、検証とアラームによるロールバックを伴って、機能フラグと設定を段階的に配信します。
- 実行時にはシークレットをキャッシュし、特定のリソースに対して `GetSecretValue` と `kms:Decrypt` だけを付与してください。
- ログの機密の値はマスクし、漏えいしたものはすべてローテーションしてください。
:::
