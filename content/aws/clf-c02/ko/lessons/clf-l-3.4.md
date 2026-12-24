---
id: clf-l-3.4
exam: clf-c02
exam_version: "exam guide revision 1.3 (2026-10-29), latest on the revisions page"
objective_ids: [clf-3.4]
lang: ko
title: "AWS database: RDS, Aurora, DynamoDB와 목적별 engine"
summary: "managed database, failover와 read scaling, AWS DMS migration의 차이를 익힙니다."
origin: ai-draft
sources:
  - url: https://docs.aws.amazon.com/AmazonRDS/latest/UserGuide/Welcome.html
    title: "What is Amazon RDS? (AWS documentation)"
    checked: 2026-11-24
    expect: ["relational database", "Db2"]
  - url: https://docs.aws.amazon.com/AmazonRDS/latest/AuroraUserGuide/CHAP_AuroraOverview.html
    title: "What is Amazon Aurora? (AWS documentation)"
    checked: 2026-11-24
    expect: ["MySQL", "PostgreSQL"]
  - url: https://docs.aws.amazon.com/amazondynamodb/latest/developerguide/Introduction.html
    title: "What is Amazon DynamoDB? (AWS documentation)"
    checked: 2026-11-24
    expect: ["serverless", "NoSQL"]
  - url: https://docs.aws.amazon.com/AmazonElastiCache/latest/dg/WhatIs.html
    title: "What is Amazon ElastiCache? (AWS documentation)"
    checked: 2026-11-24
    expect: ["cache", "Valkey"]
  - url: https://docs.aws.amazon.com/neptune/latest/userguide/intro.html
    title: "What Is Amazon Neptune? (AWS documentation)"
    checked: 2026-11-24
    expect: ["graph"]
  - url: https://docs.aws.amazon.com/documentdb/latest/developerguide/what-is.html
    title: "What is Amazon DocumentDB? (AWS documentation)"
    checked: 2026-11-24
    expect: ["MongoDB"]
  - url: https://docs.aws.amazon.com/dms/latest/userguide/Welcome.html
    title: "What is AWS Database Migration Service? (AWS documentation)"
    checked: 2026-11-24
    expect: ["migrate"]
  - url: https://docs.aws.amazon.com/AmazonRDS/latest/UserGuide/Concepts.MultiAZSingleStandby.html
    title: "Multi-AZ DB instance deployments for Amazon RDS (AWS documentation)"
    checked: 2026-12-24
    expect: ["standby DB instance", "can't use a standby replica to serve read traffic"]
  - url: https://docs.aws.amazon.com/cli/latest/reference/rds/describe-db-instances.html
    title: "describe-db-instances (AWS CLI Command Reference)"
    checked: 2026-12-24
    expect: ["Describes provisioned RDS instances", "DBInstanceIdentifier"]
review:
  expert: { by: "", date: "" }
  second: { by: "", date: "" }
status: draft
---

:::brief 여행 예약 database 현대화
여행 platform은 Oracle 유지보수에 분기마다 이틀을 쓰고 지난해 drive 장애로 6시간 중단됐습니다. flash-sale cart는 단일 자릿수 ms 응답이 필요하고 fraud team은 연결된 card/device를 분석합니다. workload에 맞는 관리형 database와 AWS DMS를 선택합니다.
:::

여행 예약 회사는 자체 데이터센터의 서버 두 대에서 Oracle을 운영합니다. 데이터베이스 팀은 분기마다 이틀을 패치와 백업 확인에 씁니다. 작년에는 디스크 하나가 고장 나서 여섯 시간 동안 서비스가 중단되었습니다. 새 모바일 앱에는 플래시 세일 중에도 규모와 관계없이 몇 밀리초 안에 응답하는 장바구니 저장소가 필요합니다. 부정 거래 탐지팀은 카드, 기기, 주소를 공유하는 연결된 계정 묶음을 찾고자 합니다. 데이터 책임자는 이런 티켓을 받습니다. "각 요구에 맞는 데이터베이스를 제안하고, Oracle을 한 시간 미만의 다운타임으로 옮기는 방법을 마련하십시오."

## 알아야 할 핵심 내용

### 직접 관리 또는 관리형

AWS에서 데이터베이스를 운영하는 방법은 두 가지입니다.

