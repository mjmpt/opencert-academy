---
id: saa-l-1.2c
exam: saa-c03
exam_version: "exam guide revision 1.1 (2026-10-29)"
objective_ids: [saa-1.2]
lang: ko
title: "위협 탐지 및 거버넌스: GuardDuty, Macie, Inspector, Security Hub CSPM, Config 및 CloudTrail"
summary: "각 AWS 보안 서비스를 생성하는 증적과 연결하고 학습용 탐지 결과로 탐지에서 검토까지의 워크플로를 검증합니다."
origin: ai-draft
sources:
  - url: https://docs.aws.amazon.com/guardduty/latest/ug/what-is-guardduty.html
    title: "What is Amazon GuardDuty?"
    checked: 2026-12-23
    expect: ["foundational data sources", "findings"]
  - url: https://docs.aws.amazon.com/cli/latest/userguide/cli_guardduty_code_examples.html
    title: "GuardDuty examples using AWS CLI"
    checked: 2026-12-23
    expect: ["get-findings", "detector-id"]
  - url: https://docs.aws.amazon.com/inspector/latest/user/what-is-inspector.html
    title: "What is Amazon Inspector?"
    checked: 2026-12-23
    expect: ["amazon ec2", "amazon ecr", "lambda"]
  - url: https://docs.aws.amazon.com/macie/latest/user/what-is-macie.html
    title: "What is Amazon Macie?"
    checked: 2026-12-23
    expect: ["sensitive data", "amazon s3"]
  - url: https://docs.aws.amazon.com/securityhub/latest/userguide/what-is-securityhub.html
    title: "Introduction to AWS Security Hub CSPM"
    checked: 2026-12-23
    expect: ["security hub cspm", "aggregation"]
  - url: https://docs.aws.amazon.com/config/latest/developerguide/WhatIsConfig.html
    title: "What is AWS Config?"
    checked: 2026-12-23
    expect: ["configuration", "compliance"]
  - url: https://docs.aws.amazon.com/awscloudtrail/latest/userguide/cloudtrail-user-guide.html
    title: "What is AWS CloudTrail?"
    checked: 2026-12-23
    expect: ["cloudtrail", "events"]
review:
  expert: { by: "", date: "" }
  second: { by: "", date: "" }
status: draft
---

:::brief 보안 대기열에 같은 계정에 대한 탐지 결과가 여러 건 있습니다
한 소매업체가 위협 탐지 결과, 이미지 취약점 결과 및 S3 버킷에 민감 데이터가 있다는 보고서를 받았습니다. 감사 팀은 누가 security group을 변경했는지도 묻습니다. 대응 티켓은 각 신호를 생성한 서비스, 영향받는 리소스 소유자 및 문제 해결 검증 방법을 식별해야 합니다.
:::

## 질문에서 증적 소스를 선택하십시오

| 질문 | 서비스 | 증적 |
|---|---|---|
| 위협 조사가 필요한 활동이 있는가? | Amazon GuardDuty | 서비스, 리소스 및 이벤트 컨텍스트가 포함된 위협 탐지 결과 |
| 지원 워크로드에 소프트웨어 취약점이나 의도하지 않은 노출이 있는가? | Amazon Inspector | 지원되는 EC2 인스턴스, ECR 이미지 또는 Lambda 함수의 탐지 결과 |
| S3 환경 어디에 민감 데이터가 있을 수 있는가? | Amazon Macie | 검색 결과 또는 민감 데이터 탐지 결과 |
| 현재 리소스 구성이 승인된 규칙을 충족했는가? | AWS Config | 지원되는 기록 리소스의 구성 및 규정 준수 기록 |
| 기록된 API 또는 계정 요청을 누가 수행했는가? | AWS CloudTrail | 자격 증명, 시간 및 기록된 API 세부 정보가 담긴 이벤트 |
| 구성된 탐지 결과와 보안 제어를 한곳에서 검토하려면? | AWS Security Hub CSPM | 구성된 계정과 리전의 중앙 탐지 결과 및 제어 결과 |

