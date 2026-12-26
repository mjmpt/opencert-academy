---
id: aip-l-4.1
exam: aip-c01
exam_version: exam guide AIP-C01 (no version number or date shown on the guide pages read)
objective_ids:
- aip-4.1
lang: ko
title: 'Amazon Bedrock의 비용 최적화: 토큰 계산, 캐싱, 라우팅, 배치, 증류'
summary: 모델 호출 전에 입력 토큰을 계산하고, 반복되는 프롬프트 접두사를 캐싱하고, 프롬프트를 동적으로 라우팅하고, 배치 작업을 실행하고, 모델을 증류하여 Amazon Bedrock의 추론 비용을 줄이는 방법을 설명합니다.
origin: ai-draft
sources:
- url: https://docs.aws.amazon.com/bedrock/latest/userguide/count-tokens.html
  title: Monitor your token usage by counting tokens before running inference
  checked: 2026-12-06
  expect:
  - CountTokens API
  - bedrock-mantle endpoint
- url: https://docs.aws.amazon.com/bedrock/latest/userguide/prompt-caching.html
  title: Prompt caching for faster model inference
  checked: 2026-12-06
  expect:
  - Implicit Prompt Caching
  - Explicit Prompt Caching
- url: https://docs.aws.amazon.com/bedrock/latest/userguide/batch-inference.html
  title: Process multiple prompts with batch inference
  checked: 2026-12-06
  expect:
  - InvokeModel or Converse API format
  - provisioned models
- url: https://docs.aws.amazon.com/bedrock/latest/userguide/prompt-routing.html
  title: Understanding intelligent prompt routing in Amazon Bedrock
  checked: 2026-12-06
  expect:
  - default prompt routers
  - response quality difference
- url: https://docs.aws.amazon.com/bedrock/latest/userguide/model-distillation.html
  title: Customize a model with distillation in Amazon Bedrock
  checked: 2026-12-06
  expect:
  - teacher model
  - invocation logs
- url: https://docs.aws.amazon.com/bedrock/latest/userguide/cost-management.html
  title: Track usage and costs in Amazon Bedrock
  checked: 2026-12-06
  expect:
  - Per-request metadata tagging
  - CUR 2.0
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
SaaS 고객 운영 팀은 세 가지 Amazon Bedrock 워크로드를 운영합니다. 첫째, 모든 사용자 턴에 3,500토큰짜리 시스템 프롬프트와 도구 카탈로그를 붙이는 대화형 지원 코파일럿입니다. 둘째, 지원 티켓 200,000건을 분류하는 야간 파이프라인입니다. 셋째, 모든 영문 FAQ와 복잡한 문제 해결 질문을 한 모델 계열에서 가장 비싼 모델로 보내는 질의 라우터입니다. 재무팀은 월 비용이 급격히 늘어난 원인으로, 계산되지 않은 과대 입력, 동일한 프롬프트 접두사의 전체 요금 재처리, 야간 배치 작업을 위한 동기식 실시간 호출, 과잉 프로비저닝된 모델 선택을 지적합니다. 프롬프트별 비용 귀속을 유지하면서 추론 비용을 줄이려면 Bedrock 토큰 계산, 프롬프트 캐싱, 지능형 프롬프트 라우팅, 배치 추론, 모델 증류를 적용해야 합니다.
:::

## 알아야 할 핵심 내용

### 추론 전에 토큰 비용 추정 및 귀속하기

입력 토큰과 출력 토큰 모두 추론 요금을 발생시키며, 분당 및 일일 할당량에 포함됩니다. `bedrock-runtime`의 `CountTokens` API는 추론을 실행하기 전에 요청이 소비할 정확한 입력 토큰 수를 계산하며, 요금이 청구되지 않습니다. 토큰화는 모델 계열마다 다르므로, 항상 대상 `modelId`와 함께 `invokeModel.body` JSON 문자열 또는 `converse` 객체(`messages`와 `system`) 중 하나를 전달하세요. 호출자에게는 `bedrock:CountTokens`와 `bedrock:InvokeModel` IAM 권한이 모두 필요합니다.

