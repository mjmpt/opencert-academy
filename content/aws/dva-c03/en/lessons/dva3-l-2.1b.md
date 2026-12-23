---
id: dva3-l-2.1b
exam: dva-c03
exam_version: "DVA-C03, in use beginning 2026-12-01"
objective_ids: [dva3-2.1]
lang: en
title: "Amazon Cognito: user pools, identity pools and tokens"
summary: Sign-up and sign-in with user pools, JWT ID, access and refresh tokens, federation with external identity providers, and exchanging identities for AWS credentials.
origin: ai-draft
sources:
  - url: https://docs.aws.amazon.com/apigateway/latest/developerguide/rest-api-jwt-authorizer.html
    title: "Control access to REST APIs using JWT authorizers"
    checked: 2026-12-23
    expect: ["JWT authorizer", "403 Forbidden"]
  - url: https://docs.aws.amazon.com/cognito/latest/developerguide/what-is-amazon-cognito.html
    title: "What is Amazon Cognito?"
    checked: 2026-12-13
    expect: ["user pools", "identity pools"]
  - url: https://docs.aws.amazon.com/cognito/latest/developerguide/amazon-cognito-user-pools-using-tokens-with-identity-providers.html
    title: "Understanding user pool JSON web tokens (JWTs)"
    checked: 2026-12-13
    expect: ["id token", "access token", "refresh token"]
  - url: https://docs.aws.amazon.com/cognito/latest/developerguide/cognito-identity.html
    title: "Amazon Cognito identity pools"
    checked: 2026-12-13
    expect: ["identity pools"]
  - url: https://docs.aws.amazon.com/cognito/latest/developerguide/role-based-access-control.html
    title: "Role-based access control (Amazon Cognito)"
    checked: 2026-12-13
    expect: ["role"]
  - url: https://docs.aws.amazon.com/apigateway/latest/developerguide/http-api-jwt-authorizer.html
    title: "Controlling access to HTTP APIs with JWT authorizers"
    checked: 2026-12-13
    expect: ["jwt"]
review:
  expert: { by: "", date: "" }
  second: { by: "", date: "" }
status: draft
---

:::brief Mobile app needs user sign-in and temporary AWS credentials
A startup builds a mobile app and a web dashboard. Users must sign up with email, optionally sign in with Google, and then call an API behind API Gateway. Some users also upload photos straight to their own folder in S3. The team does not want to run a password database, send reset emails by hand or ship AWS keys in the app. Amazon Cognito covers all three, but its two halves, **user pools** and **identity pools**, are often confused.
:::

## Separate Amazon Cognito user pools from identity pools

### Two different services under one name

| | **User pool** | **Identity pool** (federated identities) |
|---|---|---|
| Purpose | **Authentication**: a user directory with sign-up and sign-in | **Authorization to AWS**: exchanges an identity for temporary AWS credentials |
| Output | **JWT tokens** (ID, access, refresh) | **AWS credentials** (access key, secret, session token) from STS |
| Used to | Protect your own APIs and apps | Let a client call AWS services directly (S3, DynamoDB, IoT) |
| Identity sources | Local users, social providers (Google, Facebook, Apple, Amazon), SAML and OIDC identity providers | User pools, social, SAML, OIDC, developer authenticated identities, and optionally **guest (unauthenticated)** |

The standard combination: users sign in to a **user pool**, then present the token to an **identity pool**, which returns AWS credentials limited by an IAM role.

### User pools

A user pool offers a hosted sign-in experience (managed login) and APIs for sign-up, email or phone verification, password policy, multi-factor authentication (SMS, email or TOTP), account recovery, user attributes and groups. **App clients** are the applications that use the pool, each with its own settings, allowed OAuth flows, scopes and callback URLs. **Lambda triggers** extend the flow: pre sign-up, post confirmation, pre token generation (add or change claims), custom authentication.

Federation: you can connect an external identity provider (Google, SAML for a corporate directory, any OIDC provider). The user signs in at the provider and Cognito issues **its own** tokens, so your app only validates one kind of token.

### Tokens

After a successful sign-in the user pool returns three JSON Web Tokens:

- **ID token**: claims about the **user** (email, name, `cognito:groups`). It proves who signed in. Use it in the client or to build a profile.
- **Access token**: authorizes calls to APIs. It carries scopes and groups, and a `client_id`. This is what a resource server should accept.
- **Refresh token**: a long-lived token used to get new ID and access tokens without a new sign-in. It is never sent to APIs.

A JWT has three base64url parts: header, payload (claims such as `iss`, `sub`, `aud`, `exp`, `token_use`) and signature. To **validate** one, check the signature against the user pool's published public keys (JWKS), the `exp` time, the issuer (`iss`) that matches your pool, and that `token_use` and the audience or client id are what you expect. API Gateway does this for you when you configure an authorizer. Token lifetimes are configurable per app client, and refresh tokens last much longer than access and ID tokens.

### Securing an API with tokens

