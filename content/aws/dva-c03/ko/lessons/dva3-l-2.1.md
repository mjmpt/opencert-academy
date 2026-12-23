---
id: dva3-l-2.1
exam: dva-c03
exam_version: DVA-C03, in use beginning 2026-12-01
objective_ids:
- dva3-2.1
lang: ko
title: '개발자를 위한 IAM: 역할, 정책, STS, 교차 계정 접근'
summary: ID 정책과 리소스 정책, 요청 평가 방식, 역할과 신뢰 정책, AssumeRole, PassRole, 교차 계정 패턴을 다룹니다.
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

:::brief 프로덕션 Lambda 실행 역할에 와일드카드 S3 권한이 부여되었습니다
계정 A의 보고서 Lambda 함수는 계정 B가 소유한 S3 버킷을 읽어야 합니다. 개발자의 CI 작업은 누구도 장기 액세스 키를 만들지 않은 채 프로덕션 계정에 배포해야 합니다. 한 동료는 "일단 작동하게 하려고" 정책에 `"Action": "*", "Resource": "*"`를 붙여 넣었습니다. 여러분은 이를 최소 권한으로 바꾸고, 버킷 정책을 바꾼 뒤에도 교차 계정 읽기가 `AccessDenied`로 실패하는 이유를 설명해야 합니다.
:::

## IAM 역할, 정책, STS AssumeRole, 교차 계정 액세스 적용하기

### 주체, ID, 자격 증명

**주체**는 요청을 보낼 수 있는 개체입니다. IAM 사용자, IAM 역할, 페더레이션 사용자, AWS 서비스, 익명 호출자가 여기에 해당합니다. 애플리케이션에 대해 AWS의 지침은 일관됩니다. **장기 액세스 키를 쓰지 마십시오**. 워크로드에는 **IAM 역할**을 주고, AWS Security Token Service(STS)에서 **임시 자격 증명**(액세스 키 ID, 시크릿 키, 세션 토큰)을 받도록 하십시오. 역할은 Lambda 함수, ECS 작업, EC2 인스턴스(인스턴스 프로파일을 통해), CI/CD 작업이 맡으며, 사람은 페더레이션을 통해 역할을 맡습니다.

### 정책 유형

- **ID 기반 정책**: 사용자, 그룹, 역할에 붙이는 JSON입니다. 그 ID가 무엇을 할 수 있는지 정합니다.
- **리소스 기반 정책**: 리소스(S3 버킷 정책, SQS 큐 정책, KMS 키 정책, Lambda 리소스 정책, 역할 신뢰 정책)에 붙이는 JSON입니다. 그 리소스에 누가 접근할 수 있는지 정하며, 다른 계정의 주체도 포함합니다.
- **권한 경계**: ID 기반 정책이 사용자나 역할에 부여할 수 있는 최대 권한을 정합니다.
- **서비스 제어 정책(SCP)**: AWS Organizations에서 계정의 최대 권한을 정합니다.
- **세션 정책**: 역할을 맡을 때 전달하여, 그 세션의 권한을 더 좁힙니다.

정책 문장에는 `Effect`(Allow 또는 Deny), `Action`, `Resource`, 선택적인 `Principal`(리소스 정책에서만), 선택적인 `Condition`이 있습니다.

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

### 요청이 평가되는 방식

AWS는 요청 하나에 대해 적용 가능한 모든 정책을 평가합니다.

1. 기본적으로 **모든 것이 거부됩니다**(암시적 거부).
2. 적용되는 정책 중 어디에서든 **명시적 Deny**가 있으면, 모든 Allow를 이깁니다.
3. 그렇지 않으면 **Allow**가 있어야 하며, 경계(SCP, 권한 경계, 세션 정책)도 허용해야 합니다.
4. **한 계정 안**에서는 ID 정책 **또는** 리소스 정책 중 어느 한쪽의 Allow로 충분합니다(KMS 키처럼 키 정책이 접근을 허용해야 하는 예외가 있습니다).
5. **교차 계정** 접근에서는 **양쪽 모두** 허용해야 합니다. 호출자의 계정에 있는 ID 정책과, 리소스의 계정에 있는 리소스 정책입니다.

이것이 시나리오의 답입니다. 계정 B의 버킷 정책은 계정 A의 역할을 허용했지만, 계정 A에 있는 함수의 역할에는 그 버킷에 대한 `s3:GetObject` 권한이 없었습니다. 교차 계정 접근에는 양쪽에 Allow가 있어야 합니다.

### 역할: 신뢰 정책과 권한

IAM 역할에는 두 종류의 정책이 있습니다.

