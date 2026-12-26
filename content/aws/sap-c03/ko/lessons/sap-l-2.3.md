---
id: sap-l-2.3
exam: sap-c03
exam_version: exam guide for SAP-C03 (no version number or date shown on the guide pages read)
objective_ids:
- sap-2.3
lang: ko
title: AWS Organizations와 Control Tower 랜딩존을 이용한 다중 계정 거버넌스
summary: AWS Organizations는 SCP 거버넌스 OU 아래 계정을 그룹화합니다. Control Tower는 랜딩존 가드레일과 기준선을 자동화합니다. 예방 제어는 거부하고 탐지 제어는 드리프트를 보고합니다. 계정 벤딩은 로깅, 아이덴티티
  및 태그를 자동으로 적용해야 합니다. 관리 계정은 조직에서 가장 민감한 계정입니다.
origin: ai-draft
sources:
- url: https://docs.aws.amazon.com/organizations/latest/userguide/what-is-aws-organizations.html
  title: AWS Organizations (AWS)
  checked: 2026-12-10
  expect:
  - aws organizations
- url: https://docs.aws.amazon.com/controltower/latest/userguide/welcome.html
  title: AWS Control Tower (AWS)
  checked: 2026-12-10
  expect:
  - control tower
- url: https://docs.aws.amazon.com/organizations/latest/userguide/orgs_manage_policies_scps.html
  title: Service control policies (AWS Organizations)
  checked: 2026-12-10
  expect:
  - service control polic
- url: https://docs.aws.amazon.com/ram/latest/userguide/what-is.html
  title: AWS Resource Access Manager (AWS)
  checked: 2026-12-10
  expect:
  - resource access manager
  - ram
- url: https://docs.aws.amazon.com/IAM/latest/UserGuide/reference_policies_evaluation-logic.html
  title: Policy evaluation logic (AWS IAM)
  checked: 2026-12-10
  expect:
  - policy evaluation logic
  - explicit deny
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
한 그룹이 2년간 다른 팀이 만든 계정 40개로 계정 하나에서 확장합니다. 어느 계정이 프로덕션 데이터를 보유하는지 말할 수 없고, 로깅은 계정마다 다르며, 세 팀이 각자 태깅 및 명명 규칙을 발명했습니다. 리더십은 중앙 가드레일, 위임 관리, 준수 상태로 도착하는 계정 생성의 반복 방식을 갖춘 랜딩존을 원합니다. 조직 단위와 예방 제어를 중심으로 구축한 조직 설계가 필요합니다.
:::

## 알아야 할 핵심 내용

### 조직 구조와 조직 단위

AWS Organizations는 관리 계정 아래 다중 AWS 계정을 그룹화하며 조직 루트 아래 조직 단위(OU)가 중첩됩니다. 서비스 제어 정책은 루트, OU 또는 계정 수준에 연결되어 범위 안 모든 보안 주체에 영향을 줍니다. 공유 리소스는 Transit Gateway, Route 53 리졸버 규칙, 라이선스 구성 같은 AWS Resource Access Manager로 계정 간 부여합니다. 위임 관리자는 회원 계정이 관리 계정을 넘겨주지 않고 조직용 특정 서비스를 관리하게 합니다. 예를 들어 IAM Identity Center나 CloudTrail 조직 트레일입니다. 관리 계정 자체는 워크로드를 보유하지 않습니다. 루트 사용자가 대부분 SCP 제한을 우회하고 그 침해가 조직 전반에 걸치기 때문입니다.

OU는 조직도만이 아니라 거버넌스 의도를 미러링해야 합니다. 흔한 모양은 보안 및 로그 아카이브 계정, 네트워크 계정, 공유 서비스, 비즈니스 단위별 프로덕션 워크로드 OU, 더 느슨하지만 여전히 제한된 샌드박스 OU를 분리합니다. SCP는 조직 전반 거부용으로 트리 높은 곳에, 샌드박스 리전 제한 같은 환경 제약용으로 낮은 곳에 연결합니다. 계정 생성만으로는 Identity Center 권한 집합, 로깅 및 가드레일이 도착할 때까지 유용한 것이 없습니다. 그래서 계정 벤딩은 각 팀이 반복하는 수동 콘솔 연습 대신 기준선 검사를 갖춘 자동 파이프라인이어야 합니다.