| 방식 | 여러분이 관리하는 대상 | AWS가 관리하는 대상 | 선택할 때 |
|---|---|---|---|
| **Amazon EC2의 데이터베이스** | 엔진 설치, 패치, 백업, 복제, 장애 조치, OS | 하드웨어, 하이퍼바이저 | 특이한 엔진이나 버전이 필요하거나 OS 수준 접근이 필요할 때 |
| **관리형 데이터베이스 서비스** | 선택한 스키마, 데이터, 사용자, 튜닝, 설정 | 프로비저닝, 패치, 백업, 장애 조치, 하드웨어 | 대부분의 워크로드에서 반복 작업을 없애고 싶을 때 |

분기마다 치르는 패치와 백업 주말은 관리형 서비스가 없애 주는 종류의 작업입니다.

### 관계형 데이터베이스: Amazon RDS

**관계형 데이터베이스**는 데이터를 행과 열로 이루어진 테이블에 저장하고, 관계를 강제하며, SQL로 조회합니다. **Amazon Relational Database Service(Amazon RDS)**는 관계형 엔진을 관리형 서비스로 실행합니다. 지원되는 엔진에는 MySQL, PostgreSQL, MariaDB, Oracle, Microsoft SQL Server, IBM Db2가 있습니다. RDS는 다음을 처리합니다.

- 특정 시점 복구를 지원하는 **자동 백업**과 수동 스냅샷.
- 여러분이 고른 유지 관리 기간 안에서 진행되는 **패치**.
- 다른 가용 영역에 대기 인스턴스를 두고 자동으로 장애 조치하는 **다중 AZ 배포**.
- 읽기 트래픽을 처리하고 기본 인스턴스의 부담을 덜어 주는 **읽기 복제본**.

### Amazon Aurora

**Amazon Aurora**는 AWS가 클라우드용으로 만든 관계형 데이터베이스 엔진이며 **MySQL**과 **PostgreSQL**과 호환됩니다. 스토리지 계층은 여러 가용 영역에 분산되어 있고 자동으로 커집니다. **Aurora Serverless**는 수요에 따라 용량을 조정합니다. RDS의 일반 엔진보다 높은 성능과 가용성을 원하면서 MySQL이나 PostgreSQL 호환성도 필요하다면 Aurora를 선택하십시오.

### NoSQL: Amazon DynamoDB

**NoSQL** 데이터베이스는 키-값 쌍이나 문서 같은 유연한 형식으로 데이터를 저장하며, 수평으로 확장합니다. **Amazon DynamoDB**는 키-값과 문서 데이터를 위한 **서버리스 NoSQL** 데이터베이스입니다. 테이블을 만들고 기본 키를 고르면 되며, 서버나 인스턴스 크기가 없습니다. 규모와 관계없이 한 자릿수 밀리초 성능을 제공합니다. **온디맨드** 용량은 요청 단위로 요금이 부과되며, **글로벌 테이블**은 데이터를 여러 리전에 복제합니다. 장바구니는 DynamoDB에 적합합니다.

### 목적별 데이터베이스

| 요구 | 서비스 | 참고 |
|---|---|---|
| 인메모리 캐시, 세션 저장소 | **Amazon ElastiCache** | Valkey, Redis OSS 또는 Memcached. 데이터베이스 앞에서 마이크로초 단위로 읽기 |
| 내구성 있는 인메모리 데이터베이스 | **Amazon MemoryDB** | Valkey와 Redis OSS 호환. 내구성 제공 |
| 그래프 관계 | **Amazon Neptune** | 부정 거래 묶음, 소셜 네트워크, 추천 그래프 |
| MongoDB 호환 JSON 문서 | **Amazon DocumentDB** | MongoDB 드라이버를 사용하는 문서 워크로드 |
| 분석용 데이터 웨어하우스 | **Amazon Redshift** | 대규모 분석 쿼리. 분석 강의에서 다룹니다 |

### 관계형 또는 NoSQL

| 질문 | 관계형(RDS, Aurora) | NoSQL(DynamoDB) |
|---|---|---|
| 데이터 형태 | 고정된 스키마, 연관된 테이블 | 유연한 항목, 키 기반 접근 |
| 쿼리 | 복잡한 조인과 즉석 SQL | 키로 알려진 접근 패턴 |
| 확장 | 주로 수직 확장, 읽기 복제본 추가 | 수평 확장, 사실상 제한 없음 |
| 일반적인 용도 | 주문, 회계, ERP | 장바구니, 세션, 사용자 프로필, 게임 상태 |

### 데이터베이스 마이그레이션: AWS DMS

