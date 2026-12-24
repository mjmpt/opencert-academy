---
id: clf-l-1.2
exam: clf-c02
exam_version: "exam guide revision 1.3 (2026-10-29), latest on the revisions page"
objective_ids: [clf-1.2]
lang: ko
title: "AWS Well-Architected Framework: 6가지 pillar"
summary: "운영 우수성, 보안, 안정성, 성능 효율성, 비용 최적화, 지속 가능성 및 검토 근거와 변경 우선순위를 설명합니다."
origin: ai-draft
sources:
  - url: https://docs.aws.amazon.com/wellarchitected/latest/framework/welcome.html
    title: "AWS Well-Architected Framework (AWS documentation)"
    checked: 2026-11-24
    expect: ["secure, reliable, efficient, cost-effective, and sustainable"]
  - url: https://docs.aws.amazon.com/aws-certification/latest/cloud-practitioner-02/cloud-practitioner-02-domain1.html
    title: "CLF-C02 exam guide, Domain 1: Cloud Concepts"
    checked: 2026-11-24
    expect: ["Well-Architected"]
  - url: https://docs.aws.amazon.com/cli/latest/reference/wellarchitected/get-workload.html
    title: "get-workload (AWS CLI Command Reference)"
    checked: 2026-12-24
    expect: ["Get an existing workload", "ReviewOwner"]
  - url: https://docs.aws.amazon.com/wellarchitected/latest/APIReference/API_ListAnswers.html
    title: "ListAnswers API and error responses (AWS documentation)"
    checked: 2026-12-24
    expect: ["ResourceNotFoundException", "The requested resource was not found"]
  - url: https://docs.aws.amazon.com/cli/latest/reference/wellarchitected/list-answers.html
    title: "list-answers (AWS CLI Command Reference)"
    checked: 2026-12-24
    expect: ["List of answers for a particular workload and lens", "PillarId"]
review:
  expert: { by: "", date: "" }
  second: { by: "", date: "" }
status: draft
---

:::brief 치과 예약 서비스 장애 사후 검토
한 소프트웨어 회사는 치과 병원에 예약 앱을 판매합니다. 지난 분기에 장애가 두 번 있었습니다. 첫 번째는 피곤한 엔지니어가 새벽 2시에 로드 밸런서를 수동으로 변경하면서 생겼습니다. 두 번째는 대기 인스턴스가 없는 단일 데이터베이스 서버가 고장 나면서 생겼고, 백업에서 복원하는 데 다섯 시간이 걸렸습니다. 같은 분기에 트래픽은 그대로였지만 AWS 월 청구 금액은 40퍼센트 늘었습니다. CTO는 티켓을 엽니다. "예약 워크로드를 AWS Well-Architected Framework로 검토하고, 발견 사항을 기둥별로 정리한 뒤, 가장 가치가 큰 수정안 세 가지를 제안해 주세요."
:::

## 알아야 할 핵심 내용

### 프레임워크란 무엇인가

**AWS Well-Architected Framework**는 클라우드에서 워크로드를 구축하고 운영하기 위한 설계 원칙, 질문, 모범 사례의 모음입니다. AWS는 이 프레임워크의 목표를 안전하고, 안정적이고, 효율적이고, 비용 효과적이고, 지속 가능한 시스템을 구축하도록 돕는 것이라고 설명합니다. 프레임워크는 **여섯 가지 기둥**으로 묶입니다. 검토는 합격과 불합격을 가리는 감사가 아니라 기둥 사이의 절충에 관한 대화입니다. 예를 들어 두 번째 가용 영역을 추가하면 안정성은 높아지지만 비용도 늘어납니다. 팀은 그 절충이 가치가 있는지 결정합니다.

### 여섯 가지 기둥

