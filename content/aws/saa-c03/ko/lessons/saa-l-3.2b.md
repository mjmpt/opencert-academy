---
id: saa-l-3.2b
exam: saa-c03
exam_version: "exam guide revision 1.1 (2026-10-29)"
objective_ids: [saa-3.2]
lang: ko
title: "batch, big data, 이벤트 기반 컴퓨팅: Lambda 크기 조정, AWS Batch, EMR 및 Fargate"
summary: "이벤트 처리, batch scheduling 또는 분산 분석에 AWS 컴퓨팅 모델을 선택하고 처리량과 마감 시간을 측정합니다."
origin: ai-draft
sources:
  - url: https://docs.aws.amazon.com/lambda/latest/dg/gettingstarted-limits.html
    title: "Lambda quotas"
    checked: 2026-12-23
    expect: ["30 minutes", "90 minutes", "10,240 mb"]
  - url: https://docs.aws.amazon.com/lambda/latest/dg/lambda-managed-instances-best-practices.html
    title: "Best practices for Lambda Managed Instances"
    checked: 2026-12-23
    expect: ["90 minutes", "synchronous invocations"]
  - url: https://docs.aws.amazon.com/lambda/latest/dg/configuration-memory.html
    title: "Configuring Lambda function memory"
    checked: 2026-12-23
    expect: ["10,240", "128 mb"]
  - url: https://docs.aws.amazon.com/cli/latest/userguide/cli_lambda_code_examples.html
    title: "Lambda examples using AWS CLI"
    checked: 2026-12-23
    expect: ["get-function-configuration", "get-function-concurrency"]
  - url: https://docs.aws.amazon.com/batch/latest/userguide/what-is-batch.html
    title: "What is AWS Batch?"
    checked: 2026-12-23
    expect: ["batch", "fully managed"]
  - url: https://docs.aws.amazon.com/batch/latest/userguide/compute_environments.html
    title: "Compute environments for AWS Batch"
    checked: 2026-12-23
    expect: ["job queues", "compute environments"]
  - url: https://docs.aws.amazon.com/batch/latest/userguide/job_timeouts.html
    title: "AWS Batch job timeouts"
    checked: 2026-12-23
    expect: ["timeout", "fargate"]
  - url: https://docs.aws.amazon.com/emr/latest/EMR-Serverless-UserGuide/emr-serverless.html
    title: "What is Amazon EMR Serverless?"
    checked: 2026-12-23
    expect: ["spark", "hive"]
  - url: https://docs.aws.amazon.com/AmazonECS/latest/developerguide/AWS_Fargate.html
    title: "AWS Fargate for Amazon ECS"
    checked: 2026-12-23
    expect: ["fargate", "task definition"]
review:
  expert: { by: "", date: "" }
  second: { by: "", date: "" }
status: draft
---
:::brief 세 가지 미디어 workload가 하나의 마감 시간을 공유합니다
미디어 회사는 하루 종일 clip을 받고 매일 아침 품질 보고서를 게시합니다. 새 clip마다 가벼운 metadata 검사가 필요합니다. 전체 transcoding은 입력당 한 시간 넘게 걸릴 수 있고 게시 전에 끝나야 합니다. 보고 팀은 며칠치 event record를 Spark로 집계합니다. 팀은 인프라 작업을 줄이고 실패한 파일을 알려 주며 전달 약속의 용량 가정을 재현하려 합니다.
:::

## 컴퓨팅을 선택하기 전에 작업 형태를 측정합니다

| 요구 사항 | 컴퓨팅 옵션 | 주요 크기 산정 항목 |
|---|---|---|
| 이벤트 도착 시 개별 upload metadata 검증 | AWS Lambda Event Functions | invocation 시간, 메모리, concurrency, event source 동작 |
| retry 및 queue policy를 사용해 관련 container job 여러 개 예약 | AWS Batch | queue 순서, compute environment 용량, job별 vCPU 및 메모리, 마감 시간 |
| 독립적으로 오래 실행하는 container task | AWS Fargate의 Amazon ECS | task CPU 및 메모리, 시작 시간, 애플리케이션 상태, 외부 scheduler 필요성 |
| 기존 분산 Spark aggregation 실행 | Amazon EMR Serverless | worker, 병렬 task, 데이터 배치, 시작과 spill 비용 |

