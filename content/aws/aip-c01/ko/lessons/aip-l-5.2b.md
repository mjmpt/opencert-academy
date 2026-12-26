---
id: aip-l-5.2b
exam: aip-c01
exam_version: exam guide AIP-C01 (no version number or date shown on the guide pages read)
objective_ids:
- aip-5.2
lang: ko
title: 지식 기반 검색, 가드레일, 호출 로그 문제 해결
summary: 검색 청킹 이상을 진단하고, 지식 기반 쿼리를 테스트하고, 가드레일 트레이스 위반을 검사하여 오탐을 없애고, 모델 호출 로깅으로 문제가 되는 프롬프트를 감사하는 방법을 설명합니다.
origin: ai-draft
sources:
- url: https://docs.aws.amazon.com/bedrock/latest/userguide/knowledge-base-test.html
  title: Test your knowledge base with queries and responses
  checked: 2026-12-06
  expect:
  - AgenticRetrieveStream operation
  - optional metadata filters
- url: https://docs.aws.amazon.com/bedrock/latest/userguide/kb-chunking.html
  title: How content chunking works for knowledge bases
  checked: 2026-12-06
  expect:
  - child and parent chunks
  - Breakpoint percentile threshold
- url: https://docs.aws.amazon.com/bedrock/latest/userguide/guardrails-test.html
  title: Test your guardrail
  checked: 2026-12-06
  expect:
  - X-Amzn-Bedrock-Trace to ENABLED
  - returned only for the last chunk
- url: https://docs.aws.amazon.com/bedrock/latest/userguide/model-invocation-logging.html
  title: Monitor model invocation using CloudWatch Logs and Amazon S3
  checked: 2026-12-06
  expect:
  - CloudWatch Logs Insights
  - up to 100 KB in size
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
고객 대면 지식 기반 어시스턴트를 Amazon Bedrock에 배포한 뒤, 프로덕션에서 세 가지 품질 버그가 드러납니다. 첫째, 가격 표를 대상으로 한 쿼리가 요청된 `numberOfResults`보다 적은 조각을 반환하고, 여러 PDF 인용에는 페이지 번호가 없습니다. 둘째, 청구 분쟁에 관한 정상적인 고객 질문이 모델에 도달하기도 전에 예상치 못하게 차단됩니다. 셋째, 일부 사용자 요청이 주제에서 벗어난 답변을 유발하는데, 개발자들은 모델로 보내진 정확한 프롬프트 본문을 볼 수 없습니다. 청킹이 검색된 구절을 어떻게 바꾸는지 설명하고, 지식 기반 검색을 독립적으로 테스트하고, 가드레일 트레이스를 검사하여 오탐을 없애고, 문제가 되는 프롬프트를 감사하도록 모델 호출 로깅을 활성화해야 합니다.
:::

## 알아야 할 핵심 내용

### 잘못되었거나, 병합되었거나, 누락된 검색 조각 진단하기

청킹과 파싱 규칙은 `Retrieve`가 반환하는 내용을 직접 결정합니다. 기본 청킹은 문장 경계를 유지하면서 텍스트를 대략 300토큰으로 나누고, 고정 크기 청킹은 최대 토큰 한도와 겹침 비율을 지정할 수 있게 합니다. 청킹을 하지 않으면 각 문서 전체가 하나의 조각이 되므로, 파일을 직접 미리 나눠야 하며, 인용에서 페이지 번호를 볼 수 없고 `x-amz-bedrock-kb-document-page-number` 메타데이터 필드로 필터링할 수도 없게 됩니다.

누락되거나 병합된 조각을 디버그할 때 팀을 자주 놀라게 하는 문서화된 동작이 두 가지 있습니다.

