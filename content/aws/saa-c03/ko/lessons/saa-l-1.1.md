---
id: saa-l-1.1
exam: saa-c03
exam_version: "exam guide revision 1.1 (2026-10-29)"
objective_ids: [saa-1.1]
lang: ko
title: "AWS 리소스에 대한 보안 액세스: IAM 자격 증명, 정책 및 평가 로직"
summary: "최소 권한 AWS 역할을 설계하고, 자격 증명 정책을 검증하며, 허용된 작업과 거부된 작업을 모두 확인합니다."
origin: ai-draft
sources:
  - url: https://docs.aws.amazon.com/IAM/latest/UserGuide/best-practices.html
    title: "Security best practices in IAM"
    checked: 2026-12-23
    expect: ["temporary credentials", "least-privilege"]
  - url: https://docs.aws.amazon.com/IAM/latest/UserGuide/reference_policies_evaluation-logic.html
    title: "IAM policy evaluation logic"
    checked: 2026-12-23
    expect: ["explicit deny", "permissions boundary"]
  - url: https://docs.aws.amazon.com/IAM/latest/UserGuide/access_policies_testing-policies.html
    title: "IAM policy testing with the IAM policy simulator"
    checked: 2026-12-23
    expect: ["policy simulator", "live aws environment"]
  - url: https://docs.aws.amazon.com/AmazonS3/latest/userguide/example-policies-s3.html
    title: "Identity-based policy examples for Amazon S3"
    checked: 2026-12-23
    expect: ["s3:getobject", "s3:listbucket"]
  - url: https://docs.aws.amazon.com/cli/latest/userguide/cli_accessanalyzer_code_examples.html
    title: "IAM Access Analyzer examples using AWS CLI"
    checked: 2026-12-23
    expect: ["validate-policy", "policy-document"]
review:
  expert: { by: "", date: "" }
  second: { by: "", date: "" }
status: draft
---

:::brief 감사에서 재무 보고서를 다운로드할 수 있는 대상을 묻습니다
한 미디어 회사가 개발자 노트북에서 영구 AWS 자격 증명을 발견했고, 레거시 액세스의 명확한 소유자도 없었습니다. 재무 팀은 조정 작업 러너에 승인된 보고서에 대한 읽기 액세스를 부여하고 나머지 데이터는 제한된 상태로 두도록 요청합니다. 또한 직원들이 임시 세션을 사용하고 있으며 새 워크로드에는 지원 티켓에 기록된 권한만 부여된다는 점을 입증해야 합니다.
:::

## 권한을 작성하기 전에 자격 증명을 선택하십시오

AWS 계정 루트 사용자는 루트 사용자가 필요한 계정 수준 작업에만 사용하십시오. 로그인을 보호하고, MFA를 필수로 설정하며, 모든 루트 액세스 키를 삭제하십시오. 계정에 대한 승인된 복구 절차를 유지하십시오. 멤버 계정의 루트 액세스를 중앙에서 관리하는 조직에서는 멤버 루트 자격 증명과 권한 있는 작업에 대한 조직의 접근 방식을 점검하십시오. 일상적인 관리는 식별 가능한 세션과 로깅이 포함된 별도의 관리 역할에 맡기십시오.

AWS에 접근하는 직원에게는 IAM Identity Center 같은 페더레이션을 사용하십시오. 직원은 구성된 자격 증명 공급자를 통해 로그인하고 승인된 액세스 권한이 있는 임시 세션을 발급받습니다. 구성된 로그인 흐름에 MFA를 연결하고 전용 테스트 자격 증명으로 검증하십시오. IAM 사용자는 영구 자격 증명이며 문서화된 레거시 도구에 필요할 수 있지만, 필요한 모든 자격 증명에 최소 권한과 소유자가 검토한 계획을 적용하십시오. IAM 그룹은 권한을 할당하기 위해 IAM 사용자를 묶는 단위입니다. 그룹 자체는 리소스 정책의 보안 주체가 될 수 없습니다.

