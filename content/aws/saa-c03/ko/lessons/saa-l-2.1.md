---
id: saa-l-2.1
exam: saa-c03
exam_version: "exam guide revision 1.1 (2026-10-29)"
objective_ids: [saa-2.1]
lang: ko
title: "느슨한 결합: SQS, SNS, EventBridge와 이벤트 기반 설계"
summary: "큐, 주제, 이벤트 버스로 구성 요소를 분리해 각 부분이 독립적으로 확장하고 장애에 대응하며 변경되도록 합니다."
origin: ai-draft
sources:
  - url: https://docs.aws.amazon.com/AWSSimpleQueueService/latest/SQSDeveloperGuide/welcome.html
    title: "What is Amazon SQS?"
    checked: 2026-12-23
    expect: ["amazon sqs", "queue"]
  - url: https://docs.aws.amazon.com/AWSSimpleQueueService/latest/SQSDeveloperGuide/sqs-dead-letter-queues.html
    title: "Using dead-letter queues in Amazon SQS"
    checked: 2026-12-23
    expect: ["dead-letter queue"]
  - url: https://docs.aws.amazon.com/AWSSimpleQueueService/latest/SQSDeveloperGuide/sqs-fifo-queues.html
    title: "Amazon SQS FIFO queues"
    checked: 2026-12-23
    expect: ["first-in-first-out", "exactly-once"]
  - url: https://docs.aws.amazon.com/sns/latest/dg/welcome.html
    title: "What is Amazon SNS?"
    checked: 2026-12-23
    expect: ["amazon sns", "publish"]
  - url: https://docs.aws.amazon.com/eventbridge/latest/userguide/eb-what-is.html
    title: "What is Amazon EventBridge?"
    checked: 2026-12-23
    expect: ["eventbridge", "event bus"]
  - url: https://docs.aws.amazon.com/cli/latest/userguide/cli_sqs_code_examples.html
    title: "Amazon SQS examples using AWS CLI"
    checked: 2026-12-23
    expect: ["send-message", "receive-message", "delete-message"]
  - url: https://docs.aws.amazon.com/cli/latest/reference/sqs/delete-message.html
    title: "AWS CLI command reference: delete-message"
    checked: 2026-12-23
    expect: ["receipthandle", "most recent"]
  - url: https://docs.aws.amazon.com/AWSSimpleQueueService/latest/SQSDeveloperGuide/sqs-visibility-timeout.html
    title: "Amazon SQS visibility timeout"
    checked: 2026-12-23
    expect: ["visibility timeout", "delete"]
  - url: https://docs.aws.amazon.com/AWSSimpleQueueService/latest/SQSDeveloperGuide/FIFO-queues-exactly-once-processing.html
    title: "Exactly-once processing in Amazon SQS"
    checked: 2026-12-23
    expect: ["deduplication interval", "message deduplication id"]
  - url: https://docs.aws.amazon.com/sns/latest/dg/sns-message-filtering-scope.html
    title: "Amazon SNS subscription filter policy scope"
    checked: 2026-12-23
    expect: ["messageattributes", "messagebody"]
  - url: https://docs.aws.amazon.com/sns/latest/dg/subscribe-sqs-queue-to-sns-topic.html
    title: "Subscribing an Amazon SQS queue to an Amazon SNS topic"
    checked: 2026-12-23
    expect: ["sqs:sendmessage", "access policy"]
review:
  expert: { by: "", date: "" }
  second: { by: "", date: "" }
status: draft
---

:::brief 결제 장애로 청구서 작업이 지연됨
온라인 상점은 주문을 받으면 청구서를 생성하고 확인 메일을 보낸 뒤 브라우저에 응답했습니다. 할인 행사 중 청구서 작업자가 부족해지자 고객은 시간 초과를 보고 주문을 다시 시도했습니다. 결제 팀은 일부 주문에서 결제가 두 번 시도된 것을 발견했습니다. 변경 요청은 주문이 영구 저장되는 즉시 응답하고 밀린 작업은 백그라운드에서 처리하도록 요구합니다. 확인 화면에는 결제 대기 또는 결제 완료 상태를 표시해야 합니다.
:::

## 주문 결정과 백그라운드 작업 분리

요청 처리 중 주문을 검증하고 접수 여부를 결정합니다. 접수한 주문은 영구 저장합니다. 결제 승인을 비동기로 처리할 때는 승인 결과가 확인될 때까지 결제 대기로 표시합니다. 결제에 성공한 후 청구서 작성과 메일 발송을 독립적으로 시작합니다.

주문 저장과 이벤트 발행은 서로 다른 작업입니다. 저장 후 발행에 실패하면 생산자가 다시 발행할 때까지 후속 시스템에서 주문을 볼 수 없습니다. 주문과 아웃박스 레코드를 한 트랜잭션에서 기록하는 방법이 있습니다. 별도의 게시 프로세스가 메시징 서비스에 이벤트를 전달하고 발행 여부를 기록합니다. 발행이 완료된 직후 기록에 실패하면 재시도로 같은 이벤트가 배달될 수 있습니다. 소비자는 바뀌지 않는 주문 ID나 이벤트 ID로 중복을 식별합니다. 고객 지원팀도 큐 상태에 의존하지 않고 영구 저장된 레코드에서 주문 상태를 확인할 수 있습니다.

