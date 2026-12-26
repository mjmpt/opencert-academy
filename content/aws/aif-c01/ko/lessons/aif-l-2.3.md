---
id: aif-l-2.3
exam: aif-c01
exam_version: exam guide revision 1.2 (2026-10-29)
objective_ids:
- aif-2.3
lang: ko
title: 생성형 AI 애플리케이션을 만드는 AWS 서비스와 인프라, 그리고 비용 상충 관계
summary: 어떤 필요에 어떤 AWS 서비스가 맞는지(Bedrock, SageMaker AI, JumpStart, AgentCore, Strands Agents, Amazon Quick, Kiro), 관리형 서비스가 도움이 되는 이유, 온디맨드, 배치,
  프로비저닝 처리량, 리전, 사용자 지정 모델이 비용을 어떻게 바꾸는지 설명합니다.
origin: ai-draft
sources:
- url: https://docs.aws.amazon.com/bedrock/latest/userguide/what-is-bedrock.html
  title: What is Amazon Bedrock?
  checked: 2026-11-24
  expect:
  - amazon bedrock
- url: https://docs.aws.amazon.com/sagemaker/latest/dg/studio-jumpstart.html
  title: SageMaker JumpStart (Amazon SageMaker AI)
  checked: 2026-11-24
  expect:
  - jumpstart
- url: https://docs.aws.amazon.com/bedrock-agentcore/latest/devguide/what-is-bedrock-agentcore.html
  title: What is Amazon Bedrock AgentCore?
  checked: 2026-11-24
  expect:
  - agentcore
- url: https://docs.aws.amazon.com/bedrock/latest/userguide/prov-throughput.html
  title: Provisioned Throughput (Amazon Bedrock)
  checked: 2026-11-24
  expect:
  - provisioned throughput
- url: https://docs.aws.amazon.com/bedrock/latest/userguide/batch-inference.html
  title: Batch inference (Amazon Bedrock)
  checked: 2026-11-24
  expect:
  - batch inference
- url: https://docs.aws.amazon.com/bedrock/latest/userguide/cross-region-inference.html
  title: Cross-Region inference (Amazon Bedrock)
  checked: 2026-11-24
  expect:
  - cross-region inference
- url: https://aws.amazon.com/bedrock/pricing/
  title: Amazon Bedrock pricing
  checked: 2026-11-24
  expect:
  - input tokens
  - provisioned throughput
- url: https://aws.amazon.com/compliance/shared-responsibility-model/
  title: Shared Responsibility Model (AWS)
  checked: 2026-11-24
  expect:
  - shared responsibility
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
중견 보험사는 승인된 생성형 AI 아이디어 네 가지와 작은 플랫폼 팀을 갖고 있습니다. 보상 부서는 문서 요약기를 원합니다. 데이터 사이언스 팀은 내부를 들여다볼 수 있는 공개 가중치 모델로 실험하기를 원합니다. IT 부서는 서비스 데스크 티켓을 접수하는 내부 에이전트를 원합니다. 비즈니스 분석가는 자연어로 자신의 데이터에 질문하고 싶어 합니다. 플랫폼 책임자는 어떤 AWS 서비스를 쓸지 추천해야 하며, 재무 파트너는 출시 전에 비용 모델을 요구합니다. "우리는 무엇을, 언제 지불하나요? 사용량이 두 배가 되면 청구서는 어떻게 되나요?"
:::

## 알아야 할 핵심 내용

### 생성형 AI를 위한 주요 AWS 옵션