`bedrock-runtime`에서 교차 리전 추론(CRIS)을 통해서만 사용할 수 있는 Anthropic Claude 모델에는 중요한 경계가 하나 있습니다. 이 모델들은 `CountTokens`를 위한 리전별 `bedrock-runtime` 엔드포인트가 없으므로, `count_tokens`에 대한 SDK 호출은 검증 오류로 실패합니다. 대신 `https://bedrock-mantle.<region>.api.aws/anthropic/v1/messages/count_tokens`로 SigV4 서명된 HTTP POST(프로젝트 ARN 범위의 `bedrock-mantle:CountTokens`)를 보내거나 `x-api-key` 요청을 보내세요. `bedrock-mantle` 계산 엔드포인트는 요청 스키마를 엄격하게 검증하며, 지원되지 않는 모델 필드는 HTTP 400으로 거부한다는 점에 유의하세요.

비용 최적화가 실제로 호출당 지출을 줄이는지 확인하려면, 토큰 계산과 Amazon Bedrock 비용 추적을 함께 사용하세요. 기본 방식(IAM 주체 귀속, 애플리케이션 추론 프로필, 프로젝트, 워크스페이스)은 AWS Cost Explorer와 CUR 2.0에서 사용 유형별로 하루 단위 청구 금액을 집계해 보고하며, 호출별 메타데이터 태깅은 세분화된 토큰 분석을 위해 모델 호출 로그에 호출마다 키-값 태그를 기록합니다.

### 프롬프트 캐싱으로 입력 토큰 비용 줄이기

프롬프트 캐싱을 사용하면 지원되는 모델이 매 턴마다 다시 처리하는 대신 길고 반복되는 프롬프트 접두사를 재사용할 수 있어, 입력 토큰 비용과 응답 지연 시간이 줄어듭니다. Amazon Bedrock은 두 가지 모드를 지원합니다.

- **암시적 프롬프트 캐싱(Implicit Prompt Caching).** Bedrock과 모델이 요청에 캐시 마커가 없어도 일치하는 프롬프트 접두사를 자동으로 재사용하려고 시도합니다. 이는 최선 노력 방식이므로, 동일한 접두사가 있다고 해서 캐시 히트가 보장되지는 않습니다. Amazon Nova 모델은 텍스트 프롬프트에 대해 암시적 캐싱을 제공하지만 캐시 사용 필드를 보고하지 않으며 캐시 읽기를 청구하지 않습니다. OpenAI GPT-5.5 및 이전 모델은 1,024토큰 이상의 접두사를 자동으로 캐시하려고 시도하며, 캐시 쓰기 수수료는 없고 캐시 읽기는 할인된 요금이 적용됩니다.
- **명시적 프롬프트 캐싱(Explicit Prompt Caching).** 정확한 재사용 경계를 표시하기 위해 캐시 체크포인트(`Converse`의 `cachePoint`, 콘텐츠 블록의 `cache_control` 또는 지원되는 Claude 모델의 최상위 자동 캐싱, OpenAI GPT-5.6 이상의 `prompt_cache_options.mode`와 함께 쓰는 `prompt_cache_breakpoint`)을 배치합니다.

캐싱 비용 청구에서, 캐시에 쓰인 토큰은 모델의 캐시 쓰기 요금으로 청구되며(OpenAI GPT-5.6 이상에서는 캐시되지 않은 입력의 1.25배처럼 표준 요금을 넘을 수 있음), 캐시 히트는 할인된 캐시 읽기 요금으로 청구되고, 나머지 토큰은 표준 입력 요금을 냅니다. `Converse`에서 `inputTokens`는 캐시되지 않은 토큰만 보고하므로, 전체 입력 토큰은 `inputTokens + cacheReadInputTokens + cacheWriteInputTokens`와 같습니다. OpenAI Responses API 응답에서는 `input_tokens`에 이미 `cached_tokens`와 `cache_write_tokens`가 포함되어 있습니다. Anthropic 및 OpenAI 캐싱 모델에서는 캐시에서 읽은 토큰이 속도 제한에 포함되지 않습니다.

조용한 미스나 오류를 피하려면 정확한 배치와 TTL 규칙을 따르세요.

