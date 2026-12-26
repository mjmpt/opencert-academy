---
id: awsdop-l-015
exam: aws-devops-pro
exam_version: DOP-C02
objective_ids:
- awsdop-2-3
lang: ko
title: 관리형 플릿 전체의 인벤토리와 원하는 상태
summary: Systems Manager Inventory와 State Manager를 사용해 플릿 구성을 파악하고 승인된 설정을 유지합니다.
origin: ai-draft
sources:
- url: https://docs.aws.amazon.com/aws-certification/latest/devops-engineer-professional-02/devops-engineer-professional-02-domain2.html
  title: 'Content Domain 2: Configuration Management and IaC'
  checked: '2026-12-13'
  expect:
  - Automating system inventory, configuration, and patch management
- url: https://docs.aws.amazon.com/systems-manager/latest/userguide/systems-manager-inventory.html
  title: AWS Systems Manager Inventory
  checked: '2026-12-13'
  expect:
  - The shortest collection interval is every 30 minutes
- url: https://docs.aws.amazon.com/systems-manager/latest/userguide/systems-manager-state.html
  title: AWS Systems Manager State Manager
  checked: '2026-12-13'
  expect:
  - State Manager is a secure and scalable configuration management service
- url: https://docs.aws.amazon.com/systems-manager/latest/userguide/patch-manager.html
  title: AWS Systems Manager Patch Manager
  checked: '2026-12-13'
  expect:
  - Using patch policies is the recommended method for configuring your patching operations
review:
  expert:
    by: ''
    date: ''
  second:
    by: ''
    date: ''
status: draft
---

:::brief 시나리오
지역 의료 소프트웨어 제공업체는 개발, 스테이징, 프로덕션 계정 전반에 280개의 EC2 인스턴스를 운영합니다. 분기별 감사에서 에이전트 버전이 일관되지 않고, 일부 호스트에는 엔드포인트 보호 기능이 없으며, 변경 기간이 지난 뒤 며칠이 지나서야 패치 기록이 도착하는 문제가 발견됩니다. 운영자는 현재 점프 호스트에서 별도의 셸 스크립트를 실행합니다. 플랫폼 팀은 광범위한 대화형 액세스 권한을 부여하지 않고도 노드를 인벤토리화하고 승인된 구성을 유지할 수 있는, 반복 가능하고 중앙에서 확인 가능한 방법이 필요합니다.
:::

## 알아야 할 내용

### 가시성을 확보한 다음 적용

대규모 자동화는 플릿에 대한 신뢰할 수 있는 설명에서 시작됩니다. AWS Systems Manager Inventory는 설치된 애플리케이션, AWS 구성 요소, 네트워크 설정, 서비스, 태그, Windows 업데이트를 비롯해 관리형 노드의 메타데이터를 수집합니다. 이를 통해 승인된 에이전트 버전을 사용하는 노드가 어디인지와 같은 질문에 답할 수 있습니다. Inventory는 애플리케이션 데이터를 검색하는 스캐너나 애플리케이션 상태 모니터링을 대체하는 기능이 아닙니다. 출력은 운영 메타데이터로 취급하고 정책에 중요한 필드를 정합니다.

Inventory 데이터의 대상은 모든 관리형 노드, 선택한 노드 또는 태그 그룹으로 지정할 수 있습니다. 리소스 데이터 동기화 기능을 사용하면 데이터를 중앙 Amazon S3 버킷에 수집할 수 있으며, 팀은 Athena로 계정과 리전에 걸친 정보를 쿼리할 수 있습니다. 이를 통해 각 인스턴스에 로그인하지 않고도 플릿에 관한 질문에 답할 수 있습니다. Inventory 수집은 즉시 이뤄지지 않습니다. 문서에 명시된 최단 간격은 30분마다이며, 보고까지 추가로 몇 분이 걸릴 수 있습니다. Inventory 뷰에서 분 단위 탐지가 가능하다고 약속하지 마세요.

### State Manager로 구성 유지

Systems Manager State Manager는 원하는 구성을 리소스와 연결하고 평가 일정을 지정합니다. 연결의 대상은 태그, 리소스 그룹, 노드 ID 또는 계정과 리전의 모든 관리형 노드로 지정할 수 있습니다. 시작 시 소프트웨어를 설치하거나, 일정에 따라 스크립트를 실행하거나, 서비스를 계속 실행되도록 유지할 수 있습니다. 연결은 무엇이 참이어야 하는지를 설명하고, 문서는 그 상태를 실현하는 작업을 정의합니다.