- **신뢰 정책**(역할에 붙는 리소스 기반 정책)은 **누가 이 역할을 맡을 수 있는지** 정합니다. 예를 들면 `lambda.amazonaws.com`, 다른 계정의 역할, 페더레이션 ID입니다.
- **권한 정책**은 역할을 맡은 뒤 무엇을 할 수 있는지 정합니다.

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

`ExternalId` 조건은 제3자가 내 계정의 역할을 맡을 때 발생하는 "혼동된 대리자(confused deputy)" 문제를 막아 줍니다.

### AWS STS와 AssumeRole

`sts:AssumeRole`은 역할의 임시 자격 증명을 반환합니다. `DurationSeconds`의 기본값은 1시간이며, 역할의 최대 세션 기간(1시간에서 12시간까지)이 그 값을 제한합니다. 역할 체이닝(한 역할이 다른 역할을 맡는 것)은 1시간 세션으로 제한됩니다. 관련 호출로는 `AssumeRoleWithWebIdentity`(OIDC ID 공급자용, Kubernetes 서비스 계정과 GitHub Actions에서 사용), `AssumeRoleWithSAML`, `GetSessionToken`이 있습니다. `aws sts get-caller-identity`는 지금 사용 중인 ID가 무엇인지 알려 줍니다.

### PassRole

역할을 서비스에 넘길 때(예: 실행 역할로 Lambda 함수를 만들거나 ECS 작업을 만들 때), 호출자에게는 그 역할에 대한 **`iam:PassRole`** 권한이 있어야 합니다. 이는 사용자가 더 강력한 역할을 서비스에 넘겨 권한을 올리는 것을 막습니다. PassRole은 특정 역할 ARN으로 제한하고, `iam:PassedToService` 조건 키로 서비스도 제한하십시오.

### 서비스 역할과 실행 역할

**서비스 역할**은 서비스가 내 계정에서 작업하려고 맡는 역할입니다(CodePipeline, CloudFormation, Lambda). 각 역할은 함수별이나 파이프라인별로 좁게 유지하십시오.

### 속성 기반 및 조건 기반 접근

조건은 태그, IP, 시간, 암호화, 다중 인증, 요청 주체의 태그로 권한을 세밀하게 만듭니다. **ABAC(속성 기반 접근 제어)**는 주체와 리소스의 태그를 비교합니다(`aws:PrincipalTag/team`이 `aws:ResourceTag/team`과 같은지 확인). 그래서 정책 하나로 여러 팀을 감당할 수 있습니다.

| 접근 방식 | 사용 사례 | 주요 확인 사항 |
|---|---|---|
| 임시 자격 증명을 사용하는 IAM 역할 | AWS 워크로드 및 계정 간 접근 | 신뢰 정책과 권한 정책을 함께 확인 |
| Cognito 사용자 풀 | 애플리케이션 사용자 로그인 | 예상한 JWT와 클레임을 검증 |
| Cognito 자격 증명 풀 | 앱 사용자를 위한 임시 AWS 자격 증명 | 역할을 사용자 리소스로 제한 |
| 사전 서명 URL | S3의 단일 작업에 대한 임시 접근 | URL을 전달자 토큰으로 보호 |

- **역할이 허용하는 것보다 긴 세션 요청하기.** `DurationSeconds`는 역할의 최대 세션 기간을 넘을 수 없습니다.

```oca-lab
{
  "id": "dva3-l-2-1-iam-least-privilege",
  "type": "policy",
  "title": "Lambda 실행 역할 최소 권한 점검",
  "prompt": "order_fn이 orders/in.json 읽기와 results/out.json 쓰기만 가능하고 삭제 및 무관한 IAM 작업은 거부되도록 규칙을 조정하십시오.",
  "trademark": "AWS 공식 문서를 기반으로 한 브라우저 시뮬레이션입니다. Amazon Web Services 및 AWS는 Amazon.com, Inc. 또는 그 계열사의 상표입니다. OpenCert Academy는 AWS와 제휴 관계가 없습니다.",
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
      "label": "order_fn이 orders/in.json 읽기",
      "subject": "order_fn_role",
      "action": "s3:GetObject",
      "resource": "arn:aws:s3:::acme-orders/orders/in.json",
      "expect": "ALLOW",
      "explain": "입력 객체에 대한 읽기 권한이 필요합니다."
    },
    {
      "label": "order_fn이 results/out.json 쓰기",
      "subject": "order_fn_role",
      "action": "s3:PutObject",
      "resource": "arn:aws:s3:::acme-orders/results/out.json",
      "expect": "ALLOW",
      "explain": "결과 저장을 위해 allow-s3-put-results를 활성화하십시오."
    },
    {
      "label": "order_fn이 orders/in.json 삭제 시도",
      "subject": "order_fn_role",
      "action": "s3:DeleteObject",
      "resource": "arn:aws:s3:::acme-orders/orders/in.json",
      "expect": "DENY",
      "explain": "deny-s3-delete-orders를 켜거나 allow-s3-delete-legacy를 끄십시오."
    },
    {
      "label": "order_fn이 iam:CreateUser 시도",
      "subject": "order_fn_role",
      "action": "iam:CreateUser",
      "resource": "*",
      "expect": "DENY",
      "explain": "Allow가 없는 무관한 IAM 작업은 암시적 거부됩니다."
    }
  ]
}
```

