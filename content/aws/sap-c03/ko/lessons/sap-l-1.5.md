---
id: sap-l-1.5
exam: sap-c03
exam_version: exam guide for SAP-C03 (no version number or date shown on the guide pages read)
objective_ids:
- sap-1.5
lang: ko
title: 액세스 패턴별 스토리지 및 데이터베이스 서비스 선택
summary: S3는 객체, EBS는 블록, EFS와 FSx는 공유 파일입니다. RDS와 Aurora는 관계형 워크로드를, DynamoDB는 대규모 키 액세스를 서비스합니다. 목적별 스토어는 검색, 그래프, 문서 및 웨어하우징용으로 존재합니다. 복제본
  지연과 파티션 핫스팟은 놀라움이 아니라 설계 제약입니다. 줄기의 액세스 패턴이 익숙함이 아니라 서비스를 결정합니다.
origin: ai-draft
sources:
- url: https://docs.aws.amazon.com/AmazonS3/latest/userguide/storage-class-intro.html
  title: Understanding and managing Amazon S3 storage classes (AWS)
  checked: 2026-12-10
  expect:
  - storage class
- url: https://docs.aws.amazon.com/AmazonRDS/latest/UserGuide/Welcome.html
  title: What is Amazon Relational Database Service (AWS)
  checked: 2026-12-10
  expect:
  - relational database service
  - amazon rds
- url: https://docs.aws.amazon.com/AmazonRDS/latest/AuroraUserGuide/Welcome.html
  title: Amazon Aurora (AWS)
  checked: 2026-12-10
  expect:
  - amazon aurora
  - aurora
- url: https://docs.aws.amazon.com/amazondynamodb/latest/developerguide/Welcome.html
  title: Amazon DynamoDB (AWS)
  checked: 2026-12-10
  expect:
  - dynamodb
- url: https://docs.aws.amazon.com/efs/latest/ug/whatisefs.html
  title: What is Amazon Elastic File System (AWS)
  checked: 2026-12-10
  expect:
  - elastic file system
- url: https://docs.aws.amazon.com/ebs/latest/userguide/ebs-volumes.html
  title: Amazon EBS volumes (AWS)
  checked: 2026-12-10
  expect:
  - ebs volumes
  - amazon ebs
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
한 플랫폼이 제품 카탈로그, 사용자 세션, 야간 보고서, 레거시 파일 공유, 혼합 읽기를 가진 고객 대상 API를 지원합니다. 현재 설계는 모든 것을 관계형 인스턴스 하나와 파일 서버 하나로 둡니다. 보고서는 API를 느리게 하고, 파일 잠금은 편집자를 막으며, 세션 읽기는 비용이 너무 많이 듭니다. 익숙함이 아니라 액세스 패턴이 설계하는 서비스 선택이 필요합니다.
:::

## 알아야 할 핵심 내용

### 인터페이스와 공유 모델별 스토리지 서비스

Amazon S3는 HTTP API로 객체를 저장하고, 매우 큰 볼륨으로 확장하며, 검색 비용과 지연이 다른 자주 액세스 티어부터 아카이브 티어까지 스토리지 클래스를 제공합니다. 백업, 미디어, 데이터 레이크 및 정적 콘텐츠에 맞고 POSIX 파일 의미론이 없으므로 파일 잠금과 디렉터리 연산이 필요한 애플리케이션은 거기에 직접 속하지 않습니다. Amazon EBS는 한 번에 인스턴스 하나에 연결하는 블록 볼륨을 제공하여 부트 볼륨과 블록 장치가 필요한 데이터베이스에 맞습니다. Amazon EFS는 많은 인스턴스가 파일시스템 하나를 마운트하는 NFS 공유 탄성 파일시스템을 제공하여 애플리케이션 파일 공유와 콘텐츠 관리에 맞습니다. Amazon FSx는 Windows, Lustre 고성능 컴퓨팅 및 NetApp ONTAP 워크로드용으로 그 특정 프로토콜 요구를 갖춘 관리형 파일시스템을 제공합니다.

