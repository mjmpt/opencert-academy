---
id: clf-l-3.7b
exam: clf-c02
exam_version: "exam guide revision 1.3 (2026-10-29), latest on the revisions page"
objective_ids: [clf-3.7]
lang: ko
title: "AWS analytics: Kinesis, Glue, Athena, Redshift, Quick Sight"
summary: "stream ingestion, catalog/ETL, S3 SQL, warehouse BI와 query metadata 조회를 학습합니다."
origin: ai-draft
sources:
  - url: https://docs.aws.amazon.com/aws-certification/latest/cloud-practitioner-02/cloud-practitioner-02-domain3.html
    title: "CLF-C02 exam guide, Domain 3: Cloud Technology and Services"
    checked: 2026-12-24
    expect: ["amazon athena, amazon kinesis, aws glue, amazon quick", "Amazon Quick"]
  - url: https://docs.aws.amazon.com/athena/latest/ug/what-is.html
    title: "What is Amazon Athena? (AWS documentation)"
    checked: 2026-12-24
    expect: ["SQL", "Amazon S3"]
  - url: https://docs.aws.amazon.com/glue/latest/dg/what-is-glue.html
    title: "What is AWS Glue? (AWS documentation)"
    checked: 2026-12-24
    expect: ["ETL"]
  - url: https://docs.aws.amazon.com/streams/latest/dev/introduction.html
    title: "What is Amazon Kinesis Data Streams? (AWS documentation)"
    checked: 2026-12-24
    expect: ["real time"]
  - url: https://docs.aws.amazon.com/quick/latest/userguide/what-is.html
    title: "What is AWS Quick? (AWS documentation)"
    checked: 2026-12-24
    expect: ["AWS Quick Sight", "business intelligence", "QuickSight APIs"]
  - url: https://docs.aws.amazon.com/cli/latest/reference/athena/get-query-execution.html
    title: "get-query-execution (AWS CLI Command Reference)"
    checked: 2026-12-24
    expect: ["query-execution-id"]
review:
  expert: { by: "", date: "" }
  second: { by: "", date: "" }
status: draft
---

:::brief 연구 데이터 분석 경로
연구실은 S3에 쌓인 Parquet 자료를 가끔 SQL로 분석하고, 재무팀은 수십 TB warehouse에 매일 여러 동시 dashboard query를 실행합니다. 데이터팀은 streaming, catalog/ETL, serverless SQL, warehouse와 visualization을 맞는 순서로 연결하고 쿼리 비용 근거를 남겨야 합니다.
:::

## 알아야 할 핵심 내용

### 분석 흐름

대부분의 분석 설계는 같은 단계를 따릅니다. 각 AWS 서비스는 그중 한두 단계를 담당합니다.

| 단계 | 질문 | 서비스 |
|---|---|---|
| **수집** | 데이터는 배치로 들어오나, 스트림으로 들어오나? | Amazon Kinesis, Amazon Data Firehose, AWS DataSync |
| **저장** | 데이터는 어디에 있나? | Amazon S3(데이터 레이크), Amazon Redshift |
| **카탈로그화와 변환** | 데이터에 무엇이 있고, 어떻게 정리하나? | AWS Glue |
| **쿼리와 처리** | 데이터에 어떻게 질문하나? | Amazon Athena, Amazon Redshift, Amazon EMR, Amazon OpenSearch Service |
| **시각화** | 사람들은 답을 어떻게 보나? | Amazon Quick |

### Amazon Kinesis

**Amazon Kinesis Data Streams**는 대량의 데이터 레코드 스트림을 실시간으로 수집하고 처리합니다. 자동차 장치 같은 생산자가 스트림에 레코드를 기록합니다. Lambda 함수나 분석 애플리케이션 같은 소비자는 몇 초 안에 이를 읽고 조치합니다. **Amazon Data Firehose**(이전 이름은 Kinesis Data Firehose)는 설정을 많이 하지 않고도 스트리밍 데이터를 S3, Redshift, OpenSearch 같은 대상에 적재합니다. 데이터를 몇 시간 뒤가 아니라 도착하는 순간 처리해야 할 때 Kinesis를 사용하십시오.

