---
id: aip-l-4.2
exam: aip-c01
exam_version: exam guide AIP-C01 (no version number or date shown on the guide pages read)
objective_ids:
- aip-4.2
lang: ko
title: '애플리케이션 성능: 지연 시간 최적화, 스트리밍, 캐싱, 처리량 확장'
summary: 지연 시간 최적화 추론, ConverseStream, 프롬프트 캐싱, 교차 리전 추론, 토큰 인식 재시도 처리를 사용하여 Amazon Bedrock에서 응답 지연 시간을 줄이고 처리량을 확장하는 방법을 설명합니다.
origin: ai-draft
sources:
- url: https://docs.aws.amazon.com/bedrock/latest/userguide/latency-optimized-inference.html
  title: Optimize model inference for latency
  checked: 2026-12-06
  expect:
  - Latency-optimized inference for foundation models
  - Standard latency rates
- url: https://docs.aws.amazon.com/bedrock/latest/userguide/conversation-inference.html
  title: Inference using Converse API
  checked: 2026-12-06
  expect:
  - ConverseStream response
  - ContentBlockDeltaEvent events
- url: https://docs.aws.amazon.com/bedrock/latest/userguide/prompt-caching.html
  title: Prompt caching for faster model inference
  checked: 2026-12-06
  expect:
  - Time To Live
  - cache checkpoints
- url: https://docs.aws.amazon.com/bedrock/latest/userguide/scaling-throughput-best-practices.html
  title: Scaling and throughput best practices
  checked: 2026-12-06
  expect:
  - bedrock-mantle endpoint
  - exponential backoff with random jitter
- url: https://docs.aws.amazon.com/bedrock/latest/userguide/cross-region-inference.html
  title: Route model inference requests across AWS Regions with cross-Region inference
  checked: 2026-12-06
  expect:
  - Geographic Cross-Region Inference
  - Global Cross-Region Inference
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
Amazon Bedrock 위에서 동작하는 실시간 상담원 지원 코파일럿에 오전 피크 시간대에 두 가지 운영 병목이 나타납니다. 첫째, 백엔드가 동기식 응답을 기다리느라 막혀 있고 매 턴마다 3,000토큰짜리 정책 프롬프트를 다시 처리하기 때문에, 상담원은 화면에 텍스트가 나타나기까지 몇 초씩 기다립니다. 둘째, 단일 리전의 트래픽 폭주로 HTTP 429와 503 오류가 발생하며, 지나치게 공격적인 재시도 루프와 `bedrock-mantle`에서 과도하게 큰 `max_tokens` 값이 사용 가능한 처리량 용량을 더 빨리 고갈시킵니다. 지연 시간 최적화 추론, `ConverseStream`, 프롬프트 캐싱, 교차 리전 추론, 토큰 인식 동시성 제어를 사용해 첫 토큰까지의 시간을 줄이고 처리량을 깔끔하게 확장해야 합니다.
:::

## 알아야 할 핵심 내용

### 지연 시간 최적화 추론

Amazon Bedrock은 선택된 모델에 대해 지연 시간 최적화 추론(미리보기)을 제공하여, 미세 조정 없이 또는 정확도를 희생하지 않고 더 빠른 응답 시간을 제공합니다. 요청마다 `"performanceConfig": {"latency": "optimized"}`를 전달하여 옵트인합니다(`"standard"`가 기본값입니다). 현재 지연 시간 최적화 추론은 Amazon Nova Pro(`us-east-1`, `us-east-2`, `us-west-2`), Anthropic Claude 3.5 Haiku(`us-east-2`, `us-west-2`), Meta Llama 3.1 70B Instruct(`us-east-2`, `us-west-2`), Meta Llama 3.1 405B Instruct(`us-east-2`)에 대한 교차 리전 추론 프로필을 통해 지원됩니다.

가용성을 보호하는 자동 대체 규칙은 두 가지입니다. 계정이 특정 모델의 지연 시간 최적화 사용 할당량에 도달하면, Bedrock은 요청을 표준 지연 시간으로 처리하려고 시도하며 표준 지연 시간 요율로 청구합니다. Meta Llama 3.1 405B의 경우 총 입력과 출력 토큰이 11K를 넘는 요청은 자동으로 표준 모드로 대체됩니다. API 응답, AWS CloudTrail 로그, `"model-id+latency-optimized"` 아래의 CloudWatch에서 실제 제공된 지연 시간 구성을 감사할 수 있습니다.