GuardDuty는 CloudTrail 관리 이벤트, EC2와 연결된 VPC 흐름 로그 및 DNS 로그 같은 기본 데이터 소스를 사용합니다. 보호 플랜으로 다른 관련 소스의 범위를 추가할 수 있습니다. 팀이 지원하는 계정과 리전의 활성화 및 범위를 확인하십시오. 탐지 결과는 방어자가 검토할 컨텍스트가 있는 신호입니다. 그 자체로 비즈니스 영향이나 올바른 해결 방법을 입증하지는 않습니다. 인시던트 조치를 결정하기 전에 탐지 결과 타임스탬프를 승인된 변경 사항, 영향받는 계정 및 관련 역할 세션과 비교하십시오.

Inspector는 지원 워크로드를 스캔해 범위 내 소프트웨어 문제나 노출을 보고합니다. 취약한 이미지 대응 시에는 실제로 배포된 digest를 확인하고, 적절한 최신 베이스에서 다시 빌드한 뒤 새 배포 digest와 재스캔 상태를 확인해야 합니다. 레지스트리의 이미지 태그만 수정해도 이전 레이어를 실행 중인 작업은 교체되지 않습니다. 문서화된 문제에 실질적인 수정 방법이 없으면 조직의 검토 프로세스로 보내고 보고 서비스와 별도로 영향받는 워크로드를 기록하십시오.

Macie는 자동 검색이나 구성된 검색 작업을 사용해 S3의 민감 데이터를 찾을 수 있습니다. 검색 범위와 샘플링 적용 여부를 확인하십시오. 학습에는 합성 데이터를 사용하고 탐지 결과가 액세스 제어된 검토 대기열로 전달되는지 확인하십시오. 조사 메모에 실제 개인 데이터를 포함하지 마십시오. 검색 결과는 어떤 보안 주체가 접근 권한을 갖는지, 버킷·분류·보존 소유자가 객체를 안전하게 찾을 수 있는지 점검하는 계기가 됩니다. 관련된 각 데이터셋을 어떤 비즈니스 그룹이 보아야 하는지 자체적으로 결정하지는 않습니다.

## 원본 계정과 리전에서 학습용 탐지 결과를 가져오십시오