조직 설계에도 규모에서만 나타나는 장애 양상이 있습니다. 현재 팀 차트 중심으로 구축한 OU 트리는 팀이 재조직될 때 정책 족쇄가 됩니다. SCP가 OU에 연결되어 재조직에 잘못된 제어 창을 피하려고 신중한 순서를 갖춰 계정을 OU 사이 이동이 요구되기 때문입니다. 프로덕션, 비프로덕션, 보안 도구, 샌드박스 같은 거버넌스 클래스 중심으로 OU를 설계하면 클래스가 지속되어 팀 변경을 견딥니다. 위임 관리자 선택에도 비슷한 주의가 필요합니다. 서비스 위임을 나중에 폐기되는 워크로드 계정에 맡기면 위임을 이동할 때까지 관리가 고립되므로 보안 도구는 소유자를 갖춘 내구 회원 계정에 속합니다. 계정 폐쇄와 이탈 제약, 태그 정책, 권한 집합 수명 주기는 모두 콘솔 설정이 아니라 랜딩존 코드베이스 버전 관리 인프라로 취급하면 이점이 있습니다. 마지막으로 관리 계정은 후계 규율이 필요합니다. 루트 사용자가 대부분 가드레일을 우회하고 자격 증명이 조직의 파국적 침해 단일 지점이기 때문입니다. 그래서 하드웨어 MFA, 볼트 보관, 명명 보관이자는 선의가 아니라 랜딩존 요구입니다.

### Control Tower 랜딩존 가드레일

AWS Control Tower는 조직 설계에서 랜딩존을 구축하고 거버넌스합니다. 로그 아카이브와 감사용 관리 및 회원 계정을 프로비저닝하고, SCP 예방 가드레일과 AWS Config 규칙 탐지 가드레일을 적용하며, 계정 등록 시 표준 계정 기준선을 만듭니다. 가드레일은 필수 및 권장 제어 같은 동작으로 분류하고 CloudTrail 요구, 루트 사용 거부, 암호화 강제 같은 필수 가드레일은 등록한 모든 계정과 함께 이동합니다. 기존 계정 등록은 그 제어를 받게 하고 기준선에서 드리프트를 보고합니다.

Control Tower는 설계 판단을 대체하지 않습니다. 어떤 OU 구조, 어떤 리전 제한, 기본값 너머 어떤 탐지 규칙, 어떤 예외 과정이 아키텍처 결정으로 남습니다. Control Tower 사용자 지정과 계정 팩터리 패턴 사용자 지정은 승인 AMI, 태깅 정책, VPC 기준선 같은 조직 특정 기준선을 전달합니다. 시험은 후보자가 랜딩존 자동화를 SCP 가드레일과 Config 탐지 제어에 연결하고 워크로드 OU SCP 재정의 밖에 중앙 로깅 및 보안 계정을 두기를 기대합니다. 가드레일 범주 없이 계정으로만 그린 랜딩존은 불완전합니다.

### 예방과 탐지 거버넌스 함께하기

예방 제어는 원치 않는 동작을 일어나기 전에 막습니다. SCP는 미승인 리전, 루트 사용 및 로깅 변조를 거부하고 권한 경계는 위임 관리자를 제한합니다. 탐지 제어는 사후에 드리프트를 찾습니다. AWS Config 규칙은 리소스 구성을 평가하고, Security Hub는 조사 결과를 집계하며, 준수 팩은 계정별 배포 가능한 Config 규칙 집합으로 기준선을 표현합니다. 거버넌스 성숙은 두 계층 모두 존재함을 뜻합니다. 예방 제어가 모든 구성 실수를 커버할 수는 없고 탐지 제어만으로는 잘못 구성 창 뒤에야 도착하기 때문입니다.

태깅과 정책 거버넌스가 그림을 완성합니다. Organizations 태그 정책은 허용 태그 키와 값을 제약하고, 서비스 제어 정책은 리소스 생성 조건으로 태그를 요구할 수 있으며, 비용 배분은 태그 규율에 의존합니다. 계정 폐쇄와 이탈 제약, 서비스별 위임 관리자 선택, Identity Center 정기 액세스 검토는 조직이 커지며 운용 가능하게 유지합니다. 프로페셔널 답은 각 기능을 소유한 계정, 각 SCP 범위 OU, 준수를 증명하는 탐지 기준선, 새 계정을 나중에 교정하지 않고 준수 상태로 태어나게 하는 자동화를 명시합니다.

## 실무 작동 방식

보안, 네트워크 및 워크로드 OU로 랜딩존 골격을 구축한 뒤 Control Tower 가드레일 아래 계정을 등록합니다. 명령 블록은 샌드박스 OU 정책에 사용하는 Organizations CLI 모양으로 SCP 스타일 거부를 연결합니다.

```bash
aws organizations describe-organization
aws organizations list-organizational-units --parent-id r-ab12
```