- **논리적 경계와 표 또는 그림 확장.** 문서가 마크다운으로 처리되면(`.md` 파일, 고급 또는 기반 모델 파서의 출력, 또는 변환된 HTML), 청커는 페이지와 섹션 같은 논리적 경계를 지키며, 토큰 한도를 늘리더라도 그 경계를 넘어 병합하지 않습니다. 파싱된 페이지에 표나 그림이 있고 전체 페이지 또는 표가 10,000자 이하라면, Amazon Bedrock Knowledge Bases는 그 더 넓은 맥락을 해당 페이지의 모든 조각에 붙입니다. 검색 중에는 일치한 각 조각이 더 넓은 맥락으로 대체되고, 그 맥락을 공유하는 조각들은 하나의 결과로 합쳐지므로, 반환되는 결과 수가 `numberOfResults`보다 적어집니다. 10,000자를 넘으면 더 넓은 맥락은 붙지 않고 일치한 조각만 반환됩니다. 표에 대해 조각 수준의 결과를 얻으려면 청킹을 하지 않고, 사용자 지정 변환 Lambda 함수에서 내용을 나누세요.
- **계층적, 의미적, 멀티모달 청킹.** 계층적 청킹은 정의된 겹침 토큰과 함께 자식 조각과 부모 조각을 중첩합니다. 정밀한 자식 조각을 검색한 뒤 더 넓은 부모 조각으로 대체하므로, 요청보다 적은 결과가 반환될 수도 있습니다. S3 벡터 버킷을 사용할 때 결합된 토큰이 8,000개를 넘는 계층적 청킹은 피하세요. 더 넓은 맥락과 부모 조각이 벡터 메타데이터 크기 제한에 포함되기 때문입니다. `AMAZON_BEDROCK_TEXT`와 `AMAZON_BEDROCK_METADATA`는 필터링할 수 없는 메타데이터 키로 정의하세요. 의미적 청킹은 추가 파운데이션 모델 비용이 발생하며, 최대 토큰, 버퍼 크기(함께 임베딩되는 이웃 문장), **Breakpoint percentile threshold**로 조정합니다(임계값이 높을수록 나누려면 더 큰 비유사성이 필요하므로, 조각이 더 적고 더 커짐). 멀티모달 파일의 경우, Nova 멀티모달 임베딩은 모델 수준에서 1초에서 30초 사이로 청킹하고(기본 5초, 오디오가 있어도 비디오 파일에서는 비디오 길이가 기준이 됨), Bedrock Data Automation(BDA) 파서는 표준 텍스트 청킹을 적용하기 전에 미디어를 전사본과 장면 요약으로 변환합니다.

### 지식 기반 검색과 쿼리 동작 테스트하기

시스템 프롬프트를 다시 쓰기 전에, 검색 품질을 모델 생성과 분리하여 확인하세요. `Retrieve` 작업을 직접 호출하여 반환된 조각을 검사하거나, 쿼리와 생성 테스트를 실행하여 검색된 구절로 만든 최종 답변을 검증할 수 있습니다. 테스트 중에는 어떤 원본 문서가 참여할지 제한하기 위해 선택적 메타데이터 필터를 붙이고, 재순위 지정 모델을 테스트하여 더 관련성 높은 조각을 맨 위로 올릴 수도 있습니다.

테스트 옵션은 고객 관리형 지식 기반을 실행하는지 Amazon Bedrock 관리형 지식 기반을 실행하는지에 따라서도 달라집니다. 관리형 지식 기반은 `AgenticRetrieveStream` 작업을 통한 에이전트 검색을 지원하며, 이 작업은 복잡한 질의를 하위 질의로 나누고 데이터 소스 전반에서 관련 구절을 반복적으로 검색합니다.

### 테스트 창과 트레이스로 가드레일 오탐 조사하기

가드레일이 정상적인 트래픽을 차단하면, 새 변경 불가능 버전을 게시하기 전에 작업 초안(`DRAFT`)을 반복 수정하세요. `DRAFT`나 새로 만든 버전에 대한 변경은 애플리케이션이 그 버전 식별자를 명시적으로 참조하기 전까지 프로덕션 애플리케이션에 영향을 주지 않습니다. 콘솔에서는 Guardrails 테스트 창(또는 Text playground)을 열고, `Working draft` 또는 저장된 버전을 선택하고, 모델을 고른 뒤 프롬프트를 실행하고, **Guardrail check** 아래의 위반 개수를 검토한 다음, **View trace**를 선택해 **Prompt**와 **Model response** 탭을 검사하세요.

