---
id: dva3-l-1.2b
exam: dva-c03
exam_version: DVA-C03, in use beginning 2026-12-01
objective_ids:
- dva3-1.2
lang: zh-hans
title: Lambda 调用类型、重试、目标和死信队列
summary: 同步、异步和轮询调用，各自如何处理错误，以及目标和死信队列如何保留失败事件。
sources:
- url: https://docs.aws.amazon.com/lambda/latest/dg/lambda-invocation.html
  title: Invoking Lambda functions
  checked: 2026-12-13
  expect:
  - synchronous
  - asynchronous
- url: https://docs.aws.amazon.com/lambda/latest/dg/invocation-async-error-handling.html
  title: Handling errors for an asynchronous Lambda invocation
  checked: 2026-12-13
  expect:
  - 6 hours
  - retries
- url: https://docs.aws.amazon.com/lambda/latest/dg/invocation-async-retain-records.html
  title: Capturing records of Lambda asynchronous invocations
  checked: 2026-12-13
  expect:
  - dead-letter queue
- url: https://docs.aws.amazon.com/lambda/latest/dg/invocation-async-configuring.html
  title: Configuring asynchronous invocation
  checked: 2026-12-13
  expect:
  - destination
- url: https://docs.aws.amazon.com/lambda/latest/dg/services-sqs-errorhandling.html
  title: Handling errors for an SQS event source in Lambda
  checked: 2026-12-13
  expect:
  - reportbatchitemfailures
---

:::brief 异步 Lambda 任务在重试耗尽后悄悄丢弃失败事件
某支持门户将附件上传到 S3。S3 事件会调用一个 Lambda 函数来扫描每个文件并将结果写入 DynamoDB。上周二，扫描服务宕机了两小时。有些文件从未被扫描，直到客户投诉才被人发现。您必须决定如何调用该函数、Lambda 如何重试，以及失败的事件最终流向何处，以免任何内容静默丢失。
:::

## 对比同步、异步及事件源映射调用方式

### Lambda 运行代码的三种方式

| 模型 | 谁调用 | 是否等待？ | 示例 | 出错时谁重试 |
|---|---|---|---|---|
| **同步 (Synchronous)** | 调用者发起调用并等待响应 | 是 | API Gateway、Application Load Balancer、带 `RequestResponse` 的 SDK `Invoke`、Cognito 触发器 | 调用者 |
| **异步 (Asynchronous)** | 调用者将事件交由 Lambda 的内部队列并获得 `202` | 否 | S3、SNS、EventBridge、带 `Event` 的 SDK `Invoke` | Lambda |
| **轮询驱动 (Poll-based)**（事件源映射） | Lambda 轮询源并带有一批数据调用您的函数 | 不适用 | SQS、Kinesis、DynamoDB Streams、Amazon MQ、Kafka | 取决于源 |

场景中的 S3 触发器是异步的，因此 Lambda 负责重试。

### 同步错误

对于同步调用，错误会在响应中返回。调用者（API Gateway、您的代码）决定如何处理。Lambda 不会为您重试。这就是为什么客户端和 SDK 具有带退避机制的自有重试逻辑。

### 异步错误

当异步调用失败时，Lambda 会**重试**。默认情况下，它会重试两次（总共尝试三次），在每次尝试之间会有延迟，并在重试时将事件保留最多 6 小时（限流和系统错误可以在整个时间窗口内重试）。您可以在函数的异步配置中降低**最大重试次数**（0 到 2）和**最大事件年龄**。如果仍未处理该事件，除非您配置了失败保留位置，否则该事件将被丢弃。

保留失败事件的两种方法：

- **死信队列 (DLQ)**：在尝试失败后接收事件有效负载的 SQS 队列或 SNS topic。这是一个较旧的功能，它携带带有几个属性的事件。
- **目标 (Destinations)**：一个更新、更丰富的选项。您可以配置**失败时 (on failure)** 和**成功时 (on success)** 目标：另一个 Lambda 函数、SQS 队列、SNS topic 或 EventBridge 总线。目标接收**调用记录**：原始事件、响应或错误，以及请求 ID 和近似调用次数等上下文。AWS 建议将目标用于新工作，而不是 DLQ，因为记录显示了失败原因。DLQ 和失败目标可以共存。

