---
id: clf-l-3.7b
exam: clf-c02
lang: ko
title: "AWS의 분석 서비스: Kinesis, Glue, Athena, Redshift, EMR, Amazon Quick"
summary: "스트리밍 데이터 수집부터 카탈로그, 쿼리, 데이터 웨어하우스, 대시보드까지 이어지는 분석 흐름과, Athena, Redshift, EMR, OpenSearch 중에서 고르는 방법을 설명합니다."
---

## 시나리오

같은 보험회사는 여러 해 동안 쌓인 청구 데이터를 Amazon S3에 CSV와 Parquet 파일로 보관하고 있습니다. 개발팀 밖에서는 아무도 이 데이터를 쿼리할 수 없어서, 관리자들은 보고서 하나를 받으려고 일주일을 기다립니다. 텔레매틱스 팀은 보험에 가입한 자동차 40,000대의 장치에서 운전 데이터도 수집합니다. 차량마다 몇 초에 한 번씩 측정값이 들어오며, 팀은 위험 운전을 1분 안에 찾아내기를 원합니다. 재무팀은 지역별 청구 비용을 보여 주는 월간 대시보드를 원합니다. 분석 책임자는 이런 티켓을 받습니다. "S3 데이터를 SQL로 쿼리할 수 있게 만들고, 자동차 데이터는 실시간으로 처리하며, 데이터 센터를 사지 않고 재무팀에 대시보드를 제공하십시오."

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
