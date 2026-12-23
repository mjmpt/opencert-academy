---
id: dva3-l-1.2d
exam: dva-c03
exam_version: DVA-C03, in use beginning 2026-12-01
objective_ids:
- dva3-1.2
lang: zh-hans
title: 使用 Lambda 事件源实现近实时数据处理
summary: 面向 SQS、Kinesis 与 DynamoDB Streams 的事件源映射、批处理大小与窗口、事件过滤、错误控制，以及用于 S3 与 API 事件的 Lambda。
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

:::brief 一条损坏的 SQS 记录导致整个 Lambda 批次重复重试
一个支付团队将每笔银行卡交易保存在 DynamoDB 表中，希望在每次写入后的几秒内完成欺诈检查，同时不在支付服务中增加额外代码。第二个来自 Kinesis 流的数据源传输网页点击流事件，需要每分钟汇总一次。第三个队列存放图像处理任务，必须防止其压垮下游 API。这三种需求都可以用 Lambda **事件源映射（Event source mappings）**来解决，但每种事件源都有不同的批处理、排序与错误处理规则。
:::

## 配置 SQS、Kinesis 与 DynamoDB Streams 的事件源映射

### 什么是事件源映射

**事件源映射（ESM）**是一种 Lambda 资源，它**替您从事件源读取数据**并分批调用您的函数。您无需自行编写轮询循环。Lambda 会轮询事件源（SQS、Kinesis、DynamoDB Streams、Amazon MQ、Kafka 等），构建批次，使用该批次同步调用函数，并在调用成功后删除消息或推进读取位置。执行角色必须拥有读取该事件源的权限（例如 `sqs:ReceiveMessage`、`sqs:DeleteMessage`、`sqs:GetQueueAttributes` 或 Kinesis 读取操作）。

由于 ESM 以同步方式调用函数，错误会直接返回给轮询器，并由轮询器决定如何重试。因此不同事件源具有以下各自的行为特性。

### 通用设置

- **批处理大小（Batch size）**：单次调用发送的最大记录数。更大的批次能减少调用次数和成本，但单条失败记录可能会波及更多记录，且有效负载必须保持在调用大小限制内（同步负载上限为 6 MB）。
- **批处理窗口（Batching window，即 `MaximumBatchingWindowInSeconds`）**：Lambda 在触发调用前等待收集记录的时长，以便从低速事件源聚合出更大批次。更长的窗口意味着更少的调用次数，但延迟更高。
- **筛选条件（Filter criteria）**：类似 EventBridge 模式的 JSON 规则，用于筛选哪些记录会触发函数。不匹配的记录会直接被丢弃（对于队列则直接删除），不会触发调用，从而节省成本。
- 面向流的**失败目标（On-failure destination）**、**最大重试次数**与**最大记录存活时间**。

### 将 SQS 作为事件源

Lambda 会根据队列深度自动扩展轮询器数量。函数必须能够在队列的可见性超时内处理完一个批次，因此请将可见性超时设置为高于函数超时时间。如果函数失败，整个批次都会重新变为可见（可使用部分批处理响应来缩小重投范围），超过 `maxReceiveCount` 的消息会进入队列的 DLQ。

映射上的**最大并发数（Maximum concurrency）**限制单个 SQS 事件源可以驱动的并发调用数。使用它可以保护下游系统，而无需降低整个函数的预留并发。标准队列提供至少一次投递，因此处理程序必须具备幂等性。对于 FIFO 队列，Lambda 会按顺序处理同一消息组内的消息。

### 将 Kinesis 与 DynamoDB Streams 作为事件源

流在每个分片内是有序的。Lambda 按顺序每次从每个分片读取一个批次。因此：

- 失败的批次会**阻塞该分片**：Lambda 会持续重试同一批记录，直到成功或记录从流中过期。单条毒丸记录就可能延误其后的所有记录。
- 限制影响范围的控制手段包括：**最大重试次数**、**最大记录存活时间**、**发生函数错误时拆分批次（Bisect batch on function error）**（将失败批次一分为二以隔离坏记录）、**部分批处理响应（Partial batch response）**（报告第一个失败的序列号），以及**失败目标**（一个 SQS 队列或 SNS 主题，用于接收失败批次的元数据，以便您从流中重新获取这些记录）。
- **并行化因子（Parallelization factor）**（1 到 10）允许每个分片并发处理多个批次，同时仍保持每个分区键内的顺序。
- **起始位置**：`TRIM_HORIZON`（从最旧记录开始）、`LATEST`（仅新记录）或 `AT_TIMESTAMP`（Kinesis）。
- **滚动窗口（Tumbling windows）**允许 Lambda 通过在批次间传递状态，对固定时间窗口内的数据进行跨调用聚合（例如每分钟计数）。

