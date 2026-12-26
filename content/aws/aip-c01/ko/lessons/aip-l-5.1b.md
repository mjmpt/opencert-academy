---
id: aip-l-5.1b
exam: aip-c01
exam_version: exam guide AIP-C01 (no version number or date shown on the guide pages read)
objective_ids:
- aip-5.1
lang: ko
title: 휴먼 평가, 프롬프트 테스트, 프로덕션 변형을 이용한 온라인 A/B 테스트
summary: 휴먼 기반 평가 작업, Prompt management 버전 테스트, 통제된 트래픽 이동을 사용하는 SageMaker AI 다중 변형 A/B 테스트로 GenAI 변경 사항을 검증하는 방법을 설명합니다.
origin: ai-draft
sources:
- url: https://docs.aws.amazon.com/bedrock/latest/userguide/evaluation-human.html
  title: Creating a model evaluation job that use human workers in Amazon Bedrock
  checked: 2026-12-06
  expect:
  - human workers
  - Manage a work team
- url: https://docs.aws.amazon.com/bedrock/latest/userguide/prompt-management-test.html
  title: Test a prompt using Prompt management
  checked: 2026-12-06
  expect:
  - promptVariables field
  - Create version
- url: https://docs.aws.amazon.com/sagemaker/latest/dg/model-ab-testing.html
  title: Testing models with production variants
  checked: 2026-12-06
  expect:
  - TargetVariant parameter
  - production variants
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
금융 자문 팀은 두 가지 업데이트를 준비하고 있습니다. 하나는 Amazon Bedrock Prompt management에서 고객에게 보이는 프롬프트 템플릿을 수정한 것이고, 다른 하나는 Amazon SageMaker AI에 배포된 새로 미세 조정한 모델입니다. 자동 평가 작업은 유망한 점수를 보여 주었지만, 제품 검토자들은 자동 평가기가 놓친 미묘한 어조와 서식 회귀를 지적했습니다. 동시에 플랫폼 신뢰성 엔지니어는 프로덕션 지연 시간과 정확도를 먼저 검증하지 않고는 실시간 트래픽 100%를 새 SageMaker 모델로 한꺼번에 옮기지 않으려고 합니다. 두 업데이트를 안전하게 검증하려면 휴먼 평가, 반복 가능한 프롬프트 테스트, 통제된 다중 변형 A/B 테스트를 결합해야 합니다.
:::

## 알아야 할 핵심 내용

### 휴먼 기반 모델 평가 작업

자동 지표와 LLM 심사자는 선별 속도를 높이지만, 도메인의 미묘한 차이, 브랜드 어조, 세밀한 컴플라이언스 기대치를 항상 포착하지는 못합니다. Amazon Bedrock은 휴먼 작업자를 사용하는 모델 평가 작업을 지원하므로, 자사 직원이나 업계 분야 전문가가 출력을 검토하고 평점과 선호도를 제공할 수 있습니다.

Amazon Bedrock에서 휴먼 기반 평가 작업을 설정하려면 세 가지 운영 요소가 필요합니다.

- **작업 팀 관리.** 작업을 할당하기 전에 Amazon Bedrock 안에서 휴먼 평가자로 구성된 작업 팀을 만들고 관리합니다.
- **사용자 지정 프롬프트 데이터 세트.** 휴먼 평가 작업은 검토자가 판단해야 하는 프롬프트와 시나리오에 맞춘 사용자 지정 프롬프트 데이터 세트를 사용합니다.
- **작업 수명 주기 운영.** 생성된 뒤에는 실행 중이거나 완료된 휴먼 평가 작업을 목록으로 조회하고, 필요하면 작업을 조기에 중지하고, 더 이상 쓸모없는 작업을 삭제하며, 완료된 결과를 Amazon Bedrock 콘솔이나 Amazon S3에서 검토할 수 있습니다.

### Amazon Bedrock Prompt management에서 프롬프트 테스트하기

프로덕션으로 프롬프트 편집을 승격하기 전에, Amazon Bedrock Prompt management를 사용하면 콘솔이나 API에서 수정 가능한 `Prompt draft`와 변경 불가능한 `Versions`를 모두 테스트할 수 있습니다. 콘솔 Prompt builder에서는 `Configurations` 창에서 모델을 선택하고, `Test variables`에 값을 입력한 뒤, `Test window` 창에서 `Run`을 선택합니다. 테스트 변수 값은 임시이며, 프롬프트를 저장할 때 저장되지 않는다는 점에 유의하세요. 초안이 기대대로 동작하면 `Create version`을 선택하여 프로덕션 사용을 위한 변경 불가능한 스냅샷을 만듭니다.

관리되는 프롬프트는 세 가지 런타임 통합 경로에서도 테스트할 수 있습니다.

