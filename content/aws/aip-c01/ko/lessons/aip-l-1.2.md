---
id: aip-l-1.2
exam: aip-c01
exam_version: exam guide AIP-C01 (no version number or date shown on the guide pages read)
objective_ids:
- aip-1.2
lang: ko
title: 파운데이션 모델 선택, 수명 주기 계획, 평가 및 프롬프트 라우팅
summary: 수명 주기 상태, 평가 작업, 지능형 프롬프트 라우팅을 사용하여 품질과 비용을 최적화하는 Amazon Bedrock 파운데이션 모델을 선택하고 비교하는 방법을 설명합니다.
origin: ai-draft
sources:
- url: https://docs.aws.amazon.com/bedrock/latest/userguide/model-lifecycle.html
  title: Model lifecycle
  checked: 2026-12-06
  expect:
  - GetFoundationModel
  - 15 days of inactivity
- url: https://docs.aws.amazon.com/bedrock/latest/userguide/prompt-routing.html
  title: Understanding intelligent prompt routing in Amazon Bedrock
  checked: 2026-12-06
  expect:
  - response quality difference
  - CreatePromptRouter
- url: https://docs.aws.amazon.com/bedrock/latest/userguide/evaluation.html
  title: Evaluate the performance of Amazon Bedrock resources
  checked: 2026-12-06
  expect:
  - judge model
  - built-in dataset
- url: https://docs.aws.amazon.com/bedrock/latest/userguide/models-supported.html
  title: Supported foundation models in Amazon Bedrock
  checked: 2026-12-06
  expect:
  - models at a glance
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
한 SaaS 팀은 현재 `us-east-1`의 단일 플래그십 파운데이션 모델에 모든 프롬프트를 보내는 문서 분류 파이프라인을 운영하고 있습니다. 지난 분기에는 이전 모델 버전이 제품 팀이 준비할 시간이 거의 없이 지원 중단(deprecation) 단계에 들어갔고, 단순 분류 트래픽이 늘면서 월간 추론 비용이 두 배가 되었습니다. 수석 아키텍트는 리전 및 기능 가용성을 추적하고, 수명 주기 점검을 자동화하고, 후보 모델을 엄격하게 평가하며, 답변 품질을 희생하지 않고 더 단순한 프롬프트를 저비용 모델로 라우팅하는 공식 선택 절차를 마련해야 합니다.
:::

## 알아야 할 핵심 내용

### 모델 지원, 기능 및 리전 가용성 확인하기

파운데이션 모델을 선택하기 전에 세 가지 기본 제약을 확인하십시오. 지원되는 리전, 지원되는 모달리티, 그리고 스트리밍, 사용자 지정, 프롬프트 라우팅 같은 기능 호환성입니다. Amazon Bedrock 문서에서 모델 ID, 지원 리전, 모달리티, 추론 파라미터, 기능 지원에 대한 세부 정보는 모델 한눈에 보기(models at a glance) 참조에 정리되어 있습니다.

프로그래밍 방식으로는 `ListFoundationModels`와 `GetFoundationModel` API를 사용하여 사용 가능한 모델과 메타데이터를 확인할 수 있습니다. 모델 ID를 프로덕션 구성에 고정하기 전에는 항상 모델 카드에서 제공업체별 기능과 수명 주기 약속을 확인하십시오.

### 모델 수명 주기 상태와 마이그레이션 계획

2026년 9월 7일 이후에 Amazon Bedrock에 출시된 모든 파운데이션 모델은 세 가지 상태의 수명 주기를 따르며, 이는 콘솔과 `GetFoundationModel` 및 `ListFoundationModels`가 반환하는 `modelLifecycle` 필드에 노출됩니다.

- **Active.** 제공업체가 이 버전을 적극적으로 지원합니다. 모든 신규 워크로드에는 Active 모델을 사용하십시오.
- **Legacy.** 모델의 퇴역이 예정되어 있습니다. 모델 카드에는 "EOL no sooner than date"(이 날짜 이전에는 EOL이 되지 않음)와 6개월(대부분의 모델) 또는 45일의 Legacy 고지 기간이 명시됩니다. Legacy가 시작되면 신규 고객은 해당 모델을 도입할 수 없고, 기존 고객은 15일 동안 비활성 상태가 지속되면 액세스를 잃을 수 있으며, 해당 모델에 대해 새 Provisioned Throughput 엔드포인트나 새 파인 튜닝 작업을 만들 수 없습니다. Legacy 단계에 들어가기 전에 모델을 사용자 지정했다면, 기존 온디맨드 또는 Provisioned Throughput 엔드포인트는 계속 사용할 수 있으며, 온디맨드 추론을 위해 새로운 사용자 지정 모델 배포를 만들 수도 있습니다.
- **EOL(End-of-Life, 지원 종료).** 모델이 모든 AWS 리전에서 제거되며, 제공업체와 별도의 개인 계약이 없다면 요청은 실패합니다. 마이그레이션은 자동으로 이루어지지 않습니다.

