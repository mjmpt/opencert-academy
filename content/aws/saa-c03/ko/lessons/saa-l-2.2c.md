---
id: saa-l-2.2c
exam: saa-c03
exam_version: "exam guide revision 1.1 (2026-10-29)"
objective_ids: [saa-2.2]
lang: ko
title: "복원력 있는 데이터 계층: RDS Multi-AZ, Aurora, DynamoDB, S3 내구성 및 RDS Proxy"
summary: "데이터 보호와 장애 조치 옵션을 선택하고 애플리케이션이 재연결해 확정된 주문을 보호하는지 확인합니다."
origin: ai-draft
sources:
  - url: https://docs.aws.amazon.com/AmazonRDS/latest/UserGuide/Concepts.MultiAZ.html
    title: "Configuring and managing a Multi-AZ deployment for Amazon RDS"
    checked: 2026-12-23
    expect: ["multi-az", "standby"]
  - url: https://docs.aws.amazon.com/AmazonRDS/latest/AuroraUserGuide/Concepts.AuroraHighAvailability.html
    title: "High availability for Amazon Aurora"
    checked: 2026-12-23
    expect: ["six storage nodes", "replica"]
  - url: https://docs.aws.amazon.com/AmazonRDS/latest/AuroraUserGuide/Aurora.Overview.Endpoints.html
    title: "Amazon Aurora endpoint connections"
    checked: 2026-12-23
    expect: ["reader endpoint", "describe-db-clusters"]
  - url: https://docs.aws.amazon.com/AmazonRDS/latest/AuroraUserGuide/aurora-global-database.html
    title: "Using Amazon Aurora Global Database"
    checked: 2026-12-23
    expect: ["global database", "switchover"]
  - url: https://docs.aws.amazon.com/amazondynamodb/latest/developerguide/GlobalTables.html
    title: "DynamoDB global tables"
    checked: 2026-12-23
    expect: ["multi-region eventual consistency", "multi-region strong consistency"]
  - url: https://docs.aws.amazon.com/amazondynamodb/latest/developerguide/PointInTimeRecovery_Howitworks.html
    title: "Enable point-in-time recovery in DynamoDB"
    checked: 2026-12-23
    expect: ["recoveryperiodindays", "35 days"]
  - url: https://docs.aws.amazon.com/AmazonRDS/latest/UserGuide/rds-proxy.html
    title: "Amazon RDS Proxy"
    checked: 2026-12-23
    expect: ["rds proxy", "pinning"]
  - url: https://docs.aws.amazon.com/AmazonS3/latest/userguide/DataDurability.html
    title: "Data protection in Amazon S3"
    checked: 2026-12-23
    expect: ["99.999999999%", "availability"]
  - url: https://docs.aws.amazon.com/ebs/latest/userguide/ebs-multi-az-volumes.html
    title: "Amazon EBS Multi-AZ volumes"
    checked: 2026-12-23
    expect: ["standby replica", "synchronously replicates"]
review:
  expert: { by: "", date: "" }
  second: { by: "", date: "" }
status: draft
---

:::brief 데이터베이스 재시작 후 주문이 오프라인 상태로 남았습니다
한 소매업체가 상태 비저장 웹 계층과 단일 RDS for MySQL 데이터베이스를 운영합니다. 유지보수 중 데이터베이스가 재시작되면서 웹 서버가 한꺼번에 연결을 열어 결제가 20분 동안 중단되었습니다. 확정된 주문을 보존하면서 DB 인스턴스 장애 복구를 단축하고, 잘못된 대량 업데이트에서도 복원할 수 있음을 입증해야 합니다.
:::

## 각 데이터 스토어에 복구 요구 사항을 부여하십시오

주문 행은 데이터베이스 호스트 실패 후에도 살아남아야 하는 트랜잭션입니다. 고객이 다시 로그인할 수 있다면 세션의 복구 요구 사항은 다를 수 있습니다. 송장 객체는 내구성 있는 보존과 운영자 덮어쓰기 시 이전 버전을 가져올 방법이 필요합니다. 항목별로 손실 및 복구 기대치를 따로 정하면 스토리지 정책을 비즈니스 기대와 비교할 수 있습니다.

