---
id: saa-l-4.3
exam: saa-c03
exam_version: "exam guide revision 1.1 (2026-10-29)"
objective_ids: [saa-4.3]
lang: ko
title: "비용 최적화 데이터베이스: 용량 모드, serverless 옵션 및 약정"
summary: "On-Demand 용량, serverless pause, cache, 가격 약정을 비교하기 전에 데이터베이스 사용률과 애플리케이션 지연을 측정합니다."
origin: ai-draft
sources:
  - url: https://docs.aws.amazon.com/AmazonCloudWatch/latest/monitoring/Database-Insights.html
    title: "CloudWatch Database Insights"
    checked: 2026-12-23
    expect: ["database insights", "performance"]
  - url: https://docs.aws.amazon.com/amazondynamodb/latest/developerguide/on-demand-capacity-mode.html
    title: "DynamoDB on-demand capacity mode"
    checked: 2026-12-23
    expect: ["previous peak", "read request units"]
  - url: https://docs.aws.amazon.com/amazondynamodb/latest/developerguide/capacity-mode.html
    title: "DynamoDB read/write capacity modes"
    checked: 2026-12-23
    expect: ["on-demand", "provisioned"]
  - url: https://docs.aws.amazon.com/amazondynamodb/latest/developerguide/TTL.html
    title: "Using Time To Live in DynamoDB"
    checked: 2026-12-23
    expect: ["few days", "unix epoch time"]
  - url: https://docs.aws.amazon.com/AmazonRDS/latest/AuroraUserGuide/aurora-serverless-v2-auto-pause.html
    title: "Scaling to zero ACUs with automatic pause and resume for Aurora serverless"
    checked: 2026-12-23
    expect: ["rds proxy", "zero acus"]
  - url: https://docs.aws.amazon.com/cli/latest/reference/rds/describe-db-clusters.html
    title: "AWS CLI reference: describe-db-clusters"
    checked: 2026-12-23
    expect: ["serverlessv2scalingconfiguration", "secondsuntilautopause"]
  - url: https://docs.aws.amazon.com/AmazonRDS/latest/AuroraUserGuide/Aurora.Overview.StorageReliability.html
    title: "Amazon Aurora storage"
    checked: 2026-12-23
    expect: ["i/o-optimized", "cluster volume"]
  - url: https://docs.aws.amazon.com/savingsplans/latest/userguide/plan-types.html
    title: "AWS Savings Plans types"
    checked: 2026-12-23
    expect: ["database savings plans", "dynamodb"]
review:
  expert: { by: "", date: "" }
  second: { by: "", date: "" }
status: draft
---
:::brief 데이터베이스 세 개에 비용이 들지만 하나만 계속 바쁩니다
소프트웨어 회사는 RDS PostgreSQL 운영 데이터베이스, DynamoDB session table, Aurora 개발 cluster를 실행합니다. 월 평균을 보면 운영 CPU는 한가해 보이지만 재무 보고서에서 월말에 부하가 급증합니다. session table은 평일 피크 후 사용량이 낮은 시간이 길게 이어집니다. 개발자는 Aurora를 하루 몇 시간만 사용합니다. 티켓은 고객 timeout을 늘리거나 월 결산 능력을 잃지 않고 비용을 낮추도록 요구합니다.
:::

## 각 workload의 비용 원인을 비교합니다

compute, 요청, 스토리지, I/O, 데이터 이동, 보존된 backup을 살펴봅니다. 기본 데이터베이스를 줄여 절감될 것이라 보기 전에 추가 replica 또는 cache 비용을 포함합니다. 대표적인 활성 부하에서 보고 및 failover를 감당할 예산을 유지합니다. 예를 들어 월 평균 CPU가 20%인 데이터베이스도 중요한 보고 구간에 포화에 가깝거나 진짜 병목이 메모리 압력이라면 적정 크기일 수 있습니다. CloudWatch Database Insights와 애플리케이션 지표를 사용해 피크에 발생하는 작업을 파악합니다. 기본 데이터베이스를 더 크게 약정하기 전에 index된 query 또는 보고서 이동을 비교합니다.