| 서비스 | 개요 | 가장 적합한 용도 |
|---|---|---|
| Amazon Bedrock | AWS와 다른 제공자의 파운데이션 모델을 하나의 API로 쓸 수 있는 완전 관리형 서비스이며, Knowledge Bases, Guardrails, 평가, 모델 사용자 지정을 제공합니다 | 대부분의 생성형 AI 앱: 인프라를 관리하지 않고 FM 호출 |
| Amazon SageMaker AI | 직접 고른 인스턴스에서 모델을 만들고, 학습하고, 미세 조정하고, 호스팅하는 플랫폼 | 모델, 학습, 호스팅을 완전히 통제하고 싶을 때 |
| SageMaker JumpStart | SageMaker AI 안의 허브로, 사전 학습된 공개 모델을 자신의 계정에 배포하고 미세 조정할 수 있습니다 | 자체 엔드포인트에서 공개 모델을 실험할 때 |
| Amazon Bedrock AgentCore | 에이전트를 대규모로 배포하고 운영하는 플랫폼 서비스(Runtime, Memory, Gateway, Identity, Policy, Observability) | 어떤 프레임워크나 모델이든 운영 환경에서 에이전트를 실행할 때 |
| Strands Agents | AWS가 공개한 오픈 소스 SDK로, 코드로 에이전트를 만듭니다 | AgentCore 또는 다른 곳에서 실행되는 에이전트 로직을 작성할 때 |
| Amazon Quick | 비즈니스 사용자를 위한 AI 워크스페이스로, 조사, 자동화 흐름, 대시보드, 어시스턴트를 제공합니다 | 코딩 없이 회사 데이터와 AI로 일하는 비즈니스 사용자 |
| Kiro | 에이전트로 코드를 작성하고 변경하는 AWS AI 개발 도구 | 애플리케이션을 만드는 개발자 |

### AWS 생성형 AI 서비스의 장점

- **접근성과 낮은 시작 장벽**: API로 모델을 호출하면 되며, GPU 클러스터를 직접 구축할 필요가 없습니다.
- **효율성과 출시 속도**: 검색, 가드레일, 평가 같은 관리형 기능이 몇 달 걸리는 맞춤 개발을 대신합니다.
- **비용 효율성**: 사용한 만큼 온디맨드로 지불하며, 프로토타입을 위해 유휴 하드웨어를 둘 필요가 없습니다.
- **비즈니스 목표 달성**: 여러 모델 중에서 고를 수 있어, 각 사용 사례에 품질과 가격을 맞출 수 있습니다.

### AWS 인프라의 이점

- **보안**: AWS IAM 접근 제어, AWS KMS 암호화, AWS PrivateLink를 통한 프라이빗 연결, AWS CloudTrail 로깅.
- **규정 준수**: AWS 서비스는 여러 규정 준수 프로그램의 적용을 받으며, 보고서는 AWS Artifact에서 받을 수 있습니다.
- **공동 책임**: AWS는 인프라를 보호하고, 고객은 데이터, 접근, 프롬프트, 애플리케이션을 보호합니다.
- **안전성**: Amazon Bedrock Guardrails 같은 도구가 유해한 콘텐츠를 걸러내는 데 도움이 됩니다.
- **데이터 처리**: Amazon Bedrock은 모델 배포 계정에서 모델 제공자가 고객의 프롬프트와 완성 결과에 접근할 수 없다고 문서화합니다.

### 비용 상충 관계

| 옵션 | 지불 방식 | 상충 관계 |
|---|---|---|
| 온디맨드 | 입력 및 출력 토큰당 | 약정이 없고 사용한 만큼만 지불하지만, 할당량과 공유 용량의 제약을 받습니다 |
| 배치 추론 | 온디맨드보다 낮은 가격으로 토큰당 지불 | 결과가 나중에 나옵니다. 대규모 오프라인 작업에 좋습니다 |
| 프로비저닝 처리량 | 모델 단위당 시간별 요금, 1개월 또는 6개월 약정을 선택할 수 있습니다 | 꾸준히 많은 트래픽에 대해 용량을 보장하지만, 유휴 상태에도 비용을 냅니다. 일부 사용자 지정 모델에 필수입니다 |
| 서비스 티어 | 우선순위 티어는 표준보다 비싸고, 플렉스 티어는 더 저렴합니다 | 가격과 지연 시간 우선순위를 맞바꿉니다 |
| 리전 간 추론 | 지리적 권역 안의 여러 리전으로 요청을 라우팅합니다 | 가용성과 처리량이 좋아지지만, 데이터 상주 규칙을 확인해야 합니다 |
| 사용자 지정 모델 | 처리한 토큰당 학습 비용, 월별 모델 저장 비용, 추론 비용 | 작업 성능이 좋아지지만, 추가 비용과 유지 관리가 필요합니다 |
| SageMaker AI에서 직접 호스팅 | 인스턴스 시간당 | 완전한 통제가 가능하지만, 사용 여부와 상관없이 용량 비용을 냅니다 |

