---
id: dva3-l-2.1b
exam: dva-c03
exam_version: DVA-C03, in use beginning 2026-12-01
objective_ids:
- dva3-2.1
lang: ko
title: 'Amazon Cognito: user pool, identity pool, 토큰'
summary: user pool로 가입과 로그인을 처리하고, ID, 액세스, 새로 고침 JWT 토큰을 다루며, 외부 ID 공급자와 연합하고, ID를 AWS 자격 증명으로 교환하는 방법을 설명합니다.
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

:::brief 모바일 앱이 사용자 로그인과 임시 AWS 자격 증명을 필요로 합니다
한 스타트업이 모바일 앱과 웹 대시보드를 만듭니다. 사용자는 이메일로 가입하고, 원하면 Google로 로그인한 뒤, API Gateway 뒤에 있는 API를 호출해야 합니다. 일부 사용자는 자기 폴더에 사진을 S3로 바로 업로드합니다. 팀은 비밀번호 데이터베이스를 직접 운영하고 싶지 않고, 재설정 이메일을 손으로 보내고 싶지 않으며, 앱에 AWS 키를 넣고 싶지 않습니다. Amazon Cognito는 이 세 가지를 모두 처리합니다. 다만 그 두 축인 **user pool**과 **identity pool**은 자주 혼동됩니다.
:::

## Amazon Cognito 사용자 풀과 자격 증명 풀 구분하기

### 한 이름 아래의 서로 다른 두 서비스

| | **User pool** | **Identity pool** (federated identities) |
|---|---|---|
| 목적 | **인증**: 가입과 로그인을 제공하는 사용자 디렉터리 | **AWS 접근 권한 부여**: ID를 AWS 임시 자격 증명으로 교환 |
| 출력 | **JWT 토큰** (ID, 액세스, 새로 고침) | STS에서 발급하는 **AWS 자격 증명** (액세스 키, 시크릿, 세션 토큰) |
| 사용 목적 | 자체 앱과 API 보호 | 클라이언트가 AWS 서비스(S3, DynamoDB, IoT)를 직접 호출하도록 허용 |
| ID 소스 | 로컬 사용자, 소셜 공급자(Google, Facebook, Apple, Amazon), SAML 및 OIDC ID 공급자 | User pool, 소셜, SAML, OIDC, 개발자 인증 ID, 선택 사항으로 **게스트(미인증)** |

표준 조합은 사용자가 **user pool**에 로그인한 뒤 그 토큰을 **identity pool**에 제시하는 방식입니다. identity pool은 IAM 역할로 제한된 AWS 자격 증명을 돌려줍니다.

### User pool 이해하기

user pool은 관리형 로그인 화면(managed login)과 함께, 가입, 이메일 또는 전화번호 확인, 비밀번호 정책, 다단계 인증(SMS, 이메일 또는 TOTP), 계정 복구, 사용자 속성, 그룹을 위한 API를 제공합니다. **App client**는 풀을 사용하는 애플리케이션입니다. 각 앱 클라이언트는 고유한 설정, 허용된 OAuth 플로, 범위(scope), 콜백 URL을 가집니다. **Lambda trigger**는 인증 흐름을 확장합니다. 가입 전, 확인 후, 토큰 생성 전(클레임 추가 또는 변경), 사용자 지정 인증 단계가 여기에 해당합니다.

연합: 외부 ID 공급자(Google, 기업 디렉터리용 SAML, 임의의 OIDC 공급자)를 연결할 수 있습니다. 사용자는 공급자에서 로그인하고, Cognito는 **자체** 토큰을 발급합니다. 따라서 앱은 한 종류의 토큰만 검증하면 됩니다.

### 토큰

로그인에 성공하면 user pool은 세 개의 JSON Web Token(JWT)을 반환합니다.

- **ID token**: **사용자**에 대한 클레임(이메일, 이름, `cognito:groups`)을 담습니다. 누가 로그인했는지 증명합니다. 클라이언트에서 쓰거나 프로필을 만드는 데 사용합니다.
- **Access token**: API 호출을 허가합니다. 범위, 그룹, `client_id`를 담습니다. 리소스 서버가 받아들여야 하는 토큰이 바로 이것입니다.
- **Refresh token**: 새로 로그인하지 않고도 새 ID 토큰과 액세스 토큰을 받을 때 쓰는 수명이 긴 토큰입니다. API로는 절대 전송되지 않습니다.

