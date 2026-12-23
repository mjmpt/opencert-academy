---
id: saa-l-3.3b
exam: saa-c03
exam_version: "exam guide revision 1.1 (2026-10-29)"
objective_ids: [saa-3.3]
lang: ko
title: "데이터베이스 성능: read replica, cache, 연결 관리 및 migration"
summary: "query 및 연결 증거로 데이터베이스 부하를 진단한 뒤 읽기 경로와 migration 전환을 검증합니다."
origin: ai-draft
sources:
  - url: https://docs.aws.amazon.com/AmazonCloudWatch/latest/monitoring/Database-Insights.html
    title: "CloudWatch Database Insights"
    checked: 2026-12-23
    expect: ["database insights", "performance"]
  - url: https://docs.aws.amazon.com/AmazonRDS/latest/UserGuide/USER_ReadRepl.html
    title: "Working with Amazon RDS DB instance read replicas"
    checked: 2026-12-23
    expect: ["read replica", "asynchronous"]
  - url: https://docs.aws.amazon.com/AmazonElastiCache/latest/dg/Strategies.html
    title: "Caching strategies for Memcached"
    checked: 2026-12-23
    expect: ["lazy loading", "write-through"]
  - url: https://docs.aws.amazon.com/amazondynamodb/latest/developerguide/DAX.consistency.html
    title: "DAX and DynamoDB consistency models"
    checked: 2026-12-23
    expect: ["strongly consistent", "negative caching"]
  - url: https://docs.aws.amazon.com/AmazonRDS/latest/UserGuide/rds-proxy.html
    title: "Amazon RDS Proxy"
    checked: 2026-12-23
    expect: ["connection", "pinning"]
  - url: https://docs.aws.amazon.com/AmazonRDS/latest/UserGuide/rds-proxy.troubleshooting.html
    title: "Troubleshooting for Amazon RDS Proxy"
    checked: 2026-12-23
    expect: ["describe-db-proxy-targets", "targethealth", "available"]
  - url: https://docs.aws.amazon.com/dms/latest/userguide/CHAP_Tasks.Creating.html
    title: "Creating an AWS DMS task"
    checked: 2026-12-23
    expect: ["ongoing replication", "schema conversion"]
  - url: https://docs.aws.amazon.com/dms/latest/userguide/CHAP_Validating.html
    title: "AWS DMS data validation"
    checked: 2026-12-23
    expect: ["validation", "source", "target"]
review:
  expert: { by: "", date: "" }
  second: { by: "", date: "" }
status: draft
---
:::brief 휴가 판매가 시작되자 요금 검색이 지연됩니다
여행 사이트는 판매 시작 시 평소 트래픽의 10배를 받습니다. 검색 요청은 같은 노선을 반복해서 가져옵니다. 애플리케이션은 새 데이터베이스 연결을 많이 엽니다. 결제 팀은 구매 성공 후 예약 요약이 잠시 이전 상태를 표시할 수 있는 것도 확인했습니다. 별도 보고 데이터베이스는 Oracle에서 Aurora PostgreSQL로 옮길 예정입니다. 변경 티켓은 성능 조정과 migration의 증거를 요구합니다.
:::

## query, 읽기 경로, 연결 pool을 따로 진단합니다

지원되는 데이터베이스에서 CloudWatch Database Insights를 사용해 부하가 언제 증가했으며 어떤 작업이 원인이었는지 확인합니다. 데이터베이스 부하와 wait를 애플리케이션 latency 및 오류율과 비교합니다. SQL 하나가 데이터베이스 작업량에서 과도한 비율을 차지하면 query plan과 데이터 접근을 검사합니다. 반복되는 요금 검색이 부하를 유발한다면 허용 가능한 오래된 정도에 맞춰 제한된 cache를 시험합니다. 많은 고유 행을 읽는 query가 복제 지연을 허용한다면 해당 작업을 reader로 보냅니다. 데이터베이스의 유용한 실행 작업은 적은데 연결 수가 늘면 compute 크기를 늘리기 전에 연결 획득 및 재사용을 측정합니다.

| 증상 | 테스트할 변경 | 증거 |
|---|---|---|
| 동일 read가 많음 | ElastiCache 같은 애플리케이션 cache | 허용 가능한 stale 결과에서 read 부하 감소 |
| 지연을 허용하는 서로 다른 read가 많음 | Read replica 또는 Aurora reader endpoint | 요구 범위 내 보고 throughput 및 replica lag |
| 요청마다 새 데이터베이스 session 생성 | RDS Proxy 또는 애플리케이션 pool | 같은 애플리케이션 처리량에서 데이터베이스 session 감소 |
| commit 후 summary를 다시 읽을 때 응답 지연 | 권위 있는 writer 결과 읽기 | 확인 결과가 저장된 예약을 반영 |
| engine migration 중 변경 복사 필요 | 호환 schema conversion 및 CDC를 사용한 DMS | 전환 전 target 대조와 측정한 lag |

