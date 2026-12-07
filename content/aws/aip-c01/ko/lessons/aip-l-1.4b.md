---
id: aip-l-1.4b
exam: aip-c01
lang: ko
title: "메타데이터 프레임워크와 Knowledge Base의 최신 상태 유지"
summary: "문서와 CSV 메타데이터 준비, S3 객체 메타데이터 관리, 데이터 소스 동기화, AWS Lambda로 수집 사용자 지정하기를 다룹니다."
---

## 시나리오

한 부동산 포털은 Amazon S3에 저장된 수천 개의 매물 목록 CSV 내보내기 파일과 동네 PDF 가이드를 대상으로 Amazon Bedrock Knowledge Base를 운영합니다. 상담원들은 가격 질의에 지난달에 팔린 매물이 반환되고, 도시별로 매물을 필터링할 수 없다고 보고했습니다. 한편 엔지니어링 팀은 몇십 개의 파일만 바뀌어도 전체 수집 동기화에 너무 오래 걸린다는 것을 발견했고, 사용자 지정 PDF 섹션에는 필터링을 위한 섹션 수준 태그가 없었습니다. 객체와 문서 메타데이터를 구조화하고, 업데이트를 간소화하며, 수집 중에 청크 수준 속성을 주입해야 합니다.

## 알아야 할 핵심 내용

### S3 객체 메타데이터와 S3 Metadata 테이블

문서가 Knowledge Base에 도달하기 전에, Amazon S3는 시스템 정의 속성(`Last-Modified`, `ETag`, `x-amz-version-id`, 암호화 헤더)과 함께 세 가지 사용자 지정 객체 메타데이터 메커니즘을 제공합니다.

- **사용자 정의 메타데이터.** `PUT` 또는 `POST` 업로드 시 `x-amz-meta-` 접두사를 사용하여 첨부되는 키-값 쌍입니다. 키는 소문자로 저장되며, 사용자 정의 메타데이터는 8KB PUT 요청 헤더 안에서 2KB로 제한됩니다. 업로드 후에는 객체를 복사하지 않고 값을 편집할 수 없습니다. 객체 본문을 다운로드하지 않고 메타데이터를 읽으려면 `HeadObject`를 사용하십시오.
- **객체 태그.** 파일을 정리하고 IAM 정책, 버킷 정책, S3 수명 주기 규칙, 비용 할당 보고서를 구동하기 위해 객체당 최대 10개의 변경 가능한 키-값 쌍을 사용합니다.
- **주석.** 기본 객체를 수정하지 않고도 업로드 후에 첨부, 나열, 삭제할 수 있는, 최대 1MB의 UTF-8 텍스트로 된 이름 있는 페이로드입니다(분류 결과나 AI 생성 요약 등).

대형 버킷 전체에서 메타데이터를 목록화하고 쿼리하기 위해, **S3 Metadata**는 시스템 정의 메타데이터, 사용자 지정 메타데이터(태그, 사용자 정의 헤더, 주석), 객체 업데이트/삭제 이벤트 메타데이터를 S3 테이블 버킷 안의 읽기 전용 관리형 Apache Iceberg 메타데이터 테이블로 자동 수집합니다. 이 테이블은 Amazon Athena, Amazon Redshift, AWS Quick으로 쿼리할 수 있습니다.

### CSV와 비정형 문서를 위한 Knowledge Base 메타데이터 파일

Amazon Bedrock Knowledge Bases 안에서 메타데이터 속성은 검색 범위를 좁히고 쿼리 정밀도를 높입니다. Knowledge Base는 Amazon S3의 두 가지 파일 패턴을 사용하여 네 가지 메타데이터 데이터 타입(`STRING`, `NUMBER`, `BOOLEAN`, `STRING_LIST`)을 지원합니다.