JWT는 base64url로 인코딩된 세 부분, 즉 헤더, 페이로드(`iss`, `sub`, `aud`, `exp`, `token_use` 같은 클레임), 서명으로 이루어집니다. 토큰을 **검증**하려면 user pool이 공개한 공개 키(JWKS)로 서명을 확인하고, `exp` 시간을 확인하고, 발급자(`iss`)가 내 풀과 일치하는지 확인하고, `token_use`와 audience 또는 클라이언트 ID가 기대한 값인지 확인해야 합니다. API Gateway는 authorizer를 설정하면 이 작업을 대신 수행합니다. 토큰 수명은 앱 클라이언트마다 설정할 수 있으며, 새로 고침 토큰은 ID 토큰과 액세스 토큰보다 훨씬 오래 유효합니다.

### 토큰으로 API 보호하기

- **REST API**: 메서드에 **Cognito user pool authorizer**를 추가합니다. API Gateway가 토큰을 검증하고, 클레임을 요청 컨텍스트(`event.requestContext.authorizer.claims`)에 담아 백엔드로 전달합니다.
- **HTTP API**: 발급자 URL과 audience를 가리키는 **JWT authorizer**를 추가합니다. Cognito와 임의의 OIDC 공급자에서 모두 동작합니다.
- REST API에서도 JWT authorizer로 설정한 OIDC 공급자의 토큰을 검증할 수 있습니다. 발급자와 허용 audience를 설정한 다음 메서드에 OAuth 스코프를 요구하십시오. 만료된 토큰은 401을 반환합니다. 유효한 토큰에 필수 스코프가 없으면 403을 반환합니다.
- **세분화된 범위**: 메서드가 특정 OAuth 범위를 요구하도록 설정할 수 있습니다.
- **Lambda authorizer**는 사용자 지정 로직을 구현해야 할 때의 대안입니다. 자세한 내용은 다음 레슨을 참고하십시오.

### Identity pool: 클라이언트를 위한 AWS 자격 증명

identity pool은 각 ID를 **IAM 역할**에 연결합니다. **인증된** 사용자를 위한 역할 하나와 **게스트**를 위한 역할 하나가 있습니다. 규칙에 따라 토큰 클레임이나 그룹(`cognito:preferred_role`)으로 서로 다른 역할을 고를 수 있습니다. 역할에 담긴 정책이 클라이언트가 할 수 있는 일을 제한합니다. 정책 변수를 사용하면 사용자마다 다른 정책을 만들 수 있습니다.

```json
{
  "Effect": "Allow",
  "Action": ["s3:GetObject", "s3:PutObject"],
  "Resource": "arn:aws:s3:::user-photos/${cognito-identity.amazonaws.com:sub}/*"
}
```

이렇게 하면 각 사용자는 자신의 identity id 이름이 붙은 S3 프리픽스에만 접근할 수 있습니다.

### Cognito, IAM 역할, IAM Identity Center 비교

애플리케이션의 고객에게는 **Cognito**를 사용하십시오. 자사 직원이 AWS 콘솔과 CLI에 로그인하는 경우에는 **IAM Identity Center**(및 기업 디렉터리에서의 연합)를 사용하십시오. 고객마다 IAM 사용자를 만들지 마십시오.

- **새로 고침 토큰을 안전하지 않게 저장하는 경우.** 새로 고침 토큰은 비밀번호만큼 가치가 있습니다. 플랫폼의 보안 저장소를 사용하십시오.

## 백엔드 API에서 JWT 클레임과 스코프 검증하기

AWS CLI v2로 풀과 앱 클라이언트를 만듭니다.

```bash
aws cognito-idp create-user-pool --pool-name shop-users \
  --auto-verified-attributes email \
  --policies 'PasswordPolicy={MinimumLength=12,RequireNumbers=true,RequireSymbols=true}'

aws cognito-idp create-user-pool-client --user-pool-id eu-west-1_AbC123 \
  --client-name web --no-generate-secret \
  --explicit-auth-flows ALLOW_USER_SRP_AUTH ALLOW_REFRESH_TOKEN_AUTH
```

모바일 앱과 브라우저 앱은 **public client**입니다. 비밀을 안전하게 보관할 수 없으므로 클라이언트 시크릿 없이 만들고, PKCE를 사용하는 authorization code 플로를 쓰십시오. 서버 측 앱은 클라이언트 시크릿을 사용할 수 있습니다.

SDK로 사용자를 로그인시킵니다. 보안 원격 암호(SRP) 플로를 쓰면 사용자 이름과 비밀번호가 평문으로 전달되지 않습니다.