**AWS Database Migration Service(AWS DMS)**는 원본 데이터베이스에서 AWS의 대상 데이터베이스로 데이터를 옮깁니다. 이동하는 동안 원본은 계속 사용할 수 있고, DMS는 전환할 때까지 변경 사항을 계속 복제하므로 다운타임을 짧게 유지합니다. DMS는 **동종** 마이그레이션(Oracle에서 Oracle로)과 **이종** 마이그레이션(Oracle에서 Aurora PostgreSQL로)을 지원합니다. 이종 이동에서는 **AWS Schema Conversion Tool**과 DMS 스키마 변환이 스키마와 코드 객체를 변환합니다.

## AWS DMS로 중단 시간을 줄이기

DMS는 source가 online 상태로 write를 받는 동안 full load와 CDC를 수행할 수 있습니다. 아래 명령은 training DB instance 설정만 읽는 CLI 예시이며 변경을 수행하지 않습니다.

```bash
# Read the verified configuration of one training DB instance. This is a read-only request.
aws rds describe-db-instances \
  --db-instance-identifier ledger-train \
  --query 'DBInstances[0].{Status:DBInstanceStatus,MultiAZ:MultiAZ,Endpoint:Endpoint.Address,Public:PubliclyAccessible}' \
  --region eu-west-1 \
  --output json
```

```json
{
  "Status": "available",
  "MultiAZ": true,
  "Endpoint": "ledger-train.abcexample.eu-west-1.rds.amazonaws.com",
  "Public": false
}
```

## failover 보호와 read capacity를 구분하기

일반적인 RDS Multi-AZ DB instance는 다른 AZ에 synchronous standby를 두어 managed failover를 지원하지만 standby는 reporting read endpoint가 아닙니다. Read Replica는 asynchronous replication으로 read-only query를 처리하므로 writer 부하를 줄일 수 있지만 lag가 생길 수 있습니다. Multi-AZ DB cluster는 writer와 두 reader를 가진 별도 deployment type입니다. query latency, connection limit, index와 consistency 요구를 확인한 뒤 선택합니다. fixture의 available/MultiAZ/Public 값은 구성 snapshot일 뿐 실제 failover나 복구 시간을 입증하지 않습니다.

## engine migration을 변경 계획으로 다루기

engine 변경이 있는 Oracle-to-Aurora PostgreSQL 이동은 schema conversion 및 application 검증이 필요합니다. row count, CDC lag, 대표 query, test write와 recovery owner를 확인하고 write-freeze window를 합의합니다. 수락에 실패하면 source를 authoritative로 유지하고 혼합 write를 피합니다. DNS를 되돌리는 것만으로 안전한 rollback이 보장되지 않습니다.

## 실무 작동 방식

데이터 책임자는 제안서를 작성합니다.

```text
요구                          서비스                        이유
예약 데이터베이스 (Oracle)    Amazon RDS for Oracle,        같은 엔진, 패치와
                              Multi-AZ                      백업 처리, 두 번째 AZ에 대기 인스턴스
장바구니                      Amazon DynamoDB, on-demand    규모와 관계없이 밀리초 응답,
                                                            서버 없음, 요청당 과금
세션 및 검색 캐시             Amazon ElastiCache (Valkey)   자주 쓰는 데이터를 마이크로초 단위로 읽기
부정 거래 묶음                Amazon Neptune                공유 카드, 기기, 주소를 대상으로
                                                            그래프 쿼리 실행
이전                          AWS DMS, 전체 로드 후        원본은 계속 가동, 짧은 변경 기간에
                              지속 복제                     전환
```

### Oracle 전환 계획

1. 다중 AZ, 백업 보존 기간, 예약이 몰리는 시간을 피한 유지 관리 기간을 설정하여 RDS for Oracle 인스턴스를 만듭니다.
2. DMS 복제 인스턴스, 원본과 대상 엔드포인트, **전체 로드와 변경 데이터 캡처**를 포함한 작업을 만듭니다.
3. 예약이 예전 서버에서 계속 처리되는 동안 전체 로드를 끝냅니다. 그 다음 DMS가 지속적인 변경 사항을 적용합니다.
4. 변경 기간에는 원본에 대한 쓰기를 멈추고, DMS가 마지막 변경 사항을 적용하게 한 뒤, 애플리케이션을 RDS 엔드포인트로 바꾸고 테스트합니다.
5. 대비책으로 기존 서버를 일주일 동안 읽기 전용으로 유지합니다.

### 팀이 여전히 결정해야 하는 설정

```text
aws rds create-db-instance --db-instance-identifier bookings-prod --engine oracle-se2 --db-instance-class db.m6i.xlarge --allocated-storage 500 --multi-az --backup-retention-period 14 --storage-encrypted --master-username admin --manage-master-user-password
```