인터페이스와 공유가 용량보다 더 결정합니다. 블록 볼륨을 공유하면 편하다는 이유로 많은 인스턴스가 공유할 수는 없습니다. 존 전반에 공유한 파일시스템은 마이그레이션 중에도 공유 파일이 필요한 상태 없는 티어에 맞습니다. 객체 스토리지는 키로 전체 객체를 쓰고 읽는 데이터에 맞습니다. 수명 주기와 버전 관리도 다릅니다. S3 버전 관리와 수명 주기 규칙은 객체 세대와 스토리지 클래스 전환을 관리하고, 파일시스템은 특정 서비스의 스냅샷과 복제 기능에 의존합니다. 시험은 후보자가 많은 인스턴스, POSIX 잠금, 전체 객체 검색 같은 줄기의 액세스 패턴을 읽어 그 패턴을 네이티브로 지원하는 인터페이스에 맞추기를 기대합니다.

### 쿼리와 일관성 모델별 데이터베이스 서비스

Amazon RDS는 MySQL, PostgreSQL, MariaDB, Oracle 및 SQL Server용 관리형 관계형 데이터베이스를 제공하며 가용성용 Multi AZ 배포와 읽기 스케일링용 읽기 복제본을 갖습니다. Amazon Aurora는 분산 스토리지 계층, 빠른 복제 및 자동 증가 스토리지를 갖춘 MySQL 및 PostgreSQL 호환 관계형 서비스로, 단일 RDS 인스턴스보다 더 많은 확장이 필요한 고가용성 관계형 워크로드에 맞습니다. Amazon DynamoDB는 어떤 규모에서도 기본 키로 항목 액세스하는 서버리스 키 값 및 문서 데이터베이스로 선택적 글로벌 테이블과 스트림을 갖추어 세션 스토어, 식별자별 제품 조회 및 이벤트 테이블에 맞습니다. Amazon ElastiCache는 서브밀리초 읽기와 느린 원본 앞 세션 캐싱용 관리형 Redis 또는 Memcached 인메모리 스토어를 제공합니다.

핵심 셋 너머로 프로페셔널 시험은 목적별 스토어 인식을 기대합니다. MongoDB 호환 문서 워크로드용 DocumentDB, 그래프 관계용 Neptune, 전문 검색 및 로그 분석용 Amazon OpenSearch Service, 분석 쿼리용 컬럼형 웨어하우징용 Amazon Redshift입니다. 선택 질문은 항상 줄기에 명시된 지배적 액세스 패턴입니다. 키 조회, 트랜잭션을 갖춘 관계형 조인, 전문 검색, 그래프 순회, 컬럼형 스캔 또는 캐시 조회입니다. 모든 패턴을 관계형 인스턴스 하나에 강제하는 설계는 보고서 스캔이 같은 컴퓨팅에서 트랜잭션 읽기와 경쟁하는 시나리오 실패를 재현합니다. 운영 스토어와 분석 스토어를 분리하고 핫 읽기를 캐싱하는 것이 첫 설계 이동입니다.

### 선택에서 따르는 성능 동작

각 서비스는 설계가 존중해야 할 특징적 성능 동작을 운반합니다. DynamoDB 성능은 파티션 키 분포, 핫 파티션 회피, 트래픽 모양에 맞춘 프로비저닝 또는 온디맨드 용량에 의존합니다. 복제본으로 RDS와 Aurora 읽기 스케일링은 읽기 처리량을 개선하지만 복제본은 비동기로 업데이트되므로 내 쓰기 읽기 패턴은 주 지점에 속합니다. 작업 집합이 메모리에 맞고 애플리케이션이 캐시 미스를 우아하게 처리할 때만 ElastiCache가 도움이 됩니다. S3 요청 비율과 접두사 동작은 매우 높은 연산 횟수에서 중요하고, S3 앞 CloudFront 캐싱은 적합한 콘텐츠에서 반복 읽기를 오리진에서 완전히 제거합니다.

