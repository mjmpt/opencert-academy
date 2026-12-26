---
id: aip-l-1.6
exam: aip-c01
exam_version: exam guide AIP-C01 (no version number or date shown on the guide pages read)
objective_ids:
- aip-1.6
lang: ko
title: Amazon Bedrock 파운데이션 모델을 위한 프롬프트 엔지니어링 기초
summary: 일관된 모델 출력을 위해 프롬프트 구성 요소, 퓨샷 예시, 단계별 추론, 출력 지시자, 재사용 가능한 템플릿, 추론 파라미터를 구조화하는 방법을 설명합니다.
origin: ai-draft
sources:
- url: https://docs.aws.amazon.com/bedrock/latest/userguide/prompt-engineering-guidelines.html
  title: Prompt engineering concepts
  checked: 2026-12-06
  expect:
  - few-shot prompting
  - Prompt template
- url: https://docs.aws.amazon.com/bedrock/latest/userguide/design-a-prompt.html
  title: Design a prompt
  checked: 2026-12-06
  expect:
  - Use output indicators
  - Control the model response
- url: https://docs.aws.amazon.com/aws-certification/latest/ai-professional-01/ai-professional-01-domain1.html
  title: 'Content Domain 1: Foundation Model Integration, Data Management, and Compliance'
  checked: 2026-12-06
  expect:
  - chain-of-thought instruction patterns
  - output format specifications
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
한 재무 운영 팀은 들어오는 고객 이메일을 분류하고 계좌 번호와 날짜를 추출하기 위해 Amazon Bedrock 기반의 티켓 분류 도구 프로토타입을 만들었습니다. 초기 테스트에서 파운데이션 모델은 구조화된 필드 대신 긴 대화체 단락을 반환했고, 팀의 분류 체계에 없는 범주를 추측했으며, 이메일에 날짜가 없을 때는 날짜를 지어냈습니다. 개발자들은 샘플 이메일 다섯 개를 놓고 문구를 즉흥적으로 바꿔 보았는데, 그 결과 다른 묶음의 티켓에서 정확도가 깨졌습니다. 추론 파라미터를 조정하기 전에, 구조화된 구성 요소, 명시적인 출력 지시자, 퓨샷 예시, 복잡한 티켓을 위한 단계별 추론, 재사용 가능한 템플릿, 그리고 엄격한 테스트 분할을 사용하여 프롬프트를 다시 설계해야 합니다.
:::

## 알아야 할 핵심 내용

### 프롬프트 구성 요소와 지시문 배치

프롬프트 엔지니어링은 분류, 요약, 질의응답, 코드 생성 같은 작업에서 모델이 원하는 출력을 만들도록 대형 언어 모델(LLM)에 보내는 텍스트 입력을 최적화합니다. 잘 구성된 프롬프트는 사용 사례와 가용 데이터에 따라 서로 다른 구성 요소 하나 이상을 결합합니다.

- **작업 또는 지시.** LLM이 수행할 동작을 명시적으로 알려 줍니다. 예를 들어 텍스트를 한 문장으로 요약하거나, 이메일을 이름 붙은 범주로 분류하는 것입니다.
- **작업의 문맥.** 도메인이나 입력 출처에 대한 배경을 제공합니다. 예를 들어 텍스트가 고객 리뷰이거나 정책 문서의 발췌문이라고 밝히는 것입니다.
- **시연 예시.** 형식과 결정 경계를 보정하는 짝을 이룬 입력 및 출력 예시입니다.
- **입력 텍스트.** 모델이 다루는 대상 단락, 레코드, 또는 질문입니다.

Amazon Bedrock LLM에서 좋은 결과를 얻으려면 모호성을 없애는 단순하고 명확하며 완전한 지시를 작성하십시오. 분류 작업에서는 "텍스트를 분류하라"고 추상적으로 묻지 말고, 정확한 후보 레이블을 명시적으로 이름 붙이십시오. 명시적인 선택지가 없으면 모델은 범주 레이블 대신 자유 형식 요약을 내놓는 경향이 있습니다. 질문, 지시, 답변 선택지는 긴 문맥 단락 뒤의 프롬프트 끝에 배치하여, 모델이 무엇을 추출하고 결정할지에 계속 집중하도록 하십시오.

