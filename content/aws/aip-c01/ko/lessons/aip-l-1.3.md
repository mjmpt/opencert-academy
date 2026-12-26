---
id: aip-l-1.3
exam: aip-c01
exam_version: exam guide AIP-C01 (no version number or date shown on the guide pages read)
objective_ids:
- aip-1.3
lang: ko
title: '모델에 데이터가 도달하기 전 검증하기: Glue Data Quality, Data Wrangler 및 CloudWatch'
summary: AWS Glue Data Quality DQDL 규칙, SageMaker Data Wrangler 인사이트, 사용자 지정 Lambda 검사, CloudWatch 사용자 지정 지표로 수집 전 데이터 검증 워크플로를 구축하는 방법을 설명합니다.
origin: ai-draft
sources:
- url: https://docs.aws.amazon.com/glue/latest/dg/glue-data-quality.html
  title: AWS Glue Data Quality
  checked: 2026-12-06
  expect:
  - Data Quality Definition Language
  - AWS Glue Data Catalog
- url: https://docs.aws.amazon.com/sagemaker/latest/dg/data-wrangler.html
  title: Prepare ML Data with Amazon SageMaker Data Wrangler
  checked: 2026-12-06
  expect:
  - Data Insights and Quality Report
  - built-in data visualization tools
- url: https://docs.aws.amazon.com/AmazonCloudWatch/latest/monitoring/publishingMetrics.html
  title: Publish custom metrics (PutMetricData / EMF)
  checked: 2026-12-06
  expect:
  - PutMetricData API
  - High-resolution metrics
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
한 소매 분석 팀은 매일 파트너의 제품 피드와 카탈로그에 등록된 Amazon S3 테이블을 Amazon Bedrock 검색 및 요약 파이프라인에 공급합니다. 지난주 한 파트너가 가격 열을 텍스트 문자열로 바꾸고, 수천 개의 빈 행과 함께 중복된 제품 설명을 보냈습니다. 수집 전 검증 게이트가 없었기 때문에 손상된 레코드가 파이프라인에 들어가 후속 요약이 왜곡되었고, 쓰레기 입력에 파운데이션 모델 추론 토큰이 낭비되었습니다. 이제 설계 검토에서는 저장된 데이터와 전송 중인 데이터에 대한 자동화된 검사, 새 피드를 위한 대화형 프로파일링, 잘못된 데이터가 모델에 도달하기 전에 당직 엔지니어에게 경고하는 운영 지표를 요구합니다.
:::

## 알아야 할 핵심 내용

### 모델이 소비하기 전에 데이터를 검증해야 하는 이유

파운데이션 모델과 검색 파이프라인은 상류 데이터의 결함을 증폭합니다. 누락된 값, 예상치 못한 null, 오래된 파트너 파일, 스키마 드리프트는 프롬프트 출력을 저하하고 벡터 인덱스를 오염시킵니다. AIP-C01 시험 가이드의 1.3 과제에 따르면, 데이터 검증은 관리형 규칙 엔진, 시각적 프로파일링 도구, 사용자 지정 AWS Lambda 검사, Amazon CloudWatch 사용자 지정 지표를 결합하여 임베딩이나 추론이 실행되기 전에 결함을 잡아냅니다.

신뢰할 수 있는 검증 아키텍처는 두 가지 관심사를 분리합니다. 첫째, 거버넌스 팀은 카탈로그에 이미 등록된 테이블을 정기적으로 모니터링합니다. 둘째, 수집 파이프라인은 전송 중인 레코드를 검사하고, 나쁜 행을 큐레이션된 스토리지에 쓰기 전에 격리합니다. 각 단계에 맞는 서비스를 선택하면 사용자 지정 보일러플레이트를 피하면서도 지연 시간과 비용을 예측 가능하게 유지할 수 있습니다.

### AWS Glue Data Quality와 DQDL

