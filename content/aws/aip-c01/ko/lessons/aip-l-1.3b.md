---
id: aip-l-1.3b
exam: aip-c01
exam_version: exam guide AIP-C01 (no version number or date shown on the guide pages read)
objective_ids:
- aip-1.3
lang: ko
title: 멀티모달 입력 처리와 Bedrock 모델을 위한 요청 형식 지정
summary: Bedrock Data Automation, Amazon Transcribe, Amazon Comprehend로 구조화된 신호를 추출하고, Converse, InvokeModel, 추론 파라미터, 구조화된 출력으로 추론 호출을 형식화하는
  방법을 설명합니다.
origin: ai-draft
sources:
- url: https://docs.aws.amazon.com/bedrock/latest/userguide/bda.html
  title: Transform unstructured data into meaningful insights using Amazon Bedrock Data Automation
  checked: 2026-12-06
  expect:
  - Bedrock Data Automation
  - visual grounding
- url: https://docs.aws.amazon.com/bedrock/latest/userguide/bda-how-it-works.html
  title: How Bedrock Data Automation works
  checked: 2026-12-06
  expect:
  - InvokeDataAutomationAsync
  - Custom output
- url: https://docs.aws.amazon.com/transcribe/latest/dg/what-is.html
  title: What is Amazon Transcribe?
  checked: 2026-12-06
  expect:
  - automatic speech recognition
  - PII content redaction
- url: https://docs.aws.amazon.com/comprehend/latest/dg/how-entities.html
  title: Entities
  checked: 2026-12-06
  expect:
  - DetectEntities
  - StartEntitiesDetectionJob
- url: https://docs.aws.amazon.com/bedrock/latest/userguide/conversation-inference.html
  title: Inference using Converse API
  checked: 2026-12-06
  expect:
  - ConverseStream
  - additionalModelRequestFields
- url: https://docs.aws.amazon.com/bedrock/latest/userguide/inference-api.html
  title: Inference using Invoke API
  checked: 2026-12-06
  expect:
  - InvokeModelWithResponseStream
  - StartAsyncInvoke
- url: https://docs.aws.amazon.com/bedrock/latest/userguide/inference-parameters.html
  title: Influence response generation with inference parameters
  checked: 2026-12-06
  expect:
  - probability distribution
  - Stop sequences
- url: https://docs.aws.amazon.com/bedrock/latest/userguide/structured-output.html
  title: Get validated JSON results from models
  checked: 2026-12-06
  expect:
  - outputConfig.textFormat
  - additionalProperties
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
보험 청구 플랫폼은 스캔된 PDF 청구 양식, 손해 사진, 녹음된 고객 통화, 자유 텍스트 손해사정인 메모를 수집합니다. 이전에는 엔지니어링 팀이 별도의 OCR 스크립트, 사용자 지정 정규식 파서, 모델별 JSON 래퍼를 연결해서 사용했고, 파운데이션 모델을 바꿀 때마다 파싱 예외가 자주 발생했습니다. 새 아키텍처 검토는 추론 전에 관리형 멀티모달 추출을 의무화하고, 모델 제공업체 전반에서 작동하는 단일 대화 API, 조정된 생성 제어, 하류 청구 데이터베이스를 위한 엄격한 JSON 스키마 보장을 요구합니다.
:::

## 알아야 할 핵심 내용

### Bedrock Data Automation, Transcribe, Comprehend를 활용한 멀티모달 추출

비정형 기업 입력은 FM 요청을 구성하기 전에 전처리가 필요한 경우가 많습니다. 세 가지 AWS 서비스가 이 파이프라인의 서로 다른 부분을 담당합니다.

