---
id: saa-l-3.3
exam: saa-c03
lang: ko
title: "고성능 데이터베이스 선택: 엔진, 관계형 대 비관계형 및 목적별 옵션"
summary: "데이터 모델과 액세스 패턴에 맞는 데이터베이스 유형, 서비스 및 엔진을 선택합니다."
---

## 시나리오

한 모바일 게임 회사가 세 가지 새로운 기능을 구축하고 있습니다. 플레이어 ID로 수백만 건의 조회가 이루어지며 한 자릿수 밀리초 지연 시간이 필요한 플레이어 프로필 및 인벤토리, 지속적으로 업데이트되고 모든 사용자가 읽는 순위표(leaderboard), 그리고 유지율 추세를 파악하기 위해 수십억 건의 이벤트를 조인하는 야간 보고서 작업입니다. 팀은 이 모든 작업에 하나의 거대한 MySQL 데이터베이스를 사용하자고 제안했습니다. 각 요구 사항에 맞는 데이터 스토어와 엔진을 연결해야 합니다.

## 알아야 할 핵심 내용

### 액세스 패턴에서 시작하기

데이터베이스 선택은 애플리케이션이 던지는 질문을 따릅니다. 다음 항목을 확인하십시오.

- **데이터 모델**: 관계와 조인이 있는 테이블, 문서, 키-값, 그래프, 시계열, 와이드 컬럼.
- **액세스 패턴**: 읽기 집약적 또는 쓰기 집약적, 단일 항목 조회 또는 복잡한 쿼리, OLTP(소규모 트랜잭션 다수) 또는 OLAP(대규모 분석 스캔).
- **일관성 및 트랜잭션**: 강력한 일관성, 여러 행이나 테이블에 걸친 ACID 트랜잭션.
- **규모 및 지연 시간**: 데이터 크기, 초당 요청 수, 글로벌 분산 여부.
- **운영 모델**: 관리형, 서버리스, 기존 엔진과의 호환성.

### 관계형: Amazon RDS 및 Aurora

**Amazon RDS**는 MySQL, MariaDB, PostgreSQL, Oracle Database, SQL Server 및 Db2의 프로비저닝, 패치 적용, 백업, Multi-AZ 및 읽기 전용 복제본을 관리합니다. 인스턴스 클래스와 스토리지(gp3, io2 등)를 선택할 수 있습니다. **Amazon Aurora**는 MySQL 및 PostgreSQL과 호환되는 AWS 클라우드 네이티브 관계형 엔진입니다. 세그먼트 단위로 자동 확장(지원되는 버전에서 최대 256 TiB, 엔진 버전에 따라 상한이 다름)되는 분산 클러스터 볼륨에 데이터를 저장하며, AWS에 따르면 표준 MySQL 및 PostgreSQL보다 최대 몇 배 더 높은 처리량을 제공합니다. Aurora는 빠른 복제본 승격, Aurora Replicas, Global Database, Serverless v2, 그리고 I/O 집약적 워크로드를 위한 Aurora I/O-Optimized를 추가로 제공합니다. 정형 데이터, 조인 및 트랜잭션에는 관계형 데이터베이스를 사용하십시오.

**엔진 선택**: MySQL과 PostgreSQL의 선택은 주로 기존 기술 역량과 기능의 문제입니다(PostgreSQL은 PostGIS 같은 더 풍부한 데이터 유형과 확장을 제공합니다). Oracle과 SQL Server는 애플리케이션 호환성이나 라이선스 때문에 선택합니다. **동종 마이그레이션(homogeneous migrations)**(예: Oracle에서 RDS for Oracle 같은 동일 엔진)에는 네이티브 도구나 AWS DMS를 사용합니다. **이종 마이그레이션(heterogeneous migrations)**(Oracle에서 Aurora PostgreSQL)에는 AWS Schema Conversion Tool 또는 DMS Schema Conversion과 데이터를 이동하기 위한 DMS를 함께 사용합니다.

### 비관계형: DynamoDB

