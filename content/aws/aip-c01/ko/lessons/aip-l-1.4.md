---
id: aip-l-1.4
exam: aip-c01
exam_version: exam guide AIP-C01 (no version number or date shown on the guide pages read)
objective_ids:
- aip-1.4
lang: ko
title: Amazon Bedrock Knowledge Bases 검색을 위한 벡터 스토어
summary: Amazon Bedrock Knowledge Bases용 벡터, 관계형, 엔터프라이즈 검색, 그래프 백엔드를 선택하고 구성하는 방법을 설명합니다.
origin: ai-draft
sources:
- url: https://docs.aws.amazon.com/bedrock/latest/userguide/knowledge-base.html
  title: Retrieve data and generate AI responses with Amazon Bedrock Knowledge Bases
  checked: 2026-12-06
  expect:
  - Managed Knowledge Base
  - Agentic Retrieval
- url: https://docs.aws.amazon.com/bedrock/latest/userguide/kb-how-it-works.html
  title: How Amazon Bedrock knowledge bases work
  checked: 2026-12-06
  expect:
  - Vector embeddings
  - floating-point vectors
- url: https://docs.aws.amazon.com/opensearch-service/latest/developerguide/knn.html
  title: k-Nearest Neighbor (k-NN) search in Amazon OpenSearch Service
  checked: 2026-12-06
  expect:
  - knn_vector
  - KNNGraphMemoryUsage
- url: https://docs.aws.amazon.com/AmazonRDS/latest/AuroraUserGuide/AuroraPostgreSQL.VectorDB.html
  title: Using Aurora PostgreSQL as a Knowledge Base for Amazon Bedrock
  checked: 2026-12-06
  expect:
  - bedrock_integration
  - vector_cosine_ops
- url: https://docs.aws.amazon.com/bedrock/latest/userguide/knowledge-base-build-structured.html
  title: Build a knowledge base by connecting to a structured data store
  checked: 2026-12-06
  expect:
  - structured data stores
  - GenerateQuery
- url: https://docs.aws.amazon.com/bedrock/latest/userguide/knowledge-base-build-kendra-genai-index.html
  title: Build an Amazon Bedrock knowledge base with an Amazon Kendra GenAI index
  checked: 2026-12-06
  expect:
  - Amazon Kendra GenAI index
  - re-ingesting data
- url: https://docs.aws.amazon.com/bedrock/latest/userguide/knowledge-base-build-graphs.html
  title: Build a knowledge base with Amazon Neptune Analytics graphs
  checked: 2026-12-06
  expect:
  - GraphRAG
  - Amazon Neptune Analytics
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
전사 아키텍처 검토에서 새로운 회사 전체 질의응답 어시스턴트를 다룹니다. 엔지니어링 팀은 정책 PDF를 Amazon S3에, 고객 지표를 관계형 데이터 웨어하우스에, 기존 Amazon Aurora PostgreSQL 클러스터를, 성숙한 Amazon Kendra 검색 배포를, 그리고 상호 참조된 서비스 이름과 근본 원인으로 가득 찬 수천 건의 장애 사후 분석 문서를 보유하고 있습니다. 모든 데이터 세트를 하나의 범용 벡터 인덱스에 밀어 넣는 대신, 올바른 Amazon Bedrock Knowledge Bases 아키텍처를 선택하고 각 백엔드를 깔끔하게 구성해야 합니다.
:::

## 알아야 할 핵심 내용

### 관리형 vs 고객 관리형 Knowledge Base와 벡터 기초

Amazon Bedrock Knowledge Bases는 팀이 사용자 지정 수집 및 검색 오케스트레이션을 구축하지 않아도 RAG(검색 증강 생성)를 구현합니다. 수집 시점에 비정형 파일은 텍스트로 변환되고, 청크로 나뉘고, **벡터 임베딩**으로 변환된 뒤, 원본 매핑을 보존한 채 벡터 인덱스에 기록됩니다. 임베딩은 더 높은 정밀도를 위해 **부동 소수점 벡터**(`float32`, 차원당 32비트)를 사용하거나, 임베딩 모델과 벡터 스토어가 모두 이진 벡터를 지원하는 경우 저장 비용을 줄이기 위해 **이진 벡터**(차원당 1비트)를 사용할 수 있습니다. 실행 시점에는 사용자 쿼리가 같은 모델로 임베딩되고, 저장된 벡터와 비교된 뒤, 선택적 인용과 함께 프롬프트에 주입됩니다.