- **Amazon Bedrock Data Automation(BDA).** BDA는 하나의 API 기반 인터페이스로 비정형 문서, 이미지, 비디오, 오디오를 구조화된 데이터로 변환하므로, 별도의 추출 모델을 조율할 필요가 없습니다. 신뢰도를 높이기 위해 기본 제공 시각적 근거 표시와 신뢰 점수를 제공합니다. BDA는 **표준 출력**(기본 요약, 오디오 전사, 프로젝트를 통해 조정되는 비디오 장면 요약)과 **사용자 지정 출력**(문서, 오디오, 이미지에만 해당하며, 사전 정의된 카탈로그 블루프린트나 추출할 정확한 필드를 정의하는 사용자 지정 블루프린트 사용)을 지원합니다. 구성은 BDA **프로젝트**에서 관리하며, `InvokeDataAutomationAsync` API 호출에서 참조합니다.
- **Amazon Transcribe.** 워크로드가 자동 음성 인식을 중심으로 할 때, Amazon Transcribe는 오디오를 실시간(스트리밍) 또는 Amazon S3에서(배치) 텍스트로 변환합니다. 사용자 지정 언어 모델, 다중 채널 오디오, 화자 분리, PII 콘텐츠 수정을 지원합니다(수정과 사용자 지정 모델에는 추가 요금이 부과됨). 최소 시간 없이 1초 단위로 청구되며, 운영 중인 모든 리전에서 추가 비용 없이 자동 PHI 식별로 HIPAA 적격성을 지원합니다. 다만 배치와 스트리밍의 가용성은 리전마다 다릅니다.
- **Amazon Comprehend 엔터티.** 프롬프트를 작성하기 전에 텍스트나 전사본을 구조화된 메타데이터로 보강하려면, Amazon Comprehend는 `DetectEntities`, `BatchDetectEntities`, 또는 비동기 `StartEntitiesDetectionJob`을 사용하여 사전 정의된 엔터티(`COMMERCIAL_ITEM`, `DATE`, `EVENT`, `LOCATION`, `ORGANIZATION`, `OTHER`, `PERSON`, `QUANTITY`, `TITLE`)를 탐지합니다. 각 엔터티에는 신뢰 `Score`, `Type`, `BeginOffset`, `EndOffset`이 포함되므로, 파이프라인에서 신뢰도가 낮은 일치 항목을 걸러낼 수 있습니다. 사전 정의 엔터티 호출에서는 배치 안의 모든 문서가 같은 기본 언어를 사용해야 합니다.

### Converse와 InvokeModel로 요청 형식 지정하기

모든 단일 턴 및 대화형 런타임 추론은 `bedrock-runtime` 엔드포인트에서 실행됩니다. `GetFoundationModel`(`inputModalities`, `outputModalities`, `responseStreamingSupported`)로 모델의 입출력 모달리티와 스트리밍 지원 여부를 확인하고, `modelId`에 기반 모델 ID, 추론 프로필 ID/ARN, Prompt management ARN, 또는 Provisioned Throughput ARN을 전달합니다.

**Converse API**(`Converse`와 `ConverseStream`, `bedrock:InvokeModel` 및 `bedrock:InvokeModelWithResponseStream` IAM 권한 필요)는 메시지를 지원하는 모든 Bedrock 모델에 대해 일관된 스키마를 제공하므로, 페이로드 구조를 다시 작성하지 않고 제공업체를 바꿀 수 있습니다. Converse 요청에는 다음이 포함됩니다.

- **`messages`와 `system`.** `messages`에는 `role`(`user` 또는 `assistant`)이 번갈아 나오는 `Message` 객체 배열과 `ContentBlock` 항목 배열이 들어갑니다. ContentBlock 항목은 `text`, `image`, `document`, `video`, `cachePoint`, `guardContent`, `reasoningContent`, `toolUse`, `toolResult`입니다. `system`은 작업 지침이나 페르소나를 설정합니다. Amazon Nova 모델은 image, document, video 블록에서 Amazon S3 URI(교차 계정 버킷용 선택적 `bucketOwner`를 포함한 `s3Location`)를 허용하지만, 다른 모델은 원시 `bytes`(AWS SDK가 자동으로 base64 인코딩)를 요구하며 `s3Location`을 검증 오류로 거부합니다. `document` 블록에는 항상 함께 `text` 블록을 포함하고 `format`을 지정하십시오. 그렇지 않으면 Bedrock이 `ValidationException`을 던집니다. 또한 `name` 필드는 프롬프트 인젝션에 취약하므로 중립적인 `name`을 고르십시오.
- **공통 필드와 모델별 필드.** 기본 파라미터는 `inferenceConfig`(`maxTokens`, `stopSequences`, `temperature`, `topP`)에 들어가고, `top_k` 같은 제공업체별 옵션은 `additionalModelRequestFields`에 들어갑니다. 또한 `guardrailConfig`, `toolConfig`, `serviceTier`, 호출 로그 필터링을 위한 `requestMetadata`, JSON 포인터로 된 `additionalModelResponseFieldPaths`, `promptVariables`를 연결할 수 있습니다. `modelId`가 Prompt management 프롬프트를 참조하는 경우에는 promptVariables를 사용하며, 이때 요청에 `system`, `inferenceConfig`, `toolConfig`, `additionalModelRequestFields`를 전달할 수 없습니다.