| 기둥 | 초점 | 일반적인 실천 방법 |
|---|---|---|
| **운영 우수성** | 시스템을 실행하고 모니터링하며 프로세스를 개선하기 | 작고 자주 있으며 되돌릴 수 있는 변경을 합니다. 배포를 자동화합니다. 장애 후 사후 검토를 진행합니다 |
| **보안** | 데이터, 시스템, 자산 보호하기 | 최소 권한, 로그로 추적 가능성 확보, 암호화, 모든 계층에 보안 적용 |
| **안정성** | 장애에서 복구하고 수요를 감당하기 | 자동 복구, 수평 확장, 검증된 백업과 장애 조치 |
| **성능 효율성** | 수요가 바뀔 때 리소스를 효율적으로 사용하기 | 적합한 리소스 유형 선택, 관리형 및 서버리스 서비스 사용, 새 옵션 테스트 |
| **비용 최적화** | 불필요한 비용 피하기 | 사용한 만큼만 지불, 지출 측정, 적정 규모화, 유휴 리소스 끄기 |
| **지속 가능성** | 환경에 미치는 영향 줄이기 | 사용률 높이기, 효율적인 하드웨어와 관리형 서비스 선택, 필요한 데이터만 보관 |

### 운영 우수성

이 기둥은 워크로드를 매일 어떻게 운영하는지에 관한 것입니다. 변경은 수동 클릭이 아니라 코드와 파이프라인을 거쳐야 합니다. 각 변경은 작아서 되돌리기 쉬워야 합니다. 팀은 런북을 문서화하고, 지표를 살피며, 같은 장애가 두 번 일어나지 않도록 장애 후 책임을 묻지 않는 검토를 진행합니다. 새벽 2시에 로드 밸런서를 바꾼 일은 전형적인 운영 우수성의 발견 사항입니다.

### 보안

보안 기둥은 ID, 데이터, 인프라를 어떻게 보호하는지 묻습니다. 핵심 개념은 최소 권한을 적용한 강력한 ID 기반, 로그를 통한 추적 가능성, 모든 계층(네트워크, 인스턴스, 애플리케이션, 데이터)에 적용되는 보안, 전송 중과 저장 시 암호화, 보안 사고에 대한 대비입니다. 보안은 공동 책임 모델이 설계와 만나는 지점이기도 합니다. AWS는 인프라를 보호하고, 여러분은 그 위에서 만드는 것을 보호합니다.

### 안정성

안정성은 워크로드가 해야 할 일을 해야 할 때 하고, 무언가 고장 났을 때 복구한다는 뜻입니다. 실천 방법에는 여러 가용 영역에서 실행하기, 실패한 구성 요소를 자동으로 교체하기, 큰 서버 하나 대신 수평 확장하기, 복구 절차를 실제로 필요하기 전에 테스트하기가 포함됩니다. 단일 데이터베이스 서버는 안정성의 발견 사항입니다.

### 성능 효율성

이 기둥은 작업에 맞는 리소스를 쓰고 있는지, 그리고 필요와 서비스가 바뀔 때마다 계속 확인하는지 묻습니다. 서버리스 서비스와 관리형 서비스는 서버를 조정할 필요 자체를 없애기도 합니다. 사용자와 가까운 리전과 엣지 로케이션을 쓰면 지연 시간이 줄어듭니다. 클라우드에서는 테스트 환경에서 새 인스턴스 유형을 시험하는 비용이 낮으므로, 팀은 실제로 그렇게 해야 합니다.

### 비용 최적화

비용 최적화는 가치를 내는 데에만 돈을 쓴다는 뜻입니다. 실천 방법에는 워크로드별 비용 측정, 적정 규모화, 적합한 요금 모델 선택, 유휴 리소스 중지, 비용에 담당자 지정이 있습니다. 트래픽은 그대로인데 청구 금액이 40퍼센트 늘었다면, 이것은 바로 이 기둥을 가리키는 신호입니다.

### 지속 가능성

지속 가능성은 가장 최근에 추가된 기둥입니다. 워크로드가 환경에 미치는 영향에 초점을 맞춥니다. 같은 일을 더 적은 서버가 하도록 사용률을 극대화하고, 인프라를 공유하는 관리형 서비스를 쓰고, 효율적인 하드웨어를 선택하고, 더 이상 필요 없는 데이터를 삭제합니다. 많은 지속 가능성 실천 방법은 비용도 절감합니다.

### 시험에 나오는 설계 원칙

- **장애를 전제로 설계하기**: 어떤 구성 요소든 고장 날 수 있다고 가정하고 자동 복구를 계획합니다.
- **구성 요소 분리하기**: 웹 계층과 주문 처리기 사이에 큐를 두면, 처리기가 느려져도 사이트 전체가 멈추지 않습니다.
- **탄력성 구현하기**: 최고 수요에 맞춰 크기를 정하지 않고, 수요에 따라 확장하고 축소합니다.
- **병렬로 생각하기**: 큰 인스턴스 하나보다 작은 인스턴스 여러 대가 낫기 쉽습니다.
- **자동화하기**: 환경을 반복 가능하게 만들도록 코드형 인프라(IaC)와 파이프라인을 사용합니다.

