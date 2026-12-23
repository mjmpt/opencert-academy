---
id: saa-l-3.5
exam: saa-c03
exam_version: "exam guide revision 1.1 (2026-10-29)"
objective_ids: [saa-3.5]
lang: ko
title: "데이터 수집 및 스트리밍: Kinesis, Firehose, MSK와 수집 패턴"
summary: "수집 패턴을 선택하고 초당 레코드 수와 바이트를 기준으로 stream을 산정하며 부분 성공한 producer batch를 처리합니다."
origin: ai-draft
sources:
  - url: https://docs.aws.amazon.com/streams/latest/dev/introduction.html
    title: "What is Amazon Kinesis Data Streams?"
    checked: 2026-12-23
    expect: ["data streams", "shard"]
  - url: https://docs.aws.amazon.com/streams/latest/dev/service-sizes-and-limits.html
    title: "Amazon Kinesis Data Streams quotas and limits"
    checked: 2026-12-23
    expect: ["1,000 records/sec", "10 mib"]
  - url: https://docs.aws.amazon.com/streams/latest/dev/developing-producers-with-sdk.html
    title: "Develop Kinesis Data Streams producers"
    checked: 2026-12-23
    expect: ["failedrecordcount", "partition key"]
  - url: https://docs.aws.amazon.com/cli/latest/reference/kinesis/put-records.html
    title: "AWS CLI reference: kinesis put-records"
    checked: 2026-12-23
    expect: ["raw-in-base64-out", "partitionkey"]
  - url: https://docs.aws.amazon.com/firehose/latest/dev/what-is-this-service.html
    title: "What is Amazon Data Firehose?"
    checked: 2026-12-23
    expect: ["apache iceberg", "deliver"]
  - url: https://docs.aws.amazon.com/msk/latest/developerguide/what-is-msk.html
    title: "What is Amazon MSK?"
    checked: 2026-12-23
    expect: ["apache kafka", "msk serverless"]
review:
  expert: { by: "", date: "" }
  second: { by: "", date: "" }
status: draft
---
:::brief 매분 시작 시점에 계량기 읽기 데이터가 데이터베이스를 압도합니다
계량기 200만 대가 매분 측정값을 보냅니다. 회사는 몇 초 안에 알림을 내고 나중에 분석할 내구성 있는 사본도 보관해야 합니다. 현재는 요청마다 관계형 데이터베이스에 연결합니다. 많은 장치가 동시에 보고하면 worker가 느려집니다. 티켓은 독립적인 알림 및 보관 consumer, 누락 작업 재생 방법, 레코드 수와 데이터 양을 모두 처리할 용량을 요구합니다.
:::

## 이벤트를 누가 읽고 언제 도착해야 하는지 결정합니다

batch 작업은 일일 export를 받아 전체 파일을 처리할 수 있습니다. 스트리밍 작업은 이벤트가 도착하는 동안 동작해야 합니다. 알림 마감과 보관 대상에 대해 별도 목표를 둡니다. 알림은 각 측정값을 몇 초 내에 검사해야 할 수 있습니다. 분석가가 buffer만큼 기다릴 수 있다면 S3 전달 job은 여러 이벤트를 더 큰 객체로 묶을 수 있습니다. consumer가 중복을 탐지하고 늦은 이벤트를 처리할 수 있도록 장치 ID, 이벤트 ID, 장치 기록 시각을 저장합니다.

| 요구 사항 | 서비스 또는 패턴 | 확인할 내용 |
|---|---|---|
| 여러 consumer가 독립적인 replay와 checkpoint 필요 | Kinesis Data Streams 또는 Amazon MSK | 각 consumer가 설정된 retention 기간 안에 재개할 수 있는지 |
| 기존 producer와 consumer가 Kafka API 사용 | Amazon MSK | 메시지 key, topic 및 partition 계획, consumer group 동작, client 호환성 |
| buffer가 있는 stream 데이터를 S3 대상으로 전달 | Amazon Data Firehose | 전달 시간, 형식 변환 결과, 전달 실패 기록 |
| 측정값을 임계값과 결합하고 이동 window 계산 | Managed Service for Apache Flink 같은 stream processing consumer | 늦거나 중복된 측정값에 대한 output과 window 지연 규칙 |
| 여러 worker 중 하나에 작업 단위 할당 | Amazon SQS | 확인 처리와 반복 안전한 처리 |