- **직접 런타임 API 호출.** `InvokeModel`, `InvokeModelWithResponseStream`, `Converse`, `ConverseStream`의 `modelId` 매개변수에 프롬프트의 ARN(버전 포함)을 전달하고, `promptVariables`(`{"variable_name": {"text": "value"}}`)에 변수 값을 제공합니다. `messages`와 `system`은 프롬프트 템플릿 안에 있으므로, 프롬프트를 직접 호출할 때는 생략합니다.
- **`Converse`와 `ConverseStream`에 대한 Prompt management 제한.** 관리되는 프롬프트 ARN과 함께 `additionalModelRequestFields`, `inferenceConfig`, `system`, `toolConfig`를 전달할 수 없습니다. 포함한 `messages`는 프롬프트에 이미 정의된 메시지 뒤에 추가됩니다. `guardrailConfig`를 전달하면 가드레일은 전체 프롬프트를 평가합니다. 단, `ContentBlock` 안에 `guardContent` 블록을 사용하면 가드레일 평가를 그 블록들로만 엄격히 제한할 수 있습니다.
- **플로우와 에이전트.** 플로우 안에서는 `CreateFlow` 또는 `UpdateFlow`를 통해 `promptArn`을 참조하는 `PromptNode`를 포함하고, `InvokeFlow`로 테스트합니다. 에이전트의 경우 콘솔 테스트 창에서 프롬프트와 버전을 가져오거나, `InvokeAgent`의 `inputText`에 프롬프트 텍스트를 전달합니다.

### SageMaker AI 프로덕션 변형을 이용한 온라인 A/B 테스트

오프라인 테스트로는 실제 프로덕션 트래픽 패턴, 실시간 페이로드에서의 지연 시간, 사용자 행동을 측정할 수 없습니다. Amazon SageMaker AI에서 모델을 호스팅할 때 다중 변형 엔드포인트를 사용하면, 하나의 엔드포인트 뒤에 여러 `production_variant` 구성을 배포할 수 있습니다. 각 변형은 자체 모델 아티팩트, 컨테이너 이미지, 인스턴스 유형, 초기 인스턴스 수를 참조합니다.

SageMaker AI는 검증 중 요청을 라우팅하는 두 가지 방법을 지원합니다.

- **가중 트래픽 분배.** 엔드포인트 구성(`create_endpoint_config` 또는 `endpoint_from_production_variants`)에서 각 변형에 `initial_weight`를 할당합니다. `Variant1`과 `Variant2` 모두에 `initial_weight=1`을 설정하면 들어오는 요청이 50/50(각각 `1/2`)으로 나뉩니다.
- **직접 변형 지정.** `InvokeEndpoint` 호출에서 `TargetVariant`를 지정하면, 무작위 트래픽 분배를 무시하고 해당 요청을 특정 변형으로 강제합니다. 이를 통해 QA 스위트나 내부 카나리 클라이언트는 일반 사용자에게 노출하기 전에 `Variant2`를 테스트할 수 있습니다.

각 추론 응답에는 그 요청을 처리한 변형이 표시되며, SageMaker AI는 변형별로 `Latency`와 `Invocations` 같은 CloudWatch 지표를 내보냅니다. `Variant1`과 `Variant2` 사이에서 비즈니스 지표와 ML 지표(정확도, 정밀도, 재현율, F1 점수, ROC/AUC 등)를 비교한 뒤, `UpdateEndpointWeightsAndCapacities`를 사용하여 트래픽을 점진적으로 옮깁니다(예: 50/50에서 25/75로, 최종적으로 0/100으로). 엔드포인트를 다시 만들거나 중단하지 않습니다. `Variant2`가 트래픽 100%를 깔끔하게 처리하면, 엔드포인트를 안전하게 업데이트하고 `Variant1`을 삭제할 수 있습니다.

### 버전 간 회귀 테스트와 품질 게이트

프로덕션 GenAI 파이프라인은 승격 전에 변경 불가능한 아티팩트와 반복 가능한 검사를 짝지어야 합니다. `Create version`으로 프롬프트 편집을 고정하고, 고정된 `promptVariables`로 `Converse`에 대해 자동 테스트 스위트를 실행하고, 미묘한 예외 상황은 휴먼 기반 평가 작업 팀을 통해 검토하고, 실시간 SageMaker 롤아웃은 `TargetVariant` 스모크 테스트와 가중치 기반 `UpdateEndpointWeightsAndCapacities` 이동 뒤에 두도록 게이팅하면, 팀은 모든 릴리스에서 일관된 품질 게이트를 적용할 수 있습니다.

