---
id: dva3-l-2.1b
exam: dva-c03
exam_version: DVA-C03, in use beginning 2026-12-01
objective_ids:
- dva3-2.1
lang: zh-hans
title: Amazon Cognito：用户池、身份池与令牌
summary: 使用用户池实现注册和登录、JWT ID/访问/刷新令牌、与外部身份提供商联合，以及将身份交换为 AWS 凭证。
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

:::brief 移动应用需要用户登录与临时 AWS 凭证
一家初创公司构建了一个移动应用和一个 Web 控制台。用户必须使用电子邮件注册，也可选择通过 Google 登录，然后调用 API Gateway 后方的 API。部分用户还会将照片直接上传到 S3 中自己的文件夹。团队不希望自行维护密码数据库、手动发送重置邮件或在应用中硬编码 AWS 密钥。Amazon Cognito 可以满足这三项需求，但它的两个组成部分（**用户池**和**身份池**）经常被混淆。
:::

## 区分 Amazon Cognito 用户池与身份池

### 同一个名称下的两项不同服务

| | **用户池** | **身份池**（联合身份） |
|---|---|---|
| 用途 | **身份验证**：具备注册和登录功能的用户目录 | **向 AWS 授权**：将身份交换为临时 AWS 凭证 |
| 输出 | **JWT 令牌**（ID、访问、刷新） | 来自 STS 的 **AWS 凭证**（访问密钥、秘密密钥、会话令牌） |
| 用于 | 保护您自己的 API 和应用 | 让客户端直接调用 AWS 服务（S3、DynamoDB、IoT） |
| 身份源 | 本地用户、社交提供商（Google、Facebook、Apple、Amazon）、SAML 与 OIDC 身份提供商 | 用户池、社交提供商、SAML、OIDC、开发人员验证的身份，以及可选的**访客（未验证身份）** |

标准组合方式：用户登录到**用户池**，然后将令牌提交给**身份池**，由身份池返回受 IAM 角色限制的 AWS 凭证。

### 用户池

用户池提供托管登录体验（托管登录页）以及用于注册、电子邮件或手机验证、密码策略、多重身份验证（SMS、电子邮件或 TOTP）、账户恢复、用户属性和用户组的 API。**应用程序客户端**是使用该池的应用程序，各自拥有独立的设置、允许的 OAuth 流程、作用域和回调 URL。**Lambda 触发器**可扩展流程：注册前、确认后、令牌生成前（添加或修改声明）以及自定义身份验证。

联合身份验证：您可以连接外部身份提供商（Google、用于企业目录的 SAML、任何 OIDC 提供商）。用户在提供商处登录，Cognito 则签发**自己的**令牌，因此您的应用只需验证一种令牌。

### 令牌

成功登录后，用户池会返回三个 JSON Web 令牌：

- **ID 令牌**：关于**用户**的声明（电子邮件、姓名、`cognito:groups`）。它证明了登录者的身份。可在客户端中使用，或用于构建用户资料。
- **访问令牌**：授权对 API 的调用。它携带作用域、组以及 `client_id`。资源服务器应当验证并接受此令牌。
- **刷新令牌**：一种长期有效的令牌，用于在无需重新登录的情况下获取新的 ID 令牌和访问令牌。它绝不会发送给 API。

JWT 包含三个 base64url 部分：标头、载荷（例如 `iss`、`sub`、`aud`、`exp`、`token_use` 等声明）和签名。要**验证** JWT，请对照用户池发布的公钥（JWKS）检查签名，检查 `exp` 过期时间、与您的池匹配的签发者（`iss`），以及 `token_use` 和受众或客户端 ID 是否符合预期。在配置授权方后，API Gateway 会为您完成这些验证。令牌生命周期可按应用程序客户端配置，刷新令牌的有效期远长于访问令牌和 ID 令牌。

### 使用令牌保护 API

- **REST API**：向方法添加 **Cognito 用户池授权方**。API Gateway 会验证令牌，并在请求上下文（`event.requestContext.authorizer.claims`）中将声明传递给后端。
- **HTTP API**：添加指向签发者 URL 和受众的 **JWT 授权方**。适用于 Cognito 及任何 OIDC 提供商。
- REST API 也可使用 JWT 授权方校验已配置的 OIDC 提供方签发的令牌。设置签发者和允许的受众，然后在方法上要求 OAuth 作用域。过期令牌会收到 401，有效令牌如果缺少必需的作用域则会收到 403。
- **细粒度作用域**：方法可以要求特定的 OAuth 作用域。
- 当您必须实现自定义逻辑时，**Lambda 授权方**是另一种选择（参见下一课）。

### 身份池：为客户端提供 AWS 凭证

身份池将每个身份映射到一个 **IAM 角色**：一个角色用于**已验证**用户，另一个角色用于**访客**。规则可以根据令牌声明或组（`cognito:preferred_role`）选择不同的角色。角色中包含限制客户端可执行操作的策略。策略变量可使策略针对每个用户生效：

```json
{
  "Effect": "Allow",
  "Action": ["s3:GetObject", "s3:PutObject"],
  "Resource": "arn:aws:s3:::user-photos/${cognito-identity.amazonaws.com:sub}/*"
}
```

