---
id: saa-l-3.3
exam: saa-c03
exam_version: "exam guide revision 1.1 (2026-10-29)"
objective_ids: [saa-3.3]
lang: ko
title: "고성능 데이터베이스 선택: engine, 관계형과 비관계형, 목적별 옵션"
summary: "데이터 모델, 접근 패턴, 최신성 요구 사항을 데이터베이스에 맞추고 대표 조회의 비용을 검증합니다."
origin: ai-draft
sources:
  - url: https://docs.aws.amazon.com/amazondynamodb/latest/developerguide/Introduction.html
    title: "What is Amazon DynamoDB?"
    checked: 2026-12-23
    expect: ["key-value", "document"]
  - url: https://docs.aws.amazon.com/amazondynamodb/latest/developerguide/capacity-mode.html
    title: "DynamoDB read/write capacity modes"
    checked: 2026-12-23
    expect: ["on-demand", "provisioned"]
  - url: https://docs.aws.amazon.com/amazondynamodb/latest/developerguide/read-write-operations.html
    title: "DynamoDB read and write operations"
    checked: 2026-12-23
    expect: ["4 kb", "strongly consistent", "one-half read unit"]
  - url: https://docs.aws.amazon.com/cli/latest/userguide/cli_dynamodb_code_examples.html
    title: "Amazon DynamoDB examples using AWS CLI"
    checked: 2026-12-23
    expect: ["get-item", "return-consumed-capacity"]
  - url: https://docs.aws.amazon.com/AmazonRDS/latest/AuroraUserGuide/CHAP_Limits.html
    title: "Quotas and constraints for Amazon Aurora"
    checked: 2026-12-23
    expect: ["256 tib", "128 tib", "storage size limits"]
  - url: https://docs.aws.amazon.com/memorydb/latest/devguide/what-is-memorydb.html
    title: "What is Amazon MemoryDB?"
    checked: 2026-12-23
    expect: ["valkey", "redis oss"]
  - url: https://docs.aws.amazon.com/redshift/latest/mgmt/welcome.html
    title: "What is Amazon Redshift?"
    checked: 2026-12-23
    expect: ["data warehouse", "serverless"]
  - url: https://docs.aws.amazon.com/timestream/latest/developerguide/AmazonTimestreamForLiveAnalytics-availability-change.html
    title: "Amazon Timestream for LiveAnalytics availability change"
    checked: 2026-12-23
    expect: ["close new customer access", "6/20/25"]
review:
  expert: { by: "", date: "" }
  second: { by: "", date: "" }
status: draft
---
:::brief 게임 출시에서 네 가지 데이터베이스 workload가 섞입니다
모바일 게임은 player ID로 profile을 조회하고, 구매한 항목의 inventory ledger, 순위표, 야간 retention 보고서를 필요로 합니다. 초기 prototype은 이 작업을 모두 MySQL instance 하나에 넣습니다. 보고서가 충분히 많은 데이터를 scan해 저녁 peak 중 profile 요청이 지연됩니다. 아키텍처 티켓은 각 흐름에 별도 데이터 모델과 성능 확인을 요구합니다.
:::

## 읽기 및 쓰기 계약을 먼저 작성합니다

데이터를 요청하기 전에 애플리케이션이 알고 있는 내용을 설명합니다. profile 조회는 player ID를 알고 item 하나를 읽습니다. leaderboard는 상위 100개 score를 조회하며 업데이트의 짧은 지연을 허용합니다. 구매는 order와 inventory 변경을 함께 기록해야 합니다. retention 보고서는 event history를 scan하고 레코드를 group하며 여러 데이터셋을 join합니다. 각 작업은 요청 형태와 일관성 요구 사항이 다릅니다. 한 작업의 schema를 다른 시스템에 복사하면 새 읽기 및 쓰기 경로의 비용이 커지거나 검증하기 어려워질 수 있습니다.