`\n` 같은 구분자 문자도 모델 동작을 바꿉니다. 플레이그라운드가 아니라 원시 API 호출로 접근하는 Anthropic Claude 모델의 경우, 프롬프트를 `\n\nHuman:`과 `\n\nAssistant:` 줄바꿈 구분자로 감싸십시오. Amazon Titan Text 모델의 경우, 프롬프트 끝에 `\n`을 덧붙이고 분류 선택지를 `\n`으로 구분하여, 모델이 나열된 선택지 중에서 깔끔하게 고르도록 하십시오. API 호출은 상태가 없으므로, 이전 상호작용을 현재 프롬프트 안에 포함하지 않으면 모델은 이전 프롬프트를 기억하지 못합니다.

### 제로샷 vs 퓨샷 프롬프팅과 구분자

지시만으로는 어조, 스키마, 예외 사례 동작을 안정적으로 강제할 수 없을 때, 프롬프트 안에 짝을 이룬 입력과 원하는 출력 예시를 추가하십시오. 이 기법은 **퓨샷 프롬프팅**(또는 문맥 내 학습)이라고 하며, 각 "샷"은 짝을 이룬 시연 하나입니다.

- **제로샷 프롬프팅.** 입력-출력 예시를 포함하지 않습니다. 입력 토큰이 적게 들고, 지시와 레이블이 모호하지 않으면 단순한 감정 분석이나 간단한 추출에 잘 작동합니다.
- **퓨샷 프롬프팅.** 실제 입력 앞에 여러 개의 짝을 이룬 예시를 포함합니다. 텍스트 분류 같은 단순한 작업에서는 보통 3~5개의 예시로 충분하며, 문맥 없는 질의응답처럼 더 어려운 작업은 예시를 더 많이 주면 도움이 됩니다. 실제 입력과 의미적으로 유사한 예시를 고르면 결과가 더 좋아집니다.

Anthropic Claude 모델용 퓨샷 프롬프트를 만들 때는 각 시연을 `<example></example>` 태그로 감싸고, `Human:`과 `Assistant:` 대신 `H:`와 `A:` 같은 구별되는 내부 구분자를 사용하십시오. 실제 질의에서는 마지막 `A:`를 생략하고 `Assistant:`로 끝내어, 모델이 예시를 실제 대화 차례와 혼동하지 않고 최종 답변을 생성하도록 하십시오.

| 기법 | 선택 시점 | 핵심 형식 지정 방법 | 주요 트레이드오프 |
|---|---|---|---|
| 제로샷 프롬프팅 | 명시적 지시와 레이블 목록이 있는 단순 작업 | 지시와 선택지를 끝에 배치 | 토큰 비용이 가장 낮지만, 미묘한 형식에 대한 통제력은 낮음 |
| 퓨샷 프롬프팅 | 경계가 모호하거나 출력 스타일이 엄격한 경우 | 의미적으로 유사한 예시 3~5개 사용. Claude 예시는 `H:`와 `A:`를 사용하는 `<example>` 태그로 감싸기 | 입력 토큰 비용은 높지만 정확도와 형식 준수가 높아짐 |
| 사고 연쇄(chain-of-thought) 프롬프팅 | 다단계 산술, 논리, 복잡한 추론 | Titan에게 "Think step-by-step"을 요청하거나 Claude에게 단계별 추론을 확인하도록 요청 | 추론 정확도는 높아지지만 출력 토큰 수와 지연 시간이 늘어남 |
| 출력 지시자와 기본값 | 구조화된 파싱이나 신뢰도 낮은 환각 방지 | XML 태그, 길이 제한, `"I don't know."` 같은 대체 응답 지정 | 하위 파싱이 예측 가능해지지만, 여전히 검증이 필요할 수 있음 |

### 사고 연쇄 추론, 출력 지시자와 기본값

기본 프롬프팅이 복잡한 다단계 작업에서 실패하면, 모델이 단계별로 답을 쌓아 가도록 지시하십시오(사고 연쇄 지시 패턴). Amazon Titan 모델에서는 `Think step-by-step to come up with the right answer.`라는 문구를 추가하면, 모델이 최종 결과를 말하기 전에 중간 계산을 펼쳐 놓도록 안내합니다. Anthropic Claude 모델에서는 모델에게 문제를 단계별로 풀도록 명시적으로 요청하면(예: `Assistant: Can I think step-by-step?\nHuman: Yes, please do.\nAssistant:`), 구조화된 중간 추론이 유도됩니다.