시험 목록에 있는 다른 요소는 다음과 같습니다. **응답성**(더 빠른 모델과 우선 용량은 비쌉니다), **가용성과 이중화**(여러 리전 설계는 비쌉니다), **성능**(큰 모델은 토큰당 비쌉니다), **리전 범위**(모든 모델이 모든 리전에 있지는 않습니다).

## 실무 작동 방식

플랫폼 책임자는 추천안과 비용 모델을 작성합니다.

```text
GenAI 플랫폼 추천 (PLAT-58)

1. 보험금 청구 문서 요약기
   서비스: Amazon Bedrock, 온디맨드, 중간 규모 텍스트 모델
   오래된 청구의 야간 백로그: Bedrock 배치 추론 (더 낮은 가격)
2. 오픈 웨이트 실험
   서비스: SageMaker JumpStart, 데이터 과학 계정의 SageMaker AI 엔드포인트에 배포
   비용 통제: 개발용 엔드포인트를 19:00에 자동 중지
3. 서비스 데스크 에이전트
   서비스: AgentCore Runtime의 Strands Agents 코드, AgentCore Gateway를 통한 티켓 API
4. 데이터에 대한 분석가 질문
   서비스: 비즈니스 사용자를 위한 Amazon Quick

항목 1의 비용 모델 (월간)
  신규 청구: 40,000 x (입력 3,000 + 출력 400 토큰)
  입력: 120 M 토큰    출력: 16 M 토큰   -> 온디맨드 가격표 x 사용량
  백로그: 200,000건 일회성 -> 할인된 배치 가격으로 배치 추론
  사용량이 두 배가 되면: 온디맨드 비용도 선형으로 두 배가 됨
  검토 시점: 안정적인 사용량이 Provisioned Throughput의 손익분기점을 넘으면,
             모델 단위당 1개월 약정 가격을 온디맨드 지출과 비교
```

### 손익분기점 읽기

온디맨드 비용은 토큰에 비례해 직선으로 늘어납니다. 프로비저닝 처리량은 모델 단위당 고정된 시간별 요금입니다. 낮거나 들쭉날쭉한 사용량에서는 온디맨드가 더 저렴한데, 유휴 상태에는 아무것도 지불하지 않기 때문입니다. 사용량이 많고 꾸준하면 고정 요금이 토큰 청구액보다 낮을 수 있으며, 용량도 보장됩니다. 플랫폼 책임자는 월간 검토 일정을 정합니다. 요약기의 온디맨드 지출이 필요한 모델 단위 비용을 넘어서면, 팀은 테스트를 실행하고 결정합니다.

### 리전 선택

보험사는 보험금 청구 데이터를 EU 안에 보관해야 합니다. 팀은 선택한 모델을 쓸 수 있는 EU 리전을 고르고, 리전 간 추론을 쓴다면 요청이 EU 리전 안에 머물도록 EU 지리적 프로필을 사용합니다.

### 풀이 예제: 각 작업에 맞춰 처리 방식을 정하고 비용 비교하기

