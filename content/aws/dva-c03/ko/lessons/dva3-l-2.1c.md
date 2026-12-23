---
id: dva3-l-2.1c
exam: dva-c03
exam_version: DVA-C03, in use beginning 2026-12-01
objective_ids:
- dva3-2.1
lang: ko
title: 프로그래밍 방식 접근, Signature Version 4, API 인가 패턴
summary: CLI와 SDK가 인증하는 방법(프로필, SSO, 역할 자격 증명, Signature Version 4)과 API Gateway authorizer 및 서비스 간 호출을 보호하는 방법을 설명합니다.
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

:::brief 내부 서비스 호출이 SignatureDoesNotMatch 오류로 실패합니다
개발자 노트북, CI 러너, Lambda 함수, 온프레미스 배치 서버가 모두 AWS API를 호출하며, 각각 다른 자격 증명을 사용합니다. 보안팀은 지난 분기에 공개 리포지토리에 올라간 액세스 키를 발견했고, 모든 워크로드를 수명이 짧은 자격 증명으로 옮기기를 원합니다. 동시에 파트너는 자체 토큰 형식으로 내부 API를 호출해야 하고, 두 마이크로서비스는 비밀번호를 공유하지 않고 서로를 호출해야 합니다. 각 경우를 알맞은 인증 방법에 연결해 보겠습니다.
:::

## SigV4 서명 및 API 인가 패턴 적용하기

### 자격 증명은 어디에서 오는가

프로그래밍 방식 접근은 SDK, CLI 또는 원시 HTTP로 AWS API를 호출하는 것을 뜻합니다. 모든 요청은 자격 증명으로 **서명**됩니다. SDK와 CLI는 **credential provider chain**이라고 부르는 고정된 순서로 자격 증명을 찾습니다. 정확한 순서는 SDK 및 도구 참조 안내서에 정의되어 있으며, 보통 다음을 포함합니다.

1. 코드나 명령줄에 명시적으로 넣은 매개변수(피하십시오).
2. 환경 변수(`AWS_ACCESS_KEY_ID`, `AWS_SECRET_ACCESS_KEY`, `AWS_SESSION_TOKEN`, `AWS_PROFILE`).
3. 웹 ID 토큰(예: `AssumeRoleWithWebIdentity`를 통한 Kubernetes 또는 GitHub Actions).
4. 공유 `~/.aws/credentials` 및 `~/.aws/config` 파일과 **프로필**. 여기에는 **IAM Identity Center(SSO)** 프로필과 역할 프로필이 포함됩니다.
5. 컨테이너 자격 증명(ECS 작업 역할)과 **인스턴스 프로필** 자격 증명(EC2).

Lambda는 함수의 실행 역할 자격 증명을 환경 변수로 제공하므로, SDK가 별도 설정 없이 동작합니다. 워크로드별 권장 선택은 다음과 같습니다.

| 워크로드 | 자격 증명 출처 |
|---|---|
| Lambda, ECS 작업, EC2, EKS 파드 | 연결된 IAM 역할(작업 역할, 인스턴스 프로필, IRSA 또는 EKS Pod Identity) |
| 노트북을 쓰는 개발자 | `aws sso login`을 사용하는 IAM Identity Center, 임시 자격 증명 |
| CI/CD(GitHub, GitLab) | 역할에 대한 OIDC 연합, 저장된 키 없음 |
| 온프레미스 서버 | IAM Roles Anywhere(인증서 기반), 또는 차선책으로 한 가지 목적에만 제한된 교체 가능한 키 |
| 교차 계정 접근 | 대상 계정의 역할로 `AssumeRole` |

### CLI 프로필과 역할

`~/.aws/config`에는 이름이 붙은 프로필을 정의합니다. 프로필은 소스 프로필을 거쳐 역할을 맡을 수 있으며, 자격 증명을 자동으로 갱신합니다.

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