- **REST API**: add a **Cognito user pool authorizer** to the method. API Gateway validates the token and passes the claims to the backend in the request context (`event.requestContext.authorizer.claims`).
- **HTTP API**: add a **JWT authorizer** that points at the issuer URL and the audience. Works with Cognito and any OIDC provider.
- On a REST API, a JWT authorizer can also validate tokens from a configured OIDC provider. Set the issuer and allowed audiences, then require an OAuth scope on the method. An expired token returns 401. A valid token lacking the required scope returns 403.
- **Fine-grained scopes**: the method can require specific OAuth scopes.
- A **Lambda authorizer** is the alternative when you must implement custom logic (see the next lesson).

### Identity pools: AWS credentials for clients

An identity pool maps each identity to an **IAM role**: one role for **authenticated** users, one for **guests**. Rules can pick different roles by token claim or group (`cognito:preferred_role`). The roles hold the policy that limits what the client can do. Policy variables make the policy per user:

```json
{
  "Effect": "Allow",
  "Action": ["s3:GetObject", "s3:PutObject"],
  "Resource": "arn:aws:s3:::user-photos/${cognito-identity.amazonaws.com:sub}/*"
}
```

Each user can then reach only the S3 prefix named after their identity id.

### Cognito versus IAM roles versus IAM Identity Center

Use **Cognito** for customers of your application. Use **IAM Identity Center** (and federation from your corporate directory) for your own workforce signing in to the AWS console and CLI. Do not create an IAM user per customer.

- **Storing the refresh token insecurely.** It is as valuable as a password. Use platform secure storage.

## Validate JWT claims and scopes on the backend API

Create a pool and an app client with the AWS CLI v2:

```bash
aws cognito-idp create-user-pool --pool-name shop-users \
  --auto-verified-attributes email \
  --policies 'PasswordPolicy={MinimumLength=12,RequireNumbers=true,RequireSymbols=true}'

aws cognito-idp create-user-pool-client --user-pool-id eu-west-1_AbC123 \
  --client-name web --no-generate-secret \
  --explicit-auth-flows ALLOW_USER_SRP_AUTH ALLOW_REFRESH_TOKEN_AUTH
```

Mobile and browser apps are **public clients**: they cannot keep a secret, so create them without a client secret and use the authorization code flow with PKCE. Server-side apps may use a client secret.

Sign a user in with the SDK (secure remote password flow, username and password never travel in clear):

```python
import boto3
idp = boto3.client("cognito-idp")

resp = idp.initiate_auth(
    ClientId="3abc...", AuthFlow="USER_PASSWORD_AUTH",
    AuthParameters={"USERNAME": "ana@example.com", "PASSWORD": "••••"},
)
tokens = resp["AuthenticationResult"]     # IdToken, AccessToken, RefreshToken, ExpiresIn
```

(The flow `USER_PASSWORD_AUTH` must be enabled on the app client. Prefer SRP or the hosted UI.) Call the API with the access token:

```bash
curl -H "Authorization: Bearer $ACCESS_TOKEN" https://api.example.com/orders
```

For a REST API with a Cognito authorizer, API Gateway rejects a missing, expired or invalid token with `401` before your function runs. Inside the function, read the user from the claims:

```python
def handler(event, context):
    claims = event["requestContext"]["authorizer"]["claims"]
    user_id = claims["sub"]                       # stable unique id of the user
    groups = claims.get("cognito:groups", "")
    ...
```

When the access token expires, the client uses the refresh token with `AuthFlow="REFRESH_TOKEN_AUTH"` to get a new one. For direct S3 uploads, the app sends the ID token to the identity pool (`GetId`, then `GetCredentialsForIdentity`) and gets short-lived AWS credentials scoped by the per-user role above.

:::predict A web app needs users to sign in and call API Gateway, plus upload directly to S3 with temporary IAM credentials. Which Cognito components are needed?
Use a Cognito user pool for sign-in and JWTs, and a Cognito identity pool to exchange those tokens for temporary AWS IAM credentials.
:::

:::warning Avoid confusing authentication tokens with temporary AWS IAM credentials
- **Mixing up the two pools.** If you need a JWT for your API, you need a user pool. If you need AWS credentials in a client, you need an identity pool.
- **Sending the ID token to a resource server** that expects an access token (or the reverse). Check `token_use`.
- **Trusting a token without validating it.** Always verify signature, expiry, issuer and audience, or let API Gateway do it.
- **Putting a client secret in a mobile or browser app.** Anyone can extract it. Use a public client with PKCE.
- **Overly broad authenticated role.** A single policy with `s3:*` on every user's data. Use identity variables to scope.
- **Enabling guest access by default.** Allow unauthenticated identities only when needed and give that role almost nothing.
:::

:::exam-lens Pick user pools, identity pools, or both for client auth flows
- Decide between a user pool (authenticate, JWTs) and an identity pool (AWS credentials), and how they combine.
- Name the three tokens and what each is for. Know which token an API validates.
- Use API Gateway Cognito authorizers (REST) or JWT authorizers (HTTP) to protect APIs.
- Federate social and SAML or OIDC providers into a user pool.
- Scope identity pool roles per user with policy variables.

Key takeaways:

- User pools authenticate users and issue ID, access and refresh JWTs.
- Identity pools trade an identity for temporary AWS credentials governed by IAM roles.
- API Gateway can validate Cognito and other JWTs, so your code receives verified claims.
- Public clients use PKCE and no secret. Refresh tokens stay on the client.
- Use Cognito for application customers and IAM Identity Center for your workforce.
:::