### AWS Glue

**AWS Glue**는 서버리스 데이터 통합 서비스입니다. 구성 요소는 다음과 같습니다.

- **크롤러**는 S3와 다른 저장소의 데이터를 검사하고 스키마를 추론합니다.
- **AWS Glue Data Catalog**는 테이블 정의를 저장하므로, Athena와 Redshift 같은 다른 서비스가 파일에 무엇이 들어 있는지 알 수 있습니다.
- **ETL 작업**은 데이터를 추출하고, 변환하고, 적재합니다. 예를 들어 CSV를 Parquet로 바꾸거나 두 개의 소스를 결합합니다.

Glue는 데이터 레이크를 쓸 수 있게 만드는 첫 단계인 경우가 많습니다.

### Amazon Athena

**Amazon Athena**는 Amazon S3의 데이터에 표준 SQL을 직접 실행하는 서버리스 대화형 쿼리 서비스입니다. 데이터를 적재할 필요도 없고 관리할 서버도 없습니다. 쿼리가 스캔하는 데이터량에 따라 요금을 내므로, Parquet 같은 압축된 열 형식과 파티션을 나눈 데이터는 비용을 낮춥니다. Athena는 데이터 레이크에 대한 즉석 질문에 적합합니다.

### Amazon Redshift

**Amazon Redshift**는 관리형 페타바이트 규모의 데이터 웨어하우스입니다. 대규모 데이터 세트에 대한 복잡한 분석 쿼리에 맞게 최적화된 열 형식으로 데이터를 저장하며, 많은 사용자가 동시에 보고서를 실행할 수 있습니다. **Redshift Serverless**를 쓰면 클러스터 크기를 정할 필요가 없습니다. 성능이 중요한 정형 데이터에 대해 자주 실행되는 복잡한 보고가 필요하다면 Redshift를 선택하십시오.

### Amazon EMR과 Amazon OpenSearch Service

- **Amazon EMR**은 대규모 처리와 머신 러닝 데이터 준비를 위해 Apache Spark, Apache Hadoop 같은 빅데이터 프레임워크를 관리형 서비스로 실행합니다.
- **Amazon OpenSearch Service**는 검색과 로그 분석을 제공하며, 애플리케이션 로그와 전문 검색에 자주 쓰입니다.

### Amazon Quick

**Amazon Quick**(이전 이름은 Amazon QuickSight)은 비즈니스 인텔리전스 대시보드와 AI 기반 분석을 제공합니다. 사용자는 Athena, Redshift, S3 같은 소스에 연결하고, 시각화를 만들고, 브라우저에서 대시보드를 공유합니다. 재무팀은 SQL을 작성하지 않고도 이 서비스로 청구 비용을 볼 수 있습니다.

### 쿼리 서비스 선택

| 요구 | 선택 | 이유 |
|---|---|---|
| S3 파일에 대한 가끔의 SQL | Athena | 서버리스, 쿼리당 요금, 적재 불필요 |
| 대규모 정형 데이터에 대한 잦고 복잡한 보고 | Redshift | 분석 성능을 위해 만들어진 데이터 웨어하우스 |
| 사용자 지정 Spark 또는 Hadoop 처리 | EMR | 관리형 오픈 소스 프레임워크 |
| 검색과 로그 분석 | OpenSearch Service | 전문 검색과 로그 대시보드 |
| 몇 초 안에 데이터에 반응 | Kinesis Data Streams | 실시간 스트리밍 |

## raw event에서 dashboard까지 analytics 흐름

