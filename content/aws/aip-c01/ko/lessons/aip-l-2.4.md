---
id: aip-l-2.4
exam: aip-c01
exam_version: exam guide AIP-C01 (no version number or date shown on the guide pages read)
objective_ids:
- aip-2.4
lang: ko
title: '파운데이션 모델 API 호출: InvokeModel, Converse, 스트리밍, 토큰 계산'
summary: InvokeModel과 Converse 중 선택하기, 응답 스트리밍, 추론 매개변수 조정, 구조화된 출력 강제, Amazon Bedrock에서 토큰 계산하기를 설명합니다.
origin: ai-draft
sources:
- url: https://docs.aws.amazon.com/bedrock/latest/userguide/inference-api.html
  title: Inference using Invoke API
  checked: 2026-12-06
  expect:
  - bedrock-runtime endpoint only
  - InvokeModel or InvokeModelWithResponseStream
- url: https://docs.aws.amazon.com/bedrock/latest/userguide/conversation-inference.html
  title: Inference using Converse API
  checked: 2026-12-06
  expect:
  - Using the Converse API
  - JSON Pointer paths
- url: https://docs.aws.amazon.com/bedrock/latest/userguide/inference-parameters.html
  title: Influence response generation with inference parameters
  checked: 2026-12-06
  expect:
  - Randomness and diversity
  - cumulative probability distribution
- url: https://docs.aws.amazon.com/bedrock/latest/userguide/structured-output.html
  title: Get validated JSON results from models
  checked: 2026-12-06
  expect:
  - JSON Schema output format
  - 12 optional properties
- url: https://docs.aws.amazon.com/bedrock/latest/userguide/count-tokens.html
  title: Monitor your token usage by counting tokens before running inference
  checked: 2026-12-06
  expect:
  - bedrock-mantle endpoint
  - CountTokens API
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
여러분의 플랫폼 팀은 Amazon Bedrock 위에 주문 분류(triage) 서비스를 만들고 있습니다. 초기 프로토타입은 공급자마다 다른 페이로드로 `InvokeModel`을 직접 호출했고, `temperature` 설정을 하드코딩했으며, 자유 형식의 모델 응답에서 JSON 필드를 뽑아내기 위해 정규식 파싱을 했습니다. 스테이징에서 두 가지 문제가 드러났습니다. 두 번째 모델 계열로 바꾸자 요청 직렬화기와 응답 파서가 깨졌고, 잘못된 JSON 때문에 비용이 큰 재시도가 발생하여 팀의 분당 토큰(TPM) 할당량을 많이 잡아먹었습니다. 제품 이해관계자들은 웹 콘솔에서 토큰을 실시간으로 스트리밍하고, 결제가 발생하기 전에 너무 큰 티켓이 빠르게 실패하도록 사전 토큰 검사를 원합니다. 여러분은 다중 모델 호출을 표준화하고, 델타를 깔끔하게 스트리밍하고, 스키마에 맞는 JSON을 강제하고, 입력 토큰을 미리 계산하는 Bedrock Runtime API로 추론 계층을 다시 설계해야 합니다.
:::

## 알아야 할 핵심 내용

### InvokeModel과 Converse 비교

Invoke API와 Converse API는 모두 `bedrock-runtime` 엔드포인트에서만 실행됩니다. Invoke API는 단일 프롬프트에 대한 동기 호출을 위한 `InvokeModel`, 스트리밍 응답을 위한 `InvokeModelWithResponseStream`, 비동기 비디오 생성을 위한 `StartAsyncInvoke`를 제공합니다. `InvokeModel`에서는 `modelId`(기반 모델 ID, 추론 프로파일 ID 또는 ARN, Prompt management ARN, Provisioned Throughput ARN, 또는 사용자 지정 모델의 Provisioned Throughput ID)와 대상 모델 고유의 JSON 구조로 포맷된 `body` 문자열을 전달합니다. 공급자마다 프롬프트, 이미지, 매개변수에 대해 서로 다른 페이로드 키를 정의하므로, 모델을 바꾸려면 직렬화기와 응답 파서를 다시 작성해야 합니다. `InvokeModel`의 `modelId`에 Prompt management ARN을 넣으면, 전달한 `body` 필드는 모두 무시된다는 점에 유의하세요.