워크로드는 실행 중인 컴퓨팅 서비스가 지원하는 IAM 역할을 통해 권한을 받습니다. 역할에는 누가 또는 무엇이 역할을 수임할 수 있는지 결정하는 신뢰 정책과, 생성된 세션이 수행할 수 있는 작업을 결정하는 권한 정책이 있습니다. 각자가 필요한 권한만 갖도록 애플리케이션 역할을 배포하는 사람과 분리하십시오. 재무 티켓에서 조정 작업은 저장된 보고서를 읽어야 합니다. 배포 담당자는 보고서 읽기 권한을 유지하지 않고도 별도의 빌드 및 배포 권한이 필요할 수 있습니다.

## 구체적인 요청에 정책 평가를 적용하십시오

| 정책 | 목적 | 확인할 질문 |
|---|---|---|
| 자격 증명 기반 정책 | 사용자, 그룹 또는 역할에 선택한 권한을 부여 | 요청된 작업이 정확한 리소스에 대해 허용되는가? |
| 리소스 기반 정책 | 지원되는 리소스에 접근할 수 있는 보안 주체를 제어 | 리소스가 의도한 자격 증명 또는 계정을 신뢰하는가? |
| Permissions boundary | 사용자 또는 역할이 받을 수 있는 자격 증명 기반 권한을 제한 | 위임된 자격 증명이 승인된 권한 집합으로 제한되는가? |
| Service control policy | 조직 내 대상 계정의 최대 권한 경계를 설정 | 가드레일이 해당 멤버 계정의 활동을 허용하는가? |
| Resource control policy | 조직 내 대상 리소스에서 사용할 수 있는 권한을 설정 | 리소스 측 가드레일이 요청된 리소스 작업을 허용하는가? |
| 세션 정책 | 임시 세션의 권한을 제한 | 작업이 현재 세션 범위에 맞는가? |

정확한 요청부터 시작하십시오. 보안 주체, 작업, 리소스 및 정책에서 사용하는 모든 조건 값을 기록하십시오. 요청은 기본적으로 권한이 없습니다. 적용 가능한 명시적 거부는 허용보다 우선합니다. 자격 증명 정책으로 허용된 자격 증명의 경우, 해당 정책과 함께 permissions boundary 및 적용 가능한 조직 제어도 함께 평가하십시오. 실제 구성에서는 리소스 정책이나 교차 계정 신뢰, 서비스별 권한 부여 요구 사항도 결과에 영향을 줄 수 있습니다. 작은 실습을 전체 AWS 정책 시뮬레이터처럼 취급하지 말고, 해당 보안 주체와 리소스에 어떤 정책이 적용되는지 평가 문서를 확인하십시오.

역할 생성을 위임할 때는 해당되는 경우 승인된 permissions boundary를 필수로 요구하고, 경계나 신뢰 관계를 변경할 수 있는 대상을 제한하십시오. Permissions boundary 자체는 어떤 권한도 부여하지 않습니다. 역할에 새 데이터 경로가 필요하면 예상 워크로드에 맞춰 권한 요청을 검토하고 이전의 정상 작동 정책 버전을 보존하십시오. 그룹 전체에 광범위한 관리형 정책을 적용하기 전에 고객 관리형 정책의 재사용성과 범위를 평가하십시오.

## 벤더의 S3 정책 예제를 조정하십시오

