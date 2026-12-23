---
id: saa-l-3.5b
exam: saa-c03
exam_version: "exam guide revision 1.1 (2026-10-29)"
objective_ids: [saa-3.5]
lang: ko
title: "데이터 레이크, 변환 및 분석: S3, Glue, Lake Formation, Athena, EMR 및 AWS Quick Sight"
summary: "Athena에서 테스트 데이터셋을 변환하고 쿼리 결과를 비교하며 분석 사용자가 읽을 수 있는 데이터를 확인합니다."
origin: ai-draft
sources:
  - url: https://docs.aws.amazon.com/lake-formation/latest/dg/what-is-lake-formation.html
    title: "What is AWS Lake Formation?"
    checked: 2026-12-23
    expect: ["fine-grained access", "data catalog"]
  - url: https://docs.aws.amazon.com/athena/latest/ug/what-is.html
    title: "What is Amazon Athena?"
    checked: 2026-12-23
    expect: ["standard sql", "amazon s3"]
  - url: https://docs.aws.amazon.com/athena/latest/ug/ctas-examples.html
    title: "Examples of Athena CTAS queries"
    checked: 2026-12-23
    expect: ["parquet", "write_compression"]
  - url: https://docs.aws.amazon.com/athena/latest/ug/ctas-considerations-limitations.html
    title: "Considerations and limitations for Athena CTAS queries"
    checked: 2026-12-23
    expect: ["external_location", "workgroup"]
  - url: https://docs.aws.amazon.com/glue/latest/dg/catalog-and-crawler.html
    title: "Data discovery and cataloging in AWS Glue"
    checked: 2026-12-23
    expect: ["data catalog", "metadata"]
  - url: https://docs.aws.amazon.com/redshift/latest/mgmt/welcome.html
    title: "What is Amazon Redshift?"
    checked: 2026-12-23
    expect: ["data warehouse", "serverless"]
  - url: https://docs.aws.amazon.com/emr/latest/EMR-Serverless-UserGuide/emr-serverless.html
    title: "What is Amazon EMR Serverless?"
    checked: 2026-12-23
    expect: ["spark", "hive"]
  - url: https://docs.aws.amazon.com/quick/latest/userguide/what-is.html
    title: "What is AWS Quick?"
    checked: 2026-12-23
    expect: ["aws quick sight", "business intelligence"]
review:
  expert: { by: "", date: "" }
  second: { by: "", date: "" }
status: draft
---
:::brief 마케팅 팀은 고객 이메일 없이 판매 합계가 필요합니다
소매업체는 매장 및 웹 거래를 S3에 저장합니다. 분석가는 일일 dashboard를 만들기 위해 1년치 CSV 파일을 검색합니다. 마케팅 팀은 매장별 합계를 필요로 합니다. 재무 팀은 조정을 위해 거래 상세 정보가 필요합니다. 변경 티켓은 검색되는 데이터를 줄이고 원본 import를 보존하며, 공유 데이터 경로에서 마케팅이 불필요한 고객 상세 정보를 읽을 수 없음을 입증하도록 요구합니다.
:::

## 보존할 입력과 분석 출력을 정의합니다

수신된 그대로의 파일은 raw S3 위치에 저장합니다. 표준화된 레코드를 위한 curated 위치와 집계 또는 제한된 view를 위한 별도 consumption 계층을 추가합니다. raw 사본은 schema 문제 또는 변환 실패 후 데이터를 재처리할 수 있게 합니다. 적절한 사람과 job만 사용하도록 접근을 제한합니다. 원본 schema, 위치 및 partition을 AWS Glue Data Catalog에 등록합니다. crawler가 정의를 추론할 수 있지만 팀은 예상 타입으로 schema 변경을 테스트해야 합니다. 예를 들어 앞자리 0이 포함된 식별자가 숫자로 잘못 추론될 수 있습니다. 대표값이 변환 후에도 유지되는지 확인합니다.