函数的执行角色需要有向目标发送消息的权限（`sqs:SendMessage`、`sns:Publish`、`events:PutEvents`、`lambda:InvokeFunction`）。

### 轮询源：批处理和部分失败

通过 SQS 事件源映射，Lambda 读取一批消息并为该批次调用一次函数。如果函数**抛出异常**，**整个批次**将返回到队列（在可见性超时之后），并且每条消息都会被重试，包括那些成功的消息。为避免重复处理，请启用**部分批次响应** (`ReportBatchItemFailures`) 并返回失败消息的 ID：

```python
def handler(event, context):
    failures = []
    for record in event["Records"]:
        try:
            process(record["body"])
        except Exception:
            failures.append({"itemIdentifier": record["messageId"]})
    return {"batchItemFailures": failures}
```

只有列出的消息才会返回到队列。不断失败的消息在接收 `maxReceiveCount` 次后会移至**队列的死信队列**。对于 SQS，DLQ 属于队列，而不是函数。流来源（Kinesis、DynamoDB Streams）的表现则不同，因为记录必须按每个分片顺序处理：失败的批次会阻塞分片，直到成功或过期。流课程展示了相关控制。

### 幂等性

由于重试和至少一次传递到处存在，您的函数可能会多次看到相同的事件。请针对此情况进行设计：使用唯一的请求 ID 作为键，使用**条件表达式**（`attribute_not_exists`）进行写入，以便第二次写入无害失败，或者使用诸如 Powertools for AWS Lambda 幂等性实用工具等库，该库将键存储在 DynamoDB 中。

### 从代码调用

SDK 的 `Invoke` 调用接受一个 `InvocationType`：`RequestResponse`（默认，同步）、`Event`（异步）或 `DryRun`（仅验证权限）。`LogType=Tail` 在响应中返回最后 4 KB 的日志，这在测试中非常方便。

**缺少指向目标的权限。** 然后失败项将消失，并且您只会看到错误指标。

```oca-walkthrough
{
  "id": "dva3-l-1-2b-lambda-async-flow",
  "mode": "flow",
  "platform": "AWS Lambda",
  "title": "Lambda 异步调用、重试与 Destinations",
  "caption": "AWS Lambda 在内部排队异步事件，并在转发失败前最多重试两次。",
  "trademark": "基于 AWS 官方文档的示意图。Amazon Web Services 与 AWS 是 Amazon.com, Inc. 或其关联公司的商标。OpenCert Academy 与 AWS 无隶属关系。",
  "nodes": [
    {
      "id": "caller",
      "label": "Invoker",
      "sub": "异步 Event 调用"
    },
    {
      "id": "queue",
      "label": "Internal Queue",
      "sub": "Lambda 托管"
    },
    {
      "id": "fn",
      "label": "Lambda Function",
      "sub": "最多重试2次"
    },
    {
      "id": "dest",
      "label": "Destination / DLQ",
      "sub": "OnFailure 或 OnSuccess"
    }
  ],
  "steps": [
    {
      "label": "1. 调用方提交事件",
      "note": "放入内部队列后 Lambda 返回 202 Accepted。",
      "activeNodes": [
        "caller",
        "queue"
      ]
    },
    {
      "label": "2. 函数执行并重试",
      "note": "出错时 Lambda 会延迟并最多额外重试两次。",
      "activeNodes": [
        "fn"
      ]
    },
    {
      "label": "3. 路由最终结果",
      "note": "耗尽重试的失败会进入 OnFailure Destination 或 DLQ 以便排查与重放。",
      "activeNodes": [
        "dest"
      ]
    }
  ]
}
```

## 将异步失败路由到 Destinations 或 DLQ

配置扫描器函数以便保留失败项。使用 AWS CLI v2：

```bash
aws lambda put-function-event-invoke-config \
  --function-name file-scanner \
  --maximum-retry-attempts 2 \
  --maximum-event-age-in-seconds 3600 \
  --destination-config '{"OnFailure":{"Destination":"arn:aws:sqs:eu-west-1:111122223333:scan-failures"}}'
```

