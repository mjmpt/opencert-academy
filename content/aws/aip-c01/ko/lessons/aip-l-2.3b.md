---
id: aip-l-2.3b
exam: aip-c01
exam_version: exam guide AIP-C01 (no version number or date shown on the guide pages read)
objective_ids:
- aip-2.3
lang: ko
title: 엔터프라이즈 데이터 소스 연결과 CloudFormation 배포
summary: 비정형 문서, 정형 SQL 저장소, Amazon Kendra GenAI 인덱스를 기반으로 Amazon Bedrock 지식 베이스를 구성하고, AWS CloudFormation으로 리소스를 배포하는 방법을 설명합니다.
origin: ai-draft
sources:
- url: https://docs.aws.amazon.com/bedrock/latest/userguide/kb-how-data.html
  title: Turning data into a knowledge base
  checked: 2026-12-06
  expect:
  - Amazon Redshift query engine
  - Amazon S3 Vectors
- url: https://docs.aws.amazon.com/bedrock/latest/userguide/knowledge-base-build-structured.html
  title: Build a knowledge base by connecting to a structured data store
  checked: 2026-12-06
  expect:
  - GenerateQuery API operation
  - structured data store
- url: https://docs.aws.amazon.com/bedrock/latest/userguide/knowledge-base-build-kendra-genai-index.html
  title: Build an Amazon Bedrock knowledge base with an Amazon Kendra GenAI index
  checked: 2026-12-06
  expect:
  - Amazon Kendra GenAI index
  - Amazon Bedrock Managed Knowledge Base
- url: https://docs.aws.amazon.com/bedrock/latest/userguide/creating-resources-with-cloudformation.html
  title: Create Amazon Bedrock resources with AWS CloudFormation
  checked: 2026-12-06
  expect:
  - CloudFormation namespaces
  - multiple AWS accounts and Regions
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
한 리테일 분석 그룹이 엔터프라이즈 어시스턴트를 도입하려고 합니다. 이 어시스턴트는 SharePoint와 Amazon S3에 있는 PDF 및 아키텍처 다이어그램에서 정책 질문에 답해야 하고, Amazon Redshift와 AWS Glue Data Catalog에 저장된 분기별 매출 표를 요약해야 하며, 이미 Amazon Kendra에 색인된 기존 사내 문서 모음을 재사용해야 합니다. 경영진은 또한 모든 지식 베이스와 Bedrock 프로젝트가 수동 콘솔 편집 없이 개발, 스테이징, 운영 계정에 일관되게 배포되기를 요구합니다. 여러분은 데이터 연결 아키텍처를 설계하고 AWS CloudFormation으로 배포를 자동화해야 합니다.
:::

## 알아야 할 핵심 내용

### 비정형 데이터 소스, 멀티모달 수집, 벡터 저장소

Amazon Bedrock 지식 베이스는 비정형 데이터(텍스트, 마크다운, HTML, PDF, 표, 차트, 다이어그램이 포함된 멀티모달 파일)를 일곱 가지 지원 소스 유형에서 가져옵니다. **Amazon S3**, **Confluence**, **Custom**, **Google Drive**, **Microsoft OneDrive**, **Microsoft SharePoint**, **Web Crawler**입니다.

**수집(ingestion)** 중에 Bedrock은 각 파일을 파싱하고, 콘텐츠를 토큰 단위의 청크로 나누며, 텍스트와 시각 요소를 벡터 임베딩으로 변환하고(이미지를 텍스트와 함께 색인할 때는 Amazon Titan Multimodal Embeddings G1이나 Cohere Embed v3 같은 멀티모달 임베딩 모델 사용), 그 벡터를 벡터 저장소에 씁니다. 지원되는 벡터 저장소는 다음과 같습니다:

- **OpenSearch Serverless**와 **Amazon OpenSearch Service Managed Clusters**
- **Amazon Neptune**과 **Amazon Aurora(RDS)**
- **Pinecone**, **Redis Enterprise Cloud**, **MongoDB Atlas**
- **Amazon S3 Vectors**