- **사이드카 `.metadata.json` 파일.** Amazon S3 데이터 소스의 모든 비정형 문서에 대해, 동반 `.metadata.json` 파일이 지원되는 데이터 타입 전체를 사용하여 속성을 첨부하고 `includeForEmbedding` 옵션을 지원합니다.
- **CSV 메타데이터 구성(`fileName.csv.metadata.json`).** 표 형식 내보내기를 수천 개의 개별 텍스트 파일과 메타데이터 파일로 나누는 대신, RFC4180 규격의 UTF-8 인코딩 CSV 파일 하나(1행에 헤더, 빈 행은 무시)를 `fileName.csv.metadata.json` 파일과 함께 업로드합니다. `documentStructureConfiguration` 안에서 `type`을 `RECORD_BASED_STRUCTURE_METADATA`로 설정하고 `recordBasedStructureMetadata`를 정의합니다. `contentFields`는 청킹하고 임베딩할 단일 열을 지정하며(Knowledge Base는 CSV당 하나의 콘텐츠 열을 지원합니다), `metadataFieldsSpecification`은 `fieldsToInclude` 또는 `fieldsToExclude`로 열을 선택합니다.

CSV 메타데이터를 구성할 때 세 가지 규칙에 주의하십시오. 첫째, `fieldsToInclude`와 `fieldsToExclude`를 모두 생략하면 콘텐츠가 아닌 모든 열이 메타데이터가 됩니다. 같은 `fieldName`을 두 목록 모두에 넣으면 Amazon Bedrock이 검증 예외를 던집니다. 둘째, 문서 수준 `metadataAttributes`는 CSV의 모든 행에 정적으로 적용됩니다. 셋째, CSV 열에서 추출된 모든 메타데이터 값은 `NUMBER`나 `BOOLEAN`이 아니라 `STRING` 값으로 저장됩니다.

### 데이터 소스 동기화와 직접 수집

Bedrock Knowledge Base가 지원하는 비정형 데이터 소스에는 Amazon S3, Confluence, Custom, Google Drive, Microsoft OneDrive, Microsoft SharePoint, Web Crawler가 있으며, OpenSearch Serverless, Amazon OpenSearch Service 관리형 클러스터, Amazon Neptune, Amazon Aurora(RDS), Pinecone, Redis Enterprise Cloud, MongoDB Atlas, Amazon S3 Vectors 같은 벡터 스토어에 기록합니다. (반면 Amazon Redshift나 AWS Lake Formation을 사용하는 AWS Glue Data Catalog 같은 구조화된 데이터 스토어는 행을 벡터화하지 않고 쿼리를 SQL로 변환합니다.)

데이터 소스를 연결한 뒤 동기화를 실행하면 수집이 이루어집니다. 즉 파싱, 청킹, 임베딩, 벡터 기록이 수행됩니다. 데이터 소스에서 파일이 추가, 수정, 삭제될 때마다 오래된 벡터가 업데이트되거나 제거되도록 **변경 사항을 다시 동기화(resync)**해야 합니다. 다만 지원되는 데이터 소스의 경우, Bedrock은 **파일의 직접 수집 또는 삭제**를 지원하므로, 개별 문서가 바뀔 때마다 상류 버킷을 수정하고 전체 동기화를 실행할 필요가 없습니다.

### 사용자 지정 변환 Lambda 함수

기본 파서나 파일 수준 `.metadata.json` 파일로 충분하지 않으면, `vectorIngestionConfiguration.customTransformationConfiguration`을 통해 AWS Lambda 함수를 수집에 주입할 수 있습니다. `intermediateStorage` Amazon S3 위치(선택적으로 AWS KMS 키로 암호화)와, `stepToApply`가 `POST_CHUNKING`으로 설정된 `transformationLambdaConfiguration.lambdaArn`을 지정합니다.

두 가지 아키텍처 패턴을 지원합니다.

