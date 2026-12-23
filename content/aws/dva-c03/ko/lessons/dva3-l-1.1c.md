---
id: dva3-l-1.1c
exam: dva-c03
exam_version: DVA-C03, in use beginning 2026-12-01
objective_ids:
- dva3-1.1
lang: ko
title: Amazon SQS와 Amazon SNS를 이용한 메시징
summary: '큐, 토픽, 팬아웃: 표준 큐와 FIFO 큐의 차이, 가시성 제한 시간, 롱 폴링, 데드레터 큐, SNS 메시지 필터링을 설명합니다.'
sources:
- url: https://docs.aws.amazon.com/AWSSimpleQueueService/latest/SQSDeveloperGuide/sqs-visibility-timeout.html
  title: Amazon SQS visibility timeout
  checked: 2026-12-13
  expect:
  - visibility timeout
- url: https://docs.aws.amazon.com/AWSSimpleQueueService/latest/SQSDeveloperGuide/sqs-dead-letter-queues.html
  title: Amazon SQS dead-letter queues
  checked: 2026-12-13
  expect:
  - dead-letter queue
- url: https://docs.aws.amazon.com/AWSSimpleQueueService/latest/SQSDeveloperGuide/sqs-short-and-long-polling.html
  title: Amazon SQS short and long polling
  checked: 2026-12-13
  expect:
  - long polling
- url: https://docs.aws.amazon.com/sns/latest/dg/sns-message-filtering.html
  title: Amazon SNS message filtering
  checked: 2026-12-13
  expect:
  - filter policy
- url: https://docs.aws.amazon.com/AWSSimpleQueueService/latest/SQSDeveloperGuide/quotas-messages.html
  title: Amazon SQS message quotas
  checked: 2026-12-13
  expect:
  - message retention
  - visibility timeout
---

:::brief 하나의 주문 이벤트가 출고, 결제, 분석으로 전달되어야 합니다
티켓 판매 사이트는 누군가 티켓을 살 때마다 확인 이메일을 보내고, 로열티 잔액을 갱신하고, 감사 기록을 씁니다. 이 세 작업을 구매 요청 안에서 모두 처리하면 응답이 느려지고 쉽게 깨집니다. 지난달에는 이메일 제공업체가 10분 동안 중단되어 모든 구매가 실패했습니다. Amazon SNS와 Amazon SQS로 세 작업을 분리하여, 각 작업이 다른 작업에 영향을 주지 않고 실패하거나 느려지거나 재시도할 수 있게 만들어야 합니다.
:::

## Amazon SQS 큐와 Amazon SNS 토픽을 의도적으로 결합하기

### Amazon SQS: 큐

Amazon Simple Queue Service(SQS)는 소비자가 처리할 때까지 메시지를 보관합니다. 생산자는 `SendMessage`를 호출합니다. 소비자는 `ReceiveMessage`를 호출하여 메시지를 처리한 뒤 `DeleteMessage`를 호출합니다. 읽는다고 메시지가 지워지지 않으며, 작업이 끝나면 소비자가 메시지를 직접 삭제해야 합니다.

SQS 할당량 페이지에서 시험이 다루는 사실은 다음과 같습니다.

- 메시지 크기는 1바이트에서 1,048,576바이트(1 MiB)까지 가능합니다. 그보다 큰 페이로드는 보통 S3에 저장하고, 메시지에는 그 위치를 가리키는 포인터만 담습니다.
- 메시지는 기본적으로 4일 동안 보관됩니다. 보관 기간은 60초에서 14일까지 설정할 수 있습니다.
- 메시지는 **지연 시간(delay seconds)**을 설정하여 최대 15분까지 전달을 늦출 수 있습니다.
- 배치 호출 한 번에 최대 10개의 메시지를 담을 수 있습니다.

### 표준 큐와 FIFO 큐

| | 표준 큐 | FIFO 큐 |
|---|---|---|
| 순서 | 최선 노력, 순서가 뒤바뀔 수 있음 | 메시지 그룹 안에서 엄격한 순서 보장 |
| 전달 | 최소 한 번, 중복 가능 | 중복 제거 기간 안에서 정확히 한 번 처리 |
| 처리량 | 매우 높고, 거의 무제한 | 파티션당 제한, 고처리량 모드에서는 더 높음 |
| 이름 | 제한 없음 | `.fifo`로 끝나야 함 |
| 추가 필드 | 없음 | `MessageGroupId`(필수), `MessageDeduplicationId` |