Kinesis Data Streams는 retention 기간 동안 독립 consumer가 데이터를 읽도록 보관합니다. consumer들이 읽기 처리량을 공유하는지, 별도 처리량과 비용이 있는 enhanced fan-out을 사용하는지 확인합니다. Amazon MSK는 기존 애플리케이션을 위해 Kafka 프로토콜과 생태계를 유지합니다. consumer group offset은 replay 모델의 일부입니다. Amazon Data Firehose는 지원 대상에 관리형 전달을 제공하고 지원되는 데이터 변환도 할 수 있습니다. 독립 replay가 필요한 애플리케이션 consumer를 위해 stream 또는 다른 권위 있는 원본을 유지합니다. Firehose 전달 buffer 시간은 stream을 직접 읽는 지연 민감 consumer의 시간과 다릅니다.

## 두 throughput 한계를 모두 산정하고 분포를 확인합니다

제출이 고르게 분산되면 분당 200만 레코드는 초당 약 33,333개입니다. 레코드당 500바이트라면 초당 약 1,670만 바이트입니다. provisioned 모드에서 shard 하나는 쓰기 기준 초당 최대 1,000개 레코드 또는 초당 1MB를 지원합니다. 바이트율 계산에는 약 17개 shard면 충분할 수 있지만 레코드 수 제한으로는 최소 34개가 필요합니다. 이는 피크, 재시도, 불균등한 partition key에 대비하기 전의 하한입니다. 분 시작 시 평균보다 두 배 빠르게 레코드가 들어오고 데이터 양도 같은 비율로 늘면 레코드 수 제한만 고려해도 약 67개 shard가 필요합니다.

장치 식별자를 기반으로 한 partition key는 서로 다른 key 값을 많이 제공합니다. 실제 관측 트래픽 분포를 확인합니다. 유난히 자주 보내는 장치 하나가 해당 shard에 과도한 수요를 만들 수 있습니다. 관련 처리가 필요한 이벤트를 연결할 식별자를 사용하고 consumer가 도착 순서가 바뀐 이벤트를 알아볼 수 있도록 이벤트 timestamp 또는 장치별 sequence 값을 저장합니다. AWS는 Kinesis Data Streams 개별 데이터 payload를 최대 10 MiB까지 허용하며, 큰 레코드 지원을 burst capacity로 설명합니다. 더 큰 샘플을 전달할 방법은 실제 지속 쓰기 제한과 레코드 크기 분포로 결정합니다. on-demand capacity는 용량 관리 모델을 바꾸지만 quota, hot key, 예상 트래픽 증가도 고려해야 합니다.

용량을 측정할 때 평균 처리율과 가장 큰 짧은 피크를 기록합니다. 평균 초당 33,333개 측정값을 수집하는 서비스도 장치들이 같은 시각 경계에 맞춰 보고하면 훨씬 큰 batch를 받을 수 있습니다. 장치 플릿이 허용한다면 전송 시각을 분산하고 그에 따른 피크를 비교합니다. consumer가 backlog를 복구할 수 있도록 용량 일부를 비워 둡니다. throttling과 가장 오래된 미처리 측정값의 나이를 따로 기록하여 쓰기 경로 용량 증가가 느린 알림 애플리케이션을 가리지 않게 합니다.

## 공급업체 batch 예제를 교육용 레코드로 실행합니다