구조를 통제하고 환각을 막으려면 다음을 사용하십시오.

- **출력 지시자를 사용하십시오.** 프롬프트에 정확한 길이나 형식 제약을 명시합니다. 예를 들어 요약을 한 구절로 요청하거나, 연도만 출력하도록 요청하거나, 값을 `<name></name>`과 `<year></year>` XML 태그 안에 반환하도록 지시하는 것입니다. 명시적인 출력 지시자가 없으면 모델은 기본적으로 장황한 산문을 씁니다.
- **기본 출력을 제공하십시오.** 모델이 확신이 없거나 정보가 없을 때 무엇을 반환할지 지시합니다. 예를 들어 답을 검증할 수 없으면 `"I don't know."`라고 응답하도록 하는 것입니다. 이렇게 하면 확신에 찬 듯하지만 틀린 완성을 줄일 수 있습니다.
- **수식어로 다듬으십시오.** 도메인/입력 명세(텍스트의 출처), 작업 명세(정확한 목표), 레이블 설명(각 범주의 정의), 출력 명세를 추가합니다. 프롬프트 개선만으로 환각을 멈출 수 없다면, 검색 증강 생성(RAG)으로 프롬프팅을 보완하거나 다른 모델을 평가하십시오.

### 프롬프트 템플릿, 일반화와 추론 파라미터

**프롬프트 템플릿**은 지시, 퓨샷 예시, 문맥, 실행 시점 입력을 위해 이중 중괄호(`{{ }}`)로 표시된 교체 가능한 자리 표시자를 가진 재사용 가능한 레시피를 정의합니다. 실행 시점 값을 대입할 때는 중괄호 표시를 제거하여, 모델로 보내는 최종 프롬프트 텍스트에 나타나지 않도록 하십시오.

몇 개의 익숙한 티켓에만 맞춰 프롬프트가 과적합되는 것을 피하려면 샘플 데이터 세트를 두 개의 하위 집합으로 나누십시오. 하나는 프롬프트 편집을 시도하고 응답 변화를 관찰하기 위한 **개발** 세트이고, 다른 하나는 본 적 없는 입력에서 최종 후보 프롬프트를 검증하기 위해서만 따로 떼어 둔 작은 **보류 테스트** 세트입니다.

프롬프트 구조가 잘 일반화되면, 결정론성과 길이를 제어하도록 추론 파라미터를 조정하십시오.

- **Temperature(0~1).** 창의성을 제어합니다. 결정론적 추출과 분류에는 `temperature = 0`(낮은 값)을 설정하고, 다양하거나 창의적인 출력이 필요하면 값을 높이십시오.
- **최대 생성 길이 / 최대 새 토큰.** 생성되는 토큰 수에 상한을 두어 비용을 줄이고, 분류처럼 짧은 작업에서 장황해지는 것을 막습니다.
- **Top-p.** 누적 확률로 후보 토큰을 거릅니다. `1.0`보다 낮은 값은 선택지를 확률이 높은 토큰으로 제한하여 더 안정적인 완성을 만듭니다.
- **종료 토큰 / 종료 시퀀스.** 지정된 토큰 시퀀스가 출력되면 생성을 멈춥니다.
- **모델별 파라미터.** Anthropic Claude 모델은 `Top-k`를 추가로 제공하고, AI21 Labs Jurassic 모델은 presence, count, frequency, 특수 토큰 페널티를 추가로 제공합니다.

## 실무 작동 방식

재무 운영 팀은 도메인 문맥, `<example>` 퓨샷 구분자, 명시적인 XML 출력 지시자, 기본 대체 출력, 프롬프트 끝의 지시문 배치를 결합하는 재사용 가능한 Python 빌더를 티켓 분류 프롬프트 템플릿에 대해 구현할 수 있습니다.