`aws sso login --profile dev`를 실행하면 로그인을 위해 브라우저가 열립니다. 그 뒤에 `aws s3 ls --profile prod-deployer`를 실행하면 역할을 투명하게 맡습니다. `aws configure list`는 CLI가 자격 증명을 어디에서 찾았는지 보여 주고, `aws sts get-caller-identity`는 CLI가 누구로 식별되었는지 보여 줍니다.

### Signature Version 4(SigV4)

AWS는 각 API 요청을 **서명**으로 인증합니다. 서명은 비밀 액세스 키, 날짜, 리전, 서비스에서 파생된 키로 계산됩니다. 서명에는 HTTP 메서드, 경로, 헤더, 쿼리 문자열, 본문의 해시가 포함됩니다. 요청에는 `Authorization` 헤더에 서명이 담깁니다(사전 서명 URL의 경우 쿼리 매개변수에 담깁니다). 중요한 사실은 다음과 같습니다.

- **비밀 키 자체는 절대 전송되지 않습니다.**
- 서명은 짧은 시간 동안만 유효합니다. 약 5분보다 오래된 요청은 거부되므로, **시계 오차**가 있으면 서명이 깨집니다.
- SDK가 대신 서명해 줍니다. 직접 서명하는 경우는 사용자 지정 HTTP 클라이언트에서만 발생합니다. 예를 들어 AWS SDK를 쓰지 않는 코드에서 **IAM 인증 API Gateway 엔드포인트**나 OpenSearch 도메인을 호출할 때입니다.
- 임시 자격 증명은 `X-Amz-Security-Token` 헤더를 추가로 붙입니다.

### 자체 API 호출 인가하기(API Gateway)

| 방식 | 사용 시점 | 호출자가 보내는 것 |
|---|---|---|
| **IAM 인가** | 호출자가 AWS 주체일 때(다른 서비스, 내부 도구) | SigV4로 서명된 요청. 호출자의 IAM 정책에 `execute-api:Invoke`가 필요합니다 |
| **Cognito user pool authorizer / JWT authorizer** | user pool 또는 OIDC 공급자의 최종 사용자 | `Authorization: Bearer <token>` |
| **Lambda authorizer** | 사용자 지정 토큰, 데이터베이스의 API 키, 타사 ID, 직접 작성해야 하는 모든 로직 | 토큰(`TOKEN` 유형) 또는 요청 매개변수(`REQUEST` 유형) |
| **리소스 정책** | 소스 IP, VPC 엔드포인트 또는 계정으로 제한할 때 | 해당 없음 |
| **사용량 계획이 있는 API 키** | 클라이언트 계량과 조절, **인증이 아닙니다** | `x-api-key` |

**Lambda authorizer**는 백엔드 앞에서 코드를 실행합니다. 토큰(또는 요청 컨텍스트)을 받아 검증하고, 리소스에 대한 `execute-api:Invoke`를 허용하거나 거부하는 **IAM 정책**과, 백엔드로 전달되는 선택적 **context** 맵을 반환합니다. API Gateway는 토큰(또는 선택한 요청 매개변수)을 키로 하여 정책을 TTL 동안 **캐시**할 수 있으므로 호출 횟수를 줄입니다. 캐시된 정책이 너무 좁으면 이후 다른 경로로 가는 정상 호출까지 잘못 거부할 수 있으니, 올바른 리소스 패턴을 포함하십시오.

### 마이크로서비스의 서비스 간 인증

서로 호출하는 서비스는 정적 비밀번호를 공유하면 안 됩니다. 흔히 쓰는 패턴은 다음과 같습니다.