순서나 중복 방지가 중요할 때는 FIFO를 사용합니다(예: 한 계좌의 은행 거래, 한 제품의 재고 변경). `MessageGroupId`는 순서를 보장하는 단위를 정합니다. 같은 그룹 ID를 가진 메시지는 순서대로 전달되고, 서로 다른 그룹은 병렬로 처리할 수 있습니다. 그 밖의 모든 경우에는 표준 큐를 사용합니다. 표준 큐는 더 크게 확장되고, 소비자가 중복을 처리하도록 설계하는 것이 일반적이기 때문입니다.

### 가시성 제한 시간

소비자가 메시지를 받아도 SQS는 메시지를 지우지 않습니다. 다른 소비자가 동시에 같은 메시지를 처리하지 않도록 **가시성 제한 시간** 동안 메시지를 숨깁니다. 기본값은 30초, 최소값은 0, 최대값은 12시간입니다. 제한 시간이 끝나기 전에 소비자가 메시지를 삭제하면 작업이 끝난 것입니다. 삭제하지 않으면 메시지가 다시 보이게 되고, 다른 소비자가 이를 받게 됩니다. 재시도는 이런 방식으로 일어납니다.

제한 시간은 소비자가 메시지 하나를 처리하는 데 필요한 시간보다 길게 설정해야 합니다. 제한 시간이 너무 짧으면, 느리지만 정상적으로 작동하는 소비자가 아직 작업 중일 때 메시지가 다시 나타나고, 두 번째 소비자가 같은 작업을 중복 처리하게 됩니다. AWS Lambda 소비자의 경우, 첫 번째 호출이 아직 실행 중인데 메시지가 다른 호출에 넘어가지 않도록 큐의 가시성 제한 시간을 함수 제한 시간보다 넉넉하게 크게 설정합니다. 소비자는 `ChangeMessageVisibility`를 사용해 메시지 하나의 제한 시간을 연장할 수도 있습니다.

### 짧은 폴링과 롱 폴링

**짧은 폴링**에서는 `ReceiveMessage`가 목록이 비어 있어도 즉시 반환하며, 일부 서버만 조회할 수 있습니다. **롱 폴링**에서는 `WaitTimeSeconds`(최대 20초)를 설정하여, 메시지가 도착할 때까지 호출이 기다리고 모든 서버를 조회하게 합니다. 롱 폴링은 빈 응답을 줄이고, 비용을 낮추고, 지연 시간을 줄입니다. 권장되는 설정입니다.

### 데드레터 큐

계속 실패하는 메시지가 무한히 반복되면 안 됩니다. **데드레터 큐(DLQ)**는 메시지가 삭제되지 않은 채 `maxReceiveCount`번 수신된 뒤에 메시지를 받는 두 번째 큐입니다. 이는 원본 큐의 **재구동 정책**에서 설정합니다. FIFO 큐의 DLQ도 FIFO여야 하고, 표준 큐의 DLQ는 표준 큐여야 합니다. DLQ의 메시지 수에 경보를 설정하고, 메시지를 조사한 뒤 버그를 고치고, 콘솔의 재구동 기능으로 메시지를 원본 큐로 다시 옮깁니다.

### Amazon SNS: 토픽

Amazon Simple Notification Service(SNS)는 발행/구독 방식입니다. 발행자는 **토픽**에 메시지 하나를 보냅니다. SNS는 모든 **구독**에 복사본을 밀어 보냅니다. 구독은 SQS 큐, Lambda 함수, HTTP 엔드포인트, 이메일, SMS, 모바일 푸시 등이 될 수 있습니다. SQS와 비교하면 SNS는 메시지를 밀어서 보내며, 나중에 폴링할 수 있도록 보관하지 않습니다. 그래서 SQS 큐가 아니거나 전달이 재시도되지 않는 한, 다운된 소비자는 메시지를 놓칩니다.

### 팬아웃 패턴

하나의 SNS 토픽에 여러 SQS 큐를 구독시킵니다. 발행자는 한 번만 보냅니다. 각 큐는 자기 복사본을 받고, 각 소비자는 자기 속도에 맞춰, 자기만의 재시도와 DLQ를 갖고 처리합니다. 이것이 **팬아웃**이며, 하나의 이벤트를 여러 독립된 작업에 보내는 표준 방법입니다.

### SNS 메시지 필터링

