---
id: aip-l-2.2
exam: aip-c01
exam_version: exam guide AIP-C01 (no version number or date shown on the guide pages read)
objective_ids:
- aip-2.2
lang: ko
title: 파운데이션 모델 배포 옵션과 Bedrock 서비스 티어
summary: Amazon Bedrock 엔드포인트, 온디맨드 추론, Provisioned Throughput, 사용자 지정 모델 배포, 서비스 티어, SageMaker AI 실시간 엔드포인트 중에서 선택하는 방법을 설명합니다.
origin: ai-draft
sources:
- url: https://docs.aws.amazon.com/bedrock/latest/userguide/endpoints.html
  title: Inference endpoints supported by Amazon Bedrock
  checked: 2026-12-06
  expect:
  - underlying Mantle inference engine
  - Cross-region inference
- url: https://docs.aws.amazon.com/bedrock/latest/userguide/prov-throughput.html
  title: Increase model invocation capacity with Provisioned Throughput in Amazon Bedrock
  checked: 2026-12-06
  expect:
  - Model Units
  - commitment term
- url: https://docs.aws.amazon.com/bedrock/latest/userguide/deploy-custom-model-on-demand.html
  title: Deploy a custom model for on-demand inference
  checked: 2026-12-06
  expect:
  - CreateCustomModelDeployment API operation
  - custom model deployment
- url: https://docs.aws.amazon.com/sagemaker/latest/dg/realtime-endpoints.html
  title: Real-time inference
  checked: 2026-12-06
  expect:
  - interactive, low latency requirements
  - enhanced metrics for inference endpoints
- url: https://docs.aws.amazon.com/bedrock/latest/userguide/service-tiers-inference.html
  title: Service tiers for optimizing performance and cost
  checked: 2026-12-06
  expect:
  - Reserved, Priority, Standard, and Flex
  - Priority tier requests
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
한 기업의 엔지니어링 그룹이 같은 분기에 세 가지 생성형 AI 워크로드를 출시하려고 합니다. 첫째는 엄격한 지연 시간 목표가 있는 고객 대상 지원 어시스턴트입니다. 둘째는 낮 시간대에 트래픽이 몰리는 미세 조정된 Amazon Nova Pro 모델 기반의 내부 티켓 라우팅 시스템입니다. 셋째는 사용자 지정 GPU 분할과 컨테이너 수준 모니터링이 필요한 자체 오픈 웨이트 모델입니다. 모든 워크로드를 표준 온디맨드 호출에 올리면 오전 피크 때 스로틀링이 발생하고, 간헐적인 워크로드에 고정 용량을 구매하면 예산이 낭비됩니다. 아키텍트는 각 워크로드에 맞는 Bedrock 엔드포인트, 용량 모델, 서비스 티어 또는 SageMaker AI 호스팅 옵션을 골라야 합니다.
:::

## 알아야 할 핵심 내용

### bedrock-runtime과 bedrock-mantle 엔드포인트 중 선택하기

Amazon Bedrock은 두 가지 추론 엔드포인트를 제공합니다. `bedrock-runtime.{region}.amazonaws.com`과 `bedrock-mantle.{region}.api.aws`입니다. 둘 다 **기반 Mantle 추론 엔진**에서 실행되며, 같은 모델에 대해 토큰당 요금이 동일합니다. 따라서 비용이 아니라 필요한 API와 운영 기능을 기준으로 선택합니다. 같은 애플리케이션에서 용도에 따라 두 엔드포인트를 모두 호출할 수도 있습니다.

대부분의 새 워크로드에서 권장하는 기본값인 **`bedrock-runtime`**은 다음이 필요할 때 사용합니다:

- Bedrock 고유의 `InvokeModel`, `Converse`, `ConverseStream` API와, `/openai/v1` 경로를 통한 OpenAI 호환 Chat Completions 및 Responses API, 그리고 Anthropic Messages API.
- Guardrails, 지능형 프롬프트 라우팅, **교차 리전 추론**(지역별 및 글로벌 프로파일)처럼 이 엔드포인트에서만 쓸 수 있는 Amazon Bedrock 기능.
- IAM 주체별 사용량 귀속, 요청별 메타데이터 태깅, 애플리케이션 추론 프로파일을 통한 계정별 고정 RPM 및 TPM 할당량.

OpenAI 호환 Responses API에서 `bedrock-runtime`을 쓸 때는 세 가지 주요 제약을 기억하세요. 호출은 엄격하게 동기식입니다(`background=true`는 400 오류로 실패합니다). 지원되는 모델의 웹 검색을 제외하면 서버 측 도구와 사전 구성된 도구를 쓸 수 없습니다. 대상으로 애플리케이션 추론 프로파일을 지정하면 400 오류가 반환됩니다(시스템 정의 지역별 및 글로벌 교차 리전 프로파일은 정상적으로 작동합니다).

서버 측 또는 사전 구성된 도구, 비동기 장기 실행 Responses 요청(`background=true`), 워크로드 격리와 애플리케이션 수준 비용 귀속을 위한 Projects 및 Workspaces가 필요하거나, `bedrock-mantle`에서만 쓸 수 있는 모델을 사용해야 할 때는 **`bedrock-mantle`**(`bedrock-mantle:CreateInference`로 권한 부여)을 사용합니다. `bedrock-mantle`은 계정별 고정 할당량 대신 고급 스케줄링과 작업 큐잉을 사용하여 초기 처리량 한도를 더 높게 제공합니다. 다만 진행 중인 워크로드가 끝날 때까지 요청이 잠시 대기열에 들어갈 수 있습니다. 두 엔드포인트 모두 AWS SigV4와 Bedrock API 키를 지원하며, VPC 안에서 PrivateLink 인터페이스 엔드포인트를 통해 호출하면 NAT 게이트웨이와 인터넷 게이트웨이의 데이터 송신 요금을 피할 수 있습니다.

### 온디맨드 추론과 사용자 지정 모델 배포

표준 온디맨드 추론은 예약된 컴퓨팅 없이 입력 및 출력 토큰마다 요금을 부과합니다. 이전에는 미세 조정되었거나 가져온 사용자 지정 모델을 호출하려면 Provisioned Throughput이 필요했습니다. 이제 Amazon Bedrock은 2025년 7월 16일 이후에 사용자 지정되었거나 SageMaker AI에서 학습되어 가져온 사용자 지정 Amazon Nova 모델에 대해 온디맨드 추론용 **사용자 지정 모델 배포**도 지원합니다.

현재 문서에 나온 리전 및 베이스 모델 지원은 다음과 같이 구체적입니다:

- **미국 동부(N. Virginia):** Amazon Nova Lite, Amazon Nova 2 Lite, Amazon Nova Micro, Amazon Nova Pro.
- **미국 서부(Oregon):** Meta Llama 3.3 70B Instruct.

고유한 배포 이름, 사용자 지정 모델 ARN, 선택 설명과 태그, 멱등성을 위한 `clientRequestToken`을 전달하여 **`CreateCustomModelDeployment` API 작업**(또는 CLI `aws bedrock create-custom-model-deployment`)으로 사용자 지정 모델을 배포합니다. 상태가 `Active`가 되면 반환된 `customModelDeploymentArn`을 추론 호출의 `modelId` 매개변수로 전달합니다. 배포를 삭제(`DeleteCustomModelDeployment`)하면 되돌릴 수 없으며, 기반 사용자 지정 모델을 삭제하지 않고도 해당 엔드포인트의 온디맨드 추론이 중단됩니다.

### Model Unit 기반 Provisioned Throughput