- **IAM SigV4**: 호출자의 역할이 요청에 서명하고, 호출받는 API(API Gateway, `AWS_IAM` 인증을 쓰는 Lambda 함수 URL, VPC Lattice)가 IAM을 확인합니다. 교체할 비밀이 없습니다.
- **단기 토큰**: 서비스가 ID 공급자에게서 JWT를 받습니다(예: 클라이언트 자격 증명 플로와 사용자 지정 범위를 쓰는 Cognito). 그리고 이 JWT를 bearer 토큰으로 보냅니다.
- **mTLS**(상호 TLS): 양쪽이 모두 인증서를 제시합니다(암호화 레슨을 참고하십시오).
- **최종 사용자 ID 전파**: 호출하는 서비스의 ID 외에 최종 사용자의 ID(JWT 또는 서명된 클레임)도 함께 전달합니다. 그러면 하위 서비스가 사용자 기준으로 세분화된 인가를 수행할 수 있습니다.

### 애플리케이션 수준 인가

인증은 당신이 누구인지를 말합니다. **인가**는 당신이 무엇을 할 수 있는지를 말합니다. IAM과 게이트웨이 검사 말고도, 애플리케이션은 **세분화된 규칙**을 강제해야 합니다. 예를 들어 이 사용자는 자기 주문만 수정할 수 있고, 이 관리자는 한도까지만 승인할 수 있다는 규칙입니다. 일반적인 도구는 토큰 클레임의 역할과 그룹, 데이터에 대한 항목별 검사(토큰의 `sub`와 레코드 소유자 ID 비교), 또는 Cedar 정책을 쓰는 Amazon Verified Permissions 같은 정책 엔진입니다. 토큰이 이미 사용자를 알려 주고 있다면, 요청 본문에서 보낸 식별자를 신뢰하지 마십시오.

### 임시 객체 접근을 위한 사전 서명 URL

고객에게 AWS 자격 증명을 전달하지 않고 비공개 보고서를 내려받게 해야 하면 해당 객체와 작업에 대한 S3 사전 서명 URL을 생성합니다. URL은 서명한 주체의 권한을 사용해 제한된 시간 동안 접근을 허용합니다. URL을 얻은 사람은 유효 기간 동안 사용할 수 있으므로 HTTPS로 전송하고 로그에 남기지 말며 만료 시간을 짧게 설정합니다. 사전 서명 URL은 버킷 정책, 명시적 거부 또는 서명자의 권한을 우회하지 않습니다. CloudFront 배포에 대한 접근 제어가 필요하면 서명된 URL이나 쿠키를 사용합니다.

```bash
aws s3 presign s3://reports-prod/monthly/report.csv --expires-in 900
```

- **Lambda에 `~/.aws/credentials`가 있다고 기대하는 경우.** 그런 파일은 없습니다. 역할이 곧 자격 증명입니다.

## 시간 오차, 정규 헤더, IAM 권한 오류 디버깅하기

저장된 키 문제를 단계별로 해결합니다.

1. Lambda와 ECS 코드: 모든 키를 삭제하고 역할에 의존하십시오. 코드는 `boto3.client("s3")`만 있으면 됩니다.
2. 노트북: `aws configure sso`를 실행한 뒤 `aws sso login`을 실행하십시오. 디스크에 수명이 긴 키를 두지 않습니다.
3. CI: OIDC ID 공급자와, 파이프라인의 토큰을 받아들이는 신뢰 정책을 가진 역할을 만든 뒤 그 역할을 맡으십시오. GitHub Actions의 신뢰 정책은 다음과 같습니다.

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

4. 유출된 키: **비활성화한 뒤 삭제**하고, CloudTrail에서 그 키의 사용 기록을 검토하며, 그 키로 도달할 수 있었던 모든 대상의 자격 증명을 교체하십시오.

파트너의 사용자 지정 토큰에는 Lambda authorizer(REQUEST 또는 TOKEN 유형)를 작성합니다.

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

두 마이크로서비스에는 각각 역할을 부여하고, 호출받는 쪽에서 IAM 인가를 사용합니다. 서명 도우미를 쓰면 호출하는 쪽의 코드가 자동으로 서명합니다.

