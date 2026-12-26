---
id: aip-l-3.4b
exam: aip-c01
exam_version: exam guide AIP-C01 (no version number or date shown on the guide pages read)
objective_ids:
- aip-3.4
lang: ko
title: '투명성과 설명 가능성: 모델 카드, 워터마킹, 인용 및 휴먼 평가'
summary: SageMaker Model Cards로 모델의 한계를 문서화하고, 생성된 텍스트와 음성에 워터마크를 삽입하며, 지식 기반 인용을 노출하고, 휴먼 평가 작업을 구성하는 방법을 설명합니다.
origin: ai-draft
sources:
- url: https://docs.aws.amazon.com/sagemaker/latest/dg/model-cards.html
  title: Amazon SageMaker Model Cards
  checked: 2026-12-06
  expect:
  - Intended uses of a model
  - Risk rating for model card
- url: https://docs.aws.amazon.com/bedrock/latest/userguide/watermarking.html
  title: Watermarking in Amazon Bedrock
  checked: 2026-12-12
  expect:
  - statistical pattern
  - add the x-openai-watermark header with the value true
- url: https://docs.aws.amazon.com/bedrock/latest/userguide/kb-how-retrieval.html
  title: Retrieving information from data sources using Amazon Bedrock Knowledge Bases
  checked: 2026-12-06
  expect:
  - The RetrieveAndGenerate operation
  - deduplicated source chunks
- url: https://docs.aws.amazon.com/bedrock/latest/userguide/evaluation-human.html
  title: Creating a model evaluation job that use human workers in Amazon Bedrock
  checked: 2026-12-06
  expect:
  - human-based model evaluation job
  - custom prompt dataset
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
엔터프라이즈 헬스케어 기술 그룹은 거버넌스 승인을 받기 위해 임상 요약 어시스턴트와 의료 정책 검색 포털을 준비하고 있습니다. 내부 감사인은 각 모델의 의도된 용도, 금지된 용도, 위험 등급, 평가 지표, 주의 사항을 담은 공식 산출물을 요구합니다. 제품 컴플라이언스 팀은 생성된 텍스트와 합성 음성에 눈에 띄지 않는 워터마크를 넣을 수 있는지, 정책 저장소의 답변이 각 주장을 어떤 문서 조각이 뒷받침했는지 어떻게 증명할 수 있는지, 출시 전에 분야 전문가를 공식 평가 작업으로 어떻게 조직할 수 있는지도 묻습니다. SageMaker Model Cards, Amazon Bedrock 워터마킹, 지식 기반 검색 인용, 휴먼 평가 작업을 결합하여 일관된 투명성 계획을 만들어야 합니다.
:::

## 알아야 할 핵심 내용

### Amazon SageMaker Model Cards로 거버넌스 문서화하기

Amazon SageMaker Model Cards는 거버넌스, 감사, 책임 있는 AI 보고를 위해 수명 주기 전반에 걸친 핵심 모델 세부 정보를 하나의 구조화된 기록으로 제공합니다. Model Cards는 SageMaker Model Registry와 직접 통합되므로, 팀은 모델 버전을 등록할 때 감사 메타데이터를 첨부할 수 있습니다. 승인 상태 업데이트 이외의 모든 모델 카드 편집은 새로운 모델 카드 버전을 생성하여 변경 불가능한 변경 이력을 유지하며, 이해관계자에게 배포하기 위해 모든 모델 카드를 PDF로 내보낼 수 있습니다.

SageMaker Python SDK나 API로 모델 카드를 만들 때 내용은 여섯 개의 최상위 섹션을 가진 Model Card JSON 스키마(`SageMakerModelCardSchema`)를 따릅니다.

