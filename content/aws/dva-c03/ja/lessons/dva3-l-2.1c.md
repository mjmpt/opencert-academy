---
id: dva3-l-2.1c
exam: dva-c03
exam_version: DVA-C03, in use beginning 2026-12-01
objective_ids:
- dva3-2.1
lang: ja
title: プログラムからのアクセス、Signature Version 4、API の認可パターン
summary: CLI と SDK が認証を行う仕組み（プロファイル、SSO、ロールの認証情報、Signature Version 4）と、API Gateway のオーソライザーやサービス間の呼び出しを保護する方法を説明します。
sources:
- url: https://docs.aws.amazon.com/IAM/latest/UserGuide/reference_sigv.html
  title: AWS Signature Version 4 for API requests
  checked: 2026-12-13
  expect:
  - signature version 4
- url: https://docs.aws.amazon.com/sdkref/latest/guide/standardized-credentials.html
  title: Credential providers (AWS SDKs and Tools reference guide)
  checked: 2026-12-13
  expect:
  - credential provider chain
- url: https://docs.aws.amazon.com/cli/latest/userguide/cli-configure-role.html
  title: Using an IAM role in the AWS CLI
  checked: 2026-12-13
  expect:
  - role_arn
  - source_profile
- url: https://docs.aws.amazon.com/cli/latest/userguide/cli-configure-sso.html
  title: Configuring IAM Identity Center authentication with the AWS CLI
  checked: 2026-12-13
  expect:
  - sso
- url: https://docs.aws.amazon.com/apigateway/latest/developerguide/apigateway-use-lambda-authorizer.html
  title: Use API Gateway Lambda authorizers
  checked: 2026-12-13
  expect:
  - lambda authorizer
  - token
  - request
- url: https://docs.aws.amazon.com/AmazonS3/latest/userguide/ShareObjectPreSignedURL.html
  title: Sharing objects with presigned URLs (Amazon S3)
  checked: 2026-12-13
  expect:
  - time-limited permission
  - presigned URL
---

:::brief 内部サービス呼び出しが SignatureDoesNotMatch で失敗した
開発者のノートパソコン、CI ランナー、Lambda 関数、オンプレミスのバッチサーバーがすべて AWS API を呼び出していますが、それぞれ異なる認証情報を使っています。セキュリティチームは、先四半期に公開リポジトリへコミットされたアクセスキーを見つけ、すべてのワークロードを短期間有効な認証情報へ移行したいと考えています。同時に、あるパートナーは独自のトークン形式で社内 API を呼び出す必要があり、2 つのマイクロサービスはパスワードを共有せずに互いを呼び出す必要があります。この各ケースに適切な認証方法を対応させていきます。
:::

## SigV4 署名と API 認可パターンを適用する

### 認証情報の取得元

プログラムからのアクセスとは、SDK、CLI、または生の HTTP を使って AWS API を呼び出すことです。すべてのリクエストは認証情報で **署名** されます。SDK と CLI は、**認証情報プロバイダーチェーン** と呼ばれる決まった順序で認証情報を探します。正確な順序は SDK とツールのリファレンスガイドに定義されており、一般的には次の項目を含みます。

1. コードまたはコマンドラインでの明示的なパラメーター（避けてください）。
2. 環境変数（`AWS_ACCESS_KEY_ID`、`AWS_SECRET_ACCESS_KEY`、`AWS_SESSION_TOKEN`、`AWS_PROFILE`）。
3. ウェブ ID トークン（たとえば `AssumeRoleWithWebIdentity` を通じた Kubernetes や GitHub Actions）。
4. 共有の `~/.aws/credentials` と `~/.aws/config` ファイル、および **プロファイル**（**IAM Identity Center（SSO）** やロールのプロファイルを含む）。
5. コンテナの認証情報（ECS タスクロール）と、**インスタンスプロファイル**の認証情報（EC2）。

Lambda は環境変数を通じて関数の実行ロールの認証情報を提供するため、SDK はそのまま動作します。各ワークロードに推奨される選択肢は次のとおりです。

