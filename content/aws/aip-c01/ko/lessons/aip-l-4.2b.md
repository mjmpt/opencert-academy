---
id: aip-l-4.2b
exam: aip-c01
exam_version: exam guide AIP-C01 (no version number or date shown on the guide pages read)
objective_ids:
- aip-4.2
lang: ko
title: '검색과 벡터 검색 성능: OpenSearch 규모 산정, k-NN 튜닝, 재순위 지정'
summary: Amazon Bedrock Knowledge Bases 검색과 재순위 지정과 함께 Amazon OpenSearch Service의 k-NN 메모리와 쿼리를 튜닝하여 관련성, 지연 시간, 비용의 균형을 맞추는 방법을 설명합니다.
origin: ai-draft
sources:
- url: https://docs.aws.amazon.com/opensearch-service/latest/developerguide/sizing-domains.html
  title: Sizing Amazon OpenSearch Service domains
  checked: 2026-12-06
  expect:
  - Calculating storage requirements
  - Choosing instance types and testing
- url: https://docs.aws.amazon.com/opensearch-service/latest/developerguide/knn.html
  title: k-Nearest Neighbor (k-NN) search in Amazon OpenSearch Service
  checked: 2026-12-06
  expect:
  - knn.memory.circuit_breaker.limit statistic
  - KNNGraphMemoryUsage metric on each data node
- url: https://docs.aws.amazon.com/bedrock/latest/userguide/kb-how-retrieval.html
  title: Retrieving information from data sources using Amazon Bedrock Knowledge Bases
  checked: 2026-12-06
  expect:
  - RetrieveAndGenerate operation
  - deduplicated source chunks
- url: https://docs.aws.amazon.com/bedrock/latest/userguide/rerank.html
  title: Improve the relevance of query responses with a reranker model in Amazon Bedrock
  checked: 2026-12-06
  expect:
  - reranker model
  - decrease cost and latency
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
플랫폼 팀은 Amazon OpenSearch Service 벡터 저장소를 사용하는 Amazon Bedrock Knowledge Bases 위에 내부 엔지니어링 어시스턴트를 운영합니다. 문서 말뭉치가 커지면서 서로 상반된 두 가지 장애가 보고되었습니다. 첫째, 검색 쿼리가 관련 섹션을 놓치는 일이 있어서 팀은 벡터 쿼리의 `k`를 높여 더 많은 후보를 프롬프트에 넣었습니다. 그 결과 입력 토큰 수가 늘고 기반 모델(FM) 지연 시간이 길어졌으며, 컨텍스트 창 상단 근처에는 여전히 주제에서 벗어난 구절이 남았습니다. 둘째, 오전 피크 트래픽 동안 OpenSearch 데이터 노드에서 급격한 지연 시간 급등이 발생했습니다. 검색 경로를 진단하고, OpenSearch 도메인 규모와 k-NN 쿼리 동작을 조정하고, 재순위 지정 모델을 추가하는 것이 답변 품질과 종단 간 효율을 모두 개선하는지 결정해야 합니다.
:::

## 알아야 할 핵심 내용

### 벡터 워크로드를 위한 OpenSearch 도메인 규모 산정

Amazon OpenSearch Service 도메인의 규모를 정하는 단일 공식은 없습니다. AWS의 규모 산정 지침은 저장 요구 사항, OpenSearch의 작동 방식, 서비스 동작을 바탕으로 한 합리적인 초기 추정치에서 출발하며, 그 추정치를 가장 중요한 단계인 대표적인 워크로드로 도메인을 테스트하고 성능을 모니터링하는 작업의 출발점으로 취급합니다. 도메인 용량을 계획할 때는 저장 요구 사항을 평가하고, 샤드 수를 정하고, 인스턴스 유형을 고르고, 부하 테스트를 실행하기 전에 권장 CloudWatch 경보를 구성합니다.