- **`model_overview`.** `model_description`, `model_creator`, `model_artifact` S3 위치, `algorithm_type`, `problem_type`, `model_owner`를 담습니다.
- **`intended_uses`.** `purpose_of_model`, `intended_uses`(적절한 사용 사례와 부적절한 사용 사례, 개발 가정), `factors_affecting_model_efficiency`, `risk_rating`(`High`, `Medium`, `Low`, `Unknown` 중 하나), `explanations_for_risk_rating`을 문서화합니다.
- **`business_details`.** `business_problem`, `business_stakeholders`, `line_of_business`를 기록합니다.
- **`training_details`.** `objective_function`(`Maximize` 또는 `Minimize`), `training_observations`, `training_job_details`(ARN, 데이터 세트 S3 경로, 컨테이너 이미지 URI, 지표, 하이퍼파라미터)를 저장합니다.
- **`evaluation_details`.** 평가 관찰 내용, `evaluation_job_arn`, 데이터 세트 URI, `metric_groups`(`number`/`string`/`boolean` 단순 지표, `linear_graph`, `bar_chart`, `matrix` 지표)를 보관합니다. SageMaker Clarify 또는 SageMaker AI Model Monitor가 생성한 JSON 평가 보고서를 S3에 업로드하고 S3 URI를 제공하면 지표를 자동으로 파싱할 수 있습니다.
- **`additional_information`.** `ethical_considerations`, `caveats_and_recommendations`, 임의의 `custom_details`를 포함합니다.

### Amazon Bedrock 워터마킹을 통한 출처 확보

Amazon Bedrock의 워터마크는 AI가 생성한 콘텐츠에 삽입된, 눈에 띄지 않고 기계가 읽을 수 있는 신호입니다. 텍스트 모델에서는 토큰 선택에 나타나는 통계적 패턴이고, 음성 모델에서는 오디오에 삽입된 신호입니다. 모델 제공자가 제공하거나 지원하는 감지 도구로 콘텐츠에서 이 신호를 검사할 수 있지만, 동작은 제공자마다 크게 다릅니다.

- **Amazon Nova Sonic 음성 모델.** Amazon Nova 2 Sonic과 Amazon Nova 2.5 Sonic은 기본적으로 생성되는 모든 음성에 들리지 않는 워터마크를 삽입하며, 이를 끌 수 없습니다. 응답에 반환되는 텍스트 전사본에는 워터마크가 없습니다. 오디오 파일에 워터마크가 있는지 확인하려면 AWS 계정 팀에 문의하세요.
- **Anthropic Claude 텍스트 모델.** 지원되는 Claude 모델(Fable 5부터 5.2까지, Mythos 5부터 5.2까지, Haiku 4.5와 5.5, Opus 4.5부터 5.5까지, Sonnet 4.5부터 5.5까지 포함)은 기본적으로 텍스트 워터마크를 삽입하며 이를 끌 수 없고, 요청을 바꿀 필요가 없으며, API 응답 형식도 바뀌지 않습니다. 다만 Claude 4.5 및 4.6 모델에서 `temperature`, `top_p`, `top_k`를 기본값이 아닌 값으로 설정하면 출력에 워터마크가 안정적으로 실리지 않습니다. 자격이 있는 조직은 Anthropic에 감지 접근 권한을 요청할 수 있습니다.
- **OpenAI GPT 텍스트 모델.** 지원되는 GPT-5.6 및 GPT-6 모델은 기본적으로 워터마킹이 꺼져 있습니다. 활성화하려면 `bedrock-runtime` 또는 `bedrock-mantle` 엔드포인트의 Responses API 요청에 HTTP 헤더 `x-openai-watermark: true`를 포함하세요. `bedrock-runtime`의 Converse 및 InvokeModel도 이 헤더를 지원합니다. OpenAI 워터마킹은 AWS GovCloud(US) 리전에서는 사용할 수 없습니다. 지원되지 않는 모델(예: GPT-6 Astra 및 GPT-6.1 Sol)에 Ultrafast `service_tier`를 사용하면 HTTP 400으로 거부됩니다. `false` 또는 헤더 생략은 워터마킹을 끈 상태로 둡니다. `True`, `1` 같은 값이나 중복 헤더는 생성 전에 HTTP 400 오류를 반환합니다.