| 검증 메커니즘 | 대상 아티팩트 | 트래픽 또는 데이터 세트 | 주요 제어 매개변수 또는 작업 |
|---|---|---|---|
| Prompt management 콘솔 테스트 | `Prompt draft` 또는 `Versions` | 임시 `Test variables` | `Run`이 통과한 뒤 `Create version` |
| Prompt management `Converse` 테스트 | 관리되는 프롬프트 ARN(`prompt/ID:VERSION`) | 자동 `promptVariables` 스위트 | `modelId`를 프롬프트 ARN으로 설정, `promptVariables` |
| 휴먼 기반 모델 평가 | 도메인 작업에 대한 모델 출력 | 작업 팀이 있는 사용자 지정 프롬프트 데이터 세트 | 작업 팀 관리, 작업 생성/목록/중지/삭제 |
| SageMaker `TargetVariant` 라우팅 | 실시간 엔드포인트의 특정 모델 변형 | 격리된 테스트 또는 카나리 요청 | `InvokeEndpoint`의 `TargetVariant` |
| SageMaker 가중 A/B 롤아웃 | 여러 `production_variant` 후보 | 실시간 프로덕션 트래픽 비율 | `UpdateEndpointWeightsAndCapacities` |

## 실무 작동 방식

릴리스 워크플로는 먼저 `bedrock-runtime`을 사용하여 버전이 지정된 프롬프트를 검증하고, 그다음 `TargetVariant`로 새 SageMaker 모델 변형을 직접 검증한 뒤, `update_endpoint_weights_and_capacities`로 실시간 프로덕션 가중치를 이동합니다.

```python
import boto3

bedrock_runtime = boto3.client("bedrock-runtime", region_name="us-east-1")
sm_runtime = boto3.client("sagemaker-runtime", region_name="us-east-1")
sm = boto3.client("sagemaker", region_name="us-east-1")

prompt_resp = bedrock_runtime.converse(
    modelId="arn:aws:bedrock:us-east-1:111122223333:prompt/PROMPT_ID:VERSION",
    promptVariables={
        "customer_tier": {"text": "enterprise"},
        "topic": {"text": "portfolio rebalance"},
    },
)
print("Prompt test output:", prompt_resp["output"]["message"]["content"][0]["text"])

endpoint_name = "advisory-model-ab-endpoint"
variant_resp = sm_runtime.invoke_endpoint(
    EndpointName=endpoint_name,
    ContentType="text/csv",
    Body="0.42,1.18,3.05",
    TargetVariant="Variant2",
)
print("Targeted variant:", variant_resp["InvokedProductionVariant"])

sm.update_endpoint_weights_and_capacities(
    EndpointName=endpoint_name,
    DesiredWeightsAndCapacities=[
        {"VariantName": "Variant1", "DesiredWeight": 25},
        {"VariantName": "Variant2", "DesiredWeight": 75},
    ],
)
```

가중치를 업데이트하기 전에 팀은 CloudWatch에서 변형별 `Invocations`와 `Latency`를 정확도 및 F1 지표와 함께 확인합니다. 75% 트래픽에서 `Variant2`가 `Variant1`보다 나은 성능을 보이면, 가중치를 `0`과 `1`로 설정하여 `update_endpoint_weights_and_capacities`를 한 번 더 호출해 요청 100%를 `Variant2`로 보낸 뒤 `Variant1`을 제거합니다.

:::predict 새 운영 환경 variant에서 프롬프트 평가 점수는 높아졌지만 검토자는 반복적으로 발생하는 지원 사례의 답변이 나빠졌다고 보고합니다. 트래픽을 전환하기 전에 릴리스 담당자는 무엇을 해야 합니까?
현재 버전과 후보 버전으로 같은 대표 지원 사례를 실행하고, 사람의 평가와 실패 사례를 검토하십시오. 회귀 원인을 파악할 때까지 트래픽 전환을 보류하십시오. 종합 점수만으로 특정 사례가 여전히 적절하다고 판단할 수 없습니다.
:::