- **접두사 순서.** 체크포인트는 `tools`, `system`, `messages` 순서로 평가되며, 최소 토큰 임계값(모델에 따라 512에서 4,096토큰, Nova에서는 최대 20K토큰)은 각 체크포인트 앞에서 누적 적용됩니다. `tools`를 변경하면 캐시된 `system`과 `messages`가 무효화됩니다. 요청당 최대 4개의 체크포인트(또는 4회 쓰기)가 허용되며, Claude의 역방향 확인은 체크포인트 앞의 약 20개 콘텐츠 블록을 확인합니다.
- **TTL 동작.** Claude와 Nova의 기본 TTL은 5분(히트할 때마다 재설정됨)이며, GPT-5.6 이상(`prompt_cache_options.ttl`을 `"30m"`으로 설정)과 Amazon Ergo-1.0은 30분입니다. 지원되는 Claude 모델은 `"ttl": "1h"`를 허용하며, 이는 후속 턴이 5분에서 1시간 사이에 도착할 때 이상적입니다. 더 긴 TTL 항목은 항상 더 짧은 TTL 항목보다 앞에 와야 하며, 5분 전용 모델에 `ttl`을 보내면 `ValidationException`이 발생합니다.
- **엔드포인트 제한.** 프롬프트 캐싱은 온디맨드 엔드포인트에서만 작동하며, 배치 추론 API에서는 사용할 수 없습니다. 캐시 항목은 처리 서버에 상주하므로(수요가 많은 교차 리전 라우팅은 읽기 대신 캐시 쓰기를 일으킬 수 있음) 이 점도 고려하세요.

### 지능형 프롬프트 라우팅

Amazon Bedrock 지능형 프롬프트 라우팅은 들어오는 프롬프트마다 응답 품질을 예측하고, 같은 계열의 두 모델 사이를 동적으로 라우팅하는 단일 서버리스 엔드포인트를 제공합니다(리전에 따라 Amazon Nova 및 Meta Llama 계열의 지원 모델). 기본 Amazon Bedrock 프롬프트 라우터를 바로 사용할 수 있으며, `--models`, `--fallback-model`, `--routing-criteria`(`responseQualityDifference`)를 지정해 `CreatePromptRouter`(`create-prompt-router` CLI)로 구성된 라우터를 만들 수도 있습니다.

예를 들어 Amazon Nova Pro와 함께 Amazon Nova Lite를 대체 모델로 설정하고 응답 품질 차이를 10%로 지정하면, 라우터는 Nova Pro의 예측 응답 품질이 Nova Lite보다 10% 넘게 높을 때만 요청을 Nova Pro로 보냅니다. 그렇지 않으면 Nova Lite가 더 낮은 비용으로 응답합니다. 문서화된 세 가지 한계를 염두에 두세요. 지능형 프롬프트 라우팅은 영어 프롬프트에만 최적화되어 있고, 애플리케이션별 성능 데이터에 동적으로 적응할 수 없으며, 전문 분야에서는 초기 학습 데이터에 의존합니다.

### 대량 비동기 워크로드를 위한 배치 추론

수천 개의 프롬프트에 즉시 응답할 필요가 없을 때, 배치 추론은 Amazon S3에 저장된 JSONL 입력 파일을 비동기로 처리하고 출력 파일을 S3에 다시 씁니다(폴링을 피하기 위해 EventBridge 알림 사용). 레코드는 `InvokeModel` 또는 `Converse` 형식으로 포맷하며, 구조화된 출력은 두 호출 유형 모두에서 작동합니다. 설계에 중요한 제약은 두 가지입니다. 배치 추론은 프로비저닝된 모델에서 지원되지 않으며, `Converse` 호출 유형을 사용하는 배치 작업은 도구 호출을 지원하지 않습니다(`toolConfig`는 HTTP 400으로 실패합니다. 배치 작업에 도구 호출이 필요하다면 모델 고유 페이로드와 함께 `InvokeModel` 호출 유형을 사용하세요).

### 더 작고, 더 빠르고, 더 저렴한 모델을 위한 모델 증류