[AWS CLI GuardDuty 예제](https://docs.aws.amazon.com/cli/latest/userguide/cli_guardduty_code_examples.html)는 기존 탐지 결과의 세부 정보를 조회합니다. 이 조정 예제는 ID, 범주, 심각도 및 마지막 업데이트만 표시합니다. 샌드박스에 기존 탐지기와 승인된 학습용 탐지 결과가 있다고 가정합니다. 올바른 리전에서 해당 샌드박스의 탐지기 ID와 탐지 결과 ID로 교체하십시오. 이 명령은 탐지 결과를 읽기만 하며 상태는 변경하지 않습니다.

```bash
detector_id='11111111111111111111111111111111'
finding_id='22222222222222222222222222222222'
aws guardduty get-findings --region eu-west-1 \
  --detector-id "$detector_id" --finding-ids "$finding_id" \
  --query 'Findings[].{Id:Id,Type:Type,Severity:Severity,UpdatedAt:UpdatedAt}' \
  --output json
```

원본 서비스, 탐지 결과 ID, 소유 계정, 리전 및 타임스탬프를 기록하십시오. 통합이 활성화되어 있으면 중앙 시스템의 사본과 비교하십시오. 검토 워크플로가 예상 탐지 결과에 대해 하나의 인시던트를 생성하고 다시 수신할 때 같은 인시던트에 업데이트를 기록하는지 확인하십시오. 반복 이벤트는 기존 탐지 결과의 이후 상태일 수 있습니다. 원본 식별자를 사용해 적절히 중복 제거하고 같은 리소스에 영향을 주는 별도 이벤트를 구분할 충분한 컨텍스트를 유지하십시오.

티켓에 소유자가 배정되는 방식을 테스트하십시오. 예를 들어 ECR 탐지 결과는 애플리케이션 배포 소유자에게, 데이터 분류 탐지 결과는 데이터 소유자와 클라우드 보안 팀에 전달됩니다. 공유된 심각한 탐지 결과는 합의된 인시던트 워크플로에 신속히 도달해야 합니다. 해결 시 소유자가 수집해야 할 증적(예: 새 배포 식별자와 유효한 재스캔, 또는 수정된 액세스 정책과 의도한 클라이언트 검증)을 기록하십시오. 티켓 배정과 복구 입증은 별개의 단계입니다.

## 변경 사항, 현재 상태 및 정책 기대치를 비교하십시오

security group을 수정한 기록된 활동을 식별하고 자격 증명과 시간을 확인하려면 CloudTrail을 사용하십시오. 변경 전후의 지원 리소스 구성과 예상 규칙 준수 확인에는 AWS Config를 사용하십시오. 기록 및 전송 설정을 점검하십시오. 일부 객체 수준 작업은 데이터 이벤트 수집이 필요하므로 특정 데이터 액세스가 추적에 포함되어야 한다고 가정하기 전에 관련 이벤트 범위를 확인하십시오. 이벤트가 없으면 기록 설정과 전송 상태로 사용 가능한 증적을 평가하십시오.

Security Hub CSPM은 구성된 보안 표준을 평가하고 지원 서비스 및 활성화된 계정과 리전의 탐지 결과를 집계할 수 있습니다. 중앙 검토는 소유자 배정을 단순화하지만 세부 확인에는 원본 탐지 서비스가 여전히 유용합니다. 조직 전체 범위를 보고하기 전에 멤버 계정과 리전을 예상 인벤토리와 비교하고 원본 서비스가 비활성화되었거나 미구성된 경우를 평가하십시오. 각 주요 범위 구간에서 합성 탐지 결과를 샘플링하고 구성된 통합을 통한 전파를 확인하십시오. 알림과 인시던트 제목에 민감한 개인 데이터가 없는지도 확인하십시오.

:::exam-lens 필요한 증적으로 서비스를 선택하십시오
위협 탐지에는 GuardDuty, 지원 워크로드 탐지 결과에는 Inspector, S3 민감 데이터에는 Macie, 기록된 구성에는 Config, 기록된 활동에는 CloudTrail을 사용하십시오. 구성된 제어와 집계된 탐지 결과 검토에는 Security Hub CSPM을 사용하십시오. 어떤 계정, 리전 및 보호 플랜이 증적을 생성했는지 확인하십시오.
:::

## 증적과 소유권을 포함해 탐지 결과를 인계하십시오

대응자는 탐지 결과 ARN, 탐지기 리전, 원본 계정, 유형, 리소스 및 이벤트 창을 기록해야 합니다. 원본 워크로드 식별자는 제한된 인시던트 기록에 보관하십시오. 리허설에는 승인된 테스트 탐지 결과를 사용하십시오. 원격 분석을 보존할 소유자와 예상 워크로드 동작을 확인할 애플리케이션 소유자를 지정하십시오. 두 사람은 탐지 창과 배포 일정을 비교해 리소스 활동이 예상된 것이었는지 판단할 수 있습니다.

같은 시간대에 인접 워크로드에서 예약된 security group 변경이 발생했다고 가정하십시오. CloudTrail에서 관련 API 이벤트를 가져와 리소스 ID 및 타임스탬프를 GuardDuty 리소스와 비교하십시오. 그런 다음 AWS Config 기록에서 당시 security group 상태를 조회하십시오. 이를 통해 변경이 같은 워크로드와 관련되었는지 확인할 수 있습니다. 연결할 수 없으면 낮은 신뢰도의 관찰 사항으로 타임라인에 남기고 그 증적만으로 사례를 종결하지 마십시오.

보안 팀 대기열과 영향받는 계정 모두에서 종결을 검토하십시오. 완료된 티켓에는 해결 상태, 후속 점검 증적 및 남은 경고를 조사할 명시적 소유자가 포함되어야 합니다.