## 소비자 요구에 맞춰 전달 서비스 선택

| 요구 사항 | 서비스 | 검증 항목 |
|---|---|---|
| 작업자가 여유를 확보할 때까지 청구서 작업을 보관 | Amazon SQS | 작업자가 처리를 마치고 메시지를 명시적으로 삭제 |
| 결제와 알림에 같은 이벤트를 독립적으로 전달 | Amazon SNS와 개별 SQS 구독 | 각 팀의 큐에 사본이 들어오며 재시도 작업도 따로 관리 |
| 이벤트 필드에 따라 창고 이벤트를 다른 대상으로 전달 | Amazon EventBridge | 이벤트가 규칙과 일치해 지정한 대상에 도달 |

청구서를 어느 순서로든 만들 수 있고 같은 주문 ID를 안전하게 다시 처리할 수 있다면 SQS 표준 큐를 먼저 검토합니다. 여러 작업자가 한 큐를 읽으면 한 작업을 두고 경쟁합니다. 배송 시스템과 메일 시스템에 각각 사본이 필요하면 두 시스템의 큐를 같은 SNS 주제에 구독시킵니다. 메일 작업이 느려져도 해당 큐에만 작업이 밀립니다. 이벤트의 여러 필드에 따라 대상을 선택해야 할 때는 EventBridge가 적합합니다. 예를 들어 한 규칙은 특정 앱의 주문 이벤트를 감사 대상으로 보내고, 다른 규칙은 창고 이벤트를 처리합니다.

SNS 구독 필터는 기본적으로 메시지 속성을 평가합니다. 애플리케이션이 JSON 본문에 `total`을 기록하면 `FilterPolicyScope`를 `MessageBody`로 설정하거나 `total`을 메시지 속성으로 발행합니다. SQS로 직접 보내면 소비자를 검증할 수 있습니다. 전체 경로를 확인하려면 SNS에 발행하고 큐 정책에서 지정한 주제 ARN에 `sqs:SendMessage`를 허용하는지 확인합니다.

## 큐에서 청구서 메시지 한 건 추적