## 실행 역할과 신뢰 정책을 최소 권한으로 축소하기

보고서 함수의 와일드카드 정책을 바꿔 보겠습니다. 먼저 필요한 것을 찾고(예: CloudTrail이나 IAM Access Analyzer의 정책 생성 기능), 계정 A에 좁은 문장을 작성합니다.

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

그리고 계정 B에는 버킷 정책을 씁니다.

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

두 정책이 모두 있으면 함수가 읽을 수 있습니다. 버킷이 고객 관리형 키로 SSE-KMS를 쓴다면, B 계정의 키 정책도 그 역할을 허용해야 합니다(KMS 레슨 참고).

CI에서는 키를 저장하지 말고 배포 역할을 맡으십시오. 셸에서는 다음과 같이 합니다.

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

코드에서는 SDK가 같은 일을 하며, 만료 전에 자격 증명을 갱신할 수도 있습니다.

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

CLI 프로파일은 `~/.aws/config`에 `role_arn`과 `source_profile`을 적어 선언적으로 같은 일을 할 수 있습니다. 마지막으로, 위험한 작업에는 안전장치로 Deny를 추가하십시오. 명시적 Deny는 재정의할 수 없습니다.

```json
{"Effect":"Deny","Action":"s3:DeleteBucket","Resource":"*"}
```

:::predict 자격 증명 정책이 s3:DeleteObject를 허용하지만 버킷 정책이 명시적으로 거부한다면 결과는 무엇입니까?
거부(Deny)입니다. AWS IAM에서는 명시적 거부가 항상 모든 허용을 우선합니다.
:::

:::warning 장기 IAM 액세스 키를 코드에 포함하지 않기
- **프로덕션 정책에 와일드카드 쓰기.** 구체적인 작업과 리소스 ARN을 쓰십시오. 코드가 호출하는 것에서 출발하십시오.
- **교차 계정 호출의 한쪽만 고치기.** ID 정책과 리소스 정책이 모두 허용해야 합니다.
- **코드나 CI 변수에 장기 액세스 키 두기.** 역할, 웹 ID 페더레이션, IAM Identity Center를 쓰십시오.
- **`iam:PassRole`을 잊기.** 역할을 붙여 함수나 작업을 만들 때 "not authorized to perform iam:PassRole"로 실패합니다.
- **신뢰 정책과 권한 정책을 혼동하기.** "not authorized to perform sts:AssumeRole"은 신뢰 문제입니다. "not authorized to perform s3:GetObject"는 권한 문제입니다.
- **Allow가 Deny를 이긴다고 가정하기.** 명시적 Deny는 언제나 이깁니다.
:::

:::exam-lens 자격 증명 정책, 리소스 정책, 명시적 거부 평가하기
- 권한이 빠졌을 때 그 원인이 어디에 있는지 판단할 수 있어야 합니다. ID 정책, 리소스 정책, 신뢰 정책, 권한 경계, SCP, KMS 키 정책 중 어디인지 고릅니다.
- 평가 규칙을 적용할 수 있어야 합니다. 암시적 거부, 명시적 Deny 우선, 교차 계정은 양쪽 허용이 필요합니다.
- 액세스 키 대신 STS를 통한 역할과 임시 자격 증명을 쓰고, OIDC 페더레이션에는 `AssumeRoleWithWebIdentity`를 고를 수 있어야 합니다.
- `iam:PassRole`을 올바르게 쓰고, 조건이나 ABAC로 최소 권한을 규모에 맞게 적용할 수 있어야 합니다.
- 정책을 읽고 그것이 무엇을 허용하는지 말할 수 있어야 합니다.

핵심 요약:

- 역할과 임시 자격 증명을 우선하십시오. 장기 키는 피하십시오.
- 요청은 기본적으로 거부됩니다. 명시적 Deny가 이기며, 교차 계정은 양쪽의 Allow가 필요합니다.
- 역할에는 신뢰 정책(누가 맡을 수 있는지)과 권한 정책(무엇을 할 수 있는지)이 있습니다.
- STS가 임시 자격 증명을 발급하며, 기본 세션은 1시간입니다.
- `iam:PassRole`은 역할 전달을 보호합니다. 조건과 ABAC는 최소 권한을 규모에 맞게 만듭니다.
:::
