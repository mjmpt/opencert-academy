---
id: dva3-l-2.1b
exam: dva-c03
exam_version: DVA-C03, in use beginning 2026-12-01
objective_ids:
- dva3-2.1
lang: ja
title: 'Amazon Cognito: ユーザープール、アイデンティティプール、トークン'
summary: ユーザープールによるサインアップとサインイン、JWT の ID トークン、アクセストークン、リフレッシュトークン、外部 ID プロバイダーとのフェデレーション、そして ID を AWS の認証情報に交換する方法を説明します。
sources:
- url: https://docs.aws.amazon.com/apigateway/latest/developerguide/rest-api-jwt-authorizer.html
  title: "Control access to REST APIs using JWT authorizers"
  checked: 2026-12-23
  expect: ["JWT authorizer", "403 Forbidden"]
- url: https://docs.aws.amazon.com/cognito/latest/developerguide/what-is-amazon-cognito.html
  title: What is Amazon Cognito?
  checked: 2026-12-13
  expect:
  - user pools
  - identity pools
- url: https://docs.aws.amazon.com/cognito/latest/developerguide/amazon-cognito-user-pools-using-tokens-with-identity-providers.html
  title: Understanding user pool JSON web tokens (JWTs)
  checked: 2026-12-13
  expect:
  - id token
  - access token
  - refresh token
- url: https://docs.aws.amazon.com/cognito/latest/developerguide/cognito-identity.html
  title: Amazon Cognito identity pools
  checked: 2026-12-13
  expect:
  - identity pools
- url: https://docs.aws.amazon.com/cognito/latest/developerguide/role-based-access-control.html
  title: Role-based access control (Amazon Cognito)
  checked: 2026-12-13
  expect:
  - role
- url: https://docs.aws.amazon.com/apigateway/latest/developerguide/http-api-jwt-authorizer.html
  title: Controlling access to HTTP APIs with JWT authorizers
  checked: 2026-12-13
  expect:
  - jwt
---

:::brief モバイルアプリがサインインと一時的な AWS 認証情報を必要としている
スタートアップがモバイルアプリと Web ダッシュボードを開発しています。ユーザーはメールアドレスでサインアップし、必要に応じて Google でサインインします。そのあと、API Gateway の背後にある API を呼び出します。一部のユーザーは、自分専用のフォルダーに写真を直接 S3 へアップロードします。チームは、パスワードのデータベースを運用したくなく、パスワードのリセットメールを手作業で送りたくなく、AWS のキーをアプリに含めたくもありません。Amazon Cognito はこの 3 つすべてを解決しますが、その 2 つの要素である **ユーザープール** と **アイデンティティプール** は混同されがちです。
:::

## Amazon Cognito のユーザープールと ID プールを区別する

### 1 つの名前の下にある 2 つの異なるサービス

| | **ユーザープール** | **アイデンティティプール**（フェデレーテッドアイデンティティ） |
|---|---|---|
| 目的 | **認証**: サインアップとサインインを備えたユーザーディレクトリ | **AWS への認可**: ID を一時的な AWS 認証情報に交換する |
| 出力 | **JWT トークン**（ID、アクセス、リフレッシュ） | STS の **AWS 認証情報**（アクセスキー、シークレット、セッショントークン） |
| 用途 | 自分の API とアプリの保護 | クライアントが AWS サービス（S3、DynamoDB、IoT）を直接呼び出せるようにする |
| ID のソース | ローカルユーザー、ソーシャルプロバイダー（Google、Facebook、Apple、Amazon）、SAML と OIDC の ID プロバイダー | ユーザープール、ソーシャル、SAML、OIDC、デベロッパー認証 ID、必要に応じて **ゲスト（未認証）** |

標準的な組み合わせは次のとおりです。ユーザーがまず **ユーザープール** にサインインし、そのトークンを **アイデンティティプール** に提示します。アイデンティティプールは、IAM ロールによって制限された AWS 認証情報を返します。

### ユーザープール

ユーザープールは、ホステッドのサインイン画面（マネージドログイン）と、サインアップ、メールアドレスや電話番号の確認、パスワードポリシー、多要素認証（SMS、メール、TOTP）、アカウントの回復、ユーザー属性、グループ用の API を提供します。**アプリクライアント** は、そのプールを使うアプリケーションです。それぞれが独自の設定、許可された OAuth フロー、スコープ、コールバック URL を持ちます。**Lambda トリガー** は、フローを拡張します。サインアップ前、確認後、トークン生成前（クレームの追加や変更）、カスタム認証などです。

