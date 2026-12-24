---
id: clf-l-2.3
exam: clf-c02
exam_version: "exam guide revision 1.3 (2026-10-29), latest on the revisions page"
objective_ids: [clf-2.3]
lang: ko
title: "AWS IAM access 관리와 최소 권한"
summary: "root user, IAM policy, role, IAM Identity Center, Secrets Manager와 credential report를 설명합니다."
origin: ai-draft
sources:
  - url: https://docs.aws.amazon.com/IAM/latest/UserGuide/best-practices.html
    title: "Security best practices in IAM (AWS documentation)"
    checked: 2026-11-24
    expect: ["temporary credentials", "least-privilege", "MFA"]
  - url: https://docs.aws.amazon.com/IAM/latest/UserGuide/id_root-user.html
    title: "AWS account root user (AWS documentation)"
    checked: 2026-11-24
    expect: ["root user"]
  - url: https://docs.aws.amazon.com/singlesignon/latest/userguide/what-is.html
    title: "What is IAM Identity Center? (AWS documentation)"
    checked: 2026-11-24
    expect: ["IAM Identity Center"]
  - url: https://docs.aws.amazon.com/secretsmanager/latest/userguide/intro.html
    title: "What is AWS Secrets Manager? (AWS documentation)"
    checked: 2026-11-24
    expect: ["rotate"]
  - url: https://docs.aws.amazon.com/IAM/latest/UserGuide/reference_policies_evaluation-logic.html
    title: "IAM policy evaluation logic"
    checked: 2026-12-23
    expect: ["explicit deny", "identity-based policies"]
  - url: https://docs.aws.amazon.com/AmazonS3/latest/userguide/example-policies-s3.html
    title: "Identity-based policy examples for Amazon S3"
    checked: 2026-12-23
    expect: ["s3:getobject", "s3:putobject", "s3:listbucket"]
  - url: https://docs.aws.amazon.com/IAM/latest/UserGuide/id_credentials_getting-report.html
    title: "Generate credential reports for your AWS account"
    checked: 2026-12-23
    expect: ["credential report", "generated within the past four hours"]
  - url: https://docs.aws.amazon.com/cli/latest/reference/iam/get-credential-report.html
    title: "AWS CLI command reference: get-credential-report"
    checked: 2026-12-23
    expect: ["base64-encoded", "generatedtime"]
  - url: https://docs.aws.amazon.com/singlesignon/latest/userguide/revoke-user-permissions.html
    title: "Revoke user access in IAM Identity Center"
    checked: 2026-12-23
    expect: ["permission set assignments", "revoke user access"]
  - url: https://docs.aws.amazon.com/secretsmanager/latest/userguide/rotating-secrets.html
    title: "Rotate AWS Secrets Manager secrets"
    checked: 2026-12-23
    expect: ["automatic rotation", "rotation by lambda function"]
  - url: https://docs.aws.amazon.com/IAM/latest/UserGuide/access_policies_identity-vs-resource.html
    title: "Identity-based policies and resource-based policies"
    checked: 2026-12-24
    expect: ["Identity-based policies are attached", "Resource-based policies are attached", "both accounts"]
  - url: https://docs.aws.amazon.com/IAM/latest/UserGuide/reference_policies_evaluation-logic_policy-eval-basics.html
    title: "Policy evaluation for requests within a single account"
    checked: 2026-12-24
    expect: ["explicit deny in any", "same account"]
  - url: https://docs.aws.amazon.com/aws-certification/latest/cloud-practitioner-02/clf-02-revisions.html
    title: "CLF-C02 exam guide revisions"
    checked: 2026-12-24
    expect: ["1.3", "October 29, 2026"]
review:
  expert: { by: "", date: "" }
  second: { by: "", date: "" }
status: draft
---

:::brief 감사 전 접근 권한 정비
한 마케팅 대행사는 2년 전 창업자의 이메일 주소로 AWS 계정을 열었습니다. 지금도 모든 직원이 공유 비밀번호로 그 루트 사용자로 로그인합니다. 매일 밤 도는 보고서 스크립트의 액세스 키는 공유 문서에 붙여져 있고, 봄에 퇴사한 계약직 직원이 아직 비밀번호를 알고 있습니다. 고객사는 다음 달에 보안 검토를 예약해 두었습니다. 새 IT 관리자는 티켓을 받습니다. "검토 전에 접근을 정리하세요. 아무도 루트를 쓰지 않고, 모두 개인 로그인을 쓰며, 스크립트는 저장된 키를 더 이상 쓰지 않아야 합니다."
:::

