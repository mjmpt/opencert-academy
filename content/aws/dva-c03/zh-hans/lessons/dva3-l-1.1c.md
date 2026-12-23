---
id: dva3-l-1.1c
exam: dva-c03
exam_version: DVA-C03, in use beginning 2026-12-01
objective_ids:
- dva3-1.1
lang: zh-hans
title: 使用 Amazon SQS 与 Amazon SNS 进行消息通信
summary: 队列、主题与扇出：标准队列与 FIFO 队列、可见性超时、长轮询、死信队列，以及 SNS 消息过滤。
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

:::brief 一个订单事件需同时分发给履约、账单和分析服务
一个票务网站每次有人购票时，都会发送确认邮件、更新积分余额并写入审计记录。在购买请求内部同步执行这三项操作会让请求变得缓慢且脆弱。上个月电子邮件提供商宕机了十分钟，导致每一次购票都失败。您将使用 Amazon SNS 和 Amazon SQS 解耦这三项任务，使每项任务都能独立失败、降速或重试，而不影响其他任务。
:::

## 合理组合 Amazon SQS 队列与 Amazon SNS 主题

### Amazon SQS：队列

Amazon Simple Queue Service (SQS) 用于存储消息，直到消费者处理它们。生产者调用 `SendMessage`。消费者调用 `ReceiveMessage`，处理消息，然后调用 `DeleteMessage`。读取操作不会移除消息：工作完成后，消费者必须显式删除该消息。

来自 SQS 配额页面的考试高频要点：

- 单条消息的大小范围从 1 字节到 1,048,576 字节（1 MiB）。更大的负载通常存储在 S3 中，消息里仅携带指向该对象的指针。
- 消息默认保留 4 天。保留期可设置在 60 秒到 14 天之间。
- 可以通过**延迟秒数（Delay seconds）**延迟投递消息，最长 15 分钟。
- 批处理调用每次最多携带 10 条消息。

### 标准队列与 FIFO 队列

| | 标准队列 | FIFO 队列 |
|---|---|---|
| 顺序性 | 尽力排序，可能乱序到达 | 在同一消息组内严格有序 |
| 投递保证 | 至少一次，可能出现重复 | 在去重时间窗口内严格一次处理 |
| 吞吐量 | 极高，几乎无上限 | 按分区受限，高吞吐模式下更高 |
| 命名 | 任意名称 | 必须以 `.fifo` 结尾 |
| 额外字段 | 无 | `MessageGroupId`（必填）、`MessageDeduplicationId` |

当顺序或无重复至关重要时（例如同一账户的银行操作、同一商品的库存变更），请使用 FIFO 队列。`MessageGroupId` 定义了排序通道：具有相同组 ID 的消息按顺序投递，不同组可以并行处理。其他所有场景请使用标准队列，因为它们扩展能力更强，且架构设计通常假定消费者能够处理重复消息。

### 可见性超时

当消费者接收到一条消息时，SQS 不会将其删除，而是将其隐藏一段时间，即**可见性超时（Visibility timeout）**，以防止其他消费者同时处理同一条消息。默认值为 30 秒，最小为 0 秒，最大为 12 小时。如果消费者在超时结束前删除消息，处理即告完成。如果没有删除，消息将重新变为可见状态，由另一个消费者接收，这正是重试机制的实现方式。

请将可见性超时设置得长于消费者处理单条消息所需的时间。如果超时过短，当缓慢但健康的消费者仍在处理时，消息就会重新出现，导致第二个消费者重复执行工作。对于 AWS Lambda 消费者，应将队列的可见性超时设置得明显高于函数超时时间，这样在第一个调用仍在运行时，消息不会被交给另一个调用。消费者还可以通过 `ChangeMessageVisibility` 为单条消息延长超时。

### 短轮询与长轮询