```python
PROMPT_TEMPLATE = """Human: You are assisting a financial operations team with ticket triage.
Analyze the customer email and extract the category, account identifier, and incident year.
Choose exactly one category from:
a) billing_dispute
b) card_replacement
c) account_access

If the year is not stated in the email, output unknown inside the <year></year> tag.
Return your answer strictly using <category></category>, <account></account>, and <year></year> tags.

Here are some examples.
<example>
H: My card was charged twice for order 8821 on account ACCT-402 in 2025.
A: <category>billing_dispute</category> <account>ACCT-402</account> <year>2025</year>
</example>
<example>
H: I lost my corporate debit card for account ACCT-915 and need a replacement shipped.
A: <category>card_replacement</category> <account>ACCT-915</account> <year>unknown</year>
</example>

Email text:
{{INPUT_EMAIL}}

Classify the email and extract the fields above.
Assistant:"""


def build_triage_prompt(email_text: str) -> str:
    clean_email = email_text.strip()
    return PROMPT_TEMPLATE.replace("{{INPUT_EMAIL}}", clean_email)


sample_email = "I cannot sign in to account ACCT-771 since my password reset failed in 2026."
rendered_prompt = build_triage_prompt(sample_email)
print(rendered_prompt)
```

`{{INPUT_EMAIL}}`가 호출 전에 깔끔하게 대체되는 템플릿 자리 표시자로 작동하고, 예시가 `H:`와 `A:` 표시가 있는 `<example>` 태그로 분리되며, 선택지가 `\n` 구분자로 명시적으로 나열되고, 최종 작업 지시가 `Assistant:` 바로 앞 맨 아래에 놓이는 방식에 주목하십시오. 추론 시점에 팀은 이 프롬프트를 `temperature = 0`과 낮은 최대 토큰 한도와 함께 보류 테스트 세트에서 검증한 뒤에 프롬프트를 승격합니다.

:::predict 티켓 분류기가 승인된 label 중 하나 대신 문단을 출력하고, few-shot 예시는 현재 queue와 다른 범주를 사용합니다. 프롬프트 담당자는 무엇부터 수정해야 합니까?
허용된 label을 명시하고 분류 작업을 직접 정의한 뒤, 티켓 텍스트 다음에 지시와 선택지를 둡니다. 범주가 맞지 않는 예시는 현재와 같은 범주를 사용하고 실제 티켓과 비슷한 예시로 바꿉니다. 문단 출력은 결과 형식에 대한 약속이 불명확하다는 뜻이고, 오래된 예시는 서로 다른 경계를 학습시킵니다. label을 명확히 한 뒤 zero-shot 프롬프트부터 시작합니다. 테스트에서 사례가 여전히 모호할 때만 관련 예시를 소수 추가합니다. 기대하는 출력 형식과 근거가 부족할 때의 대체 응답을 지정하고, 후속 routing 전에 응답을 검증합니다. 범주를 맞추지 않은 채 예시 수만 늘리면 잘못된 판단을 강화하고 token 비용만 늘어납니다.
:::

```oca-lab
{
  "id": "aip16-branch-01",
  "type": "branch",
  "title": "불확실한 티켓 분류",
  "start": "labels",
  "nodes": {
    "labels": {
      "prompt": "티켓에는 사용자가 로그인할 수 없다고 적혀 있지만 error code는 없습니다. 분류기는 문단을 반환합니다. 프롬프트 담당자는 먼저 무엇을 해야 합니까?",
      "choices": [
        {
          "label": "티켓에 관해 더 자세한 문단을 요청합니다.",
          "verdict": "avoid",
          "outcome": "응답이 여전히 routing 필드에 맞지 않을 수 있습니다.",
          "explain": "이 작업에는 더 많은 설명이 아니라 범주가 필요합니다."
        },
        {
          "label": "승인된 label을 지정하고 label 하나만 출력하도록 요구합니다.",
          "verdict": "best",
          "outcome": "응답에 명확한 분류 규칙이 적용됩니다.",
          "explain": "선택지를 명시하면 자유 형식 출력을 줄일 수 있습니다.",
          "next": "evidence"
        }
      ]
    },
    "evidence": {
      "prompt": "테스트 티켓 하나가 여전히 두 범주 사이에 걸립니다. 기존 예시는 이전 queue를 사용합니다. 다음에 무엇을 테스트해야 합니까?",
      "choices": [
        {
          "label": "현재 범주 정의를 사용한 관련 쌍 예시를 추가합니다.",
          "verdict": "best",
          "outcome": "모델이 현재 적용되는 경계에 맞는 예시를 봅니다.",
          "explain": "Few-shot 예시는 실제 작업과 비슷해야 합니다."
        },
        {
          "label": "이전 예시를 유지하고 관계없는 예시를 여러 개 추가합니다.",
          "verdict": "avoid",
          "outcome": "프롬프트가 오래된 경계를 계속 학습시킵니다.",
          "explain": "예시의 수가 범주 불일치를 해결하지는 않습니다."
        }
      ]
    }
  }
}
```