기본적으로 모든 구독자는 모든 메시지를 받습니다. 구독에는 **필터 정책**을 설정할 수 있습니다. 필터 정책은 메시지 속성(또는 페이로드 기반 필터링을 선택한 경우 본문)에 맞는지 판단하는 JSON 문서입니다. SNS는 일치하는 메시지만 그 구독자에게 전달합니다. 필터링은 "이 메시지가 누구에게 필요한가?"라는 판단을 소비자 코드 밖으로 옮기므로, 호출 횟수와 비용을 줄여 줍니다.

```json
{
  "eventType": ["purchase"],
  "amount": [{"numeric": [">=", 100]}]
}
```

**짧은 폴링을 반복문에서 쓰는 경우.** 빈 응답이 계속 돌아오고 비용이 듭니다. 롱 폴링을 사용해야 합니다.

```oca-walkthrough
{
  "id": "dva3-l-1-1c-sns-sqs-fanout",
  "mode": "flow",
  "platform": "Amazon SNS and Amazon SQS",
  "title": "SNS 토픽에서 독립 SQS 큐로의 팬아웃",
  "caption": "발행된 단일 이벤트가 격리된 큐로 복사되어 느린 소비자가 다른 소비자를 막지 않습니다.",
  "trademark": "AWS 공식 문서를 기반으로 한 설명 다이어그램입니다. Amazon Web Services 및 AWS는 Amazon.com, Inc. 또는 그 계열사의 상표입니다. OpenCert Academy는 AWS와 제휴 관계가 없습니다.",
  "nodes": [
    {
      "id": "pub",
      "label": "Order API",
      "sub": "한 번만 발행"
    },
    {
      "id": "sns",
      "label": "SNS Topic",
      "sub": "팬아웃 라우터"
    },
    {
      "id": "q1",
      "label": "SQS Billing",
      "sub": "독립 재시도"
    },
    {
      "id": "q2",
      "label": "SQS Shipping",
      "sub": "별도 속도"
    },
    {
      "id": "dlq",
      "label": "SQS DLQ",
      "sub": "문제 메시지 분석"
    }
  ],
  "steps": [
    {
      "label": "1. 주문 이벤트 발행",
      "note": "생산자는 모든 소비자를 알지 못한 채 한 번만 발행합니다.",
      "activeNodes": [
        "pub"
      ]
    },
    {
      "label": "2. SNS로 팬아웃",
      "note": "SNS 토픽이 구독된 각 SQS 큐로 메시지를 복사합니다.",
      "activeNodes": [
        "sns"
      ]
    },
    {
      "label": "3. 소비자 작업 격리",
      "note": "Billing과 Shipping이 독립 속도로 각자 큐를 처리합니다.",
      "activeNodes": [
        "q1",
        "q2"
      ]
    },
    {
      "label": "4. DLQ에 실패 격리",
      "note": "maxReceiveCount를 초과한 메시지는 조사를 위해 DLQ로 이동합니다.",
      "activeNodes": [
        "dlq"
      ]
    }
  ]
}
```

## 가시성 타임아웃, 롱 폴링, DLQ 조정하기

토픽을 만들고, 큐 세 개를 만든 뒤 구독시킵니다. AWS CLI v2 명령은 다음과 같습니다.

```bash
TOPIC=$(aws sns create-topic --name ticket-purchased --query TopicArn --output text)

aws sqs create-queue --queue-name email-jobs-dlq
aws sqs create-queue --queue-name email-jobs \
  --attributes '{"VisibilityTimeout":"60","ReceiveMessageWaitTimeSeconds":"20"}'

QARN=$(aws sqs get-queue-attributes \
  --queue-url "$(aws sqs get-queue-url --queue-name email-jobs --query QueueUrl --output text)" \
  --attribute-names QueueArn --query Attributes.QueueArn --output text)

aws sns subscribe --topic-arn "$TOPIC" --protocol sqs --notification-endpoint "$QARN" \
  --attributes '{"RawMessageDelivery":"true"}'
```

큐에는 토픽이 큐로 보낼 수 있도록 허용하는 리소스 정책도 필요합니다(`aws:SourceArn`을 토픽 ARN으로 설정한 `sqs:SendMessage` 허용). 이 정책이 없으면 구독은 만들어지지만 아무것도 도착하지 않습니다. 이 정책이 빠진 경우가 팬아웃이 "아무 일도 하지 않는" 가장 흔한 원인입니다.

다섯 번 시도한 뒤 실패한 메시지를 DLQ로 보내는 재구동 정책은 다음과 같습니다.

```json
{"deadLetterTargetArn":"arn:aws:sqs:eu-west-1:111122223333:email-jobs-dlq","maxReceiveCount":"5"}
```

롱 폴링을 사용하고, 성공하면 삭제하는 소비자 루프는 다음과 같습니다.