### AWS Well-Architected Tool

콘솔의 **AWS Well-Architected Tool**은 무료로 사용할 수 있습니다. 워크로드를 정의하고 각 기둥에 대한 질문에 답하면, 도구가 위험도가 높은 문제와 중간인 문제를 개선 안내 링크와 함께 나열합니다. **렌즈**는 서버리스나 SaaS처럼 특정 워크로드 유형에 맞는 질문을 추가합니다.

## clinic 검토 범위를 확인한 뒤 발견 사항의 우선순위를 정하기

```oca-lab
{
  "id": "clf-l-1-2-wellarchitected-terminal",
  "type": "terminal",
  "title": "clinic Well-Architected 검토 기록 확인",
  "prompt": "us-east-1의 Dental Booking Platform workload와 담당자를 확인한 다음 Well-Architected lens의 Reliability pillar 답변만 조회합니다.",
  "trademark": "AWS CLI 문서를 바탕으로 한 로컬 모의 fixture입니다. Amazon Web Services와 AWS는 Amazon.com, Inc. 또는 그 affiliates의 상표입니다. OpenCert Academy는 Amazon Web Services와 제휴하거나 승인을 받은 조직이 아닙니다.",
  "promptText": "aws-cloudshell$",
  "hostTitle": "AWS CloudShell read-only review",
  "envBadge": "Simulated local fixture",
  "welcome": "clinic 검토 기록 예시입니다. 예상 workload는 Dental Booking Platform, 담당자는 Clinic Cloud Team, Region은 us-east-1입니다. AWS에 요청을 보내지 않습니다.",
  "helpText": "Task 1에서 workload 이름, 담당자, 배포 Region을 확인합니다. Task 2에서는 현재 검토의 Reliability 답변을 읽습니다. 어느 Task도 Well-Architected milestone을 만들거나 AWS에 변경 사항을 저장하지 않습니다.",
  "commands": {
    "aws wellarchitected list-answers --region us-west-2 --workload-id a1b2c3d4e5f678901234567890abcdef --lens-alias wellarchitected --pillar-id reliability --query '{WorkloadId:WorkloadId,LensAlias:LensAlias,AnswerSummaries:AnswerSummaries[].{PillarId:PillarId,QuestionId:QuestionId,QuestionTitle:QuestionTitle,IsApplicable:IsApplicable,Risk:Risk}}' --output json": "An error occurred (ResourceNotFoundException) when calling the ListAnswers operation: Workload not found in us-west-2.",
    "aws wellarchitected list-answers --region us-east-1 --workload-id a1b2c3d4e5f678901234567890abcdef --lens-alias wellarchitected --pillar-id security --query '{WorkloadId:WorkloadId,LensAlias:LensAlias,AnswerSummaries:AnswerSummaries[].{PillarId:PillarId,QuestionId:QuestionId,QuestionTitle:QuestionTitle,IsApplicable:IsApplicable,Risk:Risk}}' --output json": "{\n  \"WorkloadId\": \"a1b2c3d4e5f678901234567890abcdef\",\n  \"LensAlias\": \"wellarchitected\",\n  \"AnswerSummaries\": [\n    {\n      \"PillarId\": \"security\",\n      \"QuestionId\": \"clinic-access-review-01\",\n      \"QuestionTitle\": \"Review workload access\",\n      \"IsApplicable\": true,\n      \"Risk\": \"MEDIUM\"\n    }\n  ]\n}"
  },
  "tasks": [
    {
      "id": "verify-clinic-workload",
      "prompt": "Task 1: clinic workload를 식별합니다. WorkloadId가 예시 ID, WorkloadName이 Dental Booking Platform, ReviewOwner가 Clinic Cloud Team이며 AwsRegions에 us-east-1이 포함되는지 확인합니다.",
      "hint": "aws wellarchitected get-workload --region us-east-1 --workload-id a1b2c3d4e5f678901234567890abcdef --query 'Workload.{WorkloadId:WorkloadId,WorkloadName:WorkloadName,ReviewOwner:ReviewOwner,AwsRegions:AwsRegions,Environment:Environment}' --output json",
      "accept": [
        "^aws wellarchitected get-workload --region us-east-1 --workload-id a1b2c3d4e5f678901234567890abcdef --query 'Workload\\.\\{WorkloadId:WorkloadId,WorkloadName:WorkloadName,ReviewOwner:ReviewOwner,AwsRegions:AwsRegions,Environment:Environment\\}' --output json$"
      ],
      "output": "{\n  \"WorkloadId\": \"a1b2c3d4e5f678901234567890abcdef\",\n  \"WorkloadName\": \"Dental Booking Platform\",\n  \"ReviewOwner\": \"Clinic Cloud Team\",\n  \"AwsRegions\": [\n    \"us-east-1\"\n  ],\n  \"Environment\": \"PRODUCTION\"\n}",
      "success": "workload 이름, 담당자, ID, Region이 clinic 작업 요청과 일치합니다. 조회 대상을 확인한 것이며 architecture가 pillar 실천 항목을 충족한다는 증거는 아닙니다.",
      "diagnostics": [
        {
          "match": "^aws wellarchitected list-answers",
          "why": "먼저 workload 이름과 검토 담당자를 확인한 뒤, 이 workload ID와 Region의 pillar 답변을 살펴보세요."
        },
        {
          "match": "^aws wellarchitected get-workload",
          "why": "이름, 담당자, 범위를 확인할 수 있도록 workload ID, us-east-1 Region, query field를 그대로 유지하세요."
        }
      ]
    },
    {
      "id": "inspect-reliability-answers",
      "prompt": "Task 2: ID 확인 후 이 workload의 Well-Architected lens에서 Reliability pillar 답변만 조회하고 반환된 위험도를 살펴봅니다.",
      "hint": "aws wellarchitected list-answers --region us-east-1 --workload-id a1b2c3d4e5f678901234567890abcdef --lens-alias wellarchitected --pillar-id reliability --query '{WorkloadId:WorkloadId,LensAlias:LensAlias,AnswerSummaries:AnswerSummaries[].{PillarId:PillarId,QuestionId:QuestionId,QuestionTitle:QuestionTitle,IsApplicable:IsApplicable,Risk:Risk}}' --output json",
      "accept": [
        "^aws wellarchitected list-answers --region us-east-1 --workload-id a1b2c3d4e5f678901234567890abcdef --lens-alias wellarchitected --pillar-id reliability --query '\\{WorkloadId:WorkloadId,LensAlias:LensAlias,AnswerSummaries:AnswerSummaries\\[\\]\\.\\{PillarId:PillarId,QuestionId:QuestionId,QuestionTitle:QuestionTitle,IsApplicable:IsApplicable,Risk:Risk\\}\\}' --output json$"
      ],
      "output": "{\n  \"WorkloadId\": \"a1b2c3d4e5f678901234567890abcdef\",\n  \"LensAlias\": \"wellarchitected\",\n  \"AnswerSummaries\": [\n    {\n      \"PillarId\": \"reliability\",\n      \"QuestionId\": \"clinic-recovery-review-01\",\n      \"QuestionTitle\": \"Test recovery procedures\",\n      \"IsApplicable\": true,\n      \"Risk\": \"HIGH\"\n    },\n    {\n      \"PillarId\": \"reliability\",\n      \"QuestionId\": \"clinic-change-review-02\",\n      \"QuestionTitle\": \"Manage change automation\",\n      \"IsApplicable\": true,\n      \"Risk\": \"MEDIUM\"\n    }\n  ]\n}",
      "success": "query는 Reliability로 제한되며 모의 답변 요약 2개를 반환합니다. HIGH와 MEDIUM은 검토 위험도이지 장애 확률, 시험 결과, control 작동 증거가 아닙니다. 개선 우선순위를 정하기 전에 원 답변과 근거를 확인하세요.",
      "diagnostics": [
        {
          "match": "^aws wellarchitected list-answers --region us-west-2",
          "why": "workload ID는 us-east-1에 속합니다. us-west-2의 ResourceNotFoundException은 올바른 Region에 기록된 Reliability 답변에 대해 아무것도 알려주지 않습니다."
        },
        {
          "match": "^aws wellarchitected list-answers --region us-east-1 --workload-id a1b2c3d4e5f678901234567890abcdef --lens-alias wellarchitected --pillar-id security",
          "why": "Security는 다른 pillar입니다. 이 작업은 Reliability 근거를 요청하므로 --pillar-id reliability를 사용하세요."
        },
        {
          "match": "^aws wellarchitected list-answers",
          "why": "확인된 workload ID, Region, 공식 wellarchitected lens alias, reliability pillar, 요청된 답변 요약 field 5개를 그대로 유지하세요."
        }
      ]
    }
  ]
}
```