모델 증류는 더 크고 능력이 높은 교사 모델의 작업별 능력을 더 작고, 더 빠르고, 비용 효율이 높은 학생 모델로 옮깁니다. Amazon Bedrock Model Distillation은 교사 모델의 응답 생성을 자동화하고, 선택적으로 독점 데이터 합성 기법을 적용하며(학습 데이터 세트를 프롬프트-응답 쌍 최대 15,000개까지 확장할 수 있고, 합성 교사 호출은 교사 모델의 온디맨드 요율로 청구됨), 학습 및 검증 세트로 나누고, 계정만 접근할 수 있는 비공개 학생 모델을 미세 조정합니다.

`.jsonl` 입력 프롬프트(선택적으로 골든 프롬프트-응답 쌍 포함)를 제공하거나, `requestMetadata`로 필터링한 운영 CloudWatch Logs 또는 S3 호출 로그를 재사용할 수 있습니다. 호출 로그에서 프롬프트-응답 쌍을 직접 가져오는 경우, 증류 작업에 지정된 교사 모델이 로그에 기록된 모델과 일치하면 Bedrock은 교사 응답 재생성을 건너뜁니다(교사 추론 비용 절감).

## 실무 작동 방식

지원 코파일럿 요청을 보내기 전에, 애플리케이션은 `count_tokens`로 입력 토큰 양을 확인하고(청구 전에 과대 프롬프트를 줄이기 위해), 긴 정적 시스템 지침 바로 뒤에 `cachePoint`를 배치하며, 호출 로그가 워크로드별 토큰 사용량을 기록하도록 `requestMetadata`를 붙입니다.

```python
import boto3
from botocore.exceptions import ClientError

MODEL_ID = "MODEL_ID"
TOKEN_BUDGET = 8000
bedrock_runtime = boto3.client("bedrock-runtime", region_name="us-east-1")

system_blocks = [
    {"text": "You are a support operations assistant. " * 250},
    {"cachePoint": {"type": "default"}},
]
messages = [
    {
        "role": "user",
        "content": [{"text": "Summarize refund eligibility for annual enterprise plans."}],
    }
]

count_resp = bedrock_runtime.count_tokens(
    modelId=MODEL_ID,
    input={"converse": {"system": system_blocks[:1], "messages": messages}},
)
if count_resp["inputTokens"] > TOKEN_BUDGET:
    raise ValueError(f"Prompt exceeds budget: {count_resp['inputTokens']} tokens")

try:
    response = bedrock_runtime.converse(
        modelId=MODEL_ID,
        system=system_blocks,
        messages=messages,
        requestMetadata={"workload": "support-copilot", "tier": "cached"},
    )
    usage = response["usage"]
    total_input = (
        usage["inputTokens"]
        + usage.get("cacheReadInputTokens", 0)
        + usage.get("cacheWriteInputTokens", 0)
    )
    print(f"Total input tokens: {total_input}, cached read: {usage.get('cacheReadInputTokens', 0)}")
except ClientError as err:
    print("Bedrock error:", err.response["Error"]["Message"])
```

`count_tokens`는 `cachePoint` 없이 텍스트 블록을 받으며, `Converse`는 `inputTokens`에 캐시되지 않은 토큰만 보고하므로 `total_input`은 캐시되지 않은 수, 캐시 읽기 수, 캐시 쓰기 수를 합산한다는 점에 유의하세요.

### 알맞은 Bedrock 비용 최적화 수단 고르기

| 최적화 수단 | 비용 절감 메커니즘 | 가장 잘 맞는 워크로드 | 핵심 제약 |
|---|---|---|---|
| `CountTokens` | API 수수료 없이 과대 입력을 방지함 | 사전 프롬프트 축소 및 비용 추정 | CRIS 전용 Claude 모델은 `bedrock-mantle` 엔드포인트가 필요함 |
| 프롬프트 캐싱 | 반복되는 접두사 읽기에 할인을 적용하고 할당량을 절약함 | 다중 턴 채팅, 에이전트, 반복되는 시스템 및 도구 | 온디맨드 전용. 최소 512~4,096 접두사 토큰 |
| 지능형 프롬프트 라우팅 | 쉬운 질의를 더 저렴한 같은 계열 모델로 보냄 | 복잡도가 섞인 영어 프롬프트(Nova/Llama) | 영어 전용. 한 계열 안의 두 모델 중에서 선택함 |
| 배치 추론 | 대규모 데이터 세트를 S3에서 비동기로 처리함 | 야간 분류 및 오프라인 보강 | 프로비저닝된 모델 불가. `Converse` 배치에서는 `toolConfig` 불가 |
| 모델 증류 | 큰 교사 모델을 미세 조정된 학생 모델로 대체함 | 범위가 좁은 대량 전문 작업 | 합성 교사 데이터에는 온디맨드 교사 요금이 발생함 |

