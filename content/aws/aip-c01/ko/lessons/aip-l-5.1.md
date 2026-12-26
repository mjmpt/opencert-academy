---
id: aip-l-5.1
exam: aip-c01
exam_version: exam guide AIP-C01 (no version number or date shown on the guide pages read)
objective_ids:
- aip-5.1
lang: ko
title: '모델과 RAG 평가: 자동 작업, LLM-as-a-judge, 지식 기반 평가'
summary: 프로그래밍 방식 모델 평가, LLM-as-a-judge 점수 매기기, RAG 평가, S3 평가 보고서를 사용하여 Amazon Bedrock에서 체계적인 평가 파이프라인을 설계하는 방법을 설명합니다.
origin: ai-draft
sources:
- url: https://docs.aws.amazon.com/bedrock/latest/userguide/evaluation.html
  title: Evaluate the performance of Amazon Bedrock resources
  checked: 2026-12-06
  expect:
  - semantic robustness
  - Programmatic model evaluation jobs
- url: https://docs.aws.amazon.com/bedrock/latest/userguide/evaluation-automatic.html
  title: Creating an automatic model evaluation job in Amazon Bedrock
  checked: 2026-12-06
  expect:
  - automatic model evaluation job
  - prompt datasets
- url: https://docs.aws.amazon.com/bedrock/latest/userguide/evaluation-judge.html
  title: Evaluate model performance using another LLM as a judge
  checked: 2026-12-06
  expect:
  - generator model
  - evaluator model
- url: https://docs.aws.amazon.com/bedrock/latest/userguide/evaluation-kb.html
  title: Evaluate the performance of RAG sources using Amazon Bedrock evaluations
  checked: 2026-12-06
  expect:
  - Retrieve only
  - Retrieve and generate
- url: https://docs.aws.amazon.com/bedrock/latest/userguide/model-evaluation-report.html
  title: Review model evaluation job reports and metrics in Amazon Bedrock
  checked: 2026-12-06
  expect:
  - Model evaluation home page
  - Amazon S3 bucket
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
컴플라이언스 엔지니어링 팀은 내부 정책 어시스턴트를 구동하는 기반 모델과 검색 백엔드를 모두 업그레이드할 계획입니다. 이해관계자들은 수동 데모로는 잘못된 답변이 관련 없는 검색 구절 때문인지 아니면 모델의 약한 종합 능력 때문인지 드러나지 않기 때문에, 임시 점검 방식에 불만족하고 있습니다. 게다가 팀은 Amazon Bedrock 기반 모델을 사용자 지정 모델 및 Bedrock 밖에서 실행되는 외부 모델과 비교하고, 거버넌스 검토를 위해 감사 가능한 보고서를 저장하기를 원합니다. 모델과 RAG 파이프라인을 객관적으로 벤치마크하기 위해 적절한 Amazon Bedrock 평가 워크플로를 선택해야 합니다.
:::

## 알아야 할 핵심 내용

### 프로그래밍 방식 모델 평가 작업

Amazon Bedrock 평가는 Amazon Bedrock 내부와 외부 모두에서 모델과 RAG(Retrieval Augmented Generation) 소스를 평가하기 위한 구조화된 워크플로를 제공합니다. 프로그래밍 방식(자동) 모델 평가 작업은 작업 전반에 걸쳐 빠르게 점수를 계산하므로, 사람의 레이블링 없이 후보 모델을 벤치마크할 수 있습니다. 내장 데이터 세트를 대상으로 자동 평가를 실행하거나, 도메인에 맞춘 사용자 지정 프롬프트 데이터 세트를 제공하여 의미적 견고성 같은 계산된 속성을 측정할 수 있습니다.

Amazon Bedrock의 평가 작업은 여섯 가지 모델 범주를 지원합니다.

- Amazon Bedrock에서 호스팅되는 **기반 모델**.
- **Amazon Bedrock Marketplace 모델**.
- **사용자 지정 기반 모델**(예: 미세 조정된 모델).
- **가져온 기반 모델**.
- 지능형 라우팅 구성을 위한 **프롬프트 라우터**.
- **Provisioned Throughput을 사용하는 모델**.

자동 작업은 고정된 프롬프트 데이터 세트에 대해 반복 가능한 점수를 계산하므로, 초기 후보 선별, 프롬프트나 모델 업데이트 후의 회귀 검사, 비용 대비 품질에 대한 여러 모델의 나란히 비교에 적합합니다.