Converse API(`Converse`와 `ConverseStream`)는 메시지를 지원하는 모든 Amazon Bedrock 모델에 대해 일관된 인터페이스를 제공합니다. 그래서 애플리케이션 코드를 한 번만 작성하면 페이로드 스키마를 바꾸지 않고도 모델을 바꿀 수 있습니다. `Converse`를 호출하려면 `bedrock:InvokeModel` IAM 권한이 필요하고, `ConverseStream`을 호출하려면 `bedrock:InvokeModelWithResponseStream`이 필요합니다. Converse 요청은 `modelId`, `messages`, 선택 사항인 `system` 지침(`SystemContentBlock`), `inferenceConfig`, `additionalModelRequestFields`, `guardrailConfig`, `toolConfig`, `additionalModelResponseFieldPaths`, 호출 로그에 기록되는 키-값 태그인 `requestMetadata`, 그리고 `serviceTier`(`reserved`, `priority`, `default`, `flex` 중 하나)를 받습니다. `messages`의 각 항목은 `role`(`user` 또는 `assistant`)과, `text`, `image`, `document`, `video`, `cachePoint`, `guardContent`, `reasoningContent`, `toolUse`, `toolResult`를 지원하는 `ContentBlock` 객체의 `content` 배열을 가집니다.

멀티모달 `Converse` 요청에서 AWS SDK는 원시 `bytes`의 base64 인코딩을 자동으로 처리합니다. Amazon Nova 모델은 `s3Location` URI도 받으며, 이때는 `s3:GetObject` 권한이 필요하고, 교차 계정 버킷에는 `bucketOwner`가 필요합니다. `document` 블록을 보낼 때는 `format`을 명시해야 합니다. Bedrock은 `name`이나 S3 URI 확장자에서 형식을 추론하지 않으며, 함께 보내는 `text` 블록도 반드시 포함해야 합니다. 파일 이름을 통한 프롬프트 인젝션을 막으려면 문서의 `name`을 중립적으로 유지하세요. 또한 `Converse`는 응답을 `output`, `stopReason`, `usage`, `metrics`로 정규화한다는 점도 기억하세요. Anthropic Claude의 `stop_sequence` 같은 공급자 고유의 원시 필드가 여전히 필요하다면, `additionalModelResponseFieldPaths`에 JSON 포인터 경로(RFC 6901)를 전달하세요. 그러면 Bedrock이 이를 `additionalModelResponseFields`로 노출합니다.

### ConverseStream과 InvokeModelWithResponseStream으로 스트리밍하기

대화형 채팅과 코파일럿 인터페이스는 전체 완성 결과가 끝날 때까지 기다리지 말고 토큰을 스트리밍해야 합니다. Python SDK(Boto3)에서 `invoke_model_with_response_stream`은 내부 스키마가 공급자마다 다른 원시 JSON 청크를 내보내는 반면, `converse_stream`은 일관된 타입별 이벤트 순서를 내보냅니다. AWS CLI는 스트리밍 작업을 지원하지 않는다는 점에도 유의하세요.

`ConverseStream`에서 `stream` 필드는 예측 가능한 순서로 이벤트를 내보냅니다:

1. `messageStart`가 어시스턴트 `role`과 함께 처음에 한 번 도착합니다.
2. 각 콘텐츠 블록은 `contentBlockIndex`로 묶여서, 스트림이 `contentBlockStart`(도구 사용에 쓰임), 증분 `text`, `reasoningContent`, 또는 부분 `toolUse` JSON을 담은 하나 이상의 `contentBlockDelta` 이벤트, 그리고 마지막 `contentBlockStop`을 내보냅니다.
3. `messageStop`이 `stopReason`(예: `end_turn` 또는 `max_tokens`)과 함께 한 번 도착합니다.
4. `metadata`가 마지막으로 도착하며, 최종 `usage`(`inputTokens`, `outputTokens`, `totalTokens`와 프롬프트 캐싱이 활성화되어 있을 때의 캐시 읽기 및 쓰기 횟수)와 `metrics`(`latencyMs`)를 담습니다.