## 알아야 할 핵심 내용

### 루트 사용자

계정을 만들 때 쓴 이메일 주소와 비밀번호는 **루트 사용자**의 것입니다. 루트 사용자는 계정의 모든 서비스와 리소스에 완전한 접근 권한을 가지며, 계정의 IAM 정책으로도 제한할 수 없습니다. 이런 권한 때문에 AWS는 다음을 권장합니다.

- 루트 사용자를 **MFA**로 보호합니다. AWS는 루트 사용자에게 MFA를 강제하지만, 기기를 등록하고 안전하게 보관하는 일은 여전히 여러분의 몫입니다.
- 루트 사용자의 액세스 키를 만들지 않습니다.
- 루트 권한이 필요한 작업에만 사용하고, 일상 작업에는 다른 ID를 씁니다.

루트가 필요한 작업에는 루트 이메일 주소나 비밀번호 변경, 계정 해지, 유일한 IAM 관리자가 잠겨 버렸을 때 권한 복구, 모든 주체를 거부하는 S3 버킷 정책 수정이 포함됩니다. 전체 목록은 IAM 문서에 있습니다.

### IAM 구성 요소

**AWS Identity and Access Management(IAM)**는 누가 로그인할 수 있는지(인증)와 무엇을 할 수 있는지(권한 부여)를 통제합니다.

| 항목 | 설명 | 용도 |
|---|---|---|
| **IAM 사용자** | 한 계정 안에서 장기 자격 증명을 가진 ID | 페더레이션이나 역할을 쓸 수 없는 드문 경우 |
| **IAM 그룹** | 정책을 공유하는 사용자의 모음 | 여러 사용자에게 같은 권한 부여 |
| **IAM 역할** | 누군가 또는 무엇인가가 맡는(assume) ID로, 임시 자격 증명을 가짐 | AWS에서 실행되는 워크로드, 계정 간 접근, 페더레이션된 직원 |
| **IAM 정책** | 리소스에 대한 작업을 허용하거나 거부하는 JSON 문서 | 권한 정의 |

### 정책 작동 방식

정책에는 문(statement)이 있습니다. 각 문에는 **Effect**(Allow 또는 Deny), **Actions**(예: `s3:GetObject`), **Resources**(예: 버킷 하나), 선택적인 **Conditions**가 있습니다. 요청은 기본적으로 거부됩니다. 명시적인 Allow는 접근을 허용하고, 명시적인 Deny는 항상 Allow보다 우선합니다.

**AWS 관리형 정책**은 AWS가 일반적인 직무를 위해 작성하고 갱신합니다. **고객 관리형 정책**은 여러분이 직접 만들며 더 정밀하게 설계할 수 있습니다. 처음에는 관리형 정책으로 시작하고, 필요한 것만 허용하는 고객 관리형 정책으로 옮겨 가십시오.

### 시험에 나오는 모범 사례

- **최소 권한**: 작업에 필요한 권한만 부여하고, 접근 데이터를 이용해 다듬습니다.
- **임시 자격 증명**: 사람은 페더레이션으로 로그인하고, 워크로드는 역할을 씁니다. EC2 인스턴스나 Lambda 함수는 저장된 액세스 키 대신 IAM 역할을 받습니다.
- **콘솔에 접근하는 모든 사람에게 MFA**를 적용하고, 특히 루트에는 반드시 적용합니다.
- **쓰지 않는 것은 제거하기**: 사용자, 역할, 키, 권한을 정리합니다. IAM은 마지막 사용 정보를 보여 주어 이를 돕습니다.
- **조건을 사용해 가드레일 추가하기**: 예를 들어 MFA나 특정 네트워크를 요구합니다.

### IAM Identity Center

**AWS IAM Identity Center**는 직원이 여러 AWS 계정과 애플리케이션에 접근하도록 하는 권장 방법입니다. 사용자는 Identity Center 디렉터리나 Microsoft Entra ID, Okta 같은 외부 ID 공급자를 사용해 한 번 로그인합니다. **권한 세트**는 각 계정에서 사용자가 할 수 있는 일을 정의하며, Identity Center는 이에 맞는 역할을 만듭니다. 누군가 퇴사하면 ID 공급자에서 그 사람을 비활성화하여 모든 곳의 접근을 한 번에 제거합니다.

### 비밀과 키

