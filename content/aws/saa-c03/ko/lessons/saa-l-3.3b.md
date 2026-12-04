---
id: saa-l-3.3b
exam: saa-c03
lang: ko
title: "데이터베이스 성능: 읽기 전용 복제본, 캐싱, 연결 관리 및 마이그레이션"
summary: "읽기 전용 복제본, ElastiCache 및 DAX, RDS Proxy, 튜닝된 스토리지 및 DMS를 활용한 올바른 마이그레이션 경로로 데이터베이스 성능을 개선합니다."
---

## 시나리오

한 여행 예약 사이트는 연휴 할인 행사가 시작될 때마다 관계형 데이터베이스 속도가 느려집니다. 모니터링 결과 쿼리의 85%가 몇 분마다 변경되는 운임 테이블 읽기이며, 애플리케이션이 요청마다 새 연결을 열고 있고, 다른 팀은 최소한의 다운타임으로 온프레미스 Oracle 보고서 데이터베이스를 AWS로 이전하려 합니다. 읽기 부하를 해소하고, 연결을 제어하며, 마이그레이션을 계획해야 합니다.

## 알아야 할 핵심 내용

### 증상 파악하기

도구를 선택하기 전에 먼저 병목을 찾으십시오. CloudWatch와 Performance Insights는 CPU, 메모리, IOPS, 지연 시간, 연결 수, 대기 이벤트 및 상위 SQL을 보여줍니다. 동일한 읽기가 반복되어 CPU가 높다면 캐싱이 도움이 됩니다. 읽기가 많지만 서로 다른 조회라면 복제본이 도움이 됩니다. 연결이 문제라면 프록시가 도움이 됩니다. 단일 느린 쿼리가 지배적이라면 먼저 인덱스 추가나 쿼리 재작성이 효과적입니다. 인스턴스를 수직 확장(더 큰 클래스로 변경)하는 것은 단순한 해법이지만 상한이 있습니다.

### 읽기 전용 복제본

읽기 전용 복제본(read replica)은 비동기식으로 복제된 기본 인스턴스의 사본에서 읽기 전용 쿼리를 처리합니다. RDS에서는 MySQL, MariaDB, PostgreSQL, Oracle 및 SQL Server용 복제본을 동일 리전이나 다른 리전(리전 간 복제본)에 생성할 수 있습니다. 각 복제본은 고유 엔드포인트를 가지며, 애플리케이션이 쿼리를 보낼 대상을 선택하거나 리더 프록시 엔드포인트를 사용합니다. 복제본은 독립 실행형 데이터베이스로 승격할 수 있습니다. Aurora에서는 복제본이 클러스터 볼륨을 공유하므로 지연 시간이 보통 밀리초 수준이며, **리더 엔드포인트**가 복제본 간에 부하를 분산합니다. Aurora Auto Scaling은 CPU나 연결 수에 따라 복제본을 추가하거나 제거합니다.

읽기 전용 복제본은 읽기 집약적 워크로드, 기본 인스턴스를 느리게 만드는 보고서 및 분석 쿼리, 다른 리전의 사용자 서비스, 그리고 재해 복구 계획의 일부로 사용하십시오. 쓰기 확장을 기대해서는 안 되며, **복제 지연(replication lag)**을 고려해 애플리케이션을 설계해야 합니다. 방금 예약을 저장한 사용자가 오래된 사본을 읽어서는 안 됩니다. 몇 초 동안은 기본 인스턴스에서 자신이 쓴 내용을 읽거나 해당 세션을 라이터로 라우팅하십시오.

### ElastiCache 및 DAX를 활용한 캐싱

캐시는 자주 조회되는 읽기를 메모리에서 처리합니다. **ElastiCache**(Redis OSS 또는 Valkey, Memcached)는 RDS 또는 Aurora 옆에 배치됩니다. 애플리케이션은 먼저 캐시를 확인하고(지연 로딩, lazy loading), 업데이트 시 함께 기록하며(write-through), TTL을 설정합니다. Redis는 복제, Multi-AZ 페일오버, 영속성 및 정렬된 집합(sorted sets)과 스트림 같은 풍부한 데이터 유형을 지원합니다. Memcached는 멀티스레드 기반이며 단순합니다. 서버리스 옵션은 자동으로 확장됩니다.

