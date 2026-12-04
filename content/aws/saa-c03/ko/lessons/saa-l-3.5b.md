---
id: saa-l-3.5b
exam: saa-c03
lang: ko
title: "데이터 레이크, 변환 및 분석: S3, Glue, Lake Formation, Athena, EMR 및 QuickSight"
summary: "데이터 레이크를 구축하고 보호하며, 형식 간 데이터를 변환하고, 쿼리 및 시각화 서비스를 선택합니다."
---

## 시나리오

한 소매 체인이 매장, 웹사이트 및 CRM의 판매 데이터를 한 곳에 모으고자 합니다. 현재 분석가들은 CSV 내보내기 파일을 노트북으로 복사하고 있습니다. S3의 1년 치 CSV에 대한 쿼리는 수 분이 걸리고 비용이 많이 듭니다. 규정 준수 팀은 재무 데이터가 재무 그룹에만 표시되도록 하고, 마케팅 팀이 고객 이메일을 보지 못하도록 하려 합니다. 변환, 쿼리 및 시각화 계층을 갖춘 데이터 레이크를 설계해야 합니다.

## 알아야 할 핵심 내용

### 데이터 레이크 구성 요소

**데이터 레이크**는 일반적으로 Amazon S3에 원시 데이터와 처리된 데이터를 모든 규모로 네이티브 형식 그대로 저장하며, 카탈로그 작성, 변환, 거버넌스, 쿼리 및 시각화를 위해 별도의 서비스를 사용합니다. 일반적인 영역은 원시(랜딩), 정제 또는 큐레이션(규격화된 형식), 소비(보고용 집계)입니다. S3는 내구성, 낮은 비용, 스토리지 클래스 및 이벤트 알림을 제공합니다. 쿼리가 필요한 데이터만 스캔하도록 날짜 등의 열로 데이터를 파티셔닝합니다(예: `s3://lake/sales/year=2026/month=11/`).

### 데이터 형식

형식에 따라 비용과 속도가 달라집니다. **CSV**와 **JSON**은 행 지향적이며 읽기 쉽지만 스캔 속도가 느립니다. **Apache Parquet**와 **ORC**는 **열 지향(columnar)** 압축 형식으로, 쿼리가 필요한 열만 읽을 수 있어 스캔되는 바이트와 비용을 줄여 줍니다. 압축 및 파티셔닝을 적용해 CSV를 Parquet로 변환하는 것이 표준 최적화 방법입니다. Avro는 행 기반 스트리밍 및 스키마 발전에 적합합니다. Apache Iceberg와 같은 테이블 형식은 S3 위에 ACID 트랜잭션, 스키마 발전 및 시간 여행(time travel) 기능을 추가합니다.

### AWS Glue

Glue는 서버리스 데이터 통합 서비스입니다. 구성 요소는 다음과 같습니다.

- **Glue Data Catalog**: Athena, Redshift Spectrum, EMR 및 Lake Formation에서 사용하는 중앙 메타데이터 리포지토리(데이터베이스, 테이블, 스키마, 파티션)입니다.
- **크롤러(Crawlers)**: S3 또는 데이터베이스의 데이터를 스캔하고 스키마를 추론하며 카탈로그 테이블을 생성하거나 업데이트합니다.
- **ETL 작업**: 추출, 변환 및 적재를 수행하는 Spark(Python 또는 Scala) 또는 Python 셸 작업입니다. Glue Studio와 Glue DataBrew는 시각적 및 코드 없는 준비 기능을 제공합니다. 작업 북마크(Job bookmarks)는 처리된 데이터를 추적하여 작업이 새 데이터만 읽도록 합니다.
- **워크플로 및 트리거**, 그리고 **Glue Data Quality** 규칙.

서버리스 ETL 및 카탈로그 작성에는 Glue를 사용합니다. Spark, Hive, Presto 프레임워크와 사용자 지정 클러스터를 더 세밀하게 제어하려면 EMR을 사용합니다.

### Amazon Athena

Athena는 Glue Data Catalog를 사용하여 서버 없이 S3의 데이터에 대해 표준 SQL을 직접 실행합니다. 스캔된 데이터당 요금을 지불하므로 Parquet, 압축 및 파티션을 사용하면 비용을 크게 줄일 수 있습니다. 다른 소스에 대한 페더레이션 쿼리, 비용 제어를 위한 작업 그룹, 형식 변환을 위한 CTAS(create table as select)를 지원합니다. 레이크에 대한 임시(ad hoc) 및 비정기 쿼리에는 Athena를 선택합니다.

### Amazon Redshift

Redshift는 빠르고 복잡한 SQL과 많은 동시 사용자를 위한 열 지향 대규모 병렬 데이터 웨어하우스이며, Redshift Serverless, S3 데이터를 쿼리하는 **Spectrum** 및 구체화된 뷰를 제공합니다. 반복적이고 성능이 중요한 분석 및 BI에 선택합니다. Athena는 임시 및 드문 쿼리에 적합하고, Redshift는 무겁고 빈번하며 동시성이 높은 보고에 적합합니다.

### AWS Lake Formation

Lake Formation은 데이터 레이크를 구축하고 보호합니다. S3 위치를 등록하고, 팀별로 S3 및 IAM 정책을 작성하는 대신 중앙 부여 모델을 통해 **세분화된 권한**(데이터베이스, 테이블, 열, 행 및 셀 수준)을 제공합니다. 태그 기반 액세스 제어와 교차 계정 공유를 지원하며 Athena, Redshift Spectrum, EMR 및 Glue에 대해 권한을 적용합니다. 데이터 필터는 마케팅 팀으로부터 고객 이메일과 같은 민감한 열을 숨깁니다.