metadata 검사에는 workload에 맞는 event source가 있는 소형 Lambda function을 사용합니다. 입력 object key와 version을 식별자로 기록해 consumer가 이전 결과인지 알아보게 합니다. 파일 하나가 잘못된 형식이면 job 상태에서 파일을 식별해야 합니다. upload가 갑자기 몰리면 event backlog가 생길 수 있습니다. 비동기 흐름에서는 upload 확인 건수 대신 queue 또는 event path의 데이터 나이와 오류를 모니터링합니다.

On-Demand Lambda Event Function은 invocation당 최대 30분을 허용합니다. Lambda Managed Instances는 동기 호출에 최대 30분, 적격 비동기 및 event source mapping 호출에 최대 90분을 허용합니다. Lambda Managed Instances 가이드는 Amazon MQ와 Amazon DocumentDB event source mapping의 예외를 문서화합니다. 동기 caller의 대기 제한은 더 짧을 수 있으므로 function timeout이 전체 요청 timeout을 결정하지 않습니다. 연속 100분 걸리는 transcoding task에는 container 기반 경로를 선택합니다. 90분 미만의 적격 작업에는 Managed Instances 비용과 운영 모델을 task 시간, runtime, event 처리 요건과 비교합니다.

## 메모리를 조정하기 전에 배포된 버전을 확인합니다