두 명령은 서로 다른 질문에 답합니다. `get-workload`는 이름, 검토 담당자, 관련 Region을 확인하고 `list-answers`는 선택한 lens/pillar의 요약과 위험도를 반환합니다. clinic fixture의 question ID는 가상의 값입니다. HIGH는 조사할 발견 사항이지 실패 확률이나 복구 시험 결과가 아닙니다. database 발견 사항에는 격리 환경 복구 시험과 예약 샘플 검증이 여전히 필요합니다.

## 실무 작동 방식

팀은 Well-Architected Tool에서 검토를 실행하고 결과를 정리합니다.

```text
워크로드: booking-app (운영, eu-west-1)
검토 날짜: 변경 기간 14

기둥                     발견 사항                                  위험도
운영 우수성              운영 환경에서 콘솔을 수동으로 변경                높음
안정성                   데이터베이스 인스턴스 하나, 대기 인스턴스 없음      높음
안정성                   백업에서 복원하는 작업을 한 번도 테스트하지 않음    중간
비용 최적화              개발 및 테스트 인스턴스가 24x7 실행 중            높음
비용 최적화              인스턴스 크기가 작년 최고 부하에 맞춰져 있음        중간
보안                     엔지니어 세 명이 관리자 계정 하나를 공유          높음
지속 가능성              오래된 로그 파일이 자주 쓰는 스토리지에 영구 보관   중간

가장 중요한 세 가지 수정 사항
  1. 데이터베이스: Multi-AZ 대기 인스턴스 활성화    (안정성)
  2. 변경: 템플릿을 통해서만 배포                    (운영 우수성)
  3. 개발 및 테스트 환경을 야간에 중지하도록 예약    (비용 최적화)
```