Bedrock은 두 가지 배포 모델을 제공합니다.

- **Amazon Bedrock 관리형 Knowledge Base.** AWS가 수집, 인덱싱, 스토리지 자동 확장, 검색 인프라를 관리합니다. 관리 모드에서만 제공되는 기능을 추가로 제공합니다. Amazon S3, SharePoint, Confluence, Google Drive, OneDrive, Web Crawler용 기본 제공 커넥터, 검색 시점에 적용되는 문서 수준 접근 제어 목록(Web Crawler 제외), PDF, PPTX, DOCX, 시각 자료, 오디오, 비디오를 지원하는 Smart Parsing, 다중 홉 쿼리 분해와 반복적 충분성 검사를 위한 Agentic Retrieval, AgentCore Gateway(Knowledge Base를 MCP 도구로 노출)와 AgentCore Observability와의 기본 통합이 여기에 포함됩니다.
- **고객 관리형 Knowledge Base.** 자체 벡터 스토어(OpenSearch Serverless, Amazon Aurora, Amazon Neptune 등)를 프로비저닝하고 관리하며, 파싱, 인덱싱, 스토리지 설정을 직접 제어합니다. 서드파티 SaaS 커넥터, 문서 수준 권한, 기본 AgentCore Gateway 통합은 고객 관리형 모드에서 사용할 수 없습니다.

### Amazon OpenSearch Service k-NN

Amazon OpenSearch Service에서 관리형 또는 고객 관리형 OpenSearch 벡터 검색을 실행할 때, k-최근접 이웃(`k-NN`) 플러그인은 유클리드 거리 또는 코사인 유사도를 사용하여 최근접 이웃을 찾습니다. 인덱스에서 k-NN을 활성화하려면 `"index.knn": true`를 설정하고, 타입이 `knn_vector`이고 필수 `dimension`을 가진 필드를 하나 이상 선언합니다(목록당 최대 10,000개의 float 지원).

쿼리 시점에는 `vector`와 `k`(최대 10,000)를 지정하는 `knn` 쿼리를 전달하고, 항상 최상위 `size` 파라미터를 포함하십시오. `size`를 생략하면 총 `k`개의 히트가 아니라 샤드와 세그먼트마다 `k`개의 히트가 반환됩니다. `knn`을 `post_filter`와 결합하면 `k`보다 적은 결과가 나올 수 있습니다. 처리량이 많은 워크로드에서는 `_msearch`로 여러 벡터 쿼리를 하나의 요청에 묶으십시오.

OpenSearch k-NN 성능에는 메모리 크기 산정이 매우 중요합니다. OpenSearch Service는 인스턴스 RAM의 절반을 Java 힙에 할당하고(최대 32GiB), k-NN은 기본적으로 남은 RAM의 최대 50%를 사용합니다. 따라서 32GiB 노드는 8GiB의 k-NN 그래프를 담을 수 있습니다(`32 * 0.5 * 0.5`). 각 데이터 노드에서 `KNNGraphMemoryUsage` CloudWatch 지표를 `knn.memory.circuit_breaker.limit`과 비교하여 모니터링하십시오. 사용 가능한 그래프 메모리를 초과하면 지연 시간이 악화되기 때문입니다. 버전 2.17 이상을 실행하는 OpenSearch 도메인에서는 2.x 이상에서 만든 k-NN 인덱스를 UltraWarm 또는 콜드 스토리지로 마이그레이션할 수 있습니다. 이 스토리지에서는 그래프가 첫 쿼리 시점에 S3에서 로드되고 TTL이 만료되면 축출됩니다(웜 인덱스에서는 캐시 지우기 및 워밍업 API가 차단됩니다).

### pgvector를 사용하는 Amazon Aurora PostgreSQL

관계형 데이터베이스를 이미 운영하는 팀은 트랜잭션 데이터와 함께 벡터를 저장하기 위해 Amazon Aurora PostgreSQL DB 클러스터를 선택하는 경우가 많습니다. 사전 요구 사항은 `pgvector` 0.5.0 이상을 지원하는 Aurora PostgreSQL 클러스터(모든 Aurora PostgreSQL 16 이상 버전, 15.4 이상, 14.9 이상, 13.12 이상), 클러스터에서 활성화된 **RDS Data API**, 그리고 **AWS Secrets Manager**에 저장된 데이터베이스 자격 증명입니다.