AWS Glue Data Quality는 오픈 소스 DeeQu 프레임워크를 기반으로 한 관리형 서버리스 서비스입니다. 완전성, 최신성, 참조 무결성 같은 특성을 평가하는 도메인 특화 언어인 Data Quality Definition Language(DQDL)를 사용하여 규칙을 작성합니다. 각 규칙은 불리언 결과를 반환하며, AWS Glue는 규칙 세트에서 통과한 규칙의 백분율과 같은 전체 데이터 품질 점수를 계산합니다. 규칙 세트 하나에는 최대 2,000개의 규칙과 65KB의 텍스트를 담을 수 있으며, AWS Glue는 계정당 최대 100,000개의 통계를 추가 스토리지 비용 없이 최대 2년 동안 보관합니다.

DQDL은 25개 이상의 기본 제공 규칙 유형과, 프로덕션 파이프라인을 위해 문서화된 여러 고급 기능을 지원합니다.

- **키워드와 필터링.** DQDL은 `NULL`, `BLANKS`, `WHITESPACES_ONLY`, `NOT` 연산자, 규칙을 평가하기 전에 행을 필터링하는 `where` 절, 큰 SQL 식에서 값을 재사용하기 위한 상수, 이해관계자 보고를 위한 규칙 레이블을 지원합니다.
- **파일 품질 규칙.** `FileFreshness`, `FileSize`, `FileUniqueness`, `FileMatch` 같은 규칙은 레코드 파싱이 실행되기 전에 수신 파일을 검증합니다.
- **동적 규칙과 ML 이상 탐지.** 동적 규칙은 현재 지표를 과거 추세와 비교합니다(예: `RowCount > avg(last(10))`). 분석기는 시간에 따라 통계를 수집하므로, 머신러닝 알고리즘은 정적 임계값 없이도 예상치 못한 변화에 대한 관찰 결과를 드러낼 수 있습니다.

AWS Glue Data Quality는 서로 다른 장단점을 가진 두 가지 진입점을 제공합니다.

- **AWS Glue Data Catalog용 데이터 품질.** Amazon S3, Amazon Redshift, 호환되는 JDBC 소스, Apache Iceberg, Apache Hudi, Delta Lake, S3 Tables, Amazon Athena 뷰를 평가합니다. 규칙 추천(샘플링된 행과 메타데이터를 사용하는 Amazon Bedrock 기반 ADVANCED 모드와 BASIC 모드 포함)과, 새로 추가된 테이블을 자동으로 포함하는 카탈로그 수준 또는 데이터베이스 수준 평가 구성을 지원합니다. 다만 자동 확장, AWS Glue Flex, 검사에 실패한 개별 레코드 식별은 지원하지 않습니다.
- **AWS Glue ETL 작업용 데이터 품질.** 잘못된 데이터가 큐레이션된 스토리지에 저장되기 전에 AWS Glue Studio 시각적 파이프라인이나 ETL 스크립트 안에서 사전에 실행됩니다. 자동 확장, AWS Glue Flex, 증분 검사를 위한 AWS Glue 북마크, 실패한 레코드를 격리할 수 있도록 행 수준 실패 식별을 지원합니다.

두 진입점 모두 Amazon EventBridge, Amazon CloudWatch, Amazon S3와 통합되며, 규칙, 프로파일링, 분포, 행 수준, 관찰 결과를 Data Catalog의 Apache Iceberg 테이블에 쓸 수 있습니다. 두 진입점 모두에 적용되는 구조적 제약이 하나 있습니다. 데이터 품질 규칙은 중첩 구조나 목록 유형을 직접 평가할 수 없으므로, 먼저 중첩된 struct를 평탄화해야 합니다.

### Amazon SageMaker Data Wrangler

AWS Glue Data Quality가 데이터 레이크와 ETL 작업에서 반복 가능한 규칙을 적용하는 동안, 데이터 과학자와 ML 엔지니어는 새 데이터 세트를 도입할 때 대화형 탐색이 필요한 경우가 많습니다. Amazon SageMaker Data Wrangler(JupyterLab 3과 함께 Amazon SageMaker Studio Classic 버전 1.3.0 이상에서 사용 가능하고, 자연어 인터페이스로 Amazon SageMaker Canvas에 통합됨)는 표 형식과 텍스트 데이터 세트를 가져오고, 변환하고, 특성화하고, 분석하기 위한 엔드 투 엔드 시각적이며 Python으로 확장 가능한 흐름을 제공합니다.