이 명령은 관리형 서비스도 여러분이 결정해야 하는 항목을 보여 줍니다. 엔진, 크기, 스토리지, 다중 AZ, 백업 보존 기간, 암호화입니다. 마스터 비밀번호는 명령줄이 아니라 AWS Secrets Manager에 저장됩니다.

## 흔한 실수

- **직원 시간을 계산하지 않고 비용을 아끼려고 EC2에서 데이터베이스를 실행하는 것.** 패치, 백업, 장애 조치는 실제 작업이며, RDS가 이를 대신합니다.
- **다중 AZ와 읽기 복제본을 혼동하는 것.** 다중 AZ는 자동 장애 조치를 갖춘 가용성을 위한 기능입니다. 읽기 복제본은 읽기를 확장하기 위한 기능입니다.
- **복잡한 조인과 즉석 보고서에 DynamoDB를 고르는 것.** NoSQL은 알려진 접근 패턴에 맞고, 관계형은 복잡한 쿼리에 맞습니다.
- **Aurora를 별도의 SQL 방언으로 생각하는 것.** Aurora는 MySQL, PostgreSQL과 호환됩니다.
- **ElastiCache를 기준 데이터 저장소로 취급하는 것.** ElastiCache는 캐시입니다. 권위 있는 데이터는 데이터베이스에 두십시오.

## 시험 핵심 포인트

- EC2의 데이터베이스와 관리형 데이터베이스 서비스의 차이를 설명합니다.
- 관계형 요구에는 RDS 또는 Aurora를, 서버리스 NoSQL 요구에는 DynamoDB를 고릅니다.
- 목적별 요구를 ElastiCache, MemoryDB, Neptune, DocumentDB와 짝지을 수 있습니다.
- 다중 AZ와 읽기 복제본이 각각 무엇을 제공하는지 압니다.
- 최소한의 다운타임으로 데이터베이스를 옮길 때, 엔진 간 이동을 포함하여 AWS DMS를 알아봅니다.

## 요약

- 관리형 데이터베이스는 프로비저닝, 패치, 백업, 장애 조치 작업을 팀에서 덜어 줍니다.
- RDS는 MySQL, PostgreSQL, MariaDB, Oracle, SQL Server, Db2를 실행합니다. Aurora는 MySQL과 PostgreSQL 호환의 AWS 엔진입니다.
- DynamoDB는 규모와 관계없이 한 자릿수 밀리초 성능을 제공하는 서버리스 NoSQL입니다.
- ElastiCache는 캐시를 담당하고, Neptune은 그래프를, DocumentDB는 MongoDB 호환 문서를 담당합니다.
- AWS DMS는 원본이 계속 동작하는 동안 데이터베이스를 옮깁니다.

:::predict 확인 전 예측: Amazon RDS 애플리케이션에 AZ 장애 시 자동 failover가 필요하고, primary DB를 과부하시키지 않도록 읽기 전용 보고 query가 5배 늘 때 추가 처리 용량이 필요합니다. 서로 다른 두 요구에 맞는 RDS 기능은 무엇인가요?
RDS Multi-AZ는 다른 Availability Zone의 synchronous standby를 사용해 고가용성과 automatic failover를 제공합니다. RDS Read Replicas는 read-heavy traffic을 비동기적으로 분산하고 확장합니다.
:::
:::warning Database 시험 함정
- Multi-AZ는 availability/failover, Read Replicas는 읽기 확장에 사용합니다.
- Ad-hoc SQL join에는 DynamoDB보다 RDS 또는 Aurora가 적합합니다. DynamoDB는 key 기반 고확장 접근 패턴에 맞습니다.
- ElastiCache는 휘발성 cache입니다. 영속적인 Valkey/Redis 호환 메모리 database가 필요하면 MemoryDB를 검토합니다.
:::
:::exam-lens CLF-C02 Domain 3 (clf-3.4) 확인 항목
RDS는 관계형 엔진, Aurora는 cloud-native MySQL/PostgreSQL 호환, DynamoDB는 serverless NoSQL, ElastiCache는 cache, MemoryDB는 durable in-memory, Neptune은 graph, DocumentDB는 MongoDB 호환 문서 DB입니다. Multi-AZ는 failover, Read Replicas는 read scaling에 사용합니다. AWS DMS는 이기종/동종 migration을 돕고 엔진 변경 시 Schema Conversion Tool을 함께 검토합니다.
:::