워크로드에 고정된 시간당 요율로 보장된 처리량이 필요하거나, 온디맨드 배포 자격이 없는 사용자 지정 모델을 쓸 때는 **Provisioned Throughput**을 구매합니다. 요금은 다음 세 가지 요소에 따라 달라집니다:

1. **선택한 모델.** 사용자 지정 모델의 시간당 요금은 사용자 지정의 기반이 된 베이스 모델과 같습니다.
2. **Model Unit(MU) 수.** 각 MU는 해당 모델에 대해 분당 처리되는 입력 토큰과 분당 생성되는 출력 토큰의 고정 용량을 제공합니다.
3. **약정 기간.** 약정 없음(언제든 삭제 가능), 1개월, 6개월 중에서 선택합니다. 약정 기간이 길수록 시간당 할인율이 커지며, 약정 기간이 끝나기 전에는 Provisioned Throughput을 삭제할 수 없습니다. Provisioned Throughput을 삭제할 때까지 요금이 계속 청구됩니다.

### Bedrock 서비스 티어: Reserved, Priority, Standard, Flex

Amazon Bedrock에서 베이스 모델 추론을 할 때, 네 가지 서비스 티어가 비용, 지연 시간, 가용성을 최적화합니다. 선택 사항인 `"service_tier"` 매개변수(`"reserved"`, `"priority"`, `"default"`, `"flex"`)로 요청마다 티어를 고를 수 있습니다:

- **Reserved 티어(`"reserved"`).** 미션 크리티컬 애플리케이션을 위해 99.5% 가동 시간을 목표로 합니다. 1개월 또는 3개월 약정을 사용하며, 1K TPM 단위로 월별 청구됩니다. 입력 TPM(최소 100,000)과 출력 TPM(최소 10,000)을 따로 할당하며, 초과 트래픽은 자동으로 Standard 티어로 넘어갑니다. Reserved 용량은 온디맨드 할당량과 별개입니다. 프롬프트 캐싱을 사용할 때는 TPM 크기를 정할 때 CloudWatch의 `InputTokenCount`와 `CacheWriteInputTokens`를 합산해야 합니다. 이용하려면 AWS 계정 팀과 협의해야 하며, 계정 관리자의 도움을 받아 삭제할 때까지 요금이 계속 청구됩니다.
- **Priority 티어(`"priority"`).** 사전 예약 없이 Standard보다 높은 요금을 내고 가장 빠른 응답 시간을 제공합니다. **Priority 티어 요청**은 Standard 및 Flex 요청보다 우선 처리되므로, 24시간 용량 예약까지는 필요하지 않은 고객 대상 워크플로에 잘 맞습니다.
- **Standard 티어(`"default"` 또는 생략).** 일상적인 생성, 분석, 문서 처리에서 일관된 성능을 제공하는 기본 티어입니다.
- **Flex 티어(`"flex"`).** 모델 평가, 요약, 에이전트 백그라운드 작업처럼 처리 시간이 길어져도 괜찮은 워크로드에 할인된 요금을 제공합니다.

Priority, Standard, Flex는 온디맨드 모델 할당량을 공유합니다. 어떤 티어가 요청을 처리했는지는 API 응답, AWS CloudTrail 이벤트, CloudWatch 지표의 `ModelId`, `ServiceTier`, `ResolvedServiceTier`로 확인할 수 있습니다. ResolvedServiceTier는 Reserved에서 Standard로 넘어간 초과 트래픽처럼 실제로 요청을 처리한 티어를 기록합니다.

### 사용자 지정 호스팅을 위한 SageMaker AI 실시간 엔드포인트

관리형 Bedrock 호스팅 이상으로 인프라와 컨테이너를 완전히 제어해야 할 때는, **대화형 저지연 요구 사항**이 있는 워크로드를 **Amazon SageMaker AI 실시간 엔드포인트**로 처리합니다. 모델을 자동 확장, 다중 인스턴스 풀, GPU 분할, 어댑터 추론 구성 요소, SageMaker Clarify를 활용한 온라인 설명 가능성, OpenAI 호환 API를 지원하는 완전 관리형 호스팅 인스턴스에 배포하며, 인스턴스와 컨테이너별로 **추론 엔드포인트용 향상된 지표**를 제공합니다.