| ワークロード | 認証情報の取得元 |
|---|---|
| Lambda、ECS タスク、EC2、EKS ポッド | 割り当てられた IAM ロール（タスクロール、インスタンスプロファイル、IRSA、または EKS Pod Identity） |
| ノートパソコンの開発者 | `aws sso login` を使う IAM Identity Center の一時的な認証情報 |
| CI/CD（GitHub、GitLab） | ロールへの OIDC フェデレーション。保存されたキーは使わない |
| オンプレミスのサーバー | IAM Roles Anywhere（証明書ベース）、または次善策として、1 つの用途に限定したローテーション済みのキー |
| クロスアカウントアクセス | 対象アカウントのロールへの `AssumeRole` |

### CLI のプロファイルとロール

`~/.aws/config` は名前付きプロファイルを定義します。プロファイルは、ソースプロファイルを通じてロールを引き受け、認証情報を自動的に更新できます。

```ini
[profile dev]
sso_session = corp
sso_account_id = 111122223333
sso_role_name = Developer
region = eu-west-1

[sso-session corp]
sso_start_url = https://example.awsapps.com/start
sso_region = eu-west-1
sso_registration_scopes = sso:account:access

[profile prod-deployer]
role_arn = arn:aws:iam::999988887777:role/prod-deployer
source_profile = dev
role_session_name = laptop
region = eu-west-1
```

`aws sso login --profile dev` を実行すると、サインインのためにブラウザーが開きます。その後、`aws s3 ls --profile prod-deployer` を実行すると、ロールが透過的に引き受けられます。`aws configure list` は CLI がどこで認証情報を見つけたかを示し、`aws sts get-caller-identity` は CLI がどのプリンシパルとして解決されたかを示します。

### Signature Version 4（SigV4）

AWS は、各 API リクエストを **署名** によって認証します。署名は、シークレットアクセスキー、日付、リージョン、サービスから導出されたキーを使って計算されます。署名は、HTTP メソッド、パス、ヘッダー、クエリ文字列、そして本文のハッシュを対象とします。署名は `Authorization` ヘッダーで送信されます（事前署名付き URL の場合はクエリパラメーターで送信されます）。重要な点は次のとおりです。

- **シークレットキー自体は決して送信されません**。
- 署名は短時間だけ有効です（約 5 分より古いリクエストは拒否されます）。そのため、**時計のずれ** があると署名が失敗します。
- SDK が代わりに署名します。手作業で署名するのは、カスタムの HTTP クライアントを使う場合だけです。たとえば、AWS SDK を使わないコードから **IAM で認可された API Gateway エンドポイント** や OpenSearch ドメインを呼び出す場合です。
- 一時的な認証情報は `X-Amz-Security-Token` ヘッダーを追加します。

### 自分の API への呼び出しの認可（API Gateway）

| 仕組み | 使うとき | 呼び出し側が送るもの |
|---|---|---|
| **IAM 認可** | 呼び出し側が AWS のプリンシパルである（他のサービス、社内ツール） | SigV4 で署名されたリクエスト。呼び出し側の IAM ポリシーに `execute-api:Invoke` が必要 |
| **Cognito ユーザープールオーソライザー / JWT オーソライザー** | ユーザープールまたは OIDC プロバイダーのエンドユーザー | `Authorization: Bearer <token>` |
| **Lambda オーソライザー** | カスタムトークン、データベース内の API キー、サードパーティーの ID、自分で書く必要があるあらゆるロジック | トークン（`TOKEN` タイプ）またはリクエストパラメーター（`REQUEST` タイプ） |
| **リソースポリシー** | 送信元 IP、VPC エンドポイント、またはアカウントで制限する | 該当なし |
| **使用量プランを持つ API キー** | クライアントの計測とスロットリング。認証 **ではありません** | `x-api-key` |

**Lambda オーソライザー** は、バックエンドの前にあなたのコードを実行します。トークン（またはリクエストコンテキスト）を受け取り、検証し、リソースに対する `execute-api:Invoke` を許可または拒否する **IAM ポリシー** を返します。さらに、バックエンドに渡される任意の **コンテキスト** マップも返せます。API Gateway は、トークン（または選択されたリクエストパラメーター）をキーとして、TTL の間ポリシーを **キャッシュ** できます。これにより呼び出し回数を減らせます。ただし、狭すぎるポリシーがキャッシュされると、後で他のパスへの呼び出しを誤って拒否することがあります。そのため、正しいリソースパターンを含めてください。

