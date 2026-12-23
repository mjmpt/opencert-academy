---
id: saa-l-2.1
exam: saa-c03
exam_version: "exam guide revision 1.1 (2026-10-29)"
objective_ids: [saa-2.1]
lang: zh-hans
title: "松耦合：SQS、SNS、EventBridge 和事件驱动设计"
summary: "使用队列、主题和事件总线解除组件间的依赖，让各组件独立扩容、处理故障和更新。"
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

:::brief 结账故障：发票任务处理停滞
一家网店收到订单后，要先生成发票并发送确认邮件，才向浏览器返回响应。促销期间，发票服务的工作进程全部繁忙。顾客遇到超时后再次下单，支付团队发现部分订单有两次支付尝试。变更工单要求，只要订单已持久保存，结账页面就能先返回确认，让后台工作进程继续处理积压任务。确认信息需要明确订单是待支付还是已付款。
:::

## 将订单决策和后台工作分开

在请求路径上完成订单验证并决定是否接单。接受订单后，必须持久保存订单记录。若支付授权在后台进行，页面就显示待支付。待支付成功后，发票和邮件流程可以各自启动。确认页面必须等到支付结果返回，才能向顾客显示已付款。

写入订单和发布事件是两项操作。如果订单写入成功而发布失败，下游系统要等生产者重试才能看到订单。一种做法是在同一事务中写入订单和 outbox 记录。独立的发布程序将事件复制到消息服务，再记录发送结果。如果消息已经发出，程序却在记录成功前重试，事件可能再次送达。使用稳定的订单 ID 或事件 ID，便于消费者识别重复记录。客服也可以直接从持久保存的订单记录查询状态。

## 按消费者的需求选择交接服务

| 需求 | 服务 | 验证内容 |
|---|---|---|
| 保存发票任务，等待工作进程接手 | Amazon SQS | 工作进程成功处理消息后明确删除它 |
| 将同一事件分别交给账单和通知系统 | Amazon SNS，由不同的 SQS 队列订阅 | 各团队用自己的队列接收副本，处理各自的重试积压 |
| 根据事件字段向不同目标发送仓库事件 | Amazon EventBridge | 只有匹配规则的事件才送到相应目标 |

如果发票作业无须按顺序处理，而且处理程序可以用同一个订单 ID 安全重试，就先考虑 SQS 标准队列。两个工作进程从同一个队列取件时，会竞争同一批任务。如果配送系统和邮件系统各自需要一份事件，就给它们分别创建队列，并订阅同一个 SNS 主题。这样邮件处理变慢时，积压留在邮件队列，配送仍可继续。如果要按多个字段选择去向，可使用 EventBridge。一条规则可以把某个应用的订单事件送到审核目标，另一条规则处理仓库事件。

SNS 订阅筛选默认检查消息属性。显式把 `FilterPolicyScope` 设成 `MessageBody` 后，才会按消息正文筛选。如果应用把 `total` 写进 JSON 正文，可以改用正文筛选，或者把相同字段作为消息属性发布。直接向 SQS 发送消息，只能验证队列和消费者。要验证订阅链路，需向 SNS 发布测试事件，确认队列策略允许指定主题 ARN 调用 `sqs:SendMessage`。

## 跟踪发票消息的处理过程