DynamoDB는 자동 다중 AZ 복제를 통해 규모와 무관하게 한 자릿수 밀리초 지연 시간을 제공하는 서버리스 키-값 및 문서 데이터베이스입니다. 데이터는 **파티션 키**(및 선택적 정렬 키)로 구성됩니다. 쿼리는 키를 사용할 때 효율적입니다. 엔티티가 아니라 액세스 패턴을 중심으로 테이블을 설계하고, 카디널리티가 높은 키를 선택하여 핫 파티션(hot partitions)을 피하십시오. 주요 기능으로는 **용량 모드**(예측 불가능한 트래픽에 적합하며 요청당 과금되는 온디맨드 모드, 예측 가능한 트래픽에 적합한 Auto Scaling 포함 프로비저닝 모드), 글로벌 보조 인덱스, 로컬 보조 인덱스, **트랜잭션**, TTL, Streams, 글로벌 테이블, 마이크로초 단위 읽기를 위한 **DAX**, 특정 시점 복구가 있습니다. DynamoDB는 임시 조인과 복잡한 분석에는 적합하지 않습니다.

### 기타 목적별 데이터베이스

| 요구 사항 | 서비스 |
|---|---|
| 인메모리 캐싱, 순위표, 세션, 1밀리초 미만 지연 시간 | Amazon ElastiCache(Redis OSS 또는 Valkey, Memcached), Amazon MemoryDB(내구성 있는 Redis 호환 기본 데이터베이스) |
| 정형 데이터에 대한 분석, 데이터 웨어하우스 | Amazon Redshift(컬럼형, 대규모 병렬 처리, Redshift Serverless, S3용 Spectrum) |
| MongoDB 호환 문서 데이터베이스 | Amazon DocumentDB |
| 와이드 컬럼, Cassandra 호환 | Amazon Keyspaces |
| 그래프 관계 | Amazon Neptune |
| 시계열(IoT, 지표) | Amazon Timestream for InfluxDB. Timestream for LiveAnalytics는 기존 고객만 이용할 수 있습니다. |
| 검색 및 로그 분석 | Amazon OpenSearch Service |

### 시나리오에 맞춘 선택

- ID별 플레이어 프로필: **DynamoDB**(키-값, 확장성, 낮은 지연 시간), 필요 시 DAX 추가.
- 순위표: 메모리에서 순위를 매기고 업데이트하는 ElastiCache 또는 MemoryDB의 Redis **정렬된 집합(sorted set)**.
- 유지율 보고서: S3의 데이터를 조회하는 **Redshift** 또는 Athena. 무거운 분석 쿼리는 트랜잭션 데이터베이스에서 실행하지 않아야 합니다.
- 트랜잭션과 관계형 무결성이 필요한 결제 및 구매: **Aurora** 또는 RDS.

### 데이터베이스 용량 계획

RDS와 Aurora의 경우 인스턴스 클래스(vCPU 및 메모리), 스토리지 유형 및 IOPS를 선택하십시오. 프로비저닝된 IOPS(io2 또는 io1)는 지속적인 고부하 I/O에 적합합니다. Aurora Serverless v2는 작은 단위로 확장되는 ACU(Aurora Capacity Units)로 용량을 측정합니다. DynamoDB의 경우 용량은 읽기 및 쓰기 **용량 단위(capacity units)**(프로비저닝 모드) 또는 요청당(온디맨드 모드)으로 측정됩니다. 1 RCU는 최대 4 KB 항목에 대해 초당 1회의 강력한 일관성 읽기를 제공하며, 1 WCU는 최대 1 KB 항목에 대해 초당 1회의 쓰기를 제공합니다. 최종 일관성 읽기는 절반의 비용이 듭니다. 피크 부하와 성장을 함께 계획하고 Auto Scaling을 사용하십시오.

## 실무 작동 방식

게임 회사를 위한 설계 절차는 다음과 같습니다.