보험사는 청구량이 불확실할 때 청구 요약 도구를 Amazon Bedrock 온디맨드로 시작해야 합니다. 요청 크기와 출력 품질을 측정하는 동안 프로비저닝 용량 비용을 내지 않아도 됩니다. 오래된 청구 건을 예약 작업으로 처리해도 된다면, 해당 대기열에는 배치 추론을 검토할 수 있습니다. 문서 수, 토큰 수, 승인 기준을 동일하게 맞춰 두 방안을 비교하세요. 배치 요금이 낮더라도 처리 시간이 청구 운영의 요구를 충족할 때만 유용합니다.

데이터 과학 그룹의 요구는 다릅니다. 오픈 모델을 살펴보고 실험하려 합니다. SageMaker JumpStart를 이용하면 선택한 모델을 SageMaker AI 엔드포인트에 배포할 수 있습니다. 엔드포인트는 유휴 상태에서도 요금이 발생할 수 있으므로 예상 비용에 가동 시간을 포함해야 합니다. 개발용 엔드포인트를 자동으로 중지하면 불필요한 가동 시간을 줄일 수 있습니다. 프로덕션 가용성은 별도의 설계와 비용 검토가 필요합니다.

서비스 데스크 에이전트에는 Strands Agents로 에이전트 로직을 정의하고 AgentCore로 실행 및 운영할 수 있습니다. Gateway는 티켓 API를 도구로 제공할 수 있습니다. 그래도 티켓 생성에 적용할 권한, 신원 확인, 작업 정책은 플랫폼 팀이 관리해야 합니다. 사업용 작업 공간이 필요한 분석가에게는 자연어 접근만 제공하려고 맞춤형 에이전트를 만드는 것보다 Amazon Quick이 더 적합합니다.

월간 검토에서는 실제 입력 및 출력 토큰 수, 배치 물량, 엔드포인트 가동 시간, 응답 시간을 추적해야 합니다. 대화형 사용량이 안정적이면 측정된 온디맨드 지출과 필요한 Provisioned Throughput 약정을 비교하세요. 리전이나 교차 리전 추론 프로필을 선택하기 전에 모델 이용 가능 여부와 보험사의 EU 데이터 요건을 확인하세요. 권고안은 모든 팀에 하나의 서비스를 고르는 대신 작업 시점, 통제 요건, 측정된 사용량을 따릅니다.

:::predict 청구팀은 대기열을 밤새 처리해도 되지만 신규 청구 건은 대화형 응답이 필요하고 월간 물량은 아직 불확실합니다. 이 두 작업에 어떤 추론 방식을 적용하면 좋습니까?
신규 청구 건에는 온디맨드를 사용하고, 지연 처리가 가능한 대기열에는 배치 추론을 검토하세요. 실제 토큰 사용량과 대기열 마감 시간을 기준으로 두 방식의 성능을 측정하세요. 시간 단위로 용량 요금을 내는 것이 타당할 만큼 대화형 수요가 안정되기 전에는 Provisioned Throughput 약정을 하지 마세요.
:::
```oca-lab
{
  "id": "aif23-service-cost-branch-001",
  "type": "branch",
  "title": "작업 시점에 맞춰 처리 비용 정하기",
  "start": "claims-timing",
  "nodes": {
    "claims-timing": {
      "prompt": "보험사는 즉시 처리할 신규 청구 건과 밤새 처리할 수 있는 대규모 대기열이 있습니다. 월간 물량은 아직 예측하기 어렵습니다. 플랫폼 책임자는 비용 비교를 어떻게 시작해야 합니까?",
      "choices": [
        {
          "label": "대화형 요청은 온디맨드로 시작하고, 밤새 처리할 대기열에는 배치 추론을 비교합니다.",
          "verdict": "best",
          "outcome": "사용량을 측정하면서 각 작업을 응답 시간 요건에 맞춥니다.",
          "explain": "온디맨드는 용량 약정을 피할 수 있고, 배치 방식은 기다릴 수 있는 작업에 적합합니다.",
          "next": "endpoint-hours"
        },
        {
          "label": "수요를 측정하기 전에 두 작업 모두에 Provisioned Throughput을 구매합니다.",
          "verdict": "avoid",
          "outcome": "물량이 불확실한 작업에 사용하지 않는 용량의 비용을 낼 수 있습니다.",
          "explain": "사용량이 안정되기 전에는 고정 시간당 약정을 정당화하기 어렵습니다."
        }
      ]
    },
    "endpoint-hours": {
      "prompt": "데이터 과학자들이 낮 시간 실험을 위해 오픈 모델을 SageMaker AI 엔드포인트에 배포합니다. 요청이 없는데도 엔드포인트가 밤새 실행됩니다. 비용 권고안에 무엇을 포함해야 합니까?",
      "choices": [
        {
          "label": "엔드포인트 가동 시간을 포함하고 개발용으로 승인된 중지 일정을 설정합니다.",
          "verdict": "best",
          "outcome": "비용 추정에 용량 사용 시간과 줄일 수 있는 유휴 가동 시간이 반영됩니다.",
          "explain": "실험을 실행하지 않아도 엔드포인트 가동 시간은 비용에 포함됩니다."
        },
        {
          "label": "과학자가 모델을 사용하는 동안 생성된 토큰만 계산합니다.",
          "verdict": "avoid",
          "outcome": "비용 추정에서 엔드포인트 유휴 시간에 대한 요금이 빠집니다.",
          "explain": "자체 호스팅 엔드포인트 용량은 요청이 없어도 인스턴스 시간 기준으로 요금이 부과될 수 있습니다."
        }
      ]
    }
  }
}
```

