---
id: aip-l-1.5b
exam: aip-c01
exam_version: exam guide AIP-C01 (no version number or date shown on the guide pages read)
objective_ids:
- aip-1.5
lang: ko
title: Amazon Bedrock Knowledge Bases, 리랭커, 도구를 활용한 검색 품질
summary: Retrieve, RetrieveAndGenerate, GenerateQuery, AgenticRetrieveStream 중에서 선택하고, 리랭킹과 메타데이터 필터로 결과를 조정하며, 검색을 모델 도구로 노출하는 방법을 설명합니다.
origin: ai-draft
sources:
- url: https://docs.aws.amazon.com/bedrock/latest/userguide/kb-how-retrieval.html
  title: Retrieving information from data sources using Amazon Bedrock Knowledge Bases
  checked: 2026-12-06
  expect:
  - RetrieveAndGenerate operation
  - deduplicated source chunks
- url: https://docs.aws.amazon.com/bedrock/latest/userguide/knowledge-base-test.html
  title: Test your knowledge base with queries and responses
  checked: 2026-12-06
  expect:
  - optional metadata filters
  - customer-managed knowledge bases
- url: https://docs.aws.amazon.com/bedrock/latest/userguide/rerank.html
  title: Improve the relevance of query responses with a reranker model in Amazon Bedrock
  checked: 2026-12-06
  expect:
  - reranker model
  - override the default ranking
- url: https://docs.aws.amazon.com/bedrock/latest/userguide/rerank-use.html
  title: Use a reranker model in Amazon Bedrock
  checked: 2026-12-06
  expect:
  - list of RerankResult objects
  - inlineDocumentSource field
- url: https://docs.aws.amazon.com/bedrock/latest/userguide/tool-use.html
  title: Use a tool to complete an Amazon Bedrock model response
  checked: 2026-12-06
  expect:
  - Client-side tool use
  - Server-side tool use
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
한 엔터프라이즈 엔지니어링 팀은 제품 매뉴얼, 릴리스 노트, 내부 구조화된 분석 스토어를 기반으로 하는 Amazon Bedrock Knowledge Bases 지원 어시스턴트를 운영합니다. 지원 엔지니어들은 파일럿 테스트 중에 세 가지 실패 양상을 보고했습니다. 첫째, 여러 부분으로 된 문제 해결 질문은 시스템이 질문을 더 작은 조회로 나누지 않으면 관련 단락을 놓칩니다. 둘째, Knowledge Base가 많은 후보 청크를 반환하면 관련 없는 구절이 프롬프트를 채워 토큰 비용과 지연 시간을 늘리면서도, 정작 답에 필요한 정확한 섹션은 빠뜨립니다. 셋째, 사용자가 특정 제품 릴리스를 물을 때 이전 릴리스의 청크가 생성된 답변에 섞여 들어갑니다. 팀은 각 워크로드에 어떤 Knowledge Base 검색 API가 맞는지, 리랭커 모델과 메타데이터 필터를 적용할지, 그리고 단일 고정 호출 대신 모델 도구 인터페이스 뒤에 검색을 노출할지 결정해야 합니다.
:::

## 알아야 할 핵심 내용

### Knowledge Base 검색 작업 선택하기

Amazon Bedrock Knowledge Bases는 네 가지 주요 쿼리 작업을 제공하며, 어떤 것을 고를지는 애플리케이션이 오케스트레이션, 형식 지정, 구조화된 데이터 변환을 얼마나 제어해야 하는지에 따라 달라집니다.