フェデレーション: 外部の ID プロバイダー（Google、企業ディレクトリ用の SAML、任意の OIDC プロバイダー）を接続できます。ユーザーはそのプロバイダーでサインインし、Cognito は **独自の** トークンを発行します。そのため、アプリが検証すべきトークンは 1 種類だけです。

### トークン

サインインに成功すると、ユーザープールは 3 つの JSON Web Token（JWT）を返します。

- **ID トークン**: **ユーザー** に関するクレーム（メールアドレス、名前、`cognito:groups`）。誰がサインインしたかを証明します。クライアント側で使ったり、プロフィールを作ったりするために使います。
- **アクセストークン**: API の呼び出しを認可します。スコープ、グループ、`client_id` を含みます。リソースサーバーが受け入れるべきなのはこのトークンです。
- **リフレッシュトークン**: 再サインインなしで新しい ID トークンとアクセストークンを取得するために使う、長期間有効なトークンです。API に送信されることはありません。

JWT は 3 つの base64url の部分で構成されます。ヘッダー、ペイロード（`iss`、`sub`、`aud`、`exp`、`token_use` などのクレーム）、そして署名です。トークンを **検証** するには、ユーザープールが公開している公開鍵（JWKS）で署名を確認し、`exp` の時刻を確認し、プールと一致する発行者（`iss`）を確認し、`token_use` と対象者またはクライアント ID が想定どおりかを確認します。オーソライザーを設定すると、API Gateway がこれを代わりに行います。トークンの有効期間はアプリクライアントごとに設定でき、リフレッシュトークンはアクセストークンや ID トークンよりずっと長く有効です。

### トークンで API を保護する

- **REST API**: メソッドに **Cognito ユーザープールオーソライザー** を追加します。API Gateway がトークンを検証し、リクエストコンテキストでクレームをバックエンドに渡します（`event.requestContext.authorizer.claims`）。
- **HTTP API**: 発行者 URL と対象者を指す **JWT オーソライザー** を追加します。Cognito と、任意の OIDC プロバイダーで動作します。
- REST API でも JWT オーソライザーで、設定した OIDC プロバイダーのトークンを検証できます。発行者と許可する対象者を設定し、メソッドに OAuth スコープを必須とします。有効期限切れのトークンには 401、有効なトークンに必須スコープがなければ 403 が返ります。
- **きめ細かなスコープ**: メソッドが特定の OAuth スコープを要求できます。
- **Lambda オーソライザー** は、独自のロジックを実装しなければならないときの代替手段です（次のレッスンで扱います）。

### アイデンティティプール: クライアントのための AWS 認証情報

アイデンティティプールは、各 ID を **IAM ロール** に対応付けます。**認証済み** ユーザー用のロールと、**ゲスト** 用のロールがあります。ルールによって、トークンのクレームやグループ（`cognito:preferred_role`）に応じて異なるロールを選べます。ロールが持つポリシーが、クライアントに許される操作を制限します。ポリシー変数を使うと、ポリシーをユーザーごとに変えられます。

```json
{
  "Effect": "Allow",
  "Action": ["s3:GetObject", "s3:PutObject"],
  "Resource": "arn:aws:s3:::user-photos/${cognito-identity.amazonaws.com:sub}/*"
}
```

これにより、各ユーザーは自分のアイデンティティ ID の名前が付いた S3 プレフィックスにしかアクセスできなくなります。

### Cognito、IAM ロール、IAM Identity Center の比較

アプリケーションの顧客には **Cognito** を使います。自社の従業員が AWS コンソールや CLI にサインインする場合は、**IAM Identity Center**（および企業ディレクトリからのフェデレーション）を使います。顧客ごとに IAM ユーザーを作成してはいけません。

- **リフレッシュトークンを安全でない方法で保存すること。** パスワードと同じくらい価値があります。プラットフォームの安全なストレージを使ってください。

## バックエンド API で JWT クレームとスコープを検証する

AWS CLI v2 を使って、プールとアプリクライアントを作成します。

```bash
aws cognito-idp create-user-pool --pool-name shop-users \
  --auto-verified-attributes email \
  --policies 'PasswordPolicy={MinimumLength=12,RequireNumbers=true,RequireSymbols=true}'

aws cognito-idp create-user-pool-client --user-pool-id eu-west-1_AbC123 \
  --client-name web --no-generate-secret \
  --explicit-auth-flows ALLOW_USER_SRP_AUTH ALLOW_REFRESH_TOKEN_AUTH
```