PostgreSQL 내부에서 `vector` 확장을 설치하고(`CREATE EXTENSION IF NOT EXISTS vector;`), `bedrock_integration`과 같은 전용 스키마를 만든 뒤, 전용 로그인 역할(`bedrock_user`)에 권한을 부여합니다. 필수 열 네 개와 선택적 다섯 번째 열을 포함하는 테이블을 만듭니다.

- `id` (`uuid PRIMARY KEY`)
- `embedding` (`vector(n)`, 임베딩 모델에 맞춰 크기 지정. Titan v2는 `1024`, `512`, `256`, Titan v1.2는 `1536`, Cohere Embed는 `1024` 등)
- `chunks` (`text`)
- `metadata` (출처 귀속과 수집을 위한 `json`)
- `custom_metadata` (`jsonb`, 선택 사항. 수동 변환 코드 없이 Bedrock이 메타데이터 파일로부터 자동으로 채움)

`vector_cosine_ops`를 사용하는 HNSW 인덱스를 추가합니다(병렬 인덱스 생성을 위해 `pgvector` 0.6.0 이상에서는 `ef_construction=256` 권장). 또한 `to_tsvector('simple', chunks)`에 대한 GIN 전문 검색 인덱스와 `custom_metadata`에 대한 GIN 인덱스를 추가합니다. Bedrock에는 클러스터 ARN, Secrets Manager ARN, 데이터베이스 이름, 스키마로 한정된 테이블 이름을 제공합니다.

### 구조화된 데이터 스토어, Kendra GenAI 인덱스, Neptune GraphRAG

모든 기업 지식 소스가 평평한 벡터 테이블에 맞는 것은 아닙니다.

- **구조화된 데이터 스토어.** 표 형식 데이터베이스의 경우 Bedrock은 행을 벡터 임베딩으로 변환하지 않고 직접 연결합니다. 쿼리 시점에 `Retrieve`와 `RetrieveAndGenerate`가 자연어 질문을 스키마에 대한 SQL 쿼리로 변환하며, 사용자 지정 워크플로를 위해 `GenerateQuery`를 독립적으로 호출하여 SQL을 반환받을 수도 있습니다.
- **Amazon Kendra GenAI 인덱스.** 이미 Amazon Kendra에 콘텐츠를 인덱싱하고 있는 조직은 Amazon Kendra GenAI 인덱스를 Bedrock Knowledge Base로 직접 연결할 수 있습니다. 기존 엔터프라이즈 커넥터와 높은 정확도의 검색을 여러 Bedrock 애플리케이션에서 재사용하며, 인덱스를 다시 만들거나 문서를 다시 수집할 필요가 없습니다.
- **Amazon Neptune Analytics(GraphRAG).** 답변이 여러 문서에 걸친 다중 홉 엔터티 관계에 달려 있으면 표준 벡터 검색은 어려움을 겪습니다. Bedrock GraphRAG는 벡터 검색과 Amazon Neptune Analytics 그래프를 결합합니다. 초기 벡터 검색이 관련 청크를 찾고, 그다음 그래프 순회가 연결된 엔터티와 구조 요소(예: 섹션 제목)를 여러 출처에서 가져옵니다. GraphRAG는 현재 Amazon S3 데이터 소스만 지원하며(데이터 소스당 기본 1,000개 파일, 최대 10,000개까지 조정 가능, 또는 S3 폴더로 분할), 7개의 지원 리전에서 실행되고, Neptune Analytics에서 자동 확장과 사용자 지정 그래프 빌드 구성을 비활성화하며, 그래프 구축과 문맥 보강에 선택된 파운데이션 모델을 사용합니다(Claude 3 Haiku 같은 레거시 모델은 피하십시오). GraphRAG와 계층적 청킹을 함께 사용하면, 검색은 상위 청크로 대체하지 않고 하위 청크를 직접 반환합니다. 실패나 그래프 비용이 남는 것을 막으려면 Neptune Analytics 그래프를 삭제하기 전에 항상 Knowledge Base를 먼저 삭제하거나(삭제 정책을 `RETAIN`으로 설정) 하십시오.

## 실무 작동 방식

기존 Aurora PostgreSQL 클러스터를 Amazon Bedrock Knowledge Bases용으로 준비하기 위해, 데이터베이스 관리자는 Bedrock에 클러스터 ARN과 Secrets Manager 보안 암호 ARN을 등록하기 전에 RDS 쿼리 편집기나 `psql`로 다음 SQL 설정을 실행합니다.