문서가 바뀌면 데이터 소스를 동기화하여 추가, 수정, 삭제를 수집하거나, 지원되는 소스에서 직접 수집과 직접 삭제를 사용해 전체 동기화를 돌리지 않고 업데이트를 반영하세요. (레슨 `aip-l-1.4`와 레슨 `aip-l-1.4b`에서 벡터 저장소의 장단점, 메타데이터 필터링, 증분 동기화 메커니즘을 자세히 다룹니다.)

### 정형 데이터 저장소와 자연어-SQL 변환

미리 정의된 스키마를 가진 표 형식 데이터는 청크로 나누거나 벡터 임베딩으로 변환할 필요가 없습니다. 대신 Amazon Bedrock 지식 베이스는 **Amazon Redshift 쿼리 엔진**을 통해 **Amazon Redshift** 또는 **AWS Glue Data Catalog(AWS Lake Formation)**에 직접 연결됩니다.

쿼리 시점에 Bedrock은 쿼리 패턴, 쿼리 기록, 스키마 메타데이터를 분석하여 자연어 질문을 SQL 쿼리로 변환하고, 관련 행을 가져온 뒤, 근거가 있는 답변을 생성합니다. 쿼리하기 전에 쿼리 엔진을 구성하고, 필요한 권한을 설정하고, **정형 데이터 저장소**를 지식 베이스와 동기화해야 합니다.

Bedrock은 정형 데이터 저장소를 위해 세 가지 런타임 작업을 제공합니다:

- **`Retrieve`.** 내부적으로 자연어 프롬프트를 SQL로 변환하고 검색된 표의 발췌 부분을 반환합니다.
- **`RetrieveAndGenerate`.** 프롬프트를 SQL로 변환하고, 일치하는 레코드를 검색한 뒤, 자연어 응답을 생성합니다.
- **`GenerateQuery` API 작업.** 검색을 실행하지 않고 자연어를 SQL로 독립적으로 변환하여, 워크플로가 생성된 SQL을 하위 시스템에서 검사, 감사, 실행할 수 있게 합니다.

사용자 프롬프트가 특정 열과 정렬 의도를 명시하면 쿼리 정확도가 눈에 띄게 좋아집니다(예: 모호하게 요청하는 대신 `"Total Purchased Amount To Date"`라는 이름을 지정하고 `"highest"`를 명시하기).

### Amazon Kendra GenAI 인덱스 통합

이미 **Amazon Kendra GenAI 인덱스**를 운영 중인 조직은 이를 Amazon Bedrock의 지식 베이스 소스로 바로 연결할 수 있습니다. 그러면 여러 Bedrock 애플리케이션이 인덱스를 다시 만들거나 문서를 다시 수집하지 않고도 기존의 색인된 사내 콘텐츠를 공유할 수 있으며, Kendra의 고정밀 검색과 Bedrock의 생성형 오케스트레이션 및 도구를 결합할 수 있습니다. 다만 최적화된 검색 정확도와 완전 관리형 경험을 원하는 새 배포라면, AWS는 대신 **Amazon Bedrock Managed Knowledge Base**를 명시적으로 권장합니다.

### AWS CloudFormation을 이용한 반복 가능한 배포

환경 간 구성 드리프트를 막으려면 생성형 AI 스택을 선언형 AWS CloudFormation 템플릿으로 모델링하고, **여러 AWS 계정과 리전**에 동일한 리소스를 프로비저닝하세요. Amazon Bedrock은 리소스 유형을 두 가지 **CloudFormation 네임스페이스** 아래에 구성합니다:

- **`AWS::Bedrock`.** Amazon Bedrock 에이전트, 지식 베이스, 플로우, 가드레일, 프롬프트를 포함한 컨트롤 플레인 리소스입니다.
- **`AWS::BedrockMantle`.** `bedrock-mantle` 추론 엔드포인트에서 실행되는 프로젝트입니다.

CloudFormation 템플릿을 사용하면 API Gateway 리소스나 데이터 저장소 같은 다른 AWS 인프라와 함께 반복 가능한 롤아웃을 할 수 있습니다.

## 실무 작동 방식