내구성은 저장된 바이트가 살아남는지, 가용성은 요청 시 성공하는지를 뜻합니다. Amazon S3 Standard는 연간 99.999999999% 내구성과 99.99% 가용성으로 설계되었으며 AZ 전체 손실을 견딜 수 있습니다. S3 One Zone-IA는 단일 AZ 안에 중복 저장하므로 해당 AZ 손실 시 다시 만들 수 있는 데이터에 맞습니다. 송장 이력에는 AZ 요구 사항을 충족하는 클래스를 선택하고 덮어쓰기 후 이전 버전이 필요하면 S3 Versioning을 활성화하십시오.

단일 AZ EBS 볼륨이 연결된 EC2 인스턴스는 해당 볼륨의 AZ 경계를 따릅니다. 스냅샷은 다른 볼륨을 생성할 복구 지점을 제공하지만 그 이후 주문을 재생하지는 않습니다. 지원되는 gp3 및 io2 Multi-AZ 볼륨은 대기 AZ로 동기 복제할 수 있습니다. [EBS Multi-AZ 볼륨 가이드](https://docs.aws.amazon.com/ebs/latest/userguide/ebs-multi-az-volumes.html)는 볼륨 장애 조치, 대기 인스턴스 마운트 및 앱 재시작 절차를 설명합니다. 대기 복제본은 장애 조치 전까지 읽기나 쓰기에 쓸 수 없습니다. 여러 인스턴스에 AZ 간 실시간 공유 파일이 필요하면 Regional Amazon EFS나 지원 프로토콜에 맞는 Multi-AZ Amazon FSx를 평가하십시오.

## 데이터베이스 구성과 엔드포인트를 선택하십시오

RDS Multi-AZ DB 인스턴스 배포는 다른 AZ에 동기식 대기 인스턴스 하나를 두며 RDS가 그곳으로 장애 조치할 수 있습니다. 대기는 장애 조치 전용이므로 앱 읽기는 기본 DB를 씁니다. 대기 인스턴스에서 읽기를 제공해야 한다면 지원 엔진용 RDS Multi-AZ DB 클러스터가 3개 AZ에 라이터 1개와 읽기 가능 대기 2개를 제공합니다. 선택 전 엔진, 버전 및 리전을 확인하십시오. 비동기 읽기 전용 복제본은 자체 지연과 승격 동작을 가진 또 다른 읽기 오프로딩 방법입니다.

Aurora는 클러스터에 DB 인스턴스가 하나뿐이어도 여러 AZ의 스토리지 노드에 클러스터 볼륨을 복제합니다. 컴퓨팅 장애 조치를 위해서는 라이터와 다른 AZ에 Aurora Replica를 배치하십시오. 기존 복제본이 있으면 승격할 수 있고 없으면 대체 인스턴스를 새로 만들어야 해 더 오래 걸립니다. 주문 쓰기에는 클러스터 엔드포인트를 사용해 승격 후에도 같은 주소로 재연결하게 하십시오. 지연을 허용하는 보고서에는 리더 엔드포인트를 사용하십시오. 연결을 복제본에 분산하므로 지속 연결 하나를 유지하는 클라이언트는 매 쿼리가 다른 복제본으로 옮겨 갈 것이라 기대하면 안 됩니다.

Aurora Global Database는 읽기와 재해 복구를 위해 보조 리전을 추가합니다. 기본 리전에서의 복제는 비동기입니다. 계획된 스위치오버와 비계획 장애 조치는 서로 다른 작업입니다. 중단 연습에서는 마지막 복구 트랜잭션과 선택 리전에서 쓰기를 재개한 시간을 측정하십시오.

## 장애 조치 테스트 전에 연결 구성을 점검하십시오

[Aurora 엔드포인트 가이드](https://docs.aws.amazon.com/AmazonRDS/latest/AuroraUserGuide/Aurora.Overview.Endpoints.html#Aurora.Endpoints.Viewing)는 `describe-db-clusters`로 엔드포인트 속성을 조회하는 방법을 보여 줍니다. 이 읽기 전용 버전은 샌드박스 클러스터 하나를 대상으로 엔드포인트와 멤버를 선택합니다. `orders-training`과 리전을 교체하십시오.

```bash
aws rds describe-db-clusters --region eu-west-1 \
  --db-cluster-identifier orders-training \
  --query 'DBClusters[0].{Endpoint:Endpoint,ReaderEndpoint:ReaderEndpoint,Members:DBClusterMembers[].{Instance:DBInstanceIdentifier,Writer:IsClusterWriter}}' \
  --output json
```

연습 전에 라이터로 표시된 멤버와 엔드포인트를 기록하고 승인된 장애 조치 후 다시 조회하십시오. 선택한 멤버가 라이터 역할을 맡고 앱이 여전히 클러스터 엔드포인트 또는 의도한 프록시를 사용하는지 확인하십시오. 각 멤버의 인스턴스와 AZ도 기록하십시오. 멤버 목록만으로는 별도 AZ 배치나 고객 결제 복구까지 입증하지 못합니다.

RDS Proxy는 DB 연결을 풀링해 재사용합니다. 단명 앱 연결 급증으로 DB가 고갈되는 일을 막고 새 라이터로 옮길 때 중단을 줄일 수 있습니다. 일부 앱 동작은 클라이언트 세션을 연결에 고정(pinning)합니다. 작은 풀을 공유할 수 있다고 가정하지 말고 실제 드라이버와 쿼리 패턴으로 연결 수와 pinning을 측정하십시오. 중단된 트랜잭션은 오류를 반환할 수 있으므로 결과가 불확실할 때는 안정적 클라이언트 제출 ID로 존재 여부를 확인하고 DB 제약으로 중복을 막으십시오.

커밋 응답을 받기 전에 연결이 끊기면 같은 제출 ID로 재시도해 확인할 수 있습니다. 지연된 복제본에서 놓치지 않도록 결과 확인에는 라이터 엔드포인트를 사용하십시오. 연결 풀, 승격, 무거운 쿼리 중 무엇이 지연 원인인지 드러나도록 연결 획득 오류와 트랜잭션 실행 오류를 따로 계측하십시오.

## 장애 조치, 복제 및 특정 시점 복구를 분리하십시오

여러 리전에서 접근할 DynamoDB 세션은 글로벌 테이블 생성 시 일관성 모드를 결정하십시오. Multi-Region eventual consistency(MREC)는 비동기 복제하며 last-writer-wins로 충돌을 해결합니다. Multi-Region strong consistency(MRSC)는 복제본 배치와 리전 요구 사항이 있는 별도 옵션입니다. 지원 리전과 지연 예산 적합성을 확인하십시오. 단일 리전 세션 테이블도 1~35일 DynamoDB PITR을 사용할 수 있습니다. 새 테이블로 복원할 때는 요청 처리 전 연결 방법과 필수 설정을 확인하십시오.

잘못된 SQL 업데이트는 중복 사본에도 거의 즉시 반영됩니다. 격리 DB에서 의도적 오류 업데이트 전의 알려진 시점으로 복원하는 리허설을 수행하고 주문 ID 및 합계 샘플을 비교하십시오. 별도의 장애 조치 연습에서는 마지막 확인 주문 시각, 첫 재연결, 장애 후 첫 성공 쓰기 및 중복 제출 수를 기록하십시오.

:::exam-lens 설명된 장애에 맞는 메커니즘을 선택하십시오
자동 장애 조치에는 대기 배포, 읽기 트래픽에는 읽기 가능 복제본이나 리더 엔드포인트, 논리적 데이터 손실에는 복구 지점을 사용하십시오. 연결 압박이 장애의 일부라면 RDS Proxy를 추가하십시오. DB 모드를 고르기 전에 원하는 복원력이 AZ 수준인지 전체 리전 수준인지 확인하십시오.
:::