```python
import boto3
idp = boto3.client("cognito-idp")

resp = idp.initiate_auth(
    ClientId="3abc...", AuthFlow="USER_PASSWORD_AUTH",
    AuthParameters={"USERNAME": "ana@example.com", "PASSWORD": "••••"},
)
tokens = resp["AuthenticationResult"]     # IdToken, AccessToken, RefreshToken, ExpiresIn
```

(`USER_PASSWORD_AUTH` 플로는 앱 클라이언트에서 활성화되어 있어야 합니다. SRP나 호스팅 UI를 우선 사용하십시오.) 액세스 토큰으로 API를 호출합니다.

```bash
curl -H "Authorization: Bearer $ACCESS_TOKEN" https://api.example.com/orders
```

Cognito authorizer가 있는 REST API라면, API Gateway는 함수가 실행되기 전에 토큰이 없거나 만료되었거나 잘못된 요청을 `401`로 거부합니다. 함수 안에서는 클레임에서 사용자 정보를 읽습니다.

```python
def handler(event, context):
    claims = event["requestContext"]["authorizer"]["claims"]
    user_id = claims["sub"]                       # stable unique id of the user
    groups = claims.get("cognito:groups", "")
    ...
```

액세스 토큰이 만료되면 클라이언트는 `AuthFlow="REFRESH_TOKEN_AUTH"`로 새로 고침 토큰을 사용해 새 토큰을 받습니다. S3로 직접 업로드할 때 앱은 ID 토큰을 identity pool(`GetId`, 그다음 `GetCredentialsForIdentity`)에 보내고, 위에서 설명한 사용자별 역할로 범위가 정해진 단기 AWS 자격 증명을 받습니다.

:::predict 로그인 후 API Gateway를 호출하고 임시 IAM 자격 증명으로 S3에 직접 업로드하려면 어떤 Cognito 구성 요소가 필요합니까?
로그인 및 JWT 발급에는 사용자 풀, 해당 토큰을 임시 AWS IAM 자격 증명으로 교환하는 데는 자격 증명 풀을 사용합니다.
:::

:::warning 인증 토큰과 임시 AWS IAM 자격 증명을 혼동하지 않기
- **두 풀을 혼동하는 경우.** API용 JWT가 필요하면 user pool이 필요합니다. 클라이언트에서 AWS 자격 증명이 필요하면 identity pool이 필요합니다.
- **액세스 토큰을 기대하는 리소스 서버에 ID 토큰을 보내는 경우**(또는 반대). `token_use`를 확인하십시오.
- **검증하지 않은 토큰을 신뢰하는 경우.** 서명, 만료 시간, 발급자, audience를 항상 검증하거나, API Gateway가 검증하도록 하십시오.
- **모바일 앱이나 브라우저 앱에 클라이언트 시크릿을 넣는 경우.** 누구나 추출할 수 있습니다. PKCE를 사용하는 public client를 쓰십시오.
- **인증된 역할이 지나치게 넓은 경우.** 모든 사용자 데이터에 `s3:*`를 허용하는 단일 정책입니다. ID 변수를 사용해 범위를 제한하십시오.
- **게스트 접근을 기본으로 켜는 경우.** 미인증 ID는 꼭 필요할 때만 허용하고, 그 역할에는 거의 아무 권한도 주지 마십시오.
:::

:::exam-lens 클라이언트 흐름에 맞춰 사용자 풀, 자격 증명 풀, 또는 둘 다 선택하기
- user pool(인증, JWT)과 identity pool(AWS 자격 증명) 중 무엇을 쓸지 결정하고, 둘이 어떻게 결합되는지 설명할 수 있어야 합니다.
- 세 가지 토큰의 이름과 용도를 말할 수 있어야 합니다. 어떤 토큰을 API가 검증하는지도 알아야 합니다.
- API를 보호하려면 API Gateway Cognito authorizer(REST) 또는 JWT authorizer(HTTP)를 사용하십시오.
- 소셜 공급자와 SAML 또는 OIDC 공급자를 user pool에 연합시키십시오.
- 정책 변수로 identity pool 역할의 범위를 사용자별로 정하십시오.

핵심 요약:

- user pool은 사용자를 인증하고 ID, 액세스, 새로 고침 JWT를 발급합니다.
- identity pool은 ID를 IAM 역할이 관리하는 임시 AWS 자격 증명으로 교환합니다.
- API Gateway는 Cognito와 기타 JWT를 검증할 수 있으므로, 코드는 검증된 클레임을 받습니다.
- Public client는 PKCE를 사용하며 시크릿이 없습니다. 새로 고침 토큰은 클라이언트에 머무릅니다.
- 애플리케이션 고객에게는 Cognito를, 직원에게는 IAM Identity Center를 사용하십시오.
:::