리테일 어시스턴트의 정형 분석 저장소를 위해, 엔지니어링 팀은 `bedrock-agent-runtime` 위에 얇은 Python `boto3` 디스패처를 만듭니다. 이 디스패처는 직접 답변을 반환할지(`retrieve_and_generate`), 원시 표 발췌를 가져올지(`retrieve`), 하위 거버넌스 검토를 위해 독립적인 SQL을 생성할지(`generate_query`)를 선택합니다:

```python
import boto3

client = boto3.client("bedrock-agent-runtime", region_name="us-east-1")


def dispatch_structured_query(mode: str, payload: dict) -> dict:
    operations = {
        "sql_only": client.generate_query,
        "retrieve_only": client.retrieve,
        "answer": client.retrieve_and_generate,
    }
    if mode not in operations:
        raise ValueError(f"Unsupported mode: {mode}")
    return operations[mode](**payload)


if __name__ == "__main__":
    print("Dispatcher initialized for:", client.meta.endpoint_url)
```

리테일 엔터프라이즈 시나리오에서 팀은 데이터와 배포를 위한 세 부분 계획을 구현합니다:

1. **비정형 매뉴얼과 다이어그램:** SharePoint와 Amazon S3 소스를 Amazon S3 Vectors 또는 OpenSearch Serverless를 기반으로 하는 지식 베이스에 연결합니다. 다이어그램과 텍스트를 모두 검색할 수 있도록 멀티모달 임베딩 모델을 쓰고, 업데이트에는 증분 수집이나 직접 수집을 실행합니다.
2. **분기별 매출 표:** Amazon Redshift와 AWS Glue Data Catalog(AWS Lake Formation으로 거버넌스 적용)를 Amazon Redshift 쿼리 엔진을 통해 정형 데이터 저장소로 연결합니다. 분석가가 실행 전에 생성된 SQL을 검토하길 원하면 `GenerateQuery`를 쓰고, 대화형 요약에는 `RetrieveAndGenerate`를 씁니다.
3. **기존 사내 문서 모음과 배포:** 즉시 재사용할 수 있도록 기존 Amazon Kendra GenAI 인덱스를 연결하고(새 문서 모음에는 Amazon Bedrock Managed Knowledge Base를 목표로 합니다), 모든 Bedrock 리소스를 `AWS::Bedrock`과 `AWS::BedrockMantle` CloudFormation 템플릿으로 코드화하여 반복 가능한 다중 계정 롤아웃을 합니다.

### 엔터프라이즈 데이터 소스 옵션 비교

| 데이터 범주 | 지원 소스 | 처리 방식 | 주요 런타임 API |
|---|---|---|---|
| 비정형 및 멀티모달 데이터 | S3, SharePoint, OneDrive, Google Drive, Confluence, Web Crawler, Custom | 파싱, 청크 분할, 벡터 저장소(예: OpenSearch Serverless 또는 Amazon S3 Vectors)에 임베딩 | `Retrieve`, `RetrieveAndGenerate` |
| 정형 표 데이터 | Amazon Redshift, AWS Glue Data Catalog(AWS Lake Formation) | 스키마 메타데이터와 쿼리 기록을 Amazon Redshift 쿼리 엔진을 통해 SQL로 변환 | `Retrieve`, `RetrieveAndGenerate`, `GenerateQuery` |
| 기존 Kendra 문서 모음 | Amazon Kendra GenAI 인덱스 | 문서를 다시 수집하지 않고 기존 Kendra 인덱스를 재사용 | `Retrieve`, `RetrieveAndGenerate` |

:::predict 인사팀은 S3의 정책 파일에 관해 질문하고, 재무팀은 이미 SQL 접근용으로 catalog에 등록된 관리형 table에서 합계를 조회합니다. 두 dataset을 모두 벡터 store에 복사해야 합니까?
아니요. 비정형 정책 문서에는 적합한 Knowledge Base 검색 경로를 사용하고, 재무 query에는 Redshift query engine을 통해 자연어를 SQL로 변환하는 정형 데이터 통합을 사용합니다. 각 소스의 접근 권한과 답변 경로가 데이터 형태에 맞는지 확인합니다. 기존 Kendra GenAI index가 필요한 애플리케이션을 이미 지원한다면 이를 재사용하는 방법도 있습니다.
:::