```oca-walkthrough
{
  "id": "clf-l-3-7b-analytics-flow",
  "mode": "flow",
  "platform": "AWS Serverless Analytics & Streaming Pipeline",
  "title": "실시간 차량 telemetry와 S3 data lake에서 SQL query와 AWS Quick Sight dashboard까지",
  "caption": "Kinesis와 Data Firehose가 실시간 stream을 S3에 넣습니다. AWS Glue가 CSV를 catalog/Parquet으로 변환하고 Athena가 S3에서 serverless SQL을 실행하며 Quick Sight가 dashboard를 표시합니다.",
  "trademark": "Original OpenCert Academy architectural diagram based on AWS documentation. Amazon Web Services and AWS are trademarks of Amazon.com, Inc. or its affiliates. OpenCert Academy is not affiliated with or endorsed by Amazon Web Services.",
  "nodes": [
    {
      "id": "kin",
      "role": "실시간 stream",
      "label": "Kinesis & Data Firehose"
    },
    {
      "id": "s3",
      "role": "Data Lake",
      "label": "Amazon S3"
    },
    {
      "id": "glue",
      "role": "catalog와 ETL",
      "label": "AWS Glue"
    },
    {
      "id": "ath",
      "role": "serverless SQL",
      "label": "Amazon Athena"
    },
    {
      "id": "qs",
      "role": "BI dashboard",
      "label": "AWS Quick Sight"
    }
  ],
  "edges": [
    {
      "from": "kin",
      "to": "s3",
      "label": "deliver stream"
    },
    {
      "from": "s3",
      "to": "glue",
      "label": "crawl & convert Parquet"
    },
    {
      "from": "glue",
      "to": "ath",
      "label": "Data Catalog tables"
    },
    {
      "from": "ath",
      "to": "qs",
      "label": "visual reports"
    }
  ],
  "steps": [
    {
      "label": "1. 실시간 stream 수집과 반응 (Kinesis + Data Firehose)",
      "note": "Amazon Kinesis Data Streams가 차량 40,000대의 실시간 측정치를 수집하고 Lambda가 급제동을 수 초 안에 표시합니다. Amazon Data Firehose는 raw stream을 Amazon S3로 계속 전달합니다.",
      "activeNodes": [
        "kin",
        "s3"
      ],
      "activeEdge": "kin->s3",
      "states": {
        "kin": "Sub-minute alerts",
        "s3": "Raw lake stored"
      },
      "badge": "데이터 도착 즉시 처리해야 하면 Kinesis 사용"
    },
    {
      "label": "2. schema 탐색 및 Parquet 변환 (AWS Glue)",
      "note": "serverless AWS Glue Crawler가 schema를 추정해 Glue Data Catalog에 넣고 야간 Glue ETL job이 큰 CSV를 압축/partition된 Parquet으로 변환합니다.",
      "activeNodes": [
        "s3",
        "glue"
      ],
      "activeEdge": "s3->glue",
      "states": {
        "glue": "CSV -> Partitioned Parquet"
      },
      "badge": "Parquet과 partitioning으로 이후 SQL scan 비용을 크게 줄임"
    },
    {
      "label": "3. Amazon S3에 SQL query 실행 (Amazon Athena)",
      "note": "Amazon Athena는 Glue Data Catalog를 사용해 S3에서 standard SQL을 실행합니다. server 관리나 data load 없이 scan한 TB에 따라 과금됩니다.",
      "activeNodes": [
        "glue",
        "ath"
      ],
      "activeEdge": "glue->ath",
      "states": {
        "ath": "Pay-per-query SQL"
      },
      "badge": "동시 BI warehouse workload가 크면 Amazon Redshift 고려"
    },
    {
      "label": "4. browser BI dashboard 공유 (AWS Quick Sight)",
      "note": "AWS Quick Sight는 Athena, Redshift, S3에 연결하여 재무 담당자가 SQL 작성이나 raw bucket 접근 없이 지역별 비용을 확인하도록 합니다.",
      "activeNodes": [
        "ath",
        "qs"
      ],
      "activeEdge": "ath->qs",
      "states": {
        "qs": "Finance dashboard live"
      },
      "badge": "Visualize answers without moving raw data into spreadsheets"
    }
  ]
}
```

## Athena 실행 정보를 query 실행 없이 확인

기존 QueryExecutionId를 읽는 command는 새 query를 실행하지 않습니다. 따라서 query scan을 발생시키지 않고 이전 실행 상태와 처리량만 확인합니다.