`InvokeModel`, `InvokeModelWithResponseStream`, `Converse`에 대한 자동화된 API 테스트에서는, `X-Amzn-Bedrock-GuardrailIdentifier` 및 `X-Amzn-Bedrock-GuardrailVersion`과 함께 `X-Amzn-Bedrock-Trace`를 `ENABLED`로 설정하고, JSON 요청 본문에 `"amazon-bedrock-guardrailConfig"`를 포함하세요. 이 객체는 입력 태깅을 위한 `tagSuffix`와, `InvokeModelWithResponseStream`을 위한 `streamProcessingMode`(`SYNCHRONOUS` 또는 `ASYNCHRONOUS`)를 받습니다. Amazon Bedrock은 `amazon-bedrock-guardrailConfig` 없이 가드레일을 활성화하는 요청, `amazon-bedrock-guardrailConfig`를 계속 보내면서 가드레일을 비활성화하는 요청, 또는 `application/json`이 아닌 `Content-Type`을 사용하는 요청을 거부합니다. 또한 Cohere Command 모델은 가드레일과 함께 사용할 때 `num_generations`가 1인 경우만 허용한다는 점도 참고하세요.

응답에서 `amazon-bedrock-guardrailAction`은 `INTERVENED` 또는 `NONE`을 보고하며, `amazon-bedrock-trace.guardrail`은 `modelOutput`, `input`, `outputs`의 세부 정보를 제공합니다. 각 평가는 `topicPolicy.topics`, `contentPolicy.filters`(`type`, `confidence`, `filterStrength`, `action`), `wordPolicy`(`customWords`와 `PROFANITY` 같은 `managedWordLists`), `sensitiveInformationPolicy`(`BLOCKED` 또는 `ANONYMIZED`를 보여 주는 `piiEntities`와 `regexes`), `invocationMetrics`(`guardrailProcessingLatency`, `usage`, `guardrailCoverage`)를 세분화합니다. `InvokeModelWithResponseStream`에서는 가드레일 트레이스가 마지막 청크에서만 반환됩니다.

### 모델 호출 로깅으로 프롬프트와 응답 감사하기

모델 호출 로깅은 기본적으로 비활성화되어 있습니다. 콘솔이나 `PutModelInvocationLoggingConfiguration`(`GetModelInvocationLoggingConfiguration` 및 `DeleteModelInvocationLoggingConfiguration`과 함께 관리)으로 활성화하면, `bedrock-runtime` 엔드포인트의 `Converse`, `ConverseStream`, `InvokeModel`, `InvokeModelWithResponseStream`에 대한 전체 요청, 응답, 메타데이터를 캡처합니다. `bedrock-mantle`로 보낸 호출은 호출 로깅으로 캡처되지 않습니다. 텍스트, 이미지, 임베딩, 비디오 모달리티는 어떤 조합으로든 로깅할 수 있습니다.

로그는 CloudWatch Logs, Amazon S3, 또는 둘 다에 게시할 수 있으며, 대상은 같은 계정과 리전에 있어야 합니다. CloudWatch Logs 이벤트와 S3 gzip 압축 JSON 배치는 최대 100 KB의 JSON 본문을 인라인으로 저장합니다. 이미지 같은 바이너리 페이로드나 100 KB를 넘는 JSON 본문은 S3 데이터 접두사 아래 별도 객체로 업로드되고, 로그 항목에 참조가 남습니다. S3 버킷은 `bedrock.amazonaws.com`에 대한 버킷 정책(`s3:PutObject`, 그리고 SSE-KMS를 사용하는 경우 `kms:GenerateDataKey`)이 적용되도록 ACL을 비활성화해야 하며, CloudWatch Logs에는 `logs:CreateLogStream`과 `logs:PutLogEvents`를 부여하는 서비스 역할이 필요합니다.

모든 `ModelInvocationLog` 레코드(`schemaVersion` `"1.0"`)에는 `timestamp`, `requestId`, `operation`, `modelId`, `identity.arn`, 호출자가 제공한 선택적 `requestMetadata`, `input.inputBodyJson`, `input.inputTokenCount`, `output.outputBodyJson`, `output.outputTokenCount`가 포함됩니다. CloudWatch Logs Insights로 쿼리하거나(`identity.arn`으로 그룹화하거나 토큰 수로 필터링), Amazon Athena로 S3 객체를 분석하면, 잘못된 형식의 프롬프트, 누락된 맥락, 예상치 못한 호출자 트래픽을 드러낼 수 있습니다.

## 실무 작동 방식