1단계: MFA, 워크로드 없음, 최소 보안 주체로 관리 계정을 보호합니다. 로그 아카이브와 감사 회원 계정을 만들고 CloudTrail, Config 및 Security Hub 관리를 보안 계정에 위임합니다.

2단계: 보안, 네트워크, 공유 서비스, 비즈니스 단위별 프로덕션, 샌드박스용 OU를 설계합니다. 이탈 방지와 로깅 보호용 조직 전반 SCP를 루트에 연결한 뒤 리전 및 서비스 제한을 아래로 범위 지정합니다.

3단계: Control Tower를 활성화하거나 기준선을 복제하고 기존 계정을 등록하며 루트 MFA 누락, 비활성화 CloudTrail 또는 암호화되지 않은 스토리지 같은 필수 가드레일 드리프트를 교정합니다.

4단계: Identity Center 권한 집합, 기준선 Config 준수 팩 및 태그 정책을 갖춘 계정 팩터리 벤딩을 구현합니다. 새 계정은 수동 단계 없이 로깅되고 스캔되며 비용 태그가 붙어 도착합니다.

### 비교

| 거버넌스 요소 | 소유 | 예 제어 |
| --- | --- | --- |
| 관리 계정 | 조직 존재 | 워크로드 없음, 루트 MFA, 최소 액세스 |
| 보안 및 로그 아카이브 계정 | 중앙 탐지 증거 | 조직 CloudTrail 트레일 및 Config 집계 |
| 조직 단위 | SCP 범위 | 프로덕션, 샌드박스, 공유 서비스 분리 |
| Control Tower 가드레일 | 기준선 예방 및 탐지 제어 | 등록 계정마다 필수 제어 |
| 계정 팩터리 | 반복 가능한 준수 계정 생성 | 벤딩 시 적용 권한 집합, 로깅 및 태그 |

:::predict 출시 후 애플리케이션 팀에서 간헐적인 시간 초과를 보고합니다. CloudWatch에서 대상 응답 시간이 급격히 늘었지만 CPU는 안정적이고 대상 상태 검사도 통과합니다. 사고 책임자는 다음으로 무엇을 살펴봐야 합니까?
문제가 발생한 시간대의 요청 추적과 종속 서비스 지표를 살펴본 다음, 로드 밸런서의 대상 응답 시간을 애플리케이션 및 하위 서비스 지연과 비교하십시오. 상태 검사 통과와 안정된 CPU만으로 느린 데이터베이스 호출, 연결 풀 고갈, 종속 서비스 대기열 문제를 배제할 수 없습니다. 상관관계가 있는 로그와 추적으로 대기 지점을 찾고, 용량을 바꾸기 전에 출시 변경 기록을 검토하십시오. 증거가 하위 서비스 병목을 가리키면 해당 종속 서비스를 확장하거나 복구하고 처음부터 끝까지 지연을 검증하십시오. 경보, 추적 표본, 복구 시간을 사고 기록에 남겨 다음 용량 결정이 CPU만 보는 추정이 아니라 관측 결과를 따르게 하십시오.
:::

:::warning 흔한 실수
- 루트가 대부분 가드레일을 우회한다고 관리 계정에 프로덕션 워크로드를 실행합니다.
- SCP 요구가 위험과 환경을 따르는데 팀 이름을 미러링하도록 OU를 설계합니다.
- 사용자 지정이나 드리프트 교정 없이 Control Tower 등록을 자동 준수 취급합니다.
- 매번 다른 로깅과 태깅으로 계정을 수동 생성합니다.
- 예방 SCP 가드레일 없이 탐지 Config 규칙만 배포합니다.
:::

:::exam-lens 시험 핵심 포인트
- 거버넌스 범위별 OU로 계정을 구조화하고 관리 계정을 비워 둡니다.
- 보안 계정 같은 회원 계정에 서비스별 관리를 위임합니다.
- 준수 상태로 태어나는 계정을 위해 Control Tower 가드레일과 계정 팩터리 벤딩을 사용합니다.
- 탐지 Config 및 Security Hub 기준선과 예방 SCP를 계층화합니다.
- 계정마다 복제 대신 RAM으로 리소스를 중앙 공유합니다.
:::

## 요약

- AWS Organizations는 SCP 거버넌스 OU 아래 계정을 그룹화합니다.
- Control Tower는 랜딩존 가드레일과 기준선을 자동화합니다.
- 예방 제어는 거부하고 탐지 제어는 드리프트를 보고합니다.
- 계정 벤딩은 로깅, 아이덴티티 및 태그를 자동으로 적용해야 합니다.
- 관리 계정은 조직에서 가장 민감한 계정입니다.