| Workload 동작 | 후보 | 비교할 내용 |
|---|---|---|
| 예측 가능하고 지속적인 리소스 사용의 transaction workload | 적정 크기로 조정한 provisioned RDS 또는 Aurora와 적격 가격 옵션 | 보고 피크 이후의 CPU, waits, 스토리지 I/O, 사용률 |
| DynamoDB table의 불확실하거나 간헐적인 읽기 및 쓰기 | On-demand capacity | 실제 요청 구성 비용, 이전 peak, 측정한 throttling |
| 매일 peak가 있는 예측 가능한 DynamoDB 기준선 | Auto Scaling 또는 적절한 일정이 있는 provisioned capacity | provisioned 및 사용 units, peak 시작 후 첫 몇 분의 capacity |
| 몇 시간 동안 유휴 상태인 개발 cluster | 지원되는 Aurora Serverless v2 pause 및 resume | 실제 capacity, 유휴 구간, 재연결 latency |
| 바쁜 primary에서 반복되는 오래된 데이터 허용 읽기 | 측정 기반 cache 테스트 | 추가 cache 비용, latency, hit rate, cold start 영향 |

일부 보고서는 보고서와 cutoff가 비동기 업데이트를 허용한다면 replica에서 실행할 수 있습니다. 다른 작업은 warehouse 또는 선별된 S3 export 같은 별도 분석 경로로 옮길 수 있습니다. 월말 연습에서 동일한 보고서 합계와 애플리케이션 응답 시간을 모두 확인합니다. reader는 compute와 기타 비용을 더할 수 있으므로 기존 구성과 총 지출을 비교합니다. Aurora cluster에서는 같은 workload에 대해 Aurora Standard I/O 비용과 Aurora I/O-Optimized의 전체 인스턴스 및 스토리지 비용을 비교합니다.

## 요청 이력으로 session 용량을 산정합니다

DynamoDB On-Demand capacity는 read 및 write request unit을 기준으로 청구됩니다. 실제 table class, item 크기, 리전 배치의 현재 적격성과 가격을 확인합니다. session item이 커지거나 index가 write를 추가하면 같은 event rate에서도 요청 unit 소비가 달라질 수 있습니다. provisioned 모드는 설정된 처리량 용량에 과금합니다. Auto Scaling은 목표 사용량을 따라갈 수 있지만 매일 같은 시각에 시작하는 burst를 즉시 알지는 못합니다. 트래픽 이력으로 필요한 용량 window를 설계하고 실제 throttling 및 latency와 비교합니다. On-demand는 트래픽에 맞춰 확장되지만 scaling 동작과 서비스 한계는 여전히 고려해야 합니다.

만료될 수 있는 세션에는 DynamoDB Time To Live (TTL)를 활성화합니다. 만료 시간은 Unix epoch 초를 담은 DynamoDB Number로 저장합니다. 만료 시점과 실제 삭제 시점은 별개입니다. TTL 삭제는 며칠 안에 일어날 수 있으므로 읽을 때 애플리케이션이 세션 만료 여부를 적용해야 합니다. 정리가 완료될 때까지 유지되는 스토리지를 추정합니다. 테이블이 다른 리전에 복제되면 선택한 global table 모드의 TTL 지원 및 비용, 복제된 삭제 비용을 확인합니다.

## 개발 cluster의 pause 구성을 확인합니다