RDS DB instance read replica는 업데이트를 비동기로 받습니다. read 작업을 분산할 수 있지만 부하가 있으면 지연도 발생할 수 있습니다. Aurora reader endpoint는 적격 reader 여러 곳에 연결을 분산합니다. 긴 수명의 연결 몇 개가 reader 한 곳에 query를 집중시키지 않도록 client pool 동작을 확인합니다. reader endpoint는 예약 확인에서 read-your-writes 동작을 보장하지 않습니다. writer에서 commit한 예약을 읽거나 원래 transaction의 권위 있는 값을 반환합니다. 관측된 lag를 허용할 수 있는 검색 및 보고 작업에 replica를 둡니다.

## cache stale 결과의 영향을 제한합니다

업무에서 120초 전 요금을 허용한다면 결과를 결정하는 요청 입력과 함께 응답을 cache합니다. 노선 cache 항목은 좌석 등급, 통화, 여행 날짜를 구분해야 할 수 있습니다. cache에 오래된 결과가 남아 있는 사이에 요금이 바뀌면 검색이 이전 금액을 반환할 수 있습니다. 구매 시 현재 요금을 확인하고 결제를 받기 전에 변경 사항을 여행자에게 안내합니다. hit rate와 cold start 이후 원본 read 수를 측정합니다. 인기 항목이 동시에 만료되면 원본에 read burst가 발생할 수 있습니다.

DynamoDB Accelerator (DAX)는 반복되는 DynamoDB 접근을 위한 in-memory cache입니다. eventually consistent 요청의 cache hit는 latency를 줄일 수 있습니다. DAX는 strongly consistent read를 DynamoDB로 전달하며 응답을 cache하지 않습니다. 빈 응답도 cache할 수 있습니다. 쓰기 전에 reader가 없는 항목을 조회한다면 이후 요청이 새 item을 언제 볼 수 있는지 테스트합니다. 필요한 consistency, cold 및 warm 접근 패턴에 cache를 맞춘 뒤 end-to-end 응답을 측정합니다.

예약 사이트가 분당 cache 가능한 노선 검색 1,000건을 처리한다고 가정합니다. 안정된 구간에서는 800건이 요금 응답을 재사용합니다. reload나 cache되지 않은 작업을 더하기 전 underlying data store에 남는 조회는 약 200건입니다. 판매 시작 때 cache가 차 있지 않으면 항목이 만들어질 때까지 대부분의 검색이 data store에 갈 수 있습니다. 대표적인 노선을 test에서 미리 채우고 만료 중 부하를 비교합니다. 예약 확인 검사를 요금 검색 결과와 분리해 cache 검색에서 온 개선인지 예약 자체에 영향을 준 개선인지 파악합니다.

## 문서화된 CLI 예제로 RDS Proxy 대상을 확인합니다