### LLM-as-a-judge 평가

고정된 문자열 지표로는 개방형 답변의 품질을 판단할 수 없을 때, 심사 모델을 사용하는 모델 평가 작업은 **생성기 모델**과 **평가기 모델**(두 번째 LLM)을 짝지웁니다. 데이터 세트에 프롬프트를 제공하면 생성기 모델이 응답을 만들고, 평가기 모델은 각 프롬프트-응답 쌍에 점수를 매기고 점수에 대한 자연어 설명을 작성합니다.

LLM-as-a-judge를 하이브리드 환경에서 유연하게 만드는 두 가지 아키텍처 옵션이 있습니다.

- **추론을 다시 실행하지 않고 외부 모델 평가.** Amazon Bedrock 생성기 모델을 선택하는 대신, Amazon Bedrock이 아닌 모델의 추론 응답 데이터를 프롬프트 데이터 세트 안에 직접 가져올 수 있습니다. 응답 데이터가 제공되면 Amazon Bedrock은 모델 호출 단계를 건너뛰고 여러분의 응답을 평가기 모델에 바로 보냅니다.
- **CLI와 API를 통한 OpenAI Responses API 지원.** `bedrock-mantle` 엔드포인트에서 OpenAI Responses API로 호출되는 생성기 모델은 AWS CLI와 Amazon Bedrock API를 통해 평가 작업에서 지원되지만, Amazon Bedrock 콘솔에서는 선택할 수 없습니다.

Amazon Bedrock의 내장 지표(각각 전용 평가기 프롬프트로 뒷받침됨)를 선택하거나, 비즈니스 규칙에 맞춘 사용자 지정 지표를 정의할 수 있습니다. 지원되는 평가기 모델은 Amazon Nova(예: `amazon.nova-pro-v1:0`, `amazon.nova-micro-v1:0`, `amazon.nova-premier-v1:0`, `amazon.nova-2-lite-v1:0`), Anthropic Claude(Claude 3.5, 3.7, Haiku, Sonnet 4/4.5/4.6, Opus 4.5/4.6/4.7/4.8 포함), Meta Llama(`meta.llama3-1-70b-instruct-v1:0`, `meta.llama3-3-70b-instruct-v1:0`), Mistral Large(`mistral.mistral-large-2402-v1:0`, `mistral.mistral-large-2407-v1:0`), OpenAI GPT(`openai.gpt-5.4`, `openai.gpt-5.5`)에 걸쳐 있으며, 교차 리전 추론 프로필도 지원됩니다. 내장 평가기 목록과 사용자 지정 평가기 목록은 약간 다르다는 점에 유의하세요(예를 들어 `mistral.mistral-large-2407-v1:0`과 `meta.llama3-3-70b-instruct-v1:0`은 사용자 지정 지표 평가기 목록에 나타남). 콘솔에서 지표 요약 카드는 점수 히스토그램과 데이터 세트의 처음 다섯 프롬프트에 대한 설명을 보여 주며, 전체 보고서는 S3에 저장됩니다.

### RAG 평가: 검색만 평가 대 검색과 생성 평가

최종 답변 단계에서만 전체 RAG 어시스턴트를 평가하면, 실패가 벡터 검색 중에 일어났는지 텍스트 생성 중에 일어났는지 드러나지 않습니다. Amazon Bedrock RAG 평가는 LLM을 사용하여 Amazon Bedrock Knowledge Bases와 외부 RAG 소스 모두에 대한 지표를 계산합니다(다시 말하지만, 자신의 추론 응답 데이터를 제공하는 방식으로). 평가 데이터 세트는 사용자 질의를 기준 정답(ground truth, 즉 기대되는 검색 텍스트와 기대되는 응답)과 짝지어 제공하므로, 평가기는 알려진 답변과의 일치도를 측정할 수 있습니다.

Amazon Bedrock은 두 가지 뚜렷한 RAG 평가 모드를 지원합니다.

- **검색만(Retrieve only).** Amazon Bedrock Knowledge Base 또는 외부 RAG 소스가 반환한 구절만 기대되는 검색 텍스트와 비교하여 평가합니다. 생성기 FM 동작에 비용을 쓰거나 그 효과를 섞지 않고, 청킹, 임베딩, k-NN 매개변수, 재순위 지정을 조정할 때 이 모드를 사용하세요.
- **검색과 생성(Retrieve and generate).** 검색된 구절과 응답 생성기 모델이 만든 요약(또는 외부 RAG 응답 데이터) 모두를 평가합니다. 출시 전에 종단 간 근거성, 유용성, 모델과 검색의 시너지를 검증하는 데 이 모드를 사용하세요.