지연 예산은 서비스 유형만큼 배치를 결정합니다. 같은 존 애플리케이션 티어 옆 캐시는 존 간 데이터베이스 호출보다 빠르게 답합니다. 같은 리전 읽기 복제본은 리전 간으로 데이터를 옮기지 않고 보고를 서비스합니다. 글로벌 API 리전 간 읽기는 명시적 일관성 수용을 갖춘 글로벌 테이블이나 리전 복제 스토어를 정당화할 수 있습니다. 비용도 같은 선택을 따릅니다. 프로비저닝 용량은 유휴 처리량에 돈을 낭비하고, 온디맨드 용량은 높은 정상 비율에서 요청당 요금을 부과하며, 인메모리 스토어는 질의 여부와 무관하게 노드 시간당 비용이 듭니다. 프로페셔널 답은 액세스 패턴을 정량화하고 현재 서비스에서 만드는 병목을 명시하며, 그 병목을 제거하는 동작을 가진 서비스를 선택합니다.

## 실무 작동 방식

패턴별로 환경을 나눕니다. 카탈로그 문서와 세션은 DynamoDB로, 보고는 복제본 또는 웨어하우스로, 파일은 EFS로, 아카이브는 S3로 둡니다. 명령 블록은 세션과 키별 카탈로그 조회를 보유할 DynamoDB 테이블을 만듭니다.

```bash
aws dynamodb create-table --table-name sessions --attribute-definitions AttributeName=sessionId,AttributeType=S --key-schema AttributeName=sessionId,KeyType=HASH --billing-mode PAY_PER_REQUEST --region us-east-1
```

1단계: 데이터셋마다 지배적 액세스 패턴을 기록합니다. 기본 키 조회, 관계형 트랜잭션, 파일 공유, 전문 검색, 분석 스캔 또는 서브밀리초 캐시 읽기입니다. 이 목록이 공급업체 선호가 아니라 서비스 매핑을 구동합니다.

2단계: 키별 세션과 카탈로그 조회를 쿼리 패턴용 설계 키를 갖춘 DynamoDB 테이블로 이동하고 하류 처리가 폴링 없이 변경에 반응해야 하는 곳에 스트림을 활성화합니다.

3단계: 공유 파일 워크로드를 애플리케이션 티어가 마운트하는 EFS로 이동하고 콜드 산출물을 수명 주기 규칙과 함께 S3 스토리지 클래스로 티어링합니다. 블록 의미론이 필요한 부트와 데이터베이스 블록 볼륨은 EBS에 유지합니다.

4단계: 보고 읽기를 트랜잭션 주 지점에서 읽기 복제본 또는 웨어하우스 복사본으로 이동하고 데이터베이스로 돌아가는 테스트한 미스 경로와 함께 나머지 핫 관계형 읽기 앞에 ElastiCache를 둡니다.

### 비교

| 워크로드 패턴 | 맞는 서비스 | 맞는 이유가 중요한 이유 |
| --- | --- | --- |
| 전체 객체, 미디어, 백업, 아카이브 | 스토리지 클래스를 갖춘 Amazon S3 | 객체 API, 규모 및 수명 주기 비용 티어 |
| 많은 인스턴스용 공유 파일 | 프로토콜별 Amazon EFS 또는 FSx | 동시 마운트와 파일 의미론 |
| 관계형 트랜잭션과 조인 | RDS 또는 Aurora | 관리형 가용성 옵션을 갖춘 ACID 동작 |
| 어떤 규모든 키 값 조회 | DynamoDB | 기본 키 서버리스 항목 액세스 |
| 전문 검색 및 로그 분석 | OpenSearch Service | 관계형 스캔이 맞출 수 없는 역인덱스 검색 |

### 검토 예제: 트랜잭션 경로를 지원 패턴과 분리한다