- **`Retrieve`**는 쿼리와 가장 관련성이 높은 데이터 소스의 소스 청크나 이미지를 배열로 반환합니다. 생성 전에 멈추므로, 점수를 검사하거나, 사용자 지정 필터링이나 프롬프트 형식 지정을 적용하거나, 여러 소스의 청크를 결합하거나, 결과를 자체 추론 파이프라인에 전달할 수 있습니다.
- **`RetrieveAndGenerate`**는 `Retrieve`와 `InvokeModel` 작업을 결합하여 검색 증강 생성 워크플로 전체를 한 번의 호출로 실행합니다. 특정 소스 청크에 대한 인용이 포함된 자연어 응답을 반환합니다. 데이터 소스에 시각 요소가 있으면 모델은 그 이미지에서 얻은 통찰을 반영하고 이에 대한 출처 귀속을 제공할 수 있습니다. Knowledge Base가 구조화된 데이터 스토어에 연결되어 있으면, `RetrieveAndGenerate`는 내부적으로 `GenerateQuery`도 호출합니다.
- **`GenerateQuery`**는 자연어 사용자 쿼리를 구조화된 데이터 스토어용 쿼리로 변환합니다. 생성된 쿼리를 실행하기 전에 검사하고, 검증하고, 기록하고 싶거나, 애플리케이션이 기반 스토어에 대해 사용자 지정 권한 부여를 적용해야 할 때 직접 사용합니다.
- **`AgenticRetrieveStream`**은 Amazon Bedrock 관리형 Knowledge Base에서 복잡하고 여러 부분으로 된 질문을 대상으로 합니다. 파운데이션 모델을 사용하여 복잡한 쿼리를 하위 쿼리로 분해하고, Knowledge Base에서 관련 정보를 반복적으로 검색하며, 검색된 집합이 충분한지 평가합니다. 중복 제거된 소스 청크와 관측성을 위한 추적 이벤트를 함께 반환합니다.

AWS는 최적화된 검색 정확도와 관리형 경험을 위해 Amazon Bedrock 관리형 Knowledge Base를 권장합니다. 테스트 동작은 고객 관리형 Knowledge Base와 관리형 Knowledge Base에서 다르다는 점에 유의하십시오. 예를 들어 `AgenticRetrieveStream`은 관리형 Knowledge Base에서 사용할 수 있습니다.

| 작업 | 입력 처리 | 반환 출력 | 가장 적합한 경우 |
|---|---|---|---|
| `Retrieve` | Knowledge Base에 대한 단일 쿼리 | 관련 청크나 이미지 배열 | 사용자 지정 프롬프트, 외부 모델, 또는 검색 후 처리 |
| `RetrieveAndGenerate` | 단일 쿼리. 구조화된 경우 `GenerateQuery` 호출 | 청크와 이미지 인용이 포함된 생성 텍스트 | 최소한의 애플리케이션 코드로 구현하는 표준 엔드투엔드 RAG |
| `GenerateQuery` | 자연어 사용자 질문 | 구조화된 스토어 쿼리 | 구조화된 데이터에 대한 직접 검사 또는 사용자 지정 실행 |
| `AgenticRetrieveStream` | 하위 쿼리로 분해된 복잡한 쿼리 | 중복 제거된 소스 청크와 추적 이벤트 | 관리형 Knowledge Base에서의 다중 홉 조회 |

### 리랭커 모델로 관련성 높이기

기본 벡터 검색은 뒷받침 스토어의 유사도 점수로 후보 청크의 순위를 매기는데, 이 방식은 주제는 가깝지만 도움이 되지 않는 구절을 정답보다 위에 둘 수 있습니다. Amazon Bedrock의 **리랭커 모델**은 사용자 쿼리와 후보 텍스트 문서 사이의 관련성 신호를 식별하도록 학습되었으며, 계산된 관련성 점수에 따라 그 문서들의 순서를 다시 매깁니다.

리랭킹은 프로덕션 시스템에서 품질과 경제성을 모두 해결합니다.

- **더 높은 관련성과 정확도.** `Retrieve`나 `RetrieveAndGenerate` 동안, 또는 AWS Management Console에서 테스트할 때 리랭커 모델을 적용하면 Amazon Bedrock Knowledge Bases가 정한 기본 순위를 대체합니다.
- **더 낮은 생성 비용과 지연 시간.** 리랭킹된 상위 결과가 더 정확하므로, 최종 답변을 생성하는 파운데이션 모델에 더 적은 청크를 전달할 수 있어 입력 토큰 양과 응답 지연 시간이 줄어듭니다.
- **텍스트 데이터 제약.** Amazon Bedrock의 리랭커 모델은 텍스트 데이터에서만 작동합니다. 검색 파이프라인이 시각적 근거 확보를 위해 원시 이미지에 크게 의존한다면, 리랭킹은 텍스트 문서에만 적용됩니다.

