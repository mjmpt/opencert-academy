---
id: sap-l-2.3b
exam: sap-c03
exam_version: exam guide for SAP-C03 (no version number or date shown on the guide pages read)
objective_ids:
- sap-2.3
lang: ko
title: '거버넌스 운영: Config, Security Hub, Audit Manager 및 위임 관리'
summary: Config는 상태 이력을 기록하고, CloudTrail은 API 활동을 기록합니다. Security Hub는 조사 결과를 통합하고 표준 대비 계정을 점수화합니다. 위임 관리는 일상 거버넌스를 관리 계정 밖에 둡니다. 증거는 워크로드 관리자가
  변조할 수 없는 곳에 보존해야 합니다. 조사 결과 소유자와 기한은 대시보드를 교정으로 바꿉니다.
origin: ai-draft
sources:
- url: https://docs.aws.amazon.com/config/latest/developerguide/config-essentials.html
  title: AWS Config (AWS)
  checked: 2026-12-10
  expect:
  - aws config
- url: https://docs.aws.amazon.com/securityhub/latest/userguide/what-is-securityhub.html
  title: Introduction to AWS Security Hub CSPM (AWS)
  checked: 2026-12-10
  expect:
  - security hub
- url: https://docs.aws.amazon.com/audit-manager/latest/userguide/what-is.html
  title: What is AWS Audit Manager (AWS)
  checked: 2026-12-10
  expect:
  - audit manager
- url: https://docs.aws.amazon.com/guardduty/latest/ug/what-is-guardduty.html
  title: What is Amazon GuardDuty (AWS)
  checked: 2026-12-10
  expect:
  - guardduty
- url: https://docs.aws.amazon.com/organizations/latest/userguide/what-is-aws-organizations.html
  title: AWS Organizations (AWS)
  checked: 2026-12-10
  expect:
  - aws organizations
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
한 보안 팀이 네 가지 다른 콘솔 조사 결과를 받고도 간단한 감사자 질문에 답하지 못합니다. 어느 계정이 카드홀더 데이터를 저장하고, 암호화되어 있으며, 지난달 누가 네트워크 규칙을 바꿨습니까? 각 워크로드 계정은 자기 스크립트를 실행합니다. 증거 트레일 하나, 지속 구성 검사, 일상 작업에 관리 계정을 요구하지 않는 위임 관리를 갖춘 중앙 거버넌스 운영이 필요합니다.
:::

## 알아야 할 핵심 내용

### 구성 기록으로서 AWS Config

AWS Config는 지원 리소스 구성 변경을 기록하고 규칙에 맞춰 평가합니다. 규칙은 암호화 볼륨, 제한 보안 그룹, 리소스에 존재하는 태그 같은 기준선을 표현할 수 있습니다. 준수 팩은 계정과 리전 전반 배포 가능한 규칙과 교정의 기준선을 패키징합니다. 구성 이력은 무엇을, 언제, 누가 바꿨는지 리소스 수준에서 답하며 API 활동을 기록하는 CloudTrail을 보완합니다. 집계기는 Config 데이터를 중앙 보안 계정으로 수집하여 조직 전반 쿼리를 가능하게 하므로 감사자 질문이 계정 40개 방문이 아닌 쿼리가 됩니다.

Config 교정은 준수하지 않음 평가로 촉발한 SSM Automation 런북으로 제한된 검증 사례, 예를 들어 암호화 플래그 활성화나 퍼블릭 액세스 설정 제거, 에 자동화할 수 있습니다. 자동화 경계가 중요합니다. 넓은 권한을 연결하는 자동 교정은 새 위험이 됩니다. 탐지 거버넌스는 따라서 중앙 집계, 규칙 소유권, 최소 권한 교정 런북, 수용된 부준수 예외 추적을 짝짓습니다. 시험은 Config를 로깅 서비스가 아닌 이력을 갖춘 지속 구성 평가로 설명하고 CloudTrail API 감사와 구분하기를 기대합니다.