:::predict 지원 어시스턴트에는 반복되는 system 프롬프트와 도구 정의가 있습니다. 최신 `Converse` 측정값에서 `inputTokens`는 감소하고 `cacheReadInputTokens`는 증가합니다. `inputTokens`가 더 낮아진 것이 전체 입력량을 뜻합니까?
아니요. `Converse`의 전체 입력량을 계산하려면 `inputTokens`, `cacheReadInputTokens`, `cacheWriteInputTokens`를 더하십시오. 프롬프트 구성을 바꾸기 전에 이 값들을 지연 시간 및 비용과 비교하십시오. 재사용 가능한 prefix를 캐시할 수 있도록 요청별 메시지보다 안정적인 내용을 앞에 배치하십시오.
:::

```oca-lab
{
  "id": "aip-l-4-1-prompt-cache-review",
  "type": "branch",
  "title": "프롬프트 캐시 근거 검토",
  "prompt": "요청 측정값과 프롬프트 구성을 바탕으로 측정된 캐시 대응 방안을 선택하십시오.",
  "start": "first",
  "nodes": {
    "first": {
      "prompt": "지원 요청마다 같은 system 지침과 도구가 반복되고, 측정값에는 캐시 읽기가 표시됩니다. 입력량을 추정하기 전에 관리자가 무엇을 확인해야 합니까?",
      "choices": [
        {
          "label": "inputTokens, cacheReadInputTokens, cacheWriteInputTokens를 더한 뒤 안정적인 내용이 가변 메시지보다 앞에 있는지 확인합니다.",
          "verdict": "best",
          "next": "second",
          "outcome": "추정값에 캐시된 입력이 포함되고 재사용 가능한 prefix가 유지됩니다",
          "explain": "Converse의 inputTokens에는 캐시된 토큰이 포함되지 않으며, 앞부분의 내용을 바꾸면 뒤에 있는 캐시된 내용이 무효화될 수 있습니다."
        },
        {
          "label": "inputTokens를 요청 전체 값으로 간주하고 사용자 내용을 프롬프트의 맨 앞에 배치합니다.",
          "verdict": "avoid",
          "outcome": "추정값에서 캐시된 토큰이 빠지고 prefix 재사용이 약해집니다",
          "explain": "이 측정값에는 캐시 토큰 수가 포함되지 않습니다. 안정적인 내용 앞에 가변 내용을 두면 캐시 재사용이 줄어들 수 있습니다."
        }
      ]
    },
    "second": {
      "prompt": "계산을 바로잡은 뒤에도 캐시 읽기는 안정적이지만 새 배포에서 도구 블록이 바뀌었습니다. 다음으로 무엇을 확인해야 합니까?",
      "choices": [
        {
          "label": "요청 수가 같으므로 이전 캐시 적중률이 그대로 적용된다고 가정합니다.",
          "verdict": "avoid",
          "outcome": "이 결론은 프롬프트 구성 변경을 고려하지 않습니다",
          "explain": "요청 수가 같아도 도구가 바뀐 뒤 같은 내용이 캐시 가능한 상태로 유지되었다는 뜻은 아닙니다."
        },
        {
          "label": "도구 변경 후의 downstream system 및 message 캐시 동작을 검토한 다음 새로운 측정값과 비교합니다.",
          "verdict": "best",
          "outcome": "검토 과정에서 영향을 받은 캐시 순서를 확인합니다",
          "explain": "도구가 바뀌면 뒤에 있는 system 및 messages 캐시가 무효화될 수 있으므로 새 구성에 대한 근거를 다시 수집해야 합니다."
        }
      ]
    }
  }
}
```