`InvokeModel`을 통해 가드레일 오탐을 재현하고 캡처된 호출 로그 페이로드를 검사하려면, `X-Amzn-Bedrock-Trace: ENABLED`와 함께 `amazon-bedrock-guardrailConfig`를 담은 JSON 요청 본문을 보내고, Python에서 트레이스와 로그 필드를 파싱합니다.

```json
{
  "prompt": "Explain why my billing invoice shows two charges.",
  "amazon-bedrock-guardrailConfig": {
    "tagSuffix": "support-turn",
    "streamProcessingMode": "SYNCHRONOUS"
  }
}
```

트레이스나 `ModelInvocationLog` 레코드가 도착하면, 가벼운 진단 스크립트가 어떤 가드레일 정책이 개입했는지 찾아내고, 로그 레코드에서 정확한 프롬프트 본문과 호출자 신원을 추출합니다.

```python
import json

trace_payload = {
    "amazon-bedrock-guardrailAction": "INTERVENED",
    "amazon-bedrock-trace": {
        "guardrail": {
            "input": {
                "gr-111122223333": {
                    "topicPolicy": {
                        "topics": [{"name": "billing-disputes", "type": "DENY", "action": "BLOCKED"}]
                    },
                    "contentPolicy": {"filters": []},
                    "invocationMetrics": {"guardrailProcessingLatency": 42},
                }
            }
        }
    },
}

log_entry = {
    "schemaType": "ModelInvocationLog",
    "schemaVersion": "1.0",
    "operation": "Converse",
    "modelId": "MODEL_ID",
    "identity": {"arn": "arn:aws:sts::111122223333:assumed-role/SupportApp/session-1"},
    "requestMetadata": {"environment": "production"},
    "input": {"inputContentType": "application/json", "inputBodyJson": {"messages": []}, "inputTokenCount": 25},
    "output": {"outputContentType": "application/json", "outputBodyJson": {}, "outputTokenCount": 150},
}

if trace_payload["amazon-bedrock-guardrailAction"] == "INTERVENED":
    guardrail_data = trace_payload["amazon-bedrock-trace"]["guardrail"]["input"]["gr-111122223333"]
    print("Blocked topics:", guardrail_data["topicPolicy"]["topics"])
    print("Latency ms:", guardrail_data["invocationMetrics"]["guardrailProcessingLatency"])

print("Caller:", log_entry["identity"]["arn"], "Input tokens:", log_entry["input"]["inputTokenCount"])
```

### 검색, 가드레일, 로깅 증상 문제 해결

| 관찰된 증상 | 가능한 원인 | 확인 방법 | 권장 해결책 |
|---|---|---|---|
| `numberOfResults`보다 적은 조각이 반환됨 | 파싱된 표에 대한 더 넓은 맥락, 또는 계층적 청킹의 부모 대체 | 조각 길이와 마크다운 또는 파서 설정 검사 | 표 조각 수준을 위해 청킹을 쓰지 않고 사용자 지정 변환 Lambda 사용 |
| 인용에 페이지 번호가 없음 | 청킹을 선택하지 않아 `x-amz-bedrock-kb-document-page-number`가 비활성화됨 | 데이터 소스 청킹 구성 확인 | 기본, 고정 크기, 계층적, 또는 의미적 청킹으로 전환 |
| 가드레일의 거짓 양성 차단 | 지나치게 넓은 거부 주제, 콘텐츠 필터 강도, 또는 관리형 단어 목록 | `X-Amzn-Bedrock-Trace`를 `ENABLED`로 설정하고 `amazon-bedrock-trace` 검사 | 주제 정의를 다듬고, 필터 강도를 낮추고, `DRAFT`에서 테스트 |
| `ModelInvocationLog` 페이로드 누락 | 호출이 `bedrock-mantle`로 갔거나, S3 전달 없이 본문이 100 KB를 넘음 | 엔드포인트 이름과 `GetModelInvocationLoggingConfiguration` 확인 | `bedrock-runtime` 호출을 로깅하고 같은 리전의 S3 대상 추가 |