조사 결과 집계는 소유권이 모호할 때 자체 운영 위험을 만듭니다. 팀이 교정 증거 없이 조사 결과를 억제하거나 보관하면 핵심 조사 결과가 오래되는 동안 Security Hub 점수는 화장처럼 개선될 수 있습니다. 그래서 억제 규칙에는 예외처럼 검토하는 근거, 만료, 소유자 필드가 필요합니다. StackSets로 배포한 Config 준수 팩도 중앙 팀이 팩을 업데이트하는 동안 워크로드 팀이 옛 버전을 고정하면 계정 전반 의미가 드리프트할 수 있으므로 팩 버전이 증거 기록의 일부가 됩니다. Inspector 커버리지에도 같은 회의가 필요합니다. 스캔한 인스턴스와 컨테이너 이미지는 검증 가능한 인벤토리이고 CMDB 스타일 보고서에서 발견한 미스캔 워크로드는 누구나 축하할 스캐너 기능이 아닌 거버넌스 틈입니다. 이 원천으로 구축한 Audit Manager 증거는 그 품질을 상속하므로 자동 검사로 만족 표시한 제어는 감사자가 표본 선택할 리소스 클래스를 검사가 여전히 평가하는지 부분 확인이 필요합니다. 프로페셔널 운영 패턴은 따라서 헤드라인 점수와 함께 커버리지 보고서와 표본 재검증을 갖춘 유지 시스템으로 거버넌스 도구 정확도를 취급합니다.

### 조사 결과 원천으로서 Security Hub, GuardDuty 및 Inspector

AWS Security Hub는 GuardDuty, Inspector, Macie, AWS Config 보안 검사 및 파트너 제품 조사 결과를 공통 스키마로 중앙화하며 CIS AWS Foundations Benchmark와 AWS Foundational Security Best Practices 같은 보안 표준으로 점수화합니다. GuardDuty는 에이전트 없이 악성 활동 패턴용 CloudTrail, VPC 플로우 및 DNS 로그를 분석합니다. Amazon Inspector는 EC2 인스턴스와 컨테이너 이미지를 소프트웨어 취약점 및 네트워크 도달 노출로 스캔합니다. Amazon Macie는 S3 민감 데이터를 발견합니다. Security Hub 표준은 계정별, 표준별 준수 점수를 만들며 리더십이 실제로 읽는 대시보드입니다.

조사 결과 흐름에는 분류 설계가 필요합니다. 중앙 보안 계정은 위임 관리에서 조사 결과를 받고, EventBridge를 통해 높은 심각도 항목을 소유 팀으로 라우팅하며, 티켓팅 시스템에 교정 상태를 추적합니다. 사용자 지정 동작과 자동화 규칙은 문서화한 근거와 함께 알려진 오탐을 풍부하게 하거나 억제할 수 있습니다. 소유 없는 점수는 노이즈로 썩으므로 각 표준 실패에는 계정 소유자와 기한이 필요합니다. 이 운영 계층이 탐지 서비스를 거버넌스로 바꿉니다. 증거는 중앙에 있고 소유는 로컬에 있으며 진행은 조사 결과 수만이 아니라 표준 점수 이동으로 측정합니다.

### 감사 증거와 위임 관리

AWS Audit Manager는 제공하는 프레임워크 또는 정의한 사용자 지정 평가에 대한 감사 증거를 수집합니다. 평가는 Config 규칙, Security Hub 제어 및 수동 증거 업로드에서 증거를 끌어와 감사자용 제어마다 구성합니다. 위임 관리는 조직 서비스 관리를 회원 계정에 할당합니다. 예를 들어 Security Hub와 GuardDuty용 보안 계정, CloudTrail 조직 트레일용 로그 아카이브 계정, 공유 Route 53 리졸버 규칙용 네트워크 계정입니다. 일상 거버넌스 작업은 관리 계정 루트 대신 범위 지정 역할을 갖춘 회원 계정에서 실행됩니다.

증거 설계는 감사 전에 시작합니다. S3 Object Lock CloudTrail 로그 보존 기간, Config 이력 보존, 조사 결과 이력 보존은 몇 달 뒤 증명할 수 있는 것을 결정합니다. 계정 간 증거는 워크로드 관리자가 변경할 수 없는 불변 복사본을 로그 아카이브 계정이 받도록 하는데, 이는 도구 선택만큼 SCP와 버킷 정책 설계 문제입니다. 시나리오 감사자 질문은 세 원천 결합으로 답합니다. 리소스 상태 이력 Config, 누가 무엇을 했는지 CloudTrail, 제어 상태 Security Hub 표준입니다. 셋 중 어느 하나만으로는 전체 질문에 답하지 못합니다.

