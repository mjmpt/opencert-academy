---
id: saa-l-1.1c
exam: saa-c03
exam_version: "exam guide revision 1.1 (2026-10-29)"
objective_ids: [saa-1.1]
lang: ko
title: "다중 계정 보안: Organizations, SCP, Control Tower, Identity Center 및 페더레이션"
summary: "계정 가드레일과 사용자 액세스를 분리하고 AWS Organizations 계층을 따라 상속된 제어를 확인합니다."
origin: ai-draft
sources:
  - url: https://docs.aws.amazon.com/organizations/latest/userguide/orgs_manage_policies_scps.html
    title: "AWS Organizations service control policies"
    checked: 2026-12-23
    expect: ["management account", "service control policies"]
  - url: https://docs.aws.amazon.com/organizations/latest/userguide/orgs_manage_policies_rcps.html
    title: "AWS Organizations resource control policies"
    checked: 2026-12-23
    expect: ["maximum available permissions", "never grants permissions"]
  - url: https://docs.aws.amazon.com/controltower/latest/userguide/how-controls-work.html
    title: "How AWS Control Tower controls work"
    checked: 2026-12-23
    expect: ["detective", "proactive", "cloudformation hooks"]
  - url: https://docs.aws.amazon.com/singlesignon/latest/userguide/permissionsetsconcept.html
    title: "Manage AWS accounts with IAM Identity Center permission sets"
    checked: 2026-12-23
    expect: ["permission set", "collection"]
  - url: https://docs.aws.amazon.com/cli/latest/reference/organizations/list-policies-for-target.html
    title: "AWS CLI reference: list-policies-for-target"
    checked: 2026-12-23
    expect: ["attached directly", "service_control_policy"]
review:
  expert: { by: "", date: "" }
  second: { by: "", date: "" }
status: draft
---

:::brief 인수한 두 AWS 계정이 운영 가드레일을 따라야 합니다
한 회사가 두 AWS 계정을 사용하는 서비스를 인수했습니다. 운영 리소스는 기존 로깅 및 액세스 설계에 편입되어야 합니다. 개발자에게는 전용 샌드박스에서 더 넓은 실험 권한이 필요합니다. 감사자는 제한이 조직 단위(OU)에서 상속되었는지, 올바른 엔지니어가 계정 액세스 권한을 갖는지, 배포가 차단되었는지 아니면 단순히 표시만 되었는지 어떻게 알 수 있는지 묻습니다.
:::

## 계정 경계와 책임을 정의하십시오

AWS Organizations는 계정을 조직 단위(OU)로 그룹화합니다. 운영 및 샌드박스처럼 공통 요구 사항을 기준으로 그룹화를 시작하십시오. 계정은 리소스 소유권을 분리하고 많은 서비스 할당량 및 권한의 경계를 만듭니다. OU는 공통 정책 관리를 위해 계정을 묶습니다. 조직에 별도의 운영자와 더 강한 분리가 필요하면 로그 보관 및 감사 같은 책임을 별도 계정으로 유지하십시오. 계정 생성, 정책 변경 및 위임 관리가 어디에서 이루어지는지 결정하십시오.

관리형 랜딩 존 설정과 반복 가능한 계정 등록이 필요하면 AWS Control Tower를 사용하십시오. Account Factory는 표준화된 계정 프로비저닝을 지원합니다. 팀이 계정을 받기 전에 어떤 기본 리소스, 승인된 역할 및 로깅 설정이 있어야 하는지 정의하십시오. 기존 계정을 등록할 때는 기존 리소스와 구성을 랜딩 존 요구 사항과 비교해 호환성을 확인하십시오. 이동하기 전에 정확한 OU와 가드레일을 기록하십시오. 일부 애플리케이션은 한 OU에서는 허용되지만 다른 OU에서는 제한되는 권한에 의존하므로 먼저 문서화된 경로를 테스트하십시오.

| 질문 | 메커니즘 | 증적 |
|---|---|---|
| 이 멤버 계정의 대상 보안 주체가 최대로 시도할 수 있는 작업은 무엇인가? | Service control policy | 직접 및 상속된 SCP와 의도한 보안 주체로 검증된 요청 |
| 조직 내 대상 리소스에서 가능한 권한은 무엇인가? | Resource control policy | 지원 서비스 범위와 리소스 측 가드레일 |
| 할당된 역할로 계정 세션을 시작할 수 있는 직원은 누구인가? | IAM Identity Center permission set 및 할당 | 그룹 멤버십, 계정 할당 및 예상된 로그인 성공 |
| 템플릿으로 프로비저닝된 지원 리소스가 생성 전에 기준선을 통과할 수 있는가? | Control Tower 사전 예방적 제어 | 테스트된 템플릿의 CloudFormation 프로비저닝 결과 |
| 이미 배포된 리소스가 규칙을 준수하는가? | 탐지 제어 | 기록된 대응 소유자가 있는 결과 또는 규정 준수 결과 |

## 가드레일과 실제 권한 부여를 분리하십시오

SCP는 멤버 계정에서 영향받는 보안 주체의 최대 가능 권한을 제한합니다. 해당 권한을 부여하지는 않습니다. 예를 들어 Identity Center permission set은 EC2 인스턴스 설명 권한을 제공할 수 있지만, OU 정책은 승인된 배포 설계 밖의 작업을 제한할 수 있습니다. Organizations 관리 계정의 사용자와 역할은 SCP의 영향을 받지 않습니다. 가드레일을 테스트할 때는 멤버 계정의 신중하게 범위가 지정된 연습 자격 증명을 사용하고, 관리 계정은 필요한 조직 작업용으로 유지하십시오.