Bedrock의 수명 주기 날짜는 AWS 고유의 날짜이며, Anthropic이나 Cohere 같은 제공업체가 직접 발표한 날짜와 다를 수 있습니다. Bedrock 사용에 적용되는 것은 Amazon Bedrock 모델 카드에 있는 날짜뿐입니다. 또한 GPT-6.1 Sol은 별도의 Bedrock 최소 가용 기간 없이 OpenAI 자체 지원 중단 고지 기간과 수명 주기 조건을 따른다는 점에 유의하십시오.

### Amazon Bedrock 평가로 모델 비교하기

후보 모델 중에서 선택하려면 추측이 아니라 실제 작업을 대상으로 한 경험적 테스트가 필요합니다. Amazon Bedrock은 파운데이션 모델, Marketplace 모델, 사용자 지정 FM, 가져온 FM, 프롬프트 라우터, Provisioned Throughput을 사용하는 모델을 포괄하는 네 가지 평가 모드를 제공합니다.

- **프로그래밍 방식 자동 평가.** 작업에 맞춘 내장 데이터 세트나 자체 사용자 지정 프롬프트 데이터 세트를 사용하여 의미적 견고성 같은 지표를 계산합니다.
- **심판 모델 평가.** 두 번째 LLM을 심판 모델로 사용하여 응답을 빠르게 채점하고, 각 점수에 대한 서면 설명을 받습니다.
- **휴먼 워커 평가.** 뉘앙스나 도메인 판단이 중요할 때 응답을 내부 직원이나 업계 주제 전문가에게 보내 평가와 선호도를 수집합니다.
- **LLM을 사용한 RAG 평가.** 질의와 정답 기준 구절 및 답변을 함께 제공하여, 지식 기반이나 외부 RAG 소스의 검색 관련성과 응답 생성 품질을 모두 측정합니다.

| 평가 또는 선택 도구 | 주요 목적 | 필요한 입력 | 최적의 사용 사례 |
|---|---|---|---|
| 프로그래밍 방식 평가 | 계산된 정확도 및 견고성 점수 | 내장 데이터 세트 또는 사용자 지정 프롬프트 데이터 세트 | 후보 FM 전반에 대한 빠른 회귀 점검 |
| LLM-as-a-judge 평가 | 설명을 포함한 자동 품질 채점 | 프롬프트 데이터 세트와 심판 모델 | 사람의 병목 없이 정성적 평가 확장 |
| 휴먼 워커 평가 | 도메인 전문가의 평가와 선호도 | 프롬프트와 워크포스 팀 | 어조, 안전성, 위험도가 높은 도메인의 뉘앙스 |
| RAG 평가 | 검색과 생성의 일치 여부 | 질의와 정답 텍스트 및 답변 | 지식 기반의 종단 간 품질 검증 |
| 지능형 프롬프트 라우팅 | 요청별 동적 품질/비용 라우팅 | 같은 계열의 모델 정확히 두 개 | 단순하고 복잡한 영어 프롬프트가 섞인 경우 |

### 품질과 비용을 위한 지능형 프롬프트 라우팅

들어오는 트래픽에 쉬운 요청과 어려운 요청이 섞여 있다면, 모든 요청에 비싼 모델 하나를 호출하는 것은 예산 낭비입니다. Amazon Bedrock 지능형 프롬프트 라우팅은 각 요청에 대한 응답 품질을 예측하고 같은 모델 계열 안의 두 파운데이션 모델 사이에서 라우팅하는 단일 서버리스 엔드포인트를 제공합니다.