- **사용자 지정 청킹.** Knowledge Base에서 `no chunking` 전략을 선택하면, Bedrock은 파싱된 파일(웹 커넥터는 HTML이 아니라 마크다운을 제공한다는 점에 유의)을 중간 S3 버킷에 쓰고, 사용자 지정 규칙으로 텍스트를 나누기 위해 Lambda를 호출한 뒤, 청크로 나뉜 `contentBatches`를 다시 읽습니다.
- **청크 수준 메타데이터 보강.** 기본 또는 고정 크기 청킹 같은 네이티브 청킹 전략을 선택하면, Bedrock은 Lambda를 호출하기 전에 문서를 중간 버킷에서 미리 청크로 나눕니다. 함수는 각 `fileContents` 항목 안의 `contentMetadata`에 청크별 속성을 추가합니다. 청크 수준 메타데이터 키가 파일 수준 `fileMetadata`와 충돌하면, **청크 수준 메타데이터가 우선하며 파일 수준 메타데이터를 덮어씁니다**.

## 실무 작동 방식

부동산 팀은 `properties.csv`에 대한 CSV 메타데이터 명세와 동네 PDF를 위한 `POST_CHUNKING` Lambda 변환 구성을 결합합니다. 다음은 `description` 열만 포함하고, `city`, `price`, 그리고 정적 `source` 속성을 필터링 가능한 메타데이터로 노출하는(`bedrooms`는 제외) `properties.csv.metadata.json` 파일입니다.

```json
{
  "metadataAttributes": {
    "source": "property_listings_2024"
  },
  "documentStructureConfiguration": {
    "type": "RECORD_BASED_STRUCTURE_METADATA",
    "recordBasedStructureMetadata": {
      "contentFields": [
        {
          "fieldName": "description"
        }
      ],
      "metadataFieldsSpecification": {
        "fieldsToInclude": [
          {
            "fieldName": "city"
          },
          {
            "fieldName": "price"
          }
        ]
      }
    }
  }
}
```

동네 PDF 가이드의 경우, Knowledge Base 수집 구성은 사후 청킹 배치를 사용자 지정 Lambda 함수로 보냅니다. 이 함수는 `inputFiles`를 읽고, `fileContents`의 `contentMetadata`에 섹션 태그를 첨부한 뒤 `outputFiles`를 반환합니다.

```json
{
  "vectorIngestionConfiguration": {
    "customTransformationConfiguration": {
      "intermediateStorage": {
        "s3Location": {
          "uri": "s3://amzn-s3-demo-bucket/kb-intermediate/"
        }
      },
      "transformations": [
        {
          "transformationFunction": {
            "transformationLambdaConfiguration": {
              "lambdaArn": "arn:aws:lambda:us-east-1:111122223333:function:kb-chunk-metadata"
            }
          },
          "stepToApply": "POST_CHUNKING"
        }
      ]
    },
    "chunkingConfiguration": {
      "chunkingStrategy": "FIXED_SIZE",
      "fixedSizeChunkingConfiguration": {
        "maxTokens": 300,
        "overlapPercentage": 20
      }
    }
  }
}
```

### 메타데이터와 수집 사용자 지정 메커니즘 비교

| 메커니즘 | 범위 | 변경 가능성 또는 동작 | 가장 적합한 사용 사례 |
|---|---|---|---|
| S3 사용자 정의 메타데이터(`x-amz-meta-`) | 객체 업로드 헤더(최대 2KB) | 객체를 복사하지 않으면 변경 불가 | 업로드 시점의 가벼운 파일 속성 |
| S3 객체 태그와 주석 | 최대 태그 10개, 1MB UTF-8 주석 | 복사 없이 업로드 후 변경 가능 | 접근 제어, 수명 주기, 풍부한 AI 출력 페이로드 |
| 사이드카 `.metadata.json` | 단일 S3 문서 | `STRING`, `NUMBER`, `BOOLEAN`, `STRING_LIST`, `includeForEmbedding` 지원 | PDF, HTML, 텍스트 파일의 타입이 지정된 메타데이터 |
| `fileName.csv.metadata.json` | 여러 행으로 이루어진 CSV 파일(`RECORD_BASED_STRUCTURE_METADATA`) | `contentFields` 열 하나, 열 메타데이터는 문자열로 저장 | 수천 개의 사이드카 파일 없이 대규모 표 형식 목록 관리 |
| 사용자 지정 변환 Lambda | 중간 S3를 통한 `POST_CHUNKING` 배치 | 사용자 지정 청킹(`no chunking`) 또는 청크 수준 메타데이터 덮어쓰기 | 청크별 특수 분할이나 섹션 수준 속성 |