モバイルアプリとブラウザアプリは **パブリッククライアント** です。シークレットを安全に保持できないため、クライアントシークレットなしで作成し、PKCE を使った認可コードフローを使います。サーバー側のアプリはクライアントシークレットを使ってもかまいません。

SDK でユーザーをサインインさせます（Secure Remote Password フロー。ユーザー名とパスワードが平文で送信されることはありません）。

```python
import boto3
idp = boto3.client("cognito-idp")

resp = idp.initiate_auth(
    ClientId="3abc...", AuthFlow="USER_PASSWORD_AUTH",
    AuthParameters={"USERNAME": "ana@example.com", "PASSWORD": "••••"},
)
tokens = resp["AuthenticationResult"]     # IdToken, AccessToken, RefreshToken, ExpiresIn
```

（フロー `USER_PASSWORD_AUTH` は、アプリクライアントで有効にしておく必要があります。SRP またはホステッド UI を優先してください。）アクセストークンを使って API を呼び出します。

```bash
curl -H "Authorization: Bearer $ACCESS_TOKEN" https://api.example.com/orders
```

Cognito オーソライザーを使う REST API では、API Gateway が、関数が実行される前に、欠落した、期限切れの、または無効なトークンを `401` で拒否します。関数の内部では、クレームからユーザーを読み取ります。

```python
def handler(event, context):
    claims = event["requestContext"]["authorizer"]["claims"]
    user_id = claims["sub"]                       # stable unique id of the user
    groups = claims.get("cognito:groups", "")
    ...
```

アクセストークンの期限が切れたら、クライアントは `AuthFlow="REFRESH_TOKEN_AUTH"` を指定してリフレッシュトークンを使い、新しいトークンを取得します。S3 への直接アップロードでは、アプリが ID トークンをアイデンティティプールに送り（`GetId` のあとに `GetCredentialsForIdentity`）、上で説明したユーザーごとのロールによってスコープされた、短期間有効な AWS 認証情報を取得します。

:::predict ユーザー認証して API Gateway を呼び、さらに一時 IAM 認証情報で S3 へ直接アップロードするには Cognito の何が必要ですか。
認証と JWT 発行にユーザープール、JWT を一時 AWS IAM 認証情報へ交換するために ID プールを使います。
:::

:::warning 認証トークンと一時 AWS IAM 認証情報を混同しない
- **2 つのプールを混同すること。** API 用の JWT が必要なら、ユーザープールが必要です。クライアントで AWS 認証情報が必要なら、アイデンティティプールが必要です。
- **アクセストークンを期待するリソースサーバーに ID トークンを送ること**（またはその逆）。`token_use` を確認してください。
- **トークンを検証せずに信頼すること。** 必ず署名、有効期限、発行者、対象者を検証するか、API Gateway に検証させてください。
- **モバイルアプリやブラウザアプリにクライアントシークレットを入れること。** 誰でも取り出せます。PKCE を使うパブリッククライアントにしてください。
- **広すぎる認証済みロール。** すべてのユーザーのデータに対して `s3:*` を許可する 1 つのポリシー。アイデンティティ変数を使って範囲を絞ってください。
- **ゲストアクセスを既定で有効にすること。** 必要な場合にだけ未認証の ID を許可し、そのロールには、ほとんど何も許可しないでください。
:::

:::exam-lens フローごとにユーザープール、ID プール、または両方を選ぶ
- ユーザープール（認証、JWT）とアイデンティティプール（AWS 認証情報）を区別し、両者がどう組み合わさるかを説明できるようにしてください。
- 3 つのトークンの名前と、それぞれの用途を答えられるようにしてください。API がどのトークンを検証するかも知っておいてください。
- API Gateway の Cognito オーソライザー（REST）または JWT オーソライザー（HTTP）を使って API を保護してください。
- ソーシャルプロバイダー、SAML、OIDC のプロバイダーをユーザープールにフェデレーションしてください。
- ポリシー変数を使って、アイデンティティプールのロールをユーザーごとに範囲を絞ってください。

重要なポイント:

- ユーザープールはユーザーを認証し、ID、アクセス、リフレッシュの JWT を発行します。
- アイデンティティプールは、ID を IAM ロールで管理される一時的な AWS 認証情報に交換します。
- API Gateway は Cognito やその他の JWT を検証できるため、コードは検証済みのクレームを受け取れます。
- パブリッククライアントは PKCE を使い、シークレットを持ちません。リフレッシュトークンはクライアント側に残します。
- アプリケーションの顧客には Cognito を、自社の従業員には IAM Identity Center を使ってください。
:::
