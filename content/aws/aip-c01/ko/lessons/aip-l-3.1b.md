---
id: aip-l-3.1b
exam: aip-c01
exam_version: exam guide AIP-C01 (no version number or date shown on the guide pages read)
objective_ids:
- aip-3.1
lang: ko
title: 그라운딩, Automated Reasoning 검사, ApplyGuardrail, 프롬프트 인젝션 방어
summary: 문맥 그라운딩 검사, Automated Reasoning 형식 검증, 분리된 ApplyGuardrail API, 입력 태깅, 프롬프트 인젝션 방어를 Amazon Bedrock에서 결합하는 방법을 설명합니다.
origin: ai-draft
sources:
- url: https://docs.aws.amazon.com/bedrock/latest/userguide/guardrails-contextual-grounding-check.html
  title: Use contextual grounding check to filter hallucinations in responses
  checked: 2026-12-06
  expect:
  - contextual grounding checks
  - grounding threshold and relevance threshold
- url: https://docs.aws.amazon.com/bedrock/latest/userguide/guardrails-automated-reasoning-checks.html
  title: What are Automated Reasoning checks in Amazon Bedrock Guardrails?
  checked: 2026-12-06
  expect:
  - Automated Reasoning checks
  - operate in detect mode only
- url: https://docs.aws.amazon.com/bedrock/latest/userguide/guardrails-use-independent-api.html
  title: Use the ApplyGuardrail API in your application
  checked: 2026-12-06
  expect:
  - ApplyGuardrail API
  - decoupled from foundational models
- url: https://docs.aws.amazon.com/bedrock/latest/userguide/prompt-injection.html
  title: Prompt injection security
  checked: 2026-12-06
  expect:
  - application-level security concern
  - default pre-processing prompt
- url: https://docs.aws.amazon.com/bedrock/latest/userguide/guardrails-test.html
  title: Test your guardrail
  checked: 2026-12-06
  expect:
  - working draft
  - by using streamProcessingMode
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
한 리테일 뱅킹 팀은 수수료 안내서와 대출 자격 문서를 검색하는 파이프라인에 기반한 고객 어시스턴트를 Amazon Bedrock에서 운영하고 있습니다. 운영 전 보안 검토에서 출시를 막는 세 가지 문제가 나왔습니다. 첫째, 모델이 검색된 문단에 없는 수수료 면제를 말하거나, 고객이 해외 송금 수수료를 물었는데 국내 이체 수수료를 정확하게 인용하는 경우가 있었습니다. 둘째, 사내 모기지 자격 마이크로서비스는 Amazon Bedrock 밖의 서드파티 모델을 호출하면서 Bedrock Guardrails를 완전히 우회하고 있었습니다. 셋째, 레드팀 테스트에서 사용자가 제공한 계좌 메모 안에 숨겨진 다중 턴 프롬프트 인젝션 시도가 발견되었습니다. 팀은 문맥 그라운딩 검사가 어디에 적용되어야 하는지, Automated Reasoning 검사가 더 맞는 경우가 언제인지, `ApplyGuardrail`로 안전 장치를 독립적으로 적용하는 방법, 신뢰할 수 있는 참조 문단과 신뢰할 수 없는 사용자 텍스트를 따로 태깅하는 방법, 가드레일 버전을 승격하기 전에 변경 사항을 테스트하는 방법을 결정해야 합니다.
:::

## 알아야 할 핵심 내용

### 문맥 그라운딩 검사와 안전 장치 티어

문맥 그라운딩 검사는 애플리케이션이 참조 소스와 사용자 질의를 모두 제공할 때, 모델 응답의 환각을 탐지하고 걸러냅니다. Amazon Bedrock Guardrails는 모든 응답에 대해 두 가지 서로 다른 차원을 평가합니다:

- **그라운딩**: 응답이 제공된 소스에 근거해 사실상 정확한지 확인합니다. 응답에 소스에 없는 새로운 주장이 들어 있으면 그라운딩 점수가 낮아집니다.
- **관련성**: 응답이 실제로 사용자 질의에 답하는지 확인합니다. 소스에서 그대로 복사했더라도 다른 질문에 답하는 문장은 근거가 있어도 관련성 점수가 낮게 나옵니다.