## 실무 작동 방식

보안 계정에 Config 집계와 Security Hub 위임 관리를 중앙화한 뒤 표준 하나를 측정합니다. 명령 블록은 감사 계정 규칙 나열용 CLI 모양으로 조직 Config 규칙 평가 보기를 만듭니다.

```bash
aws configservice describe-rules --region us-east-1
aws securityhub get-findings --max-results 20 --region us-east-1
```

1단계: 보안 계정을 Security Hub, GuardDuty 및 Inspector 위임 관리자로 지정합니다. AWS Foundational Security Best Practices와 CIS AWS 같은 선택 표준을 활성화하고 워크로드 계정에서 조사 결과가 집계되는지 확인합니다.

2단계: 보안 계정에서 StackSets를 통해 암호화, 퍼블릭 액세스 및 태깅 기준선용 Config 준수 팩을 배포합니다. 결과를 중앙 집계하고 실패 계정마다 소유자와 교정 날짜를 할당합니다.

3단계: 높은 심각도 조사 결과를 계정, 리소스 및 표준 맥락과 함께 EventBridge를 통해 티켓팅 시스템으로 라우팅합니다. 검증한 안전한 교정에만 자동화를 더하고 각 자동화는 범위 지정 SSM Automation 역할 아래 실행합니다.

4단계: 다음 평가용 Config 및 Security Hub 제어에서 Audit Manager 감사 증거 보기를 구축합니다. 로그 아카이브 트레일 보존은 감사 창을 커버하게 정하고 증거 버킷에 Object Lock을 적용합니다.

### 비교

| 서비스 | 어떤 질문에 답함 | 중앙 소유 패턴 |
| --- | --- | --- |
| AWS Config | 리소스 상태가 무엇이고 어떻게 바뀌었는가 | 보안 계정 집계 |
| CloudTrail | 누가 언제 어떤 API를 호출했는가 | 로그 아카이브 S3 조직 트레일 |
| Security Hub | 계정이 표준 대비 어떻게 점수화되는가 | 위임 관리자 보안 계정 |
| GuardDuty 및 Inspector | 뭔가 악성이거나 취약한가 | Security Hub로 조사 결과 흐름 |
| Audit Manager | 감사자에게 제어를 증명할 수 있는가 | 자동 증거로 구축한 평가 |

:::predict 마이그레이션 대시보드에는 복제 지연이 줄어드는 것으로 표시되지만, 애플리케이션 팀은 전환 중 쓰기를 검증하지 않았고 롤백 시간도 확인하지 않았습니다. 변경을 진행할 준비가 됐습니까?
아니요. 지연 감소는 준비 상태를 보여주는 신호 하나일 뿐이며 애플리케이션이 안전하게 엔드포인트를 바꿀 수 있다는 증거는 아닙니다. 복제 상태가 합의된 기준 안에 있는지 확인하고, 마이그레이션 방식에 따라 쓰기를 중지하거나 통제하며, 대표 데이터를 검증하고 변경 시간 내에 엔드포인트 전환과 롤백을 연습하십시오. 진행 또는 중단 결정을 맡을 사람과 롤백을 촉발하는 지표를 기록하십시오. 새 경로가 검증을 통과할 때까지 기존 데이터 경로를 유지하십시오. 데이터 정확성, 애플리케이션 연결, 시간을 측정한 복구 경로가 모두 합의된 시간 안에 입증되어야 마이그레이션 준비가 된 것입니다.
:::