### ConverseStream으로 응답 스트리밍하기

전체 생성이 끝날 때까지 기다리면 긴 답변에서 사용자가 체감하는 응답성이 떨어집니다. `ConverseStream`(`bedrock:InvokeModelWithResponseStream` 권한 필요)을 호출하면 `stream` 필드를 통해 출력이 점진적으로 전송되어, 화면에 첫 토큰이 보이기까지의 시간이 줄어듭니다. 이벤트는 정해진 순서로 도착합니다.

1. 어시스턴트 `role`과 함께 `messageStart`가 한 번 옵니다.
2. `contentBlockIndex`로 구분되는 각 콘텐츠 블록마다, 도구 사용에 대한 `contentBlockStart`, 증분 `text`, `reasoningContent`(턴 간에 수정 없이 유지해야 하는 `signature` 포함), 또는 부분 `toolUse` JSON을 담은 하나 이상의 `contentBlockDelta` 이벤트가 오고, 이어서 `contentBlockStop`이 옵니다.
3. `stopReason`과 함께 `messageStop`이 한 번 옵니다.
4. 마지막에 `metadata`가 한 번 옵니다. 여기에는 `metrics`(`latencyMs`)와 최종 `usage`(`inputTokens`, `outputTokens`, `totalTokens`, 프롬프트 캐싱이 활성화된 경우 `cacheReadInputTokens`와 `cacheWriteInputTokens`)가 들어 있습니다.

### 지연 시간을 낮추는 프롬프트 캐싱

프롬프트 캐싱은 입력 토큰 비용을 낮추는 것에 더해, 길고 반복되는 컨텍스트(시스템 지침, 도구 카탈로그, 참조 문서 등)에 대해 중복되는 접두사 계산을 없애므로, 모델이 더 빨리 생성을 시작하게 합니다. 지연 시간 이득을 최대화하려면 미묘한 캐시 미스를 피하세요.

- **서버 친화성과 교차 리전 추론.** 캐시 항목은 쓰기 요청을 처리한 서버에 저장됩니다. 수요가 많을 때 프롬프트 캐싱과 교차 리전 추론을 함께 쓰면, 다른 리전이나 서버로 라우팅될 때 읽기 대신 캐시 쓰기가 발생해 지연 시간 절감 효과가 줄어듭니다.
- **동시성 경합.** 첫 번째 요청이 응답 생성을 시작하기 전에 보낸 동일한 요청들은 각각 캐시 항목을 읽는 대신 새로 씁니다.
- **TTL 맞추기.** 캐시 히트마다 TTL(Time To Live)이 재설정됩니다. Claude/Nova의 기본값은 5분이고, 지원되는 Claude 모델에서는 선택적으로 `"1h"`를 쓸 수 있으며, GPT-5.6 이상과 Amazon Ergo-1.0은 30분입니다. `"1h"`를 선택하면 5분 넘게 간격을 두고 오는 지연 시간에 민감한 후속 요청을 위해 접두사를 따뜻하게 유지할 수 있습니다. 안정적인 `tools`와 `system` 블록을 `messages`보다 앞에 두면 접두사 무효화를 막을 수 있습니다.

### Bedrock 엔드포인트 전반에서 처리량 확장과 오류 처리

Amazon Bedrock의 두 추론 엔드포인트는 처리량 관리 방식이 근본적으로 다릅니다.

- **`bedrock-runtime`.** 모델별, 리전별 입력 및 출력 토큰 할당량을 결합하여 사용합니다(모델별 출력 토큰 소진율 포함). 일부 모델에는 RPM 할당량도 있습니다. 배치 추론, Provisioned Throughput, 사용자 지정 추론 프로필은 `bedrock-runtime`에서만 지원됩니다.
- **`bedrock-mantle`.** RPM 할당량을 적용하지 않습니다. 공개된 한도가 있는 모델에는 입력 TPM과 출력 TPM 할당량을 따로 씁니다. 중요한 점은, 요청을 받아들일 때 `bedrock-mantle`이 실제 입력 토큰에 요청된 `max_tokens` 전체를 더해 입력 용량에서 차감하고, 사용되지 않은 토큰은 완료 후에야 되돌려준다는 것입니다. `max_tokens`를 인위적으로 높게 두면 불필요하게 동시성이 제한됩니다.

할당량은 보장된 용량이 아니라 상한으로 취급하세요. 오류가 발생하면 HTTP 상태 코드와 API 오류 유형을 신중하게 구분하세요.

