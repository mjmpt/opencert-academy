---
id: dva3-l-2.1
exam: dva-c03
exam_version: DVA-C03, in use beginning 2026-12-01
objective_ids:
- dva3-2.1
lang: ja
title: '開発者のためのIAM: ロール、ポリシー、STS、クロスアカウントアクセス'
summary: アイデンティティポリシーとリソースポリシー、リクエストの評価方法、ロールと信頼ポリシー、AssumeRole、PassRole、クロスアカウントのパターンについて説明します。
sources:
- url: https://docs.aws.amazon.com/IAM/latest/UserGuide/reference_policies_evaluation-logic.html
  title: Policy evaluation logic (AWS IAM)
  checked: 2026-12-13
  expect:
  - explicit deny
- url: https://docs.aws.amazon.com/IAM/latest/UserGuide/id_roles.html
  title: IAM roles
  checked: 2026-12-13
  expect:
  - iam role
  - temporary
- url: https://docs.aws.amazon.com/STS/latest/APIReference/API_AssumeRole.html
  title: AssumeRole (AWS STS API reference)
  checked: 2026-12-13
  expect:
  - assumerole
  - durationseconds
- url: https://docs.aws.amazon.com/IAM/latest/UserGuide/id_roles_use_passrole.html
  title: Grant a user permissions to pass a role to an AWS service
  checked: 2026-12-13
  expect:
  - passrole
- url: https://docs.aws.amazon.com/IAM/latest/UserGuide/best-practices.html
  title: Security best practices in IAM
  checked: 2026-12-13
  expect:
  - least privilege
  - temporary credentials
---

:::brief 本番 Lambda 実行ロールに S3 のワイルドカード権限が付与されていた
アカウントAのレポート用Lambda関数は、アカウントBが所有するS3バケットを読み取る必要があります。また、開発者のCIジョブは、誰も長期的なアクセスキーを作らずに本番アカウントへデプロイする必要があります。ある同僚は「とにかく動かすために」、ポリシーに`"Action": "*", "Resource": "*"`を貼り付けてしまいました。あなたは、これを最小権限のポリシーに置き換えるよう求められています。また、バケットポリシーを変更した後でも、クロスアカウントの読み取りが`AccessDenied`で失敗する理由を説明する必要があります。
:::

## IAM ロール、ポリシー、STS AssumeRole、クロスアカウントアクセスを適用する

### プリンシパル、アイデンティティ、認証情報

**プリンシパル**とは、リクエストを行える主体のことです。IAMユーザー、IAMロール、フェデレーションされたユーザー、AWSサービス、匿名の呼び出し元などがあります。アプリケーションについて、AWSのガイダンスは一貫しています。**長期的なアクセスキーは使わないでください**。ワークロードには**IAMロール**を与え、AWS Security Token Service(STS)から**一時的な認証情報**(アクセスキーID、シークレットキー、セッショントークン)を受け取らせます。ロールは、Lambda関数、ECSタスク、EC2インスタンス(インスタンスプロファイル経由)、CI/CDジョブが引き受けます。人の場合は、フェデレーションを通じて引き受けます。

### ポリシーの種類

- **アイデンティティベースのポリシー**: ユーザー、グループ、またはロールに付与されるJSONです。そのアイデンティティができることを定めます。
- **リソースベースのポリシー**: リソースに付与されるJSONです(S3バケットポリシー、SQSキューポリシー、KMSキーポリシー、Lambdaのリソースポリシー、ロールの信頼ポリシー)。そのリソースにアクセスできる主体を定めます。ほかのアカウントの主体も含まれます。
- **アクセス許可の境界**: アイデンティティベースのポリシーが、ユーザーまたはロールに与えられる最大の権限を定めます。
- **サービスコントロールポリシー(SCP)**: AWS Organizationsで使い、アカウントの最大権限を定めます。
- **セッションポリシー**: ロールを引き受けるときに渡され、そのセッションの権限をさらに絞り込みます。

ポリシーのステートメントには、`Effect`(AllowまたはDeny)、`Action`、`Resource`、任意の`Principal`(リソースポリシーのみ)、任意の`Condition`があります。