### 평가 보고서와 지표 검토하기

평가 작업이 끝나 모델 평가 홈 페이지의 Model evaluations 표에서 상태가 `Ready`로 바뀌면, Amazon Bedrock 콘솔에서 점수와 설명을 직접 검사하거나, 작업 생성 시 지정한 Amazon S3 버킷에서 전체 출력 산출물을 내려받을 수 있습니다. 전체 평가 보고서를 S3에 보관하면 자동 품질 게이트, 모델 릴리스 간의 과거 비교, 품질과 지연 시간, 토큰 효율에 대한 이해관계자 보고가 가능해집니다.

| 평가 모드 | 평가 대상 | 필요한 주요 입력 | 가장 적합한 경우 |
|---|---|---|---|
| 프로그래밍 방식 자동 평가 | 내장 또는 사용자 지정 데이터 세트에 대한 단일 모델 | 내장 또는 사용자 지정 프롬프트 데이터 세트 | 빠른 기준선 선별과 의미적 견고성 점검 |
| LLM-as-a-judge(내장 지표) | 심사 LLM이 점수를 매긴 생성기 응답 | 프롬프트 데이터 세트(선택적으로 외부 응답 포함) | 표준 기준으로 개방형 응답 채점 |
| LLM-as-a-judge(사용자 지정 지표) | 도메인 루브릭에 따른 생성기 응답 | 프롬프트 데이터 세트와 사용자 지정 지표 정의 | 전문적인 비즈니스 또는 컴플라이언스 루브릭 강제 |
| RAG 평가(검색만) | Knowledge Base 또는 외부 검색기 조각 | 질의와 기준 정답인 기대 검색 텍스트 | FM 생성과 분리하여 검색 품질 격리 |
| RAG 평가(검색과 생성) | 검색된 조각과 생성된 요약 | 질의, 기준 정답 텍스트, 기대 응답 | 종단 간 RAG 정확도 전체 검증 |

## 실무 작동 방식

Bedrock RAG 및 LLM-as-a-judge 평가 스위트를 실행하기 전에, 컴플라이언스 팀은 기준 정답 데이터 세트를 검증하고 지원되는 모델 식별자로 후보 생성기-평가기 쌍을 준비하는 Python 스크립트를 작성한 뒤, 데이터 세트를 Amazon S3에 업로드합니다.

```python
import json

SUPPORTED_BUILT_IN_JUDGES = {
    "amazon.nova-pro-v1:0",
    "anthropic.claude-sonnet-4-20250514-v1:0",
    "meta.llama3-1-70b-instruct-v1:0",
}

def build_rag_eval_record(query, expected_contexts, expected_answer, external_response=None):
    if not query or not expected_contexts or not expected_answer:
        raise ValueError("RAG evaluation requires query, expected contexts, and expected answer.")
    record = {
        "query": query,
        "groundTruthContexts": expected_contexts,
        "groundTruthAnswer": expected_answer,
    }
    if external_response is not None:
        record["externalModelResponse"] = external_response
    return record

def validate_judge_selection(generator_id, evaluator_id):
    if generator_id == evaluator_id:
        raise ValueError("Select two different models for generator and evaluator.")
    if evaluator_id not in SUPPORTED_BUILT_IN_JUDGES:
        raise ValueError(f"Unsupported judge model: {evaluator_id}")
    return {"generator": generator_id, "evaluator": evaluator_id}

sample = build_rag_eval_record(
    query="What is the retention window for audit logs?",
    expected_contexts=["Audit logs must be retained for seven years in immutable storage."],
    expected_answer="Audit logs are retained for seven years in immutable storage.",
)
pair = validate_judge_selection(
    generator_id="amazon.nova-2-lite-v1:0",
    evaluator_id="anthropic.claude-sonnet-4-20250514-v1:0",
)
print(json.dumps({"pair": pair, "sample": sample}, indent=2))
```