```python
import boto3

sqs = boto3.client("sqs")
url = sqs.get_queue_url(QueueName="email-jobs")["QueueUrl"]

while True:
    resp = sqs.receive_message(
        QueueUrl=url, MaxNumberOfMessages=10, WaitTimeSeconds=20
    )
    for m in resp.get("Messages", []):
        send_email(m["Body"])                      # must be idempotent
        sqs.delete_message(QueueUrl=url, ReceiptHandle=m["ReceiptHandle"])
```

이제 구매 핸들러는 토픽에 한 번 발행하고 바로 반환합니다. 이메일 제공업체가 다운되면 `email-jobs` 큐만 쌓입니다. 로열티와 감사 큐는 계속 동작하고, 이메일 메시지는 제공업체가 복구될 때까지 가시성 제한 시간에 따라 재시도되거나, 다섯 번 시도한 뒤 DLQ로 들어갑니다.

:::predict 독립적인 세 서비스가 모든 새 주문 이벤트를 각자 속도로 처리해야 합니다. 가장 알맞은 패턴은 무엇입니까?
Amazon SNS 토픽에 발행하고 각 소비자 전용 Amazon SQS 큐를 구독시킵니다(SNS 팬아웃).
:::

:::warning 독립적인 소비자들이 단일 큐를 경쟁적으로 소비하지 않도록 하기
- **가시성 제한 시간이 처리 시간보다 짧은 경우.** 첫 번째 소비자가 아직 작업 중일 때 메시지가 다시 나타나, 작업이 두 번 수행됩니다. 처리 시간을 측정하고 제한 시간을 그보다 길게 설정해야 합니다.
- **`DeleteMessage`를 잊는 경우.** 메시지가 다시 나타나고 DLQ에 도달할 때까지 반복됩니다. 작업이 성공한 뒤에만 삭제해야 합니다.
- **표준 큐가 순서를 지킨다고 가정하는 경우.** 그렇지 않습니다. `MessageGroupId`를 사용하는 FIFO를 쓰거나, 소비자가 순서에 영향을 받지 않도록 만들어야 합니다.
- **큐 정책 없이 팬아웃하는 경우.** 큐 정책이 토픽을 허용하기 전까지 SNS는 큐에 쓸 수 없습니다.
- **서로 다른 작업이 하나의 큐를 공유하는 경우.** 각 소비자가 다른 작업용 메시지를 두고 경쟁하게 됩니다. 토픽 뒤에 소비자마다 큐를 하나씩 두어야 합니다.
- **DLQ에 다른 종류의 큐를 쓰는 경우.** FIFO 큐에는 FIFO DLQ가 필요합니다. 맞지 않으면 거부됩니다.
:::

:::exam-lens SQS 표준, FIFO, SNS 팬아웃, DLQ 설정 선택하기
- SQS(풀 방식, 버퍼링, 재시도)와 SNS(푸시 방식, 팬아웃) 중 무엇을 고를지 정하고, 팬아웃을 위해 둘을 결합합니다.
- 순서와 중복 제거에는 FIFO를, 처리량에는 표준 큐를 선택하고, `MessageGroupId`의 역할을 알고 있어야 합니다.
- 설명된 증상(중복 처리, 빈 수신, 메시지 유실)에 맞춰 가시성 제한 시간, 롱 폴링, 보관 기간, 지연 시간을 조정합니다.
- `maxReceiveCount`로 DLQ를 구성하고, 그것을 모니터링하고 재구동해야 한다는 점을 알고 있어야 합니다.
- 필요 없는 전달을 줄이기 위해 SNS 필터 정책을 사용합니다.

핵심 요약:

- SQS는 소비자가 삭제할 때까지 메시지를 보관합니다. 가시성 제한 시간은 수신된 메시지를 숨기고, 그 시간이 끝나면 재시도가 일어납니다.
- 표준 큐는 최소 한 번 전달이며 순서를 보장하지 않습니다. FIFO 큐는 메시지 그룹 안에서 순서를 지키고 중복을 제거합니다.
- 롱 폴링(최대 20초)은 메시지를 받는 효율적인 방법입니다.
- DLQ는 `maxReceiveCount`를 넘긴 메시지를 받습니다. 이를 모니터링하고, 원인을 고친 뒤 재구동합니다.
- SNS는 여러 구독자에게 발행합니다. SNS에서 SQS로 팬아웃하면 소비자마다 자기 버퍼를 가집니다. 필터 정책은 각 구독자가 받을 메시지를 제한합니다.
:::