연결을 생성하면 일반적으로 첫 실행이 즉시 이뤄집니다. 변경 사항을 정해진 유지 관리 기간까지 기다려야 하는 경우, 다음 cron 간격에만 적용하는 옵션을 선택합니다. State Manager는 rate 표현식과 대부분의 표준 cron 표현식을 지원하지만, 연결의 cron 표현식에서는 월을 지정할 수 없습니다. 일정을 규정 준수 약속의 기준으로 사용하기 전에 일정의 의미를 검증하세요.

State Manager와 Maintenance Windows는 모두 노드 작업을 조정할 수 있습니다. 에이전트가 계속 설치된 상태인지 확인하는 것처럼 지속적인 원하는 상태 준수가 목표라면 State Manager를 선택하세요. 승인된 패치 배포와 같이 지정된 기간에 실행해야 하는 우선순위 높은 작업이 목표라면 Maintenance Window를 선택하세요. 패치 기능은 Patch Manager이며, Quick Setup 패치 정책은 조직 전체에 중앙 집중식 구성을 제공합니다.

### 플릿 전반에 안전하게 확장

플릿 전체에 적용되는 연결은 작은 실수도 크게 확대할 수 있습니다. 환경, 애플리케이션, 유지 관리 그룹을 식별하는 안정적인 태그부터 시작하세요. 카나리 그룹을 프로덕션 전체 대상과 분리하세요. 관리형 노드에 필요한 SSM Agent와 인스턴스 권한이 있는지, 문서가 최소 권한 원칙을 따르는지 확인하세요. 인시던트 검토를 지원하는 출력 대상과 보존 기간을 사용하세요. 명령 상태가 성공했다고 해서 애플리케이션이 정상임이 입증되는 것은 아닙니다.

패치 작업에서는 평가와 설치를 구분하세요. Patch Manager는 누락된 패치를 검색하고 보고하거나, 검색한 뒤 설치할 수 있습니다. 사용자 지정 패치 기준선은 어떤 패치를 승인된 것으로 간주할지 정의합니다. AWS는 패치가 Patch Manager를 통해 제공되기 전에 해당 패치를 테스트하지 않는다고 밝히며, Patch Manager는 주요 운영 체제 버전 업그레이드를 수행하지 않습니다. 따라서 안전한 배포에는 대표성 있는 테스트 그룹, 변경 기간, 애플리케이션 상태 점검, 그리고 패치 작업 자체와 별도로 마련한 롤백 또는 교체 계획이 필요합니다.

### 자동화 프리미티브 선택

어떤 소프트웨어나 구성이 존재하는지 알고 싶다면 Inventory를 사용하세요. 설정을 원하는 상태에 반복적으로 수렴시켜야 한다면 State Manager를 사용하세요. 관리형 노드에서 필요할 때 명령을 실행하려면 Run Command를 사용하세요. 여러 AWS 리소스를 조정하거나 분기와 승인이 필요한 워크플로에는 Automation 런북을 사용하세요. 지원되는 서비스 이벤트를 자동화 대상으로 라우팅하려면 EventBridge를 사용하세요. 이러한 서비스는 함께 사용할 수 있지만 각 서비스의 책임은 서로 다릅니다.

| 필요 사항 | 적합한 메커니즘 | 운영상 경계 |
|---|---|---|
| 설치된 패키지 버전 검색 | Systems Manager Inventory | 메타데이터 수집 간격과 보고 지연이 있음 |
| 에이전트 설치 상태 유지 | State Manager 연결 | 관리형 노드, 대상, 권한 및 문서 검토가 필요함 |
| 승인된 일회성 명령 실행 | Run Command | 그 자체로 지속적인 원하는 상태를 정의하지 않음 |
| 여러 단계의 복구 조정 | Systems Manager Automation | 런북 권한과 실패 분기에 대한 검토가 필요함 |
| 여러 계정과 리전에 패치 적용 | Quick Setup 패치 정책 | 기준선, 기간, 단계적 배포의 담당자를 여전히 정해야 함 |

## 실제 작동 방식

먼저 제공업체는 기존 노드에 `Environment=prod`, `PatchWave=canary`, `Service=claims`와 같은 태그를 지정합니다. 운영자는 관리형 노드 상태와 인스턴스 역할 권한을 확인합니다. 그런 다음 관련 태그에 대해 Inventory를 활성화하고, 관리되는 S3 버킷으로 리소스 데이터 동기화를 구성합니다. Athena 쿼리 또는 Inventory 뷰를 사용해 설치된 에이전트 버전이 승인된 버전보다 오래된 노드를 찾습니다.

팀은 검토된 SSM 문서에 대해 State Manager 연결을 생성합니다. 이 문서는 에이전트 상태를 확인하고, 에이전트가 없거나 오래된 경우에만 설치합니다. 연결은 `PatchWave=canary`을 대상으로 하며 제어된 속도로 실행됩니다. 문서는 명령 출력을 승인된 로깅 대상으로 기록합니다. 팀은 연결 상태를 확인한 다음 자체 모니터링으로 에이전트 상태를 검증합니다. 카나리가 예상대로 동작한 뒤에만 다음 그룹을 대상으로 지정합니다.