[AWS CLI Kinesis PutRecords 예제](https://docs.aws.amazon.com/cli/latest/reference/kinesis/put-records.html#examples)는 서로 다른 partition key의 레코드를 한 번에 전송합니다. 이 예제는 학습자가 샌드박스에 이미 만든 stream과 폐기 가능한 계량기 이벤트 두 개를 사용합니다. 예시 stream 이름과 리전을 바꿉니다. raw input 설정을 사용하면 JSON 컨테이너가 각 레코드를 문자열로 전달하고 CLI가 이를 binary data로 보낼 수 있습니다.

```bash
aws kinesis put-records --region eu-west-1 --stream-name meter-training \
  --cli-binary-format raw-in-base64-out \
  --records '[{"Data":"{\"eventId\":\"E-001\",\"kwh\":1.82}","PartitionKey":"meter-4417"},{"Data":"{\"eventId\":\"E-002\",\"kwh\":2.04}","PartitionKey":"meter-7025"}]'
```

[AWS producer 가이드](https://docs.aws.amazon.com/streams/latest/dev/developing-producers-with-sdk.html)는 성공과 실패 레코드가 섞인 batch를 보여 줍니다. 이 시뮬레이션 결과는 같은 응답 형식을 사용합니다. 첫 입력은 성공했고 두 번째는 shard 처리량 오류를 반환했습니다. 응답 순서로 각 결과를 원래 입력과 연결할 수 있습니다.

```json
{
  "FailedRecordCount": 1,
  "Records": [
    {"SequenceNumber": "21269319989900637946712965403778482371", "ShardId": "shardId-000000000001"},
    {"ErrorCode": "ProvisionedThroughputExceededException", "ErrorMessage": "Write capacity exceeded"}
  ]
}
```

적절한 backoff 후 실패한 입력만 다시 시도하고 이벤트 ID는 유지합니다. 전체 batch를 재전송하면 이미 승인된 레코드가 중복될 수 있습니다. client가 응답 전체를 잃으면 결과가 불확실할 수 있으므로 consumer는 이벤트 ID로 반복 처리에 안전해야 합니다. 이후에 성공한 레코드가 이전 레코드의 재시도보다 먼저 stream에 도달할 수 있습니다. 순서 변경을 허용할 수 없는 요구 사항에 맞는 순서 설계를 사용합니다.

```oca-lab
{
  "id": "saa-l-3-5-batch-retry",
  "type": "branch",
  "title": "부분 성공한 Kinesis batch 처리",
  "prompt": "AWS CLI 예제가 sequence number 하나와 throughput 오류 하나를 반환했습니다. 다음에 보낼 항목과 consumer의 중복 처리 방법을 결정하세요.",
  "trademark": "Amazon Kinesis와 AWS는 Amazon.com, Inc. 또는 그 계열사의 상표입니다. OpenCert Academy는 AWS와 제휴하지 않습니다.",
  "start": "response",
  "nodes": {
    "response": {
      "prompt": "E-001은 성공했고 E-002는 throughput 오류를 반환했습니다. 다음으로 무엇을 보냅니까?",
      "choices": [
        {"label":"backoff 후 같은 이벤트 ID로 E-002를 재시도","verdict":"best","explain":"응답에서 실패한 입력을 확인할 수 있습니다. 재시도 사이에도 이벤트 ID를 유지합니다.","next":"duplicate"},
        {"label":"두 이벤트를 즉시 다시 전송","verdict":"avoid","explain":"승인된 이벤트가 다시 전달될 수 있고 즉시 재시도하면 부하가 증가할 수 있습니다.","next":"response"}
      ]
    },
    "duplicate": {
      "prompt": "네트워크 중단 후 consumer가 E-002를 두 번 받았습니다. 효과를 어떻게 적용해야 합니까?",
      "choices": [
        {"label":"E-002를 내구성 있는 처리 기록과 비교","verdict":"best","explain":"안정적인 이벤트 ID를 사용하면 다른 결과를 쓰기 전에 consumer가 중복 전달을 탐지할 수 있습니다."},
        {"label":"두 번째 전달을 새로운 계량기 측정값으로 취급","verdict":"avoid","explain":"중복 전달은 원래 이벤트의 재시도일 수 있습니다. 적용 전에 이벤트 ID를 확인합니다.","next":"duplicate"}
      ]
    }
  }
}
```

## 피크 시간에 두 consumer 경로를 모두 관찰합니다

throttling으로 제한된 producer 레코드, 각 알림 consumer의 데이터 나이, 아직 보관하지 않은 가장 오래된 데이터를 기록합니다. producer 작업 성공이 두 대상이 모두 레코드를 처리했다는 뜻은 아닙니다. pipeline을 통해 ID를 알고 있는 테스트 window를 전달합니다. 범위 밖 측정값에 대해 예상 알림 결과를 비교하고 보관 대상에서 예상 ID를 셉니다. 저장된 consumer 위치에서 일부를 다시 실행하면서 중복 알림을 방지합니다. 의도한 이벤트 시간 window 이후에 도착한 측정값도 포함하고, 합의된 정책대로 애플리케이션이 처리하는지 확인합니다.

필요한 producer 및 consumer 작업으로 접근을 제한합니다. upstream 성공 뒤 대상이 레코드를 거부할 수 있다면 이벤트 상태를 내구성 있게 저장하거나 downstream reconciliation을 수행합니다. 팀이 사용 가능한 replay window 내에서 따라잡도록 retention 및 복구 목표를 정합니다. 알림까지 걸린 시간, 보관 객체까지 걸린 시간, replay 결과를 따로 기록합니다.

교육 데이터셋에 범위 안의 측정값, 알림 임계값을 넘는 측정값, 중복 이벤트를 포함합니다. 임계값 검사에서 알림이 하나 발생하고 archive에 서로 다른 이벤트 ID 두 개가 있다면 예상한 측정값과 일치하는지 확인합니다. 의도적으로 지연된 입력으로 다시 테스트합니다. 그 입력이 이미 계산한 window를 갱신하는지 별도 지연 레코드 처리 경로로 가는지 문서화합니다.

:::exam-lens replay, 전달, 용량을 따로 확인합니다
consumer가 checkpoint와 replay를 필요로 하면 보존 stream을 사용합니다. 지원 대상에 대한 전달 자동화가 핵심이면 Firehose를 사용합니다. provisioned stream은 초당 레코드와 바이트를 모두 기준으로 산정한 뒤 편중과 피크를 확인합니다. batch 쓰기에서는 각 입력의 결과를 검사합니다.
:::