벡터 검색 워크로드에서는 k-NN 그래프 구조가 쿼리 중 메모리에 상주하므로, 각 데이터 노드의 RAM이 디스크 용량만큼 중요합니다. OpenSearch Service는 인스턴스 RAM의 절반을 Java 힙에 할당하며, 최대 힙 크기는 32 GiB로 제한됩니다. 기본적으로 k-NN 플러그인은 나머지 RAM 절반의 최대 50%를 벡터 그래프에 사용할 수 있습니다. 예를 들어 RAM이 32 GiB인 인스턴스 유형은 16 GiB를 Java 힙에 쓰고 힙 밖에 16 GiB를 남기며, 이 중 8 GiB가 k-NN 그래프에 쓰입니다(`32 * 0.5 * 0.5`). 그래프 메모리 사용량이 이 예산을 넘으면 검색 성능이 떨어집니다.

이 경계를 모니터링하려면, 각 데이터 노드의 `KNNGraphMemoryUsage` CloudWatch 지표를 `knn.memory.circuit_breaker.limit` 통계 및 사용 가능한 인스턴스 RAM과 함께 보세요. OpenSearch는 `_cluster/settings` API를 통해 k-NN 튜닝 설정을 노출하지만, 관리형 OpenSearch Service에서는 `knn.memory.circuit_breaker.enabled`나 `knn.circuit_breaker.triggered`를 수정할 수 없습니다. 또한 OpenSearch 2.x 이상에서 만든 k-NN 인덱스는 버전 2.17 이상의 도메인에서 UltraWarm이나 콜드 스토리지로 옮겨, 덜 활성적인 벡터의 핫 스토리지 비용을 줄일 수 있습니다. 웜 k-NN 인덱스는 clear cache 및 warmup API를 차단합니다. 첫 쿼리에서 OpenSearch는 Amazon S3에서 그래프 파일을 메모리로 내려받고, TTL이 만료되면 자동으로 제거합니다.

### k-NN 인덱스와 쿼리 동작 구성하기

Amazon OpenSearch Service에서 k-NN(k-Nearest Neighbor) 검색은 유클리드 거리 또는 코사인 유사도를 사용하여 벡터 공간에서 가장 가까운 벡터를 찾습니다. 인덱스에서 벡터 검색을 활성화하려면 인덱스 설정에서 `index.knn`을 `true`로 설정하고, 필수 `dimension` 매개변수와 함께 `knn_vector` 데이터 유형의 필드를 하나 이상 정의하세요. 각 `knn_vector` 필드는 구성된 차원과 일치하는 최대 10,000개의 부동 소수점 목록을 지원하며, 벡터는 `_bulk` API로 적재합니다.

쿼리 구조는 결과 개수와 클러스터 작업량 모두에 직접 영향을 줍니다. `_search` 요청에서 `knn` 쿼리 절은 대상 `vector`와 `k`를 지정하며, `k`는 찾을 최근접 이웃 수를 정하고 최대 10,000까지 설정할 수 있습니다. 하지만 검색 요청에 최상위 `size` 옵션도 함께 설정해야 합니다. `size`를 생략하면 OpenSearch는 전체 쿼리에 대해 `k`개의 결과를 반환하지 않고, 샤드와 세그먼트마다 `k`개의 결과를 반환하여 페이로드 크기와 후속 처리량을 부풀립니다.

필터링과 일괄 처리도 부하 상황에서 쿼리 동작을 바꿉니다.

- **사후 필터링은 결과를 줄일 수 있습니다.** `knn` 쿼리를 `post_filter` 절과 결합하면, OpenSearch는 먼저 `k`개의 최근접 이웃을 가져온 뒤 필터를 적용하므로 응답이 `k`개보다 적은 문서를 반환할 수 있습니다.
- **대량 검색은 요청 오버헤드를 줄입니다.** 높은 쿼리 양을 처리할 때 `_msearch` API는 하나의 HTTP 호출에 여러 JSON 검색 요청을 담을 수 있으며, 성능을 유지하면서 하위 요청마다 `search_type`(예: `dfs_query_then_fetch`) 같은 옵션을 지정할 수 있습니다.

### Knowledge Bases 검색 작업 선택하기

Amazon Bedrock Knowledge Bases는 기업 데이터를 조회하기 위한 네 가지 API 작업을 제공하며, 각각 제어 수준과 지연 시간 예산이 다릅니다.