使用**短轮询（Short polling）**时，`ReceiveMessage` 会立即返回，即使结果为空列表，而且可能仅采样部分服务器。使用**长轮询（Long polling）**时，您可以设置 `WaitTimeSeconds`（最长 20 秒），使调用等待消息到达并查询所有服务器。长轮询可减少空响应、降低成本并减少延迟，是推荐的设置。

### 死信队列

持续失败的消息不应无限循环。**死信队列（Dead-letter queue，DLQ）**是第二个队列，用于接收被接收了 `maxReceiveCount` 次却仍未被删除的消息。这在源队列的**重驱动策略（Redrive policy）**中配置。FIFO 队列的 DLQ 也必须是 FIFO 队列，标准队列的 DLQ 也必须是标准队列。请为 DLQ 的消息积压深度设置告警，排查消息问题、修复缺陷，然后使用控制台的重驱动功能将消息移回源队列。

### Amazon SNS：主题

Amazon Simple Notification Service (SNS) 采用发布/订阅模式。发布者向一个**主题（Topic）**发送一条消息。SNS 会向每个**订阅（Subscription）**推送一份副本：包括 SQS 队列、Lambda 函数、HTTP 终端节点、电子邮件、短信、移动推送等。与 SQS 相比，SNS 采用推送模式，不会为了供后续轮询而存储消息，因此如果订阅者处于宕机状态就会错过消息，除非订阅者是 SQS 队列或投递支持重试。

### 扇出模式

将多个 SQS 队列订阅到同一个 SNS 主题。发布者只需发送一次。每个队列都会收到自己的消息副本，每个消费者都可以按自己的节奏处理，并拥有独立的重试和 DLQ。这就是**扇出（Fanout）**，它是将单个事件发送给多个独立任务的标准方式。

### SNS 消息过滤

默认情况下，每个订阅者都会收到每条消息。订阅可以配置**过滤策略（Filter policy）**，它是一个 JSON 文档，用于匹配消息属性（如果选择基于负载的过滤，则匹配消息体）。SNS 仅将匹配的消息投递给该订阅者。过滤把“谁需要这条消息？”的判断逻辑移出了消费者代码，从而节省了调用次数和成本。

```json
{
  "eventType": ["purchase"],
  "amount": [{"numeric": [">=", 100]}]
}
```

**在循环中使用短轮询。** 它会不断返回空响应并浪费费用。请使用长轮询。

```oca-walkthrough
{
  "id": "dva3-l-1-1c-sns-sqs-fanout",
  "mode": "flow",
  "platform": "Amazon SNS and Amazon SQS",
  "title": "SNS 主题向独立 SQS 队列扇出",
  "caption": "单次发布的事件会被复制到彼此隔离的队列，避免慢消费者阻塞其他服务。",
  "trademark": "基于 AWS 官方文档的示意图。Amazon Web Services 与 AWS 是 Amazon.com, Inc. 或其关联公司的商标。OpenCert Academy 与 AWS 无隶属关系。",
  "nodes": [
    {
      "id": "pub",
      "label": "Order API",
      "sub": "发布一次"
    },
    {
      "id": "sns",
      "label": "SNS Topic",
      "sub": "扇出路由"
    },
    {
      "id": "q1",
      "label": "SQS Billing",
      "sub": "独立重试"
    },
    {
      "id": "q2",
      "label": "SQS Shipping",
      "sub": "独立节奏"
    },
    {
      "id": "dlq",
      "label": "SQS DLQ",
      "sub": "隔离异常消息"
    }
  ],
  "steps": [
    {
      "label": "1. 发布订单事件",
      "note": "生产者只发送一次事件，无需了解每个下游消费者。",
      "activeNodes": [
        "pub"
      ]
    },
    {
      "label": "2. 通过 SNS 扇出",
      "note": "SNS 主题将消息复制到每个订阅的 SQS 队列。",
      "activeNodes": [
        "sns"
      ]
    },
    {
      "label": "3. 隔离消费处理",
      "note": "Billing 与 Shipping 按各自速度消费独立队列。",
      "activeNodes": [
        "q1",
        "q2"
      ]
    },
    {
      "label": "4. 失败转入 DLQ",
      "note": "超过 maxReceiveCount 的消息进入死信队列等待排查。",
      "activeNodes": [
        "dlq"
      ]
    }
  ]
}
```