**Invoke API**(`InvokeModel`, `InvokeModelWithResponseStream`, 그리고 비동기 비디오 생성을 위한 `StartAsyncInvoke`)는 모델 계열마다 고유한 `body`를 직접 만들어야 합니다. 예를 들어 Amazon Titan Text Premier는 `inputText`와 `textGenerationConfig`(`maxTokenCount`, `temperature`), OpenAI GPT 모델은 `messages`와 `max_tokens`, Amazon Titan Image Generator는 `taskType`과 `imageGenerationConfig`, Amazon Titan Text Embeddings V2는 `inputText`와 `embeddingTypes`를 사용합니다. 이식성이 높은 다중 턴 및 멀티모달 채팅 애플리케이션에는 Converse를, 이미지 생성, 임베딩, 비동기 비디오처럼 대화형이 아닌 모달리티를 대상으로 할 때는 InvokeModel을 선택하십시오.

### 추론 파라미터로 생성 제어하기

추론 파라미터는 다음 토큰의 확률 분포를 형성하거나 출력 길이를 제한합니다.

- **Temperature.** 확률 분포를 조절합니다. 값이 낮으면 분포가 가팔라져 더 결정론적인 답변이 나오고, 값이 높으면 분포가 평평해져 확률이 낮은 토큰 선택이 늘어납니다.
- **Top K.** 확률 분포와 관계없이 가장 가능성이 높은 `K`개 토큰으로 후보 풀 크기를 고정합니다(`additionalModelRequestFields` 또는 native `body`를 통해 일부 모델에서 지원됨).
- **Top P.** 누적 확률이 `P`%에 도달하는 가장 작은 상위 토큰 집합에서 동적으로 선택합니다(예: `0.8`은 상위 80%를 포함).
- **길이 제어.** 응답 길이(Converse의 `maxTokens` 또는 native 페이로드의 `max_tokens`/`maxTokenCount`), 토큰 페널티, 그리고 **정지 시퀀스**입니다. 정지 시퀀스는 일치하는 문자가 나타나면 생성을 즉시 중단합니다.

### 구조화된 출력으로 유효한 JSON 강제하기

프롬프트 기반 JSON 형식 지정은 모델이 설명을 덧붙이거나 필수 키를 빠뜨릴 때 재시도 루프를 자주 일으킵니다. Bedrock **구조화된 출력**은 `Converse`, `ConverseStream`, `InvokeModel`, `InvokeModelWithResponseStream`, 교차 리전 추론, 배치 추론, `bedrock-mantle`의 Anthropic Messages API 전반에서 디코딩을 제약하여 스키마 준수를 보장합니다. JSON 스키마 출력(Converse에서는 `outputConfig.textFormat`, `output_format`이 지원 중단되어 InvokeModel의 Anthropic Claude에서는 `output_config.format`, 오픈 웨이트 모델에서는 `response_format`) 또는 엄격한 도구 사용(도구 정의 안의 `strict: true`)으로 활성화합니다.

Bedrock은 스키마를 JSON Schema Draft 2020-12의 부분 집합에 대해 검증하며, 지원되지 않는 기능은 HTTP 400으로 즉시 거부합니다. 다음 핵심 규칙과 한도가 적용됩니다.