```bash
# Read metadata for an existing, completed training query. This does not execute SQL.
aws athena get-query-execution \
  --region us-east-1 \
  --query-execution-id 11111111-2222-3333-4444-555555555555 \
  --query 'QueryExecution.{State:Status.State,ScannedBytes:Statistics.DataScannedInBytes,OutputLocation:ResultConfiguration.OutputLocation,WorkGroup:WorkGroup}' \
  --output json
```

```sql
-- Serverless Amazon Athena query reading only the 2026 Parquet partition in S3
SELECT region, count(*) AS claims, sum(amount) AS total_cost
FROM claims
WHERE year = 2026
GROUP BY region
ORDER BY total_cost DESC;
```

Athena metadata 조회와 새 query 실행을 구분합니다. 실제 scan 비용은 query를 실행할 때 발생할 수 있으므로 workgroup와 output location을 확인합니다.

## 실무 작동 방식

분석 책임자는 설계를 그립니다.

```text
배치 경로 (청구 파일)
  S3 버킷 claims-lake/raw/          CSV 및 Parquet, 6년 보관
  Glue 크롤러                       Data Catalog에 테이블 생성
  Glue ETL 작업 (야간)              CSV를 Parquet로 변환, year/month 기준 파티션
  Athena                            분석가와 관리자를 위한 SQL
  Amazon Quick                      재무 대시보드, 매일 새로 고침

스트리밍 경로 (자동차 텔레매틱스)
  장치                              Kinesis Data Streams에 측정값 기록
  Lambda 소비자                     몇 초 안에 급제동 표시
  Amazon Data Firehose              모든 측정값을 기록용으로 S3에 전달
```

### Athena에서 첫 쿼리

크롤러가 실행되면 Data Catalog에 `claims` 테이블이 나타납니다. 분석가는 Athena 콘솔을 열고 다음을 실행합니다.

```text
SELECT region, count(*) AS claims, sum(amount) AS total_cost
FROM claims
WHERE year = 2026
GROUP BY region
ORDER BY total_cost DESC;
```

Athena는 2026 파티션만 읽으므로, 쿼리는 데이터의 일부만 스캔하고 비용도 적게 듭니다. 이제 관리자들은 같은 날 답을 받습니다.

### 첫날부터 Redshift를 쓰지 않는 이유

Redshift는 많은 사용자가 매일 실행하는 무거운 보고를 잘 처리할 것입니다. 하지만 지금 회사는 하루에 쿼리를 몇십 건 실행하므로, 쿼리당 요금을 내는 Athena가 더 저렴하고 용량 계획도 필요 없습니다. 분석 책임자는 다시 검토할 조건을 적어 둡니다. 쿼리 양이나 복잡도가 늘어 성능이 떨어지면, 정리된 데이터를 Redshift Serverless에 적재한다는 조건입니다.

### 재무 대시보드

Amazon Quick에서 재무 분석가는 Athena를 데이터 소스로 연결하고, 정리된 청구 테이블을 선택한 뒤, 지역별 비용 지도와 월간 추세선을 만듭니다. 대시보드는 재무 관리자와 공유되며, 관리자들은 원본 데이터에 접근하지 않고도 브라우저에서 이를 봅니다.

## 흔한 실수

- **S3 파일에 대한 몇 번의 즉석 쿼리에 Redshift를 쓰는 것.** 그런 용도에는 Athena가 더 단순하고 저렴합니다.
- **실시간 알림에 Athena를 쓰는 것.** Athena는 저장된 데이터를 쿼리합니다. 스트림은 도착하는 순간 Kinesis가 처리합니다.
- **Data Catalog를 잊는 것.** Athena에는 테이블 정의가 필요하며, 이는 Glue 크롤러가 만듭니다.
- **매번 원본 CSV를 스캔하는 것.** Parquet로 변환하고 파티션을 나누면 쿼리 비용과 시간이 줄어듭니다.
- **Amazon Quick을 데이터베이스로 혼동하는 것.** Amazon Quick은 소스의 데이터를 시각화하며, 웨어하우스를 대신하지 않습니다.

## 시험 핵심 포인트