## 흔한 실수

- **같은 열을 `fieldsToInclude`와 `fieldsToExclude`에 모두 나열하는 것.** 포함 목록과 제외 목록이 겹치면 Amazon Bedrock이 검증 예외를 던지고 수집이 실패합니다.
- **CSV 열 메타데이터에 대해 숫자 범위 비교를 기대하는 것.** `RECORD_BASED_STRUCTURE_METADATA`로 추출된 열은 문자열로 저장됩니다. `NUMBER`나 `BOOLEAN` 타입이 필요하면 사이드카 `.metadata.json` 파일을 사용하십시오.
- **`x-amz-meta-` 헤더를 제자리에서 업데이트하려고 하는 것.** 사용자 정의 S3 메타데이터는 업로드 시점에 고정되며, 변경하려면 객체를 복사해야 합니다. 반면 S3 태그와 주석은 업로드 후에 수정할 수 있습니다.
- **파일 수준 메타데이터가 Lambda 청크 메타데이터를 덮어쓴다고 가정하는 것.** 사용자 지정 변환 중에 키가 충돌하면, 청크 수준의 `contentMetadata`가 `fileMetadata`를 덮어씁니다.
- **업데이트를 다시 동기화하거나 직접 수집하는 것을 잊는 것.** S3에서 원본 객체를 수정해도 벡터 인덱스는 자동으로 업데이트되지 않습니다. 데이터 소스 동기화를 실행하거나 파일 직접 수집/삭제를 사용하십시오.

## 시험 핵심 포인트

- S3 메타데이터의 차이를 알아야 합니다. 변경 불가능한 `x-amz-meta-` 사용자 정의 메타데이터(2KB 한도), 최대 10개의 객체 태그, 1MB 주석, 분석 쿼리를 위한 S3 Metadata Iceberg 테이블이 여기에 해당합니다.
- `RECORD_BASED_STRUCTURE_METADATA` 규칙을 알아야 합니다. 헤더 행이 있는 RFC4180 UTF-8 CSV, 단일 `contentFields` 열, `fieldsToInclude`와 `fieldsToExclude` 충돌 동작, CSV 메타데이터 열의 문자열 저장이 해당합니다.
- 벡터 스토어를 최신 상태로 유지하기 위해 파일 직접 수집/삭제를 사용할 때와 전체 데이터 소스 동기화를 사용할 때를 구별해야 합니다.
- 두 가지 `customTransformationConfiguration`(`POST_CHUNKING`) Lambda 패턴을 알아야 합니다. `no chunking`을 사용하는 사용자 지정 청킹과, 네이티브 청킹과 함께 청크 수준 `contentMetadata`를 보강하는 방식의 차이가 여기에 해당합니다.

## 요약

- Amazon S3는 `x-amz-meta-` 사용자 정의 헤더, 변경 가능한 객체 태그, 1MB UTF-8 주석, S3 Metadata Iceberg 테이블을 제공하여 원본 파일을 정리하고 찾을 수 있게 합니다.
- Bedrock Knowledge Base는 사이드카 `.metadata.json` 파일(네 가지 타입 지원) 또는 단일 콘텐츠 열 CSV용 `fileName.csv.metadata.json`(`RECORD_BASED_STRUCTURE_METADATA`)을 사용하여 필터링 가능한 메타데이터를 첨부합니다.
- 데이터 소스의 추가, 수정, 삭제를 동기화하거나, 지원되는 소스에서 파일 직접 수집과 삭제를 사용하여 벡터 스토어를 정확하게 유지하십시오.
- 중간 S3 저장소를 사용하는 `POST_CHUNKING` 사용자 지정 변환 Lambda는 사용자 지정 문서 분할이나, 파일 수준 속성을 덮어쓰는 청크별 메타데이터를 가능하게 합니다.