RCP는 조직 내 지원 리소스에서 사용 가능한 최대 권한을 설정합니다. RCP는 액세스의 리소스 측을 위한 별도의 정책 유형입니다. 의존하기 전에 현재 지원 서비스 목록을 확인하십시오. RCP 자체는 엔지니어에게 액세스 권한을 부여하지 않습니다. 리소스 권한 부여 변경 사항은 권한을 부여하는 IAM 정책 및 적용 가능한 계정 수준 제어와 함께 검토하십시오. 넓은 리소스 범위를 가진 복사된 정책은 원래 변경 티켓에 없는 애플리케이션에 영향을 줄 수 있습니다. 샌드박스 OU에서 시작해 승인된 애플리케이션 경로와 거부된 요청을 테스트하십시오.

IAM Identity Center permission set은 할당된 AWS 계정 액세스를 위한 재사용 가능한 정책 모음입니다. 관련 permission set으로 특정 업무 그룹을 의도한 계정에 할당하십시오. 인수 건에서는 운영 팀의 예상 운영 읽기 액세스를 샌드박스 배포와 별도로 부여하십시오. 단일 로그인 성공은 자격 증명 공급자가 사용자를 승인했다는 점만 입증합니다. 할당된 세션이 의도한 계정에서 사용 가능하며 다른 계정은 할당 밖에 있는지 확인하십시오. 승인된 로그인 절차에 맞춰 자격 증명 공급자의 그룹 동기화와 MFA 상태를 점검하십시오.

## 이동 중 직접 및 상속된 정책을 검사하십시오

[Organizations AWS CLI 참조](https://docs.aws.amazon.com/cli/latest/reference/organizations/list-policies-for-target.html#examples)에는 계정에 직접 연결된 SCP를 조회하는 예제가 있습니다. 이 읽기 전용 버전은 예시 멤버 계정 ID를 사용하고 식별자와 이름을 선택합니다. 샌드박스에서 승인된 조직 관리 세션으로 실행하십시오.

```bash
aws organizations list-policies-for-target \
  --target-id 111122223333 --filter SERVICE_CONTROL_POLICY \
  --query 'Policies[].{PolicyId:Id,Name:Name}' --output json
```

직접 목록은 비어 있거나 기본 정책만 포함하면서 더 많은 제한이 상속될 수 있습니다. 계정의 상위 OU와 조직 루트까지의 각 상위 계층을 검사하십시오. OU 또는 루트 ID로 같은 명령을 사용해 해당 수준의 직접 연결을 확인하십시오. 각 정책의 적용 규칙과 조건을 읽으십시오. 연결된 정책 이름만으로는 어떤 작업을 허용하는지 입증할 수 없습니다. 계층, 직접 정책 ID 및 검증된 정확한 작업을 변경 기록에 보존하십시오.

예를 들어 운영 OU는 승인된 리전의 읽기 전용 감사 워크플로를 허용하고 샌드박스 OU는 다른 기준선을 가질 수 있습니다. 인수 계정을 이동할 때 어떤 상위 정책이 변경되는지 검사한 뒤, 해당 계정에서 승인된 합성 배포나 읽기로 결과를 확인하십시오. 사용자가 사용한 permission set을 요청 기록의 역할 세션 자격 증명과 비교하십시오. 작업이 거부되면 IAM 권한 문장과 적용 가능한 조직 정책 참조를 모두 검토 기록에 남기십시오. 멤버 계정 SCP 적용 여부를 판단하기 위해 관리 계정에서의 재현에 의존하지 마십시오.

## 보증 요구 사항에 맞는 Control Tower 동작을 선택하십시오

예방적 제어는 선택한 작업을 제한합니다. 탐지 제어는 구성이 규칙을 위반하는 배포된 리소스를 식별해 팀이 조사할 증적을 제공할 수 있습니다. 사전 예방적 제어는 CloudFormation 프로비저닝 전에 지원 리소스 선언을 검사할 수 있습니다. 선택한 특정 제어의 구현 방식과 대상 계정 및 리전을 확인하십시오. 엔지니어가 다른 경로로 리소스를 생성하는 경우 CloudFormation용 사전 예방적 제어 자체로는 해당 배포 경로를 검증하지 못합니다.

계정의 첫 운영 배포를 기록하고 예상 중앙 로깅 대상이 레코드를 수신하는지 확인하십시오. 탐지 결과에 대응할 소유자와 임시 예외를 승인할 소유자를 지정하십시오. 등록 또는 OU 이동으로 필요한 권한이 예기치 않게 바뀐 경우 계정을 이전 승인 상태로 되돌리는 방법을 리허설하십시오. 올바른 레이블이 붙은 계정이라도 드리프트나 누락된 그룹 할당이 있을 수 있습니다. 관찰된 애플리케이션 동작과 계정 제어로 티켓을 종료하십시오.

:::exam-lens 권한 부여와 조직 제한을 찾으십시오
Organizations는 계층 구조를 제공합니다. SCP와 RCP는 지원 범위 내에서 제한을 설정하고, Identity Center는 사용자와 그룹을 permission set에 할당하며, Control Tower는 랜딩 존 제어를 제공합니다. 결과 액세스를 판단하기 전에 상속된 정책 경로와 실제 계정 세션을 확인하십시오.
:::

## 이동을 변경 사항으로 기록하십시오

이동 전에 계정 인벤토리를 확보하고 두 OU 경로의 정책 연결을 기록하십시오. 워크로드 소유자에게 읽기 전용 운영 점검과 적절한 테스트 계정의 일반 테스트 배포를 실행하도록 요청하십시오. 애플리케이션 소유자는 다른 계정이 같은 경로를 따르기 전에 새 가드레일로 인한 실패를 식별할 수 있습니다.