## 调优可见性超时、长轮询与死信队列（DLQ）

创建主题、三个队列并建立订阅。AWS CLI v2 命令如下所示：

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

队列还需要一条资源策略，允许该主题向其发送消息（一条允许 `sqs:SendMessage` 且将 `aws:SourceArn` 设为该主题 ARN 的策略）。没有这条策略时，订阅虽然能创建成功，但不会收到任何消息。缺少这条策略是扇出“毫无反应”的最常见原因。

在五次尝试后将失败消息发送到 DLQ 的重驱动策略如下：

```json
{"deadLetterTargetArn":"arn:aws:sqs:eu-west-1:111122223333:email-jobs-dlq","maxReceiveCount":"5"}
```

使用长轮询并在成功后删除消息的消费者循环如下：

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

现在购买处理程序只需向主题发布一次消息即可返回。如果电子邮件提供商宕机，只有 `email-jobs` 会出现积压。积分和审计队列继续正常运行，电子邮件消息则通过可见性超时不断重试，直到提供商恢复，或在五次尝试后进入 DLQ。

:::predict 三个独立服务都必须收到每个新订单事件并按各自节奏处理。哪种模式最合适？
将订单发布到 Amazon SNS 主题，并为每个消费者订阅专属 Amazon SQS 队列（SNS 扇出）。
:::

:::warning 避免让多个独立消费者争抢同一队列
- **可见性超时短于处理时间。** 当第一个消费者仍在处理时消息重新出现，导致工作被执行两次。请测量处理耗时，并将超时设在该值之上。
- **忘记调用 `DeleteMessage`。** 消息会重新出现并不断循环，直到进入 DLQ。务必仅在工作成功后才删除消息。
- **假设标准队列能保持顺序。** 它们不能。请使用带 `MessageGroupId` 的 FIFO 队列，或让消费者对顺序不敏感。
- **扇出时未配置队列策略。** 在队列策略允许该主题之前，SNS 无法向队列写入消息。
- **多个不同任务共用一个队列。** 每个消费者都会争抢本应由其他任务处理的消息。请在主题背后为每个消费者配置独立队列。
- **DLQ 混用队列类型。** FIFO 队列必须搭配 FIFO DLQ，类型不匹配会被拒绝。
:::

:::exam-lens 选择 SQS 标准队列、FIFO、SNS 扇出与 DLQ 配置
- 区分 SQS（拉取、缓冲、重试）与 SNS（推送、扇出），并将两者结合实现扇出。
- 需要严格顺序与去重时选择 FIFO，追求高吞吐时选择标准队列，并理解 `MessageGroupId` 的作用。
- 根据题目描述的症状（重复处理、空接收、消息丢失）调整可见性超时、长轮询、保留期和延迟时间。
- 使用 `maxReceiveCount` 配置 DLQ，并知道它需要监控和重驱动。
- 使用 SNS 过滤策略减少不必要的消息投递。

核心要点：

- SQS 持有消息直到消费者将其删除。可见性超时会隐藏已接收的消息，超时到期即触发重试。
- 标准队列提供至少一次且无序的投递；FIFO 队列在每个消息组内保持顺序并去重。
- 长轮询（最长 20 秒）是高效的接收方式。
- DLQ 捕获超过 `maxReceiveCount` 的消息。应对其监控，并在修复原因后执行重驱动。
- SNS 向多个订阅者发布消息。SNS 到 SQS 的扇出架构为每个消费者提供独立缓冲区，过滤策略则可限制每个订阅者接收的内容。
:::