```json
{
  "Version": "2012-10-17",
  "Statement": [{
    "Sid": "ReadOneTable",
    "Effect": "Allow",
    "Action": ["dynamodb:GetItem", "dynamodb:Query"],
    "Resource": "arn:aws:dynamodb:eu-west-1:111122223333:table/Orders",
    "Condition": {"ForAllValues:StringEquals": {"dynamodb:LeadingKeys": ["${aws:userid}"]}}
  }]
}
```

### リクエストの評価方法

リクエストに対して、AWSは該当するすべてのポリシーを評価します。

1. 既定では**すべてが拒否**されます(暗黙の拒否)。
2. 該当するどのポリシーの**明示的なDeny**も、すべてのAllowに優先します。
3. それ以外の場合は、**Allow**が存在しなければならず、境界(SCP、アクセス許可の境界、セッションポリシー)もそれを許可しなければなりません。
4. **同じアカウント内**では、アイデンティティポリシーまたはリソースポリシーのどちらかにAllowがあれば十分です(キーポリシーで許可が必要なKMSキーなど、いくつかの例外があります)。
5. **クロスアカウント**のアクセスでは、**両方**が許可しなければなりません。呼び出し元のアカウントのアイデンティティポリシーと、リソースのアカウントのリソースポリシーです。

これがシナリオの答えです。アカウントBのバケットポリシーはアカウントAのロールを許可していましたが、アカウントAの関数のロールには、そのバケットに対する`s3:GetObject`の権限がありませんでした。クロスアカウントでは、両側でAllowが必要です。

### ロール: 信頼ポリシーと権限

IAMロールには、2種類のポリシーがあります。

- **信頼ポリシー**(ロールに付くリソースベースのポリシー)は、**誰がそのロールを引き受けられるか**を定めます。たとえば`lambda.amazonaws.com`、別のアカウントのロール、またはフェデレーションされたアイデンティティです。
- **アクセス許可のポリシー**は、引き受けた後にそのロールができることを定めます。

```json
{
  "Version": "2012-10-17",
  "Statement": [{
    "Effect": "Allow",
    "Principal": {"AWS": "arn:aws:iam::111122223333:role/ci-deployer"},
    "Action": "sts:AssumeRole",
    "Condition": {"StringEquals": {"sts:ExternalId": "partner-7781"}}
  }]
}
```

`ExternalId`の条件は、第三者が自分のアカウントのロールを引き受ける場合の「混乱した代理(confused deputy)」問題から守ります。

### AWS STSとAssumeRole

`sts:AssumeRole`は、ロールの一時的な認証情報を返します。`DurationSeconds`の既定値は1時間で、ロールの最大セッション時間(1時間から12時間まで)によって制限されます。ロールのチェーン(あるロールが別のロールを引き受けること)は、1時間のセッションに制限されます。関連する呼び出しには、`AssumeRoleWithWebIdentity`(OIDCのアイデンティティプロバイダー。Kubernetesのサービスアカウントや GitHub Actionsで使われます)、`AssumeRoleWithSAML`、`GetSessionToken`があります。`aws sts get-caller-identity`で、いま使っているアイデンティティが分かります。

### PassRole

ロールをサービスに渡す場合(たとえば、実行ロールを指定してLambda関数を作成する、またはECSタスクを作成する場合)、呼び出し元はそのロールに対する**`iam:PassRole`**が必要です。これにより、ユーザーがより強力なロールをサービスに渡して権限を昇格させることを防ぎます。PassRoleは、特定のロールのARNと、`iam:PassedToService`条件キーによるサービスに限定してください。

### サービスロールと実行ロール

**サービスロール**とは、サービスがあなたのアカウントで動作するために引き受けるロールです(CodePipeline、CloudFormation、Lambdaなど)。関数やパイプラインごとに、それぞれを狭く保ってください。

### 属性ベースと条件ベースのアクセス

条件を使うと、タグ、IPアドレス、時刻、暗号化、多要素認証、またはリクエストのプリンシパルのタグによって権限を絞り込めます。**ABAC(属性ベースのアクセス制御)**は、プリンシパルとリソースのタグを比較します(`aws:PrincipalTag/team`が`aws:ResourceTag/team`と等しい)。これにより、1つのポリシーを多くのチームに拡張できます。

| アクセス方式 | 用途 | 主な確認点 |
|---|---|---|
| 一時認証情報を使う IAM ロール | AWS ワークロード、クロスアカウントアクセス | 信頼ポリシーと権限ポリシーを確認 |
| Cognito ユーザープール | アプリユーザーのサインイン | 想定した JWT とクレームを検証 |
| Cognito ID プール | アプリユーザー用の一時 AWS 認証情報 | ユーザー自身のリソースにロールを制限 |
| 署名付き URL | S3 の単一操作への一時アクセス | URL をベアラートークンとして保護 |