**DynamoDB Accelerator(DAX)**는 DynamoDB 전용으로 구축된 연속 기입(write-through) 인메모리 캐시입니다. 읽기 지연 시간을 밀리초에서 마이크로초로 줄여 주며 API가 호환되므로 애플리케이션에서 DynamoDB 클라이언트를 DAX 클라이언트로 교체하기만 하면 됩니다. 동일 항목을 반복해서 읽는 읽기 집약적 워크로드에 적합합니다. 캐시를 우회하는 강력한 일관성 읽기나 쓰기 집약적 부하에는 도움이 되지 않습니다.

| 질문 | 사용 서비스 |
|---|---|
| 거의 변하지 않는 관계형 데이터의 반복 읽기 | RDS 또는 Aurora 앞단의 ElastiCache |
| DynamoDB 항목의 반복 읽기 | DAX |
| 몇 초 수준의 지연은 허용되는 다양한 읽기 | 읽기 전용 복제본 |
| 세션 스토어, 순위표 | ElastiCache for Redis 또는 MemoryDB |
| HTTP 응답, 정적 자산 | CloudFront |

### RDS Proxy를 활용한 연결 관리

데이터베이스가 처리할 수 있는 동시 연결 수에는 제한이 있습니다. Lambda 함수와 대규모 컨테이너 플릿은 수천 개의 연결을 열 수 있습니다. **RDS Proxy**는 연결을 풀링 및 공유하고, 연결을 활성 상태로 유지하며, 연결을 열고 닫는 데 쓰이는 CPU를 줄이고, IAM 인증과 Secrets Manager를 지원합니다. 또한 더 빠르고 원활한 페일오버를 제공합니다. RDS 및 Aurora의 MySQL, PostgreSQL, MariaDB 및 SQL Server를 지원합니다. VPC 내 데이터베이스에 연결하는 Lambda와 함께 사용하십시오.

### 스토리지 및 인스턴스 튜닝

I/O 특성에 맞는 스토리지를 선택하십시오. 조정 가능한 IOPS가 있는 일반 용도에는 gp3를, 지속적인 고성능 IOPS에는 io2를 사용합니다. Aurora 스토리지는 자동으로 확장되며 I/O-Optimized 구성은 부하가 큰 워크로드의 I/O당 요금을 없애 줍니다. 작업 집합(working set)이 버퍼 풀에 들어가도록 충분한 메모리를 갖춘 인스턴스 클래스를 사용하십시오. 가시성을 확보하려면 **Performance Insights**와 향상된 모니터링을 활성화하십시오. 파라미터 그룹은 엔진 설정을 보관합니다. DynamoDB의 경우 성능은 올바른 키 설계, 충분한 용량(또는 온디맨드), 핫 파티션 방지 및 인덱스 사용에 달려 있습니다.

### AWS DMS 및 SCT를 활용한 마이그레이션

**AWS Database Migration Service(DMS)**는 복제 인스턴스(또는 DMS Serverless)를 사용하여 소스에서 대상으로 데이터를 이동합니다. **전체 로드(full load)**를 수행한 뒤 지속적인 **변경 데이터 캡처(CDC)**를 실행하므로 전환(cutover) 시점까지 소스가 최소한의 다운타임으로 온라인 상태를 유지합니다. **동종(homogeneous)** 마이그레이션의 경우 DMS로 데이터를 직접 이동할 수 있으며 네이티브 도구(`pg_dump` 또는 Oracle Data Pump 등)도 도움이 됩니다. **이종(heterogeneous)** 마이그레이션의 경우 **AWS Schema Conversion Tool(SCT)** 또는 DMS Schema Conversion이 스키마, 코드 및 저장 프로시저를 변환하고 수동 재작업이 필요한 부분을 보고합니다. DMS는 S3, Redshift, DynamoDB 및 스트림으로도 데이터를 로드합니다.

## 실무 작동 방식

예약 사이트를 개선하는 절차는 다음과 같습니다.