- 요구를 Kinesis, Glue, Athena, Redshift, EMR, OpenSearch Service, Amazon Quick과 짝지을 수 있습니다.
- Athena가 S3 데이터에 SQL을 직접 실행하고 쿼리당 요금을 받는다는 점을 압니다.
- Glue를 서버리스 ETL과 데이터 카탈로그 서비스로 알아봅니다.
- 실시간 스트리밍(Kinesis)과 배치 분석(Athena, Redshift)을 구분합니다.
- 이전 이름이 QuickSight인 Amazon Quick을 비즈니스 인텔리전스와 대시보드 서비스로 식별합니다.

## 요약

- AWS의 분석은 수집, 저장, 카탈로그화, 쿼리, 시각화 순서로 진행됩니다.
- Kinesis는 스트리밍 데이터를 실시간으로 수집하고 처리하며, Firehose는 스트림을 저장소에 전달합니다.
- Glue는 데이터를 크롤링하고, 카탈로그화하고, 변환하며, Athena는 적재 없이 S3에 SQL을 실행합니다.
- Redshift는 무거운 분석 보고를 위한 데이터 웨어하우스이고, EMR은 Spark와 Hadoop을 실행합니다.
- Amazon Quick은 쿼리 결과를 공유 가능한 대시보드로 바꿉니다.

:::predict 확인 전 예측: 한 팀은 S3 Parquet에 주간 ad-hoc SQL 10건을 server 없이 실행하고, 다른 팀은 구조화된 50 TB warehouse에서 무겁고 동시성이 높은 BI 보고서를 매일 돌립니다. 두 팀에 맞는 AWS service는 무엇인가요?
S3에 저장된 자료를 사용량에 따라 과금하며 serverless SQL로 조회하려면 Amazon Athena, 대규모 동시 BI warehouse에는 Amazon Redshift가 적합합니다.
:::
:::warning Analytics 시험 함정
- Athena는 저장된 S3 object를 query합니다. 실시간 telemetry alert에는 Kinesis Data Streams가 더 적합합니다.
- AWS Quick은 넓은 platform 이름이며 AWS Quick Sight는 Athena, Redshift, S3 위에서 동작하는 BI visualization/dashboard service입니다.
- Glue ETL과 Parquet 변환을 생략하고 원시 CSV 전체를 반복 scan하면 지연과 TB당 query 비용이 늘 수 있습니다.
:::
:::exam-lens CLF-C02 Domain 3 (clf-3.7 Analytics) 확인 항목
Kinesis/Firehose는 stream, Glue는 ETL과 Data Catalog, Athena는 S3 serverless SQL, Redshift는 columnar data warehouse, EMR은 big-data framework, OpenSearch는 search/log analytics, Quick Sight는 BI dashboard에 사용됩니다.
:::
:::predict Athena 조회 정보 확인
월간 dashboard가 느립니다. 이전 Athena query가 완료됐는지와 scan한 데이터 크기를 확인하려면 어떤 read-only command를 사용하며, 실제 query scan 비용을 발생시키는 동작은 무엇인가요?
기존 execution ID로 `aws athena get-query-execution`을 호출하면 저장된 상태와 scan 통계를 조회합니다. SQL을 실행하지 않습니다. 새 query를 제출하거나 다시 실행해야 데이터를 처리하며 query 비용이 발생할 수 있습니다.
:::
:::warning Metadata 조회를 query 시험으로 오해하지 않기
`get-query-execution` 성공은 해당 execution record를 읽을 수 있음을 보여 줍니다. SQL을 다시 실행하거나 table의 현재 내용을 검증하지 않으며, 새 보고서의 scan byte 수도 보장하지 않습니다. Workgroup과 execution ID를 기록하고 별도 test query 전 저장 상태를 확인합니다.
:::
:::exam-lens clf-3.7 analytics service 인식
Kinesis Data Streams는 stream 수집·처리, Data Firehose는 record 전달, Glue는 catalog와 변환, Athena는 주로 S3 serverless SQL, Redshift는 data warehouse, EMR은 big-data framework, OpenSearch는 search와 운영 analytics에 사용됩니다. AWS Quick은 platform이고 Quick Sight는 BI/dashboard 기능입니다. Athena GetQueryExecution은 저장된 실행을 조회하며 SQL을 실행하지 않습니다.
:::
