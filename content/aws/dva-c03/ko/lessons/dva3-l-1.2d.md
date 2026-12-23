---
id: dva3-l-1.2d
exam: dva-c03
exam_version: DVA-C03, in use beginning 2026-12-01
objective_ids:
- dva3-1.2
lang: ko
title: Lambda 이벤트 소스로 거의 실시간 데이터 처리하기
summary: SQS, Kinesis, DynamoDB Streams용 이벤트 소스 매핑, 배치 크기와 윈도우, 이벤트 필터링, 오류 제어, S3와 API 이벤트용 Lambda를 다룹니다.
sources:
- url: https://docs.aws.amazon.com/lambda/latest/dg/invocation-eventsourcemapping.html
  title: How Lambda processes records from stream and queue-based event sources
  checked: 2026-12-13
  expect:
  - event source mapping
  - batch
- url: https://docs.aws.amazon.com/lambda/latest/dg/with-sqs.html
  title: Using Lambda with Amazon SQS
  checked: 2026-12-13
  expect:
  - visibility timeout
  - batch size
  - maximum concurrency
- url: https://docs.aws.amazon.com/lambda/latest/dg/with-kinesis.html
  title: Using Lambda with Amazon Kinesis Data Streams
  checked: 2026-12-13
  expect:
  - shard
  - parallelization factor
- url: https://docs.aws.amazon.com/lambda/latest/dg/with-ddb.html
  title: Using Lambda with Amazon DynamoDB
  checked: 2026-12-13
  expect:
  - trim_horizon
- url: https://docs.aws.amazon.com/lambda/latest/dg/invocation-eventfiltering.html
  title: Control which events Lambda sends to your function
  checked: 2026-12-13
  expect:
  - filter
---

:::brief 잘못된 SQS 레코드 하나가 전체 Lambda 배치 재시도를 유발했습니다
결제 팀은 모든 카드 거래를 DynamoDB 테이블에 저장하고, 결제 서비스에 코드를 추가하지 않고도 각 쓰기 직후 몇 초 안에 사기 검사를 실행하기를 원합니다. Kinesis 스트림에서 들어오는 두 번째 피드에는 웹 클릭스트림 이벤트가 있으며, 이를 1분마다 한 번씩 요약해야 합니다. 세 번째 큐에는 이미지 작업이 쌓여 있는데, 이 작업들이 하위 API에 과부하를 주면 안 됩니다. 세 가지 모두 Lambda **이벤트 소스 매핑**으로 해결할 수 있지만, 소스마다 배치, 순서, 오류 규칙이 다릅니다.
:::

## SQS, Kinesis, DynamoDB Streams 이벤트 소스 매핑 구성하기

### 이벤트 소스 매핑이란

**이벤트 소스 매핑(ESM)**은 **소스에서 대신 읽어 오고** 배치 단위로 함수를 호출하는 Lambda 리소스입니다. 폴링 루프를 직접 작성할 필요가 없습니다. Lambda가 소스(SQS, Kinesis, DynamoDB Streams, Amazon MQ, Kafka 등)를 폴링하여 배치를 만들고, 그 배치로 함수를 동기 방식으로 호출합니다. 성공하면 메시지를 삭제하거나 읽기 위치를 앞으로 옮깁니다. 실행 역할에는 소스에서 읽을 수 있는 권한이 있어야 합니다(예: `sqs:ReceiveMessage`, `sqs:DeleteMessage`, `sqs:GetQueueAttributes`, 또는 Kinesis 읽기 작업).

ESM은 함수를 동기 방식으로 호출하므로, 오류는 폴러에게 반환되고 재시도 여부는 폴러가 결정합니다. 아래에서 소스마다 동작이 다른 이유가 여기에 있습니다.

### 공통 설정

- **배치 크기**: 한 번의 호출로 보낼 최대 레코드 수입니다. 배치가 크면 호출 횟수와 비용이 줄지만, 실패한 레코드 하나가 더 많은 레코드에 영향을 줄 수 있고, 페이로드는 호출 크기 한도(동기 페이로드는 6MB)를 넘지 않아야 합니다.
- **배치 윈도우**(`MaximumBatchingWindowInSeconds`): 느린 소스에서 더 큰 배치를 만들기 위해, 호출 전에 Lambda가 레코드를 모으는 시간입니다. 윈도우가 길수록 호출 횟수는 줄지만 지연 시간이 늘어납니다.
- **필터 조건**: 어떤 레코드가 함수를 호출할지 고르는 JSON 패턴입니다(EventBridge 패턴과 비슷합니다). 조건에 맞지 않는 레코드는 호출 없이 버려지며(큐라면 삭제됩니다), 그만큼 비용을 아낍니다.
- **실패 시 대상**, **최대 재시도 횟수**, 스트림용 **최대 레코드 수명**입니다.

### 이벤트 소스로서의 SQS