Parquet 같은 columnar 형식은 값을 열별로 묶습니다. 형식과 저장 layout에 따라 일부 열만 사용하는 쿼리는 row-oriented CSV보다 적은 데이터를 읽을 수 있습니다. 날짜별 partition을 사용하면 쿼리에서 partition key를 필터링할 때 다른 날짜 데이터를 건너뛸 수 있습니다. 1년 전체를 요청하는 쿼리는 더 넓은 범위를 읽어야 합니다. 거래마다 파일 하나를 만들지 않습니다. 매우 작은 객체가 너무 많으면 계획과 파일 접근 overhead가 늘 수 있습니다. 현실적인 파일 크기와 일반적인 query predicate로 성능을 측정합니다.

| 분석 작업 | AWS 옵션 | 확인할 내용 |
|---|---|---|
| S3 파일을 catalog하고 반복 가능한 변환 생성 | AWS Glue Data Catalog와 AWS Glue jobs | schema, partition 등록, job 결과, 출력 검증 |
| S3 데이터에 직접 가끔 SQL 실행 | Amazon Athena | 검색 바이트, partition filter, workgroup, 쿼리 결과 |
| 반복되고 동시 실행되는 분석 보고서 | Amazon Redshift 또는 Redshift Serverless | 쿼리 성능, workload 동시성, 선택 구성의 비용 |
| 맞춤형 Spark 또는 Hive 변환 | Amazon EMR 또는 EMR Serverless | 지원 runtime, 리소스 사용량, 출력 정확성 |
| catalog된 lake 데이터 접근 제어 | 지원되는 경우 AWS Lake Formation | 각 identity, 열, 행 및 underlying S3 위치의 접근 |
| 분석 dashboard 표시 | AWS Quick Sight | dataset 권한, viewer 접근, 새로 고침 시각 |

## 공급업체 Athena CTAS 형식 예제를 적용합니다