```python
import boto3, requests
from requests_aws4auth import AWS4Auth

c = boto3.Session().get_credentials().get_frozen_credentials()
auth = AWS4Auth(c.access_key, c.secret_key, "eu-west-1", "execute-api",
                session_token=c.token)
r = requests.get("https://abc123.execute-api.eu-west-1.amazonaws.com/prod/internal", auth=auth)
```

호출받는 쪽의 리소스 정책이나 호출자 역할의 정책이 해당 API에 대한 `execute-api:Invoke`를 허용해야 합니다.

:::predict AWS SDK를 쓰면 수동 요청 형식으로 인한 SignatureDoesNotMatch 오류를 방지할 수 있는 이유는 무엇입니까?
SDK가 Signature Version 4에 따라 정규 요청, 서명 헤더, 리전, 서비스 이름, 타임스탬프를 자동 계산합니다.
:::

:::warning 공식 AWS SDK를 쓸 수 있을 때 SigV4를 직접 구현하지 않기
- **리포지토리, 이미지, CI 변수에 키를 넣는 경우.** 역할, SSO, OIDC로 옮기십시오. 비밀 스캐닝을 사용하고, 노출된 키는 즉시 교체하십시오.
- **API 키를 보안 수단으로 신뢰하는 경우.** API 키는 조절을 위해 클라이언트를 식별할 뿐입니다.
- **캐시된 너무 좁은 정책을 가진 Lambda authorizer.** 이후 다른 경로로 가는 호출이 캐시 TTL 동안 거부됩니다. API 전체를 포함하는 정책을 반환하거나, 캐시 키를 올바르게 설정하십시오.
- **잘못된 서명 리전이나 서비스 이름.** `SignatureDoesNotMatch` 또는 `InvalidSignatureException`으로 서명이 실패합니다. 시계, 리전, 서비스를 확인하십시오.
- **백엔드에서 사용자에 대해 아무것도 검증하지 않는 경우.** 유효한 토큰 하나만으로 사용자가 이 레코드를 건드려도 된다는 뜻은 아닙니다.
- **모든 서비스가 하나의 공유 역할을 쓰는 경우.** 서비스 하나가 침해되면 전부 노출됩니다. 서비스마다 최소 권한 역할을 따로 주십시오.
:::

:::exam-lens IAM, JWT, Lambda 권한 부여자, 리소스 정책 선택하기
- 워크로드마다 자격 증명 출처를 고르고, credential provider chain을 설명할 수 있어야 합니다.
- 역할과 SSO용 CLI 프로필을 설정하고, 문제를 찾을 때 `get-caller-identity`를 사용하십시오.
- SigV4를 "서명된 요청, 비밀은 전송되지 않음, 짧은 유효 기간, 임시 토큰 헤더" 수준에서 설명할 수 있어야 합니다.
- API Gateway 인가 방식을 고르십시오. IAM, Cognito 또는 JWT, Lambda authorizer, 리소스 정책 중에서 선택합니다. API 키는 인증이 아니라는 점을 알아야 합니다.
- 공유 비밀 없이 서비스 간 인증을 설계하고, 데이터에 대한 애플리케이션 수준 인가를 강제하십시오.

핵심 요약:

- 워크로드는 역할을 사용합니다. 사람은 SSO를 사용합니다. CI는 OIDC 연합을 사용합니다. 수명이 긴 키는 피하십시오.
- SDK와 CLI는 credential provider chain을 따르며, 모든 요청에 SigV4로 서명합니다.
- API Gateway는 IAM, Cognito, JWT authorizer, Lambda authorizer, 리소스 정책, 사용량 계획을 제공합니다.
- Lambda authorizer는 IAM 정책과 context를 반환하며, 결과를 캐시할 수 있습니다.
- 세분화된 레코드별 인가는 여전히 애플리케이션 코드가 강제해야 합니다.
:::