```oca-lab
{
  "id": "sap-c03-governance-cutover-evidence",
  "type": "branch",
  "title": "컷오버는 증거를 기준으로 결정하고 검토 가능한 기록을 남기십시오",
  "start": "first",
  "nodes": {
    "first": {
      "prompt": "복제 지연이 합의한 기준보다 낮아졌습니다. 마이그레이션 티켓에는 대상 시스템의 쓰기 테스트 결과가 없고 예상 롤백 시간은 남은 작업 시간보다 깁니다. 변경 책임자는 어떻게 해야 합니까?",
      "choices": [
        {
          "label": "전환을 보류하고 대표 쓰기를 검증한 다음, 진행 또는 중단 책임자를 지정해 시간을 재며 롤백을 연습하십시오.",
          "verdict": "best",
          "outcome": "데이터 동작과 실행 가능한 복구 경로가 입증될 때까지 변경 승인을 보류합니다.",
          "explain": "허용된 지연 기준, 쓰기 검증, 롤백 시간, 결정 책임자, 롤백 조건을 기록하십시오. 대상이 합의된 점검을 통과할 때까지 기존 경로를 유지하십시오.",
          "next": "second"
        },
        {
          "label": "지연이 줄어드는 것은 대상이 준비됐다는 뜻이므로 전환을 승인합니다.",
          "verdict": "avoid",
          "outcome": "팀은 쓰기 정확성이나 시간을 측정한 복구 경로를 입증하지 않은 채 트래픽을 옮기게 됩니다.",
          "explain": "지연은 신호 하나일 뿐입니다. 대상에서 대표 쓰기가 작동하는지 또는 롤백이 변경 시간 안에 가능한지는 보여주지 않습니다. 검증과 롤백 기준을 통과할 때까지 컷오버를 보류하십시오."
        }
      ]
    },
    "second": {
      "prompt": "리허설 후 통제 담당자가 컷오버를 승인했습니다. 나중에 결정을 검토할 수 있도록 팀은 증거를 어떻게 보존해야 합니까?",
      "choices": [
        {
          "label": "워크로드 팀 대화방에 화면 갈무리를 남기고 트래픽이 이동한 뒤 변경 티켓을 닫습니다.",
          "verdict": "avoid",
          "outcome": "증거에는 지속적으로 보존되는 통제 기록이 없으며 대화방과 함께 변경되거나 사라질 수 있습니다.",
          "explain": "일시적인 화면 갈무리만으로는 통제와 결정에 대한 보존된 검토 가능 기록이 만들어지지 않습니다. 측정 결과와 책임자의 승인을 변경 기록 및 보호된 증거 저장소에 연결하십시오."
        },
        {
          "label": "검증 결과, 지연 측정값, 승인, 롤백 증거를 워크로드 관리자의 쓰기 접근을 제거한 중앙 보관소에 저장하십시오.",
          "verdict": "best",
          "outcome": "검토 기록은 운영 결과를 책임 있는 승인과 연결하며 워크로드 팀으로부터 보호됩니다.",
          "explain": "거버넌스 증거에는 소유자가 있어야 하며 워크로드 관리자가 변경할 수 없는 위치에 보존되어야 합니다. 중앙에서 위임 수집하고 보호된 보관소에 저장하면 이후 감사 표본 추출을 지원할 수 있습니다."
        }
      ]
    }
  }
}
```

:::warning 흔한 실수
- 암호화와 변경에 대한 감사자 질문 하나에 답하려고 계정 40개를 손으로 방문합니다.
- 소유자, 기한 또는 티켓 경로 없이 조사 결과를 수집하여 점수가 절대 움직이지 않습니다.
- 새 상승 경로를 만드는 넓은 권한으로 자동 교정합니다.
- 워크로드 관리자가 준수를 증명하는 증거 버킷을 변경하게 둡니다.
- Config를 API 로그 취급하면 CloudTrail이 주는 누가 언제 세부정보를 잃습니다.
:::

:::exam-lens 시험 핵심 포인트
- Config 이력을 중앙 집계하고 준수 팩으로 기준선을 평가합니다.
- 위임 관리 아래 Security Hub에 조사 결과를 중앙화하고 표준을 점수화합니다.
- 교정 추적과 함께 조사 결과를 소유 팀으로 라우팅합니다.
- 불변 보존과 함께 자동 원천에서 감사 증거를 구축합니다.
- 관리 계정 없이 거버넌스가 실행되도록 위임 관리자를 사용합니다.
:::

## 요약

- Config는 상태 이력을 기록하고, CloudTrail은 API 활동을 기록합니다.
- Security Hub는 조사 결과를 통합하고 표준 대비 계정을 점수화합니다.
- 위임 관리는 일상 거버넌스를 관리 계정 밖에 둡니다.
- 증거는 워크로드 관리자가 변조할 수 없는 곳에 보존해야 합니다.
- 조사 결과 소유자와 기한은 대시보드를 교정으로 바꿉니다.