**AWS Secrets Manager**는 데이터베이스 비밀번호나 API 키 같은 비밀을 저장하고, IAM으로 누가 읽을 수 있는지 통제하며, 자동으로 **교체(rotate)**할 수 있습니다. **AWS Systems Manager Parameter Store**는 설정 값과 더 단순한 비밀을 저장합니다. 애플리케이션은 실행 시점에 비밀을 가져오므로, 비밀이 코드나 공유 문서에 남지 않습니다.

### 접근을 주는 방법 비교

| 필요 | 최선의 선택 |
|---|---|
| 하나의 로그인으로 여러 계정에 접근하는 직원 | 권한 세트를 쓰는 IAM Identity Center |
| S3에서 읽는 EC2 인스턴스 | 인스턴스에 연결된 IAM 역할 |
| 버킷 하나를 읽는 파트너 계정 | 계정 간 IAM 역할 또는 버킷 정책 |
| 역할을 쓸 수 없는 서드파티 도구 | 좁은 정책과 교체되는 키를 가진 IAM 사용자, 최후의 수단으로만 |

## IAM 최소 권한 평가 실습

`reporting_lambda_role`의 rule을 조정합니다. 입력 object read와 output object write만 허용하고 delete와 bucket list는 거부합니다. 이 실습은 한 role의 rule만 평가하며 condition, permissions boundary, organization policy, bucket policy는 평가하지 않습니다.

```oca-lab
{
  "id": "clf-l-2-3-iam-policy",
  "type": "policy",
  "title": "AWS IAM 최소 권한과 명시적 Deny 평가",
  "prompt": "Lambda role이 campaigns/q4.csv를 읽고 reports/q4.csv에 쓰되 입력을 삭제하거나 source bucket을 나열하지 않도록 최소 rule을 활성화하세요.",
  "trademark": "Simulated AWS IAM policy exercise. Amazon Web Services and AWS are trademarks of Amazon.com, Inc. or its affiliates. OpenCert Academy is not affiliated with or endorsed by Amazon Web Services.",
  "rules": [
    {
      "id": "iam-lambda-read-campaign",
      "effect": "ALLOW",
      "subject": "reporting_lambda_role",
      "action": "s3:GetObject",
      "resource": "arn:aws:s3:::agency-campaign-data/campaigns/q4.csv",
      "enabled": true
    },
    {
      "id": "iam-lambda-write-reports",
      "effect": "ALLOW",
      "subject": "reporting_lambda_role",
      "action": "s3:PutObject",
      "resource": "arn:aws:s3:::agency-reports/reports/q4.csv",
      "enabled": false
    },
    {
      "id": "iam-lambda-broad-delete-legacy",
      "effect": "ALLOW",
      "subject": "reporting_lambda_role",
      "action": "s3:DeleteObject",
      "resource": "arn:aws:s3:::agency-campaign-data/campaigns/q4.csv",
      "enabled": true
    },
    {
      "id": "iam-explicit-deny-delete-campaign",
      "effect": "DENY",
      "subject": "reporting_lambda_role",
      "action": "s3:DeleteObject",
      "resource": "arn:aws:s3:::agency-campaign-data/campaigns/q4.csv",
      "enabled": false
    }
  ],
  "requests": [
    {
      "label": "Lambda role이 agency-campaign-data에서 object 읽기",
      "subject": "reporting_lambda_role",
      "action": "s3:GetObject",
      "resource": "arn:aws:s3:::agency-campaign-data/campaigns/q4.csv",
      "expect": "ALLOW",
      "explain": "명시적 Allow가 source campaign object 읽기를 허용합니다."
    },
    {
      "label": "Lambda role이 agency-reports에 report 쓰기",
      "subject": "reporting_lambda_role",
      "action": "s3:PutObject",
      "resource": "arn:aws:s3:::agency-reports/reports/q4.csv",
      "expect": "ALLOW",
      "explain": "role이 완성된 report를 쓰도록 iam-lambda-write-reports를 활성화하세요."
    },
    {
      "label": "Lambda role이 agency-campaign-data에서 s3:DeleteObject 시도",
      "subject": "reporting_lambda_role",
      "action": "s3:DeleteObject",
      "resource": "arn:aws:s3:::agency-campaign-data/campaigns/q4.csv",
      "expect": "DENY",
      "explain": "iam-explicit-deny-delete-campaign을 활성화하거나 기존 Allow를 비활성화하세요. 명시적 Deny는 모든 Allow보다 우선합니다."
    },
    {
      "label": "Lambda role이 source bucket 목록 조회 시도",
      "subject": "reporting_lambda_role",
      "action": "s3:ListBucket",
      "resource": "arn:aws:s3:::agency-campaign-data",
      "expect": "DENY",
      "explain": "작업은 알고 있는 key를 읽습니다. bucket 수준 ListBucket을 허용하는 rule은 없습니다."
    }
  ]
}
```