아키텍트는 워터마킹의 엄격한 한계를 컴플라이언스 팀에 분명히 전달해야 합니다. 워터마킹은 눈에 보이는 표시나 사용자 고지가 아닙니다. 감지는 확률적이며(특히 짧은 텍스트에서는 신뢰도가 낮아, 감지 누락과 오탐이 모두 발생할 수 있음), 편집, 바꿔 쓰기, 번역, 압축, 자르기는 신호를 약하게 하거나 제거할 수 있습니다. 워터마크가 없다고 사람이 콘텐츠를 작성했다는 뜻은 아니며, 워터마크가 감지되었다고 누가 생성했는지, 누군가 편집했는지, 사실이 정확한지를 증명하지도 않습니다.

### Amazon Bedrock 지식 기반의 출처 표시와 인용

검색 증강 생성(RAG) 워크로드에서 설명 가능성은 각 답변 뒤에 있는 정확한 근거를 사용자에게 보여 주는 데 달려 있습니다. Amazon Bedrock 지식 기반은 서로 다른 투명성 및 오케스트레이션 요구에 맞춘 네 가지 검색 API 작업을 제공합니다.

- **`Retrieve`.** 지식 기반을 조회하고 가장 관련성이 높은 원본 조각이나 이미지를 배열로 반환합니다. 검색과 생성을 분리하므로, 애플리케이션은 기반 모델을 호출하기 전에 원본 구절을 검사, 필터링, 렌더링할 수 있습니다.
- **`RetrieveAndGenerate`.** `GenerateQuery`(구조화된 데이터 저장소에 연결된 경우), `Retrieve`, `InvokeModel`을 하나의 관리형 RAG 호출로 결합하여, 특정 원본 조각을 가리키는 인용이 포함된 자연어 답변을 생성합니다. 데이터 소스에 시각적 요소가 있으면 모델은 그 이미지의 통찰을 반영하고 이미지에 대한 출처도 함께 표시합니다.
- **`GenerateQuery`.** 자연어 사용자 질문을 연결된 구조화된 데이터 저장소와 호환되는 구조화된 쿼리로 변환합니다.
- **`AgenticRetrieveStream`.** 기반 모델을 사용하여 복잡한 질의를 하위 질의로 나누고, 지식 기반에서 관련 구절을 반복적으로 검색하고, 충분성을 평가하며, 관찰 가능성을 위한 트레이스 이벤트와 함께 중복 제거된 원본 조각을 반환합니다.

`Retrieve`와 `RetrieveAndGenerate` 모두 인용이나 생성 전에 반환된 근거의 관련성 순위를 개선하기 위해 재순위 지정 모델을 거치도록 결과를 전달할 수도 있습니다.

### Amazon Bedrock의 휴먼 평가 작업

자동화된 지표와 LLM 심사자는 의료나 법률 분류처럼 민감한 분야에서 분야 전문가의 검토를 대신할 수 없습니다. Amazon Bedrock은 지정된 휴먼 작업 팀이 여러분이 관리하는 프롬프트를 기준으로 모델 출력을 채점하도록 조율하는 휴먼 기반 모델 평가 작업을 지원합니다. 이 워크플로를 설정하려면 휴먼 평가에 맞춘 사용자 지정 프롬프트 데이터 세트를 준비하고, 휴먼 평가자를 위한 작업 팀을 만들고 관리하며, 평가 작업의 수명 주기(생성, 목록 조회, 중지, 삭제 작업)를 관리해야 합니다. 휴먼 평가 결과를 SageMaker Model Cards와 결합하면, 운영 환경으로 승격하기 전에 테스트 프롬프트, 검토자의 발견 사항, 문서화된 주의 사항을 연결하는 엔드 투 엔드 기록이 만들어집니다.

## 실무 작동 방식

`bedrock-runtime` 또는 `bedrock-mantle`에서 선택적 OpenAI 텍스트 워터마킹과 함께 검증 가능한 거버넌스 산출물이 필요한 애플리케이션을 만들 때는, 버전 관리되는 Model Card JSON 페이로드(SageMaker Model Registry용)를 유지하고 정확한 `x-openai-watermark` 헤더로 OpenAI 클라이언트를 구성합니다. 다음 Python 스크립트는 `SageMakerModelCardSchema`와 일치하는 유효한 모델 카드 딕셔너리를 만들고, 두 엔드포인트에 대해 문서화된 Responses API 클라이언트 설정을 보여 줍니다.