| 작업 | 후보 | 확인할 이유 |
|---|---|---|
| 안정된 식별자로 player 한 명 조회 또는 업데이트 | DynamoDB | 직접 item 조회와 여러 player key로 트래픽 분산 가능성 |
| 구매 기록 및 관련 inventory 대조 | Amazon RDS 또는 Amazon Aurora | 관계형 schema, join, constraint, transaction 의미 |
| 빠른 메모리 읽기 및 업데이트로 점수 순위 계산 | 호환 engine의 ElastiCache 또는 MemoryDB | 다른 store를 source of truth로 쓸지, 내구성 있는 기본 in-memory database가 필요한지 판단 |
| retention history scan 및 집계 | Redshift 또는 Athena 및 S3 분석 설계 | 분석 작업을 profile 및 구매 경로와 독립적으로 실행 가능 |

Amazon RDS는 관리형 관계형 engine을 제공합니다. 애플리케이션 호환성, SQL 기능, migration 요구 사항에 따라 engine을 선택합니다. Aurora는 MySQL 및 PostgreSQL 호환 engine과 분산 cluster volume을 제공합니다. 지원되는 최대 cluster volume은 engine version에 따라 다릅니다. 현재 AWS 문서는 호환 버전에서 최대 256 TiB, 다른 버전에서는 128 TiB를 포함한 더 낮은 한도를 안내합니다. 계획에 포함한 정확한 engine version에서 extension 지원과 크기 제한을 확인합니다. 막 승인된 구매를 즉시 반영하는 읽기에는 cluster writer를 사용합니다.

leaderboard는 sorted set에 점수를 저장하고 순위 작업을 제공할 수 있습니다. 같은 점수의 player가 있을 때와 업데이트가 두 번 도착할 때 동작을 확인합니다. 내구성 있는 경기 결과 집합에서 순위를 다시 만들 수 있는지 결정합니다. 재생성 가능한 순위는 cache 뒤에 둘 수 있습니다. 메모리 자료 구조를 primary database로 사용하는 stateful 서비스에는 내구성 설계가 필요합니다. Amazon MemoryDB는 Valkey 및 Redis OSS 호환성을 제공합니다. 선택한 engine과 command version이 애플리케이션 client와 맞는지 비교하고 대표 순위 query로 benchmark합니다.

특수 데이터 store는 다른 접근 패턴을 직접 표현할 수 있습니다. Amazon Neptune은 관계를 따라 탐색할 때 적합합니다. Amazon DocumentDB는 기능 호환성을 평가한 뒤 지원되는 MongoDB 호환 문서 workload에 사용할 수 있습니다. Amazon OpenSearch Service는 검색 및 log analytics에 적합합니다. timestamp가 있는 metric에는 time-series 옵션을 평가합니다. Amazon Timestream for LiveAnalytics는 2025년 6월 신규 고객 접근을 종료했습니다. 따라서 새 배포를 설계할 때 사용 가능한 time-series 옵션을 확인합니다.

## 대표 DynamoDB key로 읽기 용량을 측정합니다

서비스가 이미 알고 있는 key를 중심으로 profile table을 설계합니다. partition key가 `playerId`라면 요청 하나로 해당 player의 item을 가져올 수 있습니다. table에 sort key도 있으면 `GetItem`에 두 요소를 모두 전달합니다. 지원 팀이 다른 key로 여러 player를 나열해야 한다면 적절한 query 경로를 만들고 비용과 쓰기 영향을 설계에 포함합니다. 바쁜 하루의 모든 event를 key 하나에 넣지 않습니다. 서로 다른 key 값이 많아도 실제 트래픽이 분산되지 않으면 도움이 되지 않습니다.