## 범위를 제한한 S3 identity policy 작성

[Amazon S3 identity policy 공식 예시](https://docs.aws.amazon.com/AmazonS3/latest/userguide/example-policies-s3.html)에서 각 action에 필요한 resource ARN 유형을 확인합니다. 함수는 job configuration에서 두 object key를 받으므로 bucket을 둘러볼 필요가 없습니다. named input object에는 `s3:GetObject`, named report object에는 `s3:PutObject`만 허용합니다. `s3:ListBucket`, delete, wildcard 권한은 포함하지 않습니다. 예시는 같은 account와 일반 object를 가정하며 별도 KMS permission은 필요하지 않습니다.

```json
{
  "Version": "2012-10-17",
  "Statement": [
    {
      "Effect": "Allow",
      "Action": "s3:GetObject",
      "Resource": "arn:aws:s3:::agency-campaign-data/campaigns/q4.csv"
    },
    {
      "Effect": "Allow",
      "Action": "s3:PutObject",
      "Resource": "arn:aws:s3:::agency-reports/reports/q4.csv"
    }
  ]
}
```

이 permissions policy를 execution role에 연결합니다. 별도의 trust policy는 Lambda service가 role을 assume하도록 합니다. Trust는 누가 role credentials를 얻는지, permission policy는 assume 뒤 무엇을 할 수 있는지 정의합니다. 필요 없어진 legacy delete grant를 제거하고, 전환 중에는 input key에 제한된 explicit Deny로 matching Allow를 막을 수 있습니다. bucket list와 unrelated object read도 시험해 범위가 좁은지 확인합니다.

## IAM Credential Report로 계정 자격 증명 감사

[Credential Report 절차](https://docs.aws.amazon.com/IAM/latest/UserGuide/id_credentials_getting-report.html)에 따라 승인된 operator는 현재 report를 가져와 IAM user의 password와 access key 상태를 점검합니다. 결과는 Base64로 인코딩된 CSV이며 보호된 audit 위치에 저장합니다. AWS가 최근 4시간 안에 만든 report를 재사용할 수 있으므로 evidence로 쓰기 전 생성 시각을 확인하세요. 이 명령은 report를 조회하고 계정 설정을 변경하지 않습니다.

```bash
aws iam get-credential-report --query Content --output text | base64 --decode > credential-report.csv
```

## Identity policy, resource policy와 role trust 구분

Identity-based policy는 IAM user, group 또는 role에 연결됩니다. Resource-based policy는 S3 bucket 같은 resource에 연결되어 접근 주체와 동작을 지정합니다. Role trust policy는 어떤 principal이 `sts:AssumeRole`을 호출할 수 있는지 정하며 role permissions policy를 대신하지 않습니다.

다음 가상 same-account bucket policy는 지정된 input object 읽기를 허용하고 TLS 없는 S3 요청을 거부합니다. 다른 policy의 Allow를 없애지는 않지만 일치하는 explicit Deny가 우선합니다.

```json
{
  "Version": "2012-10-17",
  "Statement": [
    {
      "Sid": "DenyRequestsWithoutTLS",
      "Effect": "Deny",
      "Principal": "*",
      "Action": "s3:*",
      "Resource": [
        "arn:aws:s3:::agency-campaign-data",
        "arn:aws:s3:::agency-campaign-data/*"
      ],
      "Condition": { "Bool": { "aws:SecureTransport": "false" } }
    },
    {
      "Sid": "AllowReportRoleReadInput",
      "Effect": "Allow",
      "Principal": { "AWS": "arn:aws:iam::111122223333:role/reporting_lambda_role" },
      "Action": "s3:GetObject",
      "Resource": "arn:aws:s3:::agency-campaign-data/campaigns/q4.csv"
    }
  ]
}
```

대표 trust policy는 Lambda service principal만 명시하며 access key나 password를 포함하지 않습니다.

```json
{
  "Version": "2012-10-17",
  "Statement": [
    {
      "Effect": "Allow",
      "Principal": { "Service": "lambda.amazonaws.com" },
      "Action": "sts:AssumeRole"
    }
  ]
}
```

Role, 연결된 managed/inline policy와 bucket policy를 각각 읽기 전용으로 검토합니다. `s3:ListBucket`은 bucket ARN에 적용되고 GetObject, PutObject, DeleteObject는 object ARN에 적용됩니다. IAM Identity Center permission set은 사람의 account access용이며 workload execution role과 다릅니다. 퇴사한 contractor는 assignment를 제거하고 AWS의 [active session revocation 절차](https://docs.aws.amazon.com/singlesignon/latest/userguide/revoke-user-permissions.html)를 적용합니다. Upstream identity를 disable하는 것만으로 이미 발급된 role session 종료가 증명되지는 않습니다.

## 흔한 실수

- **일상 작업에 루트를 쓰기.** 루트는 IAM 정책으로 제한할 수 없습니다. MFA로 잠그고, 루트만 할 수 있는 작업에만 쓰십시오.
- **인스턴스나 코드에 액세스 키 저장하기.** 역할을 연결하고, AWS가 임시 자격 증명을 발급하게 하십시오.
- **빨리 움직이려고 AdministratorAccess 부여하기.** 최소 권한으로 시작하고, 실제 필요가 생길 때 권한을 추가하십시오.
- **Allow가 Deny를 이긴다고 생각하기.** 명시적인 Deny는 항상 이깁니다.
- **모든 계정에 사람마다 IAM 사용자를 만들기.** 계정 간 중앙 로그인에는 IAM Identity Center를 쓰십시오.

## 시험 핵심 포인트

- 루트 사용자를 MFA로 보호하고, 루트만 필요한 작업에만 남겨 두어야 하는 이유를 설명합니다.
- IAM 사용자, 그룹, 역할, 정책을 구분하고, 워크로드에는 역할을 고를 수 있어야 합니다.
- 최소 권한을 적용하고, 기본 거부 규칙과 명시적 거부 규칙을 압니다.
- 계정 전반의 직원 단일 로그인에는 IAM Identity Center를 선택합니다.
- 자격 증명을 저장하고 교체하는 데에는 Secrets Manager를 선택합니다.

## 요약

- 루트 사용자는 완전하고 제한할 수 없는 접근 권한을 가집니다. MFA로 보호하고 일상 작업에는 쓰지 않습니다.
- IAM 사용자, 그룹, 역할, 정책은 누가 무엇을 할 수 있는지 정의하며, 역할은 임시 자격 증명을 줍니다.
- 요청은 기본적으로 거부되고, Allow는 허용하며, 명시적인 Deny는 항상 이깁니다.
- IAM Identity Center는 권한 세트를 통해 직원에게 여러 계정에 대한 하나의 로그인을 제공합니다.
- Secrets Manager는 비밀을 저장하고 교체하므로, 비밀이 코드나 문서에 남지 않습니다.

## identity policy, resource policy, trust 관계 구분하기

identity policy는 user/group/role에 연결되고 resource policy는 S3 bucket 같은 resource에 연결됩니다. IAM role trust policy는 누가 `sts:AssumeRole`을 호출할 수 있는지 정하며, role permissions policy는 role을 맡은 뒤 무엇을 할 수 있는지 정합니다. 둘 다 허용되어야 workload가 임시 자격 증명을 얻고 작업을 수행합니다.

동일 계정에서도 적용되는 explicit deny는 allow를 재정의합니다. cross-account 접근은 principal 계정의 identity 권한과 resource 계정의 bucket policy 양쪽을 확인합니다. `s3:ListBucket`은 bucket ARN에, `s3:GetObject`/`PutObject`/`DeleteObject`는 object ARN에 적용됩니다. IAM credential report는 IAM user password/key 상태를 보여 주지만 IAM Identity Center assignment, role trust, bucket policy를 대체하지 않습니다.
:::predict 확인 전 예측: 두 IAM group이 같은 user에 `Allow s3:*`와 `Deny s3:DeleteObject`를 각각 부여하면 삭제가 허용되나요?
아니요. **명시적 Deny는 어떤 적용 Allow보다 우선**합니다.
:::
:::warning IAM 주의사항
- EC2/Lambda code에 장기 access key를 넣지 말고 role 기반 임시 credential을 사용합니다.
- Secrets Manager는 secret 저장/rotation, KMS는 encryption key 관리입니다.
:::
:::exam-lens CLF-C02 objective clf-2.3
root 보호, workforce SSO, workload role, least privilege와 explicit deny 규칙을 구분합니다.
:::