:::warning 흔한 실수
- **`Converse`에서 프롬프트 캐싱이 활성화된 상태로 `inputTokens`를 잘못 읽는 것.** `Converse`에서 `inputTokens`는 캐시된 토큰을 제외합니다. 전체 입력 양을 계산하려면 항상 `cacheReadInputTokens`와 `cacheWriteInputTokens`를 더하세요. 반면 OpenAI Responses API의 `input_tokens`에는 둘 다 이미 포함되어 있습니다.
- **가변 콘텐츠를 정적 콘텐츠보다 앞에 두거나 TTL 순서를 거꾸로 두는 것.** `tools`를 수정하면 그 뒤의 `system`과 `messages` 캐시가 무효화되며, 1시간 TTL 체크포인트보다 5분 TTL 체크포인트를 앞에 두면 순서 규칙을 위반합니다.
- **CRIS 전용 Claude 모델에 대해 `bedrock-runtime`에서 `count_tokens`를 호출하는 것.** 이 모델들은 SigV4 또는 API 키를 사용하여 `bedrock-mantle`의 `/anthropic/v1/messages/count_tokens`로 HTTP POST를 보내야 합니다.
- **`toolConfig`를 포함한 `Converse` 배치 작업을 제출하는 것.** `Converse` 호출 유형을 사용하는 배치 작업은 `toolConfig`를 HTTP 400으로 거부합니다. 도구 호출 배치 레코드는 대신 `InvokeModel`로 포맷하세요.
- **지능형 프롬프트 라우팅이 실시간 피드백으로 학습할 것이라고 기대하는 것.** 프롬프트 라우터는 영어 프롬프트에 대해 사전 학습된 품질 예측에 의존하며, 애플리케이션별 지표로 라우팅 결정을 조정하지 않습니다.
:::

:::exam-lens 시험 핵심 포인트
- `bedrock-runtime`의 `CountTokens`와 `bedrock-mantle`의 `/anthropic/v1/messages/count_tokens` 중 언제 무엇을 사용하는지 알고, `CountTokens`에는 추론 요금이 없다는 점을 기억하세요.
- 명시적 프롬프트 캐싱의 작동 방식을 익히세요. `tools -> system -> messages` 평가 순서, 누적 최소 토큰 임계값, 최대 4개 체크포인트, TTL 규칙(`5m`, `1h`, `30m`), 배치 추론에서는 프롬프트 캐싱을 쓸 수 없는 이유가 포함됩니다.
- 지능형 프롬프트 라우팅에서 `responseQualityDifference`와 대체 모델이 어떻게 작동하는지, 그리고 영어 전용 및 한 계열 두 모델이라는 제약을 이해하세요.
- 모델 증류가 호출 로그(`requestMetadata`로 필터링하고 교사 모델이 일치하는 경우)의 기존 프롬프트-응답 쌍을 재사용할 수 있는 때와, 최대 15,000쌍까지 새 교사 출력을 합성하는 때를 구별하세요.
:::

## 요약

- `CountTokens`는 표준 모델에는 `bedrock-runtime`을, CRIS 전용 Claude 모델에는 `bedrock-mantle`을 사용하여, 추론 전에 요금 없이 모델별 정확한 입력 토큰을 측정합니다.
- 프롬프트 캐싱은 `tools`, `system`, `messages` 전반에서 반복되는 접두사 비용을 낮추며, 체크포인트 최소값, TTL 순서, API별 토큰 계산 방식에 주의해야 합니다.
- 지능형 프롬프트 라우팅은 대체 모델 대비 예측 응답 품질 차이를 사용하여 같은 계열의 두 모델 중에서 동적으로 선택합니다.
- 배치 추론은 대규모 S3 JSONL 데이터 세트를 비동기로 처리하며, 모델 증류는 교사 출력이나 호출 로그를 바탕으로 더 작고 저렴한 비공개 학생 모델을 미세 조정합니다.
- 사전 계산, 캐싱, `requestMetadata`를 결합하면 팀은 호출 로그에서 Cost Explorer 및 CUR 2.0과 함께 절감 효과를 검증할 수 있습니다.