- **HTTP 429.** API 오류 유형(`ThrottlingException`, 속도 제한 오류, 또는 `ModelNotReadyException`)을 확인하세요. `bedrock-mantle`에서는 입력/출력 TPM과 `max_tokens`를 따로 확인하고, `bedrock-runtime`에서는 결합된 토큰 할당량과 RPM을 확인하세요.
- **HTTP 503.** 일시적인 고수요 또는 용량 제약입니다(계정 할당량 초과가 아님). 지수 백오프와 지터를 사용해 재시도하세요. 문제가 지속되면 트래픽 증가를 멈추고, 동시성을 줄이고, 교차 리전 추론을 검토하세요.
- **HTTP 529(`overloaded_error`).** 일시적인 서빙 용량 제약입니다. `Retry-After` 헤더가 있으면 따르고, 워커들의 재시도가 동기화되지 않도록 무작위 지터를 추가하세요.

재시도 횟수는 제한하세요(예: Boto3에서는 `Config(retries={"total_max_attempts": 6, "mode": "standard"})`, OpenAI와 Anthropic SDK에서는 `max_retries=5`로 총 6회 시도). 읽기 제한 시간은 모델의 최대 추론 시간보다 길게 설정해 중복 재시도를 피하세요. 트래픽은 토큰 인식 클라이언트 속도 제한기와 제한된 큐를 사용하여 한 단계씩 늘리고(RPM만으로 제한하지 마세요), 비동기 또는 긴급하지 않은 트래픽은 배치 추론이나 `flex` 서비스 티어로 넘기세요.

### 처리량과 복원력을 위한 교차 리전 추론

교차 리전 추론은 AWS의 암호화된 네트워크(공용 인터넷이 아님)를 통해 여러 리전으로 요청을 라우팅하여, 수동 리전 활성화 없이 또는 라우팅 추가 요금 없이 단일 리전을 넘어서는 유효 용량을 제공합니다(청구는 호출자 리전의 요율을 사용). 규정 준수와 비용에 따라 두 가지 프로필 유형 중 하나를 고릅니다.

- **지역 교차 리전 추론(Geographic Cross-Region Inference).** 표준 가격으로 처리를 정의된 경계(예: 미국, EU, APAC) 안에 유지합니다. 프로필의 모든 대상 리전을 허용하도록 SCP를 설정해야 합니다.
- **글로벌 교차 리전 추론(Global Cross-Region Inference).** 최대 용량과 약 10%의 비용 절감을 위해 전 세계의 지원되는 모든 상업 리전으로 라우팅합니다. SCP에서 `"aws:RequestedRegion": "unspecified"`를 허용해야 합니다.

CloudTrail은 원본 리전에서 모든 교차 리전 요청을 기록하며, `additionalEventData.inferenceRegion`에 추론이 실행된 위치가 표시됩니다. 추론 프로필은 Provisioned Throughput을 지원하지 않는다는 점을 기억하세요.

## 실무 작동 방식

다음 Python 예제는 제한된 6회 재시도 예산과 명시적인 읽기 제한 시간으로 `bedrock-runtime` 클라이언트를 구성하고, 교차 리전 추론 프로필 `MODEL_ID`를 대상으로 하며, `performanceConfig={"latency": "optimized"}`를 활성화하고, `converse_stream`으로 `contentBlockDelta` 텍스트 이벤트를 스트리밍하면서 최종 `latencyMs`를 기록합니다.

```python
import boto3
from botocore.config import Config
from botocore.exceptions import ClientError

MODEL_ID = "MODEL_ID"

client_config = Config(
    read_timeout=120,
    retries={"total_max_attempts": 6, "mode": "standard"},
)
bedrock_runtime = boto3.client(
    "bedrock-runtime",
    region_name="us-east-1",
    config=client_config,
)

system_prompts = [
    {"text": "You are a concise customer support copilot."},
]
messages = [
    {
        "role": "user",
        "content": [{"text": "List three steps to reset multi-factor authentication."}],
    }
]

try:
    response = bedrock_runtime.converse_stream(
        modelId=MODEL_ID,
        system=system_prompts,
        messages=messages,
        inferenceConfig={"maxTokens": 300, "temperature": 0.2},
        performanceConfig={"latency": "optimized"},
    )
    for event in response["stream"]:
        if "contentBlockDelta" in event:
            text_chunk = event["contentBlockDelta"]["delta"].get("text", "")
            print(text_chunk, end="", flush=True)
        elif "metadata" in event:
            latency_ms = event["metadata"]["metrics"]["latencyMs"]
            print(f"\nLatency ms: {latency_ms}")
except ClientError as err:
    print("Stream error:", err.response["Error"]["Message"])
```