DynamoDB Streams 记录表的变更（流视图类型可选 `KEYS_ONLY`、`NEW_IMAGE`、`OLD_IMAGE` 或 `NEW_AND_OLD_IMAGES`）。先在表上启用流，再针对该流 ARN 创建 ESM。

### 其他近实时触发器

- **Amazon S3 事件通知**：在对象创建或删除时异步调用函数。前缀和后缀过滤器可限制触发调用的对象键。
- **API Gateway** 与 **ALB**：以同步方式调用函数。
- **EventBridge** 与 **SNS**：以异步方式调用函数。

### 选型对比

| 事件源 | 顺序性 | 毒丸记录影响 | 典型用途 |
|---|---|---|---|
| SQS 标准队列 | 无 | 批次返回队列，达到 `maxReceiveCount` 后进入 DLQ | 工作队列、削峰缓冲 |
| SQS FIFO 队列 | 按消息组有序 | 阻塞所在消息组 | 有序业务事件 |
| Kinesis | 按分片有序 | 阻塞所在分片直至修复或过期 | 点击流、遥测数据 |
| DynamoDB Streams | 按项目键有序 | 阻塞所在分片 | 变更数据捕获、审计、触发器 |
| S3、SNS、EventBridge | 无 | 由 Lambda 重试，随后进入 DLQ 或目标 | 事件响应 |

**期望标准队列提供顺序保证。**

## 启用部分批次响应以隔离坏消息

为欺诈检查创建映射，仅保留插入操作和大额交易：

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

处理流批次的处理程序代码：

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

如果 `check` 对某条记录抛出异常，函数就会失败，Lambda 最多重试 3 次，拆分批次以隔离毒丸记录；若仍失败，则将元数据发送到失败队列。之后分片继续向前推进，因此一笔异常付款不会无限期卡住欺诈检测。

对于 SQS 图像处理任务，限制对下游 API 的并发压力：

```bash
aws lambda create-event-source-mapping --function-name image-job \
  --event-source-arn arn:aws:sqs:eu-west-1:111122223333:image-jobs \
  --batch-size 10 \
  --scaling-config MaximumConcurrency=5 \
  --function-response-types ReportBatchItemFailures
```

对于每分钟一次的点击流汇总，请使用带有 60 秒滚动窗口的 Kinesis 映射。每次调用都会接收来自上一批次的运行中 `state`，向其中累加数据，并在窗口的最后一次调用时返回汇总结果。请保持状态体积小巧，因为它存在大小限制。

:::predict 如何避免一条格式错误的 SQS 消息导致同批次其余九条正常消息被重复处理？
启用 ReportBatchItemFailures 并在 batchItemFailures 中仅返回失败消息的标识符。
:::

:::warning 避免因单条无效消息抛出未捕获异常拖垮整批
- **SQS 的可见性超时低于函数超时**：会导致消息被重复处理。
- **不使用部分批处理响应**，导致一条坏记录使整个批次被重复执行。
- **放任毒丸记录因无限重试而阻塞流分片**。请设置最大重试次数、最大记录存活时间以及失败目标。
- **为慢速函数配置过大的批处理大小**：一次超时会让整个批次失败并触发重试。请使批处理大小与处理耗时相匹配。
- **忽略流的数据保留期。** 如果函数停机时间超过保留期（Kinesis 默认为 24 小时），记录会在函数读取前过期丢失。
- **把 DynamoDB JSON 当作普通 JSON 读取。** 流记录使用带类型的格式，例如 `{"N": "5"}`。请使用 SDK 提供的反序列化器。
:::

:::exam-lens 为不同事件源匹配批大小、窗口与错误处理选项
- 解释事件源映射的工作机制：Lambda 负责轮询、分批、同步调用函数，并处理消息删除或检查点推进。
- 调优批处理大小和批处理窗口，并使用筛选条件避免不必要的函数调用。
- 为队列（可见性超时、DLQ、部分批处理响应）和流（重试上限、记录存活时间、拆分批次、失败目标）选择正确的错误控制机制。
- 使用最大并发数或预留并发限制对下游系统的压力。
- 为 S3、API、流与队列场景选择正确的触发器类型。

核心要点：

- 事件源映射让 Lambda 能够从 SQS、Kinesis、DynamoDB Streams 等源读取数据，并以批次调用您的函数。
- 批处理大小、批处理窗口和筛选条件用于在延迟、成本与调用次数之间取得平衡。
- 队列通过可见性超时和 DLQ 实现重试；流按顺序重试且可能阻塞分片，因此需要配置重试上限、拆分批次与失败目标。
- 部分批处理响应可避免重复执行已成功的记录。
- 最大并发数和预留并发能够保护下游系统。
:::
