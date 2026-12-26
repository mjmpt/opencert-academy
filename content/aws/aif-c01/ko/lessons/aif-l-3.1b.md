---
id: aif-l-3.1b
exam: aif-c01
exam_version: exam guide revision 1.2 (2026-10-29)
objective_ids:
- aif-3.1
lang: ko
title: AWS에서의 검색 증강 생성(RAG) 및 벡터 스토어
summary: RAG가 기반 모델(FM)을 자체 문서에 근거하도록 하는 방법, Amazon Bedrock Knowledge Bases가 파이프라인을 실행하는 방식, 그리고 임베딩을 저장하는 AWS 데이터베이스(OpenSearch Service, pgvector가
  포함된 Aurora 및 RDS for PostgreSQL, Neptune Analytics, S3 Vectors)를 설명합니다.
origin: ai-draft
sources:
- url: https://docs.aws.amazon.com/bedrock/latest/userguide/knowledge-base.html
  title: Amazon Bedrock Knowledge Bases
  checked: 2026-11-24
  expect:
  - knowledge bases
  - retrieval augmented generation
- url: https://docs.aws.amazon.com/bedrock/latest/userguide/knowledge-base-setup.html
  title: Prerequisites for using a vector store you created for a knowledge base (Amazon Bedrock)
  checked: 2026-11-24
  expect:
  - neptune analytics
  - amazon s3 vectors
  - aurora
- url: https://docs.aws.amazon.com/opensearch-service/latest/developerguide/knn.html
  title: k-NN search (Amazon OpenSearch Service)
  checked: 2026-11-24
  expect:
  - vector
- url: https://docs.aws.amazon.com/AmazonRDS/latest/AuroraUserGuide/AuroraPostgreSQL.VectorDB.html
  title: Aurora PostgreSQL as a vector database (pgvector)
  checked: 2026-11-24
  expect:
  - pgvector
- url: https://docs.aws.amazon.com/neptune-analytics/latest/userguide/vector-index.html
  title: Vector indexing in Neptune Analytics
  checked: 2026-11-24
  expect:
  - vector search index
- url: https://docs.aws.amazon.com/bedrock/latest/userguide/kb-chunking.html
  title: How content chunking works for knowledge bases (Amazon Bedrock)
  checked: 2026-11-24
  expect:
  - chunking
  - semantic chunking
  - hierarchical chunking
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
한 제조 회사의 현장 엔지니어들은 하루에도 수십 번씩 헬프 데스크에 전화를 걸어 "펌프 모델 P-400의 M12 볼트 토크 설정값은 얼마입니까?"와 같은 질문을 합니다. 이에 대한 답은 Amazon S3에 저장된 9,000개의 PDF 서비스 매뉴얼, 기술 공지 및 스프레드시트에 들어 있습니다. 기반 모델(FM)만 단독으로 사용한 파일럿 챗봇은 매뉴얼을 학습한 적이 없기 때문에 자신감은 넘치지만 틀린 토크 값을 제시했습니다. 서비스 책임자는 다음과 같은 프로젝트 티켓을 생성합니다. "답변은 반드시 당사 문서에서 나와야 하며, 출처 문서를 표시해야 하고, 엔지니어링 팀이 새 공지를 게시할 때 최신 상태를 유지해야 합니다."
:::

## 알아야 할 핵심 내용

### RAG란 무엇인가

**검색 증강 생성(Retrieval Augmented Generation, RAG)**은 검색과 생성을 결합한 방식입니다. 사용자가 질문을 하면 시스템이 먼저 자체 데이터에서 가장 관련성이 높은 구절을 **검색(retrieve)**한 다음, 해당 구절로 프롬프트를 **증강(augment)**하며, 모델은 이를 바탕으로 답변을 **생성(generate)**합니다. 모델의 가중치는 변경되지 않습니다. 모델의 지식은 요청 시점에 검색된 텍스트에서 나옵니다.

RAG는 세 가지 문제를 동시에 해결합니다.