팀은 먼저 **검색만** 평가를 실행하여 두 Knowledge Base 구성을 비교하고, `groundTruthContexts`에 대해 검색 일치도를 확인합니다. 점수가 더 높은 검색기를 확정한 뒤, Bedrock 생성기 후보들에 대해 **검색과 생성** 평가를 실행하고, 외부 모델에서 미리 수집한 응답을 사용하는 LLM-as-a-judge 작업도 실행합니다. 콘솔에서는 지표 요약 카드의 히스토그램과 처음 다섯 프롬프트의 설명을 검사하고, 작업 상태가 `Ready`가 되면 전체 S3 보고서를 내려받아 점수 대 비용 균형이 가장 좋은 모델을 선택합니다.

:::predict RAG 평가에서 retrieve-only 관련성 점수는 높지만 retrieve-and-generate 실행의 groundedness는 낮습니다. 검토자는 어느 단계를 먼저 살펴봐야 합니까?
생성된 답변을 검색된 구절과 대조하고 generation 구성을 살펴보십시오. 검색 관련성은 유용한 맥락이 도착했음을 나타내며, 낮은 groundedness는 응답이 그 맥락을 사용한 방식에 문제가 있음을 시사합니다. 회귀 원인을 찾을 때 두 평가 단계를 분리해서 검토하십시오.
:::

:::warning 흔한 실수
- **잘못된 답변을 디버깅할 때 종단 간 RAG 평가만 실행하는 것.** 검색만 평가하는 작업을 건너뛰면, 오류가 누락된 검색 조각에서 왔는지 생성기의 환각에서 왔는지 구별할 수 없습니다.
- **RAG 평가 데이터 세트에서 기준 정답을 빠뜨리는 것.** RAG 평가에는 평가기가 일치도를 검증할 수 있도록 기대되는 검색 텍스트와 기대 응답이 필요합니다.
- **콘솔이 모든 프롬프트에 대한 설명을 보여 줄 것이라고 기대하는 것.** 지표 요약 카드는 데이터 세트의 처음 다섯 프롬프트에 대해서만 설명을 보여 줍니다. 전체 결과는 Amazon S3에서 가져오세요.
- **Bedrock 콘솔에서 OpenAI Responses API 생성기를 선택하려고 하는 것.** `bedrock-mantle`에서 OpenAI Responses API로 호출되는 모델은 AWS CLI와 Bedrock API를 통해서만 평가 작업에서 지원됩니다.
- **외부 모델을 불필요하게 다시 호출하는 것.** Bedrock이 아닌 모델을 평가할 때는, Bedrock이 모델 호출을 건너뛰고 바로 평가하도록 해당 모델의 추론 응답 데이터를 프롬프트 데이터 세트에 포함하세요.
:::

:::exam-lens 시험 핵심 포인트
- 자동 모델 평가(내장 또는 사용자 지정 프롬프트 데이터 세트, 의미적 견고성 같은 지표)와 LLM-as-a-judge(생성기와 평가기 두 모델, 내장 대 사용자 지정 지표, 콘솔 히스토그램과 처음 5개 설명 대 전체 S3 보고서)를 구별하세요.
- 호출을 건너뛰도록 자신의 추론 응답 데이터를 가져와서, Bedrock이 아닌 모델과 외부 RAG 소스를 평가하는 방법을 알아야 합니다.
- 검색만 RAG 평가와 검색과 생성 RAG 평가 중 언제 무엇을 선택할지, 그리고 기준 정답 요건을 알아야 합니다.
- 생성기 모델로 지원되는 여섯 가지 Bedrock 모델 유형과, 작업 상태가 `Ready`가 되면 전체 평가 출력이 어디에 있는지 기억하세요.
:::

## 요약

- Amazon Bedrock 평가는 Bedrock 모델, 사용자 지정 또는 가져온 모델, 프롬프트 라우터, Provisioned Throughput 모델, Knowledge Bases, 외부 모델 또는 RAG 소스를 벤치마크합니다.
- 프로그래밍 방식 평가 작업은 내장 또는 사용자 지정 프롬프트 데이터 세트를 사용하여 의미적 견고성 같은 지표를 계산합니다.
- LLM-as-a-judge는 생성기 모델(또는 제공된 외부 응답 데이터)과 지원되는 평가기 모델을 짝지어, 내장 또는 사용자 지정 지표에 따라 점수와 설명을 반환합니다.
- RAG 평가는 **검색만**(기대 텍스트에 대해 조각 검색을 격리)과 **검색과 생성**(종단 간 응답 전체 평가)으로 나뉩니다.
- 작업이 `Ready`에 도달하면 요약 히스토그램과 처음 다섯 설명은 콘솔에 나타나고, 전체 보고서는 Amazon S3 버킷에 저장됩니다.