- **`Retrieve`**는 데이터에서 가장 관련성 높은 원본 조각이나 이미지를 배열로 반환합니다. 검색을 `InvokeModel`에서 분리하므로, 최종 FM 프롬프트를 만들기 전에 애플리케이션에서 조각을 검사, 필터링, 변환, 재순위 지정할 수 있습니다.
- **`RetrieveAndGenerate`**는 `Retrieve`와 `InvokeModel`을 하나의 관리형 호출로 결합하여, 특정 원본 조각에 대한 인용이 포함된 자연어 응답을 반환합니다. 데이터 소스에 시각적 요소가 있으면, 모델은 그 이미지의 통찰을 반영하고 출처 표시를 포함할 수 있습니다.
- **`GenerateQuery`**는 자연어 사용자 질문을 구조화된 데이터 저장소에 맞는 쿼리로 변환합니다.
- **`AgenticRetrieveStream`**은 FM을 사용하여 복잡한 질의를 하위 질의로 나누고, 지식 기반에서 정보를 반복적으로 검색하고, 근거가 충분한지 평가하며, 관찰 가능성을 위한 트레이스 이벤트와 함께 중복 제거된 원본 조각을 스트리밍합니다.

단순한 단일 턴 조회에는 `RetrieveAndGenerate`가 애플리케이션 접착 코드를 최소화합니다. 맞춤형 프롬프트 조립, 엄격한 토큰 예산, 외부 도구 통합이 필요하면 `Retrieve`를 직접 호출하여 생성 모델에 도달하는 조각 수를 직접 제어하세요. 단일 벡터 검색으로 답의 절반을 놓치는 다중 홉 질문에서는, `AgenticRetrieveStream`이 추가 오케스트레이션 지연 시간과 모델 호출을 대가로 더 높은 검색 완전성과 내장된 트레이스 가시성을 제공합니다.

### 검색 개수, 컨텍스트 크기, 재순위 지정의 균형

FM 프롬프트에 검색된 조각을 더 많이 넣으면 입력 토큰 소비와 생성 지연 시간이 늘어나지만, `k`를 너무 공격적으로 줄이면 질문에 답하는 한 구절을 빠뜨릴 위험이 있습니다. 텍스트 데이터에서는 재순위 지정이 이 긴장을 해소합니다. Amazon Bedrock의 재순위 지정 모델은 사용자 질의와 후보 문서 목록 사이의 관련성 점수를 계산한 뒤, 그 계산된 신호에 따라 목록을 다시 정렬합니다.

생성 전에 후보를 걸러 내고 재정렬하면, 재순위 지정기를 통해 더 적지만 더 관련성 높은 결과를 생성 모델의 FM 프롬프트에 넣을 수 있습니다. 더 작고 깨끗한 구절 묶음을 생성 모델에 주면 생성 비용과 생성 지연 시간이 줄고, 응답의 적합성과 정확도가 올라갑니다. 재순위 지정기를 평가할 때는 세 가지 운영 제약을 염두에 두세요.

- **텍스트 데이터만 지원.** Amazon Bedrock 재순위 지정은 텍스트 데이터만 지원하므로, 이미지 조각은 별도로 처리해야 합니다.
- **직접 API 대 Knowledge Bases 통합.** 재순위 지정 모델, 사용자 질의, 문서 목록을 가지고 `Rerank` 작업을 직접 호출하거나, `Retrieve` 또는 `RetrieveAndGenerate`(또는 콘솔 테스트) 안에 재순위 지정 모델을 연결하여 기본 Knowledge Bases 순위를 재정의할 수 있습니다.
- **재순위 지정 비용과 단계 추가.** 재순위 지정 모델은 Amazon Bedrock 요금에 따라 자체 호출 비용이 발생하며, 검색 파이프라인에 점수 계산 단계를 추가합니다. 따라서 생성기 토큰과 잘못된 답변이 줄어드는 효과가 재순위 지정기 요금보다 클 때 재순위 지정이 이득이 됩니다.