1. Performance Insights를 켜서 운임 조회 쿼리가 전체 부하의 70%를 차지함을 확인합니다.
2. Multi-AZ를 지원하는 ElastiCache for Redis 클러스터를 추가합니다. 지연 로딩을 사용하여 운임 결과를 120초 동안 캐시합니다.
3. 두 개의 Aurora Replica를 생성하고 검색 및 보고서 트래픽을 리더 엔드포인트로 보냅니다. 예약 확인 읽기는 라이터에 유지합니다.
4. 클러스터 앞단에 RDS Proxy를 배치합니다. 애플리케이션과 Lambda 가격 알림 함수는 프록시 엔드포인트에 연결합니다.
5. Oracle 보고서 데이터베이스의 경우 SCT를 실행하여 Aurora PostgreSQL로의 변환을 평가하고, 스키마를 변환한 뒤, CDC를 포함한 DMS 전체 로드를 실행하고 짧은 유지 관리 시간 동안 전환합니다.

```bash
aws rds create-db-instance --db-instance-identifier fares-r1 --db-cluster-identifier fares-cluster \
  --db-instance-class db.r6g.xlarge --engine aurora-postgresql
aws rds create-db-proxy --db-proxy-name fares-proxy --engine-family POSTGRESQL \
  --auth '[{"AuthScheme":"SECRETS","SecretArn":"arn:aws:secretsmanager:eu-west-1:111122223333:secret:fares-db","IAMAuth":"DISABLED"}]' \
  --role-arn arn:aws:iam::111122223333:role/proxy-secrets --vpc-subnet-ids subnet-0a subnet-0b
```

폴백(fallback)을 포함한 애플리케이션 코드의 캐시 확인 예시는 다음과 같습니다.

```python
fare = cache.get(key)
if fare is None:
    fare = reader_db.fetch_fare(route)
    cache.setex(key, 120, fare)
```

## 흔한 실수

- **쓰기 문제에 복제본을 추가하는 것.** 복제본은 읽기만 분산합니다.
- **방금 쓴 데이터를 복제본에서 읽는 것.** 복제 지연으로 인해 이전 데이터가 보일 수 있습니다. 필요할 때는 라이터에서 읽으십시오.
- **TTL이나 무효화 없이 캐싱하는 것.** 운임과 재고가 오래된 값으로 남습니다.
- **Lambda 호출마다 연결을 여는 것.** RDS Proxy를 사용하십시오.
- **엔진 간 스키마 변환 없이 DMS만 사용하는 것.** DMS는 데이터를 이동하고, SCT는 구조를 변환합니다.
- **쿼리보다 인프라를 먼저 최적화하는 것.** 누락된 인덱스 하나를 추가하는 것이 더 큰 인스턴스보다 효과적입니다.

## 시험 핵심 포인트

- 증상(읽기, 반복 읽기, 연결)에 따라 읽기 전용 복제본, 캐싱 또는 프록시 중에서 선택하십시오.
- DynamoDB에는 DAX를, 관계형 캐시에는 ElastiCache를 선택하십시오.
- Aurora 리더와 리더 엔드포인트를 구성하고 복제 지연을 이해하십시오.
- 최소한의 다운타임을 위해 CDC를 적용한 DMS와 SCT로 동종 및 이종 마이그레이션을 계획하십시오.
- 스토리지와 인스턴스 설정을 I/O 패턴에 맞추십시오.

## 요약

- 먼저 진단하십시오. Performance Insights와 CloudWatch가 시간이 어디에 쓰이는지 보여줍니다.
- 읽기 전용 복제본은 비동기식으로 읽기를 확장합니다. Aurora 복제본은 스토리지를 공유하므로 지연 시간이 짧습니다.
- ElastiCache와 DAX는 반복되는 읽기를 메모리에서 처리합니다.
- RDS Proxy는 Lambda와 대규모 플릿을 위해 연결을 풀링합니다.
- CDC를 적용한 DMS는 적은 다운타임으로 마이그레이션합니다. SCT는 서로 다른 엔진 간에 스키마를 변환합니다.
- 하드웨어를 확장하기 전에 쿼리와 인덱스를 먼저 튜닝하십시오.