AWS CLI 사용 설명서의 [Amazon SQS 명령 예제](https://docs.aws.amazon.com/cli/latest/userguide/cli_sqs_code_examples.html)는 메시지를 전송하고 수신하고 삭제하는 방법을 보여 줍니다. 이 실습은 세 작업을 청구서 처리에 적용합니다. 리소스 이름과 출력은 예시이며, 화면을 확인하는 데 AWS 계정이나 CLI 설치는 필요하지 않습니다.

```oca-walkthrough
{
  "id": "saa-l-2-1-sqs-receipt",
  "mode": "flow",
  "platform": "Amazon SQS",
  "title": "청구서 작업 전송, 수신 및 확인",
  "caption": "AWS CLI v2의 Amazon SQS 예제를 바탕으로 구성한 명령 순서입니다.",
  "trademark": "Amazon SQS와 AWS는 Amazon.com, Inc. 또는 해당 계열사의 상표입니다. OpenCert Academy는 AWS와 제휴 관계가 없습니다.",
  "nodes": [
    {
      "id": "send",
      "label": "전송",
      "sub": "send-message"
    },
    {
      "id": "receive",
      "label": "수신",
      "sub": "receive-message"
    },
    {
      "id": "commit",
      "label": "청구서 저장",
      "sub": "주문 ORD-1042"
    },
    {
      "id": "delete",
      "label": "확인",
      "sub": "delete-message"
    }
  ],
  "steps": [
    {
      "label": "작업 전송",
      "note": "생산자가 주문 ID를 보냅니다. SQS가 MessageId를 할당합니다.",
      "activeNodes": [
        "send"
      ]
    },
    {
      "label": "작업 수신",
      "note": "응답에는 본문, MessageId 및 이번 전달의 수신 핸들이 포함됩니다. 가시성 제한 시간의 카운트가 시작됩니다.",
      "activeNodes": [
        "receive"
      ]
    },
    {
      "label": "청구서 저장",
      "note": "작업자는 주문 ID를 기준으로 청구서를 저장합니다. 다시 전달되더라도 저장된 청구서를 조회할 수 있습니다.",
      "activeNodes": [
        "commit"
      ]
    },
    {
      "label": "이번 메시지 삭제",
      "note": "청구서를 저장한 후 최신 수신 핸들을 delete-message에 전달합니다. MessageId는 메시지를 식별하는 데 사용합니다.",
      "activeNodes": [
        "delete"
      ]
    }
  ]
}
```

AWS 샌드박스에서 재현하려면 기존 표준 큐의 URL을 `queue_url`에 지정하고 해당 리전을 사용합니다. 호출자는 그 큐에서 세 작업을 실행할 권한이 있어야 합니다. 마지막 명령에서 삭제할 수 있는 테스트 메시지를 사용합니다. 예시의 주문 번호는 업무 식별자를 나타냅니다.

```bash
queue_url='https://sqs.eu-west-1.amazonaws.com/111122223333/invoices-training'
aws sqs send-message --queue-url "$queue_url" --message-body 'ORD-1042'
aws sqs receive-message --queue-url "$queue_url" \
  --max-number-of-messages 1 --wait-time-seconds 10 --visibility-timeout 60
```

첫 번째 명령은 `MessageId`를 반환합니다. 두 번째 명령은 이용 가능한 메시지를 최대 한 건 반환하며, 응답에는 `Body`와 `ReceiptHandle`이 포함됩니다. 다른 작업자가 먼저 가져가면 전송에 성공했어도 빈 응답을 받을 수 있습니다. 메시지 한 건을 추적하려면 다른 소비자가 없는 큐에서 실행합니다. 10초 대기는 수신 요청에, 60초 가시성 제한 시간은 반환된 메시지에 적용됩니다. 클라이언트의 HTTP 응답 제한 시간을 폴링 대기 시간보다 길게 설정합니다.

청구서를 저장한 후 해당 수신 응답에서 복사한 `ReceiptHandle`로 메시지를 삭제합니다. 재전달된 메시지에는 새 수신 핸들을 사용합니다. 성공 시 명령 출력은 없습니다. 오래된 수신 핸들을 사용하면 성공한 것처럼 보여도 메시지가 삭제되지 않을 수 있습니다.

```bash
receipt_handle='<ReceiptHandle from the most recent receive response>'
aws sqs delete-message --queue-url "$queue_url" --receipt-handle "$receipt_handle"
```

## 재전달을 감안하고 큐에서부터 원인 조사

작업자가 10:00:00에 주문을 받고 10:00:16에 청구서를 저장한 뒤 삭제 요청 전에 중단됐다고 가정합니다. 가시성 제한 시간이 끝나는 10:01:00경 다른 작업자가 같은 작업을 받을 수 있습니다. 두 번째 작업자는 주문 ID로 완료된 청구서를 찾아 자신이 받은 메시지를 삭제합니다. 두 작업자가 동시에 저장하려 하면 데이터베이스의 고유 키로 청구서 행이 중복 생성되는 것을 방지합니다. 메일 발송에도 별도의 중복 처리 대책이 필요합니다.

FIFO 큐는 메시지 그룹 내 전달 순서를 유지합니다. 같은 주문의 변경에는 동일한 그룹 ID를, 다른 주문에는 별도의 그룹 ID를 사용할 수 있습니다. FIFO 큐는 5분 중복 제거 기간에 반복 전송된 메시지를 중복 제거합니다. 소비자가 수신 핸들을 잃거나 작업 후 메시지를 삭제하지 못하면 다시 받을 수 있으므로 청구서 처리도 안전하게 재시도할 수 있어야 합니다.

수신을 여러 번 해도 처리에 실패한 작업을 조사하려면 배달 못한 편지 큐를 먼저 만듭니다. 예를 들어 `maxReceiveCount`를 5로 설정하고, 고객 식별자가 유효하지 않은 작업을 조사한 뒤 다시 처리합니다. 일시적 장애가 복구될 만큼 수신 기회를 둡니다. 표준 큐에서는 최초 큐에 들어간 시간이 만료 계산에 쓰이므로 배달 못한 편지 큐의 보존 기간을 소스 큐보다 길게 설정합니다.

장애가 나면 가장 오래된 작업의 대기 시간과 업무 기한을 비교하고 처리 시간과 오류를 확인합니다. 할인 행사 중 밀린 작업이 계속 늘면 작업자를 늘릴 수 있습니다. 문제가 한 건이면 데이터 수정이 적절할 수 있습니다. 롱 폴링은 빈 수신 요청을 줄입니다. 저장 전에 시간 초과가 반복되는 경우 폴링 속도를 낮춰도 원인은 해결되지 않습니다.

:::predict 청구서가 저장됐지만 `delete-message` 전에 작업자가 중단됐습니다. 가시성 제한 시간이 끝나면 어떻게 됩니까?
작업을 다시 받을 수 있게 됩니다. 다음 작업자는 주문 ID로 저장된 청구서를 확인하고 자신이 받은 수신 핸들로 메시지를 삭제합니다.
:::

:::exam-lens 바꿔야 할 전달 구간 판단
큐는 밀린 작업을 보관하고, 주제는 독립된 구독자에게 사본을 보내며, 이벤트 버스는 내용에 맞춰 대상을 선택합니다. 가시성 설정만으로 작업이 중복 실행되는 결과를 막을 수 있다는 선택지가 나오면 소비자의 멱등성 처리 방법을 확인합니다. 순서가 요구되면 서로 순서를 유지해야 하는 메시지를 먼저 식별하고 그룹을 정합니다.
:::