`maxTokens`를 지나치게 큰 상한 대신 `300`으로 설정하면 토큰 예약을 빡빡하게 유지할 수 있으며, `converse_stream`은 전체 완성을 기다리지 않고 첫 번째 델타를 즉시 렌더링합니다.

### 알맞은 성능 최적화 기법 고르기

| 기법 | 주로 개선되는 지표 | 범위 또는 요건 | 핵심 절충 |
|---|---|---|---|
| `performanceConfig`(`optimized`) | 종단 간 응답 지연 시간 | 미리보기. 선택된 CRIS 모델과 리전 | 할당량 소진 또는 11K 토큰 초과 시 Standard로 대체됨(Llama 405B) |
| `ConverseStream` | 첫 토큰까지의 시간 | `InvokeModelWithResponseStream` 필요 | 클라이언트가 델타를 조립하고 마지막 `metadata`를 처리해야 함 |
| 프롬프트 캐싱 | 접두사 처리 지연 시간과 입력 비용 | 동적 입력 앞의 정적 접두사 | 수요가 많은 CRIS 라우팅이나 병렬 폭주는 캐시를 놓칠 수 있음 |
| 지역 CRIS | 경계 안에서의 다중 리전 처리량 | US, EU, APAC 프로필. SCP가 대상 허용 | 표준 리전 요금. Provisioned Throughput 불가 |
| 글로벌 CRIS | 전 세계 용량과 약 10% 절감 | 상업 리전. SCP에서 `unspecified` 허용 | 전 세계 어떤 상업 리전에서도 데이터가 처리됨 |

:::predict 요청 대기열은 분당 요청 한도보다 낮지만, 긴 프롬프트와 높은 `max_tokens` 설정 때문에 `bedrock-mantle`에서 요청 수락 실패가 발생합니다. 팀은 어떤 한도를 먼저 조사해야 합니까?
입력 토큰과 `max_tokens`를 합산한 예약량을 포함해 토큰 수락 및 동시성 한도를 조사하십시오. 현실적인 출력 상한을 적용하고 토큰량을 추적하십시오. RPM 한도만 높이는 대신 일시적인 용량 응답에는 제한된 횟수의 지수형 대기와 jitter를 사용하십시오.
:::

```oca-lab
{
  "id": "aip-l-4-2-token-capacity-review",
  "type": "branch",
  "title": "추론 용량 신호 검토",
  "prompt": "문서화된 토큰 예약량과 요청 근거를 사용하여 용량 대응 방안을 선택하십시오.",
  "start": "first",
  "nodes": {
    "first": {
      "prompt": "bedrock-mantle 대기열은 RPM 한도 미만이지만 긴 프롬프트와 지나치게 큰 max_tokens 값이 요청 수락 실패와 함께 나타납니다. 운영자는 무엇을 확인해야 합니까?",
      "choices": [
        {
          "label": "최대 출력 예약량은 그대로 두고 RPM 한도를 높입니다.",
          "verdict": "avoid",
          "outcome": "이 변경은 관찰된 제약을 해결하지 못합니다",
          "explain": "요청률이 한도보다 낮아도 기록된 실패는 토큰 예약량 압박과 일치합니다."
        },
        {
          "label": "토큰량과 입력 토큰 및 max_tokens의 예약 합계를 측정한 다음 현실적인 출력 상한을 설정합니다.",
          "verdict": "best",
          "next": "second",
          "outcome": "조사 방향이 요청 수락 신호에 부합합니다",
          "explain": "RPM만으로는 토큰 수락 상황을 파악할 수 없으며, 지나치게 높은 출력 상한은 생성 전에 용량을 예약합니다."
        }
      ]
    },
    "second": {
      "prompt": "출력 상한을 현실적인 수준으로 조정했지만 짧은 순간적인 급증에도 일시적인 503 응답이 발생합니다. 어떤 통제된 후속 조치를 취해야 합니까?",
      "choices": [
        {
          "label": "요청이 성공할 때까지 모든 실패를 즉시 재시도합니다.",
          "verdict": "avoid",
          "outcome": "이 재시도 방식은 용량 압박을 키울 수 있습니다",
          "explain": "즉시 반복 재시도하면 호출이 동시에 몰려 일시적인 서비스 제약 중에 부하가 더해질 수 있습니다."
        },
        {
          "label": "재시도 횟수를 제한하고 backoff 및 jitter를 적용하십시오. Retry-After가 있으면 따르고 토큰을 고려한 대기열 깊이를 관찰하십시오.",
          "verdict": "best",
          "outcome": "재시도 간격이 조정되고 용량 근거가 계속 관찰됩니다",
          "explain": "횟수가 제한된 jitter 재시도는 호출이 동시에 몰리는 것을 막고, 토큰 기반 대기열 모니터링은 관련 작업량을 추적합니다."
        }
      ]
    }
  }
}
```

