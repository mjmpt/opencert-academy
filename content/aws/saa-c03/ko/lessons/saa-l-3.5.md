---
id: saa-l-3.5
exam: saa-c03
lang: ko
title: "데이터 수집 및 스트리밍: Kinesis, Firehose, MSK 및 수집 패턴"
summary: "빈도, 볼륨, 순서 및 소비자에 따라 스트리밍과 수집 서비스를 선택하고 수집 지점을 보호합니다."
---

## 시나리오

한 스마트 계량기 회사가 매분 200만 대의 디바이스에서 측정값을 수집합니다. 분석 팀은 수 초 이내에 대시보드를 확인하고, 향후 분석을 위해 모든 레코드의 사본을 S3에 저장하며, 측정값이 범위를 벗어나면 알림을 받기를 원합니다. 현재 설계는 각 측정값을 관계형 데이터베이스에 직접 기록하므로 피크 부하 시 성능이 저하됩니다. 수집 계층을 설계해야 합니다.

## 알아야 할 핵심 내용

### 수집 패턴

데이터의 빈도와 볼륨, 그리고 얼마나 빠르게 필요한지에 따라 패턴을 선택합니다.

| 패턴 | 빈도 | 예시 | 서비스 |
|---|---|---|---|
| 배치 | 주기적(시간별, 일별) | 데이터베이스 내보내기, 로그, 파일 전달 | DataSync, Transfer Family, S3 업로드, Glue, DMS |
| 마이크로 배치 또는 준실시간 | 수 초에서 수 분 | 데이터 레이크로의 클릭스트림 | Data Firehose |
| 스트리밍(실시간) | 연속적, 1초 미만 | IoT 텔레메트리, 사기 탐지, 로그 | Kinesis Data Streams, MSK |
| 변경 데이터 캡처 | 연속적 | 데이터베이스 복제 | DMS, DynamoDB Streams |

수집 보안: 생산자를 인증하고(IAM, Cognito, IoT용 X.509), KMS로 전송 중 및 저장 시 암호화하며, VPC 엔드포인트와 리소스 정책으로 엔드포인트를 제한하고, 생산자와 소비자에게 최소 권한을 적용합니다.

### Amazon Kinesis Data Streams

Kinesis Data Streams는 재처리를 위해 순서가 지정된 레코드를 수집하고 저장합니다. 스트림은 프로비저닝 모드에서 **샤드(shard)**로 구성되며, 각 샤드는 쓰기 시 초당 최대 1MB 또는 초당 1,000개의 레코드를 수락하고 읽기 시 초당 최대 2MB를 지원합니다. 온디맨드 모드는 샤드를 자동으로 확장합니다. **파티션 키**가 샤드를 결정하며, 동일한 키를 가진 레코드는 순서가 유지됩니다. 보존 기간은 기본적으로 24시간이며 최대 365일까지 연장할 수 있습니다. 소비자는 Kinesis Client Library, Lambda 이벤트 소스 매핑 또는 각 소비자에게 전용 읽기 처리량을 제공하는 **향상된 팬아웃(enhanced fan-out)**을 사용하여 읽습니다. 실시간 처리, 재처리, 여러 독립적인 소비자 및 사용자 지정 로직이 필요할 때 사용합니다.

### Amazon Data Firehose

Firehose(이전 명칭 Kinesis Data Firehose)는 완전관리형 전송 서비스입니다. 들어오는 데이터를 크기나 시간 기준으로 버퍼링하고, 선택적으로 Lambda로 변환하며, 형식(JSON에서 Parquet 또는 ORC)을 변환하고 압축하여 S3, Redshift, OpenSearch Service, Splunk, Apache Iceberg 테이블 및 HTTP 엔드포인트로 전송합니다. 관리할 샤드가 없으며 전송은 수 초에서 수 분의 버퍼를 두고 준실시간으로 이루어집니다. 스트리밍 데이터를 데이터 레이크에 적재할 때 사용합니다. 재처리나 사용자 지정 소비자는 제공하지 않습니다.

### Amazon Managed Streaming for Apache Kafka (MSK)

Amazon MSK는 Apache Kafka 클러스터(프로비저닝 또는 서버리스)를 실행합니다. 이미 Kafka API, 커넥터 및 도구를 사용하고 있거나 Kafka 시맨틱을 사용하는 매우 많은 수의 토픽과 소비자 그룹이 필요할 때 선택합니다. MSK Connect는 Kafka Connect 커넥터를 실행합니다. Kinesis는 운영이 더 간단하고 MSK는 호환성을 제공합니다.

### Amazon Managed Service for Apache Flink (관리형 Flink)

Flink는 SQL 또는 Java와 Python으로 스트림을 처리하여 윈도우 집계, 조인 및 이상 탐지를 계산합니다. Kinesis 또는 MSK에서 읽어 S3, Kinesis, OpenSearch 또는 데이터베이스에 기록합니다.

### 서비스 비교

| 요구 사항 | 선택 |
|---|---|
| 실시간 사용자 지정 처리, 재처리, 여러 소비자 | Kinesis Data Streams |
| 코드 없이 스트리밍 데이터를 S3 또는 Redshift에 적재 | Data Firehose |
| 기존 Kafka 애플리케이션 | Amazon MSK |
| 스트림에 대한 윈도우 분석 | Managed Service for Apache Flink |
| 분리된 작업 큐, 소비자 간 순서 보장 불필요 | SQS |
| 프로토콜 지원 및 규칙이 필요한 IoT 디바이스 | AWS IoT Core |