这样每个用户就只能访问以自己的身份 ID 命名的 S3 前缀。

### Cognito 与 IAM 角色与 IAM Identity Center 的对比

请为您的应用程序客户使用 **Cognito**。请为您自己登录 AWS 控制台和 CLI 的员工使用 **IAM Identity Center**（以及来自企业目录的联合身份验证）。切勿为每位客户创建一个 IAM 用户。

- **不安全地存储刷新令牌。** 它的价值等同于密码。请使用平台的安全存储。

## 在后端 API 校验 JWT 声明与作用域

使用 AWS CLI v2 创建用户池和应用程序客户端：

```bash
aws cognito-idp create-user-pool --pool-name shop-users \
  --auto-verified-attributes email \
  --policies 'PasswordPolicy={MinimumLength=12,RequireNumbers=true,RequireSymbols=true}'

aws cognito-idp create-user-pool-client --user-pool-id eu-west-1_AbC123 \
  --client-name web --no-generate-secret \
  --explicit-auth-flows ALLOW_USER_SRP_AUTH ALLOW_REFRESH_TOKEN_AUTH
```

移动和浏览器应用属于**公共客户端**：它们无法安全保管密钥，因此创建时不要生成客户端密钥，并使用带 PKCE 的授权码流程。服务器端应用可以使用客户端密钥。

使用 SDK 登录用户（安全远程密码流程，用户名和密码绝不会以明文传输）：

```python
import boto3
idp = boto3.client("cognito-idp")

resp = idp.initiate_auth(
    ClientId="3abc...", AuthFlow="USER_PASSWORD_AUTH",
    AuthParameters={"USERNAME": "ana@example.com", "PASSWORD": "••••"},
)
tokens = resp["AuthenticationResult"]     # IdToken, AccessToken, RefreshToken, ExpiresIn
```

（必须在应用程序客户端上启用 `USER_PASSWORD_AUTH` 流程。优先使用 SRP 或托管 UI。）使用访问令牌调用 API：

```bash
curl -H "Authorization: Bearer $ACCESS_TOKEN" https://api.example.com/orders
```

对于带有 Cognito 授权方的 REST API，API Gateway 会在您的函数运行之前以 `401` 拒绝缺失、过期或无效的令牌。在函数内部，从声明中读取用户信息：

```python
def handler(event, context):
    claims = event["requestContext"]["authorizer"]["claims"]
    user_id = claims["sub"]                       # stable unique id of the user
    groups = claims.get("cognito:groups", "")
    ...
```

当访问令牌过期时，客户端使用刷新令牌配合 `AuthFlow="REFRESH_TOKEN_AUTH"` 来获取新令牌。对于直接上传到 S3 的场景，应用将 ID 令牌发送给身份池（`GetId`，然后 `GetCredentialsForIdentity`），从而获得受上述按用户角色作用域限制的短期 AWS 凭证。

:::predict Web 应用需要用户登录后调用 API Gateway 并用临时 IAM 凭证直传 S3，需要哪些 Cognito 组件？
使用 Cognito 用户池完成登录并颁发 JWT，再用身份池将其换取临时 AWS IAM 凭证。
:::

:::warning 避免将认证令牌与临时 AWS IAM 凭证混淆
- **混淆两个池。** 如果您需要用于自身 API 的 JWT，请使用用户池。如果需要在客户端中使用 AWS 凭证，请使用身份池。
- **将 ID 令牌发送给期望访问令牌的资源服务器**（或相反）。请检查 `token_use`。
- **不经验证直接信任令牌。** 务必验证签名、过期时间、签发者和受众，或交由 API Gateway 处理。
- **在移动或浏览器应用中放入客户端密钥。** 任何人都可以提取它。请使用带 PKCE 的公共客户端。
- **已验证角色权限过大。** 使用单个策略向所有用户数据授予 `s3:*`。请使用身份变量来限定范围。
- **默认启用访客访问。** 仅在需要时允许未验证身份，并且几乎不赋予该角色任何权限。
:::

:::exam-lens 根据客户端流程选择用户池、身份池或两者组合
- 在用户池（身份验证、JWT）和身份池（AWS 凭证）之间做出选择，并掌握它们如何组合使用。
- 说出三种令牌的名称及其各自用途，并知道 API 应验证哪种令牌。
- 使用 API Gateway Cognito 授权方（REST）或 JWT 授权方（HTTP）来保护 API。
- 将社交以及 SAML 或 OIDC 提供商联合到用户池中。
- 使用策略变量按用户限定身份池角色的范围。

核心要点：

- 用户池负责验证用户身份并签发 ID、访问和刷新 JWT。
- 身份池将身份交换为受 IAM 角色控制的临时 AWS 凭证。
- API Gateway 可以验证 Cognito 及其他 JWT，使您的代码直接收到经过验证的声明。
- 公共客户端使用 PKCE 且无客户端密钥。刷新令牌保留在客户端。
- 为应用程序客户使用 Cognito，为员工使用 IAM Identity Center。
:::