- **필수 객체 제약.** 스키마의 모든 객체는 `"additionalProperties": false`를 설정해야 합니다. 그렇지 않으면 Bedrock은 400 `ValidationException`을 반환합니다. 재귀 스키마, 외부 `$ref` 링크, 숫자 범위(`minimum`, `maximum`), 문자열 길이 범위(`minLength`, `maxLength`), 정규식 룩어라운드와 역참조는 지원되지 않습니다.
- **복잡성 한도.** 스키마에는 선택적 속성(`required`에서 생략된 속성)이 총 **12개**까지, 유니언 타입 속성(예: `["string", "null"]` 또는 `anyOf`)이 **16개**까지 허용됩니다. 부재할 수 있는 필드가 12개를 넘어야 한다면, 해당 필드를 `required`로 표시하고 최대 16개까지 nullable로 만드십시오.
- **문법 컴파일과 토큰 예산.** 새 스키마에 대한 첫 요청은 제약된 문법을 컴파일하는 데 약 90초가 걸릴 수 있으므로, 클라이언트 읽기 시간 초과를 최소 120초로 설정하십시오. 컴파일된 문법은 24시간 동안 암호화되어 캐시됩니다. 구조화된 출력이 활성화되어 있어도 토큰 상한에 도달하면 JSON이 잘리므로, 전체 페이로드에 충분하도록 `maxTokens` 또는 `max_tokens`를 항상 충분히 높게 설정하십시오. 또한 구조화된 출력은 Anthropic 모델의 인용(citations)과 호환되지 않습니다.

## 실무 작동 방식

청구 팀은 스캔된 청구 패킷에는 BDA 프로젝트를, 녹음된 통화에는 Amazon Transcribe와 Comprehend를 사용합니다. 그다음 `outputConfig.textFormat`과 함께 Bedrock Converse API를 호출하여 보장된 JSON 청구 레코드를 생성합니다.

```json
{
  "system": [
    {
      "text": "Extract structured claim details from the adjuster note and attached PDF."
    }
  ],
  "messages": [
    {
      "role": "user",
      "content": [
        {
          "text": "Extract the claim summary and next action from this document."
        },
        {
          "document": {
            "format": "pdf",
            "name": "claim_packet_01",
            "source": {
              "s3Location": {
                "uri": "s3://amzn-s3-demo-bucket/claim.pdf",
                "bucketOwner": "111122223333"
              }
            }
          }
        }
      ]
    }
  ],
  "inferenceConfig": {
    "temperature": 0.2,
    "topP": 0.9,
    "maxTokens": 1500
  },
  "outputConfig": {
    "textFormat": {
      "type": "json_schema",
      "structure": {
        "jsonSchema": {
          "name": "claim_extraction",
          "description": "Extract validated claim fields",
          "schema": "{\"type\":\"object\",\"properties\":{\"claim_id\":{\"type\":\"string\"},\"summary\":{\"type\":\"string\"},\"next_steps\":{\"type\":\"string\"}},\"required\":[\"claim_id\",\"summary\",\"next_steps\"],\"additionalProperties\":false}"
        }
      }
    }
  }
}
```

`document`의 `s3Location`은 Amazon Nova 모델에서 작동한다는 점에 유의하십시오. 다른 모델을 대상으로 한다면 대신 원시 `bytes`를 전달하십시오.

### 멀티모달 옵션과 추론 옵션 비교하기

| 기능 | 주요 API 또는 필드 | 가장 적합한 사용 사례 | 주요 제약 |
|---|---|---|---|
| Bedrock Data Automation | 프로젝트와 함께 `InvokeDataAutomationAsync` | 멀티모달 문서, 이미지, 비디오, 오디오 추출 | 사용자 지정 블루프린트는 문서, 오디오, 이미지에만 적용 |
| Amazon Transcribe + Comprehend | 스트리밍/배치 ASR + `DetectEntities` | 전용 음성 전사, PII 수정, 엔터티 오프셋 | Comprehend 배치 호출은 배치당 하나의 언어 필요 |
| Converse API | `Converse`, `ConverseStream` | FM 전반에서 이식 가능한 다중 턴 및 멀티모달 채팅 | `additionalModelResponseFieldPaths`에 나열되지 않으면 native 필드가 제거됨 |
| Invoke API | `InvokeModel`, `StartAsyncInvoke` | 임베딩, 이미지 생성, 비동기 비디오, native 페이로드 | 요청 `body` 스키마가 모델 제공업체마다 다름 |