### Amazon EMR

EMR은 클러스터 또는 서버리스에서 대규모로 Spark, Hive, Presto 등을 실행합니다. 대규모 사용자 지정 처리, 기계 학습 준비 및 프레임워크 튜닝이 필요할 때 선택합니다. 일시적(transient) 클러스터는 비용을 절감합니다.

### 시각화: Amazon Quick Suite 및 QuickSight

Amazon Quick(시험 안내서 명칭으로, 비즈니스 인텔리전스 기능은 Amazon QuickSight에서 발전함)은 Athena, Redshift, S3, RDS 등의 데이터를 사용하여 대시보드, 임베디드 분석 및 자연어 쿼리를 제공합니다. **SPICE**는 빠른 대시보드를 위한 인메모리 엔진입니다. 행 수준 보안(Row-level security)은 각 뷰어가 보는 데이터를 제한합니다. 시험 준비 시 문서에서 최신 명칭과 기능을 확인하십시오.

### 서비스 선택

| 요구 사항 | 서비스 |
|---|---|
| 카탈로그 및 서버리스 ETL | Glue |
| S3에 대한 임시 SQL | Athena |
| 무겁고 반복적인 BI 쿼리, 조인, 다수 사용자 | Redshift |
| 대규모 사용자 지정 Spark, Hive, Presto | EMR |
| 데이터 레이크에 대한 중앙 권한 관리 | Lake Formation |
| 대시보드 및 보고서 | Quick (QuickSight) |
| 검색 및 로그 분석 | OpenSearch Service |

## 실무 작동 방식

소매 체인을 위한 설계입니다.

1. SSE-KMS 암호화 및 퍼블릭 액세스 차단을 적용하여 Firehose, DMS 및 DataSync를 통해 `s3://retail-lake/raw/sales/`에 원시 CSV를 적재합니다.
2. Glue 크롤러를 실행하여 원시 테이블을 등록한 다음, CSV를 `curated/sales/`에 파티셔닝된 Parquet로 변환하는 Glue ETL 작업을 실행합니다.
3. Lake Formation에 S3 위치를 등록합니다. 재무 그룹에는 재무 테이블에 대한 액세스 권한을 부여하고, 마케팅 팀에는 `email` 열을 제외하는 데이터 필터를 제공합니다.
4. 분석가들은 쿼리당 스캔 제한이 설정된 작업 그룹을 통해 Athena로 쿼리합니다. 임원용 대시보드는 Quick을 통해 Athena 또는 Redshift Spectrum에 연결합니다.
5. S3 수명 주기 규칙을 사용하여 90일 후 원시 데이터를 더 저렴한 클래스로 이동합니다.

Athena로 형식을 변환하는 CTAS 쿼리입니다.

```sql
CREATE TABLE curated.sales
WITH (format = 'PARQUET', external_location = 's3://retail-lake/curated/sales/',
      partitioned_by = ARRAY['year','month'], write_compression = 'SNAPPY') AS
SELECT order_id, store_id, amount, email, year, month
FROM raw.sales_csv;
```

비용 확인: 1TB의 CSV에 대한 쿼리는 1TB를 스캔합니다. Parquet로 변환하고 12개월 중 1개월에 대해 20개 열 중 3개만 선택하면 스캔량이 그 1%보다 훨씬 줄어들 수 있습니다.

```bash
aws lakeformation grant-permissions --principal DataLakePrincipalIdentifier=arn:aws:iam::111122223333:role/finance \
  --permissions SELECT --resource '{"Table":{"DatabaseName":"curated","Name":"sales"}}'
```

## 흔한 실수

- **데이터를 CSV로 방치함.** 압축되고 파티셔닝된 Parquet로 변환합니다.
- **과도한 파티셔닝.** 수백만 개의 작은 파티션은 쿼리를 느리게 만듭니다. 쿼리가 필터링하는 열을 기준으로 파티셔닝합니다.
- **팀별 버킷 정책으로 액세스 관리.** 열 및 행 제어를 위해 Lake Formation을 사용합니다.
- **매 쿼리마다 거대한 버킷에서 크롤러 실행.** 일정을 설정하고 적합한 경우 파티션 프로젝션을 사용합니다.
- **드문 쿼리에 Redshift 사용.** Athena는 유휴 상태에서 비용이 들지 않습니다.
- **레이크 보안 설정 누락.** 암호화하고, 퍼블릭 액세스를 차단하며, 액세스를 로깅하고 최소 권한을 적용합니다.

## 시험 핵심 포인트

- S3, Glue Data Catalog, Lake Formation 및 Athena로 데이터 레이크를 구축합니다.
- Glue 또는 Athena CTAS를 사용하여 CSV에서 Parquet로 변환하는 등 데이터 형식을 변환합니다.
- 작업에 맞게 Athena, Redshift, EMR 또는 Glue를 선택합니다.
- 열 및 행 수준 권한으로 레이크를 보호합니다.
- 시각화 방식을 선택하고 행 수준 보안으로 보호합니다.

## 요약

- 데이터 레이크는 작업별 개별 서비스와 함께 원시 데이터 및 큐레이션된 데이터를 S3에 보관합니다.
- 열 지향 압축 형식과 파티션은 쿼리 비용과 시간을 줄여 줍니다.
- Glue는 카탈로그 작성 및 변환을 수행합니다. Athena는 서버리스로 S3를 쿼리합니다. Redshift는 무거운 BI를 처리합니다.
- Lake Formation은 세분화된 권한을 중앙 집중화합니다.
- EMR은 대규모 사용자 지정 처리를 수행합니다.
- Quick(QuickSight)은 뷰어에 대한 행 수준 보안과 함께 대시보드를 제공합니다.