Data Wrangler는 Amazon S3, Amazon Athena, Amazon Redshift, Snowflake, Databricks에 연결됩니다. 데이터 흐름 안에서 문자열, 벡터, 숫자 값에 대한 표준 변환을 적용하거나, 텍스트와 날짜/시간 필드를 특성화할 수 있습니다. **Generate Data Insights** 기능은 데이터 품질을 검증하고 이상을 탐지하는 Data Insights and Quality Report를 자동으로 생성합니다. 산점도와 히스토그램을 포함한 기본 제공 데이터 시각화 도구는 대상 누수 분석과 빠른 모델링과 함께 작동하므로, 학습이나 미세 조정 전에 상관되었거나 손상된 특성을 찾을 수 있습니다. 완성된 흐름은 Amazon S3 버킷, Amazon SageMaker Pipelines, Amazon SageMaker Feature Store 또는 독립 실행형 Python 스크립트로 내보낼 수 있습니다.

### 사용자 지정 Lambda 검사와 CloudWatch 사용자 지정 지표

관리형 카탈로그와 ETL 검사만으로는 업스트림 웹훅의 JSON 페이로드 구조를 검증하거나, Bedrock을 호출하기 전에 프롬프트 템플릿의 자리 표시자를 확인하는 것처럼 애플리케이션별 제약을 모두 다룰 수 없습니다. 시험 가이드 기술 1.3.1에서 언급했듯이, 팀은 사용자 지정 AWS Lambda 검증 함수와 `PutMetricData` API 또는 AWS CLI를 통해 게시하는 Amazon CloudWatch 사용자 지정 지표를 함께 사용합니다(새로운 구현에는 AWS가 OpenTelemetry 평가도 권장합니다).

CloudWatch 사용자 지정 지표는 네임스페이스, 지표 이름, 최대 30개의 키-값 차원으로 측정값을 구성합니다. 두 가지 해상도 중에서 선택할 수 있습니다.

- **표준 해상도.** 기본 AWS 서비스 지표와 같은 1분 단위입니다.
- **고해상도 지표.** 1초 단위이며, 1, 5, 10, 30초 또는 60초의 배수 기간으로 조회할 수 있고, 선택적으로 10초 또는 30초 고해상도 경보를 설정할 수 있습니다. 모든 `PutMetricData` 호출에 요금이 부과되므로, 고해상도 게시와 고해상도 경보는 비용을 증가시킵니다.

Lambda 검증기가 빈번한 배치를 검사할 때 API 요금을 줄이려면, 데이터 포인트를 로컬에서 집계한 뒤 `--statistic-values`(`Sum`, `Minimum`, `Maximum`, `SampleCount`)를 사용하여 통계 세트를 단일 호출로 보냅니다. `SampleCount`가 1이거나 `Minimum`이 `Maximum`과 같지 않는 한, CloudWatch는 백분위수를 계산하기 위해 원시 데이터 포인트가 필요하다는 점을 기억하십시오. 경보로 모니터링되는 간헐적 파이프라인에서는 유휴 기간에 `0`을 게시하여, 경보가 정상적인 무결함 구간과 고장난 작업을 구분하도록 하십시오. 마지막으로 전파 지연에 유의하십시오. 새 지표가 `get-metric-statistics`에 나타나기까지 최대 2분, `list-metrics`에 나타나기까지 최대 15분이 걸리며, CloudWatch는 코드가 `PutMetricData` 호출을 멈춰야만 사용자 지정 지표 수신을 멈춥니다.

## 실무 작동 방식

소매 분석 팀은 DQDL 규칙을 사용하는 AWS Glue ETL 작업으로 형식이 잘못된 파트너 행을 격리하고, 스트리밍 웹훅 레코드에는 Lambda 검증기를 사용하여 결함 수를 CloudWatch에 게시합니다. AWS CLI로 차원을 게시하고 조회할 때는 `put-metric-data`(`MyName=MyValue` 사용)와 `get-metric-statistics`(`Name=MyName,Value=MyValue` 사용)의 문법 차이를 기억하십시오.