| 접근 방식 | 주된 장점 | 지연 시간과 비용의 절충 | 가장 잘 맞는 경우 |
|---|---|---|---|
| 명시적 `size`를 쓴 OpenSearch `knn` | 샤드 전체에서 반환되는 총 히트 수를 제한함 | 샤드별 및 세그먼트별 부풀림을 피함 | 직접적인 OpenSearch 벡터 쿼리 |
| OpenSearch `_msearch` | 하나의 호출에 여러 k-NN 쿼리를 묶음 | 요청당 네트워크 오버헤드를 줄임 | 대량 동시 검색 |
| 재순위 지정기 없는 Knowledge Bases `Retrieve` | 오케스트레이션 오버헤드가 가장 낮음 | `k`가 크면 생성기 토큰이 많아짐 | 지연 시간에 민감한 단순 조회 |
| 재순위 지정기를 쓴 `Retrieve` 또는 `RetrieveAndGenerate` | 질의 관련성에 따라 텍스트 조각 순서를 바꿈 | 재순위 지정 비용이 추가되지만 생성기 토큰을 줄임 | 간결한 컨텍스트가 필요한 모호한 질의 |
| `AgenticRetrieveStream` | 복잡한 질의를 반복적으로 분해함 | 여러 FM 및 검색 단계가 필요함 | 트레이스 이벤트가 필요한 다부분 질문 |

## 실무 작동 방식

엔지니어링 팀은 먼저 각 OpenSearch 데이터 노드에서 `KNNGraphMemoryUsage`를 확인하여, 그래프 메모리가 힙 외 50% 예산(`32 GiB` 노드에서는 `8 GiB`) 안에 머무는지 검증합니다. 다음으로 사용자 정의 검색 계층이 사용하는 OpenSearch 검색 요청을 점검합니다. 이전에는 개발자가 `size`를 생략하고 `post_filter`를 전달해서, 다중 샤드 인덱스에서 결과 개수가 일관되지 않았습니다. 수정된 OpenSearch k-NN 검색 페이로드는 다음과 같습니다.

```json
{
  "size": 5,
  "query": {
    "knn": {
      "embedding_vector": {
        "vector": [0.12, -0.04, 0.31, 0.08],
        "k": 20
      }
    }
  },
  "post_filter": {
    "range": {
      "doc_year": {
        "gte": 2024,
        "lte": 2026
      }
    }
  }
}
```

이 구성에서 `k`는 `20`으로 설정되어, `post_filter`가 2024년에서 2026년 사이에 발행된 문서로 결과를 좁히기 전에 쿼리가 충분한 후보 이웃을 확보하게 합니다. 한편 `"size": 5`는 클러스터가 샤드와 세그먼트 전체에서 샤드당 `20`개가 아니라 최대 5개의 총 히트만 반환하도록 보장합니다.

Knowledge Bases 파이프라인에서 팀은 생성기 FM에 원본 조각 15개를 바로 보내던 방식에서, `Retrieve`(표준 Q&A 경로에서는 `RetrieveAndGenerate`에도)에 재순위 지정 모델을 연결하는 방식으로 바꿨습니다. 재순위 지정기가 텍스트 조각을 사용자 질의와 비교해 점수를 매기고 기본 순위를 재정의하므로, 애플리케이션은 상위 고득점 구절 몇 개만 생성기 프롬프트에 넣습니다. 여러 문서에 걸친 복잡한 분석 질의에서는 팀이 요청을 `AgenticRetrieveStream`으로 보내, FM이 질문을 하위 질의로 나누고 트레이스 이벤트와 함께 중복 제거된 조각을 반환하도록 했습니다. 마지막으로 팀은 대표적인 부하 테스트를 OpenSearch 도메인에 다시 실행하여, `KNNGraphMemoryUsage`가 안정적이고 종단 간 응답 지연 시간이 낮아졌는지 확인합니다.