:::warning 흔한 실수
- **파일럿에 프로비저닝 처리량 구매하기.** 약정은 꾸준하고 검증된 사용량에 맞습니다. 온디맨드로 시작하세요.
- **큰 백로그에 실시간 호출 쓰기.** 결과를 기다려도 되는 경우에는 배치 추론이 더 저렴합니다.
- **SageMaker AI 엔드포인트를 계속 켜 두기.** 직접 호스팅한 엔드포인트는 트래픽이 없어도 시간당 과금됩니다.
- **모든 모델이 모든 리전에 있다고 가정하기.** 설계하기 전에 모델 가용성과 데이터 상주 여부를 확인하세요.
- **고객이 맡는 보안 몫을 잊기.** AWS는 클라우드를 보호하고, 고객은 데이터, 접근, 애플리케이션을 보호합니다.
:::

:::exam-lens 시험 핵심 포인트
- 요구 사항을 Bedrock, SageMaker AI, JumpStart, AgentCore, Strands Agents, Amazon Quick, Kiro 중 하나와 맞출 수 있어야 합니다.
- 관리형 생성형 AI 서비스의 장점을 설명할 수 있어야 합니다. 낮은 시작 장벽, 속도, 효율성, 비용입니다.
- AWS 인프라의 보안, 규정 준수, 공동 책임 이점을 설명할 수 있어야 합니다.
- 온디맨드, 배치, 프로비저닝 처리량, 사용자 지정 모델 비용을 비교하고, 지연 시간, 가용성, 리전이 미치는 영향을 설명할 수 있어야 합니다.
:::

## 요약

- Bedrock은 많은 FM에 이르는 관리형 경로이며, SageMaker AI와 JumpStart는 공개 모델을 완전히 통제하게 해 줍니다.
- AgentCore는 에이전트를 운영하고, Strands Agents는 에이전트를 만들며, Amazon Quick은 비즈니스 사용자를, Kiro는 개발자를 위한 서비스입니다.
- 온디맨드는 토큰당 과금하고, 배치는 오프라인 작업에 더 저렴하며, 프로비저닝 처리량은 시간당 고정 용량을 구매합니다.
- 사용자 지정 모델은 학습과 저장 비용을 더하고, 직접 호스팅한 엔드포인트는 유휴 상태에도 과금됩니다.
- 리전, 가용성, 지연 시간 선택은 모두 청구서를 바꿉니다.