두 검사 모두 숫자 점수를 만들며, 그라운딩 임계값과 관련성 임계값을 `0`에서 `0.99` 사이로 설정합니다. 임계값을 `1`로 설정하는 것은 모든 콘텐츠를 차단하게 되므로 유효하지 않습니다. 구성된 임계값 중 하나라도 밑도는 응답은 환각으로 탐지되며, `action`이 `BLOCK`으로 설정되어 있으면 차단되고(`action`이 `NONE`으로 설정되어 있으면 차단 없이 표시만 됩니다), 임계값을 높이면 사용자에게 환각 출력이 도달할 가능성이 낮아지는 대신, 경계선에 있는 표현까지 더 많이 걸러냅니다.

`contextualGroundingPolicyConfig` 안의 `tierConfig`에서 두 가지 안전 장치 티어 중 하나를 고릅니다:

- **Classic 티어**(`tierConfig`를 생략할 때의 기본값): 영어, 프랑스어, 스페인어에서 엄격한 그라운딩을 평가합니다. 소스에 명시적으로 나와 있지 않은 표현은, 합리적인 추론이나 대화체 군더더기를 포함해 무엇이든 그라운딩 점수를 낮춥니다. 엄격한 요약, 바꿔 쓰기, 질의응답에 맞습니다.
- **Standard 티어**: 추론이나 대화체 표현이 들어 있는 응답을 지원하며, 같은 답이 다르게 표현되었을 때 더 일관된 점수를 냅니다. Standard 티어는 Standard 티어 콘텐츠 필터와 같은 언어를 지원하고, `crossRegionConfig`(`guardrailProfileIdentifier`)를 통한 교차 리전 추론이 필요하며, 일부 리전에서만 사용할 수 있습니다(지원되지 않는 리전에서 호출하면 `ValidationException`이 반환됩니다). Standard 티어에서 대화형 및 추론 워크로드에는 그라운딩과 관련성의 시작 임계값 `0.7`이 잘 맞습니다.

Standard와 Classic 티어는 같은 텍스트를 다르게 점수화하므로, 티어를 바꾸면 항상 데이터 세트로 임계값을 다시 테스트하세요. API의 미묘한 점도 있습니다. `UpdateGuardrail`은 정책 구성 전체를 대체하므로, 업데이트할 때 `tierConfig`를 생략하면 Standard 티어 가드레일이 조용히 `CLASSIC`으로 되돌아갑니다.

문맥 그라운딩을 설계할 때는 운영상의 세 가지 한도를 확인하세요. 최대 입력 길이는 그라운딩 소스 100,000자, 질의 1,000자, 응답 5,000자입니다. 한 요청에 여러 `grounding_source` 블록(또는 여러 `query` 블록)이 있으면, 청크별로 평가되지 않고 합쳐져서 함께 평가됩니다. 관련성의 경우 어떤 청크 하나라도 관련이 있으면 전체 응답이 관련 있는 것으로 봅니다. 따라서 스트리밍 API에서는 관련 없는 응답이 호출자에게 스트리밍된 뒤, 응답 스트리밍이 끝나고서야 관련 없음으로 표시될 수 있습니다.

### 정책 검증을 위한 Automated Reasoning 검사

문맥 그라운딩 검사는 텍스트가 검색된 문단에 충실한지 검증하지만, **Automated Reasoning 검사**는 수학적 형식 논리를 사용해 자연어 진술을 구조화된 문서에서 추출한 명시적 정책 규칙과 대조하여 검증합니다. 콘텐츠 필터나 거부 주제처럼 이진 패턴 매칭 게이트 역할을 하는 대신, Automated Reasoning 검사는 탐지 모드에서만 작동합니다. 구조화된 결과를 반환하고, 결론을 정당화하는 정확한 정책 규칙과 변수 할당을 인용하고, 응답이 불완전한 곳의 명시되지 않은 가정을 강조하거나, 진술이 규칙과 수학적으로 모순된다는 것을 증명합니다. 애플리케이션은 이 결과를 보고 답을 제공할지, 피드백을 이용해 모델에 다시 쓰도록 요청할지, 아니면 사용자에게 명확화를 요청할지 결정합니다.

Automated Reasoning을 구현하는 방식은 네 단계 수명 주기를 따릅니다:

1. **정책 생성**: 구조화된 원본 문서를 업로드합니다(최대 5MB, 50,000자. 더 큰 정책은 나누어 병합해야 합니다). Automated Reasoning은 `StartAutomatedReasoningPolicyBuildWorkflow`로 형식 논리 규칙과 변수를 추출하고, 원본 진술과 연결된 적용 범위와 정확도 점수가 담긴 충실도 보고서를 만듭니다.
2. **테스트 및 개선**: `StartAutomatedReasoningPolicyTestWorkflow`를 통해 생성된 시나리오와 질의응답 테스트로 규칙을 검증합니다. 이 과정에서 여러 파운데이션 모델을 사용해 자연어를 논리 표현으로 변환합니다.
3. **배포**: 불변 정책 버전을 저장하고 가드레일에 연결합니다(CloudFormation이나 CI/CD로 자동화할 수 있습니다).
4. **통합**: 런타임에 `Converse`, `InvokeModel`, 또는 `ApplyGuardrail` 응답의 결과를 사용합니다.

운영 환경에 의존하기 전에 Automated Reasoning 검사의 경계를 알아 두세요. 현재는 영어(미국)만 지원하며, 스트리밍 API를 지원하지 않고, 프롬프트 인젝션 보호나 주제 이탈 탐지를 제공하지 않습니다. 따라서 콘텐츠 필터와 주제 정책을 함께 써야 합니다. 일반 텍스트 자연어를 요구하므로, 제출물의 어느 부분이라도 Base64, 16진수 이스케이프, 퍼센트 인코딩이 들어 있으면 전체 페이로드가 평가되지 않을 수 있습니다. 검증 지연 시간은 정책 변수의 수에 따라 늘어나며, 지나치게 복잡한 규칙이나 비선형 산술(지수나 무리수 등)은 시간 초과하거나 `TOO_COMPLEX`를 반환할 수 있습니다. `VALID` 결과는 정의된 정책 변수가 포착한 사실에 대해서만 유효성을 보장합니다.

Automated Reasoning 작업(`StartAutomatedReasoningPolicyBuildWorkflow`, `StartAutomatedReasoningPolicyTestWorkflow`, 그리고 런타임 검증)은 추가 구성 없이 원래 지리적 경계(미국, EU, 호주) 안에서 교차 리전 추론을 자동으로 사용하므로, 고객 데이터가 해당 거주 경계 안에 머뭅니다.

### 그라운딩과 가드레일 메커니즘 비교

| 메커니즘 | 평가 방법 | 스트리밍 지원 | 기본 동작 | 주요 용도 |
|---|---|---|---|---|
| 문맥 그라운딩 검사 | 소스와 질의 대비 그라운딩 및 관련성 점수 | 예(관련성은 끝에서 확인) | `BLOCK` 또는 `NONE` | 검색된 청크에 대한 RAG 환각 필터링 |
| Automated Reasoning 검사 | 추출된 정책 규칙에 대한 형식 수학 논리 | 아니요(완성된 텍스트만) | 탐지 모드만(구조화된 결과) | 금융, HR, 의료에서 감사 가능한 규칙 준수 |
| `ApplyGuardrail` API | 모델 호출 없이 구성된 가드레일 정책 실행 | 해당 없음(직접 검사) | `GUARDRAIL_INTERVENED` 또는 `NONE` 반환 | 검색 전 입력 검사, 외부 비 Bedrock 모델 |
| 입력 태그와 한정자 | `grounding_source`, `query`, `guard_content` 구간 표시 | 예(`Invoke*`와 `Converse*`) | 각 블록을 어떤 정책이 검사할지 범위 지정 | 신뢰할 수 있는 RAG 문맥에 대한 오탐 방지 |

### ApplyGuardrail API로 검증 분리하기

`ApplyGuardrail` API는 파운데이션 모델을 호출하지 않고, 미리 구성된 Amazon Bedrock Guardrails로 모든 텍스트를 평가합니다. 파운데이션 모델과 분리되어 있으므로 두 가지 아키텍처 문제를 해결합니다. 첫째, RAG 파이프라인에서 벡터 검색이나 FM 생성에 지연 시간과 비용을 쓰기 전에, `source`를 `INPUT`으로 설정해 `ApplyGuardrail`을 호출하여 허용되지 않는 주제, 프롬프트 공격, PII를 차단할 수 있습니다. 둘째, `source`를 `OUTPUT`으로 설정하여 Amazon Bedrock 밖에서 호스팅되는 모델의 출력에도 조직 전체에 같은 가드레일을 강제할 수 있습니다.