[AWS CLI DynamoDB GetItem 예제](https://docs.aws.amazon.com/cli/latest/userguide/cli_dynamodb_code_examples.html)는 item 하나를 가져오고 사용한 read capacity를 표시합니다. 아래 읽기 전용 적용은 string partition key `playerId`가 있고 sort key가 없는 기존 training table을 가정합니다. table 이름, test player ID, 리전을 바꿉니다. 예제 계산에는 4 KB에서 8 KB 사이로 측정한 item을 가진 폐기용 profile을 사용합니다.

```bash
aws dynamodb get-item --region eu-west-1 --table-name PlayersTraining \
  --key '{"playerId":{"S":"player-991"}}' \
  --consistent-read --return-consumed-capacity TOTAL \
  --query 'ConsumedCapacity.{Table:TableName,Units:CapacityUnits}' \
  --output json
```

[DynamoDB 읽기 및 쓰기 가이드](https://docs.aws.amazon.com/amazondynamodb/latest/developerguide/read-write-operations.html)는 4 KB 단위로 item을 읽는다고 설명합니다. 6 KB item은 올림하여 2 unit입니다. 이 예시에서 strongly consistent read는 2 unit을 소비합니다. 같은 item의 eventually consistent read는 1 unit, 같은 크기의 transactional read는 4 unit을 소비합니다. provisioned 모드에서 이런 item을 초당 500회 strongly consistent read하려면 해당 요청에 1,000 read capacity unit이 필요합니다. table 다른 부분과 index의 트래픽에도 capacity가 필요합니다. 읽기 전용 명령은 profile 정보를 출력하지 않고 실제 소비량을 보여 줍니다.

요청 패턴을 예측하기 어려울 때는 on-demand capacity가 유용합니다. 그래도 quota 및 scaling 동작이 있으므로 예상 burst를 실행하고 throttled request와 latency를 모니터링합니다. provisioned 모드에서는 안정적인 수요에 맞춰 capacity를 정의하고 Auto Scaling을 사용할 수 있습니다. 어느 모드에서든 item 크기 분포, peak throughput, index의 write amplification을 모델링합니다. 작은 profile만 사용하는 load test는 큰 inventory attribute를 가진 production table을 대표하지 못합니다.

inventory 설계에서는 과거 item 전체를 포함한 profile 하나를 가져오는 비용과 active loadout만 조회하는 key의 비용을 비교합니다. 제한 확인과 대부분의 게임 화면이 loadout만 필요하다면 보관된 cosmetic과 별도 item일 수 있습니다. 측정에는 실제 직렬화된 attribute 크기를 사용합니다. player data가 첫 read-unit 경계 아래로 충분히 작게 유지되는지와 player가 item을 추가할 때의 변화를 확인합니다. 여러 item에 걸친 변경의 transaction 또는 validation 규칙을 유지합니다.

## transaction과 분석으로 서비스 경계를 확인합니다

훈련 중 synthetic payment와 inventory 변경을 만들어 애플리케이션이 합의된 transaction 계약에 따라 둘 다 기록하는지 확인합니다. 적절한 consistency 설정으로 profile 읽기를 검증합니다. 같은 경기 결과를 두 번 실행하고 순위가 의도한 업데이트 정책을 반영하는지 확인합니다. retention query에 소량의 알려진 event를 넣어 결과를 확인한 뒤 production 크기의 입력을 테스트합니다. 처리 및 거부된 레코드 수와 보고서 cutoff 시간을 포함합니다. 이 증거는 database와 분석 동작을 각각 확인하는 데 도움이 됩니다.

재설계된 애플리케이션과 이전 prototype을 비교하려면 원래 benchmark에서 사용한 동일한 제어 player 트래픽으로 retention 보고서를 실행합니다. 보고서 완료 시간과 profile 요청 latency를 따로 측정합니다. profile database 크기를 바꾸기 전에 공유 ingestion dependency가 포화됐는지 검사합니다. 일부 입력이 늦게 도착해도 독립 야간 보고서가 예상한 구매 및 player history를 사용하는지 확인합니다.

단건 조회 latency 목표가 microsecond 규모라면 accelerator를 선택하기 전에 반복되는 read의 비율과 eventual consistency 허용 여부를 측정합니다. cache miss 또는 strongly consistent read는 underlying DynamoDB table 접근이 필요할 수 있습니다. cache된 요청뿐 아니라 전체 혼합 workload도 비교합니다. 시간이 지나면서 한 item이 훨씬 커지면 접근 모델에서 가능할 경우 profile 경로에서 거의 쓰지 않는 데이터를 분리해 반복 읽기의 크기를 작게 유지합니다.

:::exam-lens 접근 패턴과 정확성 요구 사항을 기준으로 결정합니다
관계형 저장소는 애플리케이션에 필요한 transaction과 join, DynamoDB는 설계된 key 접근, 분석 engine은 큰 scan에 사용합니다. 같은 event history도 서로 다른 표현을 사용해 다른 workload를 지원할 수 있습니다. 요청률을 capacity 추정치로 바꾸기 전에 consistency와 item 크기를 확인합니다.
:::