[Amazon S3 자격 증명 기반 정책 예제](https://docs.aws.amazon.com/AmazonS3/latest/userguide/example-policies-s3.html)는 접두사로 제한된 객체 권한을 보여 줍니다. 이 조정 예제는 승인된 학습 접두사 내에서 알려진 키의 객체를 가져오는 작업 러너를 위한 것입니다. 연습 디렉터리에 `reports-read.json`으로 저장하십시오. 버킷 이름은 예시용입니다. S3 버킷 나열은 버킷 ARN과 `s3:ListBucket` 작업을 사용합니다. 반면 알려진 객체 읽기는 `s3:GetObject`와 객체 ARN을 사용합니다. 러너의 티켓은 별도의 나열 작업 없이 객체 읽기만 요구합니다.

```json
{
  "Version": "2012-10-17",
  "Statement": [
    {
      "Sid": "ReadApprovedReports",
      "Effect": "Allow",
      "Action": "s3:GetObject",
      "Resource": "arn:aws:s3:::finance-training/approved/*"
    }
  ]
}
```

[AWS CLI 정책 검증 예제](https://docs.aws.amazon.com/cli/latest/userguide/cli_accessanalyzer_code_examples.html)는 IAM Access Analyzer의 `validate-policy` 명령을 사용합니다. 이 예제는 역할의 권한을 대상으로 하므로 `IDENTITY_POLICY`를 명시적으로 선택합니다. 샌드박스에서 승인된 AWS CLI v2 자격 증명으로 실행하십시오. 이 명령은 로컬 문서를 분석하며, 정책을 연결하거나 권한을 부여하지 않습니다.

```bash
aws accessanalyzer validate-policy --region eu-west-1 \
  --policy-type IDENTITY_POLICY --policy-document file://reports-read.json
```

검증 결과를 살펴보고 허용된 작업과 ARN을 작업 티켓과 비교하십시오. 검증은 IAM 정책 문법과 모범 사례에 따라 문서를 확인합니다. 결과가 배포된 계정의 모든 정책과 액세스 조건을 대변하지 않으므로 실제 액세스는 별도로 확인하십시오. 합성 보고서가 있는 샌드박스에서 학습 역할을 수임하고 `approved/`의 알려진 객체를 읽으십시오. 다른 테스트 접두사의 알려진 객체도 시도하여 액세스가 거부되는지 확인하십시오. 쓰기 작업이 허용된 작업 범위 밖에 있는지도 확인하십시오. 승인된 읽기가 실패하면 정확한 보안 주체와 요청 컨텍스트, 역할 권한 및 버킷 제어를 점검하십시오. 보고서 내용을 노출하지 않고 관찰 결과를 기록하십시오.

작업의 권한 증적을 최신 상태로 유지하십시오. 역할 소유자는 승인된 작업 목록을 검토하고 작업이 변경되면 불필요한 권한을 제거합니다. IAM Access Analyzer 결과, CloudTrail 활동 및 마지막 액세스 데이터를 검토에 활용할 수 있습니다. 주기적 복구처럼 드물게 실행되는 작업도 있습니다. 겉보기에 사용하지 않는 권한을 안전하게 제거할 수 있는지 결정하기 전에 담당 팀과 해당 사용 사례를 확인하십시오. 검토 시 일상 운영에 필요한 액세스와 별도 워크플로로 관리되는 비상 액세스를 구분하십시오.

:::exam-lens 정책 유형을 액세스 결정과 연결하십시오
행위자와 정확한 요청을 식별하십시오. 신뢰 정책은 누가 역할을 수임할 수 있는지 제어합니다. 자격 증명 정책이나 리소스 정책이 권한을 제공하며, 해당되는 경우 경계와 조직 제어가 범위를 제한합니다. 검증된 최소 권한 설계에는 예상된 액세스의 성공과 범위 밖 작업이 거부되었다는 증적이 모두 포함됩니다.
:::

## 워크로드나 경로가 바뀌면 다시 테스트하십시오

워크로드가 실제로 사용할 것과 동일한 역할로 정책 점검을 실행하십시오. 관리 프로필로 명령을 실행하는 개발자는 다른 권한 집합을 사용하므로 배포를 검증할 수 없습니다. 같은 학습 버킷에 두 개의 객체를 준비하십시오. 하나는 승인된 접두사 안에, 다른 하나는 그 옆 접두사에 두십시오. 허용된 읽기는 승인된 객체를 반환해야 합니다. 인접 읽기는 권한 부여 오류를 반환해야 합니다. 각 테스트의 역할 ARN, 버킷 및 객체 키를 기록하십시오. 객체 내용은 티켓에 남기지 마십시오.

변경 소유자는 이어서 흔한 후속 요청을 검토할 수 있습니다. 워크로드가 날짜 접두사를 사용해 보고서를 찾아야 하는 경우입니다. 승인된 버킷에 `s3:ListBucket`을 추가하는 것은 객체 ARN에 `s3:GetObject`를 추가하는 것과 별개의 변경입니다. 의도한 접두사 필터를 평가하고 다음 테스트에 인접 접두사 나열 시도를 포함하십시오. 테스트 내내 이전에 배포된 읽기 경로의 권한은 유지하십시오.