:::predict 지식 기반 쿼리가 결과 열 개를 요청했지만 더 적은 수를 반환합니다. 반환된 청크에는 파싱된 표에서 나온 더 넓은 맥락이 포함되어 있습니다. 이를 검색 실패로 판단하기 전에 운영자는 무엇을 확인해야 합니까?
공유된 더 넓은 맥락이 포함되었는지 청크 내용과 파싱 동작을 확인하십시오. 파싱된 표나 그림은 겹치는 내용을 결합한 맥락을 반환할 수 있습니다. 따라서 요청한 결과 한도가 더 높아도 서로 다른 결과의 수는 줄어들 수 있습니다.
:::

:::warning 흔한 실수
- **`Retrieve`가 항상 `numberOfResults`개의 항목을 반환한다고 가정하는 것.** 파싱된 표나 그림에 대한 공유된 더 넓은 맥락과, 계층적 청킹에서의 부모 조각 대체는 중복 맥락을 하나의 결과로 병합합니다.
- **S3 벡터 버킷에서 토큰 수가 많은 계층적 청킹을 쓰는 것.** 결합된 조각이 8,000토큰을 넘으면 벡터 메타데이터 한도에 닿을 수 있습니다. 크기를 줄이고 `AMAZON_BEDROCK_TEXT`와 `AMAZON_BEDROCK_METADATA`를 필터링할 수 없는 키로 설정하지 않는 한 그렇습니다.
- **가드레일이 비활성화되어 있는데 `amazon-bedrock-guardrailConfig`를 보내는 것.** 활성 가드레일 없이 구성 필드를 전달하거나, 활성화되어 있는데 생략하거나, JSON이 아닌 `Content-Type`을 쓰면 요청 오류가 발생합니다.
- **스트리밍 가드레일 트레이스가 초기 청크에 있을 것이라고 기대하는 것.** `InvokeModelWithResponseStream`에서 `amazon-bedrock-trace`는 마지막 청크에만 나타납니다.
- **`bedrock-mantle`로 보낸 호출이나 100 KB를 넘는 이미지를 CloudWatch Logs에서 찾는 것.** 호출 로깅은 `bedrock-runtime` 작업만 캡처하며, 100 KB를 넘는 페이로드나 바이너리 이미지는 S3 대상이 필요합니다.
:::

:::exam-lens 시험 핵심 포인트
- 파싱된 마크다운 표나 그림(최대 10,000자)과 계층적 자식-부모 대체가 반환되는 결과 수를 줄이는 이유, 그리고 청킹을 하지 않으면 `x-amz-bedrock-kb-document-page-number`가 사라지는 이유를 알아야 합니다.
- `Retrieve`, 재순위 지정, 메타데이터 필터로 검색을 따로 테스트하는 방법과, 관리형 지식 기반에 대해 `AgenticRetrieveStream`을 쓰는 방법을 알아야 합니다.
- 가드레일 트레이스 헤더(`X-Amzn-Bedrock-Trace: ENABLED`), `amazon-bedrock-guardrailConfig` 규칙, `amazon-bedrock-trace` 구조(`topicPolicy`, `contentPolicy`, `wordPolicy`, `sensitiveInformationPolicy`, `invocationMetrics`)를 알아야 합니다.
- `bedrock-runtime` 범위, CloudWatch Logs의 100 KB 인라인 상한, S3 ACL과 KMS 요건, `ModelInvocationLog` 필드(`identity.arn`, `requestMetadata`, `inputBodyJson`, `inputTokenCount`)를 알아야 합니다.
:::

## 요약

- 생성 프롬프트를 조정하기 전에 `Retrieve`, 메타데이터 필터, 재순위 지정기로 검색을 직접 테스트하세요. 관리형 지식 기반에서는 `AgenticRetrieveStream`을 사용하세요.
- 조각이 누락된 것처럼 보이면, 마크다운 표 맥락 첨부(최대 10,000자), 계층적 부모 대체, `no chunking`의 메타데이터 트레이드오프를 고려하세요.
- `DRAFT`에서 `X-Amzn-Bedrock-Trace: ENABLED`로 가드레일 변경을 테스트하고, `amazon-bedrock-trace` 정책과 `invocationMetrics`를 검사하여 오탐을 해결하세요.
- `bedrock-runtime` 모델 호출 로깅을 CloudWatch Logs와 같은 리전의 S3에 활성화한 뒤, `ModelInvocationLog` 레코드를 쿼리하여 프롬프트와 토큰 사용량을 감사하세요.
