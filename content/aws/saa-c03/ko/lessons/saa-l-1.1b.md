---
id: saa-l-1.1b
exam: saa-c03
exam_version: "exam guide revision 1.1 (2026-10-29)"
objective_ids: [saa-1.1]
lang: ko
title: "역할, STS 및 교차 계정 액세스: 역할 기반 액세스 제어"
summary: "교차 계정 역할 신뢰를 구성하고, 생성된 임시 세션의 범위를 제한하며, 승인된 테스트 역할로 액세스를 확인합니다."
origin: ai-draft
sources:
  - url: https://docs.aws.amazon.com/IAM/latest/UserGuide/tutorial_cross-account-with-roles.html
    title: "Delegate access across AWS accounts using IAM roles"
    checked: 2026-12-23
    expect: ["destination account", "originating account"]
  - url: https://docs.aws.amazon.com/IAM/latest/UserGuide/id_roles_common-scenarios_third-party.html
    title: "Access to AWS accounts owned by third parties"
    checked: 2026-12-23
    expect: ["external id", "confused deputy"]
  - url: https://docs.aws.amazon.com/IAM/latest/UserGuide/id_roles_use_passrole.html
    title: "Grant a user permissions to pass a role to an AWS service"
    checked: 2026-12-23
    expect: ["iam:passrole", "iam:passedtoservice"]
  - url: https://docs.aws.amazon.com/cli/latest/reference/sts/assume-role.html
    title: "AWS CLI reference: sts assume-role"
    checked: 2026-12-23
    expect: ["assumedroleuser", "role chaining", "durationseconds"]
  - url: https://docs.aws.amazon.com/cli/latest/reference/sts/get-caller-identity.html
    title: "AWS CLI reference: sts get-caller-identity"
    checked: 2026-12-23
    expect: ["account", "arn"]
review:
  expert: { by: "", date: "" }
  second: { by: "", date: "" }
status: draft
---

:::brief 보고서 러너가 두 계정 간 액세스를 필요로 합니다
한 미디어 회사가 운영 계정의 워크로드 역할로 보고서를 실행합니다. 정제된 월간 보고서는 별도의 재무 계정에 저장되어 있습니다. 팀은 러너가 승인된 보고서를 읽을 수 있게 하고 원본 데이터와 업로드는 액세스 부여 범위 밖에 두어야 합니다. 보안 팀은 또한 러너의 활동을 운영 계정의 관련 없는 역할을 가진 직원의 활동과 어떻게 구분할 수 있는지 묻습니다.
:::

## 역할 진입과 이후 액세스를 별도로 정의하십시오

IAM 역할에는 누가 또는 무엇이 역할을 수임할 수 있는지 정의하는 신뢰 정책이 있습니다. 권한 정책은 생성된 세션이 무엇을 할 수 있는지 결정하는 데 사용됩니다. AWS Security Token Service가 발급하는 임시 자격 증명은 수임된 역할 세션을 나타냅니다. 기본 애플리케이션은 지원되는 자격 증명 공급자를 사용해 임시 자격 증명을 획득하고 갱신해야 합니다. 직원은 ID 페더레이션을 통해 임시 역할 세션을 받을 수 있습니다. 워크로드는 EC2 인스턴스 프로파일, ECS 작업 역할, Lambda 실행 역할처럼 실행 서비스로부터 적절한 역할을 받습니다.

역할을 통한 교차 계정 액세스에서는 원래 계정이 호출자에게 대상 역할에 대해 `sts:AssumeRole`을 호출할 권한을 부여합니다. 대상 역할의 신뢰 정책은 조건에 따라 원래 보안 주체가 역할을 수임하도록 허용합니다. 호출이 성공하면 AWS는 대상 역할 세션을 사용한 액세스 시도를 평가합니다. 신뢰 정책 자체는 데이터 액세스 권한을 부여하지 않습니다. 역할 권한, 리소스 정책, 서비스 요구 사항 및 적용 가능한 계정 제어를 함께 검토하십시오.