모든 `ApplyGuardrail` 요청은 `guardrailIdentifier`, `guardrailVersion`, `source`(`INPUT` 또는 `OUTPUT`), `content` 블록을 지정합니다. 응답은 `action`(`GUARDRAIL_INTERVENED` 또는 `NONE`), `outputs`(`NONE`일 때는 비어 있고, 익명화되었을 때는 마스킹된 텍스트, 차단되었을 때는 구성된 차단 메시지), `assessments`, `usage` 단위를 반환합니다. 문맥 그라운딩 검사에는 모델 응답이 필요하므로 `INPUT` 프롬프트가 아니라 `OUTPUT` 검사만 평가한다는 점에 유의하세요. 기본적으로 `ApplyGuardrail`(그리고 `Invoke*`나 `Converse*`의 트레이스)은 위반을 일으킨 정책만 보고합니다. `ApplyGuardrail`에서 `outputScope`를 `FULL`로 설정하면(또는 `Invoke*`와 `Converse*`에서 `trace`를 전체 옵션으로 활성화하면), 단어 필터와 정규식 규칙을 제외하고 탐지되지 않은 정책 점수도 디버깅용으로 포함됩니다.

### 입력 태깅과 콘텐츠 한정자

RAG 애플리케이션에서 검색된 문서에는 사용자 입력용 단어 필터나 콘텐츠 필터에 걸리지 않으면서 참조 자료로 쓰여야 하는 민감한 용어나 지침이 자주 들어 있습니다. Amazon Bedrock은 API 계열에 따라 두 가지 메커니즘을 제공합니다:

- **Invoke API(`InvokeModel`, `InvokeModelWithResponseStream`)**: `amazon-bedrock-guardrailConfig`에서 일치하는 `tagSuffix`를 지정하고, 구간을 XML 스타일 태그로 감쌉니다. `<amazon-bedrock-guardrails-groundingSource_xyz>`, `<amazon-bedrock-guardrails-query_xyz>`, `<amazon-bedrock-guardrails-guardContent_xyz>`를 쓰되(`xyz`는 `tagSuffix`로 바꿉니다). `guardContent` 태그가 없으면 다른 정책은 시스템 프롬프트를 건너뛰고 메시지를 평가합니다. `guardContent` 태그가 있으면 다른 정책은 `guardContent` 안에 있는 것만 평가하고, `guardContent` 안에 중첩되지 않은 태그 없는 텍스트, `groundingSource`, `query`는 건너뜁니다.
- **Converse API와 `ApplyGuardrail`**: `guardContent`(`Converse`의 경우) 또는 `content`(`ApplyGuardrail`의 경우) 안의 각 텍스트 블록에 `qualifiers`를 지정합니다. `["grounding_source"]` 또는 `["query"]`로 태그된 블록은 문맥 그라운딩 검사로만 평가되고, 콘텐츠, 주제, 단어, 민감 정보, 프롬프트 공격 필터에서는 건너뜁니다. `["guard_content"]`가 있거나 한정자가 없는 블록은 문맥 그라운딩(응답으로서)과 다른 모든 정책으로 평가됩니다. 그라운딩 소스나 질의를 다른 정책으로도 평가하려면 `["grounding_source", "guard_content"]`처럼 두 한정자를 모두 지정하세요.

### 프롬프트 인젝션 방어와 가드레일 테스트

AWS 공동 책임 모델에 따르면, AWS는 Bedrock 서비스와 인프라를 보호하고, 고객은 프롬프트 인젝션 방지를 포함한 애플리케이션 수준의 보안을 책임집니다. AWS는 프롬프트 인젝션을 데이터베이스 워크로드의 SQL 인젝션에 비유하며, 네 가지 애플리케이션 관행을 권장합니다. 사용자 입력을 Bedrock API에 보내기 전에 검증하고 정제하기, 원시 문자열 연결 대신 구조화된 매개변수화와 최소 권한 사용하기, 정기적인 침투 테스트와 DAST 실행하기, Bedrock SDK를 최신 상태로 유지하기입니다.

Amazon Bedrock Guardrails와 Agents로 구축할 때는 세 가지 추가 통제를 겹겹이 두세요. 가드레일에서 프롬프트 공격 콘텐츠 필터를 켜기, 에이전트의 기본 전처리 프롬프트(가벼운 FM 분류 단계이며, 사용자 지정 AWS Lambda 응답 파서로 커스터마이즈하거나 확장할 수 있음)를 켜기, 그리고 시스템과 사용자 역할을 구분하는 최신 모델을 위해 시스템 프롬프트에 허용 범위를 명확히 정의하기입니다.