리랭커는 두 가지 방식으로 사용할 수 있습니다. `Retrieve`나 `RetrieveAndGenerate` 내부에 리랭커 구성을 직접 붙이거나(콘솔의 Configurations 창에서 Reranking 아래), Agents for Amazon Bedrock 런타임 엔드포인트를 통해 **`Rerank`** API를 직접 호출합니다. `Retrieve`의 구절을 외부 데이터베이스나 검색 엔진의 결과와 병합하고, 생성 전에 통합된 관련성 순위를 원할 때는 `Rerank`를 직접 호출하는 것이 유용합니다.

### 메타데이터로 필터링하고 테스트에서 검색 검증하기

검색 품질은 임베딩 모델이 질문을 잘못 이해해서가 아니라, 인덱스에 잘못된 테넌트, 제품 버전, 문서 상태의 청크가 포함되어 있어서 실패하는 경우가 많습니다. Amazon Bedrock에서 Knowledge Base를 테스트할 때, 데이터 소스의 어떤 문서가 검색 대상이 될지 제한하기 위해 **선택적 메타데이터 필터**를 제공할 수 있습니다. 메타데이터 필터를 적용하거나 적용하지 않고 테스트하면, 답변이 나쁜 이유가 약한 쿼리 표현 때문인지, 아니면 오래되었거나 도메인이 섞인 문서 때문인지를 분리할 수 있습니다.

Knowledge Base를 애플리케이션에 배포하거나 에이전트에 연결하기 전에 테스트할 때는 검색과 생성을 따로 평가하십시오. 먼저 `Retrieve`를 실행하여 기대한 청크가 반환된 배열의 상단에 나타나는지 확인하고, 리랭커 모델을 켜고 재정렬된 청크를 비교한 뒤, 마지막으로 `RetrieveAndGenerate`(또는 관리형 Knowledge Base의 `AgenticRetrieveStream`)를 테스트하여 인용과 추적 이벤트가 기대한 출처와 일치하는지 확인하십시오. Amazon Bedrock Knowledge Bases 서비스 역할에 선택한 리랭커 모델을 호출할 권한이 있는지 확인하십시오. 콘솔에서는 권한이 없을 때 서비스 역할을 직접 업데이트할 수 있습니다.

### 모델 도구 사용을 통해 검색 노출하기

모든 사용자 턴에 단일 `RetrieveAndGenerate` 호출을 하드코딩하면, 인사말이나 후속 확인 질문에도 Knowledge Base 조회가 강제되고, 모델이 목표 지향적인 쿼리를 만들지 못하게 됩니다. 검색을 **도구**로 노출하면, 조회가 필요한 시점을 모델이 결정하고 검색 쿼리 파라미터를 구성합니다. Amazon Bedrock에서 모델이 도구를 직접 실행하지는 않습니다. 메시지와 함께 도구 정의를 제공하면, 애플리케이션이나 Amazon Bedrock이 도구를 실행하고 그 결과를 다시 모델에 전달하여 최종 답변을 얻습니다.

Amazon Bedrock은 API와 모델 계열에 따라 세 가지 도구 사용 모드를 지원합니다.

- **클라이언트 측 도구 사용.** 애플리케이션 코드가 모델로부터 도구 호출 요청을 받아 검색 호출(예: `Retrieve` 또는 `Rerank`)을 실행하고, 결과를 다시 보냅니다. 이 방식은 Responses, Chat Completions, Converse, `InvokeModel` API 전반에서 작동하며, 대부분의 사용자 지정 RAG 워크플로에 맞습니다.
- **서버 측 도구 사용.** 현재 Responses API에서 사용할 수 있으며, Amazon Bedrock이 모델을 대신하여 등록된 AWS Lambda 함수나 AgentCore Gateway를 호출합니다. 클라이언트 애플리케이션 코드에서 도구 호출을 조율하지 않고, 중앙에서 안전하게 도구를 실행하려면 이 방식을 선택하십시오.
- **Anthropic Claude 도구 사용.** Anthropic이 정의한 도구 타입(`computer_*`, `bash_*`, `text_editor_*`, `memory_*`)과 `bedrock-runtime` 또는 `bedrock-mantle`의 Anthropic Messages API 형식을 사용하여, 특수한 컴퓨터 사용, 코드 실행, 파일 편집, 영구 메모리, 세밀한 도구 스트리밍을 지원합니다.