:::predict OpenSearch 벡터 검색 요청에 `k`는 설정되어 있지만 최상위 `size`가 빠져 있어 예상보다 훨씬 많은 구절이 반환됩니다. 그 결과 generator 프롬프트가 길어지고 지연 시간이 증가합니다. 팀은 무엇을 먼저 바꿔야 합니까?
최상위 `size`를 명시하여 반환되는 전체 hit 수를 제한한 다음 대표 쿼리를 사용해 `k`를 조정하고 `post_filter`가 최종 결과 수를 줄이는지 확인하십시오. 이렇게 하면 후보 검색과 downstream으로 전달할 구절 수를 구분할 수 있습니다.
:::

:::warning 흔한 실수
- **OpenSearch `knn` 쿼리에서 `size`를 생략하는 것.** `size`가 없으면 OpenSearch는 전체 결과 `k`개 대신 샤드와 세그먼트마다 `k`개의 결과를 반환하여, 후속 프롬프트를 넘치게 하고 네트워크 대역폭을 낭비합니다.
- **k-NN 그래프 메모리 예산을 초과하는 것.** `KNNGraphMemoryUsage`가 힙 외 RAM의 50%를 넘도록 두면 메모리 압박이 생기고 검색 지연 시간이 나빠집니다. `knn.memory.circuit_breaker.limit`과 비교하여 모니터링하세요.
- **`post_filter`가 있을 때 `k`개의 결과를 기대하는 것.** `post_filter`는 최근접 이웃을 선택한 뒤에 실행되므로, 엄격한 메타데이터 조건은 반환 목록을 `k`개보다 줄일 수 있습니다.
- **텍스트가 아닌 조각을 재순위 지정기에 보내는 것.** Amazon Bedrock 재순위 지정 모델은 텍스트 데이터에서만 작동하므로, 이미지 조각이 있는 멀티모달 지식 기반은 이미지에 대해 재순위 지정에 의존할 수 없습니다.
- **초기 OpenSearch 규모 산정 후 부하 테스트를 건너뛰는 것.** 저장 추정치는 기준선일 뿐입니다. 대표적인 쿼리 동시성으로 테스트하지 않으면, 샤드와 메모리 병목은 운영 환경에 도달할 때까지 숨겨집니다.
:::

:::exam-lens 시험 핵심 포인트
- OpenSearch Service k-NN 메모리 분할을 알아야 합니다. 인스턴스 RAM의 절반은 Java 힙(최대 32 GiB)에 쓰고, k-NN은 기본적으로 나머지 절반의 최대 50%를 사용합니다.
- OpenSearch `knn` 쿼리에 `k`와 `size`가 함께 나타나는 이유, `post_filter`가 히트 수를 줄이는 방식, 대량 쿼리에 `_msearch`를 쓰는 때를 기억하세요.
- Amazon Bedrock Knowledge Bases의 `Retrieve`, `RetrieveAndGenerate`, `GenerateQuery`, `AgenticRetrieveStream`을 구별하세요.
- Bedrock 재순위 지정 모델을 추가하면 재순위 지정 호출이 늘어도 전체 FM 비용과 지연 시간이 줄어드는 시점을 이해하고, 텍스트 전용이라는 제약을 알아 두세요.
:::

## 요약

- 초기 OpenSearch 도메인 규모 산정은 저장, 샤드, 인스턴스 유형을 추정한 뒤, 대표적인 워크로드 테스트와 CloudWatch 모니터링으로 검증합니다.
- OpenSearch의 k-NN 검색은 `index.knn` 활성화, `dimension`을 가진 `knn_vector` 필드, `k`와 함께 명시적인 `size`, 그리고 `knn.memory.circuit_breaker.limit`에 대한 `KNNGraphMemoryUsage` 추적을 요구합니다.
- Amazon Bedrock Knowledge Bases는 맞춤형 파이프라인을 위한 `Retrieve`, 인용이 포함된 관리형 RAG를 위한 `RetrieveAndGenerate`, 구조화된 저장소를 위한 `GenerateQuery`, 반복적 분해를 위한 `AgenticRetrieveStream`을 제공합니다.
- Amazon Bedrock의 재순위 지정 모델은 `Rerank`, `Retrieve`, `RetrieveAndGenerate`를 통해 질의 관련성에 따라 텍스트 조각 순서를 바꾸므로, FM에 더 적은 조각을 전달해 생성 비용과 지연 시간을 낮출 수 있습니다.