```python
import json
from openai import OpenAI

# For bedrock-mantle, use /openai/v1 and model ID openai.gpt-5.6-sol.
MODEL_ID = "us.openai.gpt-5.6-sol"  # bedrock-runtime

model_card_content = {
    "model_overview": {
        "model_description": "Clinical policy assistant for internal care teams.",
        "model_creator": "Healthcare Platform AI",
        "algorithm_type": "Retrieval Augmented Foundation Model",
        "model_owner": "Clinical Risk Governance",
    },
    "intended_uses": {
        "purpose_of_model": "Summarize internal clinical policy documents with citations.",
        "intended_uses": "Internal policy lookup by credentialed clinicians.",
        "factors_affecting_model_efficiency": "Performance drops on unindexed local protocols.",
        "risk_rating": "Medium",
        "explanations_for_risk_rating": "Human clinician verifies all citations before care decisions.",
    },
    "additional_information": {
        "ethical_considerations": "Do not use for autonomous diagnosis or billing appeals.",
        "caveats_and_recommendations": "Display Knowledge Base citations alongside every answer.",
    },
}

print("Serialized Model Card JSON:")
print(json.dumps(model_card_content, indent=2))

# Requires OPENAI_BASE_URL (bedrock-runtime or bedrock-mantle endpoint) and OPENAI_API_KEY in environment
client = OpenAI(default_headers={"x-openai-watermark": "true"})
response = client.responses.create(
    model=MODEL_ID,
    input="Write a brief patient handout explaining appointment check-in steps.",
)
print(response.output_text)
```

검색 포털 자체에서는, 생성된 모든 문단이 특정 S3 문서 조각이나 이미지로 다시 연결되도록 `RetrieveAndGenerate`를 호출하세요. 여러 단계로 이루어진 질의에서 각 하위 질의와 검색된 조각을 보여 주는 트레이스 이벤트가 필요하다면 `AgenticRetrieveStream`을 사용하세요.

### AWS에서 투명성과 출처 메커니즘 비교

| 메커니즘 | 생성되는 산출물 또는 신호 | 범위와 엔드포인트 | 주요 한계 |
|---|---|---|---|
| SageMaker Model Cards | 버전 관리되는 JSON 기록과 PDF 내보내기 | SageMaker AI 및 Model Registry | 승인 업데이트 이외의 편집은 새 버전을 생성함 |
| Bedrock 텍스트 및 음성 워터마킹 | 눈에 띄지 않는 토큰 패턴 또는 오디오 신호 | OpenAI Responses API는 `bedrock-runtime` 및 `bedrock-mantle`(제공자에 따라 다름) | 확률적임. 편집이나 짧은 텍스트에서는 약해짐 |
| 지식 기반 `RetrieveAndGenerate` | 조각과 이미지 인용이 포함된 근거 있는 응답 | Amazon Bedrock 지식 기반 | 조각 품질과 검색 관련성에 따라 달라짐 |
| 지식 기반 `AgenticRetrieveStream` | 중복 제거된 조각과 하위 질의 트레이스 이벤트 | Amazon Bedrock 지식 기반 | 최종 답변이 아니라 검색된 근거와 트레이스를 반환함 |
| Bedrock 휴먼 평가 작업 | 분야 전문가의 평가 결과 | Amazon Bedrock 모델 평가 | 사용자 지정 프롬프트 데이터 세트와 관리되는 작업 팀이 필요함 |

:::predict 검토 기록에는 생성된 샘플 하나에서 워터마크 신호가 감지되었지만, 편집된 샘플에서는 신호가 감지되지 않았고 두 샘플은 서로 다른 변환 과정을 거쳤습니다. 신호가 없다는 사실로 편집된 샘플이 사람이 작성했다고 판단할 수 있습니까?
아니요. 워터마크 감지는 확률적이며 변환 과정에서 신호가 사라질 수 있습니다. 결과를 제한적인 증거로 기록하고 샘플 이력을 보존하십시오. 신호가 없다는 사실을 작성자 증명으로 취급하지 말고 승인된 출처 확인 및 검토 절차를 따르십시오.
:::