- **ロールが許す長さを超えるセッションを使うこと。** `DurationSeconds`は、ロールの最大セッション時間を超えられません。

```oca-lab
{
  "id": "dva3-l-2-1-iam-least-privilege",
  "type": "policy",
  "title": "Lambda 実行ロールの最小権限チェック",
  "prompt": "order_fn が orders/in.json の読み取りと results/out.json の書き込みだけでき、削除や無関係な IAM 操作は拒否されるよう調整してください。",
  "trademark": "AWS 公式ドキュメントに基づくブラウザーシミュレーションです。Amazon Web Services および AWS は Amazon.com, Inc. またはその関連会社の商標です。OpenCert Academy は AWS と提携していません。",
  "rules": [
    {
      "id": "allow-s3-get-orders",
      "effect": "ALLOW",
      "subject": "order_fn_role",
      "action": "s3:GetObject",
      "resource": "arn:aws:s3:::acme-orders/orders/in.json",
      "enabled": true
    },
    {
      "id": "allow-s3-put-results",
      "effect": "ALLOW",
      "subject": "order_fn_role",
      "action": "s3:PutObject",
      "resource": "arn:aws:s3:::acme-orders/results/out.json",
      "enabled": false
    },
    {
      "id": "allow-s3-delete-legacy",
      "effect": "ALLOW",
      "subject": "order_fn_role",
      "action": "s3:DeleteObject",
      "resource": "arn:aws:s3:::acme-orders/orders/in.json",
      "enabled": true
    },
    {
      "id": "deny-s3-delete-orders",
      "effect": "DENY",
      "subject": "order_fn_role",
      "action": "s3:DeleteObject",
      "resource": "arn:aws:s3:::acme-orders/orders/in.json",
      "enabled": false
    }
  ],
  "requests": [
    {
      "label": "order_fn が orders/in.json を読む",
      "subject": "order_fn_role",
      "action": "s3:GetObject",
      "resource": "arn:aws:s3:::acme-orders/orders/in.json",
      "expect": "ALLOW",
      "explain": "入力オブジェクトの読み取り権限が必要です。"
    },
    {
      "label": "order_fn が results/out.json を書く",
      "subject": "order_fn_role",
      "action": "s3:PutObject",
      "resource": "arn:aws:s3:::acme-orders/results/out.json",
      "expect": "ALLOW",
      "explain": "出力を保存するため allow-s3-put-results を有効にしてください。"
    },
    {
      "label": "order_fn が orders/in.json の削除を試みる",
      "subject": "order_fn_role",
      "action": "s3:DeleteObject",
      "resource": "arn:aws:s3:::acme-orders/orders/in.json",
      "expect": "DENY",
      "explain": "deny-s3-delete-orders を有効にするか allow-s3-delete-legacy を無効化してください。"
    },
    {
      "label": "order_fn が iam:CreateUser を試みる",
      "subject": "order_fn_role",
      "action": "iam:CreateUser",
      "resource": "*",
      "expect": "DENY",
      "explain": "Allow のない無関係な IAM 操作は暗黙の拒否で遮断されます。"
    }
  ]
}
```

## 実行ロールと信頼ポリシーを最小権限に絞る

レポート関数のワイルドカードポリシーを置き換えます。まず、必要なものを特定します(たとえばCloudTrailやIAM Access Analyzerのポリシー生成を使います)。そのうえで、アカウントAに狭いステートメントを書きます。

```json
{
  "Version": "2012-10-17",
  "Statement": [{
    "Effect": "Allow",
    "Action": ["s3:GetObject"],
    "Resource": "arn:aws:s3:::partner-b-reports/monthly/*"
  }]
}
```

そして、アカウントBにはバケットポリシーを設定します。

```json
{
  "Version": "2012-10-17",
  "Statement": [{
    "Effect": "Allow",
    "Principal": {"AWS": "arn:aws:iam::111122223333:role/report-reader"},
    "Action": "s3:GetObject",
    "Resource": "arn:aws:s3:::partner-b-reports/monthly/*"
  }]
}
```