:::warning 흔한 실수
- **긴 문맥 단락 위에 지시를 배치하는 것.** 빽빽한 텍스트가 뒤따르면 모델은 앞부분의 지시에 집중하지 못합니다. 질문, 지시, 분류 선택지는 끝에 두십시오.
- **퓨샷 예시 안에 `Human:`과 `Assistant:`를 사용하는 것.** 시연 예시 안에서 주 대화 구분자를 반복하면 Anthropic Claude 모델이 혼란스러워합니다. 대신 `<example></example>` 태그 안에서 `H:`와 `A:`를 사용하십시오.
- **명시적인 범주 이름이나 출력 지시자를 생략하는 것.** 범주 이름, 길이 제한, XML 태그를 지정하지 않고 모델에게 "분류하라"거나 "요약하라"고만 요청하면, 일관성 없는 산문이 나옵니다.
- **전체 샘플 데이터 세트로 프롬프트를 튜닝하는 것.** 보류 테스트 세트가 없으면 프롬프트 편집은 개발 예시에 과적합되어 본 적 없는 프로덕션 입력에서 실패합니다.
- **추출 작업에 높은 기본 temperature를 그대로 두는 것.** 높은 temperature는 불필요한 무작위성을 끌어들입니다. 반복 가능하고 결정론적인 필드가 필요하면 `temperature = 0`을 사용하십시오.
:::

:::exam-lens 시험 핵심 포인트
- 네 가지 핵심 프롬프트 구성 요소(작업/지시, 문맥, 시연 예시, 입력 텍스트)와, 지시와 답변 선택지를 끝에 배치하면 정확도가 높아지는 이유를 알아야 합니다.
- Bedrock 가이드라인에 문서화된 모델별 형식 규칙을 기억해야 합니다. Claude의 경우 `\n\nHuman: ... \n\nAssistant:`와 `H:`/`A:`를 사용하는 `<example>` 태그, Titan의 경우 끝에 붙는 `\n`과 줄바꿈으로 구분된 선택지, 이전 턴은 프롬프트 안에 있어야 한다는 상태 없는 API 호출 특성이 여기에 해당합니다.
- 제로샷과 퓨샷 프롬프팅을 구별해야 합니다(단순 분류에는 예시 3~5개, 더 높은 정확도를 위해서는 의미적으로 유사한 예시). 또한 사고 연쇄 프롬프트("Think step-by-step")가 복잡한 추론을 어떻게 개선하는지 알아야 합니다.
- 개발 세트와 보류 테스트 세트로 일반화를 검증하는 방법을 알고, Temperature, Top-p, 최대 새 토큰, 종료 시퀀스, 모델별 파라미터(Claude의 `Top-k`, AI21 Jurassic의 페널티)가 무엇을 제어하는지 이해해야 합니다.
:::

## 요약

- 효과적인 프롬프트는 명확한 지시, 관련 문맥, 선택적 시연 예시, 입력 텍스트를 결합하며, 지시는 끝에 배치합니다.
- 명시적인 출력 지시자(XML 태그나 한 구절 제한 같은)와 기본 대체 답변은 형식 오류와 신뢰도 낮은 환각을 줄입니다.
- 의미적으로 유사한 예시 3~5개를 사용하는 퓨샷 프롬프팅은 모델을 미세 조정하지 않고도 분류와 추출을 보정합니다.
- 사고 연쇄 지시는 복잡한 다단계 작업에서 모델이 단계별로 추론하도록 유도합니다.
- 재사용 가능한 프롬프트 템플릿은 `{{ }}` 자리 표시자를 사용하고, 보류 테스트 세트에서 검증되며, 낮은 temperature와 토큰 상한 같은 조정된 추론 파라미터와 짝을 이룹니다.