### 이 세 가지를 고른 이유

CTO는 가치를 요청했습니다. Multi-AZ 대기 인스턴스는 다섯 시간짜리 장애의 원인을 없앱니다. 템플릿 기반 변경은 새벽 2시 장애의 원인을 없애고, 모든 변경을 검토할 수 있게 만듭니다. 개발 및 테스트 환경을 근무 시간 외에 멈추면 비용 증가의 대부분을 한 번에 줄일 수 있습니다. 공유 관리자 계정도 위험도가 높으므로, 보안 담당자는 개별 ID와 MFA를 적용하는 작업을 다음 스프린트에 잡습니다.

### 팀이 기록해 두는 절충 사항

대기 데이터베이스는 데이터베이스 비용을 대략 두 배로 늘리며, 이는 비용 최적화와 충돌합니다. 팀은 다운타임이 병원에 더 큰 비용을 준다고 판단해 이를 받아들입니다. 이 절충이 우연이 아니라 결정임을 보여 주기 위해 검토서에 기록해 둡니다. 수정 후에는 검토를 다시 실행하고, 도구에 마일스톤으로 저장해 진행 상황을 보여 줍니다.

## 흔한 실수

- **암호화와 최소 권한을 안정성 아래에 두기.** 이 항목들은 보안에 속합니다. 안정성은 장애에서 복구하고 수요를 감당하는 것입니다.
- **지속 가능성을 잊어버리기.** 여섯 번째 기둥이며, 목록을 만들 때 가장 쉽게 빠지는 항목입니다.
- **검토를 감사로 취급하기.** 검토는 개선 계획으로 이어지는 체계적인 대화이며, 도구 자체는 무료입니다.
- **성능 효율성과 비용 최적화를 혼동하기.** 속도를 위해 적합한 인스턴스 유형을 고르는 것은 성능입니다. 같은 결과를 더 적은 비용으로 얻는 것은 비용입니다.
- **모든 문제를 한꺼번에 고치려 하기.** 프레임워크는 위험도가 높은 문제에 우선순위를 두고, 일부 절충을 받아들이는 것을 기대합니다.

## 시험 핵심 포인트