[get-function-configuration의 AWS CLI 예제](https://docs.aws.amazon.com/cli/latest/userguide/cli_lambda_code_examples.html)는 function 이름에 버전 번호를 붙여 게시된 버전을 검사합니다. 읽기 전용 예제는 미디어 metadata function에 맞추고 runtime, 메모리, timeout 설정만 선택합니다. 구성된 sandbox profile을 사용하고 게시된 training function version과 Region을 대체합니다. 이 projection은 함수의 환경 설정을 출력에 표시하지 않습니다.

```bash
aws lambda get-function-configuration --region eu-west-1 \
  --function-name 'clip-metadata-training:2' \
  --query '{Version:Version,Runtime:Runtime,MemoryMB:MemorySize,TimeoutSeconds:Timeout}' \
  --output json
```

후보 구성은 새 게시 버전에 있지만 production event source는 이전 버전을 호출하거나 alias를 대상으로 할 수 있으므로 버전이 중요합니다. 연습에서 event source target과 실제 실행된 버전을 기록합니다. 설정된 timeout은 상한입니다. 관측한 실행 시간으로 메모리 크기 조정 효과를 평가합니다.

On-Demand Lambda의 CPU는 메모리에 비례해 할당됩니다. 같은 입력 집합을 처리할 때 512 MB에서 1.2초, 1,024 MB에서 0.5초 걸리는 training run을 가정합니다. 단순화한 memory-duration 단위로 보면 첫 설정은 약 0.6 GB-second, 두 번째는 약 0.5 GB-second를 사용합니다. 실제 청구에는 추가 요소가 포함될 수 있습니다. 대표 파일로 구성 메모리와 청구 duration을 비교합니다. 가장 큰 입력과 느린 dependency 오류도 테스트합니다. downstream API를 기다리는 workload는 CPU 제한 변환보다 메모리 조정 효과가 작을 수 있습니다.

동시성으로 시작 추정치를 계산합니다. function이 초당 200개 요청을 받고 평균 0.5초 실행된다면 이러한 조건에서 안정된 workload는 약 100개의 동시 실행이 필요합니다. 변동을 위한 여유를 더하고 downstream metadata store가 트래픽을 감당하는지 확인합니다. reserved concurrency가 function을 80으로 제한하면 invocation 및 queue 설정에 따라 일부 작업이 throttling되거나 buffer될 수 있습니다. concurrency뿐 아니라 queue age와 완료율도 측정합니다.

## batch queue와 완료 증거를 정의합니다

AWS Batch는 job을 예약합니다. job definition에는 container image와 리소스 같은 요구 사항이 있습니다. job queue는 제출된 job을 연결된 compute environment로 전달합니다. job 유형, 운영 예산, instance 옵션 제어 필요성에 따라 EC2 또는 Fargate 같은 호환 용량을 선택합니다. 게시 작업과 낮은 우선순위 재처리의 scheduling 우선순위가 다르면 queue를 분리합니다. 최대 capacity를 확인하고 작은 단위로 산정한 job이 사용할 수 있는 컴퓨팅 리소스에 맞는지 확인합니다.

capacity를 기다리는 시간과 처리 시간은 따로 측정합니다. compute function이 정상이어도 startup 또는 queue 대기가 대부분의 window를 소비하면 job은 마감을 놓칠 수 있습니다. 마지막 upload가 03:00에 도착하고 게시가 06:00이라고 가정합니다. 15분 대기, 100분 처리, 20분 검증이면 135분이 걸려 복구에 45분만 남습니다. 전체 재실행은 마감을 놓칠 수 있습니다. encoder가 지원한다면 복구 가능한 checkpoint를 저장하거나 작업을 partition합니다. 성공한 retry가 부분 또는 중복 asset을 게시하지 않아야 합니다.

각 encoder에 vCPU 네 개가 필요하고 queue가 12개를 동시에 실행해야 한다면 해당 job에 사용 가능한 vCPU가 최소 48개인 compute 계획이 필요합니다. 선택한 worker가 job별 메모리 요건을 만족하고 output storage가 동시 쓰기를 수용한다고도 가정합니다. queue 및 실행 중인 encoder 수와 가장 오래된 job 대기 시간을 모니터링합니다. 이를 통해 capacity 한계와 단일 대형 입력으로 인한 지연을 구분합니다.

문서화된 동작에 따라 job timeout과 retry를 설정합니다. [AWS Batch timeout 가이드](https://docs.aws.amazon.com/batch/latest/userguide/job_timeouts.html)는 policy에 따라 다시 시도할 수 있는 실패 attempt와 timeout을 초과해 AWS Batch가 종료하여 retry하지 않는 job을 구분합니다. Fargate job은 14일을 넘겨 실행된다고 기대하면 안 됩니다. 미디어 job은 더 짧지만 취소, retry, 중간 output 정리는 명시적으로 측정해야 합니다.

## 컴퓨팅 준비와 별도로 Spark 결과를 입증합니다

EMR Serverless는 팀이 운영할 cluster 없이 Spark 및 Hive 같은 지원 framework의 runtime을 제공합니다. 품질 보고서에서는 Spark application을 S3 입력, 실행 권한, output 형식에 연결합니다. 최근 며칠만 읽을 때 날짜별 입력 partition은 작업량을 줄일 수 있습니다. 데이터 layout과 skew에 따라 성능은 달라질 수 있습니다. 성공한 job 상태는 query가 성공적으로 끝났음을 나타냅니다. 결과를 검증하려면 행 수와 작고 제어된 데이터셋의 참조 집계를 확인합니다.

그런 다음 metadata 검사 duration 분포, 가장 오래되거나 오래 실행되는 Batch job, Spark job output과 종료 시간을 기록합니다. 늦은 입력과 capacity 압력을 포함한 훈련을 실행합니다. 게시 마감을 계속 충족할 수 있는지, 합의한 cutoff를 적용해야 하는지 확인합니다. 각 workload에서 측정한 제한 요소와 컴퓨팅 옵션을 비교합니다.

:::exam-lens 실행 시간, 패키징, 예약 방식을 맞춥니다
invocation 및 caller 제한에 맞는 event-driven 처리에는 Lambda가 적합합니다. Fargate는 container 컴퓨팅을 제공하고 Batch는 job scheduling과 queue를 추가합니다. EMR Serverless는 지원되는 분산 분석 framework에 적합합니다. queue 대기, startup, 처리, validation 시간을 포함해 마감을 검증합니다.
:::