도구 사용은 도구 실행과 함께 또는 그 이후에 검증된 JSON을 모델이 반환해야 할 때 구조화된 출력과도 함께 쓸 수 있습니다.

## 실무 작동 방식

후보 검색과 최종 문맥 구성을 분리하기 위해, 지원 팀은 `Retrieve`를 호출하거나(또는 여러 소스에서 문서를 가져와서) 후보 텍스트 청크를 `bedrock-agent-runtime`의 `Rerank` 작업에 전달합니다. `Rerank` 요청에는 세 가지 필드가 필요합니다. `queries`(`type`이 `TEXT`로 설정되고 쿼리가 `textQuery`에 있는 `RerankQuery` 객체 하나를 담은 배열), `sources`(`type`이 `INLINE`으로 설정되고 각 문서가 `inlineDocumentSource` 안에 있는 `RerankSource` 객체의 배열), `rerankingConfiguration`(모델 ARN과 `numberOfResults`를 포함)입니다. 각 `RerankDocument`는 `textDocument`의 `TEXT` 문자열 또는 `jsonDocument`의 `JSON` 객체를 지원합니다.

```python
import boto3

client = boto3.client("bedrock-agent-runtime", region_name="us-east-1")

response = client.rerank(
    queries=[
        {
            "type": "TEXT",
            "textQuery": {"text": "How do I reset gateway timeout settings?"}
        }
    ],
    sources=[
        {
            "type": "INLINE",
            "inlineDocumentSource": {
                "type": "TEXT",
                "textDocument": {
                    "text": "Release 4.2 notes: gateway timeout defaults to 30 seconds and can be updated in settings."
                }
            }
        },
        {
            "type": "INLINE",
            "inlineDocumentSource": {
                "type": "TEXT",
                "textDocument": {
                    "text": "Release 4.2 overview: added regional failover support for edge nodes."
                }
            }
        },
        {
            "type": "INLINE",
            "inlineDocumentSource": {
                "type": "TEXT",
                "textDocument": {
                    "text": "Appendix: resetting device network interfaces removes cached routes."
                }
            }
        }
    ],
    rerankingConfiguration={
        "type": "BEDROCK_RERANKING_MODEL",
        "bedrockRerankingConfiguration": {
            "modelConfiguration": {
                "modelArn": "arn:aws:bedrock:us-east-1::foundation-model/cohere.rerank-v3-5:0"
            },
            "numberOfResults": 2
        }
    }
)

for result in response["results"]:
    print(f"Index: {result['index']}, Score: {result['relevanceScore']}")
```

응답은 `results`에 `RerankResult` 객체의 목록을 반환합니다. 각 객체에는 `document`, `relevanceScore`, 입력 `sources` 배열과 일치하는 0부터 시작하는 `index`가 들어 있습니다. 결과가 여러 페이지에 걸치면 반환된 `nextToken`을 후속 호출에 전달합니다. `numberOfResults`를 `2`로 설정하여, 팀은 생성 프롬프트를 만들기 전에 세 번째 구절을 버립니다.

:::predict 지원 문의에서 릴리스 4.2의 timeout 설정을 요청하지만, 첫 검색 결과에는 일반 네트워크 부록과 이전 릴리스의 참고 사항이 포함되어 있습니다. generation 전에 팀은 무엇을 변경해야 합니까?
릴리스 4.2 메타데이터 필터를 사용해 `Retrieve`를 실행하고, 후보 청크를 확인한 다음 텍스트 검색 결과의 순위를 다시 매겨 가장 관련성 높은 구절만 남깁니다. 근거상 검색 문제는 두 가지입니다. 관련 없는 부록의 순위가 높고, 다른 릴리스의 문서도 검색 대상이 됩니다. 필터는 검색 가능 여부를 제한하고, reranking은 검색 가능한 텍스트의 순서를 바꿉니다. 답변 생성 전에 반환된 청크를 비교해야 다듬어진 답변이 검색 결함을 가리지 않습니다. 질문에 서로 의존하는 부분이 여러 개라면 관리형 지식 기반에서 `AgenticRetrieveStream`을 시험하고 하위 query 추적 기록을 확인합니다. reranker는 릴리스 메타데이터를 검증하거나 검색 테스트를 대신할 수 없습니다.
:::