콘솔 테스트 창이나 Text 플레이그라운드에서 변경 가능한 `DRAFT` 작업 초안을 사용하여 반복적으로 변경을 테스트한 다음, 운영용으로 불변의 숫자 형식 가드레일 버전을 만드세요. `InvokeModel` 또는 `InvokeModelWithResponseStream`에서는 JSON 본문(`Content-Type: application/json`)의 `amazon-bedrock-guardrailConfig`와 함께 `X-Amzn-Bedrock-GuardrailIdentifier`, `X-Amzn-Bedrock-GuardrailVersion`, `X-Amzn-Bedrock-Trace: ENABLED` 헤더를 전달합니다. 헤더가 가드레일을 활성화하는데 `amazon-bedrock-guardrailConfig`를 빼먹거나, 비활성화되어 있는데 그것을 포함하면 검증 오류가 발생합니다. `InvokeModelWithResponseStream`에서 `streamProcessingMode`는 가드레일 평가를 `SYNCHRONOUS`로 할지 `ASYNCHRONOUS`로 할지 선택하며, 트레이스는 마지막 청크에서만 나타납니다.

## 실무 작동 방식

다음 Python `boto3` 예시는 외부 마이크로서비스 모델이 생성한 응답을 Standard 티어 문맥 그라운딩 가드레일로 검사하기 위해 `ApplyGuardrail`을 사용합니다. `qualifiers`로 검색된 수수료 안내, 사용자의 질문, 후보 응답을 구분하고, `outputScope="FULL"`을 켜서 응답이 통과하더라도 그라운딩과 관련성 점수를 확인할 수 있게 하며, 평가 결과를 출력합니다.

```python
import boto3

client = boto3.client("bedrock-runtime", region_name="us-east-1")

source_text = (
    "Checking account monthly maintenance fee is $10. "
    "Domestic transfers have no charge. "
    "International wire transfers carry a 1% transaction fee."
)
user_query = "What is the fee for an international wire transfer?"
candidate_response = "International wire transfers carry a 1% transaction fee."

response = client.apply_guardrail(
    guardrailIdentifier="my-guardrail-id",
    guardrailVersion="1",
    source="OUTPUT",
    outputScope="FULL",
    content=[
        {
            "text": {
                "text": source_text,
                "qualifiers": ["grounding_source"],
            }
        },
        {
            "text": {
                "text": user_query,
                "qualifiers": ["query"],
            }
        },
        {
            "text": {
                "text": candidate_response,
                "qualifiers": ["guard_content"],
            }
        },
    ],
)

print("Action:", response["action"])
for assessment in response.get("assessments", []):
    cg = assessment.get("contextualGroundingPolicy", {})
    for f in cg.get("filters", []):
        print(f["type"], "score=", f["score"], "threshold=", f["threshold"], "action=", f["action"])
```

`candidate_response`가 대신 `"Domestic transfers have no charge"`라고 말했다면, 이 사실은 `source_text`에 있으므로 그라운딩 점수는 여전히 높겠지만, 관련성 점수는 임계값 아래로 떨어지고 `action`은 `GUARDRAIL_INTERVENED`를 반환합니다. `outputScope`가 `FULL`로 설정되어 있으므로, 애플리케이션은 통과한 응답에 대해서도 정확한 점수를 받으며, 운영에서 `0.7`을 강화하기 전에 오프라인에서 임계값을 조정할 수 있습니다.

:::predict 증거: 근거 관련성이 너무 낮으면 자동 응답을 차단해야 하며, 검토자는 임계값을 조정할 점수 데이터가 필요합니다. 이 결정을 뒷받침하는 평가 구성은 무엇입니까?
관련성 임계값을 지정해 contextual grounding 검사를 사용하고 분석에 필요한 점수 정보가 반환되도록 출력 범위를 구성합니다. 근거가 충분한 사례와 부족한 사례를 테스트하고 개입 동작을 확인한 다음, 기록된 점수로 임계값을 조정한 뒤 프로덕션 적용을 강화합니다.
:::