1. 파티션 키 `playerId`를 사용하고, 출시 시점에는 온디맨드 모드를 적용하며, 특정 시점 복구와 임시 항목용 TTL을 활성화한 DynamoDB 테이블 `Players`를 생성합니다.
2. 프로필 읽기가 압도적으로 많고 마이크로초 단위 지연 시간이 중요하다면 앞단에 DAX를 배치합니다.
3. 순위표를 위해 MemoryDB 또는 ElastiCache for Redis 클러스터를 생성합니다. `ZADD`와 `ZREVRANGE`를 사용합니다.
4. 유지율 분석을 위해 Amazon Data Firehose를 통해 게임 이벤트를 S3로 스트리밍하고 Redshift 또는 Athena로 쿼리합니다.
5. 결제는 Multi-AZ가 적용된 Aurora PostgreSQL에 유지하고, 트랜잭션과 일관성이 있어야 하는 보고서에는 리더 엔드포인트를 사용합니다.

```bash
aws dynamodb create-table --table-name Players \
  --attribute-definitions AttributeName=playerId,AttributeType=S \
  --key-schema AttributeName=playerId,KeyType=HASH --billing-mode PAY_PER_REQUEST
```

```text
ZADD leaderboard 4200 player:991
ZREVRANGE leaderboard 0 9 WITHSCORES
```

용량 계산 예시입니다. 강력한 일관성으로 읽는 6 KB 항목은 읽기당 2 RCU가 필요합니다(6을 4로 나눈 뒤 올림). 초당 500회 읽기라면 1,000 RCU가 필요하며, 최종 일관성 읽기를 사용하면 500 RCU가 됩니다.

## 흔한 실수

- **모든 워크로드에 하나의 데이터베이스를 사용하는 것.** 트랜잭션, 분석 및 캐싱 요구 사항은 서로 다릅니다.
- **관계형 스키마처럼 DynamoDB를 모델링하는 것.** 액세스 패턴에서 출발하십시오.
- **핫 파티션 키.** 날짜 같은 키는 쓰기를 집중시킵니다. 접미사를 추가하거나 분산되는 키를 선택하십시오.
- **OLTP 데이터베이스에서 분석을 실행하는 것.** 애플리케이션 속도가 느려집니다. Redshift, Athena 또는 복제본을 사용하십시오.
- **엔진 변경 여부를 확인하지 않고 마이그레이션 도구를 선택하는 것.** 서로 다른 엔진 간에는 스키마 변환이 필요합니다.
- **용량 계산에서 항목 크기를 무시하는 것.** 항목이 크면 필요한 용량 단위가 배로 늘어납니다.

## 시험 핵심 포인트

- RDS, Aurora, DynamoDB, ElastiCache, Redshift 및 기타 목적별 데이터베이스 중에서 선택하십시오.
- MySQL 대 PostgreSQL 비교, 동종 마이그레이션 대 이종 마이그레이션을 포함해 데이터베이스 엔진을 결정하십시오.
- 인스턴스 클래스, 프로비저닝된 IOPS, DynamoDB 용량 모드 및 용량 단위로 용량을 계획하십시오.
- 읽기 중심, 쓰기 중심, 키-값, 분석 등 데이터 액세스 패턴을 파악하십시오.
- 변동이 심한 부하에 적합한 서버리스 데이터베이스 옵션을 선택하십시오.

## 요약

- 습관이 아니라 데이터 모델과 액세스 패턴을 기준으로 데이터베이스를 선택하십시오.
- RDS와 Aurora는 관계형 워크로드를 처리합니다. Aurora는 클라우드 네이티브 확장성과 가용성을 더합니다.
- DynamoDB는 대규모 환경에서 한 자릿수 밀리초 지연 시간을 제공하는 서버리스 키-값 및 문서 스토어입니다.
- ElastiCache와 MemoryDB는 인메모리 요구 사항을, Redshift는 분석을 처리합니다.
- 동종 마이그레이션은 네이티브 도구나 DMS를 사용하고, 이종 마이그레이션은 스키마 변환을 추가합니다.
- 인스턴스 클래스, IOPS 및 용량 단위로 용량을 계획하십시오.