:::warning 흔한 실수
- **`bedrock-mantle`에서 `max_tokens`를 모델 최대값으로 설정하는 것.** 요청 수락 검사는 `input tokens + max_tokens`를 예약하므로, 부풀린 한도는 사용되지 않은 토큰이 되돌아오기 전에 동시 용량을 고갈시킵니다.
- **RPM만 사용하는 속도 제한기를 쓰는 것.** 분당 요청 수가 같은 워크로드라도 토큰 양은 크게 다를 수 있으므로, 항상 토큰 인식 동시성과 큐 경계를 적용하세요.
- **백오프나 지터 없이 503이나 529 오류를 공격적으로 재시도하는 것.** 재시도가 동기화되면 폭풍처럼 몰려 용량 제약을 증폭시킵니다. `Retry-After` 헤더를 따르고, 무작위 지터를 추가하고, 총 시도 횟수를 제한하세요.
- **엄격한 리전 잠금 SCP에서 글로벌 CRIS가 작동한다고 가정하는 것.** 글로벌 교차 리전 추론은 SCP에서 `"aws:RequestedRegion": "unspecified"`를 허용해야 하고, 지역 CRIS는 프로필의 각 대상 리전을 허용해야 합니다.
- **추론 프로필에 Provisioned Throughput이 있을 것이라고 기대하는 것.** 교차 리전 추론 프로필과 Provisioned Throughput은 별개의 메커니즘이며, 추론 프로필은 Provisioned Throughput을 지원하지 않습니다.
:::

:::exam-lens 시험 핵심 포인트
- `performanceConfig: {"latency": "optimized"}`가 할당량 소진 시 어떻게 동작하는지(Standard로 대체되고 Standard 요율로 청구됨), 그리고 Meta Llama 3.1 405B의 11K 토큰 제한을 알아야 합니다.
- `ConverseStream` 이벤트 순서(`messageStart`, `contentBlockStart`, `contentBlockDelta`, `contentBlockStop`, `messageStop`, `metadata`)와 `latencyMs` 및 캐시 토큰 지표가 나타나는 위치를 이해하세요.
- `bedrock-runtime` 할당량(결합된 토큰과 선택적 RPM)과 `bedrock-mantle` 할당량(입력/출력 TPM 분리, `max_tokens` 수락 예약, RPM 없음)을 대조하세요.
- 지역 CRIS(데이터 거주성, 표준 비용)와 글로벌 CRIS(전 세계 라우팅, 약 10% 절감, `unspecified` SCP 규칙, CloudTrail의 `additionalEventData.inferenceRegion`)를 비교하세요.
:::

## 요약

- 지연 시간 최적화 추론은 지원되는 CRIS 모델에서 `performanceConfig`를 통해 응답 시간을 줄이며, 할당량이나 토큰 임계값을 넘으면 Standard 모드로 대체됩니다.
- `ConverseStream`은 `contentBlockDelta` 이벤트를 즉시 스트리밍하고, 마지막 `metadata` 이벤트에서 `usage`와 `latencyMs`를 보고하여 체감 지연 시간을 줄입니다.
- 정적 `tools`와 `system` 블록을 동적 메시지보다 앞에 두고 서버 친화성을 유지하면, 프롬프트 캐싱이 반복되는 긴 접두사를 빠르게 처리합니다.
- 복원력 있는 처리량 확장은 토큰 인식 속도 제한, 엄격한 `max_tokens` 상한, 429/503/529 응답에 대한 지터를 포함한 지수 백오프, 점진적 트래픽 증가를 결합합니다.
- 지역 및 글로벌 교차 리전 추론 프로필은 AWS 사설 네트워크를 통해 용량을 넓히며, 데이터 거주성 규정 준수와 비용 절감 사이에서 균형을 맞춥니다.