Athena 가이드의 [CTAS 형식 및 압축 예제](https://docs.aws.amazon.com/athena/latest/ug/ctas-examples.html)는 파생 테이블을 Snappy 압축의 Parquet으로 기록합니다. 이 예제는 가상의 raw 판매 테이블에서 하루를 선택하고 교육용 export를 위해 데이터 일부를 투영합니다. 원본 schema는 문자열 partition 열 `sale_day`와 decimal `gross_amount`를 사용합니다. training database `curated`와 raw 테이블 `raw.sales_csv`가 쿼리 실행 전에 있어야 합니다. 실제 sandbox에서 적절한 권한을 가진 Athena workgroup과 test identity를 사용합니다. 이 명령은 새 catalog 테이블을 만들고 파생 데이터를 S3에 기록합니다.

```sql
CREATE TABLE curated.sales_day_training
WITH (
  format = 'PARQUET',
  write_compression = 'SNAPPY'
) AS
SELECT order_id, store_id, gross_amount, sale_day
FROM raw.sales_csv
WHERE sale_day = '2026-12-22';
```

예제는 query result 위치를 강제하는 workgroup을 전제로 `external_location`을 생략합니다. Athena는 설정된 query result 위치를 바탕으로 새 테이블 위치를 정합니다. workgroup에서 호출자가 CTAS 대상을 지정할 수 있다면 빈 prefix를 사용합니다. Athena는 기존 `external_location`에 데이터가 있으면 이를 덮어쓰지 않습니다. 작업 실패 시 파일이 남을 수 있으므로 대상을 검토하거나 전용 테이블과 정리된 경로로 다시 시도합니다. output을 raw 파일과 분리하고 query result 위치 자체가 팀의 접근 및 보존 규칙을 따르는지 확인합니다.

같은 필터로 count와 gross total을 비교합니다. 값이 0인 주문과 수정된 거래가 포함된, 입력을 아는 fixture를 사용합니다. 비교에서 decimal 값이 정확한지 검증합니다. 다음 SELECT 문은 읽기 전용이며 CTAS 성공 후 적용할 수 있습니다.

```sql
SELECT COUNT(*) AS order_count, SUM(gross_amount) AS gross_total
FROM raw.sales_csv WHERE sale_day = '2026-12-22';

SELECT COUNT(*) AS order_count, SUM(gross_amount) AS gross_total
FROM curated.sales_day_training;
```

형식 변환 전후에 동등한 쿼리에서 Athena가 검색한 바이트와 경과 시간을 기록합니다. 1년치 raw 검색과 하루치 curated 쿼리만을 비교해 형식 개선의 유일한 증거로 삼지 않습니다. 먼저 동일한 데이터 필터와 열 projection을 비교한 다음 partition 제거의 추가 효과를 측정합니다. dashboard가 사전 집계된 판매 합계를 읽으면 쿼리 작업량과 보고된 데이터의 최신성이 모두 달라집니다. aggregate가 갱신되는 시점과 처리 cutoff 이후 입력이 도착했을 때의 동작을 기록합니다.

훈련 fixture에 매장 S-05의 거래 두 건이 있으며 합계는 125.00, 세 번째 거래는 0.00으로 수정되었고, 매장 S-09 거래 한 건이 있다고 가정합니다. 두 매장을 합친 총계는 거래 하나가 잘못된 매장에 있어도 맞아 보일 수 있습니다. 매장별 count 및 decimal 합계를 비교하고 알려진 주문 ID 하나와 schema 변경 기록을 확인합니다. 원본 파일이 하나 빠졌다면 변환 오류와 별도로 그 차이를 기록합니다. 이렇게 하면 분석가가 보고서를 게시할지 누락된 데이터를 기다릴지 재현 가능한 방식으로 결정할 수 있습니다.

## 데이터를 읽을 수 있는 위치에 접근 제어를 적용합니다

Lake Formation은 Glue Data Catalog 메타데이터를 사용해 지원되는 서비스 및 접근 경로에 세분화된 권한을 적용할 수 있습니다. 필요한 경우 원본을 등록하고 필요한 테이블, 열 또는 data filter 권한만 부여합니다. 기존 IAM 기반 구성을 전환하는 중이라면 hybrid access mode를 확인합니다. raw S3 위치와 Athena query result bucket 권한도 검토해야 합니다. 그렇지 않으면 사용자가 의도한 관리형 쿼리 경로 밖에서 파일을 읽을 수 있습니다.

재무 및 마케팅 확인에는 각 팀의 실제 권한을 가진 별도 test identity를 사용합니다. 재무 identity는 필요한 거래 데이터를 쿼리할 수 있습니다. 마케팅 identity는 curated 합계를 쿼리할 수 있어야 하며 승인된 범위를 벗어난 작업을 시도하면 access denied 결과를 받아야 합니다. 거부된 raw 쿼리로 인해 test identity가 접근할 수 있는 새 output이 작성되지 않았는지 확인합니다. 합성 고객 레코드를 사용하고 보호 대상 열은 교육용 export에 포함하지 않습니다. test identity가 의미 계층에서 쿼리할 수 있는 데이터와 직접 접근 가능한 S3 prefix를 문서화합니다.

AWS Quick Sight는 AWS Quick의 business intelligence 기능입니다. 이전 자료에서는 Amazon QuickSight라는 이름을 사용합니다. dashboard에서는 선택한 공유 및 데이터 구성에 맞게 dataset과 viewer 권한을 설정하고 지원되는 접근 제어를 확인합니다. 권한이 있는 재무 viewer와 마케팅 viewer에게 표시되는 행을 비교하고 dashboard의 원본이 동일한 데이터 경계를 따르는지 확인합니다. import된 dataset을 사용한다면 원본 query 성능과 별도로 refresh 지연을 측정합니다.

분석가가 의도한 읽기 작업을 승인 기록에 남깁니다. 예를 들어 재무는 주문 ID 하나를 확인하고 일일 총액을 비교하며 마케팅은 매장별 판매 수를 비교할 수 있습니다. dashboard 갱신 시각을 Athena 실행 시간과 함께 기록합니다. 그러면 소비자는 해당 수치를 승인된 특정 데이터 snapshot에 연결할 수 있습니다.

:::exam-lens 각 서비스를 data lake 역할과 연결합니다
Glue로 데이터를 catalog하고 변환하고, Athena로 지원되는 데이터 원본에 SQL을 실행하며, 분석 workload가 필요로 할 때 Redshift를 사용합니다. Lake Formation은 지원되는 catalog 기반 데이터 경로에 권한을 적용할 수 있습니다. data lake 변경을 완료로 판단하기 전에 쿼리 비용과 접근 결과를 모두 비교합니다.
:::