패치 작업의 경우 변경 담당자가 승인된 기준선과 Quick Setup 패치 정책을 정의하고, 프로덕션 계정을 명시적으로 포함합니다. 검색 실행을 통해 설치 전에 규정 준수 증거를 생성합니다. 설치는 승인된 기간에 예약하고, 운영 대시보드에서 서비스 수준 오류율과 지연 시간을 감시합니다. 이러한 지표가 악화되면 온콜 운영자는 다음 그룹 배포를 중단하고 서비스 롤백 절차를 따릅니다. 패치 자동화는 노드를 변경하지만, 그로 인한 동작을 비즈니스 서비스가 감당할 수 있는지는 판단하지 않습니다.

유용한 운영 기록에는 연결 식별자, 문서 버전, 대상 표현식, 일정, 실행 상태, 변경 티켓이 포함됩니다. 감사를 위해 규정 준수 뷰와 패치 기준선을 승인한 기록을 보존합니다. 비밀 값이나 전체 인스턴스 상태를 티켓에 복사하지 마세요. 서비스 액세스에는 IAM 역할을 사용하고, 권한 범위는 대상 노드, 문서, 출력 위치로 제한하세요.

:::predict 분기별 플릿 검토에서 여러 관리형 인스턴스에 필수 모니터링 에이전트가 없고 인벤토리 데이터는 플릿 일부에서만 최신 상태입니다. 목표 상태를 광범위하게 적용하기 전에 운영자가 해야 할 일은 무엇인가요?
먼저 어떤 인스턴스가 관리 대상인지 파악하고 인벤토리 공백이 연결 누락, 액세스 문제 또는 보고 지연 중 무엇을 반영하는지 확인합니다. 알려진 인스턴스 전체를 인벤토리 및 준수 기록과 비교한 뒤 대표적인 비프로덕션 그룹에서 State Manager 연결을 테스트합니다. 연결이 의도한 에이전트 버전을 설치하거나 유지하고 실패가 관측되는지 확인합니다. 누락된 기록을 설명하고 실패 인스턴스에 안전하게 대응할 방법을 마련한 후에만 확장합니다.
:::

:::warning 일반적인 실수
- **Inventory를 실시간 원격 측정 데이터로 취급.** 메타데이터 검색에 사용하고 수집 및 보고 지연을 고려하세요.
- **모든 프로덕션 노드를 즉시 대상으로 지정.** 카나리 그룹에서 검증한 다음 명시적인 관문을 두고 범위를 확대하세요.
- **연결이 다음 예약 시점에만 실행된다고 가정.** 기본적으로 생성 시 즉시 실행되므로, 필요하면 지연 동작을 설정하세요.
- **시간이 정해진 모든 작업에 State Manager 사용.** 지정된 기간에 작업을 실행해야 한다면 Maintenance Window를 우선 사용하세요.
- **누락된 패치와 패치 설치를 혼동.** 실행이 검색만 할지 설치도 할지 결정하고, 먼저 기준선을 검토하세요.
- **완료된 명령을 서비스 상태의 증거로 간주.** 애플리케이션 신호를 별도로 확인하고 회귀가 발생하면 배포를 중단하세요.
:::

:::exam-lens 시험 핵심 내용
- Inventory, State Manager, Patch Manager, Run Command, Automation을 각 운영 역할에 맞게 구분합니다.
- 대규모 관리형 노드 플릿을 위한 태그 기반 대상과 단계적 변경을 설계합니다.
- 반복적인 원하는 상태 적용과 예약된 유지 관리 작업의 차이를 설명합니다.
- Inventory는 수집 간격이 있는 메타데이터이며 즉각적인 모니터링이 아님을 인식합니다.
- 안전한 자동화 설계에 권한, 규정 준수 증거, 카나리 관문을 포함합니다.
:::

## 요약

- Inventory는 관리형 노드에 대한 검색 가능한 메타데이터를 제공하며 계정과 리전에 걸쳐 집계할 수 있습니다.
- State Manager 연결은 일정에 따라 선택한 대상에 정의된 구성을 적용합니다.
- Quick Setup 패치 정책은 패치 구성을 중앙 집중화하고, 기준선은 승인된 패치를 정의합니다.
- 대규모 자동화에는 범위가 제한된 대상, 검토된 문서, 최소 권한, 단계적 배포를 사용해야 합니다.
- Systems Manager 명령의 성공 상태와 별도로 애플리케이션 상태를 검증합니다.