:::warning 흔한 실수
- **워터마크를 눈에 보이는 공개 표시나 작성자 증명으로 취급하는 것.** 워터마크는 눈에 보이는 고지가 아니라 눈에 띄지 않는 확률적 신호입니다. 편집, 바꿔 쓰기, 짧은 응답은 이를 지울 수 있으며, 워터마크가 없다고 사람이 만들었다고 증명되지는 않습니다.
- **잘못된 헤더 값 사용.** `x-openai-watermark` 헤더는 한 번만 보냅니다. 활성화하려면 `true`를, 비활성화하려면 `false`를 사용합니다. 두 Responses API 엔드포인트 모두 중복 헤더나 `True`, `1`에 HTTP 400을 반환합니다.
- **워터마킹이 중요할 때 Claude 4.5 또는 4.6 모델의 기본 샘플링 매개변수를 바꾸는 것.** 기본값이 아닌 `temperature`, `top_p`, `top_k` 값은 해당 모델에서 워터마크를 안정적으로 삽입하지 못하게 합니다.
- **내장 인용이 자동으로 붙는다고 예상하면서 `Retrieve`를 선택하는 것.** `Retrieve`는 사용자 지정 파이프라인을 위해 원본 조각을 반환하는 반면, `RetrieveAndGenerate`는 인용과 이미지 출처가 붙은 답변을 생성합니다.
- **버전 관리되는 Model Cards 대신 비공식 위키 문서를 쓰는 것.** 위키는 배포된 산출물과 어긋나게 됩니다. SageMaker Model Cards는 `intended_uses`, `risk_rating`, Clarify 또는 Model Monitor JSON 보고서, 주의 사항을 Model Registry의 변경 불가능한 버전에 직접 연결합니다.
:::

:::exam-lens 시험 핵심 포인트
- SageMaker Model Card JSON 스키마의 여섯 개 섹션, 네 가지 `risk_rating` 열거형 값(`High`, `Medium`, `Low`, `Unknown`), PDF 내보내기, S3의 Clarify 또는 Model Monitor JSON 보고서 자동 파싱을 알아야 합니다.
- 제공자별 워터마킹 동작을 대비해서 알아야 합니다. Nova Sonic 음성(기본으로 켜짐, 오디오만 해당하며 전사본은 제외), Anthropic Claude 텍스트(기본으로 켜짐, 4.5/4.6에서 기본값이 아닌 샘플링의 영향을 받음), OpenAI GPT 텍스트(기본으로 꺼짐, 두 엔드포인트의 Responses API에서 `x-openai-watermark: true`로 선택 활성화)가 그 차이입니다.
- 지식 기반 검색 작업을 구분해야 합니다. `Retrieve`(원본 조각), `RetrieveAndGenerate`(조각과 이미지 인용이 포함된 전체 RAG), `GenerateQuery`(구조화된 저장소 쿼리 생성), `AgenticRetrieveStream`(트레이스 이벤트와 함께 반복적인 하위 질의 분해)입니다.
- Bedrock의 휴먼 기반 모델 평가 작업을, 관리되는 작업 팀과 사용자 지정 프롬프트 데이터 세트를 모델 품질 평가에 도입하는 메커니즘으로 알아볼 수 있어야 합니다.
:::

## 요약

- SageMaker Model Cards는 버전 불변성과 Model Registry 통합을 통해 거버넌스 문서(`intended_uses`, `risk_rating`, 학습 및 평가 세부 정보, 주의 사항)를 표준화합니다.
- Amazon Bedrock의 워터마킹은 Nova Sonic 음성과 Claude 또는 선택 가입한 OpenAI 텍스트에 눈에 띄지 않는 신호를 삽입하며, 이는 확률적 감지와 편집 한계의 적용을 받습니다.
- 지식 기반 `RetrieveAndGenerate`는 답변에 조각과 이미지 인용을 붙이고, `AgenticRetrieveStream`은 분해된 다단계 검색에 대한 트레이스 이벤트를 내보냅니다.
- Amazon Bedrock의 휴먼 기반 모델 평가 작업은 분야 전문가가 모델 동작을 판단해야 할 때 사용자 지정 프롬프트 데이터 세트와 관리되는 작업 팀을 결합합니다.