Lambda는 큐 깊이에 맞춰 폴러의 수를 늘립니다. 함수는 큐의 가시성 제한 시간 안에 배치를 처리할 수 있어야 하므로, 가시성 제한 시간을 함수 제한 시간보다 길게 설정하십시오. 함수가 실패하면 배치 전체가 다시 보이게 됩니다(부분 배치 응답을 사용하면 이를 줄일 수 있습니다). `maxReceiveCount`를 초과한 메시지는 큐의 DLQ로 이동합니다.

매핑의 **최대 동시성**은 SQS 소스 하나가 발생시킬 수 있는 동시 호출 수를 제한합니다. 함수 전체의 예약된 동시성을 낮추지 않고도 하위 시스템을 보호할 때 사용합니다. 표준 큐는 최소 한 번 전달(at-least-once)을 보장하므로 핸들러는 멱등이어야 합니다. FIFO 큐에서는 Lambda가 같은 메시지 그룹의 메시지를 순서대로 처리합니다.

### 이벤트 소스로서의 Kinesis와 DynamoDB Streams

스트림은 샤드 단위로 순서가 보장됩니다. Lambda는 각 샤드를 한 번에 한 배치씩, 순서대로 읽습니다. 따라서 다음 사항을 알아 두어야 합니다.

- 실패한 배치는 **그 샤드를 막습니다**. Lambda는 같은 레코드를 성공하거나 스트림에서 만료될 때까지 계속 재시도합니다. 문제가 있는 레코드 하나가 뒤의 모든 레코드를 지연시킬 수 있습니다.
- 피해를 제한하는 설정은 다음과 같습니다. **최대 재시도 횟수**, **최대 레코드 수명**, **함수 오류 시 배치 분할**(잘못된 레코드를 분리하려고 실패한 배치를 둘로 나눕니다), **부분 배치 응답**(처음 실패한 시퀀스 번호를 보고합니다), 그리고 **실패 시 대상**(SQS 큐나 SNS 토픽으로, 실패한 배치의 메타데이터를 받아 스트림에서 레코드를 다시 가져올 수 있게 합니다)입니다.
- **병렬화 계수**(1에서 10)는 샤드마다 배치를 둘 이상 동시에 처리하되, 파티션 키별 순서는 유지합니다.
- **시작 위치**: `TRIM_HORIZON`(가장 오래된 레코드부터), `LATEST`(새 레코드만), `AT_TIMESTAMP`(Kinesis만 해당)입니다.
- **텀블링 윈도우**를 쓰면 Lambda가 배치 사이로 상태를 넘기면서, 고정된 윈도우(예: 분당 건수) 단위로 여러 호출에 걸쳐 집계할 수 있습니다.

DynamoDB Streams는 테이블의 변경 사항을 기록합니다(스트림 뷰 타입으로 `KEYS_ONLY`, `NEW_IMAGE`, `OLD_IMAGE`, `NEW_AND_OLD_IMAGES` 중 하나를 고릅니다). 테이블에서 스트림을 켠 뒤, 스트림 ARN으로 ESM을 만드십시오.

### 거의 실시간 작업을 위한 그 밖의 트리거

- **Amazon S3 이벤트 알림**은 객체가 생성되거나 삭제될 때 함수를 비동기로 호출합니다. 접두사와 접미사 필터로 어떤 키가 트리거될지 제한합니다.
- **API Gateway**와 **ALB**는 함수를 동기로 호출합니다.
- **EventBridge**와 **SNS**는 함수를 비동기로 호출합니다.

### 선택 기준

| 소스 | 순서 | 문제 레코드의 영향 | 일반적인 용도 |
|---|---|---|---|
| SQS 표준 | 없음 | 배치가 반환되고, `maxReceiveCount` 이후 DLQ로 이동 | 작업 큐, 버퍼링 |
| SQS FIFO | 메시지 그룹별 | 메시지 그룹을 막습니다 | 순서가 중요한 업무 이벤트 |
| Kinesis | 샤드별 | 문제가 해결되거나 만료될 때까지 샤드를 막습니다 | 클릭스트림, 원격 측정 |
| DynamoDB Streams | 항목 키별 | 샤드를 막습니다 | 변경 데이터 캡처, 감사, 트리거 |
| S3, SNS, EventBridge | 없음 | Lambda가 재시도한 뒤 DLQ나 대상으로 보냅니다 | 이벤트 반응 |

**표준 큐에서 순서를 기대하기.**

## 부분 배치 응답을 활성화하여 문제 레코드 격리하기

사기 검사용 매핑을 만들어 보겠습니다. 삽입 이벤트와 큰 금액만 남깁니다.

```bash
aws lambda create-event-source-mapping \
  --function-name fraud-check \
  --event-source-arn arn:aws:dynamodb:eu-west-1:111122223333:table/Payments/stream/2026-11-01T00:00:00.000 \
  --starting-position LATEST \
  --batch-size 100 \
  --maximum-batching-window-in-seconds 2 \
  --maximum-retry-attempts 3 \
  --maximum-record-age-in-seconds 3600 \
  --bisect-batch-on-function-error \
  --destination-config '{"OnFailure":{"Destination":"arn:aws:sqs:eu-west-1:111122223333:fraud-failed"}}' \
  --filter-criteria '{"Filters":[{"Pattern":"{\"eventName\":[\"INSERT\"],\"dynamodb\":{\"NewImage\":{\"amount\":{\"N\":[{\"numeric\":[\">\",1000]}]}}}}"}]}'
```