AWS CLI 用户指南的 [Amazon SQS 命令示例](https://docs.aws.amazon.com/cli/latest/userguide/cli_sqs_code_examples.html) 展示了发送、接收和删除消息。下面的演练用这三项操作模拟一条发票任务。资源名称和输出都是演示数据，查看演练无需 AWS 账户或安装 CLI。

```oca-walkthrough
{
  "id": "saa-l-2-1-sqs-receipt",
  "mode": "flow",
  "platform": "Amazon SQS",
  "title": "发送、接收并确认发票任务",
  "caption": "按 AWS CLI v2 的 Amazon SQS 示例改编的操作流程。",
  "trademark": "Amazon SQS 和 AWS 是 Amazon.com, Inc. 或其关联公司的商标。OpenCert Academy 与 AWS 无隶属关系。",
  "nodes": [
    {
      "id": "send",
      "label": "发送",
      "sub": "send-message"
    },
    {
      "id": "receive",
      "label": "接收",
      "sub": "receive-message"
    },
    {
      "id": "commit",
      "label": "保存发票",
      "sub": "订单 ORD-1042"
    },
    {
      "id": "delete",
      "label": "确认",
      "sub": "delete-message"
    }
  ],
  "steps": [
    {
      "label": "发送任务",
      "note": "生产者发送订单 ID。SQS 分配 MessageId。",
      "activeNodes": [
        "send"
      ]
    },
    {
      "label": "读取任务",
      "note": "响应包含正文、MessageId 和本次交付的接收句柄。可见性超时开始计时。",
      "activeNodes": [
        "receive"
      ]
    },
    {
      "label": "保存发票记录",
      "note": "工作进程按稳定的订单 ID 保存发票。如果本次接收超时，下一次交付可以查找已保存的发票。",
      "activeNodes": [
        "commit"
      ]
    },
    {
      "label": "删除本次交付的消息",
      "note": "发票持久保存后，将最新的接收句柄传给 delete-message。MessageId 用于识别消息，确认时需要接收句柄。",
      "activeNodes": [
        "delete"
      ]
    }
  ]
}
```

若要在 AWS 沙盒复现操作，使用一个已经存在的标准队列。将队列的 URL 填入 `queue_url`，并确认 CLI 使用队列所在的区域。调用方需要在该队列上执行三项操作的权限。最后一个命令会删除消息，请使用一次性测试记录。例子中的订单号代表任务使用的业务标识。

```bash
queue_url='https://sqs.eu-west-1.amazonaws.com/111122223333/invoices-training'
aws sqs send-message --queue-url "$queue_url" --message-body 'ORD-1042'
aws sqs receive-message --queue-url "$queue_url" \
  --max-number-of-messages 1 --wait-time-seconds 10 --visibility-timeout 60
```

第一个命令返回 `MessageId`。第二个命令最多返回一条可用消息，其中包含 `Body` 和 `ReceiptHandle`。其他工作进程可能更早取走任务，所以发送成功也可能收到空响应。若要只跟踪一次交付，可在无其他消费者的队列中重复练习。十秒等待时间用于接收请求，六十秒可见性超时用于本次返回的消息。将客户端的 HTTP 响应超时设置为长于轮询等待时间。

发票保存成功后，从该次接收响应中复制 `ReceiptHandle` 来确认消息。如果任务再次送达，使用新一次交付的句柄。该命令成功时没有输出。使用旧句柄的请求可能看起来执行成功，但消息没有实际删除。

```bash
receipt_handle='<ReceiptHandle from the most recent receive response>'
aws sqs delete-message --queue-url "$queue_url" --receipt-handle "$receipt_handle"
```

## 处理重新投递，从队列边界排查问题

假设工作进程在 10:00:00 接收订单，10:00:16 保存发票，却在发出删除请求前崩溃。到 10:01:00 左右，消息可见性超时结束，另一个工作进程可以接到同一任务。它用稳定的订单 ID 查找已完成的发票，然后确认自己收到的消息。如果两个工作进程同时尝试写入，数据库的唯一键可以防止生成两条发票记录。发送发票邮件等其他操作也需要各自的重复处理机制。

FIFO 队列按消息组维持交付顺序。例如，同一订单的所有变更使用一个消息组 ID，其他订单使用不同的组 ID。FIFO 队列会在五分钟去重窗口内对重复发送进行去重。若消费者丢失接收句柄，或完成处理后未能删除消息，仍可能再次收到同一任务，因此发票保存操作依然需要支持安全重试。

如果团队需要查看多次收到却无法处理的作业，可以配置死信队列。先创建死信队列，然后为源队列设置合适的接收次数上限。例如把 `maxReceiveCount` 设为五次，调查客户标识无效的作业，修正后再重新处理。为瞬态故障留出恢复时间。对于标准队列，死信队列的保留时间应长于源队列，因为消息到期仍按最初进入队列的时间计算。

出现故障时，将最早排队任务的等待时间与业务时限比较，再检查处理用时和错误。促销期间持续积压，可能需要增加工作进程。若只有一条无效记录，通常要修正数据。长轮询可以减少空接收请求。降低轮询频率无法解决工作进程在完成保存前反复超时的问题。

:::predict 发票已保存，但工作进程在调用 `delete-message` 前崩溃。可见性超时后会发生什么？
任务重新变得可接收。下一个工作进程用稳定的订单 ID 找到已保存的发票，再用自己收到的接收句柄删除消息。
:::

:::exam-lens 确定需要调整的交接边界
用队列缓冲待处理的工作，用主题给独立订阅者分发副本，用事件总线按事件内容匹配目标。当选项声称只要修改可见性设置就能消除重复副作用时，要核对消费者如何实现幂等。若题目要求顺序，先找出哪些消息必须保持相对顺序，再选择消息组。
:::