```bash
# Publish a single validation defect count with two dimensions
aws cloudwatch put-metric-data \
  --namespace RetailGenAI/DataQuality \
  --metric-name RejectedRecords \
  --unit Count \
  --value 4 \
  --dimensions Pipeline=PartnerFeed,Dataset=Products

# Publish an aggregated 1-minute statistic set to reduce PutMetricData API calls
aws cloudwatch put-metric-data \
  --namespace RetailGenAI/DataQuality \
  --metric-name DataQualityScore \
  --statistic-values Sum=380,Minimum=92,Maximum=98,SampleCount=4 \
  --timestamp 2026-10-14T12:00:00.000Z

# Query aggregated statistics back from CloudWatch
aws cloudwatch get-metric-statistics \
  --namespace RetailGenAI/DataQuality \
  --metric-name RejectedRecords \
  --dimensions Name=Pipeline,Value=PartnerFeed Name=Dataset,Value=Products \
  --start-time 2026-10-14T11:00:00Z \
  --end-time 2026-10-14T13:00:00Z \
  --statistics Sum Maximum Average SampleCount \
  --period 60
```

이 설계에서 Glue ETL 작업은 배치 파일을 처리하고 실패한 레코드를 격리 접두사로 보냅니다. Data Wrangler는 새 파트너 스키마를 온보딩하기 전에 프로파일링하고, Lambda와 CloudWatch는 결함 수가 급증하거나 하트비트가 끊기면 몇 분 안에 팀에 알립니다.

### 데이터 검증 도구 선택하기

| 도구 또는 패턴 | 가장 적합한 용도 | 주요 강점 | 주요 한계 |
|---|---|---|---|
| Glue Data Quality(Data Catalog) | 카탈로그에 등록된 테이블과 Athena 뷰의 지속적인 거버넌스 | 규칙 추천, 카탈로그/데이터베이스 모니터링, EventBridge 경보 | 자동 확장 없음, Glue Flex 없음, 실패한 행 식별 불가 |
| Glue Data Quality(ETL 작업) | 저장 전 데이터 파이프라인에서의 사전 검증 | 실패한 레코드 식별, 자동 확장, Glue Flex, Glue 북마크 | 규칙 추천 없음, 카탈로그 수준 구성 없음 |
| SageMaker Data Wrangler | 새 데이터 세트를 위한 대화형 프로파일링과 특성 준비 | Data Insights and Quality Report, 시각화, 대상 누수 분석 | 대화형 워크플로, Studio Classic 1.3.0 이상 또는 Canvas 필요 |
| 사용자 지정 Lambda + CloudWatch `PutMetricData` | 애플리케이션별 검사와 1분 미만의 운영 경보 | 사용자 지정 로직, 최대 30개 차원, 1초 고해상도 지표 | 유지 관리할 사용자 지정 코드, 호출당 `PutMetricData` 요금 |

:::predict 야간 catalog 배치가 작업 상태 검사는 통과했지만, 필수 product 식별자 규칙에서 행의 7%가 실패했습니다. 팀은 배치를 게시해야 합니까?
아니요. 식별자 규칙 실패로 영향을 받은 레코드를 제품에 안정적으로 연결할 수 없습니다. 배치를 보류하고 규칙 결과를 살펴본 뒤 데이터 owner에게 수정을 맡기십시오. 수정된 배치가 합의된 계약을 충족한 뒤에만 게시하십시오.
:::

검증 워크플로는 잘못된 배치와 측정 오류를 구분해야 합니다. 필수 column, 허용 범위, 허용되는 null, 규칙 실패 시 조치를 정한 데이터 contract부터 마련하십시오. Glue Data Quality 규칙은 검사를 표현하고 결과를 낼 수 있으며, Data Wrangler insight는 분석가가 분포를 살피고 예상 밖 패턴을 찾는 데 도움이 됩니다. 의도한 수정 내용이 불분명한 값을 어느 단계에서도 조용히 고치면 안 됩니다. 예외를 담당자에게 전달하고 결정을 재현할 맥락을 보존하십시오.