```sql
CREATE EXTENSION IF NOT EXISTS vector;
SELECT extversion FROM pg_extension WHERE extname = 'vector';

CREATE SCHEMA bedrock_integration;
CREATE ROLE bedrock_user WITH PASSWORD 'ReplaceWithStrongPassword' LOGIN;
GRANT ALL ON SCHEMA bedrock_integration TO bedrock_user;

CREATE TABLE bedrock_integration.bedrock_kb (
  id uuid PRIMARY KEY,
  embedding vector(1024),
  chunks text,
  metadata json,
  custom_metadata jsonb
);

CREATE INDEX ON bedrock_integration.bedrock_kb
  USING hnsw (embedding vector_cosine_ops) WITH (ef_construction = 256);

CREATE INDEX ON bedrock_integration.bedrock_kb
  USING gin (to_tsvector('simple', chunks));

CREATE INDEX ON bedrock_integration.bedrock_kb
  USING gin (custom_metadata);
```

`vector(1024)`는 Amazon Titan Text Embeddings V2의 기본 차원과 일치합니다. 세 개의 인덱스는 단일 Aurora 클러스터에서 HNSW 코사인 벡터 검색, 키워드 텍스트 매칭, JSONB 사용자 지정 메타데이터 필터링을 가속합니다.

### Knowledge Base 백엔드 옵션 비교

| 백엔드 옵션 | 가장 적합한 용도 | 핵심 메커니즘 | 주요 운영 요구 사항 |
|---|---|---|---|
| 관리형 Knowledge Base | 엔터프라이즈 커넥터와 ACL을 활용한 빠른 구축 | AWS 관리형 스토리지, Smart Parsing, Agentic Retrieval | 관리형 서비스이므로 사용자 지정 벡터 인프라 제어에 제한이 있음 |
| OpenSearch Service k-NN | 필터와 `_msearch`를 사용하는 대규모 벡터 검색 | 노드 RAM의 `knn_vector` 인덱스와 HNSW 그래프 | `KNNGraphMemoryUsage`를 힙이 아닌 RAM의 50% 미만으로 유지 |
| Aurora PostgreSQL(`pgvector`) | PostgreSQL 표준화와 ACID 메타데이터를 쓰는 팀 | `vector(n)` HNSW `vector_cosine_ops` + GIN 인덱스 | `pgvector` 0.5.0 이상, RDS Data API, Secrets Manager 필요 |
| 구조화된 데이터 스토어 | 자연어로 조회하는 표 형식 데이터베이스 | `GenerateQuery`로 자연어를 SQL로 변환 | 데이터베이스 스키마와 쿼리 엔진 권한 필요 |
| Amazon Kendra GenAI 인덱스 | 기존 Kendra 엔터프라이즈 검색 투자 재사용 | Bedrock을 기존 Kendra 인덱스에 직접 연결 | 문서 재수집 불필요 |
| Neptune Analytics(GraphRAG) | 연결된 문서 전반의 다중 홉 추론 | 벡터 검색 다음에 그래프 관계 순회 | S3만 지원, 자동 확장 없음, 그래프 삭제 전에 KB 삭제 |

:::predict 직원 검색에서 최신 정책 구절을 찾았지만, 제한된 HR 문서에 접근 권한이 없는 사용자가 일치하는 청크를 가져올 수 있습니다. 의미상 관련성이 높으면 이를 반환해도 됩니까?
아니요. 검색은 사용자 권한과 설정된 데이터 경계를 따라야 합니다. 접근 제어와 필터 설계를 바로잡고, Knowledge Base 응답에 의존하기 전에 허용된 쿼리와 제한된 쿼리를 모두 검증하십시오.
:::

접근 방식과 운영 책임부터 고려해 백엔드를 선택하십시오. 벡터 store는 임베딩을 통한 의미 검색을 지원하지만, 애플리케이션에는 적절한 문서 접근 제어와 메타데이터 필터, 업데이트 계획도 필요합니다. 명시적인 관계를 유지하는 구조화된 레코드와 쿼리에는 relational store가 적합할 수 있습니다. 기존 검색 기능과 색인된 콘텐츠로 요구 사항을 충족할 수 있다면 enterprise search가 더 나은 선택일 수 있습니다. 질문의 핵심이 연결된 entity와 관계라면 graph store로 표현할 수 있습니다. 특정 storage product 선호가 아니라 데이터와 쿼리 요구 사항에 따라 Knowledge Base 구성을 정하십시오.