- **비공개 지식**: 모델이 학습한 적 없는 문서를 기반으로 답변할 수 있습니다.
- **최신성**: 문서를 업데이트하면 재학습 없이도 다음 답변에 변경 사항이 즉시 반영됩니다.
- **추적 가능성**: 답변에 출처 구절을 인용할 수 있으므로 사용자가 직접 확인할 수 있습니다.

또한 모델이 제공된 텍스트에 근거하여 답변하도록 지시받기 때문에 환각(hallucination)을 줄여 주지만, 환각을 완전히 제거하지는 못합니다.

### RAG 파이프라인

**수집(사전에 수행하며 변경 시 반복):**

1. S3 버킷과 같은 데이터 소스에서 문서를 읽습니다.
2. 문서를 텍스트로 **파싱(parse)**합니다(PDF, Word, HTML, 표 등).
3. 텍스트를 구절 단위로 **청킹(chunk)**합니다.
4. 임베딩 모델을 사용하여 각 청크에 대한 **임베딩(embedding)**을 생성합니다.
5. 벡터, 청크 텍스트 및 메타데이터를 **벡터 스토어(vector store)**에 저장합니다.

**쿼리(매 요청 시 수행):**

1. 동일한 임베딩 모델을 사용하여 사용자의 질문을 임베딩합니다.
2. 벡터 스토어에서 질문 벡터와 가장 가까운 청크를 검색합니다(종종 키워드 검색과 결합하며 이를 하이브리드 검색이라고 합니다).
3. 필요한 경우 제품 모델이나 문서 날짜와 같은 메타데이터로 필터링합니다.
4. 상위 청크를 해당 내용에서만 답변하라는 지침과 함께 프롬프트에 넣습니다.
5. FM이 청크에 대한 인용과 함께 답변을 생성합니다.

### Amazon Bedrock Knowledge Bases

**Amazon Bedrock Knowledge Bases**는 완전 관리형 RAG 서비스입니다. 데이터 소스를 지정하고 임베딩 모델과 벡터 스토어를 선택하면 파싱, 청킹, 임베딩, 저장 및 검색을 자동으로 처리합니다. 애플리케이션은 청크만 검색하도록 호출하거나, 한 번의 호출로 검색과 인용이 포함된 답변 생성을 함께 수행할 수 있습니다. 청킹 전략에는 고정 크기(fixed-size), 계층적(hierarchical), 시맨틱(semantic) 청킹이 포함되며, 각 파일이 이미 하나의 구절인 경우에는 청킹 없음(no chunking)을 선택할 수 있습니다. 비즈니스 활용 사례로는 사내 헬프 데스크, 정책 및 인사 도우미, 고객 셀프 서비스, 계약 또는 연구 자료 검색 등이 있습니다.

### AWS의 벡터 스토어

| 스토어 | 개요 | 주요 선택 이유 |
|---|---|---|
| Amazon OpenSearch Service 및 OpenSearch Serverless | k-NN 벡터 검색과 전체 텍스트 검색을 지원하는 검색 엔진 | 대규모 하이브리드 키워드 및 벡터 검색 지원, Knowledge Bases가 인덱스를 자동으로 생성할 수 있음 |
| Amazon Aurora PostgreSQL | pgvector 확장을 지원하는 관계형 데이터베이스 | 관계형 데이터 및 SQL과 함께 벡터를 유지해야 하거나 팀이 이미 PostgreSQL을 운영 중인 경우 |
| Amazon RDS for PostgreSQL | pgvector를 지원하는 관리형 PostgreSQL | 표준 RDS 환경에서 Aurora와 동일한 목적으로 사용 |
| Amazon Neptune Analytics | 벡터 검색 인덱스를 갖춘 그래프 분석 엔진 | 부품, 어셈블리, 공급업체 등 관계가 중요한 경우(GraphRAG) |
| Amazon S3 Vectors | Amazon S3 내의 벡터 버킷 및 인덱스 | 쿼리 빈도가 낮은 대규모 벡터 세트를 저렴한 비용으로 저장 |