| 질문 | 점검할 구성 | 리허설 관찰 결과 |
|---|---|---|
| 운영 러너가 재무 역할 세션을 시작할 수 있는가? | 특정 재무 역할 수임을 허용하는 원본 권한과 대상 신뢰 | 호출이 의도한 역할 세션 자격 증명을 반환함 |
| 해당 재무 세션이 승인된 S3 객체를 읽을 수 있는가? | 대상 역할의 요청 작업 및 리소스 범위, 적용 가능한 리소스 규칙 | 알려진 학습 보고서가 정상적으로 열림 |
| 세션이 승인되지 않은 학습 보고서를 읽거나 업로드할 수 있는가? | 최소 권한 제한과 리소스 측 제어 | 서비스가 범위 밖 요청을 거부함 |
| 승인된 행위자 그룹 밖의 직원이 같은 경로를 사용할 수 있는가? | 직원의 실제 역할에 대한 원본 및 대상 구성 | 역할 수임 시도가 거부됨 |

STS는 임시 액세스 자격 증명과 함께 세션 토큰 및 만료 시간을 반환합니다. 애플리케이션에는 필요한 모든 요소와 만료 전 갱신 계획이 필요합니다. 임시 자격 증명은 지원 로그나 스크린샷에 남기지 마십시오. 역할 세션이 이미 다른 역할을 수임하는 경우 CLI 및 API 역할 체이닝은 다음 세션을 1시간으로 제한합니다. 더 오래 지속될 수 있는 작업에는 승인된 갱신 메커니즘이나 다른 지정 자격 증명 경로가 필요합니다.

## 벤더의 신뢰 역할 예제를 조정하십시오