:::warning 흔한 실수
- **정형 Redshift 표를 벡터 청크로 바꾸는 것.** 정형 저장소는 벡터 임베딩 없이 Amazon Redshift 쿼리 엔진을 통해 표를 직접 쿼리합니다. 표 행을 벡터화하면 관계형 필터링과 집계 정확도가 떨어집니다.
- **워크플로에 SQL 문 자체가 필요한데 `RetrieveAndGenerate`를 고르는 것.** 하위 프로세스가 Bedrock 바깥에서 SQL을 검사, 기록, 실행해야 한다면 독립된 `GenerateQuery` API 작업을 쓰세요.
- **새 Bedrock 앱만을 위해 새 Kendra GenAI 인덱스를 만드는 것.** 기존 Kendra GenAI 인덱스를 재사용하면 문서를 다시 수집하지 않아도 되지만, 새로 시작하는 구축에는 AWS가 Amazon Bedrock Managed Knowledge Base를 권장합니다.
- **`AWS::Bedrock`과 `AWS::BedrockMantle` CloudFormation 네임스페이스를 혼동하는 것.** 컨트롤 플레인의 에이전트, 지식 베이스, 플로우, 가드레일, 프롬프트는 `AWS::Bedrock` 아래에 있고, `bedrock-mantle` 프로젝트는 `AWS::BedrockMantle` 아래에 있습니다.
- **직접 수집을 쓸 수 있는데도 S3의 작은 업데이트 뒤에 전체 동기화를 실행하는 것.** 지원되는 데이터 소스에서는 직접 수집과 직접 삭제를 써서 전체 문서 모음을 느리게 다시 색인하는 일을 피하세요.
:::

:::exam-lens 시험 핵심 포인트
- 일곱 가지 비정형 데이터 소스와 여덟 가지 벡터 저장소 옵션(Amazon S3 Vectors, OpenSearch Serverless, Aurora RDS, Neptune 포함), 그리고 멀티모달 임베딩 지원을 알아 두세요.
- 정형 데이터 저장소 통합을 알아 두세요. Amazon Redshift 쿼리 엔진을 통한 Amazon Redshift와 AWS Glue Data Catalog(AWS Lake Formation), 벡터 임베딩이 필요 없음, `GenerateQuery`와 `Retrieve`, `RetrieveAndGenerate`의 차이.
- 기존 Amazon Kendra GenAI 인덱스를 재사용할 때와 Amazon Bedrock Managed Knowledge Base를 도입할 때를 구분하세요.
- 반복 가능한 다중 계정 및 다중 리전 배포를 위한 두 가지 CloudFormation 네임스페이스(컨트롤 플레인 리소스용 `AWS::Bedrock`, `bedrock-mantle` 프로젝트용 `AWS::BedrockMantle`)를 알아 두세요.
:::

## 요약

- Amazon Bedrock 지식 베이스는 Amazon S3, SharePoint, Confluence, Web Crawler 같은 소스에서 비정형 및 멀티모달 문서를 가져와 OpenSearch Serverless, Amazon S3 Vectors 같은 벡터 저장소에 넣습니다.
- 정형 데이터 저장소(Amazon Redshift, AWS Glue Data Catalog)는 Amazon Redshift 쿼리 엔진을 통해 벡터 임베딩을 만들지 않고 자연어 쿼리를 SQL로 바꿉니다.
- `GenerateQuery` API는 검색과 별개로 독립된 SQL 쿼리를 생성하며, `Retrieve`와 `RetrieveAndGenerate`는 검색이나 끝까지 이어지는 답변을 실행합니다.
- 기존 Amazon Kendra GenAI 인덱스는 문서를 다시 수집하지 않고 Bedrock 애플리케이션을 지원할 수 있지만, 새 구축에는 Amazon Bedrock Managed Knowledge Base가 권장됩니다.
- `AWS::Bedrock`과 `AWS::BedrockMantle`을 사용하는 AWS CloudFormation 템플릿은 계정과 리전 전반에 걸쳐 Bedrock 배포를 표준화합니다.