## 실무 작동 방식

`us-east-1`에 있는 미세 조정된 Amazon Nova Pro 티켓 라우팅 모델의 경우, 팀은 24시간 Provisioned Throughput 비용을 내는 대신 `CreateCustomModelDeployment`로 온디맨드 배포를 하고, 호출자의 긴급도에 따라 표준 런타임 요청에 `"service_tier": "priority"` 또는 `"flex"`를 설정합니다. 아래 Python `boto3` 예시는 온디맨드 추론용 사용자 지정 모델을 배포하고 `bedrock-runtime`으로 호출합니다:

```python
import uuid
import boto3

REGION = "us-east-1"
CUSTOM_MODEL_ARN = "arn:aws:bedrock:us-east-1:111122223333:custom-model/nova-pro-tickets"

control_client = boto3.client("bedrock", region_name=REGION)
runtime_client = boto3.client("bedrock-runtime", region_name=REGION)

deployment = control_client.create_custom_model_deployment(
    modelDeploymentName="ticket-router-prod",
    modelArn=CUSTOM_MODEL_ARN,
    description="On-demand deployment for ticket classification",
    tags=[
        {"key": "Environment", "value": "Production"},
        {"key": "Project", "value": "TicketRouter"},
    ],
    clientRequestToken=f"deployment-{uuid.uuid4()}",
)

deployment_arn = deployment["customModelDeploymentArn"]
print(f"Created deployment: {deployment_arn}")

# Once status becomes Active, pass deployment_arn as modelId
response = runtime_client.converse(
    modelId=deployment_arn,
    messages=[
        {
            "role": "user",
            "content": [{"text": "Classify ticket: VPN drops every 10 minutes."}],
        }
    ],
)
print(response["output"]["message"]["content"][0]["text"])
```

아키텍트는 세 워크로드를 다음과 같이 매핑합니다:

1. **고객 대상 지원 채팅:** Guardrails와 교차 리전 추론을 위해 `bedrock-runtime`을 사용합니다. 낮은 지연 시간이 필요한 피크에는 Priority 티어(`"service_tier": "priority"`)를, 99.5% 가용성 목표와 일관된 고 TPM 수요가 1개월 또는 3개월 예약을 정당화하면 Reserved 티어를 선택합니다.
2. **미세 조정된 Nova Pro 티켓 분류기:** 낮 시간대 급증 중에는 토큰당 요금만 내고 유휴 상태의 시간당 Model Unit 요금을 피하도록, `us-east-1`에서 `CreateCustomModelDeployment`로 배포합니다.
3. **GPU 튜닝이 필요한 자체 오픈 웨이트 모델:** 인스턴스 자동 확장, GPU 파티션, 향상된 컨테이너 지표를 갖춘 SageMaker AI 실시간 엔드포인트에 배포합니다.

### 모델 배포 옵션 비교

| 옵션 | 청구 단위 | 가장 적합한 경우 | 핵심 제약 또는 주의 사항 |
|---|---|---|---|
| Bedrock 온디맨드 + 서비스 티어 | 토큰당 (Standard, Priority 프리미엄, Flex 할인) | 가변 트래픽과 혼합된 지연 시간 SLA | Priority, Standard, Flex가 온디맨드 할당량을 공유함 |
| Bedrock Reserved 티어 | 1K TPM당 월별 (1개월 또는 3개월) | 99.5% 가동 시간을 목표로 하는 미션 크리티컬 앱 | 최소 입력 100K TPM과 출력 10K TPM; Standard로 넘침 |
| 사용자 지정 모델 온디맨드 배포 | 토큰당 (컴퓨팅 예약 없음) | 간헐적으로 몰리는 사용자 지정 Nova 또는 Llama 3.3 70B 워크로드 | `us-east-1`과 `us-west-2` 및 자격이 있는 모델로 제한됨 |
| Bedrock Provisioned Throughput | Model Unit당 시간별 (0, 1, 6개월) | 꾸준한 고용량 또는 자격이 없는 사용자 지정 모델 | 약정 종료 전 삭제 불가; 삭제할 때까지 요금 청구 |
| SageMaker AI 실시간 엔드포인트 | 인스턴스 시간 | 사용자 지정 컨테이너, GPU 파티션, Clarify, 어댑터 | 인스턴스 선택과 확장 정책을 직접 관리함 |