스트림 배치를 처리하는 핸들러는 다음과 같습니다.

```python
def handler(event, context):
    for rec in event["Records"]:
        if rec["eventName"] != "INSERT":
            continue
        image = rec["dynamodb"]["NewImage"]          # DynamoDB JSON, values typed
        amount = int(image["amount"]["N"])
        check(image["paymentId"]["S"], amount)
    return {"batchItemFailures": []}
```

레코드 하나에서 `check`가 예외를 던지면, 함수가 실패하고 Lambda는 최대 3번 재시도한 뒤 배치를 둘로 나누어 문제 레코드를 분리합니다. 그래도 실패하면 메타데이터를 실패 큐로 보냅니다. 그 뒤 샤드는 다음 레코드로 넘어가므로, 잘못된 결제 하나 때문에 사기 탐지가 영원히 멈추지는 않습니다.

SQS 이미지 작업의 경우, 하위 API에 가해지는 부담을 제한하십시오.

```bash
aws lambda create-event-source-mapping --function-name image-job \
  --event-source-arn arn:aws:sqs:eu-west-1:111122223333:image-jobs \
  --batch-size 10 \
  --scaling-config MaximumConcurrency=5 \
  --function-response-types ReportBatchItemFailures
```

분 단위 클릭스트림 요약에는 60초 텀블링 윈도우를 쓰는 Kinesis 매핑을 사용하십시오. 호출은 이전 배치에서 넘어온 현재 `state`를 받아 값을 더하고, 윈도우의 마지막 호출에서 합계를 반환합니다. state에는 크기 제한이 있으므로 작게 유지하십시오.

:::predict 형식이 잘못된 SQS 메시지 하나 때문에 같은 배치의 정상 메시지 9개까지 재처리되지 않게 하려면 어떻게 해야 합니까?
ReportBatchItemFailures를 활성화하고 batchItemFailures에 실패한 메시지 ID만 반환합니다.
:::

:::warning 단일 잘못된 메시지 때문에 전체 배치를 예외로 실패시키지 않기
- **SQS에서 가시성 제한 시간을 함수 제한 시간보다 짧게 설정하기.** 메시지가 두 번 처리됩니다.
- **부분 배치 응답을 쓰지 않기.** 문제 레코드 하나 때문에 배치 전체가 반복됩니다.
- **문제 레코드가 무한 재시도로 스트림 샤드를 막게 두기.** 최대 재시도 횟수, 레코드 수명, 실패 시 대상을 설정하십시오.
- **처리가 느린 함수에 매우 큰 배치 크기를 주기.** 제한 시간이 초과되면 배치 전체를 잃고 다시 재시도합니다. 배치 크기는 처리 시간에 맞추십시오.
- **스트림 보존 기간을 잊기.** 함수가 보존 기간(Kinesis 기본값은 24시간)보다 오래 멈춰 있으면, 읽기 전에 레코드가 사라집니다.
- **DynamoDB JSON을 일반 JSON으로 읽기.** 스트림 레코드는 `{"N": "5"}`처럼 타입이 붙은 값을 사용합니다. SDK의 역직렬화 기능을 쓰십시오.
:::

:::exam-lens 소스별 배치 크기, 윈도우, 오류 처리 선택하기
- 이벤트 소스 매핑을 설명할 수 있어야 합니다. Lambda가 폴링하고, 배치를 만들고, 동기로 호출하며, 삭제나 체크포인트를 처리합니다.
- 배치 크기와 배치 윈도우를 조정하고, 필터 조건으로 불필요한 호출을 피할 수 있어야 합니다.
- 큐에는 가시성 제한 시간, DLQ, 부분 배치를, 스트림에는 재시도 한도, 레코드 수명, 배치 분할, 실패 시 대상을 알맞게 고를 수 있어야 합니다.
- 최대 동시성이나 예약된 동시성으로 하위 시스템에 가해지는 부담을 제한할 수 있어야 합니다.
- S3, API, 스트림, 큐 시나리오에 맞는 트리거 유형을 고를 수 있어야 합니다.

핵심 요약:

- 이벤트 소스 매핑은 Lambda가 SQS, Kinesis, DynamoDB Streams 등에서 읽고 배치로 함수를 호출하게 합니다.
- 배치 크기, 배치 윈도우, 필터는 지연 시간과 비용, 호출 횟수 사이의 균형을 정합니다.
- 큐는 가시성 제한 시간과 DLQ로 재시도합니다. 스트림은 순서대로 재시도하며 샤드를 막을 수 있으므로, 재시도 한도, 배치 분할, 실패 시 대상을 설정하십시오.
- 부분 배치 응답은 성공한 레코드가 반복 처리되는 것을 막습니다.
- 최대 동시성과 예약된 동시성은 하위 시스템을 보호합니다.
:::