- 여섯 가지 기둥의 이름을 말하고, 실천 방법이나 발견 사항을 알맞은 기둥과 연결합니다.
- 장애를 전제로 설계하기, 구성 요소 분리하기, 탄력성, 병렬로 생각하기 같은 설계 원칙을 알아봅니다.
- Well-Architected Tool이 검토를 실행하는 데 쓰는 무료 콘솔 서비스라는 점을 알아 둡니다.
- 기둥끼리 충돌할 수 있으며, 검토는 절충을 기록한다는 점을 이해합니다.
- 사용률 높이기, 관리형 서비스 사용 같은 지속 가능성 실천 방법을 식별합니다.

## 요약

- Well-Architected Framework에는 운영 우수성, 보안, 안정성, 성능 효율성, 비용 최적화, 지속 가능성이라는 여섯 가지 기둥이 있습니다.
- 각 기둥에는 설계 원칙과 질문이 있으며, 검토는 위험도가 높은 문제와 중간인 문제를 찾아냅니다.
- 수동적이고 위험한 변경은 운영 우수성 문제이며, 단일 장애 지점은 안정성 문제입니다.
- 유휴 상태이거나 과하게 큰 리소스는 비용 문제이며, 종종 지속 가능성 문제이기도 합니다.
- 무료 Well-Architected Tool은 검토, 위험, 개선 계획, 마일스톤을 기록합니다.

## 여섯 pillar 발견 사항을 순서 있는 변경 계획으로 전환하기

모든 검토 항목을 같은 긴급도로 취급하지 않습니다. 고객 영향, 가능성, 개선에 걸리는 시간을 기준으로 우선순위를 정하고 각 항목에 담당자와 검증 근거를 연결합니다. 5시간 database 복구는 예약을 중단시키므로 먼저 격리 환경에서 최근 backup을 복원하고 소요 시간을 측정하며 예약 예시와 audit record를 확인합니다. 복구가 반복 가능해진 후 Multi-AZ 변경을 계획합니다. standby는 AZ 장애 영향을 줄일 수 있지만 backup이나 복구 시험을 대체하지 않습니다.

두 번째는 operational excellence입니다. 새벽 변경은 review된 IaC pipeline으로 옮기고 staging에서 먼저 검증합니다. 성공 배포, 실패 변경의 rollback 시험, reviewer와 operator가 남는 audit trail을 수락 근거로 삼습니다. 이는 수작업 편차를 줄이지만 security나 database 복구를 증명하지 않습니다.

세 번째 비용 증가는 Cost Explorer에서 service/account/tag 별로 묶어 조사합니다. 동일 날짜 구간에서 유휴 개발 instance, storage 증가, 예상 밖 data transfer를 확인합니다. 예를 들어 월 지출 95% 이상을 owner와 service에 설명하고 승인 시간 밖에 특정 개발 환경을 중지하는 목표를 세울 수 있습니다. 이는 clinic의 통제 목표이지 framework 기준이 아닙니다.

:::predict 확인 전 예측: instance/zone 장애 후 복구를 위해 Multi-AZ standby를 추가하고 예상 비용이 두 배가 되는 것을 감수합니다. 어떤 pillar 간 절충이며 무료로 결정과 milestone을 추적하는 도구는 무엇인가요?
**Reliability를 높이고 Cost Optimization을 일부 양보**하는 절충입니다. 무료 **AWS Well-Architected Tool**에 결정과 milestone을 기록합니다.
:::
:::warning Well-Architected 시험 함정
- encryption과 IAM은 Security, failover/backup/recovery는 Reliability에 속합니다.
- Sustainability는 여섯 번째 pillar입니다. 오래된 data를 정리하고 utilization을 높이는 사례가 포함됩니다.
- 성능에 맞는 더 빠른 compute는 Performance Efficiency, 동일 결과의 비용을 낮추는 것은 Cost Optimization입니다.
:::
:::exam-lens CLF-C02 Domain 1 (clf-1.2) 확인 항목
- Operational Excellence, Security, Reliability, Performance Efficiency, Cost Optimization, Sustainability의 여섯 pillar를 익힙니다.
- Well-Architected Tool은 무료이며 Lens, HIGH/MEDIUM 위험 발견 사항, 절충과 milestone을 기록합니다.
- 검토 기록은 개선을 안내하지만 제어가 실제 작동하거나 복구된 사실을 대신 증명하지 않습니다.
:::