```oca-lab
{
  "id": "aip-c01-eval-review-001",
  "type": "branch",
  "title": "평가 회귀 검토",
  "start": "first",
  "nodes": {
    "first": {
      "prompt": "retrieve-only 실행에서 관련 지원 구절을 찾았지만 생성된 답변의 groundedness가 낮습니다. 검토자는 다음으로 무엇을 살펴봐야 합니까?",
      "choices": [
        {
          "label": "생성된 답변을 검색된 구절과 비교하고 generation 설정을 살펴봅니다.",
          "verdict": "best",
          "outcome": "검토의 초점이 회귀가 나타난 단계에 맞춰집니다.",
          "explain": "검색 결과가 관련성이 있으므로 다음으로 맥락이 답변에 사용된 방식을 확인하는 것이 유용합니다.",
          "next": "second"
        },
        {
          "label": "답변을 검토하지 않고 검색 결과 수를 늘립니다.",
          "verdict": "avoid",
          "outcome": "낮은 groundedness의 원인은 여전히 설명되지 않습니다.",
          "explain": "근거상 관련 구절은 이미 검색되었습니다."
        }
      ]
    },
    "second": {
      "prompt": "후보 버전의 전체 점수는 더 높지만 사람 검토자는 반복되는 지원 사례의 결과가 나빠졌다고 판단합니다. 안전한 릴리스 결정은 무엇입니까?",
      "choices": [
        {
          "label": "종합 점수가 높아졌으므로 트래픽을 전환합니다.",
          "verdict": "avoid",
          "outcome": "특정 사례의 회귀가 사용자에게 노출될 수 있습니다.",
          "explain": "종합 점수만으로 이미 확인된 반복 실패가 해결되지는 않습니다."
        },
        {
          "label": "전환을 보류하고 해당 지원 사례에서 두 버전을 비교합니다.",
          "verdict": "best",
          "outcome": "릴리스 결정에 보고된 회귀에 대한 근거가 반영됩니다.",
          "explain": "트래픽을 바꾸기 전에 대표 사례와 사람의 평가를 검토합니다."
        }
      ]
    }
  }
}
```

:::warning 흔한 실수
- **콘솔의 `Test variables`가 프롬프트와 함께 저장된다고 가정하는 것.** Prompt management의 테스트 변수 값은 임시이며 저장 시 사라집니다. 회귀 입력은 테스트 스위트 코드에 저장하세요.
- **`Converse`에서 관리되는 프롬프트 ARN과 함께 `inferenceConfig`나 `system`을 전달하는 것.** `modelId`가 Prompt management ARN이면 Amazon Bedrock은 `additionalModelRequestFields`, `inferenceConfig`, `system`, `toolConfig`를 거부합니다.
- **관리되는 프롬프트에서 `guardrailConfig` 범위를 잘못 이해하는 것.** `guardrailConfig`를 제공하면, `guardContent` 블록이 특정 `ContentBlock` 항목으로 범위를 좁히지 않는 한 가드레일은 전체 프롬프트에 적용됩니다.
- **A/B 이동 중에 가중치 대신 엔드포인트 구성을 수정하는 것.** 엔드포인트를 다시 만들지 않고 실시간으로 트래픽 비율을 조정하려면 `UpdateEndpointWeightsAndCapacities`를 사용하세요.
- **`TargetVariant`가 엔드포인트 가중치 분배를 따른다고 가정하는 것.** `InvokeEndpoint`에서 `TargetVariant`를 전달하면 무작위 트래픽 분배를 무시하고, 해당 호출을 지정된 변형에만 보냅니다.
:::

:::exam-lens 시험 핵심 포인트
- 휴먼 기반 모델 평가 작업이 자동 지표를 언제 보완하는지, 그리고 관리되는 작업 팀과 사용자 지정 프롬프트 데이터 세트가 필요하다는 점을 알아야 합니다.
- `Converse`를 통해 Prompt management 프롬프트를 호출하는 방법(`modelId`를 프롬프트 ARN으로 설정, `promptVariables` 맵)과 금지된 요청 필드 네 가지(`additionalModelRequestFields`, `inferenceConfig`, `system`, `toolConfig`)를 기억하세요.
- SageMaker AI 다중 변형 A/B 테스트를 이해하세요. 같은 `initial_weight`는 트래픽을 고르게 나누고, `TargetVariant`는 직접 호출에 대해 가중 라우팅을 무시하며, `UpdateEndpointWeightsAndCapacities`는 엔드포인트 다운타임 없이 트래픽을 실시간으로 이동합니다(예: 50/50에서 25/75, 0/100으로).
- 이전 변형을 폐기하기 전에 CloudWatch의 변형별 `Latency`와 `Invocations`가 트래픽 분배와 성능을 어떻게 확인하는지 알아야 합니다.
:::

## 요약

- Amazon Bedrock의 휴먼 기반 모델 평가 작업은 전문가의 사람 판단이 필요할 때 관리되는 작업 팀과 사용자 지정 프롬프트 데이터 세트를 사용합니다.
- Prompt management를 사용하면 임시 변수로 초안을 테스트하고, `Create version`으로 버전을 스냅샷으로 저장하며, `Converse`, 플로우(`PromptNode`), `InvokeAgent`를 통해 버전을 호출할 수 있습니다.
- `Converse`에서 관리되는 프롬프트를 호출할 때는 `system`, `inferenceConfig`, `toolConfig`, `additionalModelRequestFields`를 생략해야 하며, 추가 `messages`는 덧붙일 수 있습니다.
- SageMaker AI 프로덕션 변형은 초기 트래픽 가중치, `TargetVariant` 재정의, CloudWatch 변형별 지표, 실시간 `UpdateEndpointWeightsAndCapacities` 이동을 통해 다운타임 없는 A/B 테스트를 가능하게 합니다.