기본 제공 기본 프롬프트 라우터로 시작할 수 있습니다(리전에 따라 일부 Amazon Nova 및 Meta Llama 모델 사용). 또는 `CreatePromptRouter`, `GetPromptRouter`, `ListPromptRouters`, `DeletePromptRouter`를 사용하여 구성된 프롬프트 라우터를 만들 수 있습니다. 구성된 라우터에는 같은 계열의 모델이 정확히 두 개 필요합니다. 신뢰할 수 있는 기준선인 **폴백 모델**과 정확도를 높이거나 비용을 줄이기 위한 두 번째 모델입니다. **응답 품질 차이**라는 라우팅 기준을 정의합니다. 예를 들어 Amazon Nova Lite가 폴백 모델이고 응답 품질 차이를 10%로 설정하면, Nova Pro의 예측 품질이 Nova Lite보다 10%를 초과해 높을 때만 라우터가 프롬프트를 Amazon Nova Pro로 보냅니다.

프롬프트 라우터는 단일 리전 모델 ARN과 교차 리전 추론 프로필 접두사(예: `us.` 또는 `apac`)를 모두 지원합니다. 다만 문서에 명시된 제약 세 가지에 유의하십시오. 지능형 프롬프트 라우팅은 영어 프롬프트에만 최적화되어 있습니다. 애플리케이션 고유의 성능 데이터를 기반으로 라우팅 결정을 조정할 수 없습니다. 그리고 라우팅 효과는 초기 학습 데이터에 따라 달라지므로, 특수한 도메인은 프로덕션 배포 전에 항상 플레이그라운드에서 테스트하고 평가해야 합니다.

## 실무 작동 방식

SaaS 팀은 두 가지 통제를 구현합니다. 모델을 도입하기 전에 `modelLifecycle`을 확인하는 것과, `us-east-1`에 구성된 프롬프트 라우터를 만드는 것입니다. 이 라우터는 복잡한 분류 프롬프트에 대해 폴백 모델로 Amazon Nova Lite(`amazon.nova-lite-v1:0`)를, Amazon Nova Pro(`amazon.nova-pro-v1:0`)와 짝지어 사용합니다.

먼저 AWS CLI로 모델 수명 주기 상태를 확인합니다.

```bash
aws bedrock list-foundation-models \
  --region us-east-1 \
  --query "modelSummaries[*].{id:modelId,lifecycle:modelLifecycle.status}"
```

다음으로 `create-prompt-router` CLI 명령을 사용하여 구성된 프롬프트 라우터를 만듭니다. 이때 `responseQualityDifference`를 설정하고 Amazon Nova 계열의 두 모델을 모두 지정합니다.

```bash
aws bedrock create-prompt-router \
  --region us-east-1 \
  --prompt-router-name saas-triage-router \
  --models '[{"modelArn": "arn:aws:bedrock:us-east-1::foundation-model/amazon.nova-pro-v1:0"}]' \
  --fallback-model '[{"modelArn": "arn:aws:bedrock:us-east-1::foundation-model/amazon.nova-lite-v1:0"}]' \
  --routing-criteria '{"responseQualityDifference": 0.5}'
```

라우터를 만든 뒤에는 플레이그라운드에서 샘플 분류 프롬프트를 테스트하고, Bedrock 모델 평가 작업의 대상으로 프롬프트 라우터 자체를 제출합니다. 추론 응답 메타데이터에는 각 프롬프트를 어떤 모델이 처리했는지 나타나므로, 팀은 측정된 품질과 비용을 기준으로 `responseQualityDifference`를 조정할 수 있습니다.

:::predict 두 후보 모델이 지연 시간 목표를 충족하지만, 하나가 팀이 검토한 지원 사례에서 평가 결과가 더 좋습니다. 트래픽을 연결하기 전에 팀은 무엇을 해야 합니까?
평가 사례가 실제 워크로드와 필수 응답 동작을 대표하는지 확인하고 같은 조건에서 비용과 품질을 비교하십시오. 지원되는 모델 선택과 관찰된 품질 차이가 애플리케이션 승인 기준에 맞을 때만 routing을 구성하고, 테스트된 fallback을 문서화하십시오.
:::

평가 집합은 한 후보에게 유리한 프롬프트가 아니라 애플리케이션이 내려야 할 결정을 대표해야 합니다. 사례별 입력, 기대 동작, 채점 기준, 안전성 및 형식 요구를 보존하십시오. 같은 집합으로 후보 모델을 비교하십시오. 평균 비용이 낮아도 필수 응답 조건을 놓치면 이득이 아니며, 작은 집합에서 점수가 높아도 포함되지 않은 요청의 성능을 입증하지 못합니다. 결과로 모델을 고르기 전에 주제 전문가가 모호한 채점 기준을 정리하게 하십시오.