`reasoningContent`를 스트리밍할 때는 반환된 `signature`를 보존하고, 다중 턴 대화에서 수정되지 않은 이전 메시지들과 함께 다시 보내야 합니다. 이전 메시지를 바꾸면 이후의 `Converse` 호출이 오류를 내기 때문입니다.

### 추론 매개변수와 모델별 필드

추론 매개변수는 다음 토큰의 확률 분포를 형성하고 출력 길이를 제한합니다. `Converse`에서 일반적인 매개변수는 `inferenceConfig`에 있습니다. `temperature`, `topP`, `maxTokens`, `stopSequences`입니다. `temperature`를 낮추면 확률 질량 함수가 가팔라져서 모델이 확률이 높고 더 결정론적인 토큰을 선호합니다. `temperature`를 높이면 분포가 평평해져 다양성이 늘어납니다. `topP`는 누적 확률 분포가 P 퍼센트에 도달하는 가장 작은 상위 후보 집합으로 샘플링을 제한합니다(예: `0.8`이면 상위 80%를 유지). 따라서 후보 풀의 크기는 매 단계마다 달라집니다.

일부 모델은 `inferenceConfig`에 포함되지 않은 추가 매개변수를 노출합니다. 예를 들어 확률 분포와 상관없이 후보 풀을 상위 K개 토큰으로 고정하는 `top_k`, 길이 또는 반복 패널티, 최소 토큰 수 등이 있습니다. 이런 모델별 설정은 `Converse`에서는 `additionalModelRequestFields`로(예: `{"top_k": 200}`), `InvokeModel`을 쓸 때는 원시 `body` 안에 전달하세요. `Converse`나 `ConverseStream`에서 Prompt management ARN을 참조하면, 그 호출에서는 `inferenceConfig`, `additionalModelRequestFields`, `system`, `toolConfig`를 전달할 수 없습니다. 이 설정들은 저장된 프롬프트 버전에 속하기 때문입니다. 대신 자리 표시자를 채우려면 `promptVariables`를 전달하세요.

### 검증된 JSON을 위한 구조화된 출력

구조화된 출력은 모델 응답이 JSON Schema Draft 2020-12의 부분 집합이나 엄격한 도구 정의를 따르도록 보장하여, 취약한 정규식 후처리와 재시도 루프를 없앱니다. `Converse`와 `ConverseStream`에서는 `outputConfig.textFormat`으로, Anthropic Claude를 쓰는 `InvokeModel`에서는 (지원 중단된 `output_format` 필드를 대체하는) `output_config.format`으로, 오픈 웨이트 모델을 쓰는 `InvokeModel`에서는 `response_format`으로 JSON Schema 출력 형식을 켭니다. 함수 호출에서는 각 도구 명세에 `strict: true`를 추가하여 도구 이름과 입력 인수가 스키마를 따르게 합니다. 구조화된 출력은 교차 리전 추론과 배치 추론에서도 직접 작동하며, `bedrock-mantle` 엔드포인트의 Anthropic Claude에서도 작동합니다.

프로덕션 구현은 구조화된 출력에 대해 문서화된 네 가지 제약을 지켜야 합니다:

- **엄격한 객체 닫힘.** 스키마의 모든 객체는 `"additionalProperties": false`를 설정해야 합니다. 이를 빼먹거나 다른 값을 설정하면 즉시 HTTP 400 `ValidationException`이 발생합니다.
- **지원되는 부분 집합과 정규식 규칙.** 기본 타입(`object`, `array`, `string`, `integer`, `number`, `boolean`, `null`), `enum`, `const`, `anyOf`, `allOf`(제한 있음), 내부 `$ref`/`$defs`, 문자열 형식(`date-time`, `email`, `uuid` 등), `minItems`(0 또는 1), `pattern`(lookaround나 backreference 없이)은 지원됩니다. 재귀 스키마, 외부 `$ref`, `minimum`/`maximum`, `minLength`/`maxLength`, 강제되는 `default` 값은 지원되지 않습니다.
- **복잡도 한도와 컴파일 지연.** 스키마는 선택 속성(모든 중첩 객체에 걸쳐 `required`에 없는 속성)을 최대 12개, 유니온 타입 속성(`["string", "null"]` 같은 `type` 배열이나 `anyOf`)을 최대 16개까지 허용합니다. null 가능한 필드를 12개보다 많이 모델링하려면 nullable 타입 배열과 함께 `required`에 넣으세요(최대 16개). 새 스키마를 쓰는 첫 요청은 제약된 디코딩 문법을 컴파일하며, 이 과정은 최대 약 90초가 걸릴 수 있고, 이후 24시간 동안 캐시됩니다(AWS 관리형 키로 암호화). 초기 컴파일이 시간 초과되지 않도록 SDK 클라이언트의 읽기 타임아웃을 최소 120초로 설정하세요.
- **토큰 예산과 기능 충돌.** 전체 JSON 페이로드를 담을 수 있을 만큼 `maxTokens`(또는 `max_tokens`)를 충분히 높게 설정하세요. 생성이 `max_tokens`에서 멈추면 JSON이 잘립니다. Anthropic 모델에서는 구조화된 출력과 인용(citations)을 함께 쓰지 마세요. 400 오류가 반환됩니다.

### 추론 전 토큰 계산

`bedrock-runtime`의 `CountTokens`는 요청을 보내기 전에, 비용이 발생하지 않고 `InvokeModel`이나 `Converse` 요청이 소비할 입력 토큰의 정확한 수를 계산합니다. 토큰화 전략은 모델 계열마다 다르므로, 대상 `modelId`와 함께 `invokeModel.body`(JSON 문자열) 또는 `converse`(`messages`와 선택적 `system` 블록을 담은 JSON 객체) 형식의 `input` 페이로드를 항상 전달하세요. 호출자에게는 `bedrock:CountTokens`와 `bedrock:InvokeModel` IAM 권한이 모두 필요합니다. `CountTokens`는 요청 비용을 추정하고, 컨텍스트나 할당량 한도에 가까운 프롬프트를 줄이고, TPM 용량을 계획하는 데 쓰세요.

중요한 예외 사례가 하나 있습니다. `bedrock-runtime`에서 교차 리전 추론(CRIS)을 통해서만 제공되는 Anthropic Claude 모델이 여기에 해당합니다. 이 모델들은 `CountTokens`를 위한 리전별 `bedrock-runtime` 엔드포인트가 없으므로, AWS SDK의 `count_tokens` 호출은 검증 오류를 반환합니다. 대신 `https://bedrock-mantle.<region>.api.aws/anthropic/v1/messages/count_tokens`로 SigV4 서명된 HTTP POST 요청이나 API 키 요청(`x-api-key` 헤더)을 보내세요. 이때는 Amazon Bedrock 프로젝트 리소스(`arn:aws:bedrock-mantle:<region>:<account-id>:project/<project-name>`)에 범위가 정해진 `bedrock-mantle:CountTokens` IAM 작업이 필요합니다.

## 실무 작동 방식

주문 분류 서비스를 표준화하기 위해, 첫 번째 문법 컴파일을 견딜 수 있도록 120초 읽기 타임아웃을 설정한 `bedrock-runtime` Boto3 클라이언트를 구성합니다. 모델을 호출하기 전에는 `Converse` 메시지와 시스템 프롬프트를 `count_tokens`에 넘겨 티켓이 토큰 예산에 맞는지 확인합니다. 그다음 결정론적 추출을 위해 `inferenceConfig`를 설정하고, `additionalProperties: false`를 강제하는 `outputConfig`와 함께 `converse`를 호출합니다:

```python
import json
import boto3
from botocore.config import Config
from botocore.exceptions import ClientError

MODEL_ID = "MODEL_ID"

client_config = Config(read_timeout=120)
bedrock_runtime = boto3.client(
    "bedrock-runtime",
    region_name="us-east-1",
    config=client_config,
)

schema = {
    "type": "object",
    "properties": {
        "order_id": {"type": "string"},
        "priority": {"type": "string", "enum": ["low", "normal", "urgent"]},
        "summary": {"type": "string"},
    },
    "required": ["order_id", "priority", "summary"],
    "additionalProperties": False,
}

system_prompts = [
    {"text": "Extract structured triage fields from customer order tickets."}
]
messages = [
    {
        "role": "user",
        "content": [{"text": "Order ORD-4821 arrived damaged. Need replacement today."}],
    }
]

token_count = bedrock_runtime.count_tokens(
    modelId=MODEL_ID,
    input={"converse": {"messages": messages, "system": system_prompts}},
)
print(f"Estimated input tokens: {token_count['inputTokens']}")

try:
    response = bedrock_runtime.converse(
        modelId=MODEL_ID,
        system=system_prompts,
        messages=messages,
        inferenceConfig={"temperature": 0.0, "maxTokens": 512},
        outputConfig={
            "textFormat": {
                "type": "json_schema",
                "structure": {
                    "jsonSchema": {
                        "name": "order_triage",
                        "description": "Order triage extraction payload",
                        "schema": json.dumps(schema),
                    }
                },
            }
        },
    )
    print(response["output"]["message"]["content"][0]["text"])
    print("Stop reason:", response["stopReason"])
except ClientError as err:
    print("Bedrock error:", err.response["Error"]["Message"])
```

나중에 팀이 `MODEL_ID`를 다른 지원 모델로 바꿔도 요청이나 응답 파싱 코드는 바꿀 필요가 없습니다. 대화형 UI 응답에는 `converse`를 `converse_stream`으로 바꾸고, `contentBlockDelta` 텍스트 청크가 도착하는 대로 렌더링하세요.

### 알맞은 Bedrock 추론 API 고르기

| 작업 | 엔드포인트 | 페이로드 형식 | 가장 적합한 용도 |
|---|---|---|---|
| `InvokeModel` | `bedrock-runtime` | 모델 고유 JSON `body` | 임베딩, 이미지 생성, 또는 모델별 기능 |
| `InvokeModelWithResponseStream` | `bedrock-runtime` | 모델 고유 JSON `body` | 공급자 고유 청크 구조의 스트리밍 |
| `Converse` | `bedrock-runtime` | 통합 `messages`와 `system` | 이식 가능한 다중 턴 텍스트, 멀티모달, 도구 사용, JSON 스키마 |
| `ConverseStream` | `bedrock-runtime` | 통합 `messages`와 `system` | 여러 모델 공급자에 걸친 실시간 스트리밍 UI |
| `StartAsyncInvoke` | `bedrock-runtime` | 모델 고유 비동기 페이로드 | 나중에 가져오는 비동기 비디오 생성 |
| `CountTokens` | `bedrock-runtime` 또는 `bedrock-mantle` | `invokeModel.body` 또는 `converse` | 무료 사전 입력 토큰 계산과 프롬프트 크기 조정 |

:::predict staging 변경 중 팀이 지원되는 한 모델 family에서 다른 family로 전환하자 응답 parser가 실패합니다. 같은 서비스의 콘솔에는 실시간 텍스트가 필요하고, triage 필드는 기계가 읽을 수 있어야 합니다. 어떤 API와 출력 방식을 선택해야 합니까?
지원되는 여러 모델에 공통 message interface를 제공하려면 Converse를 사용하고, 콘솔에 점진적 event가 필요하면 ConverseStream을 사용합니다. 객체를 additionalProperties가 false로 설정된 스키마로 닫는 구조화 JSON을 요청하고 전체 페이로드가 들어가도록 maxTokens를 충분히 설정합니다. 사전 예산 확인이 필요하면 추론 전에 입력 token 수를 계산합니다.
:::