운영 환경 ingestion 일정에는 업무상 결과에 맞는 임계값을 선택하십시오. 식별자가 없으면 downstream 레코드를 연결할 수 없으므로 배치를 차단할 수 있습니다. 숫자 분포의 작은 변화는 전체 중단보다 검토가 적절할 수 있습니다. 거부된 레코드나 늦은 도착처럼 운영자에게 필요한 조건을 custom CloudWatch metric으로 게시하고 alarm 조치를 정하십시오. 작업 상태가 정상이라고 데이터 quality 결과 확인을 생략하지 마십시오. 나중에 어떤 레코드를 왜 허용했는지 조사할 수 있도록 입력 배치 및 코드 버전과 검증 보고서를 보관하십시오.

:::warning 흔한 실수
- **중첩된 JSON에 Glue Data Quality를 직접 실행하는 것.** DQDL 규칙은 중첩 필드나 목록 유형 필드를 평가할 수 없으므로, 규칙을 검사하기 전에 ETL에서 중첩된 struct를 평탄화하십시오.
- **행 수준 격리가 필요한데 Data Catalog 검사를 사용하는 것.** 개별 실패 레코드를 식별할 수 있는 것은 Glue ETL Data Quality뿐입니다. Data Catalog 검사는 테이블을 점수화할 뿐 잘못된 행을 분리하지 않습니다.
- **백분위수 경보가 필요한데 통계 세트를 게시하는 것.** `--statistic-values`로 집계하면 API 호출을 절약할 수 있지만, `SampleCount`가 1이거나 `Minimum`이 `Maximum`과 같지 않는 한 CloudWatch는 백분위수를 계산할 수 없습니다.
- **주기적인 상태 지표에서 0 값을 생략하는 것.** 검증기가 깨끗한 실행에서 아무 지표도 내보내지 않으면, 누락된 데이터를 확인하는 경보가 잘못 울립니다. `0`을 명시적으로 게시하십시오.
- **CLI 명령 간 잘못된 차원 문법을 사용하는 것.** `put-metric-data`는 `Key=Value`를 기대하지만, `get-metric-statistics`와 `put-metric-alarm`은 `Name=Key,Value=Value`를 요구합니다. 또한 조회에는 지표에 정의된 모든 차원을 지정해야 합니다.
:::

:::exam-lens 시험 핵심 포인트
- Data Catalog용 Glue Data Quality(거버넌스, 규칙 추천, 카탈로그 전체 모니터링)와 Glue ETL 작업(사전 필터링, 실패한 레코드 식별, 자동 확장, Glue Flex) 중 언제 무엇을 선택해야 하는지 알아야 합니다.
- DQDL 기능을 알아야 합니다. `RowCount > avg(last(10))` 같은 동적 규칙, ML 기반 이상 탐지, 파일 규칙(`FileFreshness`, `FileSize`), `where` 절, 2,000개 규칙 / 65KB 규칙 세트 한도가 여기에 해당합니다.
- Data Wrangler가 Data Insights and Quality Report를 생성하고, 대상 누수를 탐지하며, 흐름을 S3, SageMaker Pipelines, Feature Store 또는 Python 스크립트로 내보내는 역할을 알아야 합니다.
- CloudWatch 사용자 지정 지표의 장단점을 알아야 합니다. 표준(1분) 대 고해상도(1초) 세분성, 백분위수를 위한 통계 세트 대 원시 데이터 포인트, 최대 30개 차원이 여기에 해당합니다.
:::

## 요약

- 파운데이션 모델에 데이터가 도달하기 전에 검증하여 환각, 토큰 낭비, 벡터 인덱스 오염을 막으십시오.
- AWS Glue Data Quality는 Data Catalog의 저장 데이터나 Glue ETL 작업 안의 전송 중 데이터에 대해 DQDL 규칙을 서버리스로 평가하며, ETL 모드는 행 수준 실패 식별을 추가합니다.
- SageMaker Data Wrangler(및 Canvas 통합)는 데이터 세트 준비 중에 대화형 Data Insights and Quality Report, 시각화, 대상 누수 검사를 제공합니다.
- 사용자 지정 Lambda 검증기는 `PutMetricData`(또는 OpenTelemetry)를 사용하여 CloudWatch에 운영 지표를 게시하며, 지표 해상도와 통계 세트 집계를 API 비용과 균형 있게 조정하십시오.