### 크기 조정 및 용량

처리량을 추정합니다. 초당 레코드 수에 레코드 크기를 곱합니다. 계량기 플릿의 경우 각각 분당 500바이트의 측정값을 보내는 200만 대의 디바이스는 초당 약 33,333개 레코드, 즉 초당 약 16.7MB입니다. 프로비저닝 모드에서 샤드당 초당 레코드 1,000개 한도를 지키려면 최소 34개 샤드가 필요합니다. 초당 1MB만 기준으로 계산하면 17개이지만 두 조건을 만족하는 큰 값을 선택합니다. 피크와 키 분포 편차를 고려합니다. 온디맨드 모드에서도 할당량과 요청이 집중되는 키를 확인하십시오. 지연 모니터링을 위해 `WriteProvisionedThroughputExceeded`와 `GetRecords.IteratorAgeMilliseconds`를 확인합니다.

## 실무 작동 방식

계량기 회사를 위한 설계입니다.

1. 디바이스는 AWS IoT Core를 통해 게시합니다. IoT 규칙은 각 측정값을 디바이스 ID를 키로 하여 Kinesis 데이터 스트림(온디맨드 모드)에 기록합니다.
2. Lambda 소비자(또는 Flink 애플리케이션)가 임계값을 평가하고 SNS에 알림을 게시합니다.
3. Data Firehose는 동일한 스트림에서(소비자로서) 읽어 5분 버퍼로 날짜별 파티션이 적용된 Parquet 파일을 S3에 전송합니다.
4. 대시보드는 Flink가 OpenSearch Service 또는 DynamoDB에 기록한 집계를 읽습니다.
5. 모든 생산자와 소비자는 최소 권한이 적용된 IAM 역할을 사용합니다. 스트림은 고객 관리형 KMS 키로 암호화됩니다. 인터페이스 VPC 엔드포인트는 소비자 트래픽을 프라이빗하게 유지합니다.

```bash
aws kinesis create-stream --stream-name meter-readings --stream-mode-details StreamMode=ON_DEMAND
aws kinesis put-record --stream-name meter-readings --partition-key device-4417 --data "$(echo -n '{"kwh":1.82}' | base64)"
```

Firehose 전송 스트림 구성 요약: 소스는 Kinesis 스트림, Glue 테이블 스키마를 사용한 Parquet으로 레코드 형식 변환, 대상 S3 접두사 `readings/year=!{timestamp:yyyy}/month=!{timestamp:MM}/`, 버퍼 128MB 또는 300초, 압축 Snappy.

수집 서비스를 선택할 때는 예상 볼륨에서의 비용도 추정합니다. Kinesis Data Streams는 샤드 또는 온디맨드 처리량 기준, Firehose는 수집 및 처리된 데이터 기준, MSK는 브로커 인스턴스와 스토리지 기준으로 요금을 부과합니다. 현실적인 데이터로 소규모 개념 증명을 진행하면 추측보다 정확한 수치를 얻을 수 있습니다.

## 흔한 실수

- **모든 이벤트를 데이터베이스에 직접 기록.** 피크를 흡수하려면 스트림이나 큐를 사용합니다.
- **부적절한 파티션 키.** 카디널리티가 낮은 키는 핫 샤드와 스로틀링을 유발합니다.
- **재처리나 사용자 지정 소비자가 필요할 때 Firehose 사용.** Data Streams를 사용합니다.
- **프로비저닝 샤드 크기 부족.** 피크와 고르지 않은 키를 고려하거나 온디맨드 모드를 사용합니다.
- **소비자 지연 무시.** 이터레이터 수명(iterator age)을 모니터링합니다. 느린 소비자는 보존 기간이 만료되면 데이터를 손실합니다.
- **수집 엔드포인트를 열린 상태로 둠.** 인증과 암호화를 요구합니다.

## 시험 핵심 포인트

- 지연 시간, 재처리 및 소비자에 따라 수집용으로 Kinesis Data Streams, Firehose, MSK 또는 SQS를 선택합니다.
- 처리량을 기반으로 스트림 크기를 조정하고 적절한 파티션 키를 선택합니다.
- 배치, 마이크로 배치, 스트리밍 중에서 수집 패턴을 선택합니다.
- IAM, KMS 및 VPC 엔드포인트로 수집을 보호합니다.
- 데이터를 데이터 레이크에 적재하고 실시간 알림을 지원하는 스트리밍 아키텍처를 설계합니다.

## 요약

- 빈도와 볼륨에 따라 수집 패턴을 선택합니다.
- Kinesis Data Streams는 여러 소비자를 위해 재처리가 가능한 순서 지정 레코드를 저장합니다.
- Firehose는 변환 및 형식 변환과 함께 스트리밍 데이터를 S3, Redshift 등으로 전송합니다.
- MSK는 관리형 Kafka를 제공합니다. Flink는 스트림을 처리합니다.
- 초당 레코드 수와 레코드 크기를 기준으로 샤드 크기를 지정하고 높은 카디널리티 키를 사용합니다.
- 생산자, 소비자 및 엔드포인트를 보호합니다.