允许角色写入队列：

```json
{"Effect":"Allow","Action":"sqs:SendMessage",
 "Resource":"arn:aws:sqs:eu-west-1:111122223333:scan-failures"}
```

在队列的 `ApproximateNumberOfMessagesVisible` 上添加 CloudWatch 警报，以便通知人员。当扫描服务恢复时，一个小函数或脚本会读取失败队列并重新发送事件。传递的记录具有以下形状（已缩短）：

```json
{
  "version": "1.0",
  "timestamp": "2026-11-17T09:12:44.012Z",
  "requestContext": {
    "requestId": "9c3d...", "functionArn": "arn:aws:lambda:eu-west-1:111122223333:function:file-scanner:$LATEST",
    "condition": "RetriesExhausted", "approximateInvokeCount": 3
  },
  "requestPayload": { "Records": [ { "s3": { "object": { "key": "uploads/invoice.pdf" } } } ] },
  "responseContext": { "statusCode": 200, "functionError": "Unhandled" },
  "responsePayload": { "errorMessage": "scanner unreachable" }
}
```

`condition` 显示 `RetriesExhausted`，并且有效负载携带原始事件。现在，中断会产生可见的积压，而不是丢失的文件。

对于同步调用者，在调用者中处理错误。使用 SDK 从服务调用函数如下所示：

```python
import json, boto3
lam = boto3.client("lambda")
resp = lam.invoke(FunctionName="price-quote", Payload=json.dumps({"sku": "A1"}).encode())
if resp.get("FunctionError"):             # function ran but raised an error
    raise RuntimeError(resp["Payload"].read().decode())
result = json.loads(resp["Payload"].read())
```

请注意，函数中未处理的异常会为 `Invoke` API 本身返回 HTTP 状态 `200`，并设置了 `FunctionError`。仅检查状态码的调用者会错过它。

:::predict 在异步调用中，Lambda Destinations 相比简单 DLQ 有什么优势？
Destinations 可将成功和失败结果连同更丰富的元数据路由至 SQS、SNS、Lambda 或 EventBridge。
:::

:::warning 避免忽视异步调用耗尽重试后的失败
- **假设 Lambda 会重试同步错误。** 它不会。API Gateway 只返回 `502` 或 `500`。
- **异步函数上没有失败目标。** 重试后事件将消失。添加目标或 DLQ 并对其设置警报。
- **为 SQS 源在 Lambda 函数上放置 DLQ。** 该设置适用于异步调用。对于 SQS，请配置**队列的**红驱策略 (redrive policy)。
- **为 SQS 批次中的一个坏消息抛出异常。** 所有消息都会被重试，并且副作用会重复。请使用部分批次响应。
- **没有做到幂等。** 重试、重复和重放会产生双重收费或双重发送电子邮件。
- **可见性超时短于函数超时。** 消息可以在第一项调用仍在运行时传递给第二项调用。
:::

:::exam-lens 掌握重试次数、退避以及 Destination 与 DLQ 的差异
- 将事件源分类为同步、异步或轮询驱动，并说明谁重试以及重试多少次。
- 选择目标（带有调用记录）或 DLQ 来捕获失败的异步事件，并了解所需的 IAM 权限。
- 通过部分批次响应修复“整个批次被重新处理”的症状，并通过流控制修复“毒丸消息阻塞分片”的症状。
- 选择幂等设计以抵御重复。
- 了解 `Invoke` 类型：`RequestResponse`、`Event`、`DryRun`。

核心要点：

- 同步调用者处理错误和重试。Lambda 重试异步事件（默认两次，最多 6 小时），并且仅在您配置了目标或 DLQ 时才保留失败项。
- 目标带有完整的调用记录，并涵盖成功和失败。
- SQS、Kinesis 和 DynamoDB Streams 由 Lambda 轮询。请使用部分批次响应，以免一个坏记录重复整个批次。
- 每个队列拥有自己的 DLQ。请对其设置警报。
- 编写幂等处理程序。
:::