:::warning 흔한 실수
- **구조화된 출력에서 `additionalProperties: false`를 빼먹는 것.** `outputConfig.textFormat` 또는 `output_config.format`의 모든 JSON 객체는 `additionalProperties`를 명시적으로 `false`로 설정해야 합니다. 그렇지 않으면 Bedrock이 400 `ValidationException`으로 요청을 거부합니다.
- **새 스키마에 기본 SDK 읽기 타임아웃을 그대로 쓰는 것.** 처음 문법을 컴파일할 때는 최대 약 90초가 걸릴 수 있고, 그 뒤 24시간 동안 캐시됩니다. 짧은 HTTP 읽기 타임아웃은 첫 요청을 실패시킵니다.
- **스키마 제약 호출에서 `maxTokens`를 너무 낮게 설정하는 것.** 생성이 `maxTokens`에 먼저 도달하면, 구조화된 출력을 켜 두었어도 응답은 `max_tokens`로 멈추고 잘린, 파싱할 수 없는 JSON을 반환합니다.
- **Prompt management ARN과 함께 `inferenceConfig`를 전달하는 것.** `Converse`나 `ConverseStream`의 `modelId`가 저장된 프롬프트를 가리키면, `inferenceConfig`, `system`, `toolConfig`, `additionalModelRequestFields`는 허용되지 않습니다.
- **CRIS 전용 Claude 모델에서 `bedrock-runtime`의 `CountTokens`를 호출하는 것.** `bedrock-runtime`에서 교차 리전 추론으로만 제공되는 모델은 `count_tokens`에서 검증에 실패합니다. 대신 `bedrock-mantle` 토큰 계산 엔드포인트를 대상으로 하세요.
- **추론 모델을 쓸 때 대화 기록을 변경하는 것.** 이전 메시지를 바꾸면 `reasoningText.signature` 해시가 무효화되어, 이후의 `Converse` 요청이 실패합니다.
:::

:::exam-lens 시험 핵심 포인트
- 다중 모델 이식성, 통합된 `usage`와 `metrics`, `additionalModelResponseFieldPaths`의 JSON 포인터를 위해 언제 `InvokeModel`보다 `Converse`와 `ConverseStream`을 선택해야 하는지 알아 두세요.
- `ConverseStream` 이벤트 순서(`messageStart`, `contentBlockStart`, `contentBlockDelta`, `contentBlockStop`, `messageStop`, `metadata`)와 AWS CLI가 스트리밍을 지원하지 않는다는 점을 알아 두세요.
- `temperature`, `topP`, `topK`(`additionalModelRequestFields`로 전달), `maxTokens`, `stopSequences`가 다음 토큰 샘플링과 출력 길이를 어떻게 바꾸는지 알아 두세요.
- 구조화된 출력 매개변수(`outputConfig.textFormat`, `output_config.format`, `response_format`, `strict: true`), 스키마 한도(선택 속성 12개, 유니온 타입 16개, `additionalProperties: false`), 90초 초기 컴파일 구간을 알아 두세요.
- `CountTokens`는 무료이며, `bedrock:CountTokens`와 `bedrock:InvokeModel`이 모두 필요하고, CRIS 전용 Claude 모델에는 `bedrock-mantle`로 대체된다는 점을 알아 두세요.
:::

## 요약

- `InvokeModel`은 모델별 페이로드를 쓰지만, `Converse`와 `ConverseStream`은 메시지, 시스템 프롬프트, 추론 매개변수, 도구, 가드레일을 공급자 전체에서 표준화합니다.
- `ConverseStream`은 순서가 있는 이벤트를 내보내며, 마지막은 토큰 사용량과 `latencyMs`를 담은 `messageStop`과 `metadata`로 끝납니다.
- 모델 간 공통 매개변수(`temperature`, `topP`, `maxTokens`, `stopSequences`)에는 `inferenceConfig`를, `top_k` 같은 공급자 고유 제어에는 `additionalModelRequestFields`를 쓰세요.
- 구조화된 출력은 선택 속성 12개, 유니온 타입 필드 16개, `additionalProperties: false` 이내로 스키마를 유지하면 JSON Schema Draft 2020-12 준수와 엄격한 도구 인수를 보장합니다.
- `CountTokens`는 `bedrock-runtime`에서 추론 비용 없이 정확한 입력 토큰 수를 추정하며, CRIS 전용 Anthropic Claude 모델은 `bedrock-mantle`에서 계산합니다.