대표 쿼리 집합으로 결정을 검증하십시오. 구절을 정확히 찾아야 하는 질문, 구조화된 조건이 필요한 질문, 여러 레코드의 관계가 필요한 질문을 포함하십시오. 검색된 소스의 관련성을 검토하고, 권한과 메타데이터 필터가 요청자에게 보여서는 안 되는 자료를 제외하는지 확인하십시오. ingestion 최신성과 검색 품질은 따로 추적하십시오. 정상적인 벡터 index에도 오래된 문서가 들어 있을 수 있고, 최신 문서도 유용한 구절을 찾기 어렵게 분할되거나 색인될 수 있습니다. 선택 기준과 운영 책임자를 기록하십시오.

:::warning 흔한 실수
- **OpenSearch `knn` 쿼리에서 `size`를 생략하는 것.** `size`가 없으면 OpenSearch는 총 `k`개 결과가 아니라 샤드와 세그먼트마다 `k`개의 이웃을 반환합니다.
- **OpenSearch 노드 RAM에 비해 k-NN 그래프를 과도하게 크게 만드는 것.** 힙이 아닌 메모리의 절반(32GiB 노드에서는 8GiB)을 넘으면 성능이 저하되거나 `knn.memory.circuit_breaker.limit`에 걸립니다.
- **Aurora PostgreSQL에서 RDS Data API나 `custom_metadata`를 빠뜨리는 것.** Bedrock은 RDS Data API와 Secrets Manager 자격 증명을 요구하며, `custom_metadata jsonb`를 생략하면 수집 전에 메타데이터 속성마다 개별 열을 추가해야 합니다.
- **Knowledge Base를 삭제하기 전에 Neptune Analytics 그래프를 삭제하는 것.** Knowledge Base를 삭제해도 기반 그래프는 제거되지 않으며, 데이터 소스 삭제 정책이 `RETAIN`으로 설정되어 있지 않으면 그래프를 먼저 삭제하는 것은 실패할 수 있습니다.
- **계층적 청킹을 GraphRAG와 결합할 때 상위 청크를 기대하는 것.** GraphRAG는 상위 청크로 대체하지 않고 특정 하위 청크를 반환합니다.
:::

:::exam-lens 시험 핵심 포인트
- 관리형 Knowledge Base의 기능(서드파티 커넥터, ACL 권한, Smart Parsing, Agentic Retrieval, AgentCore Gateway/Observability)과 고객 관리형 벡터 스토어를 구별할 수 있어야 합니다.
- Aurora PostgreSQL 사전 요구 사항(`pgvector` 0.5.0 이상, RDS Data API, Secrets Manager, `bedrock_integration.bedrock_kb` 스키마, HNSW `vector_cosine_ops` 및 GIN 인덱스)을 알아야 합니다.
- OpenSearch k-NN 크기 산정(`KNNGraphMemoryUsage`, 32GiB의 Java 힙 상한, 그래프용으로 남은 RAM의 50%)과 쿼리 규칙(`k`와 함께 `size` 사용, `post_filter` 동작)을 알아야 합니다.
- 특수 백엔드를 요구 사항에 맞출 수 있어야 합니다. 구조화된 SQL 테이블에는 `GenerateQuery`, 기존 Kendra 재사용에는 Kendra GenAI 인덱스, 여러 문서에 걸친 다중 홉 관계에는 Neptune Analytics GraphRAG가 해당합니다.
:::

## 요약

- Amazon Bedrock Knowledge Bases는 RAG 수집과 실행 시점 검색을 자동화하며, 완전 관리형 인프라 또는 고객 관리형 벡터 스토어를 제공합니다.
- OpenSearch Service k-NN은 그래프 메모리가 노드 RAM 예산 안에 머물고 쿼리가 `k`와 `size`를 모두 지정할 때 확장 가능한 벡터 검색을 제공합니다.
- `pgvector` 0.5.0 이상, RDS Data API, Secrets Manager, HNSW 및 GIN 인덱스를 갖춘 Aurora PostgreSQL은 관계형 팀이 벡터와 메타데이터 워크로드를 하나의 데이터베이스에서 운영할 수 있게 합니다.
- 구조화된 데이터 스토어(`GenerateQuery`), Amazon Kendra GenAI 인덱스, Amazon Neptune Analytics GraphRAG는 모든 데이터를 평범한 벡터로 밀어 넣지 않고도 표 형식 SQL, 기존 엔터프라이즈 검색, 다중 홉 엔터티 추론을 다룹니다.