Bedrock Knowledge Bases는 Pinecone, Redis Enterprise Cloud, MongoDB Atlas와 같은 일부 서드파티 스토어도 지원합니다.

AWS 문서에서 알아두어야 할 몇 가지 핵심 사실이 있습니다. 스토어의 벡터 차원은 임베딩 모델과 일치해야 합니다(예: 일부 텍스트 임베딩 모델의 경우 1,024차원). Neptune Analytics 그래프는 벡터 인덱스를 하나만 가질 수 있으며 그래프를 생성할 때 함께 생성해야 합니다. S3 Vectors는 쿼리가 상시 발생하지 않는 환경에서 비용 효율적인 스토리지를 제공하는 데 목적이 있습니다.

### RAG와 미세 조정(Fine-tuning) 비교

| 비교 항목 | RAG | 미세 조정(Fine-tuning) |
|---|---|---|
| 모델이 변경되는가? | 아니요 | 예, 가중치가 업데이트됨 |
| 지식 업데이트 방식 | 문서 재동기화 | 재학습 필요 |
| 출처 인용 | 자연스럽게 지원 | 지원되지 않음 |
| 주요 비용 | 임베딩, 벡터 스토어, 더 긴 프롬프트 | 학습 작업, 모델 스토리지, 호스팅 |
| 가장 적합한 용도 | 변경되는 사실, 비공개 문서 | 스타일, 형식, 작업 수행 방식 |

## 실무 작동 방식

클라우드 팀은 Bedrock Knowledge Bases를 사용하여 서비스 매뉴얼 도우미를 구축합니다.

```text
지식 베이스: field-service-kb (변경 CHG-6120)

데이터 소스     s3://svc-manuals-prod/ (PDF 매뉴얼, 공지, 사양서)
메타데이터 파일  문서당 1개: product_model, doc_type, published_date
파싱            사양서의 표를 처리하는 파운데이션 모델 파서
청킹            계층형 (상위 섹션과 더 작은 하위 청크)
임베딩          텍스트 임베딩 모델, 1,024 차원
벡터 저장소     OpenSearch Serverless 벡터 컬렉션 (빠른 생성)
동기화          매일 밤, 그리고 엔지니어링팀이 공지를 게시할 때 수동으로 실행
검색            하이브리드 검색, 상위 6개 청크, product_model 필터 = 사용자가 선택한 값
생성            지시가 포함된 FM: 출처에서만 답하고, 문서와 페이지를 인용하며,
                출처에 답이 없으면 "매뉴얼에서 찾을 수 없습니다"라고 답함
액세스          앱용 IAM 역할, S3 버킷 비공개, KMS 암호화
```

### 샘플 요청

```text
질문: 펌프 P-400의 M12 볼트 토크 설정은 무엇입니까?
필터:   product_model = P-400
검색됨: P-400 Service Manual rev 7, 섹션 5.3 (표 5-2)
        Bulletin SB-2026-14 (일련번호 >= 40000에 대해 표 5-2를 대체)
답변:   일련번호가 40000 미만이면 P-400 Service Manual rev 7의 표 5-2에 있는 값을 사용하십시오. 일련번호 40000 이상은 Bulletin SB-2026-14에 업데이트된 값이 있습니다. 펌프의 일련번호는 무엇입니까?
출처:   [manual rev 7 p.88] [SB-2026-14 p.1]
```

모델은 매뉴얼과 최신 공지를 모두 찾아냈고, 추측하는 대신 일련번호를 되물었습니다. 이것이 바로 서비스 책임자가 원했던 동작입니다.

### 벡터 스토어 선택