수명 주기 계획도 평가와 함께 세우십시오. 애플리케이션이 의존하는 모델 식별자와 수명 주기 상태를 기록하고, 공지를 검토하고 교체 경로를 테스트할 담당자를 지정하십시오. 프롬프트 routing은 설정된 동작에 따라 지원 모델로 요청을 보낼 수 있지만, 품질 차이와 비용이 자체 워크로드에 맞는지는 여전히 측정해야 합니다. fallback 동작을 명확히 하십시오. routed 모델이 요청을 처리하지 못하면 기대 응답 계약을 조용히 바꾸지 말고, 통제된 실패를 보고하거나 검토된 대안을 사용해야 합니다.

:::warning 흔한 실수
- **Amazon Bedrock이 EOL 모델을 자동으로 마이그레이션한다고 가정하는 것.** 모델이 EOL 날짜를 지나면 모든 AWS 리전에서 제거되며, 워크로드를 Active 모델로 업데이트하기 전까지 API 호출은 실패합니다.
- **외부 제공업체의 지원 중단 일정표에 의존하는 것.** 제공업체 발표는 Amazon Bedrock 모델 카드와 다를 수 있습니다. Bedrock 모델 카드와 `modelLifecycle` 필드를 추적하십시오.
- **Legacy 모델에 새로 파인 튜닝하거나 Provisioned Throughput을 적용하려는 것.** 모델이 Legacy 단계에 들어가면 두 가지 모두 차단되며, 비활성 계정은 15일 후 액세스를 잃을 수 있습니다.
- **테스트 없이 영어가 아닌 트래픽이나 매우 전문적인 트래픽에 지능형 프롬프트 라우팅을 사용하는 것.** 프롬프트 라우팅은 영어 프롬프트에만 최적화되어 있으며, 애플리케이션 텔레메트리로부터 동적으로 적응할 수 없습니다.
- **프롬프트 라우터에서 서로 다른 계열의 모델을 섞는 것.** 구성된 프롬프트 라우터에는 같은 모델 계열 안의 모델이 정확히 두 개 필요합니다.
:::

:::exam-lens 시험 핵심 포인트
- `modelLifecycle`의 세 가지 상태(`Active`, `Legacy`, `EOL`), 6개월과 45일의 Legacy 기간, 15일 비활성 규칙, 그리고 이전에 사용자 지정한 Legacy 모델에 대해 여전히 허용되는 작업을 알아야 합니다.
- 평가 모드를 요구 사항에 맞춰 선택할 수 있어야 합니다. 프로그래밍 방식 지표에는 내장 또는 사용자 지정 데이터 세트, 채점 설명에는 두 번째 LLM을 심판 모델로, 전문가 판단에는 휴먼 워커, RAG 평가에는 정답 데이터 세트를 사용합니다.
- `CreatePromptRouter`의 작동 방식을 이해해야 합니다. 폴백 모델 기준선, `responseQualityDifference` 임계값, 단일 리전과 교차 리전 프로필 지원, 같은 계열 모델 두 개라는 규칙이 여기에 해당합니다.
- `GetFoundationModel`과 `ListFoundationModels`는 수명 주기 상태를 프로그래밍 방식으로 노출하고, 모델 한눈에 보기에서는 리전, 모달리티, 기능 지원을 나열한다는 점을 기억하십시오.
:::

## 요약

- 모델을 선택하기 전에 모델 한눈에 보기와 `GetFoundationModel` 또는 `ListFoundationModels`로 리전 가용성, 모달리티, 기능 지원을 확인하십시오.
- `modelLifecycle` 필드와 모델 카드를 모니터링하여 EOL 날짜 이전에 Legacy 모델에서 마이그레이션하고 15일 비활성 기준을 피하십시오.
- Amazon Bedrock의 프로그래밍 방식, LLM-as-a-judge, 휴먼 워커, RAG 평가를 사용하여 후보 모델과 프롬프트 라우터를 객관적으로 비교하십시오.
- 기본 또는 구성된 지능형 프롬프트 라우터(`CreatePromptRouter`)를 사용하여, 폴백 모델과 `responseQualityDifference`로 같은 모델 계열 안에서 영어 요청을 동적으로 라우팅하십시오.