[RDS Proxy 문제 해결 가이드](https://docs.aws.amazon.com/AmazonRDS/latest/UserGuide/rds-proxy.troubleshooting.html)는 `describe-db-proxy-targets`로 proxy와 데이터베이스 간 연결을 확인합니다. 아래 읽기 전용 적용은 target identity, role, health를 선택합니다. sandbox의 기존 proxy 이름과 리전으로 바꿉니다.

```bash
aws rds describe-db-proxy-targets --region eu-west-1 \
  --db-proxy-name fares-training \
  --query 'Targets[].{Resource:RdsResourceId,Role:Role,State:TargetHealth.State,Reason:TargetHealth.Reason}' \
  --output json
```

이 시뮬레이션 projection은 등록된 writer를 proxy에서 사용할 수 있음을 보여 줍니다. health 상태만으로 예약 client가 proxy에 연결할 수 있는지, writer가 query latency 요구 사항을 충족하는지는 입증되지 않습니다.

```json
[
  {"Resource":"fares-training-writer","Role":"READ_WRITE","State":"AVAILABLE","Reason":null}
]
```

RDS Proxy는 재사용 가능한 데이터베이스 연결을 유지합니다. 일부 애플리케이션 동작은 session을 데이터베이스 연결에 pin합니다. pool이 spike를 흡수한다고 믿기 전에 실제 driver와 query 패턴으로 데이터베이스 연결 및 애플리케이션 연결 대기를 측정합니다. sandbox에서 같은 burst를 사용해 직접 연결과 예정한 proxy endpoint를 비교합니다. 대표적인 예약 checkout을 실행하고 승인된 failover 후 데이터베이스 endpoint가 바뀌어도 완료되는지 확인합니다.

데이터베이스 session이 300개이고 같은 예약 건수를 완료하는 동안 proxy 비교에서 100개로 줄었다고 가정합니다. 연습 내내 개선이 유지되는지 확인하려면 connection wait와 오류를 검사합니다. upstream 대기 시간이 길어지면 client는 timeout되는데 데이터베이스는 덜 바빠 보일 수 있습니다. 연결이 끊긴 뒤 예약을 완료할 때 안정된 identifier로 transaction이 commit되었는지 확인하고 checkout 재실행 여부를 정합니다. 이 읽기가 애플리케이션의 client 응답과 retry 필요성을 결정합니다.

```oca-walkthrough
{
  "id": "saa-l-3-3b-proxy-check",
  "mode": "flow",
  "platform": "Amazon RDS Proxy",
  "title": "RDS Proxy를 통과하는 예약 요청 추적",
  "caption": "AWS RDS Proxy 문제 해결 가이드를 바탕으로 한 시뮬레이션 조사입니다.",
  "trademark": "Amazon RDS와 AWS는 Amazon.com, Inc. 또는 그 계열사의 상표입니다. OpenCert Academy는 AWS와 제휴하지 않습니다.",
  "nodes": [
    {
      "id": "app",
      "label": "애플리케이션",
      "sub": "proxy endpoint에 연결"
    },
    {
      "id": "pool",
      "label": "연결 pool",
      "sub": "대기와 pinning 확인"
    },
    {
      "id": "writer",
      "label": "데이터베이스 writer",
      "sub": "TargetHealth 확인"
    },
    {
      "id": "booking",
      "label": "예약 결과",
      "sub": "저장된 주문 확인"
    }
  ],
  "steps": [
    {
      "label": "클라이언트 endpoint 확인",
      "note": "연결 설정은 의도한 proxy endpoint를 사용해야 합니다. 유효한 target이라도 이 클라이언트 경로에서 도달하지 못할 수 있습니다.",
      "activeNodes": [
        "app"
      ]
    },
    {
      "label": "부하 중 pool 측정",
      "note": "데이터베이스 연결 수와 애플리케이션의 연결 대기를 비교합니다. 고정된 세션이 많을수록 재사용 가능한 연결이 줄어듭니다.",
      "activeNodes": [
        "pool"
      ]
    },
    {
      "label": "target 상태 읽기",
      "note": "writer의 TargetHealth를 확인합니다. AVAILABLE은 proxy가 target에 연결할 수 있음을 의미합니다.",
      "activeNodes": [
        "writer"
      ]
    },
    {
      "label": "transaction 검증",
      "note": "예약의 고유 식별자로 애플리케이션이 예상한 구매를 정확히 한 번 commit했는지 확인합니다.",
      "activeNodes": [
        "booking"
      ]
    }
  ]
}
```

## 원본을 중지하기 전에 migration을 검증합니다

Oracle에서 Aurora PostgreSQL로 migration하기 전에 schema 및 stored procedure 호환성을 평가합니다. AWS DMS Schema Conversion은 지원되는 객체 변환을 돕고 수동 변경이 필요한 항목을 보고할 수 있습니다. 지원되는 engine 및 구성에서 full load와 change data capture (CDC)를 사용하면 초기 전송 후에도 원본의 변경을 계속 적용할 수 있습니다. 원본 및 대상 latency를 측정합니다. 대상 schema와 데이터가 cutover 검사에 통과하기 전까지 현재 애플리케이션 트래픽을 원본에 유지합니다.

해당되는 경우 [AWS DMS 데이터 validation](https://docs.aws.amazon.com/dms/latest/userguide/CHAP_Validating.html)을 사용하고 업무 합계와 대표 레코드를 별도로 확인합니다. cutover에서는 합의한 절차에 따라 쓰기를 멈추고 변경이 대상에 도달했는지 확인한 뒤 알려진 결과가 있는 보고서를 실행합니다. lag, 불일치 레코드, 진행 여부를 기록합니다. 테스트가 실패하면 연습한 원본 복구 계획을 따르고 cutover 중 대상에 쓰인 데이터를 어떻게 처리할지 확인합니다. 구성한 replication task는 downtime 단축에 도움이 됩니다. cutover 시간은 검증 및 애플리케이션 재연결 작업에 따라 달라집니다.

이 보고 데이터베이스에서는 날짜 및 통화별 판매 ticket 수와 확정 구매 합계를 비교합니다. 원본 테스트셋에 늦게 도착한 예약과 취소된 예약을 포함합니다. 변환 query에서 동등한 predicate를 확인하고 동일한 원본 cutoff 시점의 결과를 비교합니다. replica가 최신 상태가 된 뒤에도 count 차이가 있다면 schema conversion 중 원본 filter 또는 time zone 동작이 바뀌었을 수 있습니다.

:::exam-lens 관측된 병목을 해결하는 변경을 선택합니다
데이터베이스 조정에는 query 증거, 반복 read에는 cache, 적절한 read 부하에는 reader, 연결 압력에는 proxy를 사용합니다. migration에서는 schema 변환, 레코드 이동, 변경 적용, 새 읽기 또는 쓰기 경로 검증을 구분합니다.
:::