:::predict invoice extraction 결과는 유효한 JSON이지만 total 필드가 원본 페이지에 표시된 금액과 다릅니다. 워크플로에서 결제를 완료 처리해도 됩니까?
아니요. 유효한 JSON은 응답 구조만 확인합니다. 결제 작업을 보류하고 소스 reference를 보존한 뒤, 재무 상태를 변경하기 전에 불일치를 검증 담당자에게 전달하십시오.
:::

다음 단계에 필요한 정보에 따라 처리 단계를 선택하십시오. 녹음된 고객 통화에는 Transcribe로 텍스트를 만들고 후속 분석에 사용할 수 있습니다. Comprehend는 텍스트에서 지원되는 언어 신호를 찾고, Bedrock Data Automation은 지원되는 multimodal 문서에서 구조화된 정보를 추출할 수 있습니다. 검토자가 불분명한 필드의 원본을 다시 확인할 수 있도록 추출 결과와 함께 원본 reference 및 변환 상태를 보관하십시오. extraction 신뢰도나 올바른 형식의 응답만으로 업무 결정에 사용할 값이 정확하다고 보장되지는 않습니다.

추론 시에는 지원 모델 전반에서 일관된 대화 interface가 유용하면 Converse를 사용하고, provider별 요청 형식이 필요하면 InvokeModel을 사용하십시오. 전송 전에 입력을 검증하고 저장하거나 조치하기 전에 구조화된 출력을 검증하십시오. 스키마 검사는 필드 누락이나 type 오류를 찾지만 사실의 정확성을 보장하지 않습니다. 형식이 잘못된 출력은 검토 가능한 실패로 처리하고 안전한 재시도 정책을 유지하십시오. 애플리케이션이 업무 검증을 마칠 때까지 downstream 변경을 실행하지 마십시오. 모델 parameter는 작업에 맞게 설정하고 같은 대표 입력 집합으로 변경 사항을 비교하십시오.

```oca-lab
{
  "id": "aip13b-branch-01",
  "type": "branch",
  "title": "운영 결정 검토",
  "start": "first",
  "nodes": {
    "first": {
      "prompt": "문서 extraction에서 스키마는 유효하지만 원본 image와 다른 금액이 나왔습니다. 애플리케이션은 어떻게 해야 합니까?",
      "choices": [
        {
          "label": "downstream 작업을 보류하고 불일치를 원본 검토로 전달합니다.",
          "verdict": "best",
          "outcome": "검증할 때까지 원본이 기준 정보입니다.",
          "explain": "구조가 유효해도 추출 값의 정확성이 증명되지는 않습니다.",
          "next": "second"
        },
        {
          "label": "JSON 검증을 통과했으므로 필드를 승인합니다.",
          "verdict": "avoid",
          "outcome": "잘못된 값이 업무 작업을 유발할 수 있습니다.",
          "explain": "스키마 검사는 형식을 확인하며 사실의 정확성은 확인하지 않습니다."
        }
      ]
    },
    "second": {
      "prompt": "수정된 extraction 결과가 추론에 사용할 준비가 됐습니다. 여러 모델에서 공통 대화 interface를 제공하는 요청 경로는 무엇입니까?",
      "choices": [
        {
          "label": "모델 호출이 성공했으므로 응답 검사를 생략합니다.",
          "verdict": "avoid",
          "outcome": "형식이 잘못되거나 불완전한 내용을 놓칠 수 있습니다.",
          "explain": "호출 성공이 유효한 업무 데이터를 보장하지 않습니다."
        },
        {
          "label": "Converse를 사용하고 구조화된 응답을 저장 전에 검증합니다.",
          "verdict": "best",
          "outcome": "애플리케이션이 일관된 요청 경로를 유지하고 결과를 검사합니다.",
          "explain": "Converse는 지원 provider 전반에 통합 interface를 제공합니다."
        }
      ]
    }
  }
}
```