### マイクロサービスにおけるサービス間の認証

互いを呼び出すサービスは、静的なパスワードを共有すべきではありません。一般的なパターンは次のとおりです。

- **IAM SigV4**: 呼び出し側のロールがリクエストに署名し、呼び出される側の API（API Gateway、`AWS_IAM` 認証を使う Lambda 関数 URL、VPC Lattice）が IAM を確認します。ローテーションするシークレットはありません。
- **短期間有効なトークン**: サービスが ID プロバイダー（たとえば、クライアント認証情報フローとカスタムスコープを使う Cognito）から JWT を取得し、それをベアラートークンとして送信します。
- **mTLS**（相互 TLS）: 双方が証明書を提示します（暗号化のレッスンを参照）。
- **エンドユーザーの ID の伝播**（JWT または署名済みのクレーム）: 呼び出し元サービスの ID に加えて、エンドユーザーの ID も渡します。これにより、下流のサービスがユーザーに対してきめ細かな認可を行えます。

### アプリケーションレベルの認可

認証は、あなたが誰であるかを示します。**認可** は、何をしてよいかを示します。IAM やゲートウェイのチェックに加えて、アプリケーションは **きめ細かなルール** を適用しなければなりません。たとえば、このユーザーは自分の注文だけを編集でき、このマネージャーは一定の上限まで承認できる、といったルールです。一般的な手段は、トークンのクレームからのロールとグループ、データに対するアイテムごとのチェック（トークンの `sub` とレコードの所有者 ID を比較する）、または Cedar ポリシーを使う Amazon Verified Permissions のようなポリシーエンジンです。トークンによって既にユーザーが分かっている場合は、リクエストの本文で送られた識別子を決して信頼しないでください。

### 一時的なオブジェクトアクセスに使う署名付き URL

顧客に AWS 認証情報を渡さずに非公開レポートをダウンロードさせる場合、対象オブジェクトと操作を指定して S3 の署名付き URL を生成します。署名者の権限を使い、期限付きアクセスを許可します。URL を入手した人は有効期間中に利用できるため、HTTPS で送信し、ログに記録せず、有効期間を短くします。署名付き URL はバケットポリシー、明示的な拒否、署名者の権限を回避しません。CloudFront の配信アクセスを制御する場合は、署名付き URL または Cookie を使います。

```bash
aws s3 presign s3://reports-prod/monthly/report.csv --expires-in 900
```

- **Lambda に `~/.aws/credentials` があると想定すること。** そのようなファイルはありません。認証情報はロールそのものです。

## 時刻ずれ、正規ヘッダー、IAM 認可エラーをデバッグする

保存されたキーの問題を、段階的に直していきます。

1. Lambda と ECS のコード: すべてのキーを削除し、ロールに頼ります。コードは `boto3.client("s3")` だけです。
2. ノートパソコン: `aws configure sso` を実行し、次に `aws sso login` を実行します。ディスク上に長期間有効なキーを置きません。
3. CI: OIDC の ID プロバイダーと、パイプラインのトークンを受け入れる信頼ポリシーを持つロールを作成し、そのロールを引き受けます。GitHub Actions の信頼ポリシーは次のようになります。

```json
{
  "Effect": "Allow",
  "Principal": {"Federated": "arn:aws:iam::111122223333:oidc-provider/token.actions.githubusercontent.com"},
  "Action": "sts:AssumeRoleWithWebIdentity",
  "Condition": {
    "StringEquals": {"token.actions.githubusercontent.com:aud": "sts.amazonaws.com"},
    "StringLike": {"token.actions.githubusercontent.com:sub": "repo:acme/shop:ref:refs/heads/main"}
  }
}
```

4. 漏えいしたキー: **無効化してから削除** し、CloudTrail でその使用状況を確認し、そのキーで到達できたものをすべてローテーションします。

パートナーの独自トークンには、Lambda オーソライザー（REQUEST または TOKEN タイプ）を書きます。