AWS는 지원되는 engine 구성에서 [Aurora를 zero ACU로 확장](https://docs.aws.amazon.com/AmazonRDS/latest/AuroraUserGuide/aurora-serverless-v2-auto-pause.html)하는 기능을 문서화합니다. workload가 resume 시간을 허용하는 적격 cluster는 최소값을 0으로 설정합니다. 최소 capacity 0.5 ACU는 0이 아닌 하한을 유지합니다. 연결된 RDS Proxy가 열린 연결을 유지하는 경우 등 일부 연결이나 구성은 자동 pause를 막습니다. 개발 용도로 쓰인다는 이유만으로 compute가 멈춘다고 가정하지 말고 실제 cluster 설정과 관측 활동을 확인합니다.

[AWS CLI describe-db-clusters 참조](https://docs.aws.amazon.com/cli/latest/reference/rds/describe-db-clusters.html)는 이 값을 `ServerlessV2ScalingConfiguration` 아래에 문서화합니다. 이 읽기 전용 예제는 이미 있는 training cluster를 가정합니다. 예시 cluster 이름과 리전을 sandbox 값으로 바꿉니다.

```bash
aws rds describe-db-clusters --region eu-west-1 \
  --db-cluster-identifier dev-training \
  --query 'DBClusters[0].{Cluster:DBClusterIdentifier,Minimum:ServerlessV2ScalingConfiguration.MinCapacity,Maximum:ServerlessV2ScalingConfiguration.MaxCapacity,PauseAfterSeconds:ServerlessV2ScalingConfiguration.SecondsUntilAutoPause}' \
  --output json
```

지원되는 최소값 0과 idle interval을 설정했다면 실제로 instance가 언제 pause되는지 테스트합니다. Database Insights 및 cluster capacity 지표를 확인하고 첫 연결부터 resume 후 성공한 query까지의 시간을 기록합니다. 비교에는 storage, backup, 기타 지속 비용도 포함합니다. probe가 매분 재연결하면 원래 유휴 상태여야 할 개발 데이터베이스의 동작을 바꿀 수 있습니다. 유휴 compute가 얼마나 절감되는지 판단하기 전에 운영과 유사한 연결 패턴으로 테스트합니다.

## workload가 안정된 뒤 약정을 검토합니다

Reserved DB Instances는 약관에 따라 일치하는 적격 RDS 사용량에 청구 할인 혜택을 제공합니다. AWS는 나열된 데이터베이스 서비스와 현재 instance generation의 적격 사용량에 Database Savings Plans도 제공합니다. 조직의 계획된 변경과 플랜 할인 coverage 및 적격 사용량을 비교합니다. 약정으로 데이터베이스 청구서의 다른 항목까지 사라지는 것은 아닙니다. 현재 사용량의 eligibility를 확인하고 object storage, snapshot, transfer 비용을 약정 기준선에 넣지 않습니다. 예측과 가정을 승인 기록에 보관합니다.

pilot 이후 월말 query 응답, 최종 사용자 latency, DynamoDB 소비, 개발 capacity를 검토합니다. 동일한 workload 및 보존 기간 기준으로 비용을 비교합니다. 한 line item은 저렴해져도 다른 서비스로 처리를 넘겨 더 많은 비용이 들 수 있습니다. 절감으로 표시하기 전에 cache, 데이터 전송, 분석 scan, 보존 snapshot까지 포함합니다. 계획이 유지되는 backup에서 복구할 수 있는 능력을 보존하는지 확인합니다.

:::exam-lens 사용하지 않는 리소스를 찾아 지출을 줄입니다
측정된 요청 수요를 기준으로 DynamoDB capacity mode를 선택합니다. workload와 cluster가 지원하는 경우 Aurora Serverless v2 scaling 및 pause를 사용합니다. 실제 query 패턴에 저렴한 읽기와 replica를 맞춥니다. 필요한 capacity를 확인한 뒤 가격 약정을 마지막 단계로 둡니다.
:::

## 유지보수 창과 복구 연습 비용을 포함합니다

다음 달 데이터베이스 비용을 비교하기 전에 각 training cluster를 workload별로 tag하고 replay, snapshot restore, schema migration, replica 테스트가 포함된 청구 기간을 기록합니다. cluster는 평범한 야간보다 검증 중 훨씬 많은 read를 처리할 수 있습니다. 월 비용을 예측할 때 해당 활동과 정상 트래픽 패턴을 함께 계산합니다. 예상 사용자 증가에 따른 별도 추정도 유지합니다.

개발 cluster에서 유휴 시간 이후 첫 연결 시도부터 성공 query까지 걸리는 시간을 측정합니다. 애플리케이션 응답 시간에는 별도 승인 기준을 설정합니다. pause는 compute 소비를 줄이면서 재시도로 첫 요청을 늦출 수 있습니다. 개발자 workflow가 그 지연을 허용한다면 해당 환경에 구성을 유지하고 유휴 구간이 계속 발생하는지 주기적으로 확인합니다.