:::warning 흔한 실수
- **검색을 먼저 확인하지 않고 생성을 평가하는 것.** `Retrieve`가 올바른 청크를 한 번도 반환하지 않으면, 생성 프롬프트를 조정해도 환각은 고쳐지지 않습니다. `RetrieveAndGenerate`를 테스트하기 전에, 대표 쿼리와 선택적 메타데이터 필터로 `Retrieve`를 먼저 테스트하십시오.
- **텍스트가 아닌 청크를 리랭커 모델에 보내는 것.** 리랭킹은 텍스트 데이터만 지원합니다. 지원되지 않는 바이너리나 이미지 페이로드를 전달하면 실패하거나, 시각적 관련성 신호를 건너뛰게 됩니다.
- **리랭커 모델에 대한 서비스 역할 권한을 빠뜨리는 것.** Knowledge Base 쿼리에 리랭커를 추가하려면, Knowledge Base 서비스 역할에 해당 리랭커 모델 ARN에 대한 호출 권한이 있어야 합니다.
- **사용자 지정 오케스트레이션이 필요한데 `RetrieveAndGenerate`를 사용하는 것.** `RetrieveAndGenerate`는 검색과 `InvokeModel`을 결합하므로, 사용자 지정 점수 매기기, 다중 스토어 병합, 조건부 조회가 필요하면 `Retrieve`와 클라이언트 측 또는 서버 측 도구 사용으로 바꾸십시오.
- **`AgenticRetrieveStream`이 고객 관리형 Knowledge Base에서도 작동한다고 가정하는 것.** `AgenticRetrieveStream`의 하위 쿼리 분해와 반복적 충분성 검사는 관리형 Knowledge Base에 적용되며, 모든 고객 관리형 구성에 적용되는 것은 아닙니다.
:::

:::exam-lens 시험 핵심 포인트
- `Retrieve`(사용자 지정 파이프라인을 위해 청크나 이미지를 반환), `RetrieveAndGenerate`(인용과 이미지 출처 귀속이 포함된 전체 RAG), `GenerateQuery`(자연어를 구조화된 스토어 쿼리로 변환), `AgenticRetrieveStream`(관리형 Knowledge Base의 쿼리 분해와 반복 검색) 사이의 정확한 경계를 알아야 합니다.
- 리랭커 모델이 하위 FM 비용과 지연 시간을 줄이는 이유를 이해해야 합니다. 상위 k 정밀도가 높으면 프롬프트에 더 적은 청크를 넣을 수 있습니다.
- 세 가지 필수 `Rerank` 요청 필드(`queries`, `sources`, `rerankingConfiguration`), `TEXT`와 `JSON` `RerankDocument` 타입, 반환되는 `RerankResult` 필드(`document`, `relevanceScore`, `index`, 페이지네이션용 `nextToken`)를 알아야 합니다.
- 클라이언트 측 도구 사용(Responses, Chat Completions, Converse, `InvokeModel`에서 애플리케이션이 도구를 실행)과 서버 측 도구 사용(Responses API에서 Bedrock이 Lambda 함수나 AgentCore Gateway를 호출)을 구별해야 합니다.
:::

## 요약

- `Retrieve`는 검색을 생성과 분리하며, `RetrieveAndGenerate`는 `Retrieve`, 구조화된 스토어용 `GenerateQuery`, `InvokeModel`을 인용과 함께 결합합니다.
- `AgenticRetrieveStream`은 관리형 Knowledge Base에서 복잡한 쿼리를 하위 쿼리로 분해하고, 중복 제거된 소스 청크와 추적 이벤트를 스트리밍합니다.
- 리랭커 모델은 텍스트 후보를 관련성 점수로 재정렬하여 기본 Knowledge Base 순위를 대체하고 프롬프트 크기를 줄입니다.
- 선택적 메타데이터 필터는 Knowledge Base 테스트와 실행 시점 쿼리에서 검색 대상 소스 문서의 범위를 좁힙니다.
- 모델 도구 사용은 클라이언트 측 실행 또는 서버 측 Lambda 및 AgentCore Gateway 실행을 통해 FM이 필요할 때 검색을 호출하도록 합니다.