両方が揃えば、関数は読み取れるようになります。バケットがお客様が管理するキーでSSE-KMSを使っている場合は、アカウントBのキーポリシーもロールを許可しなければなりません(KMSの章を参照)。

CIでは、キーを保存する代わりにデプロイ用のロールを引き受けます。シェルでは次のようにします。

```bash
CREDS=$(aws sts assume-role \
  --role-arn arn:aws:iam::999988887777:role/prod-deployer \
  --role-session-name ci-$CI_JOB_ID \
  --duration-seconds 3600 \
  --query Credentials --output json)

export AWS_ACCESS_KEY_ID=$(echo "$CREDS" | jq -r .AccessKeyId)
export AWS_SECRET_ACCESS_KEY=$(echo "$CREDS" | jq -r .SecretAccessKey)
export AWS_SESSION_TOKEN=$(echo "$CREDS" | jq -r .SessionToken)
aws sts get-caller-identity
```

コードの中では、SDKで同じことができ、期限の前に更新もできます。

```python
import boto3

sts = boto3.client("sts")
resp = sts.assume_role(RoleArn="arn:aws:iam::999988887777:role/prod-deployer",
                       RoleSessionName="deploy")
c = resp["Credentials"]
s3 = boto3.client("s3", aws_access_key_id=c["AccessKeyId"],
                  aws_secret_access_key=c["SecretAccessKey"],
                  aws_session_token=c["SessionToken"])
```

CLIのプロファイルでは、`~/.aws/config`に`role_arn`と`source_profile`を書けば、宣言的に同じことができます。最後に、危険な操作に対する拒否をガードレールとして追加します。明示的なDenyは覆せないためです。

```json
{"Effect":"Deny","Action":"s3:DeleteBucket","Resource":"*"}
```

:::predict アイデンティティポリシーが s3:DeleteObject を許可し、バケットポリシーが明示的に拒否している場合、実効結果はどうなりますか。
Deny です。AWS IAM では明示的な拒否が常にすべての許可に優先します。
:::

:::warning 長期的な IAM アクセスキーをアプリコードに埋め込まない
- **本番のポリシーでワイルドカードを使うこと。** 具体的なアクションとリソースのARNを使ってください。コードが呼び出すものから始めます。
- **クロスアカウントの呼び出しの片側だけを修正すること。** アイデンティティポリシーとリソースポリシーの両方が許可しなければなりません。
- **コードやCIの変数に長期的なアクセスキーを入れること。** ロール、ウェブアイデンティティフェデレーション、またはIAM Identity Centerを使ってください。
- **`iam:PassRole`を忘れること。** ロールを指定して関数やタスクを作成すると、「iam:PassRoleを実行する権限がありません」で失敗します。
- **信頼ポリシーとアクセス許可のポリシーを混同すること。** 「sts:AssumeRoleを実行する権限がありません」は信頼の問題です。「s3:GetObjectを実行する権限がありません」はアクセス許可の問題です。
- **Allowが Denyに勝つと思い込むこと。** 明示的なDenyは常に優先されます。
:::

:::exam-lens アイデンティティポリシー、リソースポリシー、明示的拒否を評価する
- 不足している権限がどこにあるかを判断できるようにします。アイデンティティポリシー、リソースポリシー、信頼ポリシー、アクセス許可の境界、SCP、KMSキーポリシーのいずれかです。
- 評価の規則を適用できるようにします。既定の拒否、明示的なDenyが優先すること、クロスアカウントでは両側のAllowが必要なことです。
- アクセスキーの代わりに、STSによるロールと一時的な認証情報を使えるようにします。OIDCフェデレーションには`AssumeRoleWithWebIdentity`を選びます。
- `iam:PassRole`を正しく使い、規模の大きな最小権限のために条件やABACを使えるようにします。
- ポリシーを読んで、それが何を許可しているかを説明できるようにします。

重要なポイント:

- ロールと一時的な認証情報を優先してください。長期的なキーは避けます。
- リクエストは既定で拒否されます。明示的なDenyが優先されます。クロスアカウントでは両側のAllowが必要です。
- ロールには信頼ポリシー(誰が引き受けられるか)と、アクセス許可のポリシー(何ができるか)があります。
- STSが一時的な認証情報を発行します。既定のセッションは1時間です。
- `iam:PassRole`はロールの受け渡しを守ります。条件とABACは、最小権限を規模に合わせて拡張します。
:::