[AWS 교차 계정 위임 자습서](https://docs.aws.amazon.com/IAM/latest/UserGuide/tutorial_cross-account-with-roles.html)는 원래 행위자가 대상 계정의 역할을 수임해 S3에 접근하는 방식을 설명합니다. 이 예제는 원래 계정의 이름이 지정된 단일 워크로드 역할을 신뢰합니다. 계정 ID와 역할 이름은 자리 표시자입니다. 신뢰 정책은 대상 역할에 속합니다. 승인된 특정 객체 읽기는 별도의 대상 권한 정책으로 허용해야 합니다.

```json
{
  "Version": "2012-10-17",
  "Statement": [
    {
      "Effect": "Allow",
      "Principal": {
        "AWS": "arn:aws:iam::111122223333:role/ReportRunnerTraining"
      },
      "Action": "sts:AssumeRole"
    }
  ]
}
```

소유 계정 팀에 `ReportRunnerTraining` 역할이 의도한 대상 역할 ARN에 대해 `sts:AssumeRole`을 호출할 수 있도록 부여를 요청하십시오. 대상 계정의 권한을 합성 보고서에 연결한 뒤 작업에 맞춰 역할의 최대 세션 지속 시간을 설정하십시오. 요청이 단일 자동화 역할을 지정한 경우 팀 전체에 포괄 신뢰를 부여하지 마십시오. 추적성을 위해 CloudTrail에서 원본 이벤트와 대상 세션 자격 증명을 검토하십시오. 일관된 세션 이름이나 지원되는 소스 ID 방식을 사용하면 운영자가 활동을 트리거 작업과 연결하는 데 도움이 됩니다.

승인된 2계정 샌드박스에서 원본 프로필로 [STS assume-role 명령](https://docs.aws.amazon.com/cli/latest/reference/sts/assume-role.html)을 사용하십시오. 이 예제는 짧은 세션을 요청하고 역할 식별자만 출력합니다. 이는 수임 확인이며 리소스 작업 테스트와는 별개입니다. 승인된 AWS CLI 자격 증명 프로필에 역할이 구성되어 있다면 임시 자격 증명을 표시하거나 수동으로 복사하지 말고 해당 프로필로 리소스 점검을 실행하십시오.

```bash
aws sts assume-role --profile operations-training \
  --role-arn arn:aws:iam::444455556666:role/ApprovedReportReaderTraining \
  --role-session-name reconciliation-test \
  --duration-seconds 900 \
  --query 'AssumedRoleUser.Arn' --output text
```

리소스를 테스트하기 전에 대상 역할 프로필로 `aws sts get-caller-identity`를 실행해 계정과 역할 세션 ARN을 확인하십시오. 그런 다음 같은 프로필로 승인된 학습 객체 하나를 읽고 범위 밖 읽기 또는 쓰기를 시도하십시오. 역할 수임 성공만으로 객체 읽기가 승인되었다고 볼 수는 없습니다. 정책이 올바르더라도 자격 증명 갱신 문제로 작업이 멈출 수 있습니다. 첫 번째 짧은 세션이 끝난 뒤의 테스트를 포함해 워크로드가 예상 갱신 경로를 따르는지 확인하십시오.

## 타사 액세스와 역할 전달을 작업 범위에 맞게 유지하십시오

타사 서비스가 여러 고객을 대신해 고객 역할을 수임하는 경우 고객 관계마다 고유한 값을 사용하는 AWS external ID 설계를 적용하십시오. 공급업체의 예상 보안 주체와 external ID에 맞춰 신뢰 정책을 구성하십시오. 이 값은 신뢰 확인 시 관계를 식별합니다. 데이터를 보호하는 제어로는 IAM 인증과 범위가 제한된 역할 권한을 취급하십시오. 할당된 ID를 사용한 학습 테스트 성공을 공급업체에 요청하고, 샌드박스에서 필수 ID가 없을 때 거부되는지 확인하십시오. 계약 종료 시에는 신뢰 항목을 제거하고 독립적인 리소스 권한도 검토하십시오.

AWS 서비스에 역할을 전달하는 것은 다른 작업입니다. 배포 역할은 Lambda 함수의 실행 역할을 선택하기 위해 `iam:PassRole` 권한이 필요할 수 있습니다. 지원되는 경우 해당 권한을 승인된 역할 ARN과 대상 AWS 서비스로 제한하십시오. Lambda 서비스는 신뢰 정책에 따라 실행 역할을 수임합니다. 함수를 배포하는 사람은 자신의 세션에 함수 실행 권한을 가질 필요가 없습니다. 배포 검토에 승인된 실행 역할 ARN과 수신 서비스를 포함하십시오.

:::exam-lens 각 전달 단계마다 보안 주체를 추적하십시오
누가 역할을 수임할 수 있는지, AWS가 어떤 세션을 생성하는지, 그 세션이 무엇을 할 수 있는지 확인하십시오. 타사 위임에서는 신뢰 측에서 예상 external ID를 확인하십시오. 서비스 배포에서는 배포자가 전달할 수 있는 역할과 이를 사용할 서비스를 식별하십시오.
:::

## 호출자와 대상을 함께 검토하십시오

리허설 동안 소스 계정 운영자는 역할 전환을 시도하기 전에 활성 자격 증명을 확인합니다. 대상 팀은 신뢰 정책을 소유하며 호출자 ARN을 확인합니다. 역할 수임 호출에서 반환된 ARN을 기록한 뒤, 역할 수임이 구성된 승인된 학습 프로필로 별도의 읽기 전용 대상 점검을 실행하십시오. 반환된 역할 ARN은 신뢰 경로가 작동했음을 입증합니다. 객체 읽기는 해당 객체에 대한 후속 AWS API 권한 부여를 입증합니다. 두 결과를 독립적으로 검토하십시오.

대상이 한 번도 승인하지 않은 역할로 두 번째 리허설을 예약하십시오. 예상 결과는 역할 수임 실패입니다. 예상된 거부를 성공한 테스트 및 배포 결정과 함께 보존하십시오. 외부 공급업체가 새 AWS 역할로 교체하면 승인 프로세스를 통해 신뢰 조건을 업데이트하고 두 테스트를 모두 반복하십시오. 계약이 끝나면 신뢰 항목을 제거하고 공급업체에 부여된 기존 리소스 정책 권한도 검토하십시오. 역할 신뢰만 변경하면 다른 승인된 액세스 경로가 검토되지 않은 채 남습니다.