```python
def handler(event, context):
    token = event["authorizationToken"]            # TOKEN authorizer
    valid, partner = check_partner_token(token)    # your validation
    effect = "Allow" if valid else "Deny"
    return {
        "principalId": partner or "anonymous",
        "policyDocument": {
            "Version": "2012-10-17",
            "Statement": [{"Action": "execute-api:Invoke", "Effect": effect,
                           "Resource": event["methodArn"].split("/")[0] + "/*"}],
        },
        "context": {"partnerId": partner or ""},   # visible to the backend
    }
```

2 つのマイクロサービスには、それぞれロールを与え、呼び出される側で IAM 認可を使います。署名ヘルパーを使うと、呼び出し側のコードは自動的に署名します。

```python
import boto3, requests
from requests_aws4auth import AWS4Auth

c = boto3.Session().get_credentials().get_frozen_credentials()
auth = AWS4Auth(c.access_key, c.secret_key, "eu-west-1", "execute-api",
                session_token=c.token)
r = requests.get("https://abc123.execute-api.eu-west-1.amazonaws.com/prod/internal", auth=auth)
```

呼び出される側のリソースポリシー、または呼び出し側のロールのポリシーで、その API に対する `execute-api:Invoke` を許可しておく必要があります。

:::predict AWS SDK を使うと手書き由来の SignatureDoesNotMatch を通常防げるのはなぜですか。
SDK が Signature Version 4 に従い正規リクエスト、署名ヘッダー、リージョン、サービス名、タイムスタンプを自動計算するためです。
:::

:::warning 公式 AWS SDK が使える場面で SigV4 を手書きしない
- **リポジトリ、イメージ、CI の変数にキーを入れること。** ロール、SSO、OIDC に移行してください。シークレットのスキャンを使い、露出したキーはすぐにローテーションしてください。
- **API キーをセキュリティとして信頼すること。** API キーはスロットリングのためにクライアントを識別するだけです。
- **狭すぎるポリシーをキャッシュした Lambda オーソライザー。** キャッシュの TTL の間、他のルートへの後続の呼び出しが拒否されます。API 全体を対象とするポリシーを返すか、キャッシュのキーを正しく設定してください。
- **誤った署名のリージョンやサービス名。** 署名は `SignatureDoesNotMatch` や `InvalidSignatureException` で失敗します。時計、リージョン、サービスを確認してください。
- **バックエンドでユーザーについて何も検証しないこと。** 有効なトークンがあっても、そのユーザーがこのレコードに触れてよいという意味にはなりません。
- **すべてのサービスで 1 つの共有ロールを使うこと。** 1 つのサービスが侵害されると、すべてが露出します。各サービスに、最小権限の専用ロールを与えてください。
:::

:::exam-lens IAM、JWT、Lambda オーソライザー、リソースポリシーを選ぶ
- 各ワークロードの認証情報の取得元を選び、認証情報プロバイダーチェーンの名前を答えられるようにしてください。
- ロールと SSO のために CLI のプロファイルを設定し、デバッグには `get-caller-identity` を使えるようにしてください。
- SigV4 を「署名されたリクエスト、シークレットは送信されない、有効期間が短い、一時トークン用のヘッダー」というレベルで説明できるようにしてください。
- 適切な API Gateway の認可を選べるようにしてください。IAM、Cognito または JWT、Lambda オーソライザー、リソースポリシーのいずれかです。API キーは認証ではないことを知っておいてください。
- 共有シークレットなしでサービス間の認証を設計し、データに対するアプリケーションレベルの認可を強制できるようにしてください。

重要なポイント:

- ワークロードはロールを使います。人は SSO を使います。CI は OIDC フェデレーションを使います。長期間有効なキーは避けてください。
- SDK と CLI は認証情報プロバイダーチェーンに従い、すべてのリクエストを SigV4 で署名します。
- API Gateway には、IAM、Cognito、JWT のオーソライザー、Lambda オーソライザー、リソースポリシー、使用量プランがあります。
- Lambda オーソライザーは IAM ポリシーとコンテキストを返し、キャッシュできます。
- アプリケーションのコードは、きめ細かなレコードごとの認可を引き続き強制する必要があります。
:::