팀은 임베딩만으로는 정확히 일치시키기 어려운 "M12" 같은 부품 번호 검색에 하이브리드 검색이 도움이 되고, Knowledge Bases가 벡터 인덱스를 자동으로 생성할 수 있기 때문에 OpenSearch Serverless를 선택했습니다. 이후 신뢰성 팀은 "고장 난 모델과 동일한 씰(seal)을 공유하는 펌프는 무엇입니까?"와 같은 질문을 하고 싶어 합니다. 이러한 관계형 질문을 처리하기 위해 팀은 Neptune Analytics 기반의 두 번째 지식 기반을 계획하고 있습니다.

:::predict 매뉴얼과 최신 공지가 P-400에 대해 서로 다를 때 헬프 데스크는 어떤 근거를 신뢰해야 하나요?
검색된 자료에는 제품 모델, 매뉴얼 개정판, 공지 식별자, 공지가 적용되는 일련번호 범위가 나와 있습니다. 토크 값을 제시하기 전에 펌프 일련번호를 확인하세요. 40000보다 낮으면 매뉴얼 표를 인용하고, 40000 이상이면 공지를 인용합니다. 검색 결과에 어느 한 출처가 빠졌거나 범위를 확인할 수 없다면, 현재 자료만으로는 답을 확정할 수 없다고 알리고 출처 확인을 위해 티켓을 전달하세요. 이 판단은 모델의 일반적인 기억이 아니라 검색된 메타데이터와 본문을 사용합니다. 인용은 해당 값의 근거가 되고 이 장비 변형에 정확히 적용될 때만 유용합니다. 현장 작업에 사용하기 전에 운영자는 지식 베이스 동기화 기록에서 문서가 최신인지도 확인해야 합니다.
:::

:::warning 흔한 실수
- **RAG가 모델을 변경한다고 기대하는 것**: RAG는 요청 시점에 컨텍스트를 추가할 뿐이며, 모델 가중치는 동일하게 유지됩니다.
- **임베딩 차원 불일치**: 벡터 인덱스의 차원은 임베딩 모델과 일치해야 하며, 그렇지 않으면 수집이 실패합니다.
- **청크가 너무 크거나 너무 작은 경우**: 청크가 지나치게 크면 관련성이 희석되고 토큰 비용이 증가하며, 너무 작으면 문맥을 잃게 됩니다. 전략을 테스트하십시오.
- **"모름" 지침 누락**: 해당 지침이 없으면 검색 결과가 없을 때 모델이 추측으로 빈틈을 채울 수 있습니다.
- **액세스 제어 누락**: 지식 기반은 인덱싱된 모든 문서를 노출할 수 있습니다. 사용자가 볼 수 있는 문서만 인덱싱하거나 메타데이터로 필터링하십시오.
:::

:::exam-lens 시험 핵심 포인트
- RAG를 정의하고 답변을 회사 데이터에 근거하도록 하는 방식을 설명합니다.
- Amazon Bedrock Knowledge Bases와 그 비즈니스 활용 사례를 설명합니다.
- OpenSearch Service, Aurora 및 RDS for PostgreSQL(pgvector), Neptune Analytics 및 Knowledge Bases가 지원하는 기타 AWS 벡터 스토어를 식별합니다.
- 최신성, 인용 및 비용 측면에서 RAG와 미세 조정(fine-tuning)을 비교합니다.
:::

## 요약

- RAG는 관련 구절을 검색하여 프롬프트에 추가하고, 모델이 해당 구절을 바탕으로 답변하도록 합니다.
- 수집 단계에서는 문서를 파싱, 청킹, 임베딩하여 저장하며, 쿼리 단계에서는 질문을 임베딩하여 유사도 검색을 수행합니다.
- Bedrock Knowledge Bases는 전체 RAG 파이프라인을 관리하고 인용 정보를 반환합니다.
- OpenSearch, pgvector가 포함된 Aurora 또는 RDS, Neptune Analytics, S3 Vectors에 임베딩을 저장할 수 있습니다.
- 변경되는 지식이나 비공개 지식에는 RAG를 사용하고, 모델의 행동이나 스타일을 맞추는 데에는 미세 조정을 사용하십시오.