:::predict 야간 문서 작업은 몇 분 안에 끝나지만 개발 엔드포인트는 하루 종일 할당된 상태입니다. 팀은 업무 시간 중 간헐적인 요청 급증을 예상합니다. 설계자는 어떤 배포 방식을 비교해야 합니까?
예상 사용률, 필요한 용량, latency 목표, 서비스 tier를 기준으로 on-demand 요금과 Provisioned Throughput을 비교합니다. 유휴 상태에서도 계속 할당된 용량은 비용이 더 들 수 있고, 워크로드가 지속적으로 일정한 처리량을 요구한다면 on-demand가 적합하지 않을 수 있습니다. 운영 환경 traffic을 옮기기 전에 실제 요청 패턴과 필요한 엔드포인트 동작을 기준으로 판단을 검증합니다.
:::
```oca-lab
{
  "id": "aip22-capacity-choice-v1",
  "type": "branch",
  "title": "추론 용량 계획 선택",
  "start": "first",
  "nodes": {
    "first": {
      "prompt": "지원 분류기는 짧게 몰아서 실행되고 긴 유휴 시간이 있으며, 고정 처리량 약정은 없습니다. 이 패턴에 맞는 초기 계획은 무엇입니까?",
      "choices": [
        {
          "label": "수요를 측정하기 전에 고정 용량을 구매합니다.",
          "verdict": "avoid",
          "outcome": "사용하지 않는 용량에도 비용을 지불할 수 있습니다.",
          "explain": "지속적인 수요나 처리량 목표가 정해지지 않았습니다."
        },
        {
          "label": "on-demand 추론으로 시작해 요청 패턴을 측정합니다.",
          "verdict": "best",
          "outcome": "유휴 용량을 예약하지 않고 기준 데이터를 얻습니다.",
          "explain": "워크로드가 간헐적이므로 측정한 사용량이 다음 용량 결정에 도움이 됩니다.",
          "next": "second"
        }
      ]
    },
    "second": {
      "prompt": "측정 결과 사용량이 꾸준히 높고 예측 가능한 용량이 필요합니다. 팀은 다음에 무엇을 평가해야 합니까?",
      "choices": [
        {
          "label": "용량 선택지를 비교하지 않고 기존 계획을 유지합니다.",
          "verdict": "avoid",
          "outcome": "현재 계획은 새 예측 가능성 요구를 충족하지 못할 수 있습니다.",
          "explain": "측정된 워크로드와 서비스 목표가 달라졌습니다."
        },
        {
          "label": "측정된 수요와 적용 가능한 서비스 tier를 기준으로 Provisioned Throughput을 비교합니다.",
          "verdict": "best",
          "outcome": "관찰된 부하와 필요한 서비스 동작을 근거로 결정합니다.",
          "explain": "용량 약정과 tier는 지속 사용량 및 latency 요구에 맞춰 평가해야 합니다."
        }
      ]
    }
  }
}
```