:::warning 흔한 실수
- **Converse에서 Nova가 아닌 모델에 `s3Location`을 전달하는 것.** Amazon Nova 모델만 `image`, `document`, `video` 콘텐츠 블록에서 S3 URI를 허용합니다. 다른 모델은 검증 오류로 거부합니다.
- **`document` 블록에서 `format`을 빠뜨리거나 신뢰할 수 없는 파일 이름을 사용하는 것.** Bedrock은 `name`이나 S3 확장자에서 형식을 추론하지 않으며, 모델은 `name` 문자열을 프롬프트 지침으로 취급할 수 있습니다.
- **구조화된 출력에서 `"additionalProperties": false`를 잊는 것.** 중첩된 객체 중 하나라도 이를 생략하면 400 `ValidationException`이 발생하고, 선택적 속성이 12개를 넘으면 문법 컴파일 중에 실패합니다.
- **첫 구조화된 출력 호출에서 기본 SDK 읽기 시간 초과를 그대로 두는 것.** 처음 문법을 컴파일하는 데는 약 90초가 걸릴 수 있으므로, 클라이언트 읽기 시간 초과를 최소 120초로 설정하십시오.
- **비디오에 사용자 지정 BDA 블루프린트를 사용하는 것.** 표준 출력은 문서, 이미지, 비디오, 오디오를 지원하지만, 사용자 지정 출력 블루프린트는 문서, 오디오, 이미지만 지원합니다.
:::

:::exam-lens 시험 핵심 포인트
- BDA 표준 출력과 사용자 지정 출력(블루프린트, 프로젝트, `InvokeDataAutomationAsync`, 시각적 근거 표시), Amazon Transcribe의 배치 대 스트리밍과 PII/PHI 기능, Amazon Comprehend 엔터티 탐지 API와 신뢰 점수를 알아야 합니다.
- `Converse`/`ConverseStream`(통일된 `messages`, `ContentBlock`, `inferenceConfig`, `additionalModelRequestFields`)과 `InvokeModel`/`StartAsyncInvoke`의 구조적 차이를 알아야 합니다.
- `temperature`, `Top K`, `Top P`, `stopSequences`가 토큰 선택과 출력 길이를 어떻게 바꾸는지 알아야 합니다.
- 구조화된 출력 구성(`outputConfig.textFormat`, `output_config.format`, `response_format`, `strict: true`), Draft 2020-12 규칙(`additionalProperties: false`, 선택적 속성 12개/유니언 16개 한도), 90초 컴파일과 24시간 캐시 동작을 알아야 합니다.
:::

## 요약

- Bedrock Data Automation은 `InvokeDataAutomationAsync`를 통해 멀티모달 파일에서 표준 또는 블루프린트 기반 사용자 지정 구조화 출력을 추출하며, Transcribe와 Comprehend는 전문화된 ASR, 수정, 엔터티 오프셋 추출을 담당합니다.
- Converse API는 Bedrock 모델 전반에서 대화형 및 멀티모달 요청을 표준화하고, `InvokeModel`은 모델 고유 페이로드, 임베딩, 이미지, 비동기 비디오(`StartAsyncInvoke`)를 대상으로 합니다.
- 추론 파라미터(`temperature`, `Top K`, `Top P`, `maxTokens`, `stopSequences`)는 결정성과 다양성의 균형을 맞추고 출력 경계를 제어합니다.
- 구조화된 출력은 스키마가 `additionalProperties: false`를 강제하고, 복잡성 한도 안에 머물며, 충분한 컴파일 시간 초과와 `maxTokens`를 허용할 때 스키마 준수 JSON과 엄격한 도구 인수를 보장합니다.