플랫폼 증상은 서비스가 접근 방식이 아니라 인프라 편의성에 맞춰 선택되었음을 보여준다. 간단히 목록을 만든다. 세션 읽기에는 키 기반 저지연 경로, 카탈로그 API에는 트랜잭션 시스템, 편집자에게는 공유 파일 의미 체계, 보고서에는 분석 스캔, 기존 파일 공유에는 마이그레이션 또는 호환성 결정이 필요하다. 키 설계와 만료, 세션이 없을 때의 동작을 정한 뒤에만 세션 데이터를 옮긴다. 관계형 일관성과 조인이 필요하면 트랜잭션은 RDS 또는 Aurora에 두고 API 최대 부하 때 보고 스캔을 같은 기본 데이터베이스에 보내지 않는다. 읽기 전용 복제본이나 웨어하우스 사본으로 보고서를 제공하되 비즈니스의 최신성 기대치를 기록한다. EFS 또는 적합한 FSx 옵션은 동시 파일 접근을 S3 객체 저장과 다르게 처리한다. 수명 주기 계층으로 완료된 결과물 비용을 낮출 수 있지만 검색 특성도 계획에 포함한다. 측정된 핫 리드에만 ElastiCache를 추가하고 캐시 미스 후 데이터베이스로 가는 경로를 시험한다. 마이그레이션 후 접근 패턴별 API 지연 시간, 잠금 경합, 복제 지연, 캐시 적중률, 비용을 검토한다.

:::predict 보고서 스캔은 고객 API를 느리게 하고 파일 잠금은 편집자를 멈추게 하며 세션 조회는 관계형 기본 데이터베이스에 부담을 준다. 아키텍처 검토에서 어떤 서비스 구성을 제안해야 하는가?
관계형 트랜잭션은 RDS 또는 Aurora에 유지하고 보고는 복제본이나 웨어하우스 사본으로 제공하며 공유 파일에는 EFS 또는 적합한 FSx 서비스를 사용한다. 키 기반 세션은 목적에 맞는 DynamoDB 패턴으로 옮긴다. 측정된 핫 리드에만 ElastiCache를 검토하고 미스 동작을 검증한다.
:::

:::warning 흔한 실수
- 팀이 SQL을 안다는 이유로 모든 액세스 패턴을 관계형 인스턴스 하나에 강제합니다.
- 잠금과 디렉터리 의미론이 필요한 파일을 S3 객체로 직접 저장합니다.
- EBS 볼륨 하나를 많은 인스턴스에 마운트하고 공유 파일 동작을 기대합니다.
- 주 지점이 필요한 내 쓰기 읽기 흐름에 비동기 복제본에서 읽습니다.
- 실제 트래픽 모양에서 핫 파티션을 고려하지 않고 DynamoDB 키를 설계합니다.
:::

:::exam-lens 시험 핵심 포인트
- 인터페이스, 공유 모델 및 수명 주기 동작으로 스토리지를 맞춥니다.
- 키, 관계, 검색, 그래프 또는 스캔인 지배적 쿼리 패턴으로 데이터베이스를 맞춥니다.
- 분석 읽기를 트랜잭션 주 지점과 분리합니다.
- 복제본 지연과 파티션 분포 같은 서비스 성능 동작을 존중합니다.
- 핫 읽기를 애플리케이션 가까이에 캐싱하고 캐시 미스 경로를 테스트합니다.
:::

## 요약

- S3는 객체, EBS는 블록, EFS와 FSx는 공유 파일입니다.
- RDS와 Aurora는 관계형 워크로드를, DynamoDB는 대규모 키 액세스를 서비스합니다.
- 목적별 스토어는 검색, 그래프, 문서 및 웨어하우징용으로 존재합니다.
- 복제본 지연과 파티션 핫스팟은 놀라움이 아니라 설계 제약입니다.
- 줄기의 액세스 패턴이 익숙함이 아니라 서비스를 결정합니다.