:::warning 흔한 실수
- **다른 정책 없이 `Automated Reasoning`만 쓰는 것**: Automated Reasoning 검사는 프롬프트 인젝션이나 주제 이탈 응답을 탐지하지 않으며, Base64나 16진수로 인코딩된 난독화는 무시합니다. 항상 콘텐츠 필터와 주제 정책을 함께 쓰세요.
- **Automated Reasoning이 차단하거나 스트리밍할 것이라고 기대하는 것**: Automated Reasoning 검사는 탐지 모드에서만 작동하며 스트리밍 API를 지원하지 않습니다. 따라서 애플리케이션은 완성된 응답의 결과를 직접 검사하고, 다시 쓰기나 차단을 스스로 처리해야 합니다.
- **`UpdateGuardrail` 중에 `tierConfig`를 빼먹는 것**: Standard 티어 문맥 그라운딩 가드레일을 `tierConfig` 없이 업데이트하면 가드레일이 `CLASSIC`으로 되돌아가, 대화형 응답의 점수 체계가 바뀝니다.
- **스트리밍에서 문맥 그라운딩 관련성이 예상과 다르게 동작하는 것**: 관련성은 어떤 청크 하나라도 질의에 답하면 충족되므로, 스트리밍 엔드포인트에서는 관련 없는 응답이 최종 검사가 표시하기 전에 사용자에게 모두 스트리밍될 수 있습니다.
- **`InvokeModel` 헤더에서 `amazon-bedrock-guardrailConfig`를 빼먹는 것**: `X-Amzn-Bedrock-GuardrailIdentifier`로 가드레일을 켜면서 JSON 본문에 일치하는 `amazon-bedrock-guardrailConfig`를 넣지 않거나(또는 `application/json`이 아닌 콘텐츠 유형을 보내면) 오류가 발생합니다.
:::

:::exam-lens 시험 핵심 포인트
- **그라운딩**(`grounding_source`에 의해 사실적으로 뒷받침되는 것)과 **관련성**(`query`에 답하는 것)의 차이, `0`에서 `0.99`까지의 임계값 범위, Classic 대 Standard 티어의 장단점(Standard는 대화형과 추론형 콘텐츠를 지원하며 `crossRegionConfig`가 필요합니다)을 알아 두세요.
- **Automated Reasoning 검사**를 문맥 그라운딩 대신 고를 때를 알아 두세요. 명시적 도메인 규칙에 대한 형식 논리 검증이며 감사 가능한 결과를 내고, 탐지 모드만 지원하며, 영어(미국)만 지원하고, 스트리밍을 지원하지 않으며, 프롬프트 인젝션이나 인코딩된 텍스트 보호는 제공하지 않습니다.
- **`ApplyGuardrail`**이 가드레일 강제를 Bedrock FM 호출에서 어떻게 분리하는지 알아 두세요(`source`의 `INPUT` 대 `OUTPUT`, 디버깅용 `outputScope="FULL"`).
- **`qualifiers`**(`grounding_source`, `query`, `guard_content`)와 **`tagSuffix`** XML 태그가 각 블록을 어떤 정책으로 평가할지 제어한다는 점을 알아 두세요.
- 프롬프트 인젝션은 공동 책임 모델에서 고객의 애플리케이션 수준 책임이며, 입력 검증, 매개변수화된 프롬프트, 가드레일 프롬프트 공격 필터, 에이전트 전처리 프롬프트로 완화한다는 점을 알아 두세요.
:::

## 요약

- 문맥 그라운딩 검사는 참조 소스와 사용자 질의에 대해 응답을 그라운딩과 관련성(`0`에서 `0.99`)으로 점수화합니다.
- Standard 티어는 대화형 및 추론형 답변을 지원하고 교차 리전 추론이 필요하며, Classic 티어는 기본적으로 엄격한 그라운딩을 적용합니다.
- Automated Reasoning 검사는 탐지 모드에서만 버전이 관리되는 형식 논리 정책에 대해 일반 텍스트 영어(미국) 응답을 수학적으로 검증합니다.
- `ApplyGuardrail`은 Bedrock FM을 호출하지 않고 가드레일 검사를 실행하므로, 검색 전 입력 검증과 서드파티 모델을 지원합니다.
- 입력 태그(`tagSuffix`)와 `qualifiers`는 `guard_content`도 함께 포함하지 않는 한 그라운딩 소스와 질의를 관련 없는 필터로부터 분리합니다.
- 입력 정제, 범위가 정해진 시스템 프롬프트, 에이전트 전처리 프롬프트, 테스트된 가드레일 버전을 함께 써서 프롬프트 인젝션을 여러 겹으로 방어하세요.