:::warning 흔한 실수
- **더 낮은 토큰 요금을 기대하고 `bedrock-mantle`을 선택하는 것.** 토큰당 요금은 `bedrock-runtime`과 `bedrock-mantle`에서 동일합니다. Guardrails 대 서버 측 도구, `background=true` 같은 기능을 기준으로 선택하세요.
- **Reserved 티어 크기를 정할 때 `CacheWriteInputTokens`를 무시하는 것.** 프롬프트 캐싱 쓰기 토큰은 `InputTokenCount`와 함께 Reserved TPM 예약에 포함됩니다. 이를 빼먹으면 예상치 못한 Standard 티어 초과가 발생합니다.
- **Responses API에 `bedrock-runtime`을 쓰면서 애플리케이션 추론 프로파일 ARN을 보내는 것.** 해당 엔드포인트는 Responses API 호출에서 애플리케이션 추론 프로파일을 400 오류로 거부합니다.
- **지원되지 않는 리전에 사용자 지정 모델을 온디맨드로 배포하는 것.** 사용자 지정 모델 온디맨드 배포는 `us-east-1`(Nova 모델)과 `us-west-2`(Llama 3.3 70B Instruct)로 제한됩니다.
- **트래픽을 측정하기 전에 약정형 Provisioned Throughput을 구매하는 것.** 1개월 또는 6개월 약정은 조기에 삭제할 수 없으며, 삭제할 때까지 요금이 계속 청구됩니다.
- **CloudWatch에서 `ResolvedServiceTier`를 간과하는 것.** `ServiceTier`만 모니터링하면 Reserved 트래픽이 Standard 티어로 넘치는 상황이 드러나지 않습니다.
:::

:::exam-lens 시험 핵심 포인트
- `bedrock-runtime`(InvokeModel, Converse, Guardrails, 지능형 프롬프트 라우팅, 교차 리전 프로파일)과 `bedrock-mantle`(서버 측 도구, `background=true` 비동기 Responses, Projects 및 Workspaces, 작업 큐잉)을 구분하세요.
- 네 가지 Bedrock 서비스 티어(`reserved`, `priority`, `default`, `flex`), Reserved 최소값(100K 입력 TPM, 10K 출력 TPM, 99.5% 가동 시간 목표, Standard 넘침), 공유 할당량과 별도 할당량을 알아 두세요.
- 사용자 지정 모델이 언제 온디맨드 배포(`CreateCustomModelDeployment`, `modelId`로 쓰는 `customModelDeploymentArn`) 자격을 갖는지, 그리고 언제 Provisioned Throughput(Model Unit, 0/1/6개월 약정)이 필요한지 알아 두세요.
- SageMaker AI 실시간 엔드포인트가 Bedrock 관리형 호스팅보다 나은 경우(GPU 파티션, 사용자 지정 컨테이너, 어댑터 추론 구성 요소, Clarify 설명 가능성, 인스턴스 수준 자동 확장)를 알아 두세요.
:::

## 요약

- `bedrock-runtime`과 `bedrock-mantle`은 Mantle 엔진과 토큰 요금을 공유합니다. API, Guardrails, 교차 리전 라우팅, 비동기 또는 서버 측 도구 요구 사항으로 엔드포인트를 고르세요.
- 서비스 티어로 요청마다 비용과 지연 시간을 조정하거나(`priority`는 속도, `default`는 일상 작업, `flex`는 배치형 작업에 할인), 전용 TPM을 예약할 수 있습니다(`reserved`).
- 사용자 지정 모델 온디맨드 배포는 `us-east-1`과 `us-west-2`에서 자격이 있는 Nova 및 Llama 3.3 70B 모델의 고정 시간당 요금을 없앱니다.
- Provisioned Throughput은 선택적으로 1개월 또는 6개월 약정을 두고 시간당 요금으로 Model Unit 용량을 보장합니다.
- 사용자 지정 컨테이너, GPU 파티셔닝, 인스턴스 수준 자동 확장 제어가 필요하면 SageMaker AI 실시간 엔드포인트가 여전히 알맞은 선택입니다.
